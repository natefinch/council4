package rules

import (
	"strings"
	"testing"

	"github.com/natefinch/council4/mtg/cards"
	"github.com/natefinch/council4/mtg/game"
	"github.com/natefinch/council4/mtg/game/action"
	"github.com/natefinch/council4/mtg/game/mana"
	"github.com/natefinch/council4/mtg/game/zone"
)

// Source review: Alter Reality, Oracle 054c00b4-c940-455a-ad88-b8aa35931ecf,
// Torment printing 64cd68be-6e6a-4577-8465-a892463b6d6c. The pinned Oracle
// corpus and live printing agree on the exact Oracle:
// "Change the text of target spell or permanent by replacing all instances of
// one color word with another. (This effect lasts indefinitely.)
// Flashback {1}{U} (You may cast this card from your graveyard for its flashback
// cost. Then exile it.)"
// Rulings: https://api.scryfall.com/cards/64cd68be-6e6a-4577-8465-a892463b6d6c/rulings
// retrieved 2026-12-27: all 13 WotC rulings read. The 2004 rulings require
// resolution-time choices of distinct color words, substitutions in the text
// box and type line, legal targets even if no word matches, and only printed
// or copiable text (not grants) to change; the text change follows a permanent
// spell and does not change its already-chosen targets. The 2021 rulings
// define flashback's alternative cost, normal timing, and exile on any stack
// departure.
// Official CR edition 2026-11-06, linked by https://magic.wizards.com/en/rules
// and read at https://media.wizards.com/2026/downloads/MagicCompRules%2020261106.txt:
// 400.7a carries text-changing effects from a permanent spell onto the
// permanent it becomes; 608.3a handles a permanent spell with no targets
// entering the battlefield;
// 601.2b/f and 601.2c cover alternative costs and announced targets; 608.2b
// rechecks targets; 611.2a/c and 613.7b establish indefinite duration, the
// affected object and timestamp; 612.1-3/613.1c apply text substitutions in
// layer 3 to printed or copiable text, while 613.1f/612.3 keep granted
// abilities separate; 702.11d and 702.16b/e require changed hexproof/
// protection words to affect targeting and damage; 702.34a defines flashback's
// graveyard cast and exile replacement.
func TestAlterRealityChangesTargetPermanentProtection(t *testing.T) {
	registry := cards.NewDefaultRegistry()
	alterRealityDef, err := registry.LookupOracleID("054c00b4-c940-455a-ad88-b8aa35931ecf")
	if err != nil {
		t.Fatalf("exact Alter Reality registry lookup failed: %v", err)
	}
	if alterRealityDef.Name != "Alter Reality" {
		t.Fatalf("Alter Reality lookup returned %q", alterRealityDef.Name)
	}
	knightDef := registry.Lookup("Silver Knight")
	unsummonDef := registry.Lookup("Unsummon")
	boltDef := registry.Lookup("Lightning Bolt")
	if knightDef == nil || unsummonDef == nil || boltDef == nil {
		t.Fatal("production Silver Knight, Unsummon, or Lightning Bolt is missing")
	}

	engine := NewEngineWithPrograms(nil, registry.Programs())
	g := game.NewGame([game.NumPlayers]game.PlayerConfig{})
	knight := addCombatPermanent(g, game.Player2, knightDef)
	target := game.PermanentTarget(knight.ObjectID)
	alterRealityID := addCardToHand(g, game.Player1, alterRealityDef)
	unsummonID := addCardToHand(g, game.Player1, unsummonDef)
	boltID := addCardToHand(g, game.Player1, boltDef)
	pool := &g.Players[game.Player1].ManaPool
	pool.Add(mana.C, 1)
	pool.Add(mana.U, 1)
	pool.Add(mana.R, 1)
	setMainPhasePriority(g, game.Player1)

	beforeUnsummon := engine.canCastSpell(g, game.Player1, unsummonID, []game.Target{target}, 0, nil)
	beforeBolt := engine.canCastSpell(g, game.Player1, boltID, []game.Target{target}, 0, nil)
	if !beforeUnsummon || beforeBolt {
		t.Fatalf("before Alter Reality: Unsummon legal=%t, Lightning Bolt legal=%t; want true,false", beforeUnsummon, beforeBolt)
	}
	if !engine.applyAction(g, game.Player1, action.CastSpell(alterRealityID, []game.Target{target}, 0, nil)) {
		t.Fatal("casting Alter Reality for {1}{U} targeting Silver Knight failed")
	}
	if pool.Total() != 1 {
		t.Fatalf("Alter Reality left %d mana after paying {1}{U}, want exactly one mana left", pool.Total())
	}

	log := TurnLog{}
	engine.resolveTopOfStackWithChoices(g, [game.NumPlayers]PlayerAgent{
		game.Player1: &choiceOnlyAgent{choices: [][]int{{3}, {1}}},
	}, &log)
	if len(log.Choices) != 2 ||
		len(log.Choices[0].Selected) != 1 || log.Choices[0].Selected[0] != 3 ||
		len(log.Choices[1].Selected) != 1 || log.Choices[1].Selected[0] != 1 {
		t.Fatalf("resolution choices = %+v, want red then blue", log.Choices)
	}
	if !g.Players[game.Player1].Graveyard.Contains(alterRealityID) {
		t.Fatal("normally cast Alter Reality did not enter its owner's graveyard")
	}
	text := effectivePermanentValues(g, knight).oracleText
	if !strings.Contains(text, "protection from blue") || strings.Contains(text, "protection from red") {
		t.Fatalf("Silver Knight text = %q, want protection from blue", text)
	}

	pool.Add(mana.U, 1)
	pool.Add(mana.R, 1)
	setMainPhasePriority(g, game.Player1)
	afterUnsummon := engine.canCastSpell(g, game.Player1, unsummonID, []game.Target{target}, 0, nil)
	afterBolt := engine.canCastSpell(g, game.Player1, boltID, []game.Target{target}, 0, nil)
	if afterUnsummon || !afterBolt {
		t.Fatalf("after red→blue: Unsummon legal=%t, Lightning Bolt legal=%t; want false,true", afterUnsummon, afterBolt)
	}

	flashbackTarget := addCombatPermanent(g, game.Player2, knightDef)
	pool.Add(mana.C, 1)
	flashbackManaBefore := pool.Total()
	setMainPhasePriority(g, game.Player1)
	if !engine.applyAction(g, game.Player1, action.CastSpellFromZone(
		alterRealityID, zone.Graveyard, []game.Target{game.PermanentTarget(flashbackTarget.ObjectID)}, 0, nil,
	)) {
		t.Fatal("casting Alter Reality from the graveyard for its {1}{U} flashback cost failed")
	}
	if pool.Total() != flashbackManaBefore-2 {
		t.Fatalf("flashback cast left %d mana from %d, want exactly {1}{U} paid", pool.Total(), flashbackManaBefore)
	}
	spell, ok := g.Stack.Peek()
	if !ok || !spell.Flashback {
		t.Fatalf("flashback stack object = %+v, want a flashback spell", spell)
	}
	engine.resolveTopOfStackWithChoices(g, [game.NumPlayers]PlayerAgent{
		game.Player1: &choiceOnlyAgent{choices: [][]int{{3}, {1}}},
	}, &TurnLog{})
	if !g.Players[game.Player1].Exile.Contains(alterRealityID) ||
		g.Players[game.Player1].Graveyard.Contains(alterRealityID) {
		t.Fatal("flashback resolution did not exile Alter Reality")
	}
	flashbackText := effectivePermanentValues(g, flashbackTarget).oracleText
	if !strings.Contains(flashbackText, "protection from blue") ||
		strings.Contains(flashbackText, "protection from red") {
		t.Fatalf("flashback target text = %q, want protection from blue", flashbackText)
	}
}
