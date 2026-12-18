package authored

import (
	"github.com/natefinch/council4/mtg/cards/cardset"
	"github.com/natefinch/council4/mtg/game"
	"github.com/natefinch/council4/mtg/game/color"
	"github.com/natefinch/council4/mtg/game/cost"
	"github.com/natefinch/council4/mtg/game/types"
	"github.com/natefinch/council4/opt"
)

const scrapdiverSerpentText = "This creature can't be blocked as long as defending player controls an artifact."

var ScrapdiverSerpent = cardset.Entry{
	OracleID: "6f45ac24-e153-4ec1-a41f-989f9547d409",
	Name:     "Scrapdiver Serpent",
	New:      newScrapdiverSerpent,
	Verification: "mtg/rules/defender_artifact_evasion_test.go: TestAuthoredDefenderArtifactEvasion/Scrapdiver_Serpent; " +
		"printing ce3ba315-f4da-4022-9251-961a378b35ce; CR 2026-09-25 508.5, 509.1b/h, 604.1-2, 611.3a-b, 702.14c",
}

func newScrapdiverSerpent() *game.CardDef {
	return &game.CardDef{
		ColorIdentity: color.NewIdentity(color.Blue),
		CardFace: game.CardFace{
			Name:       "Scrapdiver Serpent",
			OracleText: scrapdiverSerpentText,
			ManaCost:   opt.Val(cost.Mana{cost.O(5), cost.U, cost.U}),
			Types:      []types.Card{types.Creature},
			Subtypes:   []types.Sub{types.Sub("Serpent")},
			Colors:     []color.Color{color.Blue},
			Power:      opt.Val(game.PT{Value: 5}),
			Toughness:  opt.Val(game.PT{Value: 5}),
			StaticAbilities: []game.StaticAbility{{
				Text: scrapdiverSerpentText,
				RuleEffects: []game.RuleEffect{{
					Kind:           game.RuleEffectCantBeBlockedWhileDefenderControlsArtifact,
					AffectedSource: true,
				}},
			}},
		},
	}
}
