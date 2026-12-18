package rules

import (
	"testing"

	"github.com/natefinch/council4/mtg/game"
	"github.com/natefinch/council4/mtg/game/action"
	"github.com/natefinch/council4/mtg/game/mana"
	"github.com/natefinch/council4/opt"
)

// Source review: Sheltered Aerie Oracle f2c408f6-3994-4a90-a9f5-f248eb976017,
// pinned printing afecf5a8-3c9e-48e0-8818-e2e3183e958c (Dragons of Tarkir #206)
// in corpus 6da9ced0e19bd384771ab8f14051cc45a8dc90302082b875fa6e039d2399a1b4.
// Live Scryfall card data at
// https://api.scryfall.com/cards/afecf5a8-3c9e-48e0-8818-e2e3183e958c matched
// the pinned {2}{G} Enchantment — Aura and full text: “Enchant land / Enchanted
// land has ‘{T}: Add two mana of any one color.’” Its rulings endpoint,
// https://api.scryfall.com/cards/afecf5a8-3c9e-48e0-8818-e2e3183e958c/rulings,
// returned an empty list. Read the official Magic Comprehensive Rules effective
// 2026-11-06 from
// https://media.wizards.com/2026/downloads/MagicCompRules%2020261106.txt
// (verified local copy: MagicCompRules-20261106.txt): 115.1b and 702.5a-b
// require the Aura spell to target a land; 303.4a-b/e govern choosing and
// attaching that land and give its controller the ability granted by the Aura;
// 601.2c/f-h govern choosing the target and paying {2}{G}; 611.3a-b and 613.1f
// require the Aura's static ability to grant an ability continuously in layer 6
// while it is on the battlefield; 605.1a and 605.3a-b make the granted untargeted
// tap-for-mana ability activate and resolve immediately; 106.3-4 put the chosen
// mana into the player's pool. The scenario below pays the printed cost, enchants
// a Forest, chooses blue, and verifies that the Forest taps for exactly {U}{U}.
func TestShelteredAerieCastsAndEnchantsLandForTwoMana(t *testing.T) {
	g, engine, registry := lifetimeGame(t)
	forest := addCombatPermanent(g, game.Player1, landSetCard(t, registry, "Forest"))
	card := lifetimeDefinition(t, registry, "f2c408f6-3994-4a90-a9f5-f248eb976017")

	aura := castAuraOnto(t, g, engine, card, forest, mana.C, mana.C, mana.G)
	if aura.AttachedTo != opt.Val(forest.ObjectID) {
		t.Fatalf("Sheltered Aerie attached to %v, want Forest %v", aura.AttachedTo, forest.ObjectID)
	}
	if !g.Players[game.Player1].ManaPool.IsEmpty() {
		t.Fatalf("mana pool after paying Sheltered Aerie's {2}{G} cost = %v, want empty", g.Players[game.Player1].ManaPool.Units())
	}

	abilityIndex := -1
	for index, ability := range permanentEffectiveAbilitiesView(g, forest) {
		granted, ok := ability.(*game.ManaAbility)
		if !ok {
			continue
		}
		colors, amount, ok := game.ManaAbilityChoiceOutput(granted)
		if ok && granted.Text == "{T}: Add two mana of any one color." && amount == 2 && len(colors) == 5 {
			abilityIndex = index
			break
		}
	}
	if abilityIndex < 0 {
		t.Fatal("Sheltered Aerie did not grant its enchanted land a two-mana any-one-color ability")
	}

	activate := action.ActivateAbility(forest.ObjectID, abilityIndex, nil, 0)
	agents := [game.NumPlayers]PlayerAgent{game.Player1: &choiceOnlyAgent{choices: [][]int{{1}}}}
	if !engine.applyActionWithChoices(g, game.Player1, activate, agents, &TurnLog{}) {
		t.Fatal("could not activate Sheltered Aerie's granted mana ability")
	}
	pool := &g.Players[game.Player1].ManaPool
	if !forest.Tapped || pool.Total() != 2 || pool.Amount(mana.U) != 2 {
		t.Fatalf("enchanted Forest tapped = %v, mana = %v, want tapped and exactly {U}{U}", forest.Tapped, pool.Units())
	}
}
