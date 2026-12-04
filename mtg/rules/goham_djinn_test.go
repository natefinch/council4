package rules

import (
	"testing"

	"github.com/natefinch/council4/mtg/game"
	"github.com/natefinch/council4/mtg/game/action"
	"github.com/natefinch/council4/mtg/game/color"
	"github.com/natefinch/council4/mtg/game/mana"
)

// Source review: pinned Oracle ID e9db02fb-78e2-44b3-9e1b-ef0148234337,
// printing revision d67796c7-4d93-4c50-8839-bb69e075bc42 (INV #107), was
// checked against pinned corpus SHA-256
// 6da9ced0e19bd384771ab8f14051cc45a8dc90302082b875fa6e039d2399a1b4 and
// Scryfall card URL https://api.scryfall.com/cards/d67796c7-4d93-4c50-8839-bb69e075bc42;
// its Oracle text is “{1}{B}: Regenerate this creature. / This creature gets
// -2/-2 as long as black is the most common color among all permanents or is
// tied for most common.” Current rulings URL
// https://api.scryfall.com/cards/d67796c7-4d93-4c50-8839-bb69e075bc42/rulings
// retrieved 2026-12-04 and returned no rulings (data []); raw responses are in
// .cardwork/sources/goham-djinn-{card,rulings}.json. Wizards Comprehensive Rules,
// effective 2026-09-25, read from
// https://media.wizards.com/2026/downloads/MagicCompRules%2020260925.pdf
// (verified local copy .cardwork/sources/MagicCompRules-2026-09-25.pdf):
// 105.1-3, 110.1, 202.2-202.2b, 604.1-2, 611.3a-c, 613.1e, 613.4c, 602.1a,
// 602.2a-b, and 701.19a/c. These govern the color-conditioned P/T effect, the
// printed activation cost, and the resolving regeneration shield.
func TestGohamDjinnPaysToRegenerateWhileBlackIsTied(t *testing.T) {
	s := newScenario(t)
	g := s.game()
	addDjinnColorDominancePermanent(s, game.Player2, "Black color-count artifact", color.Black)
	addDjinnColorDominancePermanent(s, game.Player3, "White color-count artifact one", color.White)
	addDjinnColorDominancePermanent(s, game.Player4, "White color-count artifact two", color.White)

	goham := castColorDominanceDjinn(t, s, "e9db02fb-78e2-44b3-9e1b-ef0148234337", "Goham Djinn", mana.B)
	checkDjinnPowerToughness(t, g, goham, "Goham Djinn", 3, 3)

	g.Players[game.Player1].ManaPool.Add(mana.C, 1)
	g.Players[game.Player1].ManaPool.Add(mana.B, 1)
	setMainPhasePriority(g, game.Player1)
	activate := action.ActivateAbility(goham.ObjectID, 0, nil, 0)
	if !containsAction(s.legalActions(game.Player1), activate) {
		t.Fatal("Goham did not offer its {1}{B} regeneration ability with that mana available")
	}
	if !s.engine().applyAction(g, game.Player1, activate) {
		t.Fatal("Goham's {1}{B} regeneration activation failed")
	}
	if got := g.Players[game.Player1].ManaPool.Total(); got != 0 {
		t.Fatalf("mana after paying Goham's {1}{B} activation = %d, want 0", got)
	}
	s.resolveTop()
	if goham.RegenerationShields != 1 {
		t.Fatalf("Goham regeneration shields = %d, want 1 after the ability resolves", goham.RegenerationShields)
	}

	sourceID := addColoredSourceCard(g, game.Player2, color.Blue)
	if dealt := dealPermanentDamage(g, sourceID, 0, game.Player2, goham, 3, false); dealt != 3 {
		t.Fatalf("damage dealt to tied-color 3/3 Goham = %d, want 3 before state-based actions", dealt)
	}
	s.applyStateBasedActions()
	if _, ok := permanentByObjectID(g, goham.ObjectID); !ok {
		t.Fatal("Goham left the battlefield instead of using its regeneration shield")
	}
	if !goham.Tapped || goham.MarkedDamage != 0 || goham.RegenerationShields != 0 {
		t.Fatalf("regenerated Goham tapped=%v damage=%d shields=%d, want tapped with damage and shield cleared",
			goham.Tapped, goham.MarkedDamage, goham.RegenerationShields)
	}
}
