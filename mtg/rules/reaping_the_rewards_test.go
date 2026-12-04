package rules

import (
	"testing"

	"github.com/natefinch/council4/mtg/cards/authored"
	"github.com/natefinch/council4/mtg/game"
	"github.com/natefinch/council4/mtg/game/mana"
	"github.com/natefinch/council4/mtg/game/types"
)

// Source review: pinned Oracle corpus SHA-256 6da9ced0e19bd384771ab8f14051cc45a8dc90302082b875fa6e039d2399a1b4;
// Reaping the Rewards, EXO #16, Oracle ID b4177445-46d8-4427-a345-d786c820c3af,
// printing revision 379b0495-8795-4b21-9d0a-dc4e10098de2. Oracle text:
// "Buyback—Sacrifice a land. (You may sacrifice a land in addition to any other
// costs as you cast this spell. If you do, put this card into your hand as it
// resolves.)\nYou gain 2 life." Scryfall confirmed this printing and text on
// 2026-12-04; its rulings URI
// https://api.scryfall.com/cards/379b0495-8795-4b21-9d0a-dc4e10098de2/rulings
// returned an empty list. Official Wizards Magic Comprehensive Rules, effective
// 2026-09-25, read from
// https://media.wizards.com/2026/downloads/MagicCompRules%2020260925.docx
// (local verified copy: .cardwork/MagicCompRules-20260925.docx): 601.2b/f/h and
// 702.27a require announcing and paying the land sacrifice as an additional
// casting cost, then returning the spell to its owner's hand as it resolves
// when buyback was paid.
func TestReapingTheRewardsBuybackSacrificeScenario(t *testing.T) {
	t.Parallel()

	g := game.NewGame([game.NumPlayers]game.PlayerConfig{})
	artifact := addBattlefieldPermanent(g, game.Player1, "Reaping artifact", []types.Card{types.Artifact})
	land := addBattlefieldPermanent(g, game.Player1, "Reaping land", []types.Card{types.Land})
	registry, engine := buybackInteractionRuntime(t)
	cardID, spell := castSupportedBuybackSpell(
		t, g, registry, engine, authored.ReapingTheRewards, nil, []mana.Color{mana.W},
	)
	if !spell.BuybackPaid {
		t.Fatal("Reaping the Rewards did not record its buyback payment")
	}
	if !g.Players[game.Player1].Graveyard.Contains(land.CardInstanceID) ||
		len(g.Battlefield) != 1 || g.Battlefield[0].ObjectID != artifact.ObjectID {
		t.Fatal("buyback did not sacrifice the land as an additional casting cost")
	}
	if g.Players[game.Player1].Life != 40 {
		t.Fatal("Reaping the Rewards changed life before resolving")
	}

	engine.resolveTopOfStack(g, &TurnLog{})

	if g.Players[game.Player1].Life != 42 {
		t.Fatalf("Reaping the Rewards life = %d, want 42", g.Players[game.Player1].Life)
	}
	assertBuybackSpellReturned(t, g, cardID)
}
