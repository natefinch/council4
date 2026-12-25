package rules

import (
	"testing"

	"github.com/natefinch/council4/mtg/cards"
	"github.com/natefinch/council4/mtg/game"
	"github.com/natefinch/council4/mtg/game/action"
	"github.com/natefinch/council4/mtg/game/mana"
	"github.com/natefinch/council4/mtg/game/types"
	"github.com/natefinch/council4/opt"
)

// Source review:
// Pinned corpus SHA-256 6da9ced0e19bd384771ab8f14051cc45a8dc90302082b875fa6e039d2399a1b4;
// exact Undertow Oracle ID 1dc51112-ee5d-492a-9c79-80ebcad60bc8 and printing
// cf05e5c9-b7e4-4bd8-ab73-b54565710527. The exact-printing Scryfall response,
// https://api.scryfall.com/cards/cf05e5c9-b7e4-4bd8-ab73-b54565710527,
// retrieved 2026-12-25, confirms {2}{U}, Enchantment, and Oracle text
// "Creatures with islandwalk can be blocked as though they didn't have
// islandwalk." Its complete rulings response from
// https://api.scryfall.com/cards/cf05e5c9-b7e4-4bd8-ab73-b54565710527/rulings
// was retrieved 2026-12-25 and returned {"object":"list","has_more":false,"data":[]}.
// Read the corpus-pinned official CR effective 2026-09-25 from
// https://media.wizards.com/2026/downloads/MagicCompRules%2020260925.txt
// (verified copy SHA-256 8d860e451f20f38865b725b42d82feb714c725373dd8f3b32b8652b3eeb070ca)
// and the current official CR effective 2026-11-06 from
// https://media.wizards.com/2026/downloads/MagicCompRules%2020261106.txt
// (verified local copy
// /Users/natefinch/src/github.com/council4-worktrees/nf-friendly-broccoli/.cardwork/workflows/63de576f-3e44-425f-bf7f-55767489d34e/work/32/.cardwork/undertow-MagicCompRules-20261106.txt;
// SHA-256 524f5195a1e5f54bb13c735edf399ac717a4458e2713f398d1a3e6877186b829).
// Read 509.1a-b, 604.1-2, 609.4, 611.1, 611.3a-b, 613.1f, and 702.14a-e in both:
// blockers check restrictions at declaration; Undertow's static continuous
// effect operates while it is on the battlefield; "as though" changes only
// blocking; and landwalk abilities are cumulative and do not cancel, so only
// Islandwalk is ignored and a matching Forestwalk remains restrictive.
func TestUndertowMakesIslandwalkersBlockable(t *testing.T) {
	t.Run("Undertow", testUndertowMakesIslandwalkersBlockable)
}

func testUndertowMakesIslandwalkersBlockable(t *testing.T) {
	const oracleID = "1dc51112-ee5d-492a-9c79-80ebcad60bc8"

	registry := cards.NewDefaultRegistry()
	def, err := registry.LookupOracleID(oracleID)
	if err != nil || def == nil || def.Name != "Undertow" {
		t.Fatalf("checked Undertow identity lookup = %v, %v", def, err)
	}
	engine := NewEngineWithPrograms(nil, registry.Programs())
	g := game.NewGame([game.NumPlayers]game.PlayerConfig{})

	islandwalker := addLandwalkAttacker(g, game.Player1, &game.IslandwalkStaticBody)
	forestwalker := addCombatPermanent(g, game.Player1, &game.CardDef{CardFace: game.CardFace{
		Name:      "Island and Forest Walker",
		Types:     []types.Card{types.Creature},
		Power:     opt.Val(game.PT{Value: 2}),
		Toughness: opt.Val(game.PT{Value: 2}),
		StaticAbilities: []game.StaticAbility{
			game.IslandwalkStaticBody,
			game.ForestwalkStaticBody,
		},
	}})
	islandBlocker := addCombatCreaturePermanentWithPower(g, game.Player2, 2)
	forestBlocker := addCombatCreaturePermanentWithPower(g, game.Player2, 2)
	addLandPermanent(g, game.Player2, "Island", types.Island)
	addLandPermanent(g, game.Player2, "Forest", types.Forest)

	if canBlockAttacker(g, islandBlocker, islandwalker) {
		t.Fatal("fixture is wrong: the defender's Island should prevent blocking the islandwalker before Undertow")
	}
	if canBlockAttacker(g, forestBlocker, forestwalker) {
		t.Fatal("fixture is wrong: the defender's Island and Forest should prevent blocking the dual landwalker before Undertow")
	}

	card := addCardToHand(g, game.Player1, def)
	setMainPhasePriority(g, game.Player1)
	g.Players[game.Player1].ManaPool.Add(mana.C, 2)
	g.Players[game.Player1].ManaPool.Add(mana.U, 1)
	if !engine.applyAction(g, game.Player1, action.CastSpell(card, nil, 0, nil)) {
		t.Fatal("Undertow could not be cast for {2}{U}")
	}
	if !g.Players[game.Player1].ManaPool.IsEmpty() {
		t.Fatalf("mana after casting Undertow = %v, want empty", g.Players[game.Player1].ManaPool)
	}
	engine.resolveTopOfStack(g, &TurnLog{})

	var undertow *game.Permanent
	for _, permanent := range g.Battlefield {
		if permanent.CardInstanceID == card {
			undertow = permanent
			break
		}
	}
	if undertow == nil {
		t.Fatal("Undertow did not resolve onto the battlefield")
	}

	g.Turn.ActivePlayer = game.Player1
	g.Turn.TurnNumber++
	g.Turn.Phase, g.Turn.Step = game.PhaseCombat, game.StepDeclareBlockers
	g.Combat = &game.CombatState{Attackers: []game.AttackDeclaration{
		{Attacker: islandwalker.ObjectID, Target: game.AttackTarget{Player: game.Player2}},
		{Attacker: forestwalker.ObjectID, Target: game.AttackTarget{Player: game.Player2}},
	}}

	bothBlocks := action.DeclareBlockers([]game.BlockDeclaration{
		{Blocker: islandBlocker.ObjectID, Blocking: islandwalker.ObjectID},
		{Blocker: forestBlocker.ObjectID, Blocking: forestwalker.ObjectID},
	})
	if engine.applyAction(g, game.Player2, bothBlocks) {
		t.Fatal("Undertow incorrectly let a matching Forestwalk evade its blocking restriction")
	}
	if engine.applyAction(g, game.Player2, action.DeclareBlockers([]game.BlockDeclaration{{
		Blocker: forestBlocker.ObjectID, Blocking: forestwalker.ObjectID,
	}})) {
		t.Fatal("Undertow incorrectly made the creature with Forestwalk blockable")
	}
	if !engine.applyAction(g, game.Player2, action.DeclareBlockers([]game.BlockDeclaration{{
		Blocker: islandBlocker.ObjectID, Blocking: islandwalker.ObjectID,
	}})) {
		t.Fatal("the islandwalker could not be blocked after Undertow resolved")
	}
	if !g.Combat.BlockedAttackers[islandwalker.ObjectID] {
		t.Fatal("the islandwalker was not marked blocked")
	}
	if g.Combat.BlockedAttackers[forestwalker.ObjectID] {
		t.Fatal("the creature with Forestwalk was marked blocked despite the defender's Forest")
	}
}
