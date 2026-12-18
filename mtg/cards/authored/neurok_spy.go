package authored

import (
	"github.com/natefinch/council4/mtg/cards/cardset"
	"github.com/natefinch/council4/mtg/game"
	"github.com/natefinch/council4/mtg/game/color"
	"github.com/natefinch/council4/mtg/game/cost"
	"github.com/natefinch/council4/mtg/game/types"
	"github.com/natefinch/council4/opt"
)

const neurokSpyText = "This creature can't be blocked as long as defending player controls an artifact."

var NeurokSpy = cardset.Entry{
	OracleID: "d78cb7d8-9cfc-4d16-86ea-d49fc5d65db0",
	Name:     "Neurok Spy",
	New:      newNeurokSpy,
	Verification: "mtg/rules/defender_artifact_evasion_test.go: TestAuthoredDefenderArtifactEvasion/Neurok_Spy; " +
		"printing 47b86a02-d40a-4615-8402-bd5700cb5101; CR 2026-09-25 508.5, 509.1b/h, 604.1-2, 611.3a-b, 702.14c",
}

func newNeurokSpy() *game.CardDef {
	return &game.CardDef{
		ColorIdentity: color.NewIdentity(color.Blue),
		CardFace: game.CardFace{
			Name:       "Neurok Spy",
			OracleText: neurokSpyText,
			ManaCost:   opt.Val(cost.Mana{cost.O(2), cost.U}),
			Types:      []types.Card{types.Creature},
			Subtypes:   []types.Sub{types.Sub("Human"), types.Sub("Rogue")},
			Colors:     []color.Color{color.Blue},
			Power:      opt.Val(game.PT{Value: 2}),
			Toughness:  opt.Val(game.PT{Value: 2}),
			StaticAbilities: []game.StaticAbility{{
				Text: neurokSpyText,
				RuleEffects: []game.RuleEffect{{
					Kind:           game.RuleEffectCantBeBlockedWhileDefenderControlsArtifact,
					AffectedSource: true,
				}},
			}},
		},
	}
}
