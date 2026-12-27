// Package action defines player decisions that can be chosen by agents and
// applied by the rules engine.
package action

import (
	"errors"
	"fmt"

	"github.com/natefinch/council4/mtg/game/zone"

	"github.com/natefinch/council4/mtg/game"
	"github.com/natefinch/council4/mtg/game/id"
)

// Kind identifies which kind of game action an Action represents.
type Kind int

// Action kind values identify the payload carried by an Action.
const (
	ActionPass Kind = iota
	ActionPlayLand
	ActionCastSpell
	ActionActivateAbility
	ActionSuspendCard
	ActionPlotCard
	ActionForetellCard
	ActionCastFaceDown
	ActionTurnFaceUp
	ActionDeclareAttackers
	ActionDeclareBlockers
	ActionEndContinuousEffect
)

// Action is a tagged struct representing a single player decision.
type Action struct {
	Kind Kind

	playLand         PlayLandAction
	castSpell        CastSpellAction
	activateAbility  ActivateAbilityAction
	suspendCard      SuspendCardAction
	plotCard         PlotCardAction
	foretellCard     ForetellCardAction
	castFaceDown     CastFaceDownAction
	turnFaceUp       TurnFaceUpAction
	declareAttackers DeclareAttackersAction
	declareBlockers  DeclareBlockersAction
	endEffect        EndContinuousEffectAction
}

// PlayLandAction is the payload for playing a land.
type PlayLandAction struct {
	CardID     id.ID
	SourceZone zone.Type
	Face       game.FaceIndex
	Permission game.PlayPermission
}

// CastSpellAction is the payload for casting a spell.
type CastSpellAction struct {
	Permission  game.PlayPermission
	CardID      id.ID
	SourceZone  zone.Type
	Face        game.FaceIndex
	Targets     []game.Target
	XValue      int
	ChosenModes []int
	KickerPaid  bool
	KickerCount int
	// PayFlashSurcharge announces the face's optional additional flash cost.
	PayFlashSurcharge bool `json:",omitempty"`
	// ReplicateCounts announces one payment count per declared instance, in
	// declaration order. An empty slice declines all Replicate costs.
	ReplicateCounts []int `json:",omitempty"`
	// SquadCounts announces payments per Squad instance in declaration order.
	// An empty slice declines all Squad costs.
	SquadCounts []int `json:",omitempty"`
	// Bargained records that the spell's Bargain additional cost was paid as it
	// was cast (CR 702.166b): its controller sacrificed an artifact, enchantment,
	// or token.
	Bargained  bool
	Overloaded bool
	// Offspring records that the spell's Offspring additional mana cost was paid
	// as it was cast (CR 702.171b), so the resulting permanent creates a 1/1
	// token copy of itself when it enters.
	Offspring bool
	// Bestowed records that the spell was cast for its Bestow alternative cost
	// (CR 702.103): it is put on the stack as an Aura spell with an
	// enchant-creature target rather than as a creature spell.
	Bestowed       bool
	Mutate         bool
	MutateTargetID id.ID
	// GiftPromised records that the spell's Gift keyword action promised a gift
	// to GiftRecipient as it was cast (CR 702.171).
	GiftPromised bool
	// GiftRecipient is the opponent promised the gift when GiftPromised is set.
	GiftRecipient game.PlayerID
}

// WithPlayPermission announces the source and the single permanent type used
// for this play/cast. Other action kinds are unchanged.
func (a Action) WithPlayPermission(permission game.PlayPermission) Action {
	if a.Kind == ActionPlayLand {
		a.playLand.Permission = permission
	}
	if a.Kind == ActionCastSpell {
		a.castSpell.Permission = permission
	}
	if a.Kind == ActionCastFaceDown {
		a.castFaceDown.Permission = permission
	}
	return a
}

// ActivateAbilityAction is the payload for activating an ability.
type ActivateAbilityAction struct {
	SourceID     id.ID
	AbilityIndex int
	Targets      []game.Target
	TargetCounts []int
	XValue       int
	ChosenModes  []int
}

// SuspendCardAction is the payload for suspending a card from hand.
type SuspendCardAction struct {
	CardID id.ID
}

// PlotCardAction is the payload for plotting a card from hand (CR 718): paying
// the plot cost and exiling the card so it may be cast from exile without paying
// its mana cost on a later turn.
type PlotCardAction struct {
	CardID id.ID
}

// ForetellCardAction is the payload for foretelling a card from hand
// (CR 702.144): paying a fixed {2} and exiling the card face down so it may be
// cast from exile for its foretell cost on a later turn.
type ForetellCardAction struct {
	CardID id.ID
}

// CastFaceDownAction is the payload for casting a card face-down via Morph or
// Disguise.
type CastFaceDownAction struct {
	CardID       id.ID
	Face         game.FaceIndex
	FaceDownKind game.FaceDownKind
	SourceZone   zone.Type
	Permission   game.PlayPermission
}

// TurnFaceUpAction is the payload for turning a face-down permanent face up.
type TurnFaceUpAction struct {
	PermanentID id.ID
	// XValue is the announced X for a variable morph cost (CR 702.37f).
	XValue int
}

// DeclareAttackersAction is the payload for declaring attackers.
type DeclareAttackersAction struct {
	Attackers []game.AttackDeclaration
	// Bands announces attacking bands among the declared attackers (CR 508.1e,
	// 702.22c). No bands is the default.
	Bands []game.AttackingBand `json:",omitempty"`
	// Staged requests completion-safe Engine choices instead of a full proposal.
	Staged bool
}

// DeclareBlockersAction is the payload for declaring blockers.
type DeclareBlockersAction struct {
	Blockers []game.BlockDeclaration
	Staged   bool
}

// EndContinuousEffectAction names one resolution's payable continuous effect.
type EndContinuousEffectAction struct {
	EffectID id.ID
	SourceID id.ID
}

// Pass creates a pass-priority action.
func Pass() Action {
	return Action{Kind: ActionPass}
}

// PlayLand creates an action to play a land from hand.
func PlayLand(cardID id.ID) Action {
	return PlayLandFace(cardID, game.FaceFront)
}

// PlayLandFace creates an action to play a specific land face from hand.
func PlayLandFace(cardID id.ID, face game.FaceIndex) Action {
	return PlayLandFaceFromZone(cardID, zone.Hand, face)
}

// PlayLandFaceFromZone creates an action to play a specific land face from a
// specific source zone.
func PlayLandFaceFromZone(cardID id.ID, sourceZone zone.Type, face game.FaceIndex) Action {
	return Action{
		Kind: ActionPlayLand,
		playLand: PlayLandAction{
			CardID:     cardID,
			SourceZone: sourceZone,
			Face:       face,
		},
	}
}

// AnnounceSpell proposes a complete typed cast, independent of policy samples.
func AnnounceSpell(cast CastSpellAction) Action {
	cast.Targets = append([]game.Target(nil), cast.Targets...)
	cast.ChosenModes = append([]int(nil), cast.ChosenModes...)
	cast.ReplicateCounts = copyInts(cast.ReplicateCounts)
	cast.SquadCounts = copyInts(cast.SquadCounts)
	return Action{Kind: ActionCastSpell, castSpell: cast}
}

// CastSpell creates an action to cast a spell.
func CastSpell(cardID id.ID, targets []game.Target, xValue int, chosenModes []int) Action {
	return CastSpellFromZone(cardID, zone.Hand, targets, xValue, chosenModes)
}

// CastSpellFromZone creates an action to cast a spell from a specific zone.
func CastSpellFromZone(cardID id.ID, sourceZone zone.Type, targets []game.Target, xValue int, chosenModes []int) Action {
	return CastSpellFaceFromZone(cardID, sourceZone, game.FaceFront, targets, xValue, chosenModes)
}

// CastSpellFace creates an action to cast a specific printed face from hand.
func CastSpellFace(cardID id.ID, face game.FaceIndex, targets []game.Target, xValue int, chosenModes []int) Action {
	return CastSpellFaceFromZone(cardID, zone.Hand, face, targets, xValue, chosenModes)
}

// CastSpellFaceFromZone creates an action to cast a specific printed face from
// a specific source zone.
func CastSpellFaceFromZone(cardID id.ID, sourceZone zone.Type, face game.FaceIndex, targets []game.Target, xValue int, chosenModes []int) Action {
	return Action{
		Kind: ActionCastSpell,
		castSpell: CastSpellAction{
			CardID:      cardID,
			SourceZone:  sourceZone,
			Face:        face,
			Targets:     copyTargets(targets),
			XValue:      xValue,
			ChosenModes: copyInts(chosenModes),
		},
	}
}

// CastKickedSpell creates an action to cast a spell with kicker paid.
func CastKickedSpell(cardID id.ID, targets []game.Target, xValue int, chosenModes []int) Action {
	return CastKickedSpellFromZone(cardID, zone.Hand, targets, xValue, chosenModes)
}

// CastGiftSpellFaceFromZone creates an action to cast a specific printed face
// from a specific source zone with a gift promised to recipient (CR 702.171).
func CastGiftSpellFaceFromZone(cardID id.ID, sourceZone zone.Type, face game.FaceIndex, targets []game.Target, xValue int, chosenModes []int, recipient game.PlayerID) Action {
	action := CastSpellFaceFromZone(cardID, sourceZone, face, targets, xValue, chosenModes)
	action.castSpell.GiftPromised = true
	action.castSpell.GiftRecipient = recipient
	return action
}

// CastGiftSpell creates an action to cast a spell from hand promising a gift to
// recipient.
func CastGiftSpell(cardID id.ID, targets []game.Target, xValue int, chosenModes []int, recipient game.PlayerID) Action {
	return CastGiftSpellFaceFromZone(cardID, zone.Hand, game.FaceFront, targets, xValue, chosenModes, recipient)
}

// CastKickedSpellFromZone creates an action to cast a spell from a specific zone
// with kicker paid.
func CastKickedSpellFromZone(cardID id.ID, sourceZone zone.Type, targets []game.Target, xValue int, chosenModes []int) Action {
	return CastKickedSpellFaceFromZone(cardID, sourceZone, game.FaceFront, targets, xValue, chosenModes)
}

// CastKickedSpellFaceFromZone creates an action to cast a specific printed face
// from a specific source zone with kicker paid.
func CastKickedSpellFaceFromZone(cardID id.ID, sourceZone zone.Type, face game.FaceIndex, targets []game.Target, xValue int, chosenModes []int) Action {
	action := CastSpellFaceFromZone(cardID, sourceZone, face, targets, xValue, chosenModes)
	action.castSpell.KickerPaid = true
	return action
}

// CastMultikickedSpellFaceFromZone creates an action to cast a specific printed
// face with its Multikicker cost paid kickerCount times (CR 702.32).
func CastMultikickedSpellFaceFromZone(cardID id.ID, sourceZone zone.Type, face game.FaceIndex, targets []game.Target, xValue int, chosenModes []int, kickerCount int) Action {
	action := CastSpellFaceFromZone(cardID, sourceZone, face, targets, xValue, chosenModes)
	action.castSpell.KickerPaid = kickerCount > 0
	action.castSpell.KickerCount = kickerCount
	return action
}

// CastBargainedSpellFaceFromZone creates an action to cast a specific printed
// face from a specific source zone with the Bargain additional cost paid
// (CR 702.166b), so the resolving spell is bargained.
func CastBargainedSpellFaceFromZone(cardID id.ID, sourceZone zone.Type, face game.FaceIndex, targets []game.Target, xValue int, chosenModes []int) Action {
	action := CastSpellFaceFromZone(cardID, sourceZone, face, targets, xValue, chosenModes)
	action.castSpell.Bargained = true
	return action
}

// CastBargainedSpell creates an action to cast a spell from hand with its
// Bargain additional cost paid (CR 702.166b).
func CastBargainedSpell(cardID id.ID, targets []game.Target, xValue int, chosenModes []int) Action {
	return CastBargainedSpellFaceFromZone(cardID, zone.Hand, game.FaceFront, targets, xValue, chosenModes)
}

// CastOffspringSpellFaceFromZone creates an action to cast a specific printed
// face from a specific source zone with the Offspring additional mana cost paid
// (CR 702.171b), so the resulting permanent creates a 1/1 token copy of itself
// when it enters.
func CastOffspringSpellFaceFromZone(cardID id.ID, sourceZone zone.Type, face game.FaceIndex, targets []game.Target, xValue int, chosenModes []int) Action {
	action := CastSpellFaceFromZone(cardID, sourceZone, face, targets, xValue, chosenModes)
	action.castSpell.Offspring = true
	return action
}

// CastOffspringSpell creates an action to cast a spell from hand with its
// Offspring additional mana cost paid (CR 702.171b).
func CastOffspringSpell(cardID id.ID, targets []game.Target, xValue int, chosenModes []int) Action {
	return CastOffspringSpellFaceFromZone(cardID, zone.Hand, game.FaceFront, targets, xValue, chosenModes)
}

// CastOverloadedSpellFaceFromZone creates an action to cast a specific printed
// face for its overload cost.
func CastOverloadedSpellFaceFromZone(cardID id.ID, sourceZone zone.Type, face game.FaceIndex, chosenModes []int) Action {
	return CastOverloadedSpellFaceFromZoneWithOptions(cardID, sourceZone, face, 0, chosenModes, false)
}

// CastOverloadedSpellFaceFromZoneWithOptions creates an overload cast action
// with the announced X value and kicker choice.
func CastOverloadedSpellFaceFromZoneWithOptions(cardID id.ID, sourceZone zone.Type, face game.FaceIndex, xValue int, chosenModes []int, kickerPaid bool) Action {
	action := CastSpellFaceFromZone(cardID, sourceZone, face, nil, xValue, chosenModes)
	action.castSpell.Overloaded = true
	action.castSpell.KickerPaid = kickerPaid
	return action
}

// CastBestowSpellFaceFromZone creates an action to cast a specific printed face
// for its Bestow alternative cost as an Aura spell (CR 702.103): the bestowed
// Aura spell targets the enchant-creature target in targets.
func CastBestowSpellFaceFromZone(cardID id.ID, sourceZone zone.Type, face game.FaceIndex, targets []game.Target, xValue int, chosenModes []int) Action {
	action := CastSpellFaceFromZone(cardID, sourceZone, face, targets, xValue, chosenModes)
	action.castSpell.Bestowed = true
	return action
}

// CastBestowSpell creates an action to cast a spell from hand for its Bestow
// alternative cost, targeting the enchant-creature target in targets.
func CastBestowSpell(cardID id.ID, targets []game.Target, xValue int, chosenModes []int) Action {
	return CastBestowSpellFaceFromZone(cardID, zone.Hand, game.FaceFront, targets, xValue, chosenModes)
}

// CastMutateSpell creates an action to cast a creature for its Mutate cost.
func CastMutateSpell(cardID, targetID id.ID) Action {
	return CastMutateSpellFromZone(cardID, zone.Hand, targetID)
}

// CastMutateSpellFromZone creates an action to cast a creature for its Mutate
// cost from a specific zone.
func CastMutateSpellFromZone(cardID id.ID, sourceZone zone.Type, targetID id.ID) Action {
	action := CastSpellFromZone(cardID, sourceZone, nil, 0, nil)
	action.castSpell.Mutate = true
	action.castSpell.MutateTargetID = targetID
	return action
}

// CastCommanderSpell creates an action to cast a commander from the command zone.
func CastCommanderSpell(cardID id.ID, targets []game.Target, xValue int, chosenModes []int) Action {
	return CastSpellFromZone(cardID, zone.Command, targets, xValue, chosenModes)
}

// AnnounceAbility proposes a complete typed activation, independent of policy samples.
func AnnounceAbility(activate ActivateAbilityAction) Action {
	activate.Targets = append([]game.Target(nil), activate.Targets...)
	activate.TargetCounts = append([]int(nil), activate.TargetCounts...)
	activate.ChosenModes = append([]int(nil), activate.ChosenModes...)
	return Action{Kind: ActionActivateAbility, activateAbility: activate}
}

// ActivateAbility creates an action to activate an ability.
func ActivateAbility(sourceID id.ID, abilityIndex int, targets []game.Target, xValue int) Action {
	return ActivateAbilityWithModes(sourceID, abilityIndex, targets, xValue, nil)
}

// ActivateAbilityWithModes creates an action to activate an ability with the
// chosen modal options.
func ActivateAbilityWithModes(sourceID id.ID, abilityIndex int, targets []game.Target, xValue int, chosenModes []int) Action {
	return ActivateAbilityWithModesAndTargetCounts(sourceID, abilityIndex, targets, nil, xValue, chosenModes)
}

// ActivateAbilityWithModesAndTargetCounts creates an action to activate an
// ability with chosen modal options and an explicit target-spec partition.
func ActivateAbilityWithModesAndTargetCounts(sourceID id.ID, abilityIndex int, targets []game.Target, targetCounts []int, xValue int, chosenModes []int) Action {
	return Action{
		Kind: ActionActivateAbility,
		activateAbility: ActivateAbilityAction{
			SourceID:     sourceID,
			AbilityIndex: abilityIndex,
			Targets:      copyTargets(targets),
			TargetCounts: copyInts(targetCounts),
			XValue:       xValue,
			ChosenModes:  copyInts(chosenModes),
		},
	}
}

// SuspendCard creates an action to exile a card from hand with time counters.
func SuspendCard(cardID id.ID) Action {
	return Action{
		Kind:        ActionSuspendCard,
		suspendCard: SuspendCardAction{CardID: cardID},
	}
}

// PlotCard creates an action to plot a card from hand (CR 718).
func PlotCard(cardID id.ID) Action {
	return Action{
		Kind:     ActionPlotCard,
		plotCard: PlotCardAction{CardID: cardID},
	}
}

// ForetellCard creates an action to foretell a card from hand (CR 702.144).
func ForetellCard(cardID id.ID) Action {
	return Action{
		Kind:         ActionForetellCard,
		foretellCard: ForetellCardAction{CardID: cardID},
	}
}

// CastFaceDown creates an action to cast a card face-down via Morph or Disguise.
func CastFaceDown(cardID id.ID, face game.FaceIndex, kind game.FaceDownKind) Action {
	return Action{
		Kind: ActionCastFaceDown,
		castFaceDown: CastFaceDownAction{
			CardID:       cardID,
			Face:         face,
			FaceDownKind: kind,
		},
	}
}

// CastFaceDownFromZone proposes a morph/disguise cast from an authorized zone.
func CastFaceDownFromZone(cardID id.ID, sourceZone zone.Type, face game.FaceIndex, kind game.FaceDownKind) Action {
	act := CastFaceDown(cardID, face, kind)
	act.castFaceDown.SourceZone = sourceZone
	return act
}

// TurnFaceUp creates an action to turn a face-down permanent face up with X=0.
func TurnFaceUp(permanentID id.ID) Action {
	return TurnFaceUpWithX(permanentID, 0)
}

// TurnFaceUpWithX creates an action to turn a face-down permanent face up
// with the given X for its morph cost.
func TurnFaceUpWithX(permanentID id.ID, xValue int) Action {
	return Action{
		Kind:       ActionTurnFaceUp,
		turnFaceUp: TurnFaceUpAction{PermanentID: permanentID, XValue: xValue},
	}
}

// EndContinuousEffect proposes paying the effect's rules-defined cost.
func EndContinuousEffect(effectID, sourceID id.ID) Action {
	return Action{Kind: ActionEndContinuousEffect, endEffect: EndContinuousEffectAction{EffectID: effectID, SourceID: sourceID}}
}

// DeclareAttackers creates an action to declare attackers.
func DeclareAttackers(attackers []game.AttackDeclaration) Action {
	return DeclareAttackersWithBands(attackers, nil)
}

// DeclareAttackersWithBands creates an action to declare attackers and announce
// attacking bands among them (CR 508.1e).
func DeclareAttackersWithBands(attackers []game.AttackDeclaration, bands []game.AttackingBand) Action {
	return Action{
		Kind: ActionDeclareAttackers,
		declareAttackers: DeclareAttackersAction{
			Attackers: copyAttackers(attackers),
			Bands:     game.CloneAttackingBands(bands),
		},
	}
}

// DeclareBlockers creates an action to declare blockers.
func DeclareBlockers(blockers []game.BlockDeclaration) Action {
	return Action{
		Kind: ActionDeclareBlockers,
		declareBlockers: DeclareBlockersAction{
			Blockers: copyBlockers(blockers),
		},
	}
}

// ChooseAttackers requests compact, completion-safe attacker choices.
func ChooseAttackers() Action {
	return Action{Kind: ActionDeclareAttackers, declareAttackers: DeclareAttackersAction{Staged: true}}
}

// ChooseBlockers requests compact, completion-safe blocker choices.
func ChooseBlockers() Action {
	return Action{Kind: ActionDeclareBlockers, declareBlockers: DeclareBlockersAction{Staged: true}}
}

// PlayLandPayload returns the play-land payload when this action plays a land.
func (a Action) PlayLandPayload() (PlayLandAction, bool) {
	if a.Kind != ActionPlayLand {
		return PlayLandAction{}, false
	}
	return a.playLand, true
}

// CastSpellPayload returns the cast-spell payload when this action casts a spell.
func (a Action) CastSpellPayload() (CastSpellAction, bool) {
	if a.Kind != ActionCastSpell {
		return CastSpellAction{}, false
	}
	payload := a.castSpell
	payload.Targets = copyTargets(payload.Targets)
	payload.ChosenModes = copyInts(payload.ChosenModes)
	payload.ReplicateCounts = copyInts(payload.ReplicateCounts)
	payload.SquadCounts = copyInts(payload.SquadCounts)
	return payload, true
}

// ActivateAbilityPayload returns the activate-ability payload when this action
// activates an ability.
func (a Action) ActivateAbilityPayload() (ActivateAbilityAction, bool) {
	if a.Kind != ActionActivateAbility {
		return ActivateAbilityAction{}, false
	}
	payload := a.activateAbility
	payload.Targets = copyTargets(payload.Targets)
	payload.TargetCounts = copyInts(payload.TargetCounts)
	payload.ChosenModes = copyInts(payload.ChosenModes)
	return payload, true
}

// SuspendCardPayload returns the suspend-card payload when this action suspends
// a card.
func (a Action) SuspendCardPayload() (SuspendCardAction, bool) {
	if a.Kind != ActionSuspendCard {
		return SuspendCardAction{}, false
	}
	return a.suspendCard, true
}

// PlotCardPayload returns the plot-card payload when this action plots a card.
func (a Action) PlotCardPayload() (PlotCardAction, bool) {
	if a.Kind != ActionPlotCard {
		return PlotCardAction{}, false
	}
	return a.plotCard, true
}

// ForetellCardPayload returns the foretell-card payload when this action
// foretells a card.
func (a Action) ForetellCardPayload() (ForetellCardAction, bool) {
	if a.Kind != ActionForetellCard {
		return ForetellCardAction{}, false
	}
	return a.foretellCard, true
}

// CastFaceDownPayload returns the face-down cast payload when this action casts
// a card face-down.
func (a Action) CastFaceDownPayload() (CastFaceDownAction, bool) {
	if a.Kind != ActionCastFaceDown {
		return CastFaceDownAction{}, false
	}
	return a.castFaceDown, true
}

// Redacted returns a copy of the action that is safe to reveal to players other
// than the one who took it.
//
// Most actions are public information and are returned unchanged. A face-down
// cast (Morph, Disguise, Manifest) hides the identity of the card being cast, so
// the redacted copy clears the card id and the hidden printed face, keeping only
// the publicly observable face-down kind. The redacted action is for
// observation only and is not a valid action to apply.
func (a Action) Redacted() Action {
	if a.Kind != ActionCastFaceDown {
		return a
	}
	a.castFaceDown.CardID = 0
	a.castFaceDown.Face = game.FaceFront
	return a
}

// TurnFaceUpPayload returns the turn-face-up payload when this action turns a
// face-down permanent face up.
func (a Action) TurnFaceUpPayload() (TurnFaceUpAction, bool) {
	if a.Kind != ActionTurnFaceUp {
		return TurnFaceUpAction{}, false
	}
	return a.turnFaceUp, true
}

// EndContinuousEffectPayload returns the effect-ending special action payload.
func (a Action) EndContinuousEffectPayload() (EndContinuousEffectAction, bool) {
	return a.endEffect, a.Kind == ActionEndContinuousEffect
}

// DeclareAttackersPayload returns the declare-attackers payload when this action
// declares attackers.
func (a Action) DeclareAttackersPayload() (DeclareAttackersAction, bool) {
	if a.Kind != ActionDeclareAttackers {
		return DeclareAttackersAction{}, false
	}
	payload := a.declareAttackers
	payload.Attackers = copyAttackers(payload.Attackers)
	payload.Bands = game.CloneAttackingBands(payload.Bands)
	return payload, true
}

// DeclareBlockersPayload returns the declare-blockers payload when this action
// declares blockers.
func (a Action) DeclareBlockersPayload() (DeclareBlockersAction, bool) {
	if a.Kind != ActionDeclareBlockers {
		return DeclareBlockersAction{}, false
	}
	payload := a.declareBlockers
	payload.Blockers = copyBlockers(payload.Blockers)
	return payload, true
}

// Validate reports whether the action has exactly the payload expected by Kind
// and the required payload fields are present.
func (a Action) Validate() error {
	if err := a.validatePayloadIsolation(); err != nil {
		return err
	}
	switch a.Kind {
	case ActionPass:
		return nil
	case ActionPlayLand:
		if a.playLand.CardID == 0 {
			return errors.New("play land action missing card ID")
		}
		if a.playLand.SourceZone == zone.None {
			return errors.New("play land action missing source zone")
		}
	case ActionCastSpell:
		if a.castSpell.CardID == 0 {
			return errors.New("cast spell action missing card ID")
		}
		if a.castSpell.SourceZone == zone.None {
			return errors.New("cast spell action missing source zone")
		}
		if a.castSpell.XValue < 0 {
			return errors.New("cast spell action has negative X value")
		}
		if a.castSpell.KickerCount < 0 || a.castSpell.KickerCount > 0 && !a.castSpell.KickerPaid {
			return errors.New("cast spell action has invalid kicker count")
		}
		for _, count := range a.castSpell.ReplicateCounts {
			if count < 0 {
				return errors.New("cast spell action has negative replicate count")
			}
		}
		if len(a.castSpell.ReplicateCounts) != 0 && (a.castSpell.Mutate || a.castSpell.SourceZone == zone.Battlefield) {
			return errors.New("replicate is not supported on mutate or prepared casts")
		}
		for _, count := range a.castSpell.SquadCounts {
			if count < 0 {
				return errors.New("cast spell action has negative squad count")
			}
		}
		if len(a.castSpell.SquadCounts) != 0 && (a.castSpell.Mutate || a.castSpell.SourceZone == zone.Battlefield) {
			return errors.New("squad is not supported on mutate or prepared casts")
		}
		if a.castSpell.Mutate && a.castSpell.MutateTargetID == 0 {
			return errors.New("mutate cast action missing target permanent ID")
		}
		if a.castSpell.Mutate && a.castSpell.PayFlashSurcharge {
			return errors.New("flash surcharge is not supported on mutate casts")
		}
		if !a.castSpell.Mutate && a.castSpell.MutateTargetID != 0 {
			return errors.New("non-mutate cast action has mutate fields")
		}
		if a.castSpell.Overloaded && a.castSpell.Mutate {
			return errors.New("overload cannot be combined with another alternative cast")
		}
		if a.castSpell.GiftPromised && (a.castSpell.Overloaded || a.castSpell.Mutate) {
			return errors.New("gift promise cannot be combined with another alternative cast")
		}
		if a.castSpell.Bargained && (a.castSpell.Overloaded || a.castSpell.Mutate) {
			return errors.New("bargain cannot be combined with another alternative cast")
		}
		if a.castSpell.Offspring && (a.castSpell.Overloaded || a.castSpell.Mutate || a.castSpell.Bestowed) {
			return errors.New("offspring cannot be combined with another alternative cast")
		}
	case ActionActivateAbility:
		if a.activateAbility.SourceID == 0 {
			return errors.New("activate ability action missing source ID")
		}
		if a.activateAbility.AbilityIndex < 0 {
			return errors.New("activate ability action has negative ability index")
		}
		if a.activateAbility.XValue < 0 {
			return errors.New("activate ability action has negative X value")
		}
		for _, count := range a.activateAbility.TargetCounts {
			if count < 0 {
				return errors.New("activate ability action has negative target count")
			}
		}
	case ActionSuspendCard:
		if a.suspendCard.CardID == 0 {
			return errors.New("suspend card action missing card ID")
		}
	case ActionPlotCard:
		if a.plotCard.CardID == 0 {
			return errors.New("plot card action missing card ID")
		}
	case ActionForetellCard:
		if a.foretellCard.CardID == 0 {
			return errors.New("foretell card action missing card ID")
		}
	case ActionCastFaceDown:
		if a.castFaceDown.CardID == 0 {
			return errors.New("cast face-down action missing card ID")
		}
		if a.castFaceDown.FaceDownKind == game.FaceDownNone {
			return errors.New("cast face-down action missing face-down kind")
		}
	case ActionTurnFaceUp:
		if a.turnFaceUp.PermanentID == 0 {
			return errors.New("turn face-up action missing permanent ID")
		}
		if a.turnFaceUp.XValue < 0 {
			return errors.New("turn face-up action has negative X")
		}
	case ActionEndContinuousEffect:
		if a.endEffect.EffectID == 0 || a.endEffect.SourceID == 0 {
			return errors.New("end continuous effect action missing effect or source ID")
		}
	case ActionDeclareAttackers:
		if a.declareAttackers.Staged && (len(a.declareAttackers.Attackers) != 0 || len(a.declareAttackers.Bands) != 0) {
			return errors.New("staged attackers action includes a complete declaration")
		}
		for _, attacker := range a.declareAttackers.Attackers {
			if attacker.Attacker == 0 {
				return errors.New("declare attackers action has attacker with zero object ID")
			}
		}
		for _, band := range a.declareAttackers.Bands {
			for _, member := range band.Members {
				if member == 0 {
					return errors.New("declare attackers action has band member with zero object ID")
				}
			}
		}
	case ActionDeclareBlockers:
		if a.declareBlockers.Staged && len(a.declareBlockers.Blockers) != 0 {
			return errors.New("staged blockers action includes a complete declaration")
		}
		for _, blocker := range a.declareBlockers.Blockers {
			if blocker.Blocker == 0 || blocker.Blocking == 0 {
				return errors.New("declare blockers action has blocker or blocking object with zero ID")
			}
		}
	default:
		return fmt.Errorf("unknown action kind %d", a.Kind)
	}
	return nil
}

func (a Action) validatePayloadIsolation() error {
	if a.Kind != ActionPlayLand && !playLandActionEmpty(a.playLand) {
		return fmt.Errorf("action kind %d includes play land payload", a.Kind)
	}
	if a.Kind != ActionCastSpell && !castSpellActionEmpty(a.castSpell) {
		return fmt.Errorf("action kind %d includes cast spell payload", a.Kind)
	}
	if a.Kind != ActionActivateAbility && !activateAbilityActionEmpty(a.activateAbility) {
		return fmt.Errorf("action kind %d includes activate ability payload", a.Kind)
	}
	if a.Kind != ActionSuspendCard && !suspendCardActionEmpty(a.suspendCard) {
		return fmt.Errorf("action kind %d includes suspend card payload", a.Kind)
	}
	if a.Kind != ActionPlotCard && !plotCardActionEmpty(a.plotCard) {
		return fmt.Errorf("action kind %d includes plot card payload", a.Kind)
	}
	if a.Kind != ActionForetellCard && !foretellCardActionEmpty(a.foretellCard) {
		return fmt.Errorf("action kind %d includes foretell card payload", a.Kind)
	}
	if a.Kind != ActionCastFaceDown && !castFaceDownActionEmpty(a.castFaceDown) {
		return fmt.Errorf("action kind %d includes cast face-down payload", a.Kind)
	}
	if a.Kind != ActionTurnFaceUp && !turnFaceUpActionEmpty(a.turnFaceUp) {
		return fmt.Errorf("action kind %d includes turn face-up payload", a.Kind)
	}
	if a.Kind != ActionDeclareAttackers && !declareAttackersActionEmpty(a.declareAttackers) {
		return fmt.Errorf("action kind %d includes declare attackers payload", a.Kind)
	}
	if a.Kind != ActionDeclareBlockers && !declareBlockersActionEmpty(a.declareBlockers) {
		return fmt.Errorf("action kind %d includes declare blockers payload", a.Kind)
	}
	if a.Kind != ActionEndContinuousEffect && a.endEffect != (EndContinuousEffectAction{}) {
		return fmt.Errorf("action kind %d includes end continuous effect payload", a.Kind)
	}
	return nil
}

func playLandActionEmpty(a PlayLandAction) bool {
	return a.CardID == 0 && a.SourceZone == zone.None && a.Face == 0 && a.Permission == (game.PlayPermission{})
}

func castSpellActionEmpty(a CastSpellAction) bool {
	return a.CardID == 0 &&
		a.Permission == (game.PlayPermission{}) &&
		a.SourceZone == zone.None &&
		a.Face == 0 &&
		len(a.Targets) == 0 &&
		a.XValue == 0 &&
		len(a.ChosenModes) == 0 &&
		!a.KickerPaid &&
		!a.PayFlashSurcharge &&
		len(a.ReplicateCounts) == 0 &&
		len(a.SquadCounts) == 0 &&
		!a.Bargained &&
		!a.Overloaded &&
		!a.Bestowed &&
		!a.Offspring &&
		!a.Mutate &&
		a.MutateTargetID == 0 &&
		!a.GiftPromised &&
		a.GiftRecipient == 0
}

func activateAbilityActionEmpty(a ActivateAbilityAction) bool {
	return a.SourceID == 0 &&
		a.AbilityIndex == 0 &&
		len(a.Targets) == 0 &&
		len(a.TargetCounts) == 0 &&
		a.XValue == 0 &&
		len(a.ChosenModes) == 0
}

func suspendCardActionEmpty(a SuspendCardAction) bool {
	return a.CardID == 0
}

func plotCardActionEmpty(a PlotCardAction) bool {
	return a.CardID == 0
}

func foretellCardActionEmpty(a ForetellCardAction) bool {
	return a.CardID == 0
}

func castFaceDownActionEmpty(a CastFaceDownAction) bool {
	return a.CardID == 0 && a.Face == 0 && a.FaceDownKind == game.FaceDownNone &&
		a.SourceZone == zone.None && a.Permission == (game.PlayPermission{})
}

func turnFaceUpActionEmpty(a TurnFaceUpAction) bool {
	return a == (TurnFaceUpAction{})
}

func declareAttackersActionEmpty(a DeclareAttackersAction) bool {
	return !a.Staged && len(a.Attackers) == 0 && len(a.Bands) == 0
}

func declareBlockersActionEmpty(a DeclareBlockersAction) bool {
	return !a.Staged && len(a.Blockers) == 0
}

func copyTargets(targets []game.Target) []game.Target {
	return append([]game.Target(nil), targets...)
}

func copyInts(values []int) []int {
	return append([]int(nil), values...)
}

func copyAttackers(attackers []game.AttackDeclaration) []game.AttackDeclaration {
	return append([]game.AttackDeclaration(nil), attackers...)
}

func copyBlockers(blockers []game.BlockDeclaration) []game.BlockDeclaration {
	return append([]game.BlockDeclaration(nil), blockers...)
}
