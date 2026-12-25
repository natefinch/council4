package rules

import (
	"testing"

	"github.com/natefinch/council4/mtg/cards"
	"github.com/natefinch/council4/mtg/game"
	"github.com/natefinch/council4/mtg/game/action"
	"github.com/natefinch/council4/mtg/game/mana"
	"github.com/natefinch/council4/mtg/game/types"
	"github.com/natefinch/council4/opt"
)

// Source review: pinned Oracle corpus SHA-256 6da9ced0e19bd384771ab8f14051cc45a8dc90302082b875fa6e039d2399a1b4.
// Minion of Tevesh Szat Oracle ID 93fbf4a7-4283-4eec-afde-6780149b56df, printing/revision c234a73c-4257-47af-a710-29ab765a7b2d:
// "At the beginning of your upkeep, this creature deals 2 damage to you unless you pay {B}{B}. {T}: Target creature gets +3/-2 until end of turn."
// Scryfall rulings https://api.scryfall.com/cards/c234a73c-4257-47af-a710-29ab765a7b2d/rulings returned an empty data array on 2026-12-25.
// Read the official Wizards Comprehensive Rules effective 2026-11-06 at https://media.wizards.com/2026/downloads/MagicCompRules%2020261106.txt,
// linked by https://magic.wizards.com/en/rules. CR 109.5, 503.1a, 603.2b, 603.3, and 603.5 require the controller's upkeep trigger to stack and make the "unless" choice on resolution;
// 118.12a and 608.2g-h require the optional mana payment during resolution and make the creature—not its ability—the damage source;
// 120.1 and 120.3a require actual damage to the player; 115.1c, 602.2b, 302.6, and 514.2 govern the activated target, tap cost, and end-of-turn duration.
func TestMinionOfTeveshSzatUpkeepManaPaymentOrDamage(t *testing.T) {
	t.Run("Minion of Tevesh Szat", func(t *testing.T) {
		g := game.NewGame([game.NumPlayers]game.PlayerConfig{})
		engine := NewEngine(nil)
		source := castUpkeepManaPaymentDamageCard(t, g, engine, "93fbf4a7-4283-4eec-afde-6780149b56df", "Minion of Tevesh Szat", 4, mana.B, 3)

		target := addCombatPermanent(g, game.Player2, &game.CardDef{CardFace: game.CardFace{
			Name: "Minion Pump Target", Types: []types.Card{types.Creature},
			Power: opt.Val(game.PT{Value: 3}), Toughness: opt.Val(game.PT{Value: 4}),
		}})
		source.SummoningSick = false
		setMainPhasePriority(g, game.Player1)
		if !engine.applyAction(g, game.Player1, action.ActivateAbility(
			source.ObjectID, 0, []game.Target{game.PermanentTarget(target.ObjectID)}, 0,
		)) {
			t.Fatal("could not activate Minion of Tevesh Szat's {T} ability targeting a creature")
		}
		if !source.Tapped {
			t.Fatal("Minion of Tevesh Szat did not pay its tap cost")
		}
		engine.resolveTopOfStack(g, &TurnLog{})
		if got := effectivePower(g, target); got != 6 {
			t.Fatalf("target creature power = %d after activation, want 6", got)
		}
		if got, ok := effectiveToughness(g, target); !ok || got != 2 {
			t.Fatalf("target creature toughness = %d (present %v) after activation, want 2", got, ok)
		}

		g.Turn.ActivePlayer = game.Player2
		g.Turn.Step = game.StepUpkeep
		emitBeginningOfStepEvent(g, game.StepUpkeep)
		engine.putTriggeredAbilitiesOnStackWithChoices(g, simPassPolicies(), &TurnLog{})
		if got := g.Stack.Size(); got != 0 {
			t.Fatalf("Minion of Tevesh Szat triggered during the opponent's upkeep; stack has %d objects", got)
		}

		g.Players[game.Player1].Life = 40
		g.Players[game.Player1].ManaPool.Add(mana.B, 2)
		resolveUpkeepManaPaymentDamageChoice(t, g, engine, 1)
		if got := g.Players[game.Player1].Life; got != 40 {
			t.Fatalf("Player 1 life after paying {B}{B} = %d, want 40", got)
		}
		if got := g.Players[game.Player1].ManaPool.Total(); got != 0 {
			t.Fatalf("Player 1 mana after paying {B}{B} = %d, want 0", got)
		}

		g.Players[game.Player1].ManaPool.Add(mana.B, 2)
		resolveUpkeepManaPaymentDamageChoice(t, g, engine, 0)
		if got := g.Players[game.Player1].Life; got != 38 {
			t.Fatalf("Player 1 life after declining = %d, want 38 after 2 damage", got)
		}
		if got := g.Players[game.Player1].ManaPool.Total(); got != 2 {
			t.Fatalf("Player 1 mana after declining = %d, want 2", got)
		}
		assertUpkeepManaPaymentDamageEvent(t, g, source, game.Player1, 2)
	})
}

// Source review: pinned Oracle corpus SHA-256 6da9ced0e19bd384771ab8f14051cc45a8dc90302082b875fa6e039d2399a1b4.
// Force of Nature Oracle ID e3c4c27d-f263-4c69-a4fe-2928136ff68b, printing/revision 2fa16a96-8e70-4ab5-926c-edafaf5f5a63:
// "Trample (This creature can deal excess combat damage to the player or planeswalker it's attacking.) At the beginning of your upkeep, this creature deals 8 damage to you unless you pay {G}{G}{G}{G}."
// Scryfall rulings https://api.scryfall.com/cards/2fa16a96-8e70-4ab5-926c-edafaf5f5a63/rulings returned an empty data array on 2026-12-25.
// Read the official Wizards Comprehensive Rules effective 2026-11-06 at https://media.wizards.com/2026/downloads/MagicCompRules%2020261106.txt,
// linked by https://magic.wizards.com/en/rules. CR 109.5, 503.1a, 603.2b, 603.3, and 603.5 require the controller's upkeep trigger to stack and make the "unless" choice on resolution;
// 118.12a and 608.2g-h require the optional mana payment during resolution and make the creature—not its ability—the damage source;
// 120.1 and 120.3a require actual damage to the player; 702.19a-b define trample and require lethal damage to the blocker before excess combat damage may be assigned to the defending player.
func TestForceOfNatureUpkeepManaPaymentOrDamage(t *testing.T) {
	t.Run("Force of Nature", func(t *testing.T) {
		g := game.NewGame([game.NumPlayers]game.PlayerConfig{})
		engine := NewEngine(nil)
		source := castUpkeepManaPaymentDamageCard(t, g, engine, "e3c4c27d-f263-4c69-a4fe-2928136ff68b", "Force of Nature", 2, mana.G, 4)

		g.Players[game.Player1].Life = 40
		g.Players[game.Player1].ManaPool.Add(mana.G, 4)
		resolveUpkeepManaPaymentDamageChoice(t, g, engine, 1)
		if got := g.Players[game.Player1].Life; got != 40 {
			t.Fatalf("Player 1 life after paying {G}{G}{G}{G} = %d, want 40", got)
		}
		if got := g.Players[game.Player1].ManaPool.Total(); got != 0 {
			t.Fatalf("Player 1 mana after paying {G}{G}{G}{G} = %d, want 0", got)
		}

		g.Players[game.Player1].ManaPool.Add(mana.G, 4)
		resolveUpkeepManaPaymentDamageChoice(t, g, engine, 0)
		if got := g.Players[game.Player1].Life; got != 32 {
			t.Fatalf("Player 1 life after declining = %d, want 32 after 8 damage", got)
		}
		if got := g.Players[game.Player1].ManaPool.Total(); got != 4 {
			t.Fatalf("Player 1 mana after declining = %d, want 4", got)
		}
		assertUpkeepManaPaymentDamageEvent(t, g, source, game.Player1, 8)

		if !hasKeyword(g, source, game.Trample) {
			t.Fatal("Force of Nature did not have trample")
		}
		blocker := addCombatPermanent(g, game.Player2, &game.CardDef{CardFace: game.CardFace{
			Name: "Force of Nature Blocker", Types: []types.Card{types.Creature},
			Power: opt.Val(game.PT{Value: 2}), Toughness: opt.Val(game.PT{Value: 2}),
		}})
		g.Turn.Phase = game.PhaseCombat
		g.Turn.Step = game.StepCombatDamage
		g.Combat = &game.CombatState{
			Attackers: []game.AttackDeclaration{{
				Attacker: source.ObjectID,
				Target:   game.AttackTarget{Player: game.Player2},
			}},
			Blockers: []game.BlockDeclaration{{
				Blocker:  blocker.ObjectID,
				Blocking: source.ObjectID,
			}},
		}
		combatLog := TurnLog{}
		engine.resolveCombatDamage(g, &combatLog)
		if got := g.Players[game.Player2].Life; got != 34 {
			t.Fatalf("opponent life after blocked Force of Nature combat damage = %d, want 34 (6 trample damage)", got)
		}
		if len(combatLog.CombatDamage) != 1 || combatLog.CombatDamage[0].Damage != 6 {
			t.Fatalf("Force of Nature combat damage log = %+v, want 6 trample damage to the opponent", combatLog.CombatDamage)
		}
		lethalDamageAssignedToBlocker := false
		for _, damage := range combatLog.CreatureDamage {
			if damage.SourcePermanent == source.ObjectID && damage.DamagedPermanent == blocker.ObjectID && damage.Damage == 2 {
				lethalDamageAssignedToBlocker = true
				break
			}
		}
		if !lethalDamageAssignedToBlocker {
			t.Fatalf("blocker damage log = %+v, want Force of Nature to assign 2 lethal damage before trample", combatLog.CreatureDamage)
		}
	})
}

func castUpkeepManaPaymentDamageCard(t *testing.T, g *game.Game, engine *Engine, oracleID, name string, generic int, colored mana.Color, colorCount int) *game.Permanent {
	t.Helper()
	def, err := cards.NewDefaultRegistry().LookupOracleID(oracleID)
	if err != nil {
		t.Fatalf("default-registry lookup for %s failed: %v", name, err)
	}
	if def.Name != name {
		t.Fatalf("Oracle ID %s resolved to %q, want %q", oracleID, def.Name, name)
	}

	cardID := addCardToHand(g, game.Player1, def)
	g.Players[game.Player1].ManaPool.Add(mana.C, generic)
	g.Players[game.Player1].ManaPool.Add(colored, colorCount)
	setMainPhasePriority(g, game.Player1)
	if !engine.applyAction(g, game.Player1, action.CastSpell(cardID, nil, 0, nil)) {
		t.Fatalf("casting %s for its printed cost failed", name)
	}
	if got := g.Players[game.Player1].ManaPool.Total(); got != 0 {
		t.Fatalf("casting %s left %d mana, want its exact printed cost paid", name, got)
	}
	engine.resolveTopOfStack(g, &TurnLog{})
	source := permanentByCardID(g, cardID)
	if source == nil {
		t.Fatalf("%s did not resolve as a permanent", name)
	}
	return source
}

func resolveUpkeepManaPaymentDamageChoice(t *testing.T, g *game.Game, engine *Engine, choice int) {
	t.Helper()
	g.Turn.ActivePlayer = game.Player1
	g.Turn.Step = game.StepUpkeep
	emitBeginningOfStepEvent(g, game.StepUpkeep)
	if !engine.putTriggeredAbilitiesOnStackWithChoices(g, simPassPolicies(), &TurnLog{}) {
		t.Fatal("Player 1 upkeep did not trigger")
	}
	if got := g.Stack.Size(); got != 1 {
		t.Fatalf("Player 1 upkeep produced %d triggers, want 1", got)
	}
	decision := &choiceOnlyAgent{choices: [][]int{{choice}}}
	agents := simPassPolicies()
	agents[game.Player1] = decision
	engine.resolveTopOfStackWithChoices(g, agents, &TurnLog{})
	if decision.next != 1 {
		t.Fatal("the upkeep mana-payment choice was not offered")
	}
}

func assertUpkeepManaPaymentDamageEvent(t *testing.T, g *game.Game, source *game.Permanent, recipient game.PlayerID, amount int) {
	t.Helper()
	for _, event := range g.Events {
		if event.Kind == game.EventDamageDealt &&
			event.SourceID == source.CardInstanceID &&
			event.SourceObjectID == source.ObjectID &&
			event.Player == recipient &&
			event.DamageRecipient == game.DamageRecipientPlayer &&
			event.Amount == amount {
			return
		}
	}
	t.Fatalf("no %d-damage player event from permanent %d to player %v", amount, source.ObjectID, recipient)
}
