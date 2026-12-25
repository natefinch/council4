package rules

import (
	"testing"

	"github.com/natefinch/council4/mtg/cards"
	"github.com/natefinch/council4/mtg/game"
	"github.com/natefinch/council4/mtg/game/action"
	"github.com/natefinch/council4/mtg/game/id"
	"github.com/natefinch/council4/mtg/game/mana"
	"github.com/natefinch/council4/mtg/game/types"
	"github.com/natefinch/council4/opt"
)

// Source review: Witch's Vengeance, Oracle ID 7b0d9139-b3ad-4065-9b55-aeeda8950bee,
// printing dbf16457-3444-4130-b220-834b69d9faa3; pinned Oracle text:
// "Creatures of the creature type of your choice get -3/-3 until end of turn."
// Scryfall rulings https://api.scryfall.com/cards/dbf16457-3444-4130-b220-834b69d9faa3/rulings
// retrieved 2026-12-25: three WotC rulings dated 2019-10-04. They require choosing
// one existing creature type on resolution, say there is no action between choice
// and effect, and limit affected creatures to those on the battlefield at resolution
// (including opponents, hexproof, and protection from black); later entrants or
// creatures that later gain that type are not affected. Full response is retained
// at .cardwork/witchs-vengeance-rulings.json (SHA-256
// b14255aaaa3adc75496781b0132edf19a9c8b9060d8af87533a0b59391490df7).
//
// Source review: Defensive Maneuvers, Oracle ID 812701c3-c9b7-4877-bf2e-c37e0f551c45,
// printing 58f9eb25-4140-4ecf-bcaa-1b193d884007; pinned Oracle text:
// "Creatures of the creature type of your choice get +0/+4 until end of turn."
// Scryfall rulings https://api.scryfall.com/cards/58f9eb25-4140-4ecf-bcaa-1b193d884007/rulings
// retrieved 2026-12-25: empty list. The complete response is retained at
// .cardwork/defensive-maneuvers-rulings.json (SHA-256
// 6959514f6cea4012b6cceb5fe573de3433c3927da3183236a64ab122bc02ef10).
//
// Both cards use the official Wizards Comprehensive Rules effective 2026-09-25,
// matching testdata/card-preservation/corpus.json:
// https://media.wizards.com/2026/downloads/MagicCompRules%2020260925.pdf
// Verified local PDF SHA-256 674241213075cd581dd3255567ebeec7b40ffae3a27c6a3bd99218af6b2b6659;
// extracted text at .cardwork/rules-2026-09-25.txt (SHA-256
// 40f70ece3b2f1952a71dcb61027523ee432b9e74684a9ba1d8a36d64136a3b82).
// Read CR 205.3m, 304.1, 307.1, 601.2a-h, 608.2c-d, 611.2a/c, 613.4c, 514.2,
// and 704.5f: the spells pay their printed costs and use their ordinary type
// timing; the single creature type is chosen during resolution; a resolving P/T
// effect snapshots creatures of that type, modifies them in layer 7c, lasts until
// cleanup, and Witch's Vengeance sends creatures with 0 or less toughness to the
// graveyard as a state-based action.
func TestChosenCreatureTypePTBatch(t *testing.T) {
	t.Run("Witch's Vengeance", func(t *testing.T) {
		g := game.NewGame([game.NumPlayers]game.PlayerConfig{})
		affectedAlly := addChosenTypePTCreature(g, game.Player1, "Human Knight", 3, 4, types.Human, types.Knight)
		affectedOpponent := addChosenTypePTCreature(g, game.Player2, "Human", 2, 2, types.Human)
		unaffectedGoblin := addChosenTypePTCreature(g, game.Player1, "Goblin", 2, 2, types.Goblin)
		g.Players[game.Player1].ManaPool.Add(mana.C, 1)
		g.Players[game.Player1].ManaPool.Add(mana.B, 2)

		engine, spellID := castRegisteredChosenTypePTSpell(t, g, "7b0d9139-b3ad-4065-9b55-aeeda8950bee")
		agent := &chosenTypePTChoicePolicy{chosen: types.Human}
		policies := simPassPolicies()
		policies[game.Player1] = agent
		engine.resolveTopOfStackWithChoices(g, policies, &TurnLog{})
		engine.applyStateBasedActions(g)
		assertChosenTypePTChoice(t, agent)

		if got := effectivePower(g, affectedAlly); got != 0 {
			t.Fatalf("Human Knight power = %d, want 0 after -3/-3", got)
		}
		if got, ok := effectiveToughness(g, affectedAlly); !ok || got != 1 {
			t.Fatalf("Human Knight toughness = %d (ok=%v), want 1 after -3/-3", got, ok)
		}
		if _, stillOnBattlefield := permanentByObjectID(g, affectedOpponent.ObjectID); stillOnBattlefield {
			t.Fatal("opponent's 2/2 Human survived -3/-3")
		}
		if !g.Players[game.Player2].Graveyard.Contains(affectedOpponent.CardInstanceID) {
			t.Fatal("opponent's Human did not go to its owner's graveyard")
		}
		assertCreaturePowerToughness(t, g, unaffectedGoblin, 2, 2)
		if !g.Players[game.Player1].Graveyard.Contains(spellID) {
			t.Fatal("resolved Witch's Vengeance did not go to its owner's graveyard")
		}
	})

	t.Run("Defensive Maneuvers", func(t *testing.T) {
		g := game.NewGame([game.NumPlayers]game.PlayerConfig{})
		affectedAlly := addChosenTypePTCreature(g, game.Player1, "Human Knight", 2, 2, types.Human, types.Knight)
		affectedOpponent := addChosenTypePTCreature(g, game.Player2, "Human", 1, 2, types.Human)
		unaffectedGoblin := addChosenTypePTCreature(g, game.Player1, "Goblin", 3, 3, types.Goblin)
		g.Players[game.Player1].ManaPool.Add(mana.C, 3)
		g.Players[game.Player1].ManaPool.Add(mana.W, 1)

		engine, spellID := castRegisteredChosenTypePTSpell(t, g, "812701c3-c9b7-4877-bf2e-c37e0f551c45")
		agent := &chosenTypePTChoicePolicy{chosen: types.Human}
		policies := simPassPolicies()
		policies[game.Player1] = agent
		engine.resolveTopOfStackWithChoices(g, policies, &TurnLog{})
		engine.applyStateBasedActions(g)
		assertChosenTypePTChoice(t, agent)

		assertCreaturePowerToughness(t, g, affectedAlly, 2, 6)
		assertCreaturePowerToughness(t, g, affectedOpponent, 1, 6)
		assertCreaturePowerToughness(t, g, unaffectedGoblin, 3, 3)
		if !g.Players[game.Player1].Graveyard.Contains(spellID) {
			t.Fatal("resolved Defensive Maneuvers did not go to its owner's graveyard")
		}
	})
}

type chosenTypePTChoicePolicy struct {
	simPassPolicy
	chosen   types.Sub
	requests []game.ChoiceRequest
}

func (p *chosenTypePTChoicePolicy) ChooseChoice(_ PlayerObservation, request game.ChoiceRequest) []int {
	p.requests = append(p.requests, request)
	for _, option := range request.Options {
		if option.Label == string(p.chosen) {
			return []int{option.Index}
		}
	}
	return request.DefaultSelection
}

func assertChosenTypePTChoice(t *testing.T, policy *chosenTypePTChoicePolicy) {
	t.Helper()
	if len(policy.requests) != 1 {
		t.Fatalf("resolution choices = %d, want exactly one creature-type choice", len(policy.requests))
	}
	request := policy.requests[0]
	if request.Kind != game.ChoiceResolution || request.Player != game.Player1 ||
		request.Prompt != "Choose a creature type" {
		t.Fatalf("creature-type choice request = %+v, want one choice by the spell controller", request)
	}
	for _, option := range request.Options {
		if option.Label == string(policy.chosen) {
			return
		}
	}
	t.Fatalf("creature-type choice did not offer %q", policy.chosen)
}

func castRegisteredChosenTypePTSpell(t *testing.T, g *game.Game, oracleID string) (*Engine, id.ID) {
	t.Helper()
	registry := cards.NewDefaultRegistry()
	def, err := registry.LookupOracleID(oracleID)
	if err != nil {
		t.Fatalf("exact default-registry lookup for %s failed: %v", oracleID, err)
	}
	engine := NewEngineWithPrograms(nil, registry.Programs())
	spellID := addCardToHand(g, game.Player1, def)
	setMainPhasePriority(g, game.Player1)
	if !engine.applyAction(g, game.Player1, action.CastSpell(spellID, nil, 0, nil)) {
		t.Fatalf("casting registered %s failed", def.Name)
	}
	if got := g.Players[game.Player1].ManaPool.Total(); got != 0 {
		t.Fatalf("mana remaining after paying %s's cost = %d, want 0", def.Name, got)
	}
	return engine, spellID
}

func addChosenTypePTCreature(g *game.Game, controller game.PlayerID, name string, power, toughness int, subtypes ...types.Sub) *game.Permanent {
	return addCombatPermanent(g, controller, &game.CardDef{CardFace: game.CardFace{
		Name:      name,
		Types:     []types.Card{types.Creature},
		Subtypes:  subtypes,
		Power:     opt.Val(game.PT{Value: power}),
		Toughness: opt.Val(game.PT{Value: toughness}),
	}})
}

func assertCreaturePowerToughness(t *testing.T, g *game.Game, creature *game.Permanent, power, toughness int) {
	t.Helper()
	if got := effectivePower(g, creature); got != power {
		t.Fatalf("%s power = %d, want %d", g.CardInstances[creature.CardInstanceID].Def.Name, got, power)
	}
	if got, ok := effectiveToughness(g, creature); !ok || got != toughness {
		t.Fatalf("%s toughness = %d (ok=%v), want %d",
			g.CardInstances[creature.CardInstanceID].Def.Name, got, ok, toughness)
	}
}
