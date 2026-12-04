package authored

import (
	"github.com/natefinch/council4/mtg/cardprogram"
	"github.com/natefinch/council4/mtg/cards/cardset"
	"github.com/natefinch/council4/mtg/game"
	"github.com/natefinch/council4/mtg/game/color"
	"github.com/natefinch/council4/mtg/game/compare"
	"github.com/natefinch/council4/mtg/game/cost"
	"github.com/natefinch/council4/mtg/game/types"
	"github.com/natefinch/council4/mtg/game/zone"
	"github.com/natefinch/council4/opt"
)

const (
	possessedAvenOracleID      = "1a5f1670-3e71-4379-90ee-a883c8dc6070"
	possessedCentaurOracleID   = "2fd1707b-917c-4842-a5c6-dfffbedcf918"
	possessedNomadOracleID     = "9bf9870e-32a3-494c-bd42-f9f013463619"
	possessedBarbarianOracleID = "ee51365b-9f36-44a7-8706-ae5b2f86bd29"

	possessedAvenOracleText      = "Flying\nThreshold — As long as there are seven or more cards in your graveyard, this creature gets +1/+1, is black, and has \"{2}{B}, {T}: Destroy target blue creature.\""
	possessedCentaurOracleText   = "Trample\nThreshold — As long as there are seven or more cards in your graveyard, this creature gets +1/+1, is black, and has \"{2}{B}, {T}: Destroy target green creature.\""
	possessedNomadOracleText     = "Vigilance\nThreshold — As long as there are seven or more cards in your graveyard, this creature gets +1/+1, is black, and has \"{2}{B}, {T}: Destroy target white creature.\""
	possessedBarbarianOracleText = "First strike\nThreshold — As long as there are seven or more cards in your graveyard, this creature gets +1/+1, is black, and has \"{2}{B}, {T}: Destroy target red creature.\""

	possessedAvenActivationText      = "{2}{B}, {T}: Destroy target blue creature."
	possessedCentaurActivationText   = "{2}{B}, {T}: Destroy target green creature."
	possessedNomadActivationText     = "{2}{B}, {T}: Destroy target white creature."
	possessedBarbarianActivationText = "{2}{B}, {T}: Destroy target red creature."
)

var (
	possessedAvenDestroyProgram      = game.ProgramReference{ID: possessedAvenOracleID + "/activate/0", Version: "1"}
	possessedCentaurDestroyProgram   = game.ProgramReference{ID: possessedCentaurOracleID + "/activate/0", Version: "1"}
	possessedNomadDestroyProgram     = game.ProgramReference{ID: possessedNomadOracleID + "/activate/0", Version: "1"}
	possessedBarbarianDestroyProgram = game.ProgramReference{ID: possessedBarbarianOracleID + "/activate/0", Version: "1"}
)

var (
	PossessedAven = cardset.Entry{
		OracleID:     possessedAvenOracleID,
		Name:         "Possessed Aven",
		New:          newPossessedAven,
		Programs:     []cardprogram.Program{{Reference: possessedAvenDestroyProgram, Resolve: resolvePossessedDestroyTarget}},
		Verification: "mtg/rules/possessed_threshold_cycle_test.go: TestPossessedAvenThresholdAbility",
	}
	PossessedCentaur = cardset.Entry{
		OracleID:     possessedCentaurOracleID,
		Name:         "Possessed Centaur",
		New:          newPossessedCentaur,
		Programs:     []cardprogram.Program{{Reference: possessedCentaurDestroyProgram, Resolve: resolvePossessedDestroyTarget}},
		Verification: "mtg/rules/possessed_threshold_cycle_test.go: TestPossessedCentaurThresholdAbility",
	}
	PossessedNomad = cardset.Entry{
		OracleID:     possessedNomadOracleID,
		Name:         "Possessed Nomad",
		New:          newPossessedNomad,
		Programs:     []cardprogram.Program{{Reference: possessedNomadDestroyProgram, Resolve: resolvePossessedDestroyTarget}},
		Verification: "mtg/rules/possessed_threshold_cycle_test.go: TestPossessedNomadThresholdAbility",
	}
	PossessedBarbarian = cardset.Entry{
		OracleID:     possessedBarbarianOracleID,
		Name:         "Possessed Barbarian",
		New:          newPossessedBarbarian,
		Programs:     []cardprogram.Program{{Reference: possessedBarbarianDestroyProgram, Resolve: resolvePossessedDestroyTarget}},
		Verification: "mtg/rules/possessed_threshold_cycle_test.go: TestPossessedBarbarianThresholdAbility",
	}
)

func newPossessedAven() *game.CardDef {
	return newPossessedThresholdCreature(
		"Possessed Aven", possessedAvenOracleText, color.Blue, cost.Mana{cost.O(2), cost.U, cost.U},
		[]types.Sub{types.Bird, types.Soldier, types.Horror}, game.FlyingStaticBody,
		color.Blue, possessedAvenActivationText, "Destroy target blue creature.", possessedAvenDestroyProgram,
	)
}

func newPossessedCentaur() *game.CardDef {
	return newPossessedThresholdCreature(
		"Possessed Centaur", possessedCentaurOracleText, color.Green, cost.Mana{cost.O(2), cost.G, cost.G},
		[]types.Sub{types.Centaur, types.Horror}, game.TrampleStaticBody,
		color.Green, possessedCentaurActivationText, "Destroy target green creature.", possessedCentaurDestroyProgram,
	)
}

func newPossessedNomad() *game.CardDef {
	return newPossessedThresholdCreature(
		"Possessed Nomad", possessedNomadOracleText, color.White, cost.Mana{cost.O(2), cost.W, cost.W},
		[]types.Sub{types.Human, types.Nomad, types.Horror}, game.VigilanceStaticBody,
		color.White, possessedNomadActivationText, "Destroy target white creature.", possessedNomadDestroyProgram,
	)
}

func newPossessedBarbarian() *game.CardDef {
	return newPossessedThresholdCreature(
		"Possessed Barbarian", possessedBarbarianOracleText, color.Red, cost.Mana{cost.O(2), cost.R, cost.R},
		[]types.Sub{types.Human, types.Barbarian, types.Horror}, game.FirstStrikeStaticBody,
		color.Red, possessedBarbarianActivationText, "Destroy target red creature.", possessedBarbarianDestroyProgram,
	)
}

func newPossessedThresholdCreature(name, oracleText string, printedColor color.Color, manaCost cost.Mana, subtypes []types.Sub, keyword game.StaticAbility, targetColor color.Color, activationText, effectText string, program game.ProgramReference) *game.CardDef {
	activation := &game.ActivatedAbility{
		Text:            activationText,
		ManaCost:        opt.Val(cost.Mana{cost.O(2), cost.B}),
		AdditionalCosts: []cost.Additional{{Kind: cost.AdditionalTap}},
		ZoneOfFunction:  zone.Battlefield,
		Content: game.Mode{
			Text: effectText,
			Targets: []game.TargetSpec{{
				MinTargets: 1,
				MaxTargets: 1,
				Constraint: "creature",
				Allow:      game.TargetAllowPermanent,
				Selection: opt.Val(game.Selection{
					RequiredTypesAny: []types.Card{types.Creature},
					ColorsAny:        []color.Color{targetColor},
				}),
			}},
			Program: program,
		}.Ability(),
	}
	threshold := game.StaticAbility{
		Text: "Threshold — As long as there are seven or more cards in your graveyard, this creature gets +1/+1, is black, and has \"" + activationText + "\"",
		Condition: opt.Val(game.Condition{
			Text: "As long as there are seven or more cards in your graveyard",
			Aggregates: []game.AggregateComparison{{
				Aggregate: game.AggregateControllerGraveyardCardCount,
				Op:        compare.GreaterOrEqual,
				Value:     7,
			}},
		}),
		ContinuousEffects: []game.ContinuousEffect{
			{
				Duration:       game.DurationPermanent,
				AffectedSource: true,
				Layer:          game.LayerPowerToughnessModify,
				PowerDelta:     1,
				ToughnessDelta: 1,
			},
			{
				Duration:       game.DurationPermanent,
				AffectedSource: true,
				Layer:          game.LayerColor,
				SetColors:      []color.Color{color.Black},
			},
			{
				Duration:       game.DurationPermanent,
				AffectedSource: true,
				Layer:          game.LayerAbility,
				AddAbilities:   []game.Ability{activation},
			},
		},
	}

	return &game.CardDef{
		ColorIdentity: color.NewIdentity(printedColor, color.Black),
		CardFace: game.CardFace{
			Name:      name,
			ManaCost:  opt.Val(manaCost),
			Colors:    []color.Color{printedColor},
			Types:     []types.Card{types.Creature},
			Subtypes:  subtypes,
			Power:     opt.Val(game.PT{Value: 3}),
			Toughness: opt.Val(game.PT{Value: 3}),
			StaticAbilities: []game.StaticAbility{
				keyword,
				threshold,
			},
			OracleText: oracleText,
		},
	}
}

func resolvePossessedDestroyTarget(ctx cardprogram.Context) error {
	_, err := ctx.Destroy(game.Destroy{Object: game.TargetPermanentReference(0)})
	return err
}
