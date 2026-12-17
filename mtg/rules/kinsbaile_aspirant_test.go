package rules

import (
	"slices"
	"testing"

	"github.com/natefinch/council4/mtg/cards"
	"github.com/natefinch/council4/mtg/cards/authored"
	"github.com/natefinch/council4/mtg/game"
	"github.com/natefinch/council4/mtg/game/action"
	"github.com/natefinch/council4/mtg/game/id"
	"github.com/natefinch/council4/mtg/game/mana"
	"github.com/natefinch/council4/mtg/game/types"
)

// Source review: Kinsbaile Aspirant, Oracle ID
// 845d80ee-1cd5-437a-90a5-40dcc657d3aa; printing revision
// 56dfdab1-ea3f-4663-a855-a9e72505f85e; pinned Oracle text:
// “As an additional cost to cast this spell, behold a Kithkin or pay {2}.
// (To behold a Kithkin, choose a Kithkin you control or reveal a Kithkin card
// from your hand.) Whenever another creature you control enters, this creature
// gets +1/+1 until end of turn.”
// Rulings: https://api.scryfall.com/cards/56dfdab1-ea3f-4663-a855-a9e72505f85e/rulings
// retrieved 2026-12-04 (3 entries dated 2025-11-17): a subtype card must
// actually have that subtype; a card revealed to pay a spell cost stays
// revealed until the spell leaves the stack; an already-revealed card may be
// revealed again to pay another cost.
// Official CR, effective 2026-09-25 (matches testdata/card-preservation/corpus.json):
// https://media.wizards.com/2026/downloads/MagicCompRules%2020260925.txt
// Read 118.8a-d and 601.2b/f-h (additional-cost choice, locked total cost,
// mana abilities before payment, and payment); 701.4a-b and 701.20a-c (Behold
// selects a matching hand card or controlled permanent, checks its quality at
// selection, and a cost reveal leaves the card in its zone); 603.6a-b (ETB
// triggers check existing permanents and newcomers); 611.2a and 514.2
// (until-end-of-turn effect duration and cleanup expiration).
func TestKinsbaileAspirantBeholdsOrPaysAndGrowsWhenAnotherCreatureEnters(t *testing.T) {
	registry := cards.NewDefaultRegistry()
	def, err := registry.LookupOracleID(authored.KinsbaileAspirant.OracleID)
	if err != nil || def.Name != "Kinsbaile Aspirant" {
		t.Fatalf("exact Kinsbaile Aspirant lookup = %v, %v", def, err)
	}

	for _, branch := range []string{"permanent", "reveal", "mana"} {
		t.Run(branch, func(t *testing.T) {
			g := mainPhaseGame(game.Player1)
			engine := NewEngineWithPrograms(nil, registry.Programs())
			payer := g.Players[game.Player1]

			var chosenKithkin *game.Permanent
			var revealedKithkin id.ID
			switch branch {
			case "permanent":
				chosenKithkin = addCombatPermanent(g, game.Player1, kinsbaileAspirantKithkin("Controlled Kithkin"))
			case "reveal":
				revealedKithkin = addCardToHand(g, game.Player1, kinsbaileAspirantKithkin("Hand Kithkin"))
			case "mana":
				payer.ManaPool.Add(mana.C, 2)
			}
			payer.ManaPool.Add(mana.W, 1)

			card := addCardToHand(g, game.Player1, def)
			cast := action.CastSpell(card, nil, 0, nil)
			if !actionsContain(engine.legalActions(g, game.Player1), cast) {
				t.Fatalf("cast was not offered for the %s cost branch", branch)
			}
			if !engine.applyAction(g, game.Player1, cast) {
				t.Fatalf("Kinsbaile Aspirant could not pay the %s additional cost", branch)
			}
			spell, ok := g.Stack.Peek()
			wantMana := 1
			if branch == "mana" {
				wantMana += 2
			}
			if !ok || spell.Kind != game.StackSpell || spell.ManaSpentToCast != wantMana {
				t.Fatalf("cast stack object = %+v, want spell with %d mana spent", spell, wantMana)
			}

			switch branch {
			case "permanent":
				if !slices.Contains(spell.AdditionalCostsPaid, "Choose a Kithkin you control") {
					t.Fatalf("paid costs = %v, want the controlled-Kithkin choice", spell.AdditionalCostsPaid)
				}
				if _, exists := permanentByObjectID(g, chosenKithkin.ObjectID); !exists || chosenKithkin.Tapped {
					t.Fatal("beholding changed or moved the chosen Kithkin")
				}
				if countEventsOfKind(g.Events, game.EventCardRevealed) != 0 {
					t.Fatal("choosing a Kithkin permanent revealed a card")
				}
			case "reveal":
				if !payer.Hand.Contains(revealedKithkin) {
					t.Fatal("revealing a Kithkin card moved it out of the hand")
				}
				foundReveal := false
				for _, event := range g.Events {
					if event.Kind == game.EventCardRevealed && event.CardID == revealedKithkin {
						foundReveal = true
						break
					}
				}
				if !foundReveal {
					t.Fatal("the qualifying Kithkin card was not revealed to pay the cost")
				}
			case "mana":
				if payer.ManaPool.Total() != 0 {
					t.Fatalf("mana pool after paying {W}{2} = %d, want 0", payer.ManaPool.Total())
				}
			}

			engine.resolveTopOfStack(g, &TurnLog{})
			aspirant := permanentForCard(g, card)
			if aspirant == nil || effectivePower(g, aspirant) != 2 {
				t.Fatal("Kinsbaile Aspirant did not resolve as its printed 2-power creature")
			}
			if got, valid := effectiveToughness(g, aspirant); !valid || got != 1 {
				t.Fatalf("Kinsbaile Aspirant toughness = %d (valid=%t), want 1", got, valid)
			}
			if engine.putTriggeredAbilitiesOnStack(g) {
				t.Fatal("Kinsbaile Aspirant triggered for itself entering")
			}

			if _, ok := createTokenPermanent(g, game.Player2, vanillaCreature("Opponent Creature", 1, 1)); !ok {
				t.Fatal("could not create the opponent's creature")
			}
			if engine.putTriggeredAbilitiesOnStack(g) {
				t.Fatal("Kinsbaile Aspirant triggered for an opponent's creature")
			}

			entrant, ok := createTokenPermanent(g, game.Player1, vanillaCreature("Friendly Creature", 1, 1))
			if !ok || !engine.putTriggeredAbilitiesOnStack(g) {
				t.Fatal("Kinsbaile Aspirant did not trigger for another creature entering under its controller")
			}
			trigger, ok := g.Stack.Peek()
			if !ok || trigger.Kind != game.StackTriggeredAbility || trigger.SourceID != aspirant.ObjectID || len(trigger.Targets) != 0 {
				t.Fatalf("entry trigger = %+v, want its nontargeted Kinsbaile Aspirant trigger", trigger)
			}
			engine.resolveTopOfStack(g, &TurnLog{})
			if effectivePower(g, aspirant) != 3 {
				t.Fatal("Kinsbaile Aspirant did not get +1 power")
			}
			if got, valid := effectiveToughness(g, aspirant); !valid || got != 2 {
				t.Fatalf("Kinsbaile Aspirant toughness after trigger = %d (valid=%t), want 2", got, valid)
			}
			if effectivePower(g, entrant) != 1 {
				t.Fatal("the entering creature, rather than Kinsbaile Aspirant, received the bonus")
			}

			engine.runCleanupStep(g, [game.NumPlayers]PlayerAgent{}, &TurnLog{})
			if effectivePower(g, aspirant) != 2 {
				t.Fatal("Kinsbaile Aspirant's power bonus did not end at cleanup")
			}
			if got, valid := effectiveToughness(g, aspirant); !valid || got != 1 {
				t.Fatalf("Kinsbaile Aspirant toughness after cleanup = %d (valid=%t), want 1", got, valid)
			}
		})
	}
}

func kinsbaileAspirantKithkin(name string) *game.CardDef {
	def := vanillaCreature(name, 2, 1)
	def.Subtypes = []types.Sub{types.Kithkin}
	return def
}
