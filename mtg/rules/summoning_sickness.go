package rules

import (
	"github.com/natefinch/council4/mtg/game"
	"github.com/natefinch/council4/opt"
)

// permanentSummoningSick reports whether a permanent has not been continuously
// controlled by its current controller since that player's most recent turn
// began (CR 302.6). A control change not yet observed by
// observeBattlefieldControl already counts. Callers apply the
// creature and haste exceptions.
func permanentSummoningSick(g *game.Game, permanent *game.Permanent) bool {
	return permanent.SummoningSick || sicknessController(permanent) != effectiveController(g, permanent)
}

func sicknessController(permanent *game.Permanent) game.PlayerID {
	if permanent.SicknessController.Exists {
		return permanent.SicknessController.Val
	}
	return permanent.Controller
}

// observeBattlefieldControl records the effective controller after committed
// battlefield and duration changes, not intermediate control-layer results.
// This tracks continuous control for summoning sickness and acquisitions for
// Echo. Phased-out permanents retain their history.
func observeBattlefieldControl(g *game.Game) {
	g.BeginStaticSourceFrame()
	defer g.EndStaticSourceFrame()
	for _, permanent := range g.Battlefield {
		if permanent.PhasedOut {
			continue
		}
		markObservedController(g, permanent, effectiveController(g, permanent))
	}
}

func markObservedController(g *game.Game, permanent *game.Permanent, controller game.PlayerID) {
	changed := controller != sicknessController(permanent)
	if changed {
		permanent.SummoningSick = true
	}
	if changed || permanent.ControlAcquiredAfterUpkeep[controller] == 0 {
		permanent.ControlAcquiredAfterUpkeep[controller] = g.Turn.UpkeepsBegun[controller] + 1
	}
	permanent.SicknessController = opt.Val(controller)
}
