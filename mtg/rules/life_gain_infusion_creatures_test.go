package rules

import (
	"testing"

	"github.com/natefinch/council4/mtg/cards"
	"github.com/natefinch/council4/mtg/game"
	"github.com/natefinch/council4/mtg/game/action"
	"github.com/natefinch/council4/mtg/game/cost"
	"github.com/natefinch/council4/mtg/game/mana"
	"github.com/natefinch/council4/mtg/game/types"
	"github.com/natefinch/council4/opt"
)

// Source review: pinned Oracle corpus SHA-256
// 6da9ced0e19bd384771ab8f14051cc45a8dc90302082b875fa6e039d2399a1b4;
// Tenured Concocter Oracle 0ecd4493-dfb4-4d56-a90e-08b74b474f39, printing
// 376c8b7d-1c90-47e1-bd01-e4c67f3fc4fc: {4}{G}, Creature — Troll Druid 4/5,
// "Vigilance / Whenever this creature becomes the target of a spell or ability
// an opponent controls, you may draw a card. / Infusion — This creature gets
// +2/+0 as long as you gained life this turn." Its rulings URI
// https://api.scryfall.com/cards/376c8b7d-1c90-47e1-bd01-e4c67f3fc4fc/rulings
// returned two WotC rulings dated 2026-03-20: the draw trigger resolves before
// the targeting spell or ability (and still resolves if it leaves the stack),
// and targeting Tenured more than once by one spell or ability triggers it only
// once. Official Comprehensive Rules effective 2026-11-06:
// https://media.wizards.com/2026/downloads/MagicCompRules%2020261106.txt
// (linked from https://magic.wizards.com/en/rules). Read 119.3, 119.9,
// 121.1-2, 302.6, 508.1a/f, 601.2a-b, 601.2f, 601.2h-i, 603.1-3 and 603.5, 611.3a-b,
// 613.1g and 613.4c, 702.20a-b: actual life gain makes the static effect apply
// dynamically in layer 7c; vigilance leaves it untapped after attacking; its
// opponent-target trigger is put on the stack and the optional draw is chosen
// on resolution.
//
// Source review: pinned Oracle corpus SHA-256
// 6da9ced0e19bd384771ab8f14051cc45a8dc90302082b875fa6e039d2399a1b4;
// Ulna Alley Shopkeep Oracle 9da7f9ec-872a-471d-8d60-5f4213f0204f, printing
// c25e1ae5-f17c-4eee-98f1-5681981af31c: {2}{B}, Creature — Goblin Warlock
// 2/3, "Menace (This creature can't be blocked except by two or more creatures.) /
// Infusion — This creature gets +2/+0 as long as you gained life this turn."
// Its rulings URI
// https://api.scryfall.com/cards/c25e1ae5-f17c-4eee-98f1-5681981af31c/rulings
// returned an empty list. The same official Comprehensive Rules edition and
// URL as above; read 119.3, 302.6, 508.1a, 509.1a-b, 601.2a-b, 601.2f,
// 601.2h-i, 611.3a-b, 613.1g, 613.4c and 702.111a-b: gained life gates the
// dynamic +2/+0; menace permits blocking only by two or more creatures.
const (
	tenuredConcocterScenarioOracleID  = "0ecd4493-dfb4-4d56-a90e-08b74b474f39"
	ulnaAlleyShopkeepScenarioOracleID = "9da7f9ec-872a-471d-8d60-5f4213f0204f"
)

type lifeGainInfusionMayAgent struct {
	mayChoices int
}

func (lifeGainInfusionMayAgent) ChooseAction(PlayerObservation, []action.Action) action.Action {
	return action.Pass()
}

func (a *lifeGainInfusionMayAgent) ChooseChoice(_ PlayerObservation, request game.ChoiceRequest) []int {
	if request.Kind == game.ChoiceMay {
		a.mayChoices++
		return []int{1}
	}
	return request.DefaultSelection
}

func castLifeGainInfusionBargain(t *testing.T, g *game.Game, engine *Engine, bargainDef *game.CardDef) {
	t.Helper()
	addCardToLibrary(g, game.Player2, &game.CardDef{CardFace: game.CardFace{Name: "Bargain draw"}})
	bargainID := addCardToHand(g, game.Player1, bargainDef)
	g.Players[game.Player1].ManaPool.Add(mana.C, 2)
	g.Players[game.Player1].ManaPool.Add(mana.W, 1)
	setMainPhasePriority(g, game.Player1)
	if !engine.applyAction(g, game.Player1, action.CastSpell(
		bargainID, []game.Target{game.PlayerTarget(game.Player2)}, 0, nil,
	)) {
		t.Fatal("could not cast Bargain targeting Player 2")
	}
	engine.resolveTopOfStack(g, &TurnLog{})
}

func tenuredRepeatedTargetProbeSpell() *game.CardDef {
	creatureTarget := game.TargetSpec{
		MinTargets: 1,
		MaxTargets: 1,
		Constraint: "target creature",
		Allow:      game.TargetAllowPermanent,
		Selection:  opt.Val(game.Selection{RequiredTypes: []types.Card{types.Creature}}),
	}
	return &game.CardDef{CardFace: game.CardFace{
		Name:     "Two Clauses Targeting One Creature",
		ManaCost: opt.Val(cost.Mana{}),
		Types:    []types.Card{types.Instant},
		SpellAbility: opt.Val(game.Mode{
			Targets: []game.TargetSpec{creatureTarget, creatureTarget},
			Sequence: []game.Instruction{
				{Primitive: game.ApplyContinuous{
					Object: opt.Val(game.TargetPermanentReference(0)),
					ContinuousEffects: []game.ContinuousEffect{{
						Layer:      game.LayerPowerToughnessModify,
						PowerDelta: 1,
					}},
					Duration: game.DurationUntilEndOfTurn,
				}},
				{Primitive: game.ApplyContinuous{
					Object: opt.Val(game.TargetPermanentReference(1)),
					ContinuousEffects: []game.ContinuousEffect{{
						Layer:      game.LayerPowerToughnessModify,
						PowerDelta: 1,
					}},
					Duration: game.DurationUntilEndOfTurn,
				}},
			},
		}.Ability()),
	}}
}

func TestLifeGainConditionalPTScenarios(t *testing.T) {
	t.Run("Tenured_Concocter", func(t *testing.T) {
		registry := cards.NewDefaultRegistry()
		def, err := registry.LookupOracleID(tenuredConcocterScenarioOracleID)
		if err != nil || def == nil || def.Name != "Tenured Concocter" {
			t.Fatalf("checked Tenured Concocter lookup = %v, %v", def, err)
		}
		bargainDef := registry.Lookup("Bargain")
		if bargainDef == nil {
			t.Fatal("registered Bargain is missing")
		}

		g := game.NewGame([game.NumPlayers]game.PlayerConfig{})
		engine := NewEngine(nil)
		setMainPhasePriority(g, game.Player1)
		cardID := addCardToHand(g, game.Player1, def)
		g.Players[game.Player1].ManaPool.Add(mana.C, 4)
		g.Players[game.Player1].ManaPool.Add(mana.G, 1)
		if !engine.applyAction(g, game.Player1, action.CastSpell(cardID, nil, 0, nil)) {
			t.Fatal("could not cast Tenured Concocter for {4}{G}")
		}
		if g.Players[game.Player1].ManaPool.Total() != 0 {
			t.Fatalf("mana remaining after Tenured Concocter cast = %d, want 0", g.Players[game.Player1].ManaPool.Total())
		}
		engine.resolveTopOfStack(g, &TurnLog{})
		tenured := permanentForCard(g, cardID)
		if tenured == nil {
			t.Fatal("Tenured Concocter did not enter the battlefield")
		}
		if power, toughness := effectivePower(g, tenured), effectiveToughnessMust(t, g, tenured); power != 4 || toughness != 5 {
			t.Fatalf("Tenured Concocter before life gain = %d/%d, want 4/5", power, toughness)
		}

		castLifeGainInfusionBargain(t, g, engine, bargainDef)
		if g.Players[game.Player1].Life != 47 {
			t.Fatalf("life after Bargain = %d, want 47", g.Players[game.Player1].Life)
		}
		if power, toughness := effectivePower(g, tenured), effectiveToughnessMust(t, g, tenured); power != 6 || toughness != 5 {
			t.Fatalf("Tenured Concocter after life gain = %d/%d, want 6/5", power, toughness)
		}

		// The combat assertion is about vigilance, not summoning sickness; clear
		// the fixture marker while retaining this turn's life-gain event history.
		tenured.SummoningSick = false
		g.Turn.Phase = game.PhaseCombat
		g.Turn.Step = game.StepDeclareAttackers
		g.Turn.ActivePlayer = game.Player1
		g.Turn.PriorityPlayer = game.Player1
		g.Combat = &game.CombatState{}
		attack := action.DeclareAttackers([]game.AttackDeclaration{{
			Attacker: tenured.ObjectID,
			Target:   game.AttackTarget{Player: game.Player2},
		}})
		if !engine.applyDeclareAttackers(g, game.Player1, mustDeclareAttackersPayload(t, attack)) {
			t.Fatal("Tenured Concocter could not attack in the combat scenario")
		}
		if tenured.Tapped {
			t.Fatal("attacking with vigilance tapped Tenured Concocter")
		}

		// Tenured's ruling says one spell targeting it in two clauses still
		// causes just one trigger, so both target slots deliberately name it.
		repeatedTargetID := addCardToHand(g, game.Player2, tenuredRepeatedTargetProbeSpell())
		drawID := addCardToLibrary(g, game.Player1, &game.CardDef{CardFace: game.CardFace{Name: "Tenured trigger draw"}})
		g.Turn.PriorityPlayer = game.Player2
		if !engine.applyAction(g, game.Player2, action.CastSpell(
			repeatedTargetID, []game.Target{
				game.PermanentTarget(tenured.ObjectID),
				game.PermanentTarget(tenured.ObjectID),
			}, 0, nil,
		)) {
			t.Fatal("opponent could not cast a spell targeting Tenured Concocter twice")
		}
		targetSpell, ok := g.Stack.Peek()
		if !ok || targetSpell.Kind != game.StackSpell {
			t.Fatalf("repeated-target spell object = %+v, want spell", targetSpell)
		}
		targetSpellID := targetSpell.ID
		targetEvents := 0
		for _, event := range g.Events {
			if event.Kind == game.EventObjectBecameTarget && event.StackObjectID == targetSpellID {
				targetEvents++
			}
		}
		if targetEvents != 1 {
			t.Fatalf("target events for one spell targeting Tenured twice = %d, want 1", targetEvents)
		}
		agent := &lifeGainInfusionMayAgent{}
		agents := [game.NumPlayers]PlayerAgent{game.Player1: agent}
		if !engine.putTriggeredAbilitiesOnStackWithChoices(g, agents, &TurnLog{}) {
			t.Fatal("Tenured Concocter's opponent-target trigger was not put on the stack")
		}
		engine.resolveTopOfStackWithChoices(g, agents, &TurnLog{})
		if agent.mayChoices != 1 {
			t.Fatalf("may-draw choices = %d, want 1", agent.mayChoices)
		}
		if !g.Players[game.Player1].Hand.Contains(drawID) {
			t.Fatal("accepting Tenured Concocter's may-draw did not draw the top card")
		}
		top, ok := g.Stack.Peek()
		if !ok || top.ID != targetSpellID || top.Kind != game.StackSpell {
			t.Fatalf("targeting spell after Tenured's trigger = %+v, want it still on stack", top)
		}
		engine.resolveTopOfStack(g, &TurnLog{})
		if permanentForCard(g, cardID) != tenured {
			t.Fatal("Tenured Concocter left the battlefield after the repeated-target spell resolved")
		}
		if power, toughness := effectivePower(g, tenured), effectiveToughnessMust(t, g, tenured); power != 8 || toughness != 5 {
			t.Fatalf("Tenured Concocter after the two target clauses resolved = %d/%d, want 8/5", power, toughness)
		}
	})

	t.Run("Ulna_Alley_Shopkeep", func(t *testing.T) {
		registry := cards.NewDefaultRegistry()
		def, err := registry.LookupOracleID(ulnaAlleyShopkeepScenarioOracleID)
		if err != nil || def == nil || def.Name != "Ulna Alley Shopkeep" {
			t.Fatalf("checked Ulna Alley Shopkeep lookup = %v, %v", def, err)
		}
		bargainDef := registry.Lookup("Bargain")
		if bargainDef == nil {
			t.Fatal("registered Bargain is missing")
		}

		g := game.NewGame([game.NumPlayers]game.PlayerConfig{})
		engine := NewEngine(nil)
		setMainPhasePriority(g, game.Player1)
		cardID := addCardToHand(g, game.Player1, def)
		g.Players[game.Player1].ManaPool.Add(mana.C, 2)
		g.Players[game.Player1].ManaPool.Add(mana.B, 1)
		if !engine.applyAction(g, game.Player1, action.CastSpell(cardID, nil, 0, nil)) {
			t.Fatal("could not cast Ulna Alley Shopkeep for {2}{B}")
		}
		if g.Players[game.Player1].ManaPool.Total() != 0 {
			t.Fatalf("mana remaining after Ulna Alley Shopkeep cast = %d, want 0", g.Players[game.Player1].ManaPool.Total())
		}
		engine.resolveTopOfStack(g, &TurnLog{})
		shopkeep := permanentForCard(g, cardID)
		if shopkeep == nil {
			t.Fatal("Ulna Alley Shopkeep did not enter the battlefield")
		}
		if power, toughness := effectivePower(g, shopkeep), effectiveToughnessMust(t, g, shopkeep); power != 2 || toughness != 3 {
			t.Fatalf("Ulna Alley Shopkeep before life gain = %d/%d, want 2/3", power, toughness)
		}

		castLifeGainInfusionBargain(t, g, engine, bargainDef)
		if g.Players[game.Player1].Life != 47 {
			t.Fatalf("life after Bargain = %d, want 47", g.Players[game.Player1].Life)
		}
		if power, toughness := effectivePower(g, shopkeep), effectiveToughnessMust(t, g, shopkeep); power != 4 || toughness != 3 {
			t.Fatalf("Ulna Alley Shopkeep after life gain = %d/%d, want 4/3", power, toughness)
		}

		// This combat assertion is about menace, not summoning sickness; clear
		// the fixture marker while preserving the life-gain history used by Infusion.
		shopkeep.SummoningSick = false
		firstBlocker := addCombatCreaturePermanentWithPower(g, game.Player2, 2)
		secondBlocker := addCombatCreaturePermanentWithPower(g, game.Player2, 2)
		g.Turn.Phase = game.PhaseCombat
		g.Turn.Step = game.StepDeclareAttackers
		g.Turn.ActivePlayer = game.Player1
		g.Turn.PriorityPlayer = game.Player1
		g.Combat = &game.CombatState{}
		attack := action.DeclareAttackers([]game.AttackDeclaration{{
			Attacker: shopkeep.ObjectID,
			Target:   game.AttackTarget{Player: game.Player2},
		}})
		if !engine.applyDeclareAttackers(g, game.Player1, mustDeclareAttackersPayload(t, attack)) {
			t.Fatal("Ulna Alley Shopkeep could not attack in the combat scenario")
		}
		g.Turn.Step = game.StepDeclareBlockers
		g.Turn.PriorityPlayer = game.Player2
		singleBlocker := action.DeclareBlockers([]game.BlockDeclaration{{
			Blocker: firstBlocker.ObjectID, Blocking: shopkeep.ObjectID,
		}})
		if engine.applyDeclareBlockers(g, game.Player2, mustDeclareBlockersPayload(t, singleBlocker)) {
			t.Fatal("one creature legally blocked Ulna Alley Shopkeep with menace")
		}
		pair := action.DeclareBlockers([]game.BlockDeclaration{
			{Blocker: firstBlocker.ObjectID, Blocking: shopkeep.ObjectID},
			{Blocker: secondBlocker.ObjectID, Blocking: shopkeep.ObjectID},
		})
		if !engine.applyDeclareBlockers(g, game.Player2, mustDeclareBlockersPayload(t, pair)) {
			t.Fatal("two creatures could not block Ulna Alley Shopkeep with menace")
		}
	})
}
