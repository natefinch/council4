package rules

import (
	"testing"

	"github.com/natefinch/council4/mtg/cards/authored"
	"github.com/natefinch/council4/mtg/game"
	"github.com/natefinch/council4/mtg/game/color"
	"github.com/natefinch/council4/mtg/game/mana"
	"github.com/natefinch/council4/mtg/game/types"
)

// Source review: pinned Oracle corpus SHA-256 6da9ced0e19bd384771ab8f14051cc45a8dc90302082b875fa6e039d2399a1b4;
// Pegasus Stampede, TPR #24, Oracle ID 16b4a48a-fec2-433c-948d-e0b16c961172,
// printing revision 7418d65f-1017-4f98-b039-db4228769454, mana cost {1}{W}.
// Oracle text: "Buyback—Sacrifice a land. (You may sacrifice a land in addition
// to any other costs as you cast this spell. If you do, put this card into your
// hand as it resolves.)\nCreate a 1/1 white Pegasus creature token with flying."
// Scryfall confirmed this printing on 2026-12-04; rulings URI
// https://api.scryfall.com/cards/7418d65f-1017-4f98-b039-db4228769454/rulings
// returned an empty list. Official Wizards Comprehensive Rules effective
// 2026-09-25, read from
// https://media.wizards.com/2026/downloads/MagicCompRules%2020260925.txt
// (verified local copy .cardwork/MagicCompRules-20260925.txt, SHA-256
// 8d860e451f20f38865b725b42d82feb714c725373dd8f3b32b8652b3eeb070ca):
// 601.2b/f/h and 702.27a require announcing and paying the land sacrifice as an
// additional casting cost, then returning the spell to its owner's hand on
// resolution; 111.2-5 define token ownership/controller, characteristics, name
// and entry restrictions.
func TestPegasusStampedeBuybackSacrificeScenario(t *testing.T) {
	t.Parallel()

	g := game.NewGame([game.NumPlayers]game.PlayerConfig{})
	artifact := addBattlefieldPermanent(g, game.Player1, "Pegasus Stampede artifact", []types.Card{types.Artifact})
	land := addBattlefieldPermanent(g, game.Player1, "Pegasus Stampede land", []types.Card{types.Land})
	registry, engine := buybackInteractionRuntime(t)
	cardID, spell := castSupportedBuybackSpell(
		t, g, registry, engine, authored.PegasusStampede, nil,
		[]mana.Color{mana.W, mana.C},
	)
	if !spell.BuybackPaid {
		t.Fatal("Pegasus Stampede did not record its buyback payment")
	}
	if !g.Players[game.Player1].Graveyard.Contains(land.CardInstanceID) ||
		len(g.Battlefield) != 1 || g.Battlefield[0].ObjectID != artifact.ObjectID {
		t.Fatal("buyback did not sacrifice the land as an additional casting cost")
	}

	engine.resolveTopOfStack(g, &TurnLog{})

	assertBuybackSpellReturned(t, g, cardID)
	pegasusCount := 0
	for _, permanent := range g.Battlefield {
		if !permanent.Token || permanent.TokenDef == nil || permanent.TokenDef.Name != "Pegasus Token" {
			continue
		}
		pegasusCount++
		token := permanent.TokenDef
		hasFlying := false
		for i := range token.StaticAbilities {
			hasFlying = hasFlying || game.BodyHasKeyword(&token.StaticAbilities[i], game.Flying)
		}
		if permanent.Controller != game.Player1 || permanent.Owner != game.Player1 ||
			permanent.Tapped || len(token.Types) != 1 || token.Types[0] != types.Creature ||
			len(token.Subtypes) != 1 || token.Subtypes[0] != types.Pegasus ||
			len(token.Colors) != 1 || token.Colors[0] != color.White ||
			!token.Power.Exists || token.Power.Val.Value != 1 ||
			!token.Toughness.Exists || token.Toughness.Val.Value != 1 || !hasFlying {
			t.Fatalf("wrong Pegasus token controller or characteristics: %+v / %+v", permanent, token)
		}
	}
	if pegasusCount != 1 {
		t.Fatalf("Pegasus Stampede created %d Pegasus tokens, want one", pegasusCount)
	}
}
