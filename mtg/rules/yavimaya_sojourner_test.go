package rules

import (
	"testing"

	"github.com/natefinch/council4/mtg/game"
	"github.com/natefinch/council4/mtg/game/action"
	"github.com/natefinch/council4/mtg/game/mana"
)

// Source review: pinned Oracle printing c7fdb424-4d2c-437e-b2a2-8bc56c028338
// (Oracle ID b3e9917e-1bcf-4e8e-9550-7f5897dcb433), from pinned corpus
// 6da9ced0e19bd384771ab8f14051cc45a8dc90302082b875fa6e039d2399a1b4. The
// current Scryfall card and rulings endpoints were retrieved 2026-12-16; their
// identity and Oracle fields match the pinned record. The rulings endpoint
// returned four WotC rulings dated 2022-09-09: cost increases precede
// reductions, the reduction cannot remove the {G}, mana value is unchanged,
// and Domain counts the five distinct basic land types. Raw responses are
// retained under .cardwork/source-review. Official Wizards CR
// effective 2026-09-25, read from
// https://media.wizards.com/2026/downloads/MagicCompRules%2020260925.pdf
// (verified local copy .cardwork/source-review/MagicCompRules-20260925.pdf;
// SHA-256 674241213075cd581dd3255567ebeec7b40ffae3a27c6a3bd99218af6b2b6659):
// CR 305.6 defines those five types, CR 113.6d and 601.2f-h establish the
// casting-time cost calculation, and CR 118.7a keeps generic reductions off
// the colored {G} requirement.
// https://api.scryfall.com/cards/c7fdb424-4d2c-437e-b2a2-8bc56c028338 and
// https://api.scryfall.com/cards/c7fdb424-4d2c-437e-b2a2-8bc56c028338/rulings
func TestYavimayaSojournerUsesDomainReductionWithoutReducingGreen(t *testing.T) {
	def := domainCostFamilyCard(t, "b3e9917e-1bcf-4e8e-9550-7f5897dcb433", "Yavimaya Sojourner")

	noGreen := game.NewGame([game.NumPlayers]game.PlayerConfig{})
	addAllDomainBasicLandTypes(noGreen, game.Player1)
	unpaidID := addCardToHand(noGreen, game.Player1, def)
	noGreen.Players[game.Player1].ManaPool.Add(mana.C, 3)
	noGreenEngine := NewEngine(nil)
	setMainPhasePriority(noGreen, game.Player1)
	if noGreenEngine.applyAction(noGreen, game.Player1, action.CastSpell(unpaidID, nil, 0, nil)) {
		t.Fatal("Yavimaya Sojourner cast without green mana; Domain must not reduce its {G}")
	}

	g := game.NewGame([game.NumPlayers]game.PlayerConfig{})
	addAllDomainBasicLandTypes(g, game.Player1)
	cardID := addCardToHand(g, game.Player1, def)
	g.Players[game.Player1].ManaPool.Add(mana.C, 2)
	g.Players[game.Player1].ManaPool.Add(mana.G, 1)

	engine := NewEngine(nil)
	setMainPhasePriority(g, game.Player1)
	if !engine.applyAction(g, game.Player1, action.CastSpell(cardID, nil, 0, nil)) {
		t.Fatal("Yavimaya Sojourner did not cast for {2}{G} with all five basic land types")
	}
	engine.resolveTopOfStack(g, &TurnLog{})
	if permanentByCardID(g, cardID) == nil {
		t.Fatal("Yavimaya Sojourner did not resolve onto the battlefield")
	}
}
