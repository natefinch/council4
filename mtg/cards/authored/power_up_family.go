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
	serpentSpecialistOracleID = "556f127f-6131-4171-b1ed-11420c21d345"
	braveBrawlerOracleID      = "a1a791be-71e6-4c1f-8717-08ca62d40de2"
	volcanicVillainOracleID   = "a257426d-70c9-4d58-bd8b-97ec38f6e133"
	aerialDoombotOracleID     = "f24efc60-fdac-4a5d-bcbc-784ec5ae6d96"
)

const (
	serpentSpecialistPowerUp = "Power-up — {3}{G}: Put two +1/+1 counters on this creature. (Activate each power-up ability only once. Reduce the cost by its mana cost if it entered this turn.)"
	braveBrawlerPowerUp      = "Power-up — {4}{W}: Put two +1/+1 counters on this creature. (Activate each power-up ability only once. Reduce the cost by its mana cost if it entered this turn.)"
	volcanicVillainPowerUp   = "Power-up — {5}{R}: Put two +1/+1 counters on this creature. (Activate each power-up ability only once. Reduce the cost by its mana cost if it entered this turn.)"
	aerialDoombotPowerUp     = "Power-up — {5}{U}: Put three +1/+1 counters on this creature. (Activate each power-up ability only once. Reduce the cost by its mana cost if it entered this turn.)"
)

var (
	SerpentSpecialist = cardset.Entry{
		OracleID: serpentSpecialistOracleID,
		Name:     "Serpent Specialist",
		New:      newSerpentSpecialist,
		Verification: "mtg/rules/power_up_family_test.go: " +
			"TestPowerUpFamily/Serpent_Specialist",
	}
	BraveBrawler = cardset.Entry{
		OracleID: braveBrawlerOracleID,
		Name:     "Brave Brawler",
		New:      newBraveBrawler,
		Verification: "mtg/rules/power_up_family_test.go: " +
			"TestPowerUpFamily/Brave_Brawler",
	}
	VolcanicVillain = cardset.Entry{
		OracleID: volcanicVillainOracleID,
		Name:     "Volcanic Villain",
		New:      newVolcanicVillain,
		Verification: "mtg/rules/power_up_family_test.go: " +
			"TestPowerUpFamily/Volcanic_Villain",
	}
	AerialDoombot = cardset.Entry{
		OracleID: aerialDoombotOracleID,
		Name:     "Aerial Doombot",
		New:      newAerialDoombot,
		Verification: "mtg/rules/power_up_family_test.go: " +
			"TestPowerUpFamily/Aerial_Doombot",
	}
)

func powerUpCounterAbility(text, effectText string, activationCost cost.Mana, amount int) game.ActivatedAbility {
	return game.ActivatedAbility{
		Text:                                    text,
		ManaCost:                                opt.Val(append(cost.Mana(nil), activationCost...)),
		ZoneOfFunction:                          zone.Battlefield,
		ActivateOnlyOnce:                        true,
		ReduceBySourceManaCostIfEnteredThisTurn: true,
		Content: game.Mode{
			Text: effectText,
			Sequence: []game.Instruction{{Primitive: game.AddCounter{
				Object:      game.SourcePermanentReference(),
				CounterKind: counter.PlusOnePlusOne,
				Amount:      game.Fixed(amount),
			}}},
		}.Ability(),
	}
}

func newSerpentSpecialist() *game.CardDef {
	const effectText = "Put two +1/+1 counters on this creature."
	return &game.CardDef{
		ColorIdentity: color.NewIdentity(color.Green),
		CardFace: game.CardFace{
			Name: "Serpent Specialist", OracleText: "Deathtouch\n" + serpentSpecialistPowerUp,
			ManaCost:  opt.Val(cost.Mana{cost.G}),
			Types:     []types.Card{types.Creature},
			Subtypes:  []types.Sub{types.Human, types.Snake, types.Villain},
			Colors:    []color.Color{color.Green},
			Power:     opt.Val(game.PT{Value: 1}),
			Toughness: opt.Val(game.PT{Value: 1}),
			StaticAbilities: []game.StaticAbility{
				game.DeathtouchStaticBody,
			},
			ActivatedAbilities: []game.ActivatedAbility{
				powerUpCounterAbility(serpentSpecialistPowerUp, effectText, cost.Mana{cost.O(3), cost.G}, 2),
			},
		},
	}
}

func newBraveBrawler() *game.CardDef {
	const effectText = "Put two +1/+1 counters on this creature."
	return &game.CardDef{
		ColorIdentity: color.NewIdentity(color.White),
		CardFace: game.CardFace{
			Name: "Brave Brawler", OracleText: "Lifelink\n" + braveBrawlerPowerUp,
			ManaCost:  opt.Val(cost.Mana{cost.O(1), cost.W}),
			Types:     []types.Card{types.Creature},
			Subtypes:  []types.Sub{types.Human, types.Warrior, types.Hero},
			Colors:    []color.Color{color.White},
			Power:     opt.Val(game.PT{Value: 2}),
			Toughness: opt.Val(game.PT{Value: 1}),
			StaticAbilities: []game.StaticAbility{
				game.LifelinkStaticBody,
			},
			ActivatedAbilities: []game.ActivatedAbility{
				powerUpCounterAbility(braveBrawlerPowerUp, effectText, cost.Mana{cost.O(4), cost.W}, 2),
			},
		},
	}
}

func newVolcanicVillain() *game.CardDef {
	const effectText = "Put two +1/+1 counters on this creature."
	return &game.CardDef{
		ColorIdentity: color.NewIdentity(color.Red),
		CardFace: game.CardFace{
			Name: "Volcanic Villain", OracleText: "Haste\n" + volcanicVillainPowerUp,
			ManaCost:  opt.Val(cost.Mana{cost.O(2), cost.R}),
			Types:     []types.Card{types.Creature},
			Subtypes:  []types.Sub{types.Elemental, types.Villain},
			Colors:    []color.Color{color.Red},
			Power:     opt.Val(game.PT{Value: 3}),
			Toughness: opt.Val(game.PT{Value: 2}),
			StaticAbilities: []game.StaticAbility{
				game.HasteStaticBody,
			},
			ActivatedAbilities: []game.ActivatedAbility{
				powerUpCounterAbility(volcanicVillainPowerUp, effectText, cost.Mana{cost.O(5), cost.R}, 2),
			},
		},
	}
}

func newAerialDoombot() *game.CardDef {
	const effectText = "Put three +1/+1 counters on this creature."
	return &game.CardDef{
		ColorIdentity: color.NewIdentity(color.Blue),
		CardFace: game.CardFace{
			Name: "Aerial Doombot", OracleText: "Flying\n" + aerialDoombotPowerUp,
			ManaCost:  opt.Val(cost.Mana{cost.U}),
			Types:     []types.Card{types.Artifact, types.Creature},
			Subtypes:  []types.Sub{types.Robot, types.Villain},
			Colors:    []color.Color{color.Blue},
			Power:     opt.Val(game.PT{Value: 1}),
			Toughness: opt.Val(game.PT{Value: 1}),
			StaticAbilities: []game.StaticAbility{
				game.FlyingStaticBody,
			},
			ActivatedAbilities: []game.ActivatedAbility{
				powerUpCounterAbility(aerialDoombotPowerUp, effectText, cost.Mana{cost.O(5), cost.U}, 3),
			},
		},
	}
}
