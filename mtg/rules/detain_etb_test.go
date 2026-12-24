package rules

import (
	"testing"

	"github.com/natefinch/council4/mtg/cards"
	"github.com/natefinch/council4/mtg/game"
	"github.com/natefinch/council4/mtg/game/action"
	"github.com/natefinch/council4/mtg/game/cost"
	"github.com/natefinch/council4/mtg/game/mana"
	"github.com/natefinch/council4/mtg/game/types"
	"github.com/natefinch/council4/mtg/game/zone"
	"github.com/natefinch/council4/opt"
)

// Source review:
// Pinned Oracle corpus SHA-256 6da9ced0e19bd384771ab8f14051cc45a8dc90302082b875fa6e039d2399a1b4.
// Azorius Arrester Oracle ID 3f2a27a1-f9cf-4dac-a248-5c6af4de3722, printing
// c737cd7a-e1ef-4a74-9e85-b56ea06b05d7: "When this creature enters, detain
// target creature an opponent controls. (Until your next turn, that creature
// can't attack or block and its activated abilities can't be activated.)"
// Isperia's Skywatch Oracle ID 5101fa05-3cca-499c-8c48-198ba0f8c672, printing
// 019ba84d-d236-45c5-a8ad-75def7736d0c: "Flying" plus the same ETB text.
// Soulsworn Spirit Oracle ID e67e3cf1-6da9-4b52-a945-47bf54f69ffa, printing
// 32602ed9-c0a7-4498-a333-235eaae628df: "This creature can't be blocked."
// plus the same ETB text. Current Scryfall card records and each printing's
// rulings URI were retrieved 2026-12-23. All three returned the same six WotC
// rulings dated 2013-04-15: detain forbids all activated abilities including
// mana abilities; static and triggered abilities remain; existing attackers and
// blockers remain in combat; an already activated ability is unaffected; a
// noncreature permanent later made a creature still can't attack or block; and
// in multiplayer the effect expires when the departed controller's next turn
// would have begun. The exact Scryfall card/rulings URLs are, respectively:
// https://api.scryfall.com/cards/c737cd7a-e1ef-4a74-9e85-b56ea06b05d7 and
// https://api.scryfall.com/cards/c737cd7a-e1ef-4a74-9e85-b56ea06b05d7/rulings;
// https://api.scryfall.com/cards/019ba84d-d236-45c5-a8ad-75def7736d0c and
// https://api.scryfall.com/cards/019ba84d-d236-45c5-a8ad-75def7736d0c/rulings;
// https://api.scryfall.com/cards/32602ed9-c0a7-4498-a333-235eaae628df and
// https://api.scryfall.com/cards/32602ed9-c0a7-4498-a333-235eaae628df/rulings.
// Full responses are retained in .cardwork/source-review as the three named
// *-card.json and *-rulings.json files.
// The official Wizards Comprehensive Rules TXT, effective 2026-11-06, was read
// from https://media.wizards.com/2026/downloads/MagicCompRules%2020261106.txt
// and retained at .cardwork/source-review/MagicCompRules-20261106.txt
// (SHA-256 524f5195a1e5f54bb13c735edf399ac717a4458e2713f398d1a3e6877186b829).
// CR 117.1a and 601.2a/f/g/h govern casting and paying the printed costs;
// 109.5 identifies the triggered ability's controller; 603.2, 603.3d, 603.6a
// and 115.1d govern its ETB trigger and target selection; 608.2b rechecks target
// legality. CR 701.35a defines detain and its duration; 508.1c, 509.1b and
// 602.5 apply its attack, block and activation restrictions; 611.2a governs the
// resulting duration. CR 702.9a-b defines Flying on Isperia's Skywatch.
func TestDetainETBCards(t *testing.T) {
	t.Run("Azorius Arrester", func(t *testing.T) {
		runDetainETBScenario(t, "3f2a27a1-f9cf-4dac-a248-5c6af4de3722", "Azorius Arrester", 1, mana.W)
	})
	t.Run("Isperia's Skywatch", func(t *testing.T) {
		g, source, _ := runDetainETBScenario(t, "5101fa05-3cca-499c-8c48-198ba0f8c672", "Isperia's Skywatch", 5, mana.U)
		if !hasKeyword(g, source, game.Flying) {
			t.Fatal("Isperia's Skywatch did not have flying")
		}
		groundBlocker := addCombatCreaturePermanentWithPower(g, game.Player2, 2)
		flyingBlocker := addCombatPermanent(g, game.Player2, &game.CardDef{CardFace: game.CardFace{
			Name: "Flying blocker", Types: []types.Card{types.Creature},
			StaticAbilities: []game.StaticAbility{{KeywordAbilities: game.SimpleKeywords(game.Flying)}},
		}})
		if canBlockAttacker(g, groundBlocker, source) {
			t.Fatal("a creature without flying or reach could block Isperia's Skywatch")
		}
		if !canBlockAttacker(g, flyingBlocker, source) {
			t.Fatal("a creature with flying could not block Isperia's Skywatch")
		}
	})
	t.Run("Soulsworn Spirit", func(t *testing.T) {
		g, source, _ := runDetainETBScenario(t, "e67e3cf1-6da9-4b52-a945-47bf54f69ffa", "Soulsworn Spirit", 3, mana.U)
		blocker := addCombatCreaturePermanentWithPower(g, game.Player2, 2)
		ordinaryAttacker := addCombatCreaturePermanentWithPower(g, game.Player1, 2)
		if canBlockAttacker(g, blocker, source) {
			t.Fatal("a creature could block Soulsworn Spirit")
		}
		if !canBlockAttacker(g, blocker, ordinaryAttacker) {
			t.Fatal("Soulsworn Spirit's unblockability incorrectly stopped a normal attacker from being blocked")
		}
	})
}

func runDetainETBScenario(t *testing.T, oracleID, name string, generic int, colored mana.Color) (*game.Game, *game.Permanent, *game.Permanent) {
	t.Helper()
	registry := cards.NewDefaultRegistry()
	def, err := registry.LookupOracleID(oracleID)
	if err != nil {
		t.Fatalf("exact registry lookup for %s failed: %v", name, err)
	}
	if def.Name != name {
		t.Fatalf("Oracle ID %s returned %q, want %q", oracleID, def.Name, name)
	}

	g := game.NewGame([game.NumPlayers]game.PlayerConfig{})
	engine := NewEngineWithPrograms(nil, registry.Programs())
	target := addCombatPermanent(g, game.Player2, detainETBTestCreature("Detain target"))
	unaffected := addCombatPermanent(g, game.Player2, detainETBTestCreature("Unaffected creature"))
	friendly := addCombatPermanent(g, game.Player1, detainETBTestCreature("Friendly creature"))
	cardID := addCardToHand(g, game.Player1, def)
	g.Players[game.Player1].ManaPool.Add(mana.C, generic)
	g.Players[game.Player1].ManaPool.Add(colored, 1)
	setMainPhasePriority(g, game.Player1)
	if !engine.applyAction(g, game.Player1, action.CastSpell(cardID, nil, 0, nil)) {
		t.Fatalf("could not cast %s for its printed mana cost", name)
	}
	if got := g.Players[game.Player1].ManaPool.Total(); got != 0 {
		t.Fatalf("%s left %d mana after casting, want no mana", name, got)
	}
	engine.resolveTopOfStack(g, &TurnLog{})
	source := permanentForCard(g, cardID)
	if source == nil {
		t.Fatalf("%s did not enter the battlefield", name)
	}

	policies := simPassPolicies()
	policies[game.Player1] = authoredChoicePolicy{choose: func(obs PlayerObservation, request game.ChoiceRequest) []int {
		if obs.Player != game.Player1 || request.Player != game.Player1 || request.Kind != game.ChoiceTarget {
			t.Fatalf("%s target choice reached wrong player or kind: observer=%v request=%+v", name, obs.Player, request)
		}
		for _, option := range request.Options {
			for _, offered := range option.Targets {
				if offered == game.PermanentTarget(friendly.ObjectID) {
					t.Fatalf("%s offered a friendly creature as an opponent-controlled target", name)
				}
			}
		}
		return chooseAuthoredTargets(t, request, game.PermanentTarget(target.ObjectID))
	}}
	if !engine.putTriggeredAbilitiesOnStackWithChoices(g, policies, &TurnLog{}) {
		t.Fatalf("%s ETB detain trigger was not put on the stack", name)
	}
	trigger, ok := g.Stack.Peek()
	if !ok || len(trigger.Targets) != 1 || trigger.Targets[0] != game.PermanentTarget(target.ObjectID) {
		t.Fatalf("%s trigger targets = %+v, want only the selected opponent creature", name, trigger.Targets)
	}
	engine.resolveTopOfStackWithChoices(g, policies, &TurnLog{})

	wantEffects := map[game.RuleEffectKind]bool{
		game.RuleEffectCantAttack:                       false,
		game.RuleEffectCantBlock:                        false,
		game.RuleEffectCantActivateAbilitiesOfPermanent: false,
	}
	for _, effect := range g.RuleEffects {
		if effect.AffectedObjectID != target.ObjectID {
			continue
		}
		if _, expected := wantEffects[effect.Kind]; !expected {
			continue
		}
		if effect.Duration != game.DurationUntilYourNextTurn || effect.ExpiresFor != game.Player1 {
			t.Fatalf("%s detain effect = %+v, want duration until its controller's next turn", name, effect)
		}
		wantEffects[effect.Kind] = true
	}
	for kind, found := range wantEffects {
		if !found {
			t.Errorf("%s did not apply detain rule effect %v to the chosen creature", name, kind)
		}
	}

	setMainPhasePriority(g, game.Player2)
	if canAttackWith(g, target, game.Player2) || !canAttackWith(g, unaffected, game.Player2) {
		t.Fatalf("%s detain attack restriction did not distinguish the target from an unaffected creature", name)
	}
	if canBlockWith(g, target, game.Player2) || !canBlockWith(g, unaffected, game.Player2) {
		t.Fatalf("%s detain block restriction did not distinguish the target from an unaffected creature", name)
	}
	if engine.applyAction(g, game.Player2, action.ActivateAbility(target.ObjectID, 0, nil, 0)) {
		t.Fatalf("%s let the detained creature activate an ability", name)
	}
	if target.Tapped {
		t.Fatalf("%s's rejected activation paid its tap cost", name)
	}
	if !engine.applyAction(g, game.Player2, action.ActivateAbility(unaffected.ObjectID, 0, nil, 0)) {
		t.Fatalf("%s's restriction incorrectly prohibited an unaffected creature's ability", name)
	}
	if !unaffected.Tapped {
		t.Fatalf("%s's unaffected creature did not pay its ability's tap cost", name)
	}
	return g, source, target
}

func detainETBTestCreature(name string) *game.CardDef {
	return &game.CardDef{CardFace: game.CardFace{
		Name:      name,
		Types:     []types.Card{types.Creature},
		Power:     opt.Val(game.PT{Value: 2}),
		Toughness: opt.Val(game.PT{Value: 2}),
		StaticAbilities: []game.StaticAbility{{
			KeywordAbilities: game.SimpleKeywords(game.Haste),
		}},
		ActivatedAbilities: []game.ActivatedAbility{{
			Text:            "{T}: You gain 1 life.",
			ZoneOfFunction:  zone.Battlefield,
			AdditionalCosts: cost.Tap,
			Content: game.Mode{Sequence: []game.Instruction{{Primitive: game.GainLife{
				Player: game.ControllerReference(), Amount: game.Fixed(1),
			}}}}.Ability(),
		}},
	}}
}
