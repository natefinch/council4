package rules

import (
	"testing"

	"github.com/natefinch/council4/mtg/cards"
	"github.com/natefinch/council4/mtg/game"
	"github.com/natefinch/council4/mtg/game/action"
	"github.com/natefinch/council4/mtg/game/mana"
	"github.com/natefinch/council4/mtg/game/types"
)

const rootsTestOracleID = "0dcee3a3-6cb1-45ce-958c-1f57ced80be4"

// Source review: pinned Oracle corpus SHA-256 6da9ced0e19bd384771ab8f14051cc45a8dc90302082b875fa6e039d2399a1b4; Roots Oracle ID 0dcee3a3-6cb1-45ce-958c-1f57ced80be4, printing revision e10e40f1-2212-402b-a1b6-31c75a2aa816. The current Scryfall printing fetched 2026-12-25 matches the pinned {3}{G} Enchantment — Aura text exactly: “Enchant creature without flying / When this Aura enters, tap enchanted creature. / Enchanted creature doesn't untap during its controller's untap step.” Rulings URL https://api.scryfall.com/cards/e10e40f1-2212-402b-a1b6-31c75a2aa816/rulings fetched 2026-12-25 returned {"object":"list","has_more":false,"data":[]} (no rulings).
// Official Wizards Comprehensive Rules, edition effective 2026-11-06, verified on https://magic.wizards.com/en/rules; read https://media.wizards.com/2026/downloads/MagicCompRules%2020261106.txt, 303.4 and 303.4a-c, 601.2c, 608.2b, 608.3b, 603.2-3, 702.5a-b, 701.26a, and 502.3. These require a legal Enchant target when casting, entry attached to the legal target, a separate triggered ability when the Aura enters that later taps the enchanted creature, and a static restriction preventing its untap-step untap.
func TestRootsEntersTapsAndPinsNonflyingCreature(t *testing.T) {
	t.Run("Roots", func(t *testing.T) {
		def, err := cards.NewDefaultRegistry().LookupOracleID(rootsTestOracleID)
		if err != nil {
			t.Fatalf("default registry lookup for Roots: %v", err)
		}
		if def.Name != "Roots" {
			t.Fatalf("Oracle ID lookup returned %q, want Roots", def.Name)
		}

		g := game.NewGame([game.NumPlayers]game.PlayerConfig{})
		engine := NewEngine(nil)
		target := addCombatCreaturePermanentWithPower(g, game.Player2, 2)
		flyer := addCombatPermanent(g, game.Player2, &game.CardDef{CardFace: game.CardFace{
			Name:            "Flying target",
			Types:           []types.Card{types.Creature},
			StaticAbilities: []game.StaticAbility{game.FlyingStaticBody},
		}})
		auraID := addCardToHand(g, game.Player1, def)
		g.Players[game.Player1].ManaPool.Add(mana.C, 3)
		g.Players[game.Player1].ManaPool.Add(mana.G, 1)
		setMainPhasePriority(g, game.Player1)

		flyingTarget := action.CastSpell(auraID, []game.Target{game.PermanentTarget(flyer.ObjectID)}, 0, nil)
		if containsAction(engine.legalActions(g, game.Player1), flyingTarget) {
			t.Fatal("Roots could target a creature with flying")
		}
		cast := action.CastSpell(auraID, []game.Target{game.PermanentTarget(target.ObjectID)}, 0, nil)
		if !containsAction(engine.legalActions(g, game.Player1), cast) || !engine.applyAction(g, game.Player1, cast) {
			t.Fatal("Roots could not be cast targeting the nonflying creature")
		}
		if got := g.Players[game.Player1].ManaPool.Total(); got != 0 {
			t.Fatalf("mana remaining after Roots cast = %d, want 0 after paying {3}{G}", got)
		}

		engine.resolveTopOfStack(g, &TurnLog{})
		aura, ok := findPermanentByCardID(g, auraID)
		if !ok || !aura.AttachedTo.Exists || aura.AttachedTo.Val != target.ObjectID {
			t.Fatal("Roots did not enter attached to its targeted creature")
		}
		if !engine.putTriggeredAbilitiesOnStack(g) {
			t.Fatal("Roots's enters-the-battlefield trigger was not put on the stack")
		}
		engine.resolveTopOfStack(g, &TurnLog{})
		if !target.Tapped {
			t.Fatal("Roots's entry trigger did not tap the enchanted creature")
		}

		addCardToLibrary(g, game.Player2, &game.CardDef{CardFace: game.CardFace{Name: "Draw step card"}})
		g.Turn.ActivePlayer = game.Player2
		g.Turn.PriorityPlayer = game.Player2
		engine.runBeginningPhase(g, [game.NumPlayers]PlayerAgent{}, &TurnLog{})
		if !target.Tapped {
			t.Fatal("Roots allowed its enchanted creature to untap during its controller's untap step")
		}
	})
}
