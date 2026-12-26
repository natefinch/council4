package rules

import (
	"testing"

	"github.com/natefinch/council4/mtg/cards"
	"github.com/natefinch/council4/mtg/game"
	"github.com/natefinch/council4/mtg/game/action"
	"github.com/natefinch/council4/mtg/game/color"
	"github.com/natefinch/council4/mtg/game/mana"
	"github.com/natefinch/council4/mtg/game/zone"
)

// Source review: Heaven's Gate Oracle ID fafdba94-51cd-413c-82f3-eb294825c6ca,
// Legends printing revision 461d7c11-3a7d-42c2-bb6b-0a43779e6842; {W} Instant,
// "One or more target creatures become white until end of turn." Its rulings URI
// https://api.scryfall.com/cards/461d7c11-3a7d-42c2-bb6b-0a43779e6842/rulings
// returned no rulings. The official Comprehensive Rules effective November 6,
// 2026 (https://magic.wizards.com/en/rules; source:
// https://media.wizards.com/2026/downloads/MagicCompRules%2020261106.txt) were
// read at 105.3 (replace prior colors), 115.1a and 601.2c/f/h (choose targets,
// announce the target count, determine and pay the mana cost), 608.2b (recheck
// target legality), 611.2c (fix the affected set when the effect begins),
// 613.1e (apply color changes in layer 5), and 514.2 (end this effect in cleanup).
// The two selected creatures become white and return to their prior colors then.

// Source review: Dwarven Song Oracle ID 29b7a220-cfcf-4b44-a5fb-737fd47d46cb,
// Legends printing revision 29a50f72-9524-4440-9380-9d3e0b693351; {R} Instant,
// "One or more target creatures become red until end of turn." Its rulings URI
// https://api.scryfall.com/cards/29a50f72-9524-4440-9380-9d3e0b693351/rulings
// returned no rulings. The official Comprehensive Rules effective November 6,
// 2026 (https://magic.wizards.com/en/rules; source:
// https://media.wizards.com/2026/downloads/MagicCompRules%2020261106.txt) were
// read at 105.3 (replace prior colors), 115.1a and 601.2c/f/h (choose targets,
// announce the target count, determine and pay the mana cost), 608.2b (recheck
// target legality), 611.2c (fix the affected set when the effect begins),
// 613.1e (apply color changes in layer 5), and 514.2 (end this effect in cleanup).
// The two selected creatures become red and return to their prior colors then.

// Source review: Touch of Darkness Oracle ID 73648693-c67f-454b-83e2-1d1787437a2a,
// Legends printing revision eda7177f-1354-4008-aaaa-2c8b823ed5e9; {B} Instant,
// "One or more target creatures become black until end of turn." Its rulings URI
// https://api.scryfall.com/cards/eda7177f-1354-4008-aaaa-2c8b823ed5e9/rulings
// returned no rulings. The official Comprehensive Rules effective November 6,
// 2026 (https://magic.wizards.com/en/rules; source:
// https://media.wizards.com/2026/downloads/MagicCompRules%2020261106.txt) were
// read at 105.3 (replace prior colors), 115.1a and 601.2c/f/h (choose targets,
// announce the target count, determine and pay the mana cost), 608.2b (recheck
// target legality), 611.2c (fix the affected set when the effect begins),
// 613.1e (apply color changes in layer 5), and 514.2 (end this effect in cleanup).
// The two selected creatures become black and return to their prior colors then.
//
// Source review: Sylvan Paradise Oracle ID 91693cad-3233-440a-b2f0-fe4d8b17ed42,
// printing revision f323c3bb-cece-4035-b1a7-c4817cf7a08c; {G} Instant,
// "One or more target creatures become green until end of turn." Its rulings URI
// https://api.scryfall.com/cards/f323c3bb-cece-4035-b1a7-c4817cf7a08c/rulings
// returned no rulings. The official Comprehensive Rules effective November 6,
// 2026 (https://magic.wizards.com/en/rules; source:
// https://media.wizards.com/2026/downloads/MagicCompRules%2020261106.txt) were
// read at 105.3 (the new color replaces previous colors), 115.1a and 601.2c
// (creature targets and choosing the variable target count), 601.2f/h (determine
// and pay the {G} cost), 608.2b (recheck target legality), 611.2a/c (the
// resolving spell creates the stated-duration effect for the set fixed at
// resolution), 613.1e (color layer), and 514.2 (end until-end-of-turn effects
// in cleanup). Its named scenario pays {G}, targets two creatures, resolves
// green-setting effects on them, and verifies their prior colors return in
// cleanup.
//
// Source review: Sea Kings' Blessing Oracle ID e6ea475e-61ba-487b-b7e9-683845a90b73,
// printing revision 11d1f02d-533e-4b77-a2a7-ff5f91ae0626; {U} Instant,
// "One or more target creatures become blue until end of turn." Its rulings URI
// https://api.scryfall.com/cards/11d1f02d-533e-4b77-a2a7-ff5f91ae0626/rulings
// returned no rulings. The official Comprehensive Rules effective November 6,
// 2026 (https://magic.wizards.com/en/rules; source:
// https://media.wizards.com/2026/downloads/MagicCompRules%2020261106.txt) were
// read at 105.3 (the new color replaces previous colors), 115.1a and 601.2c
// (creature targets and choosing the variable target count), 601.2f/h (determine
// and pay the {U} cost), 608.2b (recheck target legality), 611.2a/c (the
// resolving spell creates the stated-duration effect for the set fixed at
// resolution), 613.1e (color layer), and 514.2 (end until-end-of-turn effects
// in cleanup). Its named scenario pays {U}, targets two creatures, resolves
// blue-setting effects on them, and verifies their prior colors return in
// cleanup.
func TestColorChangingTargetCreatureInstants(t *testing.T) {
	tests := []struct {
		name        string
		oracleID    string
		payment     mana.Color
		targetColor color.Color
		targets     []int
	}{
		{name: "Heaven's Gate", oracleID: "fafdba94-51cd-413c-82f3-eb294825c6ca", payment: mana.W, targetColor: color.White, targets: []int{0, 1}},
		{name: "Dwarven Song", oracleID: "29b7a220-cfcf-4b44-a5fb-737fd47d46cb", payment: mana.R, targetColor: color.Red, targets: []int{1, 2}},
		{name: "Touch of Darkness", oracleID: "73648693-c67f-454b-83e2-1d1787437a2a", payment: mana.B, targetColor: color.Black, targets: []int{0, 1}},
		{name: "Sylvan Paradise", oracleID: "91693cad-3233-440a-b2f0-fe4d8b17ed42", payment: mana.G, targetColor: color.Green, targets: []int{0, 2}},
		{name: "Sea Kings' Blessing", oracleID: "e6ea475e-61ba-487b-b7e9-683845a90b73", payment: mana.U, targetColor: color.Blue, targets: []int{0, 1}},
	}

	registry := cards.NewDefaultRegistry()
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			def, err := registry.LookupOracleID(tc.oracleID)
			if err != nil {
				t.Fatalf("exact card lookup failed: %v", err)
			}
			if def.Name != tc.name {
				t.Fatalf("exact card lookup returned %q, want %q", def.Name, tc.name)
			}

			engine, g, creatures := newColorChangingCreatureTable()
			spellID := addCardToHand(g, game.Player1, def)
			g.Players[game.Player1].ManaPool.Add(tc.payment, 1)
			setMainPhasePriority(g, game.Player1)

			originalColors := []color.Color{color.Red, color.Green, color.Blue}
			targets := make([]game.Target, len(tc.targets))
			selected := make(map[int]bool, len(tc.targets))
			for i, targetIndex := range tc.targets {
				targets[i] = game.PermanentTarget(creatures[targetIndex].ObjectID)
				selected[targetIndex] = true
			}
			if !engine.applyAction(g, game.Player1, action.CastSpellFaceFromZone(
				spellID, zone.Hand, game.FaceFront, targets, 0, nil,
			)) {
				t.Fatalf("%s failed to cast for its printed colored mana cost with two creature targets", tc.name)
			}
			if got := g.Players[game.Player1].ManaPool.Amount(tc.payment); got != 0 {
				t.Fatalf("%s left %d of its sole colored mana unpaid", tc.name, got)
			}

			spell, ok := g.Stack.Peek()
			if !ok || spell.Kind != game.StackSpell || spell.SourceID != spellID {
				t.Fatalf("%s was not put on the stack as the cast spell", tc.name)
			}
			engine.resolveTopOfStack(g, &TurnLog{})
			for i, permanent := range creatures {
				want := originalColors[i]
				if selected[i] {
					want = tc.targetColor
				}
				assertPermanentColors(t, g, permanent, want)
			}
			if !g.Players[game.Player1].Graveyard.Contains(spellID) {
				t.Fatalf("%s did not finish resolving to its owner's graveyard", tc.name)
			}

			engine.runCleanupStep(g, [game.NumPlayers]PlayerAgent{}, &TurnLog{})
			for i, permanent := range creatures {
				assertPermanentColors(t, g, permanent, originalColors[i])
			}
		})
	}
}

func newColorChangingCreatureTable() (*Engine, *game.Game, []*game.Permanent) {
	g := game.NewGame([game.NumPlayers]game.PlayerConfig{})
	engine := NewEngine(nil)
	g.Turn.Phase = game.PhasePrecombatMain
	g.Turn.ActivePlayer = game.Player1
	creatures := []*game.Permanent{
		coloredTestCreature(g, game.Player2, "Red Opponent Creature", color.Red),
		coloredTestCreature(g, game.Player3, "Green Opponent Creature", color.Green),
		coloredTestCreature(g, game.Player1, "Blue Own Creature", color.Blue),
	}
	return engine, g, creatures
}
