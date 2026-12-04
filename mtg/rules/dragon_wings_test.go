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

const dragonWingsTestOracleID = "85271333-af96-447a-8a16-9fadf0eaedb2"

// Source review: pinned Oracle corpus SHA-256
// 6da9ced0e19bd384771ab8f14051cc45a8dc90302082b875fa6e039d2399a1b4,
// Dragon Wings Oracle ID 85271333-af96-447a-8a16-9fadf0eaedb2, revision
// 7674ab4d-9bc0-45c3-88e1-3fd2c947cfaa: "{1}{U}; Enchant creature;
// Enchanted creature has flying; Cycling {1}{U} ({1}{U}, Discard this card:
// Draw a card.); When a creature with mana value 6 or greater enters, you may
// return this card from your graveyard to the battlefield attached to that
// creature." The current Scryfall card endpoint returned this same Oracle text
// on 2026-12-03. Rulings URI
// https://api.scryfall.com/cards/7674ab4d-9bc0-45c3-88e1-3fd2c947cfaa/rulings
// returned one WotC ruling (2008-10-01): cycling is an activated ability, so
// effects applying to activated abilities apply to it, while effects applying
// to spells do not. Official Comprehensive Rules effective 2026-11-06,
// https://media.wizards.com/2026/downloads/MagicCompRules%2020261106.txt,
// read 113.6m (graveyard function for an effect moving the Aura out of that
// zone), 202.3 (mana value), 303.4a-b/i (Aura spell targets and legality when
// entering attached), 601.2c/f/h and 602.2b (target announcement, cost payment
// and activation), 603.2-3/5/6 (trigger capture, stack and resolution-time may
// choice), 608.3b-c (Aura spell resolution), 611.3a-b and 613.1f (continuous
// effect and flying layer), 701.3a-b (attach), 702.5a-b (enchant), 702.9a-b
// (flying), and 702.29a-b (cycling). Dragon Wings targets a creature when
// cast, grants that creature flying while attached, cycles for {1}{U} to draw
// a card, and has a graveyard trigger for a creature entering with mana value
// at least six that may return it attached to that exact entrant.
func TestDragonWingsReturnsFromGraveyardToEnteredCreature(t *testing.T) {
	registry := cards.NewDefaultRegistry()
	def, err := registry.LookupOracleID(dragonWingsTestOracleID)
	if err != nil {
		t.Fatal(err)
	}
	if def.Name != "Dragon Wings" {
		t.Fatalf("Oracle ID lookup returned %q, want Dragon Wings", def.Name)
	}
	engine := NewEngineWithPrograms(nil, registry.Programs())
	g := game.NewGame([game.NumPlayers]game.PlayerConfig{})

	auraID := addCardToHand(g, game.Player1, def)
	host := addCombatPermanent(g, game.Player1, &game.CardDef{CardFace: game.CardFace{
		Name:      "Dragon Wings target",
		Types:     []types.Card{types.Creature},
		Power:     opt.Val(game.PT{Value: 2}),
		Toughness: opt.Val(game.PT{Value: 2}),
	}})
	g.Players[game.Player1].ManaPool.Add(mana.U, 1)
	g.Players[game.Player1].ManaPool.Add(mana.C, 1)
	setMainPhasePriority(g, game.Player1)

	if !engine.applyAction(g, game.Player1, action.CastSpell(
		auraID, []game.Target{game.PermanentTarget(host.ObjectID)}, 0, nil,
	)) {
		t.Fatal("Dragon Wings could not be cast targeting a creature")
	}
	if g.Players[game.Player1].ManaPool.Amount(mana.U) != 0 ||
		g.Players[game.Player1].ManaPool.Amount(mana.C) != 0 {
		t.Fatal("Dragon Wings did not pay {1}{U}")
	}
	engine.resolveTopOfStack(g, &TurnLog{})
	aura, ok := findPermanentByCardID(g, auraID)
	if !ok || !aura.AttachedTo.Exists || aura.AttachedTo.Val != host.ObjectID {
		t.Fatalf("Dragon Wings did not resolve attached to its target: %+v", aura)
	}
	if !hasKeyword(g, host, game.Flying) {
		t.Fatal("Dragon Wings did not grant flying")
	}
	if !movePermanentToZone(g, aura, zone.Graveyard) {
		t.Fatal("could not move Dragon Wings to its graveyard")
	}

	entrant := castDragonWingsSixDrop(t, g, engine)
	policy := &dragonWingsMayPolicy{}
	agents := simPassPolicies()
	agents[game.Player1] = policy
	log := &TurnLog{}
	if !engine.putTriggeredAbilitiesOnStackWithChoices(g, agents, log) || g.Stack.Size() != 1 {
		t.Fatal("Dragon Wings did not trigger from the graveyard")
	}
	trigger, ok := g.Stack.Peek()
	if !ok || len(trigger.Targets) != 0 || len(policy.requests) != 0 {
		t.Fatal("Dragon Wings return trigger targeted the entrant or asked its may choice before resolution")
	}
	engine.resolveTopOfStackWithChoices(g, agents, log)

	returned, ok := findPermanentByCardID(g, auraID)
	if !ok || returned.ObjectID == aura.ObjectID {
		t.Fatal("Dragon Wings did not return as a new battlefield object")
	}
	if returned.Controller != game.Player1 || !returned.AttachedTo.Exists ||
		returned.AttachedTo.Val != entrant.ObjectID {
		t.Fatalf("Dragon Wings did not return attached to the entering creature: %+v", returned)
	}
	if !hasKeyword(g, entrant, game.Flying) {
		t.Fatal("returned Dragon Wings did not grant flying")
	}
	if g.Players[game.Player1].Graveyard.Contains(auraID) {
		t.Fatal("Dragon Wings remained in the graveyard after its return")
	}
	if len(policy.requests) != 1 ||
		policy.requests[0].Kind != game.ChoiceMay ||
		policy.requests[0].Player != game.Player1 {
		t.Fatalf("Dragon Wings return choices = %+v, want one may choice for its controller", policy.requests)
	}
}

func TestDragonWingsCyclesAndReturnsFromGraveyard(t *testing.T) {
	registry := cards.NewDefaultRegistry()
	def, err := registry.LookupOracleID(dragonWingsTestOracleID)
	if err != nil {
		t.Fatal(err)
	}
	engine := NewEngineWithPrograms(nil, registry.Programs())
	g := game.NewGame([game.NumPlayers]game.PlayerConfig{})
	auraID := addCardToHand(g, game.Player1, def)
	drawnID := addCardToLibrary(g, game.Player1, &game.CardDef{CardFace: game.CardFace{Name: "Dragon Wings draw"}})
	g.Players[game.Player1].ManaPool.Add(mana.U, 1)
	g.Players[game.Player1].ManaPool.Add(mana.C, 1)
	setMainPhasePriority(g, game.Player1)

	if !engine.applyAction(g, game.Player1, action.ActivateAbility(auraID, 0, nil, 0)) {
		t.Fatal("Dragon Wings cycling was not legal with {1}{U} available")
	}
	if !g.Players[game.Player1].Graveyard.Contains(auraID) {
		t.Fatal("cycling did not discard Dragon Wings to its owner's graveyard")
	}
	if g.Players[game.Player1].ManaPool.Amount(mana.U) != 0 ||
		g.Players[game.Player1].ManaPool.Amount(mana.C) != 0 {
		t.Fatal("cycling did not pay {1}{U}")
	}
	engine.resolveTopOfStack(g, &TurnLog{})
	if !g.Players[game.Player1].Hand.Contains(drawnID) {
		t.Fatal("cycling did not draw a card")
	}

	entrant := castDragonWingsSixDrop(t, g, engine)
	policy := &dragonWingsMayPolicy{}
	agents := simPassPolicies()
	agents[game.Player1] = policy
	log := &TurnLog{}
	if !engine.putTriggeredAbilitiesOnStackWithChoices(g, agents, log) || g.Stack.Size() != 1 {
		t.Fatal("cycled Dragon Wings did not trigger from the graveyard")
	}
	engine.resolveTopOfStackWithChoices(g, agents, log)
	returned, ok := findPermanentByCardID(g, auraID)
	if !ok || !returned.AttachedTo.Exists || returned.AttachedTo.Val != entrant.ObjectID {
		t.Fatalf("cycled Dragon Wings did not return attached to the entering creature: %+v", returned)
	}
	if !hasKeyword(g, entrant, game.Flying) {
		t.Fatal("returned Dragon Wings did not grant flying")
	}
	if len(policy.requests) != 1 || policy.requests[0].Kind != game.ChoiceMay {
		t.Fatalf("Dragon Wings return choices = %+v, want one may choice", policy.requests)
	}
}

func castDragonWingsSixDrop(t *testing.T, g *game.Game, engine *Engine) *game.Permanent {
	t.Helper()
	sixDrop := &game.CardDef{CardFace: game.CardFace{
		Name:      "Dragon Wings six-mana-value creature",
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
	return entrant
}

type dragonWingsMayPolicy struct {
	simPassPolicy
	requests []game.ChoiceRequest
}

func (p *dragonWingsMayPolicy) ChooseChoice(_ PlayerObservation, request game.ChoiceRequest) []int {
	p.requests = append(p.requests, request)
	return []int{1}
}
