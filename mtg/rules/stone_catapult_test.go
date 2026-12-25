package rules

import (
	"testing"

	"github.com/natefinch/council4/mtg/cards"
	"github.com/natefinch/council4/mtg/game"
	"github.com/natefinch/council4/mtg/game/action"
	"github.com/natefinch/council4/mtg/game/color"
	"github.com/natefinch/council4/mtg/game/types"
	"github.com/natefinch/council4/opt"
)

// Source review: pinned Oracle corpus SHA-256 6da9ced0e19bd384771ab8f14051cc45a8dc90302082b875fa6e039d2399a1b4;
// Stone Catapult Oracle ID c3ead850-3f22-4edb-ac96-40abbdf27905,
// printing/revision 60303bfe-9158-4e25-a905-6522883ab671: "{T}: Destroy target
// tapped nonblack creature. Activate only during your turn, before attackers
// are declared." The current Scryfall card record retrieved 2026-12-25 agrees.
// Its rulings endpoint
// https://api.scryfall.com/cards/60303bfe-9158-4e25-a905-6522883ab671/rulings
// returned the WotC 2013-09-20 ruling: if a turn has multiple combat phases,
// the ability can be activated only before attackers are declared in the first
// combat phase. Read WotC's Comprehensive Rules effective 2026-11-06, from
// https://magic.wizards.com/en/rules, verified local copy
// .cardwork/MagicCompRules-20261106.txt: 117.1b, 602.2, 506.1, 508.1 and
// 115.1-2 govern activation timing, target selection and attackers.
func TestStoneCatapultDestroysTappedNonblackCreatureBeforeAttackers(t *testing.T) {
	def, err := cards.NewDefaultRegistry().LookupOracleID("c3ead850-3f22-4edb-ac96-40abbdf27905")
	if err != nil {
		t.Fatalf("lookup Stone Catapult: %v", err)
	}

	g := game.NewGame([game.NumPlayers]game.PlayerConfig{})
	engine := NewEngine(nil)
	catapult := addCombatPermanent(g, game.Player1, def)
	tappedNonblack := addCombatPermanent(g, game.Player2, &game.CardDef{CardFace: game.CardFace{
		Name:      "Tapped Green Creature",
		Types:     []types.Card{types.Creature},
		Colors:    []color.Color{color.Green},
		Power:     opt.Val(game.PT{Value: 2}),
		Toughness: opt.Val(game.PT{Value: 2}),
	}})
	tappedNonblack.Tapped = true
	tappedBlack := addCombatPermanent(g, game.Player2, &game.CardDef{CardFace: game.CardFace{
		Name:      "Tapped Black Creature",
		Types:     []types.Card{types.Creature},
		Colors:    []color.Color{color.Black},
		Power:     opt.Val(game.PT{Value: 2}),
		Toughness: opt.Val(game.PT{Value: 2}),
	}})
	tappedBlack.Tapped = true
	untappedNonblack := addCombatPermanent(g, game.Player2, &game.CardDef{CardFace: game.CardFace{
		Name:      "Untapped Green Creature",
		Types:     []types.Card{types.Creature},
		Colors:    []color.Color{color.Green},
		Power:     opt.Val(game.PT{Value: 2}),
		Toughness: opt.Val(game.PT{Value: 2}),
	}})

	activate := func(target *game.Permanent) action.Action {
		return action.ActivateAbility(
			catapult.ObjectID, 0, []game.Target{game.PermanentTarget(target.ObjectID)}, 0,
		)
	}
	validTarget := activate(tappedNonblack)

	g.Turn.ActivePlayer, g.Turn.PriorityPlayer = game.Player2, game.Player1
	g.Turn.Phase, g.Turn.Step = game.PhaseBeginning, game.StepUpkeep
	if containsAction(engine.legalActions(g, game.Player1), validTarget) {
		t.Fatal("Stone Catapult activation was offered during an opponent's turn")
	}

	afterAttackers := g.Clone()
	afterAttackers.Turn.ActivePlayer, afterAttackers.Turn.PriorityPlayer = game.Player1, game.Player1
	afterAttackers.Turn.Phase, afterAttackers.Turn.Step = game.PhaseCombat, game.StepDeclareAttackers
	afterAttackers.Turn.CombatPhasesThisTurn = 1
	if containsAction(engine.legalActions(afterAttackers, game.Player1), validTarget) {
		t.Fatal("Stone Catapult activation was offered after attackers were declared")
	}

	g.Turn.ActivePlayer, g.Turn.PriorityPlayer = game.Player1, game.Player1
	g.Turn.Phase, g.Turn.Step = game.PhaseBeginning, game.StepUpkeep
	if containsAction(engine.legalActions(g, game.Player1), activate(tappedBlack)) {
		t.Fatal("Stone Catapult could target a black creature")
	}
	if containsAction(engine.legalActions(g, game.Player1), activate(untappedNonblack)) {
		t.Fatal("Stone Catapult could target an untapped creature")
	}
	if !containsAction(engine.legalActions(g, game.Player1), validTarget) ||
		!engine.applyAction(g, game.Player1, validTarget) {
		t.Fatal("Stone Catapult could not activate before attackers against a tapped nonblack creature")
	}
	if !catapult.Tapped {
		t.Fatal("Stone Catapult did not pay its {T} activation cost")
	}
	if tappedNonblack.Tapped == false {
		t.Fatal("target untapped before Stone Catapult's ability resolved")
	}
	engine.resolveTopOfStack(g, nil)
	if !g.Players[game.Player2].Graveyard.Contains(tappedNonblack.CardInstanceID) {
		t.Fatal("Stone Catapult did not destroy the target tapped nonblack creature")
	}
}
