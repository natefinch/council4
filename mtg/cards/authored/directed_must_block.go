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
	rampantElephantOracleID   = "aaaaf370-6486-4e17-9a93-92e05ebcf29f"
	trumpetingArmodonOracleID = "7fc3c2a5-2754-4237-8a37-cb3166c20c3c"
	tangleAnglerOracleID      = "887a9f2f-17b4-4a20-a464-9665cde6f293"
	matsuTribeDecoyOracleID   = "90d8020c-a3e4-4dee-9abf-25d80406b8ab"
	burningTreeBloodscaleID   = "a9be4be0-71fe-41d9-8f30-351385753fc9"

	rampantElephantText        = "{G}: Target creature blocks this creature this turn if able."
	trumpetingArmodonText      = "{1}{G}: Target creature blocks this creature this turn if able."
	tangleAnglerText           = "Infect (This creature deals damage to creatures in the form of -1/-1 counters and to players in the form of poison counters.)\n{G}: Target creature blocks this creature this turn if able."
	matsuTribeDecoyAbilityText = "{2}{G}: Target creature blocks this creature this turn if able."
	matsuTribeDecoyTriggerText = "Whenever this creature deals combat damage to a creature, tap that creature and it doesn't untap during its controller's next untap step."
	matsuTribeDecoyText        = matsuTribeDecoyAbilityText + "\n" + matsuTribeDecoyTriggerText
	burningTreeBloodscaleText  = "Bloodthirst 1 (If an opponent was dealt damage this turn, this creature enters with a +1/+1 counter on it.)\n" +
		"{2}{R}: Target creature can't block this creature this turn.\n" +
		"{2}{G}: Target creature blocks this creature this turn if able."
)

var (
	RampantElephant = cardset.Entry{
		OracleID: rampantElephantOracleID,
		Name:     "Rampant Elephant",
		New:      newRampantElephant,
		Verification: "mtg/rules/directed_must_block_test.go: " +
			"TestRampantElephantMustBlockActivation",
	}
	TrumpetingArmodon = cardset.Entry{
		OracleID: trumpetingArmodonOracleID,
		Name:     "Trumpeting Armodon",
		New:      newTrumpetingArmodon,
		Verification: "mtg/rules/directed_must_block_test.go: " +
			"TestTrumpetingArmodonMustBlockActivation",
	}
	TangleAngler = cardset.Entry{
		OracleID: tangleAnglerOracleID,
		Name:     "Tangle Angler",
		New:      newTangleAngler,
		Verification: "mtg/rules/directed_must_block_test.go: " +
			"TestTangleAnglerMustBlockActivation",
	}
	MatsuTribeDecoy = cardset.Entry{
		OracleID: matsuTribeDecoyOracleID,
		Name:     "Matsu-Tribe Decoy",
		New:      newMatsuTribeDecoy,
		Verification: "mtg/rules/directed_must_block_test.go: " +
			"TestMatsuTribeDecoyMustBlockAndTapTrigger",
	}
	BurningTreeBloodscale = cardset.Entry{
		OracleID: burningTreeBloodscaleID,
		Name:     "Burning-Tree Bloodscale",
		New:      newBurningTreeBloodscale,
		Verification: "mtg/rules/directed_must_block_test.go: " +
			"TestBurningTreeBloodscaleBothActivations",
	}
)

func newRampantElephant() *game.CardDef {
	return &game.CardDef{
		ColorIdentity: color.NewIdentity(color.Green, color.White),
		CardFace: game.CardFace{
			Name:       "Rampant Elephant",
			ManaCost:   opt.Val(cost.Mana{cost.O(3), cost.W}),
			Types:      []types.Card{types.Creature},
			Subtypes:   []types.Sub{types.Elephant},
			Colors:     []color.Color{color.White},
			Power:      opt.Val(game.PT{Value: 2}),
			Toughness:  opt.Val(game.PT{Value: 2}),
			OracleText: rampantElephantText,
			ActivatedAbilities: []game.ActivatedAbility{
				mustBlockThisSourceAbility(rampantElephantText, cost.Mana{cost.G}),
			},
		},
	}
}

func newTrumpetingArmodon() *game.CardDef {
	return &game.CardDef{
		ColorIdentity: color.NewIdentity(color.Green),
		CardFace: game.CardFace{
			Name:       "Trumpeting Armodon",
			ManaCost:   opt.Val(cost.Mana{cost.O(3), cost.G}),
			Types:      []types.Card{types.Creature},
			Subtypes:   []types.Sub{types.Elephant},
			Colors:     []color.Color{color.Green},
			Power:      opt.Val(game.PT{Value: 3}),
			Toughness:  opt.Val(game.PT{Value: 3}),
			OracleText: trumpetingArmodonText,
			ActivatedAbilities: []game.ActivatedAbility{
				mustBlockThisSourceAbility(trumpetingArmodonText, cost.Mana{cost.O(1), cost.G}),
			},
		},
	}
}

func newTangleAngler() *game.CardDef {
	return &game.CardDef{
		ColorIdentity: color.NewIdentity(color.Green),
		CardFace: game.CardFace{
			Name:       "Tangle Angler",
			ManaCost:   opt.Val(cost.Mana{cost.O(3), cost.G}),
			Types:      []types.Card{types.Creature},
			Subtypes:   []types.Sub{types.Phyrexian, types.Horror},
			Colors:     []color.Color{color.Green},
			Power:      opt.Val(game.PT{Value: 1}),
			Toughness:  opt.Val(game.PT{Value: 5}),
			OracleText: tangleAnglerText,
			StaticAbilities: []game.StaticAbility{
				game.InfectStaticBody,
			},
			ActivatedAbilities: []game.ActivatedAbility{
				mustBlockThisSourceAbility("{G}: Target creature blocks this creature this turn if able.", cost.Mana{cost.G}),
			},
		},
	}
}

func newMatsuTribeDecoy() *game.CardDef {
	return &game.CardDef{
		ColorIdentity: color.NewIdentity(color.Green),
		CardFace: game.CardFace{
			Name:       "Matsu-Tribe Decoy",
			ManaCost:   opt.Val(cost.Mana{cost.O(2), cost.G}),
			Types:      []types.Card{types.Creature},
			Subtypes:   []types.Sub{types.Snake, types.Warrior},
			Colors:     []color.Color{color.Green},
			Power:      opt.Val(game.PT{Value: 1}),
			Toughness:  opt.Val(game.PT{Value: 3}),
			OracleText: matsuTribeDecoyText,
			ActivatedAbilities: []game.ActivatedAbility{
				mustBlockThisSourceAbility(matsuTribeDecoyAbilityText, cost.Mana{cost.O(2), cost.G}),
			},
			TriggeredAbilities: []game.TriggeredAbility{{
				Text: matsuTribeDecoyTriggerText,
				Trigger: game.TriggerCondition{
					Type: game.TriggerWhenever,
					Pattern: game.TriggerPattern{
						Event:                game.EventDamageDealt,
						Source:               game.TriggerSourceSelf,
						Subject:              game.TriggerSubjectDamageSource,
						DamageRecipient:      game.DamageRecipientPermanent,
						DamageRecipientTypes: []types.Card{types.Creature},
						RequireCombatDamage:  true,
					},
				},
				Content: game.Mode{
					Text: matsuTribeDecoyTriggerText,
					Sequence: []game.Instruction{
						{Primitive: game.Tap{Object: game.EventPermanentReference()}},
						{Primitive: game.SkipNextUntap{Object: game.EventPermanentReference()}},
					},
				}.Ability(),
			}},
		},
	}
}

func newBurningTreeBloodscale() *game.CardDef {
	return &game.CardDef{
		ColorIdentity: color.NewIdentity(color.Red, color.Green),
		CardFace: game.CardFace{
			Name:       "Burning-Tree Bloodscale",
			ManaCost:   opt.Val(cost.Mana{cost.O(2), cost.R, cost.G}),
			Types:      []types.Card{types.Creature},
			Subtypes:   []types.Sub{types.Lizard, types.Berserker},
			Colors:     []color.Color{color.Red, color.Green},
			Power:      opt.Val(game.PT{Value: 2}),
			Toughness:  opt.Val(game.PT{Value: 2}),
			OracleText: burningTreeBloodscaleText,
			ReplacementAbilities: []game.ReplacementAbility{
				game.BloodthirstReplacement("Bloodthirst 1", 1),
			},
			ActivatedAbilities: []game.ActivatedAbility{
				targetCantBlockThisSourceAbility(
					"{2}{R}: Target creature can't block this creature this turn.",
					cost.Mana{cost.O(2), cost.R},
				),
				mustBlockThisSourceAbility(
					"{2}{G}: Target creature blocks this creature this turn if able.",
					cost.Mana{cost.O(2), cost.G},
				),
			},
		},
	}
}

func mustBlockThisSourceAbility(text string, manaCost cost.Mana) game.ActivatedAbility {
	return game.ActivatedAbility{
		Text:           text,
		ManaCost:       opt.Val(manaCost),
		ZoneOfFunction: zone.Battlefield,
		Content: game.Mode{
			Targets: []game.TargetSpec{{
				MinTargets: 1,
				MaxTargets: 1,
				Constraint: "target creature",
				Allow:      game.TargetAllowPermanent,
				Selection: opt.Val(game.Selection{
					RequiredTypes: []types.Card{types.Creature},
				}),
			}},
			Sequence: []game.Instruction{{
				Primitive: game.ApplyRule{
					Object: opt.Val(game.TargetPermanentReference(0)),
					RuleEffects: []game.RuleEffect{{
						Kind:                     game.RuleEffectMustBlock,
						RequiredBlockAttackerRef: opt.Val(game.SourcePermanentReference()),
					}},
					Duration: game.DurationThisTurn,
				},
			}},
		}.Ability(),
	}
}
