package rules

import (
	"testing"

	"github.com/natefinch/council4/mtg/cards"
	"github.com/natefinch/council4/mtg/cards/authored"
	"github.com/natefinch/council4/mtg/game"
	"github.com/natefinch/council4/mtg/game/action"
	"github.com/natefinch/council4/mtg/game/color"
	"github.com/natefinch/council4/mtg/game/cost"
	"github.com/natefinch/council4/mtg/game/mana"
	"github.com/natefinch/council4/mtg/game/types"
	"github.com/natefinch/council4/opt"
)

// Source review: pinned corpus SHA-256 6da9ced0e19bd384771ab8f14051cc45a8dc90302082b875fa6e039d2399a1b4
// and current Scryfall card response retrieved 2026-12-03 agree on Uncle Iroh,
// Oracle ID 8a98ddac-7341-4118-b188-51d8d03afd1d, TLA 248 printing revision
// 5c88672c-0eba-4e93-a0ec-30bbb1bb7661, https://api.scryfall.com/cards/5c88672c-0eba-4e93-a0ec-30bbb1bb7661,
// {1}{R/G}{R/G}, Legendary Creature —
// Human Noble Ally, 4/2, and the full text: “Firebending 1 (Whenever this
// creature attacks, add {R}. This mana lasts until end of combat.) Lesson
// spells you cast cost {1} less to cast.” Current rulings,
// https://api.scryfall.com/cards/5c88672c-0eba-4e93-a0ec-30bbb1bb7661/rulings,
// were retrieved 2026-12-03 (six rulings dated 2025-10-02): Firebending uses
// the stack, triggers on attack, and retains only its mana through combat steps
// and after damage until leaving combat; other mana expires normally, and
// multiple instances trigger separately. The cost ruling confirms reductions
// follow increases and don't change mana value. Official WotC Comprehensive
// Rules effective 2026-11-06, https://media.wizards.com/2026/downloads/MagicCompRules%2020261106.txt
// (verified local copy: .cardwork/source-review/MagicCompRules-20261106.txt),
// read 106.4, 205.3k, 508.1m, 601.2f–h, 603.2–3, and 702.189a: Lesson is a
// spell subtype; its reduction applies when total cost is determined; attack
// declaration triggers an ordinary stack ability whose red mana is preserved
// across steps until end of combat.
func TestUncleIrohCastsDiscountedLessonAndFirebendsOnAttack(t *testing.T) {
	const oracleID = "8a98ddac-7341-4118-b188-51d8d03afd1d"
	if authored.UncleIroh.OracleID != oracleID {
		t.Fatalf("Uncle Iroh Oracle ID = %q, want %q", authored.UncleIroh.OracleID, oracleID)
	}

	registry := cards.NewDefaultRegistry()
	def, err := registry.LookupOracleID(oracleID)
	if err != nil || def == nil || def.Name != "Uncle Iroh" {
		t.Fatalf("checked Uncle Iroh identity lookup = %v, %v", def, err)
	}
	engine := NewEngineWithPrograms(nil, registry.Programs())
	g := game.NewGame([game.NumPlayers]game.PlayerConfig{})
	setMainPhasePriority(g, game.Player1)

	uncleIrohID := addCardToHand(g, game.Player1, def)
	target := addCombatPermanent(g, game.Player2, vanillaCreature("Lesson target", 6, 6))
	lessonDef := &game.CardDef{CardFace: game.CardFace{
		Name:     "Test Lesson",
		ManaCost: opt.Val(cost.Mana{cost.O(1), cost.R}),
		Colors:   []color.Color{color.Red},
		Types:    []types.Card{types.Instant},
		Subtypes: []types.Sub{types.Lesson},
		SpellAbility: opt.Val(game.Mode{
			Targets: []game.TargetSpec{{
				MinTargets: 1,
				MaxTargets: 1,
				Constraint: "target creature",
				Allow:      game.TargetAllowPermanent,
				Selection:  opt.Val(game.Selection{RequiredTypes: []types.Card{types.Creature}}),
			}},
			Sequence: []game.Instruction{{Primitive: game.Damage{
				Amount:    game.Fixed(1),
				Recipient: game.AnyTargetDamageRecipient(0),
			}}},
		}.Ability()),
	}}
	lessonID := addCardToHand(g, game.Player1, lessonDef)
	g.Players[game.Player1].ManaPool.Add(mana.R, 4)

	spentBefore := g.Players[game.Player1].ManaPool.Spent()
	if !engine.applyAction(g, game.Player1, action.CastSpell(uncleIrohID, nil, 0, nil)) {
		t.Fatal("casting Uncle Iroh for {1}{R/G}{R/G} failed")
	}
	engine.resolveTopOfStackWithChoices(g, simPassPolicies(), &TurnLog{})
	iroh := permanentForCard(g, uncleIrohID)
	if iroh == nil || g.Players[game.Player1].ManaPool.Spent()-spentBefore != 3 {
		t.Fatal("Uncle Iroh did not resolve after paying its three-mana cost")
	}

	setMainPhasePriority(g, game.Player1)
	spentBefore = g.Players[game.Player1].ManaPool.Spent()
	lessonCast := action.CastSpell(lessonID, []game.Target{game.PermanentTarget(target.ObjectID)}, 0, nil)
	if !engine.applyAction(g, game.Player1, lessonCast) {
		t.Fatal("casting a {1}{R} Lesson for {R} with Uncle Iroh's discount failed")
	}
	if got := g.Players[game.Player1].ManaPool.Spent() - spentBefore; got != 1 {
		t.Fatalf("mana spent on discounted Lesson = %d, want {R}", got)
	}
	engine.resolveTopOfStackWithChoices(g, simPassPolicies(), &TurnLog{})
	if target.MarkedDamage != 1 {
		t.Fatalf("Test Lesson marked %d damage, want 1", target.MarkedDamage)
	}

	iroh.SummoningSick = false
	attack := attackPlayer2(iroh)
	probe := &combatManaProbe{
		attack:      action.DeclareAttackers(attack.Attackers),
		paymentStep: game.StepEndOfCombat,
		red:         make(map[game.Step]int),
	}
	policies := simPassPolicies()
	policies[game.Player1] = probe
	engine.runCombatPhase(g, policies, &TurnLog{})

	if !probe.triggerOnStack {
		t.Fatal("Firebending did not put a triggered ability on the stack when Uncle Iroh attacked")
	}
	if got, seen := probe.red[game.StepEndOfCombat]; !seen || got != 1 {
		t.Fatalf("red mana at end-of-combat priority = %d (seen %v), want 1", got, seen)
	}
	if got := g.Players[game.Player1].ManaPool.Total(); got != 0 {
		t.Fatalf("firebending mana remaining after combat = %d, want 0", got)
	}
}
