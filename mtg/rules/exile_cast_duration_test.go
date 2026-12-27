package rules

import (
	"slices"
	"testing"

	"github.com/natefinch/council4/mtg/game"
	"github.com/natefinch/council4/mtg/game/action"
	"github.com/natefinch/council4/mtg/game/color"
	"github.com/natefinch/council4/mtg/game/cost"
	"github.com/natefinch/council4/mtg/game/id"
	"github.com/natefinch/council4/mtg/game/mana"
	"github.com/natefinch/council4/mtg/game/types"
	"github.com/natefinch/council4/mtg/game/zone"
	"github.com/natefinch/council4/opt"
)

// Source review: Engine gap #4545, Rakish Revelers (Oracle
// 7db1402e-a434-45d2-9d21-9e0faeeaff10, printing 9c74197a-367c-40a4-9eb5-6943490bba09,
// corpus 6da9ced0e19bd384771ab8f14051cc45a8dc90302082b875fa6e039d2399a1b4).
// Its {2}, exile-from-hand ability gives a targeted land a mana ability until
// this card is cast from exile, and permits that cast while it stays exiled.
// Both WotC rulings (2022-04-29) at
// https://api.scryfall.com/cards/9c74197a-367c-40a4-9eb5-6943490bba09/rulings:
// the granted ability can fund that cast; non-cast removal from exile retains it.
// Official CR effective 2026-11-06, linked by https://magic.wizards.com/en/rules:
// https://media.wizards.com/2026/downloads/MagicCompRules%2020261106.txt
// 400.7/j, 406.7, 601.2a/g–i, 603.10, 611.2a/c, 707.10/12 and 734.1:
// bind the paid exile incarnation; move to the stack on proposal but expire
// only after payment, before cast-trigger capture. A cast copy is a different
// object, and a copy put directly onto the stack isn't cast at all. The
// synthetic fixture grants a cast trigger as well to observe the checkpoint.
func TestContinuousAbilityGrantUntilBoundExileCast(t *testing.T) {
	const player = game.Player1
	def := handSelfExileTestCard()
	def.Types = []types.Card{types.Instant}
	def.ManaCost = opt.Val(cost.Mana{cost.O(2), cost.R, cost.G, cost.W})
	manaAbility := game.TapManaChoiceAbility(mana.R, mana.G, mana.W)
	const triggerText = "Whenever you cast a spell, you gain 1 life."
	trigger := &game.TriggeredAbility{
		Text: triggerText,
		Trigger: game.TriggerCondition{Type: game.TriggerWhen, Pattern: game.TriggerPattern{
			Event: game.EventSpellCast, Controller: game.TriggerControllerYou,
		}},
		Content: game.Mode{Sequence: []game.Instruction{
			{Primitive: game.GainLife{Player: game.ControllerReference(), Amount: game.Fixed(1)}},
		}}.Ability(),
	}
	def.ActivatedAbilities[0].Content.Modes[0].Sequence = []game.Instruction{
		{Primitive: game.ApplyContinuous{
			Object:   opt.Val(game.TargetPermanentReference(0)),
			Duration: game.DurationUntilSourceCastFromExile,
			ContinuousEffects: []game.ContinuousEffect{{
				Layer: game.LayerAbility, AddAbilities: []game.Ability{&manaAbility, trigger},
			}},
		}},
		{Primitive: game.GrantCastPermission{
			Card:     game.CardReference{Kind: game.CardReferenceSource},
			FromZone: zone.Exile,
			Face:     game.FaceFront,
			Duration: game.DurationPermanent,
		}},
	}
	if issues := game.ValidateCardDef(def); len(issues) != 0 {
		t.Fatalf("ValidateCardDef() = %+v, want the exact exile cast permission accepted", issues)
	}
	g, eng := game.NewGame([game.NumPlayers]game.PlayerConfig{}), NewEngine(nil)
	setMainPhasePriority(g, player)
	cardID := addCardToHand(g, player, def)
	otherID := addCardToHand(g, player, def)
	landID := addCombatPermanent(g, player, &game.CardDef{CardFace: game.CardFace{
		Name: "Grant target", Types: []types.Card{types.Land},
	}}).ObjectID
	g.Players[player].ManaPool.Add(mana.C, 2)
	activate := action.ActivateAbility(cardID, def.ActivatedAbilityIndex(0), []game.Target{game.PermanentTarget(landID)}, 0)
	if !eng.applyAction(g, player, activate) {
		t.Fatal("could not activate the targeted hand self-exile ability")
	}
	pending := g.Clone()
	eng.resolveTopOfStack(g, &TurnLog{})

	checkGrant := func(t *testing.T, state *game.Game, want bool) *game.Permanent {
		t.Helper()
		land, ok := permanentByObjectID(state, landID)
		if !ok {
			t.Fatal("grant target missing")
		}
		abilities := permanentEffectiveAbilities(state, land)
		if want && len(abilities) != 2 || !want && len(abilities) != 0 {
			t.Fatalf("effective land abilities = %d, want grant present: %v", len(abilities), want)
		}
		return land
	}
	checkGrant(t, g, true)
	cast := action.CastSpellFromZone(cardID, zone.Exile, nil, 0, nil)
	capturedGrantTrigger := func(event game.Event) bool {
		return slices.ContainsFunc(event.TriggeredAbilities, func(capture game.EventTriggeredAbility) bool {
			return capture.SourceID == landID
		})
	}
	freeCast := func(t *testing.T, state *game.Game, id id.ID, from zone.Type, caster game.PlayerID) {
		t.Helper()
		if !eng.castFreeTargetedSpell(state, caster, id, from, false, [game.NumPlayers]PlayerAgent{}, &TurnLog{}) {
			t.Fatalf("effect could not cast card from %v", from)
		}
		assertEvent(t, state.Events, game.EventSpellCast, func(event game.Event) bool {
			return event.CardID == id && event.FromZone == from && event.Controller == caster
		})
	}
	move := func(t *testing.T, state *game.Game, id id.ID, from, to zone.Type) {
		t.Helper()
		if !moveCardBetweenZones(state, player, id, from, to) {
			t.Fatalf("could not move card from %v to %v", from, to)
		}
	}
	t.Run("payment_then_cast_trigger_capture_and_replay", func(t *testing.T) {
		state := g.Clone()
		state.Players[player].ManaPool.Add(mana.C, 2)
		state.Players[player].ManaPool.Add(mana.G, 1)
		state.Players[player].ManaPool.Add(mana.W, 1)
		replay := state.Clone()
		play := func(state *game.Game, agent PlayerAgent) {
			if !containsAction(eng.legalActions(state, player), cast) ||
				!eng.applyActionWithChoices(state, player, cast, [game.NumPlayers]PlayerAgent{player: agent}, &TurnLog{}) {
				t.Fatal("could not cast exact exile card using the granted mana")
			}
			spell, ok := state.Stack.Peek()
			if !ok || spell.Kind != game.StackSpell || spell.SourceID != cardID || spell.SourceZone != zone.Exile || spell.Casting {
				t.Fatal("expected the completed cast on the stack before resolution")
			}
			if land := checkGrant(t, state, false); !land.Tapped || spell.ManaSpentByColorToCast[color.Red] != 1 {
				t.Fatal("the cast was not paid with the granted mana ability")
			}
			assertEvent(t, state.Events, game.EventSpellCast, func(event game.Event) bool {
				return event.StackObjectID == spell.ID && !capturedGrantTrigger(event)
			})
			if len(castWhileExiledPermissions(state, cardID)) != 0 {
				t.Fatal("cast permission survived after the card left exile")
			}
		}
		// The payment menu is private and omitted from TurnLog. Record the
		// seat's decisions directly so the clone replays the same choices.
		var choices [][]int
		sawManaWindow := false
		play(state, &authoredCopyChoiceAgent{choose: func(req game.ChoiceRequest) []int {
			selected := req.DefaultSelection
			for _, option := range req.Options {
				if req.Prompt != "Activate a mana ability while paying?" || option.SourcePermanent != landID {
					continue
				}
				spell, ok := state.Stack.Peek()
				if !ok || !spell.Casting || spell.SourceID != cardID || state.Players[player].Exile.Contains(cardID) {
					t.Fatal("mana choice was not offered while the exile spell was being cast")
				}
				checkGrant(t, state, true)
				sawManaWindow = true
				selected = []int{option.Index}
				break
			}
			choices = append(choices, slices.Clone(selected))
			return selected
		}})
		if !sawManaWindow {
			t.Fatal("the granted mana ability was not offered during payment")
		}
		replayed := &choiceOnlyAgent{choices: choices}
		play(replay, replayed)
		if replayed.next != len(choices) {
			t.Fatal("not all recorded choices were replayed")
		}
		checkGrant(t, g, true)
		spell, _ := state.Stack.Peek()
		addEffectSpellToStack(state, game.Player2, game.CounterObject{Object: game.TargetStackObjectReference(0)},
			[]game.Target{game.StackObjectTarget(spell.ID)})
		eng.resolveTopOfStack(state, &TurnLog{})
		if !state.Players[player].Graveyard.Contains(cardID) {
			t.Fatal("the bound spell was not countered")
		}
		checkGrant(t, state, false)
	})
	t.Run("unaffordable_cast_does_not_expire", func(t *testing.T) {
		state := g.Clone()
		if eng.applyAction(state, player, cast) || !state.Players[player].Exile.Contains(cardID) ||
			state.Stack.Size() != 0 || checkGrant(t, state, true).Tapped {
			t.Fatal("unaffordable cast changed game state")
		}
		assertNoEvent(t, state.Events, game.EventSpellCast, func(event game.Event) bool { return event.CardID == cardID })
	})
	t.Run("noncast_departure_and_later_casts_do_not_expire", func(t *testing.T) {
		state := g.Clone()
		move(t, state, cardID, zone.Exile, zone.Hand)
		checkGrant(t, state, true)
		if len(castWhileExiledPermissions(state, cardID)) != 0 {
			t.Fatal("non-cast departure must end permission, not the grant")
		}
		land, ok := permanentByObjectID(state, landID)
		if !ok {
			t.Fatal("grant target missing after non-cast departure")
		}
		manaAbilityIndex := -1
		for index, ability := range permanentEffectiveAbilities(state, land) {
			if _, ok := ability.(*game.ManaAbility); ok {
				manaAbilityIndex = index
				break
			}
		}
		if manaAbilityIndex < 0 {
			t.Fatal("granted land mana ability did not remain after the card left exile")
		}
		agents := [game.NumPlayers]PlayerAgent{
			player: &choiceOnlyAgent{choices: [][]int{{1}}},
		}
		if !eng.applyActionWithChoices(state, player, action.ActivateAbility(land.ObjectID, manaAbilityIndex, nil, 0), agents, &TurnLog{}) {
			t.Fatal("retained land mana ability could not be activated after the card left exile")
		}
		if got := state.Players[player].ManaPool.Amount(mana.G); got != 1 {
			t.Fatalf("mana from the retained land ability = %d green, want 1", got)
		}
		expireCleanupDurations(state)
		freeCast(t, state, cardID, zone.Hand, player)
		checkGrant(t, state, true)
		eng.resolveTopOfStack(state, &TurnLog{})
		move(t, state, cardID, zone.Graveyard, zone.Exile)
		freeCast(t, state, cardID, zone.Exile, player)
		if len(castWhileExiledPermissions(state, cardID)) != 0 {
			t.Fatal("the exile permission returned after the card left exile and later reentered")
		}
		checkGrant(t, state, true)
	})
	t.Run("cast_of_another_card_or_copy_does_not_expire", func(t *testing.T) {
		state := g.Clone()
		move(t, state, otherID, zone.Hand, zone.Exile)
		otherCast := action.CastSpellFromZone(otherID, zone.Exile, nil, 0, nil)
		if containsAction(eng.legalActions(state, player), otherCast) {
			t.Fatal("the exact-card exile permission allowed a different exiled card")
		}
		if len(castWhileExiledPermissions(state, otherID)) != 0 {
			t.Fatal("the exact-card exile permission was broadened to the other card")
		}
		freeCast(t, state, otherID, zone.Exile, player)
		checkGrant(t, state, true)
		assertEvent(t, state.Events, game.EventSpellCast, func(event game.Event) bool {
			return event.CardID == otherID && capturedGrantTrigger(event)
		})
		copyCast := castCopyOfExiledCard(t, eng, state, cardID)
		uncastCopy := copyStackObject(eng, state, copyCast)
		if uncastCopy == nil || spellCastEvents(state, copyCast.ID) != 1 || spellCastEvents(state, uncastCopy.ID) != 0 {
			t.Fatal("expected a cast card copy and a non-cast stack copy")
		}
		if !state.Players[player].Exile.Contains(cardID) {
			t.Fatal("casting a copy moved the original card")
		}
		checkGrant(t, state, true)
		freeCast(t, state, cardID, zone.Exile, game.Player2)
		checkGrant(t, state, false)
	})
	t.Run("binds_paid_incarnation_even_if_it_left_before_resolution", func(t *testing.T) {
		state := pending.Clone()
		move(t, state, cardID, zone.Exile, zone.Hand)
		move(t, state, cardID, zone.Hand, zone.Exile)
		eng.resolveTopOfStack(state, &TurnLog{})
		checkGrant(t, state, true)
		freeCast(t, state, cardID, zone.Exile, player)
		checkGrant(t, state, true)
	})
	t.Run("already_cast_before_resolution_does_not_start_grant", func(t *testing.T) {
		state := pending.Clone()
		freeCast(t, state, cardID, zone.Exile, player)
		eng.resolveTopOfStack(state, &TurnLog{}) // Resolve the spell before the granting ability.
		eng.resolveTopOfStack(state, &TurnLog{})
		checkGrant(t, state, false)
	})
}
