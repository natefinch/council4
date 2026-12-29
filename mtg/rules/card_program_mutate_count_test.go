package rules

import (
	"testing"

	"github.com/natefinch/council4/mtg/cardprogram"
	"github.com/natefinch/council4/mtg/game"
	"github.com/natefinch/council4/mtg/game/action"
	"github.com/natefinch/council4/mtg/game/color"
	"github.com/natefinch/council4/mtg/game/cost"
	"github.com/natefinch/council4/mtg/game/id"
	"github.com/natefinch/council4/mtg/game/mana"
	"github.com/natefinch/council4/mtg/game/types"
	"github.com/natefinch/council4/mtg/game/zone"
	"github.com/natefinch/council4/opt"
)

// Source review: Huntmaster Liger, Oracle ID
// 38f5e6bf-18a3-4ff3-9726-a25a9715a2d9, printing
// 058d6a7d-12b0-4d82-a5bd-91fa44bbc5e1, in pinned corpus SHA-256
// 6da9ced0e19bd384771ab8f14051cc45a8dc90302082b875fa6e039d2399a1b4:
// mutate {2}{W}; on each mutation, pump other controlled creatures by the
// number of times this creature has mutated until end of turn.
// https://api.scryfall.com/cards/058d6a7d-12b0-4d82-a5bd-91fa44bbc5e1/rulings
// (retrieved 2026-12-29): X and the affected creatures are fixed at resolution.
// Official CR effective 2026-11-06, linked from https://magic.wizards.com/en/rules:
// https://media.wizards.com/2026/downloads/MagicCompRules%2020261106.txt,
// 113.7a and 608.2h (current information or LKI), 611.2c-d (fixed group and X),
// 702.140a-e (mutate cost, target, merge, trigger and abilities), 731.2b-c
// (the result is the same permanent and did not enter). Retrieved 2026-12-29.

type programMutateCountFixture struct {
	g       *game.Game
	engine  *Engine
	base    *game.Permanent
	ally    *game.Permanent
	enemy   *game.Permanent
	ligerID id.ID
	counts  []int
	sources []cardprogram.Source
	views   [][]game.ObjectSnapshot
}

func newProgramMutateCountFixture(t *testing.T) *programMutateCountFixture {
	t.Helper()
	f := &programMutateCountFixture{g: game.NewGame([game.NumPlayers]game.PlayerConfig{})}
	setMainPhasePriority(f.g, game.Player1)
	program := game.ProgramReference{ID: "test/mutate-count", Version: "1"}
	catalog, err := cardprogram.NewCatalog([]cardprogram.Program{{
		Reference: program,
		Resolve: func(ctx cardprogram.Context) error {
			source := ctx.View().Source()
			f.sources = append(f.sources, source)
			count := source.MutateCount
			f.counts = append(f.counts, count)
			permanents, err := ctx.View().Permanents(game.BattlefieldGroup(game.Selection{}))
			if err != nil {
				return err
			}
			f.views = append(f.views, permanents)
			if count == 0 {
				return nil
			}
			_, err = ctx.Execute(game.ApplyContinuous{
				ContinuousEffects: []game.ContinuousEffect{{
					Group: game.PlayerControlledGroupExcluding(
						game.ControllerReference(),
						game.Selection{RequiredTypesAny: []types.Card{types.Creature}},
						game.SourcePermanentReference(),
					),
					Layer: game.LayerPowerToughnessModify, PowerDelta: count, ToughnessDelta: count,
				}},
				Duration: game.DurationUntilEndOfTurn,
			})
			return err
		},
	}})
	if err != nil {
		t.Fatal(err)
	}
	f.engine = NewEngineWithPrograms(nil, catalog)
	creature := func(name string, p, toughness int) *game.CardDef {
		return &game.CardDef{CardFace: game.CardFace{
			Name: name, Types: []types.Card{types.Creature}, Subtypes: []types.Sub{types.Cat},
			Power: opt.Val(game.PT{Value: p}), Toughness: opt.Val(game.PT{Value: toughness}),
		}}
	}
	f.base = addCombatPermanent(f.g, game.Player1, creature("Base Cat", 2, 2))
	f.ally = addCombatPermanent(f.g, game.Player1, creature("Ally Cat", 1, 1))
	f.enemy = addCombatPermanent(f.g, game.Player2, creature("Enemy Cat", 1, 1))
	liger := creature("Huntmaster Liger", 3, 4)
	liger.ManaCost = opt.Val(cost.Mana{cost.O(3), cost.W})
	liger.Colors = []color.Color{color.White}
	liger.StaticAbilities = []game.StaticAbility{game.MutateStaticAbility(cost.Mana{cost.O(2), cost.W})}
	liger.TriggeredAbilities = []game.TriggeredAbility{{
		Trigger: game.TriggerCondition{Type: game.TriggerWhenever, Pattern: game.TriggerPattern{
			Event: game.EventPermanentMutated, Source: game.TriggerSourceSelf,
		}},
		Content: game.Mode{Program: program}.Ability(),
	}}
	f.ligerID = addCardToHand(f.g, game.Player1, liger)
	return f
}

func (f *programMutateCountFixture) mutate(t *testing.T, card id.ID, over bool) {
	t.Helper()
	f.g.Players[game.Player1].ManaPool.Add(mana.C, 2)
	f.g.Players[game.Player1].ManaPool.Add(mana.W, 1)
	before := f.g.Players[game.Player1].ManaPool.Spent()
	if !f.engine.applyAction(f.g, game.Player1, action.CastMutateSpell(card, f.base.ObjectID)) {
		t.Fatal("mutate cast failed")
	}
	if spent := f.g.Players[game.Player1].ManaPool.Spent() - before; spent != 3 {
		t.Fatalf("mana spent = %d, want {2}{W}", spent)
	}
	choice := 1
	if over {
		choice = 0
	}
	f.engine.resolveTopOfStackWithChoices(f.g, [game.NumPlayers]PlayerAgent{
		game.Player1: &choiceOnlyAgent{choices: [][]int{{choice}}},
	}, &TurnLog{})
	f.engine.putTriggeredAbilitiesOnStack(f.g)
}

func (f *programMutateCountFixture) resolveTrigger() {
	f.engine.resolveTopOfStackWithChoices(f.g, simPassPolicies(), &TurnLog{})
}

func (f *programMutateCountFixture) flashMutator() id.ID {
	return addCardToHand(f.g, game.Player1, &game.CardDef{CardFace: game.CardFace{
		Name: "Flash Mutator", Types: []types.Card{types.Creature},
		ManaCost: opt.Val(cost.Mana{cost.O(3), cost.W}),
		Power:    opt.Val(game.PT{Value: 2}), Toughness: opt.Val(game.PT{Value: 2}),
		StaticAbilities: []game.StaticAbility{
			game.FlashStaticBody, game.MutateStaticAbility(cost.Mana{cost.O(2), cost.W}),
		},
	}})
}

func assertProgramMutatePT(t *testing.T, f *programMutateCountFixture, permanent *game.Permanent, power, toughness int) {
	t.Helper()
	if p, q := effectivePower(f.g, permanent), effectiveToughnessMust(t, f.g, permanent); p != power || q != toughness {
		t.Fatalf("%s P/T = %d/%d, want %d/%d", permanentEffectiveName(f.g, permanent), p, q, power, toughness)
	}
}

func assertProgramSnapshotTopOnly(t *testing.T, g *game.Game, snapshots []game.ObjectSnapshot, permanent *game.Permanent) {
	t.Helper()
	for _, snapshot := range snapshots {
		if snapshot.ObjectID != permanent.ObjectID {
			continue
		}
		if snapshot.CardID != permanent.CardInstanceID || len(snapshot.MergedCards) != 0 {
			t.Fatalf("snapshot exposes wrong card or merged components: %+v", snapshot)
		}
		if permanent.Token {
			if len(snapshot.ZoneCards) != 0 {
				t.Fatalf("token top exposed lower cards: %+v", snapshot.ZoneCards)
			}
		} else {
			card, ok := g.GetCardInstance(permanent.CardInstanceID)
			if !ok || len(snapshot.ZoneCards) != 1 ||
				snapshot.ZoneCards[0] != (game.ZoneCardSnapshot{CardID: card.ID, ZoneVersion: card.ZoneVersion}) {
				t.Fatalf("snapshot must expose only the current top card: %+v", snapshot.ZoneCards)
			}
		}
		return
	}
	t.Fatalf("permanent %v missing from program snapshot", permanent.ObjectID)
}

func TestProgramMutateCount(t *testing.T) {
	t.Run("Huntmaster Liger mutate and cleanup", func(t *testing.T) {
		f := newProgramMutateCountFixture(t)
		lowerID := f.base.CardInstanceID
		f.mutate(t, f.ligerID, true)
		if f.base.CardInstanceID != f.ligerID || len(f.base.MergedCards) != 1 {
			t.Fatal("Liger did not merge over the target")
		}
		f.resolveTrigger()
		if len(f.counts) != 1 || f.counts[0] != 1 {
			t.Fatalf("program counts = %v, want [1]", f.counts)
		}
		source := f.sources[0]
		if source.CardID != f.ligerID || source.CardID == lowerID || source.ObjectID == lowerID || source.StackID == lowerID {
			t.Fatal("source metadata exposed the lower component's identity")
		}
		assertProgramSnapshotTopOnly(t, f.g, f.views[0], f.base)
		assertProgramSnapshotTopOnly(t, f.g, f.views[0], f.ally)
		assertProgramMutatePT(t, f, f.ally, 2, 2)
		assertProgramMutatePT(t, f, f.enemy, 1, 1)
		assertProgramMutatePT(t, f, f.base, 3, 4)
		late := addCombatCreaturePermanentWithPower(f.g, game.Player1, 1)
		if got := effectivePower(f.g, late); got != 1 {
			t.Fatalf("later creature power = %d, want 1", got)
		}
		expireCleanupDurations(f.g)
		assertProgramMutatePT(t, f, f.ally, 1, 1)
	})

	t.Run("token lower component counts", func(t *testing.T) {
		f := newProgramMutateCountFixture(t)
		token, ok := createTokenPermanent(f.g, game.Player1, &game.CardDef{CardFace: game.CardFace{
			Name: "Cat Token", Types: []types.Card{types.Creature}, Subtypes: []types.Sub{types.Cat},
			Power: opt.Val(game.PT{Value: 2}), Toughness: opt.Val(game.PT{Value: 2}),
		}})
		if !ok {
			t.Fatal("could not create token")
		}
		f.base = token
		f.mutate(t, f.ligerID, true)
		f.resolveTrigger()
		if len(f.counts) != 1 || f.counts[0] != 1 {
			t.Fatalf("program counts = %v, want [1] for a token component", f.counts)
		}
		assertProgramMutatePT(t, f, f.ally, 2, 2)
	})

	t.Run("count at resolution after another mutation", func(t *testing.T) {
		f := newProgramMutateCountFixture(t)
		f.mutate(t, f.ligerID, false)
		f.mutate(t, f.flashMutator(), true)
		f.resolveTrigger()
		f.resolveTrigger()
		if len(f.counts) != 2 || f.counts[0] != 2 || f.counts[1] != 2 {
			t.Fatalf("program counts = %v, want [2 2]", f.counts)
		}
		for _, source := range f.sources {
			if source.CardID != f.base.CardInstanceID {
				t.Fatalf("program source card %v exposed a lower component, want top %v", source.CardID, f.base.CardInstanceID)
			}
		}
		assertProgramSnapshotTopOnly(t, f.g, f.views[0], f.base)
		assertProgramSnapshotTopOnly(t, f.g, f.views[1], f.base)
		assertProgramMutatePT(t, f, f.ally, 5, 5)
	})

	t.Run("token top hides lower cards", func(t *testing.T) {
		f := newProgramMutateCountFixture(t)
		token, ok := createTokenPermanent(f.g, game.Player1, &game.CardDef{CardFace: game.CardFace{
			Name: "Cat Token", Types: []types.Card{types.Creature}, Subtypes: []types.Sub{types.Cat},
			Power: opt.Val(game.PT{Value: 2}), Toughness: opt.Val(game.PT{Value: 2}),
		}})
		if !ok {
			t.Fatal("could not create token")
		}
		f.base = token
		f.mutate(t, f.ligerID, false)
		f.resolveTrigger()
		if len(f.counts) != 1 || f.counts[0] != 1 || !token.Token {
			t.Fatalf("count = %v, token top = %v", f.counts, token.Token)
		}
		assertProgramSnapshotTopOnly(t, f.g, f.views[0], token)
		assertProgramMutatePT(t, f, f.ally, 2, 2)
	})

	t.Run("other merged permanents also hide lower cards", func(t *testing.T) {
		f := newProgramMutateCountFixture(t)
		source := f.base
		f.mutate(t, f.ligerID, true)
		f.base = f.ally
		f.mutate(t, f.flashMutator(), true)
		f.base = source
		f.resolveTrigger()
		if len(f.counts) != 1 || f.counts[0] != 1 {
			t.Fatalf("counts = %v, want [1]", f.counts)
		}
		assertProgramSnapshotTopOnly(t, f.g, f.views[0], source)
		assertProgramSnapshotTopOnly(t, f.g, f.views[0], f.ally)
		assertProgramSnapshotTopOnly(t, f.g, f.views[0], f.enemy)
	})

	t.Run("destroy before snapshot hides lower cards but retains arrivals", func(t *testing.T) {
		f := newProgramMutateCountFixture(t)
		f.mutate(t, f.ligerID, true)
		stack, ok := f.g.Stack.Peek()
		if !ok {
			t.Fatal("mutate trigger missing")
		}
		ctx := &programContext{engine: f.engine, game: f.g, obj: stack, active: true, log: &TurnLog{}}
		outcome, err := ctx.Destroy(game.Destroy{Object: game.SourcePermanentReference()})
		if err != nil || len(outcome.Members) != 1 || !outcome.Members[0].Moved {
			t.Fatalf("destroy = %+v, %v", outcome, err)
		}
		member := outcome.Members[0]
		if member.Before.CardID != f.ligerID || len(member.Before.MergedCards) != 0 ||
			len(member.Before.ZoneCards) != 1 || member.Before.ZoneCards[0].CardID != f.ligerID {
			t.Fatalf("before snapshot exposed component identities: %+v", member.Before)
		}
		if len(member.Arrivals) != 2 || len(member.Cards) != 2 {
			t.Fatalf("actual public arrivals lost components: %+v", member)
		}
	})

	t.Run("previous effect stays fixed on a later mutation", func(t *testing.T) {
		f := newProgramMutateCountFixture(t)
		f.mutate(t, f.ligerID, true)
		f.resolveTrigger()
		f.mutate(t, f.flashMutator(), false)
		f.resolveTrigger()
		if len(f.counts) != 2 || f.counts[0] != 1 || f.counts[1] != 2 {
			t.Fatalf("program counts = %v, want [1 2]", f.counts)
		}
		assertProgramMutatePT(t, f, f.ally, 4, 4)
	})

	t.Run("source leaves before resolution", func(t *testing.T) {
		f := newProgramMutateCountFixture(t)
		f.mutate(t, f.ligerID, true)
		if !movePermanentToZone(f.g, f.base, zone.Graveyard) {
			t.Fatal("could not move the merged permanent")
		}
		f.resolveTrigger()
		if len(f.counts) != 1 || f.counts[0] != 1 {
			t.Fatalf("program counts = %v, want LKI [1]", f.counts)
		}
		assertProgramMutatePT(t, f, f.ally, 2, 2)
	})

	t.Run("last known top after another mutation and departure", func(t *testing.T) {
		f := newProgramMutateCountFixture(t)
		f.mutate(t, f.ligerID, false)
		f.mutate(t, f.flashMutator(), true)
		top := f.base.CardInstanceID
		if !movePermanentToZone(f.g, f.base, zone.Graveyard) {
			t.Fatal("could not move the merged permanent")
		}
		f.resolveTrigger()
		f.resolveTrigger()
		if len(f.counts) != 2 || f.counts[0] != 2 || f.counts[1] != 2 {
			t.Fatalf("program counts = %v, want LKI [2 2]", f.counts)
		}
		for _, source := range f.sources {
			if source.CardID != top {
				t.Fatalf("last-known source card %v exposed a lower component, want top %v", source.CardID, top)
			}
		}
		assertProgramMutatePT(t, f, f.ally, 5, 5)
	})
}
