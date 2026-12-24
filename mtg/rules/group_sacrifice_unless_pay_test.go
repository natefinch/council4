package rules

import (
	"fmt"
	"slices"
	"testing"

	"github.com/natefinch/council4/mtg/game"
	"github.com/natefinch/council4/mtg/game/id"
	"github.com/natefinch/council4/mtg/game/mana"
	"github.com/natefinch/council4/mtg/game/types"
)

// Source review: Rishadan Cutpurse (947fc270-11e3-46cd-9086-e880a5845c79),
// Footpad (493ee964-1a44-46a1-8606-90e215805483), and Brigand
// (a6efb653-97d8-4bc7-af8f-0b09fda655ff) Oracle text requires paying {1}, {2},
// or {3} or sacrificing a permanent; Scryfall /cards/<printing>/rulings was
// empty for each. CR 2026-11-06 (media.wizards.com/2026/downloads/MagicCompRules%2020261106.txt),
// 101.4, 101.4b, 118.12a, 603.2–3, 605.3a, 608.2e/g, 614.4 and 701.21a govern
// APNAP, resolution payments (including mana abilities), and sacrifice with
// replacements. This tests the shared operation, not the individual cards.
func TestGroupSacrificeUnlessPay(t *testing.T) {
	for _, tc := range []struct {
		name                string
		tax                 int
		secondEdict         bool
		treasure            bool
		payFromPool         bool
		unableOpponentFirst bool
	}{
		{name: "one-mana-mixed-outcomes", tax: 1, unableOpponentFirst: true},
		{name: "two-mana-simultaneous-replacement", tax: 2, secondEdict: true, payFromPool: true},
		{name: "three-mana-with-treasure-and-short-pool", tax: 3, treasure: true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			g := game.NewGame([game.NumPlayers]game.PlayerConfig{})
			engine := NewEngine(nil)
			const first, payer, other, controller = game.Player4, game.Player1, game.Player3, game.Player2
			g.Turn.ActivePlayer = first
			wantPayments := []game.PaymentDecision{{Player: first}, {Player: payer, Paid: true}, {Player: other}}
			if tc.unableOpponentFirst {
				g.Turn.ActivePlayer = other
				wantPayments = []game.PaymentDecision{wantPayments[2], wantPayments[0], wantPayments[1]}
			}

			// The first nonpayer sacrifices the replacement source itself. The
			// other nonpayer's permanent must still be exiled in the same batch.
			rip := addCombatPermanent(g, first, registryCardDef(t, "Rest in Peace"))
			registerPermanentReplacementEffects(g, rip)
			firstLand := addBasicLandPermanent(g, first, types.Island)
			kept := []*game.Permanent{firstLand}
			g.Players[first].ManaPool.Add(mana.U, tc.tax)
			g.Players[controller].ManaPool.Add(mana.W, tc.tax)
			var otherChosen, otherLand *game.Permanent
			if tc.secondEdict {
				otherChosen = addCombatCreaturePermanentWithPower(g, other, 2)
				otherLand = addBasicLandPermanent(g, other, types.Swamp)
				kept = append(kept, otherLand)
				g.Players[other].ManaPool.Add(mana.B, tc.tax)
			} else {
				// This opponent has no permanent to choose and can't pay in full.
				g.Players[other].ManaPool.Add(mana.R, tc.tax-1)
			}

			lands := tc.tax
			if tc.payFromPool {
				g.Players[payer].ManaPool.Add(mana.G, tc.tax)
			}
			var treasure *game.Permanent
			if tc.treasure {
				var ok bool
				treasure, ok = createTokenPermanent(g, payer, testTreasureToken())
				if !ok {
					t.Fatal("could not create the paying player's Treasure")
				}
				lands--
			}
			var payerLands []*game.Permanent
			for range lands {
				payerLands = append(payerLands, addBasicLandPermanent(g, payer, types.Forest))
			}
			kept = append(kept, payerLands...)

			def := &game.CardDef{CardFace: game.CardFace{
				Name:  "Test Resolving Edict",
				Types: []types.Card{types.Enchantment},
				TriggeredAbilities: []game.TriggeredAbility{{
					Trigger: game.TriggerCondition{Type: game.TriggerWhen, Pattern: game.TriggerPattern{
						Event: game.EventPermanentEnteredBattlefield, Source: game.TriggerSourceSelf,
					}},
					Content: game.Mode{Sequence: []game.Instruction{{
						Primitive: game.SacrificePermanents{
							PlayerGroup:           game.OpponentsReference(),
							Amount:                game.Fixed(1),
							UnlessPaysGenericMana: tc.tax,
						},
					}}}.Ability(),
				}},
			}}

			var trace []string
			paymentPrompt := fmt.Sprintf("Pay {%d}?", tc.tax)
			paymentPrefix := func(player game.PlayerID) []game.PaymentDecision {
				t.Helper()
				i := slices.IndexFunc(wantPayments, func(outcome game.PaymentDecision) bool { return outcome.Player == player })
				if i < 0 {
					t.Fatalf("unexpected payment offer to player %d", player)
				}
				return wantPayments[:i]
			}
			checkPaymentHistory := func(req game.ChoiceRequest, want []game.PaymentDecision) {
				t.Helper()
				if !slices.Equal(req.PaymentDecisions, want) {
					t.Fatalf("player %d %q sees payment history %v, want %v", req.Player, req.Prompt, req.PaymentDecisions, want)
				}
			}
			checkAgentHistory := func(req game.ChoiceRequest, want []game.PaymentDecision) {
				t.Helper()
				checkPaymentHistory(req, want)
				if len(req.PaymentDecisions) > 0 {
					// The agent must not be able to rewrite another player's outcome.
					req.PaymentDecisions[0].Paid = !req.PaymentDecisions[0].Paid
				}
			}
			agent := &controlScript{choice: func(_ PlayerObservation, req game.ChoiceRequest) []int {
				switch req.Prompt {
				case paymentPrompt:
					checkAgentHistory(req, paymentPrefix(req.Player))
					trace = append(trace, fmt.Sprintf("pay:%d", req.Player))
					if req.Player == payer {
						return []int{1}
					}
					return []int{0}
				case "Choose a permanent to sacrifice":
					checkAgentHistory(req, wantPayments)
					trace = append(trace, fmt.Sprintf("choose:%d", req.Player))
					if !permanentStillPresent(g, rip.ObjectID) ||
						(treasure != nil && permanentStillPresent(g, treasure.ObjectID)) {
						t.Fatal("edict choices must follow payment but precede the sacrifices")
					}
					pick, alternate := rip, firstLand
					if req.Player == other && otherChosen != nil {
						pick, alternate = otherChosen, otherLand
						if len(req.SacrificeDecisions) != 1 || req.SacrificeDecisions[0].Player != first ||
							!slices.Equal(req.SacrificeDecisions[0].Permanents, []id.ID{rip.ObjectID}) {
							t.Fatalf("later player didn't see earlier choice: %+v", req.SacrificeDecisions)
						}
					} else if req.Player != first {
						t.Fatalf("unexpected first edict choice: %+v", req)
					} else if tc.unableOpponentFirst {
						if len(req.SacrificeDecisions) != 1 || req.SacrificeDecisions[0].Player != other ||
							len(req.SacrificeDecisions[0].Permanents) != 0 {
							t.Fatalf("first chooser didn't see the earlier opponent's empty choice: %+v", req.SacrificeDecisions)
						}
					} else if len(req.SacrificeDecisions) != 0 {
						t.Fatalf("first chooser sees unexpected earlier sacrifices: %+v", req.SacrificeDecisions)
					}
					if len(req.Options) != 2 || !slices.ContainsFunc(req.Options, func(option game.ChoiceOption) bool {
						return option.Card.Exists && option.Card.Val.CardID == alternate.CardInstanceID
					}) {
						t.Fatalf("expected both of the player's permanent types: %+v", req.Options)
					}
					for _, option := range req.Options {
						if option.Card.Exists && option.Card.Val.CardID == pick.CardInstanceID {
							return []int{option.Index}
						}
					}
					t.Fatalf("chosen permanent not offered: %+v", req.Options)
				}
				return req.DefaultSelection
			}}
			agents := [game.NumPlayers]PlayerAgent{agent, agent, agent, agent}
			log := &TurnLog{}
			source := enterBattlefieldFromHand(t, engine, g, controller, def)
			if !engine.putTriggeredAbilitiesOnStackWithChoices(g, agents, log) || g.Stack.Size() != 1 {
				t.Fatal("expected one enters trigger on the stack")
			}
			if len(agent.choices) != 0 || !permanentStillPresent(g, rip.ObjectID) || payerLands[0].Tapped {
				t.Fatal("the edict started before its trigger resolved")
			}
			engine.resolveTopOfStackWithChoices(g, agents, log)

			wantTrace := []string{fmt.Sprintf("pay:%d", first), fmt.Sprintf("pay:%d", payer)}
			if tc.secondEdict {
				wantTrace = append(wantTrace, fmt.Sprintf("pay:%d", other))
			}
			wantTrace = append(wantTrace, fmt.Sprintf("choose:%d", first))
			if tc.secondEdict {
				wantTrace = append(wantTrace, fmt.Sprintf("choose:%d", other))
			}
			if !slices.Equal(trace, wantTrace) {
				t.Fatalf("choice trace = %v, want %v", trace, wantTrace)
			}
			for _, entry := range log.Choices {
				switch entry.Request.Prompt {
				case paymentPrompt:
					checkPaymentHistory(entry.Request, paymentPrefix(entry.Request.Player))
				case "Choose a permanent to sacrifice":
					checkPaymentHistory(entry.Request, wantPayments)
				}
			}
			for _, land := range payerLands {
				if land.Tapped == tc.payFromPool {
					t.Fatalf("payer used the wrong source, pool-only payment: %v", tc.payFromPool)
				}
			}
			otherMana := tc.tax - 1
			if tc.secondEdict {
				otherMana = tc.tax
			}
			if g.Players[payer].ManaPool.Total() != 0 || firstLand.Tapped ||
				g.Players[first].ManaPool.Total() != tc.tax || g.Players[other].ManaPool.Total() != otherMana ||
				g.Players[controller].ManaPool.Total() != tc.tax {
				t.Fatal("wrong payer, incomplete expenditure, or mana spent on an unpaid offer")
			}

			kept = append(kept, source)
			for _, permanent := range kept {
				if !permanentStillPresent(g, permanent.ObjectID) {
					t.Fatalf("unchosen permanent %v was sacrificed", permanent.ObjectID)
				}
			}
			if !g.Players[first].Exile.Contains(rip.CardInstanceID) || permanentStillPresent(g, rip.ObjectID) {
				t.Fatal("the first opponent's chosen enchantment was not sacrificed into exile")
			}
			edictBatch := sacrificeBatchIDs(g, rip)
			if len(edictBatch) != 1 || edictBatch[0] == 0 {
				t.Fatalf("expected one sacrifice event with a batch ID, got %v", edictBatch)
			}
			if otherChosen != nil {
				batches := sacrificeBatchIDs(g, otherChosen)
				if !slices.Equal(batches, edictBatch) ||
					!g.Players[other].Exile.Contains(otherChosen.CardInstanceID) {
					t.Fatalf("expected both chosen permanents exiled in one sacrifice batch, got %v and %v", edictBatch, batches)
				}
			}
			if treasure != nil {
				batches := sacrificeBatchIDs(g, treasure)
				if len(batches) != 1 || batches[0] == 0 || batches[0] == edictBatch[0] {
					t.Fatalf("the mana ability and edict did not sacrifice in distinct batches: %v and %v", batches, edictBatch)
				}
			}
		})
	}
}
