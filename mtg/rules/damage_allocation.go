package rules

import "github.com/natefinch/council4/mtg/game"

// announceDamageAllocations runs after all targets are chosen and before costs
// are locked or paid. Inactive gates reserve spec indices but get no receipt.
func (e *Engine) announceDamageAllocations(g *game.Game, obj *game.StackObject, face *game.CardDef, agents [game.NumPlayers]PlayerAgent, log *TurnLog) bool {
	specs := spellTargetSpecsInFrame(g, face, obj.ChosenModes, castBranchForObject(obj))
	if len(specs) != len(obj.TargetCounts) {
		return false
	}
	start := 0
	for i, spec := range specs {
		n := obj.TargetCounts[i]
		end := start + n
		if spec.DamageDivision != 0 {
			if n > spec.DamageDivision || spec.DamageDivision < 1 {
				return false
			}
			if obj.DamageAllocations == nil {
				obj.DamageAllocations = make([][]int, len(specs))
			}
			// With zero targets (CR 107.1c), there is nothing to divide.
			shares := []int{}
			if n > 0 {
				options := make([]game.ChoiceOption, n)
				for j, target := range obj.Targets[start:end] {
					if target.Kind != game.TargetPermanent && target.Kind != game.TargetPlayer {
						return false
					}
					options[j] = game.ChoiceOption{Index: j, Label: dividedTargetLabel(g, target), Targets: []game.Target{target}}
				}
				shares = e.chooseDamageAllocation(g, obj.Controller, spec.DamageDivision, options, agents, log)
			}
			obj.DamageAllocations[i] = shares
		}
		start = end
	}
	return true
}

func (e *Engine) chooseDamageAllocation(g *game.Game, player game.PlayerID, total int, options []game.ChoiceOption, agents [game.NumPlayers]PlayerAgent, log *TurnLog) []int {
	selected := e.chooseChoice(g, agents, game.ChoiceRequest{
		Kind:             game.ChoiceDamageAllocation,
		Player:           player,
		Prompt:           "Divide damage among the chosen targets.",
		Options:          options,
		MinChoices:       total,
		MaxChoices:       total,
		DefaultSelection: defaultDividedAllocation(total, len(options)),
	}, log)
	shares := make([]int, len(options))
	for _, index := range selected {
		shares[index]++
	}
	return shares
}

func announcedDamageAllocation(obj *game.StackObject, specIndex int) []int {
	if specIndex >= 0 && specIndex < len(obj.DamageAllocations) {
		return obj.DamageAllocations[specIndex]
	}
	return nil
}
