package rules

import (
	"slices"
	"testing"

	"github.com/natefinch/council4/mtg/cards"
	"github.com/natefinch/council4/mtg/game"
	"github.com/natefinch/council4/mtg/game/action"
	"github.com/natefinch/council4/mtg/game/color"
	"github.com/natefinch/council4/mtg/game/compare"
	"github.com/natefinch/council4/mtg/game/cost"
	"github.com/natefinch/council4/mtg/game/mana"
	"github.com/natefinch/council4/mtg/game/types"
	"github.com/natefinch/council4/mtg/game/zone"
	"github.com/natefinch/council4/opt"
)

// Source review: pinned Oracle corpus SHA-256
// 6da9ced0e19bd384771ab8f14051cc45a8dc90302082b875fa6e039d2399a1b4;
// Spell Blast Oracle ID 04477339-7ed5-4770-9e5c-6e481ffcc858, printing
// 26fb30a8-9f6b-425b-95d3-0719319dbb3f, {X}{U}, Instant:
// "Counter target spell with mana value X. (For example, if that spell's mana
// cost is {3}{U}{U}, X is 5.)" Scryfall endpoints retrieved 2026-12-28:
// https://api.scryfall.com/cards/26fb30a8-9f6b-425b-95d3-0719319dbb3f and
// https://api.scryfall.com/cards/26fb30a8-9f6b-425b-95d3-0719319dbb3f/rulings.
// The two WotC rulings (2013-07-01) state: "Alternative costs, additional
// costs, cost increases, and cost reductions don't affect a spell's mana
// value." and "If the target spell has {X} in its mana cost, include the value
// chosen for that X when determining the value of the {X} in Spell Blast's
// mana cost. For example, if you wish to counter Volcanic Geyser (a spell with
// mana cost {X}{R}{R}) whose X is 7, you'll need to choose 9 for Spell Blast's
// X and pay {9}{U}."
//
// Read the official Wizards Comprehensive Rules effective 2026-11-06:
// https://magic.wizards.com/en/rules links
// https://media.wizards.com/2026/downloads/MagicCompRules%2020261106.txt.
// Sections 107.3a and 202.3e require each spell's announced X to be used for
// its stack mana value; 601.2b/c and 601.2f-i require Spell Blast to announce
// its X, choose a legal spell target, pay its total cost, then become cast;
// 608.2b rechecks that target on resolution and 701.6a removes the countered
// spell from the stack into its owner's graveyard. Those rules require Spell
// Blast X=5 to target a spell costing {X}{R}{R} cast with X=3, then counter it.
//
// Source review: pinned Oracle corpus SHA-256
// 6da9ced0e19bd384771ab8f14051cc45a8dc90302082b875fa6e039d2399a1b4;
// Spell Burst Oracle ID 141d9b88-5326-4e3d-8f16-5293246fab88, printing
// 8169929c-641f-41c8-a48e-1a7d0c57726b, {X}{U}, Instant:
// "Buyback {3} (You may pay an additional {3} as you cast this spell. If you
// do, put this card into your hand as it resolves.) Counter target spell with
// mana value X." Scryfall endpoints retrieved 2026-12-28:
// https://api.scryfall.com/cards/8169929c-641f-41c8-a48e-1a7d0c57726b and
// https://api.scryfall.com/cards/8169929c-641f-41c8-a48e-1a7d0c57726b/rulings.
// Its WotC ruling (2021-03-19) states: "For spells with {X} in their mana
// costs, use the value chosen for X to determine the spell's mana value."
//
// The same official 2026-11-06 CR passages require Spell Burst to announce
// X=5, pay {5}{U} and optionally the additional {3} under 601.2b/f-h and
// 702.27a, choose the spell whose stack mana value is 5, counter it under
// 701.6a, and return Spell Burst to its owner's hand as it resolves if buyback
// was paid. These are per-card sources and expected outcomes for the two
// registered-card scenarios below, using each exact default-registry entry.

func spellXCounterGapCard(name string, withBuyback bool) *game.CardDef {
	counterText := "Counter target spell with mana value X."
	oracleText := counterText
	face := game.CardFace{
		Name:       name,
		ManaCost:   opt.Val(cost.Mana{cost.X, cost.U}),
		Types:      []types.Card{types.Instant},
		Colors:     []color.Color{color.Blue},
		OracleText: oracleText,
		SpellAbility: opt.Val(game.Mode{
			Text: counterText,
			Targets: []game.TargetSpec{{
				MinTargets: 1, MaxTargets: 1,
				Allow: game.TargetAllowStackObject,
				Predicate: game.TargetPredicate{
					StackObjectKinds: []game.StackObjectKind{game.StackSpell},
				},
				ManaValueEqualsX: true,
			}},
			Sequence: []game.Instruction{{
				Primitive: game.CounterObject{Object: game.TargetStackObjectReference(0)},
			}},
		}.Ability()),
	}
	if withBuyback {
		face.OracleText = "Buyback {3} (You may pay an additional {3} as you cast this spell. If you do, put this card into your hand as it resolves.)\n" + counterText
		face.StaticAbilities = []game.StaticAbility{{
			Text: "Buyback {3}", ZoneOfFunction: zone.Stack,
			KeywordAbilities: []game.KeywordAbility{game.BuybackKeyword{
				Cost: cost.Mana{cost.O(3)},
			}},
		}}
	}
	return &game.CardDef{
		ColorIdentity: color.NewIdentity(color.Blue),
		CardFace:      face,
	}
}

func spellXCounterCardScenario(t *testing.T, oracleID, name string, withBuyback bool) {
	t.Helper()
	def, err := cards.NewDefaultRegistry().LookupOracleID(oracleID)
	if err != nil {
		t.Fatalf("exact %s registry lookup failed: %v", name, err)
	}
	if def.Name != name {
		t.Fatalf("exact Oracle ID lookup returned %q, want %q", def.Name, name)
	}
	g := game.NewGame([game.NumPlayers]game.PlayerConfig{})
	engine := NewEngine(nil)
	targetDef := &game.CardDef{CardFace: game.CardFace{
		Name: "X target spell",
		ManaCost: opt.Val(cost.Mana{
			cost.X, cost.R, cost.R,
		}),
		Types: []types.Card{types.Instant},
		SpellAbility: opt.Val(game.Mode{Sequence: []game.Instruction{{
			Primitive: game.GainLife{
				Amount: game.Fixed(1), Player: game.ControllerReference(),
			},
		}}}.Ability()),
	}}
	targetCard := addCardToHand(g, game.Player2, targetDef)
	g.Players[game.Player2].ManaPool.Add(mana.C, 3)
	g.Players[game.Player2].ManaPool.Add(mana.R, 2)
	setMainPhasePriority(g, game.Player2)
	if !engine.applyAction(g, game.Player2, action.CastSpell(targetCard, nil, 3, nil)) {
		t.Fatal("could not cast the target spell with X=3")
	}
	target, ok := g.Stack.Peek()
	if !ok || target.SourceID != targetCard || target.XValue != 3 {
		t.Fatalf("target stack object = %+v, want its real cast with X=3", target)
	}
	targetManaValue, ok := stackObjectManaValue(g, target)
	if !ok || targetManaValue != 5 {
		t.Fatalf("target stack mana value = %d (%t), want 5 from {X}{R}{R} with X=3", targetManaValue, ok)
	}

	setMainPhasePriority(g, game.Player1)
	counterCard := addCardToHand(g, game.Player1, def)
	announcedX := 5
	genericPayment := announcedX
	if withBuyback {
		genericPayment += 3
	}
	g.Players[game.Player1].ManaPool.Add(mana.C, genericPayment)
	g.Players[game.Player1].ManaPool.Add(mana.U, 1)
	cast := action.CastSpell(counterCard, []game.Target{
		game.StackObjectTarget(target.ID),
	}, announcedX, nil)
	if withBuyback {
		agents := buybackAgents(t, true)
		log := &TurnLog{}
		if !engine.applyActionWithChoices(g, game.Player1, cast, agents, log) {
			t.Fatalf("%s should be castable with X=5 against a stack spell of mana value 5 (target X=3)", name)
		}
		counter, ok := g.Stack.Peek()
		if !ok || !counter.BuybackPaid || counter.XValue != announcedX ||
			counter.ManaSpentToCast != 9 {
			t.Fatalf("%s did not announce X=5 and pay {5}{U} plus buyback {3}: %+v", name, counter)
		}
		engine.resolveTopOfStackWithChoices(g, agents, log)
	} else {
		if !engine.applyAction(g, game.Player1, cast) {
			t.Fatalf("%s should be castable with X=5 against a stack spell of mana value 5 (target X=3)", name)
		}
		counter, ok := g.Stack.Peek()
		if !ok || counter.XValue != announcedX || counter.ManaSpentToCast != 6 {
			t.Fatalf("%s did not announce X=5 and pay {5}{U}: %+v", name, counter)
		}
		engine.resolveTopOfStack(g, &TurnLog{})
	}
	if g.Stack.Size() != 0 || !g.Players[game.Player2].Graveyard.Contains(targetCard) ||
		g.Players[game.Player2].Life != 40 {
		t.Fatal("the target spell was not countered before its effect resolved")
	}
	if withBuyback {
		if !g.Players[game.Player1].Hand.Contains(counterCard) {
			t.Fatal("Spell Burst paid buyback but did not return to its owner's hand")
		}
	} else if !g.Players[game.Player1].Graveyard.Contains(counterCard) {
		t.Fatal("Spell Blast did not finish in its owner's graveyard")
	}
}

func TestSpellBlastXMatchesTargetSpellManaValue(t *testing.T) {
	spellXCounterCardScenario(t, "04477339-7ed5-4770-9e5c-6e481ffcc858", "Spell Blast", false)
}

func TestSpellBurstXMatchesTargetSpellManaValue(t *testing.T) {
	spellXCounterCardScenario(t, "141d9b88-5326-4e3d-8f16-5293246fab88", "Spell Burst", true)
}

func TestStackSpellManaValueXAnnouncementAndRecheck(t *testing.T) {
	g := game.NewGame([game.NumPlayers]game.PlayerConfig{})
	engine := NewEngine(nil)
	target := spellWithManaValue(g, game.Player2, cost.Mana{cost.X, cost.R, cost.R})
	target.XValue = 3
	def := spellXCounterGapCard("X counter fixture", false)
	card := addCardToHand(g, game.Player1, def)
	setMainPhasePriority(g, game.Player1)
	g.Players[game.Player1].ManaPool.Add(mana.C, 6)
	g.Players[game.Player1].ManaPool.Add(mana.U, 1)
	selected := []game.Target{game.StackObjectTarget(target.ID)}
	legal := engine.legalActions(g, game.Player1)
	for _, x := range []int{4, 5, 6} {
		act := action.CastSpell(card, selected, x, nil)
		want := x == 5
		if containsAction(legal, act) != want || engine.applyAction(g.Clone(), game.Player1, act) != want {
			t.Fatalf("cast X=%d must be offered and accepted exactly when matching target MV 5", x)
		}
	}
	act := action.CastSpell(card, selected, 5, nil)
	if !engine.applyAction(g, game.Player1, act) {
		t.Fatal("matching cast failed")
	}
	// Deliberately change the tested stack characteristic to exercise the
	// recheck, independently of whether a normal effect can change chosen X.
	for _, changed := range []bool{false, true} {
		pending := g.Clone()
		if changed {
			obj, _ := stackObjectByID(pending, target.ID)
			obj.XValue = 4
		}
		engine.resolveTopOfStack(pending, &TurnLog{})
		_, targetRemains := stackObjectByID(pending, target.ID)
		if targetRemains != changed || !pending.Players[game.Player1].Graveyard.Contains(card) {
			t.Fatalf("changed=%v: incorrect resolution or target result", changed)
		}
	}
}

func TestStackSpellManaValueXPredicates(t *testing.T) {
	g := game.NewGame([game.NumPlayers]game.PlayerConfig{})
	spell := spellWithManaValue(g, game.Player2, cost.Mana{cost.X, cost.R, cost.R})
	spell.XValue = 3
	faceDown := spellWithManaValue(g, game.Player2, cost.Mana{cost.O(9)})
	faceDown.FaceDown = true
	ability := &game.StackObject{ID: g.IDGen.Next(), Kind: game.StackActivatedAbility}
	g.Stack.Push(ability)
	missing := &game.StackObject{ID: g.IDGen.Next(), Kind: game.StackSpell}
	g.Stack.Push(missing)
	spec := game.TargetSpec{MinTargets: 1, MaxTargets: 1, Allow: game.TargetAllowStackObject,
		Predicate: game.TargetPredicate{StackObjectKinds: []game.StackObjectKind{game.StackSpell},
			ManaValue: opt.Val(compare.Int{Op: compare.Equal, Value: 5})}, ManaValueEqualsX: true}
	for _, tc := range []struct {
		name string
		obj  *game.StackObject
		x    int
		want bool
	}{
		{"both match", spell, 5, true},
		{"fixed matches dynamic fails", spell, 4, false},
		{"fixed fails dynamic matches", faceDown, 0, false},
		{"ability has no mana value", ability, 0, false},
		{"unknown spell fails closed", missing, 0, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			target := game.StackObjectTarget(tc.obj.ID)
			got := targetsValidForSpecs(g, game.Player1, nil, 0, []game.TargetSpec{spec}, []game.Target{target}) &&
				targetSatisfiesXBounds(g, &spec, target, tc.x)
			if got != tc.want {
				t.Fatalf("combined target predicate = %v, want %v", got, tc.want)
			}
		})
	}
	if !targetManaValueEquals(g, game.StackObjectTarget(faceDown.ID), 0) ||
		targetManaValueEquals(g, game.StackObjectTarget(ability.ID), 0) ||
		targetManaValueEquals(g, game.StackObjectTarget(missing.ID), 0) ||
		targetManaValueEquals(g, game.PlayerTarget(game.Player2), 0) {
		t.Fatal("face-down spell, ability, missing definition or player X-bound result was wrong")
	}
	g.Stack.RemoveByID(spell.ID)
	if targetManaValueEquals(g, game.StackObjectTarget(spell.ID), 5) {
		t.Fatal("a departed stack target must fail closed")
	}
}

func TestStackSpellManaValueXCopies(t *testing.T) {
	for _, storm := range []bool{false, true} {
		name := "retargeted copy"
		if storm {
			name = "storm copy"
		}
		t.Run(name, func(t *testing.T) {
			g := game.NewGame([game.NumPlayers]game.PlayerConfig{})
			engine := NewEngine(nil)
			first := spellWithManaValue(g, game.Player2, cost.Mana{cost.X, cost.R, cost.R})
			first.XValue = 3
			legal := spellWithManaValue(g, game.Player2, cost.Mana{cost.O(5)})
			illegal := spellWithManaValue(g, game.Player2, cost.Mana{cost.O(4)})
			card := addCardToHand(g, game.Player1, spellXCounterGapCard("X counter fixture", false))
			setMainPhasePriority(g, game.Player1)
			g.Players[game.Player1].ManaPool.Add(mana.C, 5)
			g.Players[game.Player1].ManaPool.Add(mana.U, 1)
			if !engine.applyAction(g, game.Player1, action.CastSpell(card, []game.Target{game.StackObjectTarget(first.ID)}, 5, nil)) {
				t.Fatal("original cast failed")
			}
			original, _ := g.Stack.Peek()
			want := game.StackObjectTarget(first.ID)
			if storm {
				resolveStormTriggerFor(engine, g, original, 1)
			} else {
				want = game.StackObjectTarget(legal.ID)
				addEffectSpellToStack(g, game.Player1, game.CopyStackObject{
					Object: game.TargetStackObjectReference(0), MayChooseNewTargets: true,
				}, []game.Target{game.StackObjectTarget(original.ID)})
				var agents [game.NumPlayers]PlayerAgent
				agents[game.Player1] = crimeChoiceAgent(func(request game.ChoiceRequest) ([]int, bool) {
					for _, option := range request.Options {
						if slices.Contains(option.Targets, game.StackObjectTarget(illegal.ID)) {
							t.Fatal("retarget offered a spell with nonmatching mana value")
						}
					}
					return retargetTo(want)(request)
				})
				engine.resolveTopOfStackWithChoices(g, agents, &TurnLog{})
			}
			copy, ok := g.Stack.Peek()
			if !ok || !copy.Copy || copy.XValue != 5 || !slices.Equal(copy.Targets, []game.Target{want}) ||
				spellCastEvents(g, original.ID) != 1 || spellCastEvents(g, copy.ID) != 0 {
				t.Fatalf("wrong copied target, X, or cast events: %+v", copy)
			}
			engine.resolveTopOfStack(g, &TurnLog{})
			if _, remains := stackObjectByID(g, want.StackObjectID); remains {
				t.Fatal("copy did not counter the selected target")
			}
		})
	}
}

func TestStackSpellManaValueXResolutionCasting(t *testing.T) {
	for _, route := range []string{"paid exile", "free exile", "free card copy"} {
		t.Run(route, func(t *testing.T) {
			g := game.NewGame([game.NumPlayers]game.PlayerConfig{})
			engine := NewEngine(nil)
			setMainPhasePriority(g, game.Player1)
			cardID := addCardToExile(g, game.Player1, spellXCounterGapCard("X counter fixture", false))
			var target *game.StackObject
			var cast bool
			if route == "paid exile" {
				target = spellWithManaValue(g, game.Player2, cost.Mana{cost.X, cost.R, cost.R})
				target.XValue = 7
				g.Players[game.Player1].ManaPool.Add(mana.C, 9)
				g.Players[game.Player1].ManaPool.Add(mana.U, 1)
				card, _ := g.GetCardInstance(cardID)
				cast = engine.castMadnessSpellWithChoices(g, game.Player1, card, cost.Mana{cost.X, cost.U}, [game.NumPlayers]PlayerAgent{}, &TurnLog{})
			} else {
				spellWithManaValue(g, game.Player2, cost.Mana{cost.O(1)})
				if route == "free card copy" {
					cast = engine.castFreeCopyOfCard(g, game.Player1, cardID, [game.NumPlayers]PlayerAgent{}, &TurnLog{})
				} else {
					cast = engine.chooseAndCastFreeSpellFromSource(g, g.Players[game.Player1], game.Player1, cardID,
						zone.Exile, game.Selection{}, opt.V[int]{}, false, [game.NumPlayers]PlayerAgent{}, &TurnLog{})
				}
				if cast {
					t.Fatal("free X=0 cast must not target a mana-value-1 spell")
				}
				target = spellWithManaValue(g, game.Player2, cost.Mana{cost.O(0)})
				if route == "free card copy" {
					cast = engine.castFreeCopyOfCard(g, game.Player1, cardID, [game.NumPlayers]PlayerAgent{}, &TurnLog{})
				} else {
					cast = engine.chooseAndCastFreeSpellFromSource(g, g.Players[game.Player1], game.Player1, cardID,
						zone.Exile, game.Selection{}, opt.V[int]{}, false, [game.NumPlayers]PlayerAgent{}, &TurnLog{})
				}
			}
			if !cast {
				t.Fatal("resolution cast failed")
			}
			obj, _ := g.Stack.Peek()
			wantX := 0
			if route == "paid exile" {
				wantX = 9
			}
			if obj.XValue != wantX || obj.CastCopy != (route == "free card copy") ||
				spellCastEvents(g, obj.ID) != 1 || !slices.Equal(obj.Targets, []game.Target{game.StackObjectTarget(target.ID)}) {
				t.Fatalf("incorrect resolution cast X, target or provenance: %+v", obj)
			}
			if route == "paid exile" && (obj.ManaSpentToCast != 10 || !g.Players[game.Player1].ManaPool.IsEmpty()) {
				t.Fatal("paid exile cast did not pay X=9 and the blue mana")
			}
			engine.resolveTopOfStack(g, &TurnLog{})
			if _, remains := stackObjectByID(g, target.ID); remains {
				t.Fatal("resolution cast did not counter its matching target")
			}
			if g.Players[game.Player1].Exile.Contains(cardID) != (route == "free card copy") {
				t.Fatal("incorrect source card destination after resolution cast")
			}
		})
	}
}

func TestStackSpellManaValueXTargetsSpellCopy(t *testing.T) {
	g := game.NewGame([game.NumPlayers]game.PlayerConfig{})
	engine := NewEngine(nil)
	original := spellWithManaValue(g, game.Player2, cost.Mana{cost.X, cost.R, cost.R})
	original.XValue = 3
	addEffectSpellToStack(g, game.Player2, game.CopyStackObject{
		Object: game.TargetStackObjectReference(0),
	}, []game.Target{game.StackObjectTarget(original.ID)})
	engine.resolveTopOfStack(g, &TurnLog{})
	copy, ok := g.Stack.Peek()
	if !ok || !copy.Copy || copy.XValue != 3 {
		t.Fatal("copy of X spell did not retain its announced X")
	}
	card := addCardToHand(g, game.Player1, spellXCounterGapCard("X counter fixture", false))
	setMainPhasePriority(g, game.Player1)
	g.Players[game.Player1].ManaPool.Add(mana.C, 5)
	g.Players[game.Player1].ManaPool.Add(mana.U, 1)
	if !engine.applyAction(g, game.Player1, action.CastSpell(card, []game.Target{game.StackObjectTarget(copy.ID)}, 5, nil)) {
		t.Fatal("could not target the copied X spell at mana value 5")
	}
	engine.resolveTopOfStack(g, &TurnLog{})
	_, copyRemains := stackObjectByID(g, copy.ID)
	_, originalRemains := stackObjectByID(g, original.ID)
	if copyRemains || !originalRemains {
		t.Fatal("counter must remove only the copied target spell")
	}
}

func TestStackSpellManaValueXCastCopyTriggers(t *testing.T) {
	g := game.NewGame([game.NumPlayers]game.PlayerConfig{})
	engine := NewEngine(nil)
	target := castBuybackSubject(t, g, engine)
	def := spellXCounterGapCard("X counter fixture", false)
	def.StaticAbilities = append(def.StaticAbilities, game.StormStaticBody)
	card := addCardToExile(g, game.Player1, def)
	castOnly := addTriggeredPermanent(g, game.Player1, instantSorceryCastOnlyTrigger(), []game.Instruction{{
		Primitive: game.GainLife{Amount: game.Fixed(2), Player: game.ControllerReference()},
	}}, nil)
	magecraft := addTriggeredPermanent(g, game.Player1, instantSorceryCopyTrigger(), []game.Instruction{{
		Primitive: game.GainLife{Amount: game.Fixed(4), Player: game.ControllerReference()},
	}}, nil)
	g.TriggerEventCursor = len(g.Events)
	if !engine.castFreeCopyOfCard(g, game.Player1, card, [game.NumPlayers]PlayerAgent{}, &TurnLog{}) {
		t.Fatal("free card-copy cast targeting the mana-value-0 spell failed")
	}
	castCopy, _ := g.Stack.Peek()
	if castCopy.XValue != 0 || !slices.Equal(castCopy.Targets, []game.Target{game.StackObjectTarget(target.ID)}) {
		t.Fatal("free card copy did not retain the matching target and X")
	}
	for _, pending := range []*game.Game{g, g.Clone()} {
		if !engine.putTriggeredAbilitiesOnStack(pending) {
			t.Fatal("cast produced no trigger events")
		}
		casts, copies, storm := 0, 0, 0
		for _, obj := range pending.Stack.Objects() {
			if obj.Kind != game.StackTriggeredAbility {
				continue
			}
			switch {
			case isStormTrigger(obj):
				storm++
				if obj.TriggerEvent.SpellsCastBeforeThisTurn != opt.Val(1) {
					t.Fatal("storm did not count the preceding real cast")
				}
			case obj.SourceID == castOnly.ObjectID:
				casts++
			case obj.SourceID == magecraft.ObjectID:
				copies++
			}
		}
		if casts != 1 || copies != 1 || storm != 1 {
			t.Fatalf("cast triggers = %d, magecraft = %d, storm = %d", casts, copies, storm)
		}
		engine.resolveTopOfStack(pending, &TurnLog{})
		stormCopy, _ := pending.Stack.Peek()
		if !stormCopy.Copy || stormCopy.XValue != 0 || spellCastEvents(pending, stormCopy.ID) != 0 {
			t.Fatal("storm copy did not retain X or was counted as a cast")
		}
		size := pending.Stack.Size()
		if !engine.putTriggeredAbilitiesOnStack(pending) || pending.Stack.Size() != size+1 {
			t.Fatal("storm copy should trigger magecraft but not the cast-only ability")
		}
		top, _ := pending.Stack.Peek()
		if top.SourceID != magecraft.ObjectID {
			t.Fatal("storm copy produced the wrong trigger")
		}
	}
}

func TestStackSpellManaValueXCascadeCastCopy(t *testing.T) {
	g := game.NewGame([game.NumPlayers]game.PlayerConfig{})
	engine := NewEngine(nil)
	castBuybackSubject(t, g, engine)
	def := spellXCounterGapCard("X counter fixture", false)
	def.StaticAbilities = append(def.StaticAbilities, game.CascadeStaticBody)
	card := addCardToExile(g, game.Player1, def)
	if !engine.castFreeCopyOfCard(g, game.Player1, card, [game.NumPlayers]PlayerAgent{}, &TurnLog{}) {
		t.Fatal("casting the free X=0 card copy failed")
	}
	castCopy, _ := g.Stack.Peek()
	engine.putTriggeredAbilitiesOnStack(g)
	triggers := cascadeTriggersOnStack(g)
	if len(triggers) != 1 || triggers[0].TriggerEvent.ManaValue != opt.Val(1) {
		t.Fatalf("cast card copy did not trigger cascade with mana value 1: %+v", triggers)
	}
	g.Stack.RemoveByID(triggers[0].ID)
	addEffectSpellToStack(g, game.Player1, game.CopyStackObject{
		Object: game.TargetStackObjectReference(0),
	}, []game.Target{game.StackObjectTarget(castCopy.ID)})
	engine.resolveTopOfStack(g, &TurnLog{})
	stackCopy, _ := g.Stack.Peek()
	if !stackCopy.Copy || stackCopy.XValue != 0 || spellCastEvents(g, stackCopy.ID) != 0 {
		t.Fatal("non-cast stack copy did not preserve X or was counted as cast")
	}
	engine.putTriggeredAbilitiesOnStack(g)
	if triggers := cascadeTriggersOnStack(g); len(triggers) != 0 {
		t.Fatalf("non-cast stack copy triggered cascade: %+v", triggers)
	}
}

func TestStackSpellManaValueXCombinedCosts(t *testing.T) {
	for _, kicked := range []bool{false, true} {
		name := "decline optional cost"
		if kicked {
			name = "pay optional cost"
		}
		t.Run(name, func(t *testing.T) {
			g := game.NewGame([game.NumPlayers]game.PlayerConfig{})
			engine := NewEngine(nil)
			target := spellWithManaValue(g, game.Player2, cost.Mana{cost.X, cost.R, cost.R})
			target.XValue = 3
			def := spellXCounterGapCard("X counter fixture", false)
			def.AdditionalCosts = []cost.Additional{{Kind: cost.AdditionalDiscard, Amount: 1}}
			def.StaticAbilities = []game.StaticAbility{{
				KeywordAbilities: []game.KeywordAbility{game.KickerKeyword{Cost: cost.Mana{cost.G}}},
			}}
			card := addCardToHand(g, game.Player1, def)
			discard := addCardToHand(g, game.Player1, vanillaCreature("Discard payment", 1, 1))
			setMainPhasePriority(g, game.Player1)
			g.Players[game.Player1].ManaPool.Add(mana.C, 5)
			g.Players[game.Player1].ManaPool.Add(mana.U, 1)
			targets := []game.Target{game.StackObjectTarget(target.ID)}
			unaffordable := action.CastKickedSpell(card, targets, 5, nil)
			assertPowerXCastRejected(t, engine, g, engine.legalActions(g, game.Player1), unaffordable)
			g.Players[game.Player1].ManaPool.Add(mana.G, 1)
			act := action.CastSpell(card, targets, 5, nil)
			if kicked {
				act = action.CastKickedSpell(card, targets, 5, nil)
			}
			assertPowerXCastRejected(t, engine, g, engine.legalActions(g, game.Player1),
				action.CastKickedSpell(card, targets, 4, nil))
			if !containsAction(engine.legalActions(g, game.Player1), act) || !engine.applyAction(g, game.Player1, act) {
				t.Fatal("affordable matching cast failed")
			}
			obj, _ := g.Stack.Peek()
			if obj.XValue != 5 || obj.KickerPaid != kicked ||
				g.Players[game.Player1].ManaPool.IsEmpty() != kicked ||
				!g.Players[game.Player1].Graveyard.Contains(discard) {
				t.Fatal("X, optional mana and required discard were not paid correctly")
			}
			engine.resolveTopOfStack(g, &TurnLog{})
			if _, remains := stackObjectByID(g, target.ID); remains {
				t.Fatal("matching spell was not countered")
			}
		})
	}
}

func TestStackSpellManaValueXBuybackDestinations(t *testing.T) {
	for _, outcome := range []string{"resolve", "fizzle", "counter"} {
		t.Run(outcome, func(t *testing.T) {
			g := game.NewGame([game.NumPlayers]game.PlayerConfig{})
			engine := NewEngine(nil)
			target := spellWithManaValue(g, game.Player2, cost.Mana{cost.X, cost.R, cost.R})
			target.XValue = 3
			card := addCardToHand(g, game.Player1, spellXCounterGapCard("X counter with buyback", true))
			setMainPhasePriority(g, game.Player1)
			g.Players[game.Player1].ManaPool.Add(mana.C, 8)
			g.Players[game.Player1].ManaPool.Add(mana.U, 1)
			agents := buybackAgents(t, true)
			if !engine.applyActionWithChoices(g, game.Player1, action.CastSpell(card,
				[]game.Target{game.StackObjectTarget(target.ID)}, 5, nil), agents, &TurnLog{}) {
				t.Fatal("buyback cast failed")
			}
			obj, _ := g.Stack.Peek()
			if !obj.BuybackPaid || obj.ManaSpentToCast != 9 {
				t.Fatal("buyback or X cost not paid")
			}
			if outcome == "counter" {
				if !counterStackObject(g, obj.ID) {
					t.Fatal("countering the buyback spell failed")
				}
			} else {
				if outcome == "fizzle" && !counterStackObject(g, target.ID) {
					t.Fatal("removing the target failed")
				}
				engine.resolveTopOfStackWithChoices(g, agents, &TurnLog{})
			}
			inHand := g.Players[game.Player1].Hand.Contains(card)
			inGraveyard := g.Players[game.Player1].Graveyard.Contains(card)
			if inHand != (outcome == "resolve") || inGraveyard != (outcome != "resolve") {
				t.Fatalf("buyback destination wrong after %s", outcome)
			}
			_, targetRemains := stackObjectByID(g, target.ID)
			if targetRemains != (outcome == "counter") {
				t.Fatalf("target stack presence wrong after %s", outcome)
			}
		})
	}
}
