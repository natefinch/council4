package rules

import (
	"testing"

	"github.com/natefinch/council4/mtg/cards"
	"github.com/natefinch/council4/mtg/game"
	"github.com/natefinch/council4/mtg/game/action"
	"github.com/natefinch/council4/mtg/game/color"
	"github.com/natefinch/council4/mtg/game/mana"
	"github.com/natefinch/council4/mtg/game/types"
	"github.com/natefinch/council4/mtg/game/zone"
	"github.com/natefinch/council4/opt"
)

// Source review:
// Pinned corpus SHA-256 6da9ced0e19bd384771ab8f14051cc45a8dc90302082b875fa6e039d2399a1b4
// and the live Scryfall printing retrieved 2026-12-03 agree on Thoughtweft
// Trio, Oracle ID 15fca8d6-8a86-4c24-9178-f0b6496518ab, printing revision
// 9e48d34d-063c-4703-870b-4a22d5774c89:
// https://api.scryfall.com/cards/9e48d34d-063c-4703-870b-4a22d5774c89
// Oracle text (line breaks separate paragraphs):
//
//	First strike, vigilance
//	Champion a Kithkin (When this enters, sacrifice it unless you exile another
//	Kithkin you control. When this leaves the battlefield, that card returns
//	to the battlefield.)
//	This creature can block any number of creatures.
//
// Rulings URI https://api.scryfall.com/cards/9e48d34d-063c-4703-870b-4a22d5774c89/rulings
// returned an empty list on 2026-12-03; complete responses are retained in
// .cardwork/thoughtweft-trio-scryfall.json and
// .cardwork/thoughtweft-trio-rulings.json.
// The official Wizards rules page https://magic.wizards.com/en/rules linked the
// Comprehensive Rules effective 2026-11-06 at
// https://media.wizards.com/2026/downloads/MagicCompRules%2020261106.txt;
// verified local copy SHA-256 524f5195a1e5f54bb13c735edf399ac717a4458e2713f398d1a3e6877186b829.
// Read 601.2 (casting puts the spell on the stack and pays its costs),
// 509.1a-c/g-h (blocker choice, restrictions/requirements, and legal blocking
// assignments), 607.1-3 and 607.2k (Champion's linked abilities and all linked
// cards when multiple were exiled), 702.7a-b (first-strike damage), 702.20a-b
// (vigilance leaves attackers untapped), and 702.72a-c (Champion's enters/leave
// abilities and what counts as championed).
func TestThoughtweftTrioPaysManaChampionsKithkinAndBlocksAnyNumber(t *testing.T) {
	registry := cards.NewDefaultRegistry()
	def, err := registry.LookupOracleID("15fca8d6-8a86-4c24-9178-f0b6496518ab")
	if err != nil || def == nil || def.Name != "Thoughtweft Trio" {
		t.Fatalf("checked Thoughtweft Trio identity lookup = %v, %v", def, err)
	}
	engine := NewEngineWithPrograms(nil, registry.Programs())
	g := game.NewGame([game.NumPlayers]game.PlayerConfig{})

	otherCreature := addCombatCreaturePermanent(g, game.Player1)
	kithkin := addCombatPermanent(g, game.Player1, &game.CardDef{CardFace: game.CardFace{
		Name:      "Kithkin Soldier",
		Types:     []types.Card{types.Creature},
		Subtypes:  []types.Sub{types.Kithkin, types.Soldier},
		Colors:    []color.Color{color.White},
		Power:     opt.Val(game.PT{Value: 2}),
		Toughness: opt.Val(game.PT{Value: 2}),
	}})
	setMainPhasePriority(g, game.Player1)
	trioCard := addCardToHand(g, game.Player1, def)
	g.Players[game.Player1].ManaPool.Add(mana.C, 2)
	g.Players[game.Player1].ManaPool.Add(mana.W, 2)
	if !engine.applyAction(g, game.Player1, action.CastSpell(trioCard, nil, 0, nil)) {
		t.Fatal("Thoughtweft Trio could not be cast for {2}{W}{W}")
	}
	if !g.Players[game.Player1].ManaPool.IsEmpty() {
		t.Fatalf("mana after casting Thoughtweft Trio = %v, want empty", g.Players[game.Player1].ManaPool)
	}
	engine.resolveTopOfStack(g, &TurnLog{})

	var trio *game.Permanent
	for _, permanent := range g.Battlefield {
		if permanent.CardInstanceID == trioCard {
			trio = permanent
			break
		}
	}
	if trio == nil {
		t.Fatal("Thoughtweft Trio did not resolve onto the battlefield")
	}
	if !engine.putTriggeredAbilitiesOnStack(g) {
		t.Fatal("Thoughtweft Trio's Champion ability did not trigger")
	}
	engine.resolveTopOfStack(g, &TurnLog{})
	if permanentByCardID(g, otherCreature.CardInstanceID) == nil {
		t.Fatal("Champion exiled a non-Kithkin creature")
	}
	if permanentByCardID(g, kithkin.CardInstanceID) != nil ||
		!g.Players[game.Player1].Exile.Contains(kithkin.CardInstanceID) {
		t.Fatal("Champion did not exile the other Kithkin")
	}

	g.Turn.TurnNumber++
	g.Turn.ActivePlayer = game.Player1
	g.Turn.PriorityPlayer = game.Player1
	g.Turn.Phase, g.Turn.Step = game.PhaseCombat, game.StepDeclareAttackers
	trio.SummoningSick = false
	g.Combat = &game.CombatState{}
	attack := action.DeclareAttackers([]game.AttackDeclaration{{
		Attacker: trio.ObjectID,
		Target:   game.AttackTarget{Player: game.Player2},
	}})
	if !engine.applyAction(g, game.Player1, attack) {
		t.Fatal("Thoughtweft Trio could not attack on its controller's next turn")
	}
	if trio.Tapped {
		t.Fatal("Thoughtweft Trio tapped while attacking despite vigilance")
	}

	g.Turn.TurnNumber++
	g.Turn.ActivePlayer = game.Player2
	g.Turn.PriorityPlayer = game.Player1
	g.Turn.Phase, g.Turn.Step = game.PhaseCombat, game.StepDeclareBlockers
	g.Combat = &game.CombatState{}
	var blocks []game.BlockDeclaration
	var attackers []*game.Permanent
	for range 3 {
		attacker := addCombatCreaturePermanentWithPower(g, game.Player2, 1)
		attackers = append(attackers, attacker)
		g.Combat.Attackers = append(g.Combat.Attackers, game.AttackDeclaration{
			Attacker: attacker.ObjectID,
			Target:   game.AttackTarget{Player: game.Player1},
		})
		blocks = append(blocks, game.BlockDeclaration{Blocker: trio.ObjectID, Blocking: attacker.ObjectID})
	}
	blockAction := action.DeclareBlockers(blocks)
	if !containsAction(legalDeclareBlockersActions(g, game.Player1), blockAction) {
		t.Fatal("Thoughtweft Trio was not offered as blocking all three attackers")
	}
	if !engine.applyAction(g, game.Player1, blockAction) {
		t.Fatal("Thoughtweft Trio could not block all three attackers")
	}
	g.Turn.Step = game.StepFirstStrikeDamage
	engine.resolveCombatDamagePass(g, firstStrikeCombatDamage, &TurnLog{})
	if changed, _ := engine.checkPermanentStateBasedActions(g, newPassBatchID(g)); !changed {
		t.Fatal("Thoughtweft Trio's first-strike damage did not destroy the three 1/1 attackers")
	}
	for _, attacker := range attackers {
		if !g.Players[game.Player2].Graveyard.Contains(attacker.CardInstanceID) {
			t.Fatalf("first-strike damage did not destroy attacker %d", attacker.ObjectID)
		}
	}
	if trio.MarkedDamage != 0 {
		t.Fatalf("Thoughtweft Trio marked damage after first-strike pass = %d, want 0", trio.MarkedDamage)
	}

	if !movePermanentToZone(g, trio, zone.Graveyard) {
		t.Fatal("moving Thoughtweft Trio off the battlefield")
	}
	if !engine.putTriggeredAbilitiesOnStack(g) {
		t.Fatal("Thoughtweft Trio's Champion leave ability did not trigger")
	}
	engine.resolveTopOfStack(g, &TurnLog{})
	if permanentByCardID(g, kithkin.CardInstanceID) == nil {
		t.Fatal("the exiled Kithkin did not return when Thoughtweft Trio left")
	}
	if g.Players[game.Player1].Exile.Contains(kithkin.CardInstanceID) {
		t.Fatal("the returned Kithkin remained in exile")
	}
}
