package rules

import (
	"testing"

	"github.com/natefinch/council4/mtg/cards"
	authored "github.com/natefinch/council4/mtg/cards/authored"
	"github.com/natefinch/council4/mtg/game"
	"github.com/natefinch/council4/mtg/game/action"
	"github.com/natefinch/council4/mtg/game/color"
	"github.com/natefinch/council4/mtg/game/mana"
	"github.com/natefinch/council4/mtg/game/types"
)

// Source review: pinned Oracle corpus SHA-256 6da9ced0e19bd384771ab8f14051cc45a8dc90302082b875fa6e039d2399a1b4;
// Esgaroth Garrison, Oracle ID 84597236-2cfc-4654-b126-a8ee252f4d14, printing
// 573f67b0-6ce8-4857-a703-4a5728640736. Pinned corpus and Scryfall JSON
// https://api.scryfall.com/cards/573f67b0-6ce8-4857-a703-4a5728640736 fetched
// 2026-12-24 confirm “Esgaroth Garrison's power is equal to the number of
// creatures you control. / When this creature enters, recruit. (Draw a card,
// then discard a card. If you discarded a nonland card, create a 1/1 white
// Human Soldier creature token.)”; rulings at
// https://api.scryfall.com/cards/573f67b0-6ce8-4857-a703-4a5728640736/rulings
// returned two WotC rulings dated 2026-06-29: recruit resolves without player
// actions between its instructions, and the power ability functions in every
// zone and counts Esgaroth itself while it is a creature on the battlefield.
// Official WotC Comprehensive Rules, effective 2026-11-06, TXT
// https://media.wizards.com/2026/downloads/MagicCompRules%2020261106.txt
// (local copy .cardwork/MagicCompRules-20261106.txt), read 109.5, 121.2,
// 208.2a, 601.2f, 603.2-3, 603.6a, 604.3a, 608.2c, 613.4a, and 701.70a.
// They require owner-relative “you” when the library card has no controller,
// characteristic-defining power to function in all zones and layer 7a, exact
// mana payment, a self-entry trigger resolved in text order (draw then discard),
// and a Soldier token only after discarding a nonland card.
// Source review: pinned Oracle corpus SHA-256 6da9ced0e19bd384771ab8f14051cc45a8dc90302082b875fa6e039d2399a1b4;
// Long Lake Nuisance, Oracle ID a833fdf1-db0c-4846-8452-d3b2059c2355, printing
// cd5af94d-6321-4834-8e5f-e5d0261b3ef3. Scryfall JSON
// https://api.scryfall.com/cards/cd5af94d-6321-4834-8e5f-e5d0261b3ef3 fetched
// 2026-12-23 confirms “Flying / When this creature enters, recruit. (Draw a
// card, then discard a card. If you discarded a nonland card, create a 1/1
// white Human Soldier creature token.)”; rulings at
// https://api.scryfall.com/cards/cd5af94d-6321-4834-8e5f-e5d0261b3ef3/rulings
// returned one WotC ruling dated 2026-06-29: recruitment has no actions during
// resolution. Official WotC Comprehensive Rules, effective 2026-11-06, PDF
// https://media.wizards.com/2026/downloads/MagicCompRules%2020261106.pdf
// (verified local copy .cardwork/MagicCompRules-20261106.pdf), read 603.2-3,
// 603.6a, 608.2c, 121.2, 701.70a, and 702.9b. They require a self-entry
// trigger, sequential recruit resolution with its conditional Soldier token,
// and flying's restriction on blockers.
//
// Source review: pinned Oracle corpus SHA-256 6da9ced0e19bd384771ab8f14051cc45a8dc90302082b875fa6e039d2399a1b4;
// Patient Instructor, Oracle ID bddd7e99-ec74-4ca6-9137-155b85695a95, printing
// e4800508-8bb9-41bb-8712-b55fba7a80a5. Scryfall JSON
// https://api.scryfall.com/cards/e4800508-8bb9-41bb-8712-b55fba7a80a5 fetched
// 2026-12-23 confirms “Vigilance / When this creature enters, recruit. (Draw a
// card, then discard a card. If you discarded a nonland card, create a 1/1
// white Human Soldier creature token.)”; rulings at
// https://api.scryfall.com/cards/e4800508-8bb9-41bb-8712-b55fba7a80a5/rulings
// returned one WotC ruling dated 2026-06-29: recruitment has no actions during
// resolution. Official WotC Comprehensive Rules, effective 2026-11-06, PDF
// https://media.wizards.com/2026/downloads/MagicCompRules%2020261106.pdf
// (verified local copy .cardwork/MagicCompRules-20261106.pdf), read 603.2-3,
// 603.6a, 608.2c, 121.2, 701.70a, and 702.20b. They require a self-entry
// trigger, sequential recruit resolution with its conditional Soldier token,
// and vigilance's rule that attacking does not tap the creature.
func TestRecruitETBCardsOwnText(t *testing.T) {
	tests := []struct {
		name                string
		oracleID            string
		color               mana.Color
		generic             int
		drawnCardType       types.Card
		wantToken           bool
		wantFlying          bool
		wantVigilance       bool
		powerOnEntry        int
		toughness           int
		creaturesBeforeCast int
	}{
		{
			name:                "Esgaroth Garrison",
			oracleID:            "84597236-2cfc-4654-b126-a8ee252f4d14",
			color:               mana.W,
			generic:             4,
			drawnCardType:       types.Sorcery,
			wantToken:           true,
			powerOnEntry:        5,
			toughness:           5,
			creaturesBeforeCast: 4,
		},
		{
			name:          "Long Lake Nuisance",
			oracleID:      "a833fdf1-db0c-4846-8452-d3b2059c2355",
			color:         mana.U,
			generic:       3,
			drawnCardType: types.Land,
			wantFlying:    true,
			powerOnEntry:  3,
			toughness:     1,
		},
		{
			name:          "Patient Instructor",
			oracleID:      "bddd7e99-ec74-4ca6-9137-155b85695a95",
			color:         mana.W,
			generic:       2,
			drawnCardType: types.Sorcery,
			wantToken:     true,
			wantVigilance: true,
			powerOnEntry:  2,
			toughness:     2,
		},
	}

	registry := cards.NewDefaultRegistry()
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			def, err := registry.LookupOracleID(test.oracleID)
			if err != nil {
				t.Fatalf("default-registry lookup for %s failed: %v", test.name, err)
			}
			if def.Name != test.name {
				t.Fatalf("Oracle ID %s resolved to %q, want %q", test.oracleID, def.Name, test.name)
			}

			g := game.NewGame([game.NumPlayers]game.PlayerConfig{})
			for range test.creaturesBeforeCast {
				addCreaturePermanent(g, game.Player1)
			}
			engine := NewEngine(nil)
			drawnCardID := addCardToLibrary(g, game.Player1, &game.CardDef{CardFace: game.CardFace{
				Name:  "Recruit test card",
				Types: []types.Card{test.drawnCardType},
			}})
			cardID := addCardToHand(g, game.Player1, def)
			g.Players[game.Player1].ManaPool.Add(test.color, 1)
			g.Players[game.Player1].ManaPool.Add(mana.C, test.generic)

			setMainPhasePriority(g, game.Player1)
			if !engine.applyAction(g, game.Player1, action.CastSpell(cardID, nil, 0, nil)) {
				t.Fatalf("casting %s with its printed cost failed", test.name)
			}
			engine.resolveTopOfStackWithChoices(g, simPassPolicies(), &TurnLog{})
			permanent := classTestPermanentForCard(g, g.CardInstances[cardID])
			if permanent == nil {
				t.Fatalf("%s did not enter the battlefield", test.name)
			}
			if got := g.Players[game.Player1].ManaPool.Total(); got != 0 {
				t.Fatalf("casting %s left %d mana, want exact payment", test.name, got)
			}
			if test.powerOnEntry != 0 {
				if got := effectivePower(g, permanent); got != test.powerOnEntry {
					t.Fatalf("%s power on entry = %d, want %d", test.name, got, test.powerOnEntry)
				}
			}
			if got := effectiveToughnessMust(t, g, permanent); got != test.toughness {
				t.Fatalf("%s toughness = %d, want %d", test.name, got, test.toughness)
			}
			view := findPermanentView(t, observe(g, game.Player1), permanent.ObjectID)
			if test.wantFlying && !view.HasKeyword(game.Flying) {
				t.Fatalf("%s did not have flying on the battlefield", test.name)
			}
			if test.wantVigilance && !view.HasKeyword(game.Vigilance) {
				t.Fatalf("%s did not have vigilance on the battlefield", test.name)
			}

			if !engine.putTriggeredAbilitiesOnStackWithChoices(g, simPassPolicies(), &TurnLog{}) {
				t.Fatalf("%s did not trigger when it entered", test.name)
			}
			if g.Stack.Size() != 1 {
				t.Fatalf("%s entry left %d stack objects before recruit resolution, want one", test.name, g.Stack.Size())
			}
			engine.resolveTopOfStackWithChoices(g, simPassPolicies(), &TurnLog{})

			if g.Players[game.Player1].Library.Size() != 0 ||
				g.Players[game.Player1].Hand.Size() != 0 ||
				!g.Players[game.Player1].Graveyard.Contains(drawnCardID) {
				t.Fatalf("%s recruit did not draw then discard the top card", test.name)
			}
			wantTokens := 0
			if test.wantToken {
				wantTokens = 1
			}
			if got := countTokenNamed(g, "Human Soldier", game.Player1); got != wantTokens {
				t.Fatalf("%s created %d Human Soldier tokens, want %d", test.name, got, wantTokens)
			}
			if test.wantToken {
				tokenColors := []color.Color(nil)
				var soldier *game.Permanent
				for _, candidate := range g.Battlefield {
					if candidate.Token && permanentEffectiveName(g, candidate) == "Human Soldier" {
						soldier = candidate
						tokenColors = permanentEffectiveColors(g, candidate)
						break
					}
				}
				if soldier == nil ||
					!permanentHasType(g, soldier, types.Creature) ||
					!permanentHasSubtype(g, soldier, types.Human) ||
					!permanentHasSubtype(g, soldier, types.Soldier) ||
					len(tokenColors) != 1 || tokenColors[0] != color.White ||
					effectivePower(g, soldier) != 1 ||
					effectiveToughnessMust(t, g, soldier) != 1 {
					t.Fatalf("%s did not create a 1/1 white Human Soldier", test.name)
				}
			}
		})
	}
}

func TestEsgarothGarrisonCDAInLibraryProbe(t *testing.T) {
	g := game.NewGame([game.NumPlayers]game.PlayerConfig{})
	const owner = game.Player2
	cardID := addCardToLibrary(g, owner, authored.EsgarothGarrison.New())
	card := g.CardInstances[cardID]
	addCreaturePermanent(g, game.Player1)
	if power, ok := cardPower(g, card); !ok || power != 0 {
		t.Fatalf("Esgaroth Garrison power with no creatures controlled = %d (defined=%v), want known zero", power, ok)
	}
	for range 5 {
		addCreaturePermanent(g, owner)
	}
	if power, ok := cardPower(g, card); !ok || power != 5 {
		t.Fatalf("Esgaroth Garrison power in its owner's library = %d (defined=%v), want creature count 5", power, ok)
	}
	if toughness, ok := cardToughness(g, card); !ok || toughness != 5 {
		t.Fatalf("Esgaroth Garrison toughness in its owner's library = %d (defined=%v), want printed 5", toughness, ok)
	}
}
