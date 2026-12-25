package rules

import (
	"testing"

	"github.com/natefinch/council4/mtg/game"
	"github.com/natefinch/council4/mtg/game/action"
	"github.com/natefinch/council4/mtg/game/cost"
	"github.com/natefinch/council4/mtg/game/mana"
	"github.com/natefinch/council4/mtg/game/types"
	"github.com/natefinch/council4/opt"
)

// Source review: pinned Oracle snapshot (see turn_window_cast_test.go):
// Norritt (35abefe6) and Nettling Imp (54039c4b) require activation before
// attackers, with the latter also restricted to an opponent's turn. Their
// 2013-09-20 rulings specify the first combat. Desert (c74e13eb) uses only the
// end of combat step; its 2024-04-12 ruling says this is after damage. Angus
// Mackenzie (bb3920ac) requires activation before the combat damage step;
// CR 506.8d,e,g and 510.4 put the cutoff before first-strike damage.
// These fixtures isolate activation, not the cards' resolving effects or
// the continuous-control target constraint on Norritt and Nettling Imp.
func TestNamedActivationTurnWindows(t *testing.T) {
	type play struct {
		name string
		pos  timingPosition
		own  bool
		want bool
	}
	beforeAttackers := opt.Val(game.TurnWindow{Relative: game.TurnBeforeAttackers})
	for _, card := range []struct {
		name string
		gate game.Condition
		cost cost.Mana
		play []play
	}{
		{"Norritt", game.Condition{TurnWindow: beforeAttackers}, nil, []play{
			{"own upkeep", upkeepPosition, true, true}, {"opponent precombat main", precombatPosition, false, true},
			{"first combat begins", beginCombatPosition, false, true}, {"declare attackers", attackPosition, false, false},
			{"second combat begins", timingPosition{game.PhaseCombat, game.StepBeginningOfCombat, 2}, false, false},
		}},
		{"Nettling Imp", game.Condition{OpponentTurn: true, TurnWindow: beforeAttackers}, nil, []play{
			{"own upkeep", upkeepPosition, true, false}, {"opponent upkeep", upkeepPosition, false, true},
			{"opponent declare attackers", attackPosition, false, false},
			{"opponent second combat", timingPosition{game.PhaseCombat, game.StepBeginningOfCombat, 2}, false, false},
		}},
		{"Desert", game.Condition{TurnWindow: opt.Val(game.TurnWindow{Step: opt.Val(game.StepEndOfCombat)})}, nil, []play{
			{"before damage", blockPosition, false, false}, {"damage", damagePosition, false, false},
			{"end of combat", endCombatPosition, false, true}, {"postcombat main", postcombatPosition, false, false},
		}},
		{"Angus Mackenzie", game.Condition{TurnWindow: opt.Val(game.TurnWindow{Relative: game.TurnBeforeCombatDamage})}, cost.Mana{cost.G, cost.W, cost.U}, []play{
			{"precombat main", precombatPosition, true, true}, {"declare blockers", blockPosition, false, true},
			{"first strike damage", firstStrikePosition, false, false}, {"normal damage", damagePosition, false, false},
			{"no attackers at end of combat", endCombatPosition, false, false},
			{"later combat before damage", timingPosition{game.PhaseCombat, game.StepDeclareBlockers, 2}, false, false},
		}},
	} {
		t.Run(card.name, func(t *testing.T) {
			for _, p := range card.play {
				t.Run(p.name, func(t *testing.T) {
					g := game.NewGame([game.NumPlayers]game.PlayerConfig{})
					p.pos.set(g)
					g.Turn.ActivePlayer, g.Turn.PriorityPlayer = game.Player2, game.Player1
					if p.own {
						g.Turn.ActivePlayer = game.Player1
					}
					pool := &g.Players[game.Player1].ManaPool
					manaCost := opt.V[cost.Mana]{}
					if card.cost != nil {
						manaCost = opt.Val(card.cost)
						for _, c := range []mana.Color{mana.G, mana.W, mana.U} {
							pool.Add(c, 1)
						}
					}
					def := activatedAbilityPermanent(&game.ActivatedAbility{
						ActivationCondition: opt.Val(card.gate),
						ManaCost:            manaCost,
						AdditionalCosts:     []cost.Additional{{Kind: cost.AdditionalTap}},
						Content:             game.Mode{}.Ability(),
					})
					def.Name = card.name
					if card.name == "Desert" {
						def.Types = []types.Card{types.Land}
					}
					src := addCombatPermanent(g, game.Player1, def)
					e := NewEngine(nil)
					act := action.ActivateAbility(src.ObjectID, 0, nil, 0)
					if got := containsAction(e.legalActions(g, game.Player1), act); got != p.want {
						t.Fatalf("offered = %v, want %v", got, p.want)
					}
					if got := e.applyAction(g, game.Player1, act); got != p.want {
						t.Fatalf("activated = %v, want %v", got, p.want)
					}
					wantMana := len(card.cost)
					if p.want {
						wantMana = 0
					}
					if src.Tapped != p.want || (g.Stack.Size() != 0) != p.want || pool.Total() != wantMana {
						t.Fatal("activation timing disagreed with cost or stack state")
					}
				})
			}
		})
	}
}

// Source review: Lavinia, Foil to Conspiracy (d5435866), pinned Oracle:
// "{T}: Add {C}{C}. Activate only during an opponent's turn." Official
// CR 2026-11-06 117.1d, 602.2 and 605.1a, 605.3a: mana abilities can be
// activated during payment, but the printed restriction still applies.
func TestLaviniaFoilToConspiracyManualAndAutomaticMana(t *testing.T) {
	for _, tc := range []struct {
		name   string
		active game.PlayerID
		want   bool
	}{
		{"own turn", game.Player1, false},
		{"opponent turn", game.Player3, true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			g := game.NewGame([game.NumPlayers]game.PlayerConfig{})
			precombatPosition.set(g)
			g.Turn.ActivePlayer, g.Turn.PriorityPlayer = tc.active, game.Player1
			lavinia := addCombatPermanent(g, game.Player1, &game.CardDef{CardFace: game.CardFace{
				Name: "Lavinia, Foil to Conspiracy", Types: []types.Card{types.Creature},
				Power: opt.Val(game.PT{Value: 2}), Toughness: opt.Val(game.PT{Value: 3}),
				ManaAbilities: []game.ManaAbility{{
					AdditionalCosts:     []cost.Additional{{Kind: cost.AdditionalTap}},
					ActivationCondition: opt.Val(game.Condition{OpponentTurn: true}),
					Content: game.Mode{Sequence: []game.Instruction{{
						Primitive: game.AddMana{Amount: game.Fixed(2), ManaColor: mana.C},
					}}}.Ability(),
				}},
			}})
			e := NewEngine(nil)
			manual := g.Clone()
			act := action.ActivateAbility(lavinia.ObjectID, 0, nil, 0)
			activate, _ := act.ActivateAbilityPayload()
			// Fixed-output mana sources are hidden from the strategic action
			// list; the explicit payment window uses this availability route.
			if e.manualManaActivationAvailable(manual, game.Player1, activate) != tc.want ||
				e.applyAction(manual, game.Player1, act) != tc.want {
				t.Fatal("manual activation did not respect opponent-turn scope")
			}
			wantMana := 0
			if tc.want {
				wantMana = 2
			}
			if manual.Players[game.Player1].ManaPool.Amount(mana.C) != wantMana || manual.Stack.Size() != 0 {
				t.Fatal("manual activation must produce mana without using the stack")
			}
			charge := cost.Mana{cost.C, cost.C}
			if canPayCost(g, game.Player1, &charge) != tc.want ||
				payTestGenericCost(g, game.Player1, &charge) != tc.want || lavinia.Tapped != tc.want ||
				!g.Players[game.Player1].ManaPool.IsEmpty() {
				t.Fatal("automatic payment did not respect opponent-turn scope")
			}
		})
	}
}

// Source review: Naiad of Hidden Coves (dc6ae489), pinned Oracle: spells its
// controller casts during other players' turns cost {1} less. The 2024-11-08
// ruling applies reductions after increases (CR 601.2f).
func TestNaiadOfHiddenCovesStaticTurnCondition(t *testing.T) {
	g := game.NewGame([game.NumPlayers]game.PlayerConfig{})
	precombatPosition.set(g)
	g.Turn.ActivePlayer, g.Turn.PriorityPlayer = game.Player1, game.Player1
	addCombatPermanent(g, game.Player1, &game.CardDef{CardFace: game.CardFace{
		Name: "Naiad of Hidden Coves", Types: []types.Card{types.Creature},
		Power: opt.Val(game.PT{Value: 2}), Toughness: opt.Val(game.PT{Value: 3}),
		StaticAbilities: []game.StaticAbility{{
			Condition: opt.Val(game.Condition{OpponentTurn: true}),
			RuleEffects: []game.RuleEffect{{
				Kind: game.RuleEffectCostModifier, AffectedPlayer: game.PlayerYou,
				CostModifier: game.CostModifier{Kind: game.CostModifierSpell, GenericReduction: 1},
			}},
		}},
	}})
	spell := timingInstant("Spell to discount", game.Condition{}, cost.Mana{cost.O(2)})
	spell.StaticAbilities = nil
	card := addCardToHand(g, game.Player1, spell)
	g.Players[game.Player1].ManaPool.Add(mana.C, 1)
	e := NewEngine(nil)
	act := action.CastSpell(card, nil, 0, nil)
	if containsAction(e.legalActions(g, game.Player1), act) || e.applyAction(g, game.Player1, act) {
		t.Fatal("Naiad discounted a spell on its controller's turn")
	}
	g.Turn.ActivePlayer = game.Player3
	if !containsAction(e.legalActions(g, game.Player1), act) || !e.applyAction(g, game.Player1, act) ||
		!g.Players[game.Player1].ManaPool.IsEmpty() {
		t.Fatal("Naiad did not discount the cast during an opponent's turn")
	}
}
