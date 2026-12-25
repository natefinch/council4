package eval

import (
	"os"
	"path/filepath"
	"regexp"
	"testing"
)

// knownPrimitiveCount is the number of game.Primitive implementations the
// translator was last reconciled against. When this guard fails because a
// primitive was added or removed, review its classification in
// appendPrimitiveAtoms and update this constant.
//
// EachPlayerChooseDestroy is treated as value-neutral (no atom), matching the
// sibling distributive removals DestroyForEachPlayer and ExileForEachPlayer:
// its per-player player-relative choices are not modeled by the single-target
// atom heuristic.
//
// CantBecomeMonarch is value-neutral (no atom): the monarchy restriction has no
// measurable card/life/board effect, matching BecomeMonarch.
//
// PlayerMayPayGenericOrRule is value-neutral (no atom): its outcome is either an
// optional mana payment or an installed combat rule restriction, neither of
// which the single-target card/life/board atom heuristic models, matching Pay
// and ApplyRule.
//
// ExileForEachOpponent and DrawForEachExiled are value-neutral (no atom),
// matching the sibling distributive removals and per-controller payoffs
// (DestroyForEachPlayer, ExileForEachPlayer, CreateTokenForEachDestroyed): their
// per-opponent player-relative choices and linked-set payoffs are not modeled by
// the single-target atom heuristic.
// ManifestForEachLinked is likewise value-neutral: the number and controllers of
// the manifested cards depend on the linked removal's runtime choices.
//
// CreateReflexiveTrigger is value-neutral (no atom), matching CreateDelayedTrigger:
// the value lives in the reflexive ability's own content, which is scored when
// that content resolves, not in the primitive that puts it on the stack.
//
// ExilePermanentForPlay carries the EffectPermanentRemoved atom, matching Exile
// and Bounce: it is a targeted permanent removal whose owner-play grant is not
// modeled by the single-target atom heuristic.
//
// Bolster carries the EffectCounterAdded atom, matching Monstrosity: it puts
// +1/+1 counters on the controller's least-toughness creature (CR 701.37), a
// board-boosting counter placement.
//
// OptionalCounterForEachPlayer carries a dynamic EffectCounterAdded atom: the
// amount per permanent is fixed, but the number of participating players is a
// runtime choice.
//
// ChooseDrawnPayLifeOrTop is value-neutral (no atom), matching
// PlayerMayPayGenericOrRule: for each chosen card its outcome is either a life
// payment or returning a just-drawn card to the library, a wash the
// single-target atom heuristic does not model. The card advantage of the extra
// draw is already carried by the preceding Draw instruction.
//
// ExileTopEachLibraryCastFree is value-neutral (no atom), matching the sibling
// impulse free-cast primitives ImpulseExile and ExileLibraryUntilNonlandCast:
// the number and value of spells the controller ends up casting from the exiled
// pile is indeterminate and player-relative, which the single-target atom
// heuristic does not model.
//
// RecordEchoObligation is value-neutral (no atom): it only records which player
// has resolved an Echo permanent's upkeep obligation (CR 702.29) so later
// upkeeps do not re-trigger; it has no card/life/board effect of its own.
//
// GainCityBlessing is value-neutral (no atom): granting the city's blessing sets
// a persistent player designation whose payoff lives in the abilities that read
// "if you have the city's blessing", not in the primitive that installs it,
// matching BecomeMonarch and CantBecomeMonarch.
//
// CopyCard and PlayLinkedExiledCard are value-neutral (no atom): copying a
// linked exiled card and casting that copy for free (Isochron Scepter,
// Spellbinder) derive their value from the copied card's own effects, not from
// the copy/cast primitives themselves, matching CastForFree and CopyStackObject.
//
// ReplaceLinkedExiledCard is value-neutral (no atom): it exchanges the card
// currently linked to the source between graveyard and exile, while the payoff
// is modeled by the later instruction that consumes the imprint.
//
// TapChosenGroup is value-neutral (no atom): it optionally taps any number of
// the controller's own matching permanents to publish that count (Myr
// Battlesphere), so its payoff lives in the scaled ModifyPT and Damage
// instructions that read the count, not in the self-tap enabler itself.
//
// IterativeLibraryProcess carries the EffectCardsDrawn atom (amount 1) for its
// controller: the process digs through the top of the library and nets a single
// found card into hand (Tainted Pact, Demonic Consultation), matching the other
// "card into hand" library primitives.
//
// ManifestForEachLinked is value-neutral: the number and controllers of the
// manifested cards depend on the linked removal's runtime choices.
//
// Incubate is value-neutral (no atom), matching Amass: it creates a transforming
// Incubator token with +1/+1 counters for a player who is typically the exiled
// permanent's controller (an opponent), so its board payoff is player-relative
// and not modeled by the single-target atom heuristic.
//
// EmpowerJace is value-neutral (no atom), matching Amass: whether it creates a
// Jace planeswalker token or adds loyalty to an existing one, and which token
// receives the counters, depends on runtime board state and the controller's
// choice, which the single-target atom heuristic does not model.
//
// CorrelatedFight pairs a created-token group with a counted-permanent group and
// fights each pair (Ezuri's Predation); it is valued as dynamic targeted damage,
// mirroring the single Fight's targeted-damage atom.
//
// ExileTargetSpells is value-neutral (no atom): exiling any number of target
// spells removes them from the stack (Mindbreak Trap), so like the CounterObject
// stack-removal primitive it has no modeled value atom in this vocabulary.
//
// The dungeon/initiative primitives (VentureIntoDungeon, VentureIntoUndercity,
// TakeInitiative) are value-neutral here: they queue deferred room abilities and
// designations rather than an immediate card-advantage/life swing, so like the
// monarch-designation primitives they fall through to the default with no
// modeled value atom.
//
// The extra-phase/step primitives (AddExtraPhases, AddExtraUpkeepStep) are also
// value-neutral: they insert additional turn structure whose value depends
// entirely on what the controller does during it, so they have no stable atom.
// TakeExtraTurn is value-neutral for the same reason: the extra turn and its
// turn-scoped rule effects and end-step triggers have value only through what
// happens during that turn.
//
// KeepOnePerType is value-neutral (no atom), matching the sibling per-player
// removals EachPlayerChooseDestroy, DestroyForEachPlayer, and ExileForEachPlayer:
// each affected player keeps one permanent of each type and sacrifices the rest,
// so both the number of permanents removed and the player-relative audience (each
// opponent for Liliana, Dreadhorde General; every player for Cataclysm and
// Cataclysmic Gearhulk) depend on runtime board state and per-player choices,
// which the single-target atom heuristic does not model. KeepPermanents is
// value-neutral for the same reason: each affected player keeps a runtime count
// of permanents and sacrifices the rest.
//
// The mass reanimation primitives (ChooseCardFromEachGraveyard,
// ReanimateLinkedCards) are value-neutral here, matching the sibling per-player
// selection and linked-group primitives ExileForEachPlayer and
// ReturnLinkedExiledCardsToBattlefield: the choice moves nothing, and the
// reanimation puts a runtime-determined set of cards (up to one per graveyard,
// minus any redirected to the command zone) onto the battlefield, so both the
// number of permanents gained and the per-graveyard candidate pools depend on
// runtime board state and prior choices, which the single-target atom heuristic
// does not model.
//
// TurnFaceDown is value-neutral (no atom): its value depends on the target's
// hidden identity and any alternative face-down characteristics, so it has no
// stable standalone value.
//
// Prepare uses the default dynamic EffectUnknown: it makes a spell copy
// available but neither casts it nor guarantees a payoff. The spell's value
// depends on the permanent, its controller, and whether the copy can be cast.
//
// GrantFlashbackUntilEndOfTurn also uses the default dynamic EffectUnknown:
// its payoff depends on the targeted card and whether it is cast this turn.
//
// SetAllLifeTotals is dynamic EffectUnknown: a total is not a life-change
// amount, and each player's delta depends on their current life.
const knownPrimitiveCount = 153

// TestPrimitiveCountIsReconciled keeps a newly added resolution primitive from
// silently falling through the translator: adding one trips this guard so its
// value classification is considered.
func TestPrimitiveCountIsReconciled(t *testing.T) {
	gameDir := filepath.Join("..", "game")
	entries, err := os.ReadDir(gameDir)
	if err != nil {
		t.Fatalf("reading %s: %v", gameDir, err)
	}
	pattern := regexp.MustCompile(`func \([A-Za-z]+\) isPrimitive\(\)`)
	seen := map[string]bool{}
	for _, entry := range entries {
		if entry.IsDir() || filepath.Ext(entry.Name()) != ".go" {
			continue
		}
		source, err := os.ReadFile(filepath.Join(gameDir, entry.Name()))
		if err != nil {
			t.Fatalf("reading %s: %v", entry.Name(), err)
		}
		for _, match := range pattern.FindAllString(string(source), -1) {
			seen[match] = true
		}
	}
	if len(seen) != knownPrimitiveCount {
		t.Fatalf("found %d game.Primitive implementations, knownPrimitiveCount = %d; "+
			"reconcile appendPrimitiveAtoms with the change and update the constant",
			len(seen), knownPrimitiveCount)
	}
}
