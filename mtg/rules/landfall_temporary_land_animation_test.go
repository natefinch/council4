package rules

import (
	"slices"
	"testing"

	"github.com/natefinch/council4/mtg/cards"
	"github.com/natefinch/council4/mtg/cards/authored"
	"github.com/natefinch/council4/mtg/cards/cardset"
	"github.com/natefinch/council4/mtg/game"
	"github.com/natefinch/council4/mtg/game/action"
	"github.com/natefinch/council4/mtg/game/counter"
	"github.com/natefinch/council4/mtg/game/mana"
	"github.com/natefinch/council4/mtg/game/types"
	"github.com/natefinch/council4/opt"
)

func TestLandfallTemporaryLandAnimation(t *testing.T) {
	t.Run("Embodiment_of_Fury", func(t *testing.T) {
		// Source review: pinned Oracle corpus SHA-256
		// 6da9ced0e19bd384771ab8f14051cc45a8dc90302082b875fa6e039d2399a1b4;
		// Embodiment of Fury, Oracle ID 0e8adf34-0834-4027-9cda-18df69239e2b,
		// printing revision 92f385d1-a6c5-40b7-bc90-6f71b6f815e7: {3}{R},
		// Creature — Elemental 4/3, "Trample / Land creatures you control have
		// trample. / Landfall — Whenever a land you control enters, you may have
		// target land you control become a 3/3 Elemental creature with haste
		// until end of turn. It's still a land." Scryfall card and rulings URLs
		// https://api.scryfall.com/cards/92f385d1-a6c5-40b7-bc90-6f71b6f815e7
		// and https://api.scryfall.com/cards/92f385d1-a6c5-40b7-bc90-6f71b6f815e7/rulings
		// were retrieved 2026-12-27. The rulings response contained both
		// 2016-01-22 WotC rulings: a land creature is both a land and creature;
		// an already-creature land is a legal target, and counters modify its
		// resulting power/toughness (a 0/0 with three +1/+1 counters is 6/6).
		// Current official WotC Comprehensive Rules, effective November 6, 2026,
		// https://media.wizards.com/2026/downloads/MagicCompRules%2020261106.txt
		// (SHA-256 524f5195a1e5f54bb13c735edf399ac717a4458e2713f398d1a3e6877186b829),
		// linked from https://magic.wizards.com/en/rules: read 207.2c, 601.2,
		// 115.1, 302.6, 603.2-3, 603.5, 603.6a, 604.2, 608.2b, 611.2a/c,
		// 613.1d/f/g, 613.4b-c, 514.2, and 702.10a-b/702.19a. These require
		// landfall to trigger for each controlled land entry; target choice on
		// the stack and resolution-time legality; an optional choice on
		// resolution; a base 3/3 land creature that keeps its land type, adds
		// Elemental and haste through cleanup, with counters still applied; and
		// trample on all controlled land creatures while this source remains.
		runEmbodimentLandfallScenario(t, authored.EmbodimentOfFury, "Embodiment of Fury",
			3, mana.R, game.Trample)
	})

	t.Run("Embodiment_of_Insight", func(t *testing.T) {
		// Source review: pinned Oracle corpus SHA-256
		// 6da9ced0e19bd384771ab8f14051cc45a8dc90302082b875fa6e039d2399a1b4;
		// Embodiment of Insight, Oracle ID ee1c7532-dc97-432d-964f-1c4087ab5248,
		// printing revision 2f3d83f7-b087-4e9b-8e98-6b9b060d0627: {4}{G},
		// Creature — Elemental 4/4, "Vigilance / Land creatures you control have
		// vigilance. / Landfall — Whenever a land you control enters, you may
		// have target land you control become a 3/3 Elemental creature with
		// haste until end of turn. It's still a land." Scryfall card and rulings
		// URLs https://api.scryfall.com/cards/2f3d83f7-b087-4e9b-8e98-6b9b060d0627
		// and https://api.scryfall.com/cards/2f3d83f7-b087-4e9b-8e98-6b9b060d0627/rulings
		// were retrieved 2026-12-27. The rulings response contained both
		// 2016-01-22 WotC rulings: a land creature is both a land and creature;
		// an already-creature land is a legal target, and counters modify its
		// resulting power/toughness (a 0/0 with three +1/+1 counters is 6/6).
		// Current official WotC Comprehensive Rules, effective November 6, 2026,
		// https://media.wizards.com/2026/downloads/MagicCompRules%2020261106.txt
		// (SHA-256 524f5195a1e5f54bb13c735edf399ac717a4458e2713f398d1a3e6877186b829),
		// linked from https://magic.wizards.com/en/rules: read 207.2c, 601.2,
		// 115.1, 302.6, 603.2-3, 603.5, 603.6a, 604.2, 608.2b, 611.2a/c,
		// 613.1d/f/g, 613.4b-c, 514.2, and 702.10a-b/702.20a-b. These require
		// landfall to trigger for each controlled land entry; target choice on
		// the stack and resolution-time legality; an optional choice on
		// resolution; a base 3/3 land creature that keeps its land type, adds
		// Elemental and haste through cleanup, with counters still applied; and
		// vigilance on all controlled land creatures while this source remains.
		runEmbodimentLandfallScenario(t, authored.EmbodimentOfInsight, "Embodiment of Insight",
			4, mana.G, game.Vigilance)
	})
}

func runEmbodimentLandfallScenario(
	t *testing.T,
	entry cardset.Entry,
	name string,
	genericCost int,
	coloredCost mana.Color,
	keyword game.Keyword,
) {
	t.Helper()
	registry := cards.NewDefaultRegistry()
	def, err := registry.LookupOracleID(entry.OracleID)
	if err != nil || def == nil || def.Name != name {
		t.Fatalf("exact default-registry lookup for %s = %v, %v", name, def, err)
	}

	g := game.NewGame([game.NumPlayers]game.PlayerConfig{})
	setMainPhasePriority(g, game.Player1)
	existingCreatureLand := addCombatPermanent(g, game.Player1, embodimentTestCreatureLand())
	existingCreatureLand.Counters.Add(counter.PlusOnePlusOne, 3)
	targetLand := addCombatPermanent(g, game.Player1, embodimentTestForest("Temporary Forest"))
	targetLand.SummoningSick = true // This land entered this turn; haste must allow it to attack when animated.

	engine := NewEngine(nil)
	if engine.putTriggeredAbilitiesOnStack(g) {
		t.Fatal("fixture land entries unexpectedly triggered an ability before the Embodiment entered")
	}

	cardID := addCardToHand(g, game.Player1, def)
	payer := g.Players[game.Player1]
	payer.ManaPool.Add(mana.C, genericCost)
	payer.ManaPool.Add(coloredCost, 1)
	spentBefore := payer.ManaPool.Spent()
	if !engine.applyAction(g, game.Player1, action.CastSpell(cardID, nil, 0, nil)) {
		t.Fatalf("could not cast %s for its printed mana cost", name)
	}
	if got := payer.ManaPool.Spent() - spentBefore; got != genericCost+1 || !payer.ManaPool.IsEmpty() {
		t.Fatalf("%s cast spent %d mana and left %d, want %d spent and none remaining",
			name, got, payer.ManaPool.Total(), genericCost+1)
	}
	engine.resolveTopOfStack(g, &TurnLog{})
	source := permanentForCard(g, cardID)
	if source == nil {
		t.Fatalf("%s did not resolve to the battlefield", name)
	}
	if !hasKeyword(g, source, keyword) || !hasKeyword(g, existingCreatureLand, keyword) {
		t.Fatalf("%s did not grant its keyword to itself and the controlled land creature", name)
	}
	if engine.putTriggeredAbilitiesOnStack(g) {
		t.Fatalf("%s incorrectly triggered for its own nonland entry", name)
	}

	agent := &embodimentLandfallChoiceAgent{targets: []game.ObjectID{
		existingCreatureLand.ObjectID,
		targetLand.ObjectID,
	}}
	agents := [game.NumPlayers]PlayerAgent{game.Player1: agent}
	log := &TurnLog{}
	opponentLand, ok := createTokenPermanent(g, game.Player2, embodimentTestCreatureLand())
	if !ok {
		t.Fatal("could not create an opponent-controlled Forest")
	}
	if engine.putTriggeredAbilitiesOnStackWithChoices(g, agents, log) {
		t.Fatal("landfall triggered for an opponent's land")
	}
	if hasKeyword(g, opponentLand, keyword) {
		t.Fatal("the land-creature keyword grant affected an opponent's land")
	}

	playedLandID := addCardToHand(g, game.Player1, embodimentTestForest("Played Forest"))
	if !engine.applyAction(g, game.Player1, action.PlayLand(playedLandID)) {
		t.Fatal("could not play a land under the Embodiment controller")
	}
	playedLand := permanentForCard(g, playedLandID)
	if playedLand == nil {
		t.Fatal("played Forest did not enter the battlefield")
	}
	playedLand.SummoningSick = true
	if !engine.putTriggeredAbilitiesOnStackWithChoices(g, agents, log) {
		t.Fatalf("%s did not trigger when a land entered under its controller", name)
	}
	trigger, ok := g.Stack.Peek()
	if !ok || trigger.Kind != game.StackTriggeredAbility || trigger.SourceID != source.ObjectID ||
		!slices.Contains(trigger.Targets, game.PermanentTarget(existingCreatureLand.ObjectID)) {
		t.Fatalf("%s landfall target = %+v, want its existing controlled creature land", name, trigger)
	}
	engine.resolveTopOfStackWithChoices(g, agents, log)
	if got := effectivePower(g, existingCreatureLand); got != 6 {
		t.Fatalf("existing creature land power after animation = %d, want base 3 plus three counters", got)
	}
	if got := effectiveToughnessMust(t, g, existingCreatureLand); got != 6 {
		t.Fatalf("existing creature land toughness after animation = %d, want base 3 plus three counters", got)
	}
	if !permanentHasType(g, existingCreatureLand, types.Land) ||
		!permanentHasType(g, existingCreatureLand, types.Creature) ||
		!permanentHasSubtype(g, existingCreatureLand, types.Forest) ||
		!permanentHasSubtype(g, existingCreatureLand, types.Elemental) ||
		!hasKeyword(g, existingCreatureLand, game.Haste) ||
		!hasKeyword(g, existingCreatureLand, keyword) {
		t.Fatal("targeting an existing creature land did not retain its land type, add Elemental/haste, and keep the granted keyword")
	}

	tokenLand, ok := createTokenPermanent(g, game.Player1, embodimentTestForest("Entering Forest Token"))
	if !ok {
		t.Fatal("could not create a land token for a second landfall event")
	}
	tokenLand.SummoningSick = true
	if !engine.putTriggeredAbilitiesOnStackWithChoices(g, agents, log) {
		t.Fatalf("%s did not trigger for a second land entering under its controller", name)
	}
	trigger, ok = g.Stack.Peek()
	if !ok || trigger.Kind != game.StackTriggeredAbility || trigger.SourceID != source.ObjectID ||
		!slices.Contains(trigger.Targets, game.PermanentTarget(targetLand.ObjectID)) {
		t.Fatalf("%s second landfall target = %+v, want the controlled noncreature Forest", name, trigger)
	}
	engine.resolveTopOfStackWithChoices(g, agents, log)
	if !permanentHasType(g, targetLand, types.Land) ||
		!permanentHasType(g, targetLand, types.Creature) ||
		!permanentHasSubtype(g, targetLand, types.Forest) ||
		!permanentHasSubtype(g, targetLand, types.Elemental) {
		t.Fatal("target Forest did not remain a land while becoming an Elemental creature")
	}
	if got := effectivePower(g, targetLand); got != 3 {
		t.Fatalf("animated Forest power = %d, want 3", got)
	}
	if got := effectiveToughnessMust(t, g, targetLand); got != 3 {
		t.Fatalf("animated Forest toughness = %d, want 3", got)
	}
	if !hasKeyword(g, targetLand, game.Haste) || !hasKeyword(g, targetLand, keyword) {
		t.Fatal("animated Forest lacks haste or the Embodiment's land-creature keyword")
	}
	if agent.targetChoices != 2 || agent.mayChoices != 2 {
		t.Fatalf("landfall choices: target=%d may=%d, want two of each", agent.targetChoices, agent.mayChoices)
	}
	if !permanentSummoningSick(g, targetLand) {
		t.Fatal("test land should still be summoning sick before using the granted haste")
	}

	g.Turn.ActivePlayer = game.Player1
	g.Turn.PriorityPlayer = game.Player1
	g.Turn.Phase = game.PhaseCombat
	g.Turn.Step = game.StepDeclareAttackers
	g.Combat = &game.CombatState{}
	attack := action.DeclareAttackers([]game.AttackDeclaration{{
		Attacker: targetLand.ObjectID,
		Target:   game.AttackTarget{Player: game.Player2},
	}})
	if !engine.applyAction(g, game.Player1, attack) {
		t.Fatalf("summoning-sick animated Forest could not attack with %s's haste", name)
	}
	if keyword == game.Vigilance && targetLand.Tapped {
		t.Fatal("attacking with the vigilance land creature tapped it")
	}
	if !hasKeyword(g, targetLand, keyword) {
		t.Fatalf("attacking land creature lost %s's granted keyword", name)
	}

	engine.runCleanupStep(g, [game.NumPlayers]PlayerAgent{}, &TurnLog{})
	if !permanentHasType(g, targetLand, types.Land) ||
		permanentHasType(g, targetLand, types.Creature) ||
		permanentHasSubtype(g, targetLand, types.Elemental) ||
		hasKeyword(g, targetLand, game.Haste) ||
		hasKeyword(g, targetLand, keyword) {
		t.Fatal("until-end-of-turn animation or its grants remained on the Forest after cleanup")
	}
	if !permanentHasType(g, existingCreatureLand, types.Land) ||
		!permanentHasType(g, existingCreatureLand, types.Creature) ||
		permanentHasSubtype(g, existingCreatureLand, types.Elemental) ||
		hasKeyword(g, existingCreatureLand, game.Haste) ||
		!hasKeyword(g, existingCreatureLand, keyword) {
		t.Fatal("cleanup failed to end the temporary changes while retaining the land creature's static grant")
	}
	if got := effectivePower(g, existingCreatureLand); got != 4 {
		t.Fatalf("existing creature land power after cleanup = %d, want its 1/1 base plus three counters", got)
	}
	if got := effectiveToughnessMust(t, g, existingCreatureLand); got != 4 {
		t.Fatalf("existing creature land toughness after cleanup = %d, want its 1/1 base plus three counters", got)
	}
}

func embodimentTestCreatureLand() *game.CardDef {
	return &game.CardDef{CardFace: game.CardFace{
		Name:      "Existing Forest Creature",
		Types:     []types.Card{types.Land, types.Creature},
		Subtypes:  []types.Sub{types.Forest},
		Power:     opt.Val(game.PT{Value: 1}),
		Toughness: opt.Val(game.PT{Value: 1}),
	}}
}

func embodimentTestForest(name string) *game.CardDef {
	return &game.CardDef{CardFace: game.CardFace{
		Name:       name,
		Supertypes: []types.Super{types.Basic},
		Types:      []types.Card{types.Land},
		Subtypes:   []types.Sub{types.Forest},
	}}
}

type embodimentLandfallChoiceAgent struct {
	targets       []game.ObjectID
	targetChoices int
	mayChoices    int
}

func (*embodimentLandfallChoiceAgent) ChooseAction(PlayerObservation, []action.Action) action.Action {
	return action.Pass()
}

func (a *embodimentLandfallChoiceAgent) ChooseChoice(_ PlayerObservation, request game.ChoiceRequest) []int {
	switch request.Kind {
	case game.ChoiceMay:
		a.mayChoices++
		return []int{1}
	case game.ChoiceTarget:
		if a.targetChoices >= len(a.targets) {
			return request.DefaultSelection
		}
		target := game.PermanentTarget(a.targets[a.targetChoices])
		a.targetChoices++
		for _, option := range request.Options {
			if slices.Contains(option.Targets, target) {
				return []int{option.Index}
			}
		}
		return request.DefaultSelection
	default:
		return request.DefaultSelection
	}
}
