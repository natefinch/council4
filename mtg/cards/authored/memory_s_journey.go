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

const memorySJourneyOracleID = "75e9ac31-5993-4039-93b2-9380ced2499a"

var memorySJourneyProgram = game.ProgramReference{ID: memorySJourneyOracleID + "/spell/0", Version: "1"}

var MemorySJourney = cardset.Entry{
	OracleID: memorySJourneyOracleID,
	Name:     "Memory's Journey",
	New:      newMemorySJourney,
	Verification: "mtg/rules/memory_s_journey_test.go: " +
		"TestMemorySJourneyUsesManaAndFlashbackPaths; printing " +
		"265aaa73-1a1e-4282-a860-f7c422f21db3; Scryfall rulings retrieved " +
		"2026-12-03: 11 WotC rulings; CR 2026-09-25 115.1a, 400.1-3, " +
		"404.1-2, 601.2b,c,f-h, 608.2b, 701.24a,d, 702.34a",
	Programs: []cardprogram.Program{{Reference: memorySJourneyProgram, Resolve: resolveMemorySJourney}},
}

const memorySJourneySpellText = "Target player shuffles up to three target cards from their graveyard into their library."

func newMemorySJourney() *game.CardDef {
	const oracleText = memorySJourneySpellText + "\nFlashback {G} (You may cast this card from your graveyard for its flashback cost. Then exile it.)"
	return &game.CardDef{
		ColorIdentity: color.NewIdentity(color.Green, color.Blue),
		CardFace: game.CardFace{
			Name:       "Memory's Journey",
			ManaCost:   opt.Val(cost.Mana{cost.O(1), cost.U}),
			Types:      []types.Card{types.Instant},
			Colors:     []color.Color{color.Blue},
			OracleText: oracleText,
			StaticAbilities: []game.StaticAbility{{
				Text:             "Flashback {G}",
				KeywordAbilities: []game.KeywordAbility{game.FlashbackKeyword{Cost: cost.Mana{cost.G}}},
			}},
			SpellAbility: opt.Val(game.Mode{
				Text: memorySJourneySpellText,
				Targets: []game.TargetSpec{
					{MinTargets: 1, MaxTargets: 1, Constraint: "player", Allow: game.TargetAllowPlayer},
					{
						MaxTargets: 3, Constraint: "card from the targeted player's graveyard",
						Allow: game.TargetAllowCard, TargetZone: zone.Graveyard,
						GraveyardOfPreviousTargetPlayer: true,
					},
				},
				Program: memorySJourneyProgram,
			}.Ability()),
		},
	}
}

func resolveMemorySJourney(ctx cardprogram.Context) error {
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
