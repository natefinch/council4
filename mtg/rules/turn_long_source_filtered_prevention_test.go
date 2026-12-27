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

// Source review: Thwart the Enemy, Oracle ID 5799baed-3457-4bf2-adf3-239a41dcc1c8,
// printing a7101f35-d8c9-4320-bffc-8bb25000d103. The pinned Oracle corpus
// (SHA-256 6da9ced0e19bd384771ab8f14051cc45a8dc90302082b875fa6e039d2399a1b4)
// and printing's rulings URL
// https://api.scryfall.com/cards/a7101f35-d8c9-4320-bffc-8bb25000d103/rulings
// were checked 2026-12-27; the response had no rulings. Oracle text:
// "Prevent all damage that would be dealt this turn by creatures your opponents
// control." The current official Wizards Comprehensive Rules, effective
// November 6, 2026, are linked from https://magic.wizards.com/en/rules and
// verified at https://media.wizards.com/2026/downloads/MagicCompRules%2020261106.txt.
// Read 120.1, 120.2a-b, 120.4b, 514.2, 609.7b, 611.2a, 614.1, 615.1,
// 615.1a, 615.2-4, and 615.6: a damage prevention effect watches for a
// qualifying damage event as it would happen, checks the source's properties
// then, prevents all matching damage regardless of recipient, and ends during
// cleanup at the end of this turn.

// Source review: Obscuring Haze, Oracle ID d0a31db0-69db-405c-99a3-945617900c54,
// printing 21c8e59c-edf1-4b4d-982d-3c891e7b96ba. The pinned Oracle corpus
// (SHA-256 6da9ced0e19bd384771ab8f14051cc45a8dc90302082b875fa6e039d2399a1b4)
// and printing's rulings URL
// https://api.scryfall.com/cards/21c8e59c-edf1-4b4d-982d-3c891e7b96ba/rulings
// were checked 2026-12-27. Oracle text: "If you control a commander, you may
// cast this spell without paying its mana cost. Prevent all damage that would
// be dealt this turn by creatures your opponents control." Its two WotC rulings,
// both dated 2020-04-17, say: "It doesn't matter whose commander you control.
// Any one will do. If you have two commanders, you just need to control one of
// them." and "Once you begin casting this spell, players can't take any other
// actions until you're done casting it. Notably, they can't try to remove the
// commander you control to make you pay its cost." The current official Wizards
// Comprehensive Rules, effective November 6, 2026, are linked from
// https://magic.wizards.com/en/rules and verified at
// https://media.wizards.com/2026/downloads/MagicCompRules%2020261106.txt.
// Read 120.1, 120.2a-b, 120.4b, 514.2, 601.2b, 601.2f, 609.7b, 611.2a,
// 614.1, 615.1, 615.1a, 615.2-4, 615.6, and 903.3: when a commander is
// controlled, its controller may choose the alternative free cost while
// announcing the spell; the damage prevention then behaves as for Thwart the
// Enemy for the rest of this turn.

// Source review: Deep Wood, Oracle ID 3f01f627-9fbd-470b-8001-974784ccf421,
// printing cfa04db1-bf4a-4824-9dc9-f5c510ba62bc. The pinned Oracle corpus
// (SHA-256 6da9ced0e19bd384771ab8f14051cc45a8dc90302082b875fa6e039d2399a1b4)
// and printing's rulings URL
// https://api.scryfall.com/cards/cfa04db1-bf4a-4824-9dc9-f5c510ba62bc/rulings
// were checked 2026-12-27; the response had no rulings. Oracle text:
// "Cast this spell only during the declare attackers step and only if you've
// been attacked this step. Prevent all damage that would be dealt to you this
// turn by attacking creatures." The current official Wizards Comprehensive
// Rules, effective November 6, 2026, are linked from
// https://magic.wizards.com/en/rules and verified at
// https://media.wizards.com/2026/downloads/MagicCompRules%2020261106.txt.
// Read 117.1a, 304.1, 120.1, 120.2a-b, 120.4b, 506.4, 508.1k, 508.6,
// 514.2, 609.7b, 611.2a, 614.1, 615.1-4, and 615.6: only a direct attack
// on the player satisfies the cast restriction; damage is prevented only if
// it would be dealt to that player by a creature still attacking (or last
// known to have been attacking when it left combat). The existing
// ControllerAttackedThisStep runtime checks PlayersAttacked, so this card stays
// unregistered under canonical blocker #3846. The gameplay probe is retained
// at .cardwork/probes/attacked_planeswalker_condition_probe_test.go.

// Source review: Heavy Fog, Oracle ID a2006755-8812-4aad-8567-e8df6e8923da,
// printing 3932b9a6-1e55-4651-a740-920c4177c435. The pinned Oracle corpus
// (SHA-256 6da9ced0e19bd384771ab8f14051cc45a8dc90302082b875fa6e039d2399a1b4)
// and printing's rulings URL
// https://api.scryfall.com/cards/3932b9a6-1e55-4651-a740-920c4177c435/rulings
// were checked 2026-12-27. Oracle text: "Cast this spell only during the
// declare attackers step and only if you've been attacked this step. Prevent
// all damage that would be dealt to you this turn by attacking creatures."
// Its three WotC rulings (2009-10-01) say: "If all the attacking creatures
// attack your planeswalkers, you can’t cast Heavy Fog. To cast it, a creature
// needs to have attacked you."; "Heavy Fog prevents only damage that would be
// dealt to you by attacking creatures. It won’t prevent damage attacking
// creatures would deal to creatures or planeswalkers you control."; and "Heavy
// Fog prevents all damage attacking creatures would deal to you this turn, not
// just combat damage. Noncombat damage from those creatures is prevented only
// if they’re still attacking at the time that damage would be dealt or, if the
// creature has left the battlefield by then, if it was an attacking creature
// at the time it left." The current official Wizards Comprehensive Rules,
// effective November 6, 2026, are linked from https://magic.wizards.com/en/rules
// and verified at https://media.wizards.com/2026/downloads/MagicCompRules%2020261106.txt.
// Read 117.1a, 304.1, 120.1, 120.2a-b, 120.4b, 506.4, 508.1k, 508.6,
// 514.2, 608.2h, 609.7b, 611.2a, 614.1, 615.1-4, and 615.6: a direct attack
// on the player is required; all damage to that player from an attacking
// creature is prevented, including noncombat damage while it is attacking and
// damage by its last-known attacker object if it left combat while attacking.
// The existing ControllerAttackedThisStep runtime checks PlayersAttacked, so
// this card stays unregistered under canonical blocker #3846. The gameplay
// probe is retained at .cardwork/probes/attacked_planeswalker_condition_probe_test.go.

func TestTurnLongSourceFilteredPrevention(t *testing.T) {
	t.Run("Thwart the Enemy", func(t *testing.T) {
		registry := cards.NewDefaultRegistry()
		def, err := registry.LookupOracleID("5799baed-3457-4bf2-adf3-239a41dcc1c8")
		if err != nil || def == nil || def.Name != "Thwart the Enemy" {
			t.Fatalf("checked Thwart the Enemy identity = %v, %v", def, err)
		}

		g := game.NewGame([game.NumPlayers]game.PlayerConfig{})
		cardID := addCardToHand(g, game.Player1, def)
		setMainPhasePriority(g, game.Player1)
		g.Players[game.Player1].ManaPool.Add(mana.C, 2)
		g.Players[game.Player1].ManaPool.Add(mana.G, 1)
		engine := NewEngineWithPrograms(nil, registry.Programs())
		if !engine.applyAction(g, game.Player1, action.CastSpell(cardID, nil, 0, nil)) {
			t.Fatal("Thwart the Enemy could not be cast for {2}{G}")
		}
		if got := g.Players[game.Player1].ManaPool.Total(); got != 0 {
			t.Fatalf("mana remaining after Thwart the Enemy = %d, want 0", got)
		}
		engine.resolveTopOfStack(g, &TurnLog{})

		opponentCreature := addCombatCreaturePermanentWithPower(g, game.Player2, 3)
		ownCreature := addCombatCreaturePermanentWithPower(g, game.Player1, 2)
		opponentArtifact := addCombatPermanent(g, game.Player2, &game.CardDef{CardFace: game.CardFace{
			Name:  "Opponent artifact source",
			Types: []types.Card{types.Artifact},
		}})
		victim := addCombatCreaturePermanentWithPower(g, game.Player1, 4)
		if dealt := dealPlayerDamage(
			g, opponentCreature.CardInstanceID, opponentCreature.ObjectID,
			game.Player2, game.Player1, 3, false,
		); dealt != 0 {
			t.Fatalf("opponent creature damage to player = %d, want 0", dealt)
		}
		if dealt := dealPermanentDamage(
			g, opponentCreature.CardInstanceID, opponentCreature.ObjectID,
			game.Player2, victim, 2, false,
		); dealt != 0 || victim.MarkedDamage != 0 {
			t.Fatalf("opponent creature damage to permanent = %d (marked %d), want 0", dealt, victim.MarkedDamage)
		}
		if dealt := dealPlayerDamage(
			g, ownCreature.CardInstanceID, ownCreature.ObjectID,
			game.Player1, game.Player2, 1, false,
		); dealt != 1 {
			t.Fatalf("own creature damage to opponent = %d, want 1", dealt)
		}
		if dealt := dealPlayerDamage(
			g, opponentArtifact.CardInstanceID, opponentArtifact.ObjectID,
			game.Player2, game.Player1, 1, false,
		); dealt != 1 {
			t.Fatalf("opponent noncreature damage to player = %d, want 1", dealt)
		}
	})

	t.Run("Obscuring Haze", func(t *testing.T) {
		registry := cards.NewDefaultRegistry()
		def, err := registry.LookupOracleID("d0a31db0-69db-405c-99a3-945617900c54")
		if err != nil || def == nil || def.Name != "Obscuring Haze" {
			t.Fatalf("checked Obscuring Haze identity = %v, %v", def, err)
		}

		g := game.NewGame([game.NumPlayers]game.PlayerConfig{})
		cardID := addCardToHand(g, game.Player1, def)
		setMainPhasePriority(g, game.Player1)
		engine := NewEngineWithPrograms(nil, registry.Programs())
		if engine.applyAction(g, game.Player1, action.CastSpell(cardID, nil, 0, nil)) {
			t.Fatal("Obscuring Haze was cast without a commander or enough mana")
		}

		commander := addCombatPermanent(g, game.Player1, &game.CardDef{CardFace: game.CardFace{
			Name:       "Test Commander",
			Supertypes: []types.Super{types.Legendary},
			Types:      []types.Card{types.Creature},
			Power:      opt.Val(game.PT{Value: 2}),
			Toughness:  opt.Val(game.PT{Value: 2}),
		}})
		g.CommanderIDs[commander.CardInstanceID] = true
		agents := [game.NumPlayers]PlayerAgent{
			game.Player1: &choiceOnlyAgent{choices: [][]int{{1}}},
		}
		if !engine.applyActionWithChoices(
			g,
			game.Player1,
			action.CastSpell(cardID, nil, 0, nil),
			agents,
			&TurnLog{},
		) {
			t.Fatal("Obscuring Haze could not be cast for free while its controller controlled a commander")
		}
		if got := g.Players[game.Player1].ManaPool.Total(); got != 0 {
			t.Fatalf("mana after free Obscuring Haze cast = %d, want 0", got)
		}
		engine.resolveTopOfStack(g, &TurnLog{})

		opponentCreature := addCombatCreaturePermanentWithPower(g, game.Player2, 3)
		if dealt := dealPlayerDamage(
			g, opponentCreature.CardInstanceID, opponentCreature.ObjectID,
			game.Player2, game.Player1, 3, false,
		); dealt != 0 {
			t.Fatalf("opponent creature damage after Obscuring Haze = %d, want 0", dealt)
		}
	})

	t.Run("Deep Wood", func(t *testing.T) {
		// Source review: Deep Wood, Oracle ID 3f01f627-9fbd-470b-8001-974784ccf421,
		// printing cfa04db1-bf4a-4824-9dc9-f5c510ba62bc. The pinned Oracle corpus
		// (SHA-256 6da9ced0e19bd384771ab8f14051cc45a8dc90302082b875fa6e039d2399a1b4)
		// and printing's rulings URL
		// https://api.scryfall.com/cards/cfa04db1-bf4a-4824-9dc9-f5c510ba62bc/rulings
		// were checked 2026-12-27; the response was empty. Oracle text:
		// "Cast this spell only during the declare attackers step and only if you've
		// been attacked this step. Prevent all damage that would be dealt to you
		// this turn by attacking creatures." The current official Wizards
		// Comprehensive Rules, effective November 6, 2026, are linked from
		// https://magic.wizards.com/en/rules and verified at
		// https://media.wizards.com/2026/downloads/MagicCompRules%2020261106.txt.
		// Read 117.1a, 304.1, 506.4, 508.1k, 508.2, 508.4, 508.6, 601.2f-h,
		// 120.1, 120.2a-b, 120.4b, 514.2, 609.7b, 611.2a, 615.1-4, and 615.6:
		// only a creature declared attacking the caster in this declare attackers
		// step satisfies the cast restriction; a creature put onto the battlefield
		// attacking has not "attacked." Once resolved, the spell prevents all
		// damage to its controller from creatures that are currently attacking,
		// including noncombat damage, until cleanup ends the effect.
		testAttackedThisStepDamagePrevention(
			t, "3f01f627-9fbd-470b-8001-974784ccf421", "Deep Wood",
		)
	})

	t.Run("Heavy Fog", func(t *testing.T) {
		// Source review: Heavy Fog, Oracle ID a2006755-8812-4aad-8567-e8df6e8923da,
		// printing 3932b9a6-1e55-4651-a740-920c4177c435. The pinned Oracle corpus
		// (SHA-256 6da9ced0e19bd384771ab8f14051cc45a8dc90302082b875fa6e039d2399a1b4)
		// and printing's rulings URL
		// https://api.scryfall.com/cards/3932b9a6-1e55-4651-a740-920c4177c435/rulings
		// were checked 2026-12-27. Oracle text:
		// "Cast this spell only during the declare attackers step and only if you've
		// been attacked this step. Prevent all damage that would be dealt to you
		// this turn by attacking creatures." Its three WotC rulings, all dated
		// 2009-10-01, say: "If all the attacking creatures attack your planeswalkers,
		// you can’t cast Heavy Fog. To cast it, a creature needs to have attacked
		// _you_."; "Heavy Fog prevents only damage that would be dealt to you by
		// attacking creatures. It won’t prevent damage attacking creatures would
		// deal to creatures or planeswalkers you control."; and "Heavy Fog prevents
		// all damage attacking creatures would deal to you this turn, not just
		// combat damage. Noncombat damage from those creatures is prevented only
		// if they’re still attacking at the time that damage would be dealt or, if
		// the creature has left the battlefield by then, if it was an attacking
		// creature at the time it left." The current official Wizards Comprehensive
		// Rules, effective November 6, 2026, are linked from
		// https://magic.wizards.com/en/rules and verified at
		// https://media.wizards.com/2026/downloads/MagicCompRules%2020261106.txt.
		// Read 117.1a, 304.1, 506.4, 508.1k, 508.2, 508.4, 508.6, 601.2f-h,
		// 120.1, 120.2a-b, 120.4b, 514.2, 608.2h, 609.7b, 611.2a, 615.1-4,
		// and 615.6: a direct declared attack on the caster is required; the
		// resolved prevention checks the source and player recipient as damage
		// happens, prevents noncombat damage while its source is attacking, and
		// uses last-known attacker information if the source has left the battlefield.
		testAttackedThisStepDamagePrevention(
			t, "a2006755-8812-4aad-8567-e8df6e8923da", "Heavy Fog",
		)
	})
}

func testAttackedThisStepDamagePrevention(t *testing.T, oracleID, name string) {
	t.Helper()

	registry := cards.NewDefaultRegistry()
	def, err := registry.LookupOracleID(oracleID)
	if err != nil || def == nil || def.Name != name {
		t.Fatalf("checked %s identity = %v, %v", name, def, err)
	}

	g := game.NewGame([game.NumPlayers]game.PlayerConfig{})
	attacker := addCombatCreaturePermanent(g, game.Player1)
	g.Turn.ActivePlayer = game.Player1
	attackPosition.set(g)
	g.Turn.PriorityPlayer = game.Player1
	g.Combat = &game.CombatState{}
	engine := NewEngineWithPrograms(nil, registry.Programs())
	if !engine.applyAction(g, game.Player1, action.DeclareAttackers([]game.AttackDeclaration{{
		Attacker: attacker.ObjectID,
		Target:   game.AttackTarget{Player: game.Player2},
	}})) {
		t.Fatalf("%s scenario could not declare the direct attack", name)
	}
	if !g.Combat.DeclaredPlayerAttacks[game.Player1][game.Player2] {
		t.Fatalf("%s scenario did not record a direct declared attack on its caster", name)
	}

	cardID := addCardToHand(g, game.Player2, def)
	g.Players[game.Player2].ManaPool.Add(mana.C, 1)
	g.Players[game.Player2].ManaPool.Add(mana.G, 1)
	g.Turn.PriorityPlayer = game.Player2
	cast := action.CastSpell(cardID, nil, 0, nil)
	if !containsAction(engine.legalActions(g, game.Player2), cast) {
		t.Fatalf("%s was not offered after its controller was directly attacked", name)
	}
	if !engine.applyAction(g, game.Player2, cast) {
		t.Fatalf("%s could not be cast for {1}{G} during declare attackers", name)
	}
	if got := g.Players[game.Player2].ManaPool.Total(); got != 0 {
		t.Fatalf("mana remaining after %s = %d, want 0", name, got)
	}
	engine.resolveTopOfStack(g, &TurnLog{})

	if dealt := dealPlayerDamage(
		g, attacker.CardInstanceID, attacker.ObjectID,
		game.Player1, game.Player2, 3, false,
	); dealt != 0 {
		t.Fatalf("%s did not prevent noncombat damage to its caster from the attacking creature: dealt %d", name, dealt)
	}
}
