package rules

import (
	"testing"

	"github.com/natefinch/council4/mtg/cardprogram"
	"github.com/natefinch/council4/mtg/cards"
	"github.com/natefinch/council4/mtg/game"
	"github.com/natefinch/council4/mtg/game/types"
	"github.com/natefinch/council4/mtg/game/zone"
)

// Source review: pinned Oracle corpus SHA-256
// 6da9ced0e19bd384771ab8f14051cc45a8dc90302082b875fa6e039d2399a1b4.
// Dark Tutelage, Oracle 0c6ce7c9-316b-4171-a8fa-ca26af1eecb7, printing
// 9ec3dd9f-3969-4fd7-97f7-e9868eb19a64, {2}{B} Enchantment: "At the beginning
// of your upkeep, reveal the top card of your library and put that card into
// your hand. You lose life equal to its mana value." Its three Scryfall rulings
// (https://api.scryfall.com/cards/9ec3dd9f-3969-4fd7-97f7-e9868eb19a64/rulings,
// 2010-08-15) specify printed mana symbols, X=0, and no symbols=0.
//
// Source review: Dark Confidant, Oracle 2068185c-1b50-47d0-aa3f-bf505d199428,
// printing 2520ab23-a068-4462-b261-2754409b4108, {1}{B}, 2/1 Creature — Human
// Wizard. Oracle: "At the beginning of your upkeep, reveal the top card of
// your library and put that card into your hand. You lose life equal to its
// mana value." Its two Scryfall rulings
// (https://api.scryfall.com/cards/2520ab23-a068-4462-b261-2754409b4108/rulings,
// 2020-08-07 and 2025-06-06) specify X=0 for a library card.
//
// Source review: Darkstar Augur, Oracle 67d2a021-a042-4e5f-b6e4-39cb35514794,
// printing 1c603751-1e2b-4c8e-a8d2-5c0876e7254f, {2}{B}, 2/3 Creature — Bat
// Warlock. Exact Oracle:
// "Offspring {B} (You may pay an additional {B} as you cast this spell. If you
// do, when this creature enters, create a 1/1 token copy of it.)"
// "Flying"
// "At the beginning of your upkeep, reveal the top card of your library and
// put that card into your hand. You lose life equal to its mana value." Its
// ten Scryfall rulings
// (https://api.scryfall.com/cards/1c603751-1e2b-4c8e-a8d2-5c0876e7254f/rulings,
// 2024-07-26) include X=0 for library cards and clarify offspring's copy and
// cast behavior.
//
// The official rules copy at .cardwork/MagicCompRules-20260925.pdf (effective
// 2026-09-25) was read at 119.3, 202.3d-e, 400.7, 503.1a, 603.2b, 608.2c,
// 701.20a-b, and 709.4b: the ability reveals, moves the card to hand, then
// causes life loss in that order; a split card in the library has the combined
// mana value. This test exercises that common upkeep line, not card support.

const upkeepRevealManaValueProbeText = "At the beginning of your upkeep, reveal the top card of your library and put that card into your hand. You lose life equal to its mana value."

var upkeepRevealManaValueProbeReference = game.ProgramReference{
	ID:      "test/upkeep-reveal-mana-value-gap",
	Version: "1",
}

func upkeepRevealManaValueProbeProgram(observedManaValue *int) cardprogram.Program {
	return cardprogram.Program{
		Reference: upkeepRevealManaValueProbeReference,
		Resolve: func(ctx cardprogram.Context) error {
			revealed, err := ctx.Execute(game.Reveal{
				Player: game.ControllerReference(), Amount: game.Fixed(1), PublishLinked: "revealed",
			})
			if err != nil || len(revealed.Cards) == 0 {
				return err
			}
			*observedManaValue = revealed.Cards[0].Info.ManaValue
			if _, err := ctx.MoveCards(cardprogram.CardPlacement{
				Cards: revealed.Cards, Destination: zone.Hand,
			}); err != nil {
				return err
			}
			_, err = ctx.Execute(game.LoseLife{
				Player: game.ControllerReference(), Amount: game.Fixed(*observedManaValue),
			})
			return err
		},
	}
}

func upkeepRevealManaValueProbeSource(name string) *game.CardDef {
	cardType := types.Creature
	if name == "Dark Tutelage" {
		cardType = types.Enchantment
	}
	return &game.CardDef{CardFace: game.CardFace{
		Name:  name,
		Types: []types.Card{cardType},
		TriggeredAbilities: []game.TriggeredAbility{{
			Text: upkeepRevealManaValueProbeText,
			Trigger: game.TriggerCondition{
				Type: game.TriggerAt,
				Pattern: game.TriggerPattern{
					Event: game.EventBeginningOfStep, Controller: game.TriggerControllerYou, Step: game.StepUpkeep,
				},
			},
			Content: game.Mode{
				Text: upkeepRevealManaValueProbeText, Program: upkeepRevealManaValueProbeReference,
			}.Ability(),
		}},
	}}
}

func TestUpkeepRevealLifeLossUsesCombinedSplitCardManaValue(t *testing.T) {
	splitCard := cards.NewDefaultRegistry().Lookup("Assault")
	if splitCard == nil {
		t.Fatal("registered Assault // Battery definition is missing")
	}
	if !splitCard.Alternate.Exists || splitCard.ManaValue() != 1 || splitCard.Alternate.Val.ManaValue() != 4 {
		t.Fatalf("Assault // Battery faces changed: front=%d alternate=%v", splitCard.ManaValue(), splitCard.Alternate)
	}

	for _, name := range []string{"Dark Tutelage", "Dark Confidant", "Darkstar Augur"} {
		t.Run(name, func(t *testing.T) {
			observedManaValue := -1
			programs, err := cardprogram.NewCatalog([]cardprogram.Program{
				upkeepRevealManaValueProbeProgram(&observedManaValue),
			})
			if err != nil {
				t.Fatal(err)
			}
			engine := NewEngineWithPrograms(nil, programs)
			g := game.NewGame([game.NumPlayers]game.PlayerConfig{})
			source := addCombatPermanent(g, game.Player1, upkeepRevealManaValueProbeSource(name))
			revealedCard := addCardToLibrary(g, game.Player1, splitCard)

			beginUpkeep(engine, g, game.Player1, simPassPolicies())
			trigger, ok := g.Stack.Peek()
			if !ok || trigger.Kind != game.StackTriggeredAbility || trigger.SourceID != source.ObjectID {
				t.Fatal("the card's upkeep ability did not trigger")
			}
			engine.resolveTopOfStack(g, &TurnLog{})

			if !g.Players[game.Player1].Hand.Contains(revealedCard) ||
				g.Players[game.Player1].Library.Contains(revealedCard) {
				t.Fatal("the revealed split card was not moved to hand")
			}
			const wantManaValue = 5 // CR 709.4b: {R} plus {3}{G}.
			if got := 40 - g.Players[game.Player1].Life; got != wantManaValue {
				t.Fatalf("life lost %d using FoundCard.Info.ManaValue=%d; want combined mana value %d",
					got, observedManaValue, wantManaValue)
			}
		})
	}
}

func TestUpkeepRevealLifeLossUsesAdventureCardManaValue(t *testing.T) {
	card := cards.NewDefaultRegistry().Lookup("Rimrock Knight")
	if card == nil || card.Layout != game.LayoutAdventure || !card.Alternate.Exists {
		t.Fatal("registered Rimrock Knight adventure definition is missing")
	}
	observed := -1
	programs, err := cardprogram.NewCatalog([]cardprogram.Program{upkeepRevealManaValueProbeProgram(&observed)})
	if err != nil {
		t.Fatal(err)
	}
	engine := NewEngineWithPrograms(nil, programs)
	g := game.NewGame([game.NumPlayers]game.PlayerConfig{})
	addCombatPermanent(g, game.Player1, upkeepRevealManaValueProbeSource("Dark Confidant"))
	cardID := addCardToLibrary(g, game.Player1, card)

	beginUpkeep(engine, g, game.Player1, simPassPolicies())
	engine.resolveTopOfStack(g, &TurnLog{})
	if !g.Players[game.Player1].Hand.Contains(cardID) || observed != 2 || g.Players[game.Player1].Life != 38 {
		t.Fatalf("adventure card in hand = %v, mana value = %d, life = %d; want true, 2, 38",
			g.Players[game.Player1].Hand.Contains(cardID), observed, g.Players[game.Player1].Life)
	}
}
