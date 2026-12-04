package rules

import (
	"slices"
	"testing"

	"github.com/natefinch/council4/mtg/cards"
	"github.com/natefinch/council4/mtg/game"
	"github.com/natefinch/council4/mtg/game/action"
	"github.com/natefinch/council4/mtg/game/id"
	"github.com/natefinch/council4/mtg/game/mana"
	"github.com/natefinch/council4/mtg/game/zone"
)

// Source review: pinned-corpus SHA-256
// 6da9ced0e19bd384771ab8f14051cc45a8dc90302082b875fa6e039d2399a1b4;
// Scryfall printing e61b9d48-0ace-4453-afe0-a1024444bac0, Oracle ID
// 511951ed-fbff-4e44-9429-27f237496672, released 2026-10-02. Current Scryfall
// retrieval on 2026-12-04 matched the pinned faces and text: Paradox Shaper
// costs {1}{U/B}, is a 1/3 Octopus Wizard, and reads “At the beginning of your
// upkeep, if this creature isn't prepared, it becomes prepared. {2}: Put target
// card from your graveyard on the bottom of your library.” Omit Variables costs
// {U/B} and reads “Mill three cards. (Put the top three cards of your library
// into your graveyard.)” The printing's
// https://api.scryfall.com/cards/e61b9d48-0ace-4453-afe0-a1024444bac0/rulings
// returned 15 WotC rulings, all dated 2026-08-21; relevant rulings state that a
// creature can't be prepared twice, preparation creates a copy of the prepare
// spell in exile, and casting it unprepares the creature.
//
// The official Wizards rules page https://magic.wizards.com/en/rules listed the
// Comprehensive Rules TXT effective 2026-11-06 at
// https://media.wizards.com/2026/downloads/MagicCompRules%2020261106.txt;
// verified local copy .cardwork/MagicCompRules-2026-11-06.txt (SHA-256
// 524f5195a1e5f54bb13c735edf399ac717a4458e2713f398d1a3e6877186b829). Read
// 115.1a and 601.2b-i for targeting, cost payment, and when casting completes;
// 202.2d for both colors of hybrid mana; 400.7 and 404.1 for zone changes and
// ownership of graveyard cards; 401.2 for library order; 503.1a and 603.4 for
// upkeep trigger timing and the intervening-if recheck; 602.1a-b and 602.2a-b
// for activation costs, targets, and the shared announcement/payment steps;
// 608.2b for target legality on resolution; 701.17a-b for milling three or as
// many as possible; and 723.3a-c for the prepared designation, its exiled
// spell-copy, and losing the designation as the copy is cast.
func TestParadoxShaperPreparesCastsCopyAndBottomsCard(t *testing.T) {
	const oracleID = "511951ed-fbff-4e44-9429-27f237496672"
	def, err := cards.NewDefaultRegistry().LookupOracleID(oracleID)
	if err != nil {
		t.Fatalf("lookup Paradox Shaper by Oracle ID: %v", err)
	}
	if def.Name != "Paradox Shaper" || !def.Alternate.Exists || def.Alternate.Val.Name != "Omit Variables" {
		t.Fatalf("Oracle ID resolved to %q // %q", def.Name, def.Alternate.Val.Name)
	}

	g := game.NewGame([game.NumPlayers]game.PlayerConfig{})
	engine := NewEngine(nil)
	cardID := addCardToHand(g, game.Player1, def)
	var library []id.ID
	for _, name := range []string{"Top 1", "Top 2", "Top 3", "Bottom 1", "Bottom 2"} {
		library = append(library, addCardToLibraryNamed(g, game.Player1, name))
	}
	ownGraveyardCard := addCardToGraveyard(g, game.Player1, &game.CardDef{CardFace: game.CardFace{Name: "Your graveyard card"}})
	opponentGraveyardCard := addCardToGraveyard(g, game.Player2, &game.CardDef{CardFace: game.CardFace{Name: "Opponent's graveyard card"}})

	setMainPhasePriority(g, game.Player1)
	g.Players[game.Player1].ManaPool.Add(mana.U, 2)
	if !engine.applyAction(g, game.Player1, action.CastSpell(cardID, nil, 0, nil)) {
		t.Fatal("could not pay for and cast Paradox Shaper")
	}
	engine.resolveTopOfStack(g, &TurnLog{})
	source := permanentForCard(g, cardID)
	if source == nil || g.Players[game.Player1].ManaPool.Total() != 0 {
		t.Fatal("Paradox Shaper did not resolve as a permanent after paying its printed cost")
	}

	g.Turn.ActivePlayer, g.Turn.PriorityPlayer = game.Player1, game.Player1
	g.Turn.Phase, g.Turn.Step = game.PhaseBeginning, game.StepUpkeep
	emitBeginningOfStepEvent(g, game.StepUpkeep)
	if !engine.putTriggeredAbilitiesOnStack(g) {
		t.Fatal("unprepared Paradox Shaper did not trigger at upkeep")
	}
	engine.resolveTopOfStack(g, &TurnLog{})
	if !source.Prepared {
		t.Fatal("upkeep trigger did not prepare Paradox Shaper")
	}

	setMainPhasePriority(g, game.Player1)
	g.Players[game.Player1].ManaPool.Add(mana.U, 1)
	castCopy := action.CastSpellFaceFromZone(source.CardInstanceID, zone.Battlefield, game.FaceAlternate, nil, 0, nil)
	if !slices.ContainsFunc(engine.legalActions(g, game.Player1), func(got action.Action) bool {
		return actionsEqual(got, castCopy)
	}) {
		t.Fatal("prepared Omit Variables copy was not castable for its hybrid cost")
	}
	if !engine.applyAction(g, game.Player1, castCopy) {
		t.Fatal("could not pay for and cast the prepared Omit Variables copy")
	}
	copyOnStack, ok := g.Stack.Peek()
	if !ok || !copyOnStack.CastCopy || copyOnStack.SourceZone != zone.Exile || source.Prepared {
		t.Fatalf("cast object = %+v, prepared = %t; want an exiled copy and an unprepared source", copyOnStack, source.Prepared)
	}
	if g.Players[game.Player1].ManaPool.Total() != 0 {
		t.Fatal("casting the hybrid-cost copy did not spend the available blue mana")
	}
	engine.resolveTopOfStack(g, &TurnLog{})
	if g.Players[game.Player1].Library.Size() != 2 ||
		!g.Players[game.Player1].Graveyard.Contains(library[2]) ||
		!g.Players[game.Player1].Graveyard.Contains(library[3]) ||
		!g.Players[game.Player1].Graveyard.Contains(library[4]) {
		t.Fatalf("Omit Variables did not mill exactly the top three cards: library=%v graveyard=%v",
			g.Players[game.Player1].Library.All(), g.Players[game.Player1].Graveyard.All())
	}

	ownTarget := currentCardTarget(t, g, ownGraveyardCard)
	ownActivation := action.ActivateAbility(source.ObjectID, 0, []game.Target{ownTarget}, 0)
	if slices.ContainsFunc(engine.legalActions(g, game.Player1), func(got action.Action) bool {
		return actionsEqual(got, ownActivation)
	}) {
		t.Fatal("Paradox Shaper's {2} ability was available without mana")
	}
	g.Players[game.Player1].ManaPool.Add(mana.C, 2)
	opponentActivation := action.ActivateAbility(source.ObjectID, 0,
		[]game.Target{currentCardTarget(t, g, opponentGraveyardCard)}, 0)
	if engine.applyAction(g, game.Player1, opponentActivation) {
		t.Fatal("Paradox Shaper's ability accepted a card from an opponent's graveyard")
	}
	if g.Players[game.Player1].ManaPool.Total() != 2 {
		t.Fatal("rejected activation spent mana")
	}
	if !engine.applyAction(g, game.Player1, ownActivation) {
		t.Fatal("could not pay {2} to target a card in Paradox Shaper's controller's graveyard")
	}
	if g.Players[game.Player1].ManaPool.Total() != 0 {
		t.Fatal("activating the ability did not pay {2}")
	}
	engine.resolveTopOfStack(g, &TurnLog{})

	wantLibrary := []id.ID{library[1], library[0], ownGraveyardCard}
	if got := g.Players[game.Player1].Library.All(); !slices.Equal(got, wantLibrary) {
		t.Fatalf("library after activation = %v, want the targeted card on the bottom: %v", got, wantLibrary)
	}
	if g.Players[game.Player1].Graveyard.Contains(ownGraveyardCard) ||
		!g.Players[game.Player2].Graveyard.Contains(opponentGraveyardCard) {
		t.Fatal("activation moved the wrong graveyard card")
	}
}
