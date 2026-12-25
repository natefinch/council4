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
	echoOfEonsOracleID     = "23d3e5fe-3f82-44cf-91a1-6646a12a0255"
	timetwisterOracleID    = "c823e687-6311-4c99-974b-fd77d204141a"
	gamePlanOracleID       = "02746b0e-3ef9-46c0-9517-6c52c2905d0b"
	timeReversalOracleID   = "9a63f6fc-dcf8-4529-a598-ca3d511f29e2"
	shuffleDrawSpellText   = "Each player shuffles their hand and graveyard into their library, then draws seven cards."
	gamePlanEffectText     = shuffleDrawSpellText + " Exile Game Plan."
	timeReversalEffectText = shuffleDrawSpellText + " Exile Time Reversal."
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

var GamePlan = cardset.Entry{
	OracleID: gamePlanOracleID,
	Name:     "Game Plan",
	New:      newGamePlan,
	Verification: "mtg/rules/shuffle_hand_graveyard_draw_seven_test.go: " +
		"TestGamePlan/AssistCastAndResolution; printing bc068891-c251-4eee-b5ca-342d9df33bdc; " +
		"Scryfall rulings retrieved 2026-12-25: 4 WotC rulings; " +
		"CR 2026-09-25 307.1, 601.2f-h, 702.132a, 121.1-.2c, " +
		"400.1-3, 400.12, 401.2, 404.1, 608.2m,n, 701.24a,c,d",
}

var TimeReversal = cardset.Entry{
	OracleID: timeReversalOracleID,
	Name:     "Time Reversal",
	New:      newTimeReversal,
	Verification: "mtg/rules/shuffle_hand_graveyard_draw_seven_test.go: " +
		"TestTimeReversal/CastAndResolution; printing 2d6500a1-5aea-4b83-b4dc-560fe547590d; " +
		"Scryfall rulings retrieved 2026-12-25: 0 rulings; " +
		"CR 2026-09-25 307.1, 601.2f-h, 121.1-.2c, 400.1-3, 400.12, " +
		"401.2, 404.1, 608.2m,n, 701.24a,c,d",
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

func newGamePlan() *game.CardDef {
	oracleText := "Assist (Another player can pay up to {5} of this spell's cost.)\n" +
		gamePlanEffectText
	return newExilingShuffleDrawSeven(
		"Game Plan",
		cost.Mana{cost.O(5), cost.U},
		oracleText,
		gamePlanEffectText,
		true,
	)
}

func newTimeReversal() *game.CardDef {
	return newExilingShuffleDrawSeven(
		"Time Reversal",
		cost.Mana{cost.O(3), cost.U, cost.U},
		timeReversalEffectText,
		timeReversalEffectText,
		false,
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

func newExilingShuffleDrawSeven(
	name string,
	manaCost cost.Mana,
	oracleText string,
	effectText string,
	assist bool,
) *game.CardDef {
	face := game.CardFace{
		Name:       name,
		ManaCost:   opt.Val(manaCost),
		Types:      []types.Card{types.Sorcery},
		Colors:     []color.Color{color.Blue},
		OracleText: oracleText,
		SpellAbility: opt.Val(game.Mode{
			Text: effectText,
			Sequence: []game.Instruction{
				{Primitive: game.ShuffleGraveyardIntoLibrary{
					PlayerGroup: game.AllPlayersReference(),
					IncludeHand: true,
				}},
				{Primitive: game.Draw{
					PlayerGroup: game.AllPlayersReference(),
					Amount:      game.Fixed(7),
				}},
				{Primitive: game.MoveResolvingSpell{Destination: zone.Exile}},
			},
		}.Ability()),
	}
	if assist {
		face.StaticAbilities = []game.StaticAbility{game.AssistStaticBody}
	}

	return &game.CardDef{
		ColorIdentity: color.NewIdentity(color.Blue),
		CardFace:      face,
	}
}
