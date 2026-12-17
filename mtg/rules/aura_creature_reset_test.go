package rules

import (
	"testing"

	"github.com/natefinch/council4/mtg/cards"
	"github.com/natefinch/council4/mtg/game"
	"github.com/natefinch/council4/mtg/game/action"
	"github.com/natefinch/council4/mtg/game/cost"
	"github.com/natefinch/council4/mtg/game/mana"
	"github.com/natefinch/council4/mtg/game/types"
	"github.com/natefinch/council4/opt"
)

// Source review: TDM 46 Fresh Start, Oracle ID 77f1734d-ea0b-4344-8a9e-9d1a34eb6164,
// printing 96f7af08-ac05-45d0-979f-282943130c61: {1}{U}, "Flash / Enchant creature /
// Enchanted creature gets -5/-0 and loses all abilities." Its Scryfall rulings URI
// https://api.scryfall.com/cards/96f7af08-ac05-45d0-979f-282943130c61/rulings returned
// one WotC ruling (retrieved 2026-12-16, 2025-04-04): "If the enchanted creature gains
// an ability after Fresh Start becomes attached to it, it will keep that ability."
// Official CR effective 2026-09-25, verified at
// https://media.wizards.com/2026/downloads/MagicCompRules%2020260925.docx (retained in
// .cardwork/source-review). Read 303.4a-c, 601.2c/f/h, 608.2b, 611.3a-b, 613.1f/g,
// 613.3, 613.4c, 613.7e, 702.5a, and 702.8a: the Aura targets a creature, costs {1}{U},
// may be cast at instant timing, attaches on resolution, and continuously removes
// abilities in layer 6 and subtracts five power (not toughness) in layer 7c.
// Source response: .cardwork/source-review/fresh-start-rulings.json.
const freshStartScenarioOracleID = "77f1734d-ea0b-4344-8a9e-9d1a34eb6164"

// Source review: DSK 50 Duskmourn's Domination, Oracle ID ebdace8f-8e8e-411b-b1d5-5b27cca7d9fb,
// printing 1d96dbc9-c2fd-42c1-9d55-5c14fa1c1c6f: {4}{U}{U}, "Enchant creature /
// You control enchanted creature. / Enchanted creature gets -3/-0 and loses all
// abilities." Its Scryfall rulings URI
// https://api.scryfall.com/cards/1d96dbc9-c2fd-42c1-9d55-5c14fa1c1c6f/rulings returned
// one WotC ruling (retrieved 2026-12-16, 2024-09-20): "If the enchanted creature gains
// an ability after Duskmourn's Domination becomes attached to it, it will keep that
// ability." Official CR
// effective 2026-09-25, verified at
// https://media.wizards.com/2026/downloads/MagicCompRules%2020260925.docx (retained in
// .cardwork/source-review). Read 303.4a-c, 601.2c/f/h, 608.2b, 611.3a-b, 613.1b/f/g,
// 613.3, 613.4c, 613.7e, and 702.5a: the Aura targets a creature, pays {4}{U}{U},
// controls its attached creature in layer 2, and continuously removes abilities in
// layer 6 and subtracts three power (not toughness) in layer 7c.
// Source response: .cardwork/source-review/duskmourns-domination-rulings.json.
const duskmournsDominationScenarioOracleID = "ebdace8f-8e8e-411b-b1d5-5b27cca7d9fb"

// Source review: IKO 57 Mystic Subdual, Oracle ID fdd423d5-f19b-4bb2-98ca-75cc3c058d32,
// printing 627c2111-b7d7-40bc-aa30-57d72338b32d: {1}{U}, "Flash / Enchant creature /
// Enchanted creature gets -2/-0 and loses all abilities. (Mutating onto the creature
// won't give it new abilities. It can gain abilities in other ways.)" Its Scryfall
// rulings URI https://api.scryfall.com/cards/627c2111-b7d7-40bc-aa30-57d72338b32d/rulings
// returned three WotC rulings (retrieved 2026-12-16, all 2020-04-17): "If the affected
// creature gains an ability after Mystic Subdual becomes attached to it, it will keep
// that ability."; a creature with */* base power/toughness that loses all abilities has
// base P/T 0/0 before Mystic Subdual makes it -2/0; and mutating onto the creature
// won't cause it to gain abilities because mutate modifies base characteristics while
// Mystic Subdual applies to the resulting creature. Official CR effective 2026-09-25,
// verified at
// https://media.wizards.com/2026/downloads/MagicCompRules%2020260925.docx (retained in
// .cardwork/source-review). Read 303.4a-c, 601.2c/f/h, 608.2b, 611.3a-b, 613.1f/g,
// 613.3, 613.4b-c, 613.7e, 702.5a, 702.8a, 702.140a-e, and 730.1-2c: the Aura targets
// and costs {1}{U}; its layer-6 removal applies to a merged permanent's component
// abilities, while a later ability-grant effect can still apply.
// Source response: .cardwork/source-review/mystic-subdual-rulings.json.
const mysticSubdualScenarioOracleID = "fdd423d5-f19b-4bb2-98ca-75cc3c058d32"

func auraCreatureResetCard(t *testing.T, oracleID, name string) *game.CardDef {
	t.Helper()
	def, err := cards.NewDefaultRegistry().LookupOracleID(oracleID)
	if err != nil {
		t.Fatalf("default-registry lookup for %s: %v", name, err)
	}
	if def.Name != name {
		t.Fatalf("Oracle ID %s returned %q, want %q", oracleID, def.Name, name)
	}
	return def
}

func auraCreatureResetTarget(name string, power, toughness int) *game.CardDef {
	pt := func(value int) opt.V[game.PT] {
		return opt.Val(game.PT{Value: value})
	}
	return &game.CardDef{CardFace: game.CardFace{
		Name:            name,
		Types:           []types.Card{types.Creature},
		Power:           pt(power),
		Toughness:       pt(toughness),
		StaticAbilities: []game.StaticAbility{game.FlyingStaticBody},
	}}
}

func TestFreshStartFlashesAndResetsEnchantedCreature(t *testing.T) {
	def := auraCreatureResetCard(t, freshStartScenarioOracleID, "Fresh Start")
	g := game.NewGame([game.NumPlayers]game.PlayerConfig{})
	engine := NewEngine(nil)
	target := addCombatPermanent(g, game.Player2, auraCreatureResetTarget("Fresh Start target", 4, 5))
	untouched := addCombatPermanent(g, game.Player3, auraCreatureResetTarget("Untouched flyer", 4, 5))
	auraID := addCardToHand(g, game.Player1, def)
	g.Players[game.Player1].ManaPool.Add(mana.C, 1)
	g.Players[game.Player1].ManaPool.Add(mana.U, 1)
	g.Turn.ActivePlayer = game.Player2
	g.Turn.Phase = game.PhasePrecombatMain
	g.Turn.Step = game.StepNone
	g.Turn.PriorityPlayer = game.Player1

	if !engine.applyAction(g, game.Player1, action.CastSpell(
		auraID, []game.Target{game.PermanentTarget(target.ObjectID)}, 0, nil,
	)) {
		t.Fatal("Flash did not allow Fresh Start to target a creature during the opponent's main phase")
	}
	if g.Players[game.Player1].ManaPool.Amount(mana.C) != 0 ||
		g.Players[game.Player1].ManaPool.Amount(mana.U) != 0 {
		t.Fatal("Fresh Start did not pay {1}{U}")
	}
	engine.resolveTopOfStack(g, &TurnLog{})

	aura, ok := findPermanentByCardID(g, auraID)
	if !ok || !aura.AttachedTo.Exists || aura.AttachedTo.Val != target.ObjectID {
		t.Fatal("Fresh Start did not attach to its chosen creature")
	}
	if got := effectivePermanentValues(g, target).power; got != -1 {
		t.Fatalf("enchanted creature power = %d, want -1 after -5/-0", got)
	}
	if got, exists := effectiveToughness(g, target); !exists || got != 5 {
		t.Fatalf("enchanted creature toughness = %d (exists %v), want 5", got, exists)
	}
	if hasKeyword(g, target, game.Flying) || len(permanentEffectiveAbilities(g, target)) != 0 {
		t.Fatal("Fresh Start did not remove the enchanted creature's abilities")
	}
	if effectivePower(g, untouched) != 4 || !hasKeyword(g, untouched, game.Flying) {
		t.Fatal("Fresh Start affected an unenchanted creature")
	}
}

func TestDuskmournsDominationControlsAndResetsEnchantedCreature(t *testing.T) {
	def := auraCreatureResetCard(t, duskmournsDominationScenarioOracleID, "Duskmourn's Domination")
	g := game.NewGame([game.NumPlayers]game.PlayerConfig{})
	engine := NewEngine(nil)
	target := addCombatPermanent(g, game.Player2, auraCreatureResetTarget("Domination target", 4, 5))
	untouched := addCombatPermanent(g, game.Player2, auraCreatureResetTarget("Other creature", 4, 5))
	auraID := addCardToHand(g, game.Player1, def)
	g.Players[game.Player1].ManaPool.Add(mana.C, 4)
	g.Players[game.Player1].ManaPool.Add(mana.U, 2)
	setMainPhasePriority(g, game.Player1)

	if !engine.applyAction(g, game.Player1, action.CastSpell(
		auraID, []game.Target{game.PermanentTarget(target.ObjectID)}, 0, nil,
	)) {
		t.Fatal("Duskmourn's Domination could not target an opponent's creature")
	}
	if g.Players[game.Player1].ManaPool.Amount(mana.C) != 0 ||
		g.Players[game.Player1].ManaPool.Amount(mana.U) != 0 {
		t.Fatal("Duskmourn's Domination did not pay {4}{U}{U}")
	}
	engine.resolveTopOfStack(g, &TurnLog{})

	aura, ok := findPermanentByCardID(g, auraID)
	if !ok || !aura.AttachedTo.Exists || aura.AttachedTo.Val != target.ObjectID {
		t.Fatal("Duskmourn's Domination did not attach to its chosen creature")
	}
	if effectiveController(g, target) != game.Player1 {
		t.Fatal("Duskmourn's Domination did not give its controller control of the enchanted creature")
	}
	if got := effectivePower(g, target); got != 1 {
		t.Fatalf("enchanted creature power = %d, want 1 after -3/-0", got)
	}
	if got, exists := effectiveToughness(g, target); !exists || got != 5 {
		t.Fatalf("enchanted creature toughness = %d (exists %v), want 5", got, exists)
	}
	if hasKeyword(g, target, game.Flying) || len(permanentEffectiveAbilities(g, target)) != 0 {
		t.Fatal("Duskmourn's Domination did not remove the enchanted creature's abilities")
	}
	if effectiveController(g, untouched) != game.Player2 ||
		effectivePower(g, untouched) != 4 || !hasKeyword(g, untouched, game.Flying) {
		t.Fatal("Duskmourn's Domination affected an unenchanted creature")
	}
}

func auraCreatureResetMutator() *game.CardDef {
	return &game.CardDef{CardFace: game.CardFace{
		Name:            "Aura reset mutate fixture",
		ManaCost:        opt.Val(cost.Mana{cost.O(5)}),
		Types:           []types.Card{types.Creature},
		Power:           opt.Val(game.PT{Value: 4}),
		Toughness:       opt.Val(game.PT{Value: 4}),
		StaticAbilities: []game.StaticAbility{game.MutateStaticAbility(cost.Mana{cost.G}), game.FlyingStaticBody},
	}}
}

func TestMysticSubdualRemovesMutateAbilitiesButAllowsLaterGrantedAbilities(t *testing.T) {
	def := auraCreatureResetCard(t, mysticSubdualScenarioOracleID, "Mystic Subdual")
	g := game.NewGame([game.NumPlayers]game.PlayerConfig{})
	engine := NewEngine(nil)
	target := addCombatPermanent(g, game.Player2, auraCreatureResetTarget("Mystic Subdual target", 4, 4))
	auraID := addCardToHand(g, game.Player1, def)
	g.Players[game.Player1].ManaPool.Add(mana.C, 1)
	g.Players[game.Player1].ManaPool.Add(mana.U, 1)
	g.Turn.ActivePlayer = game.Player2
	g.Turn.Phase = game.PhasePrecombatMain
	g.Turn.Step = game.StepNone
	g.Turn.PriorityPlayer = game.Player1

	if !engine.applyAction(g, game.Player1, action.CastSpell(
		auraID, []game.Target{game.PermanentTarget(target.ObjectID)}, 0, nil,
	)) {
		t.Fatal("Flash did not allow Mystic Subdual to target a creature during the opponent's main phase")
	}
	if g.Players[game.Player1].ManaPool.Amount(mana.C) != 0 ||
		g.Players[game.Player1].ManaPool.Amount(mana.U) != 0 {
		t.Fatal("Mystic Subdual did not pay {1}{U}")
	}
	engine.resolveTopOfStack(g, &TurnLog{})

	aura, ok := findPermanentByCardID(g, auraID)
	if !ok || !aura.AttachedTo.Exists || aura.AttachedTo.Val != target.ObjectID {
		t.Fatal("Mystic Subdual did not attach to its chosen creature")
	}
	if got := effectivePower(g, target); got != 2 {
		t.Fatalf("enchanted creature power = %d, want 2 after -2/-0", got)
	}
	if got, exists := effectiveToughness(g, target); !exists || got != 4 {
		t.Fatalf("enchanted creature toughness = %d (exists %v), want 4", got, exists)
	}
	if hasKeyword(g, target, game.Flying) || len(permanentEffectiveAbilities(g, target)) != 0 {
		t.Fatal("Mystic Subdual did not remove the enchanted creature's abilities")
	}

	mutatorID := addCardToHand(g, game.Player2, auraCreatureResetMutator())
	g.Players[game.Player2].ManaPool.Add(mana.G, 1)
	setMainPhasePriority(g, game.Player2)
	if !engine.applyAction(g, game.Player2, action.CastMutateSpell(mutatorID, target.ObjectID)) {
		t.Fatal("mutate fixture could not merge onto the creature enchanted by Mystic Subdual")
	}
	if g.Players[game.Player2].ManaPool.Amount(mana.G) != 0 {
		t.Fatal("mutate fixture did not pay its {G} mutate cost")
	}
	agents := [game.NumPlayers]PlayerAgent{
		game.Player2: &choiceOnlyAgent{choices: [][]int{{0}}},
	}
	engine.resolveTopOfStackWithChoices(g, agents, &TurnLog{})
	if len(target.MergedCards) != 1 {
		t.Fatalf("mutated permanent components = %d, want one merged component", len(target.MergedCards))
	}
	if hasKeyword(g, target, game.Flying) || hasKeyword(g, target, game.Mutate) ||
		len(permanentEffectiveAbilities(g, target)) != 0 {
		t.Fatal("Mystic Subdual did not remove abilities from the merged permanent")
	}

	grantID := addCardToHand(g, game.Player2, fearOfFallingFlyingGrantSpell())
	g.Players[game.Player2].ManaPool.Add(mana.U, 1)
	setMainPhasePriority(g, game.Player2)
	if !engine.applyAction(g, game.Player2, action.CastSpell(
		grantID, []game.Target{game.PermanentTarget(target.ObjectID)}, 0, nil,
	)) {
		t.Fatal("could not target the Mystic Subdual creature with a later flying grant")
	}
	engine.resolveTopOfStack(g, &TurnLog{})
	if !hasKeyword(g, target, game.Flying) || effectivePower(g, target) != 2 {
		t.Fatal("the later flying grant did not apply while Mystic Subdual's power reduction remained")
	}
}
