package rules

import (
	"testing"

	"github.com/natefinch/council4/mtg/cards"
	"github.com/natefinch/council4/mtg/game"
	"github.com/natefinch/council4/mtg/game/action"
	"github.com/natefinch/council4/mtg/game/id"
	"github.com/natefinch/council4/mtg/game/mana"
	"github.com/natefinch/council4/mtg/game/types"
	"github.com/natefinch/council4/mtg/game/zone"
	"github.com/natefinch/council4/opt"
)

// Source review: pinned Oracle corpus SHA-256
// 6da9ced0e19bd384771ab8f14051cc45a8dc90302082b875fa6e039d2399a1b4;
// Blitz Hellion Oracle ID 7ef3f240-05a5-4fc9-a977-a729010a53c2, printing
// revision 0b4a16be-ab3b-4020-9f26-631c0ee6730a (ARB #49), {3}{R}{G},
// Creature — Hellion 7/7; exact Oracle text:
// "Trample, haste\nAt the beginning of the end step, this creature's owner
// shuffles it into their library."
// Rulings URI https://api.scryfall.com/cards/0b4a16be-ab3b-4020-9f26-631c0ee6730a/rulings
// was retrieved 2026-12-25 (has_more=false) and returned exactly two WotC
// rulings (2009-05-01): (1) the last ability triggers each turn it is on the
// battlefield; if it is not on the battlefield as it resolves, nothing
// happens and its owner does not shuffle; (2) a token copying Blitz Hellion is
// shuffled into its owner's library and ceases to exist, though it need not
// physically be put there.
// Read the official Wizards Comprehensive Rules effective 2026-11-06 from
// https://magic.wizards.com/en/rules (TXT:
// https://media.wizards.com/2026/downloads/MagicCompRules%2020261106.txt;
// verified local copy .cardwork/MagicCompRules-20261106.txt, SHA-256
// 524f5195a1e5f54bb13c735edf399ac717a4458e2713f398d1a3e6877186b829).
// CR 601.2f-h requires the printed mana cost to be paid; 302.6 and 702.10b
// allow this newly controlled creature to attack because of haste; 508.1
// declares attackers, 510.1b-c governs combat damage, and 702.19a-b requires
// lethal assignment to the blocker before trample excess; 513.1-2 and 603.2b-3
// govern the beginning-of-end-step trigger, timing, and stack resolution;
// 108.3 and the printed text require the owner's library; 701.24a,c requires
// randomization when the effect shuffles a specific object into a library.
// CR 113.7a leaves the triggered ability on the stack when its source leaves,
// while 400.7 makes the card that changed zones a new object; the card-specific
// ruling says the now-departed source itself is not shuffled.
func TestBlitzHellionSelfShuffle(t *testing.T) {
	t.Run("Blitz Hellion", func(t *testing.T) {
		g, engine, hellion, cardID := castSelfShufflingCreature(
			t, "7ef3f240-05a5-4fc9-a977-a729010a53c2", "Blitz Hellion", 3, mana.R, mana.G,
		)
		if !hellion.SummoningSick || !hasKeyword(g, hellion, game.Haste) || !hasKeyword(g, hellion, game.Trample) {
			t.Fatal("new Blitz Hellion must be summoning sick while having haste and trample")
		}
		blocker := addCombatCreaturePermanentWithPower(g, game.Player2, 2)
		resolveSelfShuffleCombat(t, g, engine, hellion, blocker, 5)

		// A changed controller must not change which library receives the
		// permanent: the text specifies its owner.
		hellion.Controller = game.Player2
		ownerShuffle := g.Players[game.Player1].Library.ReorderVersion()
		controllerShuffle := g.Players[game.Player2].Library.ReorderVersion()
		resolveSelfShuffleEndStep(t, g, engine, game.Player2)
		if !g.Players[game.Player1].Library.Contains(cardID) {
			t.Fatal("Blitz Hellion was not shuffled into its owner's library")
		}
		if g.Players[game.Player2].Library.Contains(cardID) {
			t.Fatal("Blitz Hellion was shuffled into its controller's library instead of its owner's")
		}
		if g.Players[game.Player1].Library.ReorderVersion() <= ownerShuffle {
			t.Fatal("owner's library was not shuffled")
		}
		if g.Players[game.Player2].Library.ReorderVersion() != controllerShuffle {
			t.Fatal("nonowner's library was shuffled")
		}
	})
}

// This named regression exercises the WotC ruling specific to the end-step
// self-shuffle wording; the separate shared primitive tests cover its
// graveyard-fallback behavior for dies triggers.
func TestBlitzHellionDoesNotShuffleAfterLeavingBeforeResolution(t *testing.T) {
	t.Run("Blitz Hellion", func(t *testing.T) {
		g, engine, hellion, cardID := castSelfShufflingCreature(
			t, "7ef3f240-05a5-4fc9-a977-a729010a53c2", "Blitz Hellion", 3, mana.R, mana.G,
		)
		libraryVersion := g.Players[game.Player1].Library.ReorderVersion()
		g.Turn.ActivePlayer = game.Player1
		emitBeginningOfStepEvent(g, game.StepEnd)
		if !engine.putTriggeredAbilitiesOnStack(g) {
			t.Fatal("Blitz Hellion's end-step ability did not trigger")
		}
		if !movePermanentToZone(g, hellion, zone.Graveyard) {
			t.Fatal("could not move Blitz Hellion away before its trigger resolved")
		}
		engine.resolveTopOfStack(g, &TurnLog{})
		if !g.Players[game.Player1].Graveyard.Contains(cardID) {
			t.Fatal("Blitz Hellion left its current zone even though it was gone when the ability resolved")
		}
		if g.Players[game.Player1].Library.Contains(cardID) {
			t.Fatal("Blitz Hellion was shuffled from the graveyard despite the ruling")
		}
		if g.Players[game.Player1].Library.ReorderVersion() != libraryVersion {
			t.Fatal("owner's library was shuffled after Blitz Hellion left the battlefield")
		}
	})
}

// Source review: pinned Oracle corpus SHA-256
// 6da9ced0e19bd384771ab8f14051cc45a8dc90302082b875fa6e039d2399a1b4;
// Lightning Shrieker Oracle ID a5196310-f449-4d5e-8ea8-901a83bad6ff, printing
// revision 017f94bc-f7f0-4eed-9ca0-392872405f32 (JMP #345), {4}{R},
// Creature — Dragon 5/5; exact Oracle text:
// "Flying, trample, haste\nAt the beginning of the end step, this creature's
// owner shuffles it into their library."
// Rulings URI https://api.scryfall.com/cards/017f94bc-f7f0-4eed-9ca0-392872405f32/rulings
// was retrieved 2026-12-25 (has_more=false) and returned exactly one WotC
// ruling (2014-11-24): its owner shuffles it into their library only if it is
// on the battlefield as the ability resolves.
// Read the official Wizards Comprehensive Rules effective 2026-11-06 from
// https://magic.wizards.com/en/rules (TXT:
// https://media.wizards.com/2026/downloads/MagicCompRules%2020261106.txt;
// verified local copy .cardwork/MagicCompRules-20261106.txt, SHA-256
// 524f5195a1e5f54bb13c735edf399ac717a4458e2713f398d1a3e6877186b829).
// CR 601.2f-h requires the printed mana cost to be paid; 302.6 and 702.10b
// allow this newly controlled creature to attack because of haste; 702.9b
// defines flying evasion; 508.1 declares attackers, 510.1b-c governs combat
// damage, and 702.19a-b requires lethal assignment to the blocker before
// trample excess; 513.1-2 and 603.2b-3 govern the beginning-of-end-step
// trigger, timing, and stack resolution; 108.3 and the printed text require
// the owner's library; 701.24a,c requires randomization when the effect
// shuffles a specific object into a library. CR 113.7a leaves the triggered
// ability on the stack when its source leaves, while 400.7 makes the card that
// changed zones a new object; the card-specific ruling requires the source to
// remain on the battlefield through resolution.
func TestLightningShriekerSelfShuffle(t *testing.T) {
	t.Run("Lightning Shrieker", func(t *testing.T) {
		g, engine, shrieker, cardID := castSelfShufflingCreature(
			t, "a5196310-f449-4d5e-8ea8-901a83bad6ff", "Lightning Shrieker", 4, mana.R,
		)
		if !shrieker.SummoningSick ||
			!hasKeyword(g, shrieker, game.Flying) ||
			!hasKeyword(g, shrieker, game.Trample) ||
			!hasKeyword(g, shrieker, game.Haste) {
			t.Fatal("new Lightning Shrieker must be summoning sick while having flying, trample, and haste")
		}
		blocker := addCombatPermanent(g, game.Player2, &game.CardDef{CardFace: game.CardFace{
			Name: "Flying blocker", Types: []types.Card{types.Creature},
			Power: opt.Val(game.PT{Value: 2}), Toughness: opt.Val(game.PT{Value: 2}),
			StaticAbilities: []game.StaticAbility{game.FlyingStaticBody},
		}})
		resolveSelfShuffleCombat(t, g, engine, shrieker, blocker, 3)

		libraryVersion := g.Players[game.Player1].Library.ReorderVersion()
		resolveSelfShuffleEndStep(t, g, engine, game.Player1)
		if !g.Players[game.Player1].Library.Contains(cardID) {
			t.Fatal("Lightning Shrieker was not shuffled into its owner's library")
		}
		if g.Players[game.Player1].Library.ReorderVersion() <= libraryVersion {
			t.Fatal("owner's library was not shuffled")
		}
	})
}

func castSelfShufflingCreature(
	t *testing.T,
	oracleID string,
	name string,
	generic int,
	colored ...mana.Color,
) (*game.Game, *Engine, *game.Permanent, id.ID) {
	t.Helper()
	registry := cards.NewDefaultRegistry()
	def, err := registry.LookupOracleID(oracleID)
	if err != nil {
		t.Fatalf("exact card registry lookup failed: %v", err)
	}
	if def.Name != name {
		t.Fatalf("Oracle ID %s resolved to %q, want %q", oracleID, def.Name, name)
	}

	g := game.NewGame([game.NumPlayers]game.PlayerConfig{})
	engine := NewEngineWithPrograms(nil, registry.Programs())
	setMainPhasePriority(g, game.Player1)
	for range generic {
		g.Players[game.Player1].ManaPool.Add(mana.C, 1)
	}
	for _, color := range colored {
		g.Players[game.Player1].ManaPool.Add(color, 1)
	}
	for i := range 3 {
		addCardToLibrary(g, game.Player1, &game.CardDef{CardFace: game.CardFace{Name: "Library card " + string(rune('A'+i))}})
		addCardToLibrary(g, game.Player2, &game.CardDef{CardFace: game.CardFace{Name: "Other library card " + string(rune('A'+i))}})
	}
	cardID := addCardToHand(g, game.Player1, def)
	if !engine.applyAction(g, game.Player1, action.CastSpell(cardID, nil, 0, nil)) {
		t.Fatalf("%s failed to cast for its printed mana cost", name)
	}
	if got := g.Players[game.Player1].ManaPool.Total(); got != 0 {
		t.Fatalf("%s left %d mana unspent after casting", name, got)
	}
	engine.resolveTopOfStack(g, &TurnLog{})
	permanent := permanentByCardID(g, cardID)
	if permanent == nil {
		t.Fatalf("%s did not enter the battlefield", name)
	}
	return g, engine, permanent, cardID
}

func resolveSelfShuffleCombat(
	t *testing.T,
	g *game.Game,
	engine *Engine,
	attacker *game.Permanent,
	blocker *game.Permanent,
	wantPlayerDamage int,
) {
	t.Helper()
	g.Turn.ActivePlayer, g.Turn.PriorityPlayer = game.Player1, game.Player1
	g.Turn.Phase, g.Turn.Step = game.PhaseCombat, game.StepDeclareAttackers
	g.Combat = &game.CombatState{}

	attack := mustDeclareAttackersPayload(t, action.DeclareAttackers([]game.AttackDeclaration{{
		Attacker: attacker.ObjectID,
		Target:   game.AttackTarget{Player: game.Player2},
	}}))
	if !engine.applyDeclareAttackers(g, game.Player1, attack) {
		t.Fatal("newly cast creature could not attack")
	}

	g.Turn.Step = game.StepDeclareBlockers
	blocks := mustDeclareBlockersPayload(t, action.DeclareBlockers([]game.BlockDeclaration{{
		Blocker: blocker.ObjectID, Blocking: attacker.ObjectID,
	}}))
	if !engine.applyDeclareBlockers(g, game.Player2, blocks) {
		t.Fatal("blocker could not block the attacking creature")
	}
	life := g.Players[game.Player2].Life
	engine.resolveCombatDamage(g, &TurnLog{})
	if got := life - g.Players[game.Player2].Life; got != wantPlayerDamage {
		t.Fatalf("defending player took %d combat damage, want %d trample damage", got, wantPlayerDamage)
	}
	if blocker.MarkedDamage != 2 {
		t.Fatalf("blocker marked damage = %d, want lethal 2 damage before trample", blocker.MarkedDamage)
	}
}

func resolveSelfShuffleEndStep(t *testing.T, g *game.Game, engine *Engine, active game.PlayerID) {
	t.Helper()
	g.Turn.ActivePlayer = active
	emitBeginningOfStepEvent(g, game.StepEnd)
	if !engine.putTriggeredAbilitiesOnStack(g) {
		t.Fatal("self-shuffle ability did not trigger at the beginning of the end step")
	}
	engine.resolveTopOfStack(g, &TurnLog{})
}
