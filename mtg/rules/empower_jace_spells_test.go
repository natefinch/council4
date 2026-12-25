package rules

import (
	"slices"
	"testing"

	"github.com/natefinch/council4/mtg/cards"
	"github.com/natefinch/council4/mtg/game"
	"github.com/natefinch/council4/mtg/game/action"
	"github.com/natefinch/council4/mtg/game/color"
	"github.com/natefinch/council4/mtg/game/counter"
	"github.com/natefinch/council4/mtg/game/mana"
)

// Source review: pinned corpus SHA-256
// 6da9ced0e19bd384771ab8f14051cc45a8dc90302082b875fa6e039d2399a1b4.
// Academic Ascent, Oracle ID 406e853b-713f-4c89-9efb-aca74a11183f, printing
// 730d8c28-1e58-4b8e-89e9-445d154d2e83 (Reality Fracture #2), {1}{W},
// instant: “Target creature gets +2/+2 and gains flying until end of turn.
// Empower Jace 2. (Put two loyalty counters on a Jace token you control. If
// you don't control one, first create a blue Jace planeswalker token with
// "[−1]: Surveil 1" and "[−3]: Draw a card.")”
// Rulings URL https://api.scryfall.com/cards/730d8c28-1e58-4b8e-89e9-445d154d2e83/rulings,
// retrieved 2026-12-25: four WotC entries, all dated 2026-08-21. They define
// the blue 0-loyalty Jace token and its abilities; require an existing Jace
// token to receive counters (choosing among multiple); exclude nontoken Jaces
// but accept Jace planeswalker token copies; and say an all-illegal-target
// spell does not resolve or empower Jace.
// Official Wizards Comprehensive Rules, effective 2026-11-06, verified at
// https://magic.wizards.com/en/rules and read at
// https://media.wizards.com/2026/downloads/MagicCompRules%2020261106.txt:
// 601.2a,c,h-i and 115.1a govern casting, targeting and payment; 608.2b makes
// an all-illegal-target spell fail to resolve; 611.2a/c, 613.1f and 613.4c
// require the target's characteristic changes to last only until end of turn,
// adding flying in the ability layer and +2/+2 in layer 7c; 514.2 ends both
// effects during cleanup, and 702.9a defines flying. Rule 701.71a creates a
// Jace token only when needed, then puts two loyalty counters on a controlled
// Jace token; 122.1 and 306.5b cover counters and loyalty, with 704.5i
// requiring a zero-loyalty planeswalker to be put in its owner's graveyard.
func TestAcademicAscentEmpowersAndBuffsTargetCreature(t *testing.T) {
	t.Run("Academic_Ascent", func(t *testing.T) {
		const oracleID = "406e853b-713f-4c89-9efb-aca74a11183f"
		registry := cards.NewDefaultRegistry()
		def, err := registry.LookupOracleID(oracleID)
		if err != nil || def == nil || def.Name != "Academic Ascent" {
			t.Fatalf("exact Academic Ascent lookup = %v, %v", def, err)
		}

		g := mainPhaseGame(game.Player1)
		engine := NewEngineWithPrograms(nil, registry.Programs())
		spellID := addCardToHand(g, game.Player1, def)
		target := addCreaturePermanent(g, game.Player2)
		g.Players[game.Player1].ManaPool.Add(mana.C, 1)
		g.Players[game.Player1].ManaPool.Add(mana.W, 1)
		cast := action.CastSpell(spellID, []game.Target{game.PermanentTarget(target.ObjectID)}, 0, nil)
		if !actionsContain(engine.legalActions(g, game.Player1), cast) {
			t.Fatal("Academic Ascent was not legal for {1}{W} targeting a creature")
		}
		if !engine.applyAction(g, game.Player1, cast) {
			t.Fatal("could not cast Academic Ascent for {1}{W}")
		}
		spell, ok := g.Stack.Peek()
		if !ok || spell.ManaSpentToCast != 2 || g.Players[game.Player1].ManaPool.Total() != 0 {
			t.Fatalf("Academic Ascent did not pay its printed cost: %+v", spell)
		}

		engine.resolveTopOfStackWithChoices(g, simPassPolicies(), &TurnLog{})
		if got := effectivePower(g, target); got != 3 {
			t.Fatalf("target power = %d, want 3 after +2/+2", got)
		}
		if got := effectiveToughnessMust(t, g, target); got != 3 {
			t.Fatalf("target toughness = %d, want 3 after +2/+2", got)
		}
		if !hasKeyword(g, target, game.Flying) {
			t.Fatal("target did not gain flying until end of turn")
		}
		jaces := controlledJacePlaneswalkerTokens(g, game.Player1)
		if len(jaces) != 1 || !slices.Equal(permanentEffectiveColors(g, jaces[0]), []color.Color{color.Blue}) ||
			jaces[0].Counters.Get(counter.Loyalty) != 2 {
			t.Fatalf("Academic Ascent empowered Jace as %+v; want one blue Jace token with 2 loyalty", jaces)
		}

		engine.runCleanupStep(g, simPassPolicies(), &TurnLog{})
		if got := effectivePower(g, target); got != 1 {
			t.Fatalf("target power after cleanup = %d, want base 1", got)
		}
		if got := effectiveToughnessMust(t, g, target); got != 1 {
			t.Fatalf("target toughness after cleanup = %d, want base 1", got)
		}
		if hasKeyword(g, target, game.Flying) {
			t.Fatal("target kept flying after cleanup")
		}
	})
}

// Source review: pinned corpus SHA-256
// 6da9ced0e19bd384771ab8f14051cc45a8dc90302082b875fa6e039d2399a1b4.
// No Admittance, Oracle ID d53ae01b-87e1-48e1-9fc3-23a734ce6622, printing
// 11ba4fdd-cc03-4bb6-a493-91a9785771d0 (Reality Fracture #89), {1}{R},
// sorcery: “No Admittance deals 3 damage to any target. Empower Jace 1. (Put
// a loyalty counter on a Jace token you control. If you don't control one,
// first create a blue Jace planeswalker token with "[−1]: Surveil 1" and
// "[−3]: Draw a card.")”
// Rulings URL https://api.scryfall.com/cards/11ba4fdd-cc03-4bb6-a493-91a9785771d0/rulings,
// retrieved 2026-12-25: four WotC entries, all dated 2026-08-21; they define
// the blue 0-loyalty Jace token and its abilities; require an existing Jace
// token to receive counters (choosing among multiple); exclude nontoken Jaces
// but accept Jace planeswalker token copies; and say an all-illegal-target
// spell does not resolve or empower Jace.
// Official Wizards Comprehensive Rules, effective 2026-11-06, verified at
// https://magic.wizards.com/en/rules and read at
// https://media.wizards.com/2026/downloads/MagicCompRules%2020261106.txt:
// 307.1 and 601.2a,c,h-i govern sorcery timing, casting, targeting and
// payment; 115.4 defines “any target” as a creature, player, planeswalker or
// battle; 608.2b makes an all-illegal-target spell fail to resolve. Rules
// 120.1-3 specify damage recipients and its results on players and
// planeswalkers. Rule 701.71a creates a Jace token only when needed, then puts
// one loyalty counter on a controlled Jace token; 122.1 and 306.5b cover
// counters and loyalty, with 704.5i requiring a zero-loyalty planeswalker to
// be put in its owner's graveyard.
func TestNoAdmittanceDealsDamageAndEmpowersJace(t *testing.T) {
	t.Run("No_Admittance", func(t *testing.T) {
		const oracleID = "d53ae01b-87e1-48e1-9fc3-23a734ce6622"
		registry := cards.NewDefaultRegistry()
		def, err := registry.LookupOracleID(oracleID)
		if err != nil || def == nil || def.Name != "No Admittance" {
			t.Fatalf("exact No Admittance lookup = %v, %v", def, err)
		}

		g := mainPhaseGame(game.Player1)
		engine := NewEngineWithPrograms(nil, registry.Programs())
		spellID := addCardToHand(g, game.Player1, def)
		g.Players[game.Player1].ManaPool.Add(mana.C, 1)
		g.Players[game.Player1].ManaPool.Add(mana.R, 1)
		startingLife := g.Players[game.Player2].Life
		cast := action.CastSpell(spellID, []game.Target{game.PlayerTarget(game.Player2)}, 0, nil)
		if !actionsContain(engine.legalActions(g, game.Player1), cast) {
			t.Fatal("No Admittance was not legal for {1}{R} targeting an opponent")
		}
		if !engine.applyAction(g, game.Player1, cast) {
			t.Fatal("could not cast No Admittance for {1}{R}")
		}
		spell, ok := g.Stack.Peek()
		if !ok || spell.ManaSpentToCast != 2 || g.Players[game.Player1].ManaPool.Total() != 0 {
			t.Fatalf("No Admittance did not pay its printed cost: %+v", spell)
		}

		engine.resolveTopOfStackWithChoices(g, simPassPolicies(), &TurnLog{})
		if got := g.Players[game.Player2].Life; got != startingLife-3 {
			t.Fatalf("target player's life = %d, want %d after 3 damage", got, startingLife-3)
		}
		jaces := controlledJacePlaneswalkerTokens(g, game.Player1)
		if len(jaces) != 1 || !slices.Equal(permanentEffectiveColors(g, jaces[0]), []color.Color{color.Blue}) ||
			jaces[0].Counters.Get(counter.Loyalty) != 1 {
			t.Fatalf("No Admittance empowered Jace as %+v; want one blue Jace token with 1 loyalty", jaces)
		}
	})
}
