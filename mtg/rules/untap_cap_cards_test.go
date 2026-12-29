package rules

import (
	"fmt"
	"testing"

	"github.com/natefinch/council4/mtg/game"
	"github.com/natefinch/council4/mtg/game/action"
	"github.com/natefinch/council4/mtg/game/color"
	"github.com/natefinch/council4/mtg/game/cost"
	"github.com/natefinch/council4/mtg/game/mana"
	"github.com/natefinch/council4/mtg/game/types"
	"github.com/natefinch/council4/opt"
)

// Source review: Oracle text and identities below were read from the pinned
// corpus with SHA-256
// 6da9ced0e19bd384771ab8f14051cc45a8dc90302082b875fa6e039d2399a1b4 and
// verified against the current Scryfall printing records fetched 2026-12-29.
//
// Imi Statue — Oracle ID 1201520a-d76a-4c8a-be5c-ff37ffd2c024, printing
// 91c33332-8a72-4b81-a8e9-a73aaac6013c, {3}, Artifact: “Players can't untap
// more than one artifact during their untap steps.”
// Printing: https://api.scryfall.com/cards/91c33332-8a72-4b81-a8e9-a73aaac6013c
// Rulings: https://api.scryfall.com/cards/91c33332-8a72-4b81-a8e9-a73aaac6013c/rulings
// fetched 2026-12-29; no rulings returned.
//
// Damping Field — Oracle ID 6b2184ce-d6b1-411e-80ac-05a6e5993a39, printing
// 12ab9836-bc90-4d92-a86d-b8e1b7671aa7, {2}{W}, Enchantment: same Oracle
// text as Imi Statue.
// Printing: https://api.scryfall.com/cards/12ab9836-bc90-4d92-a86d-b8e1b7671aa7
// WotC rulings fetched 2026-12-29:
// 2004-10-04: “Artifact creatures are artifacts. They are affected so only one
// may untap.”
// 2004-10-04: “Damping Field does not prevent artifacts being untapped by
// spells or abilities at other times.”
// Rulings: https://api.scryfall.com/cards/12ab9836-bc90-4d92-a86d-b8e1b7671aa7/rulings
//
// Smoke — Oracle ID 8aa97d25-cd51-4ceb-b7eb-af64f0914a8c, printing
// 109bea85-a991-46be-b502-0984160090a8, {R}{R}, Enchantment: “Players can't
// untap more than one creature during their untap steps.”
// Printing: https://api.scryfall.com/cards/109bea85-a991-46be-b502-0984160090a8
// WotC ruling fetched 2026-12-29, 2004-10-04: “Animated lands are affected by
// this spell. If on the battlefield with an effect that limits the number of
// land you untap, untapping an animated land will count as the one creature and
// the one land you can untap... thereby limiting you to one thing to be
// untapped.”
// Rulings: https://api.scryfall.com/cards/109bea85-a991-46be-b502-0984160090a8/rulings
//
// Stoic Angel — Oracle ID b50c865b-705f-489e-9ffc-ba8060ba262f, printing
// 37fd303a-0a51-4931-9735-704ce8179a98, {1}{G}{W}{U}, Creature — Angel, 3/4:
// “Flying, vigilance / Players can't untap more than one creature during
// their untap steps.”
// Printing: https://api.scryfall.com/cards/37fd303a-0a51-4931-9735-704ce8179a98
// WotC rulings fetched 2026-12-29:
// 2017-03-14: “If multiple Stoic Angels are on the battlefield, their effects
// are redundant. Each player will still be able to untap no more than one
// creature during their untap step.”
// 2017-03-14: “Noncreature permanents will untap as normal during their
// controllers’ untap steps.”
// Rulings: https://api.scryfall.com/cards/37fd303a-0a51-4931-9735-704ce8179a98/rulings
//
// Current official Wizards Comprehensive Rules, effective November 6, 2026,
// linked from https://magic.wizards.com/en/rules:
// https://media.wizards.com/2026/downloads/MagicCompRules%2020261106.txt
// Read 502.3-4 (the active player determines which permanents to untap, then
// untaps them simultaneously; effects can keep permanents from untapping; no
// priority during the step), 604.1-2 and 611.1, 611.3a-b (static abilities
// continuously affect the game while active), and 701.26a-b (tap/untap only
// changes tapped permanents). These cards create ongoing rules effects that
// cap the matching type during each player's untap step, not general untap
// prohibitions at other times. These unregistered Engine fixtures reproduce
// the four retained handoff plays after wiring them to RuleEffectUntapLimit.
func TestUntapCapCardsThroughEngine(t *testing.T) {
	type manaDeposit struct {
		color  mana.Color
		amount int
	}
	tests := []struct {
		name         string
		def          *game.CardDef
		affectedType types.Card
		payment      []manaDeposit
	}{
		{
			name:         "Imi Statue",
			def:          &game.CardDef{CardFace: game.CardFace{Name: "Imi Statue", Types: []types.Card{types.Artifact}, ManaCost: opt.Val(cost.Mana{cost.O(3)}), OracleText: "Players can't untap more than one artifact during their untap steps."}},
			affectedType: types.Artifact,
			payment:      []manaDeposit{{mana.C, 3}},
		},
		{
			name: "Damping Field",
			def: &game.CardDef{
				ColorIdentity: color.NewIdentity(color.White),
				CardFace: game.CardFace{
					Name: "Damping Field", Types: []types.Card{types.Enchantment},
					Colors: []color.Color{color.White}, ManaCost: opt.Val(cost.Mana{cost.O(2), cost.W}),
					OracleText: "Players can't untap more than one artifact during their untap steps.",
				},
			},
			affectedType: types.Artifact,
			payment:      []manaDeposit{{mana.C, 2}, {mana.W, 1}},
		},
		{
			name: "Smoke",
			def: &game.CardDef{
				ColorIdentity: color.NewIdentity(color.Red),
				CardFace: game.CardFace{
					Name: "Smoke", Types: []types.Card{types.Enchantment},
					Colors: []color.Color{color.Red}, ManaCost: opt.Val(cost.Mana{cost.R, cost.R}),
					OracleText: "Players can't untap more than one creature during their untap steps.",
				},
			},
			affectedType: types.Creature,
			payment:      []manaDeposit{{mana.R, 2}},
		},
		{
			name: "Stoic Angel",
			def: &game.CardDef{
				ColorIdentity: color.NewIdentity(color.Green, color.White, color.Blue),
				CardFace: game.CardFace{
					Name: "Stoic Angel", Types: []types.Card{types.Creature}, Subtypes: []types.Sub{types.Angel},
					Colors:   []color.Color{color.Green, color.White, color.Blue},
					ManaCost: opt.Val(cost.Mana{cost.O(1), cost.G, cost.W, cost.U}),
					Power:    opt.Val(game.PT{Value: 3}), Toughness: opt.Val(game.PT{Value: 4}),
					OracleText:      "Flying, vigilance\nPlayers can't untap more than one creature during their untap steps.",
					StaticAbilities: []game.StaticAbility{game.FlyingStaticBody, game.VigilanceStaticBody},
				},
			},
			affectedType: types.Creature,
			payment:      []manaDeposit{{mana.C, 1}, {mana.G, 1}, {mana.W, 1}, {mana.U, 1}},
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			g := game.NewGame([game.NumPlayers]game.PlayerConfig{})
			engine := NewEngine(nil)
			setMainPhasePriority(g, game.Player2)
			tc.def.StaticAbilities = append(tc.def.StaticAbilities, game.StaticAbility{
				RuleEffects: []game.RuleEffect{{Kind: game.RuleEffectUntapLimit, UntapLimit: 1, PermanentTypes: []types.Card{tc.affectedType}}},
			})
			cardID := addCardToHand(g, game.Player2, tc.def)
			for _, deposit := range tc.payment {
				g.Players[game.Player2].ManaPool.Add(deposit.color, deposit.amount)
			}

			cast := action.CastSpell(cardID, nil, 0, nil)
			if !containsAction(engine.legalActions(g, game.Player2), cast) ||
				!engine.applyAction(g, game.Player2, cast) {
				t.Fatalf("%s could not be cast for its printed cost", tc.name)
			}
			if remaining := g.Players[game.Player2].ManaPool.Total(); remaining != 0 {
				t.Fatalf("%s left %d mana unspent after paying its printed cost", tc.name, remaining)
			}
			engine.resolveTopOfStack(g, &TurnLog{})
			if _, ok := findPermanentByCardID(g, cardID); !ok {
				t.Fatalf("%s did not resolve onto the battlefield", tc.name)
			}

			var candidates []*game.Permanent
			for i := range 2 {
				permanent := addCombatPermanent(g, game.Player1, &game.CardDef{CardFace: game.CardFace{
					Name:  fmt.Sprintf("Tapped %s %d", tc.affectedType, i+1),
					Types: []types.Card{tc.affectedType},
				}})
				permanent.Tapped = true
				candidates = append(candidates, permanent)
			}
			g.Turn.ActivePlayer = game.Player1
			g.Turn.PriorityPlayer = game.Player1
			addCardToLibrary(g, game.Player1, &game.CardDef{CardFace: game.CardFace{Name: "Draw step card"}})
			engine.runBeginningPhase(g, [game.NumPlayers]PlayerAgent{}, &TurnLog{})

			untapped := 0
			for _, permanent := range candidates {
				if !permanent.Tapped {
					untapped++
				}
			}
			if untapped != 1 {
				t.Fatalf("%s: want one %s to untap during the player's untap step, but the Engine untapped %d",
					tc.name, tc.affectedType, untapped)
			}
		})
	}
}
