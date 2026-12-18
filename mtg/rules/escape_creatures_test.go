package rules

import (
	"testing"

	"github.com/natefinch/council4/mtg/cards"
	"github.com/natefinch/council4/mtg/game"
	"github.com/natefinch/council4/mtg/game/action"
	"github.com/natefinch/council4/mtg/game/counter"
	"github.com/natefinch/council4/mtg/game/mana"
	"github.com/natefinch/council4/mtg/game/zone"
)

func registeredEscapeCreature(t *testing.T, oracleID, name string) *game.CardDef {
	t.Helper()
	def, err := cards.NewDefaultRegistry().LookupOracleID(oracleID)
	if err != nil {
		t.Fatalf("exact %s registry lookup failed: %v", name, err)
	}
	if def.Name != name {
		t.Fatalf("exact registry lookup returned %q, want %q", def.Name, name)
	}
	return def
}

func castEscapeCreatureNormally(t *testing.T, oracleID, name string, manaColor mana.Color, amount, power, toughness int) (*game.Game, *Engine, *game.Permanent) {
	t.Helper()
	def := registeredEscapeCreature(t, oracleID, name)
	g := game.NewGame([game.NumPlayers]game.PlayerConfig{})
	engine := NewEngine(nil)
	cardID := addCardToHand(g, game.Player1, def)
	g.Players[game.Player1].ManaPool.Add(manaColor, amount)
	setMainPhasePriority(g, game.Player1)
	if !engine.applyAction(g, game.Player1, action.CastSpell(cardID, nil, 0, nil)) {
		t.Fatalf("normal-cost cast of %s failed", name)
	}
	if !g.Players[game.Player1].ManaPool.IsEmpty() {
		t.Fatalf("normal-cost cast of %s did not spend the full mana cost", name)
	}
	engine.resolveTopOfStack(g, &TurnLog{})
	permanent := permanentByCardID(g, cardID)
	if permanent == nil {
		t.Fatalf("normal-cost %s did not enter the battlefield", name)
	}
	if got := permanent.Counters.Get(counter.PlusOnePlusOne); got != 0 {
		t.Fatalf("normally cast %s entered with %d +1/+1 counters, want 0", name, got)
	}
	if got := effectivePower(g, permanent); got != power {
		t.Fatalf("normally cast %s has power %d, want %d", name, got, power)
	}
	if got := effectiveToughnessMust(t, g, permanent); got != toughness {
		t.Fatalf("normally cast %s has toughness %d, want %d", name, got, toughness)
	}
	return g, engine, permanent
}

func castEscapeCreature(t *testing.T, oracleID, name string, manaColor mana.Color, amount int) (*game.Game, *Engine, *game.Permanent) {
	t.Helper()
	def := registeredEscapeCreature(t, oracleID, name)
	g := game.NewGame([game.NumPlayers]game.PlayerConfig{})
	engine := NewEngine(nil)
	cardID := addCardToGraveyard(g, game.Player1, def)
	fuel := escapeCounterFuel(g, 3)
	player := g.Players[game.Player1]
	player.ManaPool.Add(manaColor, amount)
	setMainPhasePriority(g, game.Player1)
	castFromGraveyardOrFail(t, g, engine, action.CastSpellFromZone(cardID, zone.Graveyard, nil, 0, nil))
	for _, other := range fuel {
		if !player.Exile.Contains(other) {
			t.Fatalf("Escape cast of %s did not exile fuel card %d", name, other)
		}
	}
	if !player.ManaPool.IsEmpty() {
		t.Fatalf("Escape cast of %s did not spend the full alternative cost", name)
	}
	if player.Graveyard.Contains(cardID) || player.Exile.Contains(cardID) {
		t.Fatalf("Escape cast of %s did not move the card from the graveyard to the stack", name)
	}
	engine.resolveTopOfStack(g, &TurnLog{})
	permanent := permanentByCardID(g, cardID)
	if permanent == nil {
		t.Fatalf("escaped %s did not enter the battlefield", name)
	}
	requireEscapeEntry(t, g, permanent, 1)
	return g, engine, permanent
}

// Source review: THB 148, Oracle 0ad557fc-6b7e-4f7e-b060-e3c8ec8acf6d,
// printing 7010ce26-16de-44cb-ba7e-3d904175b429; {1}{R}{R}, Creature — Phoenix 2/2.
// Pinned corpus and current
// Scryfall face agree. Oracle text (verbatim): "Flying, haste\n{2}{R}: This
// creature gets +2/+0 until end of turn.\nEscape—{2}{R}{R}, Exile three other
// cards from your graveyard. (You may cast this card from your graveyard for its
// escape cost.)\nThis creature escapes with a +1/+1 counter on it." Scryfall rulings
// https://api.scryfall.com/cards/7010ce26-16de-44cb-ba7e-3d904175b429/rulings
// retrieved 2026-12-18: seven WotC rulings, all dated 2020-01-24; they confirm
// Escape's ordinary casting permission, its additional cost and resolution.
// Official WotC CR effective 2026-11-06, verified through the official rules
// page and downloaded from
// https://media.wizards.com/2026/downloads/MagicCompRules%2020261106.txt; read
// 601.2a-i, 400.7d, 122.6, 602.2, 611.2a, 613.4c, 614.1c-d, 614.12, 702.9a-b,
// 702.10a-c, and 702.138a-c. They require paying the chosen alternative and
// additional costs, using Escape cast provenance for the entry replacement,
// applying the pump through end of turn, and allowing immediate attacks while
// flying blocks without flying or reach.
func TestPhoenixOfAshOwnText(t *testing.T) {
	castEscapeCreatureNormally(t, "0ad557fc-6b7e-4f7e-b060-e3c8ec8acf6d", "Phoenix of Ash", mana.R, 3, 2, 2)

	g, engine, phoenix := castEscapeCreature(t, "0ad557fc-6b7e-4f7e-b060-e3c8ec8acf6d", "Phoenix of Ash", mana.R, 4)
	if power, toughness := effectivePower(g, phoenix), effectiveToughnessMust(t, g, phoenix); power != 3 || toughness != 3 {
		t.Fatalf("escaped Phoenix of Ash is %d/%d, want 3/3", power, toughness)
	}

	g.Players[game.Player1].ManaPool.Add(mana.R, 3)
	setMainPhasePriority(g, game.Player1)
	if !engine.applyAction(g, game.Player1, action.ActivateAbility(phoenix.ObjectID, 0, nil, 0)) {
		t.Fatal("Phoenix of Ash's {2}{R} pump ability could not be activated")
	}
	engine.resolveTopOfStack(g, &TurnLog{})
	if power, toughness := effectivePower(g, phoenix), effectiveToughnessMust(t, g, phoenix); power != 5 || toughness != 3 {
		t.Fatalf("pumped Phoenix of Ash is %d/%d, want 5/3", power, toughness)
	}

	ordinaryAttacker := addCombatCreaturePermanentWithPower(g, game.Player1, 2)
	controlledSinceTurnBegan(g, ordinaryAttacker)
	blocker := addCombatCreaturePermanentWithPower(g, game.Player2, 2)
	g.Turn.Phase, g.Turn.Step = game.PhaseCombat, game.StepDeclareAttackers
	g.Turn.ActivePlayer, g.Turn.PriorityPlayer = game.Player1, game.Player1
	g.Combat = &game.CombatState{}
	attacks := action.DeclareAttackers([]game.AttackDeclaration{
		{Attacker: phoenix.ObjectID, Target: game.AttackTarget{Player: game.Player2}},
		{Attacker: ordinaryAttacker.ObjectID, Target: game.AttackTarget{Player: game.Player2}},
	})
	if !engine.applyDeclareAttackers(g, game.Player1, mustDeclareAttackersPayload(t, attacks)) {
		t.Fatal("newly cast Phoenix of Ash could not attack despite haste")
	}
	g.Turn.Step = game.StepDeclareBlockers
	if !blocksLegal(g, []game.BlockDeclaration{{Blocker: blocker.ObjectID, Blocking: ordinaryAttacker.ObjectID}}) {
		t.Fatal("the nonflying control creature was not legally blockable")
	}
	wallBlock := mustDeclareBlockersPayload(t, action.DeclareBlockers([]game.BlockDeclaration{{
		Blocker: blocker.ObjectID, Blocking: phoenix.ObjectID,
	}}))
	if engine.applyDeclareBlockers(g, game.Player2, wallBlock) {
		t.Fatal("Phoenix of Ash was blocked by a creature without flying or reach")
	}
}

// Source review: THB 163, Oracle a1418e8d-dea5-43e1-b041-3f6a88f9a6d7,
// printing a04eef82-fd53-41f4-9c7e-28b9ac039032; {1}{R}, Creature — Elemental Dog 3/1.
// Pinned corpus and current
// Scryfall face agree. Oracle text (verbatim): "This creature attacks each
// combat if able.\nEscape—{3}{R}, Exile three other cards from your graveyard.
// (You may cast this card from your graveyard for its escape cost.)\nThis
// creature escapes with a +1/+1 counter on it." Scryfall rulings
// https://api.scryfall.com/cards/a04eef82-fd53-41f4-9c7e-28b9ac039032/rulings
// retrieved 2026-12-18: eight WotC rulings, all dated 2020-01-24; one confirms
// the attack requirement does not force an attack when the creature cannot
// attack or doing so requires an unpaid cost. Official WotC CR effective
// 2026-11-06, verified through the official rules page and downloaded from
// https://media.wizards.com/2026/downloads/MagicCompRules%2020261106.txt; read
// 601.2a-i, 302.6, 400.7d, 122.6, 614.1c-d, 614.12, 508.1d, and 702.138a-c.
// These require the Escape alternative plus its additional cost and an entry
// counter only for an escaped permanent; 508.1d treats the printed ability as
// an attack requirement when an attack is legal.
func TestUnderworldRageHoundOwnText(t *testing.T) {
	g, engine, rageHound := castEscapeCreatureNormally(t, "a1418e8d-dea5-43e1-b041-3f6a88f9a6d7", "Underworld Rage-Hound", mana.R, 2, 3, 1)
	controlledSinceTurnBegan(g, rageHound)
	g.Turn.Phase, g.Turn.Step = game.PhaseCombat, game.StepDeclareAttackers
	g.Turn.ActivePlayer, g.Turn.PriorityPlayer = game.Player1, game.Player1
	g.Combat = &game.CombatState{}
	if engine.applyDeclareAttackers(g, game.Player1, mustDeclareAttackersPayload(t, action.DeclareAttackers(nil))) {
		t.Fatal("Underworld Rage-Hound did not require an attack when able")
	}
	attack := action.DeclareAttackers([]game.AttackDeclaration{{
		Attacker: rageHound.ObjectID, Target: game.AttackTarget{Player: game.Player2},
	}})
	if !engine.applyDeclareAttackers(g, game.Player1, mustDeclareAttackersPayload(t, attack)) {
		t.Fatal("Underworld Rage-Hound could not satisfy its attack requirement")
	}

	g, _, escaped := castEscapeCreature(t, "a1418e8d-dea5-43e1-b041-3f6a88f9a6d7", "Underworld Rage-Hound", mana.R, 4)
	if power, toughness := effectivePower(g, escaped), effectiveToughnessMust(t, g, escaped); power != 4 || toughness != 2 {
		t.Fatalf("escaped Underworld Rage-Hound is %d/%d, want 4/2", power, toughness)
	}
}

// Source review: THB 177, Oracle fe983088-6e0d-4544-90bd-f5ebb95c3418,
// printing 3afe6283-3642-4883-ac6e-83ae3280af9c; {2}{G}, Creature — Chimera 4/1.
// Pinned corpus and current
// Scryfall face agree. Oracle text (verbatim): "Escape—{4}{G}, Exile three
// other cards from your graveyard. (You may cast this card from your graveyard
// for its escape cost.)\nThis creature escapes with a +1/+1 counter on it."
// Scryfall rulings
// https://api.scryfall.com/cards/3afe6283-3642-4883-ac6e-83ae3280af9c/rulings
// retrieved 2026-12-18: seven WotC rulings, all dated 2020-01-24; they confirm
// Escape's permission, the alternative and additional costs, and normal
// resolution. Official WotC CR effective 2026-11-06, verified through the
// official rules page and downloaded from
// https://media.wizards.com/2026/downloads/MagicCompRules%2020261106.txt; read
// 601.2a-i, 400.7d, 122.6, 614.1c-d, 614.12, and 702.138a-c. These establish
// that the card must be cast from the graveyard using Escape, pay its three-card
// cost, and enter with the counter only when the escaped permanent enters.
func TestLoathsomeChimeraOwnText(t *testing.T) {
	castEscapeCreatureNormally(t, "fe983088-6e0d-4544-90bd-f5ebb95c3418", "Loathsome Chimera", mana.G, 3, 4, 1)

	g, _, chimera := castEscapeCreature(t, "fe983088-6e0d-4544-90bd-f5ebb95c3418", "Loathsome Chimera", mana.G, 5)
	if power, toughness := effectivePower(g, chimera), effectiveToughnessMust(t, g, chimera); power != 5 || toughness != 2 {
		t.Fatalf("escaped Loathsome Chimera is %d/%d, want 5/2", power, toughness)
	}
}
