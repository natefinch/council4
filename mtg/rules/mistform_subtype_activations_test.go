package rules

import (
	"testing"

	"github.com/natefinch/council4/mtg/cardprogram"
	"github.com/natefinch/council4/mtg/cards"
	"github.com/natefinch/council4/mtg/cards/authored"
	"github.com/natefinch/council4/mtg/cards/cardset"
	"github.com/natefinch/council4/mtg/game"
	"github.com/natefinch/council4/mtg/game/action"
	"github.com/natefinch/council4/mtg/game/mana"
	"github.com/natefinch/council4/mtg/game/types"
)

// Source review: Mistform Stalker, Oracle ID 0f9c4b56-7ad7-4262-8079-3eee5f0cdd3b,
// printing revision 9e80d109-b73f-4b5d-b9e4-534e8d69633f; pinned Oracle text:
// "{1}: This creature becomes the creature type of your choice until end of turn.
// {2}{U}{U}: This creature gets +2/+2 and gains flying until end of turn."
// Scryfall rulings https://api.scryfall.com/cards/9e80d109-b73f-4b5d-b9e4-534e8d69633f/rulings
// retrieved 2026-12-24; empty list. Raw response: .cardwork/source-review/mistform-stalker-rulings.json.
// Official Wizards Comprehensive Rules effective 2026-11-06,
// https://media.wizards.com/2026/downloads/MagicCompRules%2020261106.txt; verified local copy
// .cardwork/source-review/MagicCompRules-20261106.txt, SHA-256 524f5195a1e5f54bb13c735edf399ac717a4458e2713f398d1a3e6877186b829.
// Read CR 205.1a, 205.3e/m, 602.1/602.2a-b, 608.2c-d, 611.1/2a,
// 613.1d/f/g and 613.7b, 702.9a-b: pay each activation cost when activated;
// choose one existing creature type on resolution (Wall is allowed); set the
// creature subtype, +2/+2 and flying last until end of turn.
func TestMistformStalkerSubtypeActivation(t *testing.T) {
	t.Run("Mistform Stalker", func(t *testing.T) {
		engine, g, source := runMistformSubtypeActivation(t, authored.MistformStalker, types.Wall, 1, 1, false)
		runMistformStalkerBoost(t, engine, g, source)
	})
}

// Source review: Mistform Dreamer, Oracle ID 5c679c43-5990-4dcf-a36e-865c17bdea32,
// printing revision ff34e303-c94a-4f5f-b9f6-8d48e6aac383; pinned Oracle text:
// "Flying\n{1}: This creature becomes the creature type of your choice until end of turn."
// Scryfall rulings https://api.scryfall.com/cards/ff34e303-c94a-4f5f-b9f6-8d48e6aac383/rulings
// retrieved 2026-12-24; empty list. Raw response: .cardwork/source-review/mistform-dreamer-rulings.json.
// Official Wizards Comprehensive Rules effective 2026-11-06,
// https://media.wizards.com/2026/downloads/MagicCompRules%2020261106.txt; verified local copy
// .cardwork/source-review/MagicCompRules-20261106.txt, SHA-256 524f5195a1e5f54bb13c735edf399ac717a4458e2713f398d1a3e6877186b829.
// Read CR 205.1a, 205.3e/m, 602.1/602.2a-b, 608.2c-d, 611.1/2a,
// 613.1d/f/g and 613.7b, 702.9a-b: pay {1} on activation, choose one
// existing creature type on resolution, and replace Illusion through end of
// turn; flying limits which creatures can block it.
func TestMistformDreamerSubtypeActivation(t *testing.T) {
	t.Run("Mistform Dreamer", func(t *testing.T) {
		runMistformSubtypeActivation(t, authored.MistformDreamer, types.Aenar, 2, 1, true)
	})
}

// Source review: Mistform Skyreaver, Oracle ID 6a291cf5-13cc-4e04-a565-f36650fbe5a1,
// printing revision e394e096-ea70-4813-9039-e4bd065d0a17; pinned Oracle text:
// "Flying\n{1}: This creature becomes the creature type of your choice until end of turn."
// Scryfall rulings https://api.scryfall.com/cards/e394e096-ea70-4813-9039-e4bd065d0a17/rulings
// retrieved 2026-12-24; empty list. Raw response: .cardwork/source-review/mistform-skyreaver-rulings.json.
// Official Wizards Comprehensive Rules effective 2026-11-06,
// https://media.wizards.com/2026/downloads/MagicCompRules%2020261106.txt; verified local copy
// .cardwork/source-review/MagicCompRules-20261106.txt, SHA-256 524f5195a1e5f54bb13c735edf399ac717a4458e2713f398d1a3e6877186b829.
// Read CR 205.1a, 205.3e/m, 602.1/602.2a-b, 608.2c-d, 611.1/2a,
// 613.1d/f/g and 613.7b, 702.9a-b: pay {1} on activation, choose one
// existing creature type on resolution, and replace Illusion through end of
// turn; flying limits which creatures can block it.
func TestMistformSkyreaverSubtypeActivation(t *testing.T) {
	t.Run("Mistform Skyreaver", func(t *testing.T) {
		runMistformSubtypeActivation(t, authored.MistformSkyreaver, types.Soldier, 6, 6, true)
	})
}

// Source review: Mistform Seaswift, Oracle ID 268f423e-b368-4561-ae24-db0f7ca775f4,
// printing revision b2f6c73c-8162-499f-8d16-92f17c0c2bee; pinned Oracle corpus
// 6da9ced0e19bd384771ab8f14051cc45a8dc90302082b875fa6e039d2399a1b4 text:
// "Flying\n{1}: This creature becomes the creature type of your choice until end of turn.\nMorph {1}{U} (You may cast this card face down as a 2/2 creature for {3}. Turn it face up any time for its morph cost.)"
// Scryfall rulings https://api.scryfall.com/cards/b2f6c73c-8162-499f-8d16-92f17c0c2bee/rulings
// retrieved 2026-12-26; empty list. Raw response: .cardwork/sources/mistform-seaswift-rulings.json.
// Official Wizards Comprehensive Rules effective 2026-11-06,
// https://media.wizards.com/2026/downloads/MagicCompRules%2020261106.txt; verified local copy
// .cardwork/MagicCompRules-20261106.txt, SHA-256 524f5195a1e5f54bb13c735edf399ac717a4458e2713f398d1a3e6877186b829.
// Read CR 116.2b, 117.1b, 205.1a/205.3e/m, 602.1a/602.2a-b, 608.2c-d, 611.2a,
// 613.1d/7b, 702.9b, 702.37a/c/e, and 708.2a/4-8: pay {3} to cast face down,
// pay {1}{U} to turn face up, then pay {1} to activate; choose an existing
// creature type on resolution, replacing Illusion until end of turn.
func TestMistformSeaswiftMorphAndSubtypeActivation(t *testing.T) {
	t.Run("Mistform Seaswift", func(t *testing.T) {
		runMistformMorphSubtypeActivation(t, authored.MistformSeaswift, 1, 1, 3, 1)
	})
}

// Source review: Mistform Shrieker, Oracle ID 50fe31e9-473e-4d2f-b1b5-3eef3c7bb0e6,
// printing revision 1082eea2-5e83-48d4-b02b-a22e7cbe2054; pinned Oracle corpus
// 6da9ced0e19bd384771ab8f14051cc45a8dc90302082b875fa6e039d2399a1b4 text:
// "Flying\n{1}: This creature becomes the creature type of your choice until end of turn.\nMorph {3}{U}{U} (You may cast this card face down as a 2/2 creature for {3}. Turn it face up any time for its morph cost.)"
// Scryfall rulings https://api.scryfall.com/cards/1082eea2-5e83-48d4-b02b-a22e7cbe2054/rulings
// retrieved 2026-12-26; empty list. Raw response: .cardwork/sources/mistform-shrieker-rulings.json.
// Official Wizards Comprehensive Rules effective 2026-11-06,
// https://media.wizards.com/2026/downloads/MagicCompRules%2020261106.txt; verified local copy
// .cardwork/MagicCompRules-20261106.txt, SHA-256 524f5195a1e5f54bb13c735edf399ac717a4458e2713f398d1a3e6877186b829.
// Read CR 116.2b, 117.1b, 205.1a/205.3e/m, 602.1a/602.2a-b, 608.2c-d, 611.2a,
// 613.1d/7b, 702.9b, 702.37a/c/e, and 708.2a/4-8: pay {3} to cast face down,
// pay {3}{U}{U} to turn face up, then pay {1} to activate; choose an existing
// creature type on resolution, replacing Illusion until end of turn.
func TestMistformShriekerMorphAndSubtypeActivation(t *testing.T) {
	t.Run("Mistform Shrieker", func(t *testing.T) {
		runMistformMorphSubtypeActivation(t, authored.MistformShrieker, 3, 2, 3, 3)
	})
}

func runMistformMorphSubtypeActivation(t *testing.T, entry cardset.Entry, morphGeneric, morphBlue, power, toughness int) {
	t.Helper()
	catalog, err := cardprogram.NewCatalog(entry.Programs)
	if err != nil {
		t.Fatal(err)
	}
	registry := cards.NewDefaultRegistry()
	cardDef, err := registry.LookupOracleID(entry.OracleID)
	if err != nil {
		t.Fatalf("exact default-registry lookup for %q failed: %v", entry.Name, err)
	}
	if cardDef.Name != entry.Name {
		t.Fatalf("exact default-registry lookup returned %q, want %q", cardDef.Name, entry.Name)
	}

	engine := NewEngineWithPrograms(nil, catalog)
	g := game.NewGame([game.NumPlayers]game.PlayerConfig{})
	setMainPhasePriority(g, game.Player1)
	cardID := addCardToHand(g, game.Player1, cardDef)
	g.Players[game.Player1].ManaPool.Add(mana.C, 3)
	faceDownCast := actionBuild.castFaceDown(cardID, game.FaceFront, game.FaceDownMorph)
	if !containsAction(engine.legalActions(g, game.Player1), faceDownCast) {
		t.Fatal("Morph face-down cast was unavailable for {3}")
	}
	if !engine.applyAction(g, game.Player1, faceDownCast) {
		t.Fatal("Morph face-down cast failed")
	}
	if !g.Players[game.Player1].ManaPool.IsEmpty() {
		t.Fatal("Morph face-down cast did not pay {3}")
	}
	engine.resolveTopOfStack(g, &TurnLog{})
	source := permanentForCard(g, cardID)
	if source == nil || !source.FaceDown {
		t.Fatal("Morph spell did not resolve as a face-down permanent")
	}
	values := effectivePermanentValues(g, source)
	if values.power != 2 || values.toughness != 2 {
		t.Fatalf("face-down characteristics = %d/%d, want 2/2", values.power, values.toughness)
	}

	setMainPhasePriority(g, game.Player1)
	g.Players[game.Player1].ManaPool.Add(mana.C, morphGeneric)
	g.Players[game.Player1].ManaPool.Add(mana.U, morphBlue)
	turnFaceUp := actionBuild.turnFaceUp(source.ObjectID)
	if !containsAction(engine.legalActions(g, game.Player1), turnFaceUp) {
		t.Fatal("permanent was unavailable to turn face up for its printed Morph cost")
	}
	if !engine.applyAction(g, game.Player1, turnFaceUp) {
		t.Fatal("turn face up for Morph cost failed")
	}
	if !g.Players[game.Player1].ManaPool.IsEmpty() {
		t.Fatal("turn-face-up action did not pay the printed Morph cost")
	}
	if source.FaceDown || permanentEffectiveName(g, source) != entry.Name {
		t.Fatalf("face-up state = faceDown %v, name %q; want face-up %q",
			source.FaceDown, permanentEffectiveName(g, source), entry.Name)
	}
	values = effectivePermanentValues(g, source)
	if values.power != power || values.toughness != toughness || !values.keywords.has(game.Flying) {
		t.Fatalf("face-up characteristics = %d/%d flying %v, want %d/%d flying",
			values.power, values.toughness, values.keywords.has(game.Flying), power, toughness)
	}

	activation := action.ActivateAbility(source.ObjectID, 0, nil, 0)
	if containsAction(engine.legalActions(g, game.Player1), activation) {
		t.Fatal("subtype ability was available without its {1} activation cost")
	}
	g.Players[game.Player1].ManaPool.Add(mana.C, 1)
	if !containsAction(engine.legalActions(g, game.Player1), activation) {
		t.Fatal("subtype ability was unavailable with {1} and no target requirement")
	}
	if !engine.applyAction(g, game.Player1, activation) {
		t.Fatal("subtype ability activation failed")
	}
	if !g.Players[game.Player1].ManaPool.IsEmpty() {
		t.Fatal("subtype ability did not pay {1}")
	}
	values = effectivePermanentValues(g, source)
	if len(values.subtypes) != 1 || values.subtypes[0] != types.Illusion {
		t.Fatalf("subtype changed before the ability resolved: %v", values.subtypes)
	}

	choice := &creatureTypeChoiceProbeAgent{wanted: types.Wall}
	agents := simPassPolicies()
	agents[game.Player1] = choice
	engine.resolveTopOfStackWithChoices(g, agents, &TurnLog{})
	if !choice.offered || choice.request.Kind != game.ChoiceResolution ||
		choice.request.Player != game.Player1 || choice.request.MinChoices != 1 ||
		choice.request.MaxChoices != 1 ||
		len(choice.request.Options) != len(types.SubtypesForType(types.Creature)) {
		t.Fatalf("choice request = %+v, offered Wall = %v", choice.request, choice.offered)
	}
	values = effectivePermanentValues(g, source)
	if len(values.subtypes) != 1 || values.subtypes[0] != types.Wall {
		t.Fatalf("creature types after resolution = %v, want only Wall", values.subtypes)
	}
}

func runMistformSubtypeActivation(t *testing.T, entry cardset.Entry, chosenType types.Sub, power, toughness int, flying bool) (*Engine, *game.Game, *game.Permanent) {
	t.Helper()
	catalog, err := cardprogram.NewCatalog(entry.Programs)
	if err != nil {
		t.Fatal(err)
	}
	cardDef, err := cards.NewDefaultRegistry().LookupOracleID(entry.OracleID)
	if err != nil {
		t.Fatalf("exact default-registry lookup for %q failed: %v", entry.Name, err)
	}
	if cardDef.Name != entry.Name {
		t.Fatalf("exact default-registry lookup returned %q, want %q", cardDef.Name, entry.Name)
	}
	engine := NewEngineWithPrograms(nil, catalog)
	g := game.NewGame([game.NumPlayers]game.PlayerConfig{})
	setMainPhasePriority(g, game.Player1)
	source := addCombatPermanent(g, game.Player1, cardDef)
	source.SummoningSick = false
	values := effectivePermanentValues(g, source)
	if values.power != power || values.toughness != toughness || values.keywords.has(game.Flying) != flying {
		t.Fatalf("initial characteristics = %d/%d flying %v, want %d/%d flying %v",
			values.power, values.toughness, values.keywords.has(game.Flying), power, toughness, flying)
	}
	if len(values.subtypes) != 1 || values.subtypes[0] != types.Illusion {
		t.Fatalf("initial subtypes = %v, want only Illusion", values.subtypes)
	}

	activation := action.ActivateAbility(source.ObjectID, 0, nil, 0)
	if containsAction(engine.legalActions(g, game.Player1), activation) {
		t.Fatal("subtype ability was available without its {1} activation cost")
	}
	g.Players[game.Player1].ManaPool.Add(mana.C, 1)
	if !containsAction(engine.legalActions(g, game.Player1), activation) {
		t.Fatal("subtype ability was unavailable with {1} and no target requirement")
	}
	if !engine.applyAction(g, game.Player1, activation) {
		t.Fatal("subtype ability activation failed")
	}
	if !g.Players[game.Player1].ManaPool.IsEmpty() {
		t.Fatal("subtype ability did not pay {1}")
	}
	if values := effectivePermanentValues(g, source); len(values.subtypes) != 1 || values.subtypes[0] != types.Illusion {
		t.Fatalf("subtype changed before the ability resolved: %v", values.subtypes)
	}

	choice := &creatureTypeChoiceProbeAgent{wanted: chosenType}
	var agents [game.NumPlayers]PlayerAgent
	agents[game.Player1] = choice
	engine.resolveTopOfStackWithChoices(g, agents, &TurnLog{})
	if !choice.offered {
		t.Fatalf("%s was not offered as a creature type", chosenType)
	}
	if len(choice.request.Options) != len(types.SubtypesForType(types.Creature)) ||
		choice.request.Player != game.Player1 ||
		choice.request.Kind != game.ChoiceResolution ||
		choice.request.MinChoices != 1 || choice.request.MaxChoices != 1 {
		t.Fatalf("creature-type choice request = %+v", choice.request)
	}
	wallOffered := false
	for _, option := range choice.request.Options {
		if option.Label == string(types.Wall) {
			wallOffered = true
			break
		}
	}
	if !wallOffered {
		t.Fatal("Wall was not offered despite no Oracle restriction excluding it")
	}
	values = effectivePermanentValues(g, source)
	if len(values.subtypes) != 1 || values.subtypes[0] != chosenType {
		t.Fatalf("subtypes after resolution = %v, want only %s", values.subtypes, chosenType)
	}
	return engine, g, source
}

func runMistformStalkerBoost(t *testing.T, engine *Engine, g *game.Game, source *game.Permanent) {
	t.Helper()
	setMainPhasePriority(g, game.Player1)
	activation := action.ActivateAbility(source.ObjectID, 1, nil, 0)
	if containsAction(engine.legalActions(g, game.Player1), activation) {
		t.Fatal("power-up ability was available without its {2}{U}{U} activation cost")
	}
	g.Players[game.Player1].ManaPool.Add(mana.C, 2)
	g.Players[game.Player1].ManaPool.Add(mana.U, 2)
	if !containsAction(engine.legalActions(g, game.Player1), activation) {
		t.Fatal("power-up ability was unavailable with its {2}{U}{U} cost")
	}
	if !engine.applyAction(g, game.Player1, activation) {
		t.Fatal("power-up ability activation failed")
	}
	if !g.Players[game.Player1].ManaPool.IsEmpty() {
		t.Fatal("power-up ability did not pay {2}{U}{U}")
	}
	engine.resolveTopOfStackWithChoices(g, [game.NumPlayers]PlayerAgent{}, &TurnLog{})
	values := effectivePermanentValues(g, source)
	if values.power != 3 || values.toughness != 3 || !values.keywords.has(game.Flying) {
		t.Fatalf("after power-up = %d/%d flying %v, want 3/3 flying",
			values.power, values.toughness, values.keywords.has(game.Flying))
	}
}
