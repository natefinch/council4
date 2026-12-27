package rules

import (
	"slices"

	"github.com/natefinch/council4/mtg/game"
	"github.com/natefinch/council4/mtg/game/action"
	"github.com/natefinch/council4/mtg/game/cost"
	"github.com/natefinch/council4/opt"
)

// castBranchForCast derives the cast branch a spell is being cast on from its
// cast action: whether its Gift keyword action promised a gift and whether its
// kicker cost was paid. The branch decides which cast-branch-gated target specs
// participate in target announcement, validation, and counting (CR 601.2c).
func castBranchForCast(cast action.CastSpellAction) game.CastBranch {
	return game.CastBranch{
		GiftPromised: cast.GiftPromised,
		Kicked:       effectiveKickerCount(cast.KickerPaid, cast.KickerCount) > 0,
		Bargained:    cast.Bargained,
		Bestowed:     cast.Bestowed,
		Offspring:    cast.Offspring,
		XValue:       opt.Val(cast.XValue),
		KickerCount:  opt.Val(effectiveKickerCount(cast.KickerPaid, cast.KickerCount)),
	}
}

// castBranchForObject derives the cast branch of a spell already on the stack
// from the choices captured when it was cast. A copy inherits these fields, so a
// copy or retarget resolves the same gated specs the original cast did.
func castBranchForObject(obj *game.StackObject) game.CastBranch {
	if obj == nil {
		return game.CastBranch{}
	}
	return game.CastBranch{
		AlternativeCost: obj.AlternativeCost,
		GiftPromised:    obj.GiftPromised,
		Kicked:          effectiveKickerCount(obj.KickerPaid, obj.KickerCount) > 0,
		Bargained:       obj.Bargained,
		Bestowed:        obj.Bestowed,
		Offspring:       obj.OffspringPaid,
		XValue:          opt.Val(obj.XValue),
		KickerCount:     opt.Val(effectiveKickerCount(obj.KickerPaid, obj.KickerCount)),
	}
}

// specsHaveGate reports whether any spec carries a non-default cast-branch gate.
// It is the fast-path guard that keeps ungated spells (every existing card) on
// the identity path through applyCastBranchToSpecs and the target-slot remap.
func specsHaveGate(specs []game.TargetSpec) bool {
	for i := range specs {
		if specs[i].Gate != game.TargetGateAlways || specs[i].AlternativeCost != 0 {
			return true
		}
	}
	return false
}

// targetCostBranches lists the distinct alternative-cost target patterns that
// need policy witnesses. Zero also covers other alternatives with no gated specs.
func targetCostBranches(specs []game.TargetSpec) []cost.AlternativeIndex {
	var branches []cost.AlternativeIndex
	for _, spec := range specs {
		if spec.AlternativeCost > 0 && !slices.Contains(branches, spec.AlternativeCost) {
			if len(branches) == 0 {
				branches = append(branches, 0)
			}
			branches = append(branches, spec.AlternativeCost)
		}
	}
	return branches
}

func spellHasAlternativeCostTarget(def *game.CardDef, modes []int) bool {
	return def != nil && len(def.AlternativeCosts) > 0 &&
		slices.ContainsFunc(spellTargetSpecsRaw(def, modes), func(spec game.TargetSpec) bool { return spec.AlternativeCost != 0 })
}

// applyCastBranchToSpecs returns the spec list a spell announces, validates, and
// counts targets against on the given cast branch. A spec whose gate is inactive
// for the branch is replaced by an empty spec that reserves its ordinal slot but
// requires no target: enumeration offers it zero targets, counting records zero
// for it, and its chosen-target slot is skipped. A spec whose gate is active, or
// that has no gate, retains its constraints. Exact announced numbers bind dynamic
// cardinalities; lists without gates or numeric bindings are returned as-is.
func applyCastBranchToSpecs(specs []game.TargetSpec, branch game.CastBranch) []game.TargetSpec {
	if !specsHaveGate(specs) {
		return applyTargetNumbersToSpecs(specs, branch)
	}
	out := make([]game.TargetSpec, len(specs))
	for i := range specs {
		if specs[i].ActiveIn(branch) {
			out[i] = specs[i]
			continue
		}
		out[i] = game.TargetSpec{Gate: specs[i].Gate, AlternativeCost: specs[i].AlternativeCost}
	}
	return applyTargetNumbersToSpecs(out, branch)
}

func applyTargetNumbersToSpecs(specs []game.TargetSpec, branch game.CastBranch) []game.TargetSpec {
	var out []game.TargetSpec
	for index, spec := range specs {
		minTargets, maxTargets := 0, 0
		switch {
		case spec.CountEqualsX && branch.XValue.Exists:
			minTargets, maxTargets = branch.XValue.Val, branch.XValue.Val
		case spec.CountEqualsKickerPlusOne && branch.KickerCount.Exists:
			minTargets, maxTargets = branch.KickerCount.Val+1, branch.KickerCount.Val+1
		case spec.MaxTargetsFromX && branch.XValue.Exists:
			minTargets, maxTargets = spec.MinTargets, max(spec.MinTargets, min(spec.MaxTargets, branch.XValue.Val))
		default:
			continue
		}
		if out == nil {
			out = append([]game.TargetSpec(nil), specs...)
		}
		out[index].MinTargets, out[index].MaxTargets = minTargets, maxTargets
	}
	if out != nil {
		return out
	}
	return specs
}

// gatedTargetSlot maps a compile-time target-slot index to the position of that
// spec's chosen target within a stack object's compacted Targets slice. Chosen
// targets omit inactive gated specs, whose reserved compile-time width therefore
// disappears from the compacted slice, so the position shifts down by the total
// width of every inactive gated spec whose slot range precedes the requested
// index. With no gated specs the mapping is the identity, so every existing card
// indexes its targets unchanged.
func gatedTargetSlot(specs []game.TargetSpec, branch game.CastBranch, index int) int {
	compileStart := 0
	removed := 0
	for j := range specs {
		width := specTargetWidth(specs[j])
		if index < compileStart+width {
			break
		}
		if !specs[j].ActiveIn(branch) {
			removed += width
		}
		compileStart += width
	}
	return index - removed
}

// specTargetWidth is the number of consecutive flat target slots a spec reserves
// in the compile-time target-index space: one per possible target.
func specTargetWidth(spec game.TargetSpec) int {
	if spec.MaxTargets > 1 {
		return spec.MaxTargets
	}
	return 1
}

// remapTargetSlot maps a resolving spell's compile-time target-slot index to the
// position of that target within obj.Targets, accounting for inactive gated specs
// that reserved no chosen-target slot. Spells without gated targets, and every
// non-spell stack object, take the identity fast path.
func remapTargetSlot(g *game.Game, obj *game.StackObject, index int) int {
	if obj == nil || obj.Kind != game.StackSpell {
		return index
	}
	specs, ok := spellRawTargetSpecsForObject(g, obj)
	if !ok || !specsHaveGate(specs) {
		return index
	}
	return gatedTargetSlot(specs, castBranchForObject(obj), index)
}

// gatedCardSlot is the card-reference-domain analogue of gatedTargetSlot. Card
// references number targets among card-allowing specs only (a spec admitting N
// cards occupies N consecutive card indices), so a card-reference index shifts
// down by the card-slot width of every inactive gated card-allowing spec whose
// card-index range precedes it. With no gated card specs the mapping is the
// identity, so every existing card resolves its card references unchanged.
func gatedCardSlot(specs []game.TargetSpec, branch game.CastBranch, cardIndex int) int {
	compileStart := 0
	removed := 0
	for j := range specs {
		if specs[j].Allow&game.TargetAllowCard == 0 {
			continue
		}
		width := specTargetWidth(specs[j])
		if cardIndex < compileStart+width {
			break
		}
		if !specs[j].ActiveIn(branch) {
			removed += width
		}
		compileStart += width
	}
	return cardIndex - removed
}

// remapCardTargetSlot maps a resolving spell's compile-time card-reference index
// to the card-reference index within obj.Targets, accounting for inactive gated
// card-allowing specs that reserved no chosen-target slot. It mirrors
// remapTargetSlot for the card-reference numbering domain; spells without gated
// targets, and every non-spell stack object, take the identity fast path.
func remapCardTargetSlot(g *game.Game, obj *game.StackObject, cardIndex int) int {
	if obj == nil || obj.Kind != game.StackSpell {
		return cardIndex
	}
	specs, ok := spellRawTargetSpecsForObject(g, obj)
	if !ok || !specsHaveGate(specs) {
		return cardIndex
	}
	return gatedCardSlot(specs, castBranchForObject(obj), cardIndex)
}

// spellRawTargetSpecsForObject returns the full, ungated target-spec list of a
// resolving spell (gates intact), used only to compute the target-slot remap.
func spellRawTargetSpecsForObject(g *game.Game, obj *game.StackObject) ([]game.TargetSpec, bool) {
	if obj.Kind != game.StackSpell {
		return nil, false
	}
	card, ok := stackObjectSpellDef(g, obj)
	if !ok {
		return nil, false
	}
	if obj.Overloaded && card.Overload.Exists {
		card = overloadSpellDef(card)
	}
	return spellTargetSpecsRaw(card, obj.ChosenModes), true
}

// stackObjectSpellDef returns the selected face's effective copiable
// characteristics. Spell copies overlay their layer-1 CopyValues without
// mutating the physical source definition.
func stackObjectSpellDef(g *game.Game, obj *game.StackObject) (*game.CardDef, bool) {
	if obj == nil || obj.Kind != game.StackSpell {
		return nil, false
	}
	var def *game.CardDef
	var ok bool
	if obj.SourceTokenDef != nil {
		def, ok = obj.SourceTokenDef.FaceDef(obj.Face)
	} else {
		_, def, ok = cardInstanceFaceDef(g, obj.SourceID, obj.Face)
		if !ok && obj.SourceCardID != 0 {
			_, def, ok = cardInstanceFaceDef(g, obj.SourceCardID, obj.Face)
		}
	}
	if !ok || def == nil {
		return nil, false
	}
	if !obj.CopyValues.Exists {
		return def, true
	}
	effective := copyCardDef(def)
	applyCopyValuesToCardDef(effective, &obj.CopyValues.Val)
	return effective, true
}

// stackSpellCharacteristicsDef returns the characteristics other spells,
// abilities and rules see for a spell on the stack. A face-down spell exposes
// only its face-down characteristics (CR 708.2, 708.4), never the hidden card's
// colors, types, subtypes, supertypes or abilities; every other spell uses its
// effective selected face. Its supertypes, types and subtypes are the spell's
// effective type line (stackSpellTypeLine: characteristic-defining abilities,
// a bestowed cast and type-changing effects that apply to spells), so callers
// must not reapply those transforms or the color CDA after LayerColor.
// Resolution and the controller's own view still read the hidden card through
// stackObjectSpellDef.
func stackSpellCharacteristicsDef(g *game.Game, obj *game.StackObject) (*game.CardDef, bool) {
	var def *game.CardDef
	if obj != nil && obj.Kind == game.StackSpell && obj.FaceDown {
		def = faceDownStackSpellDef(obj)
	} else {
		var ok bool
		if def, ok = stackObjectSpellDef(g, obj); !ok {
			return nil, false
		}
	}
	effective := withSpellTypeLine(def, stackSpellTypeLine(g, obj, def))
	applyStackSpellTextLayer(g, obj.ID, effective)
	effective.Colors = spellColors(def)
	for _, effect := range orderContinuousEffects(spellEffectsInLayer(g, obj.ID, game.LayerColor)) {
		effective.Colors = applyColorLayer(effective.Colors, &effect)
	}
	if !obj.Copy {
		applyCardStickers(effective, g.CardStickers[obj.SourceID])
	}
	return effective, true
}
