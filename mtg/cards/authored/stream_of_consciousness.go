package authored

import (
	"github.com/natefinch/council4/mtg/cardprogram"
	"github.com/natefinch/council4/mtg/cards/cardset"
	"github.com/natefinch/council4/mtg/game"
	"github.com/natefinch/council4/mtg/game/color"
	"github.com/natefinch/council4/mtg/game/cost"
	"github.com/natefinch/council4/mtg/game/types"
	"github.com/natefinch/council4/mtg/game/zone"
	"github.com/natefinch/council4/opt"
)

const streamOfConsciousnessOracleID = "9013214f-c066-4a09-871f-e9f8396f38a4"

var streamOfConsciousnessProgram = game.ProgramReference{ID: streamOfConsciousnessOracleID + "/spell/0", Version: "1"}

var StreamOfConsciousness = cardset.Entry{
	OracleID: streamOfConsciousnessOracleID,
	Name:     "Stream of Consciousness",
	New:      newStreamOfConsciousness,
	Verification: "mtg/rules/stream_of_consciousness_test.go: " +
		"TestStreamOfConsciousnessMovesFourTargetedGraveyardCardsAndShufflesLibrary; " +
		"printing 4faef057-8734-442b-a213-c309c219cdee; Scryfall rulings retrieved " +
		"2026-12-03: 4 WotC rulings; CR 2026-09-25 115.1a, 404.1-2, 601.2c, " +
		"608.2b, 701.24a,d",
	Programs: []cardprogram.Program{{Reference: streamOfConsciousnessProgram, Resolve: resolveStreamOfConsciousness}},
}

func newStreamOfConsciousness() *game.CardDef {
	const spellText = "Target player shuffles up to four target cards from their graveyard into their library."
	return &game.CardDef{
		ColorIdentity: color.NewIdentity(color.Blue),
		CardFace: game.CardFace{
			Name:       "Stream of Consciousness",
			ManaCost:   opt.Val(cost.Mana{cost.O(1), cost.U}),
			Types:      []types.Card{types.Instant},
			Subtypes:   []types.Sub{types.Arcane},
			Colors:     []color.Color{color.Blue},
			OracleText: spellText,
			SpellAbility: opt.Val(game.Mode{
				Text: spellText,
				Targets: []game.TargetSpec{
					{MinTargets: 1, MaxTargets: 1, Constraint: "player", Allow: game.TargetAllowPlayer},
					{
						MaxTargets: 4, Constraint: "card from the targeted player's graveyard",
						Allow: game.TargetAllowCard, TargetZone: zone.Graveyard,
						GraveyardOfPreviousTargetPlayer: true,
					},
				},
				Program: streamOfConsciousnessProgram,
			}.Ability()),
		},
	}
}

func resolveStreamOfConsciousness(ctx cardprogram.Context) error {
	_, available, err := ctx.View().Player(game.TargetPlayerReference(0))
	if err != nil {
		return err
	}
	if !available {
		return nil
	}

	cardIndex := 0
	for _, target := range ctx.View().Targets() {
		if target.Kind != game.TargetCard {
			continue
		}
		if _, err := ctx.Execute(game.MoveCard{
			Card:     game.CardReference{Kind: game.CardReferenceTarget, TargetIndex: cardIndex},
			FromZone: zone.Graveyard, Destination: zone.Library,
		}); err != nil {
			return err
		}
		cardIndex++
	}
	_, err = ctx.Execute(game.ShuffleLibrary{Player: game.TargetPlayerReference(0)})
	return err
}
