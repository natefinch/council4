package rules

import (
	"testing"

	"github.com/natefinch/council4/mtg/cards"
	"github.com/natefinch/council4/mtg/game"
	"github.com/natefinch/council4/mtg/game/action"
	"github.com/natefinch/council4/mtg/game/counter"
	"github.com/natefinch/council4/mtg/game/mana"
	"github.com/natefinch/council4/opt"
)

// Source review: pinned Oracle corpus SHA-256
// 6da9ced0e19bd384771ab8f14051cc45a8dc90302082b875fa6e039d2399a1b4 identifies
// Bristlepack Sentry (Oracle ID 05852d99-8f30-4318-913c-d0b1eaf8c222), printing
// revision 6aea6702-16a8-4073-9c83-fbea20a5fd32. Live Scryfall card data at
// https://api.scryfall.com/cards/6aea6702-16a8-4073-9c83-fbea20a5fd32 retrieved
// 2026-12-24 agrees with the pinned 1G 3/3 Plant Wolf text: “Defender / As long
// as you control a creature with power 4 or greater, this creature can attack as
// though it didn't have defender.” Its rulings URL
// https://api.scryfall.com/cards/6aea6702-16a8-4073-9c83-fbea20a5fd32/rulings
// returned two WotC rulings dated 2024-04-12:
// “Once Bristlepack Sentry has legally attacked, causing its last ability to not
// apply by removing other creatures from the battlefield or reducing the power
// of one or more creatures won’t cause Bristlepack Sentry to stop attacking.”
// “If you raise Bristlepack Sentry’s power to 4 or greater, it fulfills its own
// condition and it can attack as though it didn’t have defender.”
// Source review: pinned Oracle corpus SHA-256
// 6da9ced0e19bd384771ab8f14051cc45a8dc90302082b875fa6e039d2399a1b4 identifies
// Drowsing Tyrannodon (Oracle ID ee811356-ef6a-4972-b827-32c2d329b3c3), printing
// revision 288b056a-ea80-4fdc-990d-0ee1e9a7bf64. Live Scryfall card data at
// https://api.scryfall.com/cards/288b056a-ea80-4fdc-990d-0ee1e9a7bf64 retrieved
// 2026-12-24 agrees with the pinned 1G 3/3 Dinosaur text: “Defender (This
// creature can't attack.) / As long as you control a creature with power 4 or
// greater, this creature can attack as though it didn't have defender.” Its rulings URL
// https://api.scryfall.com/cards/288b056a-ea80-4fdc-990d-0ee1e9a7bf64/rulings
// returned two WotC rulings dated 2020-06-23:
// “Once Drowsing Tyrannodon has attacked, it will remain an attacking creature
// even if you no longer control a creature with power 4 or greater.”
// “If you raise Drowsing Tyrannodon's power to 4 or greater, it will allow itself
// to attack.”
//
// The corpus rules pin is 2026-09-25. Read the official Wizards document
// https://media.wizards.com/2026/downloads/MagicCompRules%2020260925.docx,
// SHA-256 201037368d45407f271733a0575b756b3a868ce5e8024cf24aa1f30d48ecb960,
// effective September 25, 2026: 601.2/601.2a/f/h require casting from hand,
// determining and paying the printed cost; 604.1 and 611.3a-b make the
// conditional static ability live while its source is on the battlefield;
// 208.1 and 613.1 require the selection to use current power; 508.1a/c check
// whether the creature can attack at declaration; 702.3a-b define Defender as a
// static ability that prevents attacking; 609.4 confines the “as though”
// permission to that restriction. For the self-power ruling, 122.1a and 613.4c
// say a +1/+1 counter adds power in layer 7c. Also read those passages in the
// current official rules page's TXT, effective November 6, 2026:
// https://media.wizards.com/2026/downloads/MagicCompRules%2020261106.txt
// (SHA-256 524f5195a1e5f54bb13c735edf399ac717a4458e2713f398d1a3e6877186b829);
// the attack/Defender and live-condition behavior is unchanged.
func TestPowerThresholdDefenders(t *testing.T) {
	t.Run("Bristlepack_Sentry", func(t *testing.T) {
		registry := cards.NewDefaultRegistry()
		def, err := registry.LookupOracleID("05852d99-8f30-4318-913c-d0b1eaf8c222")
		if err != nil || def == nil || def.Name != "Bristlepack Sentry" {
			t.Fatalf("checked Bristlepack Sentry lookup = %v, %v", def, err)
		}

		g, engine, sentry := castPowerThresholdDefender(t, registry, def, game.Player1)
		addCombatCreaturePermanentWithPower(g, game.Player1, 3)
		addCombatCreaturePermanentWithPower(g, game.Player2, 4)
		startPowerThresholdCombat(g, game.Player1, sentry)

		attack := powerThresholdAttack(sentry, game.Player2)
		if containsAction(legalDeclareAttackersActions(g, game.Player1), attack) {
			t.Fatal("Bristlepack Sentry could attack without a qualifying creature it controls")
		}
		if engine.applyAction(g, game.Player1, attack) {
			t.Fatal("Engine accepted Bristlepack Sentry's attack without a controlled 4-power creature")
		}

		addCombatCreaturePermanentWithPower(g, game.Player1, 4)
		if !containsAction(legalDeclareAttackersActions(g, game.Player1), attack) {
			t.Fatal("Bristlepack Sentry was not offered as an attacker with a controlled 4-power creature")
		}
		if !engine.applyAction(g, game.Player1, attack) {
			t.Fatal("Engine rejected Bristlepack Sentry's now-legal attack")
		}
	})

	t.Run("Drowsing_Tyrannodon", func(t *testing.T) {
		registry := cards.NewDefaultRegistry()
		def, err := registry.LookupOracleID("ee811356-ef6a-4972-b827-32c2d329b3c3")
		if err != nil || def == nil || def.Name != "Drowsing Tyrannodon" {
			t.Fatalf("checked Drowsing Tyrannodon lookup = %v, %v", def, err)
		}

		g, engine, tyrannodon := castPowerThresholdDefender(t, registry, def, game.Player1)
		addCombatCreaturePermanentWithPower(g, game.Player2, 4)
		startPowerThresholdCombat(g, game.Player1, tyrannodon)

		attack := powerThresholdAttack(tyrannodon, game.Player2)
		if containsAction(legalDeclareAttackersActions(g, game.Player1), attack) {
			t.Fatal("Drowsing Tyrannodon could attack while its own power was below four")
		}
		if engine.applyAction(g, game.Player1, attack) {
			t.Fatal("Engine accepted Drowsing Tyrannodon's attack without a controlled 4-power creature")
		}

		if !addCountersToPermanent(g, tyrannodon, counter.PlusOnePlusOne, 1) {
			t.Fatal("could not put a +1/+1 counter on Drowsing Tyrannodon")
		}
		if got := effectivePower(g, tyrannodon); got != 4 {
			t.Fatalf("Drowsing Tyrannodon's power after the counter = %d, want 4", got)
		}
		if !containsAction(legalDeclareAttackersActions(g, game.Player1), attack) {
			t.Fatal("Drowsing Tyrannodon did not qualify itself after reaching four power")
		}
		if !engine.applyAction(g, game.Player1, attack) {
			t.Fatal("Engine rejected Drowsing Tyrannodon's now-legal attack")
		}
	})
}

func castPowerThresholdDefender(t *testing.T, registry *cards.Registry, def *game.CardDef, player game.PlayerID) (*game.Game, *Engine, *game.Permanent) {
	t.Helper()
	g := game.NewGame([game.NumPlayers]game.PlayerConfig{})
	engine := NewEngineWithPrograms(nil, registry.Programs())
	cardID := addCardToHand(g, player, def)
	g.Players[player].ManaPool.Add(mana.C, 1)
	g.Players[player].ManaPool.Add(mana.G, 1)
	setMainPhasePriority(g, player)
	if !engine.applyAction(g, player, action.CastSpell(cardID, nil, 0, nil)) {
		t.Fatalf("%s could not be cast for {1}{G}", def.Name)
	}
	if !g.Players[player].ManaPool.IsEmpty() {
		t.Fatalf("mana after casting %s = %v, want empty", def.Name, g.Players[player].ManaPool)
	}
	engine.resolveTopOfStack(g, &TurnLog{})

	for _, permanent := range g.Battlefield {
		if permanent.CardInstanceID == cardID {
			return g, engine, permanent
		}
	}
	t.Fatalf("%s did not resolve onto the battlefield", def.Name)
	return nil, nil, nil
}

func startPowerThresholdCombat(g *game.Game, player game.PlayerID, attacker *game.Permanent) {
	g.Turn.ActivePlayer = player
	g.Turn.PriorityPlayer = player
	g.Turn.TurnNumber++
	g.Turn.Phase = game.PhaseCombat
	g.Turn.Step = game.StepDeclareAttackers
	g.Combat = &game.CombatState{}
	attacker.SummoningSick = false
	attacker.SicknessController = opt.Val(player)
}

func powerThresholdAttack(attacker *game.Permanent, defender game.PlayerID) action.Action {
	return action.DeclareAttackers([]game.AttackDeclaration{{
		Attacker: attacker.ObjectID,
		Target:   game.AttackTarget{Player: defender},
	}})
}
