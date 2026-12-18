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

const dragonBreathTestOracleID = "3535daf2-7dce-4fda-92ce-ad2a1ee95197"

// Source review: pinned Oracle corpus SHA-256
// 6da9ced0e19bd384771ab8f14051cc45a8dc90302082b875fa6e039d2399a1b4,
// Dragon Breath Oracle ID 3535daf2-7dce-4fda-92ce-ad2a1ee95197, Battlebond
// printing 0900c3b6-cf56-4089-a1e3-c1f53edcf23a (#172): "{1}{R}; Enchant
// creature; Enchanted creature has haste; {R}: Enchanted creature gets +1/+0
// until end of turn; When a creature with mana value 6 or greater enters, you
// may return this card from your graveyard to the battlefield attached to that
// creature." Scryfall's current card endpoint
// https://api.scryfall.com/cards/0900c3b6-cf56-4089-a1e3-c1f53edcf23a returned
// the same Oracle text on 2026-12-18; its rulings URI
// https://api.scryfall.com/cards/0900c3b6-cf56-4089-a1e3-c1f53edcf23a/rulings
// returned an empty list (data: []). The official Comprehensive Rules effective
// 2026-11-06, https://media.wizards.com/2026/downloads/MagicCompRules%2020261106.txt,
// were read at 113.6m (graveyard function for an effect moving the Aura out of
// that zone), 202.3 (mana value), 303.4a-b/f-g/i-j (Aura targeting and entry
// attachment), 601.2c/f/h (Aura target announcement and cost payment), 602.2b
// (activation costs), 603.2-3/5-6 (trigger capture and stack placement),
// 603.5 (may choice on resolution), 608.3b-c (Aura spell resolution), 611.3a-b
// and 613.1f-g (attached static effects and layers), 701.3a-b (attachment),
// 702.5a-b (enchant), and 702.10a-b (haste). Dragon Breath must target a
// creature and pay {1}{R} as an Aura spell; while attached it grants haste,
// and its {R} activation gives that creature +1/+0 until end of turn. Its
// graveyard ability triggers for an entering creature with mana value at least
// six, offers its controller the choice on resolution, and returns Dragon
// Breath attached to that exact entrant without targeting it.
func TestDragonBreathFullOracleBehavior(t *testing.T) {
	registry := cards.NewDefaultRegistry()
	def, err := registry.LookupOracleID(dragonBreathTestOracleID)
	if err != nil {
		t.Fatal(err)
	}
	if def.Name != "Dragon Breath" {
		t.Fatalf("Oracle ID lookup returned %q, want Dragon Breath", def.Name)
	}
	engine := NewEngineWithPrograms(nil, registry.Programs())
	g := game.NewGame([game.NumPlayers]game.PlayerConfig{})

	auraID := addCardToHand(g, game.Player1, def)
	host := addCombatPermanent(g, game.Player1, &game.CardDef{CardFace: game.CardFace{
		Name:      "Dragon Breath target",
		Types:     []types.Card{types.Creature},
		Power:     opt.Val(game.PT{Value: 2}),
		Toughness: opt.Val(game.PT{Value: 2}),
	}})
	g.Players[game.Player1].ManaPool.Add(mana.C, 2)
	setMainPhasePriority(g, game.Player1)

	if engine.applyAction(g, game.Player1, action.CastSpell(
		auraID, []game.Target{game.PermanentTarget(host.ObjectID)}, 0, nil,
	)) {
		t.Fatal("Dragon Breath was cast without the required red mana")
	}
	g.Players[game.Player1].ManaPool.Add(mana.R, 1)
	if !engine.applyAction(g, game.Player1, action.CastSpell(
		auraID, []game.Target{game.PermanentTarget(host.ObjectID)}, 0, nil,
	)) {
		t.Fatal("Dragon Breath could not be cast targeting a creature")
	}
	red := g.Players[game.Player1].ManaPool.Amount(mana.R)
	colorless := g.Players[game.Player1].ManaPool.Amount(mana.C)
	if red != 0 || colorless != 1 {
		t.Fatal("Dragon Breath did not pay {1}{R}")
	}
	engine.resolveTopOfStack(g, &TurnLog{})
	aura, ok := findPermanentByCardID(g, auraID)
	if !ok || !aura.AttachedTo.Exists || aura.AttachedTo.Val != host.ObjectID {
		t.Fatalf("Dragon Breath did not resolve attached to its target: %+v", aura)
	}
	if !hasKeyword(g, host, game.Haste) {
		t.Fatal("Dragon Breath did not grant haste")
	}

	setMainPhasePriority(g, game.Player1)
	if engine.applyAction(g, game.Player1, action.ActivateAbility(aura.ObjectID, 0, nil, 0)) {
		t.Fatal("Dragon Breath's {R} pump ability was activated without red mana")
	}
	g.Players[game.Player1].ManaPool.Add(mana.R, 1)
	if !engine.applyAction(g, game.Player1, action.ActivateAbility(aura.ObjectID, 0, nil, 0)) {
		t.Fatal("Dragon Breath's {R} pump ability could not be activated")
	}
	red = g.Players[game.Player1].ManaPool.Amount(mana.R)
	colorless = g.Players[game.Player1].ManaPool.Amount(mana.C)
	if red != 0 || colorless != 1 {
		t.Fatal("Dragon Breath's pump ability did not pay {R}")
	}
	engine.resolveTopOfStack(g, &TurnLog{})
	if effectivePower(g, host) != 3 {
		t.Fatalf("enchanted creature power after Dragon Breath activation = %d, want 3", effectivePower(g, host))
	}

	if !movePermanentToZone(g, aura, zone.Graveyard) {
		t.Fatal("could not move Dragon Breath to its graveyard")
	}
	sixDrop := &game.CardDef{CardFace: game.CardFace{
		Name:      "Dragon Breath six-mana-value creature",
		ManaCost:  opt.Val(cost.Mana{cost.O(6)}),
		Types:     []types.Card{types.Creature},
		Power:     opt.Val(game.PT{Value: 4}),
		Toughness: opt.Val(game.PT{Value: 4}),
	}}
	sixDropID := addCardToHand(g, game.Player1, sixDrop)
	g.Players[game.Player1].ManaPool.Add(mana.C, 5)
	setMainPhasePriority(g, game.Player1)
	if !engine.applyAction(g, game.Player1, action.CastSpell(sixDropID, nil, 0, nil)) {
		t.Fatal("could not cast the six-mana-value creature")
	}
	engine.resolveTopOfStack(g, &TurnLog{})
	entrant, ok := findPermanentByCardID(g, sixDropID)
	if !ok {
		t.Fatal("six-mana-value creature did not enter the battlefield")
	}

	policy := &dragonBreathMayPolicy{}
	agents := simPassPolicies()
	agents[game.Player1] = policy
	log := &TurnLog{}
	if !engine.putTriggeredAbilitiesOnStackWithChoices(g, agents, log) || g.Stack.Size() != 1 {
		t.Fatal("Dragon Breath did not trigger from the graveyard")
	}
	trigger, ok := g.Stack.Peek()
	if !ok || len(trigger.Targets) != 0 || len(policy.requests) != 0 {
		t.Fatal("Dragon Breath trigger targeted the entrant or asked its may choice before resolution")
	}
	engine.resolveTopOfStackWithChoices(g, agents, log)

	returned, ok := findPermanentByCardID(g, auraID)
	if !ok || returned.ObjectID == aura.ObjectID {
		t.Fatal("Dragon Breath did not return as a new battlefield object")
	}
	if returned.Controller != game.Player1 || !returned.AttachedTo.Exists ||
		returned.AttachedTo.Val != entrant.ObjectID {
		t.Fatalf("Dragon Breath did not return attached to the entering creature: %+v", returned)
	}
	if !hasKeyword(g, entrant, game.Haste) {
		t.Fatal("returned Dragon Breath did not grant haste")
	}
	if g.Players[game.Player1].Graveyard.Contains(auraID) {
		t.Fatal("Dragon Breath remained in the graveyard after its return")
	}
	if len(policy.requests) != 1 || policy.requests[0].Kind != game.ChoiceMay ||
		policy.requests[0].Player != game.Player1 {
		t.Fatalf("Dragon Breath return choices = %+v, want one may choice for its controller", policy.requests)
	}
}

type dragonBreathMayPolicy struct {
	simPassPolicy
	requests []game.ChoiceRequest
}

func (p *dragonBreathMayPolicy) ChooseChoice(_ PlayerObservation, request game.ChoiceRequest) []int {
	p.requests = append(p.requests, request)
	return []int{1}
}
