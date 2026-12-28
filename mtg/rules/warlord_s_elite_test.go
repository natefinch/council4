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
// Warlord's Elite (Oracle ID ee2c8714-6e85-4eb5-9bd6-057b6abfb136; printing
// 1873cc9e-30b6-498e-b008-9d11a8bbf9b9) as {2}{W}, Creature — Human Soldier,
// 4/4, “As an additional cost to cast this spell, tap two untapped artifacts,
// creatures, and/or lands you control.”
// Its Scryfall rulings URI,
// https://api.scryfall.com/cards/1873cc9e-30b6-498e-b008-9d11a8bbf9b9/rulings,
// returned an empty list (retrieved 2026-12-28).
// Official WotC Comprehensive Rules effective November 6, 2026, currently
// linked from https://magic.wizards.com/en/rules (TXT:
// https://media.wizards.com/2026/downloads/MagicCompRules%2020261106.txt);
// read 107.5, 118.3, 118.8, 302.6, 601.2b, 601.2f-h, and 701.26a. Additional
// costs are announced and paid with the spell, must be paid fully, and can tap
// only untapped permanents; summoning sickness does not prohibit paying this
// non-activated-ability cost.
func TestAuthoredWarlordsEliteScenario(t *testing.T) {
	t.Run("WarlordsElite", func(t *testing.T) {
		registry := cards.NewDefaultRegistry()
		def, err := registry.LookupOracleID("ee2c8714-6e85-4eb5-9bd6-057b6abfb136")
		if err != nil || def == nil || def.Name != "Warlord's Elite" {
			t.Fatalf("checked Warlord's Elite identity lookup = %v, %v", def, err)
		}

		g := mainPhaseGame(game.Player1)
		setMainPhasePriority(g, game.Player1)
		engine := NewEngineWithPrograms(nil, registry.Programs())
		card := addCardToHand(g, game.Player1, def)
		artifact := addTapCostFixture(g, game.Player1, "Unchosen artifact", types.Artifact)
		creature := addTapCostFixture(g, game.Player1, "Unchosen creature", types.Creature)
		multi := addTapCostFixture(g, game.Player1, "Artifact creature", types.Artifact, types.Creature)
		land := addTapCostFixture(g, game.Player1, "Land", types.Land)
		g.Players[game.Player1].ManaPool.Add(mana.C, 2)
		g.Players[game.Player1].ManaPool.Add(mana.W, 1)

		chosen := []game.Target{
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
			t.Fatalf("Warlord payment did not offer chosen permanent %v: %+v", chosen[nextChoice], request)
			return request.DefaultSelection
		}}
		cast := action.CastSpell(card, nil, 0, nil)
		if !engine.applyActionWithChoices(g, game.Player1, cast, reboundKickerAgents(agent), &TurnLog{}) || nextChoice != len(chosen) {
			t.Fatalf("Warlord's Elite could not be cast with its two selected taps (choices=%d)", nextChoice)
		}
		if artifact.Tapped || creature.Tapped || !multi.Tapped || !land.Tapped {
			t.Fatal("Warlord's Elite did not tap only the chosen artifact creature and land")
		}
		if !g.Players[game.Player1].ManaPool.IsEmpty() {
			t.Fatal("Warlord's Elite did not spend {2}{W}")
		}

		engine.resolveTopOfStack(g, &TurnLog{})
		elite := permanentForCard(g, card)
		if elite == nil {
			t.Fatal("Warlord's Elite did not resolve onto the battlefield")
		}
		assertPowerToughness(t, g, elite, 4, 4)
	})
}
