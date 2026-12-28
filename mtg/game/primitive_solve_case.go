package game

// SolveCase makes the source permanent solved (CR 720.3a). Use it in the
// controller's beginning-of-end-step trigger with an InterveningCondition
// that requires SourceSolved to be false and checks the printed condition.
type SolveCase struct{}

func (SolveCase) Kind() PrimitiveKind { return PrimitiveSolveCase }
func (SolveCase) isPrimitive()        {}
func (SolveCase) instructionRefs() primitiveRefs {
	return primitiveRefs{}
}
func (SolveCase) validatePrimitive([]TargetSpec, bool) error { return nil }
