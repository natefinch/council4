package rules

import (
	"testing"

	"github.com/natefinch/council4/mtg/cards"
	"github.com/natefinch/council4/mtg/game"
	"github.com/natefinch/council4/mtg/game/action"
	"github.com/natefinch/council4/mtg/game/counter"
	"github.com/natefinch/council4/mtg/game/mana"
	"github.com/natefinch/council4/mtg/game/types"
	"github.com/natefinch/council4/mtg/game/zone"
	"github.com/natefinch/council4/opt"
)

const (
	weftbladeEnhancerTestOracleID = "4d8ee903-17b3-43c9-9637-ee596955a9f4"
	gladehartCavalryTestOracleID  = "4d937ea3-bfd4-4cdf-b722-08f2b99ea2a5"
)

// Source review: pinned Oracle corpus SHA-256
// 6da9ced0e19bd384771ab8f14051cc45a8dc90302082b875fa6e039d2399a1b4;
// Weftblade Enhancer Oracle ID 4d8ee903-17b3-43c9-9637-ee596955a9f4, printing
// revision 8d72b00c-5043-4630-949a-fc17eeb962bc: {5}{W}, Creature — Drix
// Artificer, 3/4. “When this creature enters, put a +1/+1 counter on each of
// up to two target creatures. Warp {2}{W} (You may cast this card from your hand
// for its warp cost. Exile this creature at the beginning of the next end step,
// then you may cast it from exile on a later turn.)” The printing's Scryfall
// rulings URI https://api.scryfall.com/cards/8d72b00c-5043-4630-949a-fc17eeb962bc/rulings
// returned an empty list on 2026-12-18. Official Wizards Comprehensive Rules
// TXT effective 2026-11-06, read from
// https://media.wizards.com/2026/downloads/MagicCompRules%2020261106.txt:
// 702.185a governs Warp's hand-only alternative cost, next-end-step exile, and
// later casting; 601.2b/f–h, 601.3, and 117.1a govern choosing/paying that
// alternative cost, permission, and creature-spell timing; 603.2, 603.3d, and
// 603.7a–c govern the entry trigger, its target announcement, and Warp's delayed
// trigger; 115.1d/115.3, 608.2b–c, and 122.1/122.1a require two distinct target
// creatures at most, legal-target rechecking, and one +1/+1 counter per legal
// target. The named scenario pays Warp, resolves the target choice and counter
// placement, exiles at end step, and casts from exile for the normal cost later.
func TestWeftbladeEnhancerWarpETBAndLaterRecast(t *testing.T) {
	def, err := cards.NewDefaultRegistry().LookupOracleID(weftbladeEnhancerTestOracleID)
	if err != nil {
		t.Fatal(err)
	}
	if def.Name != "Weftblade Enhancer" {
		t.Fatalf("Oracle ID lookup returned %q, want Weftblade Enhancer", def.Name)
	}

	g := game.NewGame([game.NumPlayers]game.PlayerConfig{})
	engine := NewEngine(nil)
	ally := addCombatPermanent(g, game.Player2, counterCreatureFixture("Weftblade ally"))
	cardID := addCardToHand(g, game.Player1, def)
	g.Players[game.Player1].ManaPool.Add(mana.C, 2)
	g.Players[game.Player1].ManaPool.Add(mana.W, 1)
	setMainPhasePriority(g, game.Player1)

	policies := simPassPolicies()
	policies[game.Player1] = authoredChoicePolicy{choose: func(_ PlayerObservation, request game.ChoiceRequest) []int {
		switch request.Kind {
		case game.ChoicePayment:
			for _, option := range request.Options {
				if option.Label == "Warp" {
					return []int{option.Index}
				}
			}
			return request.DefaultSelection
		case game.ChoiceTarget:
			source := permanentForCard(g, cardID)
			if source == nil {
				t.Fatal("Weftblade Enhancer was not on the battlefield when its ETB targets were chosen")
			}
			return chooseAuthoredTargets(t, request,
				game.PermanentTarget(ally.ObjectID), game.PermanentTarget(source.ObjectID))
		default:
			return request.DefaultSelection
		}
	}}
	if !engine.applyActionWithChoices(g, game.Player1, action.CastSpell(cardID, nil, 0, nil), policies, &TurnLog{}) {
		t.Fatal("could not cast Weftblade Enhancer from hand for Warp")
	}
	spell, ok := g.Stack.Peek()
	if !ok || !spell.Warped || g.Players[game.Player1].ManaPool.Total() != 0 {
		t.Fatalf("Warp cast = %+v, remaining mana = %d; want Warp paid", spell, g.Players[game.Player1].ManaPool.Total())
	}
	resolveStackWithTriggers(engine, g, policies)
	warpedPermanent := permanentForCard(g, cardID)
	if warpedPermanent == nil || warpedPermanent.Counters.Get(counter.PlusOnePlusOne) != 1 ||
		ally.Counters.Get(counter.PlusOnePlusOne) != 1 {
		t.Fatalf("Warp ETB counters: source=%v ally=%d; want one on both (the unqualified target may be this creature)",
			warpedPermanent, ally.Counters.Get(counter.PlusOnePlusOne))
	}

	blitzEndStep(engine, g)
	resolveStackWithTriggers(engine, g, policies)
	if permanentForCard(g, cardID) != nil || !g.Players[game.Player1].Exile.Contains(cardID) ||
		g.Players[game.Player1].Exile.IsFaceDown(cardID) {
		t.Fatal("Warp did not exile Weftblade Enhancer face up at the next end step")
	}

	g.Turn.TurnNumber++
	setSorceryTiming(g, game.Player1)
	g.Players[game.Player1].ManaPool.Add(mana.C, 5)
	g.Players[game.Player1].ManaPool.Add(mana.W, 1)
	recast := action.CastSpellFromZone(cardID, zone.Exile, nil, 0, nil)
	if !engine.applyActionWithChoices(g, game.Player1, recast, policies, &TurnLog{}) {
		t.Fatal("could not cast Weftblade Enhancer from exile on a later turn")
	}
	spell, ok = g.Stack.Peek()
	if !ok || spell.Warped || spell.AlternativeCost != 0 || g.Players[game.Player1].ManaPool.Total() != 0 {
		t.Fatalf("later cast = %+v, remaining mana = %d; want normal {5}{W} cost", spell, g.Players[game.Player1].ManaPool.Total())
	}
	resolveStackWithTriggers(engine, g, policies)
	recastPermanent := permanentForCard(g, cardID)
	if recastPermanent == nil || recastPermanent.Counters.Get(counter.PlusOnePlusOne) != 1 ||
		ally.Counters.Get(counter.PlusOnePlusOne) != 2 {
		t.Fatalf("later ETB counters: source=%v ally=%d; want one on the new source and two on the ally",
			recastPermanent, ally.Counters.Get(counter.PlusOnePlusOne))
	}
}

// Source review: pinned Oracle corpus SHA-256
// 6da9ced0e19bd384771ab8f14051cc45a8dc90302082b875fa6e039d2399a1b4;
// Gladehart Cavalry Oracle ID 4d937ea3-bfd4-4cdf-b722-08f2b99ea2a5, printing
// revision 50558302-eea7-4d60-a65b-50386e73fccd: {5}{G}{G}, Creature — Elf
// Knight, 6/6. “When this creature enters, support 6. (Put a +1/+1 counter on
// each of up to six other target creatures.) Whenever a creature you control
// with a +1/+1 counter on it dies, you gain 2 life.” Its Scryfall rulings URI
// https://api.scryfall.com/cards/50558302-eea7-4d60-a65b-50386e73fccd/rulings
// returned six WotC rulings dated 2016-01-22: “If Gladehart Cavalry dies at the
// same time as a creature you control with a +1/+1 counter on it, its ability
// will trigger”; “If Gladehart Cavalry somehow gets a +1/+1 counter, it dying
// will cause its own ability to trigger”; “You gain 2 life per creature, not per
// +1/+1 counter”; “You can’t put more than one +1/+1 counter on any one target
// using the support action”; “Support can target a creature you don’t control”;
// “If a spell with support has other abilities that target creatures, those
// abilities and the support ability can target the same creature.” Official
// Wizards Comprehensive Rules TXT effective 2026-11-06, read
// from https://media.wizards.com/2026/downloads/MagicCompRules%2020261106.txt:
// 117.1a and 601.2a/f–h govern creature timing and its {5}{G}{G} payment;
// 701.41a defines Support 6 as one +1/+1 counter on each of up to six other
// target creatures; 603.2/603.3d and 115.1d/115.3 govern the entry trigger and
// distinct target choice; 603.10a and 700.4 require the dying creature's
// controller and +1/+1 counters to be read from its last-known battlefield state;
// 608.2b–c and 119.3 require the life gain and counter placement to follow
// resolution. The scenario pays {5}{G}{G}, supports six other creatures,
// then distinguishes one countered creature you control dying from an unmarked
// creature and a countered creature an opponent controls dying; only the first
// gains you 2 life.
func TestGladehartCavalrySupportAndCounterQualifiedDeaths(t *testing.T) {
	def, err := cards.NewDefaultRegistry().LookupOracleID(gladehartCavalryTestOracleID)
	if err != nil {
		t.Fatal(err)
	}
	if def.Name != "Gladehart Cavalry" {
		t.Fatalf("Oracle ID lookup returned %q, want Gladehart Cavalry", def.Name)
	}

	g := game.NewGame([game.NumPlayers]game.PlayerConfig{})
	targets := make([]*game.Permanent, 0, 6)
	for i := 0; i < 6; i++ {
		controller := game.Player1
		if i >= 4 {
			controller = game.Player2
		}
		targets = append(targets, addCombatPermanent(g, controller, counterCreatureFixture("Support target")))
	}
	cardID := addCardToHand(g, game.Player1, def)
	g.Players[game.Player1].ManaPool.Add(mana.C, 5)
	g.Players[game.Player1].ManaPool.Add(mana.G, 2)
	setMainPhasePriority(g, game.Player1)

	policies := simPassPolicies()
	policies[game.Player1] = authoredChoicePolicy{choose: func(_ PlayerObservation, request game.ChoiceRequest) []int {
		if request.Kind != game.ChoiceTarget {
			return request.DefaultSelection
		}
		chosen := make([]game.Target, 0, len(targets))
		for _, target := range targets {
			chosen = append(chosen, game.PermanentTarget(target.ObjectID))
		}
		return chooseAuthoredTargets(t, request, chosen...)
	}}
	engine := NewEngine(nil)
	if !engine.applyActionWithChoices(g, game.Player1, action.CastSpell(cardID, nil, 0, nil), policies, &TurnLog{}) {
		t.Fatal("could not cast Gladehart Cavalry for {5}{G}{G}")
	}
	if got := g.Players[game.Player1].ManaPool.Total(); got != 0 {
		t.Fatalf("mana after casting Gladehart Cavalry = %d, want no mana", got)
	}
	resolveStackWithTriggers(engine, g, policies)
	for i, target := range targets {
		if got := target.Counters.Get(counter.PlusOnePlusOne); got != 1 {
			t.Fatalf("support target %d has %d +1/+1 counters, want one", i, got)
		}
	}

	unmarked := addCombatPermanent(g, game.Player1, counterCreatureFixture("Unmarked creature"))
	startingLife := g.Players[game.Player1].Life
	for _, victim := range []*game.Permanent{targets[0], unmarked, targets[5]} {
		if _, destroyed := destroyPermanent(g, victim.ObjectID); !destroyed {
			t.Fatalf("could not make creature %d die", victim.ObjectID)
		}
	}
	if !engine.putTriggeredAbilitiesOnStackWithChoices(g, policies, &TurnLog{}) || g.Stack.Size() != 1 {
		t.Fatalf("qualified deaths put %d triggers on the stack, want exactly one", g.Stack.Size())
	}
	trigger, ok := g.Stack.Peek()
	if !ok || trigger.TriggerEvent.PermanentID != targets[0].ObjectID {
		t.Fatalf("death trigger event = %+v, want the countered creature you controlled", trigger)
	}
	engine.resolveTopOfStackWithChoices(g, policies, &TurnLog{})
	if got := g.Players[game.Player1].Life; got != startingLife+2 {
		t.Fatalf("life after counter-qualified death = %d, want %d", got, startingLife+2)
	}
}

func counterCreatureFixture(name string) *game.CardDef {
	return &game.CardDef{CardFace: game.CardFace{
		Name:      name,
		Types:     []types.Card{types.Creature},
		Power:     opt.Val(game.PT{Value: 2}),
		Toughness: opt.Val(game.PT{Value: 2}),
	}}
}
