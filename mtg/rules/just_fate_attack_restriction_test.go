package rules

import (
	"testing"

	"github.com/natefinch/council4/mtg/game"
	"github.com/natefinch/council4/mtg/game/action"
	"github.com/natefinch/council4/mtg/game/counter"
	"github.com/natefinch/council4/mtg/game/mana"
	"github.com/natefinch/council4/mtg/game/zone"
	"github.com/natefinch/council4/opt"
)

// Source review: #3846. Just Fate (2619692a-07a0-4f50-88b0-4cec6dbc8600)
// restricts casting to the declare attackers step in which its caster was
// attacked, and destroys target attacking creature. The pinned corpus
// (6da9ced0e19bd384771ab8f14051cc45a8dc90302082b875fa6e039d2399a1b4), plus
// Scryfall printing 05012188-8c66-4001-84c7-d4a99dcd9cfa and its empty rulings
// response, were checked 2026-12-27. Deep Wood and Heavy Fog share that cast
// restriction. Heavy Fog's 2009-10-01 WotC ruling (printing
// 3932b9a6-1e55-4651-a740-920c4177c435) explicitly excludes attacks only on
// planeswalkers. Deep Wood (printing cfa04db1-bf4a-4824-9dc9-f5c510ba62bc)
// has no rulings. Official CR effective November 6, 2026, linked from
// https://magic.wizards.com/en/rules:
// https://media.wizards.com/2026/downloads/MagicCompRules%2020261106.txt
// CR 508.4 and 508.6 distinguish current attackers from declarations directly
// at a player; CR 506.4 and 508.1k end attacking status, not declaration
// history. CR 601.3, 707.10 and 707.12 distinguish actual casts from stack copies.
func TestJustFateAttackRestriction(t *testing.T) {
	def := registryCard(t, "Just Fate")
	for _, name := range []string{
		"Direct", "PlaneswalkerOnly", "BattleOnly", "EnteredAttacking", "DirectAttackerDeparted",
	} {
		t.Run(name, func(t *testing.T) {
			g := bandCombatGame()
			engine := NewEngine(nil)
			attacker := addCombatCreaturePermanent(g, game.Player1)
			at := game.AttackTarget{Player: game.Player2}
			switch name {
			case "PlaneswalkerOnly":
				walker := registryCombatPermanent(t, g, game.Player2, "Jace Beleren")
				walker.Counters.Add(counter.Loyalty, 3)
				at.PlaneswalkerID = walker.ObjectID
			case "BattleOnly":
				battle := registryCombatPermanent(t, g, game.Player3, "Invasion of Segovia")
				battle.Counters.Add(counter.Defense, 4)
				battle.BattleProtector = opt.Val(game.Player2)
				at.BattleID = battle.ObjectID
			case "EnteredAttacking":
				at.Player = game.Player3
			}
			declarations := []game.AttackDeclaration{attackAt(attacker, at)}
			if name == "DirectAttackerDeparted" {
				attacker = addCombatCreaturePermanent(g, game.Player1)
				declarations = append(declarations, attackAt(attacker, game.AttackTarget{Player: game.Player3}))
			}
			if !engine.applyAction(g, game.Player1, action.DeclareAttackers(declarations)) {
				t.Fatal("attack declaration was rejected")
			}
			switch name {
			case "EnteredAttacking":
				// The only creature attacking Player2 entered that way; the
				// declared attacker attacked Player3 instead.
				atPlayer2 := game.AttackTarget{Player: game.Player2}
				engine.resolveInstructionWithChoices(g, &game.StackObject{Controller: game.Player1}, &game.Instruction{Primitive: game.CreateToken{
					Amount: game.Fixed(1), Source: game.TokenDef(attackingTokenDef()), EntryAttacking: true,
				}}, [game.NumPlayers]PlayerAgent{game.Player1: &entryAttackChooser{
					picks: []game.AttackTarget{atPlayer2},
				}}, &TurnLog{})
				attacker = newlyCreatedToken(g)
				if attacker == nil {
					t.Fatal("attacking token was not created")
				}
				if attack, ok := attackerDeclarationFor(g, attacker.ObjectID); !ok || attack.Target != atPlayer2 {
					t.Fatalf("token attack = %+v, want token attacking Player2", attack)
				}
			case "DirectAttackerDeparted":
				if _, ok := destroyPermanent(g, declarations[0].Attacker); !ok {
					t.Fatal("direct attacker did not leave the battlefield")
				}
			}

			want := name == "Direct" || name == "DirectAttackerDeparted"
			if !g.Combat.PlayersAttacked[game.Player2] || g.Combat.DeclaredPlayerAttacks[game.Player1][game.Player2] != want {
				t.Fatalf("inconsistent declaration history for %s", name)
			}
			caster := g.Players[game.Player2]
			cardID := addCardToHand(g, caster.ID, def)
			caster.ManaPool.Add(mana.C, 2)
			caster.ManaPool.Add(mana.W, 1)
			g.Turn.PriorityPlayer = caster.ID
			cast := action.CastSpell(cardID, []game.Target{game.PermanentTarget(attacker.ObjectID)}, 0, nil)
			if name == "Direct" {
				t.Run("DeclareBlockersTooLate", func(t *testing.T) {
					later := g.Clone()
					blockPosition.set(later)
					checkJustFateCast(t, engine, later, cast, false)
				})
			}
			if name == "DirectAttackerDeparted" {
				t.Run("CloneRetainsDeclaration", func(t *testing.T) {
					checkJustFateCast(t, engine, g.Clone(), cast, true)
				})
			}
			checkJustFateCast(t, engine, g, cast, want)
			if want {
				engine.resolveTopOfStack(g, &TurnLog{})
				if !g.Players[game.Player1].Graveyard.Contains(attacker.CardInstanceID) {
					t.Fatal("Just Fate did not destroy its attacking target")
				}
			}
		})
	}
}

func checkJustFateCast(t *testing.T, engine *Engine, g *game.Game, cast action.Action, want bool) {
	t.Helper()
	if offered := containsAction(engine.legalActions(g, game.Player2), cast); offered != want {
		t.Errorf("paid cast offered = %v, want %v", offered, want)
	}
	if accepted := engine.applyAction(g, game.Player2, cast); accepted != want {
		t.Fatalf("paid cast accepted = %v, want %v", accepted, want)
	}
	if want {
		obj, ok := g.Stack.Peek()
		if !ok || spellCastEvents(g, obj.ID) != 1 || g.Players[game.Player2].ManaPool.Total() != 0 {
			t.Fatal("Just Fate did not pay its mana cost and emit one cast event")
		}
	}
}

func TestJustFateAttackRestrictionFreeCastFromExile(t *testing.T) {
	def := registryCard(t, "Just Fate")
	for _, tc := range []struct {
		name         string
		defender     game.PlayerID
		planeswalker bool
		copyCard     bool
	}{
		{name: "CardCasterAttacked", defender: game.Player2},
		{name: "CardPlaneswalkerOnly", defender: game.Player2, planeswalker: true},
		{name: "CopyCasterAttacked", defender: game.Player2, copyCard: true},
		{name: "CopyOwnerOnlyAttacked", defender: game.Player3, copyCard: true},
		{name: "CopyPlaneswalkerOnly", defender: game.Player2, planeswalker: true, copyCard: true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			g := bandCombatGame()
			engine := NewEngine(nil)
			attacker := addCombatCreaturePermanent(g, game.Player1)
			at := game.AttackTarget{Player: tc.defender}
			if tc.planeswalker {
				walker := registryCombatPermanent(t, g, tc.defender, "Jace Beleren")
				walker.Counters.Add(counter.Loyalty, 3)
				at.PlaneswalkerID = walker.ObjectID
			}
			if !engine.applyAction(g, game.Player1, action.DeclareAttackers([]game.AttackDeclaration{
				attackAt(attacker, at),
			})) {
				t.Fatal("attack declaration was rejected")
			}
			owner := g.Players[game.Player3]
			card := addCardToHand(g, owner.ID, def)
			owner.Hand.Remove(card)
			owner.Exile.Add(card)
			var agents [game.NumPlayers]PlayerAgent
			log := &TurnLog{}
			var cast bool
			if tc.copyCard {
				cast = engine.castFreeCopyOfCard(g, game.Player2, card, agents, log)
			} else {
				cast = engine.castFreeSpellFromSource(g, owner, game.Player2, card, zone.Exile, false, agents, log)
			}
			want := tc.defender == game.Player2 && !tc.planeswalker
			if cast != want {
				t.Fatalf("cast from exile = %v, want %v", cast, want)
			}
			if want {
				obj, ok := g.Stack.Peek()
				if !ok || obj.Controller != game.Player2 || obj.SourceZone != zone.Exile ||
					obj.CastCopy != tc.copyCard || spellCastEvents(g, obj.ID) != 1 {
					t.Fatalf("unexpected cast from exile: %+v", obj)
				}
			}
		})
	}
}
