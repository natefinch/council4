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
	spellBlastOracleID = "04477339-7ed5-4770-9e5c-6e481ffcc858"
	spellBurstOracleID = "141d9b88-5326-4e3d-8f16-5293246fab88"

	spellBlastOracleText = "Counter target spell with mana value X. (For example, if that spell's mana cost is {3}{U}{U}, X is 5.)"
	spellBurstOracleText = "Buyback {3} (You may pay an additional {3} as you cast this spell. If you do, put this card into your hand as it resolves.)\n" +
		"Counter target spell with mana value X."
	spellXCounterText = "Counter target spell with mana value X."
)

var (
	SpellBlast = cardset.Entry{
		OracleID: spellBlastOracleID,
		Name:     "Spell Blast",
		New:      newSpellBlast,
		Verification: "mtg/rules/spell_x_counter_gap_test.go: " +
			"TestSpellBlastXMatchesTargetSpellManaValue",
	}
	SpellBurst = cardset.Entry{
		OracleID: spellBurstOracleID,
		Name:     "Spell Burst",
		New:      newSpellBurst,
		Verification: "mtg/rules/spell_x_counter_gap_test.go: " +
			"TestSpellBurstXMatchesTargetSpellManaValue",
	}
)

func newSpellBlast() *game.CardDef {
	return newSpellXCounter("Spell Blast", spellBlastOracleText, false)
}

func newSpellBurst() *game.CardDef {
	return newSpellXCounter("Spell Burst", spellBurstOracleText, true)
}

func newSpellXCounter(name, oracleText string, buyback bool) *game.CardDef {
	face := game.CardFace{
		Name:       name,
		OracleText: oracleText,
		ManaCost:   opt.Val(cost.Mana{cost.X, cost.U}),
		Types:      []types.Card{types.Instant},
		Colors:     []color.Color{color.Blue},
		SpellAbility: opt.Val(game.Mode{
			Text: spellXCounterText,
			Targets: []game.TargetSpec{{
				MinTargets: 1,
				MaxTargets: 1,
				Constraint: "target spell with mana value X",
				Allow:      game.TargetAllowStackObject,
				Predicate: game.TargetPredicate{
					StackObjectKinds: []game.StackObjectKind{game.StackSpell},
				},
				ManaValueEqualsX: true,
			}},
			Sequence: []game.Instruction{{
				Primitive: game.CounterObject{
					Object: game.TargetStackObjectReference(0),
				},
			}},
		}.Ability()),
	}
	if buyback {
		face.StaticAbilities = []game.StaticAbility{{
			Text:           "Buyback {3}",
			ZoneOfFunction: zone.Stack,
			KeywordAbilities: []game.KeywordAbility{
				game.BuybackKeyword{Cost: cost.Mana{cost.O(3)}},
			},
		}}
	}
	return &game.CardDef{
		ColorIdentity: color.NewIdentity(color.Blue),
		CardFace:      face,
	}
}
