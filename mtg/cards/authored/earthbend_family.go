package authored

import (
	"github.com/natefinch/council4/mtg/cards/cardset"
	"github.com/natefinch/council4/mtg/game"
	"github.com/natefinch/council4/mtg/game/color"
	"github.com/natefinch/council4/mtg/game/cost"
	"github.com/natefinch/council4/mtg/game/counter"
	"github.com/natefinch/council4/mtg/game/mana"
	"github.com/natefinch/council4/mtg/game/types"
	"github.com/natefinch/council4/mtg/game/zone"
	"github.com/natefinch/council4/opt"
)

const (
	badgermoleOracleID          = "2084a7f6-226b-4fb4-a30e-703f674d33b4"
	badgermoleCubOracleID       = "2b0afb89-0944-4861-b9c3-e909e2ac215e"
	earthbendingStudentOracleID = "8f8fd2ba-df0e-49bd-a916-cc4f50b9fa24"
)

var Badgermole = cardset.Entry{
	OracleID:     badgermoleOracleID,
	Name:         "Badgermole",
	New:          newBadgermole,
	Verification: "mtg/rules/earthbend_family_test.go: TestBadgermoleEarthbendAndTrample/Badgermole",
}

var BadgermoleCub = cardset.Entry{
	OracleID:     badgermoleCubOracleID,
	Name:         "Badgermole Cub",
	New:          newBadgermoleCub,
	Verification: "mtg/rules/earthbend_family_test.go: TestBadgermoleCubEarthbendAndCreatureMana/Badgermole_Cub",
}

var EarthbendingStudent = cardset.Entry{
	OracleID:     earthbendingStudentOracleID,
	Name:         "Earthbending Student",
	New:          newEarthbendingStudent,
	Verification: "mtg/rules/earthbend_family_test.go: TestEarthbendingStudentVigilanceAndEarthbend/Earthbending_Student",
}

const (
	earthbendTwoOracleText = "When this creature enters, earthbend 2. (Target land you control becomes a 0/0 creature with haste that's still a land. Put two +1/+1 counters on it. When it dies or is exiled, return it to the battlefield tapped.)"
	earthbendOneOracleText = "When this creature enters, earthbend 1. (Target land you control becomes a 0/0 creature with haste that's still a land. Put a +1/+1 counter on it. When it dies or is exiled, return it to the battlefield tapped.)"
)

func newBadgermole() *game.CardDef {
	return greenEarthbender(
		"Badgermole",
		cost.Mana{cost.O(4), cost.G},
		4,
		4,
		earthbendTwoOracleText+"\nCreatures you control with +1/+1 counters on them have trample.",
		earthbendAbility(2, earthbendTwoOracleText),
		[]types.Sub{types.Badger, types.Mole},
		&game.StaticAbility{
			Text: "Creatures you control with +1/+1 counters on them have trample.",
			ContinuousEffects: []game.ContinuousEffect{{
				Duration: game.DurationPermanent,
				Group: game.ObjectControlledGroup(game.SourcePermanentReference(), game.Selection{
					RequiredTypes:   []types.Card{types.Creature},
					MatchCounter:    true,
					RequiredCounter: counter.PlusOnePlusOne,
				}),
				Layer:       game.LayerAbility,
				AddKeywords: []game.Keyword{game.Trample},
			}},
		},
	)
}

func newBadgermoleCub() *game.CardDef {
	return greenEarthbender(
		"Badgermole Cub",
		cost.Mana{cost.O(1), cost.G},
		2,
		2,
		earthbendOneOracleText+"\nWhenever you tap a creature for mana, add an additional {G}.",
		earthbendAbility(1, earthbendOneOracleText),
		[]types.Sub{types.Badger, types.Mole},
		&game.TriggeredAbility{
			Text: "Whenever you tap a creature for mana, add an additional {G}.",
			Trigger: game.TriggerCondition{
				Type: game.TriggerWhenever,
				Pattern: game.TriggerPattern{
					Event:                game.EventManaProduced,
					Controller:           game.TriggerControllerYou,
					SubjectSelection:     game.Selection{RequiredTypesAny: []types.Card{types.Creature}},
					RequireTappedForMana: true,
				},
			},
			Content: game.Mode{Sequence: []game.Instruction{{
				Primitive: game.AddMana{Amount: game.Fixed(1), ManaColor: mana.G},
			}}}.Ability(),
		},
	)
}

func newEarthbendingStudent() *game.CardDef {
	return greenEarthbender(
		"Earthbending Student",
		cost.Mana{cost.O(2), cost.G},
		1,
		3,
		earthbendTwoOracleText+"\nLand creatures you control have vigilance. (Attacking doesn't cause them to tap.)",
		earthbendAbility(2, earthbendTwoOracleText),
		[]types.Sub{types.Human, types.Warrior, types.Ally},
		&game.StaticAbility{
			Text: "Land creatures you control have vigilance. (Attacking doesn't cause them to tap.)",
			ContinuousEffects: []game.ContinuousEffect{{
				Duration: game.DurationPermanent,
				Group: game.ObjectControlledGroup(game.SourcePermanentReference(), game.Selection{
					RequiredTypes: []types.Card{types.Land, types.Creature},
				}),
				Layer:       game.LayerAbility,
				AddKeywords: []game.Keyword{game.Vigilance},
			}},
		},
	)
}

func greenEarthbender(
	name string,
	manaCost cost.Mana,
	power, toughness int,
	oracleText string,
	earthbend game.TriggeredAbility,
	subtypes []types.Sub,
	otherAbilities ...game.Ability,
) *game.CardDef {
	face := game.CardFace{
		Name:               name,
		ManaCost:           opt.Val(manaCost),
		Colors:             []color.Color{color.Green},
		Types:              []types.Card{types.Creature},
		Power:              opt.Val(game.PT{Value: power}),
		Toughness:          opt.Val(game.PT{Value: toughness}),
		OracleText:         oracleText,
		TriggeredAbilities: []game.TriggeredAbility{earthbend},
	}
	for _, ability := range otherAbilities {
		switch body := ability.(type) {
		case *game.StaticAbility:
			face.StaticAbilities = append(face.StaticAbilities, *body)
		case *game.TriggeredAbility:
			face.TriggeredAbilities = append(face.TriggeredAbilities, *body)
		}
	}
	face.Subtypes = append([]types.Sub(nil), subtypes...)
	return &game.CardDef{
		ColorIdentity: color.NewIdentity(color.Green),
		CardFace:      face,
	}
}

func earthbendAbility(amount int, text string) game.TriggeredAbility {
	deathReturn := game.TriggeredAbility{
		Text: "When this land creature dies, return it to the battlefield tapped under your control.",
		Trigger: game.TriggerCondition{
			Type: game.TriggerWhen,
			Pattern: game.TriggerPattern{
				Event:  game.EventPermanentDied,
				Source: game.TriggerSourceSelf,
			},
		},
		Content: battlefieldReturnFromEvent(zone.Graveyard),
	}
	exileReturn := game.TriggeredAbility{
		Text: "When this land creature is put into exile, return it to the battlefield tapped under your control.",
		Trigger: game.TriggerCondition{
			Type: game.TriggerWhen,
			Pattern: game.TriggerPattern{
				Event:         game.EventZoneChanged,
				Source:        game.TriggerSourceSelf,
				MatchFromZone: true,
				FromZone:      zone.Battlefield,
				MatchToZone:   true,
				ToZone:        zone.Exile,
			},
		},
		Content: battlefieldReturnFromEvent(zone.Exile),
	}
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
			Targets: []game.TargetSpec{{
				MinTargets: 1,
				MaxTargets: 1,
				Constraint: "target land you control",
				Allow:      game.TargetAllowPermanent,
				Selection: opt.Val(game.Selection{
					RequiredTypesAny: []types.Card{types.Land},
					Controller:       game.ControllerYou,
				}),
			}},
			Sequence: []game.Instruction{
				{Primitive: game.ApplyContinuous{
					Object:   opt.Val(game.TargetPermanentReference(0)),
					Duration: game.DurationPermanent,
					ContinuousEffects: []game.ContinuousEffect{
						{Layer: game.LayerType, AddTypes: []types.Card{types.Creature}},
						{Layer: game.LayerAbility, AddKeywords: []game.Keyword{game.Haste}},
						{
							Layer:        game.LayerPowerToughnessSet,
							SetPower:     opt.Val(game.PT{Value: 0}),
							SetToughness: opt.Val(game.PT{Value: 0}),
						},
						{
							Layer: game.LayerAbility,
							AddAbilities: []game.Ability{
								&deathReturn,
								&exileReturn,
							},
						},
					},
				}},
				{Primitive: game.AddCounter{
					Amount:      game.Fixed(amount),
					Object:      game.TargetPermanentReference(0),
					CounterKind: counter.PlusOnePlusOne,
				}},
			},
		}.Ability(),
	}
}

func battlefieldReturnFromEvent(from zone.Type) game.AbilityContent {
	return game.Mode{Sequence: []game.Instruction{{
		Primitive: game.PutOnBattlefield{
			Source:            game.CardBattlefieldSource(game.CardReference{Kind: game.CardReferenceEvent}),
			LinkedReturnZones: []zone.Type{from},
			EntryTapped:       true,
		},
	}}}.Ability()
}
