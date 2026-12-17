package rules

import (
	"testing"

	"github.com/natefinch/council4/mtg/cards"
	"github.com/natefinch/council4/mtg/game"
	"github.com/natefinch/council4/mtg/game/action"
	"github.com/natefinch/council4/mtg/game/color"
	"github.com/natefinch/council4/mtg/game/counter"
	"github.com/natefinch/council4/mtg/game/mana"
	"github.com/natefinch/council4/mtg/game/types"
)

const mindHarnessTestOracleID = "bba30360-c54a-4906-8b2e-84bb1209c43d"

// Source review: pinned Oracle corpus SHA-256 6da9ced0e19bd384771ab8f14051cc45a8dc90302082b875fa6e039d2399a1b4; Oracle ID bba30360-c54a-4906-8b2e-84bb1209c43d, printing revision 5bf17780-801d-4ab8-91f4-a803ede51395. The current Scryfall printing fetched 2026-12-16 matches the pinned text: {U}; “Enchant red or green creature / Cumulative upkeep {1} (At the beginning of your upkeep, put an age counter on this permanent, then sacrifice it unless you pay its upkeep cost for each age counter on it.) / You control enchanted creature.” Rulings URI https://api.scryfall.com/cards/5bf17780-801d-4ab8-91f4-a803ede51395/rulings fetched 2026-12-16 returned an empty rulings list.
// Official Wizards Comprehensive Rules effective 2026-09-25 per the pinned rules edition; https://media.wizards.com/2026/downloads/MagicCompRules%2020260925.txt (verified retained copy: .cardwork/source-review/red-green-aura-family/MagicCompRules-20260925.txt). Read 109.5 (static-ability “you” is the object's current controller), 303.4a-b/c/e, 702.5a-b, 601.2c, 608.2b, 611.3a-b, 613.1b, and 702.24a-b: the Aura targets/attaches to the qualifying creature; its static effect applies in layer 2 while it remains on the battlefield and changes control to the Aura's current controller; cumulative upkeep triggers on that controller's upkeep, adds an age counter, charges once per age counter, and sacrifices the Aura if unpaid.
func TestMindHarnessControlsEnchantedCreatureAndPaysCumulativeUpkeep(t *testing.T) {
	def, err := cards.NewDefaultRegistry().LookupOracleID(mindHarnessTestOracleID)
	if err != nil {
		t.Fatalf("default registry lookup for Mind Harness: %v", err)
	}

	g := game.NewGame([game.NumPlayers]game.PlayerConfig{})
	engine := NewEngine(nil)
	setMainPhasePriority(g, game.Player1)
	target := addCombatPermanent(g, game.Player2, &game.CardDef{CardFace: game.CardFace{
		Name: "green target", Types: []types.Card{types.Creature}, Colors: []color.Color{color.Green},
	}})
	spellID := addCardToHand(g, game.Player1, def)
	g.Players[game.Player1].ManaPool.Add(mana.U, 1)
	cast := action.CastSpell(spellID, []game.Target{game.PermanentTarget(target.ObjectID)}, 0, nil)
	if !containsAction(engine.legalActions(g, game.Player1), cast) || !engine.applyAction(g, game.Player1, cast) {
		t.Fatal("Mind Harness could not be cast targeting the green creature")
	}
	if g.Players[game.Player1].ManaPool.Total() != 0 {
		t.Fatal("Mind Harness did not pay its {U} mana cost")
	}
	engine.resolveTopOfStack(g, &TurnLog{})
	aura, ok := findPermanentByCardID(g, spellID)
	if !ok || !aura.AttachedTo.Exists || aura.AttachedTo.Val != target.ObjectID {
		t.Fatal("Mind Harness did not enter attached to the targeted green creature")
	}
	if got := effectiveController(g, target); got != game.Player1 {
		t.Fatalf("Mind Harness left its enchanted creature under player %d", got)
	}

	g.Players[game.Player1].ManaPool.Add(mana.C, 1)
	emitBeginningOfStepEvent(g, game.StepUpkeep)
	if !engine.putTriggeredAbilitiesOnStack(g) {
		t.Fatal("Mind Harness cumulative upkeep did not trigger during its controller's upkeep")
	}
	firstLog := TurnLog{}
	firstAgents := [game.NumPlayers]PlayerAgent{
		game.Player1: &choiceOnlyAgent{choices: [][]int{{1}}},
	}
	engine.resolveTopOfStackWithChoices(g, firstAgents, &firstLog)
	if got := aura.Counters.Get(counter.Age); got != 1 {
		t.Fatalf("first upkeep age counters = %d, want 1", got)
	}
	if len(firstLog.Choices) != 1 || firstLog.Choices[0].Request.Prompt != "Pay {1}?" {
		t.Fatalf("first upkeep choices = %+v, want the {1} payment", firstLog.Choices)
	}
	if _, ok := g.PermanentByID(aura.ObjectID); !ok || g.Players[game.Player1].ManaPool.Total() != 0 {
		t.Fatal("Mind Harness was sacrificed or failed to pay its cumulative upkeep")
	}
	if got := effectiveController(g, target); got != game.Player1 {
		t.Fatalf("Mind Harness stopped controlling its enchanted creature after payment; controller = %d", got)
	}
}
