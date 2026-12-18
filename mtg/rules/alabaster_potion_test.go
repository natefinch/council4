package rules

import (
	"testing"

	"github.com/natefinch/council4/mtg/cards"
	"github.com/natefinch/council4/mtg/game"
	"github.com/natefinch/council4/mtg/game/action"
	"github.com/natefinch/council4/mtg/game/mana"
)

// Source review: pinned Oracle corpus SHA-256
// 6da9ced0e19bd384771ab8f14051cc45a8dc90302082b875fa6e039d2399a1b4;
// Alabaster Potion, oracle ID 2fcca686-03c8-4407-9f9f-2b7462470044,
// printing revision 8ce1f383-258d-4fa1-a3c7-3424bb2e568c. Exact Oracle text:
// "Choose one —
// • Target player gains X life.
// • Prevent the next X damage that would be dealt to any target this turn."
// The Scryfall record at
// https://api.scryfall.com/cards/8ce1f383-258d-4fa1-a3c7-3424bb2e568c was
// retrieved 2026-12-18 and matched the pinned name, identity, {X}{W}{W} cost,
// Instant type, and text. Its rulings URL
// https://api.scryfall.com/cards/8ce1f383-258d-4fa1-a3c7-3424bb2e568c/rulings
// returned an empty data list (0 rulings).
// Read the official Wizards Comprehensive Rules effective November 6, 2026,
// from https://media.wizards.com/2026/downloads/MagicCompRules%2020261106.txt
// (SHA-256 524f5195a1e5f54bb13c735edf399ac717a4458e2713f398d1a3e6877186b829),
// linked from https://magic.wizards.com/en/rules. Rules 107.3a and 601.2b
// require announcing X while casting, and 107.3i makes all instances of X share
// that value; 601.2c requires choosing only the targets required by the
// selected mode. Rules 601.2f-h govern paying the
// {X}{W}{W} cost; 115.4 limits "any target" to creatures, players,
// planeswalkers, or battles. Rule 119.3 adjusts the targeted player's life
// total. Rules 608.2b-c recheck targets and follow the chosen instructions;
// 615.1 and 615.3-7 require the resolving prevention shield to prevent and
// consume up to X damage before its duration expires. Rule 514.2 ends the
// shield's "this turn" duration during cleanup. Rule 120.3e marks only the
// unprevented creature damage.
func TestAlabasterPotionModesAndX(t *testing.T) {
	registry := cards.NewDefaultRegistry()
	def, err := registry.LookupOracleID("2fcca686-03c8-4407-9f9f-2b7462470044")
	if err != nil {
		t.Fatal(err)
	}
	if def.Name != "Alabaster Potion" {
		t.Fatalf("Oracle ID lookup returned %q", def.Name)
	}

	for _, tt := range []struct {
		name   string
		mode   int
		target func(*game.Game) (game.Target, *game.Permanent)
	}{
		{
			name: "life_mode_targets_player_and_gains_X",
			mode: 0,
			target: func(*game.Game) (game.Target, *game.Permanent) {
				return game.PlayerTarget(game.Player2), nil
			},
		},
		{
			name: "prevention_mode_targets_creature_and_prevents_X_damage",
			mode: 1,
			target: func(g *game.Game) (game.Target, *game.Permanent) {
				attacker := addCombatCreaturePermanentWithPower(g, game.Player1, 4)
				creature := addCombatCreaturePermanentWithPower(g, game.Player2, 4)
				g.Combat = blockedCombat(attacker, creature)
				return game.PermanentTarget(creature.ObjectID), creature
			},
		},
	} {
		t.Run(tt.name, func(t *testing.T) {
			g := game.NewGame([game.NumPlayers]game.PlayerConfig{})
			target, creature := tt.target(g)
			spell := addCardToHand(g, game.Player1, def)
			setMainPhasePriority(g, game.Player1)
			g.Players[game.Player1].ManaPool.Add(mana.C, 2)
			g.Players[game.Player1].ManaPool.Add(mana.W, 2)

			engine := NewEngineWithPrograms(nil, registry.Programs())
			if !engine.applyAction(g, game.Player1, action.CastSpell(spell, []game.Target{target}, 2, []int{tt.mode})) {
				t.Fatal("Alabaster Potion did not cast with X=2 and the selected mode")
			}
			stackObject, ok := g.Stack.Peek()
			if !ok || stackObject.XValue != 2 {
				t.Fatalf("spell stack object = %#v, want X=2", stackObject)
			}
			if got := g.Players[game.Player1].ManaPool.Total(); got != 0 {
				t.Fatalf("mana remaining after cast = %d, want 0", got)
			}

			engine.resolveTopOfStack(g, &TurnLog{})
			switch tt.mode {
			case 0:
				if got := g.Players[game.Player2].Life; got != 42 {
					t.Fatalf("target player life = %d, want 42", got)
				}
				if len(g.PreventionShields) != 0 {
					t.Fatalf("life mode created %d prevention shields", len(g.PreventionShields))
				}
			case 1:
				if got := g.Players[game.Player2].Life; got != 40 {
					t.Fatalf("target player life = %d, want 40 when only the prevention mode was chosen", got)
				}
				if len(g.PreventionShields) != 1 {
					t.Fatalf("prevention shields = %d, want 1", len(g.PreventionShields))
				}
				shield := g.PreventionShields[0]
				if shield.PermanentID != creature.ObjectID || shield.Amount != 2 || shield.Duration != game.DurationUntilEndOfTurn {
					t.Fatalf("shield = %+v, want X=2 damage to target creature until end of turn", shield)
				}
				engine.resolveCombatDamage(g, &TurnLog{})
				if creature.MarkedDamage != 2 {
					t.Fatalf("target creature marked damage = %d, want 2 after preventing 2 of 4", creature.MarkedDamage)
				}
				if len(g.PreventionShields) != 0 {
					t.Fatalf("prevention shields = %+v, want consumed", g.PreventionShields)
				}
			}
		})
	}
}
