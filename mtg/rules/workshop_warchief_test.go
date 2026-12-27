package rules

import (
	"testing"

	"github.com/natefinch/council4/mtg/cards"
	"github.com/natefinch/council4/mtg/game"
	"github.com/natefinch/council4/mtg/game/action"
	"github.com/natefinch/council4/mtg/game/mana"
)

// Source review: pinned corpus SHA-256
// 6da9ced0e19bd384771ab8f14051cc45a8dc90302082b875fa6e039d2399a1b4;
// Oracle ID 0695af85-7405-4512-bb97-42517a532ada, Streets of New Capenna #165,
// printing revision 27851834-688f-4929-967d-dfa015194f7f. Exact Oracle text:
// "Trample
// When this creature enters, you gain 3 life.
// When this creature dies, create a 4/4 green Rhino Warrior creature token.
// Blitz {4}{G}{G} (If you cast this spell for its blitz cost, it gains haste
// and \"When this creature dies, draw a card.\" Sacrifice it at the beginning
// of the next end step.)"
// Current Scryfall record:
// https://api.scryfall.com/cards/27851834-688f-4929-967d-dfa015194f7f
// Rulings URI https://api.scryfall.com/cards/27851834-688f-4929-967d-dfa015194f7f/rulings
// was retrieved 2026-12-26 and returned five WotC rulings dated 2022-04-29:
// Blitz is a normal cast subject to timing, responses, and countering; its
// next-end-step sacrifice only affects the original permanent if still present;
// attacking is optional; permanent copies do not inherit Blitz's haste,
// sacrifice, or draw; and the draw trigger occurs on any death.
// Official Wizards Comprehensive Rules effective 2026-11-06:
// https://media.wizards.com/2026/downloads/MagicCompRules%2020261106.txt
// (also linked by https://magic.wizards.com/en/rules); verified local copy
// .cardwork/sources/MagicCompRules-20261106.txt, SHA-256
// 524f5195a1e5f54bb13c735edf399ac717a4458e2713f398d1a3e6877186b829.
// Read 111.1-4 (token owner and characteristics), 118.9 and 601.2b/f-h
// (announced alternative cost paid as a cast), 119.3 (life gain), 302.6 and
// 702.10b (haste permits an immediate attack), 513.1-2 and 603.7a-d (the
// next-end-step delayed trigger, its one-shot timing and object lifetime),
// 603.2-3/6a,c/10a and 700.4 (ETB/death triggers and dies meaning),
// 702.19a-b (attacking trample assigns lethal blocker damage before excess to
// the defending player), and 702.152a (Blitz's alternative cost, haste,
// death-draw trigger, and delayed sacrifice).
func TestWorkshopWarchiefBlitzTramplesAndDiesForTokenAndCard(t *testing.T) {
	const oracleID = "0695af85-7405-4512-bb97-42517a532ada"
	registry := cards.NewDefaultRegistry()
	def, err := registry.LookupOracleID(oracleID)
	if err != nil {
		t.Fatalf("exact Workshop Warchief registry lookup failed: %v", err)
	}
	if def.Name != "Workshop Warchief" {
		t.Fatalf("exact Workshop Warchief lookup returned %q", def.Name)
	}

	engine := NewEngine(nil)
	g := game.NewGame([game.NumPlayers]game.PlayerConfig{})
	draw := addCardToLibraryNamed(g, game.Player1, "Workshop Warchief draw")
	card := addCardToHand(g, game.Player1, def)
	lifeBeforeEntry := g.Players[game.Player1].Life
	g.Players[game.Player1].ManaPool.Add(mana.C, 4)
	g.Players[game.Player1].ManaPool.Add(mana.G, 2)
	setMainPhasePriority(g, game.Player1)

	if !engine.applyActionWithChoices(
		g,
		game.Player1,
		action.CastSpell(card, nil, 0, nil),
		blitzAgents("Blitz"),
		&TurnLog{},
	) {
		t.Fatal("could not cast Workshop Warchief for its Blitz cost")
	}
	spell, ok := g.Stack.Peek()
	if !ok || !spell.Blitzed || g.Players[game.Player1].ManaPool.Total() != 0 {
		t.Fatalf("Blitz cost was not paid and retained: spell=%+v mana=%d", spell, g.Players[game.Player1].ManaPool.Total())
	}
	engine.resolveTopOfStack(g, &TurnLog{})
	warchief := permanentForCard(g, card)
	if warchief == nil || !hasKeyword(g, warchief, game.Haste) || !hasKeyword(g, warchief, game.Trample) {
		t.Fatal("Workshop Warchief did not enter with Blitz haste and its printed trample")
	}
	resolveStackWithTriggers(engine, g, simPassPolicies())
	if g.Players[game.Player1].Life != lifeBeforeEntry+3 {
		t.Fatalf("Workshop Warchief's ETB life gain left its controller at %d, want %d", g.Players[game.Player1].Life, lifeBeforeEntry+3)
	}

	blocker := addCombatCreaturePermanentWithPower(g, game.Player2, 2)
	g.Turn.ActivePlayer, g.Turn.PriorityPlayer = game.Player1, game.Player1
	g.Turn.Phase, g.Turn.Step = game.PhaseCombat, game.StepDeclareAttackers
	g.Combat = &game.CombatState{}
	attack := mustDeclareAttackersPayload(t, action.DeclareAttackers([]game.AttackDeclaration{{
		Attacker: warchief.ObjectID,
		Target:   game.AttackTarget{Player: game.Player2},
	}}))
	if !engine.applyDeclareAttackers(g, game.Player1, attack) {
		t.Fatal("Blitz's haste did not let Workshop Warchief attack immediately")
	}
	g.Turn.Step = game.StepDeclareBlockers
	blocks := mustDeclareBlockersPayload(t, action.DeclareBlockers([]game.BlockDeclaration{{
		Blocker:  blocker.ObjectID,
		Blocking: warchief.ObjectID,
	}}))
	if !engine.applyDeclareBlockers(g, game.Player2, blocks) {
		t.Fatal("the 2/2 blocker could not block Workshop Warchief")
	}
	g.Turn.Step = game.StepCombatDamage
	lifeBeforeCombat := g.Players[game.Player2].Life
	engine.resolveCombatDamage(g, &TurnLog{})
	if got := lifeBeforeCombat - g.Players[game.Player2].Life; got != 3 {
		t.Fatalf("Workshop Warchief trampled %d damage to the defending player, want 3", got)
	}
	if blocker.MarkedDamage != 2 || warchief.MarkedDamage != 2 {
		t.Fatalf("combat damage marked on blocker/Warchief = %d/%d, want 2/2", blocker.MarkedDamage, warchief.MarkedDamage)
	}
	if permanentForCard(g, card) == nil {
		t.Fatal("Workshop Warchief did not survive combat to its next end step")
	}

	blitzEndStep(engine, g)
	resolveStackWithTriggers(engine, g, simPassPolicies())
	if !g.Players[game.Player1].Graveyard.Contains(card) {
		t.Fatal("Blitz did not sacrifice Workshop Warchief at the next end step")
	}
	if !g.Players[game.Player1].Hand.Contains(draw) {
		t.Fatal("Workshop Warchief's Blitz death trigger did not draw a card")
	}
	if got := namedTokenCount(g, game.Player1, "Rhino Warrior"); got != 1 {
		t.Fatalf("Workshop Warchief created %d Rhino Warrior tokens, want 1", got)
	}
	var rhino *game.Permanent
	for _, permanent := range g.Battlefield {
		if permanent != nil && permanent.Token && permanent.Controller == game.Player1 &&
			permanent.TokenDef != nil && permanent.TokenDef.Name == "Rhino Warrior" {
			rhino = permanent
			break
		}
	}
	if rhino == nil {
		t.Fatal("Workshop Warchief's death did not put its Rhino Warrior token onto the battlefield")
	}
	if power := effectivePower(g, rhino); power != 4 {
		t.Fatalf("Rhino Warrior token power = %d, want 4", power)
	}
	if toughness, ok := effectiveToughness(g, rhino); !ok || toughness != 4 {
		t.Fatalf("Rhino Warrior token toughness = %d, available=%t; want 4", toughness, ok)
	}
}
