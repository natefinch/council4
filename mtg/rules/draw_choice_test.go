package rules

import (
	"fmt"
	"testing"

	"github.com/natefinch/council4/mtg/cardprogram"
	"github.com/natefinch/council4/mtg/game"
	"github.com/natefinch/council4/mtg/game/types"
	"github.com/natefinch/council4/mtg/game/zone"
	"github.com/natefinch/council4/opt"
)

type drawCountPolicy struct {
	simPassPolicy
	answer  int
	request game.ChoiceRequest
}

func (p *drawCountPolicy) ChooseChoice(_ PlayerObservation, request game.ChoiceRequest) []int {
	if request.Kind == game.ChoiceNumber {
		p.request = request
		return []int{p.answer}
	}
	return request.DefaultSelection
}

// The fixture tests the shared resolving operation, not a registered card.
func TestDrawChoiceMaximumResolvingChoice(t *testing.T) {
	tests := []struct {
		name        string
		limit       int
		priorDraws  int
		answer      int
		wantMaximum int
		wantDraws   int
		wantLife    int
	}{
		{"unlimited_choose_two", -1, 0, 2, 2, 2, 0},
		{"unlimited_choose_one", -1, 0, 1, 2, 1, 2},
		{"one_limit_choose_one", 1, 0, 1, 1, 1, 2},
		{"one_limit_already_drawn", 1, 1, 2, 0, 0, 4},
		{"larger_limit_partially_used", 3, 2, 1, 1, 1, 2},
		{"limit_lower_than_prior_draws", 1, 2, 0, 0, 0, 4},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			g := game.NewGame([game.NumPlayers]game.PlayerConfig{})
			for range 5 {
				addCardToLibrary(g, game.Player2, &game.CardDef{CardFace: game.CardFace{Name: "Draw"}})
			}
			e := NewEngine(nil)
			if tt.priorDraws > 0 && !e.drawCards(g, game.Player2, tt.priorDraws, simPassPolicies(), &TurnLog{}) {
				t.Fatal("prior draw failed")
			}
			if tt.limit >= 0 {
				drawLimitPermanent(g, game.Player1, game.PlayerOpponent, tt.limit)
			}
			ref := game.ProgramReference{ID: "test/draw-choice", Version: "1"}
			var retained cardprogram.View
			catalog, err := cardprogram.NewCatalog([]cardprogram.Program{{Reference: ref, Resolve: func(ctx cardprogram.Context) error {
				retained = ctx.View()
				maximum, err := ctx.View().DrawChoiceMaximum(game.Player2, 2)
				if err != nil {
					return err
				}
				chosen, err := ctx.Ask(game.ChoiceRequest{
					Kind: game.ChoiceNumber, Player: game.Player2, DecisionKind: game.DecisionRules,
					MinChoices: 1, MaxChoices: 1,
					NumberRange: opt.Val(game.NumberRange{Minimum: 0, Maximum: opt.Val(maximum)}),
				})
				if err != nil {
					return err
				}
				if _, err := ctx.Execute(game.Draw{Player: game.CapturedPlayerReference(game.Player2), Amount: game.Fixed(chosen[0])}); err != nil {
					return err
				}
				_, err = ctx.Execute(game.GainLife{Player: game.CapturedPlayerReference(game.Player2), Amount: game.Fixed(2 * (2 - chosen[0]))})
				return err
			}}})
			if err != nil {
				t.Fatal(err)
			}
			e = NewEngineWithPrograms(nil, catalog)
			agent := &drawCountPolicy{answer: tt.answer}
			agents := simPassPolicies()
			agents[game.Player2] = agent
			obj := &game.StackObject{ID: g.IDGen.Next(), Kind: game.StackTriggeredAbility, Controller: game.Player1}
			e.resolveAbilityContentWithChoices(g, obj, game.Mode{Program: ref}.Ability(), agents, &TurnLog{})

			if got := agent.request.NumberRange; !got.Exists || !got.Val.Maximum.Exists || got.Val.Maximum.Val != tt.wantMaximum {
				t.Errorf("choice range = %v, want maximum %d", got, tt.wantMaximum)
			}
			if got := g.Players[game.Player2].Hand.Size(); got != tt.priorDraws+tt.wantDraws {
				t.Errorf("hand size = %d, want %d", got, tt.priorDraws+tt.wantDraws)
			}
			if got := g.Players[game.Player2].Life; got != 40+tt.wantLife {
				t.Errorf("life = %d, want %d", got, 40+tt.wantLife)
			}
			if _, err := retained.DrawChoiceMaximum(game.Player2, 2); err == nil {
				t.Error("expired view accepted a draw-choice query")
			}
		})
	}
}

func TestDrawChoiceMaximumRecomputesActiveEffectsAndTurn(t *testing.T) {
	g := game.NewGame([game.NumPlayers]game.PlayerConfig{})
	e := NewEngine(nil)
	addCardToLibrary(g, game.Player2, &game.CardDef{CardFace: game.CardFace{Name: "Prior"}})
	if !e.drawCards(g, game.Player2, 1, simPassPolicies(), &TurnLog{}) {
		t.Fatal("prior draw failed")
	}
	loose := drawLimitPermanent(g, game.Player1, game.PlayerOpponent, 3)
	tight := drawLimitPermanent(g, game.Player1, game.PlayerOpponent, 1)

	ref := game.ProgramReference{ID: "test/draw-choice-recompute", Version: "1"}
	catalog, err := cardprogram.NewCatalog([]cardprogram.Program{{Reference: ref, Resolve: func(ctx cardprogram.Context) error {
		check := func(player game.PlayerID, cap, want int) error {
			got, err := ctx.View().DrawChoiceMaximum(player, cap)
			if err != nil || got != want {
				return fmt.Errorf("player %v maximum %d = %d, %v; want %d", player, cap, got, err, want)
			}
			return nil
		}
		if err := check(game.Player1, 2, 2); err != nil {
			return err
		}
		if err := check(game.Player2, 2, 0); err != nil {
			return err
		}
		shared := drawLimitPermanent(g, game.Player1, game.PlayerAny, 1)
		if err := check(game.Player1, 2, 1); err != nil {
			return err
		}
		if err := check(game.Player2, 2, 0); err != nil {
			return err
		}
		movePermanentToZone(g, shared, zone.Graveyard)
		movePermanentToZone(g, tight, zone.Graveyard)
		if err := check(game.Player2, 2, 2); err != nil {
			return err
		}
		if err := check(game.Player2, 1, 1); err != nil {
			return err
		}
		movePermanentToZone(g, loose, zone.Graveyard)
		// An empty library does not make drawing a card an illegal choice.
		if err := check(game.Player2, 2, 2); err != nil {
			return err
		}
		drawDoublingPermanent(g, game.Player2, 2, false)
		if err := check(game.Player2, 2, 2); err != nil {
			return err
		}
		gated := addCombatPermanent(g, game.Player1, &game.CardDef{CardFace: game.CardFace{
			Name: "Turn-scoped limit", Types: []types.Card{types.Enchantment},
			StaticAbilities: []game.StaticAbility{{RuleEffects: []game.RuleEffect{{
				Kind: game.RuleEffectDrawLimitPerTurn, AffectedPlayer: game.PlayerOpponent,
				DrawLimitPerTurn: 1, RestrictedDuringControllerTurn: true,
			}}}},
		}})
		g.Turn.ActivePlayer = game.Player2
		if err := check(game.Player2, 2, 2); err != nil {
			return err
		}
		g.Turn.ActivePlayer = game.Player1
		if err := check(game.Player2, 2, 0); err != nil {
			return err
		}
		movePermanentToZone(g, gated, zone.Graveyard)
		if _, err := ctx.View().DrawChoiceMaximum(game.PlayerID(-1), 2); err == nil {
			return fmt.Errorf("invalid player accepted")
		}
		if _, err := ctx.View().DrawChoiceMaximum(game.Player2, -1); err == nil {
			return fmt.Errorf("negative maximum accepted")
		}
		return nil
	}}})
	if err != nil {
		t.Fatal(err)
	}
	e = NewEngineWithPrograms(nil, catalog)
	obj := &game.StackObject{ID: g.IDGen.Next(), Kind: game.StackTriggeredAbility, Controller: game.Player1}
	e.resolveAbilityContentWithChoices(g, obj, game.Mode{Program: ref}.Ability(), simPassPolicies(), &TurnLog{})

	// A past-turn draw must not exhaust the new turn's limit.
	drawLimitPermanent(g, game.Player1, game.PlayerOpponent, 1)
	g.Turn.TurnNumber++
	g.EventTurnStarts = append(g.EventTurnStarts, len(g.Events))
	ctx := &programContext{engine: e, game: g, obj: obj, log: &TurnLog{}, active: true}
	if got, err := ctx.DrawChoiceMaximum(game.Player2, 2); err != nil || got != 1 {
		t.Fatalf("new-turn maximum = %d, %v; want 1", got, err)
	}
}
