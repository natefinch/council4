package rules

import (
	"testing"

	"github.com/natefinch/council4/mtg/cards"
	"github.com/natefinch/council4/mtg/game"
	"github.com/natefinch/council4/mtg/game/action"
	"github.com/natefinch/council4/mtg/game/mana"
	"github.com/natefinch/council4/mtg/game/types"
	"github.com/natefinch/council4/opt"
)

// Source review: pinned Oracle corpus SHA-256
// 6da9ced0e19bd384771ab8f14051cc45a8dc90302082b875fa6e039d2399a1b4 records
// Huntmaster Liger, Oracle ID 38f5e6bf-18a3-4ff3-9726-a25a9715a2d9, printing
// revision 058d6a7d-12b0-4d82-a5bd-91fa44bbc5e1: {3}{W}, Creature — Cat,
// 3/4; mutate {2}{W}; whenever it mutates, other creatures you control get
// +X/+X until end of turn, where X is the number of times it has mutated.
// Scryfall rulings at
// https://api.scryfall.com/cards/058d6a7d-12b0-4d82-a5bd-91fa44bbc5e1/rulings
// were retrieved 2026-12-29 and returned two WotC rulings dated 2020-04-17:
// only creatures controlled at resolution are affected; X is determined then
// and stays fixed, while a later mutation creates a separate larger pump.
// Official Wizards Comprehensive Rules effective November 6, 2026, linked from
// https://magic.wizards.com/en/rules, TXT
// https://media.wizards.com/2026/downloads/MagicCompRules%2020261106.txt:
// read 601.2b-c/f-h (mutate alternative cost, target choice and payment),
// 702.140a-f and 731.2-3 (mutate casting, legal merge, mutate trigger and
// merged permanent), 603.3 and 117.5 (trigger put on the stack before priority),
// 113.7a (trigger resolves independently of its source), 611.2a/c-d and 514.2
// (end-of-turn effect, fixed affected set and X, cleanup), and 613.4c (P/T
// modification layer). These require paying {2}{W} to merge over an owned
// non-Human creature, triggering on that merge, and applying the resolved
// mutation count as a fixed +X/+X to other creatures controlled at resolution
// until end of turn.
func TestHuntmasterLigerMutateCostAndPump(t *testing.T) {
	t.Run("Huntmaster Liger", func(t *testing.T) {
		const oracleID = "38f5e6bf-18a3-4ff3-9726-a25a9715a2d9"
		registry := cards.NewDefaultRegistry()
		def, err := registry.LookupOracleID(oracleID)
		if err != nil || def == nil || def.Name != "Huntmaster Liger" {
			t.Fatalf("checked Huntmaster Liger identity lookup = %v, %v", def, err)
		}
		engine := NewEngineWithPrograms(nil, registry.Programs())
		g := game.NewGame([game.NumPlayers]game.PlayerConfig{})
		setMainPhasePriority(g, game.Player1)

		base := addCombatPermanent(g, game.Player1, &game.CardDef{CardFace: game.CardFace{
			Name:      "Target Cat",
			Types:     []types.Card{types.Creature},
			Subtypes:  []types.Sub{types.Cat},
			Power:     opt.Val(game.PT{Value: 2}),
			Toughness: opt.Val(game.PT{Value: 2}),
		}})
		ally := addCombatPermanent(g, game.Player1, &game.CardDef{CardFace: game.CardFace{
			Name:      "Other Cat",
			Types:     []types.Card{types.Creature},
			Subtypes:  []types.Sub{types.Cat},
			Power:     opt.Val(game.PT{Value: 1}),
			Toughness: opt.Val(game.PT{Value: 1}),
		}})
		enemy := addCombatPermanent(g, game.Player2, &game.CardDef{CardFace: game.CardFace{
			Name:      "Enemy Cat",
			Types:     []types.Card{types.Creature},
			Subtypes:  []types.Sub{types.Cat},
			Power:     opt.Val(game.PT{Value: 1}),
			Toughness: opt.Val(game.PT{Value: 1}),
		}})
		ligerID := addCardToHand(g, game.Player1, def)
		g.Players[game.Player1].ManaPool.Add(mana.C, 2)
		g.Players[game.Player1].ManaPool.Add(mana.W, 1)
		spentBefore := g.Players[game.Player1].ManaPool.Spent()
		if !engine.applyAction(g, game.Player1, action.CastMutateSpell(ligerID, base.ObjectID)) {
			t.Fatal("casting Huntmaster Liger for {2}{W} targeting the owned non-Human creature failed")
		}
		if spent := g.Players[game.Player1].ManaPool.Spent() - spentBefore; spent != 3 {
			t.Fatalf("mana spent on mutate cast = %d, want {2}{W}", spent)
		}

		engine.resolveTopOfStackWithChoices(g, [game.NumPlayers]PlayerAgent{
			game.Player1: &choiceOnlyAgent{choices: [][]int{{0}}},
		}, &TurnLog{})
		engine.putTriggeredAbilitiesOnStack(g)
		mutated, ok := permanentByObjectID(g, base.ObjectID)
		if !ok || mutated.CardInstanceID != ligerID || len(mutated.MergedCards) != 1 {
			t.Fatalf("merged permanent = (%v, %v), want Huntmaster Liger over one component", mutated, ok)
		}
		engine.resolveTopOfStackWithChoices(g, simPassPolicies(), &TurnLog{})

		if got := effectivePower(g, ally); got != 2 {
			t.Fatalf("other controlled creature power after one mutate = %d, want 2 (+1 from X=1)", got)
		}
		if got := effectiveToughnessMust(t, g, ally); got != 2 {
			t.Fatalf("other controlled creature toughness after one mutate = %d, want 2 (+1 from X=1)", got)
		}
		if got := effectivePower(g, enemy); got != 1 {
			t.Fatalf("opponent's creature power after one mutate = %d, want 1", got)
		}
		if got := effectivePower(g, mutated); got != 3 {
			t.Fatalf("mutated source power = %d, want 3 (the source is not an 'other' creature)", got)
		}
		if got := effectiveToughnessMust(t, g, mutated); got != 4 {
			t.Fatalf("mutated source toughness = %d, want 4 (the source is not an 'other' creature)", got)
		}
		expireCleanupDurations(g)
		if got := effectivePower(g, ally); got != 1 {
			t.Fatalf("other controlled creature power after cleanup = %d, want 1", got)
		}
		if got := effectiveToughnessMust(t, g, ally); got != 1 {
			t.Fatalf("other controlled creature toughness after cleanup = %d, want 1", got)
		}
	})
}
