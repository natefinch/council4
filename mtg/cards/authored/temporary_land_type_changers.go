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

var (
	SlimyKavu = cardset.Entry{
		OracleID:     "95625072-c457-4224-b509-5feaa35e9ca6",
		Name:         "Slimy Kavu",
		New:          newSlimyKavu,
		Verification: "mtg/rules/temporary_land_type_changers_test.go: TestSlimyKavuActivatesLandAsSwamp",
	}
	TidalWarrior = cardset.Entry{
		OracleID:     "9a1bc869-08a1-4a70-9c9f-2e02e47cd95b",
		Name:         "Tidal Warrior",
		New:          newTidalWarrior,
		Verification: "mtg/rules/temporary_land_type_changers_test.go: TestTidalWarriorActivatesLandAsIsland",
	}
	KavuRecluse = cardset.Entry{
		OracleID:     "d44ff432-7485-448f-a08d-8417e18b8820",
		Name:         "Kavu Recluse",
		New:          newKavuRecluse,
		Verification: "mtg/rules/temporary_land_type_changers_test.go: TestKavuRecluseActivatesLandAsForest",
	}
)

func newSlimyKavu() *game.CardDef {
	return temporaryLandTypeChanger(
		"Slimy Kavu", "{T}: Target land becomes a Swamp until end of turn.",
		cost.Mana{cost.O(2), cost.R}, color.Red, []types.Sub{types.Kavu},
		game.PT{Value: 2}, types.Swamp,
	)
}

func newTidalWarrior() *game.CardDef {
	return temporaryLandTypeChanger(
		"Tidal Warrior", "{T}: Target land becomes an Island until end of turn.",
		cost.Mana{cost.U}, color.Blue, []types.Sub{types.Merfolk, types.Warrior},
		game.PT{Value: 1}, types.Island,
	)
}

func newKavuRecluse() *game.CardDef {
	return temporaryLandTypeChanger(
		"Kavu Recluse", "{T}: Target land becomes a Forest until end of turn.",
		cost.Mana{cost.O(2), cost.R}, color.Red, []types.Sub{types.Kavu},
		game.PT{Value: 2}, types.Forest,
	)
}

func temporaryLandTypeChanger(
	name, text string,
	cardCost cost.Mana,
	cardColor color.Color,
	subtypes []types.Sub,
	power game.PT,
	landType types.Sub,
) *game.CardDef {
	return &game.CardDef{
		ColorIdentity: color.NewIdentity(cardColor),
		CardFace: game.CardFace{
			Name:       name,
			ManaCost:   opt.Val(cardCost),
			Types:      []types.Card{types.Creature},
			Subtypes:   subtypes,
			Colors:     []color.Color{cardColor},
			Power:      opt.Val(power),
			Toughness:  opt.Val(power),
			OracleText: text,
			ActivatedAbilities: []game.ActivatedAbility{{
				Text:            text,
				ManaCost:        opt.Val(cost.Mana{}),
				AdditionalCosts: cost.Tap,
				ZoneOfFunction:  zone.Battlefield,
				Content: game.Mode{
					Targets: []game.TargetSpec{{
						MinTargets: 1,
						MaxTargets: 1,
						Constraint: "target land",
						Allow:      game.TargetAllowPermanent,
						Selection:  opt.Val(game.Selection{RequiredTypes: []types.Card{types.Land}}),
					}},
					Sequence: []game.Instruction{{
						Primitive: game.ApplyContinuous{
							Object: opt.Val(game.TargetPermanentReference(0)),
							ContinuousEffects: []game.ContinuousEffect{{
								Duration:          game.DurationPermanent,
								Layer:             game.LayerType,
								SetBasicLandTypes: []types.Sub{landType},
							}},
							Duration: game.DurationUntilEndOfTurn,
						},
					}},
				}.Ability(),
			}},
		},
	}
}
