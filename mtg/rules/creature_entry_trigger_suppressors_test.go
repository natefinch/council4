package rules

import (
	"testing"

	"github.com/natefinch/council4/mtg/cards"
	"github.com/natefinch/council4/mtg/game"
	"github.com/natefinch/council4/mtg/game/action"
	"github.com/natefinch/council4/mtg/game/mana"
	"github.com/natefinch/council4/mtg/game/types"
)

const (
	hushwingGryffOracleID     = "a0d615b3-7ee3-43d7-ad37-5f7f1544a8db"
	tocatliHonorGuardOracleID = "ac946047-4933-4b55-a4eb-85abde1839bb"
)

// Source review: pinned Oracle corpus SHA256 6da9ced0e19bd384771ab8f14051cc45a8dc90302082b875fa6e039d2399a1b4;
// printing 604b8ad4-b606-4be2-b3de-ad9f24b01eac, Oracle ID a0d615b3-7ee3-43d7-ad37-5f7f1544a8db.
// Current Scryfall card and rulings endpoints retrieved 2026-12-16:
// https://api.scryfall.com/cards/604b8ad4-b606-4be2-b3de-ad9f24b01eac and
// https://api.scryfall.com/cards/604b8ad4-b606-4be2-b3de-ad9f24b01eac/rulings.
// Oracle: {2}{W} Creature — Hippogriff, 2/1; Flash, Flying, and
// "Creatures entering don't cause abilities to trigger." Seven WotC rulings
// dated 2014-07-18: this suppresses a creature's own ETB triggers and other
// triggers caused by its entry even when the trigger text doesn't mention
// creatures; use post-entry characteristics and include simultaneous entrants;
// replacement effects and as-enters abilities are unaffected.
// CR 2026-09-25, the run's pinned effective edition; verified local snapshot
// .cardwork/MagicCompRules-20260925-pinned.txt SHA256
// 8d860e451f20f38865b725b42d82feb714c725373dd8f3b32b8652b3eeb070ca, matching
// testdata/card-authoring/source-reviews.json. Wizards' rules index:
// https://magic.wizards.com/en/rules. Retrieved from
// https://raw.githubusercontent.com/muz/mtgrulediff/main/rules/MagicCompRules%20260925.txt.
// Read §§117.1a, 601.2, 603.2, 603.6a-d, 603.10a, 613.11, 614.12, 702.8a,
// 702.9a-b: Flash permits instant timing, casting pays the printed cost, ETB
// triggers are checked for entrants and battlefield permanents using current
// entry characteristics, while replacement/as-enters and look-back departure
// abilities remain distinct.
func TestHushwingGryffCastsWithFlashAndSuppressesOpponentsCreatureEntryTrigger(t *testing.T) {
	def, err := cards.NewDefaultRegistry().LookupOracleID(hushwingGryffOracleID)
	if err != nil {
		t.Fatal(err)
	}

	g := game.NewGame([game.NumPlayers]game.PlayerConfig{})
	engine := NewEngine(nil)
	hushwingID := addCardToHand(g, game.Player1, def)
	g.Players[game.Player1].ManaPool.Add(mana.C, 2)
	g.Players[game.Player1].ManaPool.Add(mana.W, 1)
	setMainPhasePriority(g, game.Player2)
	g.Turn.PriorityPlayer = game.Player1
	if !engine.applyAction(g, game.Player1, action.CastSpell(hushwingID, nil, 0, nil)) {
		t.Fatal("could not cast Hushwing Gryff with flash during the opponent's main phase")
	}
	engine.resolveTopOfStack(g, &TurnLog{})

	hushwing := permanentForCard(g, hushwingID)
	if hushwing == nil {
		t.Fatal("Hushwing Gryff did not resolve onto the battlefield")
	}
	if !hasKeyword(g, hushwing, game.Flash) || !hasKeyword(g, hushwing, game.Flying) {
		t.Fatal("Hushwing Gryff did not retain its flash and flying abilities")
	}

	if _, ok := createTokenPermanentWithChoices(
		engine,
		g,
		game.Player2,
		selfEntersTriggerSourceDef([]types.Card{types.Creature}),
		[game.NumPlayers]PlayerAgent{},
		&TurnLog{},
	); !ok {
		t.Fatal("could not create the opponent's entering creature")
	}
	if engine.putTriggeredAbilitiesOnStack(g) || g.Stack.Size() != 0 {
		t.Fatalf("Hushwing Gryff failed to suppress the opponent's creature-entry trigger (%d stack object(s))", g.Stack.Size())
	}
}

// Source review: pinned Oracle corpus SHA256 6da9ced0e19bd384771ab8f14051cc45a8dc90302082b875fa6e039d2399a1b4;
// printing a3fc3501-e7bd-4589-98c5-4476258842ea, Oracle ID ac946047-4933-4b55-a4eb-85abde1839bb.
// Current Scryfall card and rulings endpoints retrieved 2026-12-16:
// https://api.scryfall.com/cards/a3fc3501-e7bd-4589-98c5-4476258842ea and
// https://api.scryfall.com/cards/a3fc3501-e7bd-4589-98c5-4476258842ea/rulings.
// Oracle: {1}{W} Creature — Human Soldier, 1/3; "Creatures entering don't
// cause abilities to trigger." Six WotC rulings dated 2017-09-29: its text
// suppresses its own and other creatures' entry triggers, including triggers
// that mention artifacts rather than creatures; use post-entry characteristics
// and include simultaneous entrants; replacement and as-enters abilities are
// unaffected.
// CR 2026-09-25, the run's pinned effective edition; verified local snapshot
// .cardwork/MagicCompRules-20260925-pinned.txt SHA256
// 8d860e451f20f38865b725b42d82feb714c725373dd8f3b32b8652b3eeb070ca, matching
// testdata/card-authoring/source-reviews.json. Wizards' rules index:
// https://magic.wizards.com/en/rules. Retrieved from
// https://raw.githubusercontent.com/muz/mtgrulediff/main/rules/MagicCompRules%20260925.txt.
// Read §§601.2, 603.2, 603.6a-d, 603.10a, 613.11, 614.12: casting pays the
// printed cost; ETB triggers are checked for entrants and battlefield
// permanents using current entry characteristics, while replacement/as-enters
// and look-back departure abilities remain distinct.
func TestTocatliHonorGuardSuppressesItsControllerCreatureEntryTrigger(t *testing.T) {
	def, err := cards.NewDefaultRegistry().LookupOracleID(tocatliHonorGuardOracleID)
	if err != nil {
		t.Fatal(err)
	}

	g := game.NewGame([game.NumPlayers]game.PlayerConfig{})
	engine := NewEngine(nil)
	guardID := addCardToHand(g, game.Player1, def)
	g.Players[game.Player1].ManaPool.Add(mana.C, 1)
	g.Players[game.Player1].ManaPool.Add(mana.W, 1)
	setMainPhasePriority(g, game.Player1)
	if !engine.applyAction(g, game.Player1, action.CastSpell(guardID, nil, 0, nil)) {
		t.Fatal("could not cast Tocatli Honor Guard for {1}{W}")
	}
	engine.resolveTopOfStack(g, &TurnLog{})
	if permanentForCard(g, guardID) == nil {
		t.Fatal("Tocatli Honor Guard did not resolve onto the battlefield")
	}

	if _, ok := createTokenPermanentWithChoices(
		engine,
		g,
		game.Player1,
		selfEntersTriggerSourceDef([]types.Card{types.Creature}),
		[game.NumPlayers]PlayerAgent{},
		&TurnLog{},
	); !ok {
		t.Fatal("could not create the entering creature")
	}
	if engine.putTriggeredAbilitiesOnStack(g) || g.Stack.Size() != 0 {
		t.Fatalf("Tocatli Honor Guard failed to suppress its controller's creature-entry trigger (%d stack object(s))", g.Stack.Size())
	}
}
