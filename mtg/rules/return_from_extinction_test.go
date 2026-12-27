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
// Return from Extinction oracle 3937a96c-3be1-465d-98b6-1db67d2215e6,
// MH1 #104 printing c6db664e-f0c4-4e60-add7-89b9f210cbc7 ({1}{B} Sorcery):
// “Choose one — Return target creature card from your graveyard to your hand;
// or return two target creature cards that share a creature type from your
// graveyard to your hand.” The pinned face matches this text exactly.
// Retrieved the full WotC rulings response on 2026-12-27 from
// https://api.scryfall.com/cards/c6db664e-f0c4-4e60-add7-89b9f210cbc7/rulings:
// both rulings are dated 2019-06-14. They specify that only a shared creature
// subtype counts (not a card type or supertype), and that a surviving target
// can return when its partner left only if it shared a creature subtype with
// that partner as it left.
// Read the current Wizards Comprehensive Rules effective 2026-11-06, linked
// from https://magic.wizards.com/en/rules at
// https://media.wizards.com/2026/downloads/MagicCompRules%2020261106.txt.
// §§109.2a, 115.1a/3, 205.3m, 307.1, 400.2/3, 601.2b/c/f/h/i, 608.2b/h, and
// 700.2a/c require that the mode is chosen before its targets, target
// requirements and sorcery timing are enforced, the spell is paid for before
// becoming cast, and only still-legal target cards are moved on resolution;
// creature types are subtypes.
func TestReturnFromExtinctionModes(t *testing.T) {
	t.Run("Return from Extinction", func(t *testing.T) {
		registry := cards.NewDefaultRegistry()
		spellDef, err := registry.LookupOracleID("3937a96c-3be1-465d-98b6-1db67d2215e6")
		if err != nil {
			t.Fatalf("exact Return from Extinction registry lookup failed: %v", err)
		}
		if spellDef.Name != "Return from Extinction" {
			t.Fatalf("exact Oracle ID resolved to %q", spellDef.Name)
		}
		engine := NewEngine(nil)

		for _, test := range []struct {
			name       string
			mode       int
			targets    []int
			wantInHand []int
		}{
			{name: "SingleCardMode", mode: 0, targets: []int{0}, wantInHand: []int{0}},
			{name: "TwoSharedCreatureTypesMode", mode: 1, targets: []int{1, 2}, wantInHand: []int{1, 2}},
		} {
			t.Run(test.name, func(t *testing.T) {
				g := game.NewGame([game.NumPlayers]game.PlayerConfig{})
				goblin := addCardToGraveyard(g, game.Player1, returnFromExtinctionCreature("Goblin", types.Goblin))
				firstElf := addCardToGraveyard(g, game.Player1, returnFromExtinctionCreature("First Elf", types.Elf))
				secondElf := addCardToGraveyard(g, game.Player1, returnFromExtinctionCreature("Second Elf", types.Elf))
				creatureIDs := []id.ID{goblin, firstElf, secondElf}
				var targets []game.Target
				for _, index := range test.targets {
					targets = append(targets, currentCardTarget(t, g, creatureIDs[index]))
				}

				spell := addCardToHand(g, game.Player1, spellDef)
				player := g.Players[game.Player1]
				player.ManaPool.Add(mana.B, 1)
				player.ManaPool.Add(mana.R, 1)
				setMainPhasePriority(g, game.Player1)

				cast := action.CastSpell(spell, targets, 0, []int{test.mode})
				if !containsAction(engine.legalActions(g, game.Player1), cast) {
					t.Fatal("the selected mode and its target cards were not offered as a legal cast")
				}
				if !engine.applyAction(g, game.Player1, cast) {
					t.Fatal("Return from Extinction failed to cast")
				}
				stackObject, ok := g.Stack.Peek()
				if !ok || len(stackObject.ChosenModes) != 1 || stackObject.ChosenModes[0] != test.mode {
					t.Fatalf("stack object has modes %v; want only mode %d", stackObject.ChosenModes, test.mode)
				}
				if player.ManaPool.Total() != 0 || player.Hand.Contains(spell) {
					t.Fatal("casting did not pay {1}{B} and move the sorcery off the hand")
				}
				for _, index := range test.targets {
					if !player.Graveyard.Contains(creatureIDs[index]) {
						t.Fatal("target moved before the spell resolved")
					}
				}

				engine.resolveTopOfStack(g, &TurnLog{})
				for index, creatureID := range creatureIDs {
					wantHand := false
					for _, returned := range test.wantInHand {
						wantHand = wantHand || returned == index
					}
					if player.Hand.Contains(creatureID) != wantHand || player.Graveyard.Contains(creatureID) == wantHand {
						t.Fatalf("creature %q hand=%v graveyard=%v; want returned=%v",
							g.CardInstances[creatureID].Def.Name, player.Hand.Contains(creatureID), player.Graveyard.Contains(creatureID), wantHand)
					}
				}
				if !player.Graveyard.Contains(spell) {
					t.Fatal("resolved sorcery did not go to its graveyard")
				}
			})
		}
	})
}

func returnFromExtinctionCreature(name string, subtype types.Sub) *game.CardDef {
	return &game.CardDef{CardFace: game.CardFace{
		Name: name, Types: []types.Card{types.Creature}, Subtypes: []types.Sub{subtype},
	}}
}
