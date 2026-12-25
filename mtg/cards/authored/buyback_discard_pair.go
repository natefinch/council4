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

const (
	demonicCollusionOracleID = "53cbc12d-e182-4cde-8967-9b2664daa817"
	forbidOracleID           = "6e26a525-2584-490d-b106-621c1a30e1fd"

	buybackDiscardOracleText   = "Buyback—Discard two cards. (You may discard two cards in addition to any other costs as you cast this spell. If you do, put this card into your hand as it resolves.)"
	demonicCollusionSearchText = "Search your library for a card, put that card into your hand, then shuffle."
	forbidCounterText          = "Counter target spell."
)

var (
	DemonicCollusion = cardset.Entry{
		OracleID: demonicCollusionOracleID,
		Name:     "Demonic Collusion",
		New:      newDemonicCollusion,
		Verification: "mtg/rules/buyback_discard_pair_test.go: " +
			"TestBuybackDiscardPairScenarios/Demonic_Collusion",
	}
	Forbid = cardset.Entry{
		OracleID: forbidOracleID,
		Name:     "Forbid",
		New:      newForbid,
		Verification: "mtg/rules/buyback_discard_pair_test.go: " +
			"TestBuybackDiscardPairScenarios/Forbid",
	}
)

func buybackDiscardStatic() game.StaticAbility {
	return game.StaticAbility{
		Text:           "Buyback—Discard two cards.",
		ZoneOfFunction: zone.Stack,
		KeywordAbilities: []game.KeywordAbility{
			game.BuybackKeyword{
				AdditionalCosts: []cost.Additional{{
					Kind:   cost.AdditionalDiscard,
					Amount: 2,
					Source: zone.Hand,
				}},
			},
		},
	}
}

func newDemonicCollusion() *game.CardDef {
	return &game.CardDef{
		ColorIdentity: color.NewIdentity(color.Black),
		CardFace: game.CardFace{
			Name:            "Demonic Collusion",
			OracleText:      buybackDiscardOracleText + "\n" + demonicCollusionSearchText,
			ManaCost:        opt.Val(cost.Mana{cost.O(3), cost.B, cost.B}),
			Types:           []types.Card{types.Sorcery},
			Colors:          []color.Color{color.Black},
			StaticAbilities: []game.StaticAbility{buybackDiscardStatic()},
			SpellAbility: opt.Val(game.Mode{
				Text: demonicCollusionSearchText,
				Sequence: []game.Instruction{{
					Primitive: game.Search{
						Player: game.ControllerReference(),
						Amount: game.Fixed(1),
						Spec: game.SearchSpec{
							SourceZone:       zone.Library,
							Destination:      zone.Hand,
							FailToFindPolicy: game.SearchMustFindIfAvailable,
						},
					},
				}},
			}.Ability()),
		},
	}
}

func newForbid() *game.CardDef {
	return &game.CardDef{
		ColorIdentity: color.NewIdentity(color.Blue),
		CardFace: game.CardFace{
			Name:            "Forbid",
			OracleText:      buybackDiscardOracleText + "\n" + forbidCounterText,
			ManaCost:        opt.Val(cost.Mana{cost.O(1), cost.U, cost.U}),
			Types:           []types.Card{types.Instant},
			Colors:          []color.Color{color.Blue},
			StaticAbilities: []game.StaticAbility{buybackDiscardStatic()},
			SpellAbility: opt.Val(game.Mode{
				Text: forbidCounterText,
				Targets: []game.TargetSpec{{
					MinTargets: 1,
					MaxTargets: 1,
					Allow:      game.TargetAllowStackObject,
					Constraint: "target spell",
					Predicate: game.TargetPredicate{
						StackObjectKinds: []game.StackObjectKind{game.StackSpell},
					},
				}},
				Sequence: []game.Instruction{{
					Primitive: game.CounterObject{
						Object: game.TargetStackObjectReference(0),
					},
				}},
			}.Ability()),
		},
	}
}
