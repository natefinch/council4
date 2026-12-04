package authored

import (
	"fmt"

	"github.com/natefinch/council4/mtg/cardprogram"
	"github.com/natefinch/council4/mtg/cards/cardset"
	"github.com/natefinch/council4/mtg/game"
	"github.com/natefinch/council4/mtg/game/color"
	"github.com/natefinch/council4/mtg/game/cost"
	"github.com/natefinch/council4/mtg/game/counter"
	"github.com/natefinch/council4/mtg/game/types"
	"github.com/natefinch/council4/opt"
)

const (
	dusyutEarthcarverOracleID   = "387b12b1-d8f5-487b-972f-5303b23eed5a"
	kinTreeNurturerOracleID     = "ad28a1f9-8893-4693-9464-c32ed760f6b1"
	sandskitterOutriderOracleID = "eae480fe-d9fe-4dbe-8b78-b65f398b0af3"
	fortressKinGuardOracleID    = "fa3ed0f6-e44e-433d-80d3-824de5e6135a"
)

var (
	dusyutEarthcarverProgram   = game.ProgramReference{ID: dusyutEarthcarverOracleID + "/trigger/0", Version: "1"}
	kinTreeNurturerProgram     = game.ProgramReference{ID: kinTreeNurturerOracleID + "/trigger/0", Version: "1"}
	sandskitterOutriderProgram = game.ProgramReference{ID: sandskitterOutriderOracleID + "/trigger/0", Version: "1"}
	fortressKinGuardProgram    = game.ProgramReference{ID: fortressKinGuardOracleID + "/trigger/0", Version: "1"}

	DusyutEarthcarver = cardset.Entry{
		OracleID: dusyutEarthcarverOracleID, Name: "Dusyut Earthcarver", New: newDusyutEarthcarver,
		Programs:     []cardprogram.Program{{Reference: dusyutEarthcarverProgram, Resolve: resolveDusyutEarthcarver}},
		Verification: "mtg/rules/endure_etb_test.go: TestDusyutEarthcarverOwnText",
	}
	KinTreeNurturer = cardset.Entry{
		OracleID: kinTreeNurturerOracleID, Name: "Kin-Tree Nurturer", New: newKinTreeNurturer,
		Programs:     []cardprogram.Program{{Reference: kinTreeNurturerProgram, Resolve: resolveKinTreeNurturer}},
		Verification: "mtg/rules/endure_etb_test.go: TestKinTreeNurturerOwnText",
	}
	SandskitterOutrider = cardset.Entry{
		OracleID: sandskitterOutriderOracleID, Name: "Sandskitter Outrider", New: newSandskitterOutrider,
		Programs:     []cardprogram.Program{{Reference: sandskitterOutriderProgram, Resolve: resolveSandskitterOutrider}},
		Verification: "mtg/rules/endure_etb_test.go: TestSandskitterOutriderOwnText",
	}
	FortressKinGuard = cardset.Entry{
		OracleID: fortressKinGuardOracleID, Name: "Fortress Kin-Guard", New: newFortressKinGuard,
		Programs:     []cardprogram.Program{{Reference: fortressKinGuardProgram, Resolve: resolveFortressKinGuard}},
		Verification: "mtg/rules/endure_etb_test.go: TestFortressKinGuardOwnText",
	}
)

var (
	endureSpiritOne   = newEndureSpiritToken(1)
	endureSpiritTwo   = newEndureSpiritToken(2)
	endureSpiritThree = newEndureSpiritToken(3)
)

func newEndureSpiritToken(size int) *game.CardDef {
	return &game.CardDef{
		ColorIdentity: color.NewIdentity(color.White),
		CardFace: game.CardFace{
			Name:      "Spirit Token",
			Colors:    []color.Color{color.White},
			Types:     []types.Card{types.Creature},
			Subtypes:  []types.Sub{types.Spirit},
			Power:     opt.Val(game.PT{Value: size}),
			Toughness: opt.Val(game.PT{Value: size}),
		},
	}
}

func newDusyutEarthcarver() *game.CardDef {
	return &game.CardDef{
		ColorIdentity: color.NewIdentity(color.Green),
		CardFace: game.CardFace{
			Name:            "Dusyut Earthcarver",
			ManaCost:        opt.Val(cost.Mana{cost.O(5), cost.G}),
			Colors:          []color.Color{color.Green},
			Types:           []types.Card{types.Creature},
			Subtypes:        []types.Sub{types.Elephant, types.Druid},
			Power:           opt.Val(game.PT{Value: 4}),
			Toughness:       opt.Val(game.PT{Value: 4}),
			OracleText:      "Reach\nWhen this creature enters, it endures 3. (Put three +1/+1 counters on it or create a 3/3 white Spirit creature token.)",
			StaticAbilities: []game.StaticAbility{game.ReachStaticBody},
			TriggeredAbilities: []game.TriggeredAbility{endureTriggeredAbility(
				"When this creature enters, it endures 3.",
				dusyutEarthcarverProgram,
			)},
		},
	}
}

func newKinTreeNurturer() *game.CardDef {
	return &game.CardDef{
		ColorIdentity: color.NewIdentity(color.Black),
		CardFace: game.CardFace{
			Name:            "Kin-Tree Nurturer",
			ManaCost:        opt.Val(cost.Mana{cost.O(2), cost.B}),
			Colors:          []color.Color{color.Black},
			Types:           []types.Card{types.Creature},
			Subtypes:        []types.Sub{types.Human, types.Druid},
			Power:           opt.Val(game.PT{Value: 2}),
			Toughness:       opt.Val(game.PT{Value: 1}),
			OracleText:      "Lifelink\nWhen this creature enters, it endures 1. (Put a +1/+1 counter on it or create a 1/1 white Spirit creature token.)",
			StaticAbilities: []game.StaticAbility{game.LifelinkStaticBody},
			TriggeredAbilities: []game.TriggeredAbility{endureTriggeredAbility(
				"When this creature enters, it endures 1.",
				kinTreeNurturerProgram,
			)},
		},
	}
}

func newSandskitterOutrider() *game.CardDef {
	return &game.CardDef{
		ColorIdentity: color.NewIdentity(color.Black),
		CardFace: game.CardFace{
			Name:            "Sandskitter Outrider",
			ManaCost:        opt.Val(cost.Mana{cost.O(3), cost.B}),
			Colors:          []color.Color{color.Black},
			Types:           []types.Card{types.Creature},
			Subtypes:        []types.Sub{types.Goblin, types.Soldier},
			Power:           opt.Val(game.PT{Value: 2}),
			Toughness:       opt.Val(game.PT{Value: 1}),
			OracleText:      "Menace (This creature can't be blocked except by two or more creatures.)\nWhen this creature enters, it endures 2. (Put two +1/+1 counters on it or create a 2/2 white Spirit creature token.)",
			StaticAbilities: []game.StaticAbility{game.MenaceStaticBody},
			TriggeredAbilities: []game.TriggeredAbility{endureTriggeredAbility(
				"When this creature enters, it endures 2.",
				sandskitterOutriderProgram,
			)},
		},
	}
}

func newFortressKinGuard() *game.CardDef {
	return &game.CardDef{
		ColorIdentity: color.NewIdentity(color.White),
		CardFace: game.CardFace{
			Name:       "Fortress Kin-Guard",
			ManaCost:   opt.Val(cost.Mana{cost.O(1), cost.W}),
			Colors:     []color.Color{color.White},
			Types:      []types.Card{types.Creature},
			Subtypes:   []types.Sub{types.Dog, types.Soldier},
			Power:      opt.Val(game.PT{Value: 1}),
			Toughness:  opt.Val(game.PT{Value: 2}),
			OracleText: "When this creature enters, it endures 1. (Put a +1/+1 counter on it or create a 1/1 white Spirit creature token.)",
			TriggeredAbilities: []game.TriggeredAbility{endureTriggeredAbility(
				"When this creature enters, it endures 1.",
				fortressKinGuardProgram,
			)},
		},
	}
}

func endureTriggeredAbility(text string, program game.ProgramReference) game.TriggeredAbility {
	return game.TriggeredAbility{
		Text: text,
		Trigger: game.TriggerCondition{
			Type: game.TriggerWhen,
			Pattern: game.TriggerPattern{
				Event:  game.EventPermanentEnteredBattlefield,
				Source: game.TriggerSourceSelf,
			},
		},
		Content: game.Mode{Program: program}.Ability(),
	}
}

func resolveDusyutEarthcarver(ctx cardprogram.Context) error {
	return resolveEndure(ctx, 3, endureSpiritThree)
}

func resolveKinTreeNurturer(ctx cardprogram.Context) error {
	return resolveEndure(ctx, 1, endureSpiritOne)
}

func resolveSandskitterOutrider(ctx cardprogram.Context) error {
	return resolveEndure(ctx, 2, endureSpiritTwo)
}

func resolveFortressKinGuard(ctx cardprogram.Context) error {
	return resolveEndure(ctx, 1, endureSpiritOne)
}

func resolveEndure(ctx cardprogram.Context, amount int, spirit *game.CardDef) error {
	source := ctx.View().Source()
	permanent, present, err := endureSourcePermanent(ctx, source.ObjectID)
	if err != nil {
		return err
	}
	if !present {
		return createEndureSpirit(ctx, spirit)
	}

	selected, err := ctx.Ask(game.ChoiceRequest{
		Kind: game.ChoiceResolution, Player: source.Controller,
		Prompt: fmt.Sprintf("Choose whether to put %d +1/+1 counters on this creature or create a %d/%d white Spirit creature token", amount, amount, amount),
		Options: []game.ChoiceOption{
			{Index: 0, Label: fmt.Sprintf("Put %d +1/+1 counters on this creature", amount)},
			{Index: 1, Label: fmt.Sprintf("Create a %d/%d white Spirit creature token", amount, amount)},
		},
		MinChoices: 1, MaxChoices: 1,
	})
	if err != nil {
		return err
	}
	if len(selected) != 1 {
		return fmt.Errorf("endure choice returned %d selections, want one", len(selected))
	}
	switch selected[0] {
	case 0:
		before := permanent.Counters.Get(counter.PlusOnePlusOne)
		if _, err := ctx.Execute(game.AddCounter{
			Amount: game.Fixed(amount), Object: game.SourcePermanentReference(),
			CounterKind: counter.PlusOnePlusOne,
		}); err != nil {
			return err
		}
		after, stillPresent, err := endureSourcePermanent(ctx, source.ObjectID)
		if err != nil {
			return err
		}
		if !stillPresent || after.Counters.Get(counter.PlusOnePlusOne) == before {
			return createEndureSpirit(ctx, spirit)
		}
		return nil
	case 1:
		return createEndureSpirit(ctx, spirit)
	default:
		return fmt.Errorf("endure choice index %d is invalid", selected[0])
	}
}

func endureSourcePermanent(ctx cardprogram.Context, sourceObjectID game.ObjectID) (game.ObjectSnapshot, bool, error) {
	permanents, err := ctx.View().Permanents(game.BattlefieldGroup(game.Selection{}))
	if err != nil {
		return game.ObjectSnapshot{}, false, err
	}
	for _, permanent := range permanents {
		if permanent.ObjectID == sourceObjectID {
			return permanent, true, nil
		}
	}
	return game.ObjectSnapshot{}, false, nil
}

func createEndureSpirit(ctx cardprogram.Context, spirit *game.CardDef) error {
	_, err := ctx.Execute(game.CreateToken{
		Amount: game.Fixed(1), Source: game.TokenDef(spirit),
		Recipient: opt.Val(game.ControllerReference()),
	})
	return err
}
