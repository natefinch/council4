package rules

import (
	"testing"

	"github.com/natefinch/council4/mtg/cards"
	"github.com/natefinch/council4/mtg/game"
	"github.com/natefinch/council4/mtg/game/action"
	"github.com/natefinch/council4/mtg/game/mana"
)

// Source review: pinned Oracle corpus SHA-256
// 6da9ced0e19bd384771ab8f14051cc45a8dc90302082b875fa6e039d2399a1b4; Last
// Chance (oracle 360039a5-1cbd-4ee3-8f94-21b5348e106a, printing
// c0efb595-d407-4389-a99d-d97c4d6bdcd0) reads "{R}{R}, Sorcery: Take an
// extra turn after this one. At the beginning of that turn's end step, you
// lose the game." Retrieved the exact card record and empty rulings list on
// 2026-12-18 from https://api.scryfall.com/cards/c0efb595-d407-4389-a99d-d97c4d6bdcd0
// and https://api.scryfall.com/cards/c0efb595-d407-4389-a99d-d97c4d6bdcd0/rulings.
// Read the official Comprehensive Rules, effective 2026-11-06:
// https://media.wizards.com/2026/downloads/MagicCompRules%2020261106.txt.
// Sections 104.3e, 500.7, 513.1-2, 603.7a-b/d and 704.3 require the effect to
// create the turn after this one and its once-only loss trigger for that
// turn's end step; under CR 603.7d, the player who controlled the spell as it
// resolved controls the delayed trigger, whose loss effect occurs on resolution.

// Source review: pinned Oracle corpus SHA-256
// 6da9ced0e19bd384771ab8f14051cc45a8dc90302082b875fa6e039d2399a1b4; Warrior's
// Oath (oracle 574044cf-2e2f-4b5c-b4d1-cf05ba814ab2, printing
// 65e10759-e862-4b69-8b58-474df2cdae29) reads "{R}{R}, Sorcery: Take an
// extra turn after this one. At the beginning of that turn's end step, you
// lose the game." Retrieved the exact card record and empty rulings list on
// 2026-12-18 from https://api.scryfall.com/cards/65e10759-e862-4b69-8b58-474df2cdae29
// and https://api.scryfall.com/cards/65e10759-e862-4b69-8b58-474df2cdae29/rulings.
// Read the official Comprehensive Rules, effective 2026-11-06:
// https://media.wizards.com/2026/downloads/MagicCompRules%2020261106.txt.
// Sections 104.3e, 500.7, 513.1-2, 603.7a-b/d and 704.3 require the effect to
// create the turn after this one and its once-only loss trigger for that
// turn's end step; under CR 603.7d, the player who controlled the spell as it
// resolved controls the delayed trigger, whose loss effect occurs on resolution.

// Source review: pinned Oracle corpus SHA-256
// 6da9ced0e19bd384771ab8f14051cc45a8dc90302082b875fa6e039d2399a1b4; Final
// Fortune (oracle 8d0adc5c-3fdd-4e22-b783-5651f8e57b65, printing
// fb80afc3-4887-42a0-afb2-7fa997981fb2) reads "{R}{R}, Instant: Take an
// extra turn after this one. At the beginning of that turn's end step, you
// lose the game." Retrieved the exact card record and two WotC rulings on
// 2026-12-18 from https://api.scryfall.com/cards/fb80afc3-4887-42a0-afb2-7fa997981fb2
// and https://api.scryfall.com/cards/fb80afc3-4887-42a0-afb2-7fa997981fb2/rulings.
// The rulings (2022-12-08, 2004-10-04) say the most recently created extra turn
// is taken first and skipping the gained turn means you do not lose. Read the
// official Comprehensive Rules, effective 2026-11-06:
// https://media.wizards.com/2026/downloads/MagicCompRules%2020261106.txt.
// Sections 104.3e, 500.7, 513.1-2, 603.7a-b/d and 704.3 require the effect to
// create the turn after this one and its once-only loss trigger for that
// turn's end step; under CR 603.7d, the player who controlled the spell as it
// resolved controls the delayed trigger, whose loss effect occurs on resolution.
func TestExtraTurnLossSpellScenario(t *testing.T) {
	tests := []struct {
		name     string
		oracleID string
	}{
		{name: "Last Chance", oracleID: "360039a5-1cbd-4ee3-8f94-21b5348e106a"},
		{name: "Warrior's Oath", oracleID: "574044cf-2e2f-4b5c-b4d1-cf05ba814ab2"},
		{name: "Final Fortune", oracleID: "8d0adc5c-3fdd-4e22-b783-5651f8e57b65"},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			registry := cards.NewDefaultRegistry()
			def, err := registry.LookupOracleID(test.oracleID)
			if err != nil {
				t.Fatalf("exact registry lookup failed: %v", err)
			}
			if def.Name != test.name {
				t.Fatalf("exact registry lookup returned %q, want %q", def.Name, test.name)
			}

			engine := NewEngineWithPrograms(nil, registry.Programs())
			g := extraTurnGame()
			card := addCardToHand(g, game.Player1, def)
			g.Players[game.Player1].ManaPool.Add(mana.R, 2)
			setMainPhasePriority(g, game.Player1)

			if !engine.applyAction(g, game.Player1, action.CastSpell(card, nil, 0, nil)) {
				t.Fatalf("%s could not be cast for {R}{R}", test.name)
			}
			stackObject, ok := g.Stack.Peek()
			if !ok || stackObject.ManaSpentToCast != 2 || g.Players[game.Player1].ManaPool.Total() != 0 {
				t.Fatalf("%s did not pay {R}{R}: stack=%+v mana=%d", test.name, stackObject, g.Players[game.Player1].ManaPool.Total())
			}
			resolveStackWithTriggers(engine, g, [game.NumPlayers]PlayerAgent{})
			if !g.Players[game.Player1].Graveyard.Contains(card) {
				t.Fatalf("%s did not resolve from the stack", test.name)
			}
			if len(g.Turn.ExtraTurns) != 1 || g.Turn.ExtraTurns[0].Player != game.Player1 || g.Turn.ExtraTurns[0].ID == 0 {
				t.Fatalf("%s extra turns = %+v, want one identified Player1 turn", test.name, g.Turn.ExtraTurns)
			}
			if len(g.DelayedTriggers) != 1 || g.DelayedTriggers[0].Ability.Text != "At the beginning of that turn's end step, you lose the game." {
				t.Fatalf("%s delayed triggers = %+v, want its extra-turn end-step loss", test.name, g.DelayedTriggers)
			}

			agents := [game.NumPlayers]PlayerAgent{}
			castingTurn := g.Turn.TurnNumber
			engine.finishCurrentTurn(g, agents)
			if !isPlayerAlive(g, game.Player1) {
				t.Fatalf("%s caused a loss during the turn it was cast", test.name)
			}
			if g.Turn.ActivePlayer != game.Player1 || g.Turn.TurnNumber != castingTurn+1 || g.Turn.ExtraTurnID == 0 {
				t.Fatalf("%s next turn = player %v turn %d extra %v, want its controller's extra turn", test.name, g.Turn.ActivePlayer, g.Turn.TurnNumber, g.Turn.ExtraTurnID)
			}

			engine.runTurn(g, agents)
			if isPlayerAlive(g, game.Player1) {
				t.Fatalf("%s controller did not lose at the extra turn's end step", test.name)
			}
			if g.Turn.ActivePlayer != game.Player2 || g.Turn.ExtraTurnID != 0 {
				t.Fatalf("%s did not continue to Player2's regular turn: player=%v extra=%v", test.name, g.Turn.ActivePlayer, g.Turn.ExtraTurnID)
			}
		})
	}
}
