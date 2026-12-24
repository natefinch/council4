package rules

import (
	"slices"
	"testing"

	"github.com/natefinch/council4/mtg/cards"
	"github.com/natefinch/council4/mtg/game"
	"github.com/natefinch/council4/mtg/game/action"
	"github.com/natefinch/council4/mtg/game/color"
	"github.com/natefinch/council4/mtg/game/mana"
	"github.com/natefinch/council4/mtg/game/types"
)

// Source review: pinned Oracle corpus SHA-256 6da9ced0e19bd384771ab8f14051cc45a8dc90302082b875fa6e039d2399a1b4.
// Conversion Oracle ID a24e05fb-dffb-4400-b4ca-22fdde45e7a7, printing/revision 70bad071-f01e-4309-b37a-a3ea45dc7d3a:
// Scryfall card JSON https://api.scryfall.com/cards/70bad071-f01e-4309-b37a-a3ea45dc7d3a and rulings URL
// https://api.scryfall.com/cards/70bad071-f01e-4309-b37a-a3ea45dc7d3a/rulings were fetched 2026-12-24.
// Its two WotC rulings are: 2006-10-15, “Will not add or remove the supertype snow to or from a land.”;
// 2004-10-04, “The Conversion effect is a continuous effect. There is no chance to tap a just-played mountain for red mana before it becomes a plains.”
// The exact face is {2}{W}{W}, Enchantment — “At the beginning of your upkeep, sacrifice this enchantment unless you pay {W}{W}. All Mountains are Plains.”
// The official WotC rules page https://magic.wizards.com/en/rules (checked 2026-12-24) links the 2026-11-06 Comprehensive Rules,
// downloaded from https://media.wizards.com/2026/downloads/MagicCompRules%2020261106.pdf and extracted to
// .cardwork/MagicCompRules_20261106.txt (SHA-256 afc1b3539c3d6177dd9affe27fb61fac2d9c86e15119d67b1e972d8d27b9abcb).
// Read 305.6-.7 and 613.1d, 613.3, 613.7 (set a Mountain's land subtype to Plains,
// replace its old land types and intrinsic abilities, grant white mana, and preserve supertypes);
// 109.5, 503.1a, 603.2b-.3 (your upkeep trigger belongs to the enchantment's controller and is stacked before priority);
// 118.12a and 608.2g (the optional upkeep payment is made during resolution); and 701.21a (failure sacrifices the enchantment).
func TestConversionCastsTransformsMountainsAndSacrificesWhenUnpaid(t *testing.T) {
	runMountainTypeChangingEnchantmentScenario(
		t,
		"a24e05fb-dffb-4400-b4ca-22fdde45e7a7",
		"Conversion",
		[]mana.Color{mana.W, mana.W},
	)
}

// Source review: pinned Oracle corpus SHA-256 6da9ced0e19bd384771ab8f14051cc45a8dc90302082b875fa6e039d2399a1b4.
// Glaciers Oracle ID a4a9c2bb-e6d0-4665-8b2f-e90c78784303, printing/revision b86e159b-ecf1-4b4a-9041-4e97fdf935e5:
// Scryfall card JSON https://api.scryfall.com/cards/b86e159b-ecf1-4b4a-9041-4e97fdf935e5 and its rulings were fetched 2026-12-24.
// Its exact face is {2}{W}{U}, Enchantment — “At the beginning of your upkeep, sacrifice this enchantment unless you pay {W}{U}. All Mountains are Plains.”
// Rulings URL: https://api.scryfall.com/cards/b86e159b-ecf1-4b4a-9041-4e97fdf935e5/rulings;
// its rulings list was empty.
// The official WotC rules page https://magic.wizards.com/en/rules (checked 2026-12-24) links the 2026-11-06 Comprehensive Rules,
// downloaded from https://media.wizards.com/2026/downloads/MagicCompRules%2020261106.pdf and extracted to
// .cardwork/MagicCompRules_20261106.txt (SHA-256 afc1b3539c3d6177dd9affe27fb61fac2d9c86e15119d67b1e972d8d27b9abcb).
// Read 305.6-.7 and 613.1d, 613.3, 613.7 (set a Mountain's land subtype to Plains,
// replace its old land types and intrinsic abilities, grant white mana, and preserve supertypes);
// 109.5, 503.1a, 603.2b-.3 (your upkeep trigger belongs to the enchantment's controller and is stacked before priority);
// 118.12a and 608.2g (the optional upkeep payment is made during resolution); and 701.21a (failure sacrifices the enchantment).
func TestGlaciersCastsTransformsMountainsAndSacrificesWhenUnpaid(t *testing.T) {
	runMountainTypeChangingEnchantmentScenario(
		t,
		"a4a9c2bb-e6d0-4665-8b2f-e90c78784303",
		"Glaciers",
		[]mana.Color{mana.W, mana.U},
	)
}

func runMountainTypeChangingEnchantmentScenario(t *testing.T, oracleID, cardName string, upkeepCost []mana.Color) {
	t.Helper()
	registry := cards.NewDefaultRegistry()
	def, err := registry.LookupOracleID(oracleID)
	if err != nil {
		t.Fatalf("exact %s registry lookup failed: %v", cardName, err)
	}
	if def.Name != cardName {
		t.Fatalf("oracle ID %s resolved to %q, want %q", oracleID, def.Name, cardName)
	}

	g := game.NewGame([game.NumPlayers]game.PlayerConfig{})
	engine := NewEngine(nil)
	mountain := addBasicLandWithManaPermanent(g, game.Player2, "Snow-Covered Mountain", types.Mountain, mana.R)
	mountainDef, ok := permanentCardDef(g, mountain)
	if !ok {
		t.Fatal("could not inspect Snow-Covered Mountain")
	}
	mountainDef.Supertypes = append(mountainDef.Supertypes, types.Snow)
	nonbasicMountain := addCombatPermanent(g, game.Player3, &game.CardDef{CardFace: game.CardFace{
		Name:          "Volcanic Peak",
		Types:         []types.Card{types.Land},
		Subtypes:      []types.Sub{types.Mountain},
		ManaAbilities: []game.ManaAbility{game.TapManaAbility(mana.R)},
	}})
	island := addBasicLandWithManaPermanent(g, game.Player2, "Island", types.Island, mana.U)

	spellID := addCardToHand(g, game.Player1, def)
	g.Players[game.Player1].ManaPool.Add(mana.C, 2)
	for _, color := range upkeepCost {
		g.Players[game.Player1].ManaPool.Add(color, 1)
	}
	setMainPhasePriority(g, game.Player1)
	if !engine.applyAction(g, game.Player1, action.CastSpell(spellID, nil, 0, nil)) {
		t.Fatalf("casting %s failed", cardName)
	}
	if got := g.Players[game.Player1].ManaPool.Total(); got != 0 {
		t.Fatalf("mana remaining after casting %s = %d, want 0", cardName, got)
	}
	engine.resolveTopOfStack(g, &TurnLog{})
	source := permanentByCardID(g, spellID)
	if source == nil {
		t.Fatalf("%s did not resolve onto the battlefield", cardName)
	}
	assertMountainChangedToPlains(t, g, mountain, true)
	assertMountainChangedToPlains(t, g, nonbasicMountain, false)
	assertUnchangedIsland(t, g, island)

	for _, color := range upkeepCost {
		g.Players[game.Player1].ManaPool.Add(color, 1)
	}
	beginMountainTypeEnchantmentUpkeep(t, g, engine, cardName)
	pay := &choiceOnlyAgent{choices: [][]int{{1}}}
	agents := simPassPolicies()
	agents[game.Player1] = pay
	engine.resolveTopOfStackWithChoices(g, agents, &TurnLog{})
	if pay.next != 1 || g.Players[game.Player1].ManaPool.Total() != 0 {
		t.Fatalf("%s upkeep cost was not paid exactly once", cardName)
	}
	if permanentByCardID(g, spellID) == nil {
		t.Fatalf("%s was sacrificed despite paying its upkeep cost", cardName)
	}
	assertMountainChangedToPlains(t, g, mountain, true)
	assertMountainChangedToPlains(t, g, nonbasicMountain, false)

	beginMountainTypeEnchantmentUpkeep(t, g, engine, cardName)
	engine.resolveTopOfStackWithChoices(g, simPassPolicies(), &TurnLog{})
	if permanentByCardID(g, spellID) != nil ||
		!g.Players[game.Player1].Graveyard.Contains(spellID) {
		t.Fatalf("%s was not sacrificed after its upkeep cost went unpaid", cardName)
	}
	if !permanentHasSubtype(g, mountain, types.Mountain) || permanentHasSubtype(g, mountain, types.Plains) ||
		!permanentHasSubtype(g, nonbasicMountain, types.Mountain) || permanentHasSubtype(g, nonbasicMountain, types.Plains) {
		t.Fatalf("Mountain types did not return after %s left the battlefield", cardName)
	}
	assertUnchangedIsland(t, g, island)
}

func beginMountainTypeEnchantmentUpkeep(t *testing.T, g *game.Game, engine *Engine, cardName string) {
	t.Helper()
	g.Turn.ActivePlayer = game.Player1
	g.Turn.Step = game.StepUpkeep
	emitBeginningOfStepEvent(g, game.StepUpkeep)
	if !engine.putTriggeredAbilitiesOnStackWithChoices(g, simPassPolicies(), &TurnLog{}) {
		t.Fatalf("%s upkeep did not trigger", cardName)
	}
	if got := g.Stack.Size(); got != 1 {
		t.Fatalf("%s upkeep put %d triggers on the stack, want 1", cardName, got)
	}
}

func assertMountainChangedToPlains(t *testing.T, g *game.Game, land *game.Permanent, snowBasic bool) {
	t.Helper()
	values := effectivePermanentValues(g, land)
	if !slices.Contains(values.types, types.Land) ||
		!slices.Contains(values.subtypes, types.Plains) ||
		slices.Contains(values.subtypes, types.Mountain) {
		t.Fatalf("%s effective types = %v/%v, want land — Plains", values.name, values.types, values.subtypes)
	}
	if snowBasic != (slices.Contains(values.supertypes, types.Basic) && slices.Contains(values.supertypes, types.Snow)) {
		t.Fatalf("%s supertypes = %v, unexpected basic/snow preservation", values.name, values.supertypes)
	}
	_, colors := abilitiesManaProduction(values.abilities, nil, nil)
	if !slices.Equal(colors, []color.Color{color.White}) {
		t.Fatalf("%s effective mana colors = %v, want only white", values.name, colors)
	}
}

func assertUnchangedIsland(t *testing.T, g *game.Game, land *game.Permanent) {
	t.Helper()
	values := effectivePermanentValues(g, land)
	_, colors := abilitiesManaProduction(values.abilities, nil, nil)
	if !slices.Contains(values.subtypes, types.Island) ||
		slices.Contains(values.subtypes, types.Plains) ||
		!slices.Equal(colors, []color.Color{color.Blue}) {
		t.Fatalf("unmatched Island effective characteristics changed: %+v", values)
	}
}
