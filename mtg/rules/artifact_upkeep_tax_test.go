package rules

import (
	"testing"

	"github.com/natefinch/council4/mtg/cards"
	"github.com/natefinch/council4/mtg/game"
	"github.com/natefinch/council4/mtg/game/action"
	"github.com/natefinch/council4/mtg/game/id"
	"github.com/natefinch/council4/mtg/game/mana"
	"github.com/natefinch/council4/mtg/game/types"
)

// Source review: pinned Oracle corpus SHA-256 6da9ced0e19bd384771ab8f14051cc45a8dc90302082b875fa6e039d2399a1b4.
// Kataki, War's Wage Oracle ID 27ffa6e9-c161-4f53-8b41-7fae5f199f41, printing/revision 4d84ac44-01d8-415e-af69-7c608ac8ae20:
// "All artifacts have \"At the beginning of your upkeep, sacrifice this artifact unless you pay {1}.\""
// Scryfall rulings URL https://api.scryfall.com/cards/4d84ac44-01d8-415e-af69-7c608ac8ae20/rulings returned no rulings on 2026-12-24.
// Read official WotC Comprehensive Rules effective 2026-11-06 (https://media.wizards.com/2026/downloads/MagicCompRules%2020261106.docx):
// 113.10, 611.3, 611.3a, 613.1f (the live static effect grants the ability to all current artifacts in layer 6);
// 109.5, 503.1a, 603.1-.3, 117.5 (each artifact's controller's upkeep triggers its granted ability and puts it on the stack);
// 118.12, 608.2g, 113.7a, 701.21a (payment is optional during resolution, mana abilities can be activated, and an unpaid trigger has its controller sacrifice that artifact).
func TestKatakiWarsWageArtifactUpkeepTax(t *testing.T) {
	runArtifactUpkeepTaxScenario(t, "27ffa6e9-c161-4f53-8b41-7fae5f199f41", 1, mana.W, 1)
}

// Source review: pinned Oracle corpus SHA-256 6da9ced0e19bd384771ab8f14051cc45a8dc90302082b875fa6e039d2399a1b4.
// Energy Flux Oracle ID 7a756cd1-29a8-4edf-bb74-fbb5b4020022, printing/revision 78ae772e-cd54-4860-b8a8-94c934853772:
// "All artifacts have \"At the beginning of your upkeep, sacrifice this artifact unless you pay {2}.\""
// Scryfall rulings URL https://api.scryfall.com/cards/78ae772e-cd54-4860-b8a8-94c934853772/rulings returned no rulings on 2026-12-24.
// Read official WotC Comprehensive Rules effective 2026-11-06 (https://media.wizards.com/2026/downloads/MagicCompRules%2020261106.docx):
// 113.10, 611.3, 611.3a, 613.1f (the live static effect grants the ability to all current artifacts in layer 6);
// 109.5, 503.1a, 603.1-.3, 117.5 (each artifact's controller's upkeep triggers its granted ability and puts it on the stack);
// 118.12, 608.2g, 113.7a, 701.21a (payment is optional during resolution, mana abilities can be activated, and an unpaid trigger has its controller sacrifice that artifact).
func TestEnergyFluxArtifactUpkeepTax(t *testing.T) {
	runArtifactUpkeepTaxScenario(t, "7a756cd1-29a8-4edf-bb74-fbb5b4020022", 2, mana.U, 2)
}

func runArtifactUpkeepTaxScenario(t *testing.T, oracleID string, castGeneric int, castColor mana.Color, tax int) {
	t.Helper()
	g := game.NewGame([game.NumPlayers]game.PlayerConfig{})
	engine := NewEngine(nil)

	def, err := cards.NewDefaultRegistry().LookupOracleID(oracleID)
	if err != nil {
		t.Fatalf("default-registry lookup for %s failed: %v", oracleID, err)
	}
	cardID := addCardToHand(g, game.Player1, def)
	if castGeneric > 0 {
		g.Players[game.Player1].ManaPool.Add(mana.C, castGeneric)
	}
	g.Players[game.Player1].ManaPool.Add(castColor, 1)
	setMainPhasePriority(g, game.Player1)
	if !engine.applyAction(g, game.Player1, action.CastSpell(cardID, nil, 0, nil)) {
		t.Fatalf("casting %s failed", def.Name)
	}
	engine.resolveTopOfStackWithChoices(g, simPassPolicies(), &TurnLog{})
	if got := g.Players[game.Player1].ManaPool.Total(); got != 0 {
		t.Fatalf("casting %s left %d mana, want exact payment", def.Name, got)
	}
	if !artifactTaxOnBattlefieldByCard(g, cardID) {
		t.Fatalf("%s did not enter the battlefield", def.Name)
	}

	artifact := addCombatPermanent(g, game.Player1, &game.CardDef{CardFace: game.CardFace{
		Name: "Artifact Upkeep Tax Test Artifact", Types: []types.Card{types.Artifact},
	}})
	artifactCreature := addCombatPermanent(g, game.Player1, &game.CardDef{CardFace: game.CardFace{
		Name: "Artifact Upkeep Tax Test Artifact Creature", Types: []types.Card{types.Artifact, types.Creature},
	}})
	opponentArtifact := addCombatPermanent(g, game.Player2, &game.CardDef{CardFace: game.CardFace{
		Name: "Artifact Upkeep Tax Opponent Artifact", Types: []types.Card{types.Artifact},
	}})

	g.Players[game.Player1].ManaPool.Add(mana.C, tax)
	p1Agents := simPassPolicies()
	decliner := &choiceOnlyAgent{choices: [][]int{{0}}}
	p1Agents[game.Player1] = decliner
	resolveArtifactTaxUpkeep(t, g, engine, game.Player1, 2, p1Agents)
	if decliner.next != 1 {
		t.Fatal("the affordable upkeep payment was not offered for an explicit decline")
	}
	if artifactTaxOnBattlefield(g, artifact) == artifactTaxOnBattlefield(g, artifactCreature) {
		t.Fatal("Player 1's artifacts did not resolve one voluntary decline and one payment")
	}
	if g.Players[game.Player1].Graveyard.Contains(artifact.CardInstanceID) ==
		g.Players[game.Player1].Graveyard.Contains(artifactCreature.CardInstanceID) {
		t.Fatal("exactly one of Player 1's unpaid artifacts should be sacrificed")
	}
	if got := g.Players[game.Player1].ManaPool.Total(); got != 0 {
		t.Fatalf("Player 1 has %d mana after paying one upkeep tax, want 0", got)
	}
	if !artifactTaxOnBattlefield(g, opponentArtifact) {
		t.Fatal("opponent's artifact was taxed during Player 1's upkeep")
	}

	resolveArtifactTaxUpkeep(t, g, engine, game.Player2, 1, simPassPolicies())
	if artifactTaxOnBattlefield(g, opponentArtifact) ||
		!g.Players[game.Player2].Graveyard.Contains(opponentArtifact.CardInstanceID) {
		t.Fatal("opponent's artifact was not sacrificed during its controller's upkeep")
	}
	if artifactTaxOnBattlefield(g, artifact) == artifactTaxOnBattlefield(g, artifactCreature) {
		t.Fatal("Player 1's artifacts were taxed during Player 2's upkeep")
	}
}

func resolveArtifactTaxUpkeep(t *testing.T, g *game.Game, engine *Engine, player game.PlayerID, expectedTriggers int, agents [game.NumPlayers]PlayerAgent) {
	t.Helper()
	g.Turn.ActivePlayer = player
	g.Turn.Step = game.StepUpkeep
	emitBeginningOfStepEvent(g, game.StepUpkeep)
	if !engine.putTriggeredAbilitiesOnStackWithChoices(g, simPassPolicies(), &TurnLog{}) {
		t.Fatalf("upkeep for player %v did not trigger", player)
	}
	if got := g.Stack.Size(); got != expectedTriggers {
		t.Fatalf("player %v upkeep produced %d triggers, want %d", player, got, expectedTriggers)
	}
	log := TurnLog{}
	for range expectedTriggers {
		engine.resolveTopOfStackWithChoices(g, agents, &log)
	}
}

func artifactTaxOnBattlefield(g *game.Game, want *game.Permanent) bool {
	for _, permanent := range g.Battlefield {
		if permanent.ObjectID == want.ObjectID {
			return true
		}
	}
	return false
}

func artifactTaxOnBattlefieldByCard(g *game.Game, cardID id.ID) bool {
	for _, permanent := range g.Battlefield {
		if permanent.CardInstanceID == cardID {
			return true
		}
	}
	return false
}
