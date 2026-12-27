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

const massCreatureLibraryBottomText = "Put all creatures on the bottom of their owners' libraries."

var HallowedBurial = cardset.Entry{
	OracleID: "dcaaddee-00b1-495c-9161-40c91c900aac",
	Name:     "Hallowed Burial",
	New:      newHallowedBurial,
	Verification: "mtg/rules/mass_creature_library_bottom_test.go: " +
		"TestHallowedBurialLibraryBottomOwnerOrder/Hallowed_Burial",
}

func newHallowedBurial() *game.CardDef {
	return &game.CardDef{
		ColorIdentity: color.NewIdentity(color.White),
		CardFace: game.CardFace{
			Name:         "Hallowed Burial",
			OracleText:   massCreatureLibraryBottomText,
			ManaCost:     opt.Val(cost.Mana{cost.O(3), cost.W, cost.W}),
			Types:        []types.Card{types.Sorcery},
			Colors:       []color.Color{color.White},
			SpellAbility: opt.Val(massCreatureLibraryBottomMode().Ability()),
		},
	}
}

var Terminus = cardset.Entry{
	OracleID: "3dd196b6-a85a-4e3e-bb57-ec34241f8117",
	Name:     "Terminus",
	New:      newTerminus,
	Verification: "mtg/rules/mass_creature_library_bottom_test.go: " +
		"TestTerminusLibraryBottomOwnerOrder/Terminus",
}

func newTerminus() *game.CardDef {
	return &game.CardDef{
		ColorIdentity: color.NewIdentity(color.White),
		CardFace: game.CardFace{
			Name:         "Terminus",
			OracleText:   massCreatureLibraryBottomText + "\nMiracle {W} (You may cast this card for its miracle cost when you draw it if it's the first card you drew this turn.)",
			ManaCost:     opt.Val(cost.Mana{cost.O(4), cost.W, cost.W}),
			Types:        []types.Card{types.Sorcery},
			Colors:       []color.Color{color.White},
			MiracleCost:  opt.Val(cost.Mana{cost.W}),
			SpellAbility: opt.Val(massCreatureLibraryBottomMode().Ability()),
		},
	}
}

func massCreatureLibraryBottomMode() game.Mode {
	return game.Mode{
		Text: massCreatureLibraryBottomText,
		Sequence: []game.Instruction{{
			Primitive: game.MovePermanent{
				Group: game.BattlefieldGroup(game.Selection{
					RequiredTypesAny: []types.Card{types.Creature},
				}),
				Destination:   zone.Library,
				LibraryBottom: true,
			},
		}},
	}
}
