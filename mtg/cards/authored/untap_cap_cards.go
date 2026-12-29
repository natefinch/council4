package authored

import (
	"github.com/natefinch/council4/mtg/cards/cardset"
	"github.com/natefinch/council4/mtg/game"
	"github.com/natefinch/council4/mtg/game/color"
	"github.com/natefinch/council4/mtg/game/cost"
	"github.com/natefinch/council4/mtg/game/types"
	"github.com/natefinch/council4/opt"
)

const artifactUntapCapText = "Players can't untap more than one artifact during their untap steps."
const creatureUntapCapText = "Players can't untap more than one creature during their untap steps."

var ImiStatue = cardset.Entry{
	OracleID: "1201520a-d76a-4c8a-be5c-ff37ffd2c024",
	Name:     "Imi Statue",
	New:      newImiStatue,
	Verification: "mtg/rules/untap_cap_cards_test.go: " +
		"TestUntapCapCardsThroughEngine/Imi_Statue",
}

var DampingField = cardset.Entry{
	OracleID: "6b2184ce-d6b1-411e-80ac-05a6e5993a39",
	Name:     "Damping Field",
	New:      newDampingField,
	Verification: "mtg/rules/untap_cap_cards_test.go: " +
		"TestUntapCapCardsThroughEngine/Damping_Field",
}

var Smoke = cardset.Entry{
	OracleID: "8aa97d25-cd51-4ceb-b7eb-af64f0914a8c",
	Name:     "Smoke",
	New:      newSmoke,
	Verification: "mtg/rules/untap_cap_cards_test.go: " +
		"TestUntapCapCardsThroughEngine/Smoke",
}

var StoicAngel = cardset.Entry{
	OracleID: "b50c865b-705f-489e-9ffc-ba8060ba262f",
	Name:     "Stoic Angel",
	New:      newStoicAngel,
	Verification: "mtg/rules/untap_cap_cards_test.go: " +
		"TestUntapCapCardsThroughEngine/Stoic_Angel",
}

func newImiStatue() *game.CardDef {
	return &game.CardDef{CardFace: game.CardFace{
		Name:       "Imi Statue",
		ManaCost:   opt.Val(cost.Mana{cost.O(3)}),
		Types:      []types.Card{types.Artifact},
		OracleText: artifactUntapCapText,
		StaticAbilities: []game.StaticAbility{{
			Text: artifactUntapCapText,
			RuleEffects: []game.RuleEffect{{
				Kind: game.RuleEffectUntapLimit, UntapLimit: 1,
				PermanentTypes: []types.Card{types.Artifact},
			}},
		}},
	}}
}

func newDampingField() *game.CardDef {
	return &game.CardDef{
		ColorIdentity: color.NewIdentity(color.White),
		CardFace: game.CardFace{
			Name: "Damping Field", ManaCost: opt.Val(cost.Mana{cost.O(2), cost.W}),
			Types: []types.Card{types.Enchantment}, Colors: []color.Color{color.White},
			OracleText: artifactUntapCapText,
			StaticAbilities: []game.StaticAbility{{
				Text: artifactUntapCapText,
				RuleEffects: []game.RuleEffect{{
					Kind: game.RuleEffectUntapLimit, UntapLimit: 1,
					PermanentTypes: []types.Card{types.Artifact},
				}},
			}},
		},
	}
}

func newSmoke() *game.CardDef {
	return &game.CardDef{
		ColorIdentity: color.NewIdentity(color.Red),
		CardFace: game.CardFace{
			Name: "Smoke", ManaCost: opt.Val(cost.Mana{cost.R, cost.R}),
			Types: []types.Card{types.Enchantment}, Colors: []color.Color{color.Red},
			OracleText: creatureUntapCapText,
			StaticAbilities: []game.StaticAbility{{
				Text: creatureUntapCapText,
				RuleEffects: []game.RuleEffect{{
					Kind: game.RuleEffectUntapLimit, UntapLimit: 1,
					PermanentTypes: []types.Card{types.Creature},
				}},
			}},
		},
	}
}

func newStoicAngel() *game.CardDef {
	return &game.CardDef{
		ColorIdentity: color.NewIdentity(color.Green, color.White, color.Blue),
		CardFace: game.CardFace{
			Name: "Stoic Angel", ManaCost: opt.Val(cost.Mana{cost.O(1), cost.G, cost.W, cost.U}),
			Types: []types.Card{types.Creature}, Subtypes: []types.Sub{types.Angel},
			Colors: []color.Color{color.Green, color.White, color.Blue},
			Power:  opt.Val(game.PT{Value: 3}), Toughness: opt.Val(game.PT{Value: 4}),
			OracleText: "Flying, vigilance\n" + creatureUntapCapText,
			StaticAbilities: []game.StaticAbility{
				game.FlyingStaticBody,
				game.VigilanceStaticBody,
				{
					Text: creatureUntapCapText,
					RuleEffects: []game.RuleEffect{{
						Kind: game.RuleEffectUntapLimit, UntapLimit: 1,
						PermanentTypes: []types.Card{types.Creature},
					}},
				},
			},
		},
	}
}
