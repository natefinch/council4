package rules

import (
	"strings"
	"testing"

	"github.com/natefinch/council4/mtg/cards"
	"github.com/natefinch/council4/mtg/game"
	"github.com/natefinch/council4/mtg/game/action"
	"github.com/natefinch/council4/mtg/game/cost"
	"github.com/natefinch/council4/mtg/game/mana"
	"github.com/natefinch/council4/mtg/game/types"
	"github.com/natefinch/council4/opt"
)

func TestBuybackDiscardPairScenarios(t *testing.T) {
	t.Run("Demonic Collusion", demonicCollusionScenario)
	t.Run("Forbid", forbidScenario)
}

// Source review: Demonic Collusion, Oracle 53cbc12d-e182-4cde-8967-9b2664daa817,
// printing f1a68a28-05fa-4c6e-896d-ddb9aea3a38d (pinned corpus
// 6da9ced0e19bd384771ab8f14051cc45a8dc90302082b875fa6e039d2399a1b4).
// Oracle text: "Buyback—Discard two cards. (You may discard two cards in
// addition to any other costs as you cast this spell. If you do, put this card
// into your hand as it resolves.) Search your library for a card, put that card
// into your hand, then shuffle."
// Rulings: https://api.scryfall.com/cards/f1a68a28-05fa-4c6e-896d-ddb9aea3a38d/rulings,
// retrieved 2026-12-25; empty list (has_more=false, data=[]).
// Official CR https://media.wizards.com/2026/downloads/MagicCompRules%2020261106.txt,
// effective 2026-11-06. Read 118.8, 601.2b/f-h, 608.2b/c/n, 701.9a/b,
// 701.23a/d/e, 701.24a, and 702.27a: the optional discard is paid with other
// cast costs; an unrestricted search for one card finds one when available
// without revealing it, moves it to hand, and shuffles; paid buyback returns
// this spell to its owner's hand only as it resolves.
func demonicCollusionScenario(t *testing.T) {
	registry := cards.NewDefaultRegistry()
	def, err := registry.LookupOracleID("53cbc12d-e182-4cde-8967-9b2664daa817")
	if err != nil || def == nil || def.Name != "Demonic Collusion" {
		t.Fatalf("exact Demonic Collusion registry lookup failed: %v", err)
	}
	engine := NewEngineWithPrograms(nil, registry.Programs())
	g := game.NewGame([game.NumPlayers]game.PlayerConfig{})

	spell := addCardToHand(g, game.Player1, def)
	discardA := addCardToHand(g, game.Player1, &game.CardDef{CardFace: game.CardFace{Name: "Discard A"}})
	discardB := addCardToHand(g, game.Player1, &game.CardDef{CardFace: game.CardFace{Name: "Discard B"}})
	kept := addCardToHand(g, game.Player1, &game.CardDef{CardFace: game.CardFace{Name: "Kept card"}})
	found := addCardToLibrary(g, game.Player1, &game.CardDef{CardFace: game.CardFace{Name: "Chosen library card"}})
	other := addCardToLibrary(g, game.Player1, &game.CardDef{CardFace: game.CardFace{Name: "Other library card"}})
	for range 3 {
		g.Players[game.Player1].ManaPool.Add(mana.C, 1)
	}
	for range 2 {
		g.Players[game.Player1].ManaPool.Add(mana.B, 1)
	}
	setMainPhasePriority(g, game.Player1)

	agent := &buybackDiscardChoiceAgent{
		discardNames: map[string]bool{"Discard A": true, "Discard B": true},
		searchName:   "Chosen library card",
	}
	agents := [game.NumPlayers]PlayerAgent{game.Player1: agent}
	log := &TurnLog{}
	if !engine.applyActionWithChoices(g, game.Player1, action.CastSpell(spell, nil, 0, nil), agents, log) {
		t.Fatal("Demonic Collusion did not cast with its printed cost and buyback discard")
	}
	stackSpell, ok := g.Stack.Peek()
	if !ok || stackSpell.Kind != game.StackSpell || !stackSpell.BuybackPaid ||
		stackSpell.ManaSpentToCast != 5 {
		t.Fatalf("buyback cast decision or mana payment was not recorded: %+v", stackSpell)
	}
	if !g.Players[game.Player1].Graveyard.Contains(discardA) ||
		!g.Players[game.Player1].Graveyard.Contains(discardB) ||
		g.Players[game.Player1].Hand.Contains(spell) ||
		!g.Players[game.Player1].Hand.Contains(kept) {
		t.Fatalf("buyback cast cost zones wrong: discard A=%t discard B=%t kept=%t spell-in-hand=%t",
			g.Players[game.Player1].Graveyard.Contains(discardA),
			g.Players[game.Player1].Graveyard.Contains(discardB),
			g.Players[game.Player1].Hand.Contains(kept), g.Players[game.Player1].Hand.Contains(spell))
	}
	shuffleVersion := g.Players[game.Player1].Library.ReorderVersion()
	engine.resolveTopOfStackWithChoices(g, agents, log)
	if !g.Players[game.Player1].Hand.Contains(found) ||
		g.Players[game.Player1].Library.Contains(found) ||
		!g.Players[game.Player1].Library.Contains(other) {
		t.Fatal("Demonic Collusion did not find the chosen card into hand")
	}
	if !g.Players[game.Player1].Hand.Contains(spell) ||
		g.Players[game.Player1].Graveyard.Contains(spell) {
		t.Fatal("resolved Demonic Collusion did not return to hand for paid buyback")
	}
	if g.Players[game.Player1].Library.ReorderVersion() != shuffleVersion+1 {
		t.Fatal("Demonic Collusion did not shuffle after searching")
	}
	if agent.paymentChoices != 1 || agent.discardChoices != 2 || agent.searchChoices != 1 {
		t.Fatalf("scenario skipped a printed choice: payment=%d discard=%d search=%d",
			agent.paymentChoices, agent.discardChoices, agent.searchChoices)
	}
}

// Source review: Forbid, Oracle 6e26a525-2584-490d-b106-621c1a30e1fd,
// printing 0fc2a6c5-9904-47e0-adec-e9e6e79cd11d (pinned corpus
// 6da9ced0e19bd384771ab8f14051cc45a8dc90302082b875fa6e039d2399a1b4).
// Oracle text: "Buyback—Discard two cards. (You may discard two cards in
// addition to any other costs as you cast this spell. If you do, put this card
// into your hand as it resolves.) Counter target spell."
// Rulings: https://api.scryfall.com/cards/0fc2a6c5-9904-47e0-adec-e9e6e79cd11d/rulings,
// retrieved 2026-12-25; empty list (has_more=false, data=[]).
// Official CR https://media.wizards.com/2026/downloads/MagicCompRules%2020261106.txt,
// effective 2026-11-06. Read 118.8, 601.2b/c/f-i, 608.2b/c/n, 701.6a/b,
// 701.9a/b, and 702.27a: the optional discard is paid while casting; the
// chosen spell must still be a legal target on resolution; countering removes
// it from the stack without resolving or refunding its costs; paid buyback
// returns Forbid to its owner's hand as it resolves.
func forbidScenario(t *testing.T) {
	registry := cards.NewDefaultRegistry()
	def, err := registry.LookupOracleID("6e26a525-2584-490d-b106-621c1a30e1fd")
	if err != nil || def == nil || def.Name != "Forbid" {
		t.Fatalf("exact Forbid registry lookup failed: %v", err)
	}
	engine := NewEngineWithPrograms(nil, registry.Programs())
	g := game.NewGame([game.NumPlayers]game.PlayerConfig{})

	targetDef := &game.CardDef{CardFace: game.CardFace{
		Name:         "Spell to counter",
		ManaCost:     opt.Val(cost.Mana{}),
		Types:        []types.Card{types.Instant},
		SpellAbility: opt.Val(game.AbilityContent{}),
	}}
	targetCard := addCardToHand(g, game.Player2, targetDef)
	setMainPhasePriority(g, game.Player2)
	if !engine.applyAction(g, game.Player2, action.CastSpell(targetCard, nil, 0, nil)) {
		t.Fatal("target spell failed to cast through the Engine")
	}
	target, ok := g.Stack.Peek()
	if !ok || target.Kind != game.StackSpell {
		t.Fatal("cast target is not a spell on the stack")
	}

	spell := addCardToHand(g, game.Player1, def)
	discardA := addCardToHand(g, game.Player1, &game.CardDef{CardFace: game.CardFace{Name: "Discard A"}})
	discardB := addCardToHand(g, game.Player1, &game.CardDef{CardFace: game.CardFace{Name: "Discard B"}})
	kept := addCardToHand(g, game.Player1, &game.CardDef{CardFace: game.CardFace{Name: "Kept card"}})
	g.Players[game.Player1].ManaPool.Add(mana.C, 1)
	g.Players[game.Player1].ManaPool.Add(mana.U, 2)
	g.Turn.PriorityPlayer = game.Player1

	agent := &buybackDiscardChoiceAgent{
		discardNames: map[string]bool{"Discard A": true, "Discard B": true},
	}
	agents := [game.NumPlayers]PlayerAgent{game.Player1: agent}
	log := &TurnLog{}
	act := action.CastSpell(spell, []game.Target{game.StackObjectTarget(target.ID)}, 0, nil)
	if !engine.applyActionWithChoices(g, game.Player1, act, agents, log) {
		t.Fatal("Forbid did not cast targeting the opposing spell with its printed cost and buyback discard")
	}
	forbid, ok := g.Stack.Peek()
	if !ok || forbid.Kind != game.StackSpell || !forbid.BuybackPaid ||
		forbid.ManaSpentToCast != 3 || len(forbid.Targets) != 1 ||
		forbid.Targets[0].StackObjectID != target.ID {
		t.Fatalf("Forbid did not retain its buyback payment and spell target: %+v", forbid)
	}
	if !g.Players[game.Player1].Graveyard.Contains(discardA) ||
		!g.Players[game.Player1].Graveyard.Contains(discardB) ||
		g.Players[game.Player1].Hand.Contains(spell) ||
		!g.Players[game.Player1].Hand.Contains(kept) {
		t.Fatalf("buyback cast cost zones wrong: discard A=%t discard B=%t kept=%t spell-in-hand=%t",
			g.Players[game.Player1].Graveyard.Contains(discardA),
			g.Players[game.Player1].Graveyard.Contains(discardB),
			g.Players[game.Player1].Hand.Contains(kept), g.Players[game.Player1].Hand.Contains(spell))
	}
	engine.resolveTopOfStackWithChoices(g, agents, log)
	if g.Stack.Size() != 0 ||
		!g.Players[game.Player2].Graveyard.Contains(targetCard) ||
		!g.Players[game.Player1].Hand.Contains(spell) ||
		g.Players[game.Player1].Graveyard.Contains(spell) {
		t.Fatal("Forbid failed to counter its target or return itself for paid buyback")
	}
	if agent.paymentChoices != 1 || agent.discardChoices != 2 {
		t.Fatalf("scenario skipped a printed choice: payment=%d discard=%d",
			agent.paymentChoices, agent.discardChoices)
	}
}

type buybackDiscardChoiceAgent struct {
	discardNames   map[string]bool
	searchName     string
	paymentChoices int
	discardChoices int
	searchChoices  int
}

func (a *buybackDiscardChoiceAgent) ChooseAction(_ PlayerObservation, legal []action.Action) action.Action {
	return legal[len(legal)-1]
}

func (a *buybackDiscardChoiceAgent) ChooseChoice(_ PlayerObservation, request game.ChoiceRequest) []int {
	switch request.Kind {
	case game.ChoicePayment:
		var discards []int
		for _, option := range request.Options {
			if option.Card.Exists && a.discardNames[option.Card.Val.Name] {
				discards = append(discards, option.Index)
			}
		}
		if len(discards) > 0 {
			a.discardChoices++
			return discards[:1]
		}
		for _, option := range request.Options {
			if strings.Contains(option.Label, "Buyback") {
				a.paymentChoices++
				return []int{option.Index}
			}
		}
	case game.ChoiceSearch:
		for _, option := range request.Options {
			if option.Label == a.searchName {
				a.searchChoices++
				return []int{option.Index}
			}
		}
	}
	return request.DefaultSelection
}
