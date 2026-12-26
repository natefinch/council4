package rules

import "github.com/natefinch/council4/mtg/game"

func sourceCameUnderControlSinceLastUpkeep(g *game.Game, ctx conditionContext) bool {
	event := ctx.event
	if ctx.source == nil || event == nil || event.Kind != game.EventBeginningOfStep || event.Step != game.StepUpkeep {
		return false
	}
	// For the active player, "last upkeep" is the upkeep before the one
	// that triggered Echo. A copy controlled by another player instead uses
	// that player's own most recent upkeep. The acquisition is historical:
	// losing control in response doesn't undo it, although a player cannot
	// sacrifice a permanent they no longer control.
	previous := g.Turn.UpkeepsBegun[ctx.controller]
	if ctx.controller == event.Player {
		previous = event.PreviousUpkeeps
	}
	return ctx.source.ControlAcquiredAfterUpkeep[ctx.controller] > previous
}
