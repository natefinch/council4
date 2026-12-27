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

const (
	memoryLeakOracleID    = "256d884f-5dea-4906-a53d-cf14d43e6bc8"
	neverHappenedOracleID = "ec4a1a8d-4071-40e9-812e-42c746180d99"
)

var (
	memoryLeakProgram    = game.ProgramReference{ID: memoryLeakOracleID + "/spell/0", Version: "1"}
	neverHappenedProgram = game.ProgramReference{
		ID: neverHappenedOracleID + "/spell/0", Version: "1",
	}
)

var MemoryLeak = cardset.Entry{
	OracleID: memoryLeakOracleID,
	Name:     "Memory Leak",
	New:      newMemoryLeak,
	Programs: []cardprogram.Program{{
		Reference: memoryLeakProgram,
		Resolve:   resolveOpponentNonlandExile,
	}},
	Verification: "mtg/rules/hand_graveyard_exile_test.go: " +
		"TestHandGraveyardExileSpells/Memory_Leak",
}

var NeverHappened = cardset.Entry{
	OracleID: neverHappenedOracleID,
	Name:     "Never Happened",
	New:      newNeverHappened,
	Programs: []cardprogram.Program{{
		Reference: neverHappenedProgram,
		Resolve:   resolveOpponentNonlandExile,
	}},
	Verification: "mtg/rules/hand_graveyard_exile_test.go: " +
		"TestHandGraveyardExileSpells/Never_Happened",
}

const handGraveyardExileText = "Target opponent reveals their hand. You choose a nonland card from that player's graveyard or hand and exile it."

func newMemoryLeak() *game.CardDef {
	oracleText := handGraveyardExileText + "\nCycling {1} ({1}, Discard this card: Draw a card.)"
	return handGraveyardExileCard("Memory Leak", oracleText, memoryLeakProgram, true)
}

func newNeverHappened() *game.CardDef {
	return handGraveyardExileCard("Never Happened", handGraveyardExileText, neverHappenedProgram, false)
}

func handGraveyardExileCard(name, oracleText string, program game.ProgramReference, cycling bool) *game.CardDef {
	def := &game.CardDef{
		ColorIdentity: color.NewIdentity(color.Black),
		CardFace: game.CardFace{
			Name:       name,
			ManaCost:   opt.Val(cost.Mana{cost.O(2), cost.B}),
			Types:      []types.Card{types.Sorcery},
			Colors:     []color.Color{color.Black},
			OracleText: oracleText,
			SpellAbility: opt.Val(game.Mode{
				Text: handGraveyardExileText,
				Targets: []game.TargetSpec{{
					MinTargets: 1, MaxTargets: 1,
					Constraint: "target opponent",
					Allow:      game.TargetAllowPlayer,
					Selection:  opt.Val(game.Selection{Player: game.PlayerOpponent}),
				}},
				Program: program,
			}.Ability()),
		},
	}
	if cycling {
		def.ActivatedAbilities = []game.ActivatedAbility{
			game.CyclingActivatedAbility(cost.Mana{cost.O(1)}),
		}
	}
	return def
}

func resolveOpponentNonlandExile(ctx cardprogram.Context) error {
	nonland := game.Selection{ExcludedTypes: []types.Card{types.Land}}
	revealed, err := ctx.RevealHand(cardprogram.HandReveal{
		Player:    game.TargetPlayerReference(0),
		Filter:    nonland,
		Graveyard: opt.Val(nonland),
		Max:       1,
	})
	if err != nil || len(revealed.Chosen) == 0 {
		return err
	}
	_, err = ctx.MoveCards(cardprogram.CardPlacement{
		Cards:       revealed.Chosen,
		Destination: zone.Exile,
	})
	return err
}
