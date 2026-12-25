package rules

import (
	"testing"

	"github.com/natefinch/council4/mtg/cards"
	"github.com/natefinch/council4/mtg/game"
	"github.com/natefinch/council4/mtg/game/action"
	"github.com/natefinch/council4/mtg/game/mana"
)

// Source review: pinned Oracle corpus SHA-256 6da9ced0e19bd384771ab8f14051cc45a8dc90302082b875fa6e039d2399a1b4. Entangling Vines (Oracle ID 51e7405e-a714-4c76-8913-10d626d2361e, printing f717a468-696c-4a84-b943-75046138f2bf) is {3}{G}, Enchantment — Aura: "Enchant tapped creature / Enchanted creature doesn't untap during its controller's untap step." The current record at https://api.scryfall.com/cards/f717a468-696c-4a84-b943-75046138f2bf and rulings at https://api.scryfall.com/cards/f717a468-696c-4a84-b943-75046138f2bf/rulings were fetched 2026-12-25; the card text matches the pin. Its two WotC rulings (2009-10-01) say it can only enchant/target tapped creatures, an untapped target at resolution makes the spell countered, and an enchanted creature becoming untapped puts the Aura into its owner's graveyard as a state-based action.
// Source review: Glimmerdust Nap (Oracle ID 8b476e35-77df-4332-b29d-8bf6f1bbbc3e, printing e05a4ce4-dbd5-4c47-8b40-c145c7f5d06c) is {2}{U}, Enchantment — Aura: "Enchant tapped creature / Enchanted creature doesn't untap during its controller's untap step." The current record at https://api.scryfall.com/cards/e05a4ce4-dbd5-4c47-8b40-c145c7f5d06c and rulings at https://api.scryfall.com/cards/e05a4ce4-dbd5-4c47-8b40-c145c7f5d06c/rulings were fetched 2026-12-25; its text matches the pin. Its three WotC rulings (2007-10-01) say it can only target tapped creatures, an untapped target makes the spell not resolve for having an illegal target, and an enchanted creature becoming untapped puts the Aura into its owner's graveyard as a state-based action.
// Source review: The repository rules pin is 2026-09-25 (testdata/card-preservation/corpus.json); the official Wizards TXT https://media.wizards.com/2026/downloads/MagicCompRules%2020260925.txt confirms that effective date. Read 303.4/a-c and 702.5a-b (Enchant defines the Aura spell's target and what it can enchant; illegal Aura attachments go to the graveyard as a state-based action), 601.2f-h and 608.2b/3c (determine/pay the spell's total cost, recheck targets, then put a resolving Aura onto the battlefield attached to its target), and 502.3-4 (the active player untaps permanents unless effects keep them from untapping; no player receives priority during that step).
func TestTappedCreatureAurasStopUntap(t *testing.T) {
	tests := []struct {
		name      string
		cardName  string
		oracleID  string
		generic   int
		colorMana mana.Color
	}{
		{name: "EntanglingVines", cardName: "Entangling Vines", oracleID: "51e7405e-a714-4c76-8913-10d626d2361e", generic: 3, colorMana: mana.G},
		{name: "GlimmerdustNap", cardName: "Glimmerdust Nap", oracleID: "8b476e35-77df-4332-b29d-8bf6f1bbbc3e", generic: 2, colorMana: mana.U},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			def, err := cards.NewDefaultRegistry().LookupOracleID(test.oracleID)
			if err != nil {
				t.Fatalf("default registry lookup for %s: %v", test.name, err)
			}
			if def.Name != test.cardName {
				t.Fatalf("Oracle ID lookup returned %q for %s", def.Name, test.name)
			}

			g := game.NewGame([game.NumPlayers]game.PlayerConfig{})
			engine := NewEngine(nil)
			tappedTarget := addCombatCreaturePermanentWithPower(g, game.Player2, 2)
			untappedTarget := addCombatCreaturePermanentWithPower(g, game.Player2, 2)
			tappedTarget.Tapped = true
			auraID := addCardToHand(g, game.Player1, def)
			g.Players[game.Player1].ManaPool.Add(mana.C, test.generic)
			g.Players[game.Player1].ManaPool.Add(test.colorMana, 1)
			setMainPhasePriority(g, game.Player1)

			untappedTargetCast := action.CastSpell(
				auraID,
				[]game.Target{game.PermanentTarget(untappedTarget.ObjectID)},
				0,
				nil,
			)
			if containsAction(engine.legalActions(g, game.Player1), untappedTargetCast) {
				t.Fatalf("%s could target an untapped creature", def.Name)
			}

			cast := action.CastSpell(
				auraID,
				[]game.Target{game.PermanentTarget(tappedTarget.ObjectID)},
				0,
				nil,
			)
			if !containsAction(engine.legalActions(g, game.Player1), cast) ||
				!engine.applyAction(g, game.Player1, cast) {
				t.Fatalf("%s could not be cast targeting a tapped creature", def.Name)
			}
			if remaining := g.Players[game.Player1].ManaPool.Total(); remaining != 0 {
				t.Fatalf("%s left %d mana after paying its printed cost", def.Name, remaining)
			}

			engine.resolveTopOfStack(g, &TurnLog{})
			aura, ok := findPermanentByCardID(g, auraID)
			if !ok || !aura.AttachedTo.Exists || aura.AttachedTo.Val != tappedTarget.ObjectID {
				t.Fatalf("%s did not enter attached to its targeted creature", def.Name)
			}

			addCardToLibrary(g, game.Player2, &game.CardDef{
				CardFace: game.CardFace{Name: "Untap-step draw"},
			})
			g.Turn.ActivePlayer = game.Player2
			g.Turn.PriorityPlayer = game.Player2
			engine.runBeginningPhase(g, [game.NumPlayers]PlayerAgent{}, &TurnLog{})
			if !tappedTarget.Tapped {
				t.Fatalf("%s allowed its enchanted creature to untap during its controller's untap step", def.Name)
			}
		})
	}
}
