package rules

import (
	"testing"

	"github.com/natefinch/council4/mtg/cardprogram"
	"github.com/natefinch/council4/mtg/cards/authored"
	"github.com/natefinch/council4/mtg/game"
	"github.com/natefinch/council4/mtg/game/action"
	"github.com/natefinch/council4/mtg/game/mana"
	"github.com/natefinch/council4/mtg/game/zone"
)

// Source review: pinned Oracle printing 3c3ac3dd-35db-447f-8674-37b4680a1ef7
// (Oracle ID b49642f6-20bd-468d-9dac-e578f9ac3091), from pinned corpus
// 6da9ced0e19bd384771ab8f14051cc45a8dc90302082b875fa6e039d2399a1b4. The
// current Scryfall card and rulings endpoints were retrieved 2026-12-16; their
// identity and Oracle fields match the pinned record. The rulings endpoint
// returned six WotC rulings: one dated 2024-04-12 says Domain does not change
// mana value; five dated 2022-09-09 describe the ETB exile-until effect,
// including that its return is a second one-shot effect when Leyline Binding
// leaves. Raw responses are retained under .cardwork/source-review. Official
// Wizards CR effective 2026-09-25, read from
// https://media.wizards.com/2026/downloads/MagicCompRules%2020260925.pdf
// (verified local copy .cardwork/source-review/MagicCompRules-20260925.pdf;
// SHA-256 674241213075cd581dd3255567ebeec7b40ffae3a27c6a3bd99218af6b2b6659):
// CR 305.6 defines Domain's five types; 113.6d, 601.2f-h, and 118.7a govern
// its generic cost reduction; 702.8a grants instant timing; 603.3d and 603.6a
// govern choosing a target for and triggering the ETB ability; 608.2b rechecks
// target legality; and 610.3 requires the exiled permanent to return as soon
// as the source leaves.
// https://api.scryfall.com/cards/3c3ac3dd-35db-447f-8674-37b4680a1ef7 and
// https://api.scryfall.com/cards/3c3ac3dd-35db-447f-8674-37b4680a1ef7/rulings
func TestLeylineBindingFlashesInReducesByDomainAndExilesUntilLeaves(t *testing.T) {
	def := domainCostFamilyCard(t, "b49642f6-20bd-468d-9dac-e578f9ac3091", "Leyline Binding")
	catalog, err := cardprogram.NewCatalog(authored.LeylineBinding.Programs)
	if err != nil {
		t.Fatal(err)
	}
	engine := NewEngineWithPrograms(nil, catalog)
	g := game.NewGame([game.NumPlayers]game.PlayerConfig{})
	addAllDomainBasicLandTypes(g, game.Player1)
	target := addCombatCreaturePermanent(g, game.Player2)
	bindingID := addCardToHand(g, game.Player1, def)
	g.Players[game.Player1].ManaPool.Add(mana.W, 1)
	setMainPhasePriority(g, game.Player2)
	g.Turn.PriorityPlayer = game.Player1

	if !engine.applyAction(g, game.Player1, action.CastSpell(bindingID, nil, 0, nil)) {
		t.Fatal("Leyline Binding did not cast for {W} with flash during the opponent's main phase")
	}
	engine.resolveTopOfStack(g, &TurnLog{})
	binding := permanentByCardID(g, bindingID)
	if binding == nil {
		t.Fatal("Leyline Binding did not resolve onto the battlefield")
	}
	if !hasKeyword(g, binding, game.Flash) {
		t.Fatal("resolved Leyline Binding does not have flash")
	}
	if !engine.putTriggeredAbilitiesOnStack(g) {
		t.Fatal("Leyline Binding's enters trigger was not put on the stack")
	}
	engine.resolveTopOfStack(g, &TurnLog{})
	if actual, ok := cardZone(g, target.CardInstanceID); !ok || actual != zone.Exile {
		t.Fatalf("target zone = %v (present %v), want exile", actual, ok)
	}

	resolveOpponentDestroy(t, engine, g, game.Player2, binding)
	if permanentByCardID(g, bindingID) != nil {
		t.Fatal("Leyline Binding remained on the battlefield after being destroyed")
	}
	returned := permanentByCardID(g, target.CardInstanceID)
	if returned == nil || returned.Controller != game.Player2 {
		t.Fatal("exiled permanent did not return under its owner's control when Leyline Binding left")
	}
	if g.Stack.Size() != 0 {
		t.Fatalf("stack size = %d after the until-leaves return, want 0", g.Stack.Size())
	}
}
