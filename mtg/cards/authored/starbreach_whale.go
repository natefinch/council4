package authored

import (
	"github.com/natefinch/council4/mtg/cards/cardset"
	"github.com/natefinch/council4/mtg/game"
	"github.com/natefinch/council4/mtg/game/color"
	"github.com/natefinch/council4/mtg/game/cost"
	"github.com/natefinch/council4/mtg/game/types"
	"github.com/natefinch/council4/opt"
)

const (
	starbreachWhaleOracleID = "076865e9-ee10-4a87-9180-4274202d37c1"
	starbreachWhaleSurveil  = "When this creature enters, surveil 2. (Look at the top two cards of your library, then put any number of them into your graveyard and the rest on top of your library in any order.)"
	starbreachWhaleWarp     = "Warp {1}{U} (You may cast this card from your hand for its warp cost. Exile this creature at the beginning of the next end step, then you may cast it from exile on a later turn.)"
)

var StarbreachWhale = cardset.Entry{
	OracleID: starbreachWhaleOracleID,
	Name:     "Starbreach Whale",
	Verification: "mtg/rules/starbreach_whale_test.go: TestStarbreachWhaleScenario/Starbreach_Whale; " +
		"printing 8a1a0476-7145-4493-97e5-4fc05c85e476; Scryfall rulings returned no entries on 2026-12-25; " +
		"CR 2026-11-06 401.2/.4, 601.2b/f-h, 603.2c/603.3/603.6a, 701.25a, 702.9a-b, 702.185a",
	New: newStarbreachWhale,
}

func newStarbreachWhale() *game.CardDef {
	return &game.CardDef{
		ColorIdentity: color.NewIdentity(color.Blue),
		CardFace: game.CardFace{
			Name:       "Starbreach Whale",
			ManaCost:   opt.Val(cost.Mana{cost.O(4), cost.U}),
			Types:      []types.Card{types.Creature},
			Subtypes:   []types.Sub{types.Whale},
			Colors:     []color.Color{color.Blue},
			Power:      opt.Val(game.PT{Value: 3}),
			Toughness:  opt.Val(game.PT{Value: 5}),
			OracleText: "Flying\n" + starbreachWhaleSurveil + "\n" + starbreachWhaleWarp,
			StaticAbilities: []game.StaticAbility{
				game.FlyingStaticBody,
			},
			TriggeredAbilities: []game.TriggeredAbility{
				{
					Text: starbreachWhaleSurveil,
					Trigger: game.TriggerCondition{
						Type: game.TriggerWhen,
						Pattern: game.TriggerPattern{
							Event:  game.EventPermanentEnteredBattlefield,
							Source: game.TriggerSourceSelf,
						},
					},
					Content: game.Mode{
						Text: starbreachWhaleSurveil,
						Sequence: []game.Instruction{{
							Primitive: game.Surveil{
								Amount: game.Fixed(2),
								Player: game.ControllerReference(),
							},
						}},
					}.Ability(),
				},
			},
			AlternativeCosts: []cost.Alternative{
				cost.WarpAlternative(cost.Mana{cost.O(1), cost.U}),
			},
		},
	}
}
