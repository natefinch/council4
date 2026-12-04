package game

// Prepare makes Object become prepared if it has a prepare spell and isn't
// already prepared. The designation makes that spell's copy available to cast.
type Prepare struct {
	Object ObjectReference
}

func (Prepare) Kind() PrimitiveKind { return PrimitivePrepare }
func (Prepare) isPrimitive()        {}
func (Prepare) instructionRefs() primitiveRefs {
	return primitiveRefs{}
}
func (p Prepare) validatePrimitive(targets []TargetSpec, checkTargets bool) error {
	return validateObjectReference(p.Object, targets, checkTargets)
}
