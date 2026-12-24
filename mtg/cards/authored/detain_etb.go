package authored

import (
	"github.com/natefinch/council4/mtg/cardprogram"
	"github.com/natefinch/council4/mtg/cards/cardset"
	"github.com/natefinch/council4/mtg/game"
	"github.com/natefinch/council4/mtg/game/color"
	"github.com/natefinch/council4/mtg/game/cost"
	"github.com/natefinch/council4/mtg/game/types"
	"github.com/natefinch/council4/opt"
)

const (
	azoriusArresterOracleID        = "3f2a27a1-f9cf-4dac-a248-5c6af4de3722"
	isperiasSkywatchOracleID       = "5101fa05-3cca-499c-8c48-198ba0f8c672"
	soulswornSpiritOracleID        = "e67e3cf1-6da9-4b52-a945-47bf54f69ffa"
	detainETBText                  = "When this creature enters, detain target creature an opponent controls. (Until your next turn, that creature can't attack or block and its activated abilities can't be activated.)"
	soulswornSpiritUnblockableText = "This creature can't be blocked."
)

var (
	azoriusArresterDetainProgram  = game.ProgramReference{ID: azoriusArresterOracleID + "/trigger/0", Version: "1"}
	isperiasSkywatchDetainProgram = game.ProgramReference{ID: isperiasSkywatchOracleID + "/trigger/0", Version: "1"}
	soulswornSpiritDetainProgram  = game.ProgramReference{ID: soulswornSpiritOracleID + "/trigger/0", Version: "1"}

	AzoriusArrester = cardset.Entry{
		OracleID:     azoriusArresterOracleID,
		Name:         "Azorius Arrester",
		New:          newAzoriusArrester,
		Programs:     []cardprogram.Program{{Reference: azoriusArresterDetainProgram, Resolve: resolveDetainETB}},
		Verification: "mtg/rules/detain_etb_test.go: TestDetainETBCards/Azorius_Arrester",
	}
	IsperiasSkywatch = cardset.Entry{
		OracleID:     isperiasSkywatchOracleID,
		Name:         "Isperia's Skywatch",
		New:          newIsperiasSkywatch,
		Programs:     []cardprogram.Program{{Reference: isperiasSkywatchDetainProgram, Resolve: resolveDetainETB}},
		Verification: "mtg/rules/detain_etb_test.go: TestDetainETBCards/Isperia's_Skywatch",
	}
	SoulswornSpirit = cardset.Entry{
		OracleID:     soulswornSpiritOracleID,
		Name:         "Soulsworn Spirit",
		New:          newSoulswornSpirit,
		Programs:     []cardprogram.Program{{Reference: soulswornSpiritDetainProgram, Resolve: resolveDetainETB}},
		Verification: "mtg/rules/detain_etb_test.go: TestDetainETBCards/Soulsworn_Spirit",
	}
)

func newAzoriusArrester() *game.CardDef {
	return newDetainETBCreature(
		"Azorius Arrester", detainETBText,
		cost.Mana{cost.O(1), cost.W}, color.White,
		[]types.Sub{types.Human, types.Soldier}, 2, 1,
		azoriusArresterDetainProgram,
	)
}

func newIsperiasSkywatch() *game.CardDef {
	return newDetainETBCreature(
		"Isperia's Skywatch", "Flying\n"+detainETBText,
		cost.Mana{cost.O(5), cost.U}, color.Blue,
		[]types.Sub{types.Sub("Vedalken"), types.Knight}, 3, 3,
		isperiasSkywatchDetainProgram, game.FlyingStaticBody,
	)
}

func newSoulswornSpirit() *game.CardDef {
	return newDetainETBCreature(
		"Soulsworn Spirit", soulswornSpiritUnblockableText+"\n"+detainETBText,
		cost.Mana{cost.O(3), cost.U}, color.Blue,
		[]types.Sub{types.Sub("Spirit")}, 2, 1,
		soulswornSpiritDetainProgram,
		game.StaticAbility{
			Text:        soulswornSpiritUnblockableText,
			RuleEffects: []game.RuleEffect{{Kind: game.RuleEffectCantBeBlocked, AffectedSource: true}},
		},
	)
}

func newDetainETBCreature(
	name, oracleText string,
	manaCost cost.Mana,
	cardColor color.Color,
	subtypes []types.Sub,
	power, toughness int,
	program game.ProgramReference,
	staticAbilities ...game.StaticAbility,
) *game.CardDef {
	return &game.CardDef{
		ColorIdentity: color.NewIdentity(cardColor),
		CardFace: game.CardFace{
			Name:            name,
			ManaCost:        opt.Val(manaCost),
			Colors:          []color.Color{cardColor},
			Types:           []types.Card{types.Creature},
			Subtypes:        subtypes,
			Power:           opt.Val(game.PT{Value: power}),
			Toughness:       opt.Val(game.PT{Value: toughness}),
			OracleText:      oracleText,
			StaticAbilities: staticAbilities,
			TriggeredAbilities: []game.TriggeredAbility{{
				Text: detainETBText,
				Trigger: game.TriggerCondition{
					Type: game.TriggerWhen,
					Pattern: game.TriggerPattern{
						Event:  game.EventPermanentEnteredBattlefield,
						Source: game.TriggerSourceSelf,
					},
				},
				Content: game.Mode{
					Text: detainETBText,
					Targets: []game.TargetSpec{{
						MinTargets: 1,
						MaxTargets: 1,
						Constraint: "target creature an opponent controls",
						Allow:      game.TargetAllowPermanent,
						Selection: opt.Val(game.Selection{
							RequiredTypes: []types.Card{types.Creature},
							Controller:    game.ControllerOpponent,
						}),
					}},
					Program: program,
				}.Ability(),
			}},
		},
	}
}

func resolveDetainETB(ctx cardprogram.Context) error {
	_, err := ctx.Execute(game.ApplyRule{
		Object: opt.Val(game.TargetPermanentReference(0)),
		RuleEffects: []game.RuleEffect{
			{Kind: game.RuleEffectCantAttack},
			{Kind: game.RuleEffectCantBlock},
			{Kind: game.RuleEffectCantActivateAbilitiesOfPermanent},
		},
		Duration: game.DurationUntilYourNextTurn,
	})
	return err
}
