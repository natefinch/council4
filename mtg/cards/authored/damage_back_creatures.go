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
	damageBackText      = "Whenever this creature is dealt damage, it deals that much damage to you."
	firedrinkerPumpText = "{1}{R}: This creature gets +1/+0 until end of turn and deals 1 damage to you."
)

var ShinkaGatekeeper = cardset.Entry{
	OracleID: "7792d3af-5c64-4d0a-a2b3-b903d787b0ab",
	Name:     "Shinka Gatekeeper",
	New:      newShinkaGatekeeper,
	Verification: "mtg/rules/damage_back_creatures_test.go: TestShinkaGatekeeperDamageBack; " +
		"printing 8fdaf49b-9524-4824-807e-c40fcb381742; Scryfall rulings retrieved 2026-12-24 (empty); " +
		"CR 2026-11-06 113.7a, 120.3a, 120.4b/c, 120.5, 601.2f-h, 603.2c/g, 603.3a, 608.2h",
}

var JackalPup = cardset.Entry{
	OracleID: "993e41e6-0643-4a1f-8ada-b7a4aae486d9",
	Name:     "Jackal Pup",
	New:      newJackalPup,
	Verification: "mtg/rules/damage_back_creatures_test.go: TestJackalPupDamageBack; " +
		"printing 9d8743b2-30e3-4d15-89fc-72974747aec5; Scryfall rulings retrieved 2026-12-24 (empty); " +
		"CR 2026-11-06 113.7a, 120.3a, 120.4b/c, 120.5, 601.2f-h, 603.2c/g, 603.3a, 608.2h",
}

var FiredrinkerSatyr = cardset.Entry{
	OracleID: "bb107b33-ae2e-4d45-b537-1e6e25c66ec8",
	Name:     "Firedrinker Satyr",
	New:      newFiredrinkerSatyr,
	Verification: "mtg/rules/damage_back_creatures_test.go: TestFiredrinkerSatyrActivationAndDamageBack; " +
		"printing 683eaf5a-2f43-477f-b212-70ca5fe04f13; Scryfall rulings retrieved 2026-12-24 (2 WotC, 2013-09-15); " +
		"CR 2026-11-06 113.7a, 120.3a, 120.4b/c, 120.5, 601.2f-h, 602.2a-b, 603.2c/g, 603.3a, 608.2h, 611.2a",
}

func damageBackTriggeredAbility() game.TriggeredAbility {
	return game.TriggeredAbility{
		Text: damageBackText,
		Trigger: game.TriggerCondition{
			Type: game.TriggerWhenever,
			Pattern: game.TriggerPattern{
				Event:           game.EventDamageDealt,
				Source:          game.TriggerSourceSelf,
				Subject:         game.TriggerSubjectPermanent,
				DamageRecipient: game.DamageRecipientPermanent,
			},
		},
		Content: game.Mode{
			Text: damageBackText,
			Sequence: []game.Instruction{{Primitive: game.Damage{
				Amount: game.Dynamic(game.DynamicAmount{
					Kind:       game.DynamicAmountEventDamage,
					Multiplier: 1,
				}),
				Recipient:    game.PlayerDamageRecipient(game.ControllerReference()),
				DamageSource: opt.Val(game.EventPermanentReference()),
			}}},
		}.Ability(),
	}
}

func damageBackCreature(name string, manaCost cost.Mana, subtypes []types.Sub, power, toughness int, oracleText string) *game.CardDef {
	return &game.CardDef{
		ColorIdentity: color.NewIdentity(color.Red),
		CardFace: game.CardFace{
			Name:               name,
			OracleText:         oracleText,
			ManaCost:           opt.Val(manaCost),
			Types:              []types.Card{types.Creature},
			Subtypes:           subtypes,
			Colors:             []color.Color{color.Red},
			Power:              opt.Val(game.PT{Value: power}),
			Toughness:          opt.Val(game.PT{Value: toughness}),
			TriggeredAbilities: []game.TriggeredAbility{damageBackTriggeredAbility()},
		},
	}
}

func newShinkaGatekeeper() *game.CardDef {
	return damageBackCreature("Shinka Gatekeeper", cost.Mana{cost.O(2), cost.R},
		[]types.Sub{types.Ogre, types.Warrior}, 3, 2, damageBackText)
}

func newJackalPup() *game.CardDef {
	return damageBackCreature("Jackal Pup", cost.Mana{cost.R},
		[]types.Sub{types.Jackal}, 2, 1, damageBackText)
}

func newFiredrinkerSatyr() *game.CardDef {
	def := damageBackCreature("Firedrinker Satyr", cost.Mana{cost.R},
		[]types.Sub{types.Satyr, types.Shaman}, 2, 1, damageBackText+"\n"+firedrinkerPumpText)
	def.ActivatedAbilities = []game.ActivatedAbility{{
		Text:           firedrinkerPumpText,
		ZoneOfFunction: zone.Battlefield,
		ManaCost:       opt.Val(cost.Mana{cost.O(1), cost.R}),
		Content: game.Mode{
			Text: firedrinkerPumpText,
			Sequence: []game.Instruction{
				{Primitive: game.ModifyPT{
					Object:     game.SourcePermanentReference(),
					PowerDelta: game.Fixed(1),
					Duration:   game.DurationUntilEndOfTurn,
				}},
				{Primitive: game.Damage{
					Amount:       game.Fixed(1),
					Recipient:    game.PlayerDamageRecipient(game.ControllerReference()),
					DamageSource: opt.Val(game.SourcePermanentReference()),
				}},
			},
		}.Ability(),
	}}
	return def
}
