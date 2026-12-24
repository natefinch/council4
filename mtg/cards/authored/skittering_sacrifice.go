package authored

import (
	"github.com/natefinch/council4/mtg/cards/cardset"
	"github.com/natefinch/council4/mtg/game"
	"github.com/natefinch/council4/mtg/game/color"
	"github.com/natefinch/council4/mtg/game/cost"
	"github.com/natefinch/council4/mtg/game/types"
	"github.com/natefinch/council4/opt"
)

var SkitteringHorror = cardset.Entry{
	OracleID: "4344abeb-47ab-4638-b50f-dd502f14c1af",
	Name:     "Skittering Horror",
	Verification: "mtg/rules/skittering_sacrifice_test.go: " +
		"TestSkitteringHorrorSacrificesWhenControllerCastsCreatureSpell",
	New: newSkitteringHorror,
}

func newSkitteringHorror() *game.CardDef {
	const text = "When you cast a creature spell, sacrifice this creature."
	return &game.CardDef{
		ColorIdentity: color.NewIdentity(color.Black),
		CardFace: game.CardFace{
			Name:       "Skittering Horror",
			ManaCost:   opt.Val(cost.Mana{cost.O(2), cost.B}),
			Colors:     []color.Color{color.Black},
			Types:      []types.Card{types.Creature},
			Subtypes:   []types.Sub{"Phyrexian", "Horror"},
			Power:      opt.Val(game.PT{Value: 4}),
			Toughness:  opt.Val(game.PT{Value: 3}),
			OracleText: text,
			TriggeredAbilities: []game.TriggeredAbility{
				skitteringCastSacrificeTrigger(text),
			},
		},
	}
}

var SkitteringMonstrosity = cardset.Entry{
	OracleID: "c6cd6934-b661-455a-8de5-ceb920664bbe",
	Name:     "Skittering Monstrosity",
	Verification: "mtg/rules/skittering_sacrifice_test.go: " +
		"TestSkitteringMonstrositySacrificesWhenControllerCastsCreatureSpell",
	New: newSkitteringMonstrosity,
}

func newSkitteringMonstrosity() *game.CardDef {
	const text = "When you cast a creature spell, sacrifice this creature."
	return &game.CardDef{
		ColorIdentity: color.NewIdentity(color.Black),
		CardFace: game.CardFace{
			Name:       "Skittering Monstrosity",
			ManaCost:   opt.Val(cost.Mana{cost.O(3), cost.B, cost.B}),
			Colors:     []color.Color{color.Black},
			Types:      []types.Card{types.Creature},
			Subtypes:   []types.Sub{"Horror"},
			Power:      opt.Val(game.PT{Value: 5}),
			Toughness:  opt.Val(game.PT{Value: 5}),
			OracleText: text,
			TriggeredAbilities: []game.TriggeredAbility{
				skitteringCastSacrificeTrigger(text),
			},
		},
	}
}

var SkitteringSkirge = cardset.Entry{
	OracleID: "fae1d5d9-a50e-423e-8692-3e41f39df081",
	Name:     "Skittering Skirge",
	Verification: "mtg/rules/skittering_sacrifice_test.go: " +
		"TestSkitteringSkirgeFliesAndSacrificesWhenControllerCastsCreatureSpell",
	New: newSkitteringSkirge,
}

func newSkitteringSkirge() *game.CardDef {
	const text = "Flying\nWhen you cast a creature spell, sacrifice this creature."
	return &game.CardDef{
		ColorIdentity: color.NewIdentity(color.Black),
		CardFace: game.CardFace{
			Name:       "Skittering Skirge",
			ManaCost:   opt.Val(cost.Mana{cost.B, cost.B}),
			Colors:     []color.Color{color.Black},
			Types:      []types.Card{types.Creature},
			Subtypes:   []types.Sub{"Phyrexian", "Imp"},
			Power:      opt.Val(game.PT{Value: 3}),
			Toughness:  opt.Val(game.PT{Value: 2}),
			OracleText: text,
			StaticAbilities: []game.StaticAbility{
				game.FlyingStaticBody,
			},
			TriggeredAbilities: []game.TriggeredAbility{
				skitteringCastSacrificeTrigger(text),
			},
		},
	}
}

func skitteringCastSacrificeTrigger(text string) game.TriggeredAbility {
	return game.TriggeredAbility{
		Text: text,
		Trigger: game.TriggerCondition{
			Type: game.TriggerWhenever,
			Pattern: game.TriggerPattern{
				Event:  game.EventSpellCast,
				Player: game.TriggerPlayerYou,
				CardSelection: game.Selection{
					RequiredTypes: []types.Card{types.Creature},
				},
			},
		},
		Content: game.Mode{
			Text: text,
			Sequence: []game.Instruction{{
				Primitive: game.Sacrifice{Object: game.SourcePermanentReference()},
			}},
		}.Ability(),
	}
}
