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

// Source review: pinned Oracle corpus SHA-256 6da9ced0e19bd384771ab8f14051cc45a8dc90302082b875fa6e039d2399a1b4:
// Rock Basilisk printing 79949237-dcce-4ac1-bdc6-7c6d8b5f5fde is {4}{R}{G},
// Creature — Basilisk 4/5, with “Whenever this creature blocks or becomes
// blocked by a non-Wall creature, destroy that creature at end of combat.”
// Cockatrice printing 4efcc6db-66bd-42c1-9a74-fd474f784232 is {3}{G}{G},
// Creature — Cockatrice 2/4, Flying, and that same trigger text. Thicket Basilisk
// printing 2ac6ded0-4ff0-4827-a870-1a7851cd37b0 is {3}{G}{G}, Creature —
// Basilisk 2/4, and that same trigger text. Rulings retrieved 2026-12-24:
// Rock Basilisk's
// https://api.scryfall.com/cards/79949237-dcce-4ac1-bdc6-7c6d8b5f5fde/rulings
// returned an empty data list. Cockatrice's
// https://api.scryfall.com/cards/4efcc6db-66bd-42c1-9a74-fd474f784232/rulings
// returned one WotC ruling (2004-10-04): “The ability destroys the creature at
// the end of the combat, which is after all first strike and normal damage
// dealing is done. This means that a creature may have to regenerate twice to
// survive the combat, once from damage and once again at end of combat.” Thicket
// Basilisk's
// https://api.scryfall.com/cards/2ac6ded0-4ff0-4827-a870-1a7851cd37b0/rulings
// returned two WotC rulings (2004-10-04): “Protection from Green does not stop
// the Basilisk’s ability because the ability is not targeted.” and “The ability
// destroys the creature at the end of the combat, which is after all first strike
// and normal damage dealing is done. This means that a creature may have to
// regenerate twice to survive the combat, once from damage and once again at end
// of combat.”
// Comprehensive Rules: official current rules page https://magic.wizards.com/en/rules
// linked MagicCompRules 20261106.docx
// (https://media.wizards.com/2026/downloads/MagicCompRules%2020261106.docx),
// verified 2026-12-24. Read 205.3m (Wall is a creature subtype), 601.2f (the
// total spell cost is determined and paid), 509.3b/d/f (block and becomes-
// blocked-by-a-creature triggers are per combatant pair and characteristics are
// checked at the relevant block event), 511.2 (end-of-combat triggers occur as
// that step begins), 603.2c/603.3/603.7a/c (trigger occurrence, stack placement,
// delayed creation and the tracked object's zone/identity), 701.8a (destroy moves
// the permanent to its owner's graveyard), and 702.9b (flying's blocker rule).
// Runtime prior art: TestDelayedAtEndOfCombatCapturedEventRelatedPermanentDestroyed
// covers the captured related permanent; combat_becomes_blocked_trigger_scope_test.go
// and combat_blocks_trigger_scope_test.go cover the event scopes. These scenarios
// compose those existing operations through the registered cards and real simulator.
func TestBasiliskEndOfCombatBatch(t *testing.T) {
	for _, test := range []struct {
		name     string
		oracleID string
	}{
		{name: "Rock Basilisk", oracleID: "6e7bb687-8243-4377-80b5-67ce6b65f9b7"},
		{name: "Cockatrice", oracleID: "af354337-424c-4c7e-8ca5-6149261368d2"},
		{name: "Thicket Basilisk", oracleID: "c4822813-cd81-465d-9fe8-3a4c2dcd31ef"},
	} {
		test := test
		t.Run(test.name, func(t *testing.T) {
			g := game.NewGame([game.NumPlayers]game.PlayerConfig{})
			engine := NewEngine(nil)
			registry := cards.NewDefaultRegistry()
			def, err := registry.LookupOracleID(test.oracleID)
			if err != nil {
				t.Fatalf("lookup of exact %s identity failed: %v", test.name, err)
			}
			if def.Name != test.name {
				t.Fatalf("exact identity returned %q, want %q", def.Name, test.name)
			}

			attackingBasilisk := castBasiliskForScenario(t, g, engine, game.Player1, test.oracleID, def)
			blockingBasilisk := castBasiliskForScenario(t, g, engine, game.Player2, test.oracleID, def)
			attackingBasilisk.SummoningSick = false
			attacker := addSturdyCombatCreature(g, game.Player1)
			attacker.SummoningSick = false

			cockatrice := test.name == "Cockatrice"
			blockerFlying := cockatrice
			nonWallBlocker := addBasiliskScenarioCreature(g, game.Player2, "Non-Wall blocker", nil, blockerFlying)
			wallBlocker := addBasiliskScenarioCreature(g, game.Player2, "Wall blocker", []types.Sub{types.Wall}, cockatrice)

			if cockatrice {
				groundBlocker := addBasiliskScenarioCreature(g, game.Player2, "Ground blocker", nil, false)
				g.Turn.ActivePlayer, g.Turn.PriorityPlayer = game.Player1, game.Player2
				g.Turn.Phase, g.Turn.Step = game.PhaseCombat, game.StepDeclareBlockers
				g.Combat = &game.CombatState{Attackers: []game.AttackDeclaration{{
					Attacker: attackingBasilisk.ObjectID,
					Target:   game.AttackTarget{Player: game.Player2},
				}}}
				groundBlock := action.DeclareBlockers([]game.BlockDeclaration{{
					Blocker:  groundBlocker.ObjectID,
					Blocking: attackingBasilisk.ObjectID,
				}})
				baseline := g.Clone()
				baselineCard := baseline.CardInstances[attackingBasilisk.CardInstanceID]
				groundedDef := *baselineCard.Def
				groundedDef.CardFace = baselineCard.Def.CardFace
				groundedDef.StaticAbilities = nil
				baselineCard.Def = &groundedDef
				if !engine.applyDeclareBlockers(baseline, game.Player2, mustDeclareBlockersPayload(t, groundBlock)) {
					t.Fatal("the same ground block was not legal without Cockatrice's flying")
				}
				if engine.applyDeclareBlockers(g.Clone(), game.Player2, mustDeclareBlockersPayload(t, groundBlock)) {
					t.Fatal("a ground creature blocked Cockatrice")
				}
			}

			g.Turn.ActivePlayer, g.Turn.PriorityPlayer = game.Player1, game.Player1
			g.Turn.Phase, g.Turn.Step = game.PhaseCombat, game.StepDeclareAttackers
			g.Combat = &game.CombatState{}
			declaration := action.DeclareAttackersAction{Attackers: []game.AttackDeclaration{
				attackAt(attackingBasilisk, game.AttackTarget{Player: game.Player2}),
				attackAt(attacker, game.AttackTarget{Player: game.Player2}),
			}}
			policies := simPassPolicies()
			policies[game.Player2] = &bandBlockingAgent{blocks: []game.BlockDeclaration{
				{Blocker: nonWallBlocker.ObjectID, Blocking: attackingBasilisk.ObjectID},
				{Blocker: wallBlocker.ObjectID, Blocking: attackingBasilisk.ObjectID},
				{Blocker: blockingBasilisk.ObjectID, Blocking: attacker.ObjectID},
			}}
			after, ok := engine.Simulator().ResolveCombatWithAttackers(g, game.Player1, declaration, policies)
			if !ok {
				t.Fatal("combat with both basilisk trigger routes was rejected")
			}

			for i, source := range []*game.Permanent{attackingBasilisk, blockingBasilisk} {
				if _, ok := permanentByObjectID(after, source.ObjectID); !ok {
					t.Fatalf("%s source left the battlefield", []string{"attacking", "blocking"}[i])
				}
			}
			for i, victim := range []*game.Permanent{nonWallBlocker, attacker} {
				label := []string{"non-Wall blocker", "attacked creature"}[i]
				if _, ok := permanentByObjectID(after, victim.ObjectID); ok {
					t.Fatalf("%s remained after end of combat", label)
				}
				if !after.Players[victim.Owner].Graveyard.Contains(victim.CardInstanceID) {
					t.Fatalf("destroyed %s did not reach its owner's graveyard", label)
				}
			}
			if _, ok := permanentByObjectID(after, wallBlocker.ObjectID); !ok {
				t.Fatal("Wall combatant was destroyed instead of being excluded")
			}
		})
	}
}

func castBasiliskForScenario(t *testing.T, g *game.Game, engine *Engine, player game.PlayerID, oracleID string, def *game.CardDef) *game.Permanent {
	t.Helper()
	if oracleID == "6e7bb687-8243-4377-80b5-67ce6b65f9b7" {
		g.Players[player].ManaPool.Add(mana.C, 4)
		g.Players[player].ManaPool.Add(mana.R, 1)
		g.Players[player].ManaPool.Add(mana.G, 1)
	} else {
		g.Players[player].ManaPool.Add(mana.C, 3)
		g.Players[player].ManaPool.Add(mana.G, 2)
	}
	cardID := addCardToHand(g, player, def)
	setMainPhasePriority(g, player)
	if !engine.applyAction(g, player, action.CastSpell(cardID, nil, 0, nil)) {
		t.Fatalf("casting %s from hand with its printed cost failed", def.Name)
	}
	engine.resolveTopOfStack(g, &TurnLog{})
	permanent := permanentByCardID(g, cardID)
	if permanent == nil {
		t.Fatalf("%s did not resolve onto the battlefield", def.Name)
	}
	return permanent
}

func addBasiliskScenarioCreature(g *game.Game, controller game.PlayerID, name string, subtypes []types.Sub, flying bool) *game.Permanent {
	face := game.CardFace{
		Name:      name,
		Types:     []types.Card{types.Creature},
		Subtypes:  subtypes,
		Power:     opt.Val(game.PT{Value: 0}),
		Toughness: opt.Val(game.PT{Value: 10}),
	}
	if flying {
		face.StaticAbilities = []game.StaticAbility{game.FlyingStaticBody}
	}
	return addCombatPermanent(g, controller, &game.CardDef{CardFace: face})
}
