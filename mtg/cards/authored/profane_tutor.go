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
	profaneTutorOracleID   = "27a1f42c-0b86-4609-9609-1fa9cab7e7c9"
	profaneTutorOracleText = "Suspend 2—{1}{B} (Rather than cast this card from your hand, pay {1}{B} and exile it with two time counters on it. At the beginning of your upkeep, remove a time counter. When the last is removed, you may cast it without paying its mana cost.)\nSearch your library for a card, put that card into your hand, then shuffle."
	profaneTutorSearchText = "Search your library for a card, put that card into your hand, then shuffle."
)

var ProfaneTutor = cardset.Entry{
	OracleID: profaneTutorOracleID,
	Name:     "Profane Tutor",
	New:      newProfaneTutor,
	Verification: "mtg/rules/profane_tutor_test.go: " +
		"TestProfaneTutorSuspendsAndFindsWithoutRevealing/Profane_Tutor",
}

func newProfaneTutor() *game.CardDef {
	return &game.CardDef{
		ColorIdentity: color.NewIdentity(color.Black),
		CardFace: game.CardFace{
			Name:       "Profane Tutor",
			Types:      []types.Card{types.Sorcery},
			Colors:     []color.Color{color.Black},
			OracleText: profaneTutorOracleText,
			SpellAbility: opt.Val(game.Mode{
				Text: profaneTutorSearchText,
				Sequence: []game.Instruction{{
					Primitive: game.Search{
						Player: game.ControllerReference(),
						Amount: game.Fixed(1),
						Spec: game.SearchSpec{
							SourceZone:       zone.Library,
							Destination:      zone.Hand,
							FailToFindPolicy: game.SearchMustFindIfAvailable,
						},
					},
				}},
			}.Ability()),
			StaticAbilities: []game.StaticAbility{{
				KeywordAbilities: []game.KeywordAbility{
					game.SuspendKeyword{
						Cost:         cost.Mana{cost.O(1), cost.B},
						TimeCounters: 2,
					},
				},
			}},
		},
	}
}
