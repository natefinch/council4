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
// Magus of the Tabernacle Oracle ID 8ab4d31e-7187-4ba1-97cb-1a0a11ab28bf, printing/revision dd520f8c-93fb-4cf3-8dd5-d05abbd86c74:
// "All creatures have \"At the beginning of your upkeep, sacrifice this creature unless you pay {1}.\""
// Scryfall rulings https://api.scryfall.com/cards/dd520f8c-93fb-4cf3-8dd5-d05abbd86c74/rulings returned no rulings on 2026-12-24.
// Pendrell Mists Oracle ID b18b8415-a0b1-459d-8c6b-896381184935, printing/revision b902b972-3a93-4e4e-aa77-02ada81e6b95:
// "All creatures have \"At the beginning of your upkeep, sacrifice this creature unless you pay {1}.\""
// Scryfall rulings https://api.scryfall.com/cards/b902b972-3a93-4e4e-aa77-02ada81e6b95/rulings returned two rulings (2008-04-01):
// "When the ability resolves, you choose whether to sacrifice the creature or perform the other action. If you can’t perform the other action, then you must sacrifice the creature."
// "If the creature is no longer on the battlefield when the ability resolves, you may still perform the action if you want."
// Read official WotC Comprehensive Rules effective 2026-11-06, from https://media.wizards.com/2026/downloads/MagicCompRules%2020261106.txt
// (verified local copy .cardwork/source/MagicCompRules-20261106.txt): 113.10, 611.3a-b and 613.1f (the static effect continuously grants the ability to creatures in layer 6);
// 109.5, 503.1a, 603.1-.3, 603.5 and 117.5 (each creature's controller has the upkeep trigger, which goes on the stack and handles the "unless" choice on resolution);
// 118.12 and 608.2g (the optional cost is paid during resolution, with mana abilities available); 701.21a (the creature's controller sacrifices that permanent).
func TestCreatureUpkeepTax(t *testing.T) {
	for _, test := range []struct {
		name           string
		oracleID       string
		castColor      mana.Color
		sourceCreature bool
	}{
		{
			name:           "MagusOfTheTabernacle",
			oracleID:       "8ab4d31e-7187-4ba1-97cb-1a0a11ab28bf",
			castColor:      mana.W,
			sourceCreature: true,
		},
		{
			name:      "PendrellMists",
			oracleID:  "b18b8415-a0b1-459d-8c6b-896381184935",
			castColor: mana.U,
		},
	} {
		t.Run(test.name, func(t *testing.T) {
			runCreatureUpkeepTaxScenario(t, test.oracleID, test.castColor, test.sourceCreature)
		})
	}
}

func runCreatureUpkeepTaxScenario(t *testing.T, oracleID string, castColor mana.Color, sourceCreature bool) {
	t.Helper()
	g := game.NewGame([game.NumPlayers]game.PlayerConfig{})
	engine := NewEngine(nil)

	def, err := cards.NewDefaultRegistry().LookupOracleID(oracleID)
	if err != nil {
		t.Fatalf("default-registry lookup for %s failed: %v", oracleID, err)
	}
	cardID := addCardToHand(g, game.Player1, def)
	g.Players[game.Player1].ManaPool.Add(mana.C, 3)
	g.Players[game.Player1].ManaPool.Add(castColor, 1)
	setMainPhasePriority(g, game.Player1)
	if !engine.applyAction(g, game.Player1, action.CastSpell(cardID, nil, 0, nil)) {
		t.Fatalf("casting %s failed", def.Name)
	}
	engine.resolveTopOfStackWithChoices(g, simPassPolicies(), &TurnLog{})
	source := creatureUpkeepTaxPermanentByCardID(g, cardID)
	if source == nil {
		t.Fatalf("%s did not enter the battlefield", def.Name)
	}

	payingCreature := source
	if !sourceCreature {
		payingCreature = addCombatPermanent(g, game.Player1, &game.CardDef{CardFace: game.CardFace{
			Name: "Creature Upkeep Tax Payer", Types: []types.Card{types.Creature},
		}})
	}
	unpaidCreature := addCombatPermanent(g, game.Player2, &game.CardDef{CardFace: game.CardFace{
		Name: "Creature Upkeep Tax Opponent", Types: []types.Card{types.Creature},
	}})

	g.Players[game.Player1].ManaPool.Add(mana.C, 1)
	g.Turn.ActivePlayer = game.Player1
	g.Turn.Step = game.StepUpkeep
	emitBeginningOfStepEvent(g, game.StepUpkeep)
	if !engine.putTriggeredAbilitiesOnStackWithChoices(g, simPassPolicies(), &TurnLog{}) {
		t.Fatal("Player 1 upkeep did not trigger")
	}
	if got := g.Stack.Size(); got != 1 {
		t.Fatalf("Player 1 upkeep produced %d triggers, want 1", got)
	}
	paymentChoice := &choiceOnlyAgent{choices: [][]int{{1}}}
	agents := simPassPolicies()
	agents[game.Player1] = paymentChoice
	engine.resolveTopOfStackWithChoices(g, agents, &TurnLog{})
	if paymentChoice.next != 1 {
		t.Fatal("the affordable upkeep payment was not offered")
	}
	if got := g.Players[game.Player1].ManaPool.Total(); got != 0 {
		t.Fatalf("Player 1 has %d mana after paying the upkeep tax, want 0", got)
	}
	if !creatureUpkeepTaxOnBattlefield(g, payingCreature) {
		t.Fatal("the creature that paid the upkeep tax was sacrificed")
	}

	g.Turn.ActivePlayer = game.Player2
	g.Turn.Step = game.StepUpkeep
	emitBeginningOfStepEvent(g, game.StepUpkeep)
	if !engine.putTriggeredAbilitiesOnStackWithChoices(g, simPassPolicies(), &TurnLog{}) {
		t.Fatal("Player 2 upkeep did not trigger")
	}
	if got := g.Stack.Size(); got != 1 {
		t.Fatalf("Player 2 upkeep produced %d triggers, want 1", got)
	}
	engine.resolveTopOfStackWithChoices(g, simPassPolicies(), &TurnLog{})
	if creatureUpkeepTaxOnBattlefield(g, unpaidCreature) ||
		!g.Players[game.Player2].Graveyard.Contains(unpaidCreature.CardInstanceID) {
		t.Fatal("the unpaid creature was not sacrificed during its controller's upkeep")
	}
	if !creatureUpkeepTaxOnBattlefield(g, source) {
		t.Fatalf("%s left the battlefield during the scenario", def.Name)
	}
}

func creatureUpkeepTaxPermanentByCardID(g *game.Game, cardID id.ID) *game.Permanent {
	for _, permanent := range g.Battlefield {
		if permanent.CardInstanceID == cardID {
			return permanent
		}
	}
	return nil
}

func creatureUpkeepTaxOnBattlefield(g *game.Game, want *game.Permanent) bool {
	for _, permanent := range g.Battlefield {
		if permanent.ObjectID == want.ObjectID {
			return true
		}
	}
	return false
}
