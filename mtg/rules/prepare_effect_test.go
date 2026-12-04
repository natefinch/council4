package rules

import (
	"slices"
	"testing"

	"github.com/natefinch/council4/mtg/cardprogram"
	"github.com/natefinch/council4/mtg/game"
	"github.com/natefinch/council4/mtg/game/action"
	"github.com/natefinch/council4/mtg/game/cost"
	"github.com/natefinch/council4/mtg/game/mana"
	"github.com/natefinch/council4/mtg/game/types"
	"github.com/natefinch/council4/mtg/game/zone"
	"github.com/natefinch/council4/opt"
)

// Source review: Paradox Shaper // Omit Variables, Scryfall pinned printing
// e61b9d48-0ace-4453-afe0-a1024444bac0 (Oracle ID 511951ed-fbff-4e44-9429-27f237496672).
// “At the beginning of your upkeep, if this creature isn't prepared, it becomes
// prepared.” Omit Variables is a {U/B} sorcery: “Mill three cards.” Rulings
// dated 2026-08-21 at https://api.scryfall.com/cards/e61b9d48-0ace-4453-afe0-a1024444bac0/rulings
// confirm preparation creates one copy in exile and casting it unprepares the
// creature. Wizards CR 2026-11-06, 503.1a, 603.4, 608.2h, 723.3a–c, 601.2i:
// upkeep triggers stack before priority; the condition is checked twice; a
// permanent cannot gain the designation twice; its controller casts the copy
// from exile, losing the designation when the spell becomes cast. This is a
// test-only fixture for #40, not a registered card.
func prepareUpkeepFixture(t *testing.T) (*game.Game, *Engine, *game.Permanent) {
	t.Helper()
	ref := game.ProgramReference{ID: "test/prepare-upkeep", Version: "1"}
	catalog, err := cardprogram.NewCatalog([]cardprogram.Program{{
		Reference: ref,
		Resolve: func(ctx cardprogram.Context) error {
			_, err := ctx.Execute(game.Prepare{Object: game.SourcePermanentReference()})
			return err
		},
	}})
	if err != nil {
		t.Fatal(err)
	}
	hybrid := cost.HybridMana(mana.U, mana.B)
	def := &game.CardDef{
		CardFace: game.CardFace{
			Name:      "Paradox Shaper",
			ManaCost:  opt.Val(cost.Mana{cost.O(1), hybrid}),
			Types:     []types.Card{types.Creature},
			Power:     opt.Val(game.PT{Value: 1}),
			Toughness: opt.Val(game.PT{Value: 3}),
			TriggeredAbilities: []game.TriggeredAbility{{
				Trigger: game.TriggerCondition{
					Type: game.TriggerAt,
					Pattern: game.TriggerPattern{
						Event: game.EventBeginningOfStep, Controller: game.TriggerControllerYou, Step: game.StepUpkeep,
					},
					InterveningCondition: opt.Val(game.Condition{SourceNotPrepared: true}),
				},
				Content: game.Mode{Program: ref}.Ability(),
			}},
		},
		Layout: game.LayoutPrepare,
		Alternate: opt.Val(game.CardFace{
			Name:     "Omit Variables",
			ManaCost: opt.Val(cost.Mana{hybrid}),
			Types:    []types.Card{types.Sorcery},
			SpellAbility: opt.Val(game.Mode{Sequence: []game.Instruction{{
				Primitive: game.MoveTopOfLibrary{
					Player: game.ControllerReference(), Destination: zone.Graveyard, Amount: game.Fixed(3),
				},
			}}}.Ability()),
		}),
	}
	g := game.NewGame([game.NumPlayers]game.PlayerConfig{})
	g.Turn.ActivePlayer, g.Turn.PriorityPlayer = game.Player1, game.Player1
	g.Turn.Phase, g.Turn.Step = game.PhaseBeginning, game.StepUpkeep
	return g, NewEngineWithPrograms(nil, catalog), addCombatPermanent(g, game.Player1, def)
}

func TestPrepareEffectAtUpkeepMakesSpellCopyCastable(t *testing.T) {
	g, engine, permanent := prepareUpkeepFixture(t)
	island := addBasicLandPermanent(g, game.Player1, types.Island)
	for range 4 {
		addCardToLibraryNamed(g, game.Player1, "Library card")
	}
	cast := action.CastSpellFaceFromZone(permanent.CardInstanceID, zone.Battlefield, game.FaceAlternate, nil, 0, nil)
	canCast := func(g *game.Game) bool {
		return slices.ContainsFunc(engine.legalActions(g, game.Player1), func(got action.Action) bool {
			return actionsEqual(got, cast)
		})
	}

	emitBeginningOfStepEvent(g, game.StepUpkeep)
	if !engine.putTriggeredAbilitiesOnStack(g) || g.Stack.Size() != 1 {
		t.Fatal("unprepared source did not trigger at upkeep")
	}
	engine.resolveTopOfStack(g, &TurnLog{})
	if !permanent.Prepared || canCast(g) {
		t.Fatal("the effect must prepare the source without allowing the sorcery at upkeep")
	}
	emitBeginningOfStepEvent(g, game.StepUpkeep)
	if engine.putTriggeredAbilitiesOnStack(g) {
		t.Fatal("a prepared source triggered at upkeep")
	}

	g.Turn.Phase, g.Turn.Step = game.PhasePrecombatMain, game.StepNone
	if !canCast(g.Clone()) || !canCast(g) || !engine.applyAction(g, game.Player1, cast) {
		t.Fatal("the now-prepared source did not offer a payable sorcery copy in the main phase")
	}
	obj, ok := g.Stack.Peek()
	if !ok || !obj.CastCopy || obj.SourceZone != zone.Exile || permanent.Prepared || !island.Tapped {
		t.Fatalf("cast = %+v, prepared = %v, paid with Island = %v; want a paid copy from exile", obj, permanent.Prepared, island.Tapped)
	}
	engine.resolveTopOfStack(g, &TurnLog{})
	if g.Players[game.Player1].Graveyard.Size() != 3 || g.Players[game.Player1].Library.Size() != 1 ||
		permanentForCard(g, permanent.CardInstanceID) != permanent {
		t.Fatal("the copy must mill three cards without moving its source")
	}
}

func TestPrepareEffectRechecksInterveningCondition(t *testing.T) {
	for _, tt := range []struct {
		name        string
		prepare     bool
		remove      bool
		wantResolve string
	}{
		{name: "prepared in response", prepare: true, wantResolve: "intervening if false"},
		{name: "left unprepared", remove: true, wantResolve: "resolved"},
		{name: "left prepared", prepare: true, remove: true, wantResolve: "intervening if false"},
	} {
		t.Run(tt.name, func(t *testing.T) {
			g, engine, permanent := prepareUpkeepFixture(t)
			emitBeginningOfStepEvent(g, game.StepUpkeep)
			if !engine.putTriggeredAbilitiesOnStack(g) {
				t.Fatal("unprepared source did not trigger at upkeep")
			}
			if tt.prepare {
				// Resolve another prepare effect before the upkeep trigger.
				source := &game.StackObject{SourceID: permanent.ObjectID, Controller: game.Player1}
				resolveInstruction(engine, g, source, game.Prepare{Object: game.SourcePermanentReference()}, &TurnLog{})
				if !permanent.Prepared {
					t.Fatal("the earlier prepare effect failed")
				}
			}
			if tt.remove && !movePermanentToZone(g, permanent, zone.Exile) {
				t.Fatal("could not exile the source in response")
			}
			log := &TurnLog{}
			engine.resolveTopOfStack(g, log)
			if len(log.Resolves) != 1 || log.Resolves[0].Result != tt.wantResolve || permanent.Prepared != tt.prepare {
				t.Fatalf("resolution = %+v, prepared = %t; want %q and prepared = %t",
					log.Resolves, permanent.Prepared, tt.wantResolve, tt.prepare)
			}
		})
	}
}

func TestPrepareEffectRequiresPrepareSpell(t *testing.T) {
	g := game.NewGame([game.NumPlayers]game.PlayerConfig{})
	engine := NewEngine(nil)
	faceDown := addCombatPermanent(g, game.Player1, prepareCard())
	faceDown.FaceDown = true
	for _, permanent := range []*game.Permanent{addCreaturePermanent(g, game.Player1), faceDown} {
		source := &game.StackObject{SourceID: permanent.ObjectID, Controller: game.Player1}
		resolveInstruction(engine, g, source, game.Prepare{Object: game.SourcePermanentReference()}, &TurnLog{})
		if permanent.Prepared {
			t.Fatal("a permanent without a visible prepare spell became prepared")
		}
	}
}
