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
	gallowbraidOracleID = "4a4418fa-7574-4027-aa09-4ca789be15ba"
	morinfenOracleID    = "d69f3aaf-8462-432d-afaf-4176ac04962b"

	lifePaidCumulativeUpkeepText = "Cumulative upkeep—Pay 1 life. (At the beginning of your upkeep, put an age counter on this permanent, then sacrifice it unless you pay its upkeep cost for each age counter on it.)"
)

var (
	gallowbraidLifeUpkeepProgram = game.ProgramReference{ID: gallowbraidOracleID + "/upkeep/0", Version: "1"}
	morinfenLifeUpkeepProgram    = game.ProgramReference{ID: morinfenOracleID + "/upkeep/0", Version: "1"}
)

var Gallowbraid = cardset.Entry{
	OracleID: gallowbraidOracleID,
	Name:     "Gallowbraid",
	New:      newGallowbraid,
	Verification: "mtg/rules/gallowbraid_morinfen_test.go: " +
		"TestGallowbraidPaysLifeForEachAgeCounter/Gallowbraid; " +
		"printing 8df86192-6374-42ac-94bc-95e2e8284bd6; CR 603.3a, 118.12a, 119.4, 702.24a-b",
	Programs: []cardprogram.Program{{
		Reference: gallowbraidLifeUpkeepProgram,
		Resolve:   resolveLifePaidCumulativeUpkeep,
	}},
}

var Morinfen = cardset.Entry{
	OracleID: morinfenOracleID,
	Name:     "Morinfen",
	New:      newMorinfen,
	Verification: "mtg/rules/gallowbraid_morinfen_test.go: " +
		"TestMorinfenFlyingAndUnpayableCumulativeUpkeep/Morinfen; " +
		"printing b5006ad3-16ca-4be3-8d56-d4fe4e9e0a44; CR 603.3a, 118.12a, 119.4, 702.24a-b",
	Programs: []cardprogram.Program{{
		Reference: morinfenLifeUpkeepProgram,
		Resolve:   resolveLifePaidCumulativeUpkeep,
	}},
}

func newGallowbraid() *game.CardDef {
	return &game.CardDef{CardFace: game.CardFace{
		Name:       "Gallowbraid",
		OracleText: "Trample\n" + lifePaidCumulativeUpkeepText,
		ManaCost:   opt.Val(cost.Mana{cost.O(3), cost.B, cost.B}),
		Supertypes: []types.Super{types.Legendary},
		Types:      []types.Card{types.Creature},
		Subtypes:   []types.Sub{types.Phyrexian, types.Horror},
		Colors:     []color.Color{color.Black},
		Power:      opt.Val(game.PT{Value: 5}),
		Toughness:  opt.Val(game.PT{Value: 5}),
		StaticAbilities: []game.StaticAbility{
			game.TrampleStaticBody,
		},
		TriggeredAbilities: []game.TriggeredAbility{
			lifePaidCumulativeUpkeep(gallowbraidLifeUpkeepProgram),
		},
	}, ColorIdentity: color.NewIdentity(color.Black)}
}

func newMorinfen() *game.CardDef {
	return &game.CardDef{CardFace: game.CardFace{
		Name:       "Morinfen",
		OracleText: "Flying\n" + lifePaidCumulativeUpkeepText,
		ManaCost:   opt.Val(cost.Mana{cost.O(3), cost.B, cost.B}),
		Supertypes: []types.Super{types.Legendary},
		Types:      []types.Card{types.Creature},
		Subtypes:   []types.Sub{types.Phyrexian, types.Horror},
		Colors:     []color.Color{color.Black},
		Power:      opt.Val(game.PT{Value: 5}),
		Toughness:  opt.Val(game.PT{Value: 4}),
		StaticAbilities: []game.StaticAbility{
			game.FlyingStaticBody,
		},
		TriggeredAbilities: []game.TriggeredAbility{
			lifePaidCumulativeUpkeep(morinfenLifeUpkeepProgram),
		},
	}, ColorIdentity: color.NewIdentity(color.Black)}
}

func lifePaidCumulativeUpkeep(program game.ProgramReference) game.TriggeredAbility {
	return game.TriggeredAbility{
		Text: lifePaidCumulativeUpkeepText,
		Trigger: game.TriggerCondition{Pattern: game.TriggerPattern{
			Event:      game.EventBeginningOfStep,
			Controller: game.TriggerControllerYou,
			Step:       game.StepUpkeep,
		}},
		KeywordAbilities: []game.KeywordAbility{
			game.SimpleKeyword{Kind: game.CumulativeUpkeep},
		},
		Content: game.Mode{Program: program}.Ability(),
	}
}

func resolveLifePaidCumulativeUpkeep(ctx cardprogram.Context) error {
	_, err := ctx.Execute(game.AddCounter{
		Amount:      game.Fixed(1),
		Object:      game.SourcePermanentReference(),
		CounterKind: counter.Age,
	})
	if err != nil {
		return err
	}

	// Payment is based on the counters actually present after replacement effects.
	sourceID := ctx.View().Source().ObjectID
	permanents, err := ctx.View().Permanents(game.BattlefieldGroup(game.Selection{}))
	if err != nil {
		return err
	}
	ageCount := 0
	foundSource := false
	for _, permanent := range permanents {
		if permanent.ObjectID == sourceID {
			ageCount = permanent.Counters.Get(counter.Age)
			foundSource = true
			break
		}
	}
	if !foundSource {
		return nil
	}
	if ageCount < 0 {
		return fmt.Errorf("cumulative upkeep source %d has a negative age-counter count", sourceID)
	}

	paid, err := ctx.Execute(game.Pay{Payment: game.ResolutionPayment{
		Prompt: fmt.Sprintf("Pay %d life?", ageCount),
		AdditionalCosts: []cost.Additional{{
			Kind:   cost.AdditionalPayLife,
			Text:   fmt.Sprintf("pay %d life", ageCount),
			Amount: ageCount,
		}},
	}})
	if err != nil || paid.Succeeded {
		return err
	}
	_, err = ctx.Execute(game.Sacrifice{Object: game.SourcePermanentReference()})
	return err
}
