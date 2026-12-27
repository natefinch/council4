package rules

import (
	"testing"

	"github.com/natefinch/council4/mtg/cards"
	"github.com/natefinch/council4/mtg/game"
	"github.com/natefinch/council4/mtg/game/action"
	"github.com/natefinch/council4/mtg/game/mana"
	"github.com/natefinch/council4/mtg/game/zone"
)

// Source review: pinned corpus SHA-256
// 6da9ced0e19bd384771ab8f14051cc45a8dc90302082b875fa6e039d2399a1b4.
// Embolden Oracle ID 9904873c-7669-4485-b380-f28ff529b45c, printing
// 36848fb0-4070-40cf-b24a-2e8f47c5ebc3: {2}{W}, Instant; exact Oracle text
// "Prevent the next 4 damage that would be dealt this turn to any number of
// targets, divided as you choose. Flashback {1}{W} (You may cast this card
// from your graveyard for its flashback cost. Then exile it.)" Its exact
// printing and six WotC rulings were rechecked on 2026-12-27 at
// https://api.scryfall.com/cards/36848fb0-4070-40cf-b24a-2e8f47c5ebc3 and
// https://api.scryfall.com/cards/36848fb0-4070-40cf-b24a-2e8f47c5ebc3/rulings.
// The rulings establish flashback's alternative cost and exile whenever the
// spell leaves the stack, including countered spells.
//
// Source review: pinned corpus SHA-256
// 6da9ced0e19bd384771ab8f14051cc45a8dc90302082b875fa6e039d2399a1b4.
// Remedy Oracle ID c644f190-63e5-4496-8612-bbe7be91afc9, printing
// 9700fe0e-bf71-463b-ad7b-34831c7f9e99: {1}{W}, Instant; exact Oracle text
// "Prevent the next 5 damage that would be dealt this turn to any number of
// targets, divided as you choose." Its exact printing and four WotC rulings
// were rechecked on 2026-12-27 at
// https://api.scryfall.com/cards/9700fe0e-bf71-463b-ad7b-34831c7f9e99 and
// https://api.scryfall.com/cards/9700fe0e-bf71-463b-ad7b-34831c7f9e99/rulings.
// They establish announcing positive shares while casting, losing rather than
// redistributing a now-illegal target's share, and the damaged player/controller
// choosing among simultaneous sources and applicable prevention effects.
//
// Comprehensive Rules: official Wizards index https://magic.wizards.com/en/rules
// linked the current document effective November 6, 2026:
// https://media.wizards.com/2026/downloads/MagicCompRules%2020261106.txt
// (SHA-256 524f5195a1e5f54bb13c735edf399ac717a4458e2713f398d1a3e6877186b829).
// Read 115.1a, 115.4, 115.6, 601.2c-d/f-h, 608.2b, 611.2a, 514.2, 615.1-7,
// and 702.34a: targets and a positive division are chosen during casting;
// illegal targets receive no effect; a resolved prevention shield prevents
// damage point by point until the stated duration ends in cleanup; flashback
// pays its alternative cost and exiles the card whenever it leaves the stack.
func TestAnnouncedPreventionCards(t *testing.T) {
	registry := cards.NewDefaultRegistry()
	for _, tc := range []struct {
		name       string
		oracleID   string
		total      int
		firstShare int
		routes     []struct {
			name    string
			generic int
			source  zone.Type
		}
	}{
		{
			name:       "Embolden",
			oracleID:   "9904873c-7669-4485-b380-f28ff529b45c",
			total:      4,
			firstShare: 3,
			routes: []struct {
				name    string
				generic int
				source  zone.Type
			}{
				{"hand", 2, zone.Hand},
				{"flashback", 1, zone.Graveyard},
			},
		},
		{
			name:       "Remedy",
			oracleID:   "c644f190-63e5-4496-8612-bbe7be91afc9",
			total:      5,
			firstShare: 4,
			routes: []struct {
				name    string
				generic int
				source  zone.Type
			}{{"hand", 1, zone.Hand}},
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			def, err := registry.LookupOracleID(tc.oracleID)
			if err != nil {
				t.Fatal(err)
			}
			if def.Name != tc.name {
				t.Fatalf("Oracle ID lookup returned %q for %s", def.Name, tc.name)
			}

			for _, route := range tc.routes {
				t.Run(route.name, func(t *testing.T) {
					g := game.NewGame([game.NumPlayers]game.PlayerConfig{})
					setMainPhasePriority(g, game.Player1)
					spellID := addCardToHand(g, game.Player1, def)
					if route.source == zone.Graveyard {
						spellID = addCardToGraveyard(g, game.Player1, def)
					}
					pool := &g.Players[game.Player1].ManaPool
					pool.Add(mana.C, route.generic)
					pool.Add(mana.W, 1)

					targets := []game.Target{
						game.PlayerTarget(game.Player2),
						game.PlayerTarget(game.Player3),
					}
					division := make([]int, tc.total)
					for i := tc.firstShare; i < tc.total; i++ {
						division[i] = 1
					}
					agents := allocationAnswer(division...)
					castLog := &TurnLog{}
					var cast action.Action
					if route.source == zone.Graveyard {
						cast = action.CastSpellFromZone(spellID, zone.Graveyard, targets, 0, nil)
					} else {
						cast = action.CastSpell(spellID, targets, 0, nil)
					}
					engine := NewEngineWithPrograms(nil, registry.Programs())
					if !engine.applyActionWithChoices(g, game.Player1, cast, agents, castLog) {
						t.Fatalf("%s failed to cast for its printed/flashback cost", def.Name)
					}
					requireAllocationChoices(t, castLog, 1)
					if pool.Total() != 0 {
						t.Fatalf("mana remaining after casting %s = %d, want 0", def.Name, pool.Total())
					}

					resolutionLog := &TurnLog{}
					engine.resolveTopOfStackWithChoices(g, agents, resolutionLog)
					requireAllocationChoices(t, resolutionLog, 0)
					if route.source == zone.Graveyard {
						if !g.Players[game.Player1].Exile.Contains(spellID) {
							t.Fatal("flashback spell did not exile after resolving")
						}
					} else if !g.Players[game.Player1].Graveyard.Contains(spellID) {
						t.Fatal("instant spell did not enter its owner's graveyard after resolving")
					}

					for _, target := range []struct {
						player game.PlayerID
						damage int
					}{
						{game.Player2, 4},
						{game.Player3, 2},
					} {
						prevented := tc.firstShare
						if target.player == game.Player3 {
							prevented = tc.total - tc.firstShare
						}
						wantDealt := target.damage - prevented
						got := dealPlayerDamage(g, spellID, 0, game.Player1, target.player, target.damage, false)
						if got != wantDealt {
							t.Errorf("damage to player %d = %d after %s, want %d", target.player, got, def.Name, wantDealt)
						}
					}
					if len(g.PreventionShields) != 0 {
						t.Fatalf("prevention shields remain after consuming the assigned shares: %+v", g.PreventionShields)
					}
				})
			}
		})
	}
}
