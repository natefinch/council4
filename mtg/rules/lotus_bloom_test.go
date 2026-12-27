package rules

import (
	"testing"

	"github.com/natefinch/council4/mtg/game"
	"github.com/natefinch/council4/mtg/game/action"
	"github.com/natefinch/council4/mtg/game/mana"
)

// Source review:
//   - Oracle 04cf02dc-f053-414e-87d8-1537f25bcbf4, printing
//     db89ae4d-1cc2-41d8-a4de-a54b958c4429; pinned corpus
//     /Users/natefinch/Library/Caches/council4/pinned/6da9ced0e19bd384771ab8f14051cc45a8dc90302082b875fa6e039d2399a1b4.json.
//     Current Scryfall printing
//     https://api.scryfall.com/cards/db89ae4d-1cc2-41d8-a4de-a54b958c4429
//     checked 2026-12-26 and matches its exact Oracle text. Printing-specific rulings
//     https://api.scryfall.com/cards/db89ae4d-1cc2-41d8-a4de-a54b958c4429/rulings
//     checked 2026-12-26 returned HTTP 200, 15 WotC rulings dated 2024-02-02
//     (has_more=false).
//   - Official Comprehensive Rules effective 2026-11-06, linked from
//     https://magic.wizards.com/en/rules:
//     https://media.wizards.com/2026/downloads/MagicCompRules%2020261106.txt
//     (SHA-256 524f5195a1e5f54bb13c735edf399ac717a4458e2713f398d1a3e6877186b829).
//     Read 105.1, 106.1a-b/106.3-4, 116.2f, 118.1/118.3, 601.2f-h,
//     602.2/602.2b, 605.1a/605.3a-c, 701.21a, 702.62a-d and 122.1-2.
//     They require the zero-cost suspend special action from hand; three time
//     counters, one removed at each upkeep and a free cast after the last is
//     removed; and a targetless mana ability whose tap and sacrifice costs are
//     paid before it immediately adds three mana of the single chosen color.
func TestLotusBloomSuspendsThenSacrificesForThreeChosenMana(t *testing.T) {
	g, engine, cardID, _ := suspendFamilyCast(
		t, "Lotus Bloom", "04cf02dc-f053-414e-87d8-1537f25bcbf4", 3, nil, nil,
	)
	engine.resolveTopOfStack(g, &TurnLog{})
	bloom := suspendFamilyPermanent(t, g, cardID)

	agent := &suspendFamilyColorAgent{optionIndex: 3}
	setMainPhasePriority(g, game.Player1)
	activation := action.ActivateAbility(bloom.ObjectID, 0, nil, 0)
	if !engine.applyActionWithChoices(
		g, game.Player1, activation, suspendAgents(agent), &TurnLog{},
	) {
		t.Fatal("Lotus Bloom could not tap and sacrifice itself for mana")
	}
	if len(agent.requests) != 1 || len(agent.requests[0].Options) != 5 {
		t.Fatalf("Lotus Bloom color choice requests = %+v, want one choice among five colors", agent.requests)
	}
	if got := g.Players[game.Player1].ManaPool.Total(); got != 3 ||
		g.Players[game.Player1].ManaPool.Amount(mana.R) != 3 {
		t.Fatalf("Lotus Bloom mana pool = %+v, want exactly three red mana", g.Players[game.Player1].ManaPool)
	}
	for _, color := range []mana.Color{mana.W, mana.U, mana.B, mana.G, mana.C} {
		if got := g.Players[game.Player1].ManaPool.Amount(color); got != 0 {
			t.Fatalf("Lotus Bloom produced %d mana of %s, want 0", got, color)
		}
	}
	if !g.Players[game.Player1].Graveyard.Contains(cardID) {
		t.Fatal("Lotus Bloom did not sacrifice itself to its mana ability")
	}
	if g.Stack.Size() != 0 {
		t.Fatalf("Lotus Bloom mana ability left %d objects on the stack, want immediate resolution", g.Stack.Size())
	}
	for _, permanent := range g.Battlefield {
		if permanent.ObjectID == bloom.ObjectID {
			t.Fatal("sacrificed Lotus Bloom remained on the battlefield")
		}
	}
}
