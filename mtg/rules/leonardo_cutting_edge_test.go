package rules

import (
	"testing"

	"github.com/natefinch/council4/mtg/cards"
	"github.com/natefinch/council4/mtg/cards/authored"
	"github.com/natefinch/council4/mtg/game"
	"github.com/natefinch/council4/mtg/game/action"
	"github.com/natefinch/council4/mtg/game/counter"
	"github.com/natefinch/council4/mtg/game/mana"
)

// Source review: pinned Oracle corpus SHA-256
// 6da9ced0e19bd384771ab8f14051cc45a8dc90302082b875fa6e039d2399a1b4;
// Leonardo, Cutting Edge Oracle ID 933fe6e5-8d00-4411-aa54-7780382c1ea6,
// printing/revision 74c11ee3-19d1-4ad5-a727-1d74c565d6a5, {1}{W} Legendary
// Creature — Mutant Ninja Turtle, 1/1. Exact Oracle text:
// "Sneak {W} (You may cast this spell for {W} if you also return an unblocked
// attacker you control to hand during the declare blockers step. He enters
// tapped and attacking.)\nLifelink\nWhenever you gain life, put a +1/+1 counter
// on Leonardo." The live Scryfall record retrieved 2026-12-26 matched this
// identity/text; its rulings URI
// https://api.scryfall.com/cards/74c11ee3-19d1-4ad5-a727-1d74c565d6a5/rulings
// returned eight WotC rulings dated 2026-01-27. They specify that the Sneak
// cast occurs after blockers during your declare blockers step; a sneaked
// creature attacks the same defender as the returned creature but was not
// declared as an attacker; Leonardo triggers once per life-gaining event
// regardless of amount, including one event for an amount gained "for each";
// separate lifelink sources create separate events, but one source damaging
// multiple recipients creates one event; a teammate's life gain in Two-Headed
// Giant does not trigger; and lethal damage dealt simultaneously with life
// gain kills Leonardo before its trigger can add a counter.
// Read the official Wizards Comprehensive Rules effective November 6, 2026,
// linked from https://magic.wizards.com/en/rules:
// https://media.wizards.com/2026/downloads/MagicCompRules%2020261106.txt
// (SHA-256 524f5195a1e5f54bb13c735edf399ac717a4458e2713f398d1a3e6877186b829).
// Rules 117.1a, 118.9a,c, 509.1h-509.2 and 702.190a-b require the Sneak
// alternative cost, returning an unblocked attacker after blockers, and tapped
// entry attacking the same defender. Rules 702.15a-b and 120.3f say lifelink is
// static and its damage causes its controller to gain that much life; 119.3
// adjusts the life total. Rules 603.2-603.3 put the matching trigger on the
// stack at priority, and 122.1 defines the +1/+1 counter placed on resolution.
func TestLeonardoCuttingEdgeScenario(t *testing.T) {
	t.Run("Leonardo, Cutting Edge", func(t *testing.T) {
		f := newSneakFixture(t)
		g := f.game
		definition, err := cards.NewDefaultRegistry().LookupOracleID(authored.LeonardoCuttingEdge.OracleID)
		if err != nil {
			t.Fatalf("look up registered Leonardo: %v", err)
		}
		cardID := addCardToHand(g, game.Player1, definition)
		g.Players[game.Player1].ManaPool.Add(mana.W, 1)
		cast := action.CastSpell(cardID, nil, 0, nil)
		if !actionsContain(f.engine.legalActions(g, game.Player1), cast) {
			t.Fatal("legal actions omit Leonardo's Sneak cast after blockers")
		}

		agent := &sneakAgent{cost: "Sneak"}
		f.cast(t, agent, cast)
		f.assertAttackerReturned(t)
		if got := g.Players[game.Player1].ManaPool.Total(); got != 0 {
			t.Fatalf("mana left after paying {W} Sneak cost = %d, want 0", got)
		}
		spell, ok := g.Stack.Peek()
		if !ok || !spell.Sneaked {
			t.Fatalf("stack object = %+v, want Leonardo cast for Sneak", spell)
		}

		f.resolve(agent)
		leonardo := permanentForCard(g, cardID)
		if leonardo == nil || !leonardo.Tapped || !attackingPlayer(g, leonardo, game.Player2) {
			t.Fatalf("Leonardo = %+v, want tapped and attacking Player2", leonardo)
		}
		if !hasKeyword(g, leonardo, game.Lifelink) {
			t.Fatal("Leonardo does not have lifelink")
		}

		lifeBefore := g.Players[game.Player1].Life
		opponentLifeBefore := g.Players[game.Player2].Life
		g.Turn.Step = game.StepCombatDamage
		f.engine.resolveCombatDamage(g, &TurnLog{})
		if got := g.Players[game.Player1].Life - lifeBefore; got != 1 {
			t.Fatalf("life gained from Leonardo's combat damage = %d, want 1", got)
		}
		if got := g.Players[game.Player2].Life; got != opponentLifeBefore-1 {
			t.Fatalf("Player2 life after Leonardo deals combat damage = %d, want %d", got, opponentLifeBefore-1)
		}
		if got := leonardo.Counters.Get(counter.PlusOnePlusOne); got != 0 {
			t.Fatalf("Leonardo has %d +1/+1 counters before its trigger resolves, want 0", got)
		}
		if !f.engine.putTriggeredAbilitiesOnStackWithChoices(g, simPassPolicies(), &TurnLog{}) {
			t.Fatal("Leonardo did not trigger for its controller's lifelink life gain")
		}
		f.engine.resolveTopOfStackWithChoices(g, simPassPolicies(), &TurnLog{})
		if got := leonardo.Counters.Get(counter.PlusOnePlusOne); got != 1 {
			t.Fatalf("Leonardo has %d +1/+1 counters after its trigger resolves, want 1", got)
		}
	})
}
