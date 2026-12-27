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
	divineLightOracleID = "924bf3bb-9f06-4a2c-a17f-3fe11551bcf2"
	sivvisRuseOracleID  = "c5edfaae-3ecd-41ad-970f-8cecb09bf1e4"

	teamCreatureDamagePreventionText = "Prevent all damage that would be dealt this turn to creatures you control."
	divineLightOracleText            = teamCreatureDamagePreventionText
	sivvisRuseOracleText             = "If an opponent controls a Mountain and you control a Plains, you may cast this spell without paying its mana cost.\n" +
		teamCreatureDamagePreventionText
)

var (
	DivineLightProgram = game.ProgramReference{ID: divineLightOracleID + "/spell/0", Version: "1"}
	SivvisRuseProgram  = game.ProgramReference{ID: sivvisRuseOracleID + "/spell/0", Version: "1"}

	DivineLight = cardset.Entry{
		OracleID: divineLightOracleID,
		Name:     "Divine Light",
		New:      newDivineLight,
		Programs: []cardprogram.Program{{
			Reference: DivineLightProgram,
			Resolve:   resolveTeamCreatureDamagePrevention,
		}},
		Verification: "mtg/rules/team_creature_damage_prevention_test.go: " +
			"TestTeamCreatureDamagePrevention/Divine_Light",
	}
	SivvisRuse = cardset.Entry{
		OracleID: sivvisRuseOracleID,
		Name:     "Sivvi's Ruse",
		New:      newSivvisRuse,
		Programs: []cardprogram.Program{{
			Reference: SivvisRuseProgram,
			Resolve:   resolveTeamCreatureDamagePrevention,
		}},
		Verification: "mtg/rules/team_creature_damage_prevention_test.go: " +
			"TestTeamCreatureDamagePrevention/Sivvi's_Ruse",
	}
)

func newDivineLight() *game.CardDef {
	return newTeamCreatureDamagePreventionCard(
		"Divine Light", divineLightOracleText, types.Sorcery,
		cost.Mana{cost.W}, DivineLightProgram,
	)
}

func newSivvisRuse() *game.CardDef {
	def := newTeamCreatureDamagePreventionCard(
		"Sivvi's Ruse", sivvisRuseOracleText, types.Instant,
		cost.Mana{cost.O(2), cost.W, cost.W}, SivvisRuseProgram,
	)
	def.CardFace.AlternativeCosts = []cost.Alternative{{
		Label:    "Cast without paying its mana cost",
		ManaCost: opt.Val(cost.Mana{}),
		Conditions: []cost.AlternativePredicate{
			{Kind: cost.AlternativeConditionOpponentControlsPermanentSubtype, Subtype: types.Mountain},
			{Kind: cost.AlternativeConditionControlsPermanentSubtype, Subtype: types.Plains},
		},
	}}
	return def
}

func newTeamCreatureDamagePreventionCard(
	name, oracleText string,
	spellType types.Card,
	manaCost cost.Mana,
	program game.ProgramReference,
) *game.CardDef {
	return &game.CardDef{
		ColorIdentity: color.NewIdentity(color.White),
		CardFace: game.CardFace{
			Name:       name,
			OracleText: oracleText,
			ManaCost:   opt.Val(manaCost),
			Types:      []types.Card{spellType},
			Colors:     []color.Color{color.White},
			SpellAbility: opt.Val(game.Mode{
				Text:    teamCreatureDamagePreventionText,
				Program: program,
			}.Ability()),
		},
	}
}

func resolveTeamCreatureDamagePrevention(ctx cardprogram.Context) error {
	_, err := ctx.Execute(game.PreventDamage{
		Player:                 game.ControllerReference(),
		All:                    true,
		AndControlledCreatures: true,
	})
	return err
}
