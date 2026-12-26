package rules

import (
	"slices"
	"testing"

	"github.com/natefinch/council4/mtg/cards"
	"github.com/natefinch/council4/mtg/game"
	"github.com/natefinch/council4/mtg/game/action"
	"github.com/natefinch/council4/mtg/game/color"
	"github.com/natefinch/council4/mtg/game/cost"
	"github.com/natefinch/council4/mtg/game/id"
	"github.com/natefinch/council4/mtg/game/mana"
	"github.com/natefinch/council4/mtg/game/types"
)

// Source review: pinned Oracle corpus SHA-256
// 6da9ced0e19bd384771ab8f14051cc45a8dc90302082b875fa6e039d2399a1b4.
// Deepcavern Imp (Oracle ID 1f295f2f-969a-4b82-98d1-7fe307ec83a7, printing
// 13cfa5f3-495f-457b-ad44-bd2cf3414ce4): {2}{B}, Creature — Imp Rebel, 2/2,
// Flying, haste, Echo—Discard a card. The current Scryfall card response at
// https://api.scryfall.com/cards/13cfa5f3-495f-457b-ad44-bd2cf3414ce4,
// retrieved 2026-12-25, matches the pinned Oracle text. Its rulings response
// https://api.scryfall.com/cards/13cfa5f3-495f-457b-ad44-bd2cf3414ce4/rulings
// contains one WotC ruling (2007-05-01): an empty hand makes the Echo cost
// unpayable and the Imp is sacrificed.
// Read WotC's Comprehensive Rules effective 2026-11-06 at
// https://media.wizards.com/2026/downloads/MagicCompRules%2020261106.txt,
// linked from https://magic.wizards.com/en/rules: 503.1a, 603.2b and 603.4,
// 702.30a, 118.12/118.12a, 701.9a, 701.21a, 702.9b and 702.10b. The Echo
// trigger checks control history at upkeep and again on resolution; its
// optional discard cost is paid on resolution, and failure to pay sacrifices
// the source. Discard moves a card from its owner's hand to their graveyard;
// the printed flying and haste keywords retain their ordinary meanings.
func TestDeepcavernImpEchoDiscard(t *testing.T) {
	t.Run("Deepcavern_Imp", func(t *testing.T) {
		runEchoDiscardCardScenario(t, echoDiscardCard{
			oracleID:   "1f295f2f-969a-4b82-98d1-7fe307ec83a7",
			name:       "Deepcavern Imp",
			manaCost:   cost.Mana{cost.O(2), cost.B},
			colors:     []color.Color{color.Black},
			generic:    2,
			colored:    []mana.Color{mana.B},
			keywords:   []game.Keyword{game.Flying, game.Haste, game.Echo},
			types:      []types.Card{types.Creature},
			subtypes:   []types.Sub{types.Imp, types.Rebel},
			power:      2,
			toughness:  2,
			oracleText: "Flying, haste\nEcho—Discard a card. (At the beginning of your upkeep, if this came under your control since the beginning of your last upkeep, sacrifice it unless you pay its echo cost.)",
		})
	})
}

// Source review: pinned Oracle corpus SHA-256
// 6da9ced0e19bd384771ab8f14051cc45a8dc90302082b875fa6e039d2399a1b4.
// Rakdos Headliner (Oracle ID a8828c17-190b-4e64-a0f2-8d14c013d692, printing
// aad6576b-605c-4007-a2a7-0d7550520d6d): {B}{R}, Creature — Devil, 3/3,
// Haste, Echo—Discard a card. The current Scryfall card response at
// https://api.scryfall.com/cards/aad6576b-605c-4007-a2a7-0d7550520d6d,
// retrieved 2026-12-25, matches the pinned Oracle text. Its rulings response
// https://api.scryfall.com/cards/aad6576b-605c-4007-a2a7-0d7550520d6d/rulings
// contains two WotC rulings (2021-06-18): Echo payment is optional on
// resolution, and Echo triggers if the permanent entered or came under its
// controller's control since that player's last upkeep.
// Read WotC's Comprehensive Rules effective 2026-11-06 at
// https://media.wizards.com/2026/downloads/MagicCompRules%2020261106.txt,
// linked from https://magic.wizards.com/en/rules: 503.1a, 603.2b and 603.4,
// 702.30a, 118.12/118.12a, 701.9a, 701.21a and 702.10b. The Echo trigger
// checks control history at upkeep and again on resolution; its optional
// discard cost is paid on resolution, and failure to pay sacrifices the
// source. Discard moves a card from its owner's hand to their graveyard; the
// printed haste keyword retains its ordinary meaning.
func TestRakdosHeadlinerEchoDiscard(t *testing.T) {
	t.Run("Rakdos_Headliner", func(t *testing.T) {
		runEchoDiscardCardScenario(t, echoDiscardCard{
			oracleID:   "a8828c17-190b-4e64-a0f2-8d14c013d692",
			name:       "Rakdos Headliner",
			manaCost:   cost.Mana{cost.B, cost.R},
			colors:     []color.Color{color.Black, color.Red},
			colored:    []mana.Color{mana.B, mana.R},
			keywords:   []game.Keyword{game.Haste, game.Echo},
			types:      []types.Card{types.Creature},
			subtypes:   []types.Sub{types.Devil},
			power:      3,
			toughness:  3,
			oracleText: "Haste\nEcho—Discard a card. (At the beginning of your upkeep, if this came under your control since the beginning of your last upkeep, sacrifice it unless you pay its echo cost.)",
		})
	})
}

type echoDiscardCard struct {
	oracleID   string
	name       string
	manaCost   cost.Mana
	colors     []color.Color
	generic    int
	colored    []mana.Color
	keywords   []game.Keyword
	types      []types.Card
	subtypes   []types.Sub
	power      int
	toughness  int
	oracleText string
}

func runEchoDiscardCardScenario(t *testing.T, card echoDiscardCard) {
	t.Helper()
	def, err := cards.NewDefaultRegistry().LookupOracleID(card.oracleID)
	if err != nil {
		t.Fatalf("exact default-registry lookup for %s failed: %v", card.name, err)
	}
	if def.Name != card.name || def.OracleText != card.oracleText {
		t.Fatalf("registry returned unexpected identity or Oracle text for %q: %q, %q", card.name, def.Name, def.OracleText)
	}
	if !def.ManaCost.Exists || !slices.Equal(def.ManaCost.Val, card.manaCost) ||
		!slices.Equal(def.Colors, card.colors) || !slices.Equal(def.Types, card.types) ||
		!slices.Equal(def.Subtypes, card.subtypes) {
		t.Fatalf("%s has unexpected cost, colors, types, or subtypes", card.name)
	}
	if issues := game.ValidateCardDef(def); len(issues) != 0 {
		t.Fatalf("registered definition for %q is invalid: %+v", card.name, issues)
	}
	if !def.Power.Exists || def.Power.Val.Value != card.power ||
		!def.Toughness.Exists || def.Toughness.Val.Value != card.toughness {
		t.Fatalf("%s has unexpected power/toughness: %+v/%+v", card.name, def.Power, def.Toughness)
	}
	for _, keyword := range card.keywords {
		if !def.HasKeyword(keyword) {
			t.Fatalf("%s is missing its printed %v keyword", card.name, keyword)
		}
	}

	for _, scenario := range []struct {
		name      string
		spareCard bool
		pay       bool
	}{
		{name: "PayDiscard", spareCard: true, pay: true},
		{name: "DeclineAndSacrifice", spareCard: true},
		{name: "NoCardAndSacrifice"},
	} {
		t.Run(scenario.name, func(t *testing.T) {
			g, engine, source, cardID, spareID := castEchoDiscardCard(t, def, card, scenario.spareCard)

			g.Turn.ActivePlayer = game.Player1
			g.Turn.Phase = game.PhaseBeginning
			g.Turn.Step = game.StepUpkeep
			emitBeginningOfStepEvent(g, game.StepUpkeep)
			if !engine.putTriggeredAbilitiesOnStack(g) {
				t.Fatalf("%s did not trigger Echo at its controller's upkeep", card.name)
			}
			trigger, ok := g.Stack.Peek()
			if !ok || g.Stack.Size() != 1 || trigger.SourceID != source.ObjectID ||
				trigger.Controller != game.Player1 {
				t.Fatalf("upkeep stack = %v; want one Echo trigger from %s", g.Stack.Objects(), card.name)
			}

			agent := &echoDiscardDecisionAgent{pay: scenario.pay}
			agents := simPassPolicies()
			agents[game.Player1] = agent
			engine.resolveTopOfStackWithChoices(g, agents, &TurnLog{})
			wantMayChoices := 0
			if scenario.spareCard {
				wantMayChoices = 1
			}
			if agent.mayChoices != wantMayChoices {
				t.Fatalf("Echo pay choices = %d, want %d", agent.mayChoices, wantMayChoices)
			}

			_, remains := permanentByObjectID(g, source.ObjectID)
			switch {
			case scenario.pay:
				if !remains || !g.Players[game.Player1].Graveyard.Contains(spareID) ||
					g.Players[game.Player1].Graveyard.Contains(cardID) {
					t.Fatalf("paid Echo should discard the spare card and keep %s", card.name)
				}
			case remains || !g.Players[game.Player1].Graveyard.Contains(cardID):
				t.Fatalf("unpaid Echo should sacrifice %s", card.name)
			case scenario.spareCard && (!g.Players[game.Player1].Hand.Contains(spareID) ||
				g.Players[game.Player1].Graveyard.Contains(spareID)):
				t.Fatal("declining Echo discarded the spare card")
			}
		})
	}
}

func castEchoDiscardCard(t *testing.T, def *game.CardDef, card echoDiscardCard, spareCard bool) (*game.Game, *Engine, *game.Permanent, id.ID, id.ID) {
	t.Helper()
	g := game.NewGame([game.NumPlayers]game.PlayerConfig{})
	engine := NewEngine(nil)
	cardID := addCardToHand(g, game.Player1, def)
	var spareID id.ID
	if spareCard {
		spareID = addCardToHand(g, game.Player1, &game.CardDef{CardFace: game.CardFace{
			Name: "Echo payment card", Types: []types.Card{types.Instant},
		}})
	}
	g.Players[game.Player1].ManaPool.Add(mana.C, card.generic)
	for _, color := range card.colored {
		g.Players[game.Player1].ManaPool.Add(color, 1)
	}
	setMainPhasePriority(g, game.Player1)
	if !engine.applyAction(g, game.Player1, action.CastSpell(cardID, nil, 0, nil)) {
		t.Fatalf("casting %s for its printed mana cost failed", card.name)
	}
	engine.resolveTopOfStack(g, &TurnLog{})

	var source *game.Permanent
	for _, permanent := range g.Battlefield {
		if permanent.CardInstanceID == cardID {
			source = permanent
			break
		}
	}
	if source == nil {
		t.Fatalf("%s did not resolve onto the battlefield", card.name)
	}
	return g, engine, source, cardID, spareID
}

type echoDiscardDecisionAgent struct {
	pay        bool
	mayChoices int
}

func (*echoDiscardDecisionAgent) ChooseAction(_ PlayerObservation, _ []action.Action) action.Action {
	return action.Pass()
}

func (a *echoDiscardDecisionAgent) ChooseChoice(_ PlayerObservation, request game.ChoiceRequest) []int {
	if request.Kind == game.ChoiceMay {
		a.mayChoices++
		if a.pay {
			return []int{1}
		}
		return []int{0}
	}
	return request.DefaultSelection
}
