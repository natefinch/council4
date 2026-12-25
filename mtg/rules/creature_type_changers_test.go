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
	"github.com/natefinch/council4/opt"
)

// Source review: Unnatural Selection, Oracle ID 0be10525-09dc-4970-b495-2db7d4d3c3e7,
// APC 32 printing revision c575e2cb-3990-4c73-b81c-e16311ec6bbb; pinned Oracle text:
// "{1}: Choose a creature type other than Wall. Target creature becomes that type until end of turn."
// Scryfall rulings https://api.scryfall.com/cards/c575e2cb-3990-4c73-b81c-e16311ec6bbb/rulings
// retrieved 2026-12-24; WotC ruling 2004-10-04: "You must choose a creature type that already exists in Magic."
// Raw response retained at .cardwork/sources/unnatural-selection-rulings.json.
// Official Wizards Comprehensive Rules effective 2026-11-06,
// https://media.wizards.com/2026/downloads/MagicCompRules%2020261106.txt; verified local copy
// .cardwork/sources/MagicCompRules-20261106.txt, SHA-256 524f5195a1e5f54bb13c735edf399ac717a4458e2713f398d1a3e6877186b829.
// Read CR 115.1c, 205.1a/205.3e/m, 602.1/602.2a-b, 608.2b/d, 611.1/2a, and 613.1d/7b:
// choose a target and pay {1} on activation; on resolution choose one existing creature type other than Wall,
// replace the target's creature types but not its other subtype families, until end of turn.
func TestUnnaturalSelectionAenarTypeChange(t *testing.T) {
	t.Run("Unnatural Selection", func(t *testing.T) {
		runCreatureTypeChangerScenario(t, authored.UnnaturalSelection, 1, 0, false)
	})
}

// Source review: Mistform Mutant, Oracle ID 0f4350e2-48c7-4d2b-9384-4864232756ad,
// ONS 95 printing revision a25b2697-5d7f-490a-8474-c775096e681e; pinned Oracle text:
// "{1}{U}: Choose a creature type other than Wall. Target creature becomes that type until end of turn."
// Scryfall rulings https://api.scryfall.com/cards/a25b2697-5d7f-490a-8474-c775096e681e/rulings
// retrieved 2026-12-24; empty list. Raw response retained at .cardwork/sources/mistform-mutant-rulings.json.
// Official Wizards Comprehensive Rules effective 2026-11-06,
// https://media.wizards.com/2026/downloads/MagicCompRules%2020261106.txt; verified local copy
// .cardwork/sources/MagicCompRules-20261106.txt, SHA-256 524f5195a1e5f54bb13c735edf399ac717a4458e2713f398d1a3e6877186b829.
// Read CR 115.1c, 205.1a/205.3e/m, 602.1/602.2a-b, 608.2b/d, 611.1/2a, and 613.1d/7b:
// choose a target and pay {1}{U} on activation; on resolution choose one existing creature type other than Wall,
// replace the target's creature types but not its other subtype families, until end of turn.
func TestMistformMutantAenarTypeChange(t *testing.T) {
	t.Run("Mistform Mutant", func(t *testing.T) {
		runCreatureTypeChangerScenario(t, authored.MistformMutant, 1, 1, false)
	})
}

// Source review: Imagecrafter, Oracle ID 9a0c6b4d-b16a-4849-9106-047b009a99b3,
// ONS 87 printing revision 91be6441-8a45-43e4-8d12-a886dcaadbd3; pinned Oracle text:
// "{T}: Choose a creature type other than Wall. Target creature becomes that type until end of turn."
// Scryfall rulings https://api.scryfall.com/cards/91be6441-8a45-43e4-8d12-a886dcaadbd3/rulings
// retrieved 2026-12-24; empty list. Raw response retained at .cardwork/sources/imagecrafter-rulings.json.
// Official Wizards Comprehensive Rules effective 2026-11-06,
// https://media.wizards.com/2026/downloads/MagicCompRules%2020261106.txt; verified local copy
// .cardwork/sources/MagicCompRules-20261106.txt, SHA-256 524f5195a1e5f54bb13c735edf399ac717a4458e2713f398d1a3e6877186b829.
// Read CR 115.1c, 205.1a/205.3e/m, 602.1/602.2a-b/602.5a, 608.2b/d, 611.1/2a, and 613.1d/7b:
// choose a target and tap Imagecrafter on activation; on resolution choose one existing creature type other than Wall,
// replace the target's creature types but not its other subtype families, until end of turn.
func TestImagecrafterAenarTypeChange(t *testing.T) {
	t.Run("Imagecrafter", func(t *testing.T) {
		runCreatureTypeChangerScenario(t, authored.Imagecrafter, 0, 0, true)
	})
}

func runCreatureTypeChangerScenario(t *testing.T, entry cardset.Entry, generic, blue int, tapSource bool) {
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
	source := addCombatPermanent(g, game.Player1, cardDef)
	source.SummoningSick = false
	target := addCombatPermanent(g, game.Player2, &game.CardDef{CardFace: game.CardFace{
		Name:     "Artifact Creature Type-Change Target",
		Types:    []types.Card{types.Artifact, types.Creature},
		Subtypes: []types.Sub{types.Equipment, types.Human, types.Soldier},
		Power:    opt.Val(game.PT{Value: 2}), Toughness: opt.Val(game.PT{Value: 2}),
	}})
	activation := action.ActivateAbility(source.ObjectID, 0, []game.Target{game.PermanentTarget(target.ObjectID)}, 0)
	if generic+blue > 0 && containsAction(engine.legalActions(g, game.Player1), activation) {
		t.Fatal("ability was available without its mana cost")
	}
	g.Players[game.Player1].ManaPool.Add(mana.C, generic)
	g.Players[game.Player1].ManaPool.Add(mana.U, blue)
	if !containsAction(engine.legalActions(g, game.Player1), activation) {
		t.Fatal("ability was unavailable with its printed cost and a legal creature target")
	}
	if !engine.applyAction(g, game.Player1, activation) {
		t.Fatal("ability activation failed")
	}
	if !g.Players[game.Player1].ManaPool.IsEmpty() {
		t.Fatal("ability did not pay its printed mana cost")
	}
	if source.Tapped != tapSource {
		t.Fatalf("source tapped = %v, want %v", source.Tapped, tapSource)
	}
	if permanentHasSubtype(g, target, types.Aenar) {
		t.Fatal("creature type change applied before the ability resolved")
	}

	choice := &creatureTypeChoiceProbeAgent{wanted: types.Aenar}
	var agents [game.NumPlayers]PlayerAgent
	agents[game.Player1] = choice
	engine.resolveTopOfStackWithChoices(g, agents, &TurnLog{})
	if len(choice.request.Options) != len(types.SubtypesForType(types.Creature))-1 {
		t.Fatalf("offered %d creature types, want every existing creature type except Wall", len(choice.request.Options))
	}
	if !choice.offered {
		t.Fatal("Aenar was not offered as a creature type")
	}
	for _, option := range choice.request.Options {
		if option.Label == string(types.Wall) {
			t.Fatal("Wall was offered despite the card's restriction")
		}
	}
	if !permanentHasSubtype(g, target, types.Aenar) || permanentHasSubtype(g, target, types.Human) || permanentHasSubtype(g, target, types.Soldier) {
		t.Fatalf("target creature types after choosing Aenar = %v", effectivePermanentValues(g, target).subtypes)
	}
	if !permanentHasSubtype(g, target, types.Equipment) {
		t.Fatalf("noncreature Equipment subtype was lost: %v", effectivePermanentValues(g, target).subtypes)
	}
}

type creatureTypeChoiceProbeAgent struct {
	firstLegalAgent
	wanted  types.Sub
	request game.ChoiceRequest
	offered bool
}

func (a *creatureTypeChoiceProbeAgent) ChooseChoice(_ PlayerObservation, request game.ChoiceRequest) []int {
	a.request = request
	for _, option := range request.Options {
		if option.Label == string(a.wanted) {
			a.offered = true
			return []int{option.Index}
		}
	}
	return request.DefaultSelection
}
