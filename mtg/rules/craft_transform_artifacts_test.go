package rules

import (
	"testing"

	"github.com/natefinch/council4/mtg/cards"
	"github.com/natefinch/council4/mtg/game"
	"github.com/natefinch/council4/mtg/game/action"
	"github.com/natefinch/council4/mtg/game/color"
	"github.com/natefinch/council4/mtg/game/mana"
	"github.com/natefinch/council4/mtg/game/types"
	"github.com/natefinch/council4/opt"
)

// Source review: pinned Oracle corpus SHA-256
// 6da9ced0e19bd384771ab8f14051cc45a8dc90302082b875fa6e039d2399a1b4;
// Oteclan Landmark // Oteclan Levitator (Oracle
// 2420828e-b886-42d3-81ba-8ee81b6e1eb8, printing
// 099a1d1c-72ba-468e-9385-8f93e1fce001) has front text “When this artifact
// enters, scry 2” and Craft with artifact {2}{W}; its back has flying and an
// attack trigger granting flying to a target attacking creature without flying.
// Retrieved four WotC rulings dated 2023-11-10 from
// https://api.scryfall.com/cards/099a1d1c-72ba-468e-9385-8f93e1fce001/rulings;
// the multiple-material ruling permits a mix of controlled permanents and
// graveyard cards. Official Comprehensive Rules effective 2026-11-06,
// https://magic.wizards.com/en/rules (TXT:
// https://media.wizards.com/2026/downloads/MagicCompRules%2020261106.txt):
// 702.167a-b define Craft payment/material zones, 307.5/602.2a-b/602.5d its
// sorcery timing and full activation payment, 712.6d/712.11a the transformed
// DFC return, 603.2/603.3a triggered abilities, 701.22a scry, 508.1m attack
// triggers, 702.9a flying, and 611.2c the resolving until-end-of-turn effect.

// Source review: pinned Oracle corpus SHA-256
// 6da9ced0e19bd384771ab8f14051cc45a8dc90302082b875fa6e039d2399a1b4;
// Idol of the Deep King // Sovereign's Macuahuitl (Oracle
// e7ba349e-b9c1-4373-b79f-755688138b7c, printing
// d1d8d8ef-c8b2-4e7c-89e4-b381dff20584) has flash, an enter trigger dealing
// 2 damage to any target, and Craft with artifact {2}{R}; the back Equipment
// attaches to a target creature you control, grants +2/+0, and has Equip {2}.
// Retrieved four WotC rulings dated 2023-11-10 from
// https://api.scryfall.com/cards/d1d8d8ef-c8b2-4e7c-89e4-b381dff20584/rulings;
// the multiple-material ruling permits a mix of controlled permanents and
// graveyard cards. Official Comprehensive Rules effective 2026-11-06,
// https://magic.wizards.com/en/rules (TXT:
// https://media.wizards.com/2026/downloads/MagicCompRules%2020261106.txt):
// 702.8a defines flash, 115.1 defines targets, 120.3a damage to a player,
// 603.2/603.3a triggered abilities, 702.167a-b Craft,
// 307.5/602.2a-b/602.5d its timing/payment, 712.6d/712.11a the transformed DFC
// return, 301.5/701.3a attachment legality, 702.6a Equip, 611.3a static
// effects, and 613.4c power/toughness modification.

const (
	oteclanLandmarkScenarioOracleID   = "2420828e-b886-42d3-81ba-8ee81b6e1eb8"
	idolOfTheDeepKingScenarioOracleID = "e7ba349e-b9c1-4373-b79f-755688138b7c"
)

type craftArtifactScenarioAgent struct {
	simPassPolicy
	t             *testing.T
	targets       []game.Target
	targetChoices int
	scryChoices   int
}

func (a *craftArtifactScenarioAgent) ChooseChoice(_ PlayerObservation, request game.ChoiceRequest) []int {
	switch request.Kind {
	case game.ChoiceScry:
		a.scryChoices++
		if len(request.Options) != 2 {
			a.t.Fatalf("scry options = %d, want top two cards", len(request.Options))
		}
		return request.DefaultSelection
	case game.ChoiceTarget:
		if a.targetChoices >= len(a.targets) {
			a.t.Fatalf("unexpected target choice: %+v", request)
		}
		want := a.targets[a.targetChoices]
		for i, option := range request.Options {
			for _, target := range option.Targets {
				if target == want {
					a.targetChoices++
					return []int{i}
				}
			}
		}
		a.t.Fatalf("target choice did not offer %v: %+v", want, request.Options)
	}
	return request.DefaultSelection
}

func registeredCraftTransformCard(t *testing.T, oracleID, frontName, backName string) (*cards.Registry, *game.CardDef) {
	t.Helper()
	registry := cards.NewDefaultRegistry()
	def, err := registry.LookupOracleID(oracleID)
	if err != nil {
		t.Fatalf("exact Oracle-ID lookup failed: %v", err)
	}
	if def.Name != frontName || !def.Back.Exists || def.Back.Val.Name != backName {
		t.Fatalf("registered faces = %q // %q, want %q // %q",
			def.Name, def.Back.Val.Name, frontName, backName)
	}
	return registry, def
}

func TestOteclanLandmarkScenario(t *testing.T) {
	t.Run("Oteclan_Landmark", func(t *testing.T) {
		registry, def := registeredCraftTransformCard(
			t, oteclanLandmarkScenarioOracleID, "Oteclan Landmark", "Oteclan Levitator",
		)
		g := game.NewGame([game.NumPlayers]game.PlayerConfig{})
		engine := NewEngineWithPrograms(nil, registry.Programs())
		cardID := addCardToHand(g, game.Player1, def)
		addCardToLibrary(g, game.Player1, &game.CardDef{CardFace: game.CardFace{Name: "Scry card one"}})
		addCardToLibrary(g, game.Player1, &game.CardDef{CardFace: game.CardFace{Name: "Scry card two"}})
		g.Players[game.Player1].ManaPool.Add(mana.W, 1)
		setMainPhasePriority(g, game.Player1)
		if !engine.applyAction(g, game.Player1, action.CastSpell(cardID, nil, 0, nil)) {
			t.Fatal("Oteclan Landmark could not be cast for {W}")
		}
		engine.resolveTopOfStack(g, &TurnLog{})
		front := permanentForCard(g, cardID)
		if front == nil || front.Face != game.FaceFront {
			t.Fatal("Oteclan Landmark did not enter on its front face")
		}
		if !engine.putTriggeredAbilitiesOnStackWithChoices(g, simPassPolicies(), &TurnLog{}) {
			t.Fatal("Oteclan Landmark's scry trigger was not put on the stack")
		}
		agent := &craftArtifactScenarioAgent{t: t}
		agents := simPassPolicies()
		agents[game.Player1] = agent
		engine.resolveTopOfStackWithChoices(g, agents, &TurnLog{})
		if agent.scryChoices != 1 || countEventsOfKind(g.Events, game.EventScry) == 0 ||
			g.Players[game.Player1].Library.Size() != 2 {
			t.Fatal("Oteclan Landmark did not resolve its scry 2 enter trigger")
		}

		material := addCombatPermanent(g, game.Player1, &game.CardDef{CardFace: game.CardFace{
			Name:  "Controlled artifact material",
			Types: []types.Card{types.Artifact},
		}})
		g.Players[game.Player1].ManaPool.Add(mana.C, 2)
		g.Players[game.Player1].ManaPool.Add(mana.W, 1)
		craft := action.ActivateAbility(front.ObjectID, 0, nil, 0)
		if !containsAction(engine.legalActions(g, game.Player1), craft) ||
			!engine.applyAction(g, game.Player1, craft) {
			t.Fatal("Craft with artifact {2}{W} was not offered and paid with a controlled artifact")
		}
		if !g.Players[game.Player1].Exile.Contains(cardID) ||
			!g.Players[game.Player1].Exile.Contains(material.CardInstanceID) {
			t.Fatal("Craft did not exile Oteclan Landmark and its artifact material")
		}
		engine.resolveTopOfStack(g, &TurnLog{})
		levitator := permanentForCard(g, cardID)
		if levitator == nil || levitator.Face != game.FaceBack ||
			levitator.ObjectID == front.ObjectID || effectiveController(g, levitator) != game.Player1 ||
			!hasKeyword(g, levitator, game.Flying) ||
			effectivePower(g, levitator) != 1 || effectiveToughnessMust(t, g, levitator) != 4 {
			t.Fatalf("craft did not return Oteclan Levitator under its owner's control: %+v", levitator)
		}

		groundAttacker := addCombatPermanent(g, game.Player1, &game.CardDef{CardFace: game.CardFace{
			Name:      "Ground attacker",
			Types:     []types.Card{types.Creature},
			Power:     opt.Val(game.PT{Value: 2}),
			Toughness: opt.Val(game.PT{Value: 2}),
		}})
		otherGroundAttacker := addCombatPermanent(g, game.Player1, &game.CardDef{CardFace: game.CardFace{
			Name:      "Other ground attacker",
			Types:     []types.Card{types.Creature},
			Power:     opt.Val(game.PT{Value: 2}),
			Toughness: opt.Val(game.PT{Value: 2}),
		}})
		// Model a later turn after Craft returned it; it still attacks with its
		// printed ability and can grant flying to the other declared attacker.
		levitator.SummoningSick = false
		groundAttacker.SummoningSick = false
		otherGroundAttacker.SummoningSick = false
		g.Turn.ActivePlayer, g.Turn.PriorityPlayer = game.Player1, game.Player1
		g.Turn.Phase, g.Turn.Step = game.PhaseCombat, game.StepDeclareAttackers
		g.Combat = &game.CombatState{}
		target := game.AttackTarget{Player: game.Player2}
		attackers := action.DeclareAttackers([]game.AttackDeclaration{
			{Attacker: levitator.ObjectID, Target: target},
			{Attacker: groundAttacker.ObjectID, Target: target},
			{Attacker: otherGroundAttacker.ObjectID, Target: target},
		})
		if !engine.applyAction(g, game.Player1, attackers) {
			t.Fatalf("Oteclan Levitator and the ground creature could not attack: %s",
				summarizeLegalActions(g, engine.legalActions(g, game.Player1)))
		}
		agent.targets = []game.Target{game.PermanentTarget(groundAttacker.ObjectID)}
		agents[game.Player1] = agent
		if !engine.putTriggeredAbilitiesOnStackWithChoices(g, agents, &TurnLog{}) {
			t.Fatal("Oteclan Levitator's attack trigger was not put on the stack")
		}
		engine.resolveTopOfStackWithChoices(g, agents, &TurnLog{})
		if agent.targetChoices != 1 || !hasKeyword(g, groundAttacker, game.Flying) ||
			hasKeyword(g, otherGroundAttacker, game.Flying) {
			t.Fatal("Oteclan Levitator did not grant flying to the target attacking creature")
		}
	})
}

func TestIdolOfTheDeepKingScenario(t *testing.T) {
	t.Run("Idol_of_the_Deep_King", func(t *testing.T) {
		registry, def := registeredCraftTransformCard(
			t, idolOfTheDeepKingScenarioOracleID, "Idol of the Deep King", "Sovereign's Macuahuitl",
		)
		g := game.NewGame([game.NumPlayers]game.PlayerConfig{})
		engine := NewEngineWithPrograms(nil, registry.Programs())
		cardID := addCardToHand(g, game.Player1, def)
		startingOpponentLife := g.Players[game.Player2].Life
		g.Players[game.Player1].ManaPool.Add(mana.C, 2)
		g.Players[game.Player1].ManaPool.Add(mana.R, 1)
		g.Turn.ActivePlayer, g.Turn.PriorityPlayer = game.Player2, game.Player1
		g.Turn.Phase, g.Turn.Step = game.PhaseBeginning, game.StepUpkeep
		if !engine.applyAction(g, game.Player1, action.CastSpell(cardID, nil, 0, nil)) {
			t.Fatal("Idol of the Deep King with flash could not be cast during an opponent's upkeep")
		}
		engine.resolveTopOfStack(g, &TurnLog{})
		front := permanentForCard(g, cardID)
		if front == nil || front.Face != game.FaceFront {
			t.Fatal("Idol of the Deep King did not enter on its front face")
		}
		agent := &craftArtifactScenarioAgent{
			t:       t,
			targets: []game.Target{game.PlayerTarget(game.Player2)},
		}
		agents := simPassPolicies()
		agents[game.Player1] = agent
		if !engine.putTriggeredAbilitiesOnStackWithChoices(g, agents, &TurnLog{}) {
			t.Fatal("Idol of the Deep King's damage trigger was not put on the stack")
		}
		engine.resolveTopOfStackWithChoices(g, agents, &TurnLog{})
		if agent.targetChoices != 1 || g.Players[game.Player2].Life != startingOpponentLife-2 {
			t.Fatal("Idol of the Deep King did not deal 2 damage to its chosen target")
		}

		targetCreatureDef := &game.CardDef{CardFace: game.CardFace{
			Name:      "First equipment target",
			Types:     []types.Card{types.Creature},
			Power:     opt.Val(game.PT{Value: 2}),
			Toughness: opt.Val(game.PT{Value: 2}),
		}}
		firstCreature := addCombatPermanent(g, game.Player1, targetCreatureDef)
		material := addCombatPermanent(g, game.Player1, &game.CardDef{CardFace: game.CardFace{
			Name:  "Controlled artifact material",
			Types: []types.Card{types.Artifact},
		}})
		g.Turn.ActivePlayer, g.Turn.PriorityPlayer = game.Player1, game.Player1
		g.Turn.Phase, g.Turn.Step = game.PhasePrecombatMain, game.StepNone
		g.Players[game.Player1].ManaPool.Add(mana.C, 2)
		g.Players[game.Player1].ManaPool.Add(mana.R, 1)
		craft := action.ActivateAbility(front.ObjectID, 0, nil, 0)
		if !containsAction(engine.legalActions(g, game.Player1), craft) ||
			!engine.applyAction(g, game.Player1, craft) {
			t.Fatal("Craft with artifact {2}{R} was not offered and paid with a controlled artifact")
		}
		if !g.Players[game.Player1].Exile.Contains(cardID) ||
			!g.Players[game.Player1].Exile.Contains(material.CardInstanceID) {
			t.Fatal("Craft did not exile Idol of the Deep King and its artifact material")
		}
		engine.resolveTopOfStack(g, &TurnLog{})
		equipment := permanentForCard(g, cardID)
		if equipment == nil || equipment.Face != game.FaceBack ||
			equipment.ObjectID == front.ObjectID || effectiveController(g, equipment) != game.Player1 {
			t.Fatalf("craft did not return Sovereign's Macuahuitl under its owner's control: %+v", equipment)
		}
		if !engine.putTriggeredAbilitiesOnStackWithChoices(g, agents, &TurnLog{}) {
			t.Fatal("Sovereign's Macuahuitl's enter trigger was not put on the stack")
		}
		engine.resolveTopOfStackWithChoices(g, agents, &TurnLog{})
		if agent.targetChoices != 1 || !equipment.AttachedTo.Exists ||
			equipment.AttachedTo.Val != firstCreature.ObjectID || effectivePower(g, firstCreature) != 4 {
			t.Fatalf("Sovereign's Macuahuitl did not attach to its target and grant +2/+0: target choices=%d attached=%v power=%d stack=%d",
				agent.targetChoices, equipment.AttachedTo, effectivePower(g, firstCreature), g.Stack.Size())
		}

		secondCreature := addCombatPermanent(g, game.Player1, &game.CardDef{CardFace: game.CardFace{
			Name:      "Second equipment target",
			Types:     []types.Card{types.Creature},
			Power:     opt.Val(game.PT{Value: 2}),
			Toughness: opt.Val(game.PT{Value: 2}),
		}})
		g.Players[game.Player1].ManaPool.Add(mana.C, 2)
		equip := action.ActivateAbility(equipment.ObjectID, 0,
			[]game.Target{game.PermanentTarget(secondCreature.ObjectID)}, 0)
		if !containsAction(engine.legalActions(g, game.Player1), equip) ||
			!engine.applyAction(g, game.Player1, equip) {
			t.Fatal("Equip {2} was not offered and paid at sorcery timing")
		}
		engine.resolveTopOfStack(g, &TurnLog{})
		if !equipment.AttachedTo.Exists || equipment.AttachedTo.Val != secondCreature.ObjectID ||
			effectivePower(g, firstCreature) != 2 || effectivePower(g, secondCreature) != 4 ||
			effectiveToughnessMust(t, g, secondCreature) != 2 {
			t.Fatal("Equip did not move the +2/+0 bonus to the new creature")
		}

		if !def.Back.Exists || !def.Back.Val.HasSubtype(types.Equipment) ||
			!def.ColorIdentity.Contains(color.Red) || def.Back.Val.ManaCost.Exists {
			t.Fatal("registered back-face characteristics do not match the printed Equipment")
		}
	})
}
