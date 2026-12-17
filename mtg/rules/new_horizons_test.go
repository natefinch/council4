package rules

import (
	"slices"
	"testing"

	"github.com/natefinch/council4/mtg/game"
	"github.com/natefinch/council4/mtg/game/action"
	"github.com/natefinch/council4/mtg/game/counter"
	"github.com/natefinch/council4/mtg/game/mana"
	"github.com/natefinch/council4/opt"
)

// Source review: New Horizons Oracle 8834d3c9-cdb5-423b-bc78-94a94add5e74,
// pinned printing 86b3923c-c35c-4eb2-9dd3-b15c13778ecf (Foundations #557) in
// corpus 6da9ced0e19bd384771ab8f14051cc45a8dc90302082b875fa6e039d2399a1b4.
// Current Scryfall card data at
// https://api.scryfall.com/cards/86b3923c-c35c-4eb2-9dd3-b15c13778ecf matched
// the pinned {2}{G} Enchantment — Aura and complete Oracle text. Its rulings
// endpoint https://api.scryfall.com/cards/86b3923c-c35c-4eb2-9dd3-b15c13778ecf/rulings
// returned two WotC rulings dated 2019-05-03. Oracle: “Enchant land / When this
// Aura enters, put a +1/+1 counter on target creature you control. / Enchanted
// land has ‘{T}: Add two mana of any one color.’” The rulings are: “You can cast
// New Horizons even if you control no creatures”; “If the land this Aura would
// enchant is an illegal target by the time New Horizons resolves, the entire
// spell doesn't resolve. It won't enter the battlefield, so its ability won't
// trigger.” Raw responses retrieved 2026-12-16 are retained in
// .cardwork/sources/86b3923c-c35c-4eb2-9dd3-b15c13778ecf*.json.
// Official Magic Comprehensive Rules effective 2026-11-06, confirmed at
// https://magic.wizards.com/en/rules and read from
// https://media.wizards.com/2026/downloads/MagicCompRules%2020261106.txt,
// retained at .cardwork/sources/MagicCompRules-20261106.txt: 601.2c/f-h,
// 115.1b, 303.4, and 702.5 (the Aura spell targets a land and pays {2}{G});
// 603.6a, 115.1d, and 603.3d (the entry trigger chooses its creature target
// when put on the stack and is not put there if no legal target exists);
// 608.2b-c and 122.1a (recheck target legality on resolution and add the +1/+1
// counter); 303.4e, 611.3, and 613.1f (the enchanted land's controller
// activates the ability continuously granted in layer 6); 605.1a, 605.3a-b,
// and 106.3-4 (the targetless tap ability adds the one chosen color twice and
// resolves immediately).
func TestNewHorizonsCastsEnchantsLandCountersCreatureAndGrantsMana(t *testing.T) {
	g, engine, registry := lifetimeGame(t)
	forest := addCombatPermanent(g, game.Player1, landSetCard(t, registry, "Forest"))
	opponentCreature := addCombatPermanent(g, game.Player2, landSetCard(t, registry, "Llanowar Elves"))
	creature := addCombatPermanent(g, game.Player1, landSetCard(t, registry, "Llanowar Elves"))

	card := lifetimeDefinition(t, registry, "8834d3c9-cdb5-423b-bc78-94a94add5e74")
	cardID := addCardToHand(g, game.Player1, card)
	g.Players[game.Player1].ManaPool.Add(mana.C, 2)
	g.Players[game.Player1].ManaPool.Add(mana.G, 1)
	if !engine.applyAction(g, game.Player1, action.CastSpell(
		cardID, []game.Target{game.PermanentTarget(forest.ObjectID)}, 0, nil,
	)) {
		t.Fatal("New Horizons could not be cast targeting Forest for {2}{G}")
	}
	engine.resolveTopOfStack(g, &TurnLog{})

	aura := permanentByCardID(g, cardID)
	if aura == nil || aura.AttachedTo != opt.Val(forest.ObjectID) {
		t.Fatalf("New Horizons attached to %v, want Forest %v", aura, forest.ObjectID)
	}
	if !g.Players[game.Player1].ManaPool.IsEmpty() {
		t.Fatalf("mana pool after paying New Horizons cost = %v, want empty", g.Players[game.Player1].ManaPool.Units())
	}

	target := game.PermanentTarget(creature.ObjectID)
	targetAgent := &newHorizonsTargetAgent{t: t, target: target}
	triggerAgents := [game.NumPlayers]PlayerAgent{game.Player1: targetAgent}
	if !engine.putTriggeredAbilitiesOnStackWithChoices(g, triggerAgents, &TurnLog{}) {
		t.Fatal("New Horizons did not put its enters-the-battlefield trigger on the stack")
	}
	engine.resolveTopOfStack(g, &TurnLog{})
	if got := creature.Counters.Get(counter.PlusOnePlusOne); got != 1 {
		t.Fatalf("chosen creature has %d +1/+1 counters, want 1", got)
	}
	if got := opponentCreature.Counters.Get(counter.PlusOnePlusOne); got != 0 {
		t.Fatalf("opponent's creature has %d +1/+1 counters, want 0", got)
	}

	abilityIndex := -1
	for index, ability := range permanentEffectiveAbilitiesView(g, forest) {
		granted, ok := ability.(*game.ManaAbility)
		if !ok {
			continue
		}
		colors, amount, ok := game.ManaAbilityChoiceOutput(granted)
		if ok && granted.Text == "{T}: Add two mana of any one color." && amount == 2 && len(colors) == 5 {
			abilityIndex = index
			break
		}
	}
	if abilityIndex < 0 {
		t.Fatal("New Horizons did not grant its enchanted land a two-mana any-one-color ability")
	}

	activate := action.ActivateAbility(forest.ObjectID, abilityIndex, nil, 0)
	manaAgent := &choiceOnlyAgent{choices: [][]int{{1}}}
	manaAgents := [game.NumPlayers]PlayerAgent{game.Player1: manaAgent}
	if !engine.applyActionWithChoices(g, game.Player1, activate, manaAgents, &TurnLog{}) {
		t.Fatal("could not activate New Horizons' granted mana ability")
	}
	pool := &g.Players[game.Player1].ManaPool
	if !forest.Tapped || pool.Total() != 2 || pool.Amount(mana.U) != 2 {
		t.Fatalf("enchanted Forest tapped = %v, mana = %v, want tapped and exactly {U}{U}", forest.Tapped, pool.Units())
	}
}

type newHorizonsTargetAgent struct {
	t      *testing.T
	target game.Target
}

func (*newHorizonsTargetAgent) ChooseAction(PlayerObservation, []action.Action) action.Action {
	return action.Pass()
}

func (a *newHorizonsTargetAgent) ChooseChoice(_ PlayerObservation, request game.ChoiceRequest) []int {
	a.t.Helper()
	if request.Kind != game.ChoiceTarget {
		return request.DefaultSelection
	}
	if len(request.Options) != 1 || !slices.Equal(request.Options[0].Targets, []game.Target{a.target}) {
		a.t.Fatalf("New Horizons offered targets %v, want only its controller's creature %v", request.Options, a.target)
	}
	return chooseAuthoredTargets(a.t, request, a.target)
}
