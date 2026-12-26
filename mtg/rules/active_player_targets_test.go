package rules

import (
	"slices"
	"testing"

	"github.com/natefinch/council4/mtg/game"
	"github.com/natefinch/council4/mtg/game/action"
	"github.com/natefinch/council4/mtg/game/cost"
	"github.com/natefinch/council4/mtg/game/mana"
	"github.com/natefinch/council4/mtg/game/types"
	"github.com/natefinch/council4/mtg/game/zone"
	"github.com/natefinch/council4/opt"
)

// Source review: pinned Oracle corpus SHA-256
// 6da9ced0e19bd384771ab8f14051cc45a8dc90302082b875fa6e039d2399a1b4,
// Delirium Oracle ID a00e5eb6-b916-4cd6-8ff2-c02f4929abc7, printing revision
// c52981ea-1173-4f4b-a929-705a11c6e381: {1}{B}{R} Instant, cast only during
// an opponent's turn; tap a target creature that player controls, have the
// creature deal power-based damage to that player, and prevent all combat
// damage to/from the creature this turn. The 2004-10-04 Wizards ruling at
// https://api.scryfall.com/cards/c52981ea-1173-4f4b-a929-705a11c6e381/rulings
// confirms an already-tapped creature is legal because tapping is an effect.
// Official CR effective 2026-11-06, linked by https://magic.wizards.com/en/rules:
// https://media.wizards.com/2026/downloads/MagicCompRules%2020261106.txt.
// CR 102.1, 117.1a, 117.4 and 500.2 distinguish the active player from the player
// with priority and keep the turn from advancing while the stack is nonempty.
// CR 601.2c/e and 608.2b require this controller restriction at announcement
// and resolution; CR 115.7a/d and 707.10/c require legal new targets, but a
// stack copy isn't cast. CR 800.4j says a departed active player leaves the
// rest of the turn without one. #4401 covers timing and targets, not the
// damage/prevention effects (CR 120.2b, 608.2c/h, 615.1) or registration.
func TestDeliriumActiveTurnTargetProbe(t *testing.T) {
	for _, test := range []struct {
		name       string
		active     game.PlayerID
		activeOnly bool
		relation   game.ControllerRelation
		want       []game.PlayerID
	}{
		{"player two active", game.Player2, true, game.ControllerAny, []game.PlayerID{game.Player2}},
		{"player three active in end step", game.Player3, true, game.ControllerAny, []game.PlayerID{game.Player3}},
		{"casters own turn", game.Player1, true, game.ControllerAny, nil},
		{"you control unchanged", game.Player2, false, game.ControllerYou, []game.PlayerID{game.Player1}},
		{"any opponent unchanged", game.Player2, false, game.ControllerOpponent, []game.PlayerID{game.Player2, game.Player3}},
		{"any creature unchanged", game.Player2, false, game.ControllerAny, []game.PlayerID{game.Player1, game.Player2, game.Player3}},
	} {
		t.Run(test.name, func(t *testing.T) {
			engine, g := activePlayerTargetGame(test.active)
			if test.active == game.Player3 {
				g.Turn.Phase = game.PhaseEnding
				g.Turn.Step = game.StepEnd
			}
			var candidates []*game.Permanent
			for _, seat := range []game.PlayerID{game.Player1, game.Player2, game.Player3} {
				candidates = append(candidates, addCombatPermanent(g, seat, creatureWithPT("Creature", 2, 2)))
			}
			candidates[1].Tapped = true
			noncreature := addCombatPermanent(g, test.active, &game.CardDef{CardFace: game.CardFace{
				Name: "Artifact", Types: []types.Card{types.Artifact},
			}})
			spell := addCardToHand(g, game.Player1, activePlayerTapSpell(test.activeOnly, test.relation))
			fuseAddMana(g, game.Player1, mana.C, mana.B, mana.R)
			legal := engine.legalActions(g, game.Player1)
			for _, candidate := range append(candidates, noncreature) {
				cast := action.CastSpell(spell, []game.Target{game.PermanentTarget(candidate.ObjectID)}, 0, nil)
				want := candidate != noncreature && slices.Contains(test.want, candidate.Controller)
				if got := containsAction(legal, cast); got != want {
					t.Fatalf("offered cast targeting object %d controlled by player %d = %v, want %v", candidate.ObjectID, candidate.Controller, got, want)
				}
				if !want && engine.applyAction(g, game.Player1, cast) {
					t.Fatal("direct announcement accepted a target or timing not offered by legal actions")
				}
			}
			if g.Stack.Size() != 0 || !g.Players[game.Player1].Hand.Contains(spell) || g.Players[game.Player1].ManaPool.Total() != 3 {
				t.Fatal("rejected announcement changed the stack, source zone, or mana")
			}
		})
	}
}

func TestActivePlayerPermanentTargetRecheckedOnResolution(t *testing.T) {
	engine, g := activePlayerTargetGame(game.Player2)
	subject := addCombatPermanent(g, game.Player3, creatureWithPT("Borrowed creature", 2, 2))
	changeControl := func(state *game.Game, player game.PlayerID) {
		t.Helper()
		addEffectSpellToStack(state, player, game.ApplyContinuous{
			Object: opt.Val(game.TargetPermanentReference(0)),
			ContinuousEffects: []game.ContinuousEffect{{
				Layer: game.LayerControl, NewController: opt.Val(player),
			}},
			Duration: game.DurationPermanent,
		}, []game.Target{game.PermanentTarget(subject.ObjectID)})
		engine.resolveTopOfStack(state, &TurnLog{})
		target, _ := permanentByObjectID(state, subject.ObjectID)
		if effectiveController(state, target) != player {
			t.Fatal("control-changing effect failed")
		}
	}
	changeControl(g, game.Player2)
	spell := addCardToHand(g, game.Player1, activePlayerTapSpell(true, game.ControllerAny))
	fuseAddMana(g, game.Player1, mana.C, mana.B, mana.R)
	cast := action.CastSpell(spell, []game.Target{game.PermanentTarget(subject.ObjectID)}, 0, nil)
	if !containsAction(engine.legalActions(g, game.Player1), cast) || !engine.applyAction(g, game.Player1, cast) {
		t.Fatal("announcement did not see the active player's control-layer effect")
	}
	for _, test := range []struct {
		name         string
		controllers  []game.PlayerID
		wantResolved bool
	}{
		{"still controlled by active player", nil, true},
		{"now controlled by a different opponent", []game.PlayerID{game.Player3}, false},
		{"control regained before resolution", []game.PlayerID{game.Player3, game.Player2}, true},
	} {
		t.Run(test.name, func(t *testing.T) {
			branch := g.Clone()
			for _, controller := range test.controllers {
				changeControl(branch, controller)
			}
			before := countEventsOfKind(branch.Events, game.EventSpellResolved)
			engine.resolveTopOfStack(branch, &TurnLog{})
			target, _ := permanentByObjectID(branch, subject.ObjectID)
			resolved := countEventsOfKind(branch.Events, game.EventSpellResolved) > before
			if resolved != test.wantResolved || target.Tapped != test.wantResolved ||
				!branch.Players[game.Player1].Graveyard.Contains(spell) {
				t.Fatalf("resolved=%v, tapped=%v, want both %v and spell in graveyard", resolved, target.Tapped, test.wantResolved)
			}
		})
	}
}

func TestActivePlayerPermanentTargetRetargetCopiesAndReplay(t *testing.T) {
	for _, route := range []string{"change original target", "copy controlled by active player", "storm"} {
		t.Run(route, func(t *testing.T) {
			engine, g := activePlayerTargetGame(game.Player2)
			initial := addCombatPermanent(g, game.Player2, creatureWithPT("Initial target", 2, 2))
			alternate := addCombatPermanent(g, game.Player2, creatureWithPT("Other legal target", 2, 2))
			addCombatPermanent(g, game.Player3, creatureWithPT("Nonactive opponent's creature", 2, 2))
			def := activePlayerTapSpell(true, game.ControllerAny)
			if route == "storm" {
				def.StaticAbilities = append(def.StaticAbilities, game.StormStaticBody)
				prior := addCardToHand(g, game.Player1, simpleGainLifeInstant("Prior cast"))
				if !engine.applyAction(g, game.Player1, action.CastSpell(prior, nil, 0, nil)) {
					t.Fatal("could not cast prior spell for storm")
				}
				engine.resolveTopOfStack(g, &TurnLog{})
			}
			spell := addCardToHand(g, game.Player1, def)
			fuseAddMana(g, game.Player1, mana.C, mana.B, mana.R)
			first := game.PermanentTarget(initial.ObjectID)
			want := game.PermanentTarget(alternate.ObjectID)
			if !engine.applyAction(g, game.Player1, action.CastSpell(spell, []game.Target{first}, 0, nil)) {
				t.Fatal("original cast failed")
			}
			original, _ := g.Stack.Peek()
			chooser := game.Player2
			switch route {
			case "storm":
				chooser = game.Player1
				if !engine.putTriggeredAbilitiesOnStack(g) {
					t.Fatal("storm trigger was not put on the stack")
				}
			case "copy controlled by active player":
				addEffectSpellToStack(g, chooser, game.CopyStackObject{
					Object: game.TargetStackObjectReference(0), MayChooseNewTargets: true,
				}, []game.Target{game.StackObjectTarget(original.ID)})
			}
			var agents [game.NumPlayers]PlayerAgent
			agents[chooser] = &authoredCopyChoiceAgent{choose: func(req game.ChoiceRequest) []int {
				var selection []int
				for _, option := range req.Options {
					for _, target := range option.Targets {
						if target != first && target != want {
							t.Fatal("retarget offered a nonactive player's creature")
						}
						if target == want {
							selection = []int{option.Index}
						}
					}
				}
				if len(selection) == 0 {
					t.Fatal("retarget did not offer the active player's alternate creature")
				}
				return selection
			}}
			isCopy := route != "change original target"
			castCount := spellCastEventCount(g)
			run := func(state *game.Game, players [game.NumPlayers]PlayerAgent, log *TurnLog) {
				t.Helper()
				if isCopy {
					engine.resolveTopOfStackWithChoices(state, players, log)
				} else {
					obj, _ := state.Stack.Peek()
					if !engine.retargetStackObjectChoice(state, chooser, obj, players, log) {
						t.Fatal("could not change the original target")
					}
				}
				obj, ok := state.Stack.Peek()
				if !ok || obj.Copy != isCopy || !slices.Equal(obj.Targets, []game.Target{want}) ||
					spellCastEventCount(state) != castCount {
					t.Fatal("changed target was not retained or the copy counted as a cast")
				}
				if isCopy && obj.Controller != chooser {
					t.Fatal("copy has the wrong controller")
				}
				engine.resolveTopOfStack(state, log)
				resolved, _ := permanentByObjectID(state, alternate.ObjectID)
				if !resolved.Tapped {
					t.Fatal("retargeted spell didn't resolve against the new target")
				}
				if isCopy {
					remaining, ok := state.Stack.Peek()
					if !ok || !slices.Equal(remaining.Targets, []game.Target{first}) {
						t.Fatal("original spell's target changed when its copy's target changed")
					}
				}
			}
			replay, log := g.Clone(), &TurnLog{}
			run(g, agents, log)
			if len(log.Choices) == 0 {
				t.Fatal("no retarget choice logged for replay")
			}
			run(replay, replayAgentsFromTurnLog(log), &TurnLog{})
		})
	}
}

func TestActivePlayerPermanentTargetResolutionCasts(t *testing.T) {
	for _, route := range []string{"free exile spell", "free exile card copy", "paid graveyard spell"} {
		t.Run(route, func(t *testing.T) {
			engine, g := activePlayerTargetGame(game.Player1)
			own := addCombatPermanent(g, game.Player1, creatureWithPT("Caster's creature", 2, 2))
			valid := addCombatPermanent(g, game.Player2, creatureWithPT("Active opponent's creature", 2, 2))
			addCombatPermanent(g, game.Player3, creatureWithPT("Nonactive opponent's creature", 2, 2))
			def := activePlayerTapSpell(true, game.ControllerAny)
			caster := g.Players[game.Player1]
			cast := func() bool {
				log := &TurnLog{}
				agents := [game.NumPlayers]PlayerAgent{}
				if route == "paid graveyard spell" {
					card := addCardToGraveyard(g, game.Player1, def)
					return engine.castPaidSpellFromSource(g, caster, game.Player1, card, zone.Graveyard, agents, log)
				}
				card := addExiledInstant(g, game.Player1, def)
				if route == "free exile card copy" {
					return engine.castFreeCopyOfCard(g, game.Player1, card, agents, log)
				}
				return engine.castFreeSpellFromSource(g, caster, game.Player1, card, zone.Exile, false, agents, log)
			}
			fuseAddMana(g, game.Player1, mana.C, mana.B, mana.R)
			if cast() || !g.Stack.IsEmpty() || spellCastEventCount(g) != 0 || own.Tapped || caster.ManaPool.Total() != 3 {
				t.Fatal("casting during resolution on the caster's own turn bypassed the timing restriction")
			}
			g.Turn.ActivePlayer = game.Player2
			// Remove the only legal target. Merely having creatures under other
			// controllers must not enable any of the resolution-cast paths.
			valid.PhasedOut = true
			if cast() || !g.Stack.IsEmpty() || spellCastEventCount(g) != 0 || caster.ManaPool.Total() != 3 {
				t.Fatal("resolution cast accepted a creature not controlled by the active player")
			}
			valid.PhasedOut = false
			if !cast() {
				t.Fatal("resolution cast on an opponent's turn with a legal target failed")
			}
			obj, ok := g.Stack.Peek()
			if !ok || !slices.Equal(obj.Targets, []game.Target{game.PermanentTarget(valid.ObjectID)}) || spellCastEventCount(g) != 1 {
				t.Fatal("resolution cast did not announce the active player's creature and count exactly one cast")
			}
			engine.resolveTopOfStack(g, &TurnLog{})
			if !valid.Tapped {
				t.Fatal("resolution cast did not affect its legal target")
			}
		})
	}
}

func activePlayerTargetGame(active game.PlayerID) (*Engine, *game.Game) {
	g := game.NewGame([game.NumPlayers]game.PlayerConfig{})
	setMainPhasePriority(g, game.Player1)
	g.Turn.ActivePlayer = active
	return NewEngine(nil), g
}

func activePlayerTapSpell(activeOnly bool, relation game.ControllerRelation) *game.CardDef {
	return &game.CardDef{CardFace: game.CardFace{
		Name:     "Active-player targeting fixture",
		ManaCost: opt.Val(cost.Mana{cost.O(1), cost.B, cost.R}),
		Types:    []types.Card{types.Instant},
		StaticAbilities: []game.StaticAbility{{
			CastRestriction: opt.Val(game.Condition{OpponentTurn: true}),
		}},
		SpellAbility: opt.Val(game.Mode{
			Targets: []game.TargetSpec{{
				MinTargets: 1, MaxTargets: 1, Allow: game.TargetAllowPermanent,
				ControlledByActivePlayer: activeOnly,
				Selection: opt.Val(game.Selection{
					RequiredTypes: []types.Card{types.Creature},
					Controller:    relation,
				}),
			}},
			Sequence: []game.Instruction{{Primitive: game.Tap{
				Object: game.TargetPermanentReference(0),
			}}},
		}.Ability()),
	}}
}
