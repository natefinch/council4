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
	manipulateFateOracleText = "Search your library for three cards, exile them, then shuffle.\nDraw a card."
	foresightOracleText      = "Search your library for three cards, exile them, then shuffle.\nDraw a card at the beginning of the next turn's upkeep."
	foresightDrawText        = "Draw a card at the beginning of the next turn's upkeep."
)

var ManipulateFate = cardset.Entry{
	OracleID: "541f13aa-a1ed-453a-b719-82daef1be607",
	Name:     "Manipulate Fate",
	New:      newManipulateFate,
	Verification: "mtg/rules/search_face_up_exile_test.go: TestManipulateFatePlays; " +
		"printing 5bb52acb-dedb-4ed6-a6da-8c036f2b2958; CR Wizards 2026-11-06 " +
		"307.1, 601.2f-h, 400.2, 401.2, 701.23a/d/e, 406.3, 701.24a, 608.2c, 121.1",
}

var Foresight = cardset.Entry{
	OracleID: "c9640b04-9751-46d5-b7bf-5b8a8ecf145f",
	Name:     "Foresight",
	New:      newForesight,
	Verification: "mtg/rules/search_face_up_exile_test.go: TestForesightPlays; " +
		"printing a12e624c-8879-4e60-a1be-286abc5e0106; CR Wizards 2026-11-06 " +
		"307.1, 601.2f-h, 400.2, 401.2, 701.23a/d/e, 406.3, 701.24a, 608.2c, " +
		"121.1, 503.1, 603.7a/b/d",
}

func newManipulateFate() *game.CardDef {
	return &game.CardDef{
		ColorIdentity: color.NewIdentity(color.Blue),
		CardFace: game.CardFace{
			Name:       "Manipulate Fate",
			OracleText: manipulateFateOracleText,
			ManaCost:   opt.Val(cost.Mana{cost.O(1), cost.U}),
			Types:      []types.Card{types.Sorcery},
			Colors:     []color.Color{color.Blue},
			SpellAbility: opt.Val(game.Mode{
				Text: manipulateFateOracleText,
				Sequence: []game.Instruction{
					{Primitive: searchThreeToFaceUpExile()},
					{Primitive: game.Draw{Player: game.ControllerReference(), Amount: game.Fixed(1)}},
				},
			}.Ability()),
		},
	}
}

func newForesight() *game.CardDef {
	return &game.CardDef{
		ColorIdentity: color.NewIdentity(color.Blue),
		CardFace: game.CardFace{
			Name:       "Foresight",
			OracleText: foresightOracleText,
			ManaCost:   opt.Val(cost.Mana{cost.O(1), cost.U}),
			Types:      []types.Card{types.Sorcery},
			Colors:     []color.Color{color.Blue},
			SpellAbility: opt.Val(game.Mode{
				Text: foresightOracleText,
				Sequence: []game.Instruction{
					{Primitive: searchThreeToFaceUpExile()},
					{Primitive: game.CreateDelayedTrigger{Trigger: game.DelayedTriggerDef{
						Timing: game.DelayedAtBeginningOfNextUpkeep,
						Text:   foresightDrawText,
						Content: game.Mode{
							Text: foresightDrawText,
							Sequence: []game.Instruction{{
								Primitive: game.Draw{Player: game.ControllerReference(), Amount: game.Fixed(1)},
							}},
						}.Ability(),
					}}},
				},
			}.Ability()),
		},
	}
}

func searchThreeToFaceUpExile() game.Search {
	return game.Search{
		Player: game.ControllerReference(),
		Amount: game.Fixed(3),
		Spec: game.SearchSpec{
			SourceZone:       zone.Library,
			Destination:      zone.Exile,
			FailToFindPolicy: game.SearchMustFindIfAvailable,
		},
	}
}
