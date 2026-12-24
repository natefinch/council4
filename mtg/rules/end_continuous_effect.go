package rules

import (
	"slices"

	"github.com/natefinch/council4/mtg/game"
	"github.com/natefinch/council4/mtg/game/action"
	"github.com/natefinch/council4/mtg/game/id"
	"github.com/natefinch/council4/mtg/rules/payment"
)

func (r *effectResolver) applySourceContinuousEffect(prim game.ApplyContinuous) bool {
	if r.obj.Kind != game.StackActivatedAbility {
		return false
	}
	source, ok := r.resolveObject(game.SourcePermanentReference())
	if !ok {
		return false
	}
	effects := slices.Clone(r.resolveChosenColorProtection(prim.ContinuousEffects))
	if prim.RemoveResolvingAbility {
		ability := r.obj.InlineActivated
		if ability == nil || len(ability.KeywordAbilities) != 0 {
			return false
		}
		effects = append(effects, game.ContinuousEffect{
			Layer: game.LayerAbility, LostActivatedAbility: ability,
		})
	}
	for i := range effects {
		effects[i].PaidEndCost = prim.EndCost
	}
	return applyTypedContinuousEffects(r.game, r.obj, source, effects, prim.Duration)
}

func (e *Engine) legalEndContinuousEffectActions(g *game.Game, player game.PlayerID) []action.Action {
	if !canEndContinuousEffects(g, player) {
		return nil
	}
	var actions []action.Action
	var seen map[id.ID]bool
	for i := range g.ContinuousEffects {
		effect := &g.ContinuousEffects[i]
		if effect.PaidEndID == 0 || !effect.PaidEndCost.Exists || effect.Controller != player || seen[effect.PaidEndID] {
			continue
		}
		if seen == nil {
			seen = make(map[id.ID]bool)
		}
		seen[effect.PaidEndID] = true
		if e.costedActionAvailable(g, player, endContinuousEffectCost(g, player, effect)) {
			actions = append(actions, action.EndContinuousEffect(effect.PaidEndID, effect.SourceObjectID))
		}
	}
	return actions
}

func canEndContinuousEffects(g *game.Game, player game.PlayerID) bool {
	return canAct(g, player) && g.Turn.PriorityPlayer == player && !synchronousSearchOrPayment(g)
}

func endContinuousEffectForPlayer(g *game.Game, player game.PlayerID, effectID id.ID) *game.ContinuousEffect {
	if effectID == 0 {
		return nil
	}
	for i := range g.ContinuousEffects {
		effect := &g.ContinuousEffects[i]
		if effect.PaidEndID == effectID && effect.Controller == player && effect.PaidEndCost.Exists {
			return effect
		}
	}
	return nil
}

func endContinuousEffectCost(g *game.Game, player game.PlayerID, effect *game.ContinuousEffect) activationCost {
	effectID := effect.PaidEndID
	// “You” belongs to the resolving ability's controller (CR 109.5), not
	// necessarily the permanent's current controller.
	source, _ := permanentByObjectID(g, effect.SourceObjectID)
	return genericRequestCost(payment.GenericRequest{PlayerID: player, Source: source, Cost: &effect.PaidEndCost.Val}, func(g *game.Game) bool {
		return endContinuousEffectForPlayer(g, player, effectID) != nil
	})
}

func (e *Engine) applyEndContinuousEffect(g *game.Game, player game.PlayerID, end action.EndContinuousEffectAction, agents [game.NumPlayers]PlayerAgent, log *TurnLog) actionOutcome {
	if !canEndContinuousEffects(g, player) {
		return actionFailed
	}
	effect := endContinuousEffectForPlayer(g, player, end.EffectID)
	if effect == nil || effect.SourceObjectID != end.SourceID {
		return actionFailed
	}
	// CR 116.2c: the payment and removal are one special action, not an
	// activation or a stack object. The normal priority checkpoint runs SBAs.
	return e.costedAction(g, player, costedAction{
		cost: endContinuousEffectCost(g, player, effect),
		commit: func(g *game.Game, _ payment.ApplyResult, _ [game.NumPlayers]PlayerAgent, _ *TurnLog, _ int) {
			g.ContinuousEffects = filterContinuousEffects(g.ContinuousEffects, func(effect *game.ContinuousEffect) bool {
				return effect.PaidEndID == end.EffectID
			})
			settleControlChanges(g)
		},
	}, agents, log)
}
