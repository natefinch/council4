package rules

import (
	"testing"

	"github.com/natefinch/council4/mtg/cards"
	"github.com/natefinch/council4/mtg/game"
	"github.com/natefinch/council4/mtg/game/action"
	"github.com/natefinch/council4/mtg/game/mana"
)

func TestPowerUpFamily(t *testing.T) {
	cases := []struct {
		name           string
		oracleID       string
		sourceGeneric  int
		sourceColor    mana.Color
		reducedGeneric int
		counters       int
	}{
		{
			name: "Serpent Specialist", oracleID: "556f127f-6131-4171-b1ed-11420c21d345",
			sourceColor: mana.G, reducedGeneric: 3, counters: 2,
		},
		{
			name: "Brave Brawler", oracleID: "a1a791be-71e6-4c1f-8717-08ca62d40de2",
			sourceGeneric: 1, sourceColor: mana.W, reducedGeneric: 3, counters: 2,
		},
		{
			name: "Volcanic Villain", oracleID: "a257426d-70c9-4d58-bd8b-97ec38f6e133",
			sourceGeneric: 2, sourceColor: mana.R, reducedGeneric: 3, counters: 2,
		},
		{
			name: "Aerial Doombot", oracleID: "f24efc60-fdac-4a5d-bcbc-784ec5ae6d96",
			sourceColor: mana.U, reducedGeneric: 5, counters: 3,
		},
	}

	for _, card := range cases {
		t.Run(card.name, func(t *testing.T) {
			switch card.name {
			case "Serpent Specialist":
				// Source review: pinned Oracle corpus SHA-256 6da9ced0e19bd384771ab8f14051cc45a8dc90302082b875fa6e039d2399a1b4; Oracle ID 556f127f-6131-4171-b1ed-11420c21d345, printing revision 72727c2a-08a9-47bc-a5eb-cda52e21684b. Oracle: “Deathtouch / Power-up — {3}{G}: Put two +1/+1 counters on this creature. (Activate each power-up ability only once. Reduce the cost by its mana cost if it entered this turn.)” Current Scryfall card record https://api.scryfall.com/cards/72727c2a-08a9-47bc-a5eb-cda52e21684b retrieved 2026-12-26 and matches pinned Oracle. Rulings https://api.scryfall.com/cards/72727c2a-08a9-47bc-a5eb-cda52e21684b/rulings retrieved 2026-12-26: {"object":"list","has_more":false,"data":[]}. Official Wizards CR effective 2026-11-06, https://magic.wizards.com/en/rules and https://media.wizards.com/2026/downloads/MagicCompRules%2020261106.txt; read 702.193a-b (Power-up discounts this permanent's mana cost on entry turn and permits one use), 118.7a-c (colored/generic reduction), 602.2b and 602.5b (activation costs and use restriction), 122.1a (+1/+1 counters modify power/toughness).
			case "Brave Brawler":
				// Source review: pinned Oracle corpus SHA-256 6da9ced0e19bd384771ab8f14051cc45a8dc90302082b875fa6e039d2399a1b4; Oracle ID a1a791be-71e6-4c1f-8717-08ca62d40de2, printing revision 2242b5c3-42ef-4be0-a61f-65c93e56fcab. Oracle: “Lifelink / Power-up — {4}{W}: Put two +1/+1 counters on this creature. (Activate each power-up ability only once. Reduce the cost by its mana cost if it entered this turn.)” Current Scryfall card record https://api.scryfall.com/cards/2242b5c3-42ef-4be0-a61f-65c93e56fcab retrieved 2026-12-26 and matches pinned Oracle. Rulings https://api.scryfall.com/cards/2242b5c3-42ef-4be0-a61f-65c93e56fcab/rulings retrieved 2026-12-26: {"object":"list","has_more":false,"data":[]}. Official Wizards CR effective 2026-11-06, https://magic.wizards.com/en/rules and https://media.wizards.com/2026/downloads/MagicCompRules%2020261106.txt; read 702.193a-b (Power-up discounts this permanent's mana cost on entry turn and permits one use), 118.7a-c (colored/generic reduction), 602.2b and 602.5b (activation costs and use restriction), 122.1a (+1/+1 counters modify power/toughness).
			case "Volcanic Villain":
				// Source review: pinned Oracle corpus SHA-256 6da9ced0e19bd384771ab8f14051cc45a8dc90302082b875fa6e039d2399a1b4; Oracle ID a257426d-70c9-4d58-bd8b-97ec38f6e133, printing revision 4f48ba40-9934-40fd-a251-e15a68e772d2. Oracle: “Haste / Power-up — {5}{R}: Put two +1/+1 counters on this creature. (Activate each power-up ability only once. Reduce the cost by its mana cost if it entered this turn.)” Current Scryfall card record https://api.scryfall.com/cards/4f48ba40-9934-40fd-a251-e15a68e772d2 retrieved 2026-12-26 and matches pinned Oracle. Rulings https://api.scryfall.com/cards/4f48ba40-9934-40fd-a251-e15a68e772d2/rulings retrieved 2026-12-26: {"object":"list","has_more":false,"data":[]}. Official Wizards CR effective 2026-11-06, https://magic.wizards.com/en/rules and https://media.wizards.com/2026/downloads/MagicCompRules%2020261106.txt; read 702.193a-b (Power-up discounts this permanent's mana cost on entry turn and permits one use), 118.7a-c (colored/generic reduction), 602.2b and 602.5b (activation costs and use restriction), 122.1a (+1/+1 counters modify power/toughness).
			case "Aerial Doombot":
				// Source review: pinned Oracle corpus SHA-256 6da9ced0e19bd384771ab8f14051cc45a8dc90302082b875fa6e039d2399a1b4; Oracle ID f24efc60-fdac-4a5d-bcbc-784ec5ae6d96, printing revision e727ec1c-dc3b-4f1a-8a62-18549f118b89. Oracle: “Flying / Power-up — {5}{U}: Put three +1/+1 counters on this creature. (Activate each power-up ability only once. Reduce the cost by its mana cost if it entered this turn.)” Current Scryfall card record https://api.scryfall.com/cards/e727ec1c-dc3b-4f1a-8a62-18549f118b89 retrieved 2026-12-26 and matches pinned Oracle. Rulings https://api.scryfall.com/cards/e727ec1c-dc3b-4f1a-8a62-18549f118b89/rulings retrieved 2026-12-26: {"object":"list","has_more":false,"data":[]}. Official Wizards CR effective 2026-11-06, https://magic.wizards.com/en/rules and https://media.wizards.com/2026/downloads/MagicCompRules%2020261106.txt; read 702.193a-b (Power-up discounts this permanent's mana cost on entry turn and permits one use), 118.7a-c (colored/generic reduction), 602.2b and 602.5b (activation costs and use restriction), 122.1a (+1/+1 counters modify power/toughness).
			}

			registry := cards.NewDefaultRegistry()
			def, err := registry.LookupOracleID(card.oracleID)
			if err != nil {
				t.Fatalf("exact Oracle-ID registry lookup failed: %v", err)
			}
			if def.Name != card.name {
				t.Fatalf("Oracle ID %s resolved to %q, want %q", card.oracleID, def.Name, card.name)
			}
			if len(def.ActivatedAbilities) != 1 {
				t.Fatalf("got %d activated abilities, want one Power-up", len(def.ActivatedAbilities))
			}

			g := game.NewGame([game.NumPlayers]game.PlayerConfig{})
			engine := NewEngine(nil)
			g.Players[game.Player1].ManaPool.Add(mana.C, card.sourceGeneric)
			g.Players[game.Player1].ManaPool.Add(card.sourceColor, 1)
			source := castPowerUpSource(t, engine, g, def)

			pool := &g.Players[game.Player1].ManaPool
			pool.Add(mana.C, card.reducedGeneric)
			playPowerUp(t, engine, g, source.ObjectID, card.reducedGeneric, card.counters, [game.NumPlayers]PlayerAgent{})

			// This card's printed Power-up restriction is specific to this source object.
			setMainPhasePriority(g, game.Player1)
			pool.Add(mana.C, card.reducedGeneric)
			again := action.ActivateAbility(source.ObjectID, 0, nil, 0)
			if containsAction(engine.legalActions(g, game.Player1), again) || engine.applyAction(g, game.Player1, again) {
				t.Fatal("Power-up was available a second time on this object")
			}
		})
	}
}
