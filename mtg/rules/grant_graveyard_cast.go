package rules

import (
	"slices"

	"github.com/natefinch/council4/mtg/game"
	"github.com/natefinch/council4/mtg/game/cost"
	"github.com/natefinch/council4/mtg/game/id"
	"github.com/natefinch/council4/mtg/game/types"
	"github.com/natefinch/council4/mtg/game/zone"
	"github.com/natefinch/council4/opt"
)

// escapeGrantLabel and retraceGrantLabel are the cost-option labels for
// dynamically granted graveyard casts. They mirror the native keyword names so
// the payment UI reads the same whether the permission is printed or granted.
const (
	escapeGrantLabel  = "Escape"
	retraceGrantLabel = "Retrace"
)

// grantedGraveyardCastAlternatives returns the alternative costs that active
// rule effects grant for casting def from playerID's graveyard. It is the
// text-blind runtime behind RuleEffectGrantGraveyardCardKeyword: any card whose
// printed characteristics match the grant's selection may be cast from the
// graveyard for a computed alternative cost (Underworld Breach's escape, Six's
// retrace). Both mechanics reuse the repeatable Escape alternative (the spell is
// not exiled on resolution, so it returns to the graveyard and can be recast),
// which the existing planner and escape-resolution paths already model.
//
// The grant applies only when the effect reaches playerID (CR 800, "your
// graveyard" resolves to the effect's controller) and its during-your-turn
// restriction, if any, currently holds. Selection matching is delegated to the
// same printed-characteristic matcher the choice layer uses, so no card-name or
// Oracle-text inspection happens at runtime.
func grantedGraveyardCastAlternatives(g *game.Game, playerID game.PlayerID, cardID id.ID, def *game.CardDef) []cost.Alternative {
	if def == nil {
		return nil
	}
	var alternatives []cost.Alternative
	effects := activeRuleEffects(g)
	for i := range effects {
		effect := &effects[i]
		if effect.Kind != game.RuleEffectGrantGraveyardCardKeyword {
			continue
		}
		if effect.AffectedCardID != 0 && effect.AffectedCardID != cardID {
			continue
		}
		if !ruleEffectAffectsPlayer(g, effect, playerID) {
			continue
		}
		if !actionRestrictionTurnActive(g, effect) {
			continue
		}
		if !cardDefMatchesCostSelection(g, def, effect.CardSelection) {
			continue
		}
		alternative, ok := grantedGraveyardCastAlternative(def, effect)
		if !ok {
			continue
		}
		alternatives = append(alternatives, alternative)
	}
	return alternatives
}

// grantedGraveyardCastAlternative builds the alternative cost for a single
// graveyard-cast keyword grant, or reports false when the grant is not a runtime
// castable form.
//
// Escape uses the computed GraveyardCastCost the compiler lowered from the
// card's Oracle wording: the card's own mana cost plus the grant's additional
// costs (Underworld Breach's "exile three other cards from your graveyard").
// Retrace uses its intrinsic cost defined by the keyword itself (CR 702.83): the
// card's mana cost plus discarding a land card. Retrace carries no computed cost
// on the rule effect, so its cost is synthesized here rather than read from the
// payload, keeping generated card sources for retrace grants byte-identical.
//
// Sneak uses the fixed mana cost its grant names (Ninja Teen's "have sneak
// {3}{B}") with sneak's intrinsic return-an-unblocked-attacker cost (CR
// 702.190a). A granted sneak only offers a graveyard cast under a separate
// RuleEffectCastSpellsFromGraveyardWithSneak permission.
//
// Flashback uses the chosen spell face's mana cost, including for split cards;
// a missing mana cost is unpayable, unlike an explicit zero.
func grantedGraveyardCastAlternative(def *game.CardDef, effect *game.RuleEffect) (cost.Alternative, bool) {
	switch effect.GrantedKeyword {
	case game.Flashback:
		if !def.ManaCost.Exists || !(def.HasType(types.Instant) || def.HasType(types.Sorcery)) {
			return cost.Alternative{}, false
		}
		return cost.Alternative{
			Label:    "Flashback",
			ManaCost: opt.Val(slices.Clone(def.ManaCost.Val)),
			Mechanic: cost.AlternativeMechanicFlashback,
		}, true
	case game.Escape:
		castCost := effect.GraveyardCastCost
		if castCost.IsZero() || !castCost.UseCardManaCost || len(castCost.AdditionalCosts) == 0 {
			return cost.Alternative{}, false
		}
		alternative := cost.Alternative{
			Label:           escapeGrantLabel,
			Mechanic:        cost.AlternativeMechanicEscape,
			AdditionalCosts: slices.Clone(castCost.AdditionalCosts),
		}
		if def.ManaCost.Exists {
			alternative.ManaCost = opt.Val(slices.Clone(def.ManaCost.Val))
		}
		return alternative, true
	case game.Retrace:
		if !effect.GraveyardCastCost.IsZero() {
			return cost.Alternative{}, false
		}
		alternative := cost.Alternative{
			Label:    retraceGrantLabel,
			Mechanic: cost.AlternativeMechanicEscape,
			AdditionalCosts: []cost.Additional{{
				Kind:          cost.AdditionalDiscard,
				Amount:        1,
				MatchCardType: true,
				CardType:      types.Land,
				Text:          "Discard a land card",
			}},
		}
		if def.ManaCost.Exists {
			alternative.ManaCost = opt.Val(slices.Clone(def.ManaCost.Val))
		}
		return alternative, true
	case game.Sneak:
		castCost := effect.GraveyardCastCost
		if !castCost.ManaCost.Exists || castCost.UseCardManaCost || len(castCost.AdditionalCosts) != 0 {
			return cost.Alternative{}, false
		}
		return cost.SneakAlternative(castCost.ManaCost.Val), true
	default:
		return cost.Alternative{}, false
	}
}

func handleGrantFlashbackUntilEndOfTurn(r *effectResolver, prim game.GrantFlashbackUntilEndOfTurn) effectResolved {
	res := effectResolved{accepted: true}
	cardID, fromZone, ok := resolveCardReference(r.game, r.obj, prim.Card)
	if !ok || fromZone != zone.Graveyard {
		return res
	}
	player, ok := playerByID(r.game, r.obj.Controller)
	if !ok || !player.Graveyard.Contains(cardID) {
		return res
	}
	card, ok := r.game.GetCardInstance(cardID)
	if !ok || !cardMatchesCostSelection(r.game, card, game.Selection{RequiredTypesAny: []types.Card{types.Instant, types.Sorcery}}) {
		return res
	}
	r.game.RuleEffects = append(r.game.RuleEffects, game.RuleEffect{
		ID:             r.game.IDGen.Next(),
		Kind:           game.RuleEffectGrantGraveyardCardKeyword,
		Controller:     r.obj.Controller,
		SourceCardID:   r.obj.SourceCardID,
		SourceObjectID: r.obj.SourceID,
		AffectedPlayer: game.PlayerYou,
		Duration:       game.DurationUntilEndOfTurn,
		GrantedKeyword: game.Flashback,
		CastFromZone:   zone.Graveyard,
		AffectedCardID: cardID,
	})
	res.succeeded = true
	return res
}
