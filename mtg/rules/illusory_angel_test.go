package rules

import (
	"testing"

	"github.com/natefinch/council4/mtg/cards/authored"
	"github.com/natefinch/council4/mtg/game"
	"github.com/natefinch/council4/mtg/game/action"
	"github.com/natefinch/council4/mtg/game/color"
	"github.com/natefinch/council4/mtg/game/mana"
)

// Source review: Illusory Angel, Oracle ID 6ee32b5e-3b29-47ff-87f8-913ec05f6b2f,
// pinned corpus SHA-256 6da9ced0e19bd384771ab8f14051cc45a8dc90302082b875fa6e039d2399a1b4;
// IMA #59 printing revision 0a88a855-827c-4b08-bc1c-2c8f7cf92660. The pinned
// Oracle text is “Cast this spell only if you've cast another spell this turn.
// Flying”; the {2}{U} Angel Illusion is 4/4. The full Scryfall printing and
// rulings responses retrieved 2026-12-04 are retained under
// .cardwork/illusory-angel-sources/. WotC rulings dated 2017-11-17 and 2014-07-18
// say the earlier spell need not resolve; it may be countered or remain on the
// stack. Official Wizards Comprehensive Rules effective 2026-11-06,
// https://magic.wizards.com/en/rules and
// https://media.wizards.com/2026/downloads/MagicCompRules%2020261106.txt
// (SHA-256 524f5195a1e5f54bb13c735edf399ac717a4458e2713f398d1a3e6877186b829):
// read 109.5 (“you” is the would-be controller when casting), 601.2e, 601.2i,
// 601.3, 702.9a-b, 702.117a (Surge's distinct team wording), and 707.10, 707.12
// (spell copies versus cast copies). The legality gate prevents beginning the
// cast until this player has cast another spell; the earlier spell need not
// resolve. This scenario uses the registered card definition and pays its normal
// cost before resolving it as a flying 4/4.
func TestIllusoryAngelAfterCounteredSpell(t *testing.T) {
	g := game.NewGame([game.NumPlayers]game.PlayerConfig{})
	e := NewEngine(nil)
	setMainPhasePriority(g, game.Player1)
	angel := addCardToHand(g, game.Player1, authored.IllusoryAngel.New())
	castAngel := action.CastSpell(angel, nil, 0, nil)
	pool := &g.Players[game.Player1].ManaPool
	pool.Add(mana.C, 2)
	pool.Add(mana.U, 1)

	if containsAction(e.legalActions(g, game.Player1), castAngel) {
		t.Fatal("Illusory Angel was offered before its caster cast another spell")
	}
	earlier := castSurgeSetupSpell(t, e, g, game.Player1)
	top, ok := g.Stack.Peek()
	if !ok || !counterStackObject(g, top.ID) || !g.Players[game.Player1].Graveyard.Contains(earlier) {
		t.Fatal("the earlier spell was not cast and countered")
	}
	if !containsAction(e.legalActions(g, game.Player1), castAngel) || !e.applyAction(g, game.Player1, castAngel) {
		t.Fatal("Illusory Angel was not castable after its caster's countered spell")
	}
	top, ok = g.Stack.Peek()
	if !ok || top.SourceID != angel || top.AlternativeCost != 0 || top.ManaSpentToCast != 3 ||
		top.ManaSpentByColorToCast[color.Blue] != 1 || pool.Total() != 0 {
		t.Fatal("Illusory Angel did not pay its normal {2}{U} cost")
	}

	e.resolveTopOfStack(g, &TurnLog{})
	for _, permanent := range g.Battlefield {
		if permanent.CardInstanceID == angel && permanent.Controller == game.Player1 &&
			hasKeyword(g, permanent, game.Flying) && effectivePower(g, permanent) == 4 &&
			effectiveToughnessMust(t, g, permanent) == 4 {
			return
		}
	}
	t.Fatal("Illusory Angel did not resolve as a flying 4/4 under its caster's control")
}
