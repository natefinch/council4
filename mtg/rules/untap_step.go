package rules

import (
	"slices"

	"github.com/natefinch/council4/mtg/game"
)

func (e *Engine) untapStep(g *game.Game, agents [game.NumPlayers]PlayerAgent, log *TurnLog, turnStart bool) {
	active := g.Turn.ActivePlayer
	exerted := consumeExertions(g, active)
	// Determine what will untap from one board state, before any permanent
	// changes tapped status or loses a stun counter (CR 502.3).
	effects := activeRuleEffects(g)
	var own, extra []*game.Permanent
	for _, permanent := range g.Battlefield {
		if !activeBattlefieldPermanent(permanent) {
			continue
		}
		isActive := effectiveController(g, permanent) == active
		if isActive {
			if turnStart {
				permanent.SummoningSick = false
			}
			if permanent.SkipsNextUntap {
				permanent.SkipsNextUntap = false
				continue
			}
		}
		if !permanent.Tapped || exerted[permanent] {
			continue
		}
		if isActive {
			if !ruleEffectPreventsOwnStepUntap(g, effects, permanent) {
				own = append(own, permanent)
			}
		} else if otherStepUntapGranted(g, effects, permanent) {
			extra = append(extra, permanent)
		}
	}
	own = e.chooseUntaps(g, agents, log, own, effects)
	// Apply stun replacement only to the selected attempts, without reopening
	// the choice, and include the granted untaps in the same event batch.
	setPermanentsTappedSimultaneously(g, append(own, extra...), false)
}

func otherStepUntapGranted(g *game.Game, effects []game.RuleEffect, permanent *game.Permanent) bool {
	for i := range effects {
		effect := &effects[i]
		if effect.Kind != game.RuleEffectUntapDuringOtherPlayersUntapStep ||
			effect.Controller == g.Turn.ActivePlayer {
			continue
		}
		if effect.AffectedSource {
			if effect.AffectedObjectID == permanent.ObjectID {
				return true
			}
		} else if ruleEffectMatchesPermanent(g, effect, permanent) {
			return true
		}
	}
	return false
}

type untapBudget struct {
	left    int
	matches map[*game.Permanent]bool
}

func (e *Engine) chooseUntaps(g *game.Game, agents [game.NumPlayers]PlayerAgent, log *TurnLog, candidates []*game.Permanent, effects []game.RuleEffect) []*game.Permanent {
	var budgets []untapBudget
	for i := range effects {
		effect := &effects[i]
		if effect.Kind != game.RuleEffectUntapLimit || effect.UntapLimit < 1 || effect.UntapLimit >= len(candidates) {
			continue
		}
		matches := make(map[*game.Permanent]bool)
		for _, permanent := range candidates {
			if ruleEffectMatchesPermanent(g, effect, permanent) {
				matches[permanent] = true
			}
		}
		if len(matches) > effect.UntapLimit {
			budgets = append(budgets, untapBudget{left: effect.UntapLimit, matches: matches})
		}
	}
	if len(budgets) == 0 {
		return candidates
	}

	var selected []*game.Permanent
	for len(candidates) != 0 {
		// Exhausted caps make affected candidates ineligible. A cap that can
		// fit all its remaining candidates can never constrain future picks.
		candidates = slices.DeleteFunc(candidates, func(p *game.Permanent) bool {
			return slices.ContainsFunc(budgets, func(b untapBudget) bool { return b.left == 0 && b.matches[p] })
		})
		budgets = slices.DeleteFunc(budgets, func(b untapBudget) bool {
			count := 0
			for _, permanent := range candidates {
				if b.matches[permanent] {
					count++
				}
			}
			return count <= b.left
		})
		candidates = slices.DeleteFunc(candidates, func(p *game.Permanent) bool {
			if slices.ContainsFunc(budgets, func(b untapBudget) bool { return b.matches[p] }) {
				return false
			}
			selected = append(selected, p)
			return true
		})
		if len(candidates) == 0 {
			break
		}

		// If all binding caps cover the same pool, choose its quota in one
		// prompt. Otherwise choose incrementally so a multitype permanent
		// spends a slot in every matching cap and cannot create an illegal set.
		quantity := len(candidates)
		for _, b := range budgets {
			if slices.ContainsFunc(candidates, func(p *game.Permanent) bool { return !b.matches[p] }) {
				quantity = 1
				break
			}
			quantity = min(quantity, b.left)
		}
		options := make([]game.ChoiceOption, len(candidates))
		for i, permanent := range candidates {
			options[i] = game.ChoiceOption{
				Index: i, Label: permanentChoiceLabel(g, permanent),
				Card: permanentChoiceInfo(g, permanent), Targets: []game.Target{game.PermanentTarget(permanent.ObjectID)},
			}
		}
		picks := e.chooseChoice(g, agents, game.ChoiceRequest{
			Kind: game.ChoiceResolution, Player: g.Turn.ActivePlayer, DecisionKind: game.DecisionRules,
			Prompt: "Choose permanents to untap", Options: options,
			MinChoices: quantity, MaxChoices: quantity,
		}, log)
		remaining := candidates[:0]
		for i, permanent := range candidates {
			if !slices.Contains(picks, i) {
				remaining = append(remaining, permanent)
				continue
			}
			selected = append(selected, permanent)
			for j := range budgets {
				if budgets[j].matches[permanent] {
					budgets[j].left--
				}
			}
		}
		candidates = remaining
	}
	return selected
}
