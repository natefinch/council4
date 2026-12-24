package rules

import (
	"testing"

	"github.com/natefinch/council4/mtg/cards"
	"github.com/natefinch/council4/mtg/game"
	"github.com/natefinch/council4/mtg/game/action"
	"github.com/natefinch/council4/mtg/game/cost"
	"github.com/natefinch/council4/mtg/game/id"
	"github.com/natefinch/council4/mtg/game/mana"
	"github.com/natefinch/council4/mtg/game/types"
	"github.com/natefinch/council4/mtg/game/zone"
	"github.com/natefinch/council4/opt"
)

func flashbackMageDefinition(t *testing.T, oracleID, name string) *game.CardDef {
	t.Helper()
	def, err := cards.NewDefaultRegistry().LookupOracleID(oracleID)
	if err != nil || def == nil || def.Name != name {
		t.Fatalf("exact %s registry lookup = %v, %v", name, def, err)
	}
	return def
}

func flashbackTestSpell(name string, typ types.Card, manaCost cost.Mana) *game.CardDef {
	return &game.CardDef{CardFace: game.CardFace{
		Name:         name,
		ManaCost:     opt.Val(manaCost),
		Types:        []types.Card{typ},
		SpellAbility: opt.Val(game.AbilityContent{}),
	}}
}

func castAndResolveGrantedFlashback(t *testing.T, g *game.Game, engine *Engine, cardID id.ID) {
	t.Helper()
	g.Turn.PriorityPlayer = game.Player1
	cast := action.CastSpellFromZone(cardID, zone.Graveyard, nil, 0, nil)
	if !containsAction(engine.legalActions(g, game.Player1), cast) {
		t.Fatal("the ETB target was not available to cast from the graveyard")
	}
	if !engine.applyAction(g, game.Player1, cast) {
		t.Fatal("could not cast the ETB target from the graveyard")
	}
	spell, ok := g.Stack.Peek()
	if !ok || !spell.Flashback {
		t.Fatalf("graveyard spell on stack = %+v, want Flashback", spell)
	}
	engine.resolveTopOfStack(g, &TurnLog{})
	if !g.Players[game.Player1].Exile.Contains(cardID) ||
		g.Players[game.Player1].Graveyard.Contains(cardID) {
		t.Fatal("the Flashback spell did not move from the stack to exile")
	}
}

// Source review: pinned corpus SHA-256 6da9ced0e19bd384771ab8f14051cc45a8dc90302082b875fa6e039d2399a1b4.
// Stingcaster Mage Oracle ID 056b651e-e0e2-4333-9235-d1ffe8fcca29,
// printing revision 2d8e8e5f-3bf5-490d-aa9c-9df2b26f1460. Exact printing data
// retrieved 2026-12-23 from https://api.scryfall.com/cards/2d8e8e5f-3bf5-490d-aa9c-9df2b26f1460
// confirms {1}{R}, Creature — Human Wizard 2/1, and Oracle text: “Haste. When
// this creature enters, target instant or sorcery card in your graveyard gains
// flashback until end of turn. The flashback cost is equal to its mana cost.
// (You may cast that card from your graveyard for its flashback cost. Then
// exile it.)” The linked rulings response returned six WotC rulings, all
// dated 2026-08-21; all were read, including normal timing, the mana-cost
// alternative, and exile whenever the spell leaves the stack. Raw responses:
// .cardwork/stingcaster-card.json and .cardwork/stingcaster-rulings.json.
// Official Wizards CR effective 2026-11-06,
// https://media.wizards.com/2026/downloads/MagicCompRules%2020261106.txt,
// verified SHA-256 524f5195a1e5f54bb13c735edf399ac717a4458e2713f398d1a3e6877186b829
// and linked from https://magic.wizards.com/en/rules. Read 115.1d, 603.3d,
// 304.1/307.1, 400.7g, 601.2a-i/601.3, 611.2a, 514.2, 702.34a, 302.6, and
// 702.10a-b: the trigger selects its target on the stack, Flashback pays the
// printed mana cost and exiles the spell on leaving the stack, the temporary
// grant ends at cleanup, and Haste permits this new creature to attack.
func TestStingcasterMageFlashbackScenario(t *testing.T) {
	g := game.NewGame([game.NumPlayers]game.PlayerConfig{})
	engine := NewEngine(nil)
	g.Turn.TurnNumber = 3
	setMainPhasePriority(g, game.Player1)

	targetID := addCardToGraveyard(g, game.Player1, flashbackTestSpell(
		"Flashback Sorcery", types.Sorcery, cost.Mana{cost.R},
	))
	g.Players[game.Player1].ManaPool.Add(mana.C, 1)
	g.Players[game.Player1].ManaPool.Add(mana.R, 3)
	mageID := addCardToHand(g, game.Player1, flashbackMageDefinition(
		t, "056b651e-e0e2-4333-9235-d1ffe8fcca29", "Stingcaster Mage",
	))
	cast := action.CastSpell(mageID, nil, 0, nil)
	if !containsAction(engine.legalActions(g, game.Player1), cast) ||
		!engine.applyAction(g, game.Player1, cast) {
		t.Fatal("could not cast Stingcaster Mage for {1}{R}")
	}
	resolveStackWithTriggers(engine, g, simPassPolicies())
	if g.Players[game.Player1].ManaPool.Total() != 2 {
		t.Fatal("casting Stingcaster Mage did not leave mana including {R} for Flashback")
	}
	castAndResolveGrantedFlashback(t, g, engine, targetID)
	if g.Players[game.Player1].ManaPool.Total() != 1 {
		t.Fatal("Flashback did not charge the sorcery's {R} mana cost")
	}

	source := permanentByCardID(g, mageID)
	if source == nil {
		t.Fatal("Stingcaster Mage did not enter the battlefield")
	}
	g.Turn.Phase = game.PhaseCombat
	g.Turn.Step = game.StepDeclareAttackers
	g.Combat = &game.CombatState{}
	attack := action.DeclareAttackers([]game.AttackDeclaration{{
		Attacker: source.ObjectID,
		Target:   game.AttackTarget{Player: game.Player2},
	}})
	if !containsAction(legalDeclareAttackersActions(g, game.Player1), attack) ||
		!engine.applyDeclareAttackers(g, game.Player1, mustDeclareAttackersPayload(t, attack)) {
		t.Fatal("Stingcaster Mage could not attack on the turn it entered with haste")
	}
}

// Source review: pinned corpus SHA-256 6da9ced0e19bd384771ab8f14051cc45a8dc90302082b875fa6e039d2399a1b4.
// Snapcaster Mage Oracle ID 2bb2eda7-3b38-4c56-870f-c3218a1056f5,
// printing revision 22b36ad5-bf4d-436a-9c3c-fa4acd0052fe. Exact printing data
// retrieved 2026-12-23 from https://api.scryfall.com/cards/22b36ad5-bf4d-436a-9c3c-fa4acd0052fe
// confirms {1}{U}, Creature — Human Wizard 2/1, and Oracle text: “Flash. When
// this creature enters, target instant or sorcery card in your graveyard gains
// flashback until end of turn. The flashback cost is equal to its mana cost.
// (You may cast that card from your graveyard for its flashback cost. Then
// exile it.)” The linked rulings response returned eleven WotC rulings,
// all dated 2025-06-06; all were read, including type-based timing, alternate
// cost, additional-cost, and stack-exit exile rules. Raw responses:
// .cardwork/snapcaster-card.json and .cardwork/snapcaster-rulings.json.
// Official Wizards CR effective 2026-11-06,
// https://media.wizards.com/2026/downloads/MagicCompRules%2020261106.txt,
// verified SHA-256 524f5195a1e5f54bb13c735edf399ac717a4458e2713f398d1a3e6877186b829.
// Read 115.1d, 603.3d, 304.1, 400.7g, 601.2a-i/601.3, 611.2a, 514.2,
// 702.8a, and 702.34a: Flash permits casting outside normal creature timing;
// the target is selected on the trigger's stack placement, and the grant
// permits an instant to be cast for its mana cost and exiled on stack exit.
func TestSnapcasterMageFlashbackScenario(t *testing.T) {
	g := game.NewGame([game.NumPlayers]game.PlayerConfig{})
	engine := NewEngine(nil)
	g.Turn.TurnNumber = 3
	setMainPhasePriority(g, game.Player2)
	g.Turn.PriorityPlayer = game.Player1

	targetID := addCardToGraveyard(g, game.Player1, flashbackTestSpell(
		"Flashback Instant", types.Instant, cost.Mana{cost.U},
	))
	g.Players[game.Player1].ManaPool.Add(mana.C, 1)
	g.Players[game.Player1].ManaPool.Add(mana.U, 3)
	mageID := addCardToHand(g, game.Player1, flashbackMageDefinition(
		t, "2bb2eda7-3b38-4c56-870f-c3218a1056f5", "Snapcaster Mage",
	))
	cast := action.CastSpell(mageID, nil, 0, nil)
	if !containsAction(engine.legalActions(g, game.Player1), cast) {
		t.Fatal("Snapcaster Mage was not available to cast at instant timing")
	}
	if !engine.applyAction(g, game.Player1, cast) {
		t.Fatal("could not cast Snapcaster Mage for {1}{U} at instant timing")
	}
	resolveStackWithTriggers(engine, g, simPassPolicies())
	g.Turn.PriorityPlayer = game.Player1
	if g.Players[game.Player1].ManaPool.Total() != 2 {
		t.Fatal("casting Snapcaster Mage did not leave mana including {U} for Flashback")
	}
	castAndResolveGrantedFlashback(t, g, engine, targetID)
	if g.Players[game.Player1].ManaPool.Total() != 1 {
		t.Fatal("Flashback did not charge the instant's {U} mana cost")
	}
}

// Source review: pinned corpus SHA-256 6da9ced0e19bd384771ab8f14051cc45a8dc90302082b875fa6e039d2399a1b4.
// Slickshot Lockpicker Oracle ID e6e4ad3c-079d-429b-9f29-b9e42a1a236f,
// printing revision 109a9464-ce30-4747-874e-3bbf75913081. Exact printing data
// retrieved 2026-12-23 from https://api.scryfall.com/cards/109a9464-ce30-4747-874e-3bbf75913081
// confirms {2}{U}, Creature — Human Rogue 2/3, and Oracle text: “When this
// creature enters, target instant or sorcery card in your graveyard gains
// flashback until end of turn. The flashback cost is equal to its mana cost.
// (You may cast that card from your graveyard for its flashback cost. Then
// exile it.) Plot {2}{U} (You may pay {2}{U} and exile this card from your hand.
// Cast it as a sorcery on a later turn without paying its mana cost. Plot only
// as a sorcery.)” Its linked rulings response returned fourteen WotC rulings
// dated 2024-04-12; all were read, including Plot timing, later-turn
// free casting, Flashback costs, and exile on stack exit. Raw responses:
// .cardwork/slickshot-card.json and .cardwork/slickshot-rulings.json.
// Official Wizards CR effective 2026-11-06,
// https://media.wizards.com/2026/downloads/MagicCompRules%2020261106.txt,
// verified SHA-256 524f5195a1e5f54bb13c735edf399ac717a4458e2713f398d1a3e6877186b829.
// Read 115.1d, 603.3d, 400.7g, 601.2a-i/601.3, 611.2a, 514.2, 702.34a,
// 116.2k, and 702.170a-f: Plot is a sorcery-speed special action and permits
// its owner to cast the plotted card for free on a later turn; its ETB trigger
// then grants the chosen graveyard spell Flashback through cleanup.
func TestSlickshotLockpickerPlotsAndGrantsFlashback(t *testing.T) {
	g := game.NewGame([game.NumPlayers]game.PlayerConfig{})
	engine := NewEngine(nil)
	g.Turn.TurnNumber = 3
	setMainPhasePriority(g, game.Player1)

	targetID := addCardToGraveyard(g, game.Player1, flashbackTestSpell(
		"Flashback Instant", types.Instant, cost.Mana{cost.U},
	))
	g.Players[game.Player1].ManaPool.Add(mana.C, 3)
	g.Players[game.Player1].ManaPool.Add(mana.U, 4)
	lockpickerID := addCardToHand(g, game.Player1, flashbackMageDefinition(
		t, "e6e4ad3c-079d-429b-9f29-b9e42a1a236f", "Slickshot Lockpicker",
	))
	plot := action.PlotCard(lockpickerID)
	if !containsAction(engine.legalActions(g, game.Player1), plot) ||
		!engine.applyAction(g, game.Player1, plot) {
		t.Fatal("could not plot Slickshot Lockpicker for {2}{U}")
	}
	if g.Players[game.Player1].Hand.Contains(lockpickerID) ||
		!g.Players[game.Player1].Exile.Contains(lockpickerID) ||
		g.Players[game.Player1].ManaPool.Total() != 4 {
		t.Fatal("Plot did not exile Slickshot Lockpicker and pay {2}{U}")
	}

	g.Turn.TurnNumber++
	setMainPhasePriority(g, game.Player1)
	cast := action.CastSpellFromZone(lockpickerID, zone.Exile, nil, 0, nil)
	if !containsAction(engine.legalActions(g, game.Player1), cast) {
		t.Fatal("plotted Slickshot Lockpicker was not available on a later turn")
	}
	if !engine.applyAction(g, game.Player1, cast) {
		t.Fatal("could not cast plotted Slickshot Lockpicker for free")
	}
	if g.Players[game.Player1].ManaPool.Total() != 4 {
		t.Fatal("casting the plotted creature spent mana")
	}
	resolveStackWithTriggers(engine, g, simPassPolicies())
	castAndResolveGrantedFlashback(t, g, engine, targetID)
	if g.Players[game.Player1].ManaPool.Total() != 3 {
		t.Fatal("Flashback did not charge the instant's {U} mana cost")
	}
}
