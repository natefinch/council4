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

const dwellOnThePastOracleID = "08f361c5-bcb5-4a9b-9610-70609cdc047f"

var dwellOnThePastProgram = game.ProgramReference{ID: dwellOnThePastOracleID + "/spell/0", Version: "1"}

var DwellOnThePast = cardset.Entry{
	OracleID: dwellOnThePastOracleID,
	Name:     "Dwell on the Past",
	New:      newDwellOnThePast,
	Verification: "mtg/rules/dwell_on_the_past_test.go: " +
		"TestDwellOnThePastShufflesTargetedPlayersChosenGraveyardCards; printing " +
		"77ac905a-839b-4fb5-8c17-7fd6c2c0c492; Scryfall rulings retrieved " +
		"2026-12-03: empty; CR 2026-09-25 115.1a, 601.2c, 608.2b, 404.1-2, " +
		"701.24a,d",
	Programs: []cardprogram.Program{{Reference: dwellOnThePastProgram, Resolve: resolveDwellOnThePast}},
}

func newDwellOnThePast() *game.CardDef {
	const spellText = "Target player shuffles up to four target cards from their graveyard into their library."
	return &game.CardDef{
		ColorIdentity: color.NewIdentity(color.Green),
		CardFace: game.CardFace{
			Name:       "Dwell on the Past",
			ManaCost:   opt.Val(cost.Mana{cost.G}),
			Colors:     []color.Color{color.Green},
			Types:      []types.Card{types.Sorcery},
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
				Program: dwellOnThePastProgram,
			}.Ability()),
		},
	}
}

func resolveDwellOnThePast(ctx cardprogram.Context) error {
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
