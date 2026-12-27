package rules

import (
	"github.com/natefinch/council4/mtg/game"
	"github.com/natefinch/council4/mtg/game/action"
	"github.com/natefinch/council4/mtg/game/zone"
)

func castGiftRecipientValid(g *game.Game, player game.PlayerID, cast action.CastSpellAction) bool {
	return !cast.GiftPromised || cast.GiftRecipient != player && isPlayerAlive(g, cast.GiftRecipient)
}

func abilityCanAnnounceX(body *game.ActivatedAbility) bool {
	if body == nil {
		return false
	}
	if costHasVariableMana(manaCostPtr(body.ManaCost)) || additionalCostsUseX(abilityAdditionalCosts(body.AdditionalCosts)) {
		return true
	}
	for _, alternative := range body.AlternativeCosts {
		if costHasVariableMana(manaCostPtr(alternative.ManaCost)) || additionalCostsUseX(alternative.AdditionalCosts) {
			return true
		}
	}
	return false
}

func (e *Engine) announcementLegal(g *game.Game, player game.PlayerID, announcement action.Action) bool {
	if announcement.Validate() != nil || !canAct(g, player) || player != g.Turn.PriorityPlayer {
		return false
	}
	// Morph is a special action even under split second. As for spells and
	// abilities, sampled actions do not cap exact, payable announcements.
	if turn, ok := announcement.TurnFaceUpPayload(); ok {
		return e.canTurnFaceUp(g, player, turn.PermanentID, turn.XValue)
	}

	splitSecond := splitSecondOnStack(g)
	if cast, ok := announcement.CastSpellPayload(); ok {
		if splitSecond || !castGiftRecipientValid(g, player, cast) {
			return false
		}
		if cast.Mutate {
			return false
		}
		source := normalizedCastSourceZone(cast)
		if source == zone.Battlefield {
			return cast.Face == game.FaceAlternate && cast.Permission == (game.PlayPermission{}) &&
				!cast.KickerPaid && cast.KickerCount == 0 && !cast.Overloaded && !cast.GiftPromised &&
				!cast.Bargained && !cast.Bestowed && !cast.Offspring &&
				e.canCastPreparedCopy(g, player, preparedSourcePermanent(g, cast.CardID), cast)
		}
		var permission []game.PlayPermission
		if cast.Permission != (game.PlayPermission{}) {
			permission = []game.PlayPermission{cast.Permission}
		}
		return e.canCastAnnouncedSpell(g, player, cast, permission...)
	}
	activate, ok := announcement.ActivateAbilityPayload()
	if !ok {
		return false
	}
	if permanent, ability, present := activatedAbilitySource(g, player, activate.SourceID, activate.AbilityIndex); present {
		if body, mana := ability.(*game.ManaAbility); mana {
			return manaAbilityHasX(body) && e.manualManaActivationAvailable(g, player, activate)
		}
		if splitSecond {
			return false
		}
		def, exists := permanentCardDef(g, permanent)
		if !exists {
			return false
		}
		if _, valid := bodyTargetCountsWithModesAndRecorded(g, player, def, permanent.ObjectID, ability,
			activate.ChosenModes, activate.TargetCounts, activate.Targets, activate.XValue); !valid {
			return false
		}
		if body, general := ability.(*game.ActivatedAbility); general {
			return e.costedActionAvailable(g, player, equipActivation(g, player, permanent, body, activate.AbilityIndex,
				activate.Targets, activate.XValue, activate.ChosenModes)) ||
				e.costedActionAvailable(g, player, generalActivation(g, player, permanent, body, activate.AbilityIndex,
					activate.Targets, activate.XValue, activate.ChosenModes))
		}
		return false
	}
	if splitSecond {
		return false
	}
	if card, body, present := handActivatedAbilitySource(g, player, activate.SourceID, activate.AbilityIndex); present {
		if _, valid := bodyTargetCountsWithModesAndRecorded(g, player, cardFaceOrDefault(card, game.FaceFront), 0, &body,
			activate.ChosenModes, activate.TargetCounts, activate.Targets, activate.XValue); !valid {
			return false
		}
		return e.costedActionAvailable(g, player, handActivation(g, player, activate.SourceID, &body, activate.AbilityIndex,
			activate.Targets, activate.XValue, activate.ChosenModes))
	}
	if card, body, present := graveyardAbilitySource(g, player, activate.SourceID, activate.AbilityIndex); present {
		if _, valid := bodyTargetCountsWithModesAndRecorded(g, player, cardFaceOrDefault(card, game.FaceFront), 0, &body,
			activate.ChosenModes, activate.TargetCounts, activate.Targets, activate.XValue); !valid {
			return false
		}
		return e.costedActionAvailable(g, player, graveyardActivation(g, player, activate.SourceID, &body, activate.AbilityIndex,
			activate.Targets, activate.XValue, activate.ChosenModes))
	}
	return false
}
