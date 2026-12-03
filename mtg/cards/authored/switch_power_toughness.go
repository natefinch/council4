package authored

import (
	"github.com/natefinch/council4/mtg/cards/cardset"
	"github.com/natefinch/council4/mtg/game"
	"github.com/natefinch/council4/mtg/game/color"
	"github.com/natefinch/council4/mtg/game/cost"
	"github.com/natefinch/council4/mtg/game/mana"
	"github.com/natefinch/council4/mtg/game/types"
	"github.com/natefinch/council4/opt"
)

const (
	aboutFaceOracleID     = "8a810017-06ac-4824-bc2f-a7d303d58ad7"
	insideOutOracleID     = "623d9db1-a3af-4a1c-9643-975de364e073"
	transmutationOracleID = "72a75113-4ddf-460d-8d9b-03931c2788da"
	twistedImageOracleID  = "4a40cee1-fc09-4f97-aef8-440778d8c0ca"

	switchPTText     = "Switch target creature's power and toughness until end of turn."
	insideOutText    = switchPTText + "\nDraw a card."
	twistedImageText = switchPTText + "\nDraw a card."
)

var (
	AboutFace = cardset.Entry{
		OracleID:     aboutFaceOracleID,
		Name:         "About Face",
		New:          newAboutFace,
		Verification: "mtg/rules/switch_power_toughness_test.go: TestAboutFaceSwitchesTargetCreaturePowerAndToughness",
	}
	InsideOut = cardset.Entry{
		OracleID:     insideOutOracleID,
		Name:         "Inside Out",
		New:          newInsideOut,
		Verification: "mtg/rules/switch_power_toughness_test.go: TestInsideOutSwitchesAndDraws",
	}
	Transmutation = cardset.Entry{
		OracleID:     transmutationOracleID,
		Name:         "Transmutation",
		New:          newTransmutation,
		Verification: "mtg/rules/switch_power_toughness_test.go: TestTransmutationSwitchesTargetCreaturePowerAndToughness",
	}
	TwistedImage = cardset.Entry{
		OracleID:     twistedImageOracleID,
		Name:         "Twisted Image",
		New:          newTwistedImage,
		Verification: "mtg/rules/switch_power_toughness_test.go: TestTwistedImageSwitchesAndDraws",
	}
)

func switchCreaturePTMode(text string, sequence ...game.Instruction) game.Mode {
	return game.Mode{
		Text: text,
		Targets: []game.TargetSpec{{
			MinTargets: 1,
			MaxTargets: 1,
			Constraint: "target creature",
			Allow:      game.TargetAllowPermanent,
			Selection:  opt.Val(game.Selection{RequiredTypesAny: []types.Card{types.Creature}}),
		}},
		Sequence: sequence,
	}
}

func switchCreaturePTInstruction() game.Instruction {
	return game.Instruction{Primitive: game.ApplyContinuous{
		Object: opt.Val(game.TargetPermanentReference(0)),
		ContinuousEffects: []game.ContinuousEffect{{
			Layer: game.LayerPowerToughnessSwitch,
		}},
		Duration: game.DurationUntilEndOfTurn,
	}}
}

func newAboutFace() *game.CardDef {
	return &game.CardDef{
		ColorIdentity: color.NewIdentity(color.Red),
		CardFace: game.CardFace{
			Name:       "About Face",
			OracleText: switchPTText,
			ManaCost:   opt.Val(cost.Mana{cost.R}),
			Types:      []types.Card{types.Instant},
			Colors:     []color.Color{color.Red},
			SpellAbility: opt.Val(switchCreaturePTMode(
				switchPTText,
				switchCreaturePTInstruction(),
			).Ability()),
		},
	}
}

func newInsideOut() *game.CardDef {
	return &game.CardDef{
		ColorIdentity: color.NewIdentity(color.Blue, color.Red),
		CardFace: game.CardFace{
			Name:       "Inside Out",
			OracleText: insideOutText,
			ManaCost:   opt.Val(cost.Mana{cost.O(1), cost.HybridMana(mana.U, mana.R)}),
			Types:      []types.Card{types.Instant},
			Colors:     []color.Color{color.Blue, color.Red},
			SpellAbility: opt.Val(switchCreaturePTMode(
				insideOutText,
				switchCreaturePTInstruction(),
				game.Instruction{Primitive: game.Draw{Player: game.ControllerReference(), Amount: game.Fixed(1)}},
			).Ability()),
		},
	}
}

func newTransmutation() *game.CardDef {
	return &game.CardDef{
		ColorIdentity: color.NewIdentity(color.Black),
		CardFace: game.CardFace{
			Name:       "Transmutation",
			OracleText: switchPTText,
			ManaCost:   opt.Val(cost.Mana{cost.O(1), cost.B}),
			Types:      []types.Card{types.Instant},
			Colors:     []color.Color{color.Black},
			SpellAbility: opt.Val(switchCreaturePTMode(
				switchPTText,
				switchCreaturePTInstruction(),
			).Ability()),
		},
	}
}

func newTwistedImage() *game.CardDef {
	return &game.CardDef{
		ColorIdentity: color.NewIdentity(color.Blue),
		CardFace: game.CardFace{
			Name:       "Twisted Image",
			OracleText: twistedImageText,
			ManaCost:   opt.Val(cost.Mana{cost.U}),
			Types:      []types.Card{types.Instant},
			Colors:     []color.Color{color.Blue},
			SpellAbility: opt.Val(switchCreaturePTMode(
				twistedImageText,
				switchCreaturePTInstruction(),
				game.Instruction{Primitive: game.Draw{Player: game.ControllerReference(), Amount: game.Fixed(1)}},
			).Ability()),
		},
	}
}
