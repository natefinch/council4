package rules

import (
	"testing"

	"github.com/natefinch/council4/mtg/cards"
	"github.com/natefinch/council4/mtg/game"
	"github.com/natefinch/council4/mtg/game/action"
	"github.com/natefinch/council4/mtg/game/color"
	"github.com/natefinch/council4/mtg/game/cost"
	"github.com/natefinch/council4/mtg/game/counter"
	"github.com/natefinch/council4/mtg/game/mana"
	"github.com/natefinch/council4/mtg/game/types"
	"github.com/natefinch/council4/opt"
)

// Source review: pinned corpus SHA-256 6da9ced0e19bd384771ab8f14051cc45a8dc90302082b875fa6e039d2399a1b4;
// Shrewd Hatchling Oracle ID 011371f0-a7f1-47a5-9883-22a14cfe4de9, printing
// 3de4e3f7-bef1-419b-963e-9fee4ee23b0e: {3}{U/R}, Creature — Elemental 6/6.
// Exact Oracle text: “This creature enters with four -1/-1 counters on it.
// {U/R}: Target creature can't block this creature this turn. Whenever you cast
// a blue spell, remove a -1/-1 counter from this creature. Whenever you cast a
// red spell, remove a -1/-1 counter from this creature.”
// Scryfall rulings
// https://api.scryfall.com/cards/3de4e3f7-bef1-419b-963e-9fee4ee23b0e/rulings
// returned two WotC rulings dated 2008-08-01 (retrieved 2026-12-18): a spell of
// both colors triggers both abilities (removing two counters total); a resolving
// trigger with no remaining -1/-1 counters does nothing.
// Official Wizards Comprehensive Rules effective 2026-11-06, linked from
// https://magic.wizards.com/en/rules and read at
// https://media.wizards.com/2026/downloads/MagicCompRules%2020261106.txt
// (verified local copy .cardwork/MagicCompRules-20261106.txt, SHA-256
// 524f5195a1e5f54bb13c735edf399ac717a4458e2713f398d1a3e6877186b829), matching
// the edition cited by docs/adr/0013-plan-then-commit-payment.md: 122.6 and
// 614.1c require the four entry counters; 202.2d, 601.2i, and 603.1-3 require
// two color-specific triggers for the blue-red cast event; 602.2a-b, 601.2f-h,
// 115.1c, and 608.2b govern the paid targeted activation; 509.1a-b and
// 611.2a/514.2 scope the can't-block effect to this attacker until turn end.
func TestShrewdHatchlingCountersActivationAndDoubleColorCast(t *testing.T) {
	registry := cards.NewDefaultRegistry()
	def, err := registry.LookupOracleID("011371f0-a7f1-47a5-9883-22a14cfe4de9")
	if err != nil {
		t.Fatal(err)
	}
	if def.Name != "Shrewd Hatchling" {
		t.Fatalf("Oracle ID lookup returned %q, want Shrewd Hatchling", def.Name)
	}

	engine := NewEngine(nil)
	g := game.NewGame([game.NumPlayers]game.PlayerConfig{})
	setMainPhasePriority(g, game.Player1)
	hatchlingID := addCardToHand(g, game.Player1, def)
	g.Players[game.Player1].ManaPool.Add(mana.C, 3)
	g.Players[game.Player1].ManaPool.Add(mana.U, 1)
	if !engine.applyAction(g, game.Player1, action.CastSpell(hatchlingID, nil, 0, nil)) {
		t.Fatal("could not cast Shrewd Hatchling for {3}{U}")
	}
	if !g.Players[game.Player1].ManaPool.IsEmpty() {
		t.Fatal("casting Shrewd Hatchling did not pay {3}{U}")
	}
	engine.resolveTopOfStackWithChoices(g, simPassPolicies(), &TurnLog{})
	hatchling := permanentForCard(g, hatchlingID)
	if hatchling == nil {
		t.Fatal("Shrewd Hatchling did not enter the battlefield")
	}
	toughness, hasToughness := effectiveToughness(g, hatchling)
	if hatchling.Counters.Get(counter.MinusOneMinusOne) != 4 ||
		effectivePower(g, hatchling) != 2 || !hasToughness || toughness != 2 {
		t.Fatalf("Shrewd Hatchling after entering = %+v, want 2/2 with four -1/-1 counters", hatchling)
	}

	blocker := addCombatCreaturePermanentWithPower(g, game.Player2, 2)
	otherAttacker := addCombatCreaturePermanentWithPower(g, game.Player1, 3)
	if !canBlockAttacker(g, blocker, hatchling) {
		t.Fatal("the target creature could not otherwise block Shrewd Hatchling")
	}
	g.Players[game.Player1].ManaPool.Add(mana.R, 1)
	activation := action.ActivateAbility(
		hatchling.ObjectID, 0, []game.Target{game.PermanentTarget(blocker.ObjectID)}, 0,
	)
	if !engine.applyAction(g, game.Player1, activation) {
		t.Fatal("could not activate Shrewd Hatchling's {U/R} ability targeting the blocker")
	}
	if !g.Players[game.Player1].ManaPool.IsEmpty() {
		t.Fatal("Shrewd Hatchling's hybrid activation did not spend {R}")
	}
	engine.resolveTopOfStackWithChoices(g, simPassPolicies(), &TurnLog{})
	if canBlockAttacker(g, blocker, hatchling) {
		t.Fatal("the targeted creature could still block Shrewd Hatchling this turn")
	}
	if !canBlockAttacker(g, blocker, otherAttacker) {
		t.Fatal("Shrewd Hatchling's effect incorrectly stopped the target from blocking another attacker")
	}

	goldSpell := &game.CardDef{CardFace: game.CardFace{
		Name:     "Blue-red test spell",
		ManaCost: opt.Val(cost.Mana{cost.U, cost.R}),
		Colors:   []color.Color{color.Blue, color.Red},
		Types:    []types.Card{types.Instant},
		SpellAbility: opt.Val(game.Mode{Sequence: []game.Instruction{{Primitive: game.GainLife{
			Amount: game.Fixed(1), Player: game.ControllerReference(),
		}}}}.Ability()),
	}}
	goldSpellID := addCardToHand(g, game.Player1, goldSpell)
	g.Players[game.Player1].ManaPool.Add(mana.U, 1)
	g.Players[game.Player1].ManaPool.Add(mana.R, 1)
	setMainPhasePriority(g, game.Player1)
	if !engine.applyAction(g, game.Player1, action.CastSpell(goldSpellID, nil, 0, nil)) {
		t.Fatal("could not cast a blue-red spell for {U}{R}")
	}
	if !engine.putTriggeredAbilitiesOnStackWithChoices(g, simPassPolicies(), &TurnLog{}) {
		t.Fatal("the blue-red spell did not trigger Shrewd Hatchling's color abilities")
	}
	if got := g.Stack.Size(); got != 3 {
		t.Fatalf("stack after the blue-red cast has %d objects, want two triggers and the spell", got)
	}
	engine.resolveTopOfStackWithChoices(g, simPassPolicies(), &TurnLog{})
	engine.resolveTopOfStackWithChoices(g, simPassPolicies(), &TurnLog{})
	if got := hatchling.Counters.Get(counter.MinusOneMinusOne); got != 2 {
		t.Fatalf("Shrewd Hatchling has %d -1/-1 counters after a blue-red spell, want 2", got)
	}
	engine.resolveTopOfStackWithChoices(g, simPassPolicies(), &TurnLog{})
}
