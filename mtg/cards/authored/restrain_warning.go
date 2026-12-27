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
	restrainOracleID   = "5aa66cb0-86b9-4e85-9a17-df78416d682d"
	warningOracleID    = "c5ba0f0f-65c5-4ffa-987a-f320b401ec8f"
	restrainOracleText = "Prevent all combat damage that would be dealt by target attacking creature this turn.\nDraw a card."
	warningOracleText  = "Prevent all combat damage that would be dealt by target attacking creature this turn."
)

var (
	RestrainProgram = game.ProgramReference{
		ID:      restrainOracleID + "/spell/0",
		Version: "1",
	}
	WarningProgram = game.ProgramReference{
		ID:      warningOracleID + "/spell/0",
		Version: "1",
	}

	Restrain = cardset.Entry{
		OracleID: restrainOracleID,
		Name:     "Restrain",
		New:      newRestrain,
		Programs: []cardprogram.Program{{Reference: RestrainProgram, Resolve: resolveRestrain}},
		Verification: "mtg/rules/combat_damage_prevention_spells_test.go: " +
			"TestRestrainPreventsAttackingCreatureDamageAndDraws/Restrain",
	}
	Warning = cardset.Entry{
		OracleID: warningOracleID,
		Name:     "Warning",
		New:      newWarning,
		Programs: []cardprogram.Program{{Reference: WarningProgram, Resolve: resolveWarning}},
		Verification: "mtg/rules/combat_damage_prevention_spells_test.go: " +
			"TestWarningPreventsAttackingCreatureDamage/Warning",
	}
)

func newRestrain() *game.CardDef {
	return newAttackingCreatureDamagePreventionSpell(
		"Restrain",
		restrainOracleText,
		RestrainProgram,
		cost.Mana{cost.O(2), cost.W},
	)
}

func newWarning() *game.CardDef {
	return newAttackingCreatureDamagePreventionSpell(
		"Warning",
		warningOracleText,
		WarningProgram,
		cost.Mana{cost.W},
	)
}

func newAttackingCreatureDamagePreventionSpell(
	name, oracleText string,
	program game.ProgramReference,
	manaCost cost.Mana,
) *game.CardDef {
	return &game.CardDef{
		ColorIdentity: color.NewIdentity(color.White),
		CardFace: game.CardFace{
			Name:       name,
			OracleText: oracleText,
			ManaCost:   opt.Val(manaCost),
			Types:      []types.Card{types.Instant},
			Colors:     []color.Color{color.White},
			SpellAbility: opt.Val(game.Mode{
				Text:    oracleText,
				Program: program,
				Targets: []game.TargetSpec{{
					MinTargets: 1,
					MaxTargets: 1,
					Constraint: "target attacking creature",
					Allow:      game.TargetAllowPermanent,
					Selection: opt.Val(game.Selection{
						RequiredTypes: []types.Card{types.Creature},
						CombatState:   game.CombatStateAttacking,
					}),
				}},
			}.Ability()),
		},
	}
}

func preventTargetAttackerCombatDamage(ctx cardprogram.Context) error {
	_, err := ctx.Execute(game.PreventDamage{
		Object:     game.TargetPermanentReference(0),
		All:        true,
		CombatOnly: true,
		BySource:   true,
	})
	return err
}

func resolveWarning(ctx cardprogram.Context) error {
	return preventTargetAttackerCombatDamage(ctx)
}

func resolveRestrain(ctx cardprogram.Context) error {
	if err := preventTargetAttackerCombatDamage(ctx); err != nil {
		return err
	}
	_, err := ctx.Execute(game.Draw{
		Amount: game.Fixed(1),
		Player: game.ControllerReference(),
	})
	return err
}
