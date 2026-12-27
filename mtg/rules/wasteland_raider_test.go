package rules

import (
	"testing"

	"github.com/natefinch/council4/mtg/cards"
	"github.com/natefinch/council4/mtg/game"
	"github.com/natefinch/council4/mtg/game/action"
	"github.com/natefinch/council4/mtg/game/mana"
	"github.com/natefinch/council4/mtg/game/types"
	"github.com/natefinch/council4/mtg/game/zone"
)

// Source review: Wasteland Raider, Oracle ID 29439669-c9be-46f3-a62f-16de51fefe88,
// printing 9eae2596-013a-4e9b-982b-e0fc8d1e78bf; pinned corpus SHA-256
// 6da9ced0e19bd384771ab8f14051cc45a8dc90302082b875fa6e039d2399a1b4.
// Oracle: {2}{B}{B}, 4/3 Human Mercenary; “Squad {2} (As an additional cost
// to cast this spell, you may pay {2} any number of times. When this creature
// enters, create that many tokens that are copies of it.) When this creature
// enters, each player sacrifices a creature of their choice.”
// Scryfall rulings URL https://api.scryfall.com/cards/9eae2596-013a-4e9b-982b-e0fc8d1e78bf/rulings
// fetched 2026-12-26, returned five WotC rulings dated 2024-03-08: each Squad
// payment creates one simultaneous token copy; a countered spell does not
// trigger Squad; the tokens are still created if the source leaves before
// resolution; the tokens aren't cast; and Squad does not trigger if the
// permanent has lost the ability.
// Official WotC Comprehensive Rules effective November 6, 2026:
// https://media.wizards.com/2026/downloads/MagicCompRules%2020261106.txt
// (verified local copy .cardwork/MagicCompRules-20261106.txt); read 101.4,
// 111.2-3, 601.2b/f-h, 603.6a, 701.21a, 702.157a-b, and 707.2/2a. They require
// optional additional-cost payment, a linked Squad entry trigger creating the
// paid number of copies, copied Raider entry abilities triggering, and each
// player choosing a creature before the chosen permanents are sacrificed.
func TestAuthoredWastelandRaiderSquadScenario(t *testing.T) {
	t.Run("Wasteland Raider", func(t *testing.T) {
		registry := cards.NewDefaultRegistry()
		def, err := registry.LookupOracleID("29439669-c9be-46f3-a62f-16de51fefe88")
		if err != nil {
			t.Fatalf("default-registry lookup failed: %v", err)
		}
		if def.Name != "Wasteland Raider" {
			t.Fatalf("Oracle ID resolved to %q, want Wasteland Raider", def.Name)
		}

		g := game.NewGame([game.NumPlayers]game.PlayerConfig{})
		lands := [game.NumPlayers]*game.Permanent{}
		for _, player := range []game.PlayerID{game.Player1, game.Player2, game.Player3, game.Player4} {
			lands[player] = addWastelandRaiderLand(g, player)
			for range 2 {
				addCreaturePermanent(g, player)
			}
		}

		cardID := addCardToHand(g, game.Player1, def)
		g.Players[game.Player1].ManaPool.Add(mana.C, 4)
		g.Players[game.Player1].ManaPool.Add(mana.B, 2)
		setMainPhasePriority(g, game.Player1)
		engine := NewEngine(nil)
		cast := action.AnnounceSpell(action.CastSpellAction{
			CardID:      cardID,
			SourceZone:  zone.Hand,
			SquadCounts: []int{1},
		})
		if !engine.applyAction(g, game.Player1, cast) {
			t.Fatal("could not cast Wasteland Raider while paying Squad once")
		}
		spell, ok := g.Stack.Peek()
		if !ok || spell.Kind != game.StackSpell || spell.SourceID != cardID ||
			spell.ManaSpentToCast != 6 || len(spell.SquadCounts) != 1 ||
			spell.SquadCounts[0] != 1 || g.Players[game.Player1].ManaPool.Total() != 0 {
			t.Fatalf("Wasteland Raider cast = %+v; remaining mana = %d, want one Squad payment and exact total cost",
				spell, g.Players[game.Player1].ManaPool.Total())
		}

		agents := wastelandRaiderDefaultAgents()
		log := &TurnLog{}
		engine.resolveTopOfStackWithChoices(g, agents, log)
		for attempts := 0; attempts < 10; attempts++ {
			engine.putTriggeredAbilitiesOnStackWithChoices(g, agents, log)
			if g.Stack.IsEmpty() {
				break
			}
			engine.resolveTopOfStackWithChoices(g, agents, log)
		}
		engine.putTriggeredAbilitiesOnStackWithChoices(g, agents, log)
		if !g.Stack.IsEmpty() {
			t.Fatal("Wasteland Raider's entry abilities did not finish resolving")
		}

		original := permanentForCard(g, cardID)
		if original == nil {
			t.Fatal("Wasteland Raider did not remain on the battlefield")
		}
		tokenCount := 0
		permanentsByPlayer := [game.NumPlayers]int{}
		for _, permanent := range g.Battlefield {
			if permanent == nil {
				continue
			}
			permanentsByPlayer[permanent.Controller]++
			if permanent.Token && permanent.Controller == game.Player1 {
				tokenCount++
			}
		}
		if tokenCount != 1 {
			t.Fatalf("Squad created %d token copies, want 1", tokenCount)
		}
		for _, player := range []game.PlayerID{game.Player1, game.Player2, game.Player3, game.Player4} {
			if _, ok := permanentByObjectID(g, lands[player].ObjectID); !ok {
				t.Errorf("player %d's land was sacrificed instead of a creature", player)
			}
			want := 1 // Each player's land remains after sacrificing two creatures.
			if player == game.Player1 {
				want = 3 // The original and one Squad copy also remain under Player1's control.
			}
			if got := permanentsByPlayer[player]; got != want {
				t.Errorf("player %d controls %d permanents after the entry triggers, want %d", player, got, want)
			}
		}
	})
}

func addWastelandRaiderLand(g *game.Game, controller game.PlayerID) *game.Permanent {
	cardID := g.IDGen.Next()
	g.CardInstances[cardID] = &game.CardInstance{
		ID:    cardID,
		Def:   &game.CardDef{CardFace: game.CardFace{Name: "Test Land", Types: []types.Card{types.Land}}},
		Owner: controller,
	}
	permanent := &game.Permanent{
		ObjectID:       g.IDGen.Next(),
		CardInstanceID: cardID,
		Owner:          controller,
		Controller:     controller,
	}
	g.Battlefield = append(g.Battlefield, permanent)
	return permanent
}

type wastelandRaiderDefaultAgent struct{}

func (wastelandRaiderDefaultAgent) ChooseAction(PlayerObservation, []action.Action) action.Action {
	return action.Pass()
}

func (wastelandRaiderDefaultAgent) ChooseChoice(_ PlayerObservation, request game.ChoiceRequest) []int {
	return request.DefaultSelection
}

func wastelandRaiderDefaultAgents() [game.NumPlayers]PlayerAgent {
	var agents [game.NumPlayers]PlayerAgent
	for _, player := range []game.PlayerID{game.Player1, game.Player2, game.Player3, game.Player4} {
		agents[player] = wastelandRaiderDefaultAgent{}
	}
	return agents
}
