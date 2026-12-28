package payment

import (
	"math"
	"slices"

	"github.com/natefinch/council4/mtg/game/zone"

	"github.com/natefinch/council4/mtg/game"
	"github.com/natefinch/council4/mtg/game/cost"
	"github.com/natefinch/council4/mtg/game/id"
	"github.com/natefinch/council4/mtg/game/types"
	"github.com/natefinch/council4/opt"
)

// flashbackAlternativeLabel is the canonical label for flashback alternative costs.
const flashbackAlternativeLabel = "Flashback"

// escapeAlternativeLabel is the canonical label for escape alternative costs.
const escapeAlternativeLabel = "Escape"

// spellCostOption describes one payable cost option for a spell.
type spellCostOption struct {
	index              int
	alternativeIndex   int
	grantedAlternative cost.Mana
	label              string
	card               *game.CardDef
	manaCost           *cost.Mana
	additionalCosts    []cost.Additional
	castPermission     SpellCastPermission
	bargained          bool
	buybackPaid        bool
	conspirePaid       int
	locked             bool
	harmonizeCreature  opt.V[id.ID]
	// sneak marks the Sneak alternative cost (CR 702.190a).
	sneak bool
	// spendAs is the request's spending permission (CR 609.4b). It travels with
	// the option, including a prepared total, so it governs only how the
	// option's mana is paid.
	spendAs game.ManaSpendPermission
	// spendSpell is the spell's effective characteristics while it is being
	// cast (State.SpellCharacteristics). Restricted mana ("Spend this mana only
	// to cast a creature spell") tests them rather than the printed card, so a
	// type-changing effect, a characteristic-defining ability or a bestowed cast
	// decides which tagged mana can pay. Nil falls back to card.
	spendSpell *game.CardDef
	// faceDown marks the face-down cast's option (SpellRequest.FaceDown).
	faceDown bool
}

// spendContext is the mana-spending context for paying this option's mana.
func (o spellCostOption) spendContext() spendContext {
	spell := o.spendSpell
	if spell == nil {
		spell = o.card
	}
	return spendContext{spell: spell, spendAs: o.spendAs, faceDownSpell: o.faceDown}
}

func (o spellCostOption) summary() SpellOptionSummary {
	var declared cost.AlternativeIndex
	if o.card != nil && o.alternativeIndex > 0 && o.alternativeIndex <= len(o.card.AlternativeCosts) {
		declared = cost.AlternativeIndex(o.alternativeIndex)
	}
	return SpellOptionSummary{
		Index: o.index, DeclaredAlternative: declared, Label: o.label,
		ManaCost: o.manaCost, AdditionalCosts: o.additionalCosts, CastPermission: o.castPermission,
		HarmonizeCreature: o.harmonizeCreature,
	}
}

// spellCostOptionsForZoneAndKicker returns the available cost options for
// casting a spell from the given zone with the kicker flag. When bargained is
// set the spell's fixed Bargain additional cost (CR 702.166a) is added to every
// option so the cast is legal only when the caster can sacrifice an artifact,
// enchantment, or token.
func spellCostOptionsForZoneAndKicker(s State, playerID game.PlayerID, card *game.CardDef, sourceZone zone.Type, kickerPaid bool, kickerCount int, bargained bool, permissions []SpellCastPermission, granted ...cost.Alternative) []spellCostOption {
	if card == nil || kickerCount < 0 {
		return nil
	}
	kicker, kickerOK := spellKicker(card)
	requiredAdditional := card.AdditionalCosts
	if bargained {
		requiredAdditional = append(append([]cost.Additional(nil), requiredAdditional...), BargainSacrificeCost())
	}
	alternatives := card.AlternativeCosts
	hasFlashbackAlternative := slices.ContainsFunc(alternatives, isFlashbackAlternative)
	if flashbackCost, ok := card.FlashbackCost(); ok && !hasFlashbackAlternative {
		alternatives = append(slices.Clone(alternatives), cost.Alternative{
			Label:    flashbackAlternativeLabel,
			ManaCost: opt.Val(slices.Clone(flashbackCost)),
			Mechanic: cost.AlternativeMechanicFlashback,
		})
		hasFlashbackAlternative = true
	}
	if card.ManaCost.Exists && card.HasKeyword(game.JumpStart) && !hasFlashbackAlternative {
		alternatives = append(slices.Clone(alternatives), jumpStartAlternativeCost(card))
		hasFlashbackAlternative = true
	}
	if len(granted) > 0 {
		alternatives = append(slices.Clone(alternatives), granted...)
		hasFlashbackAlternative = hasFlashbackAlternative || slices.ContainsFunc(granted, isFlashbackAlternative)
	}
	if len(permissions) == 0 {
		if sourceZone == zone.Graveyard {
			if hasFlashbackAlternative {
				permissions = append(permissions, SpellCastPermissionFlashback)
			}
			if slices.ContainsFunc(card.AlternativeCosts, isHarmonizeAlternative) {
				permissions = append(permissions, SpellCastPermissionHarmonize)
			}
		}
		if len(permissions) == 0 {
			permissions = []SpellCastPermission{SpellCastPermissionDefault}
		}
	}
	normalPermission, canCastNormally := firstNormalPermission(permissions)
	canCastWithFlashback := sourceZone == zone.Graveyard &&
		hasFlashbackAlternative &&
		slices.Contains(permissions, SpellCastPermissionFlashback)
	canCastWithEscape := sourceZone == zone.Graveyard &&
		slices.Contains(permissions, SpellCastPermissionEscape)
	canCastWithSneak := sourceZone == zone.Graveyard &&
		slices.Contains(permissions, SpellCastPermissionSneak)
	var options []spellCostOption
	if canCastNormally {
		additional := append([]cost.Additional(nil), requiredAdditional...)
		additional, ok := appendKickerAdditionalCosts(additional, kicker, kickerOK, kickerPaid, kickerCount)
		if !ok {
			return nil
		}
		manaCost, ok := spellManaCostWithKicker(manaCostPtr(card.ManaCost), kicker, kickerOK, kickerPaid, kickerCount)
		if !ok {
			return nil
		}
		options = append(options, spellCostOption{
			index:           0,
			label:           "Normal cost",
			card:            card,
			manaCost:        manaCost,
			additionalCosts: additional,
			castPermission:  normalPermission,
			bargained:       bargained,
		})
	}
	for i, alternative := range alternatives {
		if alternative.Mechanic == cost.AlternativeMechanicWarp && sourceZone != zone.Hand {
			continue
		}
		permission := normalPermission
		switch {
		case isFlashbackAlternative(alternative):
			if !canCastWithFlashback {
				continue
			}
			permission = SpellCastPermissionFlashback
		case isEscapeAlternative(alternative):
			if !canCastWithEscape {
				continue
			}
			permission = SpellCastPermissionEscape
		case isHarmonizeAlternative(alternative):
			if sourceZone != zone.Graveyard || !alternative.ManaCost.Exists ||
				!slices.Contains(permissions, SpellCastPermissionHarmonize) {
				continue
			}
			permission = SpellCastPermissionHarmonize
		case isMayhemAlternative(alternative):
			if sourceZone != zone.Graveyard || !alternative.ManaCost.Exists ||
				!slices.Contains(permissions, SpellCastPermissionMayhem) {
				continue
			}
			permission = SpellCastPermissionMayhem
		case canCastWithSneak && alternative.Mechanic == cost.AlternativeMechanicSneak:
			permission = SpellCastPermissionSneak
		default:
			if !canCastNormally {
				continue
			}
		}
		if !alternativeCostConditionSatisfied(s, playerID, alternative) {
			continue
		}
		additional := append([]cost.Additional(nil), requiredAdditional...)
		additional = append(additional, alternative.AdditionalCosts...)
		additional, ok := appendKickerAdditionalCosts(additional, kicker, kickerOK, kickerPaid, kickerCount)
		if !ok {
			return nil
		}
		manaCost, ok := spellManaCostWithKicker(manaCostPtr(alternative.ManaCost), kicker, kickerOK, kickerPaid, kickerCount)
		if !ok {
			return nil
		}
		label := alternative.Label
		if label == "" {
			label = "Alternative cost"
		}
		options = append(options, spellCostOption{
			index:            i + 1,
			alternativeIndex: i + 1,
			label:            label,
			card:             card,
			manaCost:         manaCost,
			additionalCosts:  additional,
			castPermission:   permission,
			bargained:        bargained,
			sneak:            alternative.Mechanic == cost.AlternativeMechanicSneak,
		})
	}
	return options
}

func spellCostOptionsForRequest(s State, req SpellRequest) []spellCostOption {
	if req.PreparedCost != nil {
		option := req.PreparedCost.option
		option.spendSpell = s.SpellCharacteristics(req.PlayerID, req.CardID, option.card, req.Bestowed)
		return []spellCostOption{option}
	}
	options := spellCostOptionsForRequestWithoutModes(s, req)
	for i := range options {
		option := &options[i]
		if option.castPermission == SpellCastPermissionRetrace {
			// This is an additional cost even when a separate effect replaces
			// the base mana cost. It never applies to another zone permission.
			option.additionalCosts = append(slices.Clone(option.additionalCosts), cost.RetraceDiscardCost())
			if option.index == 0 && !req.Alternative.Exists {
				option.label = "Retrace"
			}
		}
	}
	if req.PayFlashSurcharge {
		if req.Card == nil || req.Card.FlashSurcharge <= 0 || req.FaceDown {
			return nil
		}
		surcharge := cost.Mana{cost.O(req.Card.FlashSurcharge)}
		options = slices.DeleteFunc(options, func(option spellCostOption) bool { return option.manaCost == nil })
		for i, option := range options {
			options[i] = applyChoiceBranch(option, cost.AdditionalChoiceOption{Mana: surcharge})
		}
	}
	options = applyAdditionalCostChoices(options, req.Card)
	options = applyBuybackCost(options, req.Card)
	addSpreeModeCosts(options, req.Card, req.ChosenModes)
	addEscalateModeCosts(options, req.Card, req.ChosenModes)
	addSpliceCosts(options, req.SpliceManaCosts)
	if req.Offspring {
		addOffspringCost(options, req.Card)
	}
	spendSpell := s.SpellCharacteristics(req.PlayerID, req.CardID, req.Card, req.Bestowed)
	if !req.FaceDown {
		options = applyConspireCost(options, req.Card, spendSpell)
	}
	if len(req.ReplicateCounts) != 0 || len(req.SquadCounts) != 0 {
		if req.Card == nil || req.FaceDown {
			return nil
		}
		if len(req.ReplicateCounts) != 0 {
			options = applyRepeatedManaCosts(options, req.Card.ReplicateCosts(), req.ReplicateCounts)
		}
		if len(req.SquadCounts) != 0 {
			options = applyRepeatedManaCosts(options, req.Card.SquadCosts(), req.SquadCounts)
		}
	}
	options = expandHarmonizeOptions(s, req.PlayerID, options)
	for i := range options {
		options[i].spendAs = req.SpendAnyMana
		options[i].spendSpell = spendSpell
		options[i].faceDown = req.FaceDown
	}
	return options
}

func isHarmonizeAlternative(alternative cost.Alternative) bool {
	return alternative.Mechanic == cost.AlternativeMechanicHarmonize
}

func isMayhemAlternative(alternative cost.Alternative) bool {
	return alternative.Mechanic == cost.AlternativeMechanicMayhem
}

// Repeated mana is an additional cost on each option, not an alternative to
// the base cost. An absent base remains unpayable; a free cast has a zero base.
func applyRepeatedManaCosts(options []spellCostOption, costs []cost.Mana, counts []int) []spellCostOption {
	if len(costs) != len(counts) {
		return nil
	}
	// Both payment of fixed symbols and creation of copies materialize one
	// entry per unit. Bound pathological proposals separately from sampling.
	const maxRepeatEntries = 1 << 16
	var extra cost.Mana
	generic, payments := 0, 0
	for i, count := range counts {
		if count < 0 || count > maxRepeatEntries-payments || len(costs[i]) == 0 {
			return nil
		}
		payments += count
		if count == 0 {
			continue
		}
		for _, symbol := range costs[i] {
			switch symbol.Kind {
			case cost.GenericSymbol:
				if symbol.Generic < 0 || symbol.Generic > (math.MaxInt-generic)/count {
					return nil
				}
				generic += symbol.Generic * count
			case cost.ColoredSymbol, cost.ColorlessSymbol:
				if count > maxRepeatEntries-len(extra) {
					return nil
				}
				for range count {
					extra = append(extra, symbol)
				}
			default:
				return nil
			}
		}
	}
	if generic > math.MaxInt-len(extra) {
		return nil
	}
	total := generic + len(extra)
	if generic > 0 {
		extra = append(extra, cost.O(generic))
	}
	if total > 0 {
		payable := options[:0]
		for _, option := range options {
			if option.manaCost == nil || (*option.manaCost).ManaValue() > math.MaxInt-total {
				continue
			}
			combined := slices.Concat(*option.manaCost, extra)
			option.manaCost = &combined
			payable = append(payable, option)
		}
		options = payable
	}
	return options
}

// Conspire's printed instances all offer the same cost and trigger. Present
// one option per payable count, with a separate two-creature payment per
// instance; equivalent subsets of instances need no separate announcements.
func applyConspireCost(options []spellCostOption, card, effective *game.CardDef) []spellCostOption {
	if card == nil || effective == nil || len(effective.Colors) == 0 {
		return options
	}
	instances := 0
	for _, ability := range card.StaticAbilities {
		for _, keyword := range ability.KeywordAbilities {
			if game.KeywordAbilityKind(keyword) == game.Conspire {
				instances++
			}
		}
	}
	if instances == 0 {
		return options
	}
	tap := cost.Additional{Kind: cost.AdditionalTapPermanents, Amount: 2,
		MatchPermanentType: true, PermanentType: types.Creature}
	copy(tap.ColorsAny[:], effective.Colors)
	expanded := make([]spellCostOption, 0, len(options)*(instances+1))
	for _, option := range options {
		expanded = append(expanded, option)
		for range instances {
			option = applyChoiceBranch(option, cost.AdditionalChoiceOption{
				Label: "Conspire", Costs: []cost.Additional{tap},
			})
			option.conspirePaid++
			expanded = append(expanded, option)
		}
	}
	for i := range expanded {
		expanded[i].index = i
	}
	return expanded
}

func applyBuybackCost(options []spellCostOption, card *game.CardDef) []spellCostOption {
	if card == nil {
		return options
	}
	buyback, ok := card.BuybackKeyword()
	if !ok {
		if card.HasKeyword(game.Buyback) {
			return nil
		}
		return options
	}
	if card.IsPermanent() || !card.HasType(types.Instant) && !card.HasType(types.Sorcery) {
		return nil
	}
	expanded := make([]spellCostOption, 0, len(options)*2)
	for _, option := range options {
		expanded = append(expanded, option)
		if option.manaCost == nil {
			continue
		}
		paid := applyChoiceBranch(option, cost.AdditionalChoiceOption{
			Label: "Buyback", Mana: buyback.Cost,
		})
		additional, ok := appendIndependentAdditionalCosts(slices.Clone(paid.additionalCosts), buyback.AdditionalCosts)
		if !ok {
			continue
		}
		paid.additionalCosts = additional
		paid.buybackPaid = true
		expanded = append(expanded, paid)
	}
	for i := range expanded {
		expanded[i].index = i
	}
	return expanded
}

// applyAdditionalCostChoices expands each cost option across the cartesian
// product of the card's printed additional-cost choices ("As an additional cost
// to cast this spell, pay 5 life or pay {2}." — Redirect Lightning). Each chosen
// branch contributes its additive mana to the option's mana cost (it never
// replaces the printed cost, so a later tax or reduction on the printed cost
// still applies to every branch) and its non-mana costs to the option's
// additional costs. The expanded options are re-indexed sequentially so the
// caster's branch selection is a stable option index preserved through payment.
// A card with no additional-cost choices is returned unchanged, so every other
// spell keeps its existing option indices.
func applyAdditionalCostChoices(options []spellCostOption, card *game.CardDef) []spellCostOption {
	if card == nil || len(card.AdditionalCostChoices) == 0 {
		return options
	}
	expanded := options
	for _, choice := range card.AdditionalCostChoices {
		if len(choice.Options) == 0 {
			continue
		}
		next := make([]spellCostOption, 0, len(expanded)*len(choice.Options))
		for _, option := range expanded {
			for _, branch := range choice.Options {
				next = append(next, applyChoiceBranch(option, branch))
			}
		}
		expanded = next
	}
	for i := range expanded {
		expanded[i].index = i
	}
	return expanded
}

// applyChoiceBranch folds one additional-cost choice branch onto a cost option:
// the branch's mana is appended to the option's mana cost and its non-mana costs
// are appended to the option's additional costs. The branch's mana is additional
// to, never a replacement of, the option's existing mana cost.
func applyChoiceBranch(option spellCostOption, branch cost.AdditionalChoiceOption) spellCostOption {
	if len(branch.Mana) > 0 {
		combined := cost.Mana{}
		if option.manaCost != nil {
			combined = append(combined, (*option.manaCost)...)
		}
		combined = append(combined, branch.Mana...)
		option.manaCost = &combined
	}
	if len(branch.Costs) > 0 {
		option.additionalCosts = append(append([]cost.Additional(nil), option.additionalCosts...), branch.Costs...)
	}
	if branch.Label != "" {
		if option.label == "" || option.label == "Normal cost" {
			option.label = branch.Label
		} else {
			option.label += " + " + branch.Label
		}
	}
	return option
}

// addOffspringCost adds the spell's Offspring additional mana cost (CR 702.171a)
// to every payable cost option when the offspring cast branch is chosen, so the
// caster pays the base cost plus the offspring cost. A card without the Offspring
// keyword adds nothing.
func addOffspringCost(options []spellCostOption, card *game.CardDef) {
	offspring, ok := spellOffspring(card)
	if !ok || len(offspring.Cost) == 0 {
		return
	}
	for i := range options {
		combined := cost.Mana{}
		if options[i].manaCost != nil {
			combined = append(combined, (*options[i].manaCost)...)
		}
		combined = append(combined, offspring.Cost...)
		options[i].manaCost = &combined
	}
}

// addSpliceCosts adds the mana splice cost of each card spliced onto an Arcane
// spell (CR 702.47) to every payable cost option, so the controller pays the
// host spell's cost plus each splice cost as an additional cost. A spell with no
// splices adds nothing.
func addSpliceCosts(options []spellCostOption, spliceManaCosts []cost.Mana) {
	var extra cost.Mana
	for _, spliceCost := range spliceManaCosts {
		extra = append(extra, spliceCost...)
	}
	if len(extra) == 0 {
		return
	}
	for i := range options {
		combined := cost.Mana{}
		if options[i].manaCost != nil {
			combined = append(combined, (*options[i].manaCost)...)
		}
		combined = append(combined, extra...)
		options[i].manaCost = &combined
	}
}

func spellCostOptionsForRequestWithoutModes(s State, req SpellRequest) []spellCostOption {
	if req.KickerCount < 0 {
		return nil
	}
	if !req.Alternative.Exists {
		var granted []cost.Alternative
		if req.SourceZone == zone.Graveyard {
			granted = s.GraveyardCastGrantedAlternatives(req.PlayerID, req.CardID, req.Card)
		}
		options := spellCostOptionsForZoneAndKicker(s, req.PlayerID, req.Card, req.SourceZone, req.KickerPaid, req.KickerCount, req.Bargained, req.CastPermissions, granted...)
		options = appendStaticAlternativeOptions(s, req, options)
		// CR 118.6a: the normal branch authorizes granted alternatives, but
		// neither kicker nor any later increase can make an absent cost payable.
		if len(options) > 0 && options[0].index == 0 && !req.Card.ManaCost.Exists {
			options = options[1:]
		}
		return slices.DeleteFunc(options, func(option spellCostOption) bool {
			return !req.Sneak.allows(option.sneak)
		})
	}
	if req.Card == nil {
		return nil
	}
	permissions := req.CastPermissions
	if len(permissions) == 0 {
		permissions = []SpellCastPermission{SpellCastPermissionDefault}
		if req.SourceZone == zone.Graveyard &&
			slices.ContainsFunc(req.Card.AlternativeCosts, isFlashbackAlternative) {
			permissions[0] = SpellCastPermissionFlashback
		}
	}
	castPermission, ok := firstNormalPermission(permissions)
	if !ok {
		return nil
	}
	alternative := req.Alternative.Val
	if isHarmonizeAlternative(alternative) || isMayhemAlternative(alternative) {
		return nil // These alternatives must use the card's own graveyard route.
	}
	sneak := alternative.Mechanic == cost.AlternativeMechanicSneak
	if !alternativeCostConditionSatisfied(s, req.PlayerID, alternative) || !req.Sneak.allows(sneak) {
		return nil
	}
	kicker, kickerOK := spellKicker(req.Card)
	additional := append([]cost.Additional(nil), req.Card.AdditionalCosts...)
	additional = append(additional, alternative.AdditionalCosts...)
	additional, ok = appendKickerAdditionalCosts(additional, kicker, kickerOK, req.KickerPaid, req.KickerCount)
	if !ok {
		return nil
	}
	manaCost, ok := spellManaCostWithKicker(manaCostPtr(alternative.ManaCost), kicker, kickerOK, req.KickerPaid, req.KickerCount)
	if !ok {
		return nil
	}
	if req.Bargained {
		additional = append(additional, BargainSacrificeCost())
	}
	label := alternative.Label
	if label == "" {
		label = "Alternative cost"
	}
	return []spellCostOption{{
		index:           0,
		label:           label,
		card:            req.Card,
		manaCost:        manaCost,
		additionalCosts: additional,
		castPermission:  castPermission,
		bargained:       req.Bargained,
		sneak:           sneak,
	}}
}

func appendStaticAlternativeOptions(s State, req SpellRequest, options []spellCostOption) []spellCostOption {
	// The grant replaces only the base mana cost. A normal branch must be
	// authorized, even if its cost is unpayable. In particular, flashback-
	// only permissions cannot be used separately from the flashback cost.
	if len(options) == 0 || options[0].index != 0 ||
		(req.XValue != 0 && costHasVariableMana(manaCostPtr(req.Card.ManaCost))) {
		// CR 107.3b: replacing a printed {X} with a fixed cost forces X=0.
		return options
	}
	normal := options[0]
	prices := s.StaticSpellAlternativeManaCosts(req.PlayerID)
	if len(prices) == 0 {
		return options
	}
	kicker, kickerOK := spellKicker(req.Card)
	for _, price := range prices {
		total, ok := spellManaCostWithKicker(&price, kicker, kickerOK, req.KickerPaid, req.KickerCount)
		if !ok {
			continue
		}
		option := normal
		option.index = options[len(options)-1].index + 1
		option.grantedAlternative = price
		option.label = "Granted alternative cost"
		option.manaCost = total
		options = append(options, option)
	}
	return options
}

// addSpreeModeCosts adds the additional mana cost of each chosen Spree mode
// (CR 702.171) to every payable cost option. Spree modes carry their own mana
// cost; the controller pays the base cost plus each chosen mode's cost.
func addSpreeModeCosts(options []spellCostOption, card *game.CardDef, chosenModes []int) {
	extra := spreeModeManaCost(card, chosenModes)
	if len(extra) == 0 {
		return
	}
	for i := range options {
		combined := cost.Mana{}
		if options[i].manaCost != nil {
			combined = append(combined, (*options[i].manaCost)...)
		}
		combined = append(combined, extra...)
		options[i].manaCost = &combined
	}
}

// spreeModeManaCost sums the additional mana costs of the chosen modes of a
// Spree spell. Modes without a cost contribute nothing.
func spreeModeManaCost(card *game.CardDef, chosenModes []int) cost.Mana {
	if card == nil || !card.SpellAbility.Exists {
		return nil
	}
	modes := card.SpellAbility.Val.Modes
	var total cost.Mana
	for _, index := range chosenModes {
		if index < 0 || index >= len(modes) {
			continue
		}
		if mode := modes[index]; mode.Cost.Exists {
			total = append(total, mode.Cost.Val...)
		}
	}
	return total
}

// addEscalateModeCosts adds the escalate cost of an Escalate spell (CR 702.121)
// to every payable cost option. The controller pays the spell's base cost plus
// the escalate cost once for each chosen mode beyond the first.
func addEscalateModeCosts(options []spellCostOption, card *game.CardDef, chosenModes []int) {
	extra := escalateModeManaCost(card, chosenModes)
	if len(extra) == 0 {
		return
	}
	for i := range options {
		combined := cost.Mana{}
		if options[i].manaCost != nil {
			combined = append(combined, (*options[i].manaCost)...)
		}
		combined = append(combined, extra...)
		options[i].manaCost = &combined
	}
}

// escalateModeManaCost returns the escalate cost repeated once for each chosen
// mode beyond the first. A spell with no escalate cost, or with one or fewer
// chosen modes, adds nothing.
func escalateModeManaCost(card *game.CardDef, chosenModes []int) cost.Mana {
	if card == nil || !card.SpellAbility.Exists {
		return nil
	}
	escalate := card.SpellAbility.Val.EscalateCost
	if !escalate.Exists || len(chosenModes) <= 1 {
		return nil
	}
	var total cost.Mana
	for range chosenModes[1:] {
		total = append(total, escalate.Val...)
	}
	return total
}

// firstNormalPermission returns the first permission that authorizes the
// spell's ordinary mana cost or an independently available alternative cost.
// Retrace does not replace that mana cost.
func firstNormalPermission(permissions []SpellCastPermission) (SpellCastPermission, bool) {
	for _, permission := range permissions {
		switch permission {
		case SpellCastPermissionFlashback, SpellCastPermissionEscape, SpellCastPermissionSneak,
			SpellCastPermissionHarmonize, SpellCastPermissionMayhem:
		default:
			return permission, true
		}
	}
	return SpellCastPermissionDefault, false
}

func alternativeCostConditionSatisfied(s State, playerID game.PlayerID, alternative cost.Alternative) bool {
	if !alternativePredicateSatisfied(s, playerID, alternative.PrimaryCondition()) {
		return false
	}
	for _, predicate := range alternative.Conditions {
		if !alternativePredicateSatisfied(s, playerID, predicate) {
			return false
		}
	}
	return true
}

func alternativePredicateSatisfied(s State, playerID game.PlayerID, predicate cost.AlternativePredicate) bool {
	switch predicate.Kind {
	case cost.AlternativeConditionNone:
		return true
	case cost.AlternativeConditionControlsCommander:
		for _, permanent := range s.Battlefield() {
			if permanent != nil && !permanent.PhasedOut &&
				s.EffectiveController(permanent) == playerID &&
				s.IsCommanderPermanent(permanent) {
				return true
			}
		}
		return false
	case cost.AlternativeConditionControlsPermanentSubtype, cost.AlternativeConditionOpponentControlsPermanentSubtype:
		requireOwn := predicate.Kind == cost.AlternativeConditionControlsPermanentSubtype
		for _, permanent := range s.Battlefield() {
			if permanent != nil && !permanent.PhasedOut &&
				(s.EffectiveController(permanent) == playerID) == requireOwn &&
				s.PermanentHasSubtype(permanent, predicate.Subtype) {
				return true
			}
		}
		return false
	case cost.AlternativeConditionNotYourTurn:
		return s.ActivePlayer() != playerID
	case cost.AlternativeConditionYourTurn:
		return s.ActivePlayer() == playerID
	case cost.AlternativeConditionOpponentLostLifeThisTurn:
		return s.OpponentLostLifeThisTurn(playerID)
	case cost.AlternativeConditionOpponentGainedLifeThisTurn:
		return s.OpponentGainedLifeThisTurn(playerID)
	case cost.AlternativeConditionCreaturesAttacking:
		count := s.AttackingCreatureCount()
		if predicate.Exactly {
			return count == predicate.Count
		}
		return count >= predicate.Count
	case cost.AlternativeConditionPermanentsOnBattlefield:
		selection := game.Selection{RequiredTypesAny: []types.Card{predicate.PermanentType}}
		count := 0
		for _, permanent := range s.Battlefield() {
			if permanent != nil && !permanent.PhasedOut &&
				s.PermanentMatchesSelection(permanent, selection) {
				count++
			}
		}
		if predicate.Exactly {
			return count == predicate.Count
		}
		return count >= predicate.Count
	case cost.AlternativeConditionOpponentCastSpellsThisTurn:
		return s.OpponentCastSpellsThisTurn(playerID, predicate.Count)
	case cost.AlternativeConditionYourTeamCastSpellThisTurn:
		return s.YourTeamCastSpellThisTurn(playerID)
	case cost.AlternativeConditionFreerunning:
		return s.FreerunningAvailable(playerID)
	default:
		return false
	}
}

func isFlashbackAlternative(alternative cost.Alternative) bool {
	return alternative.Mechanic == cost.AlternativeMechanicFlashback
}

// jumpStartAlternativeCost builds the Flashback-style alternative cost a
// Jump-start card (CR 702.134) offers from the graveyard: pay the card's printed
// mana cost and discard a card. It reuses the Flashback label so the graveyard
// cast carries the Flashback permission and is exiled on resolution, and adds
// the discard-a-card additional cost that distinguishes Jump-start.
func jumpStartAlternativeCost(card *game.CardDef) cost.Alternative {
	return cost.Alternative{
		Label:    flashbackAlternativeLabel,
		ManaCost: opt.Val(slices.Clone(card.ManaCost.Val)),
		Mechanic: cost.AlternativeMechanicFlashback,
		AdditionalCosts: []cost.Additional{{
			Kind:   cost.AdditionalDiscard,
			Amount: 1,
			Text:   "Discard a card",
		}},
	}
}

func isEscapeAlternative(alternative cost.Alternative) bool {
	return alternative.Mechanic == cost.AlternativeMechanicEscape
}

func spellManaCostWithKicker(base *cost.Mana, kicker game.KickerKeyword, kickerOK, kickerPaid bool, kickerCount int) (*cost.Mana, bool) {
	if !kickerPaid || !kickerOK {
		return base, true
	}
	times := max(kickerCount, 1)
	combined := cost.Mana{}
	if base != nil {
		combined = append(combined, (*base)...)
	}
	if !slices.ContainsFunc(kicker.Cost, func(symbol cost.Symbol) bool { return symbol.Kind != cost.GenericSymbol }) {
		generic := 0
		maximum := int(^uint(0) >> 1)
		for _, symbol := range kicker.Cost {
			if symbol.Generic < 0 || symbol.Generic > maximum-generic {
				return nil, false
			}
			generic += symbol.Generic
		}
		if generic > 0 {
			if times > maximum/generic {
				return nil, false
			}
			combined = append(combined, cost.O(generic*times))
		}
		return &combined, true
	}
	for range times {
		combined = append(combined, kicker.Cost...)
	}
	return &combined, true
}

func appendKickerAdditionalCosts(
	additional []cost.Additional,
	kicker game.KickerKeyword,
	kickerOK bool,
	kickerPaid bool,
	kickerCount int,
) ([]cost.Additional, bool) {
	if !kickerOK || !kickerPaid || len(kicker.AdditionalCosts) == 0 {
		return additional, true
	}
	if kickerCount <= 0 {
		kickerCount = 1
	}
	for range kickerCount {
		var ok bool
		additional, ok = appendIndependentAdditionalCosts(additional, kicker.AdditionalCosts)
		if !ok {
			return nil, false
		}
	}
	return additional, true
}

func appendIndependentAdditionalCosts(dst, src []cost.Additional) ([]cost.Additional, bool) {
	nextGroup := uint8(0)
	for _, additional := range dst {
		nextGroup = max(nextGroup, additional.ChoiceGroup)
	}
	var remapped [256]uint8
	for _, additional := range src {
		if additional.ChoiceGroup != 0 {
			group := remapped[additional.ChoiceGroup]
			if group == 0 {
				if nextGroup == ^uint8(0) {
					return nil, false
				}
				nextGroup++
				group = nextGroup
				remapped[additional.ChoiceGroup] = group
			}
			additional.ChoiceGroup = group
		}
		dst = append(dst, additional)
	}
	return dst, true
}

func spellKicker(card *game.CardDef) (game.KickerKeyword, bool) {
	if card == nil {
		return game.KickerKeyword{}, false
	}
	return card.KickerKeyword()
}

func spellOffspring(card *game.CardDef) (game.OffspringKeyword, bool) {
	if card == nil {
		return game.OffspringKeyword{}, false
	}
	return card.OffspringKeyword()
}

// BargainSacrificeCost is the fixed optional additional cost the Bargain keyword
// grants (CR 702.166a): "sacrifice an artifact, enchantment, or token." It is
// added to a spell's costs only on the bargained cast branch, where paying it is
// mandatory; the union of eligible sacrifices is expanded by the payment
// planner's SelectionForAdditionalCost.
func BargainSacrificeCost() cost.Additional {
	return cost.Additional{
		Kind:                            cost.AdditionalSacrifice,
		Amount:                          1,
		MatchArtifactEnchantmentOrToken: true,
		Text:                            "Sacrifice an artifact, enchantment, or token",
	}
}

// payableSpellOptionsFromState returns all spell cost options that can currently be paid.
func payableSpellOptionsFromState(s State, req SpellRequest) []SpellOptionSummary {
	var result []SpellOptionSummary
	for _, option := range spellCostOptionsForRequest(s, req) {
		if _, ok := buildSpellCostPlanForOption(s, req.PlayerID, req.CardID, req.SourceZone, option, req.XValue, req.Targets, req.Bestowed, nil); ok {
			result = append(result, option.summary())
		}
	}
	return result
}
