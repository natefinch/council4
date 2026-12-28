package rules

import (
	"cmp"
	"fmt"
	"maps"
	"slices"

	"github.com/natefinch/council4/mtg/game"
	"github.com/natefinch/council4/mtg/game/counter"
	"github.com/natefinch/council4/mtg/game/id"
	"github.com/natefinch/council4/mtg/game/types"
	"github.com/natefinch/council4/opt"
)

type pendingDamage struct {
	event            damageEvent
	origin           int // input assignment index; -1 for new damage dealt by a replacement
	applied          map[id.ID]bool
	shields          map[int]bool
	redirected       bool
	coalesceRedirect bool
}

type damagePreventionConsequence struct {
	permanent        *game.Permanent
	remove           opt.V[counter.Kind]
	add              int
	controller       game.PlayerID
	riders           preventedDamageRiders
	lifeGainPrepared bool
}

type damagePreventionCounterPlacement struct {
	shield     int // index before shield compaction
	permanent  *game.Permanent
	controller game.PlayerID
	amount     int
}

type damageBatch struct {
	game              *game.Game
	members           []pendingDamage
	usedCounters      map[id.ID]bool
	after             []damagePreventionConsequence
	counterPlacements []damagePreventionCounterPlacement
	// spentOneShots are used up when the batch's modifications end, not between
	// assignments to different recipients.
	spentOneShots []int
	// simultaneousID groups the batch's damage events; a redirection that adds
	// a damage event to the batch allocates one when the batch had none.
	simultaneousID id.ID
}

type damageModifierKind uint8

const (
	damageProtection damageModifierKind = iota
	damageShield
	damageShieldCounter
	damageRedirection
	damageReplacement
)

type damageModifier struct {
	kind        damageModifierKind
	member      int
	shield      int
	replacement game.ReplacementEffect
	label       string
}

func prepareDamageBatch(g *game.Game, events []damageEvent, simultaneousID id.ID) *damageBatch {
	batch := &damageBatch{
		game:           g,
		usedCounters:   make(map[id.ID]bool),
		simultaneousID: simultaneousID,
	}
	for origin, event := range events {
		event.amount = max(0, event.amount)
		event.simultaneousID = simultaneousID
		batch.members = append(batch.members, pendingDamage{
			event: event, origin: origin, applied: make(map[id.ID]bool), shields: make(map[int]bool),
		})
	}
	for {
		modifiers := batch.modifiers()
		if len(modifiers) == 0 {
			break
		}
		chooser := replacementDecisionPlayer(g, batch.members[modifiers[0].member].event)
		// CR 616.1: simultaneous affected players make their choices in APNAP.
		for _, player := range triggerAPNAPPlayers(g) {
			index := slices.IndexFunc(modifiers, func(modifier damageModifier) bool {
				return replacementDecisionPlayer(g, batch.members[modifier.member].event) == player
			})
			if index >= 0 {
				chooser = player
				break
			}
		}
		var choices []damageModifier
		var labels []string
		for _, modifier := range modifiers {
			if replacementDecisionPlayer(g, batch.members[modifier.member].event) == chooser {
				choices = append(choices, modifier)
				label := modifier.label
				if len(batch.members) > 1 {
					event := batch.members[modifier.member].event
					if event.permanent != nil {
						label += fmt.Sprintf(" to %s [%d]", permanentEffectiveName(g, event.permanent), event.permanent.ObjectID)
					} else {
						label += fmt.Sprintf(" to player %d", event.player)
					}
					if modifier.kind == damageReplacement || modifier.kind == damageProtection {
						label += fmt.Sprintf(" from %s [%d]", damageEventSourceName(g, &game.Event{
							SourceID: event.sourceID, SourceObjectID: event.sourceObjectID,
						}), event.sourceObjectID)
					}
				}
				labels = append(labels, label)
			}
		}
		chosen := 0
		if len(choices) > 1 {
			chosen = chooseReplacementDecision(g, chooser, labels).Selected[0]
		}
		batch.apply(choices[chosen])
	}
	for _, index := range batch.spentOneShots {
		if riders, ok := takePreventedDamageRiders(&g.PreventionShields[index]); ok {
			batch.after = append(batch.after, damagePreventionConsequence{riders: riders})
		}
		exhaustOneShotShield(&g.PreventionShields[index])
	}
	g.PreventionShields = compactPreventionShields(g.PreventionShields)
	return batch
}

func (batch *damageBatch) modifiers() []damageModifier {
	var result []damageModifier
	for index := range batch.members {
		member := &batch.members[index]
		event := member.event
		if event.amount <= 0 {
			continue
		}
		preventable := !damageEventCantBePrevented(batch.game, event)
		redirectable := !damageEventRecipientLocked(batch.game, event)
		if preventable && damageEventProtected(batch.game, event) {
			result = append(result, damageModifier{kind: damageProtection, member: index, label: "protection"})
		}
		// Unpreventable damage can still be redirected (CR 615.12, 614.9)
		// unless the damage to its recipient also can't be redirected.
		for _, shield := range applicablePreventionShieldIndices(batch.game, event) {
			if member.shields[shield] {
				continue
			}
			effect := batch.game.PreventionShields[shield]
			if effect.Redirect != game.DamageRedirectNone {
				if redirectable || effect.Redirect == game.DamageRedirectAlsoToDamageSourceController {
					label := "damage redirection"
					if !effect.All {
						destination, _ := permanentByObjectID(batch.game, effect.RedirectPermanentID)
						label = fmt.Sprintf("redirect up to %d damage into %s [%d]", effect.Amount,
							permanentEffectiveName(batch.game, destination), destination.ObjectID)
					}
					result = append(result, damageModifier{kind: damageShield, member: index, shield: shield, label: label})
				}
			} else if preventable {
				result = append(result, damageModifier{kind: damageShield, member: index, shield: shield, label: "prevention shield"})
			}
		}
		if event.permanent != nil && event.permanent.Counters.Get(counter.Shield) > 0 &&
			!batch.usedCounters[event.permanent.ObjectID] {
			result = append(result, damageModifier{kind: damageShieldCounter, member: index, label: "shield counter"})
		}
		if event.permanent == nil && redirectable {
			if _, ok := playerDamageRedirectPermanent(batch.game, event.player); ok {
				result = append(result, damageModifier{kind: damageRedirection, member: index, label: "damage redirection"})
			}
		}
		// Unpreventable damage still invokes prevention's additional effects
		// (CR 615.12), but never consumes a finite prevention shield.
		for _, replacement := range matchingDamageReplacementEffects(batch.game, event, member.applied, true) {
			result = append(result, damageModifier{
				kind: damageReplacement, member: index, replacement: replacement,
				label: replacementEffectLabels([]game.ReplacementEffect{replacement})[0],
			})
		}
	}
	var unique []damageModifier
	for _, candidate := range result {
		duplicate := slices.ContainsFunc(unique, func(other damageModifier) bool {
			if candidate.kind != other.kind {
				return false
			}
			switch candidate.kind {
			case damageShieldCounter, damageRedirection:
				return sameDamageRecipient(batch.members[candidate.member].event, batch.members[other.member].event)
			case damageShield:
				return candidate.shield == other.shield &&
					sameDamageRecipient(batch.members[candidate.member].event, batch.members[other.member].event)
			case damageReplacement:
				return candidate.replacement.DamagePreventAll && candidate.replacement.ID == other.replacement.ID &&
					sameDamageRecipient(batch.members[candidate.member].event, batch.members[other.member].event)
			default:
				return candidate.member == other.member
			}
		})
		if !duplicate {
			unique = append(unique, candidate)
		}
	}
	return unique
}

func (batch *damageBatch) prevent(index, amount int) int {
	event := &batch.members[index].event
	if damageEventCantBePrevented(batch.game, *event) {
		return 0
	}
	amount = min(event.amount, amount)
	if amount > 0 {
		emitDamagePreventedEvent(batch.game, *event, amount)
		event.amount -= amount
	}
	return amount
}

func sameDamageRecipient(first, second damageEvent) bool {
	if first.permanent != nil || second.permanent != nil {
		return first.permanent != nil && second.permanent != nil &&
			first.permanent.ObjectID == second.permanent.ObjectID
	}
	return first.player == second.player
}

func (batch *damageBatch) apply(modifier damageModifier) {
	member := &batch.members[modifier.member]
	switch modifier.kind {
	case damageProtection:
		batch.prevent(modifier.member, member.event.amount)
	case damageShieldCounter:
		permanent := member.event.permanent
		batch.usedCounters[permanent.ObjectID] = true
		for index := range batch.members {
			if sameDamageRecipient(member.event, batch.members[index].event) {
				batch.prevent(index, batch.members[index].event.amount)
			}
		}
		batch.after = append(batch.after, damagePreventionConsequence{permanent: permanent, remove: opt.Val(counter.Shield)})
	case damageShield:
		batch.applyShield(modifier)
	case damageRedirection:
		permanent, ok := playerDamageRedirectPermanent(batch.game, member.event.player)
		if !ok {
			panic("applicable damage redirection disappeared")
		}
		player := member.event.player
		for index := range batch.members {
			other := &batch.members[index]
			if other.event.amount > 0 && other.event.permanent == nil && other.event.player == player &&
				!damageEventRecipientLocked(batch.game, other.event) {
				other.event.permanent = permanent
				other.event.player = 0
				other.redirected = true
				other.coalesceRedirect = true
			}
		}
	case damageReplacement:
		replacement := modifier.replacement
		if replacement.DamagePreventAll {
			prevented := 0
			recipient := member.event
			for index := range batch.members {
				other := &batch.members[index]
				if !sameDamageRecipient(recipient, other.event) {
					continue
				}
				matches := matchingDamageReplacementEffects(batch.game, other.event, other.applied, true)
				if !slices.ContainsFunc(matches, func(effect game.ReplacementEffect) bool { return effect.ID == replacement.ID }) {
					continue
				}
				other.applied[replacement.ID] = true
				prevented += batch.prevent(index, other.event.amount)
			}
			if recipient.permanent != nil {
				if replacement.DamagePreventedBecomesPlusOneCounters && prevented > 0 {
					batch.after = append(batch.after, damagePreventionConsequence{
						permanent: recipient.permanent, add: prevented, controller: replacement.Controller,
					})
				}
				if replacement.DamagePreventedRemovesPlusOneCounter {
					batch.after = append(batch.after, damagePreventionConsequence{
						permanent: recipient.permanent, remove: opt.Val(counter.PlusOnePlusOne),
					})
				}
			}
			return
		}
		member.applied[replacement.ID] = true
		if replacement.DamagePreventAmount > 0 {
			batch.prevent(modifier.member, replacement.DamagePreventAmount)
		} else {
			member.event.amount = damageReplacementAmount(replacement, member.event.amount)
		}
	default:
		panic("unknown damage modifier")
	}
}

func (batch *damageBatch) applyShield(modifier damageModifier) {
	shield := &batch.game.PreventionShields[modifier.shield]
	if shield.Redirect != game.DamageRedirectNone {
		if shield.All {
			batch.applyRedirectShield(modifier)
		} else {
			batch.applyFiniteRedirectShield(modifier)
		}
		return
	}
	var indices []int
	total := 0
	recipient := batch.members[modifier.member].event
	for index, member := range batch.members {
		if member.event.amount > 0 && sameDamageRecipient(recipient, member.event) && preventionShieldApplies(batch.game, *shield, member.event) &&
			!damageEventCantBePrevented(batch.game, member.event) &&
			preventionShieldSourceMatches(batch.game, shield, member.event) {
			indices = append(indices, index)
			total += member.event.amount
		}
	}
	prevented := make([]int, len(indices))
	switch {
	case shield.HalfRoundedDown:
		remaining := total / 2
		for position, index := range indices {
			prevented[position] = min(remaining, batch.members[index].event.amount)
			remaining -= prevented[position]
			batch.members[index].shields[modifier.shield] = true
		}
	case shield.All:
		for position, index := range indices {
			prevented[position] = batch.members[index].event.amount
			batch.members[index].shields[modifier.shield] = true
		}
	default:
		spent := min(total, shield.Amount)
		shield.Amount -= spent
		batch.allocateShieldAmount(indices, prevented, spent, replacementDecisionPlayer(batch.game, recipient),
			"Choose which source's damage to prevent next.")
	}
	total = 0
	for position, index := range indices {
		event := batch.members[index].event
		amount := batch.prevent(index, prevented[position])
		total += amount
		shield.Prevented += amount
		// A rider's condition on the prevented source is checked as the damage
		// is prevented; its effect waits until the damage event ends (CR 615.5).
		if amount > 0 && shield.OneShot && len(shield.PreventedRiders) > 0 && (len(shield.RiderSourceColors) == 0 ||
			preventionSourceCharacteristicsMatch(damageSourceColors(batch.game, event), nil, shield.RiderSourceColors, nil)) {
			shield.RiderAmount += amount
			shield.RiderSourceObjectID = event.sourceObjectID
			shield.RiderPlayer = event.controller
		}
	}
	if total > 0 && slices.Contains(shield.PreventedRiders, game.PreventedDamageRiderRecipientGetsPlusOneCounters) {
		// Other replacements may redirect more damage to the same recipient
		// later in this batch. Use one counter placement per shield and event.
		position := slices.IndexFunc(batch.counterPlacements, func(placement damagePreventionCounterPlacement) bool {
			return placement.shield == modifier.shield
		})
		if position < 0 {
			batch.counterPlacements = append(batch.counterPlacements, damagePreventionCounterPlacement{
				shield: modifier.shield, permanent: recipient.permanent, controller: shield.Controller, amount: total,
			})
		} else {
			batch.counterPlacements[position].amount += total
		}
	}
	// A one-shot shield is used up by the damage event it prevents, after all
	// of the chosen source's simultaneous in-scope damage has been prevented;
	// one that prevents nothing, including half that rounds down to nothing,
	// remains (CR 609.7b).
	if shield.OneShot && total > 0 && !slices.Contains(batch.spentOneShots, modifier.shield) {
		batch.spentOneShots = append(batch.spentOneShots, modifier.shield)
	}
}

// allocateShieldAmount assigns one point at a time when the controller has
// a choice, without assigning more than any source would deal.
func (batch *damageBatch) allocateShieldAmount(indices, shares []int, remaining int, chooser game.PlayerID, prompt string) {
	for remaining > 0 {
		var options []game.ChoiceOption
		for position, index := range indices {
			event := batch.members[index].event
			if shares[position] < event.amount {
				options = append(options, damageSourceOption(batch.game, event, position))
			}
		}
		position := batch.chooseShieldSource(chooser, options, prompt)
		amount := 1
		if _, choicesAvailable := replacementChoiceContextFor(batch.game); !choicesAvailable || len(options) == 1 {
			amount = min(remaining, batch.members[indices[position]].event.amount-shares[position])
		}
		shares[position] += amount
		remaining -= amount
	}
}

func (batch *damageBatch) applyFiniteRedirectShield(modifier damageModifier) {
	g := batch.game
	shield := &g.PreventionShields[modifier.shield]
	recipient := batch.members[modifier.member].event
	destination, ok := permanentByObjectID(g, shield.RedirectPermanentID)
	if !ok {
		panic("applicable damage redirection destination disappeared")
	}
	var indices []int
	total := 0
	for index, member := range batch.members {
		if member.event.amount > 0 && !member.shields[modifier.shield] &&
			sameDamageRecipient(recipient, member.event) && !damageEventRecipientLocked(g, member.event) {
			indices = append(indices, index)
			total += member.event.amount
		}
	}
	spent := min(total, shield.Amount)
	shares := make([]int, len(indices))
	batch.allocateShieldAmount(indices, shares, spent, replacementDecisionPlayer(g, recipient),
		"Choose which source's damage to redirect next.")
	shield.Amount -= spent
	for position, index := range indices {
		amount := shares[position]
		if amount == 0 {
			continue
		}
		member := &batch.members[index]
		member.shields[modifier.shield] = true
		if member.event.permanent == destination {
			// Self-redirection uses the shield without splitting the damage.
			continue
		}
		if amount == member.event.amount {
			member.event.permanent = destination
			member.redirected = true
			member.coalesceRedirect = true
			continue
		}
		batch.ensureSimultaneousID()
		// Both portions inherit prior replacements, but later changes to one
		// must not affect the other's eligibility (CR 614.5, 616.2).
		redirected := *member
		redirected.event.permanent = destination
		redirected.event.amount = amount
		redirected.redirected = true
		redirected.coalesceRedirect = true
		redirected.applied = maps.Clone(member.applied)
		redirected.shields = maps.Clone(member.shields)
		member.event.amount -= amount
		batch.members = append(batch.members, redirected)
	}
}

// applyRedirectShield applies a one-shot redirection shield to all of its chosen
// source's damage to the modifier's recipient in this batch (CR 614.9). Each
// redirected damage event keeps its source, so it is still combat damage when
// it was, and remains subject to replacement and prevention effects that apply
// to its new recipient (CR 616.2), but never to this shield again (CR 614.5).
func (batch *damageBatch) applyRedirectShield(modifier damageModifier) {
	g := batch.game
	shield := &g.PreventionShields[modifier.shield]
	recipient := batch.members[modifier.member].event
	var indices []int
	for index, member := range batch.members {
		if member.event.amount > 0 && !member.shields[modifier.shield] && sameDamageRecipient(recipient, member.event) &&
			preventionShieldApplies(g, *shield, member.event) && preventionShieldSourceMatches(g, shield, member.event) &&
			(shield.Redirect == game.DamageRedirectAlsoToDamageSourceController || !damageEventRecipientLocked(g, member.event)) {
			indices = append(indices, index)
		}
	}
	for _, index := range indices {
		member := &batch.members[index]
		member.shields[modifier.shield] = true
		switch shield.Redirect {
		case game.DamageRedirectToController:
			member.event.permanent, member.event.player = nil, shield.RedirectPlayer
		case game.DamageRedirectToDamageSourceController:
			member.event.permanent, member.event.player = nil, member.event.controller
		case game.DamageRedirectToObject:
			permanent, ok := permanentByObjectID(g, shield.RedirectPermanentID)
			if !ok {
				panic("applicable damage redirection destination disappeared")
			}
			member.event.permanent, member.event.player = permanent, 0
		case game.DamageRedirectAlsoToDamageSourceController:
			// The original damage is still dealt; the shield's own source deals
			// that much damage to the chosen source's controller in the same
			// replaced event.
			batch.addSimultaneousDamage(damageEvent{
				sourceID: shield.RedirectSourceID, sourceObjectID: shield.RedirectSourceObjectID,
				controller: shield.Controller, player: member.event.controller, amount: member.event.amount,
			})
			continue
		default:
			panic("unknown damage redirect")
		}
		member.redirected = true
	}
	if len(indices) == 0 {
		return
	}
	if !slices.Contains(batch.spentOneShots, modifier.shield) {
		batch.spentOneShots = append(batch.spentOneShots, modifier.shield)
	}
}

// addSimultaneousDamage adds a damage event a replacement creates to the batch,
// dealt simultaneously with the event it replaced.
func (batch *damageBatch) addSimultaneousDamage(event damageEvent) {
	if event.amount <= 0 || !isPlayerAlive(batch.game, event.player) {
		return
	}
	batch.ensureSimultaneousID()
	event.simultaneousID = batch.simultaneousID
	batch.members = append(batch.members, pendingDamage{
		event: event, origin: -1, applied: make(map[id.ID]bool), shields: make(map[int]bool),
	})
}

func (batch *damageBatch) ensureSimultaneousID() {
	if batch.simultaneousID == 0 {
		batch.simultaneousID = batch.game.IDGen.Next()
		for index := range batch.members {
			batch.members[index].event.simultaneousID = batch.simultaneousID
		}
	}
}

func damageSourceOption(g *game.Game, event damageEvent, index int) game.ChoiceOption {
	return game.ChoiceOption{
		Index: index, Label: fmt.Sprintf("Damage from %s [%d]", damageEventSourceName(g, &game.Event{
			SourceID: event.sourceID, SourceObjectID: event.sourceObjectID,
		}), event.sourceObjectID), Card: damageSourceChoiceInfo(g, event),
	}
}

func (batch *damageBatch) chooseShieldSource(chooser game.PlayerID, options []game.ChoiceOption, prompt string) int {
	selected := options[0].Index
	if ctx, ok := replacementChoiceContextFor(batch.game); ok && len(options) > 1 {
		return ctx.engine.chooseChoice(batch.game, ctx.agents, game.ChoiceRequest{
			Kind: game.ChoicePreventionAllocation, Player: chooser, Prompt: prompt, Options: options,
			MinChoices: 1, MaxChoices: 1, DefaultSelection: []int{selected},
		}, ctx.log)[0]
	}
	return selected
}

func damageSourceChoiceInfo(g *game.Game, event damageEvent) opt.V[game.ChoiceCardInfo] {
	if source, ok := permanentByObjectID(g, event.sourceObjectID); ok {
		values := effectivePermanentValues(g, source)
		manaValue, _ := effectivePermanentManaValue(g, source)
		return opt.Val(game.ChoiceCardInfo{
			CardID: event.sourceID, Name: permanentEffectiveName(g, source), ManaValue: manaValue,
			Types: slices.Clone(values.types), Colors: slices.Clone(values.colors),
		})
	}
	return cardChoiceInfo(g, event.sourceID)
}

func (batch *damageBatch) finish() {
	// Do not run these consequences between simultaneous assignments (CR 615.5).
	for _, consequence := range batch.after {
		if consequence.permanent != nil {
			if consequence.remove.Exists {
				consequence.permanent.Counters.Remove(consequence.remove.Val, 1)
			}
			if consequence.add > 0 {
				addCountersToPermanentControlledBy(batch.game, consequence.controller, consequence.permanent, counter.PlusOnePlusOne, consequence.add)
			}
		} else if consequence.riders.amount > 0 {
			applyPreventedDamageRiders(batch.game, consequence.riders, consequence.lifeGainPrepared)
		}
	}
}

type preparedDamageResult struct {
	dealt       damageEvent
	event       game.Event
	deathtouch  bool
	counterKind opt.V[counter.Kind]
	counters    int
	lifeLoss    int
	lifelink    bool
	commanders  []id.ID
	toxic       int
	poison      int
	initiative  bool
	ring        bool
}

func damageLifeLossLimit(g *game.Game, player game.PlayerID, lifeGained int) (int, bool) {
	p, ok := playerByID(g, player)
	if !ok || p.Life < 1 {
		return 0, false
	}
	for i := range g.ReplacementEffects {
		replacement := &g.ReplacementEffects[i]
		if replacement.DamageLifeFloor && replacementSourceIsActive(g, replacement) &&
			replacementCurrentController(g, replacement) == player {
			return p.Life - 1 + lifeGained, true
		}
	}
	return 0, false
}

// A floor applies to the net change of one damage event (CR 120.4c-d), not
// separately to each damage assignment. Keep each occurrence and its damage
// triggers intact; allocate the allowed life loss over the prepared results.
func applyDamageLifeFloors(g *game.Game, results []preparedDamageResult, lifeGained [game.NumPlayers]int) {
	var checked [game.NumPlayers]bool
	var limited [game.NumPlayers]bool
	var remaining [game.NumPlayers]int
	for i := range results {
		result := &results[i]
		if result.lifeLoss == 0 {
			continue
		}
		player := result.dealt.player
		if !checked[player] {
			checked[player] = true
			remaining[player], limited[player] = damageLifeLossLimit(g, player, lifeGained[player])
		}
		if limited[player] {
			result.lifeLoss = min(result.lifeLoss, remaining[player])
			remaining[player] -= result.lifeLoss
		}
	}
}

func prepareDamageResult(g *game.Game, event damageEvent, combat bool) preparedDamageResult {
	result := preparedDamageResult{dealt: event}
	if event.amount <= 0 {
		return result
	}
	result.event = damageReplacementEvent(g, event)
	result.event.SimultaneousID = event.simultaneousID
	switch {
	case event.permanent != nil:
		result.event.Player = effectiveController(g, event.permanent)
		result.deathtouch = event.deathtouch || damageSourceHasDeathtouch(g, event.sourceObjectID)
		switch {
		case damageSourceUsesMinusOneCounters(g, event.sourceObjectID) && permanentHasType(g, event.permanent, types.Creature):
			result.counterKind = opt.Val(counter.MinusOneMinusOne)
			result.counters = replacementPermanentCounterPlacementAmount(g, event.controller, event.permanent, result.counterKind.Val, event.amount)
		case permanentHasType(g, event.permanent, types.Planeswalker):
			result.counterKind = opt.Val(counter.Loyalty)
			result.counters = event.amount
		case permanentHasType(g, event.permanent, types.Battle):
			result.counterKind = opt.Val(counter.Defense)
			result.counters = event.amount
		default:
		}
	case damageSourceHasKeyword(g, event.sourceID, event.sourceObjectID, game.Infect):
		result.poison = replacementPlayerCounterPlacementAmount(g, event.controller, event.player, counter.Poison, event.amount)
	case !playerRuleEffectActive(g, event.player, game.RuleEffectDamageDoesntCauseLifeLoss):
		result.lifeLoss = prepareLifeLoss(g, event.player, event.amount)
	default:
	}
	result.event = prepareEvent(g, result.event)
	result.lifelink = event.lifelink || damageSourceHasKeyword(g, event.sourceID, event.sourceObjectID, game.Lifelink)
	if combat && event.combatDamage {
		source, ok := permanentByObjectID(g, event.sourceObjectID)
		if !ok {
			panic("combat damage source disappeared before its simultaneous event")
		}
		if event.permanent == nil {
			result.commanders = sourceCommanderIDs(g, source)
			for _, body := range permanentEffectiveAbilities(g, source) {
				if amount, ok := game.BodyToxicAmount(body); ok {
					result.toxic += amount
				}
			}
			if result.toxic > 0 {
				result.toxic = replacementPlayerCounterPlacementAmount(g, event.controller, event.player, counter.Poison, result.toxic)
			}
			result.initiative = g.Players[event.player].HasInitiative && event.player != event.controller
			result.ring = g.Players[event.controller].RingLevel >= ringMaxLevel && isRingBearer(g, source)
		}
	}
	return result
}

type damageOccurrenceKey struct {
	sourceID, sourceObjectID id.ID
	permanentID              id.ID
	player                   game.PlayerID
	combat                   bool
}

func damageOccurrence(event damageEvent) damageOccurrenceKey {
	key := damageOccurrenceKey{
		sourceID: event.sourceID, sourceObjectID: event.sourceObjectID, combat: event.combatDamage,
	}
	if event.permanent != nil {
		key.permanentID = event.permanent.ObjectID
	} else {
		key.player = event.player
	}
	return key
}

// coalesceRedirects combines final damage from the same source to the same
// recipient when a static redirect or amount-limited shield moved any of it.
// Keep replacement history and assignment totals separate until all
// modifications are done, then join before capturing triggers (CR 120.4b, 603.2c).
func (batch *damageBatch) coalesceRedirects() {
	var occurrences map[damageOccurrenceKey]int
	for _, member := range batch.members {
		if member.coalesceRedirect && member.event.amount > 0 {
			if occurrences == nil {
				occurrences = make(map[damageOccurrenceKey]int)
			}
			occurrences[damageOccurrence(member.event)] = -1
		}
	}
	if len(occurrences) == 0 {
		return
	}
	for index := range batch.members {
		event := &batch.members[index].event
		if event.amount <= 0 {
			continue
		}
		key := damageOccurrence(*event)
		switch first, tracked := occurrences[key]; {
		case !tracked:
			continue
		case first < 0:
			occurrences[key] = index
		default:
			combined := &batch.members[first].event
			combined.amount += event.amount
			combined.deathtouch = combined.deathtouch || event.deathtouch
			combined.lifelink = combined.lifelink || event.lifelink
			event.amount = 0
		}
	}
}

// resolveDamageBatch deals events as one simultaneous damage event and reports
// each input assignment's total damage dealt, including any redirected
// portions. Independently added damage (e.g. Eye for an Eye) isn't reported.
func resolveDamageBatch(g *game.Game, events []damageEvent, simultaneousID id.ID, combat bool, log *TurnLog) []damageModificationResult {
	return prepareDamageBatch(g, events, simultaneousID).resolve(len(events), combat, log)
}

// damagedCreatureIDs reads the prepared batch after prevention and redirection
// but before its results can change creature types. It excludes damage added
// by another effect rather than dealt by an input assignment.
func (batch *damageBatch) damagedCreatureIDs() []id.ID {
	var ids []id.ID
	for _, member := range batch.members {
		event := member.event
		if member.origin >= 0 && event.amount > 0 && event.permanent != nil &&
			!slices.Contains(ids, event.permanent.ObjectID) &&
			permanentHasType(batch.game, event.permanent, types.Creature) {
			ids = append(ids, event.permanent.ObjectID)
		}
	}
	return ids
}

func (batch *damageBatch) resolve(inputs int, combat bool, log *TurnLog) []damageModificationResult {
	g := batch.game
	// Report damage by input assignment independently of the occurrences that
	// will be committed: a single occurrence can contain several assignments.
	actual := make([]damageModificationResult, inputs)
	for index, member := range batch.members {
		if index < inputs {
			actual[index] = damageModificationResult{event: member.event, amount: member.event.amount, redirected: member.redirected}
		} else if member.origin >= 0 {
			actual[member.origin].amount += member.event.amount
			actual[member.origin].redirected = true
		}
	}
	batch.coalesceRedirects()
	simultaneousID := batch.simultaneousID
	results := make([]preparedDamageResult, len(batch.members))
	type damageLifeGain struct {
		cardID     id.ID
		objectID   id.ID
		controller game.PlayerID
		amount     int
	}
	var gains []damageLifeGain
	order := make([]int, len(batch.members))
	for index := range order {
		order[index] = index
	}
	rank := make(map[game.PlayerID]int)
	for index, player := range triggerAPNAPPlayers(g) {
		rank[player] = index
	}
	slices.SortStableFunc(order, func(first, second int) int {
		return cmp.Compare(rank[replacementDecisionPlayer(g, batch.members[first].event)],
			rank[replacementDecisionPlayer(g, batch.members[second].event)])
	})
	for _, index := range order {
		member := batch.members[index]
		result := prepareDamageResult(g, member.event, combat)
		results[index] = result
		if result.lifelink && member.event.amount > 0 {
			position := slices.IndexFunc(gains, func(gain damageLifeGain) bool {
				return gain.cardID == member.event.sourceID && gain.objectID == member.event.sourceObjectID
			})
			if position < 0 {
				gains = append(gains, damageLifeGain{
					cardID: member.event.sourceID, objectID: member.event.sourceObjectID, controller: member.event.controller,
				})
				position = len(gains) - 1
			}
			gains[position].amount += member.event.amount
		}
	}
	// CR 120.4d's Worship example includes immediate life gain from prevention
	// in the damage event. A reflexive rider hasn't happened yet.
	for i := range batch.after {
		consequence := &batch.after[i]
		rider := consequence.riders
		if !rider.reflexive && slices.Contains(rider.riders, game.PreventedDamageRiderControllerGainsLife) {
			gains = append(gains, damageLifeGain{controller: rider.controller, amount: rider.amount})
			consequence.lifeGainPrepared = true
		}
	}
	var lifeGained [game.NumPlayers]int
	for index := range gains {
		gains[index].amount = prepareLifeGain(g, gains[index].controller, gains[index].amount)
		if gains[index].amount > 0 {
			lifeGained[gains[index].controller] += gains[index].amount
		}
	}
	applyDamageLifeFloors(g, results, lifeGained)
	// The finite shield's counters are a result of this damage event. Apply
	// counter replacements before committing any of the event's results.
	for i := range batch.counterPlacements {
		placement := &batch.counterPlacements[i]
		placement.amount = replacementPermanentCounterPlacementAmount(g, placement.controller, placement.permanent,
			counter.PlusOnePlusOne, placement.amount)
	}
	// Commit every result before observing their consequences or publishing
	// facts. Damage triggers were captured before its results (CR 120.4b-c).
	type damageFact struct {
		event    game.Event
		prepared bool
	}
	var facts []damageFact
	for _, result := range results {
		event := result.dealt
		if event.amount <= 0 {
			continue
		}
		if event.permanent != nil {
			switch {
			case result.counterKind.Exists && result.counterKind.Val == counter.MinusOneMinusOne:
				if result.counters > 0 {
					previous := event.permanent.Counters.Get(counter.MinusOneMinusOne)
					event.permanent.Counters.Add(counter.MinusOneMinusOne, result.counters)
					facts = append(facts, damageFact{event: counterAddedEvent(g, event.permanent, event.controller, counter.MinusOneMinusOne, previous, result.counters, simultaneousID)})
				}
			case result.counterKind.Exists:
				kind := result.counterKind.Val
				previous := event.permanent.Counters.Get(kind)
				if removed := event.permanent.Counters.Remove(kind, result.counters); removed > 0 {
					facts = append(facts, damageFact{event: counterRemovedEvent(event.permanent, event.controller, kind, previous, removed, simultaneousID)})
				}
			default:
				event.permanent.MarkedDamage += event.amount
			}
			if result.deathtouch {
				event.permanent.MarkedDeathtouchDamage = true
			}
		} else {
			if result.poison > 0 {
				added, ok := placePlayerCounters(g.Players[event.player], event.controller, counter.Poison, result.poison, simultaneousID)
				if !ok {
					panic("prepared Infect poison placement failed")
				}
				facts = append(facts, damageFact{event: added})
			}
			if result.lifeLoss > 0 {
				facts = append(facts, damageFact{event: commitLifeLoss(g, event.player, result.lifeLoss, simultaneousID)})
			}
			for _, commander := range result.commanders {
				g.Players[event.player].CommanderDamage[commander] += event.amount
			}
			if result.toxic > 0 {
				added, ok := placePlayerCounters(g.Players[event.player], event.controller, counter.Poison, result.toxic, simultaneousID)
				if !ok {
					panic("prepared toxic placement failed")
				}
				facts = append(facts, damageFact{event: added})
			}
		}
		facts = append(facts, damageFact{event: result.event, prepared: true})
		if combat && event.combatDamage {
			if event.permanent != nil {
				log.addCreatureDamage(CreatureDamageLog{
					SourcePermanent: event.sourceObjectID, SourceID: event.sourceID, Controller: event.controller,
					DamagedPermanent: event.permanent.ObjectID, DamagedSourceID: event.permanent.CardInstanceID,
					DamagedController: result.event.Player, Damage: event.amount,
				})
			} else {
				log.addCombatDamage(CombatDamageLog{
					Attacker: event.sourceObjectID, SourceID: event.sourceID, Controller: event.controller,
					DefendingPlayer: event.player, Damage: event.amount,
				})
			}
		}
	}
	for _, gain := range gains {
		if gain.amount > 0 {
			facts = append(facts, damageFact{event: commitLifeGain(g, gain.controller, gain.amount, simultaneousID)})
		}
	}
	for _, placement := range batch.counterPlacements {
		if placement.amount > 0 {
			facts = append(facts, damageFact{event: placePermanentCounters(g, placement.permanent, placement.controller,
				counter.PlusOnePlusOne, placement.amount, simultaneousID)})
		}
	}
	for _, fact := range facts {
		if fact.prepared {
			emitPreparedEvent(g, fact.event)
		} else {
			emitEvent(g, fact.event)
		}
	}
	batch.finish()
	for _, result := range results {
		if result.initiative {
			setInitiative(g, result.dealt.controller)
		}
		if result.ring {
			for _, player := range g.Players {
				if player.ID != result.dealt.controller && !player.Eliminated {
					loseLife(g, player.ID, ringBearerLoseLifeOnDamage)
				}
			}
		}
	}
	return actual
}
