package authored

import (
	"github.com/natefinch/council4/mtg/cardprogram"
	"github.com/natefinch/council4/mtg/cards/cardset"
	"github.com/natefinch/council4/mtg/game"
	"github.com/natefinch/council4/mtg/game/color"
	"github.com/natefinch/council4/mtg/game/cost"
	"github.com/natefinch/council4/mtg/game/types"
	"github.com/natefinch/council4/mtg/game/zone"
	"github.com/natefinch/council4/opt"
)

const (
	temporalManipulationOracleID = "6b6ac99a-7548-4cad-9fe5-ea611618ab9e"
	captureOfJingzhouOracleID    = "89aa65d9-2502-40b0-90b6-b25a8e9f6155"
	temporalMasteryOracleID      = "5c58b8e6-c572-461e-893e-a8c05f20ba17"
	temporalTrespassOracleID     = "c216b924-88ac-4853-9e95-0c345c09eeb6"

	extraTurnOracleText = "Take an extra turn after this one."

	temporalMasteryOracleText = "Take an extra turn after this one. Exile Temporal Mastery.\n" +
		"Miracle {1}{U} (You may cast this card for its miracle cost when you draw it if it's the first card you drew this turn.)"
	temporalTrespassOracleText = "Delve (Each card you exile from your graveyard while casting this spell pays for {1}.)\n" +
		"Take an extra turn after this one. Exile Temporal Trespass."
)

var (
	TemporalManipulation = extraTurnSpellEntry(
		temporalManipulationOracleID, "Temporal Manipulation", extraTurnOracleText, extraTurnOracleText,
		cost.Mana{cost.O(3), cost.U, cost.U}, opt.V[cost.Mana]{}, false, false,
		"mtg/rules/extra_turn_spells_test.go: TestExtraTurnSpells/Temporal_Manipulation",
	)
	CaptureOfJingzhou = extraTurnSpellEntry(
		captureOfJingzhouOracleID, "Capture of Jingzhou", extraTurnOracleText, extraTurnOracleText,
		cost.Mana{cost.O(3), cost.U, cost.U}, opt.V[cost.Mana]{}, false, false,
		"mtg/rules/extra_turn_spells_test.go: TestExtraTurnSpells/Capture_of_Jingzhou",
	)
	TemporalMastery = extraTurnSpellEntry(
		temporalMasteryOracleID, "Temporal Mastery", temporalMasteryOracleText,
		"Take an extra turn after this one. Exile Temporal Mastery.",
		cost.Mana{cost.O(5), cost.U, cost.U}, opt.Val(cost.Mana{cost.O(1), cost.U}), false, true,
		"mtg/rules/extra_turn_spells_test.go: TestTemporalMasteryMiracle/Temporal_Mastery",
	)
	TemporalTrespass = extraTurnSpellEntry(
		temporalTrespassOracleID, "Temporal Trespass", temporalTrespassOracleText,
		"Take an extra turn after this one. Exile Temporal Trespass.",
		cost.Mana{cost.O(8), cost.U, cost.U, cost.U}, opt.V[cost.Mana]{}, true, true,
		"mtg/rules/extra_turn_spells_test.go: TestTemporalTrespassDelve/Temporal_Trespass",
	)
)

func extraTurnSpellEntry(
	oracleID, name, oracleText, spellText string,
	manaCost cost.Mana,
	miracleCost opt.V[cost.Mana],
	delve, exile bool,
	verification string,
) cardset.Entry {
	program := game.ProgramReference{ID: oracleID + "/spell/0", Version: "1"}

	return cardset.Entry{
		OracleID:     oracleID,
		Name:         name,
		Verification: verification,
		Programs: []cardprogram.Program{{
			Reference: program,
			Resolve: func(ctx cardprogram.Context) error {
				return resolveExtraTurnSpell(ctx, exile)
			},
		}},
		New: func() *game.CardDef {
			face := game.CardFace{
				Name:        name,
				OracleText:  oracleText,
				ManaCost:    opt.Val(manaCost),
				Types:       []types.Card{types.Sorcery},
				Colors:      []color.Color{color.Blue},
				MiracleCost: miracleCost,
				SpellAbility: opt.Val(game.Mode{
					Text:    spellText,
					Program: program,
				}.Ability()),
			}
			if delve {
				face.StaticAbilities = []game.StaticAbility{game.DelveStaticBody}
			}
			return &game.CardDef{
				ColorIdentity: color.NewIdentity(color.Blue),
				CardFace:      face,
			}
		},
	}
}

func resolveExtraTurnSpell(ctx cardprogram.Context, exile bool) error {
	if _, err := ctx.Execute(game.TakeExtraTurn{Player: game.ControllerReference()}); err != nil {
		return err
	}
	if !exile {
		return nil
	}
	_, err := ctx.Execute(game.MoveResolvingSpell{Destination: zone.Exile})
	return err
}
