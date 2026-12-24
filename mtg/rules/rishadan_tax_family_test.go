package rules

import (
	"fmt"
	"testing"

	"github.com/natefinch/council4/mtg/cards"
	"github.com/natefinch/council4/mtg/game"
	"github.com/natefinch/council4/mtg/game/action"
	"github.com/natefinch/council4/mtg/game/mana"
	"github.com/natefinch/council4/mtg/game/types"
	"github.com/natefinch/council4/opt"
)

// Source review: pinned Oracle ID 147e0e74-f76b-4f0a-951f-d39afdd72c02,
// printing 947fc270-11e3-46cd-9086-e880a5845c79; text is “When this creature
// enters, each opponent sacrifices a permanent of their choice unless they pay
// {1}.” Its face is {2}{U}, Creature — Human Pirate, 1/1. The printing's
// https://api.scryfall.com/cards/947fc270-11e3-46cd-9086-e880a5845c79/rulings
// endpoint returned an empty list on 2026-12-23.
// Official Wizards Comprehensive Rules effective 2026-11-06, verified against
// docs/adr/0013-plan-then-commit-payment.md, read from
// https://media.wizards.com/2026/downloads/MagicCompRules%2020261106.txt
// (SHA-256 524f5195a1e5f54bb13c735edf399ac717a4458e2713f398d1a3e6877186b829).
// CR 101.4, 118.12, and 603.2–603.3 require APNAP choices before simultaneous
// actions, the optional {1} cost during resolution, and an ETB trigger put on
// the stack. Card and rulings responses are retained under .cardwork/source-review.
func TestRishadanCutpurseResolvesETB(t *testing.T) {
	runRishadanTaxScenario(t, "147e0e74-f76b-4f0a-951f-d39afdd72c02", 2, 1, false)
}

// Source review: pinned Oracle ID a59f147b-3e03-4e82-aa34-48c220ea32e6,
// printing 493ee964-1a44-46a1-8606-90e215805483; text is “When this creature
// enters, each opponent sacrifices a permanent of their choice unless they pay
// {2}.” Its face is {3}{U}, Creature — Human Pirate, 2/2. The printing's
// https://api.scryfall.com/cards/493ee964-1a44-46a1-8606-90e215805483/rulings
// endpoint returned an empty list on 2026-12-23.
// Official Wizards Comprehensive Rules effective 2026-11-06, verified against
// docs/adr/0013-plan-then-commit-payment.md, read from
// https://media.wizards.com/2026/downloads/MagicCompRules%2020261106.txt
// (SHA-256 524f5195a1e5f54bb13c735edf399ac717a4458e2713f398d1a3e6877186b829).
// CR 101.4, 118.12, and 603.2–603.3 require APNAP choices before simultaneous
// actions, the optional {2} cost during resolution, and an ETB trigger put on
// the stack. Card and rulings responses are retained under .cardwork/source-review.
func TestRishadanFootpadResolvesETB(t *testing.T) {
	runRishadanTaxScenario(t, "a59f147b-3e03-4e82-aa34-48c220ea32e6", 3, 2, false)
}

// Source review: pinned Oracle ID ae2db472-c699-4c39-aa35-c359ac42df4e,
// printing a6efb653-97d8-4bc7-af8f-0b09fda655ff; text is “Flying
// When this creature enters, each opponent sacrifices a permanent of their
// choice unless they pay {3}.
// This creature can block only creatures with flying.” Its face is {4}{U},
// Creature — Human Pirate, 3/2. The
// https://api.scryfall.com/cards/a6efb653-97d8-4bc7-af8f-0b09fda655ff/rulings
// endpoint returned an empty list on 2026-12-23. Official Wizards
// Comprehensive Rules effective 2026-11-06, verified against
// docs/adr/0013-plan-then-commit-payment.md, read from
// https://media.wizards.com/2026/downloads/MagicCompRules%2020261106.txt
// (SHA-256 524f5195a1e5f54bb13c735edf399ac717a4458e2713f398d1a3e6877186b829).
// CR 101.4, 118.12, and 603.2–603.3 govern the tax trigger; CR 509.1a–b checks
// blocker restrictions and CR 702.9b defines flying. Card and rulings responses
// are retained under .cardwork/source-review.
func TestRishadanBrigandResolvesETBAndBlocksFlying(t *testing.T) {
	runRishadanTaxScenario(t, "ae2db472-c699-4c39-aa35-c359ac42df4e", 4, 3, true)
}

func runRishadanTaxScenario(t *testing.T, oracleID string, genericCost, tax int, checkBlockRestriction bool) {
	t.Helper()

	registry := cards.NewDefaultRegistry()
	def, err := registry.LookupOracleID(oracleID)
	if err != nil {
		t.Fatalf("lookup of exact Rishadan card %s failed: %v", oracleID, err)
	}

	g := game.NewGame([game.NumPlayers]game.PlayerConfig{})
	engine := NewEngine(nil)
	cardID := addCardToHand(g, game.Player1, def)
	g.Players[game.Player1].ManaPool.Add(mana.C, genericCost)
	g.Players[game.Player1].ManaPool.Add(mana.U, 1)
	g.Players[game.Player2].ManaPool.Add(mana.C, tax)
	g.Players[game.Player3].ManaPool.Add(mana.C, tax)
	setMainPhasePriority(g, game.Player1)
	if !engine.applyAction(g, game.Player1, action.CastSpell(cardID, nil, 0, nil)) {
		t.Fatalf("could not cast %s for its printed mana cost", def.Name)
	}
	if got := g.Players[game.Player1].ManaPool.Total(); got != 0 {
		t.Fatalf("%s left %d mana after paying its printed cost", def.Name, got)
	}
	engine.resolveTopOfStack(g, &TurnLog{})
	source := permanentForCard(g, cardID)
	if source == nil {
		t.Fatalf("%s did not enter the battlefield", def.Name)
	}

	sacrificedLand := addBasicLandPermanent(g, game.Player3, types.Island)
	sacrificedCreature := addCombatPermanent(g, game.Player3, rishadanTaxTestCreature())
	paymentPrompt := fmt.Sprintf("Pay {%d}?", tax)
	paymentChoices := make(map[game.PlayerID]bool)
	sacrificeChoices := 0
	agent := &controlScript{choice: func(obs PlayerObservation, request game.ChoiceRequest) []int {
		if obs.Player != request.Player {
			t.Fatalf("choice for player %d was observed by %d", request.Player, obs.Player)
		}
		switch request.Prompt {
		case paymentPrompt:
			paymentChoices[request.Player] = true
			if request.Player == game.Player2 {
				return []int{1}
			}
			return []int{0}
		case "Choose a permanent to sacrifice":
			if request.Player != game.Player3 {
				t.Fatalf("unexpected sacrifice choice for player %d", request.Player)
			}
			sacrificeChoices++
			for _, option := range request.Options {
				if option.Card.Exists && option.Card.Val.CardID == sacrificedCreature.CardInstanceID {
					return []int{option.Index}
				}
			}
			t.Fatalf("%s was not offered its chosen permanent: %+v", def.Name, request.Options)
		default:
			t.Fatalf("unexpected choice while resolving %s: %+v", def.Name, request)
		}
		return nil
	}}
	agents := [game.NumPlayers]PlayerAgent{agent, agent, agent, agent}
	log := &TurnLog{}
	if !engine.putTriggeredAbilitiesOnStackWithChoices(g, agents, log) || g.Stack.Size() != 1 {
		t.Fatalf("%s did not put its enters trigger on the stack", def.Name)
	}
	engine.resolveTopOfStackWithChoices(g, agents, log)

	for _, player := range []game.PlayerID{game.Player2, game.Player3} {
		if !paymentChoices[player] {
			t.Fatalf("%s did not offer its payment choice to opponent %d", def.Name, player)
		}
	}
	if sacrificeChoices != 1 {
		t.Fatalf("%s produced %d sacrifice choices, want one for the nonpayer with permanents", def.Name, sacrificeChoices)
	}
	if got := g.Players[game.Player2].ManaPool.Total(); got != 0 {
		t.Fatalf("payer has %d mana after paying {%d}", got, tax)
	}
	if got := g.Players[game.Player3].ManaPool.Total(); got != tax {
		t.Fatalf("declining opponent has %d mana after declining {%d}", got, tax)
	}
	if permanentForCard(g, sacrificedCreature.CardInstanceID) != nil ||
		!g.Players[game.Player3].Graveyard.Contains(sacrificedCreature.CardInstanceID) {
		t.Fatalf("nonpayer did not sacrifice its chosen creature for %s", def.Name)
	}
	if permanentForCard(g, sacrificedLand.CardInstanceID) == nil {
		t.Fatalf("nonpayer's unchosen land was sacrificed for %s", def.Name)
	}

	if checkBlockRestriction {
		if !hasKeyword(g, source, game.Flying) {
			t.Fatal("Rishadan Brigand did not have flying")
		}
		grounded := addCombatCreaturePermanentWithPower(g, game.Player2, 2)
		flyer := addCombatCreaturePermanentWithPower(g, game.Player2, 2, game.Flying)
		g.Turn.Phase = game.PhaseCombat
		g.Turn.Step = game.StepDeclareBlockers
		g.Turn.PriorityPlayer = game.Player1
		g.Combat = &game.CombatState{Attackers: []game.AttackDeclaration{
			{Attacker: grounded.ObjectID, Target: game.AttackTarget{Player: game.Player1}},
			{Attacker: flyer.ObjectID, Target: game.AttackTarget{Player: game.Player1}},
		}}
		groundBlock := mustDeclareBlockersPayload(t, action.DeclareBlockers([]game.BlockDeclaration{
			{Blocker: source.ObjectID, Blocking: grounded.ObjectID},
		}))
		if engine.applyDeclareBlockers(g, game.Player1, groundBlock) {
			t.Fatal("Rishadan Brigand blocked a creature without flying")
		}
		flyingBlock := mustDeclareBlockersPayload(t, action.DeclareBlockers([]game.BlockDeclaration{
			{Blocker: source.ObjectID, Blocking: flyer.ObjectID},
		}))
		if !engine.applyDeclareBlockers(g, game.Player1, flyingBlock) {
			t.Fatal("Rishadan Brigand could not block a creature with flying")
		}
	}
}

func rishadanTaxTestCreature() *game.CardDef {
	return &game.CardDef{CardFace: game.CardFace{
		Name:      "Rishadan tax test creature",
		Types:     []types.Card{types.Creature},
		Power:     opt.Val(game.PT{Value: 2}),
		Toughness: opt.Val(game.PT{Value: 2}),
	}}
}
