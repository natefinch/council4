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

// Source review: pinned Oracle corpus SHA-256
// 6da9ced0e19bd384771ab8f14051cc45a8dc90302082b875fa6e039d2399a1b4,
// Dragon Fangs Oracle ID 0131d2ac-d677-45fd-9729-a5428139cb5b, revision
// 9754f52f-8937-4402-8956-2c18b520898a: "{1}{G}; Enchant creature;
// Enchanted creature gets +1/+1 and has trample; When a creature with mana
// value 6 or greater enters, you may return this card from your graveyard to
// the battlefield attached to that creature." Rulings URL
// https://api.scryfall.com/cards/9754f52f-8937-4402-8956-2c18b520898a/rulings
// returned an empty list (data: []) on 2026-12-03. Official CR effective
// 2026-11-06, https://media.wizards.com/2026/downloads/MagicCompRules%2020261106.txt,
// read 113.6m (graveyard function for an effect moving the Aura out of that
// zone), 202.3 (mana value), 303.4a-b/f-g/i-j (Aura target, attachment on
// entry and illegal-attachment handling), 601.2c/f/h (target announcement,
// total cost and payment), 603.2-3/5-6a-b/10 (trigger capture, stack and
// resolution-time may choice), 608.3b-c, 611.3a-b, 613.1f-g (Aura resolution
// and continuous effects), 701.3a-b (attach), 702.5a-b (enchant), and
// 702.19a-b (trample). Dragon Fangs targets a creature when cast, grants that
// creature +1/+1 and trample while attached, and has a graveyard trigger for a
// creature entering with mana value at least six that may return it attached
// to that exact entrant.
func TestDragonFangsReturnsFromGraveyardToEnteredCreature(t *testing.T) {
	registry := cards.NewDefaultRegistry()
	def, err := registry.LookupOracleID("0131d2ac-d677-45fd-9729-a5428139cb5b")
	if err != nil {
		t.Fatal(err)
	}
	engine := NewEngineWithPrograms(nil, registry.Programs())
	g := game.NewGame([game.NumPlayers]game.PlayerConfig{})

	auraID := addCardToHand(g, game.Player1, def)
	host := addCombatPermanent(g, game.Player1, &game.CardDef{CardFace: game.CardFace{
		Name:      "Dragon Fangs target",
		Types:     []types.Card{types.Creature},
		Power:     opt.Val(game.PT{Value: 2}),
		Toughness: opt.Val(game.PT{Value: 2}),
	}})
	g.Players[game.Player1].ManaPool.Add(mana.G, 1)
	g.Players[game.Player1].ManaPool.Add(mana.C, 1)
	setMainPhasePriority(g, game.Player1)

	if !engine.applyAction(g, game.Player1, action.CastSpell(
		auraID, []game.Target{game.PermanentTarget(host.ObjectID)}, 0, nil,
	)) {
		t.Fatal("Dragon Fangs could not be cast targeting a creature")
	}
	if g.Players[game.Player1].ManaPool.Amount(mana.G) != 0 ||
		g.Players[game.Player1].ManaPool.Amount(mana.C) != 0 {
		t.Fatal("Dragon Fangs did not pay {1}{G}")
	}
	engine.resolveTopOfStack(g, &TurnLog{})
	aura, ok := findPermanentByCardID(g, auraID)
	if !ok || !aura.AttachedTo.Exists || aura.AttachedTo.Val != host.ObjectID {
		t.Fatalf("Dragon Fangs did not resolve attached to its target: %+v", aura)
	}
	if effectivePower(g, host) != 3 {
		t.Fatalf("enchanted creature power = %d, want 3", effectivePower(g, host))
	}
	if toughness, ok := effectiveToughness(g, host); !ok || toughness != 3 {
		t.Fatalf("enchanted creature toughness = %d, want 3", toughness)
	}
	if !hasKeyword(g, host, game.Trample) {
		t.Fatal("Dragon Fangs did not grant trample")
	}
	if !movePermanentToZone(g, aura, zone.Graveyard) {
		t.Fatal("could not move Dragon Fangs to its graveyard")
	}

	sixDrop := &game.CardDef{CardFace: game.CardFace{
		Name:      "Dragon Fangs six-mana-value creature",
		ManaCost:  opt.Val(cost.Mana{cost.O(6)}),
		Types:     []types.Card{types.Creature},
		Power:     opt.Val(game.PT{Value: 4}),
		Toughness: opt.Val(game.PT{Value: 4}),
	}}
	sixDropID := addCardToHand(g, game.Player1, sixDrop)
	for range 6 {
		g.Players[game.Player1].ManaPool.Add(mana.C, 1)
	}
	setMainPhasePriority(g, game.Player1)
	if !engine.applyAction(g, game.Player1, action.CastSpell(sixDropID, nil, 0, nil)) {
		t.Fatal("could not cast the six-mana-value creature")
	}
	engine.resolveTopOfStack(g, &TurnLog{})
	entrant, ok := findPermanentByCardID(g, sixDropID)
	if !ok {
		t.Fatal("six-mana-value creature did not enter the battlefield")
	}

	policy := &dragonFangsMayPolicy{}
	agents := simPassPolicies()
	agents[game.Player1] = policy
	log := &TurnLog{}
	if !engine.putTriggeredAbilitiesOnStackWithChoices(g, agents, log) {
		t.Fatal("Dragon Fangs did not trigger from the graveyard")
	}
	if g.Stack.Size() != 1 {
		t.Fatalf("Dragon Fangs trigger stack size = %d, want 1", g.Stack.Size())
	}
	engine.resolveTopOfStackWithChoices(g, agents, log)
	returned, ok := findPermanentByCardID(g, auraID)
	if !ok || returned.ObjectID == aura.ObjectID {
		t.Fatal("Dragon Fangs did not return as a new battlefield object")
	}
	if returned.Controller != game.Player1 || !returned.AttachedTo.Exists || returned.AttachedTo.Val != entrant.ObjectID {
		t.Fatalf("Dragon Fangs did not return attached to the entering creature: %+v", returned)
	}
	if effectivePower(g, entrant) != 5 {
		t.Fatalf("returned Dragon Fangs power bonus produced %d, want 5 power", effectivePower(g, entrant))
	}
	if toughness, ok := effectiveToughness(g, entrant); !ok || toughness != 5 {
		t.Fatalf("returned Dragon Fangs toughness = %d, want 5", toughness)
	}
	if !hasKeyword(g, entrant, game.Trample) {
		t.Fatal("returned Dragon Fangs did not grant trample")
	}
	if g.Players[game.Player1].Graveyard.Contains(auraID) {
		t.Fatal("Dragon Fangs remained in the graveyard after its return")
	}
	if len(policy.requests) != 1 || policy.requests[0].Kind != game.ChoiceMay || policy.requests[0].Player != game.Player1 {
		t.Fatalf("Dragon Fangs return choices = %+v, want one may choice for its controller", policy.requests)
	}
}

type dragonFangsMayPolicy struct {
	simPassPolicy
	requests []game.ChoiceRequest
}

func (p *dragonFangsMayPolicy) ChooseChoice(_ PlayerObservation, request game.ChoiceRequest) []int {
	p.requests = append(p.requests, request)
	return []int{1}
}
