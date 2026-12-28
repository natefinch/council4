package rules

import (
	"slices"
	"testing"

	"github.com/natefinch/council4/mtg/cards"
	"github.com/natefinch/council4/mtg/game"
	"github.com/natefinch/council4/mtg/game/action"
	"github.com/natefinch/council4/mtg/game/mana"
	"github.com/natefinch/council4/mtg/game/types"
)

// Source review: pinned Oracle corpus SHA-256
// 6da9ced0e19bd384771ab8f14051cc45a8dc90302082b875fa6e039d2399a1b4 identifies
// Guardian of the Great Door (Oracle ID 18ba355d-a25f-4a5d-b734-11739b0b86af;
// printing a86f3cb2-7822-4c19-bd84-cea177e5b6e9) as {W}{W}, Creature — Angel,
// 4/4, “As an additional cost to cast this spell, tap four untapped artifacts,
// creatures, and/or lands you control. Flying”.
// Its Scryfall rulings URI, https://api.scryfall.com/cards/a86f3cb2-7822-4c19-bd84-cea177e5b6e9/rulings,
// returned the WotC ruling published 2023-11-10: any four untapped artifacts,
// creatures, and/or lands you control may be tapped, including creatures not
// continuously controlled since your most recent turn began (retrieved
// 2026-12-28).
// Official WotC Comprehensive Rules effective November 6, 2026, currently
// linked from https://magic.wizards.com/en/rules (TXT:
// https://media.wizards.com/2026/downloads/MagicCompRules%2020261106.txt);
// read 107.5, 118.3, 118.8, 302.6, 601.2b, 601.2f-h, and 701.26a. Additional
// costs are announced and paid with the spell, must be paid fully, and can tap
// only untapped permanents; summoning sickness does not prohibit paying this
// non-activated-ability cost.
func TestAuthoredGuardianOfTheGreatDoorScenario(t *testing.T) {
	t.Run("GuardianOfTheGreatDoor", func(t *testing.T) {
		registry := cards.NewDefaultRegistry()
		def, err := registry.LookupOracleID("18ba355d-a25f-4a5d-b734-11739b0b86af")
		if err != nil || def == nil || def.Name != "Guardian of the Great Door" {
			t.Fatalf("checked Guardian identity lookup = %v, %v", def, err)
		}

		g := mainPhaseGame(game.Player1)
		setMainPhasePriority(g, game.Player1)
		engine := NewEngineWithPrograms(nil, registry.Programs())
		card := addCardToHand(g, game.Player1, def)
		artifact := addTapCostFixture(g, game.Player1, "Artifact", types.Artifact)
		creature := addTapCostFixture(g, game.Player1, "New creature", types.Creature)
		creature.SummoningSick = true
		land := addTapCostFixture(g, game.Player1, "Land", types.Land)
		multi := addTapCostFixture(g, game.Player1, "Artifact creature", types.Artifact, types.Creature)
		unchosen := addTapCostFixture(g, game.Player1, "Unchosen land", types.Land)
		g.Players[game.Player1].ManaPool.Add(mana.W, 2)

		chosen := []game.Target{
			game.PermanentTarget(artifact.ObjectID),
			game.PermanentTarget(creature.ObjectID),
			game.PermanentTarget(land.ObjectID),
			game.PermanentTarget(multi.ObjectID),
		}
		nextChoice := 0
		agent := &controlScript{choice: func(_ PlayerObservation, request game.ChoiceRequest) []int {
			if request.Kind != game.ChoicePayment || nextChoice >= len(chosen) {
				return request.DefaultSelection
			}
			for _, option := range request.Options {
				if slices.Equal(option.Targets, chosen[nextChoice:nextChoice+1]) {
					nextChoice++
					return []int{option.Index}
				}
			}
			t.Fatalf("Guardian payment did not offer chosen permanent %v: %+v", chosen[nextChoice], request)
			return request.DefaultSelection
		}}
		cast := action.CastSpell(card, nil, 0, nil)
		if !engine.applyActionWithChoices(g, game.Player1, cast, reboundKickerAgents(agent), &TurnLog{}) || nextChoice != len(chosen) {
			t.Fatalf("Guardian could not be cast with its four selected taps (choices=%d)", nextChoice)
		}
		for _, permanent := range []*game.Permanent{artifact, creature, land, multi} {
			if !permanent.Tapped {
				t.Fatalf("Guardian's additional cost did not tap selected permanent %v", permanent.ObjectID)
			}
		}
		if unchosen.Tapped || !g.Players[game.Player1].ManaPool.IsEmpty() {
			t.Fatal("Guardian payment tapped the unchosen land or failed to spend {W}{W}")
		}

		engine.resolveTopOfStack(g, &TurnLog{})
		guardian := permanentForCard(g, card)
		if guardian == nil {
			t.Fatal("Guardian of the Great Door did not resolve onto the battlefield")
		}
		assertPowerToughness(t, g, guardian, 4, 4)
		if !hasKeyword(g, guardian, game.Flying) {
			t.Fatal("Guardian of the Great Door did not have flying after resolving")
		}
	})
}
