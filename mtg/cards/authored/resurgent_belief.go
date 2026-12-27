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

const resurgentBeliefOracleID = "0fcfef04-a954-4423-82b0-c70dc64a8fbc"

const resurgentBeliefOracleText = "Suspend 2—{1}{W} (Rather than cast this card from your hand, pay {1}{W} and exile it with two time counters on it. At the beginning of your upkeep, remove a time counter. When the last is removed, you may cast it without paying its mana cost.)\nReturn all enchantment cards from your graveyard to the battlefield. (Auras with nothing to enchant remain in your graveyard.)"

var ResurgentBelief = cardset.Entry{
	OracleID: resurgentBeliefOracleID,
	Name:     "Resurgent Belief",
	New:      newResurgentBelief,
	Verification: "mtg/rules/resurgent_belief_test.go: " +
		"TestResurgentBeliefSuspendsAndReturnsEnchantments/Resurgent_Belief",
}

func newResurgentBelief() *game.CardDef {
	return &game.CardDef{
		ColorIdentity: color.NewIdentity(color.White),
		CardFace: game.CardFace{
			Name:       "Resurgent Belief",
			Types:      []types.Card{types.Sorcery},
			Colors:     []color.Color{color.White},
			OracleText: resurgentBeliefOracleText,
			StaticAbilities: []game.StaticAbility{{
				KeywordAbilities: []game.KeywordAbility{game.SuspendKeyword{
					Cost:         cost.Mana{cost.O(1), cost.W},
					TimeCounters: 2,
				}},
			}},
			SpellAbility: opt.Val(game.Mode{
				Text: "Return all enchantment cards from your graveyard to the battlefield.",
				Sequence: []game.Instruction{{
					Primitive: game.MassReturnFromGraveyard{
						Player: game.ControllerReference(),
						Selection: game.Selection{
							RequiredTypes: []types.Card{types.Enchantment},
						},
						Destination: zone.Battlefield,
					},
				}},
			}.Ability()),
		},
	}
}
