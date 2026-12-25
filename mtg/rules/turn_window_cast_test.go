package rules

import (
	"testing"

	"github.com/natefinch/council4/mtg/cards"
	"github.com/natefinch/council4/mtg/game"
	"github.com/natefinch/council4/mtg/game/action"
	"github.com/natefinch/council4/mtg/game/cost"
	"github.com/natefinch/council4/mtg/game/id"
	"github.com/natefinch/council4/mtg/game/mana"
	"github.com/natefinch/council4/mtg/game/types"
	"github.com/natefinch/council4/mtg/game/zone"
	"github.com/natefinch/council4/opt"
)

// Source review: timing-only fixtures from the pinned Scryfall Oracle snapshot
// (SHA-256 6da9ced0e19bd384771ab8f14051cc45a8dc90302082b875fa6e039d2399a1b4).
// Gorilla War Cry (7f738b12), Teleport (39c65d23), Chaotic Strike (061df8e4),
// Jabari's Influence (c9f764d7), Reset (860aa0fe), Necrologia (d3e1f268),
// Siren's Call (51832cfb), and Master Warcraft (a95749cf). The 2013-09-20
// rulings confirm per-combat windows for Gorilla War Cry and Chaotic Strike
// and a first-combat cutoff for Siren's Call and Master Warcraft.
// Official CR effective 2026-11-06 (linked from https://magic.wizards.com/en/rules),
// https://media.wizards.com/2026/downloads/MagicCompRules%2020261106.txt:
// 117.1a, 500.8-9, 503.1-2, 505.1a, 506.8a-g, 508.8, 509.1-2, 510.4,
// 513.1 and 601.3. CR 506.8d uses the first combat for Jabari's Influence;
// CR 503.2 uses the first upkeep for Reset. Neither printing has a ruling.
// Except for Gorilla War Cry's integration proof, the probes are timing-only.

type timingPosition struct {
	phase   game.Phase
	step    game.Step
	combats int
}

var (
	upkeepPosition      = timingPosition{game.PhaseBeginning, game.StepUpkeep, 0}
	drawPosition        = timingPosition{game.PhaseBeginning, game.StepDraw, 0}
	precombatPosition   = timingPosition{game.PhasePrecombatMain, game.StepNone, 0}
	beginCombatPosition = timingPosition{game.PhaseCombat, game.StepBeginningOfCombat, 1}
	attackPosition      = timingPosition{game.PhaseCombat, game.StepDeclareAttackers, 1}
	blockPosition       = timingPosition{game.PhaseCombat, game.StepDeclareBlockers, 1}
	firstStrikePosition = timingPosition{game.PhaseCombat, game.StepFirstStrikeDamage, 1}
	damagePosition      = timingPosition{game.PhaseCombat, game.StepCombatDamage, 1}
	endCombatPosition   = timingPosition{game.PhaseCombat, game.StepEndOfCombat, 1}
	postcombatPosition  = timingPosition{game.PhasePostcombatMain, game.StepNone, 1}
	endPosition         = timingPosition{game.PhaseEnding, game.StepEnd, 1}
	cleanupPosition     = timingPosition{game.PhaseEnding, game.StepCleanup, 1}
)

func (p timingPosition) set(g *game.Game) {
	g.Turn.Phase, g.Turn.Step, g.Turn.CombatPhasesThisTurn = p.phase, p.step, p.combats
}

func timingInstant(name string, condition game.Condition, manaCost cost.Mana) *game.CardDef {
	return &game.CardDef{CardFace: game.CardFace{
		Name: name, Types: []types.Card{types.Instant}, ManaCost: opt.Val(manaCost),
		StaticAbilities: []game.StaticAbility{{CastRestriction: opt.Val(condition)}},
		SpellAbility:    opt.Val(game.Mode{}.Ability()),
	}}
}

func gorillaWarCryTimingFixture() *game.CardDef {
	return timingInstant("Gorilla War Cry", game.Condition{
		TurnWindow: opt.Val(game.TurnWindow{Phase: opt.Val(game.PhaseCombat), Relative: game.TurnBeforeBlockersInCombat}),
	}, cost.Mana{cost.O(1), cost.R})
}

// Source review: pinned Oracle corpus SHA-256
// 6da9ced0e19bd384771ab8f14051cc45a8dc90302082b875fa6e039d2399a1b4;
// Gorilla War Cry Oracle ID 60a7f61c-41ad-4dce-b556-a99bf38c3d73, printing
// 7f738b12-8664-4f27-a006-c4574a71885a (ME4 #124), {1}{R} Instant. Oracle:
// "Cast this spell only during combat before blockers are declared. All
// creatures gain menace until end of turn. (They can't be blocked except by
// two or more creatures.) Draw a card at the beginning of the next turn's
// upkeep."
//
// Scryfall rulings URI
// https://api.scryfall.com/cards/7f738b12-8664-4f27-a006-c4574a71885a/rulings,
// retrieved 2026-12-25; its single WotC ruling dated 2013-09-20 states:
// "If a turn has multiple combat phases, this spell can be cast during any of
// them as long as it's before the beginning of that phase's Declare Blockers
// Step."
//
// Official Wizards Comprehensive Rules effective 2026-11-06, linked from
// https://magic.wizards.com/en/rules and read at
// https://media.wizards.com/2026/downloads/MagicCompRules%2020261106.txt
// (SHA-256 524f5195a1e5f54bb13c735edf399ac717a4458e2713f398d1a3e6877186b829).
// Read CR 117.1a, 503.1, 503.1a, 506.8b, 506.8c, 506.8e, 508.8, 603.7a-d,
// 611.2a/c and 702.111a-c: the spell is cast with priority in any combat before blockers,
// its resolution grants menace to the affected creature set until end of turn,
// and creates a one-shot draw trigger for its controller at the next upkeep.
func TestGorillaWarCryPaidCombatAndNextUpkeep(t *testing.T) {
	t.Run("Gorilla War Cry", func(t *testing.T) {
		def, err := cards.NewDefaultRegistry().LookupOracleID("60a7f61c-41ad-4dce-b556-a99bf38c3d73")
		if err != nil {
			t.Fatalf("lookup Gorilla War Cry by Oracle ID: %v", err)
		}
		if def.Name != "Gorilla War Cry" {
			t.Fatalf("Oracle identity resolved to %q, want Gorilla War Cry", def.Name)
		}

		g := game.NewGame([game.NumPlayers]game.PlayerConfig{})
		g.Turn.ActivePlayer, g.Turn.PriorityPlayer = game.Player1, game.Player1
		beginCombatPosition.set(g)
		e := NewEngine(nil)
		ally, opponent := addCreaturePermanent(g, game.Player1), addCreaturePermanent(g, game.Player2)
		drawn := addCardToLibrary(g, game.Player1, &game.CardDef{CardFace: game.CardFace{Name: "Next upkeep draw"}})
		card := addCardToHand(g, game.Player1, def)
		pool := &g.Players[game.Player1].ManaPool
		pool.Add(mana.C, 1)
		pool.Add(mana.R, 1)
		cast := action.CastSpell(card, nil, 0, nil)
		for _, tc := range []struct {
			name string
			pos  timingPosition
		}{
			{name: "precombat main", pos: precombatPosition},
			{name: "declare blockers", pos: blockPosition},
		} {
			probe := g.Clone()
			tc.pos.set(probe)
			if containsAction(e.legalActions(probe, game.Player1), cast) {
				t.Fatalf("Gorilla War Cry was castable during %s", tc.name)
			}
		}
		if !e.applyAction(g, game.Player1, cast) || !pool.IsEmpty() {
			t.Fatal("could not cast Gorilla War Cry for {1}{R} in beginning of combat")
		}
		e.resolveTopOfStack(g, &TurnLog{})
		if !hasKeyword(g, ally, game.Menace) || !hasKeyword(g, opponent, game.Menace) ||
			g.Players[game.Player1].Hand.Contains(drawn) {
			t.Fatal("resolution should give both creatures menace without drawing yet")
		}
		e.runEndingPhase(g, allPassAgents())
		if hasKeyword(g, ally, game.Menace) || hasKeyword(g, opponent, game.Menace) ||
			g.Players[game.Player1].Hand.Contains(drawn) {
			t.Fatal("menace should expire through cleanup without drawing")
		}
		e.advanceToNextTurn(g)
		e.runUpkeepStep(g, allPassAgents(), &TurnLog{})
		if g.Turn.ActivePlayer != game.Player2 || !g.Players[game.Player1].Hand.Contains(drawn) {
			t.Fatal("Gorilla War Cry should draw for its caster during the next player's upkeep")
		}
	})
}

func TestGorillaWarCryBeforeBlockersCastRoutes(t *testing.T) {
	for _, route := range []string{"priority hand", "paid instruction", "free instruction", "cast card copy"} {
		t.Run(route, func(t *testing.T) {
			for _, tc := range []struct {
				name string
				pos  timingPosition
				want bool
			}{
				{"precombat main", precombatPosition, false},
				{"beginning of combat", beginCombatPosition, true},
				{"declare attackers", attackPosition, true},
				{"declare blockers", blockPosition, false},
				{"first strike damage", firstStrikePosition, false},
				{"damage", damagePosition, false},
				{"end of combat when blockers skipped", endCombatPosition, false},
				{"postcombat main", postcombatPosition, false},
				{"extra combat before blockers", timingPosition{game.PhaseCombat, game.StepDeclareAttackers, 2}, true},
			} {
				t.Run(tc.name, func(t *testing.T) {
					g := game.NewGame([game.NumPlayers]game.PlayerConfig{})
					tc.pos.set(g)
					g.Turn.ActivePlayer, g.Turn.PriorityPlayer = game.Player2, game.Player1
					p := g.Players[game.Player1]
					p.ManaPool.Add(mana.C, 1)
					p.ManaPool.Add(mana.R, 1)
					e := NewEngine(nil)
					def := gorillaWarCryTimingFixture()
					var card id.ID
					var got bool
					var paid bool
					switch route {
					case "priority hand":
						card = addCardToHand(g, game.Player1, def)
						act := action.CastSpell(card, nil, 0, nil)
						if containsAction(e.legalActions(g, game.Player1), act) != tc.want {
							t.Fatal("incorrect priority action enumeration")
						}
						got = e.applyAction(g, game.Player1, act)
						paid = true
					case "paid instruction":
						card = addCardToGraveyard(g, game.Player1, def)
						got = e.castPaidSpellFromSource(g, p, game.Player1, card, zone.Graveyard, allPassAgents(), &TurnLog{})
						paid = true
					case "free instruction":
						card = addCardToExile(g, game.Player1, def)
						got = e.castFreeSpellFromSource(g, p, game.Player1, card, zone.Exile, false, allPassAgents(), &TurnLog{})
					case "cast card copy":
						card = addCardToExile(g, game.Player2, def)
						got = castExiledCardCopy(e, g, game.Player1, card, nil)
						if !g.Players[game.Player2].Exile.Contains(card) {
							t.Fatal("casting a copy moved the original")
						}
					}
					if got != tc.want {
						t.Fatalf("cast = %v, want %v", got, tc.want)
					}
					castEvent := eventKindController(game.EventSpellCast, game.Player1)
					top, stacked := g.Stack.Peek()
					if stacked != got || eventsThisTurnWindow(g).any(castEvent) != got {
						t.Fatal("cast legality disagreed with stack or cast history")
					}
					wantMana := 2
					if got && paid {
						wantMana = 0
					}
					if p.ManaPool.Total() != wantMana {
						t.Fatalf("pool = %d, want %d", p.ManaPool.Total(), wantMana)
					}
					if got && route == "priority hand" {
						// Copying a spell already on the stack is not casting it.
						blockPosition.set(g)
						if copied := copyStackObject(e, g, top); copied == nil || !copied.Copy ||
							eventsThisTurnWindow(g).count(castEvent) != 1 {
							t.Fatal("stack copy was restricted or counted as a second cast")
						}
					}
				})
			}
		})
	}
}

func TestNamedSpellTurnWindows(t *testing.T) {
	exact := func(step game.Step) opt.V[game.TurnWindow] {
		return opt.Val(game.TurnWindow{Step: opt.Val(step)})
	}
	relative := func(w game.TurnWindowRelative) opt.V[game.TurnWindow] {
		return opt.Val(game.TurnWindow{Relative: w})
	}
	type play struct {
		name  string
		pos   timingPosition
		own   bool
		setup func(*game.Game)
		want  bool
	}
	other := func(name string, pos timingPosition, want bool) play {
		return play{name: name, pos: pos, want: want}
	}
	afterUpkeep := func(g *game.Game) { g.Turn.UpkeepStepsThisTurn = 1 }
	for _, card := range []struct {
		name  string
		gate  game.Condition
		plays []play
	}{
		{"Teleport", game.Condition{TurnWindow: exact(game.StepDeclareAttackers)}, []play{
			other("before attackers", beginCombatPosition, false), other("attackers", attackPosition, true),
			other("blockers", blockPosition, false),
		}},
		{"Chaotic Strike", game.Condition{TurnWindow: relative(game.TurnAfterBlockersInCombat)}, []play{
			other("attackers", attackPosition, false), other("blockers", blockPosition, true),
			other("first strike", firstStrikePosition, true), other("damage", damagePosition, true),
			{name: "end of combat after blockers", pos: endCombatPosition, want: true, setup: func(g *game.Game) {
				g.Combat = &game.CombatState{DeclareBlockersStepStarted: true}
			}},
			{name: "end of combat with skipped blockers", pos: endCombatPosition, setup: func(g *game.Game) {
				g.Combat = &game.CombatState{}
			}},
			other("blockers in extra combat", timingPosition{game.PhaseCombat, game.StepDeclareBlockers, 2}, true),
			other("main phase", postcombatPosition, false),
		}},
		{"Jabari's Influence", game.Condition{TurnWindow: relative(game.TurnAfterCombat)}, []play{
			other("before combat", precombatPosition, false), other("first combat has not ended", endCombatPosition, false),
			other("after combat", postcombatPosition, true), other("end step", endPosition, true),
			{name: "pending combat after another main", pos: postcombatPosition, want: true, setup: func(g *game.Game) {
				g.Turn.ExtraPhases = []game.Phase{game.PhasePostcombatMain, game.PhaseCombat}
			}},
			{name: "regular combat still to come", pos: postcombatPosition, want: true, setup: func(g *game.Game) {
				g.Turn.MainPhaseContinuation = opt.Val(game.PhaseCombat)
			}},
		}},
		{"Reset", game.Condition{OpponentTurn: true, TurnWindow: relative(game.TurnAfterUpkeep)}, []play{
			{name: "opponent first upkeep", pos: upkeepPosition, setup: afterUpkeep},
			{name: "opponent draw", pos: drawPosition, setup: afterUpkeep, want: true},
			{name: "opponent end step", pos: endPosition, setup: afterUpkeep, want: true},
			{name: "own draw", pos: drawPosition, setup: afterUpkeep, own: true},
		}},
		{"Necrologia", game.Condition{SourceControllerTurn: true, TurnWindow: exact(game.StepEnd)}, []play{
			{name: "own end step", pos: endPosition, own: true, want: true}, other("opponent end step", endPosition, false),
			{name: "own cleanup", pos: cleanupPosition, own: true}, {name: "own main", pos: postcombatPosition, own: true},
		}},
		{"Siren's Call", game.Condition{OpponentTurn: true, TurnWindow: relative(game.TurnBeforeAttackers)}, []play{
			other("opponent upkeep", upkeepPosition, true), other("opponent main", precombatPosition, true),
			other("opponent beginning of first combat", beginCombatPosition, true),
			other("opponent beginning of second combat", timingPosition{game.PhaseCombat, game.StepBeginningOfCombat, 2}, false),
			other("opponent declare attackers", attackPosition, false), {name: "own upkeep", pos: upkeepPosition, own: true},
		}},
		{"Master Warcraft", game.Condition{TurnWindow: relative(game.TurnBeforeAttackers)}, []play{
			{name: "own main", pos: precombatPosition, own: true, want: true},
			other("opponent beginning of combat", beginCombatPosition, true), other("opponent attackers", attackPosition, false),
		}},
	} {
		t.Run(card.name, func(t *testing.T) {
			for _, p := range card.plays {
				t.Run(p.name, func(t *testing.T) {
					g := game.NewGame([game.NumPlayers]game.PlayerConfig{})
					p.pos.set(g)
					g.Turn.ActivePlayer, g.Turn.PriorityPlayer = game.Player2, game.Player1
					if p.own {
						g.Turn.ActivePlayer = game.Player1
					}
					if p.setup != nil {
						p.setup(g)
					}
					def := timingInstant(card.name, card.gate, cost.Mana{cost.O(1)})
					cardID := addCardToHand(g, game.Player1, def)
					g.Players[game.Player1].ManaPool.Add(mana.C, 1)
					e := NewEngine(nil)
					act := action.CastSpell(cardID, nil, 0, nil)
					if got := containsAction(e.legalActions(g, game.Player1), act); got != p.want {
						t.Fatalf("offered = %v, want %v", got, p.want)
					}
					if got := e.applyAction(g, game.Player1, act); got != p.want {
						t.Fatalf("cast = %v, want %v", got, p.want)
					}
				})
			}
		})
	}
}

func TestJabarisInfluenceAfterFirstCombat(t *testing.T) {
	g := game.NewGame([game.NumPlayers]game.PlayerConfig{})
	g.Turn.ActivePlayer = game.Player2
	def := timingInstant("Jabari's Influence", game.Condition{
		TurnWindow: opt.Val(game.TurnWindow{Relative: game.TurnAfterCombat}),
	}, cost.Mana{cost.O(3), cost.W, cost.W})
	act := action.CastSpell(addCardToHand(g, game.Player1, def), nil, 0, nil)
	g.Players[game.Player1].ManaPool.AddPersistent(mana.C, 3)
	g.Players[game.Player1].ManaPool.AddPersistent(mana.W, 2)
	e := NewEngine(nil)
	agents := allPassAgents()
	seen := make(map[string]bool)
	agents[game.Player1] = timingPriorityProbe(func(obs PlayerObservation) {
		var name string
		switch {
		case obs.Turn.Step == game.StepEndOfCombat && g.Turn.CombatPhasesThisTurn == 1:
			name = "first combat end step"
		case obs.Turn.Phase == game.PhasePostcombatMain && g.Turn.CombatPhasesThisTurn == 1:
			name = "main between combats"
		case obs.Turn.Step == game.StepBeginningOfCombat && g.Turn.CombatPhasesThisTurn == 2:
			name = "second combat begins"
		default:
			return
		}
		if !seen[name] {
			seen[name] = true
			t.Run(name, func(t *testing.T) {
				assertTimingCast(t, e, g, act, name != "first combat end step")
			})
		}
	})
	log := &TurnLog{}
	e.runMainPhase(g, agents, game.PhasePrecombatMain, log)
	g.Turn.ExtraPhases = []game.Phase{game.PhasePostcombatMain, game.PhaseCombat}
	e.runCombatPhase(g, agents, log)
	e.runExtraPhases(g, agents, log)
	if len(seen) != 3 {
		t.Fatalf("did not visit all three priority windows: %v", seen)
	}
}

func TestResetAfterFirstUpkeep(t *testing.T) {
	for _, active := range []game.PlayerID{game.Player1, game.Player2} {
		own := active == game.Player1
		name := "opponent turn"
		if own {
			name = "own turn"
		}
		t.Run(name, func(t *testing.T) {
			g := game.NewGame([game.NumPlayers]game.PlayerConfig{})
			g.Turn.ActivePlayer = active
			g.Turn.ExtraUpkeepSteps = 1
			g.Turn.ExtraPhases = []game.Phase{game.PhaseBeginning}
			stockPlayForwardLibrary(g, active, 2)
			def := timingInstant("Reset", game.Condition{
				OpponentTurn: true, TurnWindow: opt.Val(game.TurnWindow{Relative: game.TurnAfterUpkeep}),
			}, cost.Mana{cost.U, cost.U})
			act := action.CastSpell(addCardToHand(g, game.Player1, def), nil, 0, nil)
			g.Players[game.Player1].ManaPool.AddPersistent(mana.U, 2)
			e := NewEngine(nil)
			agents := allPassAgents()
			upkeeps := [...]string{"first upkeep", "second upkeep", "extra beginning phase upkeep"}
			seen := make(map[int]bool)
			agents[game.Player1] = timingPriorityProbe(func(obs PlayerObservation) {
				n := g.Turn.UpkeepStepsThisTurn
				if obs.Turn.Step != game.StepUpkeep || seen[n] {
					return
				}
				if n < 1 || n > len(upkeeps) {
					t.Fatalf("unexpected upkeep count: %d", n)
				}
				seen[n] = true
				t.Run(upkeeps[n-1], func(t *testing.T) {
					assertTimingCast(t, e, g, act, !own && n > 1)
				})
			})
			log := &TurnLog{}
			e.runBeginningPhase(g, agents, log)
			e.runExtraPhases(g, agents, log)
			if len(seen) != len(upkeeps) {
				t.Fatalf("did not visit all three real upkeeps: %v", seen)
			}
		})
	}
}

// Cast on a branch to keep probing the same card across real priority windows.
func assertTimingCast(t *testing.T, e *Engine, g *game.Game, act action.Action, want bool) {
	t.Helper()
	branch := g.Clone()
	offered := containsAction(e.legalActions(branch, game.Player1), act)
	cast := e.applyAction(branch, game.Player1, act)
	if offered != want || cast != want {
		t.Fatalf("offered = %v, cast = %v, want %v", offered, cast, want)
	}
}
