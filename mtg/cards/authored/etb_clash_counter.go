package authored

import (
	"github.com/natefinch/council4/mtg/cardprogram"
	"github.com/natefinch/council4/mtg/cards/cardset"
	"github.com/natefinch/council4/mtg/game"
	"github.com/natefinch/council4/mtg/game/color"
	"github.com/natefinch/council4/mtg/game/cost"
	"github.com/natefinch/council4/mtg/game/counter"
	"github.com/natefinch/council4/mtg/game/types"
	"github.com/natefinch/council4/opt"
)

const etbClashCounterText = "When this creature enters, clash with an opponent. If you win, put a +1/+1 counter on this creature."

const etbClashCounterOracleText = etbClashCounterText +
	" (Each clashing player reveals the top card of their library, then puts that card on their choice of the top or bottom. A player wins if their card had a greater mana value.)"

var (
	adderStaffBoggartClashCounterProgram = game.ProgramReference{
		ID: "c95e75fb-2bf2-431c-b7ca-d84236bffe5c/trigger/0", Version: "1",
	}
	nathsEliteClashCounterProgram = game.ProgramReference{
		ID: "2445fb97-a9c9-4078-8a8e-64b8c3951c4a/trigger/0", Version: "1",
	}
	oakenBrawlerClashCounterProgram = game.ProgramReference{
		ID: "819351c6-b0d6-42dc-9bd9-d1a3851aad7c/trigger/0", Version: "1",
	}
	paperfinRascalClashCounterProgram = game.ProgramReference{
		ID: "bdec1d22-2f89-424b-b48f-46c9158943af/trigger/0", Version: "1",
	}
	bogHoodlumsClashCounterProgram = game.ProgramReference{
		ID: "c48ce36d-46c3-4432-8711-1b10f12efc90/trigger/0", Version: "1",
	}

	AdderStaffBoggart = cardset.Entry{
		OracleID: "c95e75fb-2bf2-431c-b7ca-d84236bffe5c",
		Name:     "Adder-Staff Boggart",
		New:      newAdderStaffBoggart,
		Programs: []cardprogram.Program{{
			Reference: adderStaffBoggartClashCounterProgram,
			Resolve:   resolveETBClashCounter,
		}},
		Verification: "mtg/rules/etb_clash_counter_test.go: TestETBClashCounterCreatures/Adder-Staff_Boggart",
	}
	NathsElite = cardset.Entry{
		OracleID: "2445fb97-a9c9-4078-8a8e-64b8c3951c4a",
		Name:     "Nath's Elite",
		New:      newNathsElite,
		Programs: []cardprogram.Program{{
			Reference: nathsEliteClashCounterProgram,
			Resolve:   resolveETBClashCounter,
		}},
		Verification: "mtg/rules/etb_clash_counter_test.go: TestETBClashCounterCreatures/Nath's_Elite",
	}
	OakenBrawler = cardset.Entry{
		OracleID: "819351c6-b0d6-42dc-9bd9-d1a3851aad7c",
		Name:     "Oaken Brawler",
		New:      newOakenBrawler,
		Programs: []cardprogram.Program{{
			Reference: oakenBrawlerClashCounterProgram,
			Resolve:   resolveETBClashCounter,
		}},
		Verification: "mtg/rules/etb_clash_counter_test.go: TestETBClashCounterCreatures/Oaken_Brawler",
	}
	PaperfinRascal = cardset.Entry{
		OracleID: "bdec1d22-2f89-424b-b48f-46c9158943af",
		Name:     "Paperfin Rascal",
		New:      newPaperfinRascal,
		Programs: []cardprogram.Program{{
			Reference: paperfinRascalClashCounterProgram,
			Resolve:   resolveETBClashCounter,
		}},
		Verification: "mtg/rules/etb_clash_counter_test.go: TestETBClashCounterCreatures/Paperfin_Rascal",
	}
	BogHoodlums = cardset.Entry{
		OracleID: "c48ce36d-46c3-4432-8711-1b10f12efc90",
		Name:     "Bog Hoodlums",
		New:      newBogHoodlums,
		Programs: []cardprogram.Program{{
			Reference: bogHoodlumsClashCounterProgram,
			Resolve:   resolveETBClashCounter,
		}},
		Verification: "mtg/rules/etb_clash_counter_test.go: TestETBClashCounterCreatures/Bog_Hoodlums",
	}
)

func newAdderStaffBoggart() *game.CardDef {
	return newETBClashCounterCreature(
		"Adder-Staff Boggart", color.Red, cost.Mana{cost.O(1), cost.R},
		[]types.Sub{types.Goblin, types.Warrior}, 2, 1,
		etbClashCounterOracleText, adderStaffBoggartClashCounterProgram,
	)
}

func newNathsElite() *game.CardDef {
	const lureText = "All creatures able to block this creature do so."
	return newETBClashCounterCreature(
		"Nath's Elite", color.Green, cost.Mana{cost.O(4), cost.G},
		[]types.Sub{types.Sub("Elf"), types.Warrior}, 4, 2,
		lureText+"\n"+etbClashCounterOracleText, nathsEliteClashCounterProgram,
		game.StaticAbility{
			Text: lureText,
			RuleEffects: []game.RuleEffect{{
				Kind: game.RuleEffectMustBeBlockedByAllAble, AffectedSource: true,
			}},
		},
	)
}

func newOakenBrawler() *game.CardDef {
	return newETBClashCounterCreature(
		"Oaken Brawler", color.White, cost.Mana{cost.O(3), cost.W},
		[]types.Sub{types.Treefolk, types.Warrior}, 2, 4,
		etbClashCounterOracleText, oakenBrawlerClashCounterProgram,
	)
}

func newPaperfinRascal() *game.CardDef {
	return newETBClashCounterCreature(
		"Paperfin Rascal", color.Blue, cost.Mana{cost.O(2), cost.U},
		[]types.Sub{types.Merfolk, types.Sub("Rogue")}, 2, 2,
		etbClashCounterOracleText, paperfinRascalClashCounterProgram,
	)
}

func newBogHoodlums() *game.CardDef {
	const cantBlockText = "This creature can't block."
	return newETBClashCounterCreature(
		"Bog Hoodlums", color.Black, cost.Mana{cost.O(5), cost.B},
		[]types.Sub{types.Goblin, types.Warrior}, 4, 1,
		cantBlockText+"\n"+etbClashCounterOracleText, bogHoodlumsClashCounterProgram,
		game.CantBlockStaticBody,
	)
}

func newETBClashCounterCreature(
	name string,
	cardColor color.Color,
	manaCost cost.Mana,
	subtypes []types.Sub,
	power, toughness int,
	oracleText string,
	program game.ProgramReference,
	staticAbilities ...game.StaticAbility,
) *game.CardDef {
	return &game.CardDef{
		ColorIdentity: color.NewIdentity(cardColor),
		CardFace: game.CardFace{
			Name:            name,
			ManaCost:        opt.Val(manaCost),
			Types:           []types.Card{types.Creature},
			Subtypes:        subtypes,
			Colors:          []color.Color{cardColor},
			Power:           opt.Val(game.PT{Value: power}),
			Toughness:       opt.Val(game.PT{Value: toughness}),
			OracleText:      oracleText,
			StaticAbilities: staticAbilities,
			TriggeredAbilities: []game.TriggeredAbility{{
				Text: etbClashCounterOracleText,
				Trigger: game.TriggerCondition{
					Type: game.TriggerWhen,
					Pattern: game.TriggerPattern{
						Event:  game.EventPermanentEnteredBattlefield,
						Source: game.TriggerSourceSelf,
					},
				},
				Content: game.Mode{
					Text:    etbClashCounterOracleText,
					Program: program,
				}.Ability(),
			}},
		},
	}
}

func resolveETBClashCounter(ctx cardprogram.Context) error {
	result, err := ctx.Clash(opt.V[game.PlayerReference]{})
	if err != nil {
		return err
	}
	if !result.Won(ctx.View().Source().Controller) {
		return nil
	}
	_, err = ctx.Execute(game.AddCounter{
		Object:      game.SourcePermanentReference(),
		Amount:      game.Fixed(1),
		CounterKind: counter.PlusOnePlusOne,
	})
	return err
}
