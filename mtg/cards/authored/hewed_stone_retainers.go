package authored

import (
	"github.com/natefinch/council4/mtg/cards/cardset"
	"github.com/natefinch/council4/mtg/game"
	"github.com/natefinch/council4/mtg/game/cost"
	"github.com/natefinch/council4/mtg/game/types"
	"github.com/natefinch/council4/opt"
)

const (
	hewedStoneRetainersOracleID        = "a27938d2-9a15-4a87-9e77-dea37347cf62"
	hewedStoneRetainersCastRestriction = "Cast this spell only if you've cast another spell this turn."
)

var HewedStoneRetainers = cardset.Entry{
	OracleID: hewedStoneRetainersOracleID,
	Name:     "Hewed Stone Retainers",
	New:      newHewedStoneRetainers,
	Verification: "mtg/rules/hewed_stone_retainers_test.go: " +
		"TestHewedStoneRetainersAfterPriorSpell; pinned printing 250bc19c-b882-42ae-b516-fe876d0d047d; " +
		"official CR 109.5, 117.1a, 601.2e, 601.2i, 601.3",
}

func newHewedStoneRetainers() *game.CardDef {
	return &game.CardDef{CardFace: game.CardFace{
		Name:       "Hewed Stone Retainers",
		OracleText: hewedStoneRetainersCastRestriction,
		ManaCost:   opt.Val(cost.Mana{cost.O(3)}),
		Types:      []types.Card{types.Artifact, types.Creature},
		Subtypes:   []types.Sub{types.Golem},
		Power:      opt.Val(game.PT{Value: 4}),
		Toughness:  opt.Val(game.PT{Value: 4}),
		StaticAbilities: []game.StaticAbility{{
			Text: hewedStoneRetainersCastRestriction,
			CastRestriction: opt.Val(game.Condition{EventHistory: opt.Val(game.EventHistoryCondition{
				Pattern: game.TriggerPattern{Event: game.EventSpellCast, Controller: game.TriggerControllerYou},
			})}),
		}},
	}}
}
