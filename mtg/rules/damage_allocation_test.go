package rules

import (
	"reflect"
	"slices"
	"strings"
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

// Source review: #3236's unregistered Engine fixtures represent Embolden
// (9904873c-7669-4485-b380-f28ff529b45c; {2}{W}, four prevention shields,
// flashback {1}{W}) and Remedy (c644f190-63e5-4496-8612-bbe7be91afc9;
// {1}{W}, five prevention shields). Each divides prevention of the next damage
// this turn among any number of targets. Exact Oracle from pinned
// 6da9ced0e19bd384771ab8f14051cc45a8dc90302082b875fa6e039d2399a1b4;
// complete handoff rulings (Scryfall, WotC 2021-03-19 and 2022-12-08):
// https://api.scryfall.com/cards/36848fb0-4070-40cf-b24a-2e8f47c5ebc3/rulings
// https://api.scryfall.com/cards/9700fe0e-bf71-463b-ad7b-34831c7f9e99/rulings
// Remedy specifies announcement, positive shares, and loss of illegal shares;
// the affected player/controller orders applicable prevention. Embolden's
// flashback exiles it whether it resolves or not.
// Official CR effective November 6, 2026, linked from magic.wizards.com/en/rules:
// https://media.wizards.com/2026/downloads/MagicCompRules%2020261106.txt
// 107.1c, 115.1a, 115.3–4, 601.2b–i, 608.2b/g, 611.2a, 615.1–7,
// 616.1, 514.2, 702.34a: announce targets and positive shares before payment;
// leave an illegal target's share unused; prevent later damage until cleanup.
// 115.7d/e, 707.10/c, 707.12, 702.40a, 723.3c: copy the original division
// by slot, even on retargeting; casting a card copy is a fresh announcement.

func allocationSpec(total int) game.TargetSpec {
	return game.TargetSpec{
		MaxTargets: total, DamageDivision: total, Constraint: "any target",
		Allow: game.TargetAllowPermanent | game.TargetAllowPlayer,
		Selection: opt.Val(game.Selection{
			RequiredTypesAny: []types.Card{types.Creature, types.Planeswalker, types.Battle},
		}),
	}
}

func allocationTestSpell(specs []game.TargetSpec, instructions ...game.Instruction) *game.CardDef {
	return &game.CardDef{CardFace: game.CardFace{
		Name: "Allocation test spell", Types: []types.Card{types.Instant}, ManaCost: opt.Val(cost.Mana{cost.W}),
		SpellAbility: opt.Val(game.Mode{Targets: specs, Sequence: instructions}.Ability()),
	}}
}

func allocationPrevention(spec int) game.PreventDamage {
	return game.PreventDamage{AnyTarget: game.AnyTargetDamageRecipient(spec), Divided: true}
}

func allocationDamage(spec, total int) game.Damage {
	return game.Damage{Amount: game.Fixed(total), Recipient: game.AnyTargetDamageRecipient(spec), Divided: true}
}

func allocationAgents(player game.PlayerID, choose func(game.ChoiceRequest) []int) (agents [game.NumPlayers]PlayerAgent) {
	agents[player] = &authoredCopyChoiceAgent{choose: choose}
	return agents
}

func allocationAnswer(answer ...int) [game.NumPlayers]PlayerAgent {
	return allocationAgents(game.Player1, func(req game.ChoiceRequest) []int {
		if req.Kind == game.ChoiceDamageAllocation {
			return answer
		}
		return req.DefaultSelection
	})
}

func requireAllocationChoices(t *testing.T, log *TurnLog, want int) {
	t.Helper()
	got := 0
	for _, choice := range log.Choices {
		if choice.Request.Kind == game.ChoiceDamageAllocation {
			got++
		}
	}
	if got != want {
		t.Fatalf("allocation choices = %d, want %d (choices: %v)", got, want, log.Choices)
	}
}

func castAllocationResponse(t *testing.T, e *Engine, g *game.Game, targets []game.Target, instructions ...game.Instruction) {
	t.Helper()
	spec := game.TargetSpec{MinTargets: len(targets), MaxTargets: len(targets), Allow: game.TargetAllowPermanent}
	def := allocationTestSpell([]game.TargetSpec{spec}, instructions...)
	def.Name = "Allocation test response"
	def.ManaCost = opt.Val(cost.Mana{cost.O(0)})
	card := addCardToHand(g, game.Player2, def)
	g.Turn.PriorityPlayer = game.Player2
	if !e.applyAction(g, game.Player2, action.CastSpell(card, targets, 0, nil)) {
		t.Fatal("response failed to cast")
	}
	e.resolveTopOfStack(g, &TurnLog{})
}

func TestAnnouncedDamageAllocationValidation(t *testing.T) {
	for _, tc := range []struct {
		name     string
		response []int
	}{
		{"zero share", []int{0, 0, 0, 0}},
		{"wrong sum", []int{0, 0, 1}},
		{"unknown slot", []int{0, 0, 1, 2}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			g, e := castCopyProvenanceGame(), NewEngine(nil)
			def := allocationTestSpell([]game.TargetSpec{allocationSpec(4)}, game.Instruction{Primitive: allocationDamage(0, 4)})
			card := addCardToHand(g, game.Player1, def)
			g.Players[game.Player1].ManaPool.Add(mana.W, 1)
			creature := addCombatPermanent(g, game.Player2, vanillaCreature("Divided target", 20, 20))
			player := g.Players[game.Player3]
			startLife := player.Life
			targets := []game.Target{game.PermanentTarget(creature.ObjectID), game.PlayerTarget(player.ID)}
			log := &TurnLog{}
			if !e.applyActionWithChoices(g, game.Player1, action.CastSpell(card, targets, 0, nil), allocationAnswer(tc.response...), log) {
				t.Fatal("invalid agent answer should use the normal validated fallback")
			}
			requireAllocationChoices(t, log, 1)
			if !slices.ContainsFunc(log.Choices, func(c game.ChoiceDecision) bool {
				return c.Request.Kind == game.ChoiceDamageAllocation && c.UsedFallback && slices.Equal(c.Selected, []int{0, 1, 1, 1})
			}) {
				t.Fatal("incorrect allocation was not replaced with the legal default")
			}
			resolution := &TurnLog{}
			e.resolveTopOfStackWithChoices(g, allocationAnswer(0, 0, 0, 1), resolution)
			requireAllocationChoices(t, resolution, 0)
			if creature.MarkedDamage != 1 || player.Life != startLife-3 {
				t.Fatal("resolution did not use the fallback split fixed at announcement")
			}
		})
	}
}

func TestAnnouncedDamageAllocationConditionalModes(t *testing.T) {
	for _, policy := range []string{"paid", "declined", "unaffordable"} {
		t.Run(policy, func(t *testing.T) {
			g, e := castCopyProvenanceGame(), NewEngine(nil)
			def := allocationTestSpell(nil)
			def.StaticAbilities = []game.StaticAbility{{
				KeywordAbilities: []game.KeywordAbility{game.KickerKeyword{Cost: cost.Mana{cost.R}}},
			}}
			def.AdditionalCosts = []cost.Additional{
				{Kind: cost.AdditionalSacrifice, Amount: 1, MatchPermanentType: true, PermanentType: types.Creature, ChoiceGroup: 1},
				{Kind: cost.AdditionalPayLife, Amount: 2, ChoiceGroup: 1},
			}
			// Resolution mode 1 sees the shared spec and its own local specs,
			// not mode 0's target. The inactive base gate reserves ordinal 2.
			onePlayer := game.TargetSpec{MinTargets: 1, MaxTargets: 1, Allow: game.TargetAllowPlayer}
			baseOnly := onePlayer
			baseOnly.Gate = game.TargetGateSpellNotKicked
			split := allocationSpec(5)
			split.Gate = game.TargetGateSpellKicked
			split.MinTargets = 2
			def.SpellAbility = opt.Val(game.AbilityContent{
				MinModes: 2, MaxModes: 2, SharedTargets: []game.TargetSpec{onePlayer},
				Modes: []game.Mode{
					{Targets: []game.TargetSpec{onePlayer}, Sequence: []game.Instruction{{
						Primitive: game.GainLife{Player: game.TargetPlayerReference(1), Amount: game.Fixed(1)},
					}}},
					{Targets: []game.TargetSpec{onePlayer, baseOnly, split}, Sequence: []game.Instruction{{
						Primitive: allocationDamage(3, 5),
						Condition: opt.Val(game.EffectCondition{Condition: opt.Val(game.Condition{SpellWasKicked: true})}),
					}}},
				},
			})
			if issues := game.ValidateCardDef(def); len(issues) != 0 {
				t.Fatalf("conditional divided mode was not admitted: %v", issues)
			}
			sacrifice := addCombatPermanent(g, game.Player1, vanillaCreature("Cost creature", 1, 1))
			creature := addCombatPermanent(g, game.Player3, vanillaCreature("Damage recipient", 20, 20))
			card := addCardToHand(g, game.Player1, def)
			pool := &g.Players[game.Player1].ManaPool
			pool.Add(mana.W, 1)
			if policy != "unaffordable" {
				pool.Add(mana.R, 1)
			}
			targets := []game.Target{game.PlayerTarget(game.Player1), game.PlayerTarget(game.Player2), game.PlayerTarget(game.Player3)}
			if policy != "declined" {
				targets = append(targets, game.PermanentTarget(creature.ObjectID), game.PlayerTarget(game.Player4))
			} else {
				targets = append(targets, game.PlayerTarget(game.Player4))
			}
			log := &TurnLog{}
			cast := action.CastSpell(card, targets, 0, []int{0, 1})
			if policy != "declined" {
				cast = action.CastKickedSpell(card, targets, 0, []int{0, 1})
			}
			agents := allocationAgents(game.Player1, func(req game.ChoiceRequest) []int {
				if req.Kind != game.ChoiceDamageAllocation {
					return req.DefaultSelection
				}
				if _, ok := permanentByObjectID(g, sacrifice.ObjectID); !ok || pool.Total() != 2 {
					t.Fatal("division came after paying combined costs")
				}
				if len(req.Options) != 2 || req.Options[0].Label != "Damage recipient" {
					t.Fatalf("allocation was not scoped to the gated spec: %+v", req.Options)
				}
				return []int{0, 0, 0, 1, 1}
			})
			castOK := e.applyActionWithChoices(g, game.Player1, cast, agents, log)
			if policy == "unaffordable" {
				requireAllocationChoices(t, log, 0)
				if castOK || !g.Stack.IsEmpty() || !g.Players[game.Player1].Hand.Contains(card) || pool.Total() != 1 ||
					spellCastEventCount(g) != 0 {
					t.Fatal("unaffordable kicked spell mutated cast state")
				}
				if _, ok := permanentByObjectID(g, sacrifice.ObjectID); !ok {
					t.Fatal("unaffordable spell sacrificed a permanent")
				}
				return
			}
			if !castOK {
				t.Fatal("modal spell failed to cast")
			}
			wantChoices, wantRemaining, wantPermanent, wantPlayer := 0, 1, 0, 0
			if policy == "paid" {
				wantChoices, wantRemaining, wantPermanent, wantPlayer = 1, 0, 3, 2
			}
			requireAllocationChoices(t, log, wantChoices)
			if _, ok := permanentByObjectID(g, sacrifice.ObjectID); ok || pool.Total() != wantRemaining {
				t.Fatal("cast did not pay both required costs on its chosen branch")
			}
			if policy == "paid" {
				stack := NewObservation(g, game.Player2).Stack()
				if len(stack) != 1 || !slices.Equal(stack[0].TargetDamageShares, []int{0, 0, 0, 3, 2}) {
					t.Fatalf("opponent cannot see the public allocation by target: %v", stack)
				}
				stack[0].TargetDamageShares[3] = 99
			}
			life2, life4 := g.Players[game.Player2].Life, g.Players[game.Player4].Life
			resolving := &TurnLog{}
			e.resolveTopOfStackWithChoices(g, agents, resolving)
			requireAllocationChoices(t, resolving, 0)
			if g.Players[game.Player2].Life != life2+1 || creature.MarkedDamage != wantPermanent ||
				g.Players[game.Player4].Life != life4-wantPlayer {
				t.Fatal("modal resolution applied a branch or mode's effect to the wrong targets")
			}
		})
	}
}

func TestAnnouncedDamageAllocationStorm(t *testing.T) {
	g, e := castCopyProvenanceGame(), NewEngine(nil)
	prior := addCardToHand(g, game.Player1, simpleGainLifeInstant("Prior cast"))
	if !e.applyAction(g, game.Player1, action.CastSpell(prior, nil, 0, nil)) {
		t.Fatal("prior cast failed")
	}
	e.resolveTopOfStack(g, &TurnLog{})
	def := allocationTestSpell([]game.TargetSpec{allocationSpec(4)}, game.Instruction{Primitive: allocationDamage(0, 4)})
	def.StaticAbilities = []game.StaticAbility{game.StormStaticBody}
	card := addCardToHand(g, game.Player1, def)
	g.Players[game.Player1].ManaPool.Add(mana.W, 1)
	target := addCombatPermanent(g, game.Player2, vanillaCreature("Storm target", 20, 20))
	targets := []game.Target{game.PermanentTarget(target.ObjectID), game.PlayerTarget(game.Player3)}
	player := g.Players[game.Player3]
	life := player.Life
	log := &TurnLog{}
	agents := allocationAnswer(0, 0, 0, 1)
	if !e.applyActionWithChoices(g, game.Player1, action.CastSpell(card, targets, 0, nil), agents, log) ||
		!e.putTriggeredAbilitiesOnStackWithChoices(g, agents, log) {
		t.Fatal("divided storm spell did not cast and trigger")
	}
	original := g.Stack.Objects()[0]
	trigger, _ := g.Stack.Peek()
	if !isStormTrigger(trigger) || trigger.TriggerEvent.SpellsCastBeforeThisTurn != opt.Val(1) {
		t.Fatal("storm did not see the earlier cast")
	}
	if !counterStackObject(g, original.ID) {
		t.Fatal("countering the original before storm resolved failed")
	}
	e.resolveTopOfStackWithChoices(g, agents, log)
	copy, ok := g.Stack.Peek()
	if !ok || !copy.Copy || copy.CastCopy || copy.ID == original.ID ||
		g.Stack.Size() != 1 || spellCastEventCount(g) != 2 {
		t.Fatal("storm failed to create its one non-cast copy of the countered original")
	}
	e.resolveTopOfStackWithChoices(g, agents, log)
	requireAllocationChoices(t, log, 1)
	if target.MarkedDamage != 3 || player.Life != life-1 {
		t.Fatal("storm copy did not retain the countered spell's split")
	}
}

func TestAnnouncedDamageAllocationCastRoutes(t *testing.T) {
	for _, route := range []string{"free exile", "cast copy from exile", "prepared"} {
		t.Run(route, func(t *testing.T) {
			g, e := castCopyProvenanceGame(), NewEngine(nil)
			target := addCombatPermanent(g, game.Player2, vanillaCreature("Cast target", 20, 20))
			targets := []game.Target{game.PermanentTarget(target.ObjectID), game.PlayerTarget(game.Player3)}
			def := allocationTestSpell([]game.TargetSpec{allocationSpec(4)}, game.Instruction{Primitive: allocationDamage(0, 4)})
			if route == "cast copy from exile" {
				def.AdditionalCosts = []cost.Additional{{Kind: cost.AdditionalPayLife, Amount: 2}}
			}
			caster := g.Players[game.Player1]
			lifeBeforeCast := caster.Life
			log := &TurnLog{}
			agents := allocationAnswer(0, 0, 0, 1)
			var origin id.ID
			var castOK bool
			if route == "prepared" {
				originDef := prepareCard()
				originDef.Alternate = opt.Val(def.CardFace)
				permanent := addPreparedPermanent(g, game.Player1, originDef)
				origin = permanent.CardInstanceID
				g.Turn.PriorityPlayer = game.Player1
				castOK = e.applyActionWithChoices(g, game.Player1,
					action.CastSpellFaceFromZone(origin, zone.Battlefield, game.FaceAlternate, targets, 0, nil), agents, log)
				if permanent.Prepared {
					t.Fatal("cast prepared face should leave the source unprepared")
				}
			} else {
				origin = addCardToExile(g, game.Player1, def)
				card, _ := g.GetCardInstance(origin)
				castOK = e.castFreeOptionWithCopy(g, g.Players[game.Player1], game.Player1, card, action.CastSpellAction{
					CardID: origin, SourceZone: zone.Exile, Targets: targets,
				}, false, route == "cast copy from exile", agents, log)
			}
			if !castOK {
				t.Fatal("route failed to cast")
			}
			top, _ := g.Stack.Peek()
			if top.CastCopy != (route != "free exile") || spellCastEvents(g, top.ID) != 1 {
				t.Fatal("route did not count the spell as genuinely cast")
			}
			if route == "cast copy from exile" && (!caster.Exile.Contains(origin) || caster.Life != lifeBeforeCast-2) {
				t.Fatal("casting the copy must preserve the exiled card and pay the additional cost")
			}
			life := g.Players[game.Player3].Life
			e.resolveTopOfStackWithChoices(g, agents, log)
			requireAllocationChoices(t, log, 1)
			if target.MarkedDamage != 3 || g.Players[game.Player3].Life != life-1 {
				t.Fatal("effect didn't use the route's announced allocation")
			}
		})
	}
}

func TestAnnouncedDamageAllocationResolvingCopy(t *testing.T) {
	g, e := castCopyProvenanceGame(), NewEngine(nil)
	def := allocationTestSpell(nil)
	def.SpellAbility = opt.Val(game.AbilityContent{MinModes: 2, MaxModes: 2, Modes: []game.Mode{
		{
			Targets: []game.TargetSpec{{MinTargets: 1, MaxTargets: 1, Allow: game.TargetAllowPlayer}},
			Sequence: []game.Instruction{
				{Primitive: game.CopyStackObject{Object: game.ResolvingStackObjectReference()},
					Condition: opt.Val(game.EffectCondition{Condition: opt.Val(game.Condition{CastFromZone: opt.Val(zone.Hand)})})},
			},
		},
		{
			Targets:  []game.TargetSpec{allocationSpec(4)},
			Sequence: []game.Instruction{{Primitive: allocationDamage(0, 4)}},
		},
	}})
	card := addCardToHand(g, game.Player1, def)
	g.Players[game.Player1].ManaPool.Add(mana.W, 1)
	target := addCombatPermanent(g, game.Player2, vanillaCreature("Copy while resolving target", 20, 20))
	player := g.Players[game.Player3]
	life := player.Life
	targets := []game.Target{game.PlayerTarget(game.Player1), game.PermanentTarget(target.ObjectID), game.PlayerTarget(player.ID)}
	log := &TurnLog{}
	agents := allocationAnswer(0, 0, 0, 1)
	if !e.applyActionWithChoices(g, game.Player1, action.CastSpell(card, targets, 0, []int{0, 1}), agents, log) {
		t.Fatal("self-copy spell did not cast")
	}
	e.resolveTopOfStackWithChoices(g, agents, log)
	copy, ok := g.Stack.Peek()
	if !ok || !copy.Copy || !sameTargetObjects(copy.Targets, targets) {
		t.Fatal("copy inherited only the mode currently resolving, not the full announcement")
	}
	e.resolveTopOfStackWithChoices(g, agents, log)
	requireAllocationChoices(t, log, 1)
	if !g.Stack.IsEmpty() || target.MarkedDamage != 6 || player.Life != life-2 {
		t.Fatal("resolving spell and copy did not each apply the announced allocation")
	}
}

func TestAnnouncedDamageAllocationPreventionProgram(t *testing.T) {
	g := castCopyProvenanceGame()
	def := allocationTestSpell(nil)
	ref := game.ProgramReference{ID: "test/divided-prevention", Version: "1"}
	def.SpellAbility = opt.Val(game.Mode{Targets: []game.TargetSpec{allocationSpec(4)}, Program: ref}.Ability())
	catalog, err := cardprogram.NewCatalog([]cardprogram.Program{{Reference: ref, Resolve: func(ctx cardprogram.Context) error {
		_, err := ctx.Execute(allocationPrevention(0))
		return err
	}}})
	if err != nil {
		t.Fatal(err)
	}
	e := NewEngineWithPrograms(nil, catalog)
	card := addCardToHand(g, game.Player1, def)
	g.Players[game.Player1].ManaPool.Add(mana.W, 1)
	permanent := addCombatPermanent(g, game.Player2, vanillaCreature("Shielded creature", 20, 20))
	targets := []game.Target{game.PermanentTarget(permanent.ObjectID), game.PlayerTarget(game.Player3)}
	log := &TurnLog{}
	agents := allocationAnswer(0, 0, 0, 1)
	if !e.applyActionWithChoices(g, game.Player1, action.CastSpell(card, targets, 0, nil), agents, log) {
		t.Fatal("authored division fixture didn't cast")
	}
	e.resolveTopOfStackWithChoices(g, agents, log)
	requireAllocationChoices(t, log, 1)
	if got := dealPermanentDamage(g, card, 0, game.Player2, permanent, 2, false); got != 0 {
		t.Fatalf("damage to shielded permanent = %d, want 0", got)
	}
	if len(g.PreventionShields) != 2 {
		t.Fatal("both partially used and unused shields should persist within the turn")
	}
	e.runCleanupStep(g, agents, log)
	if got := dealPermanentDamage(g, card, 0, game.Player2, permanent, 2, false); got != 2 ||
		len(g.PreventionShields) != 0 {
		t.Fatal("partially used and unused shields did not expire at cleanup")
	}
}

func TestAnnouncedDamageAllocationCopyAndReplay(t *testing.T) {
	g, e := castCopyProvenanceGame(), NewEngine(nil)
	first := addCombatPermanent(g, game.Player1, vanillaCreature("Original recipient", 20, 20))
	second := addCombatPermanent(g, game.Player3, vanillaCreature("New recipient", 20, 20))
	def := allocationTestSpell([]game.TargetSpec{allocationSpec(4)}, game.Instruction{Primitive: allocationDamage(0, 4)})
	card := addCardToHand(g, game.Player1, def)
	g.Players[game.Player1].ManaPool.Add(mana.W, 1)
	targets := []game.Target{game.PermanentTarget(first.ObjectID), game.PlayerTarget(game.Player4)}
	retarget := []game.Target{game.PermanentTarget(second.ObjectID), targets[1]}
	before := g.Clone()
	log := &TurnLog{}
	run := func(g *game.Game, caster, copier [game.NumPlayers]PlayerAgent, log *TurnLog) {
		t.Helper()
		if !e.applyActionWithChoices(g, game.Player1, action.CastSpell(card, targets, 0, nil), caster, log) {
			t.Fatal("copy's original did not cast")
		}
		original, _ := g.Stack.Peek()
		clone := g.Clone()
		cloned, _ := clone.Stack.Peek()
		if !reflect.DeepEqual(cloned.DamageAllocations, [][]int{{3, 1}}) {
			t.Fatalf("on-stack clone allocation = %v, want [[3 1]]", cloned.DamageAllocations)
		}
		cloned.DamageAllocations[0][0] = 99
		castCount := spellCastEventCount(g)
		addEffectSpellToStack(g, game.Player2, game.CopyStackObject{
			Object: game.TargetStackObjectReference(0), MayChooseNewTargets: true,
		}, []game.Target{game.StackObjectTarget(original.ID)})
		e.resolveTopOfStackWithChoices(g, copier, log)
		copy, ok := g.Stack.Peek()
		owner, owns := stackObjectOwner(g, original)
		if !ok || copy.ID == original.ID || copy.Controller != game.Player2 || copy.CopyOwner != opt.Val(game.Player2) ||
			!copy.Copy || copy.CastCopy || spellCastEventCount(g) != castCount || !owns || owner != game.Player1 {
			t.Fatal("copy did not preserve separate spell, controller, owner and cast identities")
		}
		if !sameTargetObjects(copy.Targets, retarget) || !sameTargetObjects(original.Targets, targets) {
			t.Fatal("retargeting copy altered original slots or failed to retarget")
		}
		if copy.DamageAllocations[0][0] != 3 || &copy.DamageAllocations[0][0] == &original.DamageAllocations[0][0] {
			t.Fatal("copy did not inherit an independent allocation receipt")
		}
		addEffectSpellToStack(g, game.Player3, game.ChangeStackObjectController{
			Object: game.TargetStackObjectReference(0), Controller: game.ControllerReference(),
		}, []game.Target{game.StackObjectTarget(copy.ID)})
		e.resolveTopOfStackWithChoices(g, copier, log)
		if owner, known := stackObjectOwner(g, copy); copy.Controller != game.Player3 || !known || owner != game.Player2 {
			t.Fatal("the copy's owner changed with control of the spell")
		}
		originalTarget, _ := permanentByObjectID(g, first.ObjectID)
		copyTarget, _ := permanentByObjectID(g, second.ObjectID)
		startLife := g.Players[game.Player4].Life
		e.resolveTopOfStackWithChoices(g, copier, log)
		if copyTarget.MarkedDamage != 3 || originalTarget.MarkedDamage != 0 || g.Players[game.Player4].Life != startLife-1 {
			t.Fatal("copy did not apply the original split to its own slots")
		}
		e.resolveTopOfStackWithChoices(g, caster, log)
		if originalTarget.MarkedDamage != 3 || g.Players[game.Player4].Life != startLife-2 ||
			!g.Players[game.Player1].Graveyard.Contains(card) {
			t.Fatal("original lost its original allocation or owner")
		}
		requireAllocationChoices(t, log, 1)
	}
	copier := allocationAgents(game.Player2, func(req game.ChoiceRequest) []int {
		for _, option := range req.Options {
			if sameTargetObjects(option.Targets, retarget) {
				return []int{option.Index}
			}
		}
		t.Fatal("copy did not offer the legal replacement targets")
		return nil
	})
	run(g, allocationAnswer(0, 0, 0, 1), copier, log)
	replayed := &TurnLog{}
	agents := replayAgentsFromTurnLog(log)
	run(before, agents, agents, replayed)
	if !reflect.DeepEqual(log.Choices, replayed.Choices) {
		t.Fatal("cast split and copy retarget choices did not replay identically")
	}
}

func TestAnnouncedDamageAllocationPrevention(t *testing.T) {
	for _, tc := range []struct {
		name      string
		total     int
		source    zone.Type
		bothLeave bool
	}{
		{"Embolden/hand", 4, zone.Hand, false},
		{"Embolden/flashback", 4, zone.Graveyard, false},
		{"Embolden/flashback all illegal", 4, zone.Graveyard, true},
		{"Remedy/hand", 5, zone.Hand, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			g, e := castCopyProvenanceGame(), NewEngine(nil)
			first := addCombatPermanent(g, game.Player2, vanillaCreature("Departing target", 20, 20))
			second := addCombatPermanent(g, game.Player2, vanillaCreature("Another target", 20, 20))
			player := g.Players[game.Player3]
			targets := []game.Target{game.PermanentTarget(first.ObjectID), game.PlayerTarget(player.ID)}
			if tc.bothLeave {
				targets[1] = game.PermanentTarget(second.ObjectID)
			}
			def := allocationTestSpell([]game.TargetSpec{allocationSpec(tc.total)}, game.Instruction{Primitive: allocationPrevention(0)})
			def.ManaCost = opt.Val(cost.Mana{cost.O(1), cost.W})
			if tc.total == 4 {
				def.ManaCost = opt.Val(cost.Mana{cost.O(2), cost.W})
				def.StaticAbilities = []game.StaticAbility{{
					KeywordAbilities: []game.KeywordAbility{game.FlashbackKeyword{Cost: cost.Mana{cost.O(1), cost.W}}},
				}}
			}
			if issues := game.ValidateCardDef(def); len(issues) != 0 {
				t.Fatalf("fixture admission: %v", issues)
			}
			var card id.ID
			generic := 1
			if tc.source == zone.Graveyard {
				card = addCardToGraveyard(g, game.Player1, def)
			} else {
				card = addCardToHand(g, game.Player1, def)
				if tc.total == 4 {
					generic = 2
				}
			}

			pool := &g.Players[game.Player1].ManaPool
			pool.Add(mana.W, 1)
			pool.Add(mana.C, generic)
			// The departing target receives all but one (not the default).
			answer := make([]int, tc.total)
			answer[len(answer)-1] = 1
			agents := allocationAgents(game.Player1, func(request game.ChoiceRequest) []int {
				if request.Kind != game.ChoiceDamageAllocation {
					return request.DefaultSelection
				}
				obj, ok := g.Stack.Peek()
				if !ok || !obj.Casting || obj.SourceID != card || pool.Total() != generic+1 ||
					len(g.PreventionShields) != 0 || spellCastEventCount(g) != 0 {
					t.Fatal("allocation must occur on the announced spell before payment, cast events and shields")
				}
				return answer
			})
			log := &TurnLog{}
			if !e.applyActionWithChoices(g, game.Player1, action.CastSpellFromZone(card, tc.source, targets, 0, nil), agents, log) {
				t.Fatal("division fixture failed to cast")
			}
			requireAllocationChoices(t, log, 1)
			if pool.Total() != 0 || len(g.PreventionShields) != 0 || spellCastEventCount(g) != 1 {
				t.Fatal("cast did not consume mana and emit one cast event without creating shields")
			}

			// Play a response after the split. The removed creature's share
			// is lost rather than added to the surviving share.
			responseTargets := []game.Target{targets[0]}
			exile := []game.Instruction{{Primitive: game.MovePermanent{Object: game.TargetPermanentReference(0), Destination: zone.Exile}}}
			if tc.bothLeave {
				responseTargets = targets
				exile = append(exile, game.Instruction{Primitive: game.MovePermanent{Object: game.TargetPermanentReference(1), Destination: zone.Exile}})
			}
			castAllocationResponse(t, e, g, responseTargets, exile...)
			if _, ok := permanentByObjectID(g, first.ObjectID); ok {
				t.Fatal("response did not remove the target")
			}
			deal := func(amount int) int {
				return dealPlayerDamage(g, card, 0, game.Player2, player.ID, amount, false)
			}
			if got := deal(1); got != 1 {
				t.Fatalf("damage before resolution = %d, want 1", got)
			}
			resolutionLog := &TurnLog{}
			e.resolveTopOfStackWithChoices(g, agents, resolutionLog)
			requireAllocationChoices(t, resolutionLog, 0)
			if tc.source == zone.Graveyard && !g.Players[game.Player1].Exile.Contains(card) {
				t.Fatal("flashback original didn't go to exile")
			}
			if tc.bothLeave {
				if len(resolutionLog.Resolves) != 1 || resolutionLog.Resolves[0].Result != "countered by rules" ||
					len(g.PreventionShields) != 0 || g.Stack.Size() != 0 {
					t.Fatal("all-targets-illegal flashback spell did not fizzle")
				}
				return
			}
			shields := g.PreventionShields
			if len(shields) != 1 || shields[0].Player != player.ID || shields[0].Amount != 1 {
				t.Fatalf("only the surviving target should have its original one-point shield: %+v", shields)
			}
			if got := deal(3); got != 2 {
				t.Fatalf("damage after resolution = %d, want 2 with the one-point shield", got)
			}
			if got := deal(1); got != 1 {
				t.Fatalf("damage after shield consumed = %d, want 1", got)
			}
		})
	}
}

func TestAnnouncedDamageAllocationTargetBounds(t *testing.T) {
	g, e := castCopyProvenanceGame(), NewEngine(nil)
	def := allocationTestSpell([]game.TargetSpec{allocationSpec(4)}, game.Instruction{Primitive: allocationPrevention(0)})
	card := addCardToHand(g, game.Player1, def)
	pool := &g.Players[game.Player1].ManaPool
	pool.Add(mana.W, 1)
	target := addCombatPermanent(g, game.Player2, vanillaCreature("Fifth target", 20, 20))
	tooMany := []game.Target{game.PlayerTarget(game.Player1), game.PlayerTarget(game.Player2),
		game.PlayerTarget(game.Player3), game.PlayerTarget(game.Player4), game.PermanentTarget(target.ObjectID)}
	log := &TurnLog{}
	agents := [game.NumPlayers]PlayerAgent{}
	if e.applyActionWithChoices(g, game.Player1, action.CastSpell(card, tooMany, 0, nil), agents, log) ||
		!g.Players[game.Player1].Hand.Contains(card) || pool.Total() != 1 || !g.Stack.IsEmpty() {
		t.Fatal("a four-point division accepted five targets or mutated during rejection")
	}
	if !e.applyActionWithChoices(g, game.Player1, action.CastSpell(card, nil, 0, nil), agents, log) {
		t.Fatal("any-number spell should be castable with zero targets")
	}
	e.resolveTopOfStackWithChoices(g, agents, log)
	requireAllocationChoices(t, log, 0)
	if len(log.Resolves) != 1 || !spellResolved(log.Resolves[0].Result) ||
		len(g.PreventionShields) != 0 || !g.Players[game.Player1].Graveyard.Contains(card) {
		t.Fatal("the zero-target spell must resolve without creating shields")
	}
}

func TestAnnouncedDamageAllocationAdmission(t *testing.T) {
	for _, tc := range []struct {
		name string
		edit func(*game.TargetSpec, *game.Instruction)
		want string
	}{
		{"over budget", func(s *game.TargetSpec, _ *game.Instruction) { s.MaxTargets++ }, "capped by that total"},
		{"wrong domain", func(s *game.TargetSpec, _ *game.Instruction) { s.Allow = game.TargetAllowStackObject }, "permanent or player"},
		{"missing declaration", func(s *game.TargetSpec, _ *game.Instruction) { s.DamageDivision = 0 }, "requires an announced damage division"},
		{"different damage total", func(_ *game.TargetSpec, i *game.Instruction) { i.Primitive = allocationDamage(0, 3) }, "must match its announced division"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			spec, instruction := allocationSpec(4), game.Instruction{Primitive: allocationPrevention(0)}
			tc.edit(&spec, &instruction)
			issues := game.ValidateCardDef(allocationTestSpell([]game.TargetSpec{spec}, instruction))
			if !slices.ContainsFunc(issues, func(issue game.CardDefIssue) bool {
				return strings.Contains(issue.Message, tc.want)
			}) {
				t.Fatalf("admission issues = %v, want %q", issues, tc.want)
			}
		})
	}
}
