package authored

import (
	"github.com/natefinch/council4/mtg/cardprogram"
	"github.com/natefinch/council4/mtg/cards/cardset"
	"github.com/natefinch/council4/mtg/game"
	"github.com/natefinch/council4/mtg/game/color"
	"github.com/natefinch/council4/mtg/game/cost"
	"github.com/natefinch/council4/mtg/game/mana"
	"github.com/natefinch/council4/mtg/game/types"
	"github.com/natefinch/council4/opt"
)

const (
	donatellosTechniqueOracleID = "194284f7-cf92-4d9f-a8ce-e4dc3505ab7a"
	footNinjasOracleID          = "306652a8-9a9c-4b33-96d7-b59234d148e9"
	splintersTechniqueOracleID  = "532ee9c3-391c-44db-8ed5-a1d28fd7f876"
	raphaelNightwatcherOracleID = "8c1e5b25-ee5a-4ea9-a715-08dd1a4f51c4"
)

var (
	donatellosTechniqueText = "Sneak {U} (You may cast this spell for {U} if you also return an unblocked attacker you control to hand during the declare blockers step.)\nDraw two cards."
	footNinjasText          = "Sneak {3}{W/B} (You may cast this spell for {3}{W/B} if you also return an unblocked attacker you control to hand during the declare blockers step. It enters tapped and attacking.)\nWhen this creature enters, you gain 3 life."
	splintersTechniqueText  = "Sneak {1}{B} (You may cast this spell for {1}{B} if you also return an unblocked attacker you control to hand during the declare blockers step.)\nSearch your library for a card, put that card into your hand, then shuffle."
	raphaelNightwatcherText = "Sneak {1}{R}{R} (You may cast this spell for {1}{R}{R} if you also return an unblocked attacker you control to hand during the declare blockers step. He enters tapped and attacking.)\nAttacking creatures you control have double strike."

	splintersTechniqueProgram = game.ProgramReference{
		ID:      splintersTechniqueOracleID + "/spell/0",
		Version: "1",
	}
)

var DonatellosTechnique = cardset.Entry{
	OracleID: donatellosTechniqueOracleID,
	Name:     "Donatello's Technique",
	New:      newDonatellosTechnique,
	Verification: "mtg/rules/turtle_sneak_batch_test.go: TestDonatellosTechniqueSneakDrawsTwoCards; " +
		"printing e570082f-8129-44d2-b471-ec7f46a98dbd; Scryfall rulings retrieved 2026-12-25 (3 WotC); " +
		"CR 2026-11-06 117.1a, 118.9a,c, 601.2b,f-h, 509.1h-509.2, 702.190a, 121.2",
}

var FootNinjas = cardset.Entry{
	OracleID: footNinjasOracleID,
	Name:     "Foot Ninjas",
	New:      newFootNinjas,
	Verification: "mtg/rules/turtle_sneak_batch_test.go: TestFootNinjasSneakAndEntryTrigger; " +
		"printing abb1ab9c-b067-4b75-8e5b-a893b7948df1; Scryfall rulings retrieved 2026-12-25 (3 WotC); " +
		"CR 2026-11-06 117.1a, 118.9a,c, 601.2b,f-h, 509.1h-509.2, 702.190a-b, 506.3d, 508.4/4d, 603.6a",
}

var SplintersTechnique = cardset.Entry{
	OracleID: splintersTechniqueOracleID,
	Name:     "Splinter's Technique",
	New:      newSplintersTechnique,
	Programs: []cardprogram.Program{{
		Reference: splintersTechniqueProgram,
		Resolve:   resolvePrivateHandTutor,
	}},
	Verification: "mtg/rules/turtle_sneak_batch_test.go: TestSplintersTechniqueSneakFindsAndShuffles; " +
		"printing fd3a5465-074a-4688-b79b-68e232076581; Scryfall rulings retrieved 2026-12-25 (3 WotC); " +
		"CR 2026-11-06 117.1a, 118.9a,c, 601.2b,f-h, 509.1h-509.2, 702.190a, 701.23a,d,e, 701.24a",
}

var RaphaelTheNightwatcher = cardset.Entry{
	OracleID: raphaelNightwatcherOracleID,
	Name:     "Raphael, the Nightwatcher",
	New:      newRaphaelTheNightwatcher,
	Verification: "mtg/rules/turtle_sneak_batch_test.go: TestRaphaelTheNightwatcherSneakGrantsDoubleStrike; " +
		"printing 6af50b50-3776-4383-b493-7c5dd732c965; Scryfall rulings retrieved 2026-12-25 (3 WotC); " +
		"CR 2026-11-06 117.1a, 118.9a,c, 601.2b,f-h, 509.1h-509.2, 702.190a-b, 604.1-.2, 611.3a-b, 702.4a-b",
}

func newDonatellosTechnique() *game.CardDef {
	const effectText = "Draw two cards."
	return &game.CardDef{
		ColorIdentity: color.NewIdentity(color.Blue),
		CardFace: game.CardFace{
			Name:       "Donatello's Technique",
			ManaCost:   opt.Val(cost.Mana{cost.O(2), cost.U}),
			Types:      []types.Card{types.Sorcery},
			Colors:     []color.Color{color.Blue},
			OracleText: donatellosTechniqueText,
			AlternativeCosts: []cost.Alternative{
				cost.SneakAlternative(cost.Mana{cost.U}),
			},
			SpellAbility: opt.Val(game.Mode{
				Text: effectText,
				Sequence: []game.Instruction{{
					Primitive: game.Draw{Amount: game.Fixed(2), Player: game.ControllerReference()},
				}},
			}.Ability()),
		},
	}
}

func newFootNinjas() *game.CardDef {
	hybridWhiteBlack := cost.HybridMana(mana.W, mana.B)
	const triggerText = "When this creature enters, you gain 3 life."
	return &game.CardDef{
		ColorIdentity: color.NewIdentity(color.White, color.Black),
		CardFace: game.CardFace{
			Name:       "Foot Ninjas",
			ManaCost:   opt.Val(cost.Mana{cost.O(4), hybridWhiteBlack, hybridWhiteBlack}),
			Types:      []types.Card{types.Creature},
			Subtypes:   []types.Sub{types.Human, types.Ninja},
			Colors:     []color.Color{color.White, color.Black},
			Power:      opt.Val(game.PT{Value: 5}),
			Toughness:  opt.Val(game.PT{Value: 5}),
			OracleText: footNinjasText,
			AlternativeCosts: []cost.Alternative{
				cost.SneakAlternative(cost.Mana{cost.O(3), hybridWhiteBlack}),
			},
			TriggeredAbilities: []game.TriggeredAbility{{
				Text: triggerText,
				Trigger: game.TriggerCondition{
					Type: game.TriggerWhen,
					Pattern: game.TriggerPattern{
						Event:  game.EventPermanentEnteredBattlefield,
						Source: game.TriggerSourceSelf,
					},
				},
				Content: game.Mode{
					Text: triggerText,
					Sequence: []game.Instruction{{
						Primitive: game.GainLife{
							Amount: game.Fixed(3), Player: game.ControllerReference(),
						},
					}},
				}.Ability(),
			},
			}},
	}
}

func newSplintersTechnique() *game.CardDef {
	return &game.CardDef{
		ColorIdentity: color.NewIdentity(color.Black),
		CardFace: game.CardFace{
			Name:       "Splinter's Technique",
			ManaCost:   opt.Val(cost.Mana{cost.O(3), cost.B}),
			Types:      []types.Card{types.Sorcery},
			Colors:     []color.Color{color.Black},
			OracleText: splintersTechniqueText,
			AlternativeCosts: []cost.Alternative{
				cost.SneakAlternative(cost.Mana{cost.O(1), cost.B}),
			},
			SpellAbility: opt.Val(game.Mode{
				Text:    "Search your library for a card, put that card into your hand, then shuffle.",
				Program: splintersTechniqueProgram,
			}.Ability()),
		},
	}
}

func newRaphaelTheNightwatcher() *game.CardDef {
	return &game.CardDef{
		ColorIdentity: color.NewIdentity(color.Red),
		CardFace: game.CardFace{
			Name:       "Raphael, the Nightwatcher",
			ManaCost:   opt.Val(cost.Mana{cost.O(2), cost.R, cost.R}),
			Supertypes: []types.Super{types.Legendary},
			Types:      []types.Card{types.Creature},
			Subtypes:   []types.Sub{types.Mutant, types.Ninja, types.Turtle},
			Colors:     []color.Color{color.Red},
			Power:      opt.Val(game.PT{Value: 2}),
			Toughness:  opt.Val(game.PT{Value: 3}),
			OracleText: raphaelNightwatcherText,
			AlternativeCosts: []cost.Alternative{
				cost.SneakAlternative(cost.Mana{cost.O(1), cost.R, cost.R}),
			},
			StaticAbilities: []game.StaticAbility{{
				Text: "Attacking creatures you control have double strike.",
				ContinuousEffects: []game.ContinuousEffect{{
					Layer: game.LayerAbility,
					Group: game.ObjectControlledGroup(game.SourcePermanentReference(), game.Selection{
						RequiredTypes: []types.Card{types.Creature},
						CombatState:   game.CombatStateAttacking,
					}),
					AddKeywords: []game.Keyword{game.DoubleStrike},
				}},
			}},
		},
	}
}
