package authored

import (
	"github.com/natefinch/council4/mtg/cards/cardset"
	"github.com/natefinch/council4/mtg/game"
	"github.com/natefinch/council4/mtg/game/color"
	"github.com/natefinch/council4/mtg/game/cost"
	"github.com/natefinch/council4/mtg/game/counter"
	"github.com/natefinch/council4/mtg/game/types"
	"github.com/natefinch/council4/mtg/game/zone"
	"github.com/natefinch/council4/opt"
)

const (
	bogslithersEmbraceOracleID = "21695c70-f746-4d77-b6d3-e2713a5c929e"
	bogslithersEmbraceCostText = "Blight 1"
	bogslithersEmbraceText     = "As an additional cost to cast this spell, blight 1 or pay {3}. (To blight 1, put a -1/-1 counter on a creature you control.)\nExile target creature."

	wildUnravelingOracleID = "dd1a4219-437b-494f-ae0e-1d3181ffcd63"
	wildUnravelingCostText = "Blight 2"
	wildUnravelingText     = "As an additional cost to cast this spell, blight 2 or pay {1}. (To blight 2, put two -1/-1 counters on a creature you control.)\nCounter target spell."
)

var BogslithersEmbrace = cardset.Entry{
	OracleID: bogslithersEmbraceOracleID,
	Name:     "Bogslither's Embrace",
	Verification: "mtg/rules/blight_or_mana_spells_test.go: " +
		"TestBogslithersEmbraceScenario/Bogslither's_Embrace",
	New: newBogslithersEmbrace,
}

func newBogslithersEmbrace() *game.CardDef {
	return &game.CardDef{
		ColorIdentity: color.NewIdentity(color.Black),
		CardFace: game.CardFace{
			Name:       "Bogslither's Embrace",
			OracleText: bogslithersEmbraceText,
			ManaCost:   opt.Val(cost.Mana{cost.O(1), cost.B}),
			Types:      []types.Card{types.Sorcery},
			Colors:     []color.Color{color.Black},
			AdditionalCostChoices: []cost.AdditionalChoice{{
				Options: []cost.AdditionalChoiceOption{
					{
						Label: bogslithersEmbraceCostText,
						Costs: []cost.Additional{{
							Kind:               cost.AdditionalPutCounterOnPermanent,
							Text:               bogslithersEmbraceCostText,
							Amount:             1,
							CounterKind:        counter.MinusOneMinusOne,
							MatchPermanentType: true,
							PermanentType:      types.Creature,
						}},
					},
					{Label: "Pay {3}", Mana: cost.Mana{cost.O(3)}},
				},
			}},
			SpellAbility: opt.Val(game.Mode{
				Text: "Exile target creature.",
				Targets: []game.TargetSpec{{
					MinTargets: 1,
					MaxTargets: 1,
					Allow:      game.TargetAllowPermanent,
					Selection: opt.Val(game.Selection{
						RequiredTypes: []types.Card{types.Creature},
					}),
				}},
				Sequence: []game.Instruction{{
					Primitive: game.MovePermanent{
						Object:      game.TargetPermanentReference(0),
						Destination: zone.Exile,
					},
				}},
			}.Ability()),
		},
	}
}

var WildUnraveling = cardset.Entry{
	OracleID: wildUnravelingOracleID,
	Name:     "Wild Unraveling",
	Verification: "mtg/rules/blight_or_mana_spells_test.go: " +
		"TestWildUnravelingScenario/Wild_Unraveling",
	New: newWildUnraveling,
}

func newWildUnraveling() *game.CardDef {
	return &game.CardDef{
		ColorIdentity: color.NewIdentity(color.Blue),
		CardFace: game.CardFace{
			Name:       "Wild Unraveling",
			OracleText: wildUnravelingText,
			ManaCost:   opt.Val(cost.Mana{cost.U, cost.U}),
			Types:      []types.Card{types.Instant},
			Colors:     []color.Color{color.Blue},
			AdditionalCostChoices: []cost.AdditionalChoice{{
				Options: []cost.AdditionalChoiceOption{
					{
						Label: wildUnravelingCostText,
						Costs: []cost.Additional{{
							Kind:               cost.AdditionalPutCounterOnPermanent,
							Text:               wildUnravelingCostText,
							Amount:             2,
							CounterKind:        counter.MinusOneMinusOne,
							MatchPermanentType: true,
							PermanentType:      types.Creature,
						}},
					},
					{Label: "Pay {1}", Mana: cost.Mana{cost.O(1)}},
				},
			}},
			SpellAbility: opt.Val(game.Mode{
				Text: "Counter target spell.",
				Targets: []game.TargetSpec{{
					MinTargets: 1,
					MaxTargets: 1,
					Allow:      game.TargetAllowStackObject,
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
