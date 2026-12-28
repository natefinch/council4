package game

import (
	"strings"
	"testing"
)

func TestValidatePonderPrimitives(t *testing.T) {
	t.Parallel()
	for _, test := range []struct {
		name      string
		primitive Primitive
		wantError string
	}{
		{
			name: "reorder",
			primitive: ReorderLibraryTop{
				Player: ControllerReference(),
				Amount: Fixed(3),
			},
		},
		{
			name:      "shuffle",
			primitive: ShuffleLibrary{Player: ControllerReference()},
		},
		{
			name: "zero reorder",
			primitive: ReorderLibraryTop{
				Player: ControllerReference(),
				Amount: Fixed(0),
			},
			wantError: "positive number",
		},
		{
			name:      "missing reorder player",
			primitive: ReorderLibraryTop{Amount: Fixed(3)},
			wantError: "player reference",
		},
		{
			name:      "missing shuffle player",
			primitive: ShuffleLibrary{},
			wantError: "player reference",
		},
	} {
		t.Run(test.name, func(t *testing.T) {
			t.Parallel()
			err := ValidateInstructionSequence([]Instruction{{Primitive: test.primitive}})
			if test.wantError == "" {
				if err != nil {
					t.Fatalf("ValidateInstructionSequence() error = %v", err)
				}
				return
			}
			if err == nil || !strings.Contains(err.Error(), test.wantError) {
				t.Fatalf("ValidateInstructionSequence() error = %v, want containing %q", err, test.wantError)
			}
		})
	}
}

func TestValidateReorderLibraryTopChooser(t *testing.T) {
	targets := []TargetSpec{{Allow: TargetAllowPlayer, MinTargets: 1, MaxTargets: 1}}
	for _, tc := range []struct {
		name      string
		chooser   PlayerReference
		wantError string
	}{
		{name: "implicit library player"},
		{name: "explicit controller", chooser: ControllerReference()},
		{name: "undeclared chooser target", chooser: TargetPlayerReference(1), wantError: "target index"},
		{name: "incompatible captured controller", chooser: CapturedTargetControllerReference(0), wantError: "incompatible target kind"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			err := ValidateInstructionSequence([]Instruction{{Primitive: ReorderLibraryTop{
				Amount: Fixed(3), Player: TargetPlayerReference(0), Chooser: tc.chooser,
			}}}, targets)
			if tc.wantError == "" {
				if err != nil {
					t.Fatal(err)
				}
			} else if err == nil || !strings.Contains(err.Error(), tc.wantError) {
				t.Fatalf("validation error = %v, want %q", err, tc.wantError)
			}
		})
	}
}
