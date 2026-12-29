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

// Source review: pinned corpus 6da9ced0e19bd384771ab8f14051cc45a8dc90302082b875fa6e039d2399a1b4,
// Helitrooper Oracle ID a2900c79-8e55-49f9-b548-5890a753932e, FIC 22 printing
// 2073f387-9cdd-4184-8704-e6031c934b6d. Its Oracle text is {1}{W}, 1/2
// Human Soldier with flying; an attack trigger grants flying until end of turn
// to another target attacking creature; and Equip abilities its controller
// activates targeting this permanent cost {2} less.
// https://api.scryfall.com/cards/2073f387-9cdd-4184-8704-e6031c934b6d/rulings
// returned two WotC rulings dated 2025-06-06: only generic mana in an Equip
// cost targeting Helitrooper is reduced (not colored mana), and reconfigure is
// not Equip while restricted/variant Equip abilities still qualify.
// Official Comprehensive Rules effective November 6, 2026:
// https://magic.wizards.com/en/rules (TXT:
// https://media.wizards.com/2026/downloads/MagicCompRules%2020261106.txt).
// Read CR 201.5 (self-reference identifies this object); 508.1m and 603.3d
// (attacker triggers and target announcement); 604.1-2 (static abilities and
// their continuous effects); 608.2b (target legality on resolution); 611.2a,c
// (duration and the object affected by a resolving continuous effect); 702.9a-b
// (flying); 602.2b and 601.2c,f-h (ability targets, total cost and payment);
// 118.7a (generic-only reduction); and 702.6a,c,d (Equip and variants).
// These require the attack trigger to target a distinct creature that is
// attacking when announced, grant that target flying until end of turn, and
// reduce only generic mana on this controller's Equip activations targeting
// this exact Helitrooper.
const helitrooperScenarioOracleID = "a2900c79-8e55-49f9-b548-5890a753932e"

type helitrooperTargetPolicy struct {
	simPassPolicy
	t              *testing.T
	source, target game.Target
	choices        int
}

func (p *helitrooperTargetPolicy) ChooseChoice(_ PlayerObservation, request game.ChoiceRequest) []int {
	if request.Kind != game.ChoiceTarget {
		return request.DefaultSelection
	}
	for i, option := range request.Options {
		for _, target := range option.Targets {
			if target == p.source {
				p.t.Fatal("Helitrooper was offered as the 'another' attacking creature")
			}
			if target == p.target {
				p.choices++
				return []int{i}
			}
		}
	}
	p.t.Fatalf("attack trigger did not offer its other attacking target %v: %+v", p.target, request.Options)
	return nil
}

func TestHelitrooperTargetGatedEquipDiscount(t *testing.T) {
	t.Run("Helitrooper", func(t *testing.T) {
		registry := cards.NewDefaultRegistry()
		def, err := registry.LookupOracleID(helitrooperScenarioOracleID)
		if err != nil || def.Name != "Helitrooper" {
			t.Fatalf("exact Helitrooper registry lookup = %v, %v", def, err)
		}

		g := game.NewGame([game.NumPlayers]game.PlayerConfig{})
		engine := NewEngine(nil)
		helitrooperCard := addCardToHand(g, game.Player1, def)
		equipment := addCombatPermanent(g, game.Player1, &game.CardDef{CardFace: game.CardFace{
			Name:     "Test Equipment",
			Types:    []types.Card{types.Artifact},
			Subtypes: []types.Sub{types.Equipment},
			ActivatedAbilities: []game.ActivatedAbility{
				game.EquipActivatedAbility(cost.Mana{cost.O(3)}),
			},
		}})
		other := addCombatPermanent(g, game.Player1, &game.CardDef{CardFace: game.CardFace{
			Name:      "Other attacker",
			Types:     []types.Card{types.Creature},
			Power:     opt.Val(game.PT{Value: 2}),
			Toughness: opt.Val(game.PT{Value: 2}),
		}})
		untargetedOther := addCombatPermanent(g, game.Player1, &game.CardDef{CardFace: game.CardFace{
			Name:      "Untargeted attacker",
			Types:     []types.Card{types.Creature},
			Power:     opt.Val(game.PT{Value: 2}),
			Toughness: opt.Val(game.PT{Value: 2}),
		}})

		g.Players[game.Player1].ManaPool.Add(mana.C, 1)
		g.Players[game.Player1].ManaPool.Add(mana.W, 1)
		setMainPhasePriority(g, game.Player1)
		if !engine.applyAction(g, game.Player1, action.CastSpell(helitrooperCard, nil, 0, nil)) {
			t.Fatal("Helitrooper could not be cast for {1}{W}")
		}
		engine.resolveTopOfStack(g, nil)
		helitrooper := permanentForCard(g, helitrooperCard)
		if helitrooper == nil || !hasKeyword(g, helitrooper, game.Flying) {
			t.Fatal("Helitrooper did not enter with flying")
		}
		if got := g.Players[game.Player1].ManaPool.Total(); got != 0 {
			t.Fatalf("Helitrooper cast left %d mana, want 0 after paying {1}{W}", got)
		}

		// Treat the creatures as having been on the battlefield since the
		// beginning of the turn so the scenario can exercise the attack trigger.
		helitrooper.SummoningSick = false
		other.SummoningSick = false
		untargetedOther.SummoningSick = false
		g.Players[game.Player1].ManaPool.Add(mana.C, 1)
		discountedEquip := action.ActivateAbility(
			equipment.ObjectID, 0, []game.Target{game.PermanentTarget(helitrooper.ObjectID)}, 0,
		)
		fullPriceEquip := action.ActivateAbility(
			equipment.ObjectID, 0, []game.Target{game.PermanentTarget(other.ObjectID)}, 0,
		)
		legal := engine.legalActions(g, game.Player1)
		if !containsAction(legal, discountedEquip) || containsAction(legal, fullPriceEquip) {
			t.Fatal("with {1}, only Equip targeting Helitrooper should be affordable")
		}
		if !engine.applyAction(g, game.Player1, discountedEquip) || g.Players[game.Player1].ManaPool.Total() != 0 {
			t.Fatal("Equip targeting Helitrooper did not pay the reduced {1} cost")
		}
		engine.resolveTopOfStack(g, nil)
		if equipment.AttachedTo != opt.Val(helitrooper.ObjectID) {
			t.Fatal("discounted Equip did not attach to Helitrooper")
		}

		g.Turn.ActivePlayer, g.Turn.PriorityPlayer = game.Player1, game.Player1
		g.Turn.Phase, g.Turn.Step = game.PhaseCombat, game.StepDeclareAttackers
		g.Combat = &game.CombatState{}
		target := game.AttackTarget{Player: game.Player2}
		attackers := action.DeclareAttackers([]game.AttackDeclaration{
			{Attacker: helitrooper.ObjectID, Target: target},
			{Attacker: other.ObjectID, Target: target},
			{Attacker: untargetedOther.ObjectID, Target: target},
		})
		if !engine.applyAction(g, game.Player1, attackers) {
			t.Fatal("Helitrooper and the other creature could not attack")
		}
		agent := &helitrooperTargetPolicy{
			t:      t,
			source: game.PermanentTarget(helitrooper.ObjectID),
			target: game.PermanentTarget(other.ObjectID),
		}
		agents := simPassPolicies()
		agents[game.Player1] = agent
		if !engine.putTriggeredAbilitiesOnStackWithChoices(g, agents, &TurnLog{}) {
			t.Fatal("Helitrooper's attack trigger was not put on the stack")
		}
		engine.resolveTopOfStackWithChoices(g, agents, &TurnLog{})
		if agent.choices != 1 || !hasKeyword(g, other, game.Flying) ||
			hasKeyword(g, untargetedOther, game.Flying) {
			t.Fatalf("Helitrooper's attack trigger choices=%d, other flying=%t, stack=%d",
				agent.choices, hasKeyword(g, other, game.Flying), g.Stack.Size())
		}
	})
}
