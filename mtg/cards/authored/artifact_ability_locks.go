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

const artifactAbilityLockText = "Activated abilities of artifacts can't be activated."

var CollectorOuphe = cardset.Entry{
	OracleID: "0c4bc9ea-a5fd-4f44-96a1-5448eee228c4",
	Name:     "Collector Ouphe",
	New:      newCollectorOuphe,
	Verification: "mtg/rules/artifact_ability_locks_test.go: " +
		"TestCollectorOupheBlocksArtifactManaAbility; printing 085107a2-c1ec-473c-81d8-23e5a7197776; " +
		"CR 2026-09-25 §§ 604.1-2, 605.1a, 611.3a-b",
}

var StonySilence = cardset.Entry{
	OracleID: "12c63a45-7eb2-4262-b571-3358182f5610",
	Name:     "Stony Silence",
	New:      newStonySilence,
	Verification: "mtg/rules/artifact_ability_locks_test.go: " +
		"TestStonySilenceBlocksArtifactActivatedAbility; printing 8e7faede-f794-4bda-9d64-21390ba19266; " +
		"CR 2026-09-25 §§ 604.1-2, 602.2a-b, 611.3a-b",
}

var NullRod = cardset.Entry{
	OracleID: "2f83ca86-e23d-40f7-8085-6928d8cfef9b",
	Name:     "Null Rod",
	New:      newNullRod,
	Verification: "mtg/rules/artifact_ability_locks_test.go: " +
		"TestNullRodBlocksOpponentArtifactActivatedAbility; printing 73ac9f52-e6ff-4e6f-9733-fe24a5fb4b4e; " +
		"CR 2026-09-25 §§ 604.1-2, 602.2a-b, 611.3a-b",
}

func newCollectorOuphe() *game.CardDef {
	return &game.CardDef{
		ColorIdentity: color.NewIdentity(color.Green),
		CardFace: game.CardFace{
			Name:       "Collector Ouphe",
			ManaCost:   opt.Val(cost.Mana{cost.O(1), cost.G}),
			Types:      []types.Card{types.Creature},
			Subtypes:   []types.Sub{types.Ouphe},
			Colors:     []color.Color{color.Green},
			Power:      opt.Val(game.PT{Value: 2}),
			Toughness:  opt.Val(game.PT{Value: 2}),
			OracleText: artifactAbilityLockText,
			StaticAbilities: []game.StaticAbility{
				artifactAbilityLockStaticAbility(),
			},
		},
	}
}

func newStonySilence() *game.CardDef {
	return &game.CardDef{
		ColorIdentity: color.NewIdentity(color.White),
		CardFace: game.CardFace{
			Name:       "Stony Silence",
			ManaCost:   opt.Val(cost.Mana{cost.O(1), cost.W}),
			Types:      []types.Card{types.Enchantment},
			Colors:     []color.Color{color.White},
			OracleText: artifactAbilityLockText,
			StaticAbilities: []game.StaticAbility{
				artifactAbilityLockStaticAbility(),
			},
		},
	}
}

func newNullRod() *game.CardDef {
	return &game.CardDef{
		CardFace: game.CardFace{
			Name:       "Null Rod",
			ManaCost:   opt.Val(cost.Mana{cost.O(2)}),
			Types:      []types.Card{types.Artifact},
			OracleText: artifactAbilityLockText,
			StaticAbilities: []game.StaticAbility{
				artifactAbilityLockStaticAbility(),
			},
		},
	}
}

func artifactAbilityLockStaticAbility() game.StaticAbility {
	return game.StaticAbility{
		Text:           artifactAbilityLockText,
		ZoneOfFunction: zone.Battlefield,
		RuleEffects: []game.RuleEffect{{
			Kind:           game.RuleEffectCantActivateAbilities,
			AffectedPlayer: game.PlayerAny,
			PermanentTypes: []types.Card{types.Artifact},
		}},
	}
}
