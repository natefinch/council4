package authored

import (
	"github.com/natefinch/council4/mtg/cards/cardset"
	"github.com/natefinch/council4/mtg/game"
	"github.com/natefinch/council4/mtg/game/color"
	"github.com/natefinch/council4/mtg/game/cost"
	"github.com/natefinch/council4/mtg/game/types"
	"github.com/natefinch/council4/opt"
)

const bouncingBeeblesText = "This creature can't be blocked as long as defending player controls an artifact."

var BouncingBeebles = cardset.Entry{
	OracleID: "4fa46972-d953-4328-9c31-96e134234133",
	Name:     "Bouncing Beebles",
	New:      newBouncingBeebles,
	Verification: "mtg/rules/defender_artifact_evasion_test.go: TestAuthoredDefenderArtifactEvasion/Bouncing_Beebles; " +
		"printing 8656bdd4-0c45-43f9-b2dc-d11a355ff747; CR 2026-09-25 508.5, 509.1b/h, 604.1-2, 611.3a-b, 702.14c",
}

func newBouncingBeebles() *game.CardDef {
	return &game.CardDef{
		ColorIdentity: color.NewIdentity(color.Blue),
		CardFace: game.CardFace{
			Name:       "Bouncing Beebles",
			OracleText: bouncingBeeblesText,
			ManaCost:   opt.Val(cost.Mana{cost.O(2), cost.U}),
			Types:      []types.Card{types.Creature},
			Subtypes:   []types.Sub{types.Sub("Beeble")},
			Colors:     []color.Color{color.Blue},
			Power:      opt.Val(game.PT{Value: 2}),
			Toughness:  opt.Val(game.PT{Value: 2}),
			StaticAbilities: []game.StaticAbility{{
				Text: bouncingBeeblesText,
				RuleEffects: []game.RuleEffect{{
					Kind:           game.RuleEffectCantBeBlockedWhileDefenderControlsArtifact,
					AffectedSource: true,
				}},
			}},
		},
	}
}
