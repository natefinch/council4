package rules

import (
	"testing"

	"github.com/natefinch/council4/mtg/cards"
	"github.com/natefinch/council4/mtg/game"
	"github.com/natefinch/council4/mtg/game/action"
	"github.com/natefinch/council4/mtg/game/counter"
	"github.com/natefinch/council4/mtg/game/mana"
	"github.com/natefinch/council4/mtg/game/types"
	"github.com/natefinch/council4/opt"
)

// Source review: pinned Oracle ID 0a44da1d-7914-4592-a00f-7e40e0d07f91,
// printing revision a00b9b2f-4cd8-4c36-a2b2-40673dfb9f39; text is "Flying;
// When this creature enters, support 2. (Put a +1/+1 counter on each of up to
// two other target creatures.)" Rulings retrieved 2026-12-03 from the printing's
// rulings URI returned three WotC rulings dated 2016-01-22: "You can't put more
// than one +1/+1 counter on any one target using the support action."; "Support
// can target a creature you don't control."; and "If a spell with support has
// other abilities that target creatures, those abilities and the support ability
// can target the same creature."
// Official Wizards Comprehensive Rules TXT, effective 2026-09-25, read from
// https://media.wizards.com/2026/downloads/MagicCompRules%2020260925.txt;
// retained at .cardwork/support-etb-family-20261203/MagicCompRules-20260925.txt
// (SHA-256 8d860e451f20f38865b725b42d82feb714c725373dd8f3b32b8652b3eeb070ca).
// Rules 117.1/117.1a and 601.2a/f/h govern casting and paying its creature cost;
// 603.2, 603.3d, 115.1d, and 115.3 govern the self-entry trigger and distinct
// targets chosen as it goes on the stack; 701.41a defines permanent Support as
// up to two other target creatures; 608.2b-c and 122.1/122.1a govern legal
// targets and the +1/+1 counter effect. Retrieval: three rulings, as quoted;
// https://api.scryfall.com/cards/a00b9b2f-4cd8-4c36-a2b2-40673dfb9f39/rulings.
func TestExpeditionRaptorSupportTwoOnEntry(t *testing.T) {
	runSupportETBScenario(t, "0a44da1d-7914-4592-a00f-7e40e0d07f91", 3, mana.W, 2, 2, 2,
		[]game.PlayerID{game.Player2, game.Player1, game.Player2}, true, true)
}

// Source review: pinned Oracle ID 0c97aea7-c997-45b4-a044-84fb5c07a021,
// printing revision 5e4c134b-a416-467e-a158-def84c92c6af; text is "Flying;
// When this creature enters, support 2. (Put a +1/+1 counter on each of up to
// two other target creatures.)" Rulings retrieved 2026-12-03 from the printing's
// rulings URI returned an empty list. Official Wizards Comprehensive Rules TXT,
// effective 2026-09-25, read from
// https://media.wizards.com/2026/downloads/MagicCompRules%2020260925.txt;
// retained at .cardwork/support-etb-family-20261203/MagicCompRules-20260925.txt
// (SHA-256 8d860e451f20f38865b725b42d82feb714c725373dd8f3b32b8652b3eeb070ca).
// Rules 117.1/117.1a and 601.2a/f/h govern casting and paying its creature cost;
// 603.2, 603.3d, 115.1d, and 115.3 govern the self-entry trigger and distinct
// targets chosen as it goes on the stack; 701.41a defines permanent Support as
// up to two other target creatures; 608.2b-c and 122.1/122.1a govern legal
// targets and the +1/+1 counter effect. Retrieval: empty list;
// https://api.scryfall.com/cards/5e4c134b-a416-467e-a158-def84c92c6af/rulings.
func TestAerieAuxiliaryCanChooseOneSupportTarget(t *testing.T) {
	runSupportETBScenario(t, "0c97aea7-c997-45b4-a044-84fb5c07a021", 3, mana.W, 1, 2, 1,
		[]game.PlayerID{game.Player2, game.Player1, game.Player2}, true, false)
}

// Source review: pinned Oracle ID 3d720d55-3df8-40fd-bc93-ad99c1105249,
// printing revision 634f9544-5ac3-4566-aa73-65a3930b559b; text is "When this
// creature enters, support 2. (Put a +1/+1 counter on each of up to two other
// target creatures.)" Rulings retrieved 2026-12-03 from the printing's rulings
// rulings URI returned three WotC rulings dated 2016-01-22: "You can't put more
// than one +1/+1 counter on any one target using the support action."; "Support
// can target a creature you don't control."; and "If a spell with support has
// other abilities that target creatures, those abilities and the support ability
// can target the same creature."
// Wizards Comprehensive Rules TXT, effective 2026-09-25, read from
// https://media.wizards.com/2026/downloads/MagicCompRules%2020260925.txt;
// retained at .cardwork/support-etb-family-20261203/MagicCompRules-20260925.txt
// (SHA-256 8d860e451f20f38865b725b42d82feb714c725373dd8f3b32b8652b3eeb070ca).
// Rules 117.1/117.1a and 601.2a/f/h govern casting and paying its creature cost;
// 603.2, 603.3d, 115.1d, and 115.3 govern the self-entry trigger and distinct
// targets chosen as it goes on the stack; 701.41a defines permanent Support as
// up to two other target creatures; 608.2b-c and 122.1/122.1a govern legal
// targets and the +1/+1 counter effect. Retrieval: three rulings, as quoted;
// https://api.scryfall.com/cards/634f9544-5ac3-4566-aa73-65a3930b559b/rulings.
func TestSaddlebackLagacSupportTwoOnEntry(t *testing.T) {
	runSupportETBScenario(t, "3d720d55-3df8-40fd-bc93-ad99c1105249", 3, mana.G, 1, 2, 2,
		[]game.PlayerID{game.Player1, game.Player1, game.Player1}, false, false)
}

// Source review: pinned Oracle ID 97e088a3-65eb-42f5-85b8-6aeb770a3f56,
// printing revision 300f4c1d-dbe7-4d9f-9974-b2d1a2989ddf; text is "When this
// creature enters, support 3. (Put a +1/+1 counter on each of up to three other
// target creatures.)" Rulings retrieved 2026-12-03 from the printing's rulings
// rulings URI returned three WotC rulings dated 2016-01-22: "You can't put more
// than one +1/+1 counter on any one target using the support action."; "Support
// can target a creature you don't control."; and "If a spell with support has
// other abilities that target creatures, those abilities and the support ability
// can target the same creature."
// Wizards Comprehensive Rules TXT, effective 2026-09-25, read from
// https://media.wizards.com/2026/downloads/MagicCompRules%2020260925.txt;
// retained at .cardwork/support-etb-family-20261203/MagicCompRules-20260925.txt
// (SHA-256 8d860e451f20f38865b725b42d82feb714c725373dd8f3b32b8652b3eeb070ca).
// Rules 117.1/117.1a and 601.2a/f/h govern casting and paying its creature cost;
// 603.2, 603.3d, 115.1d, and 115.3 govern the self-entry trigger and distinct
// targets chosen as it goes on the stack; 701.41a defines permanent Support as
// up to three other target creatures; 608.2b-c and 122.1/122.1a govern legal
// targets and the +1/+1 counter effect. Retrieval: three rulings, as quoted;
// https://api.scryfall.com/cards/300f4c1d-dbe7-4d9f-9974-b2d1a2989ddf/rulings.
func TestReliefCaptainSupportThreeOnEntry(t *testing.T) {
	runSupportETBScenario(t, "97e088a3-65eb-42f5-85b8-6aeb770a3f56", 2, mana.W, 2, 3, 3,
		[]game.PlayerID{game.Player1, game.Player2, game.Player1, game.Player2}, false, false)
}

func runSupportETBScenario(t *testing.T, oracleID string, generic int, coloredMana mana.Color, coloredAmount int, maximumTargets, chosenTargets int, targetControllers []game.PlayerID, flying, checkSourceExcluded bool) {
	t.Helper()
	if len(targetControllers) != maximumTargets+1 {
		t.Fatalf("test setup has %d target creatures, want %d", len(targetControllers), maximumTargets+1)
	}

	registry := cards.NewDefaultRegistry()
	def, err := registry.LookupOracleID(oracleID)
	if err != nil {
		t.Fatalf("lookup of exact card %s failed: %v", oracleID, err)
	}
	g := game.NewGame([game.NumPlayers]game.PlayerConfig{})
	engine := NewEngine(nil)
	targets := make([]*game.Permanent, len(targetControllers))
	for i, player := range targetControllers {
		targets[i] = addCombatPermanent(g, player, supportETBTestCreature())
	}
	cardID := addCardToHand(g, game.Player1, def)
	g.Players[game.Player1].ManaPool.Add(mana.C, generic)
	g.Players[game.Player1].ManaPool.Add(coloredMana, coloredAmount)
	setMainPhasePriority(g, game.Player1)
	if !engine.applyAction(g, game.Player1, action.CastSpell(cardID, nil, 0, nil)) {
		t.Fatalf("could not cast %s for its printed mana cost", def.Name)
	}
	if got := g.Players[game.Player1].ManaPool.Total(); got != 0 {
		t.Fatalf("%s spent mana but left %d mana, want no mana", def.Name, got)
	}
	engine.resolveTopOfStack(g, &TurnLog{})
	source := permanentForCard(g, cardID)
	if source == nil {
		t.Fatalf("%s did not enter the battlefield", def.Name)
	}
	if got := hasKeyword(g, source, game.Flying); got != flying {
		t.Fatalf("%s flying = %t, want %t", def.Name, got, flying)
	}

	policies := simPassPolicies()
	policies[game.Player1] = authoredChoicePolicy{choose: func(obs PlayerObservation, request game.ChoiceRequest) []int {
		if obs.Player != game.Player1 || request.Player != game.Player1 || request.Kind != game.ChoiceTarget {
			t.Fatalf("%s support target choice reached wrong player or kind: observer=%v request=%+v", def.Name, obs.Player, request)
		}
		if checkSourceExcluded {
			sourceTarget := game.PermanentTarget(source.ObjectID)
			for _, option := range request.Options {
				for _, target := range option.Targets {
					if target == sourceTarget {
						t.Fatalf("%s offered itself as a support target", def.Name)
					}
				}
			}
		}
		chosen := make([]game.Target, 0, chosenTargets)
		for _, permanent := range targets[:chosenTargets] {
			chosen = append(chosen, game.PermanentTarget(permanent.ObjectID))
		}
		return chooseAuthoredTargets(t, request, chosen...)
	}}
	if !engine.putTriggeredAbilitiesOnStackWithChoices(g, policies, &TurnLog{}) {
		t.Fatalf("%s support trigger was not put on the stack", def.Name)
	}
	engine.resolveTopOfStackWithChoices(g, policies, &TurnLog{})

	for i, target := range targets {
		want := 0
		if i < chosenTargets {
			want = 1
		}
		if got := target.Counters.Get(counter.PlusOnePlusOne); got != want {
			t.Fatalf("%s support target %d has %d +1/+1 counters, want %d", def.Name, i, got, want)
		}
	}
	if got := source.Counters.Get(counter.PlusOnePlusOne); got != 0 {
		t.Fatalf("%s has %d +1/+1 counters from its own Support, want 0", def.Name, got)
	}
}

func supportETBTestCreature() *game.CardDef {
	return &game.CardDef{CardFace: game.CardFace{
		Name:      "Support target",
		Types:     []types.Card{types.Creature},
		Power:     opt.Val(game.PT{Value: 2}),
		Toughness: opt.Val(game.PT{Value: 2}),
	}}
}
