package authored

import (
	"github.com/natefinch/council4/mtg/cards/cardset"
	"github.com/natefinch/council4/mtg/game"
	"github.com/natefinch/council4/mtg/game/color"
	"github.com/natefinch/council4/mtg/game/cost"
	"github.com/natefinch/council4/mtg/game/counter"
	"github.com/natefinch/council4/mtg/game/types"
	"github.com/natefinch/council4/opt"
)

const (
	leonardoCuttingEdgeOracleID = "933fe6e5-8d00-4411-aa54-7780382c1ea6"
	leonardoCuttingEdgeSneak    = "Sneak {W} (You may cast this spell for {W} if you also return an unblocked attacker you control to hand during the declare blockers step. He enters tapped and attacking.)"
	leonardoCuttingEdgeLifelink = "Lifelink"
	leonardoCuttingEdgeTrigger  = "Whenever you gain life, put a +1/+1 counter on Leonardo."
	leonardoCuttingEdgeText     = leonardoCuttingEdgeSneak + "\n" +
		leonardoCuttingEdgeLifelink + "\n" + leonardoCuttingEdgeTrigger
)

var LeonardoCuttingEdge = cardset.Entry{
	OracleID: leonardoCuttingEdgeOracleID,
	Name:     "Leonardo, Cutting Edge",
	Verification: "mtg/rules/leonardo_cutting_edge_test.go: " +
		"TestLeonardoCuttingEdgeScenario/Leonardo,_Cutting_Edge; " +
		"printing 74c11ee3-19d1-4ad5-a727-1d74c565d6a5; " +
		"Scryfall rulings retrieved 2026-12-26 (8 WotC); " +
		"CR 2026-11-06 117.1a, 118.9a,c, 509.1h-509.2, 603.2-603.3, " +
		"702.15a-b, 702.190a-b",
	New: newLeonardoCuttingEdge,
}

func newLeonardoCuttingEdge() *game.CardDef {
	return &game.CardDef{
		ColorIdentity: color.NewIdentity(color.White),
		CardFace: game.CardFace{
			Name:       "Leonardo, Cutting Edge",
			ManaCost:   opt.Val(cost.Mana{cost.O(1), cost.W}),
			Supertypes: []types.Super{types.Legendary},
			Types:      []types.Card{types.Creature},
			Subtypes:   []types.Sub{types.Mutant, types.Ninja, types.Turtle},
			Colors:     []color.Color{color.White},
			Power:      opt.Val(game.PT{Value: 1}),
			Toughness:  opt.Val(game.PT{Value: 1}),
			OracleText: leonardoCuttingEdgeText,
			AlternativeCosts: []cost.Alternative{
				cost.SneakAlternative(cost.Mana{cost.W}),
			},
			StaticAbilities: []game.StaticAbility{
				game.LifelinkStaticBody,
			},
			TriggeredAbilities: []game.TriggeredAbility{{
				Text: leonardoCuttingEdgeTrigger,
				Trigger: game.TriggerCondition{
					Type: game.TriggerWhenever,
					Pattern: game.TriggerPattern{
						Event:  game.EventLifeGained,
						Player: game.TriggerPlayerYou,
					},
				},
				Content: game.Mode{
					Text: leonardoCuttingEdgeTrigger,
					Sequence: []game.Instruction{{
						Primitive: game.AddCounter{
							Object:      game.SourcePermanentReference(),
							Amount:      game.Fixed(1),
							CounterKind: counter.PlusOnePlusOne,
						},
					}},
				}.Ability(),
			}},
		},
	}
}
