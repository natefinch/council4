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
	dictateOfKarametraOracleID = "01cb56d7-f859-46fd-b6c9-40d2c4965b69"
	zhurTaaAncientOracleID     = "6543b60c-12b0-4e69-9074-6a2b468c5234"
	manaFlareOracleID          = "97159138-c34b-416e-b079-5c952383a243"
	heartbeatOfSpringOracleID  = "f15911a5-f597-452e-a015-b115339f28fc"
	landManaDoublerChoice      = game.ChoiceKey("land-mana-doubler-produced-type")
	landManaDoublerTriggerText = "Whenever a player taps a land for mana, that player adds one mana of any type that land produced."
)

var DictateOfKarametra = cardset.Entry{
	OracleID: dictateOfKarametraOracleID,
	Name:     "Dictate of Karametra",
	New:      newDictateOfKarametra,
	Verification: "mtg/rules/land_mana_doubler_cycle_test.go: " +
		"TestDictateOfKarametraCastsWithFlashAndMirrorsLandProducedMana",
}

var ZhurTaaAncient = cardset.Entry{
	OracleID: zhurTaaAncientOracleID,
	Name:     "Zhur-Taa Ancient",
	New:      newZhurTaaAncient,
	Verification: "mtg/rules/land_mana_doubler_cycle_test.go: " +
		"TestZhurTaaAncientCastsAndMirrorsLandProducedMana",
}

var ManaFlare = cardset.Entry{
	OracleID: manaFlareOracleID,
	Name:     "Mana Flare",
	New:      newManaFlare,
	Verification: "mtg/rules/land_mana_doubler_cycle_test.go: " +
		"TestManaFlareCastsAndMirrorsLandProducedMana",
}

var HeartbeatOfSpring = cardset.Entry{
	OracleID: heartbeatOfSpringOracleID,
	Name:     "Heartbeat of Spring",
	New:      newHeartbeatOfSpring,
	Verification: "mtg/rules/land_mana_doubler_cycle_test.go: " +
		"TestHeartbeatOfSpringCastsAndMirrorsLandProducedMana",
}

func newDictateOfKarametra() *game.CardDef {
	return &game.CardDef{
		ColorIdentity: color.NewIdentity(color.Green),
		CardFace: game.CardFace{
			Name:       "Dictate of Karametra",
			ManaCost:   opt.Val(cost.Mana{cost.O(3), cost.G, cost.G}),
			Colors:     []color.Color{color.Green},
			Types:      []types.Card{types.Enchantment},
			OracleText: "Flash\n" + landManaDoublerTriggerText,
			StaticAbilities: []game.StaticAbility{
				game.FlashStaticBody,
			},
			TriggeredAbilities: []game.TriggeredAbility{
				landManaDoublerTrigger(),
			},
		},
	}
}

func newZhurTaaAncient() *game.CardDef {
	return &game.CardDef{
		ColorIdentity: color.NewIdentity(color.Green, color.Red),
		CardFace: game.CardFace{
			Name:       "Zhur-Taa Ancient",
			ManaCost:   opt.Val(cost.Mana{cost.O(3), cost.R, cost.G}),
			Colors:     []color.Color{color.Green, color.Red},
			Types:      []types.Card{types.Creature},
			Subtypes:   []types.Sub{types.Beast},
			Power:      opt.Val(game.PT{Value: 7}),
			Toughness:  opt.Val(game.PT{Value: 5}),
			OracleText: landManaDoublerTriggerText,
			TriggeredAbilities: []game.TriggeredAbility{
				landManaDoublerTrigger(),
			},
		},
	}
}

func newManaFlare() *game.CardDef {
	return &game.CardDef{
		ColorIdentity: color.NewIdentity(color.Red),
		CardFace: game.CardFace{
			Name:       "Mana Flare",
			ManaCost:   opt.Val(cost.Mana{cost.O(2), cost.R}),
			Colors:     []color.Color{color.Red},
			Types:      []types.Card{types.Enchantment},
			OracleText: landManaDoublerTriggerText,
			TriggeredAbilities: []game.TriggeredAbility{
				landManaDoublerTrigger(),
			},
		},
	}
}

func newHeartbeatOfSpring() *game.CardDef {
	return &game.CardDef{
		ColorIdentity: color.NewIdentity(color.Green),
		CardFace: game.CardFace{
			Name:       "Heartbeat of Spring",
			ManaCost:   opt.Val(cost.Mana{cost.O(2), cost.G}),
			Colors:     []color.Color{color.Green},
			Types:      []types.Card{types.Enchantment},
			OracleText: landManaDoublerTriggerText,
			TriggeredAbilities: []game.TriggeredAbility{
				landManaDoublerTrigger(),
			},
		},
	}
}

func landManaDoublerTrigger() game.TriggeredAbility {
	eventPlayer := game.EventPlayerReference()
	return game.TriggeredAbility{
		Text: landManaDoublerTriggerText,
		Trigger: game.TriggerCondition{
			Type: game.TriggerWhenever,
			Pattern: game.TriggerPattern{
				Event:                game.EventPermanentTapped,
				Controller:           game.TriggerControllerAny,
				RequireTappedForMana: true,
				SubjectSelection:     game.Selection{RequiredTypes: []types.Card{types.Land}},
			},
		},
		Content: game.Mode{Sequence: []game.Instruction{
			{Primitive: game.Choose{
				Choice: game.ResolutionChoice{
					Kind:            game.ResolutionChoiceMana,
					Prompt:          "Choose a type of mana that land produced",
					ColorSource:     game.ResolutionChoiceColorSourceTriggerLandProduced,
					PlayerReference: &eventPlayer,
				},
				PublishChoice: landManaDoublerChoice,
			}},
			{Primitive: game.AddMana{
				Amount:     game.Fixed(1),
				ChoiceFrom: landManaDoublerChoice,
				Player:     opt.Val(game.EventPlayerReference()),
			}},
		}}.Ability(),
	}
}
