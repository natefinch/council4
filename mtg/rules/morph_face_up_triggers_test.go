package rules

import (
	"testing"

	"github.com/natefinch/council4/mtg/game"
	"github.com/natefinch/council4/mtg/game/counter"
	"github.com/natefinch/council4/mtg/game/mana"
	"github.com/natefinch/council4/mtg/game/types"
)

func TestMorphFaceUpTriggers(t *testing.T) {
	t.Run("Ainok Survivalist", func(t *testing.T) {
		// Source review: pinned Oracle corpus SHA-256
		// 6da9ced0e19bd384771ab8f14051cc45a8dc90302082b875fa6e039d2399a1b4,
		// Oracle ID 7a5dae5f-29ab-4996-b236-c754de8769bc, printing
		// 0f4b5b18-569f-4f61-ad2f-966ba4fbabdc. Oracle text: “Megamorph
		// {1}{G} (You may cast this card face down as a 2/2 creature for
		// {3}. Turn it face up any time for its megamorph cost and put a
		// +1/+1 counter on it.) / When this creature is turned face up,
		// destroy target artifact or enchantment an opponent controls.”
		// Scryfall rulings URL
		// https://api.scryfall.com/cards/0f4b5b18-569f-4f61-ad2f-966ba4fbabdc/rulings
		// retrieved 2026-12-26 returned three WotC rulings dated 2015-02-25:
		// turning a face-down megamorph creature face up and putting its
		// counter on it is a special action; a different turn-up method adds
		// no counter; megamorph is a morph variant. Official Wizards
		// Comprehensive Rules effective November 6, 2026,
		// https://media.wizards.com/2026/downloads/MagicCompRules%2020261106.txt,
		// read 115.1, 116.2b, 601.2c, 603.2c, 603.3d, 608.2b, 701.8a,
		// 702.37b/e and 708.8/11. These require target choice as the trigger
		// is put on the stack, rechecking legality on resolution, destroying
		// only the chosen legal opposing permanent, and applying megamorph's
		// counter while the special action turns the permanent face up.
		g, engine, ainok := castAuthoredMegamorphFaceDown(t,
			"7a5dae5f-29ab-4996-b236-c754de8769bc", "Ainok Survivalist")
		opponentArtifact := addCombatPermanent(g, game.Player2, &game.CardDef{
			CardFace: game.CardFace{
				Name:  "Opponent's Artifact",
				Types: []types.Card{types.Artifact},
			},
		})
		ownEnchantment := addCombatPermanent(g, game.Player1, &game.CardDef{
			CardFace: game.CardFace{
				Name:  "Own Enchantment",
				Types: []types.Card{types.Enchantment},
			},
		})

		g.Players[game.Player1].ManaPool.Add(mana.C, 1)
		g.Players[game.Player1].ManaPool.Add(mana.G, 1)
		if !engine.applyAction(g, game.Player1, actionBuild.turnFaceUp(ainok.ObjectID)) {
			t.Fatal("could not pay Ainok Survivalist's {1}{G} megamorph cost")
		}
		if got := g.Players[game.Player1].ManaPool.Total(); got != 0 {
			t.Fatalf("mana after turning Ainok Survivalist face up = %d, want 0", got)
		}
		if got := ainok.Counters.Get(counter.PlusOnePlusOne); got != 1 {
			t.Fatalf("Ainok Survivalist +1/+1 counters after megamorph = %d, want 1", got)
		}
		if !hasEvent(g, game.EventPermanentTurnedFaceUp) {
			t.Fatal("turning Ainok Survivalist face up did not emit its trigger event")
		}

		resolveMegamorphTriggers(t, g, engine, simPassPolicies())
		if _, ok := permanentByObjectID(g, opponentArtifact.ObjectID); ok {
			t.Fatal("Ainok Survivalist's face-up trigger did not destroy the opponent's artifact")
		}
		if _, ok := permanentByObjectID(g, ownEnchantment.ObjectID); !ok {
			t.Fatal("Ainok Survivalist's face-up trigger destroyed its controller's enchantment")
		}
	})
}
