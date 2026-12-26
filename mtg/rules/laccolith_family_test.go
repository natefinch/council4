package rules

import (
	"testing"

	"github.com/natefinch/council4/mtg/cards"
	"github.com/natefinch/council4/mtg/game"
	"github.com/natefinch/council4/mtg/game/action"
	"github.com/natefinch/council4/mtg/game/id"
	"github.com/natefinch/council4/mtg/game/mana"
	"github.com/natefinch/council4/mtg/game/types"
	"github.com/natefinch/council4/opt"
)

// Source review: pinned Oracle corpus SHA-256 6da9ced0e19bd384771ab8f14051cc45a8dc90302082b875fa6e039d2399a1b4.
// Laccolith Titan Oracle 0d9ac5e0-2b4e-4e7b-937e-9e9bfce7e96b, printing
// e36bc466-0f74-46fd-add2-c1cf3b3fe46b: {5}{R}{R}, Creature — Beast 6/6;
// “Whenever this creature becomes blocked, you may have it deal damage equal
// to its power to target creature. If you do, this creature assigns no combat
// damage this turn.”
// Rulings: https://api.scryfall.com/cards/e36bc466-0f74-46fd-add2-c1cf3b3fe46b/rulings
// returned four WotC rulings dated 2004-10-04 (retrieved 2026-12-26): the
// ability triggers if a spell or ability makes it blocked; it may target any
// creature on the battlefield, not just a blocker; it deals damage during the
// declare blockers step, before first-strike damage; and it is optional, so the
// creature may deal combat damage normally if declined.
// Official current CR, effective 2026-11-06:
// https://magic.wizards.com/en/rules (linked TXT:
// https://media.wizards.com/2026/downloads/MagicCompRules%2020261106.txt).
// Read 601.2f, 115.1d, 509.3c, 603.2e, 603.3d, 603.5, 608.2b, 120.1,
// 120.4a-d, 510.1a-d and 611.2a: pay the printed spell cost; choose the target
// as the trigger goes on the stack; trigger once when it becomes blocked even
// if multiple creatures block it; make the may choice on resolution; resolve
// only legal targets; deal damage from this creature equal to its current
// power; and, if accepted, assign no combat damage through this turn.
func TestLaccolithTitanBlockedTriggerDamage(t *testing.T) {
	t.Run("Laccolith Titan", func(t *testing.T) {
		laccolithBlockedDamageScenario(t, "0d9ac5e0-2b4e-4e7b-937e-9e9bfce7e96b", "Laccolith Titan", 5, 2, 6)
	})
}

// Source review: pinned Oracle corpus SHA-256 6da9ced0e19bd384771ab8f14051cc45a8dc90302082b875fa6e039d2399a1b4.
// Laccolith Whelp Oracle b16b10ec-a6a3-4bda-a561-9b7bb8eee194, printing
// 86eb5b9e-320f-40de-8668-ee0c08f63ec1: {R}, Creature — Beast 1/1, with
// “Whenever this creature becomes blocked, you may have it deal damage equal
// to its power to target creature. If you do, this creature assigns no combat
// damage this turn.”
// Rulings: https://api.scryfall.com/cards/86eb5b9e-320f-40de-8668-ee0c08f63ec1/rulings
// returned four WotC rulings dated 2004-10-04 (retrieved 2026-12-26): the
// ability is optional; it triggers if a spell or ability makes it blocked; it
// may target any creature on the battlefield, not just a blocker; and it deals
// damage during the declare blockers step, before first-strike damage.
// Official current CR, effective 2026-11-06:
// https://magic.wizards.com/en/rules (linked TXT:
// https://media.wizards.com/2026/downloads/MagicCompRules%2020261106.txt).
// Read 601.2f, 115.1d, 509.3c, 603.2e, 603.3d, 603.5, 608.2b, 120.1,
// 120.4a-d, 510.1a-d and 611.2a: pay the printed spell cost; choose the target
// as the trigger goes on the stack; trigger once when it becomes blocked even
// if multiple creatures block it; make the may choice on resolution; resolve
// only legal targets; deal damage from this creature equal to its current
// power; and, if accepted, assign no combat damage through this turn.
func TestLaccolithWhelpBlockedTriggerDamage(t *testing.T) {
	t.Run("Laccolith Whelp", func(t *testing.T) {
		laccolithBlockedDamageScenario(t, "b16b10ec-a6a3-4bda-a561-9b7bb8eee194", "Laccolith Whelp", 0, 1, 1)
	})
}

// Source review: pinned Oracle corpus SHA-256 6da9ced0e19bd384771ab8f14051cc45a8dc90302082b875fa6e039d2399a1b4.
// Laccolith Warrior Oracle bf957e0b-3070-4a85-a63d-3dadd7364d53, printing
// a13b103f-482b-47d5-84a2-3621ba23bd20: {2}{R}{R}, Creature — Beast Warrior
// 3/3, with “Whenever this creature becomes blocked, you may have it deal
// damage equal to its power to target creature. If you do, this creature
// assigns no combat damage this turn.”
// Rulings: https://api.scryfall.com/cards/a13b103f-482b-47d5-84a2-3621ba23bd20/rulings
// returned four WotC rulings dated 2004-10-04 (retrieved 2026-12-26): the
// ability triggers if a spell or ability makes it blocked; it may target any
// creature on the battlefield, not just a blocker; it deals damage during the
// declare blockers step, before first-strike damage; and it is optional, so the
// creature may deal combat damage normally if declined.
// Official current CR, effective 2026-11-06:
// https://magic.wizards.com/en/rules (linked TXT:
// https://media.wizards.com/2026/downloads/MagicCompRules%2020261106.txt).
// Read 601.2f, 115.1d, 509.3c, 603.2e, 603.3d, 603.5, 608.2b, 120.1,
// 120.4a-d, 510.1a-d and 611.2a: pay the printed spell cost; choose the target
// as the trigger goes on the stack; trigger once when it becomes blocked even
// if multiple creatures block it; make the may choice on resolution; resolve
// only legal targets; deal damage from this creature equal to its current
// power; and, if accepted, assign no combat damage through this turn.
func TestLaccolithWarriorBlockedTriggerDamage(t *testing.T) {
	t.Run("Laccolith Warrior", func(t *testing.T) {
		laccolithBlockedDamageScenario(t, "bf957e0b-3070-4a85-a63d-3dadd7364d53", "Laccolith Warrior", 2, 2, 3)
	})
}

// Source review: pinned Oracle corpus SHA-256 6da9ced0e19bd384771ab8f14051cc45a8dc90302082b875fa6e039d2399a1b4.
// Laccolith Grunt Oracle f973daa7-241e-4eb7-9d98-9ea7557caa3a, printing
// f27fd65a-5631-491f-b158-45012832ccf1: {2}{R}, Creature — Beast 2/2, with
// “Whenever this creature becomes blocked, you may have it deal damage equal
// to its power to target creature. If you do, this creature assigns no combat
// damage this turn.”
// Rulings: https://api.scryfall.com/cards/f27fd65a-5631-491f-b158-45012832ccf1/rulings
// returned four WotC rulings dated 2004-10-04 (retrieved 2026-12-26): the
// ability triggers if a spell or ability makes it blocked; it may target any
// creature on the battlefield, not just a blocker; it deals damage during the
// declare blockers step, before first-strike damage; and it is optional, so the
// creature may deal combat damage normally if declined.
// Official current CR, effective 2026-11-06:
// https://magic.wizards.com/en/rules (linked TXT:
// https://media.wizards.com/2026/downloads/MagicCompRules%2020261106.txt).
// Read 601.2f, 115.1d, 509.3c, 603.2e, 603.3d, 603.5, 608.2b, 120.1,
// 120.4a-d, 510.1a-d and 611.2a: pay the printed spell cost; choose the target
// as the trigger goes on the stack; trigger once when it becomes blocked even
// if multiple creatures block it; make the may choice on resolution; resolve
// only legal targets; deal damage from this creature equal to its current
// power; and, if accepted, assign no combat damage through this turn.
func TestLaccolithGruntBlockedTriggerDamage(t *testing.T) {
	t.Run("Laccolith Grunt", func(t *testing.T) {
		laccolithBlockedDamageScenario(t, "f973daa7-241e-4eb7-9d98-9ea7557caa3a", "Laccolith Grunt", 2, 1, 2)
	})
}

type laccolithChoiceAgent struct {
	simPassPolicy
	targetID      id.ID
	targetChosen  bool
	acceptedOffer bool
}

func (a *laccolithChoiceAgent) ChooseChoice(_ PlayerObservation, request game.ChoiceRequest) []int {
	switch request.Kind {
	case game.ChoiceTarget:
		for _, option := range request.Options {
			for _, target := range option.Targets {
				if target.PermanentID == a.targetID {
					a.targetChosen = true
					return []int{option.Index}
				}
			}
		}
	case game.ChoiceMay:
		a.acceptedOffer = true
		return []int{1}
	}
	return request.DefaultSelection
}

func laccolithBlockedDamageScenario(t *testing.T, oracleID, name string, genericMana, redMana, power int) {
	t.Helper()

	g := game.NewGame([game.NumPlayers]game.PlayerConfig{})
	engine := NewEngine(nil)
	def, err := cards.NewDefaultRegistry().LookupOracleID(oracleID)
	if err != nil {
		t.Fatalf("lookup exact %s identity failed: %v", name, err)
	}
	if def.Name != name || def.CardFace.OracleText != "Whenever this creature becomes blocked, you may have it deal damage equal to its power to target creature. If you do, this creature assigns no combat damage this turn." {
		t.Fatalf("exact identity returned unexpected definition: %q, text %q", def.Name, def.CardFace.OracleText)
	}

	if genericMana > 0 {
		g.Players[game.Player1].ManaPool.Add(mana.C, genericMana)
	}
	if redMana > 0 {
		g.Players[game.Player1].ManaPool.Add(mana.R, redMana)
	}
	cardID := addCardToHand(g, game.Player1, def)
	setMainPhasePriority(g, game.Player1)
	if !engine.applyAction(g, game.Player1, action.CastSpell(cardID, nil, 0, nil)) {
		t.Fatalf("casting %s from hand for its exact printed mana cost failed", name)
	}
	engine.resolveTopOfStack(g, &TurnLog{})
	attacker := permanentByCardID(g, cardID)
	if attacker == nil {
		t.Fatalf("%s did not resolve onto the battlefield", name)
	}
	attacker.SummoningSick = false

	blocker := addCombatPermanent(g, game.Player2, &game.CardDef{CardFace: game.CardFace{
		Name: "Zero-power blocker", Types: []types.Card{types.Creature},
		Power: opt.Val(game.PT{Value: 0}), Toughness: opt.Val(game.PT{Value: 20}),
	}})
	target := addCombatPermanent(g, game.Player2, &game.CardDef{CardFace: game.CardFace{
		Name: "Other target creature", Types: []types.Card{types.Creature},
		Power: opt.Val(game.PT{Value: 0}), Toughness: opt.Val(game.PT{Value: 20}),
	}})

	g.Turn.ActivePlayer, g.Turn.PriorityPlayer = game.Player1, game.Player1
	g.Turn.Phase, g.Turn.Step = game.PhaseCombat, game.StepDeclareAttackers
	g.Combat = &game.CombatState{}
	declaration := action.DeclareAttackersAction{Attackers: []game.AttackDeclaration{
		attackAt(attacker, game.AttackTarget{Player: game.Player2}),
	}}
	choices := &laccolithChoiceAgent{targetID: target.ObjectID}
	agents := simPassPolicies()
	agents[game.Player1] = choices
	agents[game.Player2] = &bandBlockingAgent{blocks: []game.BlockDeclaration{{
		Blocker: blocker.ObjectID, Blocking: attacker.ObjectID,
	}}}
	after, ok := engine.Simulator().ResolveCombatWithAttackers(g, game.Player1, declaration, agents)
	if !ok {
		t.Fatalf("%s blocked combat was rejected", name)
	}
	if !choices.targetChosen || !choices.acceptedOffer {
		t.Fatalf("%s did not choose the separate creature target and accept its may effect: %+v", name, choices)
	}

	targetAfter, ok := permanentByObjectID(after, target.ObjectID)
	if !ok || targetAfter.MarkedDamage != power {
		t.Fatalf("%s marked damage on the nonblocking target = %v, want %d", name, targetAfter, power)
	}
	blockerAfter, ok := permanentByObjectID(after, blocker.ObjectID)
	if !ok || blockerAfter.MarkedDamage != 0 {
		t.Fatalf("%s marked damage on the blocker = %v, want 0 after assigning no combat damage", name, blockerAfter)
	}
}
