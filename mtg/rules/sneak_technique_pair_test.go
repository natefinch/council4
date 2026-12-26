package rules

import (
	"testing"

	"github.com/natefinch/council4/mtg/cards/authored"
	"github.com/natefinch/council4/mtg/game"
	"github.com/natefinch/council4/mtg/game/action"
	"github.com/natefinch/council4/mtg/game/mana"
)

// Source review: pinned Oracle corpus SHA-256
// 6da9ced0e19bd384771ab8f14051cc45a8dc90302082b875fa6e039d2399a1b4;
// Jennika's Technique Oracle ID 90b1226f-4c90-47fd-98f3-ad4edd3b3518,
// printing df559199-c8b9-455b-aa07-0a042348de96, {2}{R} Instant. Exact Oracle:
// "Sneak {R} (You may cast this spell for {R} if you also return an unblocked
// attacker you control to hand during the declare blockers step.)\nJennika's
// Technique deals 2 damage to each creature." The live Scryfall record retrieved
// 2026-12-26 matched the pinned identity and text. Its rulings URI
// https://api.scryfall.com/cards/df559199-c8b9-455b-aa07-0a042348de96/rulings
// returned three WotC rulings dated 2026-01-27: Sneak is cast at instant timing
// in your declare blockers step after blockers are decided; a creature spell
// cast for Sneak enters tapped and attacking the same defender as the returned
// creature; that creature was not declared as an attacker. The latter two
// rulings concern permanent spells and do not alter this instant's effect.
// Read the official WotC Comprehensive Rules effective 2026-11-06 at
// https://media.wizards.com/2026/downloads/MagicCompRules%2020261106.txt
// (SHA-256 524f5195a1e5f54bb13c735edf399ac717a4458e2713f398d1a3e6877186b829).
// Rules 117.1a, 118.9a,c, 509.1h/.2, 601.2b,f-h, and 702.190a require instant
// timing after blockers and the Sneak alternative payment plus returning an
// unblocked attacker; rules 120.1-.2 and 704.5g cover the damage to each
// creature and lethal damage checks.
func TestJennikasTechniqueSneakDamagesEachCreature(t *testing.T) {
	f := newSneakFixture(t)
	ownCreature := addCombatCreaturePermanentWithPower(f.game, game.Player1, 3)
	opponentCreature := addCombatCreaturePermanentWithPower(f.game, game.Player2, 3)
	spellID := addCardToHand(f.game, game.Player1, authored.JennikasTechnique.New())
	f.game.Players[game.Player1].ManaPool.Add(mana.R, 1)

	cast := action.CastSpell(spellID, nil, 0, nil)
	if !actionsContain(f.engine.legalActions(f.game, game.Player1), cast) {
		t.Fatal("legal actions omit Jennika's Technique's Sneak cast after blockers")
	}

	agent := &sneakAgent{cost: "Sneak"}
	f.cast(t, agent, cast)
	f.assertAttackerReturned(t)
	if got := f.game.Players[game.Player1].ManaPool.Total(); got != 0 {
		t.Fatalf("mana left after paying {R} Sneak cost = %d, want 0", got)
	}
	obj, ok := f.game.Stack.Peek()
	if !ok || obj.SourceID != spellID || !obj.Sneaked {
		t.Fatalf("stack object = %+v, want sneaked Jennika's Technique", obj)
	}

	f.resolve(agent)
	if ownCreature.MarkedDamage != 2 || opponentCreature.MarkedDamage != 2 {
		t.Fatalf("marked damage: own creature=%d, opponent creature=%d; want 2 each",
			ownCreature.MarkedDamage, opponentCreature.MarkedDamage)
	}
	if !f.game.Players[game.Player1].Graveyard.Contains(spellID) {
		t.Fatal("resolved Jennika's Technique is not in its owner's graveyard")
	}
}

// Source review: pinned Oracle corpus SHA-256
// 6da9ced0e19bd384771ab8f14051cc45a8dc90302082b875fa6e039d2399a1b4;
// Karai's Technique Oracle ID e53fb128-bf90-4af6-b998-ef9c250001cb,
// printing 037fe188-3355-4724-b2eb-e2448fc55607, {1}{W}{B} Sorcery. Exact
// Oracle: "Sneak {W}{B} (You may cast this spell for {W}{B} if you also return
// an unblocked attacker you control to hand during the declare blockers step.)\n
// Choose one or both —\n• Target creature gets +3/+3 until end of turn.\n•
// Target creature gets -3/-3 until end of turn." The live Scryfall record
// retrieved 2026-12-26 matched the pinned identity and text. Its rulings URI
// https://api.scryfall.com/cards/037fe188-3355-4724-b2eb-e2448fc55607/rulings
// returned three WotC rulings dated 2026-01-27: Sneak is cast at instant timing
// in your declare blockers step after blockers are decided; a creature spell
// cast for Sneak enters tapped and attacking the same defender as the returned
// creature; that creature was not declared as an attacker. The latter two
// rulings concern permanent spells and do not alter this sorcery's effect.
// Read the official WotC Comprehensive Rules effective 2026-11-06 at
// https://media.wizards.com/2026/downloads/MagicCompRules%2020261106.txt
// (SHA-256 524f5195a1e5f54bb13c735edf399ac717a4458e2713f398d1a3e6877186b829).
// Rules 117.1a, 118.9a,c, 509.1h/.2, 601.2b,c,f-h, and 702.190a require
// instant timing after blockers, mode and target choices, and Sneak's payment;
// 700.2a,c require one or both legal modes and a target for each selected mode;
// 611.2a,c and 613.4c require the stated end-of-turn P/T modification applied
// to the targeted creatures as those effects resolve.
func TestKaraisTechniqueSneakChoosesBothModes(t *testing.T) {
	f := newSneakFixture(t)
	pumpedCreature := addCombatCreaturePermanentWithPower(f.game, game.Player1, 4)
	weakenedCreature := addCombatCreaturePermanentWithPower(f.game, game.Player2, 5)
	spellID := addCardToHand(f.game, game.Player1, authored.KaraisTechnique.New())
	f.game.Players[game.Player1].ManaPool.Add(mana.W, 1)
	f.game.Players[game.Player1].ManaPool.Add(mana.B, 1)

	cast := action.CastSpell(spellID, []game.Target{
		game.PermanentTarget(pumpedCreature.ObjectID),
		game.PermanentTarget(weakenedCreature.ObjectID),
	}, 0, []int{0, 1})
	if !actionsContain(f.engine.legalActions(f.game, game.Player1), cast) {
		t.Fatal("legal actions omit Karai's Technique Sneak cast choosing both modes")
	}

	agent := &sneakAgent{cost: "Sneak"}
	f.cast(t, agent, cast)
	f.assertAttackerReturned(t)
	if got := f.game.Players[game.Player1].ManaPool.Total(); got != 0 {
		t.Fatalf("mana left after paying {W}{B} Sneak cost = %d, want 0", got)
	}
	obj, ok := f.game.Stack.Peek()
	if !ok || obj.SourceID != spellID || !obj.Sneaked ||
		len(obj.ChosenModes) != 2 || obj.ChosenModes[0] != 0 || obj.ChosenModes[1] != 1 ||
		len(obj.TargetCounts) != 2 || obj.TargetCounts[0] != 1 || obj.TargetCounts[1] != 1 {
		t.Fatalf("stack object = %+v, want sneaked spell with both modes and one target per mode", obj)
	}

	f.resolve(agent)
	assertCreaturePowerToughness(t, f.game, pumpedCreature, 7, 7)
	assertCreaturePowerToughness(t, f.game, weakenedCreature, 2, 2)
	if !f.game.Players[game.Player1].Graveyard.Contains(spellID) {
		t.Fatal("resolved Karai's Technique is not in its owner's graveyard")
	}
}
