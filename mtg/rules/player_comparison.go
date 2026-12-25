package rules

import (
	"fmt"
	"slices"

	"github.com/natefinch/council4/mtg/game"
	"github.com/natefinch/council4/mtg/game/types"
)

type playerStanding struct {
	leaders         []game.PlayerID
	value           int
	controllerValue int
}

// comparePlayers reads current public quantities once and returns the entire
// extremal set. Membership can count ties, a unique binding cannot, and a
// resolving choice can use that same set without exposing any hand identities.
func comparePlayers(g *game.Game, ctx conditionContext, comparison game.PlayerComparison) playerStanding {
	if comparison.Validate() != nil {
		return playerStanding{}
	}
	var standing playerStanding
	values := playerComparisonValues(g, ctx, comparison.Measure)
	if isPlayerAlive(g, ctx.controller) {
		standing.controllerValue = values[ctx.controller]
	}
	for player := range game.PlayerID(game.NumPlayers) {
		if !isPlayerAlive(g, player) || (comparison.Scope == game.CompareOpponents && player == ctx.controller) {
			continue
		}
		value := values[player]
		if len(standing.leaders) == 0 || outranksPlayerValue(comparison.Extremum, value, standing.value) {
			standing.value = value
			standing.leaders = append(standing.leaders[:0], player)
		} else if value == standing.value {
			standing.leaders = append(standing.leaders, player)
		}
	}
	return standing
}

func outranksPlayerValue(extremum game.PlayerExtremum, a, b int) bool {
	if extremum == game.PlayerMinimum {
		return a < b
	}
	return a > b
}

func playerComparisonValues(g *game.Game, ctx conditionContext, measure game.PlayerMeasure) [game.NumPlayers]int {
	var totals [game.NumPlayers]int
	switch measure {
	case game.PlayerLife, game.PlayerHandSize:
		for player := range game.PlayerID(game.NumPlayers) {
			if !isPlayerAlive(g, player) {
				continue
			}
			p := g.Players[player]
			if measure == game.PlayerLife {
				totals[player] = p.Life
			} else {
				totals[player] = cardInstanceCount(g, p.Hand.All())
			}
		}
	case game.PlayerLandCount, game.PlayerCreatureCount:
		wanted := types.Land
		if measure == game.PlayerCreatureCount {
			wanted = types.Creature
		}
		for _, permanent := range g.Battlefield {
			if permanent.PhasedOut {
				continue
			}
			values := permanentValuesForCondition(g, permanent, ctx)
			if isPlayerAlive(g, values.controller) && slices.Contains(values.types, wanted) {
				totals[values.controller]++
			}
		}
	}
	return totals
}

func playerComparisonSatisfied(g *game.Game, ctx conditionContext, condition game.PlayerComparisonCondition) bool {
	standing := comparePlayers(g, ctx, condition.Comparison)
	switch condition.Relation {
	case game.UniquePlayerLeader:
		return len(standing.leaders) == 1
	case game.ControllerAmongLeaders:
		return slices.Contains(standing.leaders, ctx.controller)
	case game.OpponentOutranksController:
		return len(standing.leaders) > 0 && isPlayerAlive(g, ctx.controller) &&
			outranksPlayerValue(condition.Comparison.Extremum, standing.value, standing.controllerValue)
	default:
		return false
	}
}

func attackPlayerComparisonMatches(g *game.Game, controller game.PlayerID, event game.Event, filter game.AttackPlayerComparison) bool {
	if event.Kind != game.EventAttackerDeclared {
		return false
	}
	ctx := conditionContext{controller: controller}
	switch filter.Subject {
	case game.AttackedPlayerComparison:
		if !event.AttackTarget.IsPlayerAttack() {
			return false
		}
		standing := comparePlayers(g, ctx, filter.Comparison)
		return slices.Contains(standing.leaders, event.AttackTarget.Player)
	case game.AttackAbilityControllerComparison:
		return playerComparisonSatisfied(g, ctx, game.PlayerComparisonCondition{
			Comparison: filter.Comparison, Relation: game.ControllerAmongLeaders,
		})
	default:
		return false
	}
}

func (c *programContext) ChooseLeadingPlayer(comparison game.PlayerComparison) (game.PlayerID, bool, error) {
	if err := c.valid(); err != nil {
		return 0, false, err
	}
	if err := comparison.Validate(); err != nil {
		return 0, false, err
	}
	controller := c.obj.Controller
	if !isPlayerAlive(c.game, controller) {
		return 0, false, nil
	}
	leaders := comparePlayers(c.game, conditionContext{controller: controller}, comparison).leaders
	switch len(leaders) {
	case 0:
		return 0, false, nil
	case 1:
		return leaders[0], true, nil
	}
	options := make([]game.ChoiceOption, 0, len(leaders))
	for _, player := range leaders {
		options = append(options, game.ChoiceOption{Index: int(player), Label: fmt.Sprintf("Player %d", player+1)})
	}
	selected := c.engine.chooseChoice(c.game, c.agents, game.ChoiceRequest{
		Kind: game.ChoicePlayer, Player: controller, DecisionKind: game.DecisionRules,
		Prompt: "Choose one of the tied players.", Options: options, MinChoices: 1, MaxChoices: 1,
		DefaultSelection: []int{options[0].Index},
	}, c.log)
	return game.PlayerID(selected[0]), true, nil
}

func handleSetAllLifeTotals(r *effectResolver, prim game.SetAllLifeTotals) effectResolved {
	total := r.quantity(prim.Total)
	type lifeChange struct {
		player game.PlayerID
		amount int
		gain   bool
	}
	var changes []lifeChange
	// Prepare each change against the same pre-change game state. In particular
	// a replacement that increases a gain does not change the other deltas.
	for _, player := range triggerAPNAPPlayers(r.game) {
		if !isPlayerAlive(r.game, player) {
			continue
		}
		current := r.game.Players[player].Life
		change := lifeChange{player: player, gain: total > current}
		if change.gain {
			change.amount = prepareLifeGain(r.game, player, total-current)
		} else {
			change.amount = prepareLifeLoss(r.game, player, current-total)
		}
		if change.amount > 0 {
			changes = append(changes, change)
		}
	}
	result := effectResolved{accepted: true, succeeded: len(changes) != 0}
	if !result.succeeded {
		return result
	}
	batch := r.game.IDGen.Next()
	events := make([]game.Event, 0, len(changes))
	for _, change := range changes {
		result.amount += change.amount
		if change.gain {
			events = append(events, commitLifeGain(r.game, change.player, change.amount, batch))
		} else {
			events = append(events, commitLifeLoss(r.game, change.player, change.amount, batch))
		}
	}
	for _, event := range events {
		emitEvent(r.game, event)
	}
	return result
}
