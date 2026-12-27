package rules

import (
	"testing"

	"github.com/natefinch/council4/mtg/game"
	"github.com/natefinch/council4/mtg/game/action"
	"github.com/natefinch/council4/mtg/game/counter"
	"github.com/natefinch/council4/mtg/game/id"
	"github.com/natefinch/council4/mtg/game/mana"
)

func castDirectedMustBlockCard(
	t *testing.T,
	g *game.Game,
	engine *Engine,
	name string,
	payment ...mana.Color,
) *game.Permanent {
	t.Helper()
	cardID := addCardToHand(g, game.Player1, registryCardDef(t, name))
	for _, color := range payment {
		g.Players[game.Player1].ManaPool.Add(color, 1)
	}
	setMainPhasePriority(g, game.Player1)
	cast := action.CastSpell(cardID, nil, 0, nil)
	if !containsAction(engine.legalActions(g, game.Player1), cast) || !engine.applyAction(g, game.Player1, cast) {
		t.Fatalf("%s was not castable for its printed mana cost", name)
	}
	if !g.Players[game.Player1].ManaPool.IsEmpty() {
		t.Fatalf("%s did not spend exactly its printed mana cost", name)
	}
	engine.resolveTopOfStack(g, &TurnLog{})
	permanent := permanentForCard(g, cardID)
	if permanent == nil {
		t.Fatalf("%s did not resolve onto the battlefield", name)
	}
	return permanent
}

func activateDirectedMustBlockAbility(
	t *testing.T,
	g *game.Game,
	engine *Engine,
	source, target *game.Permanent,
	abilityIndex int,
	payment ...mana.Color,
) {
	t.Helper()
	for _, color := range payment {
		g.Players[game.Player1].ManaPool.Add(color, 1)
	}
	setMainPhasePriority(g, game.Player1)
	activation := action.ActivateAbility(
		source.ObjectID, abilityIndex, []game.Target{game.PermanentTarget(target.ObjectID)}, 0,
	)
	if !containsAction(engine.legalActions(g, game.Player1), activation) {
		t.Fatalf("%v ability %d was not available for its printed cost and creature target", source.CardInstanceID, abilityIndex)
	}
	if !engine.applyAction(g, game.Player1, activation) {
		t.Fatalf("%v ability %d activation failed", source.CardInstanceID, abilityIndex)
	}
	if !g.Players[game.Player1].ManaPool.IsEmpty() {
		t.Fatalf("%v ability %d did not spend exactly its activation cost", source.CardInstanceID, abilityIndex)
	}
	stackObject, ok := g.Stack.Peek()
	if !ok || stackObject.Kind != game.StackActivatedAbility ||
		len(stackObject.Targets) != 1 || stackObject.Targets[0].PermanentID != target.ObjectID {
		t.Fatalf("%v ability %d stack object = %+v, want its activated ability targeting %v",
			source.CardInstanceID, abilityIndex, stackObject, target.ObjectID)
	}
	engine.resolveTopOfStack(g, &TurnLog{})
}

func resolveDirectedMustBlockCombat(
	t *testing.T,
	g *game.Game,
	engine *Engine,
	attacker, blocker *game.Permanent,
) *game.Game {
	t.Helper()
	g.Turn.ActivePlayer, g.Turn.PriorityPlayer = game.Player1, game.Player1
	g.Turn.Phase, g.Turn.Step = game.PhaseCombat, game.StepDeclareAttackers
	g.Combat = &game.CombatState{}
	policies := simPassPolicies()
	policies[game.Player2] = &bandBlockingAgent{blocks: []game.BlockDeclaration{{
		Blocker: blocker.ObjectID, Blocking: attacker.ObjectID,
	}}}
	after, ok := engine.Simulator().ResolveCombatWithAttackers(
		g, game.Player1, attackPlayer2(attacker), policies,
	)
	if !ok {
		t.Fatal("combat with the directed blocker was rejected")
	}
	if _, declared := blockEvents(after.Events, game.EventBlockerDeclared)[[2]id.ID{blocker.ObjectID, attacker.ObjectID}]; !declared {
		t.Fatalf("the directed creature did not block the attacker; events = %+v", after.Events)
	}
	return after
}

// Source review: pinned Oracle corpus SHA-256
// 6da9ced0e19bd384771ab8f14051cc45a8dc90302082b875fa6e039d2399a1b4,
// Rampant Elephant Oracle aaaaf370-6486-4e17-9a93-92e05ebcf29f, printing
// 752642d2-3dad-4f58-b154-beb5982141dc: {3}{W}, Creature — Elephant, 2/2,
// "{G}: Target creature blocks this creature this turn if able."
// Scryfall rulings URI
// https://api.scryfall.com/cards/752642d2-3dad-4f58-b154-beb5982141dc/rulings
// returned an empty list on 2026-12-26. Official Wizards Comprehensive Rules,
// effective 2026-11-06, https://magic.wizards.com/en/rules (TXT:
// https://media.wizards.com/2026/downloads/MagicCompRules%2020261106.txt),
// read 115.1c, 601.2c/f-h, 602.1-2, 608.2b, 509.1a-c, 611.2a, and 514.2.
// The ability targets a creature and pays {G} on activation; on resolution it
// creates a directed blocker requirement for this source through this turn.
// At declaration the target must block this attacker if able, while restrictions
// remain binding; "this turn" effects expire during cleanup.
func TestRampantElephantMustBlockActivation(t *testing.T) {
	g := game.NewGame([game.NumPlayers]game.PlayerConfig{})
	engine := NewEngine(nil)
	source := castDirectedMustBlockCard(
		t, g, engine, "Rampant Elephant", mana.C, mana.C, mana.C, mana.W,
	)
	blocker := addCombatPermanent(g, game.Player2, vanillaCreature("Elephant target", 2, 2))
	life := g.Players[game.Player2].Life

	activateDirectedMustBlockAbility(t, g, engine, source, blocker, 0, mana.G)

	g.Turn.ActivePlayer, g.Turn.PriorityPlayer = game.Player1, game.Player1
	g.Turn.Phase, g.Turn.Step = game.PhaseCombat, game.StepDeclareAttackers
	g.Combat = &game.CombatState{}
	policies := simPassPolicies()
	// The defender tries to declare no blockers; the Engine must enforce the
	// resolved requirement and continue with the target creature blocking.
	policies[game.Player2] = &bandBlockingAgent{}
	after, ok := engine.Simulator().ResolveCombatWithAttackers(
		g, game.Player1, attackPlayer2(source), policies,
	)
	if !ok {
		t.Fatal("combat with Rampant Elephant was rejected")
	}
	if after.Execution.InvalidActions == 0 {
		t.Fatal("the defender's no-block declaration was accepted despite the requirement")
	}
	if _, declared := blockEvents(after.Events, game.EventBlockerDeclared)[[2]id.ID{blocker.ObjectID, source.ObjectID}]; !declared {
		t.Fatalf("the targeted creature did not block Rampant Elephant; events = %+v", after.Events)
	}
	if after.Players[game.Player2].Life != life {
		t.Fatalf("defender life = %d, want %d after the forced block", after.Players[game.Player2].Life, life)
	}
}

// Source review: pinned Oracle corpus SHA-256
// 6da9ced0e19bd384771ab8f14051cc45a8dc90302082b875fa6e039d2399a1b4,
// Trumpeting Armodon Oracle 7fc3c2a5-2754-4237-8a37-cb3166c20c3c, printing
// 38f94fd1-6f85-41ad-9674-f05cc893324f: {3}{G} 3/3 Elephant; "{1}{G}: Target
// creature blocks this creature this turn if able." Scryfall rulings URI
// https://api.scryfall.com/cards/38f94fd1-6f85-41ad-9674-f05cc893324f/rulings
// returned an empty list on 2026-12-26. Official Wizards Comprehensive Rules,
// effective 2026-11-06, https://magic.wizards.com/en/rules (TXT:
// https://media.wizards.com/2026/downloads/MagicCompRules%2020261106.txt),
// read 115.1c, 601.2c/f-h, 602.2a-b, 608.2b, 509.1a-c/g, 611.2a, and 514.2.
// The activated target is chosen and {1}{G} paid during activation; on
// resolution this target must block this source this turn when able, and the
// requirement is assessed alongside blocking restrictions at declaration.
func TestTrumpetingArmodonMustBlockActivation(t *testing.T) {
	g := game.NewGame([game.NumPlayers]game.PlayerConfig{})
	engine := NewEngine(nil)
	source := castDirectedMustBlockCard(t, g, engine, "Trumpeting Armodon", mana.C, mana.C, mana.C, mana.G)
	blocker := addCombatPermanent(g, game.Player2, vanillaCreature("Armodon target", 2, 2))
	life := g.Players[game.Player2].Life

	activateDirectedMustBlockAbility(t, g, engine, source, blocker, 0, mana.C, mana.G)
	after := resolveDirectedMustBlockCombat(t, g, engine, source, blocker)
	if after.Players[game.Player2].Life != life {
		t.Fatalf("defender life = %d, want %d after the forced block", after.Players[game.Player2].Life, life)
	}
}

// Source review: pinned Oracle corpus SHA-256
// 6da9ced0e19bd384771ab8f14051cc45a8dc90302082b875fa6e039d2399a1b4,
// Tangle Angler Oracle 887a9f2f-17b4-4a20-a464-9665cde6f293, printing
// b678bd68-e866-4081-95f9-2bd93a84d400: {3}{G} 1/5 Phyrexian Horror, Infect,
// "{G}: Target creature blocks this creature this turn if able." Scryfall
// rulings URI
// https://api.scryfall.com/cards/b678bd68-e866-4081-95f9-2bd93a84d400/rulings
// returned ten WotC rulings dated 2011-01-01. The relevant rulings say the
// ability may be activated multiple times, does not itself require attacking,
// and has no effect when its target cannot block the source (including tapped
// creatures and creatures not controlled by that combat's defending player).
// Official Wizards Comprehensive Rules effective 2026-11-06,
// https://magic.wizards.com/en/rules (TXT:
// https://media.wizards.com/2026/downloads/MagicCompRules%2020261106.txt),
// read 115.1c, 601.2c/f-h, 602.2a-b, 608.2b, 509.1a-c/g, 611.2a, 514.2,
// 702.90a-c, and 120.3d. The target and {G} cost are selected/paid on
// activation; the resulting this-turn requirement applies only when it can
// legally block, and this source's creature damage places -1/-1 counters.
func TestTangleAnglerMustBlockActivation(t *testing.T) {
	g := game.NewGame([game.NumPlayers]game.PlayerConfig{})
	engine := NewEngine(nil)
	source := castDirectedMustBlockCard(t, g, engine, "Tangle Angler", mana.C, mana.C, mana.C, mana.G)
	blocker := addCombatPermanent(g, game.Player2, vanillaCreature("Angler target", 2, 2))
	if !hasKeyword(g, source, game.Infect) {
		t.Fatal("Tangle Angler did not have its printed infect ability")
	}
	life := g.Players[game.Player2].Life

	activateDirectedMustBlockAbility(t, g, engine, source, blocker, 0, mana.G)
	after := resolveDirectedMustBlockCombat(t, g, engine, source, blocker)
	if after.Players[game.Player2].Life != life {
		t.Fatalf("defender life = %d, want %d after Tangle Angler was blocked", after.Players[game.Player2].Life, life)
	}
	targetAfter, alive := permanentByObjectID(after, blocker.ObjectID)
	if !alive || targetAfter.Counters.Get(counter.MinusOneMinusOne) != 1 {
		t.Fatalf("directed blocker after infect combat damage = %+v, alive = %v, want one -1/-1 counter", targetAfter, alive)
	}
}

// Source review: pinned Oracle corpus SHA-256
// 6da9ced0e19bd384771ab8f14051cc45a8dc90302082b875fa6e039d2399a1b4,
// Matsu-Tribe Decoy Oracle 90d8020c-a3e4-4dee-9abf-25d80406b8ab, printing
// 14bf9bec-9a5d-48a6-941b-95e1633b9484: {2}{G} 1/3 Snake Warrior,
// "{2}{G}: Target creature blocks this creature this turn if able." and
// "Whenever this creature deals combat damage to a creature, tap that creature
// and it doesn't untap during its controller's next untap step." Scryfall
// rulings URI
// https://api.scryfall.com/cards/14bf9bec-9a5d-48a6-941b-95e1633b9484/rulings
// returned an empty list on 2026-12-26. Official Wizards Comprehensive Rules
// effective 2026-11-06, https://magic.wizards.com/en/rules (TXT:
// https://media.wizards.com/2026/downloads/MagicCompRules%2020261106.txt),
// read 115.1c, 601.2c/f-h, 602.2a-b, 603.1-2c, 608.2b, 509.1a-c/g, 611.2a,
// 502.3, and 701.26a-b. These require the activated target/cost, a trigger
// only when this source deals combat damage to a creature, tapping that
// damaged creature, and skipping that object's next untap step.
func TestMatsuTribeDecoyMustBlockAndTapTrigger(t *testing.T) {
	g := game.NewGame([game.NumPlayers]game.PlayerConfig{})
	engine := NewEngine(nil)
	source := castDirectedMustBlockCard(t, g, engine, "Matsu-Tribe Decoy", mana.C, mana.C, mana.G)
	blocker := addCombatPermanent(g, game.Player2, vanillaCreature("Decoy target", 2, 2))

	activateDirectedMustBlockAbility(t, g, engine, source, blocker, 0, mana.C, mana.C, mana.G)
	after := resolveDirectedMustBlockCombat(t, g, engine, source, blocker)
	targetAfter, alive := permanentByObjectID(after, blocker.ObjectID)
	if !alive || !targetAfter.Tapped || !targetAfter.SkipsNextUntap {
		t.Fatalf("combat-damaged blocker = %+v, alive = %v, want tapped and to skip its controller's next untap", targetAfter, alive)
	}
}

// Source review: pinned Oracle corpus SHA-256
// 6da9ced0e19bd384771ab8f14051cc45a8dc90302082b875fa6e039d2399a1b4,
// Burning-Tree Bloodscale Oracle a9be4be0-71fe-41d9-8f30-351385753fc9,
// printing c6492648-8115-41ff-a184-08efebae28b1: {2}{R}{G} 2/2 Lizard
// Berserker; Bloodthirst 1; "{2}{R}: Target creature can't block this
// creature this turn."; "{2}{G}: Target creature blocks this creature this
// turn if able." Scryfall rulings URI
// https://api.scryfall.com/cards/c6492648-8115-41ff-a184-08efebae28b1/rulings
// returned one WotC ruling dated 2006-02-01: if both abilities target the same
// creature, it can't block Bloodscale. Official Wizards Comprehensive Rules
// effective 2026-11-06, https://magic.wizards.com/en/rules (TXT:
// https://media.wizards.com/2026/downloads/MagicCompRules%2020261106.txt),
// read 115.1c, 601.2c/f-h, 602.2a-b, 608.2b, 509.1a-c/g, 611.2a, 514.2, and
// 702.54a. Bloodthirst adds its counter only when an opponent was dealt damage
// this turn; otherwise the two targeted abilities' costs/effects apply, and a
// blocking restriction prevents the directed requirement from being obeyed.
func TestBurningTreeBloodscaleBothActivations(t *testing.T) {
	g := game.NewGame([game.NumPlayers]game.PlayerConfig{})
	emitEvent(g, game.Event{
		Kind:            game.EventDamageDealt,
		Controller:      game.Player1,
		Player:          game.Player2,
		Amount:          1,
		DamageRecipient: game.DamageRecipientPlayer,
	})
	engine := NewEngine(nil)
	source := castDirectedMustBlockCard(
		t, g, engine, "Burning-Tree Bloodscale", mana.C, mana.C, mana.R, mana.G,
	)
	if got := source.Counters.Get(counter.PlusOnePlusOne); got != 1 {
		t.Fatalf("Bloodthirst counters = %d, want 1 after opponent damage this turn", got)
	}
	blocker := addCombatPermanent(g, game.Player2, vanillaCreature("Bloodscale target", 2, 2))
	life := g.Players[game.Player2].Life

	activateDirectedMustBlockAbility(t, g, engine, source, blocker, 0, mana.C, mana.C, mana.R)
	activateDirectedMustBlockAbility(t, g, engine, source, blocker, 1, mana.C, mana.C, mana.G)
	if canBlockAttacker(g, blocker, source) {
		t.Fatal("the same target could block Bloodscale despite the two abilities and their printed ruling")
	}

	g.Turn.ActivePlayer, g.Turn.PriorityPlayer = game.Player1, game.Player1
	g.Turn.Phase, g.Turn.Step = game.PhaseCombat, game.StepDeclareAttackers
	g.Combat = &game.CombatState{}
	after, ok := engine.Simulator().ResolveCombatWithAttackers(
		g, game.Player1, attackPlayer2(source), simPassPolicies(),
	)
	if !ok {
		t.Fatal("Bloodscale combat was rejected")
	}
	if len(blockEvents(after.Events, game.EventBlockerDeclared)) != 0 {
		t.Fatalf("the prohibited target blocked Bloodscale; events = %+v", after.Events)
	}
	if got, want := after.Players[game.Player2].Life, life-3; got != want {
		t.Fatalf("defender life = %d, want %d after unblocked 3-power Bloodscale", got, want)
	}
}
