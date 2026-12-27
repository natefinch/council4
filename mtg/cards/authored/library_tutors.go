package authored

import (
	"github.com/natefinch/council4/mtg/cardprogram"
	"github.com/natefinch/council4/mtg/cards/cardset"
	"github.com/natefinch/council4/mtg/game"
	"github.com/natefinch/council4/mtg/game/color"
	"github.com/natefinch/council4/mtg/game/cost"
	"github.com/natefinch/council4/mtg/game/mana"
	"github.com/natefinch/council4/mtg/game/types"
	"github.com/natefinch/council4/mtg/game/zone"
	"github.com/natefinch/council4/opt"
)

const (
	mysticalTeachingsOracleID    = "81d72511-88b4-45ec-a5a9-e722caf55577"
	waterloggedTeachingsOracleID = "e6ad1be9-f13d-4590-b3db-e2d0fff46f03"

	instantOrFlashTutorText = "Search your library for an instant card or a card with flash, reveal it, put it into your hand, then shuffle."
)

var (
	mysticalTeachingsSearchProgram = game.ProgramReference{
		ID: mysticalTeachingsOracleID + "/spell/0", Version: "1",
	}
	waterloggedTeachingsSearchProgram = game.ProgramReference{
		ID: waterloggedTeachingsOracleID + "/spell/0", Version: "1",
	}
)

var MysticalTeachings = cardset.Entry{
	OracleID: mysticalTeachingsOracleID,
	Name:     "Mystical Teachings",
	New:      newMysticalTeachings,
	Verification: "mtg/rules/instant_flash_library_tutors_test.go: " +
		"TestMysticalTeachings/Mystical_Teachings",
	Programs: []cardprogram.Program{{
		Reference: mysticalTeachingsSearchProgram,
		Resolve:   resolveInstantOrFlashTutor,
	}},
}

var WaterloggedTeachings = cardset.Entry{
	OracleID: waterloggedTeachingsOracleID,
	Name:     "Waterlogged Teachings // Inundated Archive",
	New:      newWaterloggedTeachings,
	Verification: "mtg/rules/instant_flash_library_tutors_test.go: " +
		"TestWaterloggedTeachings/Waterlogged_Teachings",
	Programs: []cardprogram.Program{{
		Reference: waterloggedTeachingsSearchProgram,
		Resolve:   resolveInstantOrFlashTutor,
	}},
}

func newMysticalTeachings() *game.CardDef {
	return &game.CardDef{
		ColorIdentity: color.NewIdentity(color.Blue, color.Black),
		CardFace: game.CardFace{
			Name:       "Mystical Teachings",
			ManaCost:   opt.Val(cost.Mana{cost.O(3), cost.U}),
			Types:      []types.Card{types.Instant},
			Colors:     []color.Color{color.Blue},
			OracleText: instantOrFlashTutorText + "\nFlashback {5}{B} (You may cast this card from your graveyard for its flashback cost. Then exile it.)",
			SpellAbility: opt.Val(game.Mode{
				Text:    instantOrFlashTutorText,
				Program: mysticalTeachingsSearchProgram,
			}.Ability()),
			StaticAbilities: []game.StaticAbility{{
				Text: "Flashback {5}{B}",
				KeywordAbilities: []game.KeywordAbility{game.FlashbackKeyword{
					Cost: cost.Mana{cost.O(5), cost.B},
				}},
			}},
		},
	}
}

func newWaterloggedTeachings() *game.CardDef {
	return &game.CardDef{
		ColorIdentity: color.NewIdentity(color.Blue, color.Black),
		CardFace: game.CardFace{
			Name:       "Waterlogged Teachings",
			ManaCost:   opt.Val(cost.Mana{cost.O(3), cost.HybridMana(mana.U, mana.B)}),
			Types:      []types.Card{types.Instant},
			Colors:     []color.Color{color.Blue, color.Black},
			OracleText: instantOrFlashTutorText,
			SpellAbility: opt.Val(game.Mode{
				Text:    instantOrFlashTutorText,
				Program: waterloggedTeachingsSearchProgram,
			}.Ability()),
		},
		Layout: game.LayoutModalDFC,
		Back: opt.Val(game.CardFace{
			Name:          "Inundated Archive",
			Types:         []types.Card{types.Land},
			OracleText:    "This land enters tapped.\n{T}: Add {U} or {B}.",
			ManaAbilities: []game.ManaAbility{game.TapManaChoiceAbility(mana.U, mana.B)},
			ReplacementAbilities: []game.ReplacementAbility{
				game.EntersTappedReplacement("This land enters tapped."),
			},
		}),
	}
}

func resolveInstantOrFlashTutor(ctx cardprogram.Context) error {
	found, err := ctx.Search(game.Search{
		Player: game.ControllerReference(),
		Amount: game.Fixed(1),
		Spec: game.SearchSpec{
			SourceZone:       zone.Library,
			Destination:      zone.None,
			FailToFindPolicy: game.SearchMayFailToFind,
			Filter: game.Selection{AnyOf: []game.Selection{
				{RequiredTypesAny: []types.Card{types.Instant}},
				{Keyword: game.Flash},
			}},
			Reveal:     true,
			RevealOnly: true,
		},
	})
	if err != nil {
		return err
	}
	if len(found.Cards) > 0 {
		if _, err := ctx.MoveCards(cardprogram.CardPlacement{
			Cards:       found.Cards,
			Destination: zone.Hand,
		}); err != nil {
			return err
		}
	}
	_, err = ctx.Execute(game.ShuffleLibrary{Player: game.ControllerReference()})
	return err
}
