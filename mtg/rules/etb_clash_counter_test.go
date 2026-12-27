package rules

import (
	"testing"

	"github.com/natefinch/council4/mtg/cards"
	"github.com/natefinch/council4/mtg/game"
	"github.com/natefinch/council4/mtg/game/action"
	"github.com/natefinch/council4/mtg/game/counter"
	"github.com/natefinch/council4/mtg/game/mana"
)

func TestETBClashCounterCreatures(t *testing.T) {
	t.Run("Adder-Staff Boggart", func(t *testing.T) {
		// Source review: pinned Oracle corpus 6da9ced0e19bd384771ab8f14051cc45a8dc90302082b875fa6e039d2399a1b4,
		// Adder-Staff Boggart (Oracle c95e75fb-2bf2-431c-b7ca-d84236bffe5c,
		// printing d116839f-6a3a-4a2e-a3ab-ea177c012746): "When this creature
		// enters, clash with an opponent. If you win, put a +1/+1 counter on
		// this creature." Reminder: "(Each clashing player reveals the top card
		// of their library, then puts that card on their choice of the top or
		// bottom. A player wins if their card had a greater mana value.)"
		// Scryfall rulings https://api.scryfall.com/cards/d116839f-6a3a-4a2e-a3ab-ea177c012746/rulings
		// queried 2026-12-26, no rulings. Official Comprehensive Rules effective
		// 2026-11-06, MagicCompRules 20261106.txt:
		// https://media.wizards.com/2026/downloads/MagicCompRules%2020261106.txt;
		// read 601.2a/f/h, 603.2, 603.6a, 122.1a, 701.30a-d. Casting puts the
		// creature on the stack and pays its cost; entering triggers the ability;
		// clash reveals simultaneously, choices follow APNAP order, and only a
		// strictly higher mana value wins; a +1/+1 counter raises P/T by one.
		_, permanent := castAndResolveETBClashCounter(
			t, "Adder-Staff Boggart", "c95e75fb-2bf2-431c-b7ca-d84236bffe5c", mana.R, 1,
		)
		requireCounterAfterWonClash(t, permanent)
	})

	t.Run("Nath's Elite", func(t *testing.T) {
		// Source review: pinned Oracle corpus 6da9ced0e19bd384771ab8f14051cc45a8dc90302082b875fa6e039d2399a1b4,
		// Nath's Elite (Oracle 2445fb97-a9c9-4078-8a8e-64b8c3951c4a, printing
		// f2a2b029-02ba-46b0-88a2-99025727cc56): "All creatures able to block
		// this creature do so. When this creature enters, clash with an opponent.
		// If you win, put a +1/+1 counter on this creature." The exact Oracle
		// reminder is "(Each clashing player reveals the top card of their
		// library, then puts that card on their choice of the top or bottom. A
		// player wins if their card had a greater mana value.)" Scryfall rulings
		// https://api.scryfall.com/cards/f2a2b029-02ba-46b0-88a2-99025727cc56/rulings
		// queried 2026-12-26, no rulings. Official CR effective 2026-11-06,
		// MagicCompRules 20261106.txt:
		// https://media.wizards.com/2026/downloads/MagicCompRules%2020261106.txt:
		// read 101.4, 117.1a, 122.1a, 302.6, 509.1a-c, 601.2a/f-h, 603.2, 603.6a,
		// 608.2c-d, 701.30a-d. These require casting and paying the printed cost;
		// an enters trigger resolves its instructions, the chosen opponent and
		// Nath's Elite clash via simultaneous reveals/APNAP placement, only a
		// strictly greater mana value wins, and all able blockers must block.
		g, permanent := castAndResolveETBClashCounter(
			t, "Nath's Elite", "2445fb97-a9c9-4078-8a8e-64b8c3951c4a", mana.G, 4,
		)
		requireCounterAfterWonClash(t, permanent)

		permanent.SummoningSick = false // Model a later combat after the entry turn.
		blockers := []*game.Permanent{
			addCombatCreaturePermanentWithPower(g, game.Player2, 2),
			addCombatCreaturePermanentWithPower(g, game.Player2, 3),
		}
		setCardScenarioCombat(g, game.Player1, game.Player2, permanent)
		none := action.DeclareBlockersAction{}
		one := action.DeclareBlockersAction{Blockers: []game.BlockDeclaration{
			{Blocker: blockers[0].ObjectID, Blocking: permanent.ObjectID},
		}}
		both := action.DeclareBlockersAction{Blockers: []game.BlockDeclaration{
			{Blocker: blockers[0].ObjectID, Blocking: permanent.ObjectID},
			{Blocker: blockers[1].ObjectID, Blocking: permanent.ObjectID},
		}}
		combat := combatEngine{}
		if combat.blockersLegal(g, game.Player2, none) {
			t.Fatal("Nath's Elite did not require an able creature to block")
		}
		if combat.blockersLegal(g, game.Player2, one) {
			t.Fatal("Nath's Elite did not require every able creature to block")
		}
		if !combat.blockersLegal(g, game.Player2, both) {
			t.Fatal("blocking Nath's Elite with every able creature was illegal")
		}
	})

	t.Run("Oaken Brawler", func(t *testing.T) {
		// Source review: pinned Oracle corpus 6da9ced0e19bd384771ab8f14051cc45a8dc90302082b875fa6e039d2399a1b4,
		// Oaken Brawler (Oracle 819351c6-b0d6-42dc-9bd9-d1a3851aad7c, printing
		// e9fdb060-8f4d-453a-9516-92c390fbc85a): "When this creature enters,
		// clash with an opponent. If you win, put a +1/+1 counter on this
		// creature." The exact Oracle reminder is "(Each clashing player reveals
		// the top card of their library, then puts that card on their choice of
		// the top or bottom. A player wins if their card had a greater mana
		// value.)" Scryfall rulings
		// https://api.scryfall.com/cards/e9fdb060-8f4d-453a-9516-92c390fbc85a/rulings
		// queried 2026-12-26, no rulings. Official CR effective 2026-11-06,
		// MagicCompRules 20261106.txt:
		// https://media.wizards.com/2026/downloads/MagicCompRules%2020261106.txt:
		// read 101.4, 117.1a, 122.1a, 601.2a/f-h, 603.2, 603.6a, 608.2c-d,
		// 701.30a-d. These require a paid creature cast, its ETB trigger to
		// resolve, a chosen opponent and simultaneous clash with APNAP placement,
		// and a +1/+1 counter only after its controller strictly wins.
		_, permanent := castAndResolveETBClashCounter(
			t, "Oaken Brawler", "819351c6-b0d6-42dc-9bd9-d1a3851aad7c", mana.W, 3,
		)
		requireCounterAfterWonClash(t, permanent)
	})

	t.Run("Paperfin Rascal", func(t *testing.T) {
		// Source review: pinned Oracle corpus 6da9ced0e19bd384771ab8f14051cc45a8dc90302082b875fa6e039d2399a1b4,
		// Paperfin Rascal (Oracle bdec1d22-2f89-424b-b48f-46c9158943af, printing
		// a439c0ca-0cb2-4293-825e-1a72159953b9): "When this creature enters,
		// clash with an opponent. If you win, put a +1/+1 counter on this
		// creature." The exact Oracle reminder is "(Each clashing player reveals
		// the top card of their library, then puts that card on their choice of
		// the top or bottom. A player wins if their card had a greater mana
		// value.)" Scryfall rulings
		// https://api.scryfall.com/cards/a439c0ca-0cb2-4293-825e-1a72159953b9/rulings
		// queried 2026-12-26, no rulings. Official CR effective 2026-11-06,
		// MagicCompRules 20261106.txt:
		// https://media.wizards.com/2026/downloads/MagicCompRules%2020261106.txt:
		// read 101.4, 117.1a, 122.1a, 601.2a/f-h, 603.2, 603.6a, 608.2c-d,
		// 701.30a-d. These require a paid creature cast, its ETB trigger to
		// resolve, a chosen opponent and simultaneous clash with APNAP placement,
		// and a +1/+1 counter only after its controller strictly wins.
		_, permanent := castAndResolveETBClashCounter(
			t, "Paperfin Rascal", "bdec1d22-2f89-424b-b48f-46c9158943af", mana.U, 2,
		)
		requireCounterAfterWonClash(t, permanent)
	})

	t.Run("Bog Hoodlums", func(t *testing.T) {
		// Source review: pinned Oracle corpus 6da9ced0e19bd384771ab8f14051cc45a8dc90302082b875fa6e039d2399a1b4,
		// Bog Hoodlums (Oracle c48ce36d-46c3-4432-8711-1b10f12efc90, printing
		// f2459953-a4b5-4a9c-85ed-928b684d7240): "This creature can't block.
		// When this creature enters, clash with an opponent. If you win, put a
		// +1/+1 counter on this creature." The exact Oracle reminder is "(Each
		// clashing player reveals the top card of their library, then puts that
		// card on their choice of the top or bottom. A player wins if their card
		// had a greater mana value.)" Scryfall rulings
		// https://api.scryfall.com/cards/f2459953-a4b5-4a9c-85ed-928b684d7240/rulings
		// queried 2026-12-26, no rulings. Official CR effective 2026-11-06,
		// MagicCompRules 20261106.txt:
		// https://media.wizards.com/2026/downloads/MagicCompRules%2020261106.txt:
		// read 101.4, 117.1a, 122.1a, 509.1a-b, 601.2a/f-h, 603.2, 603.6a,
		// 608.2c-d, 701.30a-d. These require a paid creature cast, its ETB
		// trigger to resolve, one chosen opponent's clash, a counter after a
		// strict win, and an otherwise legal block to fail because this creature
		// has a blocking restriction.
		g, permanent := castAndResolveETBClashCounter(
			t, "Bog Hoodlums", "c48ce36d-46c3-4432-8711-1b10f12efc90", mana.B, 5,
		)
		requireCounterAfterWonClash(t, permanent)

		attacker := addCombatCreaturePermanentWithPower(g, game.Player2, 2)
		setCardScenarioCombat(g, game.Player2, game.Player1, attacker)
		block := action.DeclareBlockersAction{Blockers: []game.BlockDeclaration{{
			Blocker: permanent.ObjectID, Blocking: attacker.ObjectID,
		}}}
		def := g.CardInstances[permanent.CardInstanceID].Def
		staticAbilities := def.StaticAbilities
		def.StaticAbilities = nil
		combat := combatEngine{}
		if !combat.blockersLegal(g, game.Player1, block) {
			t.Fatal("Bog Hoodlums' block declaration was illegal before its restriction")
		}
		def.StaticAbilities = staticAbilities
		if combat.blockersLegal(g, game.Player1, block) {
			t.Fatal("Bog Hoodlums illegally blocked while its can't-block ability applied")
		}
	})
}

func castAndResolveETBClashCounter(
	t *testing.T,
	name, oracleID string,
	coloredMana mana.Color,
	genericMana int,
) (*game.Game, *game.Permanent) {
	t.Helper()
	registry := cards.NewDefaultRegistry()
	def, err := registry.LookupOracleID(oracleID)
	if err != nil {
		t.Fatalf("exact registry lookup for %s failed: %v", name, err)
	}
	if def.Name != name {
		t.Fatalf("Oracle ID %s resolved as %q, want %q", oracleID, def.Name, name)
	}

	engine := NewEngineWithPrograms(nil, registry.Programs())
	g := game.NewGame([game.NumPlayers]game.PlayerConfig{})
	addCardToLibrary(g, game.Player1, clashLibraryCard(name+" high reveal", 5))
	addCardToLibrary(g, game.Player2, clashLibraryCard(name+" low reveal", 1))
	cardID := addCardToHand(g, game.Player1, def)
	g.Players[game.Player1].ManaPool.Add(coloredMana, 1)
	g.Players[game.Player1].ManaPool.Add(mana.C, genericMana)
	setMainPhasePriority(g, game.Player1)
	if !engine.applyAction(g, game.Player1, action.CastSpell(cardID, nil, 0, nil)) {
		t.Fatalf("%s could not be cast for its printed mana cost", name)
	}
	if got := g.Players[game.Player1].ManaPool.Total(); got != 0 {
		t.Fatalf("%s left %d mana after casting; want exact printed cost paid", name, got)
	}

	agents := clashAgents(t, game.Player2, nil, nil)
	engine.resolveTopOfStackWithChoices(g, agents, &TurnLog{})
	if !engine.putTriggeredAbilitiesOnStackWithChoices(g, agents, &TurnLog{}) {
		t.Fatalf("%s's enters trigger was not put on the stack", name)
	}
	engine.resolveTopOfStackWithChoices(g, agents, &TurnLog{})

	permanent := permanentForCard(g, cardID)
	if permanent == nil {
		t.Fatalf("%s did not resolve onto the battlefield", name)
	}
	var won, lost bool
	for _, event := range g.Events {
		if event.Kind != game.EventClashed {
			continue
		}
		if event.Player == game.Player1 && event.ClashOpponent == game.Player2 && event.ClashWon {
			won = true
		}
		if event.Player == game.Player2 && event.ClashOpponent == game.Player1 && !event.ClashWon {
			lost = true
		}
	}
	if !won || !lost {
		t.Fatalf("%s did not resolve the chosen winning clash (won=%v lost=%v)", name, won, lost)
	}
	return g, permanent
}

func requireCounterAfterWonClash(t *testing.T, permanent *game.Permanent) {
	t.Helper()
	if got := permanent.Counters.Get(counter.PlusOnePlusOne); got != 1 {
		t.Fatalf("+1/+1 counters = %d, want 1 after winning the clash", got)
	}
}

func setCardScenarioCombat(g *game.Game, active, defender game.PlayerID, attacker *game.Permanent) {
	g.Turn.ActivePlayer = active
	g.Turn.Phase = game.PhaseCombat
	g.Turn.Step = game.StepDeclareBlockers
	g.Combat = &game.CombatState{Attackers: []game.AttackDeclaration{{
		Attacker: attacker.ObjectID,
		Target:   game.AttackTarget{Player: defender},
	}}}
}
