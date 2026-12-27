package rules

import (
	"slices"

	"github.com/natefinch/council4/mtg/game"
	"github.com/natefinch/council4/mtg/game/id"
	"github.com/natefinch/council4/mtg/game/types"
	"github.com/natefinch/council4/mtg/game/zone"
	"github.com/natefinch/council4/mtg/rules/payment"
	"github.com/natefinch/council4/opt"
)

func (e *Engine) resolveTopOfStack(g *game.Game, log *TurnLog) {
	e.resolveTopOfStackWithChoices(g, [game.NumPlayers]PlayerAgent{}, log)
}

// resolveTopOfStackWithChoices resolves the object on top of the stack.
// CR 608.1: each time all players pass in succession, the spell or ability on
// top of the stack resolves. The per-kind resolve paths handle the destination:
// a permanent spell enters the battlefield (CR 608.3), while an instant or
// sorcery spell or an ability goes to the graveyard or leaves the stack
// (CR 608.2n).
func (e *Engine) resolveTopOfStackWithChoices(g *game.Game, agents [game.NumPlayers]PlayerAgent, log *TurnLog) {
	obj, ok := g.Stack.Pop()
	if !ok {
		return
	}
	previous, _ := g.ChoiceContext()
	e.setReplacementChoiceContext(g, agents, log)
	defer g.SetChoiceContext(previous)
	var resolvedEvent game.Event
	if obj.Kind == game.StackSpell {
		resolvedEvent = spellResolvedEvent(g, obj)
	}
	startEntry := log.entryCount()
	eventsBefore := len(g.Events)
	result := e.resolveStackObjectWithChoices(g, obj, agents, log)
	releaseStateTriggerLatch(g, obj)
	// A dungeon room ability completes the dungeon as it leaves the stack (CR
	// 309.7), after its effect resolves so "whenever you complete a dungeon"
	// triggers order correctly.
	completeDungeonForStackObject(g, obj)
	if obj.Kind == game.StackSpell && spellResolved(result) {
		emitEvent(g, resolvedEvent)
	}
	recordEnteredBattlefield(g, log, eventsBefore)
	log.addResolve(ResolveLog{
		StackObjectID: obj.ID,
		SourceID:      loggedStackSourceID(obj),
		Controller:    obj.Controller,
		Kind:          obj.Kind,
		Result:        result,
		SourceName:    stackObjectSourceName(g, obj),
		StartEntry:    startEntry,
	})
}

func loggedStackSourceID(obj *game.StackObject) id.ID {
	if obj.Miracle {
		// Reveal the name, not an ID that tracks later hidden objects.
		return 0
	}
	return obj.SourceID
}

// recordEnteredBattlefield logs each permanent that entered the battlefield while
// the just-resolved stack object was resolving, scanning the events emitted since
// eventsBefore. These entries fall in the resolution's [StartEntry, resolve)
// range, so a report can show a fetched land or created token nested under the
// spell or ability that caused it. Priority-time entries (a land drop) are not
// scanned here, so they are not double-reported.
func recordEnteredBattlefield(g *game.Game, log *TurnLog, eventsBefore int) {
	if log == nil {
		return
	}
	for i := eventsBefore; i < len(g.Events); i++ {
		event := g.Events[i]
		if event.Kind != game.EventPermanentEnteredBattlefield {
			continue
		}
		log.addEnter(PermanentEnterLog{
			Permanent:  event.PermanentID,
			SourceID:   event.CardID,
			TokenName:  event.TokenName,
			Controller: event.Controller,
		})
	}
}

// stackObjectSourceName resolves the display name of a stack object's source —
// the effective name of an activated or triggered ability's battlefield source
// (abilitySourceEffectiveName), else a token definition, the source card
// instance for an ability, or the card instance a spell was cast from.
func stackObjectSourceName(g *game.Game, obj *game.StackObject) string {
	if obj.Miracle && obj.TriggerEvent.RevealedCardDef != nil {
		return obj.TriggerEvent.RevealedCardDef.Name
	}
	if obj.Kind != game.StackSpell {
		if name, ok := abilitySourceEffectiveName(g, obj.SourceID); ok {
			return name
		}
	}
	if obj.SourceTokenDef != nil {
		return obj.SourceTokenDef.Name
	}
	if instance, ok := g.CardInstances[obj.SourceCardID]; ok && instance.Def != nil {
		return instance.Def.Name
	}
	if instance, ok := g.CardInstances[obj.SourceID]; ok && instance.Def != nil {
		return instance.Def.Name
	}
	return ""
}

// abilitySourceEffectiveName returns the name of the face-up battlefield
// permanent identified by objectID as the source of an activated, triggered or
// delayed triggered ability: its current effective name, including copy and
// name-changing effects (CR 707.2, 613.1), while it remains on the battlefield,
// else its last-known name from when it left (CR 113.7a, 603.7e). A copy of a
// face-down permanent is legitimately nameless. ok is false when objectID is
// not such a permanent — a card in another zone, a spell, or a face-down
// permanent whose identity callers protect separately — so callers keep their
// printed-definition fallback.
func abilitySourceEffectiveName(g *game.Game, objectID id.ID) (string, bool) {
	if objectID == 0 {
		return "", false
	}
	if permanent, ok := permanentByObjectID(g, objectID); ok {
		if permanent.FaceDown {
			return "", false
		}
		return permanentEffectiveName(g, permanent), true
	}
	snapshot, ok := lastKnownObject(g, objectID)
	if !ok || snapshot.FromZone != zone.Battlefield || snapshot.FaceDown {
		return "", false
	}
	return snapshot.Name, true
}

func (e *Engine) resolveStackObject(g *game.Game, obj *game.StackObject, log *TurnLog) string {
	return e.resolveStackObjectWithChoices(g, obj, [game.NumPlayers]PlayerAgent{}, log)
}

func (e *Engine) resolveStackObjectWithChoices(g *game.Game, obj *game.StackObject, agents [game.NumPlayers]PlayerAgent, log *TurnLog) string {
	switch obj.Kind {
	case game.StackSpell:
		return e.resolveSpellWithChoices(g, obj, agents, log)
	case game.StackActivatedAbility:
		return e.resolveActivatedAbilityWithChoices(g, obj, agents, log)
	case game.StackTriggeredAbility:
		return e.resolveTriggeredAbilityWithChoices(g, obj, agents, log)
	default:
		return "resolved"
	}
}

// Capture the spell's public characteristics before resolution can transfer
// its color effects or move the backing card out of the stack.
func spellResolvedEvent(g *game.Game, obj *game.StackObject) game.Event {
	event := game.Event{
		Kind:          game.EventSpellResolved,
		SourceID:      obj.SourceID,
		StackObjectID: obj.ID,
		Controller:    obj.Controller,
		CardID:        obj.SourceID,
	}
	if obj.FaceDown || (obj.Copy && obj.SourceID == 0) || len(spellEffectsInLayer(g, obj.ID, game.LayerColor)) != 0 {
		if def, ok := stackSpellCharacteristicsDef(g, obj); ok {
			event.FaceDown = obj.FaceDown
			event.CardTypes, event.CardSupertypes, event.CardSubtypes = def.Types, def.Supertypes, def.Subtypes
			event.Colors = def.Colors
			event.ManaValue = stackObjectKnownManaValue(g, obj)
			event.CardCharacteristicsKnown = true
		}
	}
	return event
}

// spellResolved reports whether a spell's resolution result means it resolved
// (CR 608.2, 608.3), whatever its final destination: a rebound exile, a
// shuffle into its owner's library or a return to hand still follows a
// completed resolution (CR 608.2n). Countered, fizzled and missing spells
// didn't resolve.
func spellResolved(result string) bool {
	switch result {
	case "resolved", "battlefield", "entry replaced", "graveyard", "exile", "adventure exile", "rebound exile",
		"library", "hand", "mutated":
		return true
	default:
		return false
	}
}

func (e *Engine) resolveActivatedAbility(g *game.Game, obj *game.StackObject, log *TurnLog) string {
	return e.resolveActivatedAbilityWithChoices(g, obj, [game.NumPlayers]PlayerAgent{}, log)
}

func (e *Engine) resolveActivatedAbilityWithChoices(g *game.Game, obj *game.StackObject, agents [game.NumPlayers]PlayerAgent, log *TurnLog) string {
	obj.ResolutionOrdinalThisTurn = 0
	defer func() { obj.ResolutionOrdinalThisTurn = 0 }()
	permanent, permanentOK := permanentByObjectID(g, obj.SourceID)
	def, defOK := stackObjectSourceDef(g, obj)
	if !defOK && permanentOK {
		if physicalDef, ok := physicalPermanentDef(g, permanent); ok {
			def, defOK = physicalDef.FaceDef(obj.Face)
		}
	}
	if !defOK {
		return "missing source"
	}
	body := stackObjectActivatedBody(def, obj)
	if body == nil {
		return "missing source"
	}
	activatedBody, activatedOK := body.(*game.ActivatedAbility)
	if activatedOK && obj.Ninjutsu && game.BodyHasKeyword(activatedBody, game.Ninjutsu) {
		player, ok := playerByID(g, obj.Controller)
		if !ok || !player.Hand.Contains(obj.SourceCardID) {
			return "resolved"
		}

		card, ok := g.GetCardInstance(obj.SourceCardID)
		if !ok || card.ZoneVersion != obj.SourceZoneVersion || !player.Hand.Remove(obj.SourceCardID) {
			return "missing source"
		}
		ninja, ok := createCardPermanentFaceWithOptions(
			e,
			g,
			card,
			obj.Controller,
			zone.Hand,
			game.FaceFront,
			nil,
			permanentCreationOptions{ForceTapped: true},
			agents,
			log,
		)
		if !ok {
			player.Hand.Add(obj.SourceCardID)
			return "missing source"
		}
		if g.Combat != nil && ninjutsuAttackTargetValid(g, obj.NinjutsuAttackTarget) {
			g.Combat.Attackers = append(g.Combat.Attackers, game.AttackDeclaration{
				Attacker: ninja.ObjectID,
				Target:   obj.NinjutsuAttackTarget,
			})
			recordAttackCombatants(g, g.Combat.Attackers[len(g.Combat.Attackers)-1])
		}
		return "resolved"
	}
	if permanentOK && activatedOK && isEquipmentPermanent(g, permanent) && bodyAttachesLikeEquip(activatedBody) {
		sourceObjectID := obj.SourceID
		if !permanentOK {
			sourceObjectID = 0
		}
		if !bodyHasAnyLegalTargetsFromSourceObject(g, def, sourceObjectID, activatedBody, obj) {
			return "countered by rules"
		}
		if len(obj.Targets) != 1 || obj.Targets[0].Kind != game.TargetPermanent {
			return "countered by rules"
		}
		target, ok := permanentByObjectID(g, obj.Targets[0].PermanentID)
		if !ok || !attachPermanentWithChoices(g, permanent, target, &replacementChoiceContext{
			engine: e,
			agents: agents,
			log:    log,
		}) {
			return "countered by rules"
		}
		return "resolved"
	}

	if activatedOK {
		if !bodyHasAnyLegalTargetsFromSourceObject(g, def, obj.SourceID, activatedBody, obj) {
			return "countered by rules"
		}
		if !recordActivatedAbilityResolution(g, obj, activatedBody) {
			return "missing resolution identity"
		}
		if len(activatedBody.Content.Modes) > 0 {
			e.resolveAbilityContentWithChoices(g, obj, activatedBody.Content, agents, log)
		}
		return "resolved"
	}
	loyaltyBody, loyaltyOK := body.(*game.LoyaltyAbility)
	if !loyaltyOK {
		return "missing source"
	}
	if !bodyHasAnyLegalTargetsFromSourceObject(g, def, obj.SourceID, loyaltyBody, obj) {
		return "countered by rules"
	}
	if len(loyaltyBody.Content.Modes) > 0 {
		e.resolveAbilityContentWithChoices(g, obj, loyaltyBody.Content, agents, log)
		return "resolved"
	}
	return "resolved"
}

func stackObjectActivatedBody(def *game.CardDef, obj *game.StackObject) game.Ability {
	if obj.InlineActivated != nil {
		return obj.InlineActivated
	}
	if obj.InlineLoyalty != nil {
		return obj.InlineLoyalty
	}
	return def.BodyAt(obj.AbilityIndex)
}

func ninjutsuAttackTargetValid(g *game.Game, target game.AttackTarget) bool {
	if !isPlayerAlive(g, target.Player) {
		return false
	}
	if target.IsPlayerAttack() {
		return true
	}
	permanent, ok := attackTargetPermanent(g, target)
	return ok && !permanent.PhasedOut
}

func (e *Engine) resolveTriggeredAbility(g *game.Game, obj *game.StackObject, log *TurnLog) string {
	return e.resolveTriggeredAbilityWithChoices(g, obj, [game.NumPlayers]PlayerAgent{}, log)
}

func (e *Engine) resolveTriggeredAbilityWithChoices(g *game.Game, obj *game.StackObject, agents [game.NumPlayers]PlayerAgent, log *TurnLog) string {
	if obj.Miracle {
		return e.resolveMiracleTrigger(g, obj, agents, log)
	}
	if obj.SiegeDefeat {
		return e.resolveSiegeDefeat(g, obj, agents, log)
	}
	if obj.Rebound {
		return e.resolveReboundTrigger(g, obj, agents, log)
	}
	if obj.SuspendCast {
		return e.resolveSuspendCastTrigger(g, obj, agents, log)
	}
	if obj.SuspendUpkeep {
		return resolveSuspendUpkeepTrigger(g, obj)
	}
	if obj.InlineTrigger != nil {
		source, _ := stackObjectSourceDef(g, obj)
		return e.resolveTriggeredAbilityBodyWithChoices(g, obj, source, obj.InlineTrigger, agents, log)
	}
	def, ok := stackObjectSourceDef(g, obj)
	if !ok {
		return "missing source"
	}
	body, ok := def.BodyAt(obj.AbilityIndex).(*game.TriggeredAbility)
	if !ok {
		return "missing source"
	}
	return e.resolveTriggeredAbilityBodyWithChoices(g, obj, def, body, agents, log)
}

func (e *Engine) resolveTriggeredAbilityBodyWithChoices(g *game.Game, obj *game.StackObject, source *game.CardDef, body *game.TriggeredAbility, agents [game.NumPlayers]PlayerAgent, log *TurnLog) string {
	obj.ResolutionOrdinalThisTurn = 0
	defer func() { obj.ResolutionOrdinalThisTurn = 0 }()
	if body == nil {
		return "missing source"
	}
	if _, ok := game.BodyWardCost(body); ok {
		return e.resolveWardTriggeredAbilityWithChoices(g, obj, body, agents, log)
	}
	if _, ok := game.BodyMadnessCost(body); ok {
		return e.resolveMadnessTriggeredAbilityWithChoices(g, obj, body, agents, log)
	}
	if game.BodyHasKeyword(body, game.Cascade) {
		return e.resolveCascadeTriggeredAbility(g, obj, agents, log)
	}
	if game.BodyHasKeyword(body, game.Storm) {
		return e.resolveStormTriggeredAbility(g, obj, agents, log)
	}
	if game.BodyHasKeyword(body, game.Conspire) {
		return e.resolveConspireTriggeredAbility(g, obj, agents, log)
	}
	var event *game.Event
	if obj.HasTriggerEvent {
		event = &obj.TriggerEvent
	}
	sourcePermanent, _ := permanentByObjectID(g, obj.SourceID)
	if !triggerInterveningIfWithObject(g, sourcePermanent, obj.Controller, &body.Trigger, event, obj) {
		return "intervening if false"
	}
	if !bodyTargetResolutionAllowed(g, source, obj.SourceID, body, obj, body.ResolveWithIllegalTargets) {
		return "countered by rules"
	}
	if body.Optional && !e.chooseMay(g, agents, obj.Controller, "Apply optional triggered ability?", log) {
		return "declined"
	}
	if body.CountsResolutionsThisTurn {
		if g.ResolvedTriggeredAbilitiesThisTurn == nil {
			g.ResolvedTriggeredAbilitiesThisTurn = make(map[game.TriggeredAbilityUse]int)
		}
		g.ResolvedTriggeredAbilitiesThisTurn[game.TriggeredAbilityUse{SourceID: obj.SourceID, AbilityIndex: obj.AbilityIndex}]++
		obj.ResolutionOrdinalThisTurn = g.ResolvedTriggeredAbilitiesThisTurn[game.TriggeredAbilityUse{SourceID: obj.SourceID, AbilityIndex: obj.AbilityIndex}]
	}
	e.resolveAbilityContentWithChoices(g, obj, body.Content, agents, log)
	return "resolved"
}

func (e *Engine) resolveWardTriggeredAbilityWithChoices(g *game.Game, obj *game.StackObject, ability *game.TriggeredAbility, agents [game.NumPlayers]PlayerAgent, log *TurnLog) string {
	targetObj, ok := stackObjectByID(g, obj.WardTargetStackObjectID)
	if !ok {
		return "resolved"
	}
	payer := targetObj.Controller
	wardKeyword, ok := game.BodyWardKeyword(ability)
	if !ok {
		return "resolved"
	}
	wardCost := wardKeyword.Cost
	cost := &wardCost
	request := payment.GenericRequest{PlayerID: payer, Cost: cost, AdditionalCosts: wardKeyword.AdditionalCosts}
	if _, _, paid := e.genericPayment(g, request, "Pay ward cost?", agents, log); paid {
		return "resolved"
	}
	counterStackObject(g, obj.WardTargetStackObjectID)
	return "resolved"
}

func (e *Engine) chooseMay(g *game.Game, agents [game.NumPlayers]PlayerAgent, player game.PlayerID, prompt string, log *TurnLog) bool {
	selected := e.chooseChoice(g, agents, mayChoiceRequest(player, prompt), log)
	return len(selected) == 1 && selected[0] == 1
}

func stackObjectSourceDef(g *game.Game, obj *game.StackObject) (*game.CardDef, bool) {
	if obj != nil && obj.Kind == game.StackSpell {
		return stackObjectSpellDef(g, obj)
	}
	if obj.SourceCardID != 0 {
		card, ok := g.GetCardInstance(obj.SourceCardID)
		if !ok {
			return nil, false
		}
		return card.Def.FaceDef(obj.Face)
	}
	if obj.SourceTokenDef == nil {
		return nil, false
	}
	return obj.SourceTokenDef.FaceDef(obj.Face)
}

func stackObjectByID(g *game.Game, objectID id.ID) (*game.StackObject, bool) {
	for _, obj := range g.Stack.Objects() {
		if obj.ID == objectID {
			return obj, true
		}
	}
	return nil, false
}

// counterStackObject counters the spell or ability with the given stack object
// ID. CR 701.6a: to counter a spell or ability is to cancel it, removing it from
// the stack; it doesn't resolve and none of its effects occur, and a countered
// spell is put into its owner's graveyard. A spell with a "can't be countered"
// effect is left on the stack instead. A countered ability or a spell copy
// simply ceases to exist, with no card to move.
func counterStackObject(g *game.Game, objectID id.ID) bool {
	return counterStackObjectWithDestination(g, objectID, false, game.CounteredSpellGraveyard)
}

func counterStackObjectWithDestination(g *game.Game, objectID id.ID, exileInstead bool, destination game.CounteredSpellDestination) bool {
	obj, ok := stackObjectByID(g, objectID)
	if !ok {
		return false
	}
	switch obj.Kind {
	case game.StackSpell:
		if !stackSpellCanBeCountered(g, obj) {
			return false
		}
	case game.StackActivatedAbility, game.StackTriggeredAbility:
	default:
		return false
	}
	obj, ok = g.Stack.RemoveByID(objectID)
	if !ok {
		return false
	}
	if exileInstead {
		obj.ExileOnResolution = true
	}
	obj.CounteredDestination = destination
	// A countered dungeon room ability still completes the dungeon as it leaves
	// the stack (CR 309.7): completion is tied to the ability leaving the stack,
	// not to its resolution.
	completeDungeonForStackObject(g, obj)
	if obj.Kind != game.StackSpell {
		releaseStateTriggerLatch(g, obj)
		return true
	}
	if obj.Copy {
		return true
	}
	card, ok := g.GetCardInstance(obj.SourceID)
	if !ok {
		return false
	}
	return moveStackCardToGraveyard(g, obj, card)
}

// bounceStackSpellToHand removes a spell from the stack and returns its card to
// its owner's hand ("Return target spell to its owner's hand."). Only spells
// have a card to return; spell copies cease to exist with no card moved, the
// same way a countered copy simply disappears.
func bounceStackSpellToHand(g *game.Game, obj *game.StackObject) bool {
	if obj.Kind != game.StackSpell {
		return false
	}
	removed, ok := g.Stack.RemoveByID(obj.ID)
	if !ok {
		return false
	}
	if removed.Copy {
		return true
	}
	card, ok := g.GetCardInstance(removed.SourceID)
	if !ok {
		return false
	}
	return moveStackCardToZone(g, removed, card, zone.Hand, false)
}

func releaseStateTriggerLatch(g *game.Game, obj *game.StackObject) {
	if obj.Kind != game.StackTriggeredAbility ||
		obj.InlineTrigger == nil ||
		!obj.InlineTrigger.Trigger.State.Exists {
		return
	}
	deleteStateTriggerLatch(g, obj.SourceID, obj.AbilityIndex)
}

func deleteStateTriggerLatch(g *game.Game, sourceObjectID id.ID, abilityIndex int) {
	delete(g.StateTriggerLatches, game.StateTriggerKey{
		SourceObjectID: sourceObjectID,
		AbilityIndex:   abilityIndex,
	})
}

// stackSpellCanBeCountered reports whether a spell on the stack may be
// countered (CR 701.6). A spell with a "can't be countered" effect applying to
// it isn't countered. Both the object-scoped effects captured when the spell was
// cast and the currently active rule effects are consulted.
func stackSpellCanBeCountered(g *game.Game, obj *game.StackObject) bool {
	spellDef, ok := stackSpellCharacteristicsDef(g, obj)
	if !ok {
		return true
	}
	effects := activeRuleEffects(g)
	if spellCantBeCounteredByEffects(obj, spellDef, obj.RuleEffects) {
		return false
	}
	if spellCantBeCounteredByEffects(obj, spellDef, effects) {
		return false
	}
	return true
}

// spellCantBeCounteredByEffects reads spellDef as stackSpellCharacteristicsDef
// returns it: its type line is already effective, so a bestowed spell is an Aura
// spell and not a creature spell (CR 702.103b) for type/subtype filters.
func spellCantBeCounteredByEffects(obj *game.StackObject, spellDef *game.CardDef, effects []game.RuleEffect) bool {
	effectiveTypes := spellDef.Types
	effectiveSubtypes := spellDef.Subtypes
	for i := range effects {
		effect := &effects[i]
		if effect.Kind != game.RuleEffectCantBeCountered {
			continue
		}
		if effect.AffectedObjectID != 0 && effect.AffectedObjectID != obj.ID {
			continue
		}
		if !controllerRelationMatches(effect.Controller, obj.Controller, effect.AffectedController) {
			continue
		}
		if !typesContainAll(effectiveTypes, effect.SpellTypes) {
			continue
		}
		if len(effect.SpellSubtypes) != 0 && !subtypesContainAny(effectiveSubtypes, effect.SpellSubtypes) {
			continue
		}
		return true
	}
	return false
}

// typesContainAll reports whether have includes every card type in required.
func typesContainAll(have, required []types.Card) bool {
	for _, cardType := range required {
		if !slices.Contains(have, cardType) {
			return false
		}
	}
	return true
}

// subtypesContainAny reports whether have includes at least one of wanted.
func subtypesContainAny(have, wanted []types.Sub) bool {
	for _, subtype := range wanted {
		if slices.Contains(have, subtype) {
			return true
		}
	}
	return false
}

func spellTypesMatch(card *game.CardDef, cardTypes []types.Card) bool {
	for _, cardType := range cardTypes {
		if !card.HasType(cardType) {
			return false
		}
	}
	return true
}

func (e *Engine) resolveSpell(g *game.Game, obj *game.StackObject, log *TurnLog) string {
	return e.resolveSpellWithChoices(g, obj, [game.NumPlayers]PlayerAgent{}, log)
}

func (e *Engine) resolveSpellWithChoices(g *game.Game, obj *game.StackObject, agents [game.NumPlayers]PlayerAgent, log *TurnLog) string {
	var card *game.CardInstance
	if obj.SourceTokenDef == nil {
		card, _ = g.GetCardInstance(obj.SourceID)
	}
	spellDef, ok := stackObjectSpellDef(g, obj)
	if !ok {
		return "missing source"
	}
	// Target rechecks and resolving effects look up the spell by stack object
	// ID. Keep its effective characteristics available after it was popped.
	if obj.ID != 0 {
		snapshot := snapshotStackSpell(g, obj)
		rememberLastKnown(g, &snapshot)
	}
	if spellDef.IsPermanent() {
		return e.resolvePermanentSpellWithChoices(g, obj, card, spellDef, agents, log)
	}
	if spellDef.HasType(types.Instant) || spellDef.HasType(types.Sorcery) {
		return e.resolveInstantOrSorcerySpell(g, obj, card, spellDef, agents, log)
	}
	return "resolved"
}

// resolveInstantOrSorcerySpell resolves a non-permanent spell (CR 608).
// CR 608.2b: if all of a spell's targets are illegal as it resolves, the spell
// doesn't resolve; it is removed from the stack and put into its owner's
// graveyard (counteredSpellResolution). Otherwise its instructions are followed.
// CR 608.2n: as the final part of an instant or sorcery spell's resolution it is
// put into its owner's graveyard, unless an effect (exile, shuffle, adventure,
// rebound) sends it elsewhere first.
func (e *Engine) resolveInstantOrSorcerySpell(
	g *game.Game,
	obj *game.StackObject,
	card *game.CardInstance,
	spellDef *game.CardDef,
	agents [game.NumPlayers]PlayerAgent,
	log *TurnLog,
) string {
	defer obj.PreserveDividedCopyTargets()()
	if !spellHasAnyLegalTargetsWithSplices(g, spellDef, obj) {
		return counteredSpellResolution(g, obj, card)
	}
	e.resolveSpellEffectsWithChoices(g, obj, card, agents, log)
	if obj.Copy {
		return "resolved"
	}
	if obj.ExileOnResolution {
		if !moveStackCardToGraveyard(g, obj, card) {
			return "invalid owner"
		}
		return "exile"
	}
	if obj.ShuffleIntoLibraryOnResolution {
		if !moveStackCardToOwnersLibrary(g, obj, card) {
			return "invalid owner"
		}
		return "library"
	}
	if obj.ReturnToHandOnResolution {
		if !moveStackCardToZone(g, obj, card, zone.Hand, false) {
			return "invalid owner"
		}
		return "hand"
	}
	if isAdventureAlternateFaceSpell(g, obj) {
		destination, ok := moveAdventureSpellFromStack(g, obj, card)
		if !ok {
			return "invalid owner"
		}
		if destination == zone.Exile {
			return "adventure exile"
		}
		return "graveyard"
	}
	// Rebound and buyback are static replacements of the spell's move to the
	// graveyard, not resolving-body self-replacements. They compete with each
	// other and with the game's graveyard redirects under CR 616.1.
	var local []game.ReplacementEffect
	rebound := reboundAppliesToResolvingSpell(obj, spellDef)
	if rebound {
		local = append(local, reboundReplacement(obj, card))
	}
	if obj.BuybackPaid {
		local = append(local, game.ReplacementEffect{
			ID: obj.ID, Controller: obj.Controller, SourceCardID: card.ID,
			Description: "Buyback", MatchEvent: game.EventZoneChanged,
			MatchFromZone: true, FromZone: zone.Stack,
			MatchToZone: true, ToZone: zone.Graveyard, ReplaceToZone: zone.Hand,
		})
	}
	move, ok := moveStackCardToZoneResult(g, obj, card, zone.Graveyard, false, local...)
	if !ok {
		return "invalid owner"
	}
	if rebound && move.appliedLocal[0] && move.destination == zone.Exile {
		if owner, ok := playerByID(g, card.Owner); ok && owner.Exile.Contains(card.ID) {
			recordReboundExile(g, obj, card)
			return "rebound exile"
		}
	}
	if obj.BuybackPaid {
		return "resolved"
	}
	return "graveyard"
}

func (e *Engine) resolvePermanentSpellWithChoices(g *game.Game, obj *game.StackObject, card *game.CardInstance, spellDef *game.CardDef, agents [game.NumPlayers]PlayerAgent, log *TurnLog) string {
	if obj.Mutate {
		return e.resolveMutateSpell(g, obj, card, spellDef, agents, log)
	}
	if obj.Bestowed {
		// CR 702.103e / 608.3b: a bestowed Aura spell whose enchant-creature
		// target is illegal as it begins resolving ceases to be bestowed and
		// continues resolving as an ordinary creature spell rather than being
		// countered. A bestowed spell with a legal target keeps resolving as an
		// Aura and attaches below.
		if !spellHasAnyLegalTargets(g, spellDef, obj) {
			obj.Bestowed = false
		}
	} else if !spellHasAnyLegalTargets(g, spellDef, obj) {
		return counteredSpellResolution(g, obj, card)
	}
	if obj.FaceDown && !obj.Copy {
		cast := faceDownCastFacts{caster: stackSpellCaster(obj), from: obj.SourceZone, spellID: obj.ID}
		permanent, ok := createCardPermanentFaceDownWithChoices(e, g, card, obj.Controller, zone.Stack, obj.FaceDownFace, obj.FaceDownKind, opt.Val(cast), agents, log)
		if !ok {
			return failedPermanentSpellEntry(g, card, "invalid face-down")
		}
		rebindPermanentSpellPreventionShields(g, obj, permanent)
		applySpellKeywordRiders(g, obj, permanent)
		return "battlefield"
	}

	var permanent *game.Permanent
	var ok bool
	if obj.Copy {
		var result string
		permanent, result = e.enterPermanentSpellCopy(g, obj, spellDef, agents, log)
		if permanent == nil {
			return result
		}
		ok = true
	} else {
		options := permanentSpellEntryOptions(obj)
		options.auraSpellTarget = resolvingAuraSpellTarget(g, obj, spellDef)
		permanent, ok = createCardPermanentFaceWithOptions(
			e,
			g,
			card,
			obj.Controller,
			zone.Stack,
			obj.Face,
			nil,
			options,
			agents,
			log,
		)
	}
	if !ok {
		return failedPermanentSpellEntry(g, card, "invalid permanent")
	}
	rebindPermanentSpellPreventionShields(g, obj, permanent)
	if ok && obj.Suspend && permanentHasType(g, permanent, types.Creature) {
		permanent.SuspendHasteController = opt.Val(obj.Controller)
	}
	applySpellKeywordRiders(g, obj, permanent)
	if obj.Blitzed {
		scheduleBlitzSacrifice(g, obj, permanent)
	}
	if obj.Warped {
		scheduleWarpExile(g, obj, permanent)
	}
	if obj.SneakAttackTarget.Exists {
		putSneakedPermanentAttacking(g, permanent, obj.SneakAttackTarget.Val)
	}
	if ok && isAttachmentPermanent(g, permanent) && len(obj.Targets) > 0 {
		if _, reanimates := game.CardDefReanimationEnchant(spellDef); reanimates {
			// A graveyard-reanimation Aura targets a creature card in a
			// graveyard; it returns that card to the battlefield and attaches to
			// it inline, avoiding the unattached-Aura state-based action.
			return e.resolveReanimationAura(g, obj, permanent, agents, log)
		}
		if !attachResolvingAura(g, obj, permanent) {
			if obj.Bestowed {
				// A bestowed Aura reaches here only with a target that was legal
				// as resolution began; if attachment still fails the permanent
				// ceases to be bestowed and stays on the battlefield as a creature
				// (CR 702.103f) rather than being put into the graveyard.
				permanent.Bestowed = false
				return "battlefield"
			}
			movePermanentToZone(g, permanent, zone.Graveyard)
			return "graveyard"
		}
	}
	return "battlefield"
}

// The spell creates this delayed trigger during resolution, not via an entry
// trigger. It keeps the spell's controller and binds to the resulting object.
func scheduleBlitzSacrifice(g *game.Game, obj *game.StackObject, permanent *game.Permanent) {
	context := *obj
	context.CapturedObjectID = permanent.ObjectID
	scheduleDelayedTrigger(g, &context, &game.DelayedTriggerDef{
		Text:           "Sacrifice that permanent at the beginning of the next end step.",
		Timing:         game.DelayedAtBeginningOfNextEndStep,
		CapturedObject: opt.Val(game.CapturedObjectReference()),
		Content: game.Mode{Sequence: []game.Instruction{{
			Primitive: game.Sacrifice{Object: game.CapturedObjectReference()},
		}}}.Ability(),
	})
}

func scheduleWarpExile(g *game.Game, obj *game.StackObject, permanent *game.Permanent) {
	context := *obj
	context.CapturedObjectID = permanent.ObjectID
	scheduleDelayedTrigger(g, &context, &game.DelayedTriggerDef{
		Text:           "Exile that permanent at the beginning of the next end step. Its owner may cast that card from exile on a later turn.",
		Timing:         game.DelayedAtBeginningOfNextEndStep,
		CapturedObject: opt.Val(game.CapturedObjectReference()),
		Content: game.Mode{Sequence: []game.Instruction{{
			Primitive: game.ExilePermanentForPlay{Object: game.CapturedObjectReference(), CastOnLaterTurns: true},
		}}}.Ability(),
	})
}

// applySpellKeywordRiders gives the creature a resolved spell became the
// keywords that mana spent to cast the spell granted "until end of turn"
// (Generator Servant, Arena of Glory: the spell "and resulting creature" gain
// haste). It applies equally to a face-down spell, which is a 2/2 creature
// spell (CR 702.37c, 702.168b) whose face-down cost is an alternative cost.
func applySpellKeywordRiders(g *game.Game, obj *game.StackObject, permanent *game.Permanent) {
	if len(obj.GainsKeywordsUntilEndOfTurn) == 0 || !permanentHasType(g, permanent, types.Creature) {
		return
	}
	applyTypedContinuousEffects(g, obj, permanent, []game.ContinuousEffect{{
		Layer:       game.LayerAbility,
		AddKeywords: obj.GainsKeywordsUntilEndOfTurn,
	}}, game.DurationUntilEndOfTurn)
}

// A replaced battlefield entry still resolves the spell (CR 608.3, 614.12).
func failedPermanentSpellEntry(g *game.Game, card *game.CardInstance, invalid string) string {
	if card != nil {
		if _, moved := cardZone(g, card.ID); moved {
			return "entry replaced"
		}
	}
	return invalid
}

// stackObjectCarriesCastFacts reports whether obj has its own casting facts:
// an original spell, or a copy that was itself cast (CR 707.12). A copy merely
// put onto the stack was not cast and spent no mana (CR 707.10).
func stackObjectCarriesCastFacts(obj *game.StackObject) bool {
	return !obj.Copy || obj.CastCopy
}

// stackSpellCaster is the player who cast obj. It stays fixed when another
// player gains control of the spell, so "if you cast it" reads the entering
// permanent's controller against the actual caster (CR 109.5, 603.4).
func stackSpellCaster(obj *game.StackObject) game.PlayerID {
	if obj.Caster.Exists {
		return obj.Caster.Val
	}
	return obj.Controller
}

func permanentSpellEntryOptions(obj *game.StackObject) permanentCreationOptions {
	options := permanentCreationOptions{
		spellID:              obj.ID,
		HasSpellAnnouncement: true, XValue: obj.XValue,
		KickerPaid: obj.KickerPaid, KickCount: obj.KickerCount, Bargained: obj.Bargained,
		SquadCounts:   obj.SquadCounts,
		OffspringPaid: obj.OffspringPaid, Evoked: obj.Evoked, Dashed: obj.Dashed,
		Blitzed:  obj.Blitzed,
		Bestowed: obj.Bestowed, EntersTransformed: obj.Converted,
		// CR 702.190b: a permanent spell whose sneak cost was paid enters
		// tapped; resolution then puts it into combat attacking.
		Sneaked: obj.Sneaked, ForceTapped: obj.Sneaked,
	}
	if stackObjectCarriesCastFacts(obj) {
		options.WasCast, options.HasCastController = true, true
		options.Escaped = obj.Escaped
		options.CastController, options.CastFromZone = stackSpellCaster(obj), obj.SourceZone
		options.ColorsOfManaSpentToCast = obj.ColorsOfManaSpentToCast
		options.ManaSpentByColorToCast = obj.ManaSpentByColorToCast
		options.ManaSpentToCast = obj.ManaSpentToCast
		// CR 122.6, 614.1c: the cast permission's "if you cast a spell this
		// way, it enters with ..." rider was fixed as the spell was cast.
		options.Counters = slices.Clone(obj.CastPermissionEntryCounters)
	}
	return options
}

func (e *Engine) resolveMutateSpell(g *game.Game, obj *game.StackObject, card *game.CardInstance, spellDef *game.CardDef, agents [game.NumPlayers]PlayerAgent, log *TurnLog) string {
	if card == nil && !obj.Copy {
		return "missing source"
	}
	owner := mutateSpellOwner(obj, card)
	if !mutateTargetLegal(g, obj.Controller, owner, spellDef, obj.ID, obj.MutateTargetID) {
		if obj.Copy {
			_, result := e.enterPermanentSpellCopy(g, obj, spellDef, agents, log)
			return result
		}
		_, ok := createCardPermanentFaceWithOptions(
			e,
			g,
			card,
			obj.Controller,
			zone.Stack,
			obj.Face,
			nil,
			permanentSpellEntryOptions(obj),
			agents,
			log,
		)
		if !ok {
			return failedPermanentSpellEntry(g, card, "invalid owner")
		}
		return "battlefield"
	}
	target, ok := permanentByObjectID(g, obj.MutateTargetID)
	if !ok {
		return "missing target"
	}
	onTop := mutateSpellOnTop(e.chooseChoice(g, agents, game.ChoiceRequest{
		Kind:   game.ChoiceResolution,
		Player: obj.Controller,
		Prompt: "Put the mutating creature spell over or under the target creature.",
		Options: []game.ChoiceOption{
			{Index: 0, Label: "Over"},
			{Index: 1, Label: "Under"},
		},
		MinChoices:       1,
		MaxChoices:       1,
		DefaultSelection: []int{0},
	}, log))
	if onTop {
		shiftPermanentAbilityUseIndexes(g, target.ObjectID, spellDef.AbilityCount())
		lower := game.MergedCard{
			AbilityOriginID: permanentAbilityOrigin(target).OriginID,
			CardInstanceID:  target.CardInstanceID,
			Face:            target.Face,
			FaceDown:        target.FaceDown,
			FaceDownFace:    target.FaceDownFace,
			FaceDownKind:    target.FaceDownKind,
			TokenDef:        target.TokenDef,
			Owner:           target.Owner,
		}
		target.MergedCards = append([]game.MergedCard{lower}, target.MergedCards...)
		target.Face = obj.Face
		target.Owner = owner
		target.AbilityOriginID = 0
		if obj.Copy {
			target.AbilityOriginID = obj.ID
			target.CardInstanceID = 0
			target.Token = true
			target.TokenDef = copyCardDef(spellDef)
		} else {
			target.CardInstanceID = card.ID
			target.Token = false
			target.TokenDef = nil
		}
		target.FaceDown = false
		target.FaceDownFace = game.FaceFront
		target.FaceDownKind = game.FaceDownNone
		target.Flipped = false
		target.Transformed = false
	} else {
		lower := game.MergedCard{Face: obj.Face, Owner: owner, AbilityOriginID: obj.ID}
		if obj.Copy {
			lower.TokenDef = copyCardDef(spellDef)
		} else {
			lower.CardInstanceID = card.ID
		}
		target.MergedCards = append(target.MergedCards, lower)
	}
	if !obj.Copy {
		first := len(target.Stickers)
		target.Stickers = append(target.Stickers, g.CardStickers[card.ID]...)
		refreshStickerTimestamps(g, target.Stickers[first:])
	}
	carrySpellCharacteristicEffects(g, obj.ID, target.ObjectID)
	zoneEvent := game.Event{
		Controller:  effectiveController(g, target),
		Player:      owner,
		Face:        obj.Face,
		PermanentID: target.ObjectID,
		FromZone:    zone.Stack,
		ToZone:      zone.Battlefield,
	}
	if obj.Copy {
		zoneEvent.TokenDef = copyCardDef(spellDef)
		zoneEvent.TokenName = spellDef.Name
	} else {
		zoneEvent.CardID = card.ID
	}
	emitZoneChangeEvent(g, zoneEvent)
	emitEvent(g, game.Event{
		Kind:           game.EventPermanentMutated,
		SourceID:       zoneEvent.CardID,
		SourceObjectID: target.ObjectID,
		StackObjectID:  obj.ID,
		Controller:     effectiveController(g, target),
		CardID:         zoneEvent.CardID,
		Face:           obj.Face,
		PermanentID:    target.ObjectID,
		TokenName:      zoneEvent.TokenName,
		TokenDef:       zoneEvent.TokenDef,
	})
	return "mutated"
}

func mutateSpellOnTop(selection []int) bool {
	return len(selection) == 1 && selection[0] == 0
}

// shiftPermanentAbilityUseIndexes moves every per-turn and "Activate only once"
// record keyed by one of sourceID's effective ability indexes when a mutating
// creature spell is put over it. The merged permanent is the same object (CR
// 702.140c, CR 730.2c), so its abilities keep their history while the top
// card's abilities take the lowest indexes. Triggered abilities from the source
// still on the stack keep counting their resolutions with the moved ability, and
// a pending state trigger keeps its latch so it doesn't trigger again until that
// instance leaves the stack (CR 603.8).
func shiftPermanentAbilityUseIndexes(g *game.Game, sourceID id.ID, offset int) {
	if offset <= 0 {
		return
	}
	shiftActivated := func(use game.ActivatedAbilityUse) game.ActivatedAbilityUse {
		if use.SourceID == sourceID && use.AbilityIndex >= 0 {
			use.AbilityIndex += offset
		}
		return use
	}
	shiftTriggered := func(use game.TriggeredAbilityUse) game.TriggeredAbilityUse {
		if use.SourceID == sourceID && use.AbilityIndex >= 0 {
			use.AbilityIndex += offset
		}
		return use
	}
	g.ActivatedAbilitiesThisTurn = shiftAbilityUseKeys(g.ActivatedAbilitiesThisTurn, shiftActivated)
	g.AbilityActivationsThisTurn = shiftAbilityUseKeys(g.AbilityActivationsThisTurn, shiftActivated)
	g.ActivatedAbilitiesUsedOnce = shiftAbilityUseKeys(g.ActivatedAbilitiesUsedOnce, shiftActivated)
	g.TriggeredAbilitiesThisTurn = shiftAbilityUseKeys(g.TriggeredAbilitiesThisTurn, shiftTriggered)
	g.ResolvedTriggeredAbilitiesThisTurn = shiftAbilityUseKeys(g.ResolvedTriggeredAbilitiesThisTurn, shiftTriggered)
	g.ChosenModesThisTurn = shiftAbilityUseKeys(g.ChosenModesThisTurn, shiftTriggered)
	g.StateTriggerLatches = shiftAbilityUseKeys(g.StateTriggerLatches, func(key game.StateTriggerKey) game.StateTriggerKey {
		if key.SourceObjectID == sourceID && key.AbilityIndex >= 0 {
			key.AbilityIndex += offset
		}
		return key
	})
	// Only inline triggered abilities are moved: their index is a history key,
	// never a lookup into the source card's printed abilities.
	for _, obj := range g.Stack.Objects() {
		if obj.Kind == game.StackTriggeredAbility && obj.InlineTrigger != nil &&
			obj.SourceID == sourceID && obj.AbilityIndex >= 0 {
			obj.AbilityIndex += offset
		}
	}
}

func shiftAbilityUseKeys[K comparable, V any](uses map[K]V, shift func(K) K) map[K]V {
	shifted := make(map[K]V, len(uses))
	for use, value := range uses {
		shifted[shift(use)] = value
	}
	return shifted
}

func counteredSpellResolution(g *game.Game, obj *game.StackObject, card *game.CardInstance) string {
	if obj.Copy {
		return "countered by rules"
	}
	if !moveStackCardToGraveyard(g, obj, card) {
		return "invalid owner"
	}
	return "countered by rules"
}

func isAdventureAlternateFaceSpell(g *game.Game, obj *game.StackObject) bool {
	if obj.Face != game.FaceAlternate {
		return false
	}
	card, ok := g.GetCardInstance(obj.SourceID)
	if !ok {
		return false
	}
	return card.Def.Layout == game.LayoutAdventure
}

// moveAdventureSpellFromStack finishes resolving a spell cast as an Adventure.
// CR 715.3d's exile is a replacement of the spell's move to its owner's
// graveyard, so it competes with other applicable replacements and the spell's
// controller chooses the order (CR 616.1). The controller gains permission to
// play the card only when the Adventure replacement was applied and the card
// actually arrived in exile; another redirect (Dauthi Voidwalker, Rest in
// Peace, flashback or a cast's exile rider) grants nothing.
func moveAdventureSpellFromStack(g *game.Game, obj *game.StackObject, card *game.CardInstance) (zone.Type, bool) {
	adventure := game.ReplacementEffect{
		ID: obj.ID, Controller: obj.Controller, SourceCardID: card.ID,
		Description: "Adventure (CR 715.3d)", MatchEvent: game.EventZoneChanged,
		MatchFromZone: true, FromZone: zone.Stack,
		MatchToZone: true, ToZone: zone.Graveyard, ReplaceToZone: zone.Exile,
	}
	move, ok := moveStackCardToZoneResult(g, obj, card, zone.Graveyard, false, adventure)
	if !ok {
		return zone.Graveyard, false
	}
	owner, _ := playerByID(g, card.Owner)
	if move.appliedLocal[0] && move.destination == zone.Exile && owner.Exile.Contains(card.ID) {
		// CR 715.3d: the spell's controller, not necessarily its owner, may
		// play this exiled incarnation of the card.
		if g.AdventureCards == nil {
			g.AdventureCards = make(map[id.ID]game.AdventureExile)
		}
		g.AdventureCards[card.ID] = game.AdventureExile{
			Player:      stackObjectController(obj),
			ZoneVersion: card.ZoneVersion,
		}
	}
	return move.destination, true
}

func moveStackCardToGraveyard(g *game.Game, obj *game.StackObject, card *game.CardInstance) bool {
	return moveStackCardToZone(g, obj, card, zone.Graveyard, false)
}

// moveStackCardToOwnersLibrary moves a resolving spell's card from the stack
// into its owner's library and shuffles, backing the "shuffle this card into
// its owner's library" resolution tail.
func moveStackCardToOwnersLibrary(g *game.Game, obj *game.StackObject, card *game.CardInstance) bool {
	return moveStackCardToZone(g, obj, card, zone.Library, true)
}

// moveStackCardToZone moves a spell's card from the stack to intendedDestination
// (its owner's graveyard when countered, or hand when bounced), honoring the
// spell's own redirects and the commander zone-change replacement. When
// forceShuffle is set and the card lands in a library, that library is shuffled
// even without a replacement requesting it, backing the "shuffle this card into
// its owner's library" resolution tail. local supplies the caller's
// replacement effects for this move (buyback, an Adventure's resolution exile).
func moveStackCardToZone(g *game.Game, obj *game.StackObject, card *game.CardInstance, intendedDestination zone.Type, forceShuffle bool, local ...game.ReplacementEffect) bool {
	_, ok := moveStackCardToZoneResult(g, obj, card, intendedDestination, forceShuffle, local...)
	return ok
}

// moveStackCardToZoneResult is moveStackCardToZone, also reporting the applied
// replacements. Its appliedLocal entries correspond to local, in order.
//
// A self-exile instruction or a counterspell's own "exile it instead" (a
// self-replacement, CR 614.15 and 616.1a) and a counter-and-redirect
// (Memory Lapse, Remand) change the intended destination before other
// replacements are considered. Flashback (CR 702.34a), aftermath (CR
// 702.127a) and a cast's "exile it instead" rider are replacement effects of
// the move itself, so they compete with the caller's local replacements and
// the game's replacement effects under CR 616.1.
func moveStackCardToZoneResult(g *game.Game, obj *game.StackObject, card *game.CardInstance, intendedDestination zone.Type, forceShuffle bool, local ...game.ReplacementEffect) (zoneChangeReplacementResult, bool) {
	if _, ok := playerByID(g, card.Owner); !ok {
		return zoneChangeReplacementResult{}, false
	}
	if obj != nil && obj.ExileOnResolution {
		intendedDestination = zone.Exile
	} else if obj != nil {
		// A counter-and-redirect replacement diverts the countered spell's card
		// to a non-graveyard zone other than exile (Memory Lapse, Remand). Top of
		// library is honored by Add below, which adds to the top of a zone.
		switch obj.CounteredDestination {
		case game.CounteredSpellLibraryTop:
			intendedDestination = zone.Library
		case game.CounteredSpellHand:
			intendedDestination = zone.Hand
		default:
			// CounteredSpellGraveyard keeps the caller's intended destination.
		}
	}
	replacements := append(slices.Clip(local), stackObjectMoveReplacements(obj, card)...)
	event := game.Event{
		Kind:          game.EventZoneChanged,
		SourceID:      card.ID,
		StackObjectID: stackObjectID(obj),
		Controller:    stackObjectController(obj),
		Player:        card.Owner,
		CardID:        card.ID,
		Face:          stackObjectFace(obj),
		FaceDown:      obj != nil && obj.FaceDown,
		FromZone:      zone.Stack,
		ToZone:        intendedDestination,
	}
	replacement := replacementZoneChange(g, event, replacements...)
	replacement.appliedLocal = replacement.appliedLocal[:len(local)]
	destination := replacement.destination
	destination = commanderReplacementDestination(g, card.ID, destination)
	destinationCards, ok := destinationZone(g, card.Owner, destination)
	if !ok {
		return zoneChangeReplacementResult{}, false
	}
	revealZoneReplacementSource(g, event, replacement.revealSource)
	destinationCards.Add(card.ID)
	shuffleLibraryIfRequested(g, destinationCards, destination, replacement.shuffleIntoLibrary || forceShuffle)
	event = game.Event{
		SourceID:      card.ID,
		StackObjectID: stackObjectID(obj),
		Controller:    stackObjectController(obj),
		Player:        card.Owner,
		CardID:        card.ID,
		Face:          stackObjectFace(obj),
		FaceDown:      obj != nil && obj.FaceDown,
		FromZone:      zone.Stack,
		ToZone:        destination,
	}
	emitZoneChangeEvent(g, event)
	placeRedirectExileCounter(g, card.Owner, card.ID, replacement)
	replacement.destination = destination
	return replacement, true
}

// stackObjectMoveReplacements returns the replacement effects a spell carries
// for its own move off the stack: flashback's "exile this card instead of
// putting it anywhere else" (CR 702.34a), aftermath's "if this spell was cast
// from a graveyard, exile it instead of putting it anywhere else" (CR
// 702.127a), whatever permission cast it from the graveyard, and a cast
// rider's "if it would be put into your graveyard, exile it instead". Their IDs
// are only local keys.
func stackObjectMoveReplacements(obj *game.StackObject, card *game.CardInstance) []game.ReplacementEffect {
	if obj == nil {
		return nil
	}
	var replacements []game.ReplacementEffect
	if obj.Flashback || obj.HarmonizeCreature.Exists {
		description := "Flashback (CR 702.34a)"
		if obj.HarmonizeCreature.Exists {
			description = "Harmonize (CR 702.180a)"
		}
		replacements = append(replacements, game.ReplacementEffect{
			ID: obj.ID, Controller: obj.Controller, SourceCardID: card.ID,
			Description: description, MatchEvent: game.EventZoneChanged,
			MatchFromZone: true, FromZone: zone.Stack, ReplaceToZone: zone.Exile,
		})
	} else if obj.SourceZone == zone.Graveyard && card.Def.FaceHasAftermath(obj.Face) {
		replacements = append(replacements, game.ReplacementEffect{
			ID: obj.ID, Controller: obj.Controller, SourceCardID: card.ID,
			Description: "Aftermath (CR 702.127a)", MatchEvent: game.EventZoneChanged,
			MatchFromZone: true, FromZone: zone.Stack, ReplaceToZone: zone.Exile,
		})
	}
	if obj.ExileInsteadOfGraveyard {
		replacements = append(replacements, game.ReplacementEffect{
			ID: obj.ID, Controller: obj.Controller, SourceCardID: card.ID,
			Description: "Exile instead of graveyard", MatchEvent: game.EventZoneChanged,
			MatchFromZone: true, FromZone: zone.Stack,
			MatchToZone: true, ToZone: zone.Graveyard, ReplaceToZone: zone.Exile,
		})
	}
	return replacements
}

func stackObjectID(obj *game.StackObject) id.ID {
	return obj.ID
}

func stackObjectSourceID(obj *game.StackObject) id.ID {
	if obj.SourceCardID != 0 {
		return obj.SourceCardID
	}
	return obj.SourceID
}

func stackObjectController(obj *game.StackObject) game.PlayerID {
	return obj.Controller
}

func playerByID(g *game.Game, playerID game.PlayerID) (*game.Player, bool) {
	if playerID < 0 || int(playerID) >= len(g.Players) {
		return nil, false
	}
	return g.Players[playerID], true
}
