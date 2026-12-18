package rules

import (
	"testing"

	"github.com/natefinch/council4/mtg/cards"
	"github.com/natefinch/council4/mtg/game"
	"github.com/natefinch/council4/mtg/game/action"
	"github.com/natefinch/council4/mtg/game/mana"
	"github.com/natefinch/council4/mtg/game/types"
)

// Source review: pinned corpus SHA-256 6da9ced0e19bd384771ab8f14051cc45a8dc90302082b875fa6e039d2399a1b4;
// Myr Matrix Oracle ID 46a07fdd-0ca3-4654-9caa-a88fae80c414, printing
// 4a1af62e-d566-4f39-a467-244602c9240b: {5}, Artifact.
// Exact Oracle text: “Indestructible (Effects that say "destroy" don't destroy
// this artifact.) Myr creatures get +1/+1. {5}: Create a 1/1 colorless Myr
// artifact creature token.” Scryfall rulings
// https://api.scryfall.com/cards/4a1af62e-d566-4f39-a467-244602c9240b/rulings
// returned an empty list on 2026-12-18 (retrieved 2026-12-18).
// Official Wizards Comprehensive Rules effective 2026-11-06, linked from
// https://magic.wizards.com/en/rules and read at
// https://media.wizards.com/2026/downloads/MagicCompRules%2020261106.txt
// (verified local copy .cardwork/MagicCompRules-20261106.txt, SHA-256
// 524f5195a1e5f54bb13c735edf399ac717a4458e2713f398d1a3e6877186b829), matching
// the edition cited by docs/adr/0013-plan-then-commit-payment.md: 111.1-4
// require the created token's characteristics and Myr subtype; 602.1-2 and
// 601.2f-h govern paying the two {5} costs; 613.1g/613.4c apply the +1/+1
// continuously in layer 7c; 702.12a-b means destroy effects cannot destroy
// Myr Matrix.
func TestMyrMatrixCreatesBoostedMyrAndIsIndestructible(t *testing.T) {
	registry := cards.NewDefaultRegistry()
	def, err := registry.LookupOracleID("46a07fdd-0ca3-4654-9caa-a88fae80c414")
	if err != nil {
		t.Fatal(err)
	}
	if def.Name != "Myr Matrix" {
		t.Fatalf("Oracle ID lookup returned %q, want Myr Matrix", def.Name)
	}

	engine := NewEngineWithPrograms(nil, registry.Programs())
	g := game.NewGame([game.NumPlayers]game.PlayerConfig{})
	setMainPhasePriority(g, game.Player1)
	cardID := addCardToHand(g, game.Player1, def)
	g.Players[game.Player1].ManaPool.Add(mana.C, 5)
	if !engine.applyAction(g, game.Player1, action.CastSpell(cardID, nil, 0, nil)) {
		t.Fatal("could not cast Myr Matrix for {5}")
	}
	if !g.Players[game.Player1].ManaPool.IsEmpty() {
		t.Fatal("casting Myr Matrix did not pay {5}")
	}
	engine.resolveTopOfStackWithChoices(g, simPassPolicies(), &TurnLog{})
	matrix := permanentForCard(g, cardID)
	if matrix == nil || !hasKeyword(g, matrix, game.Indestructible) {
		t.Fatal("Myr Matrix did not enter with indestructible")
	}

	g.Players[game.Player1].ManaPool.Add(mana.C, 5)
	if !engine.applyAction(g, game.Player1, action.ActivateAbility(matrix.ObjectID, 0, nil, 0)) {
		t.Fatal("could not activate Myr Matrix's {5} token ability")
	}
	if !g.Players[game.Player1].ManaPool.IsEmpty() {
		t.Fatal("Myr Matrix's activation did not pay {5}")
	}
	engine.resolveTopOfStackWithChoices(g, simPassPolicies(), &TurnLog{})

	var myrToken *game.Permanent
	for _, permanent := range g.Battlefield {
		if permanent.Token && permanent.TokenDef != nil && permanent.TokenDef.Name == "Myr Token" {
			myrToken = permanent
			break
		}
	}
	if myrToken == nil || myrToken.Controller != game.Player1 ||
		!myrToken.TokenDef.HasType(types.Artifact) || !myrToken.TokenDef.HasType(types.Creature) ||
		!myrToken.TokenDef.HasSubtype(types.Myr) || len(myrToken.TokenDef.Colors) != 0 {
		t.Fatalf("Myr Matrix token = %+v, want a controlled colorless Myr artifact creature", myrToken)
	}
	toughness, hasToughness := effectiveToughness(g, myrToken)
	if effectivePower(g, myrToken) != 2 || !hasToughness || toughness != 2 {
		t.Fatalf("Myr token effective stats = %d/%d, want 2/2",
			effectivePower(g, myrToken), toughness)
	}

	naturalize := registry.Lookup("Naturalize")
	if naturalize == nil {
		t.Fatal("default registry is missing Naturalize for the indestructible check")
	}
	naturalizeID := addCardToHand(g, game.Player2, naturalize)
	g.Players[game.Player2].ManaPool.Add(mana.C, 1)
	g.Players[game.Player2].ManaPool.Add(mana.G, 1)
	setMainPhasePriority(g, game.Player2)
	if !engine.applyAction(g, game.Player2,
		action.CastSpell(naturalizeID, []game.Target{game.PermanentTarget(matrix.ObjectID)}, 0, nil)) {
		t.Fatal("opponent could not cast Naturalize targeting Myr Matrix")
	}
	engine.resolveTopOfStackWithChoices(g, simPassPolicies(), &TurnLog{})
	if permanentForCard(g, cardID) != matrix {
		t.Fatal("Myr Matrix was destroyed by Naturalize despite indestructible")
	}
}
