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

const naturesRhythmOracleID = "0259f063-3e3f-4e07-9066-f748d4819829"
const naturesRhythmOracleText = "Search your library for a creature card with mana value X or less, put it onto the battlefield, then shuffle.\nHarmonize {X}{G}{G}{G}{G} (You may cast this card from your graveyard for its harmonize cost. You may tap a creature you control to reduce that cost by an amount of generic mana equal to its power. Then exile this spell.)"

var NaturesRhythm = cardset.Entry{
	OracleID: naturesRhythmOracleID,
	Name:     "Nature's Rhythm",
	New:      newNaturesRhythm,
	Verification: "mtg/rules/natures_rhythm_test.go: " +
		"TestNaturesRhythmBoundedTutor/Normal_cast; " +
		"TestNaturesRhythmBoundedTutor/Harmonize_cast; " +
		"printing 1397d904-c51d-451e-8505-7f3118acc1f6; " +
		"Scryfall rulings retrieved 2026-12-26: 0; " +
		"CR 2026-11-06 107.3a,g, 202.3e, 110.2a, 601.2b,f-h, 608.2c, " +
		"701.23a-b, 701.24a, 702.180a",
}

func newNaturesRhythm() *game.CardDef {
	return &game.CardDef{
		ColorIdentity: color.NewIdentity(color.Green),
		CardFace: game.CardFace{
			Name:       "Nature's Rhythm",
			ManaCost:   opt.Val(cost.Mana{cost.X, cost.G, cost.G}),
			Types:      []types.Card{types.Sorcery},
			Colors:     []color.Color{color.Green},
			OracleText: naturesRhythmOracleText,
			AlternativeCosts: []cost.Alternative{
				cost.HarmonizeAlternative(cost.Mana{cost.X, cost.G, cost.G, cost.G, cost.G}),
			},
			SpellAbility: opt.Val(game.Mode{Sequence: []game.Instruction{{
				Primitive: game.Search{
					Player: game.ControllerReference(),
					Spec: game.SearchSpec{
						SourceZone:  zone.Library,
						Destination: zone.Battlefield,
						Filter: game.Selection{
							RequiredTypes: []types.Card{types.Creature},
						},
						MaxManaValueFromX: true,
					},
					Amount: game.Fixed(1),
				},
			}}}.Ability()),
		},
	}
}
