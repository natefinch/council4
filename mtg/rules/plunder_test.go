package rules

import (
	"testing"

	"github.com/natefinch/council4/mtg/cards"
	"github.com/natefinch/council4/mtg/game"
	"github.com/natefinch/council4/mtg/game/action"
	"github.com/natefinch/council4/mtg/game/mana"
	"github.com/natefinch/council4/mtg/game/types"
)

// Source review: pinned Oracle 8a515f67-f868-494b-8bd7-de63fe14477b,
// Time Spiral printing 79cff220-b1a6-4da6-b765-25a583b33de2; current Scryfall
// card text matches the pin (checked 2026-12-26). The printing's rulings URL,
// https://api.scryfall.com/cards/79cff220-b1a6-4da6-b765-25a583b33de2/rulings,
// returned 13 WotC rulings (2024-02-02), including suspend's three abilities,
// the no-stack special action, timing for its triggered cast, and target
// selection when the card is cast.
// Official Comprehensive Rules effective November 6, 2026, verified current at
// https://magic.wizards.com/en/rules; TXT:
// https://media.wizards.com/2026/downloads/MagicCompRules%2020261106.txt
// (SHA-256 524f5195a1e5f54bb13c735edf399ac717a4458e2713f398d1a3e6877186b829).
// Read 115.1/115.1a and 601.2c (targets are declared when casting),
// 116.2f and 702.62a-d (suspend timing, payment, counters, and optional free
// cast after the last counter), 503.1/503.1a (upkeep), and 701.8a (destroy
// moves the permanent to its owner's graveyard).
func TestPlunderDestroysTargetArtifactOrLand(t *testing.T) {
	t.Run("Plunder", func(t *testing.T) {
		registry := cards.NewDefaultRegistry()
		plunder, err := registry.LookupOracleID("8a515f67-f868-494b-8bd7-de63fe14477b")
		if err != nil {
			t.Fatalf("exact Plunder lookup failed: %v", err)
		}
		if plunder.Name != "Plunder" {
			t.Fatalf("exact Oracle lookup returned %q, want Plunder", plunder.Name)
		}

		// Cast Plunder normally, paying {4}{R}, to destroy an artifact.
		g := game.NewGame([game.NumPlayers]game.PlayerConfig{})
		artifact := addCombatPermanent(g, game.Player2, &game.CardDef{CardFace: game.CardFace{
			Name:  "Plunder scenario artifact",
			Types: []types.Card{types.Artifact},
		}})
		cardID := addCardToHand(g, game.Player1, plunder)
		g.Players[game.Player1].ManaPool.Add(mana.C, 4)
		g.Players[game.Player1].ManaPool.Add(mana.R, 1)
		setMainPhasePriority(g, game.Player1)
		engine := NewEngine(nil)
		artifactTarget := game.PermanentTarget(artifact.ObjectID)
		if !engine.applyAction(g, game.Player1, action.CastSpell(cardID, []game.Target{artifactTarget}, 0, nil)) {
			t.Fatal("Plunder could not be cast for {4}{R} targeting an artifact")
		}
		spell, ok := g.Stack.Peek()
		if !ok || len(spell.Targets) != 1 || spell.Targets[0] != artifactTarget {
			t.Fatalf("normal Plunder targets = %+v, want the chosen artifact", spell)
		}
		if spell.ManaSpentToCast != 5 || g.Players[game.Player1].ManaPool.Total() != 0 {
			t.Fatalf("normal Plunder payment = %d, remaining mana = %d; want {4}{R} paid",
				spell.ManaSpentToCast, g.Players[game.Player1].ManaPool.Total())
		}
		engine.resolveTopOfStack(g, &TurnLog{})
		if !g.Players[game.Player2].Graveyard.Contains(artifact.CardInstanceID) ||
			!g.Players[game.Player1].Graveyard.Contains(cardID) {
			t.Fatal("normal Plunder did not destroy the artifact and finish in its owner's graveyard")
		}

		// Choose the suspend route, pay {1}{R}, remove four upkeep counters,
		// then choose a land as the target of the free cast.
		var land *game.Permanent
		suspendAgent := &suspendTargetAgent{}
		suspendedGame, suspendedEngine, suspendedCardID, suspendedSpell := suspendFamilyCastWithSetup(
			t, "Plunder", "8a515f67-f868-494b-8bd7-de63fe14477b", 4,
			[]mana.Color{mana.C, mana.R}, suspendAgent,
			func(g *game.Game) {
				land = addCombatPermanent(g, game.Player2, &game.CardDef{CardFace: game.CardFace{
					Name:  "Plunder scenario land",
					Types: []types.Card{types.Land},
				}})
				suspendAgent.target = game.PermanentTarget(land.ObjectID)
			},
		)
		landTarget := game.PermanentTarget(land.ObjectID)
		if len(suspendedSpell.Targets) != 1 || suspendedSpell.Targets[0] != landTarget {
			t.Fatalf("suspend-cast Plunder targets = %+v, want the chosen land", suspendedSpell.Targets)
		}
		if suspendedSpell.ManaSpentToCast != 0 || !suspendedSpell.Suspend {
			t.Fatalf("suspend-cast Plunder = %+v, want a free cast from suspend", suspendedSpell)
		}
		suspendedEngine.resolveTopOfStack(suspendedGame, &TurnLog{})
		if !suspendedGame.Players[game.Player2].Graveyard.Contains(land.CardInstanceID) ||
			!suspendedGame.Players[game.Player1].Graveyard.Contains(suspendedCardID) {
			t.Fatal("suspend-cast Plunder did not destroy the land and finish in its owner's graveyard")
		}
	})
}
