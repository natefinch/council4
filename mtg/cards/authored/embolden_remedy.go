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
	emboldenOracleID = "9904873c-7669-4485-b380-f28ff529b45c"
	remedyOracleID   = "c644f190-63e5-4496-8612-bbe7be91afc9"

	emboldenOracleText = "Prevent the next 4 damage that would be dealt this turn to any number of targets, divided as you choose.\n" +
		"Flashback {1}{W} (You may cast this card from your graveyard for its flashback cost. Then exile it.)"
	remedyOracleText = "Prevent the next 5 damage that would be dealt this turn to any number of targets, divided as you choose."

	emboldenPreventionText = "Prevent the next 4 damage that would be dealt this turn to any number of targets, divided as you choose."
	remedyPreventionText   = "Prevent the next 5 damage that would be dealt this turn to any number of targets, divided as you choose."
)

var Embolden = cardset.Entry{
	OracleID: emboldenOracleID,
	Name:     "Embolden",
	New:      newEmbolden,
	Verification: "mtg/rules/announced_prevention_cards_test.go: " +
		"TestAnnouncedPreventionCards/Embolden; printing " +
		"36848fb0-4070-40cf-b24a-2e8f47c5ebc3; CR 2026-11-06 §§ 115.1a, " +
		"115.4, 601.2c-d/f-h, 608.2b, 611.2a, 514.2, 615.1-7, 702.34a",
}

var Remedy = cardset.Entry{
	OracleID: remedyOracleID,
	Name:     "Remedy",
	New:      newRemedy,
	Verification: "mtg/rules/announced_prevention_cards_test.go: " +
		"TestAnnouncedPreventionCards/Remedy; printing " +
		"9700fe0e-bf71-463b-ad7b-34831c7f9e99; CR 2026-11-06 §§ 115.1a, " +
		"115.4, 601.2c-d/f-h, 608.2b, 611.2a, 514.2, 615.1-7",
}

func newEmbolden() *game.CardDef {
	face := game.CardFace{
		Name:       "Embolden",
		OracleText: emboldenOracleText,
		ManaCost:   opt.Val(cost.Mana{cost.O(2), cost.W}),
		Types:      []types.Card{types.Instant},
		Colors:     []color.Color{color.White},
		SpellAbility: opt.Val(game.Mode{
			Text: emboldenPreventionText,
			Targets: []game.TargetSpec{{
				MinTargets:     0,
				MaxTargets:     4,
				DamageDivision: 4,
				Constraint:     "any target",
				Allow:          game.TargetAllowPermanent | game.TargetAllowPlayer,
				Selection: opt.Val(game.Selection{
					RequiredTypesAny: []types.Card{types.Creature, types.Planeswalker, types.Battle},
				}),
			}},
			Sequence: []game.Instruction{{Primitive: game.PreventDamage{
				Divided:   true,
				AnyTarget: game.AnyTargetDamageRecipient(0),
			}}},
		}.Ability()),
		StaticAbilities: []game.StaticAbility{{
			Text:             "Flashback {1}{W}",
			KeywordAbilities: []game.KeywordAbility{game.FlashbackKeyword{Cost: cost.Mana{cost.O(1), cost.W}}},
		}},
	}
	return &game.CardDef{
		ColorIdentity: color.NewIdentity(color.White),
		CardFace:      face,
	}
}

func newRemedy() *game.CardDef {
	face := game.CardFace{
		Name:       "Remedy",
		OracleText: remedyOracleText,
		ManaCost:   opt.Val(cost.Mana{cost.O(1), cost.W}),
		Types:      []types.Card{types.Instant},
		Colors:     []color.Color{color.White},
		SpellAbility: opt.Val(game.Mode{
			Text: remedyPreventionText,
			Targets: []game.TargetSpec{{
				MinTargets:     0,
				MaxTargets:     5,
				DamageDivision: 5,
				Constraint:     "any target",
				Allow:          game.TargetAllowPermanent | game.TargetAllowPlayer,
				Selection: opt.Val(game.Selection{
					RequiredTypesAny: []types.Card{types.Creature, types.Planeswalker, types.Battle},
				}),
			}},
			Sequence: []game.Instruction{{Primitive: game.PreventDamage{
				Divided:   true,
				AnyTarget: game.AnyTargetDamageRecipient(0),
			}}},
		}.Ability()),
	}
	return &game.CardDef{
		ColorIdentity: color.NewIdentity(color.White),
		CardFace:      face,
	}
}
