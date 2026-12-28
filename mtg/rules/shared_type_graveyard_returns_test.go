package rules

import (
	"testing"

	"github.com/natefinch/council4/mtg/cards"
	"github.com/natefinch/council4/mtg/game"
	"github.com/natefinch/council4/mtg/game/action"
	"github.com/natefinch/council4/mtg/game/id"
	"github.com/natefinch/council4/mtg/game/mana"
	"github.com/natefinch/council4/mtg/game/types"
)

// Source review: pinned Oracle corpus SHA-256
// 6da9ced0e19bd384771ab8f14051cc45a8dc90302082b875fa6e039d2399a1b4,
// Raise the Draugr oracle 8727284f-e9a6-49ea-9fb8-1076883ceecf, printing
// 1a67c196-632c-4c7b-a132-de07d894e634 ({1}{B} Instant), with exact text:
// “Choose one —
//   - Return target creature card from your graveyard to your hand.
//   - Return two target creature cards that share a creature type from your
//     graveyard to your hand.” Retrieved its full WotC rulings response on 2026-12-28
//
// from https://api.scryfall.com/cards/1a67c196-632c-4c7b-a132-de07d894e634/rulings:
// two rulings dated 2021-02-05 say only creature types count (not card types
// or supertypes), and the surviving target can return if it shared a type
// with the departed target as it left.
// Read the current Wizards Comprehensive Rules effective 2026-11-06, linked
// from https://magic.wizards.com/en/rules, at
// https://media.wizards.com/2026/downloads/MagicCompRules%2020261106.txt.
// §§109.2a, 115.1a/2, 205.3b/m, 117.1a, 304.1/2, 400.2/7, 601.2b/c/f-i,
// 608.2b, and 700.2/a/c require choosing the mode before its targets, selecting
// only that mode's targets, casting the instant with priority after paying
// {1}{B}, and rechecking graveyard card targets on resolution; a zone change
// makes a new object, and legal selected targets return to hand before the
// instant goes to its owner's graveyard. Creature types are creature subtypes.
func TestRaiseTheDraugrModes(t *testing.T) {
	t.Run("Raise the Draugr", func(t *testing.T) {
		sharedTypeGraveyardReturnModes(t, "Raise the Draugr", "8727284f-e9a6-49ea-9fb8-1076883ceecf")
	})
}

// Source review: pinned Oracle corpus SHA-256
// 6da9ced0e19bd384771ab8f14051cc45a8dc90302082b875fa6e039d2399a1b4,
// Unbury oracle e2928d3c-b64a-443e-a1c1-fd204bb098ba, printing
// b00766db-4109-4225-a62a-fa12fd526970 ({1}{B} Instant), with exact text:
// “Choose one —
//   - Return target creature card from your graveyard to your hand.
//   - Return two target creature cards that share a creature type from your
//     graveyard to your hand.” Retrieved its full WotC rulings response on 2026-12-28
//
// from https://api.scryfall.com/cards/b00766db-4109-4225-a62a-fa12fd526970/rulings:
// two rulings dated 2025-11-17 say only creature types count (not card types
// or supertypes), and the surviving target can return if it shared a type
// with the departed target as it left.
// Read the current Wizards Comprehensive Rules effective 2026-11-06, linked
// from https://magic.wizards.com/en/rules, at
// https://media.wizards.com/2026/downloads/MagicCompRules%2020261106.txt.
// §§109.2a, 115.1a/2, 205.3b/m, 117.1a, 304.1/2, 400.2/7, 601.2b/c/f-i,
// 608.2b, and 700.2/a/c require choosing the mode before its targets, selecting
// only that mode's targets, casting the instant with priority after paying
// {1}{B}, and rechecking graveyard card targets on resolution; a zone change
// makes a new object, and legal selected targets return to hand before the
// instant goes to its owner's graveyard. Creature types are creature subtypes.
func TestUnburyModes(t *testing.T) {
	t.Run("Unbury", func(t *testing.T) {
		sharedTypeGraveyardReturnModes(t, "Unbury", "e2928d3c-b64a-443e-a1c1-fd204bb098ba")
	})
}

func sharedTypeGraveyardReturnModes(t *testing.T, name, oracleID string) {
	t.Helper()
	registry := cards.NewDefaultRegistry()
	spellDef, err := registry.LookupOracleID(oracleID)
	if err != nil {
		t.Fatalf("exact %s registry lookup failed: %v", name, err)
	}
	if spellDef.Name != name {
		t.Fatalf("exact Oracle ID resolved to %q, want %q", spellDef.Name, name)
	}
	engine := NewEngine(nil)

	for _, scenario := range []struct {
		name       string
		mode       int
		targets    []int
		wantInHand []int
	}{
		{name: "SingleCreature", mode: 0, targets: []int{0}, wantInHand: []int{0}},
		{name: "TwoSharedCreatureTypes", mode: 1, targets: []int{1, 2}, wantInHand: []int{1, 2}},
	} {
		t.Run(scenario.name, func(t *testing.T) {
			g := game.NewGame([game.NumPlayers]game.PlayerConfig{})
			creatureIDs := []id.ID{
				addCardToGraveyard(g, game.Player1, sharedTypeReturnCreature("Goblin", types.Goblin)),
				addCardToGraveyard(g, game.Player1, sharedTypeReturnCreature("First Elf", types.Elf)),
				addCardToGraveyard(g, game.Player1, sharedTypeReturnCreature("Second Elf", types.Elf)),
			}
			targets := make([]game.Target, 0, len(scenario.targets))
			for _, index := range scenario.targets {
				targets = append(targets, currentCardTarget(t, g, creatureIDs[index]))
			}

			spell := addCardToHand(g, game.Player1, spellDef)
			player := g.Players[game.Player1]
			player.ManaPool.Add(mana.B, 1)
			player.ManaPool.Add(mana.C, 1)
			setMainPhasePriority(g, game.Player2)
			g.Turn.PriorityPlayer = game.Player1

			cast := action.CastSpell(spell, targets, 0, []int{scenario.mode})
			if !containsAction(engine.legalActions(g, game.Player1), cast) {
				t.Fatalf("%s mode with its target cards was not offered as a legal instant cast", scenario.name)
			}
			if !engine.applyAction(g, game.Player1, cast) {
				t.Fatalf("%s failed to cast", name)
			}
			stackObject, ok := g.Stack.Peek()
			if !ok || len(stackObject.ChosenModes) != 1 || stackObject.ChosenModes[0] != scenario.mode {
				t.Fatalf("stack object has modes %v; want only mode %d", stackObject.ChosenModes, scenario.mode)
			}
			if player.ManaPool.Total() != 0 || player.Hand.Contains(spell) {
				t.Fatal("casting did not pay {1}{B} and move the instant off the hand")
			}
			for _, index := range scenario.targets {
				if !player.Graveyard.Contains(creatureIDs[index]) {
					t.Fatal("target moved before the instant resolved")
				}
			}

			engine.resolveTopOfStack(g, &TurnLog{})
			for index, creatureID := range creatureIDs {
				wantHand := false
				for _, returned := range scenario.wantInHand {
					wantHand = wantHand || returned == index
				}
				if player.Hand.Contains(creatureID) != wantHand || player.Graveyard.Contains(creatureID) == wantHand {
					t.Fatalf("creature %q hand=%v graveyard=%v; want returned=%v",
						g.CardInstances[creatureID].Def.Name, player.Hand.Contains(creatureID), player.Graveyard.Contains(creatureID), wantHand)
				}
			}
			if !player.Graveyard.Contains(spell) {
				t.Fatal("resolved instant did not go to its owner's graveyard")
			}
		})
	}
}

func sharedTypeReturnCreature(name string, subtype types.Sub) *game.CardDef {
	return &game.CardDef{CardFace: game.CardFace{
		Name: name, Types: []types.Card{types.Creature}, Subtypes: []types.Sub{subtype},
	}}
}
