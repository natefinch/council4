package rules

import (
	"slices"
	"testing"

	"github.com/natefinch/council4/mtg/cards"
	"github.com/natefinch/council4/mtg/game"
	"github.com/natefinch/council4/mtg/game/action"
	"github.com/natefinch/council4/mtg/game/color"
	"github.com/natefinch/council4/mtg/game/counter"
	"github.com/natefinch/council4/mtg/game/mana"
)

// Source review: pinned corpus SHA-256
// 6da9ced0e19bd384771ab8f14051cc45a8dc90302082b875fa6e039d2399a1b4.
// Protege's Awakening, Oracle ID 07617648-6490-4719-acec-7705671f7e01,
// printing a08c7ec2-4c6a-4db2-85a7-41afe8731523: “Empower Jace 6. (Put six
// loyalty counters on a Jace token you control. If you don't control one,
// first create a blue Jace planeswalker token with ‘[−1]: Surveil 1’ and
// ‘[−3]: Draw a card.’) Draw a card.”
// Rulings URL https://api.scryfall.com/cards/a08c7ec2-4c6a-4db2-85a7-41afe8731523/rulings,
// retrieved 2026-12-26 (four WotC rulings, all published 2026-08-21). They
// define the created token as a blue Jace planeswalker with 0 loyalty and the
// two printed loyalty abilities; an existing Jace planeswalker token must be
// empowered rather than replaced; multiple eligible tokens require a choice;
// nontoken Jaces do not qualify, while a Jace token created another way does.
// The response also says an empower effect whose targets are all illegal does
// not resolve (this spell has no targets).
//
// Rules review: official Wizards Comprehensive Rules effective 2026-11-06,
// verified via https://magic.wizards.com/en/rules on 2026-12-26:
// https://media.wizards.com/2026/downloads/MagicCompRules%2020261106.txt.
// Read 111.1-4 (token creation, characteristics, name and subtype), 121.1-2
// (a draw moves the library's top card to hand, and multiple draws are
// individual), 122.1e and 306.5b-c (loyalty counters define planeswalker
// loyalty and planeswalkers enter with their stated loyalty), 307.1-2
// (sorcery timing and resolution), 601.2a-b/h-i (spell proposal and payment),
// 608.2c (resolve instructions in written order), and 701.71a (Empower Jace:
// create its defined token only if needed, choose a Jace planeswalker token
// controlled, then put N loyalty counters on it). These require this spell to
// create and empower Jace before its separate draw instruction.
func TestProtegesAwakening(t *testing.T) {
	t.Run("Protege's Awakening", func(t *testing.T) {
		const oracleID = "07617648-6490-4719-acec-7705671f7e01"

		registry := cards.NewDefaultRegistry()
		def, err := registry.LookupOracleID(oracleID)
		if err != nil || def == nil || def.Name != "Protege's Awakening" {
			t.Fatalf("exact Protege's Awakening lookup = %v, %v", def, err)
		}

		g := mainPhaseGame(game.Player1)
		engine := NewEngineWithPrograms(nil, registry.Programs())
		g.Players[game.Player1].ManaPool.Add(mana.C, 3)
		g.Players[game.Player1].ManaPool.Add(mana.U, 1)
		drawn := addCardToLibrary(g, game.Player1, &game.CardDef{CardFace: game.CardFace{Name: "Known Top Card"}})
		card := addCardToHand(g, game.Player1, def)

		cast := action.CastSpell(card, nil, 0, nil)
		if !actionsContain(engine.legalActions(g, game.Player1), cast) {
			t.Fatal("Protege's Awakening was not offered for its printed {3}{U} cost")
		}
		if !engine.applyAction(g, game.Player1, cast) {
			t.Fatal("casting Protege's Awakening for {3}{U} failed")
		}
		spell, ok := g.Stack.Peek()
		if !ok || spell.Kind != game.StackSpell || spell.ManaSpentToCast != 4 || len(spell.Targets) != 0 {
			t.Fatalf("Protege's Awakening stack object = %+v, want a targetless spell cast for four mana", spell)
		}
		if g.Players[game.Player1].ManaPool.Total() != 0 {
			t.Fatalf("Protege's Awakening left %d mana unpaid", g.Players[game.Player1].ManaPool.Total())
		}

		engine.resolveTopOfStackWithChoices(g, simPassPolicies(), &TurnLog{})

		jaces := controlledJacePlaneswalkerTokens(g, game.Player1)
		if len(jaces) != 1 {
			t.Fatalf("Jace planeswalker tokens = %d, want one created by Empower Jace", len(jaces))
		}
		jace := jaces[0]
		if permanentEffectiveName(g, jace) != "Jace" ||
			!slices.Equal(permanentEffectiveColors(g, jace), []color.Color{color.Blue}) ||
			jace.Counters.Get(counter.Loyalty) != 6 {
			t.Fatalf("empowered Jace = %q %v with %d loyalty; want blue Jace with six",
				permanentEffectiveName(g, jace), permanentEffectiveColors(g, jace), jace.Counters.Get(counter.Loyalty))
		}
		if !g.Players[game.Player1].Hand.Contains(drawn) {
			t.Fatal("Protege's Awakening did not draw the known top card after empowering Jace")
		}
	})
}
