package authored

import (
	"github.com/natefinch/council4/mtg/cards/cardset"
	"github.com/natefinch/council4/mtg/game"
	"github.com/natefinch/council4/mtg/game/color"
	"github.com/natefinch/council4/mtg/game/cost"
	"github.com/natefinch/council4/mtg/game/counter"
	"github.com/natefinch/council4/mtg/game/types"
	"github.com/natefinch/council4/mtg/game/zone"
	"github.com/natefinch/council4/opt"
)

const (
	echoMageLevelUpText   = "Level up {1}{U} ({1}{U}: Put a level counter on this. Level up only as a sorcery.)"
	echoMageLevelTwoText  = "LEVEL 2-3\n2/4"
	echoMageLevelFourText = "LEVEL 4+\n2/5"
	echoMageCopyOnceText  = "{U}{U}, {T}: Copy target instant or sorcery spell. You may choose new targets for the copy."
	echoMageCopyTwiceText = "{U}{U}, {T}: Copy target instant or sorcery spell twice. You may choose new targets for the copies."
)

// EchoMage uses the Commander 2013 printing revision
// 8b76ba96-9630-44fb-849e-3c3848c03876.
var EchoMage = cardset.Entry{
	OracleID: "fb98f6b7-5986-4c5d-98fc-e5c4106f48bf",
	Name:     "Echo Mage",
	New:      newEchoMage,
	Verification: "mtg/rules/echo_mage_test.go: " +
		"TestEchoMageLevelsAndCopiesSpells/Echo_Mage",
}

func newEchoMage() *game.CardDef {
	return &game.CardDef{
		ColorIdentity: color.NewIdentity(color.Blue),
		CardFace: game.CardFace{
			Name:      "Echo Mage",
			ManaCost:  opt.Val(cost.Mana{cost.O(1), cost.U, cost.U}),
			Colors:    []color.Color{color.Blue},
			Types:     []types.Card{types.Creature},
			Subtypes:  []types.Sub{types.Human, types.Wizard},
			Power:     opt.Val(game.PT{Value: 2}),
			Toughness: opt.Val(game.PT{Value: 3}),
			OracleText: `Level up {1}{U} ({1}{U}: Put a level counter on this. Level up only as a sorcery.)
LEVEL 2-3
2/4
{U}{U}, {T}: Copy target instant or sorcery spell. You may choose new targets for the copy.
LEVEL 4+
2/5
{U}{U}, {T}: Copy target instant or sorcery spell twice. You may choose new targets for the copies.`,
			StaticAbilities: []game.StaticAbility{
				{
					Text: echoMageLevelTwoText,
					Condition: opt.Val(game.Condition{
						SourceLevelCountersAtLeast:  2,
						SourceLevelCountersLessThan: 4,
					}),
					ContinuousEffects: []game.ContinuousEffect{{
						Duration:       game.DurationPermanent,
						AffectedSource: true,
						Layer:          game.LayerPowerToughnessSet,
						SetPower:       opt.Val(game.PT{Value: 2}),
						SetToughness:   opt.Val(game.PT{Value: 4}),
					}},
				},
				{
					Text: echoMageLevelFourText,
					Condition: opt.Val(game.Condition{
						SourceLevelCountersAtLeast: 4,
					}),
					ContinuousEffects: []game.ContinuousEffect{{
						Duration:       game.DurationPermanent,
						AffectedSource: true,
						Layer:          game.LayerPowerToughnessSet,
						SetPower:       opt.Val(game.PT{Value: 2}),
						SetToughness:   opt.Val(game.PT{Value: 5}),
					}},
				},
			},
			ActivatedAbilities: []game.ActivatedAbility{
				{
					Text:     echoMageLevelUpText,
					ManaCost: opt.Val(cost.Mana{cost.O(1), cost.U}),
					Timing:   game.SorceryOnly,
					Content: game.Mode{Sequence: []game.Instruction{{
						Primitive: game.AddCounter{
							Amount:      game.Fixed(1),
							Object:      game.SourcePermanentReference(),
							CounterKind: counter.Level,
						},
					}}}.Ability(),
				},
				{
					Text:            echoMageCopyOnceText,
					ManaCost:        opt.Val(cost.Mana{cost.U, cost.U}),
					AdditionalCosts: cost.Tap,
					ZoneOfFunction:  zone.Battlefield,
					ActivationCondition: opt.Val(game.Condition{
						SourceLevelCountersAtLeast:  2,
						SourceLevelCountersLessThan: 4,
					}),
					Content: game.Mode{
						Targets: []game.TargetSpec{echoMageInstantSorceryTarget()},
						Sequence: []game.Instruction{{
							Primitive: game.CopyStackObject{
								Object:              game.TargetStackObjectReference(0),
								Count:               1,
								MayChooseNewTargets: true,
							},
						}},
					}.Ability(),
				},
				{
					Text:            echoMageCopyTwiceText,
					ManaCost:        opt.Val(cost.Mana{cost.U, cost.U}),
					AdditionalCosts: cost.Tap,
					ZoneOfFunction:  zone.Battlefield,
					ActivationCondition: opt.Val(game.Condition{
						SourceLevelCountersAtLeast: 4,
					}),
					Content: game.Mode{
						Targets: []game.TargetSpec{echoMageInstantSorceryTarget()},
						Sequence: []game.Instruction{{
							Primitive: game.CopyStackObject{
								Object:              game.TargetStackObjectReference(0),
								Count:               2,
								MayChooseNewTargets: true,
							},
						}},
					}.Ability(),
				},
			},
		},
	}
}

func echoMageInstantSorceryTarget() game.TargetSpec {
	return game.TargetSpec{
		MinTargets: 1,
		MaxTargets: 1,
		Constraint: "target instant or sorcery spell",
		Allow:      game.TargetAllowStackObject,
		Predicate: game.TargetPredicate{
			StackObjectKinds:  []game.StackObjectKind{game.StackSpell},
			SpellCardTypesAny: []types.Card{types.Instant, types.Sorcery},
		},
	}
}
