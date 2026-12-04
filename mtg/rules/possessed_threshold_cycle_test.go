package rules

import (
	"testing"

	"github.com/natefinch/council4/mtg/cardprogram"
	"github.com/natefinch/council4/mtg/cards/authored"
	"github.com/natefinch/council4/mtg/cards/cardset"
	"github.com/natefinch/council4/mtg/game"
	"github.com/natefinch/council4/mtg/game/action"
	"github.com/natefinch/council4/mtg/game/color"
	"github.com/natefinch/council4/mtg/game/mana"
	"github.com/natefinch/council4/mtg/game/types"
	"github.com/natefinch/council4/opt"
)

// Source review: Oracle 1a5f1670-3e71-4379-90ee-a883c8dc6070, pinned printing 997c56c7-c625-4209-b4b6-d274dee2db48.
// Exact pinned Oracle text, printed lines: `Flying`; `Threshold — As long as there are seven or more cards in your graveyard, this creature gets +1/+1, is black, and has "{2}{B}, {T}: Destroy target blue creature."`.
// Scryfall rulings URI https://api.scryfall.com/cards/997c56c7-c625-4209-b4b6-d274dee2db48/rulings
// returned an empty list on 2026-12-03. Official WotC Comprehensive Rules,
// effective 2026-11-06, verified on https://magic.wizards.com/en/rules and read
// from https://media.wizards.com/2026/downloads/MagicCompRules%2020261106.txt:
// 109.5, 201.5, 207.2c, 604.1-2, 611.3a-b, 613.1e-g/613.4c, 602.2/602.2a-b,
// 601.2c/e/f-h, 115.1c, 608.2b, 701.8a-b, and 702.9a-b. These require
// "your" to mean this source's current controller, the threshold ability word
// to add no rules of its own, the static effects to apply while active in the
// color/ability/P-T layers, and its blue target plus {2}{B}, {T}
// costs to follow normal activation, payment, targeting, and destruction rules.
// This scenario checks the threshold boundary, retained flying, color,
// modified stats, target restriction, paid activation, and destruction.
func TestPossessedAvenThresholdAbility(t *testing.T) {
	runPossessedThresholdScenario(t, authored.PossessedAven, color.Blue, color.Blue, game.Flying)
}

// Source review: Oracle 2fd1707b-917c-4842-a5c6-dfffbedcf918, pinned printing 608e11b2-9636-48a0-8705-f5ce3bc98117.
// Exact pinned Oracle text, printed lines: `Trample`; `Threshold — As long as there are seven or more cards in your graveyard, this creature gets +1/+1, is black, and has "{2}{B}, {T}: Destroy target green creature."`.
// Scryfall rulings URI https://api.scryfall.com/cards/608e11b2-9636-48a0-8705-f5ce3bc98117/rulings
// returned an empty list on 2026-12-03. Official WotC Comprehensive Rules,
// effective 2026-11-06, verified on https://magic.wizards.com/en/rules and read
// from https://media.wizards.com/2026/downloads/MagicCompRules%2020261106.txt:
// 109.5, 201.5, 207.2c, 604.1-2, 611.3a-b, 613.1e-g/613.4c, 602.2/602.2a-b,
// 601.2c/e/f-h, 115.1c, 608.2b, 701.8a-b, and 702.19a-b. These require
// "your" to mean this source's current controller, the threshold ability word
// to add no rules of its own, the static effects to apply while active in the
// color/ability/P-T layers, and its green target plus {2}{B}, {T}
// costs to follow normal activation, payment, targeting, and destruction rules.
// This scenario checks the threshold boundary, retained trample, color,
// modified stats, target restriction, paid activation, and destruction.
func TestPossessedCentaurThresholdAbility(t *testing.T) {
	runPossessedThresholdScenario(t, authored.PossessedCentaur, color.Green, color.Green, game.Trample)
}

// Source review: Oracle 9bf9870e-32a3-494c-bd42-f9f013463619, pinned printing 5d9dfae5-63f6-401a-9dec-afe838190824.
// Exact pinned Oracle text, printed lines: `Vigilance`; `Threshold — As long as there are seven or more cards in your graveyard, this creature gets +1/+1, is black, and has "{2}{B}, {T}: Destroy target white creature."`.
// Scryfall rulings URI https://api.scryfall.com/cards/5d9dfae5-63f6-401a-9dec-afe838190824/rulings
// returned an empty list on 2026-12-03. Official WotC Comprehensive Rules,
// effective 2026-11-06, verified on https://magic.wizards.com/en/rules and read
// from https://media.wizards.com/2026/downloads/MagicCompRules%2020261106.txt:
// 109.5, 201.5, 207.2c, 604.1-2, 611.3a-b, 613.1e-g/613.4c, 602.2/602.2a-b,
// 601.2c/e/f-h, 115.1c, 608.2b, 701.8a-b, and 702.20a-b. These require
// "your" to mean this source's current controller, the threshold ability word
// to add no rules of its own, the static effects to apply while active in the
// color/ability/P-T layers, and its white target plus {2}{B}, {T}
// costs to follow normal activation, payment, targeting, and destruction rules.
// This scenario checks the threshold boundary, retained vigilance, color,
// modified stats, target restriction, paid activation, and destruction.
func TestPossessedNomadThresholdAbility(t *testing.T) {
	runPossessedThresholdScenario(t, authored.PossessedNomad, color.White, color.White, game.Vigilance)
}

// Source review: Oracle ee51365b-9f36-44a7-8706-ae5b2f86bd29, pinned printing 57e79610-8cfe-4711-bc71-8c25d68036da.
// Exact pinned Oracle text, printed lines: `First strike`; `Threshold — As long as there are seven or more cards in your graveyard, this creature gets +1/+1, is black, and has "{2}{B}, {T}: Destroy target red creature."`.
// Scryfall rulings URI https://api.scryfall.com/cards/57e79610-8cfe-4711-bc71-8c25d68036da/rulings
// returned an empty list on 2026-12-03. Official WotC Comprehensive Rules,
// effective 2026-11-06, verified on https://magic.wizards.com/en/rules and read
// from https://media.wizards.com/2026/downloads/MagicCompRules%2020261106.txt:
// 109.5, 201.5, 207.2c, 604.1-2, 611.3a-b, 613.1e-g/613.4c, 602.2/602.2a-b,
// 601.2c/e/f-h, 115.1c, 608.2b, 701.8a-b, and 702.7a-b. These require
// "your" to mean this source's current controller, the threshold ability word
// to add no rules of its own, the static effects to apply while active in the
// color/ability/P-T layers, and its red target plus {2}{B}, {T}
// costs to follow normal activation, payment, targeting, and destruction rules.
// This scenario checks the threshold boundary, retained first strike, color,
// modified stats, target restriction, paid activation, and destruction.
func TestPossessedBarbarianThresholdAbility(t *testing.T) {
	runPossessedThresholdScenario(t, authored.PossessedBarbarian, color.Red, color.Red, game.FirstStrike)
}

func runPossessedThresholdScenario(t *testing.T, entry cardset.Entry, printedColor, targetColor color.Color, keyword game.Keyword) {
	t.Helper()
	g := game.NewGame([game.NumPlayers]game.PlayerConfig{})
	catalog, err := cardprogram.NewCatalog(entry.Programs)
	if err != nil {
		t.Fatalf("new %s program catalog: %v", entry.Name, err)
	}
	engine := NewEngineWithPrograms(nil, catalog)
	for range 6 {
		addCardToGraveyard(g, game.Player1, &game.CardDef{CardFace: game.CardFace{Name: "Threshold fuel"}})
	}
	for range 7 {
		addCardToGraveyard(g, game.Player2, &game.CardDef{CardFace: game.CardFace{Name: "Opponent threshold fuel"}})
	}
	source := addCombatPermanent(g, game.Player1, entry.New())
	target := addCombatPermanent(g, game.Player2, possessedTargetCreature("Matching-color target", targetColor))
	wrongColorTarget := addCombatPermanent(g, game.Player2, possessedTargetCreature("Wrong-color target", color.Black))
	g.Turn.ActivePlayer, g.Turn.PriorityPlayer = game.Player1, game.Player1
	g.Players[game.Player1].ManaPool.Add(mana.B, 1)
	g.Players[game.Player1].ManaPool.Add(mana.C, 2)

	if got := effectivePower(g, source); got != 3 {
		t.Fatalf("power below threshold = %d, want 3", got)
	}
	toughness, hasToughness := effectiveToughness(g, source)
	if !hasToughness || toughness != 3 {
		t.Fatalf("toughness below threshold = %d (present %t), want 3", toughness, hasToughness)
	}
	if got := permanentEffectiveColors(g, source); len(got) != 1 || got[0] != printedColor {
		t.Fatalf("colors below threshold = %v, want [%v]", got, printedColor)
	}
	if !hasKeyword(g, source, keyword) {
		t.Fatalf("printed %v keyword missing below threshold", keyword)
	}
	if action, ok := possessedTargetAction(engine.legalActivateAbilityActions(g, game.Player1), source.ObjectID, target.ObjectID); ok {
		t.Fatalf("threshold ability available with six graveyard cards: %+v", action)
	}

	addCardToGraveyard(g, game.Player1, &game.CardDef{CardFace: game.CardFace{Name: "Seventh threshold fuel"}})
	if got := effectivePower(g, source); got != 4 {
		t.Fatalf("power at threshold = %d, want 4", got)
	}
	toughness, hasToughness = effectiveToughness(g, source)
	if !hasToughness || toughness != 4 {
		t.Fatalf("toughness at threshold = %d (present %t), want 4", toughness, hasToughness)
	}
	if got := permanentEffectiveColors(g, source); len(got) != 1 || got[0] != color.Black {
		t.Fatalf("colors at threshold = %v, want [black]", got)
	}
	if !hasKeyword(g, source, keyword) {
		t.Fatalf("printed %v keyword missing at threshold", keyword)
	}

	actions := engine.legalActivateAbilityActions(g, game.Player1)
	targetAction, ok := possessedTargetAction(actions, source.ObjectID, target.ObjectID)
	if !ok {
		t.Fatal("granted destruction ability did not offer the matching-color target")
	}
	if _, ok := possessedTargetAction(actions, source.ObjectID, wrongColorTarget.ObjectID); ok {
		t.Fatal("granted destruction ability offered a wrong-color target")
	}
	if !engine.applyAction(g, game.Player1, targetAction) {
		t.Fatal("could not activate the granted destruction ability")
	}
	if !source.Tapped {
		t.Fatal("activation did not pay its tap cost")
	}
	if got := g.Players[game.Player1].ManaPool.Total(); got != 0 {
		t.Fatalf("mana remaining after {2}{B} activation = %d, want 0", got)
	}
	engine.resolveTopOfStack(g, &TurnLog{})
	if !g.Stack.IsEmpty() {
		t.Fatal("destruction ability remained on the stack after resolution")
	}
	if !g.Players[game.Player2].Graveyard.Contains(target.CardInstanceID) {
		t.Fatal("matching-color target was not destroyed into its owner's graveyard")
	}
	if g.Players[game.Player2].Graveyard.Contains(wrongColorTarget.CardInstanceID) {
		t.Fatal("wrong-color target was destroyed")
	}
}

func possessedTargetAction(actions []action.Action, sourceID, targetID game.ObjectID) (action.Action, bool) {
	for _, candidate := range actions {
		activation, ok := candidate.ActivateAbilityPayload()
		if !ok || activation.SourceID != sourceID || len(activation.Targets) != 1 {
			continue
		}
		target := activation.Targets[0]
		if target.Kind == game.TargetPermanent && target.PermanentID == targetID {
			return candidate, true
		}
	}
	return action.Action{}, false
}

func possessedTargetCreature(name string, creatureColor color.Color) *game.CardDef {
	return &game.CardDef{CardFace: game.CardFace{
		Name:      name,
		Colors:    []color.Color{creatureColor},
		Types:     []types.Card{types.Creature},
		Power:     opt.Val(game.PT{Value: 1}),
		Toughness: opt.Val(game.PT{Value: 1}),
	}}
}
