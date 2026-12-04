package rules

import (
	"testing"

	"github.com/natefinch/council4/mtg/cards"
	"github.com/natefinch/council4/mtg/game"
	"github.com/natefinch/council4/mtg/game/action"
	"github.com/natefinch/council4/mtg/game/mana"
	"github.com/natefinch/council4/mtg/game/zone"
)

// Source review: pinned Oracle corpus SHA-256
// 6da9ced0e19bd384771ab8f14051cc45a8dc90302082b875fa6e039d2399a1b4;
// Raging Goblinoids Oracle ID c807b53f-2917-41a0-812c-57240b623365, printing
// revision 8519598f-ab7f-49b0-90cc-c0b6422ebdf8. Exact-printing Scryfall card
// data retrieved 2026-12-03 from
// https://api.scryfall.com/cards/8519598f-ab7f-49b0-90cc-c0b6422ebdf8 confirms
// {4}{R} Creature — Goblin Berserker Villain, 5/4, with "Haste" and "Mayhem
// {2}{R} (You may cast this card from your graveyard for {2}{R} if you
// discarded it this turn. Timing rules still apply.)". The exact-printing
// rulings at
// https://api.scryfall.com/cards/8519598f-ab7f-49b0-90cc-c0b6422ebdf8/rulings
// returned HTTP 200 with two WotC rulings dated 2025-09-19: Mayhem is an
// alternative cost for a card discarded that turn and additional costs still
// apply; normal timing rules still apply to a Mayhem cast.
// Official Comprehensive Rules effective 2026-11-06,
// https://media.wizards.com/2026/downloads/MagicCompRules%2020261106.txt,
// verified SHA-256
// 524f5195a1e5f54bb13c735edf399ac717a4458e2713f398d1a3e6877186b829.
// Read 702.187a-b, 118.9a-d, 601.2b/f-h, 601.3, 302.1/302.6, and
// 702.10a-b: Mayhem permits this discarded graveyard object to be cast for
// {2}{R} under normal creature timing; haste then permits it to attack despite
// not having been controlled since the turn began.
func TestRagingGoblinoidsMayhemCastAttacksThisTurn(t *testing.T) {
	registry := cards.NewDefaultRegistry()
	def, err := registry.LookupOracleID("c807b53f-2917-41a0-812c-57240b623365")
	if err != nil || def == nil || def.Name != "Raging Goblinoids" {
		t.Fatalf("registered Raging Goblinoids lookup = %v, %v", def, err)
	}

	g := game.NewGame([game.NumPlayers]game.PlayerConfig{})
	engine := NewEngine(nil)
	cardID := addCardToHand(g, game.Player1, def)
	if !discardCardFromHand(g, game.Player1, cardID) {
		t.Fatal("could not discard Raging Goblinoids to establish Mayhem eligibility")
	}
	player := g.Players[game.Player1]
	player.ManaPool.Add(mana.R, 1)
	player.ManaPool.Add(mana.C, 2)
	setMainPhasePriority(g, game.Player1)

	cast := action.CastSpellFromZone(cardID, zone.Graveyard, nil, 0, nil)
	if !containsAction(engine.legalActions(g, game.Player1), cast) {
		t.Fatal("Raging Goblinoids was not offered for its {2}{R} Mayhem cost after being discarded this turn")
	}
	if !engine.applyAction(g, game.Player1, cast) {
		t.Fatal("could not cast Raging Goblinoids from the graveyard for Mayhem")
	}
	spell, ok := g.Stack.Peek()
	if !ok || player.ManaPool.Total() != 0 || spell.SourceZone != zone.Graveyard ||
		spell.AlternativeCost != 1 {
		t.Fatalf("wrong Mayhem payment or source: spell=%+v remaining mana=%d",
			spell, player.ManaPool.Total())
	}

	engine.resolveTopOfStack(g, &TurnLog{})
	var goblinoids *game.Permanent
	for _, permanent := range g.Battlefield {
		if permanent.CardInstanceID == cardID {
			goblinoids = permanent
			break
		}
	}
	if goblinoids == nil {
		t.Fatal("Raging Goblinoids did not enter the battlefield after resolving")
	}

	g.Turn.ActivePlayer = game.Player1
	g.Turn.Phase = game.PhaseCombat
	g.Turn.Step = game.StepDeclareAttackers
	g.Combat = &game.CombatState{}
	attack := action.DeclareAttackers([]game.AttackDeclaration{{
		Attacker: goblinoids.ObjectID,
		Target:   game.AttackTarget{Player: game.Player2},
	}})
	if !containsAction(legalDeclareAttackersActions(g, game.Player1), attack) {
		t.Fatal("Raging Goblinoids could not attack the turn it entered despite haste")
	}
	if !engine.applyDeclareAttackers(g, game.Player1, mustDeclareAttackersPayload(t, attack)) {
		t.Fatal("Engine rejected Raging Goblinoids' same-turn attack")
	}
	if len(g.Combat.Attackers) != 1 || g.Combat.Attackers[0].Attacker != goblinoids.ObjectID {
		t.Fatalf("attackers = %+v, want Raging Goblinoids attacking Player2", g.Combat.Attackers)
	}
}
