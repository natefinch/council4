package rules

import (
	"testing"

	"github.com/natefinch/council4/mtg/cards"
	"github.com/natefinch/council4/mtg/game"
	"github.com/natefinch/council4/mtg/game/action"
	"github.com/natefinch/council4/mtg/game/mana"
	"github.com/natefinch/council4/mtg/game/zone"
)

// Source review: Oracle 179cc807-5150-4513-88b2-73cb05009b7d, printing
// e419d58b-6241-4892-9080-f6894ac7ba89 (pinned corpus); text: this spell costs
// {2} less to cast if a creature died this turn; Ward {2}. Scryfall rulings
// https://api.scryfall.com/cards/e419d58b-6241-4892-9080-f6894ac7ba89/rulings
// retrieved 2026-12-26 with two WotC rulings dated 2021-07-23: the reduction is
// capped at {2} regardless of deaths; Ward triggers for each targeted ward
// permanent, and an unpaid Ward trigger counters the spell. Official CR linked
// at https://magic.wizards.com/en/rules, verified TXT
// https://media.wizards.com/2026/downloads/MagicCompRules%2020261106.txt,
// effective November 6, 2026: read 601.2f, 118.7a, 700.4, and 702.21a. These
// require a cast-time cost reduction of generic mana only, define “died” as
// moving from the battlefield to a graveyard, and define Ward as an opponent-
// targeting triggered ability that counters unless its cost is paid.
func TestPurpleWormReducesCostAfterCreatureDiedThisTurn(t *testing.T) {
	t.Run("Purple Worm", func(t *testing.T) {
		g, engine, worm := castMorbidCreatureAfterDeath(t,
			"179cc807-5150-4513-88b2-73cb05009b7d", 5, 2, 2, mana.G, 8, 7,
			[]game.Keyword{game.Ward},
		)

		targetSpellID := addCardToHand(g, game.Player2, targetCreatureInstant())
		setMainPhasePriority(g, game.Player2)
		if !engine.applyAction(g, game.Player2, action.CastSpell(targetSpellID,
			[]game.Target{game.PermanentTarget(worm.ObjectID)}, 0, nil)) {
			t.Fatal("opponent could not target Purple Worm")
		}
		if !engine.putTriggeredAbilitiesOnStack(g) {
			t.Fatal("Purple Worm's Ward {2} did not trigger")
		}
		engine.resolveTopOfStack(g, &TurnLog{})
		if g.Stack.Size() != 0 || !g.Players[game.Player2].Graveyard.Contains(targetSpellID) {
			t.Fatal("opponent's spell was not countered when Ward {2} was unpaid")
		}
	})
}

// Source review: Oracle 2edf106d-f504-430e-ad9c-50fc95b0ad9c, printing
// f7de3d27-f3e0-4aea-a737-6577de1bd1c5 (pinned corpus); text: this spell costs
// {3} less to cast if a creature died this turn; flying, deathtouch. Scryfall
// rulings https://api.scryfall.com/cards/f7de3d27-f3e0-4aea-a737-6577de1bd1c5/rulings
// retrieved 2026-12-26 with one WotC ruling dated 2020-08-07: the reduction
// still applies when a player loses the game at the same time as their
// creatures die. Official CR linked at https://magic.wizards.com/en/rules,
// verified TXT https://media.wizards.com/2026/downloads/MagicCompRules%2020261106.txt,
// effective November 6, 2026: read 601.2f, 118.7a, 700.4, 702.2a-b, and
// 702.9a-b. These require a cast-time generic-only reduction when any creature
// has died this turn, and give the resolved creature its flying and deathtouch
// static abilities.
func TestBonePickerReducesCostAfterCreatureDiedThisTurn(t *testing.T) {
	t.Run("Bone Picker", func(t *testing.T) {
		castMorbidCreatureAfterDeath(t,
			"2edf106d-f504-430e-ad9c-50fc95b0ad9c", 3, 3, 1, mana.B, 3, 2,
			[]game.Keyword{game.Flying, game.Deathtouch},
		)
	})
}

// Source review: Oracle 3cc64ce6-45e2-4dc3-9b28-d7206a131873, printing
// 67d52db5-597e-46d5-af39-c3a2de107d30 (pinned corpus); text: this spell costs
// {3} less to cast if a creature died this turn; flying, deathtouch. Scryfall
// rulings https://api.scryfall.com/cards/67d52db5-597e-46d5-af39-c3a2de107d30/rulings
// retrieved 2026-12-26 with one WotC ruling dated 2026-06-29: the reduction
// still applies when a player loses the game at the same time as their
// creatures die. Official CR linked at https://magic.wizards.com/en/rules,
// verified TXT https://media.wizards.com/2026/downloads/MagicCompRules%2020261106.txt,
// effective November 6, 2026: read 601.2f, 118.7a, 700.4, 702.2a-b, and
// 702.9a-b. These require a cast-time generic-only reduction when any creature
// has died this turn, and give the resolved creature its flying and deathtouch
// static abilities.
func TestDreadedBatCloudReducesCostAfterCreatureDiedThisTurn(t *testing.T) {
	t.Run("Dreaded Bat-Cloud", func(t *testing.T) {
		castMorbidCreatureAfterDeath(t,
			"3cc64ce6-45e2-4dc3-9b28-d7206a131873", 4, 3, 1, mana.B, 4, 2,
			[]game.Keyword{game.Flying, game.Deathtouch},
		)
	})
}

func castMorbidCreatureAfterDeath(
	t *testing.T,
	oracleID string,
	baseGeneric, reduction, coloredSymbols int,
	colored mana.Color,
	power, toughness int,
	keywords []game.Keyword,
) (*game.Game, *Engine, *game.Permanent) {
	t.Helper()

	registry := cards.NewDefaultRegistry()
	def, err := registry.LookupOracleID(oracleID)
	if err != nil {
		t.Fatalf("exact morbid creature lookup %s failed: %v", oracleID, err)
	}
	g := game.NewGame([game.NumPlayers]game.PlayerConfig{})
	engine := NewEngine(nil)
	cardID := addCardToHand(g, game.Player1, def)
	for range max(0, baseGeneric-reduction) {
		g.Players[game.Player1].ManaPool.Add(mana.C, 1)
	}
	g.Players[game.Player1].ManaPool.Add(colored, coloredSymbols)

	setMainPhasePriority(g, game.Player1)
	cast := action.CastSpell(cardID, nil, 0, nil)
	if engine.applyAction(g, game.Player1, cast) {
		t.Fatalf("%s was cast for the reduced cost before a creature died", def.Name)
	}
	if !g.Players[game.Player1].Hand.Contains(cardID) {
		t.Fatalf("%s left the hand after the unaffordable cast attempt", def.Name)
	}

	dying := addCreaturePermanent(g, game.Player2)
	addEffectSpellToStack(g, game.Player2, game.MovePermanent{
		Object:      game.TargetPermanentReference(0),
		Destination: zone.Graveyard,
	}, []game.Target{game.PermanentTarget(dying.ObjectID)})
	engine.resolveTopOfStack(g, &TurnLog{})
	if !g.Players[game.Player2].Graveyard.Contains(dying.CardInstanceID) {
		t.Fatal("setup creature did not die by moving from the battlefield to its graveyard")
	}

	setMainPhasePriority(g, game.Player1)
	if !engine.applyAction(g, game.Player1, cast) {
		t.Fatalf("%s could not be cast for its reduced cost after a creature died", def.Name)
	}
	spell, ok := g.Stack.Peek()
	if !ok || spell.SourceID != cardID {
		t.Fatalf("%s was not put on the stack", def.Name)
	}
	engine.resolveTopOfStack(g, &TurnLog{})
	permanent := permanentByCardID(g, cardID)
	if permanent == nil {
		t.Fatalf("%s did not resolve onto the battlefield", def.Name)
	}
	gotToughness, hasToughness := effectiveToughness(g, permanent)
	if gotPower := effectivePower(g, permanent); gotPower != power ||
		!hasToughness || gotToughness != toughness {
		t.Fatalf("%s resolved with power/toughness %d/%d, want %d/%d",
			def.Name, gotPower, gotToughness, power, toughness)
	}
	for _, keyword := range keywords {
		if !hasKeyword(g, permanent, keyword) {
			t.Errorf("%s did not have keyword %v after resolving", def.Name, keyword)
		}
	}
	return g, engine, permanent
}
