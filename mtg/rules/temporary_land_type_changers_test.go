package rules

import (
	"testing"

	"github.com/natefinch/council4/mtg/cards"
	"github.com/natefinch/council4/mtg/cards/authored"
	"github.com/natefinch/council4/mtg/cards/cardset"
	"github.com/natefinch/council4/mtg/game"
	"github.com/natefinch/council4/mtg/game/action"
	"github.com/natefinch/council4/mtg/game/types"
)

// Source review: pinned Oracle corpus SHA-256 6da9ced0e19bd384771ab8f14051cc45a8dc90302082b875fa6e039d2399a1b4.
// Slimy Kavu, Oracle ID 95625072-c457-4224-b509-5feaa35e9ca6, printing
// 8e82044d-88cd-4ee4-8ec9-e71a0a85ed46: {2}{R}, Creature — Kavu, 2/2,
// "{T}: Target land becomes a Swamp until end of turn." Current Scryfall
// printing URL https://api.scryfall.com/cards/8e82044d-88cd-4ee4-8ec9-e71a0a85ed46
// and rulings URL https://api.scryfall.com/cards/8e82044d-88cd-4ee4-8ec9-e71a0a85ed46/rulings
// were retrieved 2026-12-24; rulings returned an empty list.
// Official WotC Comprehensive Rules effective 2026-11-06, verified at
// https://magic.wizards.com/en/rules and read from
// https://media.wizards.com/2026/downloads/MagicCompRules%2020261106.txt:
// 115.1c/115.2, 117.1b, 305.6–305.7, 514.2, 602.2a–b, 602.5a, 611.2a,
// 613.1d. The land is targeted when activated, the creature pays {T}, the
// resolving effect replaces its land types and abilities from its rules text
// with Swamp through cleanup, retains other card types/supertypes and external
// grants, and CR 305.6 supplies Swamp's intrinsic black-mana ability.
func TestSlimyKavuActivatesLandAsSwamp(t *testing.T) {
	runTemporaryLandTypeChangerScenario(t, authored.SlimyKavu, "Slimy Kavu", types.Swamp, false)
}

// Source review: pinned Oracle corpus SHA-256 6da9ced0e19bd384771ab8f14051cc45a8dc90302082b875fa6e039d2399a1b4.
// Tidal Warrior, Oracle ID 9a1bc869-08a1-4a70-9c9f-2e02e47cd95b, printing
// 24a16bf4-de91-49b0-bc6e-ab1d38a484e9: {U}, Creature — Merfolk Warrior,
// 1/1, "{T}: Target land becomes an Island until end of turn." Current Scryfall
// printing URL https://api.scryfall.com/cards/24a16bf4-de91-49b0-bc6e-ab1d38a484e9
// and rulings URL https://api.scryfall.com/cards/24a16bf4-de91-49b0-bc6e-ab1d38a484e9/rulings
// were retrieved 2026-12-24; rulings returned an empty list.
// Official WotC Comprehensive Rules effective 2026-11-06, verified at
// https://magic.wizards.com/en/rules and read from
// https://media.wizards.com/2026/downloads/MagicCompRules%2020261106.txt:
// 115.1c/115.2, 117.1b, 305.6–305.7, 514.2, 602.2a–b, 602.5a, 611.2a,
// 613.1d. The land is targeted when activated, the creature pays {T}, the
// resolving effect replaces its land types and abilities from its rules text
// with Island through cleanup, retains other card types/supertypes and external
// grants, and CR 305.6 supplies Island's intrinsic blue-mana ability.
func TestTidalWarriorActivatesLandAsIsland(t *testing.T) {
	runTemporaryLandTypeChangerScenario(t, authored.TidalWarrior, "Tidal Warrior", types.Island, true)
}

// Source review: pinned Oracle corpus SHA-256 6da9ced0e19bd384771ab8f14051cc45a8dc90302082b875fa6e039d2399a1b4.
// Kavu Recluse, Oracle ID d44ff432-7485-448f-a08d-8417e18b8820, printing
// 6f04ac02-3eff-4a66-8320-ee7b4357522f: {2}{R}, Creature — Kavu, 2/2,
// "{T}: Target land becomes a Forest until end of turn." Current Scryfall
// printing URL https://api.scryfall.com/cards/6f04ac02-3eff-4a66-8320-ee7b4357522f
// and rulings URL https://api.scryfall.com/cards/6f04ac02-3eff-4a66-8320-ee7b4357522f/rulings
// were retrieved 2026-12-24; rulings returned an empty list.
// Official WotC Comprehensive Rules effective 2026-11-06, verified at
// https://magic.wizards.com/en/rules and read from
// https://media.wizards.com/2026/downloads/MagicCompRules%2020261106.txt:
// 115.1c/115.2, 117.1b, 305.6–305.7, 514.2, 602.2a–b, 602.5a, 611.2a,
// 613.1d. The land is targeted when activated, the creature pays {T}, the
// resolving effect replaces its land types and abilities from its rules text
// with Forest through cleanup, retains other card types/supertypes and external
// grants, and CR 305.6 supplies Forest's intrinsic green-mana ability.
func TestKavuRecluseActivatesLandAsForest(t *testing.T) {
	runTemporaryLandTypeChangerScenario(t, authored.KavuRecluse, "Kavu Recluse", types.Forest, false)
}

func runTemporaryLandTypeChangerScenario(t *testing.T, entry cardset.Entry, name string, newType types.Sub, verifyCleanup bool) {
	t.Helper()
	registry := cards.NewDefaultRegistry()
	def, err := registry.LookupOracleID(entry.OracleID)
	if err != nil {
		t.Fatalf("exact default-registry lookup for %s failed: %v", name, err)
	}
	if def.Name != name {
		t.Fatalf("exact default-registry lookup returned %q, want %q", def.Name, name)
	}

	engine := NewEngine(nil)
	g := game.NewGame([game.NumPlayers]game.PlayerConfig{})
	setMainPhasePriority(g, game.Player1)
	source := addCombatPermanent(g, game.Player1, def)
	source.SummoningSick = false
	target := addCombatPermanent(g, game.Player2, &game.CardDef{CardFace: game.CardFace{
		Name:     "Plains to change",
		Types:    []types.Card{types.Land},
		Subtypes: []types.Sub{types.Plains},
	}})
	if !permanentHasSubtype(g, target, types.Plains) || permanentHasSubtype(g, target, newType) {
		t.Fatal("target land does not begin as a Plains")
	}

	activation := action.ActivateAbility(
		source.ObjectID, def.ActivatedAbilityIndex(0),
		[]game.Target{game.PermanentTarget(target.ObjectID)}, 0,
	)
	if !containsAction(engine.legalActions(g, game.Player1), activation) {
		t.Fatalf("%s was not available to target a land", name)
	}
	if !engine.applyAction(g, game.Player1, activation) {
		t.Fatalf("%s activation failed", name)
	}
	if !source.Tapped {
		t.Fatalf("%s did not pay its tap cost", name)
	}
	if !permanentHasSubtype(g, target, types.Plains) || permanentHasSubtype(g, target, newType) {
		t.Fatal("land changed before the activated ability resolved")
	}

	engine.resolveTopOfStack(g, &TurnLog{})
	if !permanentHasSubtype(g, target, newType) || permanentHasSubtype(g, target, types.Plains) {
		t.Fatalf("target land subtypes after %s resolves = %v", name, effectivePermanentValues(g, target).subtypes)
	}
	if verifyCleanup {
		expireCleanupDurations(g)
		if !permanentHasSubtype(g, target, types.Plains) || permanentHasSubtype(g, target, newType) {
			t.Fatalf("target land subtypes after cleanup = %v, want its original Plains type", effectivePermanentValues(g, target).subtypes)
		}
	}
}
