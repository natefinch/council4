package rules

import (
	"encoding/json"
	"slices"
	"strings"
	"testing"

	"github.com/natefinch/council4/mtg/cards/w"
	"github.com/natefinch/council4/mtg/game"
	"github.com/natefinch/council4/mtg/game/action"
	"github.com/natefinch/council4/mtg/game/cost"
	"github.com/natefinch/council4/mtg/game/mana"
	"github.com/natefinch/council4/mtg/game/types"
	"github.com/natefinch/council4/mtg/game/zone"
	"github.com/natefinch/council4/opt"
)

// Source review: pinned Ghitu Fire printing 78827acd-a526-411b-bd22-ab9b538c75dd,
// Rout 15ce585a-67fc-4e7a-92ff-a27292179dfa, and Mystical Tether
// 18344498-952e-489c-8b03-bd1bef4c26ca. The Scryfall rulings endpoints for
// those printings confirm the extra {2} isn't Ghitu Fire's mana cost, have
// no Rout rulings, and say Tether won't exile after its source has left.
// Wizards CR effective 2026-11-06, https://media.wizards.com/2026/downloads/MagicCompRules%2020261106.txt:
// 107.3a, 118.8, 118.9d, 601.2b/f-h, 601.3c, 608.2g, 702.8a, and 707.10/12.
// These isolated Engine fixtures are not registered cards.
func ghituFireSurchargeFixture() *game.CardDef {
	return &game.CardDef{CardFace: game.CardFace{
		Name: "Ghitu Fire", Types: []types.Card{types.Sorcery},
		ManaCost: opt.Val(cost.Mana{cost.X, cost.R}), FlashSurcharge: 2,
		SpellAbility: opt.Val(game.Mode{
			Targets: []game.TargetSpec{{
				Allow: game.TargetAllowPlayer | game.TargetAllowPermanent, MinTargets: 1, MaxTargets: 1,
				Selection: opt.Val(game.Selection{RequiredTypesAny: []types.Card{types.Creature, types.Planeswalker, types.Battle}}),
			}},
			Sequence: []game.Instruction{{Primitive: game.Damage{
				Recipient: game.AnyTargetDamageRecipient(0), Amount: game.Dynamic(game.DynamicAmount{Kind: game.DynamicAmountX}),
			}}},
		}.Ability()),
	}}
}

func TestFlashSurchargeGhituFireTimingAndPayment(t *testing.T) {
	for _, tc := range []struct {
		name                              string
		offTurn, external, pay, wantCast  bool
		surcharge, generic, increase, cut int
		wantSpent                         int
	}{
		{name: "NormalMainPhase", surcharge: 2, generic: 3, wantCast: true, wantSpent: 4},
		{name: "InstantTimingPaid", offTurn: true, pay: true, surcharge: 2, generic: 5, wantCast: true, wantSpent: 6},
		{name: "InstantTimingDeclined", offTurn: true, surcharge: 2, generic: 5},
		{name: "InstantTimingUnaffordable", offTurn: true, pay: true, surcharge: 2, generic: 4},
		{name: "ExternalFlashNeedsNoSurcharge", offTurn: true, external: true, surcharge: 2, generic: 3, wantCast: true, wantSpent: 4},
		{name: "UnaffordableElectionDoesNotFallBackToExternalFlash", offTurn: true, external: true, pay: true, surcharge: 2, generic: 3},
		{name: "AbsentSurchargeCannotBeElected", pay: true, generic: 5},
		{name: "ModifiersApplyToCombinedTotal", offTurn: true, pay: true, surcharge: 2, generic: 2, increase: 1, cut: 4, wantCast: true, wantSpent: 3},
	} {
		t.Run(tc.name, func(t *testing.T) {
			g, e := game.NewGame([game.NumPlayers]game.PlayerConfig{}), NewEngine(nil)
			setMainPhasePriority(g, game.Player1)
			if tc.offTurn {
				g.Turn.ActivePlayer = game.Player2
			}
			if tc.external {
				flashTimingStaticPermanent(g, game.Player1, []types.Card{types.Sorcery}, nil)
			}
			if tc.increase != 0 || tc.cut != 0 {
				g.CostModifiers = []game.CostModifier{
					{Kind: game.CostModifierSpell, GenericIncrease: tc.increase},
					{Kind: game.CostModifierSpell, GenericReduction: tc.cut},
				}
			}
			def := ghituFireSurchargeFixture()
			def.FlashSurcharge = tc.surcharge
			card := addCardToHand(g, game.Player1, def)
			player := g.Players[game.Player1]
			player.ManaPool.Add(mana.R, 1)
			player.ManaPool.Add(mana.C, tc.generic)
			cast := action.AnnounceSpell(action.CastSpellAction{
				CardID: card, SourceZone: zone.Hand, PayFlashSurcharge: tc.pay, XValue: 3,
				Targets: []game.Target{game.PlayerTarget(game.Player2)},
			})
			if listed := containsAction(e.legalActions(g, game.Player1), cast); listed != tc.wantCast {
				t.Fatalf("cast listed = %v, want %v", listed, tc.wantCast)
			}
			if applied := e.applyAction(g, game.Player1, cast); applied != tc.wantCast {
				t.Fatalf("exact cast applied = %v, want %v", applied, tc.wantCast)
			}
			if !tc.wantCast {
				if !player.Hand.Contains(card) || player.ManaPool.Total() != tc.generic+1 || !g.Stack.IsEmpty() || spellCastEventCount(g) != 0 {
					t.Fatal("illegal proposal mutated mana, source, stack, or cast history")
				}
				return
			}
			spell, _ := g.Stack.Peek()
			if spell.ManaSpentToCast != tc.wantSpent || player.ManaPool.Total() != 0 ||
				spell.FlashSurchargePaid != tc.pay || stackObjectKnownManaValue(g, spell) != opt.Val(4) {
				t.Fatalf("spent %d, surcharge %v, mana value %v", spell.ManaSpentToCast,
					spell.FlashSurchargePaid, stackObjectKnownManaValue(g, spell))
			}
			life := g.Players[game.Player2].Life
			e.resolveTopOfStack(g, &TurnLog{})
			if g.Players[game.Player2].Life != life-3 || !player.Graveyard.Contains(card) {
				t.Fatal("resolution did not deal exactly announced X or move the spell to the graveyard")
			}
		})
	}
}

func TestFlashSurchargeOtherNamedPlays(t *testing.T) {
	t.Run("Rout", func(t *testing.T) {
		g, e := game.NewGame([game.NumPlayers]game.PlayerConfig{}), NewEngine(nil)
		setMainPhasePriority(g, game.Player2)
		g.Turn.PriorityPlayer = game.Player1
		def := w.WrathOfGod()
		def.Name, def.FlashSurcharge = "Rout", 2
		def.ManaCost = opt.Val(cost.Mana{cost.O(3), cost.W, cost.W})
		card := addCardToHand(g, game.Player1, def)
		first, second := addCombatCreaturePermanent(g, game.Player1), addCombatCreaturePermanent(g, game.Player2)
		first.RegenerationShields = 1
		g.Players[game.Player1].ManaPool.Add(mana.W, 2)
		g.Players[game.Player1].ManaPool.Add(mana.C, 5)
		cast := action.AnnounceSpell(action.CastSpellAction{CardID: card, SourceZone: zone.Hand, PayFlashSurcharge: true})
		if !e.applyAction(g, game.Player1, cast) || g.Players[game.Player1].ManaPool.Total() != 0 {
			t.Fatal("could not cast Rout for {5}{W}{W} on the opponent's turn")
		}
		e.resolveTopOfStack(g, &TurnLog{})
		if !g.Players[game.Player1].Graveyard.Contains(first.CardInstanceID) ||
			!g.Players[game.Player2].Graveyard.Contains(second.CardInstanceID) {
			t.Fatal("Rout did not destroy the creatures, including the shielded creature")
		}
	})
	t.Run("MysticalTether", func(t *testing.T) {
		g, e := game.NewGame([game.NumPlayers]game.PlayerConfig{}), NewEngine(nil)
		setMainPhasePriority(g, game.Player2)
		g.Turn.PriorityPlayer = game.Player1
		def := &game.CardDef{CardFace: game.CardFace{
			Name: "Mystical Tether", Types: []types.Card{types.Enchantment},
			ManaCost: opt.Val(cost.Mana{cost.O(2), cost.W}), FlashSurcharge: 2,
			TriggeredAbilities: []game.TriggeredAbility{{
				Trigger: game.TriggerCondition{Pattern: game.TriggerPattern{Event: game.EventPermanentEnteredBattlefield, Source: game.TriggerSourceSelf}},
				Content: game.Mode{
					Targets: []game.TargetSpec{{Allow: game.TargetAllowPermanent, MinTargets: 1, MaxTargets: 1,
						Selection: opt.Val(game.Selection{RequiredTypesAny: []types.Card{types.Artifact, types.Creature}, Controller: game.ControllerOpponent})}},
					Sequence: []game.Instruction{{Primitive: game.MovePermanent{
						Object: game.TargetPermanentReference(0), Destination: zone.Exile, UntilSourceLeaves: true,
					}}},
				}.Ability(),
			}},
		}}
		card := addCardToHand(g, game.Player1, def)
		target := addCombatCreaturePermanent(g, game.Player2)
		g.Players[game.Player1].ManaPool.Add(mana.W, 1)
		g.Players[game.Player1].ManaPool.Add(mana.C, 4)
		cast := action.AnnounceSpell(action.CastSpellAction{CardID: card, SourceZone: zone.Hand, PayFlashSurcharge: true})
		if !e.applyAction(g, game.Player1, cast) || g.Players[game.Player1].ManaPool.Total() != 0 {
			t.Fatal("could not cast Mystical Tether for {4}{W} on the opponent's turn")
		}
		e.resolveTopOfStack(g, &TurnLog{})
		if permanentByCardID(g, card) == nil || !e.putTriggeredAbilitiesOnStack(g) {
			t.Fatal("the enchantment did not enter and trigger")
		}
		e.resolveTopOfStack(g, &TurnLog{})
		requireExiled(t, g, target.CardInstanceID)
	})
}

func TestFlashSurchargeCombinedCosts(t *testing.T) {
	for _, extra := range []int{0, 1} {
		g, e := game.NewGame([game.NumPlayers]game.PlayerConfig{}), NewEngine(nil)
		setMainPhasePriority(g, game.Player2)
		g.Turn.PriorityPlayer = game.Player1
		def := ghituFireSurchargeFixture()
		def.StaticAbilities = []game.StaticAbility{{KeywordAbilities: []game.KeywordAbility{game.KickerKeyword{Cost: cost.Mana{cost.O(1)}}}}}
		def.AdditionalCosts = []cost.Additional{{Kind: cost.AdditionalDiscard, Amount: 1}}
		def.AdditionalCostChoices = []cost.AdditionalChoice{{Options: []cost.AdditionalChoiceOption{
			{Label: "One mana", Mana: cost.Mana{cost.O(1)}},
			{Label: "Two mana", Mana: cost.Mana{cost.O(2)}},
		}}}
		card := addCardToHand(g, game.Player1, def)
		fodder := addCardToHand(g, game.Player1, vanillaCreature("Discard this", 1, 1))
		player := g.Players[game.Player1]
		player.ManaPool.Add(mana.R, 1)
		player.ManaPool.Add(mana.C, 4+extra)
		cast := action.AnnounceSpell(action.CastSpellAction{
			CardID: card, SourceZone: zone.Hand, PayFlashSurcharge: true, KickerPaid: true, XValue: 1,
			Targets: []game.Target{game.PlayerTarget(game.Player2)},
		})
		if applied := e.applyAction(g, game.Player1, cast); applied != (extra == 1) {
			t.Fatalf("cast with %d generic mana applied=%v, need five including X, surcharge, kicker, and the mana choice", 4+extra, applied)
		}
		if extra == 0 {
			if !player.Hand.Contains(fodder) || player.ManaPool.Total() != 5 {
				t.Fatal("unaffordable combined proposal partially paid")
			}
		} else if !player.Graveyard.Contains(fodder) || player.ManaPool.Total() != 0 {
			t.Fatal("combined proposal did not pay all costs")
		}
	}
}

func TestFlashSurchargeExileAndCastCopy(t *testing.T) {
	t.Run("FreePriorityPermission", func(t *testing.T) {
		g, e := game.NewGame([game.NumPlayers]game.PlayerConfig{}), NewEngine(nil)
		setMainPhasePriority(g, game.Player2)
		g.Turn.PriorityPlayer = game.Player1
		card := addExiledInstant(g, game.Player1, ghituFireSurchargeFixture())
		g.Players[game.Player1].ManaPool.Add(mana.C, 2)
		cast := action.CastSpellAction{
			CardID: card, SourceZone: zone.Exile, PayFlashSurcharge: true,
			Targets: []game.Target{game.PlayerTarget(game.Player2)},
		}
		if e.applyAction(g, game.Player1, action.AnnounceSpell(cast)) {
			t.Fatal("the timing permission also permitted casting from exile")
		}
		freePlayPermission(g, card)
		withX := cast
		withX.XValue = 1
		if e.applyAction(g, game.Player1, action.AnnounceSpell(withX)) ||
			!e.applyAction(g, game.Player1, action.AnnounceSpell(cast)) {
			t.Fatal("free alternate cost should permit X=0 only while still requiring {2}")
		}
		spell, _ := g.Stack.Peek()
		if spell.ManaSpentToCast != 2 || stackObjectKnownManaValue(g, spell) != opt.Val(1) ||
			!spell.FlashSurchargePaid || spellCastEvents(g, spell.ID) != 1 {
			t.Fatal("wrong cost, mana value, or cast event for the free exile cast")
		}
	})
	t.Run("PaidDuringResolution", func(t *testing.T) {
		g, e := game.NewGame([game.NumPlayers]game.PlayerConfig{}), NewEngine(nil)
		setMainPhasePriority(g, game.Player2)
		card := addExiledInstant(g, game.Player1, ghituFireSurchargeFixture())
		g.Players[game.Player1].ManaPool.Add(mana.C, 3)
		g.Players[game.Player1].ManaPool.Add(mana.R, 1)
		agents := conspireTestAgent(func(req game.ChoiceRequest) []int {
			if req.Prompt == "Choose X." {
				return []int{1}
			}
			for _, option := range req.Options {
				if strings.Contains(option.Label, "paying {2} extra for flash") {
					return []int{option.Index}
				}
			}
			return req.DefaultSelection
		})
		if !e.castPaidSpellFromSource(g, g.Players[game.Player1], game.Player1, card, zone.Exile, agents, &TurnLog{}) {
			t.Fatal("resolving effect could not cast the spell with the optional additional cost")
		}
		spell, _ := g.Stack.Peek()
		if !spell.FlashSurchargePaid || spell.ManaSpentToCast != 4 || spell.XValue != 1 {
			t.Fatal("paid resolution cast lost its cost announcement")
		}
	})
	t.Run("ResolvingEffectCastsCopyAndStormDoesNotRecast", func(t *testing.T) {
		g, e := game.NewGame([game.NumPlayers]game.PlayerConfig{}), NewEngine(nil)
		castBuybackSubject(t, g, e)
		def := ghituFireSurchargeFixture()
		def.StaticAbilities = []game.StaticAbility{game.StormStaticBody}
		card := addExiledInstant(g, game.Player4, def)
		g.Players[game.Player1].ManaPool.Add(mana.C, 2)
		agents := conspireTestAgent(func(req game.ChoiceRequest) []int {
			for _, option := range req.Options {
				if strings.Contains(option.Label, "paying {2} extra for flash") {
					return []int{option.Index}
				}
			}
			return req.DefaultSelection
		})
		if !e.castFreeCopyOfCard(g, game.Player1, card, agents, &TurnLog{}) {
			t.Fatal("resolution cast of exiled card copy failed")
		}
		spell, _ := g.Stack.Peek()
		if !spell.Copy || !spell.CastCopy || !spell.FlashSurchargePaid || spell.XValue != 0 ||
			spell.ManaSpentToCast != 2 || spellCastEvents(g, spell.ID) != 1 ||
			!g.Players[game.Player4].Exile.Contains(card) {
			t.Fatal("casting the card copy lost its chosen surcharge, cost, event or original source")
		}
		clone := g.Clone()
		if !e.putTriggeredAbilitiesOnStack(clone) {
			t.Fatal("cast card copy did not trigger storm")
		}
		e.resolveTopOfStack(clone, &TurnLog{})
		copied, _ := clone.Stack.Peek()
		if !copied.Copy || copied.CastCopy || !copied.FlashSurchargePaid ||
			clone.Players[game.Player1].ManaPool.Total() != 0 || spellCastEvents(clone, copied.ID) != 0 {
			t.Fatal("storm copy did not inherit the choice without casting or paying again")
		}
	})
}

func TestFlashSurchargePreparedReplayAndStackCopy(t *testing.T) {
	g, e := game.NewGame([game.NumPlayers]game.PlayerConfig{}), NewEngine(nil)
	def := prepareCard()
	def.Alternate.Val = ghituFireSurchargeFixture().CardFace
	card := addCardToHand(g, game.Player1, def)
	setMainPhasePriority(g, game.Player1)
	for range 4 {
		addBasicLandPermanent(g, game.Player1, types.Plains)
	}
	if !e.applyAction(g, game.Player1, action.CastSpell(card, nil, 0, nil)) {
		t.Fatal("could not cast the permanent with prepare")
	}
	e.resolveTopOfStack(g, &TurnLog{})
	g.Turn.ActivePlayer = game.Player2
	g.Players[game.Player1].ManaPool.Add(mana.R, 1)
	g.Players[game.Player1].ManaPool.Add(mana.C, 3)
	targets := []game.Target{game.PlayerTarget(game.Player2)}
	actions := e.legalActions(g, game.Player1)
	i := slices.IndexFunc(actions, func(a action.Action) bool {
		cast, ok := a.CastSpellPayload()
		return ok && cast.CardID == card && cast.PayFlashSurcharge && cast.XValue == 1 && slices.Equal(cast.Targets, targets)
	})
	if i < 0 {
		t.Fatal("no prepared spell action with the announced flash surcharge")
	}
	recorded, _ := actions[i].CastSpellPayload()
	data, err := json.Marshal(recorded)
	if err != nil {
		t.Fatal(err)
	}
	var restored action.CastSpellAction
	if err := json.Unmarshal(data, &restored); err != nil {
		t.Fatal(err)
	}
	for _, branch := range []*game.Game{g, g.Clone()} {
		if !e.applyAction(branch, game.Player1, action.AnnounceSpell(restored)) {
			t.Fatal("recorded paid cast failed on replay")
		}
		spell, _ := branch.Stack.Peek()
		if !spell.CastCopy || !spell.FlashSurchargePaid || spell.ManaSpentToCast != 4 ||
			permanentByCardID(branch, card).Prepared {
			t.Fatal("prepared copy did not pay and consume the cast permission")
		}
		addEffectSpellToStack(branch, game.Player1, game.CopyStackObject{Object: game.TargetStackObjectReference(0)},
			[]game.Target{game.StackObjectTarget(spell.ID)})
		e.resolveTopOfStack(branch, &TurnLog{})
		copied, _ := branch.Stack.Peek()
		if !copied.Copy || copied.CastCopy || !copied.FlashSurchargePaid || branch.Players[game.Player1].ManaPool.Total() != 0 ||
			spellCastEvents(branch, copied.ID) != 0 {
			t.Fatal("direct stack copy lost the decision or was treated as paid and cast")
		}
	}
}
