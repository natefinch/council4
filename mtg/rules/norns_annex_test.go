package rules

import (
	"slices"
	"testing"

	"github.com/natefinch/council4/mtg/cards"
	"github.com/natefinch/council4/mtg/game"
	"github.com/natefinch/council4/mtg/game/action"
	"github.com/natefinch/council4/mtg/game/mana"
	"github.com/natefinch/council4/mtg/game/types"
)

// Source review: pinned Oracle corpus 6da9ced0e19bd384771ab8f14051cc45a8dc90302082b875fa6e039d2399a1b4,
// Oracle ID 9a1fbe72-4a17-42be-8e23-d7d30a5e59c1 and Commander Masters printing
// d25bbe18-709c-4ed3-a047-5578ecfaaba7 agree on {3}{W/P}{W/P}, Artifact, and:
// "({W/P} can be paid with either {W} or 2 life.)\nCreatures can't attack you or
// planeswalkers you control unless their controller pays {W/P} for each of
// those creatures." Retrieved that printing's
// https://api.scryfall.com/cards/d25bbe18-709c-4ed3-a047-5578ecfaaba7/rulings
// on 2026-12-29: all nine WotC rulings dated 2011-06-01. They say each attacking
// creature and each Annex imposes a separately chosen {W} or 2-life cost during
// attacker declaration; a player may decline to attack even when required;
// Phyrexian symbols establish color and mana value; their payment choice is
// made while casting or activating; 2 life cannot be paid at 1 life or less;
// and players cannot produce Phyrexian mana.
// Read the official Comprehensive Rules effective 2026-11-06, TXT linked from
// https://magic.wizards.com/en/rules:
// https://media.wizards.com/2026/downloads/MagicCompRules%2020261106.txt.
// CR 107.4f defines the two Phyrexian payment routes; 118.3 and 118.3b require
// enough resources and define life payment. CR 508.1b-d selects the planeswalker
// defender and checks restrictions/requirements without forcing a taxed attack;
// 508.1f-j taps attackers, locks attack costs, permits mana abilities and
// requires full payment; 508.1k and 508.1m make surviving attackers attacking
// and trigger their declaration abilities. Thus each creature attacking the
// Annex controller or their planeswalker owes one independently payable {W/P}
// before it becomes an attacker.
func TestRegisteredNornsAnnexPhyrexianAttackTaxPaidWithLife(t *testing.T) {
	t.Run("Norn's Annex", func(t *testing.T) {
		registry := cards.NewDefaultRegistry()
		def, err := registry.LookupOracleID("9a1fbe72-4a17-42be-8e23-d7d30a5e59c1")
		if err != nil || def.Name != "Norn's Annex" {
			t.Fatalf("exact Norn's Annex lookup = %v, %v", def, err)
		}

		g := game.NewGame([game.NumPlayers]game.PlayerConfig{})
		engine := NewEngineWithPrograms(nil, registry.Programs())
		setMainPhasePriority(g, game.Player2)
		cardID := addCardToHand(g, game.Player2, def)
		g.Players[game.Player2].ManaPool.Add(mana.C, 3)
		g.Players[game.Player2].ManaPool.Add(mana.W, 2)
		if !engine.applyAction(g, game.Player2, action.CastSpell(cardID, nil, 0, nil)) {
			t.Fatal("Norn's Annex could not be cast for {3}{W/P}{W/P}")
		}
		if !g.Players[game.Player2].ManaPool.IsEmpty() {
			t.Fatalf("mana after casting Norn's Annex = %v, want empty", g.Players[game.Player2].ManaPool)
		}
		engine.resolveTopOfStack(g, &TurnLog{})
		if permanent, ok := findPermanentByCardID(g, cardID); !ok || permanent.Controller != game.Player2 {
			t.Fatal("Norn's Annex did not resolve under its caster's control")
		}

		attacker := addCombatCreaturePermanentWithPower(g, game.Player1, 2)
		planeswalker := addCombatPermanent(g, game.Player2, &game.CardDef{CardFace: game.CardFace{
			Name: "Protected planeswalker", Types: []types.Card{types.Planeswalker},
		}})
		g.Players[game.Player1].Life = 10
		g.Combat = &game.CombatState{}
		g.Turn.Phase, g.Turn.Step, g.Turn.ActivePlayer =
			game.PhaseCombat, game.StepDeclareAttackers, game.Player1
		declaration := action.DeclareAttackersAction{Attackers: []game.AttackDeclaration{{
			Attacker: attacker.ObjectID,
			Target:   game.AttackTarget{Player: game.Player2, PlaneswalkerID: planeswalker.ObjectID},
		}}}
		ce := combatEngine{engine}
		if !ce.attackersLegal(g, game.Player1, declaration) {
			t.Fatal("a creature with 10 life and no mana should be able to pay the Annex's {W/P} tax with 2 life and attack its controller's planeswalker")
		}
		if g.Players[game.Player1].Life != 10 || attacker.Tapped {
			t.Fatal("checking the life-payment route mutated the player or attacker")
		}

		agent := &controlScript{
			action: func(_ PlayerObservation, legal []action.Action) action.Action {
				for _, candidate := range legal {
					declared, ok := candidate.DeclareAttackersPayload()
					if ok && len(declared.Attackers) == 1 && declared.Attackers[0] == declaration.Attackers[0] {
						return candidate
					}
				}
				t.Fatal("the Engine did not offer the life-payable planeswalker attack")
				return action.Pass()
			},
			choice: func(_ PlayerObservation, req game.ChoiceRequest) []int {
				t.Fatalf("life-only attack tax unexpectedly prompted for %q", req.Prompt)
				return nil
			},
		}
		start := len(g.Events)
		ce.declareAttackers(g, reboundKickerAgents(agent), &TurnLog{})
		if got := g.Players[game.Player1].Life; got != 8 {
			t.Fatalf("attacker life = %d, want 8 after paying 2 life", got)
		}
		if !attacker.Tapped || len(g.Combat.Attackers) != 1 ||
			g.Combat.Attackers[0].Attacker != attacker.ObjectID ||
			g.Combat.Attackers[0].Target.PlaneswalkerID != planeswalker.ObjectID {
			t.Fatal("the attacker did not attack the protected planeswalker after paying the tax")
		}
		var events []game.EventKind
		for _, ev := range g.Events[start:] {
			switch ev.Kind {
			case game.EventPermanentTapped, game.EventLifeLost, game.EventAttackerDeclared:
				events = append(events, ev.Kind)
			}
		}
		if !slices.Equal(events, []game.EventKind{
			game.EventPermanentTapped, game.EventLifeLost, game.EventAttackerDeclared,
		}) {
			t.Fatalf("want tap, life payment, then attacker declaration; got %v", events)
		}
	})
}
