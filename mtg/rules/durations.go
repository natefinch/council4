package rules

import (
	"maps"
	"slices"

	"github.com/natefinch/council4/mtg/game"
	"github.com/natefinch/council4/mtg/game/id"
	"github.com/natefinch/council4/mtg/game/zone"
	"github.com/natefinch/council4/opt"
)

func untilEndOfTurnPTContinuousEffect(g *game.Game, obj *game.StackObject, permanent *game.Permanent, powerDelta, toughnessDelta int) game.ContinuousEffect {
	sourceID, sourceObjectID := damageSourceIDs(g, obj)
	effectID := g.IDGen.Next()
	return game.ContinuousEffect{
		ID:               effectID,
		SourceCardID:     sourceID,
		SourceObjectID:   sourceObjectID,
		Controller:       obj.Controller,
		Timestamp:        game.Timestamp(effectID),
		Duration:         game.DurationUntilEndOfTurn,
		CreatedTurn:      g.Turn.TurnNumber,
		AffectedObjectID: permanent.ObjectID,
		Layer:            game.LayerPowerToughnessModify,
		PowerDelta:       powerDelta,
		ToughnessDelta:   toughnessDelta,
	}
}

func effectDurationOrDefault(duration, fallback game.EffectDuration) game.EffectDuration {
	if duration == game.DurationPermanent {
		return fallback
	}
	return duration
}

func expireTurnStartDurations(g *game.Game) {
	g.ContinuousEffects = filterContinuousEffects(g.ContinuousEffects, func(effect *game.ContinuousEffect) bool {
		return effect.Duration == game.DurationUntilYourNextTurn &&
			effect.ExpiresFor == g.Turn.ActivePlayer &&
			effect.CreatedTurn < g.Turn.TurnNumber
	})
	if len(g.RuleEffects) == 0 {
		settleControlChanges(g)
		return
	}
	kept := g.RuleEffects[:0]
	for i := range g.RuleEffects {
		effect := &g.RuleEffects[i]
		if effect.Duration == game.DurationUntilYourNextTurn &&
			effect.ExpiresFor == g.Turn.ActivePlayer &&
			effect.CreatedTurn < g.Turn.TurnNumber {
			continue
		}
		kept = append(kept, *effect)
	}
	g.RuleEffects = kept
	settleControlChanges(g)
}

func expireCleanupDurations(g *game.Game) {
	g.ContinuousEffects = filterContinuousEffects(g.ContinuousEffects, func(effect *game.ContinuousEffect) bool {
		return effect.Duration == game.DurationUntilEndOfTurn || effect.Duration == game.DurationThisTurn
	})
	expirePreventionShields(g)
	expireReplacementEffects(g)
	expireRuleEffects(g)
	settleControlChanges(g)
}

// The cast event names the stack incarnation. Its immediately previous
// incarnation is the one cast from exile (CR 400.7, 601.2a).
func isBoundExileCast(event game.Event, cardID id.ID, exileVersion uint64) bool {
	return event.Kind == game.EventSpellCast && event.FromZone == zone.Exile && event.ToZone == zone.Stack &&
		cardID != 0 && event.CardID == cardID && exileVersion != 0 && event.CardZoneVersion == exileVersion+1
}

func expireExileCastDurations(g *game.Game, obj *game.StackObject, event game.Event) {
	if obj.Copy || event.FromZone != zone.Exile || event.CardID == 0 {
		return
	}
	before := len(g.ContinuousEffects)
	g.ContinuousEffects = filterContinuousEffects(g.ContinuousEffects, func(effect *game.ContinuousEffect) bool {
		return effect.Duration == game.DurationUntilSourceCastFromExile &&
			isBoundExileCast(event, effect.SourceCardID, effect.ExiledSourceZoneVersion)
	})
	if len(g.ContinuousEffects) != before {
		settleControlChanges(g)
	}
}

// The card may have been cast through independent permission before the
// granting ability resolves. Do not create a grant whose end already passed.
func exiledSourceAlreadyCast(g *game.Game, cardID id.ID, exileVersion uint64) bool {
	card, ok := g.GetCardInstance(cardID)
	if !ok || card.ZoneVersion <= exileVersion {
		return false
	}
	for i := len(g.Events) - 1; i >= 0; i-- {
		event := g.Events[i]
		if event.CardID != cardID {
			continue
		}
		if isBoundExileCast(event, cardID, exileVersion) {
			return true
		}
		if event.Kind == game.EventZoneChanged && event.CardZoneVersion <= exileVersion {
			break
		}
	}
	return false
}

// expireEndOfUpkeepDurations ends "until the end of your next upkeep" effects
// as the active player's upkeep step ends (CR 500.5). An effect created during
// this same upkeep step (same turn and upkeep-step ordinal) waits for that
// player's following upkeep step; any earlier creation point expires now.
func expireEndOfUpkeepDurations(g *game.Game) {
	g.ContinuousEffects = filterContinuousEffects(g.ContinuousEffects, func(effect *game.ContinuousEffect) bool {
		return effect.Duration == game.DurationUntilEndOfYourNextUpkeep &&
			effect.ExpiresFor == g.Turn.ActivePlayer &&
			(effect.CreatedTurn < g.Turn.TurnNumber || effect.CreatedUpkeepStep < g.Turn.UpkeepStepsThisTurn)
	})
	settleControlChanges(g)
}

// CR 800.4m ends even an end-of-next-turn duration when a departed player's
// next turn would have begun, without creating that turn or its priority windows.
func expireDepartedNextTurnDurations(g *game.Game, player game.PlayerID) {
	expires := func(duration game.EffectDuration) bool {
		return duration == game.DurationUntilYourNextTurn ||
			duration == game.DurationUntilEndOfYourNextTurn || duration == game.DurationUntilYourNextEndStep ||
			duration == game.DurationUntilEndOfYourNextUpkeep
	}
	g.ContinuousEffects = filterContinuousEffects(g.ContinuousEffects, func(effect *game.ContinuousEffect) bool {
		return effect.ExpiresFor == player && expires(effect.Duration)
	})
	g.RuleEffects = slices.DeleteFunc(g.RuleEffects, func(effect game.RuleEffect) bool {
		return effect.ExpiresFor == player && expires(effect.Duration)
	})
	settleControlChanges(g)
}

// expireConditionalControlDurations removes continuous effects whose duration
// is tied to a runtime condition: the source permanent's presence on the
// battlefield, the effect controller's continued control of the source, or the
// affected creature remaining enchanted.  It is called at state-based-action
// cadence so that stale effects are removed before legality and selector
// decisions are made.  Returns true when at least one effect was removed.
func expireConditionalControlDurations(g *game.Game) bool {
	changed := removeExpiredConditionalControlDurations(g)
	return settleControlChanges(g) || changed
}

func removeExpiredConditionalControlDurations(g *game.Game) bool {
	expired := func(effect *game.ContinuousEffect) bool {
		switch effect.Duration {
		case game.DurationForAsLongAsSourceOnBattlefield:
			// Phasing makes the source nonexistent, ending the duration even
			// though its identity remains stored on the battlefield.
			source, onBattlefield := permanentByObjectID(g, effect.SourceObjectID)
			return !onBattlefield || !activeBattlefieldPermanent(source)
		case game.DurationForAsLongAsYouControlSource:
			// Expire when the source is gone or no longer controlled by the
			// effect's controller.
			src, onBattlefield := permanentByObjectID(g, effect.SourceObjectID)
			if !onBattlefield || !activeBattlefieldPermanent(src) {
				return true
			}
			return effectiveController(g, src) != effect.Controller
		case game.DurationForAsLongAsControlledCreatureEnchanted:
			// Expire when the affected creature has left the battlefield or is
			// no longer enchanted (has no Aura attached).
			affected, onBattlefield := permanentByObjectID(g, effect.AffectedObjectID)
			if !onBattlefield || !activeBattlefieldPermanent(affected) {
				return true
			}
			return !permanentIsEnchanted(g, affected)
		case game.DurationForAsLongAsPlayerIsMonarch:
			// Expire when the player whose monarchy created the effect is no
			// longer the monarch (a different player took the crown, or no
			// player is the monarch). The bound player rides ExpiresFor.
			monarch := currentMonarch(g)
			return !monarch.Exists || monarch.Val != effect.ExpiresFor
		default:
			// Other durations are not conditional-control durations.
		}
		return false
	}
	changed := false
	for {
		before := len(g.ContinuousEffects)
		g.ContinuousEffects = filterContinuousEffects(g.ContinuousEffects, expired)
		if len(g.ContinuousEffects) == before {
			return changed
		}
		changed = true
	}
}

func filterContinuousEffects(effects []game.ContinuousEffect, expired func(*game.ContinuousEffect) bool) []game.ContinuousEffect {
	if len(effects) == 0 {
		return effects
	}
	kept := effects[:0]
	for i := range effects {
		if expired(&effects[i]) {
			continue
		}
		kept = append(kept, effects[i])
	}
	return kept
}

func scheduleDelayedTrigger(g *game.Game, obj *game.StackObject, def *game.DelayedTriggerDef) bool {
	if obj == nil || def == nil || (def.Timing == 0 && !def.EventPattern.Exists) {
		return false
	}
	boundEventPlayer, ok := capturedDelayedEventPlayer(g, obj, def)
	if def.EventPlayer.Exists && !ok {
		return false
	}
	sourceID, sourceObjectID := damageSourceIDs(g, obj)
	ability := game.TriggeredAbility{
		Text:     delayedTriggerText(g, obj, def),
		Optional: def.Optional,
		Content:  def.Content,
	}
	// Carry an intervening-if condition onto the scheduled ability's trigger so
	// the ordinary intervening-if machinery re-checks it both when the captured
	// event fires (drainReadyEventDelayedTriggers) and when the ability resolves
	// (resolveTriggeredAbilityBodyWithChoices), evaluated against the delayed
	// trigger's controller ("... if you control your commander, ...").
	if def.InterveningCondition.Exists {
		ability.Trigger.InterveningCondition = def.InterveningCondition
	}
	ability.Trigger.InterveningIfCapturedCardNotCast = def.InterveningIfCapturedCardNotCast
	capturedCardID, capturedCardZoneVersion := capturedCard(g, obj, def)
	g.DelayedTriggers = append(g.DelayedTriggers, game.DelayedTrigger{
		ID:                          g.IDGen.Next(),
		SourceID:                    sourceID,
		SourceObjectID:              sourceObjectID,
		SourceTokenDef:              obj.SourceTokenDef,
		Controller:                  obj.Controller,
		CreatedTurn:                 g.Turn.TurnNumber,
		Timing:                      def.Timing,
		Ability:                     ability,
		EventPattern:                def.EventPattern,
		OneShot:                     def.OneShot,
		Window:                      def.Window,
		CapturedTargetControllerLKI: clonePlayerIDMap(obj.TargetControllerLKI),
		CapturedTargetManaValueLKI:  cloneIntMap(obj.TargetManaValueLKI),
		BoundDamageSourceObjectID:   capturedDamageSourceObjectID(g, obj, def),
		BoundEventPlayer:            boundEventPlayer,
		BoundAttackerObjectID:       capturedAttackerObjectID(g, obj, def),
		BoundDyingObjectID:          capturedDyingObjectID(g, obj, def),
		CapturedObjectID:            capturedObjectID(g, obj, def),
		CapturedObjectIDs:           capturedObjectIDs(g, obj, def),
		CapturedCardID:              capturedCardID,
		CapturedCardZoneVersion:     capturedCardZoneVersion,
	})
	return true
}

// delayedTriggerText returns the public rules text a scheduled delayed
// triggered ability carries while pending and on the stack (CR 603.7a). A
// definition that records the delayed ability's own wording uses it. Otherwise
// the trigger carries the public text of the spell or ability whose resolution
// created it, which contains the delayed trigger's wording, narrowed to the
// trigger's own wording where it can be singled out: an event-based delayed
// trigger whose wording is a separate sentence carries only that sentence
// (delayedTriggerOwnText), and a fixed-timing one carries only the sentence that
// states its timing, without the creator's cost, trigger condition or
// conditions, through the later sentences that depend on it ("Exile that token
// at the beginning of the next end step.", delayedTriggerTimingText). No text,
// not even a definition's recorded wording, is captured from a face-down spell
// (CR 708.2, 708.4), since the delayed wording is part of that hidden text. An
// ability on the stack has its own text, independent of its source (CR 113.7a,
// 405.4), and that text was public when it was put on the stack, so it keeps
// its delayed wording even if its source is turned face down before it
// resolves; only the source's identity stays hidden (CR 708.5). No text is
// captured from the creator for a resolution context that is not a stack
// object, such as a replacement program, whose creating text is unknown.
func delayedTriggerText(g *game.Game, obj *game.StackObject, def *game.DelayedTriggerDef) string {
	text, public := creatingObjectText(g, obj)
	if !public {
		return ""
	}
	if own, ok := delayedTriggerOwnWording(text, def, obj.Kind == game.StackSpell); ok {
		return own
	}
	return text
}

// delayedTriggerOwnWording returns a delayed triggered ability's own text: the
// definition's recorded Text, or else its wording singled out of the creating
// spell's or ability's text (delayedTriggerOwnText, delayedTriggerTimingText).
// It reports false when the definition records no Text and the wording cannot
// be singled out, such as when a later sentence may belong to either ability
// ("Exile it at the beginning of the next end step. If it would leave the
// battlefield, exile it instead ..."), two delayed abilities state the same
// timing, or the creator's instruction is coordinated with the delayed one
// ("you gain 2 life, and you return this card ... at the beginning of the next
// end step").
func delayedTriggerOwnWording(text string, def *game.DelayedTriggerDef, spell bool) (string, bool) {
	if def.Text != "" {
		return def.Text, true
	}
	if def.EventPattern.Exists {
		return delayedTriggerOwnText(text)
	}
	return delayedTriggerTimingText(text, def.Timing, spell)
}

// creatingObjectText returns the public text of the spell or ability whose
// resolution creates a delayed trigger. It reports false when that text is
// hidden, which is only a face-down spell's (CR 708.2, 708.4). A face-down
// permanent has no printed abilities (CR 708.2), so a printed ability on the
// stack was announced while its source was face up, and its text stays public
// after the source is turned face down (CR 113.7a, 405.4).
func creatingObjectText(g *game.Game, obj *game.StackObject) (string, bool) {
	if obj.ID == 0 {
		return "", true
	}
	if obj.Kind == game.StackSpell {
		if obj.FaceDown {
			return "", false
		}
		spellDef, ok := stackObjectSpellDef(g, obj)
		if !ok {
			return "", true
		}
		return oracleRulesText(spellDef.OracleText), true
	}
	inline := inlineAbilityBody(obj)
	if text := game.BodyText(inline); text != "" {
		return text, true
	}
	return printedAbilityText(g, obj, inline), true
}

// capturedDelayedEventPlayer freezes the player named by an event-based delayed
// trigger's EventPlayer reference while the creating spell or ability and its
// targets are still available. A missing reference is a wildcard; an
// unresolvable reference fails scheduling so an illegal target cannot create a
// trigger that later matches an unrelated player.
func capturedDelayedEventPlayer(g *game.Game, obj *game.StackObject, def *game.DelayedTriggerDef) (opt.V[game.PlayerID], bool) {
	if !def.EventPlayer.Exists {
		return opt.V[game.PlayerID]{}, true
	}
	player, ok := resolvePlayerReference(g, obj, def.EventPlayer.Val)
	if !ok {
		return opt.V[game.PlayerID]{}, false
	}
	return opt.Val(player), true
}

// capturedObjectID freezes the permanent a fixed-phase or event-based delayed
// trigger binds to from the creating ability's CapturedObject reference,
// resolving it against the creating ability's context at schedule time. It backs
// delayed "at end of combat" disposal of the creature involved in combat
// ("destroy that creature at end of combat"), where the original combat event is
// gone once the trigger fires, so the blocked or damaged creature must be
// captured now; delayed disposal of a single permanent an earlier clause in the
// same resolution published under a linked key, where the reference is that
// linked object so each activation captures the permanent it acted on (created
// tokens use capturedObjectIDs, since a replacement can multiply them); and a delayed trigger acting on its own source, which captures that
// permanent object rather than a later object for the same card (CR 603.7c). It
// returns zero when the definition carries no such reference or the permanent
// cannot be identified, in which case the trigger's content finds nothing and
// does nothing.
func capturedObjectID(g *game.Game, obj *game.StackObject, def *game.DelayedTriggerDef) id.ID {
	if !def.CapturedObject.Exists {
		return 0
	}
	objectID, _ := newReferenceResolver(g, obj).objectIdentityID(def.CapturedObject.Val)
	return objectID
}

// capturedObjectIDs freezes every permanent a fixed-phase delayed trigger binds
// to from the creating ability's CapturedObjectGroup reference, resolving the
// referenced linked-object key against the creating ability's context at
// schedule time. It backs delayed disposal of several permanents an earlier
// clause in the same resolution created and published under one linked key
// ("... create a token that's a copy of this creature ... Exile the tokens at
// end of combat.", the myriad keyword CR 702.116). It returns nil when the
// definition carries no such reference, in which case the trigger's content
// finds nothing and does nothing.
func capturedObjectIDs(g *game.Game, obj *game.StackObject, def *game.DelayedTriggerDef) []id.ID {
	if !def.CapturedObjectGroup.Exists {
		return nil
	}
	reference := def.CapturedObjectGroup.Val
	if reference.Kind() != game.ObjectReferenceLinkedObject {
		return nil
	}
	var ids []id.ID
	for _, linked := range linkedObjects(g, linkedObjectSourceKey(g, obj, reference.LinkID())) {
		if linked.ObjectID != 0 {
			ids = append(ids, linked.ObjectID)
		}
	}
	return ids
}

// capturedCardCastBy reports whether controller cast the captured card
// incarnation identified by cardID and version, for a delayed trigger's
// intervening "if you haven't cast the card" (CR 603.4). Casting moves that
// exact object to the stack (CR 601.2a), the zone change that gives the card its
// next incarnation, so the cast event names version+1. The scan stops at the
// captured incarnation's own arrival; earlier casts of the card were different
// objects (CR 400.7).
func capturedCardCastBy(g *game.Game, cardID id.ID, version uint64, controller game.PlayerID) bool {
	if cardID == 0 {
		return false
	}
	for index := len(g.Events) - 1; index >= 0; index-- {
		event := &g.Events[index]
		if event.CardID != cardID {
			continue
		}
		if event.CardZoneVersion == version && event.Kind == game.EventZoneChanged {
			return false
		}
		if event.Kind == game.EventSpellCast && event.CardZoneVersion == version+1 && event.Controller == controller {
			return true
		}
	}
	return false
}

// capturedCard freezes the card a fixed-phase delayed trigger binds to from the
// creating ability's CapturedCard reference, resolving the referenced linked
// object key against the creating ability's context at schedule time and reading
// its card and zone-incarnation identity rather than a permanent's object
// identity. It backs delayed
// return of a card an earlier clause in the same resolution exiled and published
// under a linked key ("Exile the top card of your library face down. Put that
// card into your hand at the beginning of your next end step.", Necropotence),
// where the exiled card is not a permanent so it is identified by CardID, and the
// shared link key may be reused by a later activation before the trigger fires,
// so the card must be captured now. It returns zero values when the definition
// carries no such reference or no current card was published (an empty library
// exiled nothing), in which case the trigger's content finds nothing and does
// nothing.
func capturedCard(g *game.Game, obj *game.StackObject, def *game.DelayedTriggerDef) (id.ID, uint64) {
	if !def.CapturedCard.Exists {
		return 0, 0
	}
	reference := def.CapturedCard.Val
	if reference.Kind() != game.ObjectReferenceLinkedObject {
		var cardReference game.CardReference
		switch reference.Kind() {
		case game.ObjectReferenceSourcePermanent, game.ObjectReferenceSourceCard:
			cardReference.Kind = game.CardReferenceSource
		case game.ObjectReferenceEventPermanent:
			cardReference.Kind = game.CardReferenceEvent
		default:
			return 0, 0
		}
		cardID, _, ok := resolveCardReference(g, obj, cardReference)
		if !ok {
			return 0, 0
		}
		card, ok := g.GetCardInstance(cardID)
		if !ok || card.ZoneVersion == 0 {
			return 0, 0
		}
		if reference.Kind() == game.ObjectReferenceSourceCard &&
			(obj.SourceZone == zone.None || card.ZoneVersion != obj.SourceZoneVersion) {
			return 0, 0
		}
		if reference.Kind() == game.ObjectReferenceSourcePermanent {
			snapshot, ok := lastKnownObject(g, obj.SourceID)
			if !ok || snapshot.CardID != cardID || !slices.ContainsFunc(snapshot.ZoneCards, func(zoneCard game.ZoneCardSnapshot) bool {
				return zoneCard.CardID == cardID && zoneCard.ZoneVersion == card.ZoneVersion
			}) {
				return 0, 0
			}
		}
		return cardID, card.ZoneVersion
	}
	for _, linked := range linkedObjects(g, linkedObjectSourceKey(g, obj, reference.LinkID())) {
		if linked.CardID == 0 {
			continue
		}
		card, ok := linkedCardInstance(g, linked)
		if !ok {
			continue
		}
		return linked.CardID, card.ZoneVersion
	}
	return 0, 0
}

// capturedDamageSourceObjectID resolves the permanent a combat-damage delayed
// trigger binds to from the creating ability's DamageSourceObject reference, so
// the scheduled trigger fires only on combat damage dealt by that specific
// object ("... target creature ... Whenever that creature deals combat damage to
// a player this turn, ..."). It returns zero when the definition carries no such
// reference or the captured permanent is already gone, in which case the trigger
// never fires.
func capturedDamageSourceObjectID(g *game.Game, obj *game.StackObject, def *game.DelayedTriggerDef) id.ID {
	if !def.DamageSourceObject.Exists {
		return 0
	}
	reference := def.DamageSourceObject.Val
	if reference.Kind() != game.ObjectReferenceLinkedObject {
		return 0
	}
	for _, linked := range linkedObjects(g, linkedObjectSourceKey(g, obj, reference.LinkID())) {
		if linked.ObjectID != 0 {
			return linked.ObjectID
		}
	}
	return 0
}

// capturedAttackerObjectID resolves the permanent an attacker-declared delayed
// trigger binds to from the creating ability's CapturedAttackerObject reference,
// so the scheduled trigger fires only when that specific object is declared as
// an attacker ("... target creature ... Whenever that creature attacks the
// monarch this turn, ..."). It mirrors capturedDamageSourceObjectID and returns
// zero when the definition carries no such reference or the captured permanent is
// already gone, in which case the trigger never fires.
func capturedAttackerObjectID(g *game.Game, obj *game.StackObject, def *game.DelayedTriggerDef) id.ID {
	if !def.CapturedAttackerObject.Exists {
		return 0
	}
	reference := def.CapturedAttackerObject.Val
	if reference.Kind() != game.ObjectReferenceLinkedObject {
		return 0
	}
	for _, linked := range linkedObjects(g, linkedObjectSourceKey(g, obj, reference.LinkID())) {
		if linked.ObjectID != 0 {
			return linked.ObjectID
		}
	}
	return 0
}

// capturedDyingObjectID resolves the permanent a permanent-died delayed trigger
// binds to from the creating ability's CapturedDyingObject reference, so the
// scheduled trigger fires only when that specific object dies ("... target
// creature an opponent controls ... When the creature an opponent controls dies
// this turn, ..."). Unlike capturedDamageSourceObjectID and
// capturedAttackerObjectID, the reference is a target permanent rather than a
// linked object, so it resolves through objectIdentityID (the same path
// capturedObjectID uses). It returns zero when the definition carries no such
// reference or the captured permanent cannot be identified, in which case the
// trigger never fires.
func capturedDyingObjectID(g *game.Game, obj *game.StackObject, def *game.DelayedTriggerDef) id.ID {
	if !def.CapturedDyingObject.Exists {
		return 0
	}
	objectID, _ := newReferenceResolver(g, obj).objectIdentityID(def.CapturedDyingObject.Val)
	return objectID
}

// drainReadyEventDelayedTriggers fires event-based delayed triggers whose stored
// event pattern matches the freshly emitted events, reusing the ordinary
// triggered-ability matcher bound to the trigger's stored controller. Like an
// ordinary triggered ability (CR 603.2, one instance per matching event), a
// per-object repeating trigger ("whenever a creature dies this turn") fires once
// per matching event, so several creatures dying simultaneously fire it once
// each; the trigger stays until its window ends. A "one or more ... this turn"
// (OneOrMore) trigger instead fires once per simultaneous batch (CR 603.3e),
// matching how ordinary triggers coalesce OneOrMore pendings. A one-shot trigger
// ("the next time you cast ...") fires at most once and is then removed, even if
// several events match in the same drain; if none match it is retained to catch a
// later event.
func drainReadyEventDelayedTriggers(g *game.Game, events []game.Event) []pendingTriggeredAbility {
	if len(g.DelayedTriggers) == 0 || len(events) == 0 {
		return nil
	}
	remaining := g.DelayedTriggers[:0]
	var pending []pendingTriggeredAbility
	for i := range g.DelayedTriggers {
		trigger := &g.DelayedTriggers[i]
		if !trigger.EventPattern.Exists {
			remaining = append(remaining, *trigger)
			continue
		}
		// A this-turn window never reaches a later turn's events, even if the
		// trigger was not yet removed at its turn's end.
		if trigger.Window == game.DelayedWindowThisTurn && trigger.CreatedTurn != g.Turn.TurnNumber {
			continue
		}
		matchEvents := matchEventDelayedTriggerEvents(g, trigger, events)
		if len(matchEvents) == 0 {
			remaining = append(remaining, *trigger)
			continue
		}
		pattern := trigger.EventPattern.Val
		fired := false
		seenOneOrMoreBatch := make(map[triggerBatchKey]bool)
		for j := range matchEvents {
			matchEvent := matchEvents[j]
			if matchEvent.ManaTriggersResolved {
				body := trigger.Ability
				body.Trigger.Pattern = trigger.EventPattern.Val
				if triggeredManaAbility(&body, matchEvent) {
					continue
				}
			}
			// A "one or more ... this turn" delayed trigger fires once per
			// simultaneous batch, not once per event (CR 603.3e), mirroring how
			// ordinary triggered abilities coalesce OneOrMore pendings sharing a
			// SimultaneousID (coalescePendingTriggeredAbilities). Per-object
			// patterns keep the per-event fan-out below; SimultaneousID 0 and
			// distinct SimultaneousIDs remain separate firings.
			if pattern.OneOrMore && matchEvent.SimultaneousID != 0 {
				key := triggerBatchKey{
					sourceID:     trigger.SourceObjectID,
					controller:   trigger.Controller,
					event:        matchEvent.Kind,
					simultaneous: matchEvent.SimultaneousID,
				}
				if pattern.OneOrMorePerPlayer {
					key.player = matchEvent.Player
				}
				if pattern.OneOrMorePerAttackTarget {
					key.attackTarget = matchEvent.AttackTarget
				}
				if pattern.OneOrMorePerDamagedPlayer {
					key.damagedPlayer = matchEvent.Player
				}
				if seenOneOrMoreBatch[key] {
					continue
				}
				seenOneOrMoreBatch[key] = true
			}
			// An intervening-if condition is re-checked as each captured event
			// fires (CR 603.4). When it fails the ability does not trigger for
			// that event ("... if you control your commander, ...").
			if trigger.Ability.Trigger.InterveningCondition.Exists {
				source, _ := permanentByObjectID(g, trigger.SourceObjectID)
				if !triggerInterveningIf(g, source, trigger.Controller, &trigger.Ability.Trigger, &matchEvent) {
					continue
				}
			}
			ability := trigger.Ability
			fire := firedDelayedTrigger(trigger, &ability)
			fire.event = matchEvent
			fire.hasEvent = true
			pending = append(pending, fire)
			fired = true
			// A one-shot delayed trigger fires only once even when several
			// matching events occur simultaneously.
			if trigger.OneShot {
				break
			}
		}
		// A repeating trigger stays until its window ends; a one-shot trigger is
		// retained only if it did not fire, so it can still catch a later event.
		if !trigger.OneShot || !fired {
			remaining = append(remaining, *trigger)
		}
	}
	g.DelayedTriggers = remaining
	return pending
}

// matchEventDelayedTriggerEvents returns every freshly emitted event that
// satisfies an event-based delayed trigger's pattern, in emission order. The
// trigger's stored controller drives controller-relative pattern filters so "you
// cast a spell" stays bound to the trigger's controller regardless of the
// creating permanent's current state. The source permanent, when still present,
// supplies object identity for self-referential filters. Returning all matches
// lets the caller fire the trigger once per matching event, as an ordinary
// triggered ability would.
func matchEventDelayedTriggerEvents(g *game.Game, trigger *game.DelayedTrigger, events []game.Event) []game.Event {
	pattern := trigger.EventPattern.Val
	source, _ := permanentByObjectID(g, trigger.SourceObjectID)
	var matched []game.Event
	for i := range events {
		if trigger.BoundEventPlayer.Exists && events[i].Player != trigger.BoundEventPlayer.Val {
			continue
		}
		if pattern.DamageSourceCaptured &&
			(trigger.BoundDamageSourceObjectID == 0 ||
				events[i].SourceObjectID != trigger.BoundDamageSourceObjectID) {
			continue
		}
		if pattern.AttackerCaptured &&
			(trigger.BoundAttackerObjectID == 0 ||
				events[i].SourceObjectID != trigger.BoundAttackerObjectID) {
			continue
		}
		if pattern.DyingObjectCaptured &&
			(trigger.BoundDyingObjectID == 0 ||
				events[i].PermanentID != trigger.BoundDyingObjectID) {
			continue
		}
		if triggerMatchesEventForController(g, source, trigger.Controller, &pattern, events[i]) &&
			(!creatureEntryTriggersSuppressed(g, &events[i]) || triggerObservesGraveyardDeparture(&pattern, &events[i])) {
			matched = append(matched, events[i])
		}
	}
	return matched
}

// expireEventDelayedTriggers removes event-based delayed triggers whose
// this-turn window has ended. It runs when the turn ends, after its last cleanup
// step, not with the cleanup step's "this turn" effects (CR 514.2): a delayed
// triggered ability is created by a one-shot effect (CR 603.7a-b), and the turn
// is not over while cleanup performs state-based actions or grants priority
// (CR 514.3a). So "when that creature dies this turn" still sees a creature
// dying to a cleanup state-based action or to a spell cast during cleanup.
func expireEventDelayedTriggers(g *game.Game) {
	if len(g.DelayedTriggers) == 0 {
		return
	}
	kept := g.DelayedTriggers[:0]
	for i := range g.DelayedTriggers {
		trigger := &g.DelayedTriggers[i]
		if trigger.EventPattern.Exists && trigger.Window == game.DelayedWindowThisTurn {
			continue
		}
		kept = append(kept, *trigger)
	}
	g.DelayedTriggers = kept
}

func drainReadyDelayedTriggers(g *game.Game, events []game.Event) []pendingTriggeredAbility {
	if len(g.DelayedTriggers) == 0 {
		return nil
	}
	timing := delayedTriggerTimingForStepBoundary(events)
	if timing == 0 {
		return nil
	}
	remaining := g.DelayedTriggers[:0]
	var pending []pendingTriggeredAbility
	for i := range g.DelayedTriggers {
		trigger := &g.DelayedTriggers[i]
		if !delayedTriggerReadyAtBoundary(g, trigger, timing) {
			remaining = append(remaining, *trigger)
			continue
		}
		// An intervening "if you haven't cast the card" is checked as the
		// trigger event occurs; when false, the ability doesn't trigger and,
		// like any delayed trigger, is used up (CR 603.4, 603.7b).
		if trigger.Ability.Trigger.InterveningIfCapturedCardNotCast &&
			capturedCardCastBy(g, trigger.CapturedCardID, trigger.CapturedCardZoneVersion, trigger.Controller) {
			continue
		}
		ability := trigger.Ability
		pending = append(pending, firedDelayedTrigger(trigger, &ability))
	}
	g.DelayedTriggers = remaining
	return pending
}

// firedDelayedTrigger builds the pending triggered ability a delayed trigger
// becomes when it fires (CR 603.7b), carrying every object it was bound to when
// created (CR 603.7c) onto the stack: the permanents and card its content acts
// on and the damage source, attacker or dying permanent whose event it awaited.
func firedDelayedTrigger(trigger *game.DelayedTrigger, ability *game.TriggeredAbility) pendingTriggeredAbility {
	return pendingTriggeredAbility{
		controller:                  trigger.Controller,
		sourceID:                    trigger.SourceObjectID,
		sourceCardID:                trigger.SourceID,
		sourceToken:                 trigger.SourceTokenDef,
		inline:                      ability,
		capturedTargetControllerLKI: clonePlayerIDMap(trigger.CapturedTargetControllerLKI),
		capturedTargetManaValueLKI:  cloneIntMap(trigger.CapturedTargetManaValueLKI),
		capturedObjectID:            trigger.CapturedObjectID,
		capturedObjectIDs:           append([]id.ID(nil), trigger.CapturedObjectIDs...),
		capturedCardID:              trigger.CapturedCardID,
		capturedCardZoneVersion:     trigger.CapturedCardZoneVersion,
		rebound:                     trigger.Rebound,
		boundEventObjectIDs: boundObjectIDs(0, nil,
			trigger.BoundDamageSourceObjectID,
			trigger.BoundAttackerObjectID,
			trigger.BoundDyingObjectID,
		),
	}
}

// delayedTriggerReadyAtBoundary reports whether a fixed-phase delayed trigger
// fires at the step boundary whose timing is boundaryTiming. Most timings fire at
// the matching boundary. "Next upkeep" additionally requires a later turn than
// the one that created it so a trigger scheduled during its own upkeep waits for
// the following turn. The controller-keyed timings additionally require the
// trigger's controller to be the active player, so an intervening opponent's step
// does not consume them: "your next main phase" fires at a main-phase boundary of
// the controller's turn, "your next end step" ("Put that card into your hand
// at the beginning of your next end step.", Necropotence) fires at an end-step
// boundary of the controller's turn, and "your next upkeep" (rebound) fires at
// an upkeep boundary of the controller's turn. Because a delayed trigger is
// always created after the current step's beginning event has passed,
// activating during your own end step correctly waits for your following
// turn's end step.
func delayedTriggerReadyAtBoundary(g *game.Game, trigger *game.DelayedTrigger, boundaryTiming game.DelayedTriggerTiming) bool {
	// A trigger bound to one extra turn ("that turn's end step") waits through
	// every other turn.
	if trigger.ExtraTurnID != 0 && trigger.ExtraTurnID != g.Turn.ExtraTurnID {
		return false
	}
	switch trigger.Timing {
	case game.DelayedAtBeginningOfNextUpkeep:
		return boundaryTiming == game.DelayedAtBeginningOfNextUpkeep && trigger.CreatedTurn < g.Turn.TurnNumber
	case game.DelayedAtBeginningOfNextMainPhase:
		return boundaryTiming == game.DelayedAtBeginningOfNextMainPhase && trigger.Controller == g.Turn.ActivePlayer
	case game.DelayedAtBeginningOfYourNextEndStep:
		return boundaryTiming == game.DelayedAtBeginningOfNextEndStep && trigger.Controller == g.Turn.ActivePlayer
	case game.DelayedAtBeginningOfYourNextUpkeep:
		return boundaryTiming == game.DelayedAtBeginningOfNextUpkeep && trigger.Controller == g.Turn.ActivePlayer
	default:
		return boundaryTiming == trigger.Timing
	}
}

func delayedTriggerTimingForStepBoundary(events []game.Event) game.DelayedTriggerTiming {
	for i := range events {
		event := &events[i]
		if event.Kind != game.EventBeginningOfStep {
			continue
		}
		switch event.Step {
		case game.StepUpkeep:
			return game.DelayedAtBeginningOfNextUpkeep
		case game.StepEnd:
			return game.DelayedAtBeginningOfNextEndStep
		case game.StepPrecombatMain, game.StepPostcombatMain:
			return game.DelayedAtBeginningOfNextMainPhase
		case game.StepEndOfCombat:
			return game.DelayedAtEndOfCombat
		default:
			// Other steps do not schedule a delayed trigger; keep scanning.
		}
	}
	return 0
}

func clonePlayerIDMap(source map[int]game.PlayerID) map[int]game.PlayerID {
	if len(source) == 0 {
		return nil
	}
	clone := make(map[int]game.PlayerID, len(source))
	maps.Copy(clone, source)
	return clone
}

func cloneIntMap(source map[int]int) map[int]int {
	if len(source) == 0 {
		return nil
	}
	clone := make(map[int]int, len(source))
	maps.Copy(clone, source)
	return clone
}
