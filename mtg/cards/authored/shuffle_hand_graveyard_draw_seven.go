package authored

import (
	"github.com/natefinch/council4/mtg/cards/cardset"
	"github.com/natefinch/council4/mtg/game"
	"github.com/natefinch/council4/mtg/game/color"
	"github.com/natefinch/council4/mtg/game/cost"
	"github.com/natefinch/council4/mtg/game/types"
	"github.com/natefinch/council4/opt"
)

const (
	echoOfEonsOracleID   = "23d3e5fe-3f82-44cf-91a1-6646a12a0255"
	timetwisterOracleID  = "c823e687-6311-4c99-974b-fd77d204141a"
	shuffleDrawSpellText = "Each player shuffles their hand and graveyard into their library, then draws seven cards."
)

var EchoOfEons = cardset.Entry{
	OracleID: echoOfEonsOracleID,
	Name:     "Echo of Eons",
	New:      newEchoOfEons,
	Verification: "mtg/rules/shuffle_hand_graveyard_draw_seven_test.go: " +
		"TestEchoOfEons/FlashbackPath; printing ff590af2-2d6c-4f16-a9b8-1a6dab6e9ad5; " +
		"Scryfall rulings retrieved 2026-12-25: 7 WotC rulings; " +
		"CR 2026-09-25 121.1-.2c, 400.1-3, 400.12, 404.1, " +
		"601.2b,f-h, 701.24a,c,d, 702.34a",
}

var Timetwister = cardset.Entry{
	OracleID: timetwisterOracleID,
	Name:     "Timetwister",
	New:      newTimetwister,
	Verification: "mtg/rules/shuffle_hand_graveyard_draw_seven_test.go: " +
		"TestTimetwister/NormalCast; printing fbee1e10-0b8c-44ea-b0e5-44cdd0bfcd76; " +
		"Scryfall rulings retrieved 2026-12-25: 1 WotC ruling; " +
		"CR 2026-09-25 121.1-.2c, 400.1-3, 400.12, 404.1, 701.24a,c,d",
}

func newEchoOfEons() *game.CardDef {
	oracleText := shuffleDrawSpellText +
		"\nFlashback {2}{U} (You may cast this card from your graveyard for its flashback cost. Then exile it.)"
	return newShuffleHandGraveyardDrawSeven(
		"Echo of Eons",
		cost.Mana{cost.O(4), cost.U, cost.U},
		oracleText,
		cost.Mana{cost.O(2), cost.U},
	)
}

func newTimetwister() *game.CardDef {
	oracleText := shuffleDrawSpellText +
		" (Then put Timetwister into its owner's graveyard.)"
	return newShuffleHandGraveyardDrawSeven(
		"Timetwister",
		cost.Mana{cost.O(2), cost.U},
		oracleText,
		nil,
	)
}

func newShuffleHandGraveyardDrawSeven(
	name string,
	manaCost cost.Mana,
	oracleText string,
	flashbackCost cost.Mana,
) *game.CardDef {
	face := game.CardFace{
		Name:       name,
		ManaCost:   opt.Val(manaCost),
		Types:      []types.Card{types.Sorcery},
		Colors:     []color.Color{color.Blue},
		OracleText: oracleText,
		SpellAbility: opt.Val(game.Mode{
			Text: shuffleDrawSpellText,
			Sequence: []game.Instruction{
				{Primitive: game.ShuffleGraveyardIntoLibrary{
					PlayerGroup: game.AllPlayersReference(),
					IncludeHand: true,
				}},
				{Primitive: game.Draw{
					PlayerGroup: game.AllPlayersReference(),
					Amount:      game.Fixed(7),
				}},
			},
		}.Ability()),
	}
	if flashbackCost != nil {
		face.StaticAbilities = []game.StaticAbility{{
			Text:             "Flashback {2}{U}",
			KeywordAbilities: []game.KeywordAbility{game.FlashbackKeyword{Cost: flashbackCost}},
		}}
	}

	return &game.CardDef{
		ColorIdentity: color.NewIdentity(color.Blue),
		CardFace:      face,
	}
}
