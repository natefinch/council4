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

const dragonShadowTestOracleID = "c9708a12-96b5-43c1-ac2d-d6dc6b03beb7"

// Source review: pinned Oracle corpus SHA-256
// 6da9ced0e19bd384771ab8f14051cc45a8dc90302082b875fa6e039d2399a1b4,
// Dragon Shadow Oracle ID c9708a12-96b5-43c1-ac2d-d6dc6b03beb7, revision
// 0ec35e03-022b-417c-9987-7379cf3956f9: "{1}{B}; Enchant creature;
// Enchanted creature gets +1/+0 and has fear (It can't be blocked except by
// artifact creatures and/or black creatures.); When a creature with mana
// value 6 or greater enters, you may return this card from your graveyard to
// the battlefield attached to that creature." Rulings URL
// https://api.scryfall.com/cards/0ec35e03-022b-417c-9987-7379cf3956f9/rulings
// returned an empty list (data: []) on 2026-12-03. Official Comprehensive
// Rules effective 2026-11-06, verified from the official document at
// https://media.wizards.com/2026/downloads/MagicCompRules%2020261106.txt,
// read 113.6m (graveyard function for an ability moving its source out of that
// zone), 202.3 (mana value), 303.4a-b/f-g/i-j (Aura spell targeting, entry
// attachment and illegal attachment), 601.2c/f/h (target announcement and
// payment), 603.2-3/5-6/10 (trigger capture, stack placement, resolution-time
// may choice and zone-change triggers), 608.3b-c (Aura spell resolution),
// 611.3a-b and 613.1f-g (attached continuous effects and layers), 701.3a-b
// (attachment), 702.5a-b (enchant), and 702.36a-b (fear). Dragon Shadow's Aura
// spell targets a creature and grants it +1/+0 and fear while attached. Its
// graveyard trigger sees a creature with mana value at least six enter and may
// return Dragon Shadow attached to that exact entrant.
func TestDragonShadowReturnsFromGraveyardToEnteredCreature(t *testing.T) {
	registry := cards.NewDefaultRegistry()
	def, err := registry.LookupOracleID(dragonShadowTestOracleID)
	if err != nil {
		t.Fatal(err)
	}
	if def.Name != "Dragon Shadow" {
		t.Fatalf("Oracle ID lookup returned %q, want Dragon Shadow", def.Name)
	}
	engine := NewEngineWithPrograms(nil, registry.Programs())
	g := game.NewGame([game.NumPlayers]game.PlayerConfig{})

	auraID := addCardToHand(g, game.Player1, def)
	host := addCombatPermanent(g, game.Player1, &game.CardDef{CardFace: game.CardFace{
		Name:      "Dragon Shadow target",
		Types:     []types.Card{types.Creature},
		Power:     opt.Val(game.PT{Value: 2}),
		Toughness: opt.Val(game.PT{Value: 2}),
	}})
	g.Players[game.Player1].ManaPool.Add(mana.B, 1)
	g.Players[game.Player1].ManaPool.Add(mana.C, 1)
	setMainPhasePriority(g, game.Player1)

	if !engine.applyAction(g, game.Player1, action.CastSpell(
		auraID, []game.Target{game.PermanentTarget(host.ObjectID)}, 0, nil,
	)) {
		t.Fatal("Dragon Shadow could not be cast targeting a creature")
	}
	if g.Players[game.Player1].ManaPool.Amount(mana.B) != 0 ||
		g.Players[game.Player1].ManaPool.Amount(mana.C) != 0 {
		t.Fatal("Dragon Shadow did not pay {1}{B}")
	}
	engine.resolveTopOfStack(g, &TurnLog{})
	aura, ok := findPermanentByCardID(g, auraID)
	if !ok || !aura.AttachedTo.Exists || aura.AttachedTo.Val != host.ObjectID {
		t.Fatalf("Dragon Shadow did not resolve attached to its target: %+v", aura)
	}
	if effectivePower(g, host) != 3 {
		t.Fatalf("enchanted creature power = %d, want 3", effectivePower(g, host))
	}
	if toughness, ok := effectiveToughness(g, host); !ok || toughness != 2 {
		t.Fatalf("enchanted creature toughness = %d, want 2", toughness)
	}
	if !hasKeyword(g, host, game.Fear) {
		t.Fatal("Dragon Shadow did not grant fear")
	}
	if !movePermanentToZone(g, aura, zone.Graveyard) {
		t.Fatal("could not move Dragon Shadow to its graveyard")
	}

	sixDrop := &game.CardDef{CardFace: game.CardFace{
		Name:      "Dragon Shadow six-mana-value creature",
		ManaCost:  opt.Val(cost.Mana{cost.O(6)}),
		Types:     []types.Card{types.Creature},
		Power:     opt.Val(game.PT{Value: 4}),
		Toughness: opt.Val(game.PT{Value: 4}),
	}}
	sixDropID := addCardToHand(g, game.Player1, sixDrop)
	g.Players[game.Player1].ManaPool.Add(mana.C, 6)
	setMainPhasePriority(g, game.Player1)
	if !engine.applyAction(g, game.Player1, action.CastSpell(sixDropID, nil, 0, nil)) {
		t.Fatal("could not cast the six-mana-value creature")
	}
	engine.resolveTopOfStack(g, &TurnLog{})
	entrant, ok := findPermanentByCardID(g, sixDropID)
	if !ok {
		t.Fatal("six-mana-value creature did not enter the battlefield")
	}

	policy := &dragonShadowMayPolicy{}
	agents := simPassPolicies()
	agents[game.Player1] = policy
	log := &TurnLog{}
	if !engine.putTriggeredAbilitiesOnStackWithChoices(g, agents, log) || g.Stack.Size() != 1 {
		t.Fatal("Dragon Shadow did not trigger from the graveyard")
	}
	engine.resolveTopOfStackWithChoices(g, agents, log)
	returned, ok := findPermanentByCardID(g, auraID)
	if !ok || returned.Controller != game.Player1 || !returned.AttachedTo.Exists ||
		returned.AttachedTo.Val != entrant.ObjectID {
		t.Fatalf("Dragon Shadow did not return attached to the entering creature: %+v", returned)
	}
	if effectivePower(g, entrant) != 5 {
		t.Fatalf("returned Dragon Shadow power bonus produced %d, want 5 power", effectivePower(g, entrant))
	}
	if toughness, ok := effectiveToughness(g, entrant); !ok || toughness != 4 {
		t.Fatalf("returned Dragon Shadow toughness = %d, want 4", toughness)
	}
	if !hasKeyword(g, entrant, game.Fear) {
		t.Fatal("returned Dragon Shadow did not grant fear")
	}
	if g.Players[game.Player1].Graveyard.Contains(auraID) {
		t.Fatal("Dragon Shadow remained in the graveyard after its return")
	}
	if len(policy.requests) != 1 || policy.requests[0].Kind != game.ChoiceMay ||
		policy.requests[0].Player != game.Player1 {
		t.Fatalf("Dragon Shadow return choices = %+v, want one may choice for its controller", policy.requests)
	}
}

type dragonShadowMayPolicy struct {
	simPassPolicy
	requests []game.ChoiceRequest
}

func (p *dragonShadowMayPolicy) ChooseChoice(_ PlayerObservation, request game.ChoiceRequest) []int {
	p.requests = append(p.requests, request)
	return []int{1}
}
