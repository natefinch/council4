package rules

import (
	"testing"

	"github.com/natefinch/council4/mtg/cards"
	"github.com/natefinch/council4/mtg/game"
	"github.com/natefinch/council4/mtg/game/action"
	"github.com/natefinch/council4/mtg/game/mana"
	"github.com/natefinch/council4/mtg/game/zone"
)

// Source review: Anger of the Gods, 2X2 102, Oracle ID
// 3a7fe095-8278-4b1d-bec4-19b35bdcdd1b, printing
// f92088c2-74c2-4e63-8a54-83d39f9d6ad6; pinned corpus
// 6da9ced0e19bd384771ab8f14051cc45a8dc90302082b875fa6e039d2399a1b4:
// "{1}{R}{R} Sorcery. Anger of the Gods deals 3 damage to each creature. If a
// creature dealt damage this way would die this turn, exile it instead."
// Scryfall rulings response retrieved 2026-12-28 from
// https://api.scryfall.com/cards/f92088c2-74c2-4e63-8a54-83d39f9d6ad6/rulings:
// one WotC ruling (2021-03-19), confirming a later death for any reason after
// damage qualifies, not only lethal damage from this spell.
// Official CR effective 2026-11-06, linked at https://magic.wizards.com/en/rules
// and read at https://media.wizards.com/2026/downloads/MagicCompRules%2020261106.txt:
// 601.2f-h, 608.2c/f, 120.4b-d, 611.2a, 614.1a/3/4/6, 616.1, 700.4,
// 704.3/5g, 514.2, and 400.7. These require following the spell text, dealing
// simultaneous creature damage, applying an "instead" replacement before a
// later graveyard event, checking lethal damage after spell resolution, and
// ending the temporary effect at cleanup.

// Source review: Yamabushi's Storm, CHK 199, Oracle ID
// 3dfeb0c5-85d6-48fb-b924-d7b77f4b89d6, printing
// 0a5a930d-ae59-47e2-9b98-f703e308b5c0; pinned corpus
// 6da9ced0e19bd384771ab8f14051cc45a8dc90302082b875fa6e039d2399a1b4:
// "{1}{R} Sorcery. Yamabushi's Storm deals 1 damage to each creature. If a
// creature dealt damage this way would die this turn, exile it instead."
// Scryfall rulings response retrieved 2026-12-28 from
// https://api.scryfall.com/cards/0a5a930d-ae59-47e2-9b98-f703e308b5c0/rulings:
// empty list.
// Official CR effective 2026-11-06, linked at https://magic.wizards.com/en/rules
// and read at https://media.wizards.com/2026/downloads/MagicCompRules%2020261106.txt:
// 601.2f-h, 608.2c/f, 120.4b-d, 611.2a, 614.1a/3/4/6, 616.1, 700.4,
// 704.3/5g, 514.2, and 400.7. These require following the spell text, dealing
// simultaneous creature damage, applying an "instead" replacement before a
// later graveyard event, checking lethal damage after spell resolution, and
// ending the temporary effect at cleanup.

// Source review: Crush the Weak, KHM 128, Oracle ID
// 4aa119f7-d411-4188-956e-547f7d14e789, printing
// 875a20c2-1d17-46ea-b4d2-3e70bc05aae3; pinned corpus
// 6da9ced0e19bd384771ab8f14051cc45a8dc90302082b875fa6e039d2399a1b4:
// "{2}{R} Sorcery. Crush the Weak deals 2 damage to each creature. If a
// creature dealt damage this way would die this turn, exile it instead.
// Foretell {R} (During your turn, you may pay {2} and exile this card from your
// hand face down. Cast it on a later turn for its foretell cost.)"
// Scryfall rulings response retrieved 2026-12-28 from
// https://api.scryfall.com/cards/875a20c2-1d17-46ea-b4d2-3e70bc05aae3/rulings:
// four WotC rulings dated 2021-02-05; they confirm later deaths for any reason
// after damage, Foretell as a special action followed by a later cast for its
// foretell cost (not another alternative cost), and its timing.
// Official CR effective 2026-11-06, linked at https://magic.wizards.com/en/rules
// and read at https://media.wizards.com/2026/downloads/MagicCompRules%2020261106.txt:
// 601.2f-h, 608.2c/f, 120.4b-d, 611.2a, 614.1a/3/4/6, 616.1, 700.4,
// 704.3/5g, 514.2, 400.7, and 702.143a-b. These require the normal spell
// resolution and temporary replacement behavior plus paying {2} to foretell
// during the turn, then casting from exile on a later turn for {R}.

func TestGroupDamageDeathExileRegisteredCards(t *testing.T) {
	for _, tc := range []struct {
		name     string
		oracleID string
		damage   int
		generic  int
		red      int
		foretell bool
	}{
		{"Anger of the Gods", "3a7fe095-8278-4b1d-bec4-19b35bdcdd1b", 3, 1, 2, false},
		{"Yamabushi's Storm", "3dfeb0c5-85d6-48fb-b924-d7b77f4b89d6", 1, 1, 1, false},
		{"Crush the Weak", "4aa119f7-d411-4188-956e-547f7d14e789", 2, 2, 1, true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			registry := cards.NewDefaultRegistry()
			def, err := registry.LookupOracleID(tc.oracleID)
			if err != nil {
				t.Fatal(err)
			}
			if def.Name != tc.name {
				t.Fatalf("exact Oracle lookup returned %q, want %q", def.Name, tc.name)
			}
			engine := NewEngineWithPrograms(nil, registry.Programs())
			g := game.NewGame([game.NumPlayers]game.PlayerConfig{})
			spellID := addCardToHand(g, game.Player1, def)
			lethal := addCombatCreaturePermanentWithPower(g, game.Player2, tc.damage)
			later := addCombatCreaturePermanentWithPower(g, game.Player1, tc.damage+1)

			setMainPhasePriority(g, game.Player1)
			cast := action.CastSpell(spellID, nil, 0, nil)
			if tc.foretell {
				g.Players[game.Player1].ManaPool.Add(mana.C, 2)
				if !engine.applyAction(g, game.Player1, action.ForetellCard(spellID)) {
					t.Fatal("could not pay {2} and foretell the card")
				}
				if !g.Players[game.Player1].Exile.Contains(spellID) ||
					g.Players[game.Player1].ManaPool.Total() != 0 {
					t.Fatal("foretell did not exile the card and pay {2}")
				}
				g.Turn.TurnNumber++
				setMainPhasePriority(g, game.Player1)
				g.Players[game.Player1].ManaPool.Add(mana.R, 1)
				cast = action.CastSpellFaceFromZone(spellID, zone.Exile, game.FaceFront, nil, 0, nil)
			} else {
				g.Players[game.Player1].ManaPool.Add(mana.C, tc.generic)
				g.Players[game.Player1].ManaPool.Add(mana.R, tc.red)
			}
			if !engine.applyAction(g, game.Player1, cast) ||
				g.Players[game.Player1].ManaPool.Total() != 0 {
				t.Fatal("card did not cast and pay its expected cost")
			}
			engine.resolveTopOfStack(g, &TurnLog{})
			if !g.Players[game.Player1].Graveyard.Contains(spellID) {
				t.Fatal("resolved sorcery did not go to its owner's graveyard")
			}
			if later.MarkedDamage != tc.damage {
				t.Fatalf("%s dealt %d damage to the later-death creature, want %d",
					tc.name, later.MarkedDamage, tc.damage)
			}

			engine.applyStateBasedActions(g)
			assertDamageDeathDestination(t, g, lethal, zone.Exile)
			if _, ok := permanentByObjectID(g, later.ObjectID); !ok {
				t.Fatal("nonlethal creature did not survive the spell's state-based-action check")
			}
			if _, ok := destroyPermanent(g, later.ObjectID); !ok {
				t.Fatal("could not destroy the creature dealt damage by the spell")
			}
			assertDamageDeathDestination(t, g, later, zone.Exile)
		})
	}
}
