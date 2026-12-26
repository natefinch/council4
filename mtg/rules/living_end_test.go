package rules

import (
	"testing"

	"github.com/natefinch/council4/mtg/game"
	"github.com/natefinch/council4/mtg/game/id"
	"github.com/natefinch/council4/mtg/game/mana"
	"github.com/natefinch/council4/mtg/game/types"
	"github.com/natefinch/council4/mtg/game/zone"
)

func TestLivingEndSuspendsAndExchangesCreatures(t *testing.T) {
	t.Run("Living_End", func(t *testing.T) {
		// Source review: pinned Oracle corpus SHA-256
		// 6da9ced0e19bd384771ab8f14051cc45a8dc90302082b875fa6e039d2399a1b4;
		// Living End Oracle ID 3939fbe0-3be4-41ef-828d-c93f2cb33b4f, printing
		// revision b1eede29-17a4-437f-a5c2-e24cccbc6a33. The pinned face is a
		// black Sorcery with no mana cost: "Suspend 3—{2}{B}{B}\nEach player
		// exiles all creature cards from their graveyard, then sacrifices all
		// creatures they control, then puts all cards they exiled this way onto
		// the battlefield."
		// The current Scryfall rulings response was retrieved 2026-12-26 from
		// https://api.scryfall.com/cards/b1eede29-17a4-437f-a5c2-e24cccbc6a33/rulings
		// (HTTP 200, 18 WotC rulings). The 2024-02-02 rulings describe suspend's
		// no-stack hand action, upkeep counter removal, and optional free cast
		// when the last counter is removed. The 2021-03-19 rulings confirm each
		// player's graveyard creatures are exiled together, then all creatures
		// are sacrificed together, then only cards exiled in the first step
		// return together; creatures exiled instead of being sacrificed aren't
		// returned.
		// Current official WotC Comprehensive Rules, effective 2026-11-06 and
		// linked from https://magic.wizards.com/en/rules:
		// https://media.wizards.com/2026/downloads/MagicCompRules%2020261106.txt
		// (SHA-256 524f5195a1e5f54bb13c735edf399ac717a4458e2713f398d1a3e6877186b829).
		// Read 116.2f, 601.2b/f-h, 608.2c/e/f/g, and 702.62a-d: suspend pays
		// {2}{B}{B} to exile the card with three time counters without using the
		// stack; its last-counter trigger may cast it from exile without paying
		// its mana cost, and each of the spell's successive all-player actions
		// is processed simultaneously.
		players := []game.PlayerID{
			game.Player1, game.Player2, game.Player3, game.Player4,
		}
		graveCreatures := make(map[game.PlayerID]id.ID, len(players))
		fieldCreatures := make(map[game.PlayerID]id.ID, len(players))
		var graveNoncreature id.ID
		setup := func(g *game.Game) {
			for _, player := range players {
				graveCreatures[player] = addCardToGraveyard(g, player, &game.CardDef{
					CardFace: game.CardFace{
						Name:  "Living End graveyard creature",
						Types: []types.Card{types.Creature},
					},
				})
				field := addCombatPermanent(g, player, &game.CardDef{
					CardFace: game.CardFace{
						Name:  "Living End battlefield creature",
						Types: []types.Card{types.Creature},
					},
				})
				fieldCreatures[player] = field.CardInstanceID
			}
			graveNoncreature = addCardToGraveyard(g, game.Player1, &game.CardDef{
				CardFace: game.CardFace{
					Name:  "Living End graveyard artifact",
					Types: []types.Card{types.Artifact},
				},
			})
		}

		g, engine, spellID, spell := suspendFamilyCastWithSetup(
			t, "Living End", "3939fbe0-3be4-41ef-828d-c93f2cb33b4f", 3,
			[]mana.Color{mana.C, mana.C, mana.B, mana.B}, nil, setup,
		)
		if !spell.Suspend || spell.SourceZone != zone.Exile || spell.ManaSpentToCast != 0 {
			t.Fatalf("Living End suspend cast = %+v; want free cast from exile", spell)
		}
		engine.resolveTopOfStack(g, &TurnLog{})

		for _, player := range players {
			graveCreature := graveCreatures[player]
			if !battlefieldContainsCard(g, graveCreature) ||
				g.Players[player].Graveyard.Contains(graveCreature) ||
				g.Players[player].Exile.Contains(graveCreature) {
				t.Errorf("player %v's graveyard creature was not returned from exile to the battlefield", player)
			}
			fieldCreature := fieldCreatures[player]
			if battlefieldContainsCard(g, fieldCreature) ||
				!g.Players[player].Graveyard.Contains(fieldCreature) {
				t.Errorf("player %v's battlefield creature was not sacrificed", player)
			}
		}
		if !g.Players[game.Player1].Graveyard.Contains(graveNoncreature) {
			t.Error("Living End disturbed a noncreature card in a graveyard")
		}
		if !g.Players[game.Player1].Graveyard.Contains(spellID) {
			t.Error("resolved Living End did not go to its owner's graveyard")
		}
	})
}
