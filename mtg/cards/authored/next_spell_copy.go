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

const nextSpellCopyText = "When you next cast an instant or sorcery spell this turn, copy that spell. You may choose new targets for the copy."

var PigmentWranglerStrikingPalette = cardset.Entry{
	OracleID: "c008d60a-ee06-4411-b8e7-c2df13616105",
	Name:     "Pigment Wrangler // Striking Palette",
	New:      newPigmentWranglerStrikingPalette,
	Verification: "mtg/rules/one_shot_spell_copy_test.go: " +
		"TestNextSpellCopyScenarios/PigmentWranglerStrikingPalette",
}

var GalvanicIteration = cardset.Entry{
	OracleID: "c51ed6e3-813b-49c4-b1de-7f92a77f8f6e",
	Name:     "Galvanic Iteration",
	New:      newGalvanicIteration,
	Verification: "mtg/rules/one_shot_spell_copy_test.go: " +
		"TestNextSpellCopyScenarios/GalvanicIteration",
}

var TeachByExample = cardset.Entry{
	OracleID: "d85ba214-fa05-44ca-a7f9-ab2c5dc07962",
	Name:     "Teach by Example",
	New:      newTeachByExample,
	Verification: "mtg/rules/one_shot_spell_copy_test.go: " +
		"TestNextSpellCopyScenarios/TeachByExample",
}

func newPigmentWranglerStrikingPalette() *game.CardDef {
	return &game.CardDef{
		ColorIdentity: color.NewIdentity(color.Red),
		CardFace: game.CardFace{
			Name:            "Pigment Wrangler",
			ManaCost:        opt.Val(cost.Mana{cost.O(4), cost.R}),
			Types:           []types.Card{types.Creature},
			Subtypes:        []types.Sub{types.Sub("Orc"), types.Sub("Sorcerer")},
			Colors:          []color.Color{color.Red},
			Power:           opt.Val(game.PT{Value: 4}),
			Toughness:       opt.Val(game.PT{Value: 4}),
			StaticAbilities: []game.StaticAbility{game.FlyingStaticBody},
			EntersPrepared:  true,
			OracleText:      "Flying\nThis creature enters prepared. (While it's prepared, you may cast a copy of its spell. Doing so unprepares it.)",
		},
		Layout: game.LayoutPrepare,
		Alternate: opt.Val(game.CardFace{
			Name:       "Striking Palette",
			ManaCost:   opt.Val(cost.Mana{cost.R}),
			Types:      []types.Card{types.Sorcery},
			Colors:     []color.Color{color.Red},
			OracleText: nextSpellCopyText,
			SpellAbility: opt.Val(game.Mode{
				Text:     nextSpellCopyText,
				Sequence: []game.Instruction{{Primitive: game.CreateDelayedTrigger{Trigger: nextSpellCopyDelayedTrigger()}}},
			}.Ability()),
		}),
	}
}

func newGalvanicIteration() *game.CardDef {
	const flashbackText = "Flashback {1}{U}{R} (You may cast this card from your graveyard for its flashback cost. Then exile it.)"
	return &game.CardDef{
		ColorIdentity: color.NewIdentity(color.Blue, color.Red),
		CardFace: game.CardFace{
			Name:       "Galvanic Iteration",
			ManaCost:   opt.Val(cost.Mana{cost.U, cost.R}),
			Types:      []types.Card{types.Instant},
			Colors:     []color.Color{color.Blue, color.Red},
			OracleText: nextSpellCopyText + "\n" + flashbackText,
			StaticAbilities: []game.StaticAbility{{
				Text: "Flashback {1}{U}{R}",
				KeywordAbilities: []game.KeywordAbility{game.FlashbackKeyword{
					Cost: cost.Mana{cost.O(1), cost.U, cost.R},
				}},
			}},
			SpellAbility: opt.Val(nextSpellCopyMode().Ability()),
		},
	}
}

func newTeachByExample() *game.CardDef {
	const hybridReminder = "({U/R} can be paid with either {U} or {R}.)"
	hybrid := cost.HybridMana(mana.U, mana.R)
	return &game.CardDef{
		ColorIdentity: color.NewIdentity(color.Blue, color.Red),
		CardFace: game.CardFace{
			Name:       "Teach by Example",
			ManaCost:   opt.Val(cost.Mana{hybrid, hybrid}),
			Types:      []types.Card{types.Instant},
			Colors:     []color.Color{color.Blue, color.Red},
			OracleText: hybridReminder + "\n" + nextSpellCopyText,
			SpellAbility: opt.Val(game.Mode{
				Text:     nextSpellCopyText,
				Sequence: []game.Instruction{{Primitive: game.CreateDelayedTrigger{Trigger: nextSpellCopyDelayedTrigger()}}},
			}.Ability()),
		},
	}
}

func nextSpellCopyMode() game.Mode {
	return game.Mode{
		Text:     nextSpellCopyText,
		Sequence: []game.Instruction{{Primitive: game.CreateDelayedTrigger{Trigger: nextSpellCopyDelayedTrigger()}}},
	}
}

func nextSpellCopyDelayedTrigger() game.DelayedTriggerDef {
	return game.DelayedTriggerDef{
		Text: nextSpellCopyText,
		Content: game.Mode{
			Text: nextSpellCopyText,
			Sequence: []game.Instruction{{Primitive: game.CopyStackObject{
				Object:              game.EventStackObjectReference(),
				MayChooseNewTargets: true,
				UseTriggerSpellLKI:  true,
			}}},
		}.Ability(),
		EventPattern: opt.Val(game.TriggerPattern{
			Event:      game.EventSpellCast,
			Controller: game.TriggerControllerYou,
			CardSelection: game.Selection{
				RequiredTypesAny: []types.Card{types.Instant, types.Sorcery},
			},
		}),
		OneShot: true,
		Window:  game.DelayedWindowThisTurn,
	}
}
