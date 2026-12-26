package rules

import (
	"testing"

	"github.com/natefinch/council4/mtg/game"
	"github.com/natefinch/council4/mtg/game/action"
	"github.com/natefinch/council4/mtg/game/cost"
	"github.com/natefinch/council4/mtg/game/mana"
	"github.com/natefinch/council4/mtg/game/types"
	"github.com/natefinch/council4/mtg/game/zone"
	"github.com/natefinch/council4/opt"
)

// Source review: Keeper of the Light (Oracle 62d1300f-2b76-42b9-8e6c-f920712cd547).
// Pinned corpus 6da9ced0e19bd384771ab8f14051cc45a8dc90302082b875fa6e039d2399a1b4,
// confirmed 2026-12-26 against https://api.scryfall.com/cards/06eda847-c599-4163-b48b-aa76b153ed86:
// {W}, {T}: As you activate, choose an opponent with more life than you; gain 3 life.
// The 2009-10-01 WotC rulings at the card URL's /rulings say that each activation
// may choose a different opponent and that the comparison matters only at activation.
// Wizards CR effective 2026-11-06, from https://magic.wizards.com/en/rules:
// https://media.wizards.com/2026/downloads/MagicCompRules%2020261106.txt
// 115.1c, 601.2c and 602.2b put target choice at activation, before paying costs
// (601.2f–h); 608.2b still checks ordinary target legality at resolution.
// This is a test-only Engine fixture for the retained #4405 play, not a registered card.
func keeperTargetLifeFixture(t *testing.T, lives [game.NumPlayers]int) (*game.Game, *Engine, *game.Permanent) {
	t.Helper()
	def := &game.CardDef{CardFace: game.CardFace{
		Name:      "Keeper target-life fixture",
		Types:     []types.Card{types.Creature},
		Power:     opt.Val(game.PT{Value: 1}),
		Toughness: opt.Val(game.PT{Value: 2}),
		ActivatedAbilities: []game.ActivatedAbility{{
			ManaCost:        opt.Val(cost.Mana{cost.W}),
			AdditionalCosts: cost.Tap,
			ZoneOfFunction:  zone.Battlefield,
			Content: game.Mode{
				Targets: []game.TargetSpec{{
					MinTargets:                           1,
					MaxTargets:                           1,
					Allow:                                game.TargetAllowPlayer,
					Selection:                            opt.Val(game.Selection{Player: game.PlayerOpponent}),
					MoreLifeThanControllerAtAnnouncement: true,
				}},
				Sequence: []game.Instruction{{
					Primitive: game.GainLife{Amount: game.Fixed(3), Player: game.ControllerReference()},
				}},
			}.Ability(),
		}},
	}}
	if issues := game.ValidateCardDef(def); len(issues) != 0 {
		t.Fatalf("invalid Engine fixture: %+v", issues)
	}
	g := lifeComparisonGame(lives)
	source := addCombatPermanent(g, game.Player1, def)
	setMainPhasePriority(g, game.Player1)
	g.Players[game.Player1].ManaPool.Add(mana.W, 1)
	return g, NewEngine(nil), source
}

func TestKeeperTargetLifeAtActivation(t *testing.T) {
	for _, test := range []struct {
		name string
		life int
	}{
		{"lower_life_opponent_is_not_a_legal_target", 20},
		{"equal_life_opponent_is_not_a_legal_target", 30},
	} {
		t.Run(test.name, func(t *testing.T) {
			g, engine, source := keeperTargetLifeFixture(t, [game.NumPlayers]int{30, test.life, 40, 0})
			if engine.applyAction(g, game.Player1, action.ActivateAbility(
				source.ObjectID, 0, []game.Target{game.PlayerTarget(game.Player2)}, 0,
			)) {
				t.Fatalf("activation accepted target at %d life with activator at 30", test.life)
			}
			if source.Tapped || g.Players[game.Player1].ManaPool.Amount(mana.W) != 1 || g.Stack.Size() != 0 {
				t.Fatal("rejected announcement paid a cost or put an ability on the stack")
			}
		})
	}
	t.Run("higher_life_target_remains_legal_after_life_changes", func(t *testing.T) {
		g, engine, source := keeperTargetLifeFixture(t, [game.NumPlayers]int{30, 20, 40, 0})
		target := game.PlayerTarget(game.Player3)
		if !engine.applyAction(g, game.Player1, action.ActivateAbility(source.ObjectID, 0, []game.Target{target}, 0)) {
			t.Fatal("activation with an opponent at 40 life was rejected while activator had 30")
		}
		if !source.Tapped || g.Players[game.Player1].ManaPool.Amount(mana.W) != 0 {
			t.Fatal("activation did not pay {W} and tap its source")
		}
		top, ok := g.Stack.Peek()
		if !ok || len(top.Targets) != 1 || top.Targets[0] != target {
			t.Fatalf("ability on stack = %+v, want Player3 target", top)
		}
		if lost := loseLife(g, game.Player3, 15); lost != 15 {
			t.Fatalf("life loss before resolution = %d, want 15", lost)
		}
		engine.resolveTopOfStack(g, &TurnLog{})
		if got := g.Players[game.Player1].Life; got != 33 {
			t.Fatalf("activator life after target fell below theirs = %d, want 33", got)
		}
	})
	t.Run("offers_current_targets_and_rejects_stale_replay", func(t *testing.T) {
		g, engine, _ := keeperTargetLifeFixture(t, [game.NumPlayers]int{30, 20, 40, 0})
		actions := engine.legalActivateAbilityActions(g, game.Player1)
		if len(actions) != 1 {
			t.Fatalf("offered %d activations, want exactly one", len(actions))
		}
		activation, ok := actions[0].ActivateAbilityPayload()
		if !ok || len(activation.Targets) != 1 || activation.Targets[0] != game.PlayerTarget(game.Player3) {
			t.Fatalf("offered %+v, want only the higher-life opponent", activation)
		}
		if !engine.applyAction(g.Clone(), game.Player1, actions[0]) {
			t.Fatal("replay rejected a legal announcement on an unchanged clone")
		}
		loseLife(g, game.Player3, 10)
		if n := len(engine.legalActivateAbilityActions(g, game.Player1)); n != 0 {
			t.Fatalf("offered %d activations when there was no higher-life opponent", n)
		}
		if engine.applyAction(g, game.Player1, actions[0]) {
			t.Fatal("replay accepted a stale target that no longer has strictly more life")
		}
	})
	t.Run("departed_opponent_still_prevents_resolution", func(t *testing.T) {
		g, engine, source := keeperTargetLifeFixture(t, [game.NumPlayers]int{30, 20, 40, 0})
		if !engine.applyAction(g, game.Player1, action.ActivateAbility(
			source.ObjectID, 0, []game.Target{game.PlayerTarget(game.Player3)}, 0,
		)) {
			t.Fatal("legal activation rejected")
		}
		eliminatePlayer(g, game.Player3)
		if g.Stack.Size() != 1 {
			t.Fatal("expected the targeted ability to stay on the stack after Player3 departed")
		}
		engine.resolveTopOfStack(g, &TurnLog{})
		if got := g.Players[game.Player1].Life; got != 30 || g.Stack.Size() != 0 {
			t.Fatalf("after illegal target was rechecked, activator life = %d and stack size = %d; want 30 and 0", got, g.Stack.Size())
		}
	})
}
