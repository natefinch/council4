package authored

import (
	"github.com/natefinch/council4/mtg/cardprogram"
	"github.com/natefinch/council4/mtg/cards/cardset"
	"github.com/natefinch/council4/mtg/game"
	"github.com/natefinch/council4/mtg/game/color"
	"github.com/natefinch/council4/mtg/game/cost"
	"github.com/natefinch/council4/mtg/game/mana"
	"github.com/natefinch/council4/mtg/game/types"
	"github.com/natefinch/council4/mtg/game/zone"
	"github.com/natefinch/council4/opt"
)

const (
	covetousUrgeOracleID     = "6f52008f-3365-4cf9-9cae-8e761d657902"
	psychicIntrusionOracleID = "fdb10291-b5e0-4da8-a103-8e7ac7f8177b"
	handGraveyardCastText    = "Target opponent reveals their hand. You choose a nonland card from that player's graveyard or hand and exile it. You may cast that card for as long as it remains exiled, and you may spend mana as though it were mana of any color to cast that spell."
)

var (
	covetousUrgeProgram     = game.ProgramReference{ID: covetousUrgeOracleID + "/spell/0", Version: "1"}
	psychicIntrusionProgram = game.ProgramReference{
		ID: psychicIntrusionOracleID + "/spell/0", Version: "1",
	}
)

var CovetousUrge = cardset.Entry{
	OracleID: covetousUrgeOracleID,
	Name:     "Covetous Urge",
	New:      newCovetousUrge,
	Programs: []cardprogram.Program{{
		Reference: covetousUrgeProgram,
		Resolve:   resolveHandGraveyardCastPermission,
	}},
	Verification: "mtg/rules/hand_graveyard_cast_permission_test.go: " +
		"TestHandGraveyardExileSpellsGrantAnyColorCasting/Covetous_Urge",
}

var PsychicIntrusion = cardset.Entry{
	OracleID: psychicIntrusionOracleID,
	Name:     "Psychic Intrusion",
	New:      newPsychicIntrusion,
	Programs: []cardprogram.Program{{
		Reference: psychicIntrusionProgram,
		Resolve:   resolveHandGraveyardCastPermission,
	}},
	Verification: "mtg/rules/hand_graveyard_cast_permission_test.go: " +
		"TestHandGraveyardExileSpellsGrantAnyColorCasting/Psychic_Intrusion",
}

func newCovetousUrge() *game.CardDef {
	hybridUB := cost.HybridMana(mana.U, mana.B)
	return handGraveyardCastCard("Covetous Urge", cost.Mana{
		hybridUB, hybridUB, hybridUB, hybridUB,
	}, covetousUrgeProgram)
}

func newPsychicIntrusion() *game.CardDef {
	return handGraveyardCastCard("Psychic Intrusion", cost.Mana{cost.O(3), cost.U, cost.B}, psychicIntrusionProgram)
}

func handGraveyardCastCard(name string, manaCost cost.Mana, program game.ProgramReference) *game.CardDef {
	return &game.CardDef{
		ColorIdentity: color.NewIdentity(color.Black, color.Blue),
		CardFace: game.CardFace{
			Name: name, ManaCost: opt.Val(manaCost), Types: []types.Card{types.Sorcery},
			Colors: []color.Color{color.Black, color.Blue}, OracleText: handGraveyardCastText,
			SpellAbility: opt.Val(game.Mode{
				Text: handGraveyardCastText,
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
}

func resolveHandGraveyardCastPermission(ctx cardprogram.Context) error {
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
	exiled, err := ctx.MoveCards(cardprogram.CardPlacement{
		Cards: revealed.Chosen, Destination: zone.Exile,
	})
	if err != nil {
		return err
	}
	for _, card := range exiled {
		if card.Zone != zone.Exile {
			continue
		}
		_, err := ctx.Execute(game.ApplyRule{
			RuleEffects: []game.RuleEffect{{
				Kind:           game.RuleEffectCastFromZone,
				AffectedPlayer: game.PlayerYou,
				Duration:       game.DurationPermanent,
				CastFromZone:   zone.Exile,
				AffectedCardID: card.Identity.CardID,
				SpendAnyMana:   game.ManaSpendAsAnyColor,
			}},
			Duration: game.DurationPermanent,
		})
		if err != nil {
			return err
		}
	}
	return nil
}
