package rules

import (
	"slices"
	"strings"

	"github.com/natefinch/council4/mtg/game"
	"github.com/natefinch/council4/mtg/game/color"
	"github.com/natefinch/council4/mtg/game/compare"
	"github.com/natefinch/council4/mtg/game/counter"
	"github.com/natefinch/council4/mtg/game/id"
	"github.com/natefinch/council4/mtg/game/types"
	"github.com/natefinch/council4/mtg/game/zone"
	"github.com/natefinch/council4/opt"
)

type conditionContext struct {
	controller             game.PlayerID
	source                 *game.Permanent
	sourceObjectID         id.ID
	event                  *game.Event
	obj                    *game.StackObject
	useBaseCharacteristics bool
	characteristicsBefore  game.ContinuousLayer
	layerValues            map[id.ID]permanentEffectiveValues
}

// conditionParametersNegative reports whether any numeric condition parameter is
// negative, which is structurally invalid and must fail closed.
func conditionParametersNegative(cond *game.Condition) bool {
	for _, comparisons := range [][]game.AggregateComparison{cond.Aggregates, cond.AnyAggregates} {
		for _, agg := range comparisons {
			if agg.Value < 0 {
				return true
			}
		}
	}
	return cond.AnyPlayerLifeAtMost < 0 ||
		cond.AnyOpponentPoisonAtLeast < 0 ||
		cond.ControllerTurnOfGameAtMost < 0 ||
		cond.ControllerGraveyardCardOfTypeCountAtLeast < 0 ||
		cond.ControllerGraveyardInstantOrSorceryCountAtLeast < 0 ||
		cond.ControlsMatching.Exists && cond.ControlsMatching.Val.MinCount < 0 ||
		cond.AnyOpponentControls.Exists && cond.AnyOpponentControls.Val.MinCount < 0 ||
		cond.OpponentsControl.Exists && cond.OpponentsControl.Val.MinCount < 0 ||
		cond.SourceLevelCountersAtLeast < 0 ||
		cond.SourceLevelCountersLessThan < 0 ||
		cond.SourceCountersAtLeast < 0
}

// aggregateValue evaluates a player- or board-derived quantity in the given
// condition context. It returns the value and whether it could be resolved; an
// unresolved quantity fails the comparison closed.
func aggregateValue(g *game.Game, ctx conditionContext, kind game.AggregateKind) (int, bool) {
	switch kind {
	case game.AggregateControllerLife:
		player, ok := playerByID(g, ctx.controller)
		if !ok {
			return 0, false
		}
		return player.Life, true
	case game.AggregateControllerLifeAboveStarting:
		player, ok := playerByID(g, ctx.controller)
		if !ok {
			return 0, false
		}
		return player.Life - player.StartingLife, true
	case game.AggregateControllerHandSize:
		player, ok := playerByID(g, ctx.controller)
		if !ok {
			return 0, false
		}
		return cardInstanceCount(g, player.Hand.All()), true
	case game.AggregateControllerLibrarySize:
		player, ok := playerByID(g, ctx.controller)
		if !ok {
			return 0, false
		}
		return cardInstanceCount(g, player.Library.All()), true
	case game.AggregateControllerGraveyardCardCount:
		player, ok := playerByID(g, ctx.controller)
		if !ok {
			return 0, false
		}
		return cardInstanceCount(g, player.Graveyard.All()), true
	case game.AggregateControllerGraveyardCardTypeCount:
		return controllerGraveyardCardTypeCount(g, ctx.controller), true
	case game.AggregateControllerGraveyardPermanentCardCount:
		return controllerGraveyardPermanentCardCount(g, ctx.controller), true
	case game.AggregateControllerGraveyardManaValueCount:
		return controllerGraveyardManaValueCount(g, ctx.controller), true
	case game.AggregateAnyOpponentGraveyardCardCount:
		return anyOpponentGraveyardCardCount(g, ctx.controller), true
	case game.AggregateControllerBasicLandTypeCount:
		return controllerBasicLandTypeCount(g, ctx), true
	case game.AggregateControllerCreaturePowerDiversity:
		return controllerCreaturePowerDiversity(g, ctx), true
	case game.AggregateOpponentCount:
		return len(aliveOpponents(g, ctx.controller)), true
	case game.AggregateAttackersAttackingController:
		return attackersAttackingPlayerCount(g, ctx.controller), true
	case game.AggregateControllerRingTemptedCount:
		player, ok := playerByID(g, ctx.controller)
		if !ok {
			return 0, false
		}
		return player.RingTemptedCount, true
	case game.AggregateControllerGainedLifeThisTurn:
		return lifeChangedThisTurn(g, ctx.controller, game.EventLifeGained), true
	case game.AggregateSpellX:
		if ctx.obj == nil {
			return 0, false
		}
		return ctx.obj.XValue, true
	case game.AggregateEventPermanentCastX:
		if ctx.event == nil ||
			ctx.event.Kind != game.EventPermanentEnteredBattlefield ||
			!ctx.event.EnterWasCast && !ctx.event.EnterHasSpellAnnouncement {
			return 0, false
		}
		return ctx.event.EnterXValue, true
	case game.AggregateEventSpellManaSpentToCast:
		if ctx.event == nil || !ctx.event.ManaSpentToCast.Exists {
			return 0, false
		}
		return ctx.event.ManaSpentToCast.Val, true
	case game.AggregateEventSpellManaFromCreaturesSpentToCast:
		if ctx.event == nil || !ctx.event.ManaFromCreaturesSpentToCast.Exists {
			return 0, false
		}
		return ctx.event.ManaFromCreaturesSpentToCast.Val, true
	case game.AggregateEventPlayerHandSize:
		if ctx.event == nil {
			return 0, false
		}
		player, ok := playerByID(g, ctx.event.Player)
		if !ok {
			return 0, false
		}
		return cardInstanceCount(g, player.Hand.All()), true
	case game.AggregateAnyOpponentDamageTakenThisTurn:
		return anyOpponentDamageTakenThisTurn(g, ctx.controller), true
	case game.AggregateAnyOpponentLifeLostThisTurn:
		return anyOpponentLifeLostThisTurn(g, ctx.controller), true
	case game.AggregateAttackersInBatchAttackedController:
		event := ctx.event
		if event == nil && ctx.obj != nil && ctx.obj.HasTriggerEvent {
			event = &ctx.obj.TriggerEvent
		}
		if event == nil {
			return 0, false
		}
		return attackersInBatchAttackedControllerDirectly(g, event, ctx.controller), true
	case game.AggregateMinPlayerLibrarySize:
		return minPlayerLibrarySize(g), true
	default:
		// AggregateNone carries no resolvable quantity; fail the comparison closed.
	}
	return 0, false
}

func aggregateComparisonThreshold(g *game.Game, ctx conditionContext, agg game.AggregateComparison) (int, bool) {
	if !agg.ValueAmount.Exists {
		return agg.Value, true
	}
	amount := agg.ValueAmount.Val
	if amount.Player == nil && amount.Object.Kind() == game.ObjectReferenceSourcePermanent &&
		(amount.Kind == game.DynamicAmountObjectPower || amount.Kind == game.DynamicAmountObjectToughness) {
		// Compare signed characteristics of the current source, not a resolution
		// quantity (which may floor negative power at zero) or a past snapshot.
		source := ctx.source
		if source == nil {
			sourceID := ctx.sourceObjectID
			if sourceID == 0 && ctx.obj != nil {
				sourceID = ctx.obj.SourceID
			}
			source, _ = permanentByObjectID(g, sourceID)
		}
		if !activeBattlefieldPermanent(source) {
			return 0, false
		}
		values := permanentValuesForCondition(g, source, ctx)
		if !slices.Contains(values.types, types.Creature) {
			return 0, false
		}
		if amount.Kind == game.DynamicAmountObjectPower {
			return scaleDynamicAmount(values.power, amount), values.powerOK
		}
		return scaleDynamicAmount(values.toughness, amount), values.toughnessOK
	}
	if ctx.obj == nil {
		return 0, false
	}
	return dynamicAmountValue(g, ctx.obj, ctx.controller, amount), true
}

func aggregateComparisonMatches(g *game.Game, ctx conditionContext, agg game.AggregateComparison) bool {
	value, ok := aggregateComparisonValue(g, ctx, agg)
	if !ok {
		return false
	}
	threshold, ok := aggregateComparisonThreshold(g, ctx, agg)
	return ok && compare.Int{Op: agg.Op, Value: threshold}.Matches(value)
}

// aggregateComparisonValue evaluates the quantity a comparison measures. Most
// aggregates depend only on their kind and delegate to aggregateValue; the
// color-parameterized AggregateControllerDevotion additionally consults the
// comparison's Colors, counting the controller's devotion to those colors (CR
// 700.5). Devotion is derived from controlled permanents' mana costs, so it is
// independent of the creature type the Gods' static removes and carries no risk
// of a circular type dependency.
func aggregateComparisonValue(g *game.Game, ctx conditionContext, agg game.AggregateComparison) (int, bool) {
	if agg.Aggregate == game.AggregateControllerDevotion {
		return controllerDevotion(g, ctx.controller, agg.Colors), true
	}
	return aggregateValue(g, ctx, agg.Aggregate)
}

func conditionSatisfied(g *game.Game, ctx conditionContext, condition opt.V[game.Condition]) bool {
	if !condition.Exists || condition.Val.Empty() {
		return true
	}
	cond := condition.Val
	if conditionParametersNegative(&cond) {
		return false
	}
	if !objectConditionInformationAvailable(g, ctx, &cond) {
		return false
	}
	if cond.Object.Exists && cond.Object.Val.Kind() == game.ObjectReferenceCapturedObject {
		if ctx.obj == nil {
			return false
		}
		permanent, ok := permanentByObjectID(g, ctx.obj.CapturedObjectID)
		if !ok || permanent.PhasedOut {
			return false
		}
	}
	matches := true
	if c := cond.PlayerComparison; c.Exists {
		if c.Val.Validate() != nil {
			return false
		}
		matches = playerComparisonSatisfied(g, ctx, c.Val)
	}
	if c := cond.MostCommonPermanentColor; c.Exists {
		if !slices.Contains(color.AllColors(), c.Val) {
			return false
		}
		matches = matches && mostCommonPermanentColor(g, ctx, c.Val)
	}
	if cond.ControlsMatching.Exists {
		matches = matches && controllerControlsMatchingSelection(g, ctx, cond.ControlsMatching.Val)
	}
	for _, agg := range cond.Aggregates {
		matches = matches && aggregateComparisonMatches(g, ctx, agg)
	}
	if len(cond.AnyAggregates) != 0 {
		matches = matches && slices.ContainsFunc(cond.AnyAggregates, func(agg game.AggregateComparison) bool {
			return aggregateComparisonMatches(g, ctx, agg)
		})
	}
	if cond.AnyOpponentPoisonAtLeast > 0 {
		matches = matches && anyOpponentPoisonAtLeast(g, ctx.controller, cond.AnyOpponentPoisonAtLeast)
	}
	if cond.AnyPlayerLifeAtMost > 0 {
		matches = matches && anyPlayerLifeAtMost(g, cond.AnyPlayerLifeAtMost)
	}
	if cond.ControllerHandEmpty {
		player, ok := playerByID(g, ctx.controller)
		matches = matches && ok && cardInstanceCount(g, player.Hand.All()) == 0
	}
	if cond.AllPlayersHandEmpty {
		matches = matches && allPlayersHandEmpty(g)
	}
	if cond.ControllerGraveyardCardOfTypeCountAtLeast > 0 {
		matches = matches && controllerGraveyardCardOfTypeCount(g, ctx.controller, cond.ControllerGraveyardCountCardType) >= cond.ControllerGraveyardCardOfTypeCountAtLeast
	}
	if cond.ControllerGraveyardInstantOrSorceryCountAtLeast > 0 {
		matches = matches && controllerGraveyardInstantOrSorceryCount(g, ctx.controller) >= cond.ControllerGraveyardInstantOrSorceryCountAtLeast
	}
	if cond.AnyOpponentControls.Exists {
		matches = matches && anyOpponentControlsMatchingSelection(g, ctx, cond.AnyOpponentControls.Val)
	}
	if cond.OpponentsControl.Exists {
		matches = matches && playersControlMatchingSelection(g, ctx, aliveOpponents(g, ctx.controller), cond.OpponentsControl.Val)
	}
	if cond.ControlComparison.Exists {
		matches = matches && controlCountComparisonSatisfied(g, ctx, cond.ControlComparison.Val)
	}
	if cond.Object.Exists || cond.ObjectMatches.Exists || len(cond.Types) > 0 {
		matches = matches && conditionObjectMatches(g, ctx, &cond)
	}
	if cond.ObjectAttackedThisTurn {
		matches = matches && conditionObjectAttackedThisTurn(g, ctx, &cond)
	}
	if cond.EventPermanentNameUniqueAmongControlledAndGraveyardCreatures {
		matches = matches && eventPermanentNameUniqueAmongControlledAndGraveyardCreatures(g, ctx)
	}
	if cond.SourceClassLevelAtLeast > 0 {
		matches = matches && ctx.source != nil && ctx.source.ClassLevel >= cond.SourceClassLevelAtLeast
	}
	if cond.SourceClassLevelLessThan > 0 {
		matches = matches && ctx.source != nil && ctx.source.ClassLevel < cond.SourceClassLevelLessThan
	}
	if cond.SourceLevelCountersAtLeast > 0 {
		matches = matches && ctx.source != nil && ctx.source.Counters.Get(counter.Level) >= cond.SourceLevelCountersAtLeast
	}
	if cond.SourceLevelCountersLessThan > 0 {
		matches = matches && ctx.source != nil && ctx.source.Counters.Get(counter.Level) < cond.SourceLevelCountersLessThan
	}
	if cond.SourceCountersAtLeast > 0 {
		matches = matches && cond.SourceCounterKindKnown && ctx.source != nil &&
			ctx.source.Counters.Get(cond.SourceCounterKind) >= cond.SourceCountersAtLeast
	}
	if cond.SourceAttachedCombatCounterpartSubtypes != [2]types.Sub{} {
		matches = matches && sourceAttachedCombatCounterpartMatches(g, ctx.source, cond.SourceAttachedCombatCounterpartSubtypes)
	}
	if cond.SourceIsUntapped {
		matches = matches && ctx.source != nil && !ctx.source.Tapped
	}
	if cond.SourceNotMonstrous {
		matches = matches && ctx.source != nil && !ctx.source.Monstrous
	}

	if cond.SourceNotPrepared {
		if ctx.source != nil {
			matches = matches && !ctx.source.Prepared
		} else if ctx.obj != nil {
			source, ok := lastKnownObject(g, ctx.obj.SourceID)
			matches = matches && ok && source.FromZone == zone.Battlefield && !source.Prepared
		} else {
			matches = false
		}
	}
	if cond.SourceSaddled {
		matches = matches && ctx.source != nil && ctx.source.Saddled
	}
	if cond.SourceSolved.Exists {
		matches = matches && activeBattlefieldPermanent(ctx.source) && ctx.source.Solved == cond.SourceSolved.Val
	}
	if cond.SourceBestowed {
		matches = matches && ctx.source != nil && ctx.source.Bestowed
	}
	if cond.SourceBlitzed {
		matches = matches && ctx.source != nil && ctx.source.Blitzed
	}
	if cond.SourceTributeNotPaid {
		matches = matches && ctx.source != nil && !ctx.source.TributePaid
	}
	if cond.SourceCameUnderControlSinceLastUpkeep {
		matches = matches && sourceCameUnderControlSinceLastUpkeep(g, ctx)
	}
	if cond.ControllerHasMaxSpeed {
		player, ok := playerByID(g, ctx.controller)
		matches = matches && ok && player.Speed >= 4
	}
	if cond.TargetEnteredThisTurn.Exists {
		matches = matches && conditionTargetEnteredThisTurn(g, ctx, cond.TargetEnteredThisTurn.Val)
	}
	if cond.CastFromZone.Exists {
		matches = matches && ctx.obj != nil && stackObjectCarriesCastFacts(ctx.obj) && ctx.obj.SourceZone == cond.CastFromZone.Val
	}
	if cond.CastDuringControllerMainPhase {
		matches = matches && ctx.obj != nil && stackObjectCarriesCastFacts(ctx.obj) && ctx.obj.CastDuringControllerMainPhase
	}
	if cond.SpellWasKicked {
		matches = matches && ctx.obj != nil && ctx.obj.KickerPaid
	}
	if cond.SpellWasBargained {
		matches = matches && ctx.obj != nil && ctx.obj.Bargained
	}
	if cond.SpellWasOffspring {
		matches = matches && ctx.obj != nil && ctx.obj.OffspringPaid
	}
	if cond.GiftPromised {
		matches = matches && ctx.obj != nil && ctx.obj.GiftPromised
	}
	if cond.EventPermanentWasKicked {
		matches = matches && ctx.event != nil && ctx.event.KickerPaid
	}
	if cond.EventPermanentWasBargained {
		matches = matches && ctx.event != nil && ctx.event.Bargained
	}
	if cond.EventPermanentWasOffspring {
		matches = matches && ctx.event != nil && ctx.event.OffspringPaid
	}
	if cond.EventPermanentWasEscaped {
		matches = matches && ctx.event != nil && ctx.event.EnterEscaped
	}
	if cond.EventPermanentWasCastFromControllerHand {
		matches = matches &&
			ctx.event != nil &&
			ctx.event.EnterWasCast &&
			ctx.event.EnterHasCastController &&
			ctx.event.EnterCastController == ctx.controller &&
			ctx.event.EnterCastFromZone == zone.Hand
	}
	if cond.SpellColorManaSpent.Count > 0 {
		matches = matches && ctx.obj != nil && stackObjectCarriesCastFacts(ctx.obj) &&
			ctx.obj.ManaSpentByColorToCast[cond.SpellColorManaSpent.Color] >= cond.SpellColorManaSpent.Count
	}
	if cond.SpellSameColorManaSpentAtLeast > 0 {
		matches = matches && ctx.obj != nil && stackObjectCarriesCastFacts(ctx.obj) &&
			greatestSameColorManaSpent(ctx.obj.ManaSpentByColorToCast) >= cond.SpellSameColorManaSpentAtLeast
	}
	if cond.LandEnteredThisTurnOrControlsBasicLand {
		matches = matches && sourceLandEnteredThisTurnOrControlsBasicLand(g, ctx)
	}
	if cond.ControllerCreatedTokenThisTurn {
		matches = matches && controllerCreatedTokenThisTurn(g, ctx.controller)
	}
	if cond.EventHistory.Exists {
		matches = matches && conditionEventHistorySatisfied(g, ctx, &cond.EventHistory.Val)
	}
	if cond.ControllerControlsCommander {
		matches = matches && playerControlsCommander(g, ctx.controller)
	}
	if len(cond.ControllerControlsNamed) > 0 {
		matches = matches && controllerControlsNamed(g, ctx, cond.ControllerControlsNamed)
	}
	if cond.FirstCombatPhaseOfTurn {
		matches = matches && g.Turn.CombatPhasesThisTurn <= 1
	}
	if cond.ControllerCombatPhase {
		matches = matches &&
			g.Turn.ActivePlayer == ctx.controller &&
			g.Turn.Phase == game.PhaseCombat
	}
	if cond.ControllerControlsGreatestPowerCreature {
		matches = matches && controllerControlsGreatestPowerCreature(g, ctx)
	}
	if cond.ControllerControlsGreatestToughnessCreature {
		matches = matches && controllerControlsGreatestToughnessCreature(g, ctx)
	}
	if cond.ControlsGreatestManaValueInGroup.Exists {
		matches = matches && controllerControlsGreatestManaValueInGroup(g, ctx, cond.ControlsGreatestManaValueInGroup.Val)
	}
	if cond.EventPermanentPowerGreaterThanEachOtherCreature {
		matches = matches && eventPermanentPowerGreaterThanEachOtherCreature(g, ctx)
	}
	if cond.ControllerIsMonarch {
		player, ok := playerByID(g, ctx.controller)
		matches = matches && ok && player.IsMonarch
	}
	if cond.ControllerWasMonarchAtTurnStart {
		matches = matches && g.Turn.MonarchAtTurnStart.Exists &&
			g.Turn.MonarchAtTurnStart.Val == ctx.controller
	}
	if cond.AnOpponentIsMonarch {
		matches = matches && anyAliveOpponentIsMonarch(g, ctx.controller)
	}
	if cond.NoMonarch {
		matches = matches && !anyPlayerIsMonarch(g)
	}
	if cond.EventDefendingPlayerIsMonarch {
		monarch := livingMonarch(g)
		matches = matches && ctx.event != nil && monarch.Exists && monarch.Val == ctx.event.Player
	}
	if cond.ControllerHasInitiative {
		player, ok := playerByID(g, ctx.controller)
		matches = matches && ok && player.HasInitiative
	}
	if cond.ControllerHasCityBlessing {
		player, ok := playerByID(g, ctx.controller)
		matches = matches && ok && player.HasCityBlessing
	}
	if cond.ControllerCompletedADungeon {
		player, ok := playerByID(g, ctx.controller)
		matches = matches && ok && player.DungeonsCompleted >= 1
	}
	if cond.SourceControllerTurn {
		matches = matches && g.Turn.ActivePlayer == ctx.controller
	}
	if cond.OpponentTurn {
		matches = matches && playerRelationMatches(ctx.controller, g.Turn.ActivePlayer, game.PlayerOpponent)
	}
	if cond.TurnWindow.Exists {
		matches = matches && turnWindowMatches(g, cond.TurnWindow.Val)
	}
	if cond.ControllerAttackedThisStep {
		// CR 508.4, 508.6: only an attacker declared directly at the
		// player counts. Only the active player declares attackers.
		matches = matches && g.Turn.Step == game.StepDeclareAttackers &&
			g.Combat != nil && ctx.controller >= 0 && ctx.controller < game.NumPlayers &&
			g.Combat.DeclaredPlayerAttacks[g.Turn.ActivePlayer][ctx.controller]
	}
	if cond.ControllerTurnOfGameAtMost > 0 {
		player, ok := playerByID(g, ctx.controller)
		matches = matches && ok &&
			g.Turn.ActivePlayer == ctx.controller &&
			player.TurnsTaken >= 1 &&
			player.TurnsTaken <= cond.ControllerTurnOfGameAtMost
	}
	if cond.SourceAbilityResolutionOrdinalThisTurn > 0 {
		matches = matches && sourceAbilityResolutionOrdinalMatches(g, ctx, cond.SourceAbilityResolutionOrdinalThisTurn)
	}
	if cond.Negate {
		return !matches
	}
	return matches
}

func conditionObjectAttackedThisTurn(g *game.Game, ctx conditionContext, cond *game.Condition) bool {
	if cond == nil || !cond.Object.Exists || ctx.obj == nil {
		return false
	}
	resolved, ok := resolveObjectReference(g, ctx.obj, cond.Object.Val)
	if !ok || resolved.permanent == nil {
		return false
	}
	objectID := resolved.permanent.ObjectID
	for _, event := range eventsThisTurnWindow(g) {
		if event.Kind == game.EventAttackerDeclared && event.PermanentID == objectID {
			return true
		}
	}
	return false
}

func sourceAttachedCombatCounterpartMatches(g *game.Game, source *game.Permanent, subtypes [2]types.Sub) bool {
	if source == nil || !source.AttachedTo.Exists || g.Combat == nil {
		return false
	}
	attachedID := source.AttachedTo.Val
	for _, block := range g.Combat.Blockers {
		var counterpartID game.ObjectID
		switch {
		case block.Blocker == attachedID:
			counterpartID = block.Blocking
		case block.Blocking == attachedID:
			counterpartID = block.Blocker
		default:
			continue
		}
		counterpart, ok := permanentByObjectID(g, counterpartID)
		if !ok {
			continue
		}
		for _, subtype := range subtypes {
			if subtype != "" && permanentHasSubtype(g, counterpart, subtype) {
				return true
			}
		}
	}
	return false
}

// anyAliveOpponentIsMonarch reports whether any of the controller's alive
// opponents currently holds the monarch designation (CR 720). Exactly one
// player is the monarch at a time, so this is true when the monarch exists and
// is one of the controller's opponents.
func anyAliveOpponentIsMonarch(g *game.Game, controller game.PlayerID) bool {
	for _, opponentID := range aliveOpponents(g, controller) {
		if opponent, ok := playerByID(g, opponentID); ok && opponent.IsMonarch {
			return true
		}
	}
	return false
}

// anyPlayerIsMonarch reports whether any living player currently holds the
// monarch designation, backing the "there is no monarch" condition (Crown of
// Gondor, Archivist of Gondor). It filters to living players so a monarch who
// has left the game (whose IsMonarch flag is not cleared on elimination) no
// longer counts, matching anyAliveOpponentIsMonarch.
func anyPlayerIsMonarch(g *game.Game) bool {
	for i := range g.Players {
		if g.Players[i].IsMonarch && g.Players[i].IsAlive() {
			return true
		}
	}
	return false
}

func cardInstanceCount(g *game.Game, objectIDs []id.ID) int {
	count := 0
	for _, objectID := range objectIDs {
		if _, ok := g.GetCardInstance(objectID); ok {
			count++
		}
	}
	return count
}

// attackersAttackingPlayerCount counts the attackers declared this combat that
// are attacking the given player directly or one of that player's planeswalkers
// ("attacking you and/or planeswalkers you control"). Battle attacks are
// excluded. The full attacker declaration is authoritative in g.Combat.
func attackersAttackingPlayerCount(g *game.Game, player game.PlayerID) int {
	if g.Combat == nil {
		return 0
	}
	count := 0
	for _, declaration := range g.Combat.Attackers {
		if declaration.Target.Player == player && declaration.Target.BattleID == 0 {
			count++
		}
	}
	return count
}

// attackersInBatchAttackedControllerDirectly counts the attackers in the
// triggering attack batch that were declared attacking the given controller as
// a player directly. The batch is the set of EventAttackerDeclared events
// sharing the trigger event's SimultaneousID (or the single triggering event
// when the declaration named only one attacker). Only a direct attack on the
// controller counts (AttackTarget.IsPlayerAttack with Player equal to the
// controller); attacks on another player, on any planeswalker, or on a battle
// are excluded, matching "attacked you" (CR 508.1). Reading the declared batch
// from the recorded events rather than live combat keeps the count stable when
// a declared attacker later leaves combat or the ability's source changes
// controller. It backs the "if none of those creatures attacked you" gate
// (Firemane Commando) when compared as "at most zero".
func attackersInBatchAttackedControllerDirectly(g *game.Game, trigger *game.Event, controller game.PlayerID) int {
	if trigger == nil || trigger.Kind != game.EventAttackerDeclared {
		return 0
	}
	attackedDirectly := func(target game.AttackTarget) bool {
		return target.IsPlayerAttack() && target.Player == controller
	}
	if trigger.SimultaneousID == 0 {
		if attackedDirectly(trigger.AttackTarget) {
			return 1
		}
		return 0
	}
	count := 0
	for i := range g.Events {
		event := &g.Events[i]
		if event.Kind == game.EventAttackerDeclared &&
			event.SimultaneousID == trigger.SimultaneousID &&
			attackedDirectly(event.AttackTarget) {
			count++
		}
	}
	return count
}

// controllerGraveyardCardTypeCount counts the card types among cards in the
// controller's graveyard (delirium), reading each card's types as
// graveyardCardTypes does: a split card's both halves and the types that
// type-changing effects give cards the owner owns outside the battlefield
// (Biotransference makes a creature card an artifact card too).
func controllerGraveyardCardTypeCount(g *game.Game, controller game.PlayerID) int {
	player, ok := playerByID(g, controller)
	if !ok {
		return 0
	}
	distinct := make(map[types.Card]bool)
	for _, cardID := range player.Graveyard.All() {
		card, ok := g.GetCardInstance(cardID)
		if !ok {
			continue
		}
		for _, cardType := range graveyardCardTypes(g, card) {
			distinct[cardType] = true
		}
	}
	return len(distinct)
}

// controllerGraveyardPermanentCardCount counts the cards in the controller's
// graveyard that are permanent cards ("there are four or more permanent cards in
// your graveyard", the Descend ability word), reading types as
// graveyardCardIsPermanent does.
func controllerGraveyardPermanentCardCount(g *game.Game, controller game.PlayerID) int {
	player, ok := playerByID(g, controller)
	if !ok {
		return 0
	}
	count := 0
	for _, cardID := range player.Graveyard.All() {
		card, ok := g.GetCardInstance(cardID)
		if !ok {
			continue
		}
		if graveyardCardIsPermanent(g, card) {
			count++
		}
	}
	return count
}

// controllerGraveyardManaValueCount counts the distinct mana values among cards
// in the controller's graveyard ("there are five or more mana values among cards
// in your graveyard", Syndicate Infiltrator).
func controllerGraveyardManaValueCount(g *game.Game, controller game.PlayerID) int {
	player, ok := playerByID(g, controller)
	if !ok {
		return 0
	}
	distinct := make(map[int]bool)
	for _, cardID := range player.Graveyard.All() {
		card, ok := g.GetCardInstance(cardID)
		if !ok {
			continue
		}
		distinct[offStackCardManaValue(card)] = true
	}
	return len(distinct)
}

// anyOpponentGraveyardCardCount returns the largest graveyard size among the
// controller's living opponents ("an opponent has eight or more cards in their
// graveyard", Nimana Skitter-Sneak). The existential "an opponent has N or more"
// gate is satisfied exactly when this maximum is at least N.
func anyOpponentGraveyardCardCount(g *game.Game, controller game.PlayerID) int {
	largest := 0
	for _, opponentID := range aliveOpponents(g, controller) {
		opponent, ok := playerByID(g, opponentID)
		if !ok {
			continue
		}
		if size := cardInstanceCount(g, opponent.Graveyard.All()); size > largest {
			largest = size
		}
	}
	return largest
}

// controllerGraveyardCardOfTypeCount counts the cards in the controller's
// graveyard whose card types include cardType ("twenty or more creature cards
// are in your graveyard", Mortal Combat), reading types as graveyardCardTypes
// does.
func controllerGraveyardCardOfTypeCount(g *game.Game, controller game.PlayerID, cardType types.Card) int {
	player, ok := playerByID(g, controller)
	if !ok {
		return 0
	}
	count := 0
	for _, cardID := range player.Graveyard.All() {
		card, ok := g.GetCardInstance(cardID)
		if !ok {
			continue
		}
		if graveyardCardHasType(g, card, cardType) {
			count++
		}
	}
	return count
}

// controllerGraveyardInstantOrSorceryCount counts the cards in the controller's
// graveyard that are instants and/or sorceries, backing the "instant and/or
// sorcery cards in your graveyard" count condition (Spell mastery), reading
// types as graveyardCardTypes does. A split card counts once when either half is
// an instant or sorcery.
func controllerGraveyardInstantOrSorceryCount(g *game.Game, controller game.PlayerID) int {
	player, ok := playerByID(g, controller)
	if !ok {
		return 0
	}
	count := 0
	for _, cardID := range player.Graveyard.All() {
		card, ok := g.GetCardInstance(cardID)
		if !ok {
			continue
		}
		if graveyardCardHasType(g, card, types.Instant) || graveyardCardHasType(g, card, types.Sorcery) {
			count++
		}
	}
	return count
}

// without a source permanent.
func sourceLandEnteredThisTurnOrControlsBasicLand(g *game.Game, ctx conditionContext) bool {
	if ctx.source != nil && permanentEnteredThisTurn(g, ctx.source.ObjectID) {
		return true
	}
	selection := game.Selection{
		RequiredTypes: []types.Card{types.Land},
		Supertypes:    []types.Super{types.Basic},
	}
	return countPlayerMatchingSelection(g, ctx, ctx.controller, selection) >= 1
}

// The ordinal is captured once as real resolution begins, never during
// announcement or separately for each mode or Instruction.
func sourceAbilityResolutionOrdinalMatches(g *game.Game, ctx conditionContext, ordinal int) bool {
	if ctx.obj == nil || ordinal <= 0 || ctx.obj.SourceID == 0 ||
		ctx.obj.AbilityIndex < 0 || ctx.obj.ResolutionOrdinalThisTurn != ordinal {
		return false
	}
	switch ctx.obj.Kind {
	case game.StackActivatedAbility:
		use := ctx.obj.ActivatedResolutionUse
		return use.Exists && use.Val.SourceID == ctx.obj.SourceID &&
			use.Val.Ability != nil && use.Val.Ability.CountsResolutionsThisTurn &&
			g.ResolvedActivatedAbilitiesThisTurn[use.Val] == ordinal
	case game.StackTriggeredAbility:
		key := game.TriggeredAbilityUse{SourceID: ctx.obj.SourceID, AbilityIndex: ctx.obj.AbilityIndex}
		return g.ResolvedTriggeredAbilitiesThisTurn[key] == ordinal
	default:
		return false
	}
}

func controllerBasicLandTypeCount(g *game.Game, ctx conditionContext) int {
	distinct := make(map[types.Sub]bool)
	for _, permanent := range g.Battlefield {
		if permanent.PhasedOut {
			continue
		}
		values := permanentValuesForCondition(g, permanent, ctx)
		if values.controller != ctx.controller || !slices.Contains(values.types, types.Land) {
			continue
		}
		for _, subtype := range basicLandSubtypes {
			if slices.Contains(values.subtypes, subtype) {
				distinct[subtype] = true
			}
		}
	}
	return len(distinct)
}

func controllerCreaturePowerDiversity(g *game.Game, ctx conditionContext) int {
	distinct := make(map[int]bool)
	for _, permanent := range g.Battlefield {
		if permanent.PhasedOut {
			continue
		}
		values := permanentValuesForCondition(g, permanent, ctx)
		if values.controller == ctx.controller &&
			slices.Contains(values.types, types.Creature) &&
			values.powerOK {
			distinct[values.power] = true
		}
	}
	return len(distinct)
}

// controllerControlsGreatestPowerCreature reports whether the context controller
// controls a creature whose power equals the greatest power among all creatures
// on the battlefield ("you control the creature with the greatest power or tied
// for the greatest power"). It is false when no creatures with a defined power
// exist.
func controllerControlsGreatestPowerCreature(g *game.Game, ctx conditionContext) bool {
	greatest := 0
	haveGreatest := false
	controllerGreatest := 0
	haveControllerGreatest := false
	for _, permanent := range g.Battlefield {
		if permanent.PhasedOut {
			continue
		}
		values := permanentValuesForCondition(g, permanent, ctx)
		if !slices.Contains(values.types, types.Creature) || !values.powerOK {
			continue
		}
		if !haveGreatest || values.power > greatest {
			greatest = values.power
			haveGreatest = true
		}
		if values.controller == ctx.controller && (!haveControllerGreatest || values.power > controllerGreatest) {
			controllerGreatest = values.power
			haveControllerGreatest = true
		}
	}
	return haveGreatest && haveControllerGreatest && controllerGreatest >= greatest
}

// controllerControlsGreatestToughnessCreature reports whether the context
// controller controls a creature whose toughness equals the greatest toughness
// among all creatures on the battlefield ("you control the creature with the
// greatest toughness or tied for the greatest toughness"). It is false when no
// creatures with a defined toughness exist.
func controllerControlsGreatestToughnessCreature(g *game.Game, ctx conditionContext) bool {
	greatest := 0
	haveGreatest := false
	controllerGreatest := 0
	haveControllerGreatest := false
	for _, permanent := range g.Battlefield {
		if permanent.PhasedOut {
			continue
		}
		values := permanentValuesForCondition(g, permanent, ctx)
		if !slices.Contains(values.types, types.Creature) || !values.toughnessOK {
			continue
		}
		if !haveGreatest || values.toughness > greatest {
			greatest = values.toughness
			haveGreatest = true
		}
		if values.controller == ctx.controller && (!haveControllerGreatest || values.toughness > controllerGreatest) {
			controllerGreatest = values.toughness
			haveControllerGreatest = true
		}
	}
	return haveGreatest && haveControllerGreatest && controllerGreatest >= greatest
}

// controllerControlsGreatestManaValueInGroup reports whether the context
// controller controls a battlefield permanent matching sel whose effective mana
// value equals the greatest effective mana value among every sel-matching
// permanent on the battlefield ("you control the artifact with the greatest
// mana value or tied for the greatest mana value", Padeem, Consul of
// Innovation). sel carries the group filter with a controller-agnostic scope, so
// it matches every player's permanents; the controlled side is narrowed to the
// context controller here. It is false when the controller controls no matching
// permanent, so it never passes vacuously on a battlefield where only opponents
// (or no players) control a matching permanent. Copies and copy tokens
// contribute their effective copiable mana value; phased-out permanents and any
// permanent whose mana value cannot be resolved are skipped.
func controllerControlsGreatestManaValueInGroup(g *game.Game, ctx conditionContext, sel game.Selection) bool {
	greatest := 0
	haveGreatest := false
	controllerGreatest := 0
	haveControllerGreatest := false
	for _, permanent := range g.Battlefield {
		if permanent.PhasedOut {
			continue
		}
		values := permanentValuesForCondition(g, permanent, ctx)
		subject := selectionSubject{
			kind:      subjectPermanent,
			g:         g,
			permanent: permanent,
			values:    values,
			viewer:    ctx.controller,
			useBase:   ctx.useBaseCharacteristics,
		}
		if selectionReadsController(&sel) {
			if ctx.useBaseCharacteristics {
				subject.controller = permanent.Controller
			} else {
				subject.controller = values.controller
			}
		}
		subject.sourceObjectID = conditionSourceObjectID(ctx)
		if !matchSelection(&subject, &sel) {
			continue
		}
		manaValue, ok := effectivePermanentManaValue(g, permanent)
		if !ok {
			continue
		}
		if !haveGreatest || manaValue > greatest {
			greatest = manaValue
			haveGreatest = true
		}
		controller := values.controller
		if ctx.useBaseCharacteristics {
			controller = permanent.Controller
		}
		if controller == ctx.controller && (!haveControllerGreatest || manaValue > controllerGreatest) {
			controllerGreatest = manaValue
			haveControllerGreatest = true
		}
	}
	return haveGreatest && haveControllerGreatest && controllerGreatest >= greatest
}

// eventPermanentPowerGreaterThanEachOtherCreature reports whether the permanent
// named by the triggering zone-change event has power strictly greater than
// every other creature's power on the battlefield ("if its power is greater
// than each other creature's power"; Selvala, Heart of the Wilds). The entering
// creature is read through last-known information: if it has already left the
// battlefield by the time this gate resolves, its power when it last existed on
// the battlefield is used (Selvala ruling 2016-08-23), so its controller can
// still draw. The other creatures are compared at their current on-battlefield
// power. It fails closed when the event permanent cannot be resolved at all, is
// not a creature, has no defined power, or merely ties any other creature's
// power. The triggering permanent comes from the resolving ability's stored
// event when this gate is evaluated as a resolution condition (ctx.event is
// unset in that path).
func eventPermanentPowerGreaterThanEachOtherCreature(g *game.Game, ctx conditionContext) bool {
	permanentID := id.ID(0)
	switch {
	case ctx.event != nil:
		permanentID = ctx.event.PermanentID
	case ctx.obj != nil && ctx.obj.HasTriggerEvent:
		permanentID = ctx.obj.TriggerEvent.PermanentID
	default:
		return false
	}
	if permanentID == 0 {
		return false
	}
	resolved, ok := resolvePermanentOrLastKnown(g, permanentID)
	if !ok {
		return false
	}
	if resolved.permanent != nil && resolved.permanent.PhasedOut {
		return false
	}
	subjectTypes, subjectPower, subjectPowerOK := resolvedSubjectCreatureValues(g, &resolved, ctx)
	if !slices.Contains(subjectTypes, types.Creature) || !subjectPowerOK {
		return false
	}
	for _, permanent := range g.Battlefield {
		if permanent.PhasedOut || permanent.ObjectID == permanentID {
			continue
		}
		values := permanentValuesForCondition(g, permanent, ctx)
		if !slices.Contains(values.types, types.Creature) || !values.powerOK {
			continue
		}
		if subjectPower <= values.power {
			return false
		}
	}
	return true
}

// resolvedSubjectCreatureValues returns the creature types, power, and whether a
// power is defined for a resolved object reference. A live permanent reads its
// current effective values (counters and continuous effects applied); a
// reference that only resolves to last-known information reads the snapshot taken
// when the object last existed on the battlefield (CR 608.2h).
func resolvedSubjectCreatureValues(g *game.Game, resolved *resolvedObjectReference, ctx conditionContext) (subjectTypes []types.Card, power int, powerOK bool) {
	if resolved.permanent != nil {
		values := permanentValuesForCondition(g, resolved.permanent, ctx)
		return values.types, values.power, values.powerOK
	}
	return resolved.snapshot.Types, resolved.snapshot.Power.Val, resolved.snapshot.Power.Exists
}

func permanentValuesForCondition(g *game.Game, permanent *game.Permanent, ctx conditionContext) permanentEffectiveValues {
	if values, available := ctx.layerValues[permanent.ObjectID]; available {
		applyCounterAndTemporaryValues(permanent, &values)
		return values
	}
	switch {
	case ctx.useBaseCharacteristics:
		return basePermanentValues(g, permanent)
	case ctx.characteristicsBefore != 0:
		values := permanentValuesBeforeLayer(g, permanent, ctx.characteristicsBefore)
		applyCounterAndTemporaryValues(permanent, &values)
		return values
	default:
		return effectivePermanentValues(g, permanent)
	}
}

func mostCommonPermanentColor(g *game.Game, ctx conditionContext, wanted color.Color) bool {
	// Stop after layer 5: computing P/T to count colors could reenter the
	// very static ability this condition gates.
	if ctx.characteristicsBefore == 0 || ctx.characteristicsBefore > game.LayerAbility {
		ctx.characteristicsBefore = game.LayerAbility
	}
	colors := color.AllColors()
	counts := make(map[color.Color]int, len(colors))
	for _, permanent := range g.Battlefield {
		if !activeBattlefieldPermanent(permanent) {
			continue
		}
		values := permanentValuesForCondition(g, permanent, ctx)
		for _, c := range colors {
			if slices.Contains(values.colors, c) {
				counts[c]++
			}
		}
	}
	for _, count := range counts {
		if count > counts[wanted] {
			return false
		}
	}
	return true
}

func conditionObjectMatches(g *game.Game, ctx conditionContext, cond *game.Condition) bool {
	if cond == nil || cond.ObjectMatches.Exists && !cond.Object.Exists {
		return false
	}
	obj := ctx.obj
	if obj == nil && (ctx.event != nil || ctx.source != nil) {
		obj = &game.StackObject{Controller: ctx.controller}
		if ctx.event != nil {
			obj.HasTriggerEvent = true
			obj.TriggerEvent = *ctx.event
		}
		if ctx.source != nil {
			obj.SourceID = ctx.source.ObjectID
		}
	}
	ref := game.EventPermanentReference()
	if cond.Object.Exists {
		ref = cond.Object.Val
	}
	if obj == nil {
		return false
	}
	if ref.Kind() == game.ObjectReferenceTargetCard && !conditionTargetCardAvailable(g, obj, cond) {
		return false
	}
	if ref.Kind() == game.ObjectReferenceEventStackObject && cond.ObjectMatches.Exists {
		return eventSpellMatchesConditionSelection(g, obj, ctx, &cond.ObjectMatches.Val)
	}
	if cond.UseCounteredSpellManaValue {
		if !counteredSpellConditionTargetMatchesCapture(g, obj, cond) {
			return false
		}
		if counteredSpellMatchesConditionSelection(g, obj, cond) {
			return true
		}
	}
	resolved, ok := resolveObjectReference(g, obj, ref)
	if !ok {
		return false
	}
	if cond.ObjectMatches.Exists &&
		!resolvedObjectMatchesConditionSelection(g, ctx, &resolved, &cond.ObjectMatches.Val) {
		return false
	}
	for _, cardType := range cond.Types {
		if !resolvedObjectHasType(g, &resolved, cardType) {
			return false
		}
	}
	return true
}

func resolvedObjectMatchesConditionSelection(
	g *game.Game,
	ctx conditionContext,
	resolved *resolvedObjectReference,
	selection *game.Selection,
) bool {
	if resolved == nil || selection == nil {
		return false
	}
	if resolved.frozen {
		subject := selectionSubject{
			kind: subjectEventPermanent, g: g, snapshot: &resolved.snapshot,
			viewer: ctx.controller, controller: resolved.snapshot.Controller,
			sourceObjectID: conditionSourceObjectID(ctx),
		}
		return matchSelection(&subject, selection)
	}
	if resolved.permanent != nil {
		values := permanentValuesForCondition(g, resolved.permanent, ctx)
		subject := selectionSubject{
			kind:      subjectPermanent,
			g:         g,
			permanent: resolved.permanent,
			values:    values,
			viewer:    ctx.controller,
		}
		if selectionReadsController(selection) {
			subject.controller = values.controller
		}
		subject.sourceObjectID = conditionSourceObjectID(ctx)
		return matchSelection(&subject, selection)
	}
	if resolved.stack != nil {
		subject := selectionSubject{
			kind:   subjectCastSpell,
			g:      g,
			viewer: ctx.controller,
		}
		if len(selection.ColorsAny) != 0 || selection.Colorless || selection.Multicolored {
			colors, ok := stackObjectColors(g, resolved.stack)
			if !ok {
				return false
			}
			subject.event.Colors = colors
		}
		if manaValue, known := stackObjectManaValue(g, resolved.stack); known {
			subject.event.ManaValue = opt.Val(manaValue)
		}
		return matchSelection(&subject, selection)
	}
	if resolved.snapshot.ObjectID == 0 {
		card, ok := g.GetCardInstance(resolved.snapshot.CardID)
		if !ok {
			return false
		}
		subject := selectionSubject{
			kind:   subjectCard,
			g:      g,
			card:   card,
			viewer: ctx.controller,
		}
		return matchSelection(&subject, selection)
	}
	subject := selectionSubject{
		kind: subjectEventPermanent,
		g:    g,
		event: game.Event{
			PermanentID: resolved.snapshot.ObjectID, CardID: resolved.snapshot.CardID,
			TokenDef: resolved.snapshot.TokenDef, Face: resolved.snapshot.Face,
		},
		viewer:           ctx.controller,
		snapshotObjectID: resolved.snapshot.ObjectID,
		snapshot:         &resolved.snapshot,
	}
	if selectionReadsController(selection) {
		subject.controller = resolved.snapshot.Controller
	}
	subject.sourceObjectID = conditionSourceObjectID(ctx)
	return matchSelection(&subject, selection)
}

func resolvedObjectHasType(g *game.Game, resolved *resolvedObjectReference, cardType types.Card) bool {
	if resolved.permanent != nil {
		return permanentHasType(g, resolved.permanent, cardType)
	}
	return slices.Contains(resolved.snapshot.Types, cardType)
}

func controllerControlsMatchingSelection(g *game.Game, ctx conditionContext, control game.SelectionCount) bool {
	return playersControlMatchingSelection(g, ctx, []game.PlayerID{ctx.controller}, control)
}

// controllerControlsNamed reports whether the context controller controls, for
// each requested name, at least one active battlefield permanent whose
// effective name matches. Names are compared case-insensitively with hyphens
// and spaces treated alike, so the printed Oracle spelling ("Urza's
// Power-Plant") matches the canonical card name ("Urza's Power Plant").
func controllerControlsNamed(g *game.Game, ctx conditionContext, names []string) bool {
	for _, name := range names {
		want := normalizeControlledName(name)
		if want == "" {
			return false
		}
		found := false
		for _, permanent := range g.Battlefield {
			if !activeBattlefieldPermanent(permanent) {
				continue
			}
			values := permanentValuesForCondition(g, permanent, ctx)
			if values.controller == ctx.controller && normalizeControlledName(values.name) == want {
				found = true
				break
			}
		}
		if !found {
			return false
		}
	}
	return true
}

// normalizeControlledName canonicalizes a permanent name for the
// control-a-named-permanent predicate: lowercased, with every hyphen treated as
// a space and runs of whitespace collapsed. This reconciles the Oracle-text
// spelling used in conditions with the printed card name.
func normalizeControlledName(name string) string {
	var builder strings.Builder
	lastSpace := true
	for _, r := range strings.ToLower(name) {
		if r == '-' || r == ' ' || r == '\t' || r == '\n' {
			if !lastSpace {
				_ = builder.WriteByte(' ')
				lastSpace = true
			}
			continue
		}
		_, _ = builder.WriteRune(r)
		lastSpace = false
	}
	return strings.TrimSpace(builder.String())
}

func anyOpponentControlsMatchingSelection(g *game.Game, ctx conditionContext, control game.SelectionCount) bool {
	for _, opponent := range aliveOpponents(g, ctx.controller) {
		if playersControlMatchingSelection(g, ctx, []game.PlayerID{opponent}, control) {
			return true
		}
	}
	return false
}

func playersControlMatchingSelection(g *game.Game, ctx conditionContext, controllers []game.PlayerID, control game.SelectionCount) bool {
	if control.MinCount < 0 {
		return false
	}
	want := control.MinCount
	if want <= 0 {
		want = 1
	}
	allowed := make(map[game.PlayerID]bool, len(controllers))
	for _, controller := range controllers {
		allowed[controller] = true
	}
	count := 0
	totalPower := 0
	sel := control.Selection
	var distinctNames map[string]bool
	if control.DistinctNames.Exists {
		distinctNames = make(map[string]bool)
	}
	for _, permanent := range g.Battlefield {
		if permanent.PhasedOut {
			continue
		}
		if ctx.useBaseCharacteristics {
			if !allowed[permanent.Controller] {
				continue
			}
		}
		values := permanentValuesForCondition(g, permanent, ctx)
		if !ctx.useBaseCharacteristics && !allowed[values.controller] {
			continue
		}
		subject := selectionSubject{
			kind:      subjectPermanent,
			g:         g,
			permanent: permanent,
			values:    values,
			viewer:    ctx.controller,
			useBase:   ctx.useBaseCharacteristics,
		}
		if selectionReadsController(&sel) {
			if ctx.useBaseCharacteristics {
				subject.controller = permanent.Controller
			} else {
				subject.controller = values.controller
			}
		}
		subject.sourceObjectID = conditionSourceObjectID(ctx)
		if !matchSelection(&subject, &sel) {
			continue
		}
		count++
		if control.TotalPower.Exists {
			powerValues := &values
			if ctx.useBaseCharacteristics {
				effective := effectivePermanentValues(g, permanent)
				powerValues = &effective
			}
			if powerValues.powerOK {
				totalPower += powerValues.power
			}
		}
		if distinctNames != nil && values.name != "" {
			distinctNames[values.name] = true
		}
		if count >= want && !control.DistinctNames.Exists {
			if !control.TotalPower.Exists {
				return true
			}
			// Only a lower-bound total-power comparison is monotonic in the
			// running sum: once it matches it stays matched as more permanents
			// are counted, so an early match is final. An upper-bound comparison
			// ("total power N or less") can be satisfied by a partial sum yet
			// fail once every matching permanent is counted, so it must fall
			// through to the post-loop check.
			if totalPowerLowerBound(control.TotalPower.Val) && control.TotalPower.Val.Matches(totalPower) {
				return true
			}
		}
	}
	if count < want {
		return false
	}
	if control.TotalPower.Exists && !control.TotalPower.Val.Matches(totalPower) {
		return false
	}
	if control.DistinctNames.Exists && !control.DistinctNames.Val.Matches(len(distinctNames)) {
		return false
	}
	return control.TotalPower.Exists || control.DistinctNames.Exists
}

// totalPowerLowerBound reports whether a total-power comparison is a lower bound
// (">= n" or "> n"). A lower bound is monotonic in the running sum used by
// playersControlMatchingSelection, so an early match while iterating the
// battlefield is final. Upper-bound and exact comparisons are not, so their
// callers must count every matching permanent before concluding.
func totalPowerLowerBound(c compare.Int) bool {
	return c.Op == compare.GreaterOrEqual || c.Op == compare.GreaterThan
}

// countPlayerMatchingSelection counts permanents matching sel controlled by the
// given player, mirroring the subject construction of
// playersControlMatchingSelection without any count threshold.
func countPlayerMatchingSelection(g *game.Game, ctx conditionContext, player game.PlayerID, sel game.Selection) int {
	count := 0
	for _, permanent := range g.Battlefield {
		if permanent.PhasedOut {
			continue
		}
		if ctx.useBaseCharacteristics {
			if permanent.Controller != player {
				continue
			}
		}
		values := permanentValuesForCondition(g, permanent, ctx)
		if !ctx.useBaseCharacteristics && values.controller != player {
			continue
		}
		subject := selectionSubject{
			kind:      subjectPermanent,
			g:         g,
			permanent: permanent,
			values:    values,
			viewer:    ctx.controller,
			useBase:   ctx.useBaseCharacteristics,
		}
		if selectionReadsController(&sel) {
			if ctx.useBaseCharacteristics {
				subject.controller = permanent.Controller
			} else {
				subject.controller = values.controller
			}
		}
		subject.sourceObjectID = conditionSourceObjectID(ctx)
		if matchSelection(&subject, &sel) {
			count++
		}
	}
	return count
}

// controlCountComparisonSatisfied evaluates a cross-player control-count
// comparison. The opponent-scoped side is quantified existentially
// (ControlPlayerAnyOpponent) or universally (ControlPlayerEachOpponent); with no
// opponents the universal form is vacuously true and the existential form false.
// A ControlPlayerTriggeringPlayer side names the specific player tied to the
// triggering event, so the comparison resolves against that one player.
func controlCountComparisonSatisfied(g *game.Game, ctx conditionContext, cmp game.ControlCountComparison) bool {
	youCount := countPlayerMatchingSelection(g, ctx, ctx.controller, cmp.Selection)
	if cmp.Left == game.ControlPlayerTriggeringPlayer || cmp.Right == game.ControlPlayerTriggeringPlayer {
		if ctx.event == nil {
			return false
		}
		triggeringCount := countPlayerMatchingSelection(g, ctx, ctx.event.Controller, cmp.Selection)
		left := youCount
		if cmp.Left != game.ControlPlayerController {
			left = triggeringCount
		}
		right := youCount
		if cmp.Right != game.ControlPlayerController {
			right = triggeringCount
		}
		return compare.Int{Op: cmp.Op, Value: right}.Matches(left)
	}
	universal := cmp.Left == game.ControlPlayerEachOpponent || cmp.Right == game.ControlPlayerEachOpponent
	opponents := aliveOpponents(g, ctx.controller)
	if len(opponents) == 0 {
		return universal
	}
	for _, opponent := range opponents {
		opponentCount := countPlayerMatchingSelection(g, ctx, opponent, cmp.Selection)
		left := youCount
		if cmp.Left != game.ControlPlayerController {
			left = opponentCount
		}
		right := youCount
		if cmp.Right != game.ControlPlayerController {
			right = opponentCount
		}
		satisfied := compare.Int{Op: cmp.Op, Value: right}.Matches(left)
		if universal && !satisfied {
			return false
		}
		if !universal && satisfied {
			return true
		}
	}
	return universal
}
func anyPlayerLifeAtMost(g *game.Game, maximum int) bool {
	for playerID := range game.PlayerID(game.NumPlayers) {
		player, ok := playerByID(g, playerID)
		if ok && !player.Eliminated && player.Life <= maximum {
			return true
		}
	}
	return false
}

// allPlayersHandEmpty reports whether every non-eliminated player has no cards
// in hand ("if each player has no cards in hand", Howltooth Hollow).
func allPlayersHandEmpty(g *game.Game) bool {
	for playerID := range game.PlayerID(game.NumPlayers) {
		player, ok := playerByID(g, playerID)
		if ok && !player.Eliminated && cardInstanceCount(g, player.Hand.All()) > 0 {
			return false
		}
	}
	return true
}

// minPlayerLibrarySize returns the smallest library size among all
// non-eliminated players ("if a library has twenty or fewer cards in it",
// Shelldock Isle). It returns 0 when no player qualifies so the comparison
// against a nonnegative ceiling stays well defined.
func minPlayerLibrarySize(g *game.Game) int {
	minimum := -1
	for playerID := range game.PlayerID(game.NumPlayers) {
		player, ok := playerByID(g, playerID)
		if !ok || player.Eliminated {
			continue
		}
		size := cardInstanceCount(g, player.Library.All())
		if minimum < 0 || size < minimum {
			minimum = size
		}
	}
	if minimum < 0 {
		return 0
	}
	return minimum
}

// anyOpponentDamageTakenThisTurn returns the largest total damage dealt to a
// single non-eliminated opponent of controller during the current turn ("if an
// opponent was dealt 7 or more damage this turn", Spinerock Knoll). Damage dealt
// to permanents is ignored; only player-recipient damage events count.
func anyOpponentDamageTakenThisTurn(g *game.Game, controller game.PlayerID) int {
	window := eventsThisTurnWindow(g)
	maximum := 0
	for _, opponent := range aliveOpponents(g, controller) {
		total := window.sumAmount(func(event game.Event) bool {
			return event.Kind == game.EventDamageDealt &&
				event.DamageRecipient == game.DamageRecipientPlayer &&
				event.Player == opponent
		})
		if total > maximum {
			maximum = total
		}
	}
	return maximum
}

// anyOpponentLifeLostThisTurn returns the largest total life lost by a single
// non-eliminated opponent of controller during the current turn ("if an opponent
// lost 2 or more life this turn", Bloodchief Ascension). It counts every kind of
// life loss — combat and noncombat damage (CR 120.3), life paid as a cost, and
// direct "loses life" effects — because rules helpers emit all of them as
// per-player EventLifeLost events. Life gained is ignored; the loss total does
// not net against subsequent gains.
func anyOpponentLifeLostThisTurn(g *game.Game, controller game.PlayerID) int {
	window := eventsThisTurnWindow(g)
	maximum := 0
	for _, opponent := range aliveOpponents(g, controller) {
		total := window.sumAmount(func(event game.Event) bool {
			return event.Kind == game.EventLifeLost && event.Player == opponent
		})
		if total > maximum {
			maximum = total
		}
	}
	return maximum
}

func anyOpponentPoisonAtLeast(g *game.Game, controller game.PlayerID, minimum int) bool {
	for _, opponent := range aliveOpponents(g, controller) {
		player, ok := playerByID(g, opponent)
		if ok && player.PoisonCounters >= minimum {
			return true
		}
	}
	return false
}

func conditionTargetEnteredThisTurn(g *game.Game, ctx conditionContext, targetIndex int) bool {
	if ctx.obj == nil {
		return false
	}
	permanent, ok := effectPermanentAt(g, ctx.obj, targetIndex)
	if !ok {
		return false
	}
	return permanentEnteredThisTurn(g, permanent.ObjectID)
}

// permanentEnteredThisTurn reports whether the permanent identified by id entered
// the battlefield during the current turn, scanning this turn's events for its
// enter-the-battlefield event.
func permanentEnteredThisTurn(g *game.Game, permanentID id.ID) bool {
	return eventsThisTurnWindow(g).any(func(event game.Event) bool {
		return event.Kind == game.EventPermanentEnteredBattlefield && event.PermanentID == permanentID
	})
}

// permanentDealtDamageThisTurn reports whether the permanent identified by id was
// dealt damage during the current turn, scanning this turn's events for a
// damage-dealt event whose recipient permanent is it (CR 120).
func permanentDealtDamageThisTurn(g *game.Game, permanentID id.ID) bool {
	return eventsThisTurnWindow(g).any(func(event game.Event) bool {
		return event.Kind == game.EventDamageDealt &&
			event.DamageRecipient == game.DamageRecipientPermanent &&
			event.PermanentID == permanentID
	})
}

func eventPermanentNameUniqueAmongControlledAndGraveyardCreatures(g *game.Game, ctx conditionContext) bool {
	if ctx.event == nil || ctx.event.PermanentID == 0 {
		return false
	}
	resolved, ok := resolvePermanentOrLastKnown(g, ctx.event.PermanentID)
	if !ok {
		return false
	}
	name := resolvedObjectName(g, &resolved)
	if name == "" {
		// An object with no name, such as a face-down creature, shares no name
		// with anything (CR 201.2a).
		return true
	}
	for _, permanent := range g.Battlefield {
		if !activeBattlefieldPermanent(permanent) ||
			permanent.ObjectID == ctx.event.PermanentID ||
			effectiveController(g, permanent) != ctx.controller ||
			!permanentHasType(g, permanent, types.Creature) {
			continue
		}
		if other, ok := permanentComparisonName(g, permanent); ok && other == name {
			return false
		}
	}
	player, ok := playerByID(g, ctx.controller)
	if !ok {
		return false
	}
	for _, cardID := range player.Graveyard.All() {
		card, ok := g.GetCardInstance(cardID)
		if !ok {
			continue
		}
		if cardFaceOrDefault(card, game.FaceFront).Name == name && graveyardCardHasType(g, card, types.Creature) {
			return false
		}
	}
	return true
}

func resolvedObjectName(g *game.Game, resolved *resolvedObjectReference) string {
	if resolved.permanent != nil {
		return permanentEffectiveName(g, resolved.permanent)
	}
	return resolved.snapshot.Name
}

func activationConditionSatisfied(g *game.Game, playerID game.PlayerID, permanent *game.Permanent, condition opt.V[game.Condition]) bool {
	return conditionSatisfied(g, conditionContext{
		controller: playerID,
		source:     permanent,
	}, condition)
}

// controllerCreatedTokenThisTurn reports whether the controller created at least
// one token during the current turn. Token creation is recorded in the per-turn
// event log as a battlefield-entry event carrying the token's definition, so the
// scan reuses that log rather than tracking separate mutable state.
func controllerCreatedTokenThisTurn(g *game.Game, controller game.PlayerID) bool {
	return eventsThisTurnWindow(g).any(func(event game.Event) bool {
		return event.Kind == game.EventPermanentEnteredBattlefield &&
			event.TokenDef != nil &&
			event.Controller == controller
	})
}

// conditionEventHistorySatisfied returns true when the chosen turn's event
// history contains at least hist.MinCount events matching hist.Pattern (at least
// one when MinCount is zero). Controller-relative filters (TriggerControllerYou,
// TriggerPlayerYou, etc.) bind to ctx.controller, the controller of the ability
// or spell being checked (CR 109.5, 113.8), not the source's current controller:
// a triggered ability keeps its controller after its source changes control.
// Source-relative filters ("another", "this creature") use the live source, or
// the resolving ability's source as it last existed when that source has left
// the battlefield (CR 113.7a). Without either, a source-relative pattern fails
// closed; source-agnostic patterns, such as "a creature died this turn" gating a
// resolving instant, evaluate against the event log directly.
func conditionEventHistorySatisfied(g *game.Game, ctx conditionContext, hist *game.EventHistoryCondition) bool {
	source := ctx.source
	if source == nil {
		source = abilitySourceLastKnownPermanent(g, ctx.obj)
	}
	if source == nil && eventHistoryPatternNeedsSource(&hist.Pattern) {
		return false
	}
	var events eventWindow
	switch hist.Window {
	case game.EventHistoryCurrentTurn:
		events = eventsThisTurnWindow(g)
	case game.EventHistoryPreviousTurn:
		events = eventsPreviousTurnWindow(g)
	default:
		return false
	}
	want := max(hist.MinCount, 1)
	matches := 0
	for i := range events {
		if triggerMatchesEventForController(g, source, ctx.controller, &hist.Pattern, events[i]) {
			matches++
			if matches >= want {
				return true
			}
		}
	}
	return false
}

// eventHistoryPatternNeedsSource reports whether a trigger pattern consults the
// ability's source permanent's identity or attachment to match an event. Such
// patterns can never match without a source, so a source-agnostic caller (a
// resolving instant gating on event history) fails them closed instead of
// dereferencing a nil source. Controller-relative filters (Controller,
// CauseController, Player) are excluded here: they only need the acting player's
// identity, which the caller supplies from the ability's controller.
func eventHistoryPatternNeedsSource(pattern *game.TriggerPattern) bool {
	return pattern.Source != game.TriggerSourceAny ||
		pattern.ExcludeSelf ||
		pattern.SubjectSelectionOrSelf ||
		pattern.DamageSourceSelectionOrSelf ||
		pattern.DamageRecipientIsSource ||
		pattern.SpellTargetsSource ||
		!pattern.StepPlayerSourceAttachedSelection.Empty()
}
