package rules

import (
	"slices"

	"github.com/natefinch/council4/mtg/game"
	"github.com/natefinch/council4/mtg/game/types"
	"github.com/natefinch/council4/mtg/game/zone"
)

func (r *effectResolver) damageSource(source game.ObjectReference) (effectDamageSource, bool) {
	if source.Kind() == game.ObjectReferenceNone {
		sourceID, sourceObjectID := damageSourceIDs(r.game, r.obj)
		controller := r.obj.Controller
		permanent, present := permanentByObjectID(r.game, sourceObjectID)
		if present {
			controller = effectiveController(r.game, permanent)
		} else if snapshot, known := lastKnownObject(r.game, sourceObjectID); known {
			controller = snapshot.Controller
		}
		return effectDamageSource{
			sourceID:       sourceID,
			sourceObjectID: sourceObjectID,
			controller:     controller,
			permanent:      permanent,
			deathtouch:     damageSourceHasKeyword(r.game, sourceID, sourceObjectID, game.Deathtouch),
			lifelink:       damageSourceHasKeyword(r.game, sourceID, sourceObjectID, game.Lifelink),
		}, true
	}
	resolved, ok := resolveObjectReference(r.game, r.obj, source)
	if !ok {
		return effectDamageSource{}, false
	}
	if resolved.permanent == nil {
		if resolved.snapshot.ObjectID == 0 {
			return effectDamageSource{}, false
		}
		return effectDamageSource{
			sourceID:       resolved.snapshot.CardID,
			sourceObjectID: resolved.snapshot.ObjectID,
			controller:     resolved.snapshot.Controller,
			deathtouch:     slices.Contains(resolved.snapshot.Keywords, game.Deathtouch),
			lifelink:       slices.Contains(resolved.snapshot.Keywords, game.Lifelink),
		}, true
	}
	return effectDamageSource{
		sourceID:       resolved.permanent.CardInstanceID,
		sourceObjectID: resolved.permanent.ObjectID,
		controller:     effectiveController(r.game, resolved.permanent),
		permanent:      resolved.permanent,
		deathtouch:     hasKeyword(r.game, resolved.permanent, game.Deathtouch),
		lifelink:       hasKeyword(r.game, resolved.permanent, game.Lifelink),
	}, true
}

func handleDamage(r *effectResolver, prim game.Damage) effectResolved {
	res := effectResolved{accepted: true, amount: r.quantity(prim.Amount)}
	if res.amount <= 0 {
		return res
	}
	sourceRef := game.ObjectReference{}
	if prim.DamageSource.Exists {
		sourceRef = prim.DamageSource.Val
	}
	source, ok := r.damageSource(sourceRef)
	if !ok {
		return res
	}
	source.cantBePrevented = prim.CantBePrevented
	source.creatureLocked = prim.CreatureDamageCantBePreventedOrRedirected
	if prim.Divided {
		return r.damageDivided(res, source, prim)
	}
	if prim.EachTarget {
		return r.damageEachTarget(res, source, prim)
	}
	if object, ok := prim.Recipient.ObjectReference(); ok {
		if prim.ExcessRecipient.Valid() {
			return r.damagePermanentRedirectingExcess(res, source, prim, object)
		}
		return r.damageReferencedPermanent(res, source, prim.ResultAmountKind, object)
	}
	if player, ok := prim.Recipient.PlayerReference(); ok {
		return r.damageReferencedPlayer(res, source, prim.ResultAmountKind, player)
	}
	if prim.Recipient.IsAttackedDefender() {
		return r.damageAttackedDefender(res, source, prim.ResultAmountKind)
	}
	if player, ok := prim.Recipient.AnyTargetPlayerReference(); ok {
		if resolvedPlayer, playerOK := r.resolvePlayer(player); playerOK {
			dealt := source.dealPlayer(r.game, resolvedPlayer, res.amount)
			res.amount = typedDamageResultAmount(prim.ResultAmountKind, dealt, 0)
			res.succeeded = dealt > 0
			return res
		}
	}
	if object, ok := prim.Recipient.AnyTargetObjectReference(); ok {
		if prim.ExcessRecipient.Valid() {
			return r.damagePermanentRedirectingExcess(res, source, prim, object)
		}
		return r.damageReferencedPermanent(res, source, prim.ResultAmountKind, object)
	}
	if group, ok := prim.Recipient.GroupReference(); ok {
		total := r.damageEach(source, r.groupPermanentsWithSource(group, source.permanent), nil, res.amount, prim.ExileDamagedCreaturesThisTurn)
		res.succeeded = total > 0
		return res
	}
	if group, ok := prim.Recipient.PlayerGroupReference(); ok {
		total := r.damageEach(source, nil, r.playerGroupMembers(group), res.amount, false)
		res.succeeded = total > 0
		// Publish the total damage dealt across the whole group so a follow-on
		// "...equal to the damage dealt this way." life gain (Creeping
		// Bloodsucker) reads the sum, not just one recipient's share.
		res.amount = total
		return res
	}
	if permanents, players, ok := prim.Recipient.PermanentsAndPlayers(); ok {
		total := r.damageEach(source, r.groupPermanentsWithSource(permanents, source.permanent), r.playerGroupMembers(players), res.amount, false)
		res.succeeded = total > 0
		res.amount = total
	}
	return res
}

// damageEach deals amount to each of permanents and players as one
// simultaneous damage event and reports the total damage dealt, from which the
// source's lifelink gains life once.
func (r *effectResolver) damageEach(source effectDamageSource, permanents []*game.Permanent, players []game.PlayerID, amount int, exileDamagedCreatures bool) int {
	assignments := make([]effectDamageAssignment, 0, len(permanents)+len(players))
	for _, permanent := range permanents {
		assignments = append(assignments, effectDamageAssignment{permanent: permanent, amount: amount})
	}
	for _, player := range players {
		assignments = append(assignments, effectDamageAssignment{player: player, amount: amount})
	}
	damage, creatures := source.dealSimultaneously(r.game, assignments, exileDamagedCreatures)
	if len(creatures) != 0 {
		replacement := r.resolutionReplacement(game.ReplacementEffect{
			Description: "Exile creatures dealt damage this way if they would die this turn",
			MatchEvent:  game.EventZoneChanged, MatchFromZone: true, FromZone: zone.Battlefield,
			MatchToZone: true, ToZone: zone.Graveyard, ReplaceToZone: zone.Exile,
			Duration: game.DurationThisTurn, AffectedObjectIDs: creatures,
		})
		r.game.ReplacementEffects = append(r.game.ReplacementEffects, replacement)
	}
	total := 0
	for _, dealt := range damage {
		total += dealt
	}
	return total
}

// dividedDamageTarget pairs a chosen runtime target with a stable label for the
// allocation choice prompt. legal records whether the target is still a legal
// recipient at resolution; an illegal target keeps its share of the division but
// the damage is simply not dealt (see damageDivided).
type dividedDamageTarget struct {
	target game.Target
	label  string
	legal  bool
}

// damageDivided splits a fixed total among the targets chosen for the
// recipient's target spec. The division covers every target chosen for the spec,
// each receiving at least one so the allocations sum to the total (CR 601.2d).
//
// CR 601.2d locks the division in over the targets chosen when the spell or
// ability was put on the stack; a target that has since become illegal is no
// longer dealt damage, and its assigned amount is lost rather than redistributed
// to the remaining targets. The allocation therefore spans every originally
// chosen target (legal or not), and only the still-legal targets are dealt their
// share.
func (r *effectResolver) damageDivided(res effectResolved, source effectDamageSource, prim game.Damage) effectResolved {
	object, ok := prim.Recipient.AnyTargetObjectReference()
	if !ok {
		return res
	}
	specIndex := object.TargetIndex()
	targets := r.dividedTargets(specIndex)
	if len(targets) == 0 {
		return res
	}
	allocations := announcedDamageAllocation(r.obj, specIndex)
	if allocations == nil {
		// Frozen definitions without a declaration still use the legacy
		// resolution-time operation. Authored spells can opt into CR 601.2d
		// with TargetSpec.DamageDivision.
		allocations = r.allocateDividedDamage(res.amount, targets)
	}
	if len(allocations) != len(targets) {
		return res
	}
	res.succeeded = r.damageChosenTargets(source, targets, func(i int) int { return allocations[i] })
	res.amount = typedDamageResultAmount(prim.ResultAmountKind, res.amount, 0)
	return res
}

// damageEachTarget deals the full Amount independently to every target chosen for
// the recipient's target spec ("deals X damage to each of them", Comet Storm).
// Unlike damageDivided, the amount is not split: each still-legal chosen target is
// dealt the whole res.amount in the same event. A target that became illegal
// since announcement is skipped rather than dealt damage (CR 608.2b). The chosen
// targets are located through the recipient's spec index, reusing dividedTargets'
// per-spec target enumeration and legality determination.
func (r *effectResolver) damageEachTarget(res effectResolved, source effectDamageSource, prim game.Damage) effectResolved {
	object, ok := prim.Recipient.AnyTargetObjectReference()
	if !ok {
		return res
	}
	targets := r.dividedTargets(object.TargetIndex())
	if len(targets) == 0 {
		return res
	}
	amount := res.amount
	res.succeeded = r.damageChosenTargets(source, targets, func(int) int { return amount })
	res.amount = typedDamageResultAmount(prim.ResultAmountKind, amount, 0)
	return res
}

func (r *effectResolver) damageChosenTargets(source effectDamageSource, targets []dividedDamageTarget, amountFor func(int) int) bool {
	assignments := make([]effectDamageAssignment, 0, len(targets))
	for i, entry := range targets {
		// An illegal target keeps its allocated share; that damage is not dealt.
		if !entry.legal {
			continue
		}
		amount := amountFor(i)
		switch entry.target.Kind {
		case game.TargetPermanent:
			permanent, found := permanentByObjectID(r.game, entry.target.PermanentID)
			if found {
				assignments = append(assignments, effectDamageAssignment{permanent: permanent, amount: amount})
			}
		case game.TargetPlayer:
			assignments = append(assignments, effectDamageAssignment{player: entry.target.PlayerID, amount: amount})
		}
	}
	dealt, _ := source.dealSimultaneously(r.game, assignments, false)
	return slices.ContainsFunc(dealt, func(amount int) bool { return amount > 0 })
}

// dividedTargets returns every target chosen for the spec at specIndex, using
// TargetCounts to locate the spec's slice of obj.Targets. When target counts are
// unavailable it falls back to every chosen target, which matches the single-spec
// divided-damage shape the compiler emits.
//
// Targets that have become illegal since announcement are included with
// legal=false so they still hold their share of the division; damageDivided
// drops that share rather than dealing or redistributing it (CR 601.2d).
func (r *effectResolver) dividedTargets(specIndex int) []dividedDamageTarget {
	all := r.obj.Targets
	start, end := 0, len(all)
	if counts := r.obj.TargetCounts; specIndex >= 0 && specIndex < len(counts) {
		start = 0
		for i := range specIndex {
			start += counts[i]
		}
		end = start + counts[specIndex]
	}
	if start < 0 || end > len(all) || start > end {
		return nil
	}
	entries := make([]dividedDamageTarget, 0, end-start)
	for i := start; i < end; i++ {
		target := all[i]
		legal := false
		switch target.Kind {
		case game.TargetPermanent:
			permanent, found := permanentByObjectID(r.game, target.PermanentID)
			legal = found && activeBattlefieldPermanent(permanent)
		case game.TargetPlayer:
			legal = isPlayerAlive(r.game, target.PlayerID)
		case game.TargetDeferred:
			if !target.DeferredKindSet ||
				(target.DeferredKind != game.TargetPermanent && target.DeferredKind != game.TargetPlayer) {
				continue
			}
		default:
			// Only permanents and players are valid divided-damage recipients;
			// any other chosen-target kind is excluded from the division.
			continue
		}
		entries = append(entries, dividedDamageTarget{target: target, label: dividedTargetLabel(r.game, target), legal: legal})
	}
	return entries
}

func dividedTargetLabel(g *game.Game, target game.Target) string {
	if target.Kind == game.TargetPermanent {
		if permanent, ok := permanentByObjectID(g, target.PermanentID); ok {
			return permanentChoiceLabel(g, permanent)
		}
		return "permanent"
	}
	return "player"
}

// allocateDividedDamage asks the controller to split total among every target
// chosen for the spec, returning one allocation per target. Each target receives
// at least one and the allocations sum to total, including targets that have
// since become illegal (whose share damageDivided then drops). The
// ChoiceDamageAllocation response lists option indices with repetition, where the
// count of an index is its allocation.
func (r *effectResolver) allocateDividedDamage(total int, targets []dividedDamageTarget) []int {
	n := len(targets)
	if total < n {
		// Not enough total to give each target one; this should be prevented at
		// announcement, but stay defensive and give one each up to the total.
		allocations := make([]int, n)
		for i := range total {
			allocations[i] = 1
		}
		return allocations
	}
	options := make([]game.ChoiceOption, n)
	for i, entry := range targets {
		options[i] = game.ChoiceOption{Index: i, Label: entry.label}
	}
	return r.engine.chooseDamageAllocation(r.game, stackObjectController(r.obj), total, options, r.agents, r.log)
}

// defaultDividedAllocation gives one to each of the first n-1 targets and the
// remainder to the last, expressed as a repeated-index selection.
func defaultDividedAllocation(total, n int) []int {
	if n <= 0 || total < n {
		return nil
	}
	selected := make([]int, 0, total)
	for i := 0; i < n-1; i++ {
		selected = append(selected, i)
	}
	for i := 0; i < total-(n-1); i++ {
		selected = append(selected, n-1)
	}
	return selected
}

func (r *effectResolver) damageReferencedPlayer(res effectResolved, source effectDamageSource, resultKind game.EffectResultAmountKind, player game.PlayerReference) effectResolved {
	playerID, ok := r.resolvePlayer(player)
	if !ok {
		return res
	}
	dealt := source.dealPlayer(r.game, playerID, res.amount)
	res.amount = typedDamageResultAmount(resultKind, dealt, 0)
	res.succeeded = dealt > 0
	return res
}

func (r *effectResolver) damageReferencedPermanent(res effectResolved, source effectDamageSource, resultKind game.EffectResultAmountKind, object game.ObjectReference) effectResolved {
	permanent, ok := r.resolveObject(object)
	if !ok {
		return res
	}
	lethalRemaining := lethalDamageRemaining(r.game, permanent)
	if source.deathtouch {
		lethalRemaining = 1
		if permanent.MarkedDeathtouchDamage {
			lethalRemaining = 0
		}
	} else if source.permanent != nil {
		lethalRemaining = lethalDamageRemainingFromSource(r.game, source.permanent, permanent)
	}
	dealt := source.dealPermanent(r.game, permanent, res.amount)
	res.excessDamage = max(0, dealt-lethalRemaining)
	res.amount = typedDamageResultAmount(resultKind, dealt, res.excessDamage)
	res.succeeded = dealt > 0 && (resultKind != game.EffectResultAmountExcessDamage || res.excessDamage > 0)
	return res
}

// damagePermanentRedirectingExcess models "<source> deals N damage to target
// creature. Excess damage is dealt to that creature's controller instead."
// (Pigment Storm, Flame Spill). The self-replacement splits the damage event
// before it is dealt: the permanent is dealt only its lethal damage and the
// remainder — the excess beyond lethal — is dealt to prim.ExcessRecipient as a
// single overall damage event. Splitting on lethalRemaining first (rather than
// dealing the full amount and reading the excess afterward) keeps the permanent
// from being over-damaged when it would otherwise survive (indestructible,
// regeneration, or damage prevention).
func (r *effectResolver) damagePermanentRedirectingExcess(res effectResolved, source effectDamageSource, prim game.Damage, object game.ObjectReference) effectResolved {
	permanent, ok := r.resolveObject(object)
	if !ok {
		return res
	}
	excessPlayer, ok := prim.ExcessRecipient.PlayerReference()
	if !ok {
		return r.damageReferencedPermanent(res, source, prim.ResultAmountKind, object)
	}
	// Damage to a recipient that can't have its damage dealt instead to
	// another player can't have its excess redirected either (Whippoorwill).
	if damageEventRecipientLocked(r.game, damageEvent{permanent: permanent, creatureLocked: source.creatureLocked}) {
		return r.damageReferencedPermanent(res, source, prim.ResultAmountKind, object)
	}
	lethalRemaining := lethalDamageRemaining(r.game, permanent)
	if source.deathtouch {
		lethalRemaining = 1
		if permanent.MarkedDeathtouchDamage {
			lethalRemaining = 0
		}
	} else if source.permanent != nil {
		lethalRemaining = lethalDamageRemainingFromSource(r.game, source.permanent, permanent)
	}
	creatureAmount := min(res.amount, max(0, lethalRemaining))
	excessAmount := res.amount - creatureAmount
	assignments := []effectDamageAssignment{{permanent: permanent, amount: creatureAmount}}
	if playerID, playerOK := r.resolvePlayer(excessPlayer); playerOK && excessAmount > 0 {
		assignments = append(assignments, effectDamageAssignment{player: playerID, amount: excessAmount})
	}
	dealt, _ := source.dealSimultaneously(r.game, assignments, false)
	dealtToPermanent, dealtToPlayer := dealt[0], 0
	if len(dealt) > 1 {
		dealtToPlayer = dealt[1]
	}
	res.excessDamage = excessAmount
	res.amount = typedDamageResultAmount(prim.ResultAmountKind, dealtToPermanent+dealtToPlayer, excessAmount)
	res.succeeded = dealtToPermanent > 0 || dealtToPlayer > 0
	return res
}

func handleGroupSourceDamage(r *effectResolver, prim game.GroupSourceDamage) effectResolved {
	res := effectResolved{accepted: true, amount: r.quantity(prim.Amount)}
	if res.amount <= 0 {
		return res
	}
	for _, permanent := range r.groupPermanents(prim.Group) {
		controller := effectiveController(r.game, permanent)
		recipient := controller
		if prim.ToOwner {
			recipient = permanent.Owner
		}
		dealt := dealPlayerDamage(r.game, permanent.CardInstanceID, permanent.ObjectID, controller, recipient, res.amount, false)
		res.succeeded = dealt > 0 || res.succeeded
	}
	return res
}

// handleGroupSelfPowerDamage has each member of the group deal damage to itself
// equal to its own power, computed per member (Wave of Reckoning). Each member
// is both the damage source and the recipient; a member with zero or negative
// power deals no damage.
func handleGroupSelfPowerDamage(r *effectResolver, prim game.GroupSelfPowerDamage) effectResolved {
	res := effectResolved{accepted: true}
	for _, permanent := range r.groupPermanents(prim.Group) {
		power := effectivePower(r.game, permanent)
		if power <= 0 {
			continue
		}
		dealt := dealPermanentDamage(r.game, permanent.CardInstanceID, permanent.ObjectID, effectiveController(r.game, permanent), permanent, power, false)
		res.succeeded = dealt > 0 || res.succeeded
	}
	return res
}

func typedDamageResultAmount(kind game.EffectResultAmountKind, dealt, excess int) int {
	if kind == game.EffectResultAmountExcessDamage {
		return excess
	}
	return dealt
}

func handleFight(r *effectResolver, prim game.Fight) effectResolved {
	first, firstOK := r.resolveObject(prim.Object)
	second, secondOK := r.resolveObject(prim.RelatedObject)
	if !firstOK || !secondOK || first.ObjectID == second.ObjectID ||
		!permanentHasType(r.game, first, types.Creature) || !permanentHasType(r.game, second, types.Creature) {
		return effectResolved{accepted: true}
	}
	resolveFightPermanents(r.game, first, second)
	return effectResolved{accepted: true, succeeded: true}
}

func handlePreventDamage(r *effectResolver, prim game.PreventDamage) effectResolved {
	res := effectResolved{accepted: true}
	if prim.Divided {
		ref, ok := prim.AnyTarget.AnyTargetObjectReference()
		if !ok {
			return res
		}
		specIndex := ref.TargetIndex()
		shares := announcedDamageAllocation(r.obj, specIndex)
		if len(shares) == 0 {
			return res
		}
		targets := r.dividedTargets(specIndex)
		if len(shares) != len(targets) {
			return res
		}
		for i, entry := range targets {
			if entry.legal && createPreventionShieldWithTarget(r.game, r.obj, shares[i], prim, game.DurationUntilEndOfTurn, nil, &entry.target) {
				res.succeeded = true
				res.amount += shares[i]
			}
		}
		return res
	}
	if !prim.All {
		res.amount = r.quantity(prim.Amount)
	}
	var bind func(*game.PreventionShield) bool
	if prim.OneShot {
		bind = func(shield *game.PreventionShield) bool {
			colors, ok := oneShotPreventionSourceFilter(r.game, r.obj, prim)
			if !ok {
				return false
			}
			chosen, ok := r.engine.chooseOneShotPreventionSource(r.game, r.agents, r.log, r.obj, r.obj.Controller, colors, prim.SourceTypes,
				prim.Redirect != game.DamageRedirectNone)
			if !ok {
				return false
			}
			shield.SourceColors = colors
			shield.ChosenSourceObjectID = chosen
			return true
		}
	}
	res.succeeded = createPreventionShield(r.game, r.obj, res.amount, prim, game.DurationUntilEndOfTurn, bind)
	return res
}
