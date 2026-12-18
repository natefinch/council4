package rules

import (
	"fmt"
	"slices"

	"github.com/natefinch/council4/mtg/game"
	"github.com/natefinch/council4/mtg/game/cost"
)

func appendSquadEnterTriggers(g *game.Game, pending []pendingTriggeredAbility, permanent *game.Permanent, controller game.PlayerID, values permanentEffectiveValues, event game.Event) []pendingTriggeredAbility {
	if event.Kind != game.EventPermanentEnteredBattlefield || event.PermanentID != permanent.ObjectID ||
		event.CreatureEntryTriggersSuppressed || len(event.EnterSquadCounts) == 0 || !values.keywords.has(game.Squad) {
		return pending
	}
	def, ok := permanentCardDef(g, permanent)
	if !ok {
		return pending
	}
	instance := 0
	for i := range def.StaticAbilities {
		body := &def.StaticAbilities[i]
		// Copied or granted abilities can't inherit another instance's paid cost.
		present := slices.Contains(values.abilities, game.Ability(body))
		for _, ability := range body.KeywordAbilities {
			squad, ok := ability.(game.SquadKeyword)
			if !ok {
				continue
			}
			if instance >= len(event.EnterSquadCounts) {
				return pending
			}
			if count := event.EnterSquadCounts[instance]; count > 0 && present {
				pending = append(pending, pendingTriggeredAbility{
					controller: controller, sourceID: permanent.ObjectID,
					sourceCardID: permanent.CardInstanceID, sourceToken: permanent.TokenDef, face: permanent.Face,
					// Separate ordering choices even for instances in the same static body.
					abilityIndex: def.AbilityCount() + instance,
					inline:       squadEnterTriggeredAbility(squad.Cost, count),
					event:        event, hasEvent: true, ordinaryTrigger: true,
				})
			}
			instance++
		}
	}
	return pending
}

func squadEnterTriggeredAbility(manaCost cost.Mana, count int) *game.TriggeredAbility {
	// The paid count is a fact of the entry event, so the intervening-if
	// stays true even if the source leaves before the trigger resolves.
	return &game.TriggeredAbility{
		Text: fmt.Sprintf("Squad %s (paid %d)", manaCost, count),
		Trigger: game.TriggerCondition{
			Type:    game.TriggerWhen,
			Pattern: game.TriggerPattern{Event: game.EventPermanentEnteredBattlefield, Source: game.TriggerSourceSelf},
		},
		Content: game.Mode{Sequence: []game.Instruction{{
			Primitive: game.CreateToken{
				Amount: game.Fixed(count),
				Source: game.TokenCopyOf(game.TokenCopySpec{
					Source: game.TokenCopySourceObject,
					Object: game.SourcePermanentReference(),
				}),
			},
		}}}.Ability(),
	}
}
