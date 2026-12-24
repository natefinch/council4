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
	arcaneAmphisbaenaOracleID = "5c151e3b-fcf2-4adb-a60b-9eff0c360705"
	arcaneAmphisbaenaText     = "Deathtouch\nWhen this creature enters, empower Jace 2. (Put two loyalty counters on a Jace token you control. If you don't control one, first create a blue Jace planeswalker token with \"[−1]: Surveil 1\" and \"[−3]: Draw a card.\")"
	arcaneAmphisbaenaEntry    = "When this creature enters, empower Jace 2."

	mindseekerOculusOracleID = "aa9547b3-e4e4-4557-9dd1-3aa9a7cb9937"
	mindseekerOculusText     = "When this creature enters, empower Jace 4. (Put four loyalty counters on a Jace token you control. If you don't control one, first create a blue Jace planeswalker token with \"[−1]: Surveil 1\" and \"[−3]: Draw a card.\")"
	mindseekerOculusEntry    = "When this creature enters, empower Jace 4."

	keeperQuietHourOracleID = "ecdfee75-15fd-41ea-89d4-4bfc1fa4d032"
	keeperQuietHourText     = "When this creature enters, empower Jace 2. (Put two loyalty counters on a Jace token you control. If you don't control one, first create a blue Jace planeswalker token with \"[−1]: Surveil 1\" and \"[−3]: Draw a card.\")"
	keeperQuietHourEntry    = "When this creature enters, empower Jace 2."
)

var ArcaneAmphisbaena = cardset.Entry{
	OracleID: arcaneAmphisbaenaOracleID,
	Name:     "Arcane Amphisbaena",
	Verification: "mtg/rules/empower_jace_etb_cards_test.go: " +
		"TestEmpowerJaceETBCards/Arcane_Amphisbaena",
	New: newArcaneAmphisbaena,
}

func newArcaneAmphisbaena() *game.CardDef {
	return &game.CardDef{
		ColorIdentity: color.NewIdentity(color.Green),
		CardFace: game.CardFace{
			Name:       "Arcane Amphisbaena",
			ManaCost:   opt.Val(cost.Mana{cost.O(1), cost.G}),
			OracleText: arcaneAmphisbaenaText,
			Types:      []types.Card{types.Creature},
			Subtypes:   []types.Sub{types.Snake},
			Colors:     []color.Color{color.Green},
			Power:      opt.Val(game.PT{Value: 1}),
			Toughness:  opt.Val(game.PT{Value: 1}),
			StaticAbilities: []game.StaticAbility{
				game.DeathtouchStaticBody,
			},
			TriggeredAbilities: []game.TriggeredAbility{
				empowerJaceETB(arcaneAmphisbaenaEntry, 2),
			},
		},
	}
}

var MindseekerOculus = cardset.Entry{
	OracleID: mindseekerOculusOracleID,
	Name:     "Mindseeker Oculus",
	Verification: "mtg/rules/empower_jace_etb_cards_test.go: " +
		"TestEmpowerJaceETBCards/Mindseeker_Oculus",
	New: newMindseekerOculus,
}

func newMindseekerOculus() *game.CardDef {
	return &game.CardDef{
		ColorIdentity: color.NewIdentity(color.Blue),
		CardFace: game.CardFace{
			Name:       "Mindseeker Oculus",
			ManaCost:   opt.Val(cost.Mana{cost.O(2), cost.U}),
			OracleText: mindseekerOculusText,
			Types:      []types.Card{types.Creature},
			Subtypes:   []types.Sub{types.Homunculus},
			Colors:     []color.Color{color.Blue},
			Power:      opt.Val(game.PT{Value: 2}),
			Toughness:  opt.Val(game.PT{Value: 1}),
			TriggeredAbilities: []game.TriggeredAbility{
				empowerJaceETB(mindseekerOculusEntry, 4),
			},
		},
	}
}

var KeeperOfTheQuietHour = cardset.Entry{
	OracleID: keeperQuietHourOracleID,
	Name:     "Keeper of the Quiet Hour",
	Verification: "mtg/rules/empower_jace_etb_cards_test.go: " +
		"TestEmpowerJaceETBCards/Keeper_of_the_Quiet_Hour",
	New: newKeeperOfTheQuietHour,
}

func newKeeperOfTheQuietHour() *game.CardDef {
	return &game.CardDef{
		ColorIdentity: color.NewIdentity(),
		CardFace: game.CardFace{
			Name:       "Keeper of the Quiet Hour",
			ManaCost:   opt.Val(cost.Mana{cost.O(3)}),
			OracleText: keeperQuietHourText,
			Types:      []types.Card{types.Artifact, types.Creature},
			Subtypes:   []types.Sub{types.Chimera},
			Power:      opt.Val(game.PT{Value: 3}),
			Toughness:  opt.Val(game.PT{Value: 2}),
			TriggeredAbilities: []game.TriggeredAbility{
				empowerJaceETB(keeperQuietHourEntry, 2),
			},
		},
	}
}

func empowerJaceETB(text string, amount int) game.TriggeredAbility {
	return game.TriggeredAbility{
		Text: text,
		Trigger: game.TriggerCondition{
			Type: game.TriggerWhen,
			Pattern: game.TriggerPattern{
				Event:  game.EventPermanentEnteredBattlefield,
				Source: game.TriggerSourceSelf,
			},
		},
		Content: game.Mode{
			Text: text,
			Sequence: []game.Instruction{{
				Primitive: game.EmpowerJace{Amount: game.Fixed(amount)},
			}},
		}.Ability(),
	}
}
