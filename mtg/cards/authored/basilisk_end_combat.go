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
	rockBasiliskOracleID    = "6e7bb687-8243-4377-80b5-67ce6b65f9b7"
	cockatriceOracleID      = "af354337-424c-4c7e-8ca5-6149261368d2"
	thicketBasiliskOracleID = "c4822813-cd81-465d-9fe8-3a4c2dcd31ef"

	basiliskEndOfCombatText = "Whenever this creature blocks or becomes blocked by a non-Wall creature, destroy that creature at end of combat."
)

var RockBasilisk = cardset.Entry{
	OracleID:     rockBasiliskOracleID,
	Name:         "Rock Basilisk",
	New:          newRockBasilisk,
	Verification: "mtg/rules/basilisk_end_combat_test.go: TestBasiliskEndOfCombatBatch/Rock_Basilisk",
}

var Cockatrice = cardset.Entry{
	OracleID:     cockatriceOracleID,
	Name:         "Cockatrice",
	New:          newCockatrice,
	Verification: "mtg/rules/basilisk_end_combat_test.go: TestBasiliskEndOfCombatBatch/Cockatrice",
}

var ThicketBasilisk = cardset.Entry{
	OracleID:     thicketBasiliskOracleID,
	Name:         "Thicket Basilisk",
	New:          newThicketBasilisk,
	Verification: "mtg/rules/basilisk_end_combat_test.go: TestBasiliskEndOfCombatBatch/Thicket_Basilisk",
}

func newRockBasilisk() *game.CardDef {
	return basiliskCreature(
		"Rock Basilisk", cost.Mana{cost.O(4), cost.R, cost.G},
		[]color.Color{color.Red, color.Green}, color.NewIdentity(color.Red, color.Green),
		types.Basilisk, 4, 5, false,
	)
}

func newCockatrice() *game.CardDef {
	return basiliskCreature(
		"Cockatrice", cost.Mana{cost.O(3), cost.G, cost.G},
		[]color.Color{color.Green}, color.NewIdentity(color.Green),
		types.Cockatrice, 2, 4, true,
	)
}

func newThicketBasilisk() *game.CardDef {
	return basiliskCreature(
		"Thicket Basilisk", cost.Mana{cost.O(3), cost.G, cost.G},
		[]color.Color{color.Green}, color.NewIdentity(color.Green),
		types.Basilisk, 2, 4, false,
	)
}

func basiliskCreature(name string, manaCost cost.Mana, colors []color.Color, identity color.Identity, subtype types.Sub, power, toughness int, flying bool) *game.CardDef {
	oracleText := basiliskEndOfCombatText
	staticAbilities := []game.StaticAbility(nil)
	if flying {
		oracleText = "Flying\n" + oracleText
		staticAbilities = append(staticAbilities, game.FlyingStaticBody)
	}

	return &game.CardDef{
		ColorIdentity: identity,
		CardFace: game.CardFace{
			Name:            name,
			ManaCost:        opt.Val(manaCost),
			Colors:          colors,
			Types:           []types.Card{types.Creature},
			Subtypes:        []types.Sub{subtype},
			Power:           opt.Val(game.PT{Value: power}),
			Toughness:       opt.Val(game.PT{Value: toughness}),
			OracleText:      oracleText,
			StaticAbilities: staticAbilities,
			TriggeredAbilities: []game.TriggeredAbility{
				basiliskEndOfCombatAbility(),
			},
		},
	}
}

func basiliskEndOfCombatAbility() game.TriggeredAbility {
	nonWallCreature := game.Selection{
		RequiredTypes:   []types.Card{types.Creature},
		ExcludedSubtype: types.Wall,
	}

	return game.TriggeredAbility{
		Text: basiliskEndOfCombatText,
		Trigger: game.TriggerCondition{
			Type: game.TriggerWhenever,
			Pattern: game.TriggerPattern{
				Event:                   game.EventBlockerDeclared,
				UnionEvent:              game.EventAttackerBecameBlocked,
				Source:                  game.TriggerSourceSelf,
				BlockerScope:            game.BlockerTriggerEachBlockedCreature,
				BlockedScope:            game.BlockedTriggerEachBlocker,
				RelatedSubjectSelection: nonWallCreature,
			},
		},
		Content: game.Mode{Sequence: []game.Instruction{{
			Primitive: game.CreateDelayedTrigger{Trigger: game.DelayedTriggerDef{
				Timing:         game.DelayedAtEndOfCombat,
				CapturedObject: opt.Val(game.EventRelatedPermanentReference()),
				Content: game.Mode{Sequence: []game.Instruction{{
					Primitive: game.Destroy{Object: game.CapturedObjectReference()},
				}}}.Ability(),
			}},
		}}}.Ability(),
	}
}
