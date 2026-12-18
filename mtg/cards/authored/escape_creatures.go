package authored

import (
	"github.com/natefinch/council4/mtg/cards/cardset"
	"github.com/natefinch/council4/mtg/game"
	"github.com/natefinch/council4/mtg/game/color"
	"github.com/natefinch/council4/mtg/game/cost"
	"github.com/natefinch/council4/mtg/game/counter"
	"github.com/natefinch/council4/mtg/game/types"
	"github.com/natefinch/council4/mtg/game/zone"
	"github.com/natefinch/council4/opt"
)

const (
	phoenixOfAshOracleID        = "0ad557fc-6b7e-4f7e-b060-e3c8ec8acf6d"
	underworldRageHoundOracleID = "a1418e8d-dea5-43e1-b041-3f6a88f9a6d7"
	loathsomeChimeraOracleID    = "fe983088-6e0d-4544-90bd-f5ebb95c3418"

	phoenixOfAshText = "Flying, haste\n{2}{R}: This creature gets +2/+0 until end of turn.\n" +
		"Escape—{2}{R}{R}, Exile three other cards from your graveyard. " +
		"(You may cast this card from your graveyard for its escape cost.)\n" +
		"This creature escapes with a +1/+1 counter on it."
	phoenixOfAshPumpText = "{2}{R}: This creature gets +2/+0 until end of turn."

	underworldRageHoundText = "This creature attacks each combat if able.\n" +
		"Escape—{3}{R}, Exile three other cards from your graveyard. " +
		"(You may cast this card from your graveyard for its escape cost.)\n" +
		"This creature escapes with a +1/+1 counter on it."

	loathsomeChimeraText = "Escape—{4}{G}, Exile three other cards from your graveyard. " +
		"(You may cast this card from your graveyard for its escape cost.)\n" +
		"This creature escapes with a +1/+1 counter on it."
)

var (
	PhoenixOfAsh = cardset.Entry{
		OracleID:     phoenixOfAshOracleID,
		Name:         "Phoenix of Ash",
		New:          newPhoenixOfAsh,
		Verification: "mtg/rules/escape_creatures_test.go: TestPhoenixOfAshOwnText",
	}
	UnderworldRageHound = cardset.Entry{
		OracleID:     underworldRageHoundOracleID,
		Name:         "Underworld Rage-Hound",
		New:          newUnderworldRageHound,
		Verification: "mtg/rules/escape_creatures_test.go: TestUnderworldRageHoundOwnText",
	}
	LoathsomeChimera = cardset.Entry{
		OracleID:     loathsomeChimeraOracleID,
		Name:         "Loathsome Chimera",
		New:          newLoathsomeChimera,
		Verification: "mtg/rules/escape_creatures_test.go: TestLoathsomeChimeraOwnText",
	}
)

func newPhoenixOfAsh() *game.CardDef {
	return newEscapeCreature(
		"Phoenix of Ash", cost.Mana{cost.O(1), cost.R, cost.R}, cost.Mana{cost.O(2), cost.R, cost.R},
		color.Red, []types.Sub{types.Phoenix}, 2, 2, phoenixOfAshText, []game.Keyword{game.Flying, game.Haste}, nil,
		phoenixOfAshPumpAbility(),
	)
}

func newUnderworldRageHound() *game.CardDef {
	return newEscapeCreature(
		"Underworld Rage-Hound", cost.Mana{cost.O(1), cost.R}, cost.Mana{cost.O(3), cost.R},
		color.Red, []types.Sub{types.Elemental, types.Dog}, 3, 1, underworldRageHoundText, nil,
		[]game.StaticAbility{game.MustAttackStaticBody},
	)
}

func newLoathsomeChimera() *game.CardDef {
	return newEscapeCreature(
		"Loathsome Chimera", cost.Mana{cost.O(2), cost.G}, cost.Mana{cost.O(4), cost.G},
		color.Green, []types.Sub{types.Chimera}, 4, 1, loathsomeChimeraText, nil, nil,
	)
}

func newEscapeCreature(
	name string,
	normalCost, escapeCost cost.Mana,
	cardColor color.Color,
	subtypes []types.Sub,
	power, toughness int,
	oracleText string,
	keywords []game.Keyword,
	extraStaticAbilities []game.StaticAbility,
	activatedAbilities ...game.ActivatedAbility,
) *game.CardDef {
	keywords = append([]game.Keyword{game.Escape}, keywords...)
	staticAbilities := []game.StaticAbility{{KeywordAbilities: game.SimpleKeywords(keywords...)}}
	staticAbilities = append(staticAbilities, extraStaticAbilities...)

	return &game.CardDef{
		ColorIdentity: color.NewIdentity(cardColor),
		CardFace: game.CardFace{
			Name:               name,
			ManaCost:           opt.Val(normalCost),
			Colors:             []color.Color{cardColor},
			Types:              []types.Card{types.Creature},
			Subtypes:           append([]types.Sub(nil), subtypes...),
			Power:              opt.Val(game.PT{Value: power}),
			Toughness:          opt.Val(game.PT{Value: toughness}),
			OracleText:         oracleText,
			StaticAbilities:    staticAbilities,
			ActivatedAbilities: activatedAbilities,
			AlternativeCosts: []cost.Alternative{{
				Label:    "Escape",
				Mechanic: cost.AlternativeMechanicEscape,
				ManaCost: opt.Val(escapeCost),
				AdditionalCosts: []cost.Additional{{
					Kind:          cost.AdditionalExile,
					Text:          "Exile three other cards from your graveyard",
					Source:        zone.Graveyard,
					Amount:        3,
					ExcludeSource: true,
				}},
			}},
			ReplacementAbilities: []game.ReplacementAbility{game.EntersWithCountersIfReplacement(
				"This creature escapes with a +1/+1 counter on it.",
				&game.Condition{EventPermanentWasEscaped: true},
				game.CounterPlacement{Kind: counter.PlusOnePlusOne, Amount: 1},
			)},
		},
	}
}

func phoenixOfAshPumpAbility() game.ActivatedAbility {
	return game.ActivatedAbility{
		Text:           phoenixOfAshPumpText,
		ManaCost:       opt.Val(cost.Mana{cost.O(2), cost.R}),
		ZoneOfFunction: zone.Battlefield,
		Content: game.Mode{Sequence: []game.Instruction{{
			Primitive: game.ApplyContinuous{
				Object: opt.Val(game.SourcePermanentReference()),
				ContinuousEffects: []game.ContinuousEffect{{
					Layer:      game.LayerPowerToughnessModify,
					PowerDelta: 2,
				}},
				Duration: game.DurationUntilEndOfTurn,
			},
		}}}.Ability(),
	}
}
