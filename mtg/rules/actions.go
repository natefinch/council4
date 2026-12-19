package rules

import (
	"reflect"

	"github.com/natefinch/council4/mtg/game/zone"

	"github.com/natefinch/council4/mtg/game"
	"github.com/natefinch/council4/mtg/game/action"
	"github.com/natefinch/council4/mtg/game/cost"
	"github.com/natefinch/council4/mtg/game/id"
	"github.com/natefinch/council4/mtg/rules/payment"
	"github.com/natefinch/council4/opt"
)

const maxSampledXValue = 20

// Numeric samples bound policy candidates, never an exact announcement's legality.
const maxSampledMultikickCount = 20

const maxSampledRepeatCount = 20

const maxSampledNumericTargetChoices = 64

// appendMultikickedCastActions enumerates Multikicker casts that pay the kicker
// cost one or more times. Target choices are generated for each concrete count
// so kicker-scaled target specs offer exactly the legal cardinality.
func (e *Engine) appendMultikickedCastActions(g *game.Game, playerID game.PlayerID, actions []action.Action, actionBuild actionBuilderType, cardID id.ID, sourceZone zone.Type, face game.FaceIndex, spellDef *game.CardDef, xValue int, modes []int) []action.Action {
	for count := 1; count <= maxSampledMultikickCount; count++ {
		result := e.prioritySpellTargets(g, playerID, cardID, sourceZone, face, spellDef, modes, game.CastBranch{Kicked: true, XValue: opt.Val(xValue)}, count)
		if result.kind == targetInvalidSpec || result.kind == targetNoLegalChoices {
			continue
		}
		for _, targets := range result.choices {
			if e.canCastSpellFaceFromZoneWithMultikick(g, playerID, cardID, sourceZone, face, targets, xValue, modes, count) {
				actions = append(actions, actionBuild.castMultikickedSpell(cardID, sourceZone, face, targets, xValue, modes, count))
			}
		}
	}
	return actions
}

func (e *Engine) appendMutateCastActions(g *game.Game, player game.PlayerID, actions []action.Action, card *game.CardInstance, from zone.Type, def *game.CardDef) []action.Action {
	manaCost, ok := def.MutateCost()
	if !ok {
		return actions
	}
	maximum := 0
	if costHasVariableMana(&manaCost) || additionalCostsUseX(def.AdditionalCosts) {
		maximum = maxSampledXValue
	}
	for x := 0; x <= maximum; x++ {
		for _, target := range legalMutateTargets(g, player, card.Owner, castSelectionFace(g, player, card.ID, def, false)) {
			if e.canCastMutateSpellWithX(g, player, card.ID, from, target.ObjectID, x) {
				cast, _ := actionBuild.castMutateSpell(card.ID, from, target.ObjectID).CastSpellPayload()
				cast.XValue = x
				actions = append(actions, action.AnnounceSpell(cast))
			}
		}
	}
	return actions
}

func canPayCost(g *game.Game, playerID game.PlayerID, manaCost *cost.Mana) bool {
	return paymentOrch.canPayGenericCost(g, payment.GenericRequest{PlayerID: playerID, Cost: manaCost})
}

func canPayCostWithX(g *game.Game, playerID game.PlayerID, manaCost *cost.Mana, xValue int) bool {
	return paymentOrch.canPayGenericCost(g, payment.GenericRequest{PlayerID: playerID, Cost: manaCost, XValue: xValue})
}

func stackManaValue(card *game.CardDef, xValue int) int {
	if card == nil || !card.ManaCost.Exists {
		return 0
	}
	total := 0
	for _, symbol := range card.ManaCost.Val {
		if symbol.Kind == cost.VariableSymbol {
			total += xValue
			continue
		}
		total += cost.Mana{symbol}.ManaValue()
	}
	return total
}

func (e *Engine) legalActions(g *game.Game, playerID game.PlayerID) []action.Action {
	if synchronousSearchOrPayment(g) {
		return nil
	}
	// Generating legal actions is a pure read that repeatedly evaluates every
	// permanent, so a static-source frame lets the rules layer scan the
	// battlefield for static-ability sources once instead of per permanent.
	g.BeginStaticSourceFrame()
	defer g.EndStaticSourceFrame()
	if !canAct(g, playerID) {
		return []action.Action{actionBuild.pass()}
	}
	if splitSecondOnStack(g) {
		actions := e.legalManaAbilityActions(g, playerID)
		actions = append(actions, e.legalTurnFaceUpActions(g, playerID)...)
		actions = append(actions, actionBuild.pass())
		return actions
	}

	actions := e.legalLandActions(g, playerID)
	actions = append(actions, e.legalCastActions(g, playerID)...)
	actions = append(actions, e.legalPreparedSpellActions(g, playerID)...)
	actions = append(actions, e.legalFaceDownCastActions(g, playerID)...)
	actions = append(actions, e.legalCommanderCastActions(g, playerID)...)
	actions = append(actions, e.legalActivateAbilityActions(g, playerID)...)
	actions = append(actions, e.legalCyclingActions(g, playerID)...)
	actions = append(actions, e.legalNinjutsuActions(g, playerID)...)
	actions = append(actions, e.legalSuspendActions(g, playerID)...)
	actions = append(actions, e.legalPlotActions(g, playerID)...)
	actions = append(actions, e.legalForetellActions(g, playerID)...)
	actions = append(actions, e.legalTurnFaceUpActions(g, playerID)...)
	actions = append(actions, actionBuild.pass())
	return e.expandPermanentTypePlayActions(g, playerID, actions)
}

func (e *Engine) legalPreparedSpellActions(g *game.Game, playerID game.PlayerID) []action.Action {
	if !canAct(g, playerID) || playerID != g.Turn.PriorityPlayer {
		return nil
	}
	var actions []action.Action
	for _, permanent := range g.Battlefield {
		if !permanent.Prepared || permanent.PhasedOut || effectiveController(g, permanent) != playerID {
			continue
		}
		sourceID, sourceDef, ok := preparedSpellSource(g, permanent)
		if !ok {
			continue
		}
		spellDef, ok := sourceDef.FaceDef(game.FaceAlternate)
		if !ok {
			continue
		}
		for _, xValue := range preparedSpellXValues(g, playerID, sourceID, spellDef) {
			for _, modes := range modeChoicesForSpellAt(g, playerID, spellDef) {
				targetResult := e.prioritySpellTargets(g, playerID, sourceID, zone.Battlefield, game.FaceAlternate, spellDef, modes, game.CastBranch{XValue: opt.Val(xValue)})
				if targetResult.kind == targetInvalidSpec {
					continue
				}
				for _, targets := range targetResult.choices {
					if e.canCastPreparedCopy(g, playerID, permanent, targets, xValue, modes) {
						actions = append(actions, actionBuild.castSpell(sourceID, zone.Battlefield, game.FaceAlternate, targets, xValue, modes))
					}
				}
			}
		}
	}
	return actions
}

func normalizedCastSourceZone(cast action.CastSpellAction) zone.Type {
	if cast.SourceZone == zone.None {
		return zone.Hand
	}
	return cast.SourceZone
}

func splitSecondOnStack(g *game.Game) bool {
	for _, obj := range g.Stack.Objects() {
		if obj.Kind != game.StackSpell {
			continue
		}
		if obj.FaceDown {
			// A face-down spell has no abilities (CR 708.2).
			continue
		}
		card, ok := g.GetCardInstance(obj.SourceID)
		if ok && cardFaceOrDefault(card, obj.Face).HasKeyword(game.SplitSecond) {
			return true
		}
	}
	return false
}

func (*Engine) legalLandActions(g *game.Game, playerID game.PlayerID) []action.Action {
	if !canPlayAnyLand(g, playerID) {
		return nil
	}

	player := g.Players[playerID]
	var actions []action.Action
	for _, cardID := range player.Hand.All() {
		card, ok := g.GetCardInstance(cardID)
		if !ok || !player.Hand.Contains(cardID) {
			continue
		}
		for _, face := range card.Def.FaceIndexes() {
			if _, ok := landCardInstanceFaceFromZone(g, player, cardID, zone.Hand, face); ok {
				actions = append(actions, actionBuild.playLandFromZone(cardID, zone.Hand, face))
			}
		}
	}
	for _, cardID := range player.Exile.All() {
		actions = appendExileLandPlayActions(g, actions, player, cardID)
	}
	for _, cardID := range foreignExileCastableCards(g, playerID) {
		actions = appendExileLandPlayActions(g, actions, player, cardID)
	}
	for _, cardID := range player.Graveyard.All() {
		if !canPlayLandFromZoneByRuleEffect(g, playerID, cardID, zone.Graveyard) {
			continue
		}
		card, ok := g.GetCardInstance(cardID)
		if !ok {
			continue
		}
		for _, face := range card.Def.FaceIndexes() {
			if _, ok := landCardInstanceFaceFromZone(g, player, cardID, zone.Graveyard, face); ok {
				actions = append(actions, actionBuild.playLandFromZone(cardID, zone.Graveyard, face))
			}
		}
	}
	if topID, ok := player.Library.Top(); ok && canPlayLandFromZoneByRuleEffect(g, playerID, topID, zone.Library) {
		if card, ok := g.GetCardInstance(topID); ok {
			for _, face := range card.Def.FaceIndexes() {
				if _, ok := landCardInstanceFaceFromZone(g, player, topID, zone.Library, face); ok {
					actions = append(actions, actionBuild.playLandFromZone(topID, zone.Library, face))
				}
			}
		}
	}
	return actions
}

// appendExileLandPlayActions appends player's land plays of cardID from exile:
// every land face a continuous play-from-zone permission covers, plus the
// front face when player holds the card's CR 715.3d Adventure permission.
func appendExileLandPlayActions(g *game.Game, actions []action.Action, player *game.Player, cardID id.ID) []action.Action {
	byRuleEffect := canPlayLandFromZoneByRuleEffect(g, player.ID, cardID, zone.Exile)
	if !byRuleEffect && !hasAdventureExilePermission(g, player.ID, cardID) {
		return actions
	}
	card, ok := g.GetCardInstance(cardID)
	if !ok {
		return actions
	}
	sourcePlayer := castSourcePlayer(g, player, cardID, zone.Exile)
	for _, face := range card.Def.FaceIndexes() {
		if !byRuleEffect && !adventureLandPlayPermitted(g, player.ID, cardID, zone.Exile, face) {
			continue
		}
		if _, ok := landCardInstanceFaceFromZone(g, sourcePlayer, cardID, zone.Exile, face); ok {
			actions = append(actions, actionBuild.playLandFromZone(cardID, zone.Exile, face))
		}
	}
	return actions
}

func (e *Engine) legalCastActions(g *game.Game, playerID game.PlayerID) []action.Action {
	if !canAct(g, playerID) || playerID != g.Turn.PriorityPlayer {
		return nil
	}

	player := g.Players[playerID]
	var actions []action.Action
	for _, sourceZone := range castableZonesForPlayer(g, playerID) {
		cards := castSourceZoneCards(player, sourceZone)
		if sourceZone == zone.Exile {
			cards = append(cards, foreignExileCastableCards(g, playerID)...)
		}
		for _, cardID := range cards {
			card, ok := g.GetCardInstance(cardID)
			if !ok {
				continue
			}
			for _, face := range legalCastFacesForZone(g, playerID, card, sourceZone) {
				spellDef := cardFaceOrDefault(card, face)
				if face == game.FaceFront && (sourceZone == zone.Hand || sourceZone == zone.Exile || sourceZone == zone.Graveyard || sourceZone == zone.Library) {
					actions = e.appendMutateCastActions(g, playerID, actions, card, sourceZone, spellDef)
				}
				for _, xValue := range zoneCastXValues(g, playerID, card, sourceZone, face, spellDef, false) {
					for _, modes := range modeChoicesForSpellAt(g, playerID, spellDef) {
						plainResult := e.prioritySpellTargets(g, playerID, cardID, sourceZone, face, spellDef, modes, game.CastBranch{XValue: opt.Val(xValue)})
						if plainResult.kind != targetInvalidSpec {
							for _, targets := range plainResult.choices {
								if e.canCastSpellFaceFromZoneWithKicker(g, playerID, cardID, sourceZone, face, targets, xValue, modes, false) {
									actions = append(actions, actionBuild.castSpell(cardID, sourceZone, face, targets, xValue, modes))
								}
							}
						}
						if spellHasGift(spellDef) {
							giftResult := e.prioritySpellTargets(g, playerID, cardID, sourceZone, face, spellDef, modes, game.CastBranch{GiftPromised: true, XValue: opt.Val(xValue)})
							if giftResult.kind != targetInvalidSpec {
								for _, targets := range giftResult.choices {
									if e.canCastGiftSpellFaceFromZone(g, playerID, cardID, sourceZone, face, targets, xValue, modes) {
										for _, opponent := range aliveOpponents(g, playerID) {
											actions = append(actions, actionBuild.castGiftSpell(cardID, sourceZone, face, targets, xValue, modes, opponent))
										}
									}
								}
							}
						}
						if spellHasBargain(spellDef) {
							bargainResult := e.prioritySpellTargets(g, playerID, cardID, sourceZone, face, spellDef, modes, game.CastBranch{Bargained: true, XValue: opt.Val(xValue)})
							if bargainResult.kind != targetInvalidSpec {
								for _, targets := range bargainResult.choices {
									if e.canCastBargainedSpellFaceFromZone(g, playerID, cardID, sourceZone, face, targets, xValue, modes) {
										actions = append(actions, actionBuild.castBargainedSpell(cardID, sourceZone, face, targets, xValue, modes))
									}
								}
							}
						}
						if spellHasOffspring(spellDef) {
							offspringResult := e.prioritySpellTargets(g, playerID, cardID, sourceZone, face, spellDef, modes, game.CastBranch{Offspring: true, XValue: opt.Val(xValue)})
							if offspringResult.kind != targetInvalidSpec {
								for _, targets := range offspringResult.choices {
									if e.canCastOffspringSpellFaceFromZone(g, playerID, cardID, sourceZone, face, targets, xValue, modes) {
										actions = append(actions, actionBuild.castOffspringSpell(cardID, sourceZone, face, targets, xValue, modes))
									}
								}
							}
						}
						if spellHasBestow(spellDef) {
							bestowResult := e.prioritySpellTargets(g, playerID, cardID, sourceZone, face, spellDef, modes, game.CastBranch{Bestowed: true, XValue: opt.Val(xValue)})
							if bestowResult.kind != targetInvalidSpec {
								for _, targets := range bestowResult.choices {
									if e.canCastBestowSpellFaceFromZone(g, playerID, cardID, sourceZone, face, targets, xValue, modes) {
										actions = append(actions, actionBuild.castBestowSpell(cardID, sourceZone, face, targets, xValue, modes))
									}
								}
							}
						}
					}
					if spellHasMultikicker(spellDef) {
						for _, modes := range modeChoicesForSpellAtBranch(g, playerID, spellDef, game.CastBranch{Kicked: true}) {
							actions = e.appendMultikickedCastActions(g, playerID, actions, actionBuild, cardID, sourceZone, face, spellDef, xValue, modes)
						}
					} else if spellHasKicker(spellDef) {
						for _, modes := range modeChoicesForSpellAtBranch(g, playerID, spellDef, game.CastBranch{Kicked: true}) {
							kickedResult := e.prioritySpellTargets(g, playerID, cardID, sourceZone, face, spellDef, modes, game.CastBranch{Kicked: true, XValue: opt.Val(xValue)})
							if kickedResult.kind != targetInvalidSpec {
								for _, targets := range kickedResult.choices {
									if e.canCastSpellFaceFromZoneWithKicker(g, playerID, cardID, sourceZone, face, targets, xValue, modes, true) {
										actions = append(actions, actionBuild.castKickedSpell(cardID, sourceZone, face, targets, xValue, modes))
									}
								}
							}
						}
					}
				}
				if spellDef.Overload.Exists {
					overloadedDef := overloadSpellDef(spellDef)
					for _, xValue := range zoneCastXValues(g, playerID, card, sourceZone, face, spellDef, true) {
						for _, modes := range modeChoicesForSpellAt(g, playerID, overloadedDef) {
							if e.canCastOverloadedSpellFaceFromZoneWithOptions(g, playerID, cardID, sourceZone, face, xValue, modes, false) {
								actions = append(actions, actionBuild.castOverloadedSpell(cardID, sourceZone, face, xValue, modes, false))
							}
						}
						if sourceZone == zone.Hand && spellHasKicker(spellDef) {
							for _, modes := range modeChoicesForSpellAtBranch(g, playerID, overloadedDef, game.CastBranch{Kicked: true}) {
								if e.canCastOverloadedSpellFaceFromZoneWithOptions(g, playerID, cardID, sourceZone, face, xValue, modes, true) {
									actions = append(actions, actionBuild.castOverloadedSpell(cardID, sourceZone, face, xValue, modes, true))
								}
							}
						}
					}
				}
			}
		}
	}
	return e.appendRepeatCostCastSamples(g, playerID, actions)
}

func (e *Engine) legalCommanderCastActions(g *game.Game, playerID game.PlayerID) []action.Action {
	if !canAct(g, playerID) || playerID != g.Turn.PriorityPlayer {
		return nil
	}
	player, ok := playerByID(g, playerID)
	if !ok {
		return nil
	}
	var actions []action.Action
	for _, cardID := range player.CommandZone.All() {
		if !isCommanderOwnedBy(g, playerID, cardID) {
			continue
		}
		card, ok := g.GetCardInstance(cardID)
		if !ok {
			continue
		}
		actions = append(actions, e.legalCommanderCardCastActions(g, playerID, card)...)
	}
	return e.appendRepeatCostCastSamples(g, playerID, actions)
}

// Sample repeatable costs that do not change modes or targets on existing cast
// branches. Exact announcements allow mixed payments and counts beyond these samples.
func (e *Engine) appendRepeatCostCastSamples(g *game.Game, player game.PlayerID, actions []action.Action) []action.Action {
	for _, base := range actions {
		cast, ok := base.CastSpellPayload()
		if !ok || cast.Mutate {
			continue
		}
		card, ok := g.GetCardInstance(cast.CardID)
		if !ok {
			continue
		}
		def, ok := cardFaceDef(card, cast.Face)
		if !ok {
			continue
		}
		for _, mechanic := range []struct {
			instances int
			counts    *[]int
		}{{len(def.ReplicateCosts()), &cast.ReplicateCounts}, {len(def.SquadCosts()), &cast.SquadCounts}} {
			for i := range mechanic.instances {
				*mechanic.counts = make([]int, mechanic.instances)
				for count := 1; count <= maxSampledRepeatCount; count++ {
					(*mechanic.counts)[i] = count
					if !e.canCastAnnouncedSpell(g, player, cast) {
						break
					}
					actions = append(actions, action.AnnounceSpell(cast))
				}
			}
			*mechanic.counts = nil
		}
	}
	return actions
}

func (e *Engine) legalCommanderCardCastActions(g *game.Game, playerID game.PlayerID, card *game.CardInstance) []action.Action {
	var actions []action.Action
	for _, face := range card.Def.LegalCastFacesFromZone(zone.Command) {
		spellDef := cardFaceOrDefault(card, face)
		if face == game.FaceFront {
			actions = e.appendMutateCastActions(g, playerID, actions, card, zone.Command, spellDef)
		}
		for _, xValue := range zoneCastXValues(g, playerID, card, zone.Command, face, spellDef, false) {
			for _, modes := range modeChoicesForSpellAt(g, playerID, spellDef) {
				plainResult := e.prioritySpellTargets(g, playerID, card.ID, zone.Command, face, spellDef, modes, game.CastBranch{XValue: opt.Val(xValue)})
				if plainResult.kind != targetInvalidSpec {
					for _, targets := range plainResult.choices {
						if e.canCastSpellFaceFromZoneWithKicker(g, playerID, card.ID, zone.Command, face, targets, xValue, modes, false) {
							actions = append(actions, actionBuild.castSpell(card.ID, zone.Command, face, targets, xValue, modes))
						}
					}
				}
				if spellHasGift(spellDef) {
					giftResult := e.prioritySpellTargets(g, playerID, card.ID, zone.Command, face, spellDef, modes, game.CastBranch{GiftPromised: true, XValue: opt.Val(xValue)})
					if giftResult.kind != targetInvalidSpec {
						for _, targets := range giftResult.choices {
							if e.canCastGiftSpellFaceFromZone(g, playerID, card.ID, zone.Command, face, targets, xValue, modes) {
								for _, opponent := range aliveOpponents(g, playerID) {
									actions = append(actions, actionBuild.castGiftSpell(card.ID, zone.Command, face, targets, xValue, modes, opponent))
								}
							}
						}
					}
				}
				if spellHasBargain(spellDef) {
					bargainResult := e.prioritySpellTargets(g, playerID, card.ID, zone.Command, face, spellDef, modes, game.CastBranch{Bargained: true, XValue: opt.Val(xValue)})
					if bargainResult.kind != targetInvalidSpec {
						for _, targets := range bargainResult.choices {
							if e.canCastBargainedSpellFaceFromZone(g, playerID, card.ID, zone.Command, face, targets, xValue, modes) {
								actions = append(actions, actionBuild.castBargainedSpell(card.ID, zone.Command, face, targets, xValue, modes))
							}
						}
					}
				}
				if spellHasOffspring(spellDef) {
					offspringResult := e.prioritySpellTargets(g, playerID, card.ID, zone.Command, face, spellDef, modes, game.CastBranch{Offspring: true, XValue: opt.Val(xValue)})
					if offspringResult.kind != targetInvalidSpec {
						for _, targets := range offspringResult.choices {
							if e.canCastOffspringSpellFaceFromZone(g, playerID, card.ID, zone.Command, face, targets, xValue, modes) {
								actions = append(actions, actionBuild.castOffspringSpell(card.ID, zone.Command, face, targets, xValue, modes))
							}
						}
					}
				}
			}
			if spellHasMultikicker(spellDef) {
				for _, modes := range modeChoicesForSpellAtBranch(g, playerID, spellDef, game.CastBranch{Kicked: true}) {
					actions = e.appendMultikickedCastActions(g, playerID, actions, actionBuild, card.ID, zone.Command, face, spellDef, xValue, modes)
				}
			} else if spellHasKicker(spellDef) {
				for _, modes := range modeChoicesForSpellAtBranch(g, playerID, spellDef, game.CastBranch{Kicked: true}) {
					kickedResult := e.prioritySpellTargets(g, playerID, card.ID, zone.Command, face, spellDef, modes, game.CastBranch{Kicked: true, XValue: opt.Val(xValue)})
					if kickedResult.kind != targetInvalidSpec {
						for _, targets := range kickedResult.choices {
							if e.canCastSpellFaceFromZoneWithKicker(g, playerID, card.ID, zone.Command, face, targets, xValue, modes, true) {
								actions = append(actions, actionBuild.castKickedSpell(card.ID, zone.Command, face, targets, xValue, modes))
							}
						}
					}
				}
			}
		}
		if spellDef.Overload.Exists {
			overloadedDef := overloadSpellDef(spellDef)
			for _, xValue := range zoneCastXValues(g, playerID, card, zone.Command, face, spellDef, true) {
				for _, modes := range modeChoicesForSpellAt(g, playerID, overloadedDef) {
					if e.canCastOverloadedSpellFaceFromZoneWithOptions(g, playerID, card.ID, zone.Command, face, xValue, modes, false) {
						actions = append(actions, actionBuild.castOverloadedSpell(card.ID, zone.Command, face, xValue, modes, false))
					}
				}
				if spellHasKicker(spellDef) {
					for _, modes := range modeChoicesForSpellAtBranch(g, playerID, overloadedDef, game.CastBranch{Kicked: true}) {
						if e.canCastOverloadedSpellFaceFromZoneWithOptions(g, playerID, card.ID, zone.Command, face, xValue, modes, true) {
							actions = append(actions, actionBuild.castOverloadedSpell(card.ID, zone.Command, face, xValue, modes, true))
						}
					}
				}
			}
		}
	}
	return actions
}

func (e *Engine) applyAction(g *game.Game, playerID game.PlayerID, act action.Action) bool {
	return e.applyActionWithChoices(g, playerID, act, [game.NumPlayers]PlayerAgent{}, nil)
}

func (e *Engine) applyActionWithChoices(g *game.Game, playerID game.PlayerID, act action.Action, agents [game.NumPlayers]PlayerAgent, log *TurnLog) bool {
	outcome, _ := e.attemptActionWithChoices(g, playerID, act, agents, log)
	return outcome == actionApplied
}

// attemptActionWithChoices takes act for playerID and returns the action taken:
// act, with a cast's targets as finally chosen (CR 601.2c). A cast or
// activation can be reversed after an opaque payment fails (CR 734.1).
func (e *Engine) attemptActionWithChoices(g *game.Game, playerID game.PlayerID, act action.Action, agents [game.NumPlayers]PlayerAgent, log *TurnLog) (actionOutcome, action.Action) {
	if synchronousSearchOrPayment(g) {
		return actionFailed, act
	}
	if player, ok := playerByID(g, playerID); !ok || player.Eliminated {
		return actionFailed, act
	}
	if err := act.Validate(); err != nil {
		return actionFailed, act
	}
	previous, _ := g.ChoiceContext()
	e.setReplacementChoiceContext(g, agents, log)
	defer g.SetChoiceContext(previous)
	if act.Kind == action.ActionCastSpell {
		cast, ok := act.CastSpellPayload()
		if !ok {
			return actionFailed, act
		}
		outcome, targets := e.attemptCastSpellWithChoices(g, playerID, cast, agents, log)
		if outcome == actionApplied {
			cast.Targets = targets
			if cast.Mutate && len(targets) == 1 {
				cast.MutateTargetID = targets[0].PermanentID
			}
			act = action.AnnounceSpell(cast)
		}
		return outcome, act
	}
	if faceDown, ok := act.CastFaceDownPayload(); ok {
		return e.attemptCastFaceDownWithChoices(g, playerID, faceDown, agents, log), act
	}
	if activate, ok := act.ActivateAbilityPayload(); ok {
		outcome := e.attemptActivateAbilityWithChoices(g, playerID, activate, agents, log)
		switch outcome {
		case actionApplied:
			countAbilityActivation(g, activate)
		case actionReversed:
		case actionFailed:
		}
		return outcome, act
	}
	if outcome, ok := e.attemptSpecialAction(g, playerID, act, agents, log); ok {
		return outcome, act
	}
	return outcomeOf(e.applyNonCastAction(g, playerID, act, agents, log)), act
}

func (e *Engine) applyNonCastAction(g *game.Game, playerID game.PlayerID, act action.Action, agents [game.NumPlayers]PlayerAgent, log *TurnLog) bool {
	switch act.Kind {
	case action.ActionPass:
		return true
	case action.ActionPlayLand:
		playLand, ok := act.PlayLandPayload()
		return ok && e.applyPlayLandFaceFromZoneWithChoices(g, playerID, playLand.CardID, playLand.SourceZone, playLand.Face, agents, log, playLand.Permission)
	case action.ActionActivateAbility:
		activate, ok := act.ActivateAbilityPayload()
		if !ok || !e.applyActivateAbilityWithChoices(g, playerID, activate, agents, log) {
			return false
		}
		countAbilityActivation(g, activate)
		return true
	case action.ActionSuspendCard, action.ActionPlotCard, action.ActionForetellCard, action.ActionTurnFaceUp:
		outcome, _ := e.attemptSpecialAction(g, playerID, act, agents, log)
		return outcome == actionApplied
	case action.ActionCastFaceDown:
		faceDown, ok := act.CastFaceDownPayload()
		return ok && e.attemptCastFaceDownWithChoices(g, playerID, faceDown, agents, log) == actionApplied
	case action.ActionDeclareAttackers:
		attackers, ok := act.DeclareAttackersPayload()
		return ok && combatEngine{e}.applyAttackersWithChoices(g, playerID, attackers, agents, log)
	case action.ActionDeclareBlockers:
		blockers, ok := act.DeclareBlockersPayload()
		return ok && e.applyDeclareBlockers(g, playerID, blockers)
	default:
		return false
	}
}

// countAbilityActivation counts an activation taken as an action this turn.
func countAbilityActivation(g *game.Game, activate action.ActivateAbilityAction) {
	if g.AbilityActivationsThisTurn == nil {
		g.AbilityActivationsThisTurn = make(map[game.ActivatedAbilityUse]int)
	}
	g.AbilityActivationsThisTurn[game.ActivatedAbilityUse{SourceID: activate.SourceID, AbilityIndex: activate.AbilityIndex}]++
}

func (e *Engine) legalActivateAbilityActions(g *game.Game, playerID game.PlayerID) []action.Action {
	if !canAct(g, playerID) || playerID != g.Turn.PriorityPlayer {
		return nil
	}

	var actions []action.Action
	for _, permanent := range g.Battlefield {
		if permanent.PhasedOut {
			continue
		}
		card, ok := permanentCardDef(g, permanent)
		if !ok {
			continue
		}
		controller := effectiveController(g, permanent)
		var seenManualMana []*game.ManaAbility
		for idx, ability := range permanentEffectiveAbilitiesView(g, permanent) {
			if !battlefieldAbilityAllowsActivator(ability, controller, playerID) {
				continue
			}
			if body, ok := ability.(*game.ManaAbility); ok {
				if !payment.IsAutomaticManaAbility(body) && !containsEquivalentManaAbility(seenManualMana, body) {
					before := len(actions)
					actions = e.appendBattlefieldManaAbilityActions(g, playerID, actions, permanent, body, idx)
					if len(actions) > before {
						seenManualMana = append(seenManualMana, body)
					}
				}
				continue
			}
			if body, ok := ability.(*game.ActivatedAbility); ok {
				effectiveCost := effectiveActivatedAbilityCost(g, playerID, permanent, body)
				for _, xValue := range costedAbilityXValues(body, manaCostPtr(effectiveCost)) {
					for _, modes := range modeChoicesForBody(body) {
						targetResult := targetChoicesForBodyFromSourceObjectWithModes(g, playerID, card, permanent.ObjectID, game.Event{}, body, modes, xValue)
						if targetResult.kind == targetInvalidSpec {
							continue
						}
						for choiceIndex, targets := range targetResult.choices {
							if e.costedActionAvailable(g, playerID, equipActivation(g, playerID, permanent, body, idx, targets, xValue, modes)) ||
								e.costedActionAvailable(g, playerID, generalActivation(g, playerID, permanent, body, idx, targets, xValue, modes)) {
								actions = append(actions, actionBuild.activateAbilityWithModes(permanent.ObjectID, idx, append([]game.Target(nil), targets...), targetResult.targetCounts[choiceIndex], xValue, modes))
							}
						}
					}
				}
				continue
			}
			body, ok := ability.(*game.LoyaltyAbility)
			if !ok {
				continue
			}
			targetResult := targetChoicesForBodyFromSourceObject(g, playerID, card, permanent.ObjectID, body)
			if targetResult.kind == targetInvalidSpec {
				continue
			}
			for choiceIndex, targets := range targetResult.choices {
				if canActivateLoyaltyAbility(g, playerID, permanent, body, idx, targets, 0) {
					actions = append(actions, actionBuild.activateAbilityWithModes(permanent.ObjectID, idx, append([]game.Target(nil), targets...), targetResult.targetCounts[choiceIndex], 0, nil))
				}
			}
		}
	}
	actions = append(actions, e.legalHandActivateAbilityActions(g, playerID)...)
	actions = append(actions, e.legalGraveyardActivateAbilityActions(g, playerID)...)
	actions = append(actions, e.legalHandManaAbilityActions(g, playerID)...)
	return actions
}

func (e *Engine) legalHandActivateAbilityActions(g *game.Game, playerID game.PlayerID) []action.Action {
	player, ok := playerByID(g, playerID)
	if !ok {
		return nil
	}
	var actions []action.Action
	for _, cardID := range player.Hand.All() {
		card, ok := g.GetCardInstance(cardID)
		if !ok {
			continue
		}
		def := cardFaceOrDefault(card, game.FaceFront)
		effectiveAbilities := effectiveHandActivatedAbilities(g, playerID, card)
		for i := range effectiveAbilities {
			indexed := &effectiveAbilities[i]
			body := &indexed.body
			for _, xValue := range costedAbilityXValues(body, manaCostPtr(body.ManaCost)) {
				for _, modes := range modeChoicesForBody(body) {
					targetResult := targetChoicesForBodyFromSourceObjectWithModes(g, playerID, def, 0, game.Event{}, body, modes, xValue)
					if targetResult.kind == targetInvalidSpec {
						continue
					}
					for choiceIndex, targets := range targetResult.choices {
						if e.costedActionAvailable(g, playerID, handActivation(g, playerID, cardID, body, indexed.index, targets, xValue, modes)) {
							actions = append(actions, actionBuild.activateAbilityWithModes(cardID, indexed.index, append([]game.Target(nil), targets...), targetResult.targetCounts[choiceIndex], xValue, modes))
						}
					}
				}
			}
		}
	}
	return actions
}

func (e *Engine) legalGraveyardActivateAbilityActions(g *game.Game, playerID game.PlayerID) []action.Action {
	player, ok := playerByID(g, playerID)
	if !ok {
		return nil
	}
	var actions []action.Action
	for _, cardID := range player.Graveyard.All() {
		card, ok := g.GetCardInstance(cardID)
		if !ok {
			continue
		}
		def := cardFaceOrDefault(card, game.FaceFront)
		for i := range def.ActivatedAbilities {
			body := &def.ActivatedAbilities[i]
			idx := def.ActivatedAbilityIndex(i)
			for _, xValue := range costedAbilityXValues(body, manaCostPtr(body.ManaCost)) {
				for _, modes := range modeChoicesForBody(body) {
					targetResult := targetChoicesForBodyFromSourceObjectWithModes(g, playerID, def, 0, game.Event{}, body, modes, xValue)
					if targetResult.kind == targetInvalidSpec {
						continue
					}
					for choiceIndex, targets := range targetResult.choices {
						if e.costedActionAvailable(g, playerID, graveyardActivation(g, playerID, cardID, body, idx, targets, xValue, modes)) {
							actions = append(actions, actionBuild.activateAbilityWithModes(cardID, idx, append([]game.Target(nil), targets...), targetResult.targetCounts[choiceIndex], xValue, modes))
						}
					}
				}
			}
		}
	}
	return actions
}

func (e *Engine) legalManaAbilityActions(g *game.Game, playerID game.PlayerID) []action.Action {
	if !canAct(g, playerID) || playerID != g.Turn.PriorityPlayer && !g.ManaPaymentAllowed(playerID) {
		return nil
	}
	var actions []action.Action
	for _, permanent := range g.Battlefield {
		if permanent.PhasedOut || effectiveController(g, permanent) != playerID {
			continue
		}
		var seenManualMana []*game.ManaAbility
		for idx, ability := range permanentEffectiveAbilitiesView(g, permanent) {
			body, ok := ability.(*game.ManaAbility)
			if ok && !payment.IsAutomaticManaAbility(body) && !containsEquivalentManaAbility(seenManualMana, body) {
				before := len(actions)
				actions = e.appendBattlefieldManaAbilityActions(g, playerID, actions, permanent, body, idx)
				if len(actions) > before {
					seenManualMana = append(seenManualMana, body)
				}
			}
		}
	}
	actions = append(actions, e.legalHandManaAbilityActions(g, playerID)...)

	return actions
}

func (e *Engine) appendBattlefieldManaAbilityActions(g *game.Game, player game.PlayerID, actions []action.Action, source *game.Permanent, body *game.ManaAbility, index int) []action.Action {
	if !manaAbilityAnnouncementLegal(g, player, source, body, index) {
		return actions
	}
	maxX := 0
	if manaAbilityHasX(body) {
		maxX = maxSampledXValue
	}
	for x := 0; x <= maxX; x++ {
		activation := abilityRequestCost(manaAbilityCostRequest(player, source, body, x), permanentSource(source.ObjectID))
		if e.costedActionAvailable(g, player, activation) {
			actions = append(actions, actionBuild.activateAbility(source.ObjectID, index, nil, x))
		}
	}
	return actions
}

// legalHandManaAbilityActions enumerates mana abilities printed on cards in the
// player's hand whose cost is exiling that card from hand (Simian/Elvish Spirit
// Guide). Such abilities are activated for mana like any other mana ability but
// function from the hand rather than the battlefield.
func (*Engine) legalHandManaAbilityActions(g *game.Game, playerID game.PlayerID) []action.Action {
	if !canAct(g, playerID) || playerID != g.Turn.PriorityPlayer && !g.ManaPaymentAllowed(playerID) {
		return nil
	}
	player, ok := playerByID(g, playerID)
	if !ok {
		return nil
	}
	var actions []action.Action
	for _, cardID := range player.Hand.All() {
		card, ok := g.GetCardInstance(cardID)
		if !ok {
			continue
		}
		def := cardFaceOrDefault(card, game.FaceFront)
		for i := range def.ManaAbilities {
			idx := def.ManaAbilityIndex(i)
			if canActivateHandManaAbility(g, playerID, cardID, &def.ManaAbilities[i], idx) {
				actions = append(actions, actionBuild.activateAbility(cardID, idx, nil, 0))
			}
		}
	}
	return actions
}

func containsEquivalentManaAbility(abilities []*game.ManaAbility, candidate *game.ManaAbility) bool {
	for _, ability := range abilities {
		if reflect.DeepEqual(ability, candidate) {
			return true
		}
	}
	return false
}

func (e *Engine) legalCyclingActions(g *game.Game, playerID game.PlayerID) []action.Action {
	if !canAct(g, playerID) || playerID != g.Turn.PriorityPlayer {
		return nil
	}
	player, ok := playerByID(g, playerID)
	if !ok {
		return nil
	}
	var actions []action.Action
	for _, cardID := range player.Hand.All() {
		card, ok := g.GetCardInstance(cardID)
		if !ok {
			continue
		}
		effectiveAbilities := effectiveHandActivatedAbilities(g, playerID, card)
		for i := range effectiveAbilities {
			effective := &effectiveAbilities[i]
			if e.costedActionAvailable(g, playerID, cyclingActivation(g, playerID, cardID, &effective.body, effective.index, nil, 0)) {
				actions = append(actions, actionBuild.activateAbility(cardID, effective.index, nil, 0))
			}
		}
	}
	return actions
}

func (e *Engine) legalNinjutsuActions(g *game.Game, playerID game.PlayerID) []action.Action {
	if !canAct(g, playerID) || playerID != g.Turn.PriorityPlayer || len(unblockedAttackers(g, playerID)) == 0 {
		return nil
	}
	player, ok := playerByID(g, playerID)
	if !ok {
		return nil
	}
	var actions []action.Action
	for _, cardID := range player.Hand.All() {
		card, ok := g.GetCardInstance(cardID)
		if !ok {
			continue
		}
		frontDef := cardFaceOrDefault(card, game.FaceFront)
		for i := range frontDef.ActivatedAbilities {
			body := &frontDef.ActivatedAbilities[i]
			idx := frontDef.ActivatedAbilityIndex(i)
			if e.costedActionAvailable(g, playerID, ninjutsuActivation(g, playerID, cardID, body, idx, nil, 0)) {
				actions = append(actions, actionBuild.activateAbility(cardID, idx, nil, 0))
			}
		}
	}
	return actions
}
