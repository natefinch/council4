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
	tauntingChallengeOracleID = "50c52320-9f84-4655-a91a-e09b71f9025c"
	alluringScentOracleID     = "ad218276-a44b-4a61-8e42-26a27929bbbb"
	bloodscentOracleID        = "b2aabfaf-5996-4b41-987a-6bd941f6ae88"

	forcedBlockSpellText = "All creatures able to block target creature this turn do so."
)

var (
	TauntingChallenge = cardset.Entry{
		OracleID:     tauntingChallengeOracleID,
		Name:         "Taunting Challenge",
		New:          newTauntingChallenge,
		Verification: "mtg/rules/forced_block_spells_test.go: TestTauntingChallengeForcesAllAbleBlockers",
	}
	AlluringScent = cardset.Entry{
		OracleID:     alluringScentOracleID,
		Name:         "Alluring Scent",
		New:          newAlluringScent,
		Verification: "mtg/rules/forced_block_spells_test.go: TestAlluringScentForcesAllAbleBlockers",
	}
	Bloodscent = cardset.Entry{
		OracleID:     bloodscentOracleID,
		Name:         "Bloodscent",
		New:          newBloodscent,
		Verification: "mtg/rules/forced_block_spells_test.go: TestBloodscentForcesAllAbleBlockers",
	}
)

func newTauntingChallenge() *game.CardDef {
	return forcedBlockSpell("Taunting Challenge", cost.Mana{cost.O(1), cost.G, cost.G}, types.Sorcery)
}

func newAlluringScent() *game.CardDef {
	return forcedBlockSpell("Alluring Scent", cost.Mana{cost.O(1), cost.G, cost.G}, types.Sorcery)
}

func newBloodscent() *game.CardDef {
	return forcedBlockSpell("Bloodscent", cost.Mana{cost.O(3), cost.G}, types.Instant)
}

func forcedBlockSpell(name string, manaCost cost.Mana, spellType types.Card) *game.CardDef {
	return &game.CardDef{
		ColorIdentity: color.NewIdentity(color.Green),
		CardFace: game.CardFace{
			Name:       name,
			ManaCost:   opt.Val(manaCost),
			Types:      []types.Card{spellType},
			Colors:     []color.Color{color.Green},
			OracleText: forcedBlockSpellText,
			SpellAbility: opt.Val(game.Mode{
				Text: forcedBlockSpellText,
				Targets: []game.TargetSpec{{
					MinTargets: 1,
					MaxTargets: 1,
					Constraint: "target creature",
					Allow:      game.TargetAllowPermanent,
					Selection:  opt.Val(game.Selection{RequiredTypes: []types.Card{types.Creature}}),
				}},
				Sequence: []game.Instruction{{
					Primitive: game.ApplyRule{
						Object: opt.Val(game.TargetPermanentReference(0)),
						RuleEffects: []game.RuleEffect{{
							Kind: game.RuleEffectMustBeBlockedByAllAble,
						}},
						Duration: game.DurationUntilEndOfTurn,
					},
				}},
			}.Ability()),
		},
	}
}
