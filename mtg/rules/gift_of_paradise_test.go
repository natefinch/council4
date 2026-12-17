package rules

import (
	"testing"

	"github.com/natefinch/council4/mtg/game"
	"github.com/natefinch/council4/mtg/game/action"
	"github.com/natefinch/council4/mtg/game/mana"
	"github.com/natefinch/council4/opt"
)

// Source review: Gift of Paradise Oracle 43a86d36-9653-4498-a533-8b30b919cdbf,
// pinned printing 48273e83-139a-43a4-9bb8-171d3620da60 (Commander 2021 #191)
// in corpus 6da9ced0e19bd384771ab8f14051cc45a8dc90302082b875fa6e039d2399a1b4.
// Live Scryfall card data at
// https://api.scryfall.com/cards/48273e83-139a-43a4-9bb8-171d3620da60 matched
// the pinned {2}{G} Enchantment — Aura and full text: “Enchant land / When this
// Aura enters, you gain 3 life. / Enchanted land has ‘{T}: Add two mana of any
// one color.’” Its rulings endpoint
// https://api.scryfall.com/cards/48273e83-139a-43a4-9bb8-171d3620da60/rulings
// returned one WotC ruling dated 2020-11-10: “If the target land is an illegal
// target by the time Gift of Paradise tries to resolve, it doesn't resolve. It
// won't enter the battlefield, so its enters-the-battlefield ability won't
// trigger.”
// Official Magic Comprehensive Rules effective 2026-11-06, confirmed on
// https://magic.wizards.com/en/rules and read from
// https://media.wizards.com/2026/downloads/MagicCompRules%2020261106.txt:
// 601.2c/f-h (choose the land target and pay the locked {2}{G} cost), 303.4,
// 303.4a-b and 702.5a (Aura targeting and attachment), 608.2b (recheck target
// legality), 603.1-3 and 603.6 (entry trigger and stack), 119.3 (life gain),
// 611.3a-b and 613.1f (the static ability continuously grants the land an
// ability in layer 6), 605.1a and 605.3a-b (the granted tap ability is a mana
// ability and resolves immediately), and 106.3-4 (add the chosen mana).
func TestGiftOfParadiseCastsAndEnchantsLandForLifeAndMana(t *testing.T) {
	g, engine, registry := lifetimeGame(t)
	forest := addCombatPermanent(g, game.Player1, landSetCard(t, registry, "Forest"))
	card := lifetimeDefinition(t, registry, "43a86d36-9653-4498-a533-8b30b919cdbf")
	startingLife := g.Players[game.Player1].Life

	aura := castAuraOnto(t, g, engine, card, forest, mana.C, mana.C, mana.G)
	if aura.AttachedTo != opt.Val(forest.ObjectID) {
		t.Fatalf("Gift of Paradise attached to %v, want Forest %v", aura.AttachedTo, forest.ObjectID)
	}
	if got := g.Players[game.Player1].Life; got != startingLife+3 {
		t.Fatalf("life after Gift of Paradise entered = %d, want %d", got, startingLife+3)
	}
	if !g.Players[game.Player1].ManaPool.IsEmpty() {
		t.Fatalf("mana pool after paying Gift of Paradise's {2}{G} cost = %v, want empty", g.Players[game.Player1].ManaPool.Units())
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
		t.Fatal("Gift of Paradise did not grant its enchanted land a two-mana any-one-color ability")
	}
	activate := action.ActivateAbility(forest.ObjectID, abilityIndex, nil, 0)
	agents := [game.NumPlayers]PlayerAgent{game.Player1: &choiceOnlyAgent{choices: [][]int{{1}}}}
	if !engine.applyActionWithChoices(g, game.Player1, activate, agents, &TurnLog{}) {
		t.Fatal("could not activate Gift of Paradise's granted mana ability")
	}
	pool := &g.Players[game.Player1].ManaPool
	if !forest.Tapped || pool.Total() != 2 || pool.Amount(mana.U) != 2 {
		t.Fatalf("enchanted Forest tapped = %v, mana = %v, want tapped and exactly {U}{U}", forest.Tapped, pool.Units())
	}
}
