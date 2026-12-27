package authored

import (
	"github.com/natefinch/council4/mtg/cards/cardset"
	"github.com/natefinch/council4/mtg/game"
	"github.com/natefinch/council4/mtg/game/color"
	"github.com/natefinch/council4/mtg/game/cost"
	"github.com/natefinch/council4/mtg/game/types"
	"github.com/natefinch/council4/opt"
)

const artifactEntryDefenderAttackText = "As long as an artifact entered the battlefield under your control this turn, this creature can attack as though it didn't have defender."

var MechanShieldmate = cardset.Entry{
	OracleID: "d0025d29-d652-4af8-b367-13142d5532df",
	Name:     "Mechan Shieldmate",
	New:      newMechanShieldmate,
	Verification: "mtg/rules/artifact_entry_defenders_test.go: " +
		"TestArtifactEntryDefenderAttack/Mechan_Shieldmate; " +
		"printing 745b2119-4d9f-431f-89b9-10ad48b6dc47; CR " +
		"2026-11-06, 302.6, 508.1a,c, 604.1-2, 611.3a-b, 702.3a-b",
}

func newMechanShieldmate() *game.CardDef {
	return &game.CardDef{
		ColorIdentity: color.NewIdentity(color.Blue),
		CardFace: game.CardFace{
			Name:            "Mechan Shieldmate",
			OracleText:      "Defender\n" + artifactEntryDefenderAttackText,
			ManaCost:        opt.Val(cost.Mana{cost.O(1), cost.U}),
			Types:           []types.Card{types.Artifact, types.Creature},
			Subtypes:        []types.Sub{"Robot", "Soldier"},
			Colors:          []color.Color{color.Blue},
			Power:           opt.Val(game.PT{Value: 3}),
			Toughness:       opt.Val(game.PT{Value: 2}),
			StaticAbilities: artifactEntryDefenderStaticAbilities(),
		},
	}
}

var ShipwreckSentry = cardset.Entry{
	OracleID: "f05575f8-4961-4780-83fc-3584d9146a14",
	Name:     "Shipwreck Sentry",
	New:      newShipwreckSentry,
	Verification: "mtg/rules/artifact_entry_defenders_test.go: " +
		"TestArtifactEntryDefenderAttack/Shipwreck_Sentry; " +
		"printing 814803bc-72cd-46db-b957-4322f2a7b28a; CR " +
		"2026-11-06, 302.6, 508.1a,c, 604.1-2, 611.3a-b, 702.3a-b",
}

func newShipwreckSentry() *game.CardDef {
	return &game.CardDef{
		ColorIdentity: color.NewIdentity(color.Blue),
		CardFace: game.CardFace{
			Name:            "Shipwreck Sentry",
			OracleText:      "Defender\n" + artifactEntryDefenderAttackText,
			ManaCost:        opt.Val(cost.Mana{cost.O(1), cost.U}),
			Types:           []types.Card{types.Creature},
			Subtypes:        []types.Sub{"Human", "Pirate"},
			Colors:          []color.Color{color.Blue},
			Power:           opt.Val(game.PT{Value: 3}),
			Toughness:       opt.Val(game.PT{Value: 3}),
			StaticAbilities: artifactEntryDefenderStaticAbilities(),
		},
	}
}

func artifactEntryDefenderStaticAbilities() []game.StaticAbility {
	return []game.StaticAbility{
		game.DefenderStaticBody,
		{
			Text: artifactEntryDefenderAttackText,
			Condition: opt.Val(game.Condition{
				EventHistory: opt.Val(game.EventHistoryCondition{
					Pattern: game.TriggerPattern{
						Event:            game.EventPermanentEnteredBattlefield,
						Controller:       game.TriggerControllerYou,
						SubjectSelection: game.Selection{RequiredTypes: []types.Card{types.Artifact}},
					},
					Window: game.EventHistoryCurrentTurn,
				}),
			}),
			RuleEffects: []game.RuleEffect{{
				Kind:           game.RuleEffectCanAttackAsThoughDefender,
				AffectedSource: true,
				Duration:       game.DurationPermanent,
			}},
		},
	}
}
