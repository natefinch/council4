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
// Abuna's Chant, Fifth Dawn #1, Oracle ID
// 2d4721f1-1a49-45aa-99d5-ab8c6f3f3ab6, printing revision
// b9e0bf63-0399-40d6-9162-4562d7bcdd0e. Exact Oracle text:
// "Choose one —
// • You gain 5 life.
// • Prevent the next 5 damage that would be dealt to target creature this turn.
// Entwine {2} (Choose both if you pay the entwine cost.)"
// The Scryfall API record at
// https://api.scryfall.com/cards/b9e0bf63-0399-40d6-9162-4562d7bcdd0e
// was retrieved 2026-12-18 and matched the pinned identity, cost, type, and
// text. Its rulings URL
// https://api.scryfall.com/cards/b9e0bf63-0399-40d6-9162-4562d7bcdd0e/rulings
// returned an empty data list (0 rulings).
// Read the official Wizards Comprehensive Rules effective November 6, 2026,
// from https://media.wizards.com/2026/downloads/MagicCompRules%2020261106.txt
// (SHA-256 524f5195a1e5f54bb13c735edf399ac717a4458e2713f398d1a3e6877186b829).
// Rules 601.2b/c/f-h, 700.2a/c, and 702.42a-b require choosing the mode(s)
// and only their targets while casting, paying {2} to choose all modes, and
// resolving the modes in printed order. Rules 608.2b-c recheck targets and
// follow printed instructions; 615.1, 615.3-7 define the five-damage shield
// and its duration; 514.2 ends this-turn effects during cleanup. Rule 119.1c
// sets the Commander starting life total to 40; rule 120.3e means creature
// damage not prevented is marked.
func TestAbunasChantModesAndEntwine(t *testing.T) {
	registry := cards.NewDefaultRegistry()
	def, err := registry.LookupOracleID("2d4721f1-1a49-45aa-99d5-ab8c6f3f3ab6")
	if err != nil {
		t.Fatal(err)
	}
	if def.Name != "Abuna's Chant" {
		t.Fatalf("Oracle ID lookup returned %q", def.Name)
	}

	for _, tt := range []struct {
		name        string
		modes       []int
		genericMana int
		target      bool
		cast        bool
		wantLife    int
		dealDamage  bool
	}{
		{name: "life_mode", modes: []int{0}, genericMana: 3, cast: true, wantLife: 45},
		{name: "prevention_mode", modes: []int{1}, genericMana: 3, target: true, cast: true, wantLife: 40, dealDamage: true},
		{name: "entwined_both_modes", modes: []int{0, 1}, genericMana: 5, target: true, cast: true, wantLife: 45, dealDamage: true},
		{name: "entwine_requires_two_additional_generic_mana", modes: []int{0, 1}, genericMana: 3, target: true},
	} {
		t.Run(tt.name, func(t *testing.T) {
			g := game.NewGame([game.NumPlayers]game.PlayerConfig{})
			target := addCombatCreaturePermanentWithPower(g, game.Player2, 10)
			if tt.dealDamage {
				attacker := addCombatCreaturePermanentWithPower(g, game.Player1, 6)
				g.Combat = &game.CombatState{
					Attackers: []game.AttackDeclaration{{
						Attacker: attacker.ObjectID,
						Target:   game.AttackTarget{Player: game.Player2},
					}},
					Blockers: []game.BlockDeclaration{{Blocker: target.ObjectID, Blocking: attacker.ObjectID}},
				}
			}

			spell := addCardToHand(g, game.Player1, def)
			setMainPhasePriority(g, game.Player1)
			g.Players[game.Player1].ManaPool.Add(mana.C, tt.genericMana)
			g.Players[game.Player1].ManaPool.Add(mana.W, 1)

			var targets []game.Target
			if tt.target {
				targets = []game.Target{game.PermanentTarget(target.ObjectID)}
			}
			engine := NewEngineWithPrograms(nil, registry.Programs())
			cast := engine.applyAction(g, game.Player1, action.CastSpell(spell, targets, 0, tt.modes))
			if !tt.cast {
				if cast || g.Players[game.Player1].ManaPool.Total() != 4 ||
					!g.Players[game.Player1].Hand.Contains(spell) {
					t.Fatal("unpayable entwine should not cast or spend mana")
				}
				return
			}
			if !cast {
				t.Fatal("Abuna's Chant did not cast with the selected mode(s)")
			}
			if got := g.Players[game.Player1].ManaPool.Total(); got != 0 {
				t.Fatalf("mana remaining after cast = %d, want 0", got)
			}

			engine.resolveTopOfStack(g, &TurnLog{})
			if got := g.Players[game.Player1].Life; got != tt.wantLife {
				t.Fatalf("life = %d, want %d", got, tt.wantLife)
			}
			if tt.target {
				if len(g.PreventionShields) != 1 {
					t.Fatalf("prevention shields = %d, want 1", len(g.PreventionShields))
				}
				shield := g.PreventionShields[0]
				if shield.PermanentID != target.ObjectID || shield.Amount != 5 ||
					shield.Duration != game.DurationUntilEndOfTurn {
					t.Fatalf("shield = %+v, want 5 damage to target until end of turn", shield)
				}
				if tt.dealDamage {
					engine.resolveCombatDamage(g, &TurnLog{})
					if target.MarkedDamage != 1 {
						t.Fatalf("target creature marked damage = %d, want 1 after the shield prevents 5 of 6", target.MarkedDamage)
					}
				}
			} else if len(g.PreventionShields) != 0 {
				t.Fatalf("life-only mode created %d prevention shields", len(g.PreventionShields))
			}
		})
	}
}
