package authored

import (
	"github.com/natefinch/council4/mtg/cards/cardset"
	"github.com/natefinch/council4/mtg/game"
	"github.com/natefinch/council4/mtg/game/color"
	"github.com/natefinch/council4/mtg/game/cost"
	"github.com/natefinch/council4/mtg/game/types"
	"github.com/natefinch/council4/mtg/game/zone"
	"github.com/natefinch/council4/opt"
)

const (
	stingcasterMageOracleID     = "056b651e-e0e2-4333-9235-d1ffe8fcca29"
	snapcasterMageOracleID      = "2bb2eda7-3b38-4c56-870f-c3218a1056f5"
	slickshotLockpickerOracleID = "e6e4ad3c-079d-429b-9f29-b9e42a1a236f"

	flashbackMageETBText        = "When this creature enters, target instant or sorcery card in your graveyard gains flashback until end of turn. The flashback cost is equal to its mana cost. (You may cast that card from your graveyard for its flashback cost. Then exile it.)"
	slickshotLockpickerPlotText = "Plot {2}{U} (You may pay {2}{U} and exile this card from your hand. Cast it as a sorcery on a later turn without paying its mana cost. Plot only as a sorcery.)"
)

var StingcasterMage = cardset.Entry{
	OracleID: stingcasterMageOracleID,
	Name:     "Stingcaster Mage",
	New:      newStingcasterMage,
	Verification: "mtg/rules/flashback_mages_test.go: TestStingcasterMageFlashbackScenario; " +
		"printing 2d8e8e5f-3bf5-490d-aa9c-9df2b26f1460; Scryfall rulings retrieved " +
		"2026-12-23 (6); CR 2026-11-06 115.1d, 603.3d, 601.2a-i, 611.2a, " +
		"514.2, 702.34a, 302.6, 702.10a-b",
}

func newStingcasterMage() *game.CardDef {
	return &game.CardDef{
		ColorIdentity: color.NewIdentity(color.Red),
		CardFace: game.CardFace{
			Name:       "Stingcaster Mage",
			ManaCost:   opt.Val(cost.Mana{cost.O(1), cost.R}),
			Types:      []types.Card{types.Creature},
			Subtypes:   []types.Sub{types.Sub("Human"), types.Sub("Wizard")},
			Colors:     []color.Color{color.Red},
			Power:      opt.Val(game.PT{Value: 2}),
			Toughness:  opt.Val(game.PT{Value: 1}),
			OracleText: "Haste\n" + flashbackMageETBText,
			StaticAbilities: []game.StaticAbility{
				game.HasteStaticBody,
			},
			TriggeredAbilities: []game.TriggeredAbility{
				flashbackMageETB(),
			},
		},
	}
}

var SnapcasterMage = cardset.Entry{
	OracleID: snapcasterMageOracleID,
	Name:     "Snapcaster Mage",
	New:      newSnapcasterMage,
	Verification: "mtg/rules/flashback_mages_test.go: TestSnapcasterMageFlashbackScenario; " +
		"printing 22b36ad5-bf4d-436a-9c3c-fa4acd0052fe; Scryfall rulings retrieved " +
		"2026-12-23 (11); CR 2026-11-06 115.1d, 603.3d, 304.1, 601.2a-i, " +
		"611.2a, 514.2, 702.8a, 702.34a",
}

func newSnapcasterMage() *game.CardDef {
	return &game.CardDef{
		ColorIdentity: color.NewIdentity(color.Blue),
		CardFace: game.CardFace{
			Name:       "Snapcaster Mage",
			ManaCost:   opt.Val(cost.Mana{cost.O(1), cost.U}),
			Types:      []types.Card{types.Creature},
			Subtypes:   []types.Sub{types.Sub("Human"), types.Sub("Wizard")},
			Colors:     []color.Color{color.Blue},
			Power:      opt.Val(game.PT{Value: 2}),
			Toughness:  opt.Val(game.PT{Value: 1}),
			OracleText: "Flash\n" + flashbackMageETBText,
			StaticAbilities: []game.StaticAbility{
				game.FlashStaticBody,
			},
			TriggeredAbilities: []game.TriggeredAbility{
				flashbackMageETB(),
			},
		},
	}
}

var SlickshotLockpicker = cardset.Entry{
	OracleID: slickshotLockpickerOracleID,
	Name:     "Slickshot Lockpicker",
	New:      newSlickshotLockpicker,
	Verification: "mtg/rules/flashback_mages_test.go: TestSlickshotLockpickerPlotsAndGrantsFlashback; " +
		"printing 109a9464-ce30-4747-874e-3bbf75913081; Scryfall rulings retrieved " +
		"2026-12-23 (14); CR 2026-11-06 115.1d, 603.3d, 601.2a-i, " +
		"601.3, 611.2a, 514.2, 702.34a, 116.2k, 702.170a-f",
}

func newSlickshotLockpicker() *game.CardDef {
	return &game.CardDef{
		ColorIdentity: color.NewIdentity(color.Blue),
		CardFace: game.CardFace{
			Name:       "Slickshot Lockpicker",
			ManaCost:   opt.Val(cost.Mana{cost.O(2), cost.U}),
			Types:      []types.Card{types.Creature},
			Subtypes:   []types.Sub{types.Sub("Human"), types.Sub("Rogue")},
			Colors:     []color.Color{color.Blue},
			Power:      opt.Val(game.PT{Value: 2}),
			Toughness:  opt.Val(game.PT{Value: 3}),
			OracleText: flashbackMageETBText + "\n" + slickshotLockpickerPlotText,
			StaticAbilities: []game.StaticAbility{{
				Text: "Plot {2}{U}",
				KeywordAbilities: []game.KeywordAbility{
					game.PlotKeyword{Cost: cost.Mana{cost.O(2), cost.U}},
				},
			}},
			TriggeredAbilities: []game.TriggeredAbility{
				flashbackMageETB(),
			},
		},
	}
}

func flashbackMageETB() game.TriggeredAbility {
	return game.TriggeredAbility{
		Text: flashbackMageETBText,
		Trigger: game.TriggerCondition{
			Type: game.TriggerWhen,
			Pattern: game.TriggerPattern{
				Event:  game.EventPermanentEnteredBattlefield,
				Source: game.TriggerSourceSelf,
			},
		},
		Content: game.Mode{
			Text: flashbackMageETBText,
			Targets: []game.TargetSpec{{
				MinTargets: 1,
				MaxTargets: 1,
				Constraint: "target instant or sorcery card in your graveyard",
				Allow:      game.TargetAllowCard,
				TargetZone: zone.Graveyard,
				Selection: opt.Val(game.Selection{
					RequiredTypesAny: []types.Card{types.Instant, types.Sorcery},
					Controller:       game.ControllerYou,
				}),
			}},
			Sequence: []game.Instruction{{
				Primitive: game.GrantFlashbackUntilEndOfTurn{
					Card: game.CardReference{Kind: game.CardReferenceTarget},
				},
			}},
		}.Ability(),
	}
}
