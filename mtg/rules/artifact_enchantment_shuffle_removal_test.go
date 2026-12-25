package rules

import (
	"testing"

	"github.com/natefinch/council4/mtg/cards"
	"github.com/natefinch/council4/mtg/game"
	"github.com/natefinch/council4/mtg/game/action"
	"github.com/natefinch/council4/mtg/game/mana"
	"github.com/natefinch/council4/mtg/game/types"
)

func TestArtifactEnchantmentShuffleRemoval(t *testing.T) {
	t.Run("Deglamer", func(t *testing.T) {
		// Source review: pinned corpus SHA-256
		// 6da9ced0e19bd384771ab8f14051cc45a8dc90302082b875fa6e039d2399a1b4;
		// Deglamer Oracle ID 049d2e18-8fa9-44d9-8618-f675592cb624, printing revision
		// 985b43aa-58f0-42fc-9ef0-a7925727d58f: "{1}{G} Instant — Choose target
		// artifact or enchantment. Its owner shuffles it into their library."
		// Scryfall rulings URL
		// https://api.scryfall.com/cards/985b43aa-58f0-42fc-9ef0-a7925727d58f/rulings
		// returned {"object":"list","has_more":false,"data":[]} on 2026-12-25.
		// Official Comprehensive Rules effective November 6, 2026, verified against
		// the run pin SHA-256 524f5195a1e5f54bb13c735edf399ac717a4458e2713f398d1a3e6877186b829:
		// https://media.wizards.com/2026/downloads/MagicCompRules%2020261106.txt
		// (retained at .cardwork/MagicCompRules-20261106.txt). Read 108.3 for card
		// ownership; 115.1a/2 for instant targets and permanent legality; 304.1 for
		// instant timing; 400.7 for zone-change identity; 601.2a-i for casting,
		// target choice and paying {1}{G}; 608.2b for resolution-time target legality;
		// and 701.24a/c for randomizing the owner's library and shuffling a specified
		// object into it.
		playArtifactEnchantmentShuffleRemoval(t,
			"049d2e18-8fa9-44d9-8618-f675592cb624",
			"Deglamer",
			types.Artifact,
		)
	})
	t.Run("Unravel the Aether", func(t *testing.T) {
		// Source review: pinned corpus SHA-256
		// 6da9ced0e19bd384771ab8f14051cc45a8dc90302082b875fa6e039d2399a1b4;
		// Unravel the Aether Oracle ID 128e0bd1-ed1d-4f53-8dae-83ee95f6fa2a, printing
		// revision 5584c26f-62ac-4d0b-9142-5159f2a05734: "{1}{G} Instant — Choose
		// target artifact or enchantment. Its owner shuffles it into their library."
		// Scryfall rulings URL
		// https://api.scryfall.com/cards/5584c26f-62ac-4d0b-9142-5159f2a05734/rulings
		// returned two WotC rulings dated 2014-02-01 on 2026-12-25: an illegal target
		// on resolution means the spell does not resolve and no library is shuffled;
		// if the target is a token, it is shuffled into its owner's library and then
		// ceases to exist (the library is still shuffled).
		// Official Comprehensive Rules effective November 6, 2026, verified against
		// the run pin SHA-256 524f5195a1e5f54bb13c735edf399ac717a4458e2713f398d1a3e6877186b829:
		// https://media.wizards.com/2026/downloads/MagicCompRules%2020261106.txt
		// (retained at .cardwork/MagicCompRules-20261106.txt). Read 108.3 for card
		// ownership; 115.1a/2 for instant targets and permanent legality; 304.1 for
		// instant timing; 400.7 for zone-change identity; 601.2a-i for casting,
		// target choice and paying {1}{G}; 608.2b for resolution-time target legality;
		// 111.8 and 704.5d for a token's zone-change and cease-to-exist behavior; and
		// 701.24a/c for randomizing the owner's library and shuffling a specified
		// object into it.
		playArtifactEnchantmentShuffleRemoval(t,
			"128e0bd1-ed1d-4f53-8dae-83ee95f6fa2a",
			"Unravel the Aether",
			types.Enchantment,
		)
	})
}

func playArtifactEnchantmentShuffleRemoval(t *testing.T, oracleID, name string, targetType types.Card) {
	t.Helper()

	registry := cards.NewDefaultRegistry()
	def, err := registry.LookupOracleID(oracleID)
	if err != nil {
		t.Fatalf("lookup %s by Oracle ID: %v", name, err)
	}
	if def.Name != name {
		t.Fatalf("Oracle ID resolved to %q, want %q", def.Name, name)
	}

	g := game.NewGame([game.NumPlayers]game.PlayerConfig{})
	engine := NewEngineWithPrograms(nil, registry.Programs())
	spellID := addCardToHand(g, game.Player1, def)
	target := addNamedTypedPermanent(g, game.Player2, name+" target", targetType)
	target.Owner = game.Player3
	g.CardInstances[target.CardInstanceID].Owner = game.Player3
	ownerLibraryCard := addCardToLibrary(g, game.Player3, &game.CardDef{
		CardFace: game.CardFace{Name: "Owner library card"},
	})
	controllerLibraryCard := addCardToLibrary(g, game.Player2, &game.CardDef{
		CardFace: game.CardFace{Name: "Controller library card"},
	})

	g.Players[game.Player1].ManaPool.Add(mana.G, 1)
	g.Players[game.Player1].ManaPool.Add(mana.C, 1)
	setMainPhasePriority(g, game.Player1)
	if !engine.applyAction(g, game.Player1, action.CastSpell(
		spellID,
		[]game.Target{game.PermanentTarget(target.ObjectID)},
		0,
		nil,
	)) {
		t.Fatalf("%s could not be cast targeting the %s", name, targetType)
	}
	stacked, ok := g.Stack.Peek()
	if !ok || stacked.ManaSpentToCast != 2 || len(stacked.Targets) != 1 ||
		stacked.Targets[0].PermanentID != target.ObjectID ||
		!g.Players[game.Player1].ManaPool.IsEmpty() {
		t.Fatalf("%s did not pay {1}{G} and retain its selected target: %+v", name, stacked)
	}

	engine.resolveTopOfStack(g, &TurnLog{})
	if _, ok := permanentByObjectID(g, target.ObjectID); ok {
		t.Fatalf("%s left its target on the battlefield", name)
	}
	if !g.Players[game.Player3].Library.Contains(target.CardInstanceID) ||
		!g.Players[game.Player3].Library.Contains(ownerLibraryCard) ||
		g.Players[game.Player2].Library.Contains(target.CardInstanceID) ||
		!g.Players[game.Player2].Library.Contains(controllerLibraryCard) {
		t.Fatalf("%s did not shuffle the target into its owner's library", name)
	}
	if !g.Players[game.Player1].Graveyard.Contains(spellID) {
		t.Fatalf("%s did not finish in its caster's graveyard", name)
	}
}
