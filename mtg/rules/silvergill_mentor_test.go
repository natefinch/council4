package rules

import (
	"slices"
	"testing"

	"github.com/natefinch/council4/mtg/cards"
	"github.com/natefinch/council4/mtg/cards/authored"
	"github.com/natefinch/council4/mtg/game"
	"github.com/natefinch/council4/mtg/game/action"
	"github.com/natefinch/council4/mtg/game/color"
	"github.com/natefinch/council4/mtg/game/mana"
	"github.com/natefinch/council4/mtg/game/types"
)

// Source review: pinned Oracle corpus SHA-256
// 6da9ced0e19bd384771ab8f14051cc45a8dc90302082b875fa6e039d2399a1b4.
// Silvergill Mentor — Oracle ID dcf07f38-422f-46c3-aee9-50540b9c9115;
// printing revision e6e37fe8-459c-4992-8ae9-f782cddab2fe; pinned Oracle:
// “As an additional cost to cast this spell, behold a Merfolk or pay {2}.
// (To behold a Merfolk, choose a Merfolk you control or reveal a Merfolk card
// from your hand.) When this creature enters, create a 1/1 white and blue
// Merfolk creature token.”
// Rulings: https://api.scryfall.com/cards/e6e37fe8-459c-4992-8ae9-f782cddab2fe/rulings
// retrieved 2026-12-04 (3 entries dated 2025-11-17): a card must actually have
// the stated subtype; a card revealed to pay a spell cost stays revealed while
// the spell is on the stack; an already-revealed card may be revealed again.
// Official Wizards Comprehensive Rules TXT, effective 2026-09-25:
// https://media.wizards.com/2026/downloads/MagicCompRules%2020260925.txt.
// Read 118.8a-d and 601.2b/f-h (additional-cost choice, locked total cost,
// mana-ability timing and payment); 701.4a-b and 701.20a-c (Behold choices and
// reveal behavior); 111.1-3 and 603.2/603.6a (token characteristics, ownership,
// and the creature's enters-the-battlefield trigger).
func TestSilvergillMentorBeholdsMerfolkAndCreatesToken(t *testing.T) {
	registry := cards.NewDefaultRegistry()
	def, err := registry.LookupOracleID(authored.SilvergillMentor.OracleID)
	if err != nil || def.Name != "Silvergill Mentor" {
		t.Fatalf("exact Silvergill Mentor lookup = %v, %v", def, err)
	}

	g := mainPhaseGame(game.Player1)
	engine := NewEngineWithPrograms(nil, registry.Programs())

	merfolkDef := vanillaCreature("Controlled Merfolk", 1, 1)
	merfolkDef.Subtypes = []types.Sub{types.Merfolk}
	merfolk := addCombatPermanent(g, game.Player1, merfolkDef)
	card := addCardToHand(g, game.Player1, def)
	g.Players[game.Player1].ManaPool.Add(mana.C, 1)
	g.Players[game.Player1].ManaPool.Add(mana.U, 1)

	cast := action.CastSpell(card, nil, 0, nil)
	if !actionsContain(engine.legalActions(g, game.Player1), cast) {
		t.Fatal("Silvergill Mentor was not offered with the controlled Merfolk as its additional cost")
	}
	if !engine.applyAction(g, game.Player1, cast) {
		t.Fatal("Silvergill Mentor could not be cast by choosing the controlled Merfolk")
	}

	spell, ok := g.Stack.Peek()
	if !ok || spell.Kind != game.StackSpell ||
		spell.ManaSpentToCast != 2 ||
		!slices.Contains(spell.AdditionalCostsPaid, "Choose a Merfolk you control") {
		t.Fatalf("Silvergill Mentor stack object = %+v, want {1}{U} and the Merfolk choice paid", spell)
	}
	if g.Players[game.Player1].ManaPool.Total() != 0 {
		t.Fatalf("mana remaining after {1}{U} cast = %d, want 0", g.Players[game.Player1].ManaPool.Total())
	}
	if _, exists := permanentByObjectID(g, merfolk.ObjectID); !exists || merfolk.Tapped {
		t.Fatal("beholding the Merfolk moved or tapped it")
	}

	engine.resolveTopOfStackWithChoices(g, simPassPolicies(), &TurnLog{})
	mentor := permanentForCard(g, card)
	if mentor == nil || effectivePower(g, mentor) != 2 ||
		effectiveToughnessMust(t, g, mentor) != 1 ||
		!permanentHasSubtype(g, mentor, types.Merfolk) {
		t.Fatal("Silvergill Mentor did not resolve as its printed 2/1 Merfolk creature")
	}
	if !engine.putTriggeredAbilitiesOnStackWithChoices(g, simPassPolicies(), &TurnLog{}) {
		t.Fatal("Silvergill Mentor did not trigger when it entered")
	}
	trigger, ok := g.Stack.Peek()
	if !ok || trigger.Kind != game.StackTriggeredAbility ||
		trigger.SourceID != mentor.ObjectID || len(trigger.Targets) != 0 {
		t.Fatalf("Silvergill Mentor entry trigger = %+v, want its nontargeted trigger", trigger)
	}
	engine.resolveTopOfStackWithChoices(g, simPassPolicies(), &TurnLog{})

	if got := countTokenNamed(g, "Merfolk", game.Player1); got != 1 {
		t.Fatalf("Silvergill Mentor created %d Merfolk tokens, want one", got)
	}
	for _, token := range g.Battlefield {
		if !token.Token || token.Controller != game.Player1 || permanentEffectiveName(g, token) != "Merfolk" {
			continue
		}
		if effectivePower(g, token) != 1 || effectiveToughnessMust(t, g, token) != 1 ||
			!permanentHasType(g, token, types.Creature) ||
			!permanentHasSubtype(g, token, types.Merfolk) ||
			!hasEffectiveColor(g, token, color.White) || !hasEffectiveColor(g, token, color.Blue) {
			t.Fatal("Silvergill Mentor created a token other than a 1/1 white and blue Merfolk creature")
		}
		return
	}
	t.Fatal("Silvergill Mentor's Merfolk token was not on the battlefield under its controller")
}
