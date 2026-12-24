package rules

import (
	"testing"

	"github.com/natefinch/council4/mtg/cards"
	"github.com/natefinch/council4/mtg/game"
	"github.com/natefinch/council4/mtg/game/action"
	"github.com/natefinch/council4/mtg/game/mana"
)

// Source review: Shinka Gatekeeper (Oracle ID 7792d3af-5c64-4d0a-a2b3-b903d787b0ab),
// printing 8fdaf49b-9524-4824-807e-c40fcb381742; exact Oracle text: "Whenever this
// creature is dealt damage, it deals that much damage to you." Scryfall card data
// and https://api.scryfall.com/cards/8fdaf49b-9524-4824-807e-c40fcb381742/rulings
// were retrieved 2026-12-24; the rulings response was empty. The official Magic rules
// page linked https://media.wizards.com/2026/downloads/MagicCompRules%2020261106.pdf,
// retrieved as .cardwork/source/MagicCompRules-20261106.pdf (SHA-256
// 1429daccbe12bd7d41958a487bca2e147d5f8c7d977630be7065d49d5eb9d26b). CR 2026-11-06
// §§601.2f-h require paying the printed casting cost; 120.4b/c and 603.2c/g require
// the trigger to follow damage actually dealt and preserve its amount. 120.5 and
// 608.2h/113.7a allow lethal damage to kill the source before its
// ability resolves, when it deals damage as its last-known self; 603.3a fixes its
// controller at trigger time; 120.3a makes the reflected player damage cause life loss.
func TestShinkaGatekeeperDamageBack(t *testing.T) {
	runDamageBackScenario(t, "7792d3af-5c64-4d0a-a2b3-b903d787b0ab", "Shinka Gatekeeper", 2, 1, false)
}

// Source review: Jackal Pup (Oracle ID 993e41e6-0643-4a1f-8ada-b7a4aae486d9),
// printing 9d8743b2-30e3-4d15-89fc-72974747aec5; exact Oracle text: "Whenever this
// creature is dealt damage, it deals that much damage to you." Scryfall card data
// and https://api.scryfall.com/cards/9d8743b2-30e3-4d15-89fc-72974747aec5/rulings
// were retrieved 2026-12-24; the rulings response was empty. The official Magic rules
// page linked https://media.wizards.com/2026/downloads/MagicCompRules%2020261106.pdf,
// retrieved as .cardwork/source/MagicCompRules-20261106.pdf (SHA-256
// 1429daccbe12bd7d41958a487bca2e147d5f8c7d977630be7065d49d5eb9d26b). CR 2026-11-06
// §§601.2f-h require paying the printed casting cost; 120.4b/c and 603.2c/g require
// the trigger to follow damage actually dealt and preserve its amount. 120.5 and
// 608.2h/113.7a allow lethal damage to kill the source before its
// ability resolves, when it deals damage as its last-known self; 603.3a fixes its
// controller at trigger time; 120.3a makes the reflected player damage cause life loss.
func TestJackalPupDamageBack(t *testing.T) {
	runDamageBackScenario(t, "993e41e6-0643-4a1f-8ada-b7a4aae486d9", "Jackal Pup", 0, 1, false)
}

// Source review: Firedrinker Satyr (Oracle ID bb107b33-ae2e-4d45-b537-1e6e25c66ec8),
// printing 683eaf5a-2f43-477f-b212-70ca5fe04f13; exact Oracle text: "Whenever this
// creature is dealt damage, it deals that much damage to you. {1}{R}: This creature
// gets +1/+0 until end of turn and deals 1 damage to you." Scryfall card data and
// https://api.scryfall.com/cards/683eaf5a-2f43-477f-b212-70ca5fe04f13/rulings were
// retrieved 2026-12-24; the response contains two WotC rulings dated 2013-09-15: the
// ability triggers on lethal damage (the 7/7 blocker example deals 7 to its controller),
// and the reflected damage is not combat damage. The official rules page linked
// https://media.wizards.com/2026/downloads/MagicCompRules%2020261106.pdf, retrieved as
// .cardwork/source/MagicCompRules-20261106.pdf (SHA-256
// 1429daccbe12bd7d41958a487bca2e147d5f8c7d977630be7065d49d5eb9d26b). CR 2026-11-06
// §§601.2f-h/602.2a-b require payment of the card and activation costs; 611.2a gives
// the pump its stated duration; 120.4b/c and 603.2c/g preserve the lethal damage event
// and its amount; 120.5 and 608.2h/113.7a let the source deal damage as its last-known
// self; 603.3a fixes its controller at trigger time; 120.3a makes player damage cause life loss.
func TestFiredrinkerSatyrActivationAndDamageBack(t *testing.T) {
	runDamageBackScenario(t, "bb107b33-ae2e-4d45-b537-1e6e25c66ec8", "Firedrinker Satyr", 0, 1, true)
}

func runDamageBackScenario(t *testing.T, oracleID, name string, generic, red int, activate bool) {
	t.Helper()
	g := game.NewGame([game.NumPlayers]game.PlayerConfig{})
	engine := NewEngine(nil)
	registry := cards.NewDefaultRegistry()
	def, err := registry.LookupOracleID(oracleID)
	if err != nil {
		t.Fatalf("lookup %s by Oracle ID: %v", name, err)
	}
	if def.Name != name {
		t.Fatalf("Oracle ID %s resolved to %q, want %q", oracleID, def.Name, name)
	}
	cardID := addCardToHand(g, game.Player1, def)
	setMainPhasePriority(g, game.Player1)
	for range generic {
		g.Players[game.Player1].ManaPool.Add(mana.C, 1)
	}
	for range red {
		g.Players[game.Player1].ManaPool.Add(mana.R, 1)
	}
	if !engine.applyAction(g, game.Player1, action.CastSpell(cardID, nil, 0, nil)) {
		t.Fatalf("could not cast %s for its printed mana cost", name)
	}
	if !g.Players[game.Player1].ManaPool.IsEmpty() {
		t.Fatalf("%s did not pay its printed mana cost", name)
	}
	engine.resolveTopOfStack(g, &TurnLog{})
	source := permanentForCard(g, cardID)
	if source == nil {
		t.Fatalf("%s did not resolve as a permanent", name)
	}

	wantLife := 33
	if activate {
		setMainPhasePriority(g, game.Player1)
		g.Players[game.Player1].ManaPool.Add(mana.C, 1)
		g.Players[game.Player1].ManaPool.Add(mana.R, 1)
		if !engine.applyAction(g, game.Player1, action.ActivateAbility(source.ObjectID, 0, nil, 0)) {
			t.Fatalf("could not pay %s's {1}{R} activation cost", name)
		}
		if !g.Players[game.Player1].ManaPool.IsEmpty() {
			t.Fatalf("%s did not pay its activation cost", name)
		}
		engine.resolveTopOfStack(g, &TurnLog{})
		if got := effectivePower(g, source); got != 3 {
			t.Fatalf("%s power after activation = %d, want 3", name, got)
		}
		if got := g.Players[game.Player1].Life; got != 39 {
			t.Fatalf("%s activation left controller at %d life, want 39", name, got)
		}
		activationDamageFound := false
		for _, event := range g.Events {
			if event.Kind == game.EventDamageDealt && event.SourceObjectID == source.ObjectID &&
				event.DamageRecipient == game.DamageRecipientPlayer && event.Amount == 1 &&
				event.Player == game.Player1 && !event.CombatDamage {
				activationDamageFound = true
			}
		}
		if !activationDamageFound {
			t.Fatalf("%s activation did not deal 1 noncombat damage from itself to its controller", name)
		}
		engine.applyStateBasedActionsWithDeaths(g)
		if engine.putTriggeredAbilitiesOnStack(g) {
			t.Fatalf("%s triggered when its activation dealt damage to its controller", name)
		}
		wantLife = 32
	}

	attacker := addCombatCreaturePermanentWithPower(g, game.Player2, 7)
	g.Combat = blockedCombat(attacker, source)
	engine.resolveCombatDamage(g, &TurnLog{})
	engine.applyStateBasedActionsWithDeaths(g)
	if _, present := permanentByObjectID(g, source.ObjectID); present {
		t.Fatalf("%s survived the lethal combat damage", name)
	}
	if !g.Players[game.Player1].Graveyard.Contains(source.CardInstanceID) {
		t.Fatalf("lethally damaged %s did not go to its owner's graveyard", name)
	}
	if !engine.putTriggeredAbilitiesOnStack(g) {
		t.Fatalf("%s did not trigger on the lethal damage", name)
	}
	stack := g.Stack.Objects()
	if len(stack) != 1 {
		t.Fatalf("%s put %d abilities on the stack after one damage event, want one", name, len(stack))
	}
	trigger := stack[0]
	if trigger.Kind != game.StackTriggeredAbility || trigger.SourceID != source.ObjectID || trigger.Controller != game.Player1 ||
		!trigger.HasTriggerEvent || trigger.TriggerEvent.Kind != game.EventDamageDealt ||
		trigger.TriggerEvent.PermanentID != source.ObjectID || trigger.TriggerEvent.Amount != 7 ||
		trigger.TriggerEvent.DamageRecipient != game.DamageRecipientPermanent || !trigger.TriggerEvent.CombatDamage {
		t.Fatalf("%s trigger = %+v, want its lethal 7 combat damage event", name, trigger)
	}
	engine.resolveTopOfStack(g, &TurnLog{})

	var reflected []game.Event
	for _, event := range g.Events {
		if event.Kind == game.EventDamageDealt && event.SourceObjectID == source.ObjectID &&
			event.DamageRecipient == game.DamageRecipientPlayer && event.Amount == 7 {
			reflected = append(reflected, event)
		}
	}
	if len(reflected) != 1 {
		t.Fatalf("%s reflected damage events = %d, want one", name, len(reflected))
	}
	if event := reflected[0]; event.Amount != 7 || event.Player != game.Player1 ||
		event.Controller != game.Player1 || event.CombatDamage {
		t.Fatalf("%s reflected damage event = %+v, want 7 noncombat damage from its last-known source to its controller", name, event)
	}
	if got := g.Players[game.Player1].Life; got != wantLife {
		t.Fatalf("%s controller life after reflected damage = %d, want %d", name, got, wantLife)
	}
}
