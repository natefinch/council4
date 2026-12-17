package rules

import (
	"testing"

	"github.com/natefinch/council4/mtg/cards"
	"github.com/natefinch/council4/mtg/game"
	"github.com/natefinch/council4/mtg/game/action"
	"github.com/natefinch/council4/mtg/game/color"
	"github.com/natefinch/council4/mtg/game/mana"
	"github.com/natefinch/council4/mtg/game/types"
)

const controlledInstinctsTestOracleID = "7d56d2e2-e83b-4505-af8e-1fd207e161af"

// Source review: pinned Oracle corpus SHA-256 6da9ced0e19bd384771ab8f14051cc45a8dc90302082b875fa6e039d2399a1b4; Oracle ID 7d56d2e2-e83b-4505-af8e-1fd207e161af, printing revision b04e58e8-cb01-49b0-89b7-26536eb44e97. The current Scryfall printing fetched 2026-12-16 matches the pinned text: {U}; “Enchant red or green creature / Enchanted creature doesn't untap during its controller's untap step.” Rulings URI https://api.scryfall.com/cards/b04e58e8-cb01-49b0-89b7-26536eb44e97/rulings fetched 2026-12-16 returned two WotC rulings dated 2009-02-01: an untapped red or green creature is legal; if the enchanted creature is neither red nor green, the Aura is put into its owner's graveyard as a state-based action.
// Official Wizards Comprehensive Rules effective 2026-09-25 per the pinned rules edition; https://media.wizards.com/2026/downloads/MagicCompRules%2020260925.txt (verified retained copy: .cardwork/source-review/red-green-aura-family/MagicCompRules-20260925.txt). Read 303.4a-b/c/e, 702.5a-b, 601.2c, 608.2b, and 502.3-4: enchant defines the Aura spell's target; its target is rechecked on resolution and it enters attached; illegal Aura attachments go to the owner's graveyard as a state-based action; continuous restrictions can keep permanents from untapping in the untap step, where no player receives priority.
func TestControlledInstinctsAttachesAndStopsUntap(t *testing.T) {
	def, err := cards.NewDefaultRegistry().LookupOracleID(controlledInstinctsTestOracleID)
	if err != nil {
		t.Fatalf("default registry lookup for Controlled Instincts: %v", err)
	}

	g := game.NewGame([game.NumPlayers]game.PlayerConfig{})
	engine := NewEngine(nil)
	setMainPhasePriority(g, game.Player1)
	target := addCombatPermanent(g, game.Player2, &game.CardDef{CardFace: game.CardFace{
		Name: "green target", Types: []types.Card{types.Creature}, Colors: []color.Color{color.Green},
	}})
	nonqualifying := addCombatPermanent(g, game.Player2, &game.CardDef{CardFace: game.CardFace{
		Name: "blue creature", Types: []types.Card{types.Creature}, Colors: []color.Color{color.Blue},
	}})
	target.Tapped = true
	auraID := addCardToHand(g, game.Player1, def)
	g.Players[game.Player1].ManaPool.Add(mana.U, 1)

	badTarget := action.CastSpell(auraID, []game.Target{game.PermanentTarget(nonqualifying.ObjectID)}, 0, nil)
	if containsAction(engine.legalActions(g, game.Player1), badTarget) {
		t.Fatal("Controlled Instincts could target a blue creature")
	}
	cast := action.CastSpell(auraID, []game.Target{game.PermanentTarget(target.ObjectID)}, 0, nil)
	if !containsAction(engine.legalActions(g, game.Player1), cast) || !engine.applyAction(g, game.Player1, cast) {
		t.Fatal("Controlled Instincts could not be cast targeting the green creature")
	}
	if g.Players[game.Player1].ManaPool.Total() != 0 {
		t.Fatal("Controlled Instincts did not pay its {U} mana cost")
	}
	engine.resolveTopOfStack(g, &TurnLog{})
	aura, ok := findPermanentByCardID(g, auraID)
	if !ok || !aura.AttachedTo.Exists || aura.AttachedTo.Val != target.ObjectID {
		t.Fatal("Controlled Instincts did not enter attached to the targeted green creature")
	}

	addCardToLibrary(g, game.Player2, &game.CardDef{CardFace: game.CardFace{Name: "draw step card"}})
	g.Turn.ActivePlayer = game.Player2
	g.Turn.PriorityPlayer = game.Player2
	engine.runBeginningPhase(g, [game.NumPlayers]PlayerAgent{}, &TurnLog{})
	if !target.Tapped {
		t.Fatal("the enchanted creature untapped during its controller's untap step")
	}
}
