package rules

import (
	"slices"

	"github.com/natefinch/council4/mtg/game"
	"github.com/natefinch/council4/mtg/game/color"
	"github.com/natefinch/council4/mtg/game/cost"
	"github.com/natefinch/council4/mtg/game/counter"
	"github.com/natefinch/council4/mtg/game/id"
	"github.com/natefinch/council4/mtg/game/mana"
	"github.com/natefinch/council4/mtg/game/types"
	"github.com/natefinch/council4/mtg/game/zone"
	"github.com/natefinch/council4/mtg/rules/payment"
	"github.com/natefinch/council4/opt"
)

// rulesPaymentState implements payment.State by delegating to the rules-engine
// helpers that operate on *game.Game. One instance is created per payment
// operation and holds the game pointer for the duration of that call.
type rulesPaymentState struct {
	g                *game.Game
	readOnly         bool
	engine           *Engine
	log              *TurnLog
	publicZoneOpaque bool
}

var _ payment.State = (*rulesPaymentState)(nil)

// BeginPaymentRead reuses derived rules only within a pure query, never across
// a choice or Apply's mutations.
func (s *rulesPaymentState) BeginPaymentRead() func() {
	s.g.BeginStaticSourceFrame()
	return s.g.EndStaticSourceFrame
}

func (s *rulesPaymentState) Player(playerID game.PlayerID) (*game.Player, bool) {
	return playerByID(s.g, playerID)
}

func (s *rulesPaymentState) CanPayLife(playerID game.PlayerID) bool {
	return !playerRuleEffectActive(s.g, playerID, game.RuleEffectLifeTotalCantChange)
}

func (s *rulesPaymentState) CanHaveOpponentsGainLife(playerID game.PlayerID) bool {
	for i := range s.g.Players {
		opponent := game.PlayerID(i)
		if opponent != playerID && isPlayerAlive(s.g, opponent) && !canIncreaseLifeTotal(s.g, opponent) {
			return false
		}
	}
	return true
}

func (s *rulesPaymentState) PayLifeForManaColor(playerID game.PlayerID, c mana.Color) bool {
	return payLifeForManaColorActive(s.g, playerID, c)
}

func (s *rulesPaymentState) ManaProductionMultiplier(playerID game.PlayerID) int {
	return manaProductionMultiplierFor(s.g, playerID)
}

func (s *rulesPaymentState) ActivateAbilitiesAsThoughHaste(playerID game.PlayerID) bool {
	return playerRuleEffectActive(s.g, playerID, game.RuleEffectActivateAbilitiesAsThoughHaste)
}

func (s *rulesPaymentState) ActivePlayer() game.PlayerID {
	return s.g.Turn.ActivePlayer
}

func (s *rulesPaymentState) OpponentLostLifeThisTurn(playerID game.PlayerID) bool {
	return opponentLostLifeThisTurn(s.g, playerID)
}

func (s *rulesPaymentState) OpponentGainedLifeThisTurn(playerID game.PlayerID) bool {
	return opponentGainedLifeThisTurn(s.g, playerID)
}

func (s *rulesPaymentState) AttackingCreatureCount() int {
	if s.g.Combat == nil {
		return 0
	}
	return len(s.g.Combat.Attackers)
}

func (s *rulesPaymentState) OpponentCastSpellsThisTurn(playerID game.PlayerID, count int) bool {
	return anyOpponentCastSpellsThisTurn(s.g, playerID, count)
}

func (s *rulesPaymentState) YourTeamCastSpellThisTurn(playerID game.PlayerID) bool {
	// The engine models free-for-all, where "your team" is just you (CR 102.4).
	return eventsThisTurnWindow(s.g).any(eventKindController(game.EventSpellCast, playerID))
}

func (s *rulesPaymentState) FreerunningAvailable(playerID game.PlayerID) bool {
	return eventsThisTurnWindow(s.g).any(func(event game.Event) bool {
		return event.Kind == game.EventDamageDealt && event.Controller == playerID &&
			event.DamageSourceWasAssassinOrCommander && event.Amount > 0
	})
}

func (s *rulesPaymentState) AdditionalDynamicAmountValue(playerID game.PlayerID, kind cost.AdditionalDynamicAmount) int {
	switch kind {
	case cost.AdditionalDynamicCommanderColorIdentityCount:
		return commanderColorIdentityCount(s.g, playerID)
	case cost.AdditionalDynamicHandSize:
		player, ok := playerByID(s.g, playerID)
		if !ok {
			return 0
		}
		return player.Hand.Size()
	case cost.AdditionalDynamicLifeGainedThisTurn:
		return lifeChangedThisTurn(s.g, playerID, game.EventLifeGained)
	default:
		return 0
	}
}

func (s *rulesPaymentState) Battlefield() []*game.Permanent {
	return s.g.Battlefield
}

func (s *rulesPaymentState) EffectiveController(p *game.Permanent) game.PlayerID {
	p = s.viewPermanent(p)
	return effectiveController(s.g, p)
}

func (s *rulesPaymentState) PermanentCardDef(p *game.Permanent) (*game.CardDef, bool) {
	p = s.viewPermanent(p)
	return permanentCardDef(s.g, p)
}

func (s *rulesPaymentState) IsCommanderPermanent(p *game.Permanent) bool {
	p = s.viewPermanent(p)
	return len(sourceCommanderIDs(s.g, p)) > 0
}

func (s *rulesPaymentState) PermanentHasKeyword(p *game.Permanent, keyword game.Keyword) bool {
	p = s.viewPermanent(p)
	return hasKeyword(s.g, p, keyword)
}

func (s *rulesPaymentState) PermanentEffectiveAbilities(p *game.Permanent) []game.Ability {
	p = s.viewPermanent(p)
	return permanentEffectiveAbilitiesView(s.g, p)
}

func (s *rulesPaymentState) PermanentHasType(p *game.Permanent, t types.Card) bool {
	p = s.viewPermanent(p)
	return permanentHasType(s.g, p, t)
}

func (s *rulesPaymentState) PermanentSummoningSick(p *game.Permanent) bool {
	p = s.viewPermanent(p)
	return permanentSummoningSick(s.g, p)
}

func (s *rulesPaymentState) PermanentHasSupertype(p *game.Permanent, supertype types.Super) bool {
	p = s.viewPermanent(p)
	return permanentHasSupertype(s.g, p, supertype)
}

func (s *rulesPaymentState) PermanentHasSubtype(p *game.Permanent, subtype types.Sub) bool {
	p = s.viewPermanent(p)
	return permanentHasSubtype(s.g, p, subtype)
}

func (s *rulesPaymentState) PermanentEffectiveColors(p *game.Permanent) []color.Color {
	p = s.viewPermanent(p)
	return permanentEffectiveColors(s.g, p)
}

func (s *rulesPaymentState) PermanentMatchesSelection(p *game.Permanent, sel game.Selection) bool {
	p = s.viewPermanent(p)
	return permanentMatchesCostSelection(s.g, p, sel)
}

func (s *rulesPaymentState) PermanentCantBeSacrificed(p *game.Permanent) bool {
	return permanentCantBeSacrificed(s.g, s.viewPermanent(p))
}

func (s *rulesPaymentState) CardMatchesSelection(card *game.CardInstance, sel game.Selection) bool {
	return cardMatchesCostSelection(s.g, card, sel)
}

func (s *rulesPaymentState) GraveyardCastGrantedAlternatives(playerID game.PlayerID, cardID id.ID, card *game.CardDef) []cost.Alternative {
	return grantedGraveyardCastAlternatives(s.g, playerID, cardID, card)
}

func (s *rulesPaymentState) StaticSpellAlternativeManaCosts(playerID game.PlayerID) []cost.Mana {
	var costs []cost.Mana
	effects := activeRuleEffects(s.g)
	for i := range effects {
		effect := &effects[i]
		if effect.Kind != game.RuleEffectGrantSpellAlternativeManaCost || effect.Controller != playerID {
			continue
		}
		// Identical grants have no source-dependent payment or other rider.
		price := effect.GrantedAlternativeManaCost
		if len(price) != 0 && !slices.ContainsFunc(costs, func(previous cost.Mana) bool {
			return slices.Equal(previous, price)
		}) {
			costs = append(costs, price)
		}
	}
	return costs
}

func (s *rulesPaymentState) ActivationConditionSatisfied(playerID game.PlayerID, permanent *game.Permanent, condition opt.V[game.Condition]) bool {
	permanent = s.viewPermanent(permanent)
	return activationConditionSatisfied(s.g, playerID, permanent, condition)
}

func (s *rulesPaymentState) ManaAbilityTimingAllowed(playerID game.PlayerID, permanent *game.Permanent, abilityIndex int, timing game.TimingRestriction) bool {
	return activatedAbilityTimingAllows(s.g, playerID, timing) &&
		!activatedAbilityUsedThisTurn(s.g, permanent.ObjectID, abilityIndex, timing, 0)
}

func (s *rulesPaymentState) PermanentByObjectID(objectID id.ID) (*game.Permanent, bool) {
	return permanentByObjectID(s.g, objectID)
}

func (s *rulesPaymentState) PermanentPower(p *game.Permanent) int {
	p = s.viewPermanent(p)
	return effectivePower(s.g, p)
}

func (s *rulesPaymentState) CardInstance(cardID id.ID) (*game.CardInstance, bool) {
	return s.g.GetCardInstance(cardID)
}

func (*rulesPaymentState) CardFace(card *game.CardInstance, face game.FaceIndex) *game.CardDef {
	return cardFaceOrDefault(card, face)
}

func (s *rulesPaymentState) SpellCharacteristics(playerID game.PlayerID, cardID id.ID, card *game.CardDef, bestowed bool) *game.CardDef {
	return castSelectionFace(s.g, playerID, cardID, card, bestowed)
}

func (s *rulesPaymentState) CostModifiersForSpell(playerID game.PlayerID, card *game.CardDef, cardID id.ID, sourceZone zone.Type, targets []game.Target, bargained, bestowed bool) []game.CostModifier {
	// CR 601.2f / 702.103b: a bestowed spell determines its cost as an Aura spell
	// that is not a creature spell, and type-changing effects that apply to the
	// caster's spells change the type line too, so type/subtype-filtered modifiers
	// match on the effective characteristics. The original card is never mutated;
	// commander tax is unaffected and keeps reading the printed card.
	matchFace := castSelectionFace(s.g, playerID, cardID, card, bestowed)
	var modifiers []game.CostModifier
	for _, modifier := range s.g.CostModifiers {
		if modifier.Kind != game.CostModifierSpell {
			continue
		}
		if !spellCostModifierMatchesCard(s.g, modifier, matchFace) {
			continue
		}
		if !spellCostModifierMatchesZone(modifier, sourceZone) {
			continue
		}
		modifiers = append(modifiers, modifier)
	}
	if sourceZone == zone.Command && cardID != 0 {
		player, ok := playerByID(s.g, playerID)
		if ok && isCommanderOwnedBy(s.g, playerID, cardID) && player.CommanderTaxFor(cardID) > 0 {
			castCount := player.CommanderCastCountFor(cardID)
			if cardPaysLifeForCommanderTax(card) {
				modifiers = append(modifiers, game.CostModifier{
					Kind:                    game.CostModifierSpell,
					LifePayableTaxInstances: castCount,
				})
			} else {
				modifiers = append(modifiers, game.CostModifier{
					Kind:            game.CostModifierSpell,
					GenericIncrease: player.CommanderTaxFor(cardID),
				})
			}
		}
	}
	modifiers = append(modifiers, staticCostModifiersForContext(s.g, playerID, matchFace, sourceZone, targets)...)
	modifiers = append(modifiers, sourceSpellSelfCostModifiers(s.g, playerID, matchFace, targets, bargained)...)
	return modifiers
}

// SpellHasGrantedKeyword reports whether an active RuleEffectGrantSpellKeyword
// confers keyword on the spell playerID is casting, letting the payment planner
// honor a granted cost-affecting keyword (Improvise) before costs are paid.
func (s *rulesPaymentState) SpellHasGrantedKeyword(playerID game.PlayerID, card *game.CardDef, cardID id.ID, sourceZone zone.Type, keyword game.Keyword) bool {
	return spellGrantedKeyword(s.g, playerID, card, cardID, sourceZone, keyword)
}

// sourceSpellSelfCostModifiers resolves a spell's own dynamic cost modifiers
// ("This spell costs {N} less to cast for each <object>", "This spell costs {X}
// less to cast, where X is <dynamic amount>", "This spell costs {N} less to cast
// if <condition>", "This spell costs {N} less to cast if it targets <object>").
// Such a modifier lives on the casting card's own static abilities as an
// AffectedSource spell cost modifier carrying a PerObjectReduction with a
// CountSelection, a DynamicReduction, or a flat GenericReduction gated by a
// ReductionCondition or a ReductionTarget. It applies only while this exact
// spell is being cast, so it is read straight from the card being cast rather
// than from the global active rule effects, and is resolved into a plain
// generic reduction by counting the matching battlefield permanents (or, when
// the modifier carries a CountZone, the matching cards in the caster's own
// graveyard or hand), evaluating the dynamic amount now, evaluating the board-
// and player-state condition against the caster now, or matching the spell's
// announced targets. A gated flat reduction may also carry a ColoredReduction
// ("This spell costs {1}{U} less to cast if it targets an instant or sorcery
// spell.", Brush Off), which the shared cost modifier path takes from the
// matching colored requirements, or from generic mana when the total cost has
// none of that color (CR 118.7b, 118.7c). Otherwise generic mana may fall to
// zero but colored requirements are never touched. It also expands exact
// per-target-beyond-first increases such as strive from the spell's announced
// targets.
func sourceSpellSelfCostModifiers(g *game.Game, playerID game.PlayerID, card *game.CardDef, targets []game.Target, bargained bool) []game.CostModifier {
	if card == nil {
		return nil
	}
	var modifiers []game.CostModifier
	for i := range card.StaticAbilities {
		body := &card.StaticAbilities[i]
		for j := range body.RuleEffects {
			effect := &body.RuleEffects[j]
			if effect.Kind != game.RuleEffectCostModifier || !effect.AffectedSource {
				continue
			}
			modifier := effect.CostModifier
			if modifier.Kind != game.CostModifierSpell {
				continue
			}
			if len(modifier.PerTargetBeyondFirstIncrease) > 0 {
				repetitions := max(0, len(targets)-1)
				if repetitions == 0 {
					continue
				}
				increase := make(cost.Mana, 0, repetitions*len(modifier.PerTargetBeyondFirstIncrease))
				for range repetitions {
					increase = append(increase, modifier.PerTargetBeyondFirstIncrease...)
				}
				modifiers = append(modifiers, game.CostModifier{
					Kind:         game.CostModifierSpell,
					ManaIncrease: increase,
				})
				continue
			}
			reduction := 0
			var coloredReduction []mana.Color
			switch {
			case modifier.PerObjectReduction > 0:
				var count int
				if modifier.CountZone.Exists {
					count = countCardsInZoneForPlayer(g, playerID, playerID, modifier.CountZone.Val, *modifier.CountSelection)
				} else {
					count = countPermanentsMatchingGroup(g, nil, playerID, game.BattlefieldGroup(*modifier.CountSelection))
				}
				reduction = count * modifier.PerObjectReduction
			case modifier.DynamicReduction != nil:
				reduction = dynamicAmountValue(g, nil, playerID, *modifier.DynamicReduction)
			case modifier.ReductionCondition.Exists:
				if conditionSatisfied(g, conditionContext{controller: playerID, obj: &game.StackObject{Bargained: bargained}}, modifier.ReductionCondition) {
					reduction, coloredReduction = modifier.GenericReduction, modifier.ColoredReduction
				}
			case modifier.ReductionTarget != nil:
				if spellTargetsMatchReductionTarget(g, playerID, modifier.ReductionTarget, targets) {
					reduction, coloredReduction = modifier.GenericReduction, modifier.ColoredReduction
				}
			default:
				continue
			}

			if reduction <= 0 && len(coloredReduction) == 0 {
				continue
			}
			modifiers = append(modifiers, game.CostModifier{
				Kind:             game.CostModifierSpell,
				GenericReduction: max(0, reduction),
				ColoredReduction: coloredReduction,
			})
		}
	}
	return modifiers
}

// spellTargetsMatchReductionTarget reports whether at least one target chosen
// for the spell being cast is an object of the kind and characteristics spec
// describes, evaluated relative to the caster as the total cost is determined
// (CR 601.2c, 601.2f). Each chosen target is matched by the shared target
// matcher, so permanent, card and stack-object qualifiers read the current
// game state exactly as target legality does.
func spellTargetsMatchReductionTarget(g *game.Game, playerID game.PlayerID, spec *game.TargetSpec, targets []game.Target) bool {
	for _, target := range targets {
		if targetMatchesSpec(g, playerID, 0, game.Event{}, spec, target) {
			return true
		}
	}
	return false
}

// cardPaysLifeForCommanderTax reports whether the card being cast carries the
// self-scoped static that lets its caster pay 2 life rather than each {2} of the
// command-zone commander tax (Liesa, Shroud of Dusk). It is read straight from
// the card being cast because the static functions while the card is in the
// command zone, not while it is on the battlefield.
func cardPaysLifeForCommanderTax(card *game.CardDef) bool {
	if card == nil {
		return false
	}
	for i := range card.StaticAbilities {
		for j := range card.StaticAbilities[i].RuleEffects {
			if card.StaticAbilities[i].RuleEffects[j].Kind == game.RuleEffectPayLifeForCommanderTax {
				return true
			}
		}
	}
	return false
}

func (s *rulesPaymentState) SetTapped(p *game.Permanent, tapped bool) {
	s.assertWritable()
	setPermanentTapped(s.g, p, tapped)
}

func (s *rulesPaymentState) SetTappedForMana(p *game.Permanent) {
	s.assertWritable()
	setPermanentTappedForMana(s.g, p)
}

func (s *rulesPaymentState) RecordManaProduced(source *game.Permanent, recipient game.PlayerID, isLand bool, c mana.Color, amount int, tappedForMana bool) {
	s.assertWritable()
	emitManaProducedEvent(s.g, manaProducedSource{
		sourceID:   source.CardInstanceID,
		objectID:   source.ObjectID,
		controller: recipient,
		isLand:     isLand,
		tokenName:  permanentTokenName(source),
		tokenDef:   source.TokenDef,
	}, recipient, []mana.Color{c}, amount, tappedForMana)
}

func (s *rulesPaymentState) RecordManaAbilityUse(p *game.Permanent, abilityIndex int, timing game.TimingRestriction) {
	s.assertWritable()
	recordActivatedAbilityUse(s.g, p.ObjectID, abilityIndex, timing)
}

func (s *rulesPaymentState) RemoveCounters(playerID game.PlayerID, p *game.Permanent, kind counter.Kind, amount int) bool {
	s.assertWritable()
	if p == nil || p.Counters.Get(kind) < amount {
		return false
	}
	return removeCountersFromPermanent(s.g, playerID, p, kind, amount) == max(amount, 0)
}

func (s *rulesPaymentState) AddCounters(playerID game.PlayerID, p *game.Permanent, kind counter.Kind, amount int) bool {
	s.assertWritable()
	if p == nil || amount <= 0 {
		return false
	}
	// A replacement modifying the placement does not invalidate payment (CR 118.11).
	addCountersToPermanentControlledByAmount(s.g, playerID, p, kind, amount)
	return true
}

func (s *rulesPaymentState) ExertPermanent(playerID game.PlayerID, p *game.Permanent) bool {
	s.assertWritable()
	return exertPermanent(s.g, playerID, p, 0)
}

func (s *rulesPaymentState) MillCards(playerID game.PlayerID, amount int) {
	s.assertWritable()
	for range amount {
		player, ok := playerByID(s.g, playerID)
		if !ok {
			return
		}
		cardID, ok := player.Library.Top()
		if !ok || !moveCardBetweenZones(s.g, playerID, cardID, zone.Library, zone.Graveyard) {
			return
		}
	}
}

func (s *rulesPaymentState) LoseLife(playerID game.PlayerID, amount int) {
	s.assertWritable()
	loseLife(s.g, playerID, amount)
}

func (s *rulesPaymentState) HaveOpponentsGainLife(playerID game.PlayerID, amount int) {
	s.assertWritable()
	// Prepare every replacement against the same game state, then commit all
	// gains before emitting any events. A replacement may change the gain
	// (including to zero) without making the cost unpayable (CR 118.11).
	players := triggerAPNAPPlayers(s.g)
	var amounts [game.NumPlayers]int
	for _, opponent := range players {
		if opponent != playerID && isPlayerAlive(s.g, opponent) {
			amounts[opponent] = prepareLifeGain(s.g, opponent, amount)
		}
	}
	var simultaneousID id.ID
	var events []game.Event
	for _, opponent := range players {
		if amounts[opponent] > 0 {
			if simultaneousID == 0 {
				simultaneousID = s.g.IDGen.Next()
			}
			events = append(events, commitLifeGain(s.g, opponent, amounts[opponent], simultaneousID))
		}
	}
	for _, event := range events {
		emitEvent(s.g, event)
	}
}

func (s *rulesPaymentState) SetPlayerEnergyCounters(playerID game.PlayerID, amount int) bool {
	s.assertWritable()
	player, ok := playerByID(s.g, playerID)
	if !ok || amount < 0 {
		return false
	}
	player.EnergyCounters = amount
	return true
}

func (s *rulesPaymentState) ExileForDelve(playerID game.PlayerID, cardID id.ID) bool {
	s.assertWritable()
	// Preserve delve's direct exile payment, but commit the move through the
	// same core that captures the departing graveyard incarnation's subtypes.
	return moveCardBetweenZonesAfterReplacement(s.g, playerID, cardID, zone.Graveyard,
		zoneChangeReplacementResult{destination: zone.Exile}, game.Event{}, zoneMoveOptions{}, 0)
}

func (s *rulesPaymentState) EmitCardReveal(playerID game.PlayerID, sourceCardID, cardID id.ID, from zone.Type) {
	s.assertWritable()
	emitEvent(s.g, game.Event{
		Kind:       game.EventCardRevealed,
		SourceID:   sourceCardID,
		Controller: playerID,
		Player:     playerID,
		CardID:     cardID,
		FromZone:   from,
		Amount:     1,
	})
}

func (s *rulesPaymentState) MovePermanentToZone(p *game.Permanent, dest zone.Type) bool {
	s.assertWritable()
	return movePermanentToZone(s.g, p, dest)
}

func (s *rulesPaymentState) ExileMaterials(playerID game.PlayerID, permanents []*game.Permanent, graveyardCards []id.ID) {
	s.assertWritable()
	batchID := s.g.IDGen.Next()
	permanentMoves := preparePermanentZoneMovesInBatch(s.g, permanents, zone.Exile, batchID)
	if len(permanentMoves) != len(permanents) {
		panic("prevalidated exile cost permanent unavailable")
	}
	if len(graveyardCards) > 0 {
		moves := make([]simultaneousCardMove, 0, len(graveyardCards))
		for _, cardID := range graveyardCards {
			card, ok := s.g.GetCardInstance(cardID)
			if !ok || !s.g.Players[playerID].Graveyard.Contains(cardID) {
				panic("prevalidated exile cost graveyard card unavailable")
			}
			moves = append(moves, simultaneousCardMove{
				card:     game.ZoneCardSnapshot{CardID: cardID, ZoneVersion: card.ZoneVersion},
				fromZone: zone.Graveyard, eventAmount: 1,
			})
		}
		// Prepare both origins' replacements before the battlefield materials
		// leave; their static effects still apply to this same batch.
		moveCardsBetweenZonesSimultaneously(s.g, moves, zone.Exile, batchID, simultaneousCardMoveOptions{})
	}
	if len(permanentMoves) > 0 {
		applyPreparedPermanentZoneMoves(s.g, permanentMoves)
	}
}

func (s *rulesPaymentState) SacrificePermanent(p *game.Permanent) bool {
	s.assertWritable()
	return sacrificePermanent(s.g, p)
}

func (s *rulesPaymentState) DiscardAtRandom(playerID game.PlayerID, amount int) bool {
	s.assertWritable()
	return len(discardCardsAtRandomFromHand(s.g, playerID, amount)) == amount
}

func (s *rulesPaymentState) MoveCard(playerID game.PlayerID, cardID id.ID, from, to zone.Type) bool {
	s.assertWritable()
	return moveCardBetweenZones(s.g, playerID, cardID, from, to)
}
