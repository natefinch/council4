package rules

// Source review: pinned Oracle 04647861-0023-432b-9b24-77264f11e470, printing aa51adee-b343-4a03-8fa0-0d86244db5b7; pinned text and current Scryfall card endpoint verified 2026-12-18, rulings endpoint https://api.scryfall.com/cards/aa51adee-b343-4a03-8fa0-0d86244db5b7/rulings returned no rulings. Oracle: "Enchant creature / Enchanted creature gets +2/+2. / Ripple 4 (When you cast this spell, you may reveal the top four cards of your library. You may cast spells with the same name as this spell from among those cards without paying their mana costs. Put the rest on the bottom of your library.)" Official Comprehensive Rules effective 2026-11-06, https://media.wizards.com/2026/downloads/MagicCompRules%2020261106.txt (verified local copy read from the retained handoff at .cardwork/MagicCompRules-20261106.txt): read 702.60a, 603.2-3, 601.2a-i, 118.9a-d, 608.2g, 702.5a, 115.1b, 303.4a-g, and 613.4c. These require a cast-triggered, optional Ripple reveal/cast sequence during trigger resolution, a target-creature Aura spell, attachment on resolution, and a +2/+2 layer-7c effect.

import (
	"testing"

	"github.com/natefinch/council4/mtg/cards/authored"
	"github.com/natefinch/council4/mtg/game"
	"github.com/natefinch/council4/mtg/game/action"
	"github.com/natefinch/council4/mtg/game/mana"
	"github.com/natefinch/council4/mtg/game/types"
	"github.com/natefinch/council4/opt"
)

func TestSurgingMightScenario(t *testing.T) {
	t.Run("Surging Might", func(t *testing.T) {
		g := game.NewGame([game.NumPlayers]game.PlayerConfig{})
		engine := surgingScenarioEngine(t, authored.SurgingMight)
		creature := addCombatPermanent(g, game.Player1, &game.CardDef{CardFace: game.CardFace{
			Name: "Aura target", Types: []types.Card{types.Creature},
			Power: opt.Val(game.PT{Value: 1}), Toughness: opt.Val(game.PT{Value: 1}),
		}})
		copyID := addSurgingRippleCards(g, authored.SurgingMight.New(), 0)
		spellID := addCardToHand(g, game.Player1, authored.SurgingMight.New())
		g.Players[game.Player1].ManaPool.Add(mana.C, 2)
		g.Players[game.Player1].ManaPool.Add(mana.G, 1)
		setSurgingMainPhase(g)

		cast := action.CastSpell(spellID, []game.Target{game.PermanentTarget(creature.ObjectID)}, 0, nil)
		if !engine.applyAction(g, game.Player1, cast) {
			t.Fatal("could not cast Surging Might for {2}{G} targeting a creature")
		}
		if !g.Players[game.Player1].ManaPool.IsEmpty() {
			t.Fatal("Surging Might did not pay its {2}{G} cost")
		}
		resolveSurgingStack(engine, g)

		if permanentByCardID(g, spellID) == nil || permanentByCardID(g, copyID) == nil {
			t.Fatal("the original and Ripple-cast Surging Might did not resolve as Auras")
		}
		if got := effectivePower(g, creature); got != 5 {
			t.Fatalf("enchanted creature power = %d, want 5 after two +2/+2 Auras", got)
		}
		if got, ok := effectiveToughness(g, creature); !ok || got != 5 {
			t.Fatalf("enchanted creature toughness = %d (available %v), want 5", got, ok)
		}
		if got := g.Players[game.Player1].Library.Size(); got != 3 {
			t.Fatalf("library has %d cards after Ripple, want the three uncast revealed cards", got)
		}
	})
}
