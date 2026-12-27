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

const graveyardCreatureShuffleText = "Shuffle any number of target creature cards from your graveyard into your library."

var (
	renewingTouchProgram = game.ProgramReference{
		ID: "1bd5fd97-f898-4e17-9e8f-5fa93b9eef71/spell/0", Version: "1",
	}
	pipersMelodyProgram = game.ProgramReference{
		ID: "1ed80dd0-0980-4830-aad2-5b78ca373098/spell/0", Version: "1",
	}
)

var RenewingTouch = cardset.Entry{
	OracleID: "1bd5fd97-f898-4e17-9e8f-5fa93b9eef71",
	Name:     "Renewing Touch",
	New:      newRenewingTouch,
	Programs: []cardprogram.Program{{Reference: renewingTouchProgram, Resolve: resolveGraveyardCreatureShuffle}},
	Verification: "mtg/rules/graveyard_creature_shuffle_test.go: " +
		"TestGraveyardCreatureShuffle/Renewing_Touch; printing " +
		"6b038fbf-d8cc-48c2-a2b6-893c4b5c5f05; Scryfall rulings retrieved " +
		"2026-12-27: empty; CR 2026-11-06 307.1, 601.2c,f-h, 115.1a,2-3,6, 608.2b-c, " +
		"400.2-3, 400.7, 701.24a,c-d",
}

var PipersMelody = cardset.Entry{
	OracleID: "1ed80dd0-0980-4830-aad2-5b78ca373098",
	Name:     "Piper's Melody",
	New:      newPipersMelody,
	Programs: []cardprogram.Program{{Reference: pipersMelodyProgram, Resolve: resolveGraveyardCreatureShuffle}},
	Verification: "mtg/rules/graveyard_creature_shuffle_test.go: " +
		"TestGraveyardCreatureShuffle/Piper's_Melody; printing " +
		"642ea1f9-49f0-4e0d-8122-c3a305c149e9; Scryfall rulings retrieved " +
		"2026-12-27: empty; CR 2026-11-06 307.1, 601.2c,f-h, 115.1a,2-3,6, 608.2b-c, " +
		"400.2-3, 400.7, 701.24a,c-d",
}

func graveyardCreatureTargets() []game.TargetSpec {
	return []game.TargetSpec{{
		MinTargets: 0,
		MaxTargets: 99,
		Constraint: "creature card from your graveyard",
		Allow:      game.TargetAllowCard,
		Selection: opt.Val(game.Selection{
			RequiredTypes: []types.Card{types.Creature},
			Controller:    game.ControllerYou,
		}),
		TargetZone: zone.Graveyard,
	}}
}

func newRenewingTouch() *game.CardDef {
	return newGraveyardCreatureShuffleCard("Renewing Touch", renewingTouchProgram)
}

func newPipersMelody() *game.CardDef {
	return newGraveyardCreatureShuffleCard("Piper's Melody", pipersMelodyProgram)
}

func newGraveyardCreatureShuffleCard(name string, program game.ProgramReference) *game.CardDef {
	return &game.CardDef{
		ColorIdentity: color.NewIdentity(color.Green),
		CardFace: game.CardFace{
			Name:       name,
			OracleText: graveyardCreatureShuffleText,
			ManaCost:   opt.Val(cost.Mana{cost.G}),
			Types:      []types.Card{types.Sorcery},
			Colors:     []color.Color{color.Green},
			SpellAbility: opt.Val(game.Mode{
				Text:    graveyardCreatureShuffleText,
				Program: program,
				Targets: graveyardCreatureTargets(),
			}.Ability()),
		},
	}
}

func resolveGraveyardCreatureShuffle(ctx cardprogram.Context) error {
	cardIndex := 0
	for _, target := range ctx.View().Targets() {
		if target.Kind != game.TargetCard {
			continue
		}
		if _, err := ctx.Execute(game.MoveCard{
			Card:        game.CardReference{Kind: game.CardReferenceTarget, TargetIndex: cardIndex},
			FromZone:    zone.Graveyard,
			Destination: zone.Library,
		}); err != nil {
			return err
		}
		cardIndex++
	}
	_, err := ctx.Execute(game.ShuffleLibrary{Player: game.ControllerReference()})
	return err
}
