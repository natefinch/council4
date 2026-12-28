package game

import (
	"testing"

	"github.com/natefinch/council4/mtg/game/types"
	"github.com/natefinch/council4/opt"
)

func TestValidateBalanceEqualizationShapes(t *testing.T) {
	lands := Selection{RequiredTypes: []types.Card{types.Land}}
	fewestLands := Dynamic(DynamicAmount{Kind: DynamicAmountFewestPermanentsControlled, Selection: &lands})
	fewestHand := Dynamic(DynamicAmount{Kind: DynamicAmountFewestCardsInHand})
	valid := []Instruction{
		{Primitive: KeepPermanents{PlayerGroup: AllPlayersReference(), AffectedSelection: lands, Keep: fewestLands}},
		{Primitive: Discard{PlayerGroup: AllPlayersReference(), KeepInHand: true, Amount: fewestHand}},
		{Primitive: KeepPermanents{PlayerGroup: AllPlayersReference(), MaxTotalPower: opt.Val(4)}},
	}
	if err := ValidateInstructionSequence(valid, nil); err != nil {
		t.Fatalf("ValidateInstructionSequence() error = %v", err)
	}

	yourLands := Selection{RequiredTypes: []types.Card{types.Land}, Controller: ControllerYou}
	invalid := map[string]Primitive{
		"controller-restricted fewest count": KeepPermanents{
			PlayerGroup: AllPlayersReference(),
			Keep:        Dynamic(DynamicAmount{Kind: DynamicAmountFewestPermanentsControlled, Selection: &yourLands}),
		},
		"keep-in-hand entire hand":    Discard{PlayerGroup: AllPlayersReference(), KeepInHand: true, EntireHand: true},
		"keep-in-hand at random":      Discard{PlayerGroup: AllPlayersReference(), KeepInHand: true, AtRandom: true, Amount: fewestHand},
		"keep-in-hand publish link":   Discard{Player: ControllerReference(), KeepInHand: true, PublishLinked: "kept", Amount: fewestHand},
		"negative power cap":          KeepPermanents{PlayerGroup: AllPlayersReference(), MaxTotalPower: opt.Val(-1)},
		"power cap and count":         KeepPermanents{PlayerGroup: AllPlayersReference(), MaxTotalPower: opt.Val(4), Keep: Fixed(2)},
		"power cap and up-to":         KeepPermanents{PlayerGroup: AllPlayersReference(), MaxTotalPower: opt.Val(4), UpTo: true},
		"power cap and dynamic count": KeepPermanents{PlayerGroup: AllPlayersReference(), MaxTotalPower: opt.Val(4), Keep: fewestLands},
	}
	for name, primitive := range invalid {
		if err := ValidateInstructionSequence([]Instruction{{Primitive: primitive}}, nil); err == nil {
			t.Errorf("%s: ValidateInstructionSequence() accepted an invalid shape", name)
		}
	}
}
