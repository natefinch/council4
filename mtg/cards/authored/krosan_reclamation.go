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

const krosanReclamationOracleID = "e69252a6-8c27-4af9-8cbe-11eb416a6a46"

var krosanReclamationProgram = game.ProgramReference{ID: krosanReclamationOracleID + "/spell/0", Version: "1"}

var KrosanReclamation = cardset.Entry{
	OracleID: krosanReclamationOracleID,
	Name:     "Krosan Reclamation",
	New:      newKrosanReclamation,
	Verification: "mtg/rules/krosan_reclamation_test.go: " +
		"TestKrosanReclamationUsesManaAndFlashbackPaths; printing " +
		"5b3c5144-7e15-46c6-b819-d729ecb30bb1; Scryfall rulings retrieved " +
		"2026-12-03: six WotC rulings; CR 2026-11-06 115.1a, 400.1-3, " +
		"404.1-2, 601.2b,c,f-h, 608.2b, 701.24a,d, 702.34a",
	Programs: []cardprogram.Program{{Reference: krosanReclamationProgram, Resolve: resolveKrosanReclamation}},
}

const krosanReclamationSpellText = "Target player shuffles up to two target cards from their graveyard into their library."

func newKrosanReclamation() *game.CardDef {
	const oracleText = krosanReclamationSpellText + "\nFlashback {1}{G} (You may cast this card from your graveyard for its flashback cost. Then exile it.)"
	return &game.CardDef{
		ColorIdentity: color.NewIdentity(color.Green),
		CardFace: game.CardFace{
			Name:       "Krosan Reclamation",
			ManaCost:   opt.Val(cost.Mana{cost.O(1), cost.G}),
			Types:      []types.Card{types.Instant},
			Colors:     []color.Color{color.Green},
			OracleText: oracleText,
			StaticAbilities: []game.StaticAbility{{
				Text:             "Flashback {1}{G}",
				KeywordAbilities: []game.KeywordAbility{game.FlashbackKeyword{Cost: cost.Mana{cost.O(1), cost.G}}},
			}},
			SpellAbility: opt.Val(game.Mode{
				Text: krosanReclamationSpellText,
				Targets: []game.TargetSpec{
					{MinTargets: 1, MaxTargets: 1, Constraint: "player", Allow: game.TargetAllowPlayer},
					{
						MaxTargets: 2, Constraint: "card from the targeted player's graveyard",
						Allow: game.TargetAllowCard, TargetZone: zone.Graveyard,
						GraveyardOfPreviousTargetPlayer: true,
					},
				},
				Program: krosanReclamationProgram,
			}.Ability()),
		},
	}
}

func resolveKrosanReclamation(ctx cardprogram.Context) error {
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
