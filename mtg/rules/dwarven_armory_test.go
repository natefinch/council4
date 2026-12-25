package rules

import (
	"testing"

	"github.com/natefinch/council4/mtg/cards"
	"github.com/natefinch/council4/mtg/game"
	"github.com/natefinch/council4/mtg/game/action"
	"github.com/natefinch/council4/mtg/game/counter"
	"github.com/natefinch/council4/mtg/game/id"
	"github.com/natefinch/council4/mtg/game/mana"
	"github.com/natefinch/council4/mtg/game/types"
)

// Source review: pinned Oracle corpus SHA-256 6da9ced0e19bd384771ab8f14051cc45a8dc90302082b875fa6e039d2399a1b4;
// Dwarven Armory Oracle ID aba53a54-8666-430d-899e-45ad9f783a4a,
// printing/revision 7d14a430-6e08-40cf-970a-cae84bba6ef7: "{2}, Sacrifice a
// land: Put a +2/+2 counter on target creature. Activate only during any
// upkeep step." The current Scryfall card record retrieved 2026-12-25 agrees.
// Its rulings endpoint
// https://api.scryfall.com/cards/7d14a430-6e08-40cf-970a-cae84bba6ef7/rulings
// returned the WotC 2004-10-04 ruling: the ability can be activated during an
// opponent's upkeep as well as its controller's. Read WotC's Comprehensive
// Rules effective 2026-11-06, from https://magic.wizards.com/en/rules,
// verified local copy .cardwork/MagicCompRules-20261106.txt: 117.1b, 503.1,
// 602.2, 118.3, 115.1-2 and 122.1 govern upkeep timing, costs, target
// selection and the counter result.
func TestDwarvenArmoryActivatesOnAnOpponentUpkeep(t *testing.T) {
	def, err := cards.NewDefaultRegistry().LookupOracleID("aba53a54-8666-430d-899e-45ad9f783a4a")
	if err != nil {
		t.Fatalf("lookup Dwarven Armory: %v", err)
	}

	g := game.NewGame([game.NumPlayers]game.PlayerConfig{})
	engine := NewEngine(nil)
	card := addCardToHand(g, game.Player1, def)
	sacrificedLand := addCombatPermanent(g, game.Player1, &game.CardDef{CardFace: game.CardFace{
		Name:  "Sacrifice Land",
		Types: []types.Card{types.Land},
	}})
	target := addCombatCreaturePermanentWithPower(g, game.Player2, 2)
	g.Players[game.Player1].ManaPool.Add(mana.C, 2)
	g.Players[game.Player1].ManaPool.Add(mana.R, 2)
	setMainPhasePriority(g, game.Player1)
	if !engine.applyAction(g, game.Player1, action.CastSpell(card, nil, 0, nil)) {
		t.Fatal("Dwarven Armory could not be cast for {2}{R}{R}")
	}
	engine.resolveTopOfStack(g, nil)
	if !g.Players[game.Player1].ManaPool.IsEmpty() {
		t.Fatal("Dwarven Armory did not pay its printed mana cost")
	}

	g.Players[game.Player1].ManaPool.Add(mana.C, 2)
	armory := findPermanentForCard(g, card)
	if armory == nil {
		t.Fatal("Dwarven Armory did not enter the battlefield")
	}
	activate := action.ActivateAbility(
		armory.ObjectID, 0,
		[]game.Target{game.PermanentTarget(target.ObjectID)}, 0,
	)
	if containsAction(engine.legalActions(g, game.Player1), activate) {
		t.Fatal("Dwarven Armory activation was offered outside an upkeep")
	}

	g.Turn.ActivePlayer, g.Turn.PriorityPlayer = game.Player2, game.Player1
	g.Turn.Phase, g.Turn.Step = game.PhaseBeginning, game.StepUpkeep
	if !containsAction(engine.legalActions(g, game.Player1), activate) ||
		!engine.applyAction(g, game.Player1, activate) {
		t.Fatal("Dwarven Armory could not activate during an opponent's upkeep")
	}
	if !g.Players[game.Player1].ManaPool.IsEmpty() {
		t.Fatal("Dwarven Armory activation did not pay {2}")
	}
	if !g.Players[game.Player1].Graveyard.Contains(sacrificedLand.CardInstanceID) {
		t.Fatal("Dwarven Armory did not sacrifice a land as an activation cost")
	}
	if got := target.Counters.Get(counter.PlusTwoPlusTwo); got != 0 {
		t.Fatalf("target received +2/+2 counters before ability resolution: %d", got)
	}
	engine.resolveTopOfStack(g, nil)
	if got := target.Counters.Get(counter.PlusTwoPlusTwo); got != 1 {
		t.Fatalf("target +2/+2 counters = %d, want 1", got)
	}
}

func findPermanentForCard(g *game.Game, cardID id.ID) *game.Permanent {
	for _, permanent := range g.Battlefield {
		if permanent.CardInstanceID == cardID {
			return permanent
		}
	}
	return nil
}
