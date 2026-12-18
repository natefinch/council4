package rules

import (
	"strings"
	"testing"

	"github.com/natefinch/council4/mtg/cards"
	cardd "github.com/natefinch/council4/mtg/cards/d"
	"github.com/natefinch/council4/mtg/game"
	"github.com/natefinch/council4/mtg/game/action"
	"github.com/natefinch/council4/mtg/game/id"
	"github.com/natefinch/council4/mtg/game/mana"
)

// Source review: pinned Oracle corpus 6da9ced0e19bd384771ab8f14051cc45a8dc90302082b875fa6e039d2399a1b4,
// printing revision 316a78af-a991-4a5e-bdc2-f39947b89bb2; live Scryfall card response
// retrieved 2026-12-18 matched the exact {2}{R} Instant — Arcane Oracle text. Its
// rulings URI https://api.scryfall.com/cards/316a78af-a991-4a5e-bdc2-f39947b89bb2/rulings
// returned seven entries: three dated 2021-03-19 on switch-layer/timing behavior and
// four dated 2013-06-07 on splice disclosure, targets, and legality. Full responses
// are retained in .cardwork/source-review/strange-inversion-{card,rulings}.json.
// Read the official Wizards Comprehensive Rules effective 2026-09-25 at
// https://media.wizards.com/2026/downloads/MagicCompRules%2020260925.txt; verified
// copy .cardwork/MagicCompRules-20260925.txt (SHA-256 8d860e451f20f38865b725b42d82feb714c725373dd8f3b32b8652b3eeb070ca).
// Sections 115.1a, 601.2a-c/f-h, 608.2b, 611.2a/c, 613.1g/4a-d/5, and 702.47a-e
// require a cast-time creature target, splice reveal and additional payment, target
// revalidation, a turn-long effect in layer 7d, and spliced text resolving with its
// own targets after the host spell's text.
func TestStrangeInversionSwitchesTargetCreaturePowerAndToughnessAndSplicesOntoArcane(t *testing.T) {
	t.Run("Strange_Inversion", func(t *testing.T) {
		registry := cards.NewDefaultRegistry()
		def, err := registry.LookupOracleID("540f8779-cf29-4582-8b7f-95ebcae92925")
		if err != nil {
			t.Fatal(err)
		}
		if def.Name != "Strange Inversion" {
			t.Fatalf("Oracle identity resolved to %q, want Strange Inversion", def.Name)
		}

		g := game.NewGame([game.NumPlayers]game.PlayerConfig{})
		engine := NewEngine(nil)
		target := addCreatureWithPowerToughness(g, game.Player2, 2, 5)
		spellID := addCardToHand(g, game.Player1, def)
		g.Players[game.Player1].ManaPool.Add(mana.C, 2)
		g.Players[game.Player1].ManaPool.Add(mana.R, 1)
		setMainPhasePriority(g, game.Player1)

		if !engine.applyAction(g, game.Player1,
			action.CastSpell(spellID, []game.Target{game.PermanentTarget(target.ObjectID)}, 0, nil),
		) {
			t.Fatal("could not cast Strange Inversion targeting a creature")
		}
		spell, ok := g.Stack.Peek()
		if !ok || spell.ManaSpentToCast != 3 || g.Players[game.Player1].ManaPool.Total() != 0 {
			t.Fatalf("direct cast did not pay {2}{R}: spell=%+v mana=%d", spell, g.Players[game.Player1].ManaPool.Total())
		}
		engine.resolveTopOfStack(g, &TurnLog{})
		if got := effectivePower(g, target); got != 5 {
			t.Fatalf("target power after Strange Inversion = %d, want 5", got)
		}
		if got, available := effectiveToughness(g, target); !available || got != 2 {
			t.Fatalf("target toughness after Strange Inversion = %d (available %t), want 2", got, available)
		}
		engine.runEndingPhase(g, [game.NumPlayers]PlayerAgent{})
		if got := effectivePower(g, target); got != 2 {
			t.Fatalf("target power after turn ends = %d, want 2", got)
		}
		if got, available := effectiveToughness(g, target); !available || got != 5 {
			t.Fatalf("target toughness after turn ends = %d (available %t), want 5", got, available)
		}

		g = game.NewGame([game.NumPlayers]game.PlayerConfig{})
		engine = NewEngine(nil)
		target = addCreatureWithPowerToughness(g, game.Player2, 2, 5)
		hostID := addCardToHand(g, game.Player1, cardd.DesperateRitual())
		spliceID := addCardToHand(g, game.Player1, def)
		g.Players[game.Player1].ManaPool.Add(mana.C, 2)
		g.Players[game.Player1].ManaPool.Add(mana.R, 2)
		setMainPhasePriority(g, game.Player1)
		agent := &strangeInversionSpliceAgent{targetID: target.ObjectID}
		var agents [game.NumPlayers]PlayerAgent
		agents[game.Player1] = agent

		if !engine.applyActionWithChoices(g, game.Player1,
			action.CastSpell(hostID, nil, 0, nil), agents, &TurnLog{},
		) {
			t.Fatal("could not cast an Arcane spell with Strange Inversion spliced onto it")
		}
		host, ok := g.Stack.Peek()
		if !ok || len(host.SplicedContent) != 1 {
			t.Fatalf("Arcane host has %d spliced effects, want 1", len(host.SplicedContent))
		}
		if g.Players[game.Player1].ManaPool.Total() != 0 {
			t.Fatalf("host plus splice left %d mana, want the full {1}{R} + {1}{R} payment", g.Players[game.Player1].ManaPool.Total())
		}
		if !g.Players[game.Player1].Hand.Contains(spliceID) {
			t.Fatal("Strange Inversion left its owner's hand when spliced")
		}
		if !agent.spliceChosen || !agent.targetChosen {
			t.Fatalf("agent choices: splice=%t target=%t; want both choices made", agent.spliceChosen, agent.targetChosen)
		}

		engine.resolveTopOfStack(g, &TurnLog{})
		if got := effectivePower(g, target); got != 5 {
			t.Fatalf("spliced Strange Inversion target power = %d, want 5", got)
		}
		if got, available := effectiveToughness(g, target); !available || got != 2 {
			t.Fatalf("spliced Strange Inversion target toughness = %d (available %t), want 2", got, available)
		}
	})
}

type strangeInversionSpliceAgent struct {
	targetID     id.ID
	spliceChosen bool
	targetChosen bool
}

func (*strangeInversionSpliceAgent) ChooseAction(PlayerObservation, []action.Action) action.Action {
	return action.Pass()
}

func (a *strangeInversionSpliceAgent) ChooseChoice(_ PlayerObservation, request game.ChoiceRequest) []int {
	if strings.HasPrefix(request.Prompt, "Choose a card to splice onto this Arcane spell") {
		for _, option := range request.Options {
			if strings.Contains(option.Label, "Strange Inversion") {
				a.spliceChosen = true
				return []int{option.Index}
			}
		}
		return nil
	}
	if request.Kind == game.ChoiceTarget {
		for _, option := range request.Options {
			if len(option.Targets) == 1 && option.Targets[0] == game.PermanentTarget(a.targetID) {
				a.targetChosen = true
				return []int{option.Index}
			}
		}
	}
	return request.DefaultSelection
}
