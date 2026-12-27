package rules

import (
	"slices"
	"testing"

	"github.com/natefinch/council4/mtg/cardprogram"
	"github.com/natefinch/council4/mtg/game"
	"github.com/natefinch/council4/mtg/game/action"
	"github.com/natefinch/council4/mtg/game/cost"
	"github.com/natefinch/council4/mtg/game/id"
	"github.com/natefinch/council4/mtg/game/mana"
	"github.com/natefinch/council4/mtg/game/types"
	"github.com/natefinch/council4/mtg/game/zone"
	"github.com/natefinch/council4/opt"
)

// Source review: Return from Extinction, MH1 #104, Oracle
// 3937a96c-3be1-465d-98b6-1db67d2215e6, printing
// c6db664e-f0c4-4e60-add7-89b9f210cbc7 (pinned Oracle corpus). A {1}{B}
// sorcery chooses between returning one creature card from your graveyard
// and returning two from there that share a creature type, all to your hand.
// https://api.scryfall.com/cards/c6db664e-f0c4-4e60-add7-89b9f210cbc7/rulings:
// both 2019-06-14 WotC rulings reviewed; only creature subtypes count, and the
// surviving target compares against the departed card's subtypes as it left.
// Official CR effective 2026-11-06, linked by https://magic.wizards.com/en/rules:
// https://media.wizards.com/2026/downloads/MagicCompRules%2020261106.txt
// 109.2a, 115.1a/3/7, 205.3m, 307.1, 400.2/3/7, 601.2b/c/f/h/i, 608.2b/h,
// 700.2a/c, 702.73a, 707.10/10c: mode before legal targets, then payment;
// distinct target incarnations, effective creature types and departure LKI;
// illegal targets do not move, and copies inherit target slots and mode.
// This is a test-only spell, not a registry entry. The game uses actual
// default-registry creatures and effects to exercise the shared operation.
func sharedSubtypeScenario(t *testing.T) (*game.Game, *Engine, *game.CardDef) {
	t.Helper()
	ref := game.ProgramReference{ID: "test/graveyard-shared-creature-subtype", Version: "1"}
	catalog, err := cardprogram.NewCatalog([]cardprogram.Program{{Reference: ref, Resolve: func(ctx cardprogram.Context) error {
		cards, err := ctx.View().TargetCards()
		if err != nil {
			return err
		}
		_, err = ctx.MoveCards(cardprogram.CardPlacement{Cards: cards, Destination: zone.Hand})
		return err
	}}})
	if err != nil {
		t.Fatal(err)
	}
	single := game.TargetSpec{
		MinTargets: 1, MaxTargets: 1, Allow: game.TargetAllowCard, TargetZone: zone.Graveyard,
		Selection: opt.Val(game.Selection{RequiredTypes: []types.Card{types.Creature}, Controller: game.ControllerYou}),
	}
	pair := single
	pair.MinTargets, pair.MaxTargets, pair.ShareCreatureSubtype = 2, 2, true
	def := &game.CardDef{CardFace: game.CardFace{
		Name: "Graveyard subtype fixture", Types: []types.Card{types.Sorcery},
		ManaCost: opt.Val(cost.Mana{cost.O(1), cost.B}),
		SpellAbility: opt.Val(game.AbilityContent{MinModes: 1, MaxModes: 1, Modes: []game.Mode{
			{Program: ref, Targets: []game.TargetSpec{single}},
			{Program: ref, Targets: []game.TargetSpec{pair}},
		}}),
	}}
	if issues := game.ValidateCardDef(def); len(issues) != 0 {
		t.Fatalf("invalid shared-subtype fixture: %v", issues)
	}
	g := game.NewGame([game.NumPlayers]game.PlayerConfig{})
	setMainPhasePriority(g, game.Player1)
	return g, NewEngineWithPrograms(nil, catalog), def
}

func sharedSubtypeCard(t *testing.T, g *game.Game, owner game.PlayerID, name string) game.Target {
	t.Helper()
	return currentCardTarget(t, g, addCardToGraveyard(g, owner, productionChoiceCard(t, name)))
}

func sharedSubtypeMana(g *game.Game) {
	g.Players[game.Player1].ManaPool.Add(mana.B, 1)
	g.Players[game.Player1].ManaPool.Add(mana.C, 1)
}

func TestSharedCreatureSubtypeAnnouncement(t *testing.T) {
	for _, test := range []struct {
		name, first, second string
		mode                int
	}{
		{"UnrelatedPairOnlyOffersSingleMode", "Mogg Fanatic", "Llanowar Elves", 0},
		{"EquipmentSubtypeDoesNotCount", "Rabbit Battery", "Lizard Blades", 0},
		{"SharedGoblinSubtypeReturnsBoth", "Mogg Fanatic", "Raging Goblin", 1},
		{"ChangelingSharesGoblinSubtype", "Mogg Fanatic", "Universal Automaton", 1},
	} {
		t.Run(test.name, func(t *testing.T) {
			g, engine, def := sharedSubtypeScenario(t)
			first := sharedSubtypeCard(t, g, game.Player1, test.first)
			second := sharedSubtypeCard(t, g, game.Player1, test.second)
			other := sharedSubtypeCard(t, g, game.Player2, "Raging Goblin")
			noncreature := sharedSubtypeCard(t, g, game.Player1, "Cremate")
			spell := addCardToHand(g, game.Player1, def)
			pair := action.CastSpell(spell, []game.Target{first, second}, 0, []int{1})
			cast := pair
			if test.mode == 0 {
				cast = action.CastSpell(spell, []game.Target{first}, 0, []int{0})
			}
			reject := func(act action.Action) {
				t.Helper()
				if containsAction(engine.legalActions(g, game.Player1), act) || engine.applyAction(g, game.Player1, act) {
					t.Fatalf("offered or accepted illegal announcement: %+v", act)
				}
			}
			reject(cast) // Unaffordable, even though its targets are legal.
			sharedSubtypeMana(g)
			g.Turn.Phase, g.Turn.Step = game.PhaseBeginning, game.StepUpkeep
			reject(cast)
			setMainPhasePriority(g, game.Player1)
			occupied := g.Clone()
			addEffectSpellToStack(occupied, game.Player1, game.GainLife{Player: game.ControllerReference(), Amount: game.Fixed(1)}, nil)
			if containsAction(engine.legalActions(occupied, game.Player1), cast) || engine.applyAction(occupied, game.Player1, cast) {
				t.Fatal("sorcery offered or accepted with a nonempty stack")
			}
			reject(action.CastSpell(spell, []game.Target{first, other}, 0, []int{1}))
			reject(action.CastSpell(spell, []game.Target{first, noncreature}, 0, []int{1}))
			reject(action.CastSpell(spell, []game.Target{first, game.CardTarget(first.CardID)}, 0, []int{1}))
			if test.mode == 0 {
				reject(pair)
				for _, option := range engine.legalActions(g, game.Player1) {
					if payload, ok := option.CastSpellPayload(); ok && payload.CardID == spell && !slices.Equal(payload.ChosenModes, []int{0}) {
						t.Fatal("only the single-card mode should have a legal announcement")
					}
				}
			}
			player := g.Players[game.Player1]
			if !player.Hand.Contains(spell) || player.ManaPool.Total() != 2 || !g.Stack.IsEmpty() {
				t.Fatal("rejected casting changed spell source, payment, or stack")
			}
			if !containsAction(engine.legalActions(g, game.Player1), cast) || !engine.applyAction(g, game.Player1, cast) {
				t.Fatal("legal mode and targets were not offered and accepted")
			}
			obj, ok := g.Stack.Peek()
			if !ok || !slices.Equal(obj.ChosenModes, []int{test.mode}) || player.ManaPool.Total() != 0 ||
				!player.Graveyard.Contains(first.CardID) || !player.Graveyard.Contains(second.CardID) {
				t.Fatal("cast should pay and announce on the stack before moving targets")
			}
			engine.resolveTopOfStack(g, &TurnLog{})
			if !player.Hand.Contains(first.CardID) || player.Hand.Contains(second.CardID) != (test.mode == 1) || !player.Graveyard.Contains(spell) {
				t.Fatal("modal spell moved the wrong cards")
			}
		})
	}
}

func TestSharedCreatureSubtypeDepartureAndResolution(t *testing.T) {
	for _, route := range []string{
		"LeavesBeforeLosingTypes", "LeavesAfterLosingTypes", "NeitherLeavesButTypesChange",
		"ReentersAndLeavesAgain", "BothLeave", "CastPartnerFromGraveyard", "DelveExilesPartner",
	} {
		t.Run(route, func(t *testing.T) {
			g, engine, def := sharedSubtypeScenario(t)
			nexus := addCombatPermanent(g, game.Player1, productionChoiceCard(t, "Maskwood Nexus"))
			second := sharedSubtypeCard(t, g, game.Player1, "Llanowar Elves")
			first := sharedSubtypeCard(t, g, game.Player1, "Gravecrawler")
			sharedSubtypeMana(g)
			spell := addCardToHand(g, game.Player1, def)
			if !engine.applyAction(g, game.Player1, action.CastSpell(spell, []game.Target{first, second}, 0, []int{1})) {
				t.Fatal("Nexus should make both cards every creature type when announcing")
			}
			removeNexus := func() {
				t.Helper()
				if _, ok := destroyPermanent(g, nexus.ObjectID); !ok {
					t.Fatal("could not destroy Maskwood Nexus")
				}
			}
			move := func(card id.ID, from, to zone.Type) {
				t.Helper()
				if !moveCardBetweenZones(g, game.Player1, card, from, to) {
					t.Fatalf("failed to move %v from %v to %v", card, from, to)
				}
			}
			switch route {
			case "LeavesBeforeLosingTypes", "ReentersAndLeavesAgain":
				move(first.CardID, zone.Graveyard, zone.Exile)
				removeNexus()
				if route == "ReentersAndLeavesAgain" {
					move(first.CardID, zone.Exile, zone.Graveyard)
					move(first.CardID, zone.Graveyard, zone.Hand)
					move(first.CardID, zone.Hand, zone.Graveyard)
				}
			case "LeavesAfterLosingTypes":
				removeNexus()
				move(first.CardID, zone.Graveyard, zone.Exile)
			case "NeitherLeavesButTypesChange":
				removeNexus()
			case "BothLeave":
				move(first.CardID, zone.Graveyard, zone.Exile)
				move(second.CardID, zone.Graveyard, zone.Exile)
			case "CastPartnerFromGraveyard":
				cast := action.CastSpellAction{CardID: first.CardID, SourceZone: zone.Graveyard}
				player := g.Players[game.Player1]
				if !engine.castFreeOption(g, player, game.Player1, g.CardInstances[first.CardID], cast, false, [game.NumPlayers]PlayerAgent{}, &TurnLog{}) {
					t.Fatal("effect could not cast the partner from the graveyard")
				}
				engine.resolveTopOfStack(g, &TurnLog{})
				removeNexus()
			case "DelveExilesPartner":
				victim := addCombatPermanent(g, game.Player2, productionChoiceCard(t, "Mogg Fanatic"))
				response := addCardToHand(g, game.Player1, productionChoiceCard(t, "Murderous Cut"))
				player := g.Players[game.Player1]
				player.ManaPool.Add(mana.B, 1)
				player.ManaPool.Add(mana.C, 3)
				if !engine.applyAction(g, game.Player1, action.CastSpell(response, []game.Target{game.PermanentTarget(victim.ObjectID)}, 0, nil)) ||
					!player.Exile.Contains(first.CardID) || !player.Graveyard.Contains(second.CardID) {
					t.Fatal("delve should exile one targeted card while the modal spell is pending")
				}
				engine.resolveTopOfStack(g, &TurnLog{})
				removeNexus()
			}
			wantSurvivor := route == "LeavesBeforeLosingTypes" || route == "ReentersAndLeavesAgain" ||
				route == "CastPartnerFromGraveyard" || route == "DelveExilesPartner"
			for _, state := range []*game.Game{g.Clone(), g} {
				log := &TurnLog{}
				engine.resolveTopOfStack(state, log)
				player := state.Players[game.Player1]
				if player.Hand.Contains(first.CardID) || player.Hand.Contains(second.CardID) != wantSurvivor ||
					(route == "ReentersAndLeavesAgain" && !player.Graveyard.Contains(first.CardID)) {
					t.Fatalf("returned wrong target incarnations; want surviving Elf=%v", wantSurvivor)
				}
				if len(log.Resolves) != 1 || (log.Resolves[0].Result == "countered by rules") == wantSurvivor {
					t.Fatalf("expected rules counter=%v, got %+v", !wantSurvivor, log.Resolves)
				}
			}
		})
	}
}

func TestSharedCreatureSubtypeStackCopies(t *testing.T) {
	for _, route := range []string{"RetargetCopy", "RetargetNewIncarnation", "StormKeepsIllegalOriginalSlot"} {
		t.Run(route, func(t *testing.T) {
			g, engine, def := sharedSubtypeScenario(t)
			first := sharedSubtypeCard(t, g, game.Player1, "Mogg Fanatic")
			second := sharedSubtypeCard(t, g, game.Player1, "Raging Goblin")
			third := sharedSubtypeCard(t, g, game.Player1, "Raging Goblin")
			wrong := sharedSubtypeCard(t, g, game.Player1, "Llanowar Elves")
			if route == "StormKeepsIllegalOriginalSlot" {
				def.StaticAbilities = []game.StaticAbility{game.StormStaticBody}
				prior := addCardToHand(g, game.Player1, simpleGainLifeInstant("Prior spell"))
				if !engine.applyAction(g, game.Player1, action.CastSpell(prior, nil, 0, nil)) {
					t.Fatal("could not cast prior spell for storm")
				}
				engine.resolveTopOfStack(g, &TurnLog{})
			}
			sharedSubtypeMana(g)
			spell := addCardToHand(g, game.Player1, def)
			if !engine.applyAction(g, game.Player1, action.CastSpell(spell, []game.Target{first, second}, 0, []int{1})) {
				t.Fatal("could not cast the pair mode")
			}
			original, _ := g.Stack.Peek()
			if route == "StormKeepsIllegalOriginalSlot" {
				engine.putTriggeredAbilitiesOnStack(g)
			} else {
				addEffectSpellToStack(g, game.Player1, game.CopyStackObject{
					Object: game.TargetStackObjectReference(0), MayChooseNewTargets: true,
				}, []game.Target{game.StackObjectTarget(original.ID)})
			}
			if !moveCardBetweenZones(g, game.Player1, first.CardID, zone.Graveyard, zone.Exile) {
				t.Fatal("failed to exile the first target in response")
			}
			want := second
			if route == "RetargetCopy" {
				want = third
			} else if route == "RetargetNewIncarnation" {
				if !moveCardBetweenZones(g, game.Player1, first.CardID, zone.Exile, zone.Graveyard) {
					t.Fatal("failed to bring the first card back to the graveyard")
				}
				want = currentCardTarget(t, g, first.CardID)
			}
			agent := &authoredCopyChoiceAgent{choose: func(req game.ChoiceRequest) []int {
				if req.Kind != game.ChoiceTarget {
					return req.DefaultSelection
				}
				for _, option := range req.Options {
					if slices.Contains(option.Targets, wrong) {
						t.Fatal("copy offered an unrelated Elf even though no partner shared its type")
					}
				}
				return chooseAuthoredTargets(t, req, first, want)
			}}
			count := spellCastEventCount(g)
			run := func(state *game.Game, agents [game.NumPlayers]PlayerAgent, log *TurnLog) {
				t.Helper()
				engine.resolveTopOfStackWithChoices(state, agents, log)
				copyObj, ok := state.Stack.Peek()
				if !ok || !copyObj.Copy || !slices.Equal(copyObj.ChosenModes, []int{1}) ||
					!slices.Equal(copyObj.Targets, []game.Target{first, want}) || spellCastEventCount(state) != count {
					t.Fatalf("copy did not preserve mode, target slots and cast count: %+v", copyObj)
				}
				engine.resolveTopOfStack(state, log)
				player := state.Players[game.Player1]
				if !player.Hand.Contains(want.CardID) || player.Exile.Contains(first.CardID) != (want.CardID != first.CardID) ||
					player.Hand.Contains(second.CardID) != (want == second) {
					t.Fatal("copy returned the wrong target")
				}
				remaining, ok := state.Stack.Peek()
				if !ok || !slices.Equal(remaining.Targets, []game.Target{first, second}) {
					t.Fatal("the copy changed the original's targets")
				}
			}
			replay, log := g.Clone(), &TurnLog{}
			run(g, [game.NumPlayers]PlayerAgent{game.Player1: agent}, log)
			if len(log.Choices) == 0 {
				t.Fatal("copy did not record a retarget choice")
			}
			run(replay, replayAgentsFromTurnLog(log), &TurnLog{})
		})
	}
}

func TestSharedCreatureSubtypeChangeTargetsChecksFinalPair(t *testing.T) {
	g, engine, def := sharedSubtypeScenario(t)
	first := sharedSubtypeCard(t, g, game.Player1, "Mogg Fanatic")
	second := sharedSubtypeCard(t, g, game.Player1, "Raging Goblin")
	elf1 := sharedSubtypeCard(t, g, game.Player1, "Llanowar Elves")
	elf2 := sharedSubtypeCard(t, g, game.Player1, "Llanowar Elves")
	sharedSubtypeMana(g)
	spell := addCardToHand(g, game.Player1, def)
	if !engine.applyAction(g, game.Player1, action.CastSpell(spell, []game.Target{first, second}, 0, []int{1})) {
		t.Fatal("could not cast the pair mode")
	}
	obj, _ := g.Stack.Peek()
	agent := &authoredCopyChoiceAgent{choose: func(req game.ChoiceRequest) []int {
		for _, option := range req.Options {
			if slices.Contains(option.Targets, elf1) != slices.Contains(option.Targets, elf2) {
				t.Fatal("offered a mixed pair when changing both targets")
			}
		}
		return chooseAuthoredTargets(t, req, elf1, elf2)
	}}
	if !engine.retargetStackObjectChoice(g, game.Player1, obj, [game.NumPlayers]PlayerAgent{game.Player1: agent}, &TurnLog{}) {
		t.Fatal("could not change both targets to a legal final pair")
	}
	engine.resolveTopOfStack(g, &TurnLog{})
	player := g.Players[game.Player1]
	if !player.Hand.Contains(elf1.CardID) || !player.Hand.Contains(elf2.CardID) || player.Hand.Contains(first.CardID) || player.Hand.Contains(second.CardID) {
		t.Fatal("changed target set did not resolve")
	}
}

func TestSharedCreatureSubtypeFreeCastsFromExile(t *testing.T) {
	for _, route := range []string{"Card", "CardCopy"} {
		t.Run(route, func(t *testing.T) {
			g, engine, def := sharedSubtypeScenario(t)
			first := sharedSubtypeCard(t, g, game.Player1, "Mogg Fanatic")
			spell := addExiledInstant(g, game.Player1, def)
			player := g.Players[game.Player1]
			cast := action.CastSpellAction{CardID: spell, SourceZone: zone.Exile, ChosenModes: []int{1}}
			apply := func() bool {
				return engine.castFreeOptionWithCopy(g, player, game.Player1, g.CardInstances[spell], cast, false, route == "CardCopy",
					[game.NumPlayers]PlayerAgent{}, &TurnLog{})
			}
			sharedSubtypeCard(t, g, game.Player1, "Llanowar Elves")
			if apply() || spellCastEventCount(g) != 0 || !player.Exile.Contains(spell) {
				t.Fatal("effect cast an illegal pair mode")
			}
			match := sharedSubtypeCard(t, g, game.Player1, "Raging Goblin")
			if !apply() || spellCastEventCount(g) != 1 {
				t.Fatal("effect could not cast the legal pair mode as a real cast")
			}
			engine.resolveTopOfStack(g, &TurnLog{})
			if !player.Hand.Contains(first.CardID) || !player.Hand.Contains(match.CardID) ||
				player.Exile.Contains(spell) != (route == "CardCopy") || player.Graveyard.Contains(spell) != (route == "Card") {
				t.Fatal("effect cast returned the wrong cards or moved the original incorrectly")
			}
		})
	}
}
