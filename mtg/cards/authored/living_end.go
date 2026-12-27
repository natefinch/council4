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
	livingEndOracleID   = "3939fbe0-3be4-41ef-828d-c93f2cb33b4f"
	livingEndOracleText = "Suspend 3—{2}{B}{B}\nEach player exiles all creature cards from their graveyard, then sacrifices all creatures they control, then puts all cards they exiled this way onto the battlefield."
	livingEndSpellText  = "Each player exiles all creature cards from their graveyard, then sacrifices all creatures they control, then puts all cards they exiled this way onto the battlefield."
)

var LivingEnd = cardset.Entry{
	OracleID: livingEndOracleID,
	Name:     "Living End",
	New:      newLivingEnd,
	Verification: "mtg/rules/living_end_test.go: " +
		"TestLivingEndSuspendsAndExchangesCreatures/Living_End",
}

func newLivingEnd() *game.CardDef {
	return &game.CardDef{
		ColorIdentity: color.NewIdentity(color.Black),
		CardFace: game.CardFace{
			Name:       "Living End",
			Types:      []types.Card{types.Sorcery},
			Colors:     []color.Color{color.Black},
			OracleText: livingEndOracleText,
			SpellAbility: opt.Val(game.Mode{
				Text: livingEndSpellText,
				Sequence: []game.Instruction{{
					Primitive: game.MassReanimationExchange{
						Selection: game.Selection{
							RequiredTypes: []types.Card{types.Creature},
						},
					},
				}},
			}.Ability()),
			StaticAbilities: []game.StaticAbility{{
				KeywordAbilities: []game.KeywordAbility{game.SuspendKeyword{
					Cost:         cost.Mana{cost.O(2), cost.B, cost.B},
					TimeCounters: 3,
				}},
			}},
		},
	}
}
