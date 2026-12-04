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

const dragonScalesTestOracleID = "04628d92-bd5e-4aff-830d-7b302bd6459e"

// Source review: pinned Oracle corpus SHA-256
// 6da9ced0e19bd384771ab8f14051cc45a8dc90302082b875fa6e039d2399a1b4,
// Dragon Scales Oracle ID 04628d92-bd5e-4aff-830d-7b302bd6459e, revision
// 8e78b364-015d-4074-ad9e-55c973ce2f4b: "{1}{W}; Enchant creature;
// Enchanted creature gets +1/+2 and has vigilance; When a creature with mana
// value 6 or greater enters, you may return this card from your graveyard to
// the battlefield attached to that creature." Rulings URI
// https://api.scryfall.com/cards/8e78b364-015d-4074-ad9e-55c973ce2f4b/rulings
// returned an empty list (data: []) on 2026-12-03. Official CR effective
// 2026-11-06, https://media.wizards.com/2026/downloads/MagicCompRules%2020261106.txt,
// read 113.6m (graveyard function for an effect moving the Aura out of that
// zone), 202.3 (mana value), 303.4a-b/f-g/i-j (Aura spell target and legal
// attachment on entry), 601.2c/f/h (target announcement and cost payment),
// 603.2-3/5/10 (triggering, stacking and resolution-time may choice),
// 608.3b-c (Aura spell resolution), 611.3a-b and 613.1f-g (continuous effects
// and layers), 701.3a-b (attach), 702.5a-b (enchant), and 702.20a-b
// (vigilance). Dragon Scales targets a creature when cast, grants +1/+2 and
// vigilance while attached, and has a graveyard trigger for a creature
// entering with mana value at least six that may return it attached to that
// exact entrant.
func TestDragonScalesReturnsFromGraveyardToEnteredCreature(t *testing.T) {
	registry := cards.NewDefaultRegistry()
	def, err := registry.LookupOracleID(dragonScalesTestOracleID)
	if err != nil {
		t.Fatal(err)
	}
	if def.Name != "Dragon Scales" {
		t.Fatalf("Oracle ID lookup returned %q, want Dragon Scales", def.Name)
	}
	engine := NewEngineWithPrograms(nil, registry.Programs())
	g := game.NewGame([game.NumPlayers]game.PlayerConfig{})

	auraID := addCardToHand(g, game.Player1, def)
	host := addCombatPermanent(g, game.Player1, &game.CardDef{CardFace: game.CardFace{
		Name:      "Dragon Scales target",
		Types:     []types.Card{types.Creature},
		Power:     opt.Val(game.PT{Value: 2}),
		Toughness: opt.Val(game.PT{Value: 2}),
	}})
	g.Players[game.Player1].ManaPool.Add(mana.W, 1)
	g.Players[game.Player1].ManaPool.Add(mana.C, 1)
	setMainPhasePriority(g, game.Player1)

	if !engine.applyAction(g, game.Player1, action.CastSpell(
		auraID, []game.Target{game.PermanentTarget(host.ObjectID)}, 0, nil,
	)) {
		t.Fatal("Dragon Scales could not be cast targeting a creature")
	}
	if g.Players[game.Player1].ManaPool.Amount(mana.W) != 0 ||
		g.Players[game.Player1].ManaPool.Amount(mana.C) != 0 {
		t.Fatal("Dragon Scales did not pay {1}{W}")
	}
	engine.resolveTopOfStack(g, &TurnLog{})
	aura, ok := findPermanentByCardID(g, auraID)
	if !ok || !aura.AttachedTo.Exists || aura.AttachedTo.Val != host.ObjectID {
		t.Fatalf("Dragon Scales did not resolve attached to its target: %+v", aura)
	}
	if effectivePower(g, host) != 3 {
		t.Fatalf("enchanted creature power = %d, want 3", effectivePower(g, host))
	}
	if toughness, ok := effectiveToughness(g, host); !ok || toughness != 4 {
		t.Fatalf("enchanted creature toughness = %d, want 4", toughness)
	}
	if !hasKeyword(g, host, game.Vigilance) {
		t.Fatal("Dragon Scales did not grant vigilance")
	}
	if !movePermanentToZone(g, aura, zone.Graveyard) {
		t.Fatal("could not move Dragon Scales to its graveyard")
	}

	sixDrop := &game.CardDef{CardFace: game.CardFace{
		Name:      "Dragon Scales six-mana-value creature",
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

	policy := &dragonScalesMayPolicy{}
	agents := simPassPolicies()
	agents[game.Player1] = policy
	log := &TurnLog{}
	if !engine.putTriggeredAbilitiesOnStackWithChoices(g, agents, log) || g.Stack.Size() != 1 {
		t.Fatal("Dragon Scales did not trigger from the graveyard")
	}
	trigger, ok := g.Stack.Peek()
	if !ok || len(trigger.Targets) != 0 || len(policy.requests) != 0 {
		t.Fatal("Dragon Scales trigger targeted the entrant or asked its may choice before resolution")
	}
	engine.resolveTopOfStackWithChoices(g, agents, log)
	returned, ok := findPermanentByCardID(g, auraID)
	if !ok || returned.ObjectID == aura.ObjectID {
		t.Fatal("Dragon Scales did not return as a new battlefield object")
	}
	if returned.Controller != game.Player1 || !returned.AttachedTo.Exists ||
		returned.AttachedTo.Val != entrant.ObjectID {
		t.Fatalf("Dragon Scales did not return attached to the entering creature: %+v", returned)
	}
	if effectivePower(g, entrant) != 5 {
		t.Fatalf("returned Dragon Scales power = %d, want 5", effectivePower(g, entrant))
	}
	if toughness, ok := effectiveToughness(g, entrant); !ok || toughness != 6 {
		t.Fatalf("returned Dragon Scales toughness = %d, want 6", toughness)
	}
	if !hasKeyword(g, entrant, game.Vigilance) {
		t.Fatal("returned Dragon Scales did not grant vigilance")
	}
	if g.Players[game.Player1].Graveyard.Contains(auraID) {
		t.Fatal("Dragon Scales remained in the graveyard after its return")
	}
	if len(policy.requests) != 1 ||
		policy.requests[0].Kind != game.ChoiceMay ||
		policy.requests[0].Player != game.Player1 {
		t.Fatalf("Dragon Scales return choices = %+v, want one may choice for its controller", policy.requests)
	}
}

type dragonScalesMayPolicy struct {
	simPassPolicy
	requests []game.ChoiceRequest
}

func (p *dragonScalesMayPolicy) ChooseChoice(_ PlayerObservation, request game.ChoiceRequest) []int {
	p.requests = append(p.requests, request)
	return []int{1}
}
