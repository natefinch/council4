package rules

import (
	"slices"
	"testing"

	"github.com/natefinch/council4/mtg/cardprogram"
	"github.com/natefinch/council4/mtg/cards"
	"github.com/natefinch/council4/mtg/cards/authored"
	"github.com/natefinch/council4/mtg/cards/cardset"
	"github.com/natefinch/council4/mtg/game"
	"github.com/natefinch/council4/mtg/game/action"
	"github.com/natefinch/council4/mtg/game/color"
	"github.com/natefinch/council4/mtg/game/cost"
	"github.com/natefinch/council4/mtg/game/mana"
	"github.com/natefinch/council4/mtg/game/types"
	"github.com/natefinch/council4/mtg/game/zone"
	"github.com/natefinch/council4/opt"
)

// Source review: Rainbow Crow, Oracle ID 79bf98c8-1169-477d-838e-2ebc0fa396dc,
// printing revision 7e622ad2-473f-489e-b4cf-bbdcc44d0cde; pinned Oracle text:
// "Flying\n{1}: This creature becomes the color of your choice until end of turn."
// Scryfall rulings https://api.scryfall.com/cards/7e622ad2-473f-489e-b4cf-bbdcc44d0cde/rulings
// retrieved 2026-12-24; empty list. Raw response retained at
// .cardwork/source/rainbow-crow-rulings.json.
// Official Wizards Comprehensive Rules effective 2026-11-06,
// https://media.wizards.com/2026/downloads/MagicCompRules%2020261106.txt; verified local copy
// .cardwork/source/MagicCompRules-20261106.txt, SHA-256 524f5195a1e5f54bb13c735edf399ac717a4458e2713f398d1a3e6877186b829.
// Read CR 113.3b, 117.1a-b, 601.2a/f/g, 602.1a/602.2a-b, 608.2d, 105.2-3,
// 611.2a/c, 613.1e, 702.9a, and 514.2: cast and pay for the creature, pay {1}
// to activate while holding priority, choose one of Magic's five colors on
// resolution, replace the prior color until cleanup, and retain flying.
func TestRainbowCrowColorChoiceActivation(t *testing.T) {
	t.Run("Rainbow Crow", func(t *testing.T) {
		engine, def := colorChoiceTestCard(t, authored.RainbowCrow)
		g := game.NewGame([game.NumPlayers]game.PlayerConfig{})
		setMainPhasePriority(g, game.Player1)
		g.Players[game.Player1].ManaPool.Add(mana.C, 3)
		g.Players[game.Player1].ManaPool.Add(mana.U, 1)
		source := castColorChoiceCreature(t, engine, g, def)
		if !hasKeyword(g, source, game.Flying) {
			t.Fatal("Rainbow Crow did not retain flying")
		}

		activation := action.ActivateAbility(source.ObjectID, 0, nil, 0)
		if containsAction(engine.legalActions(g, game.Player1), activation) {
			t.Fatal("color ability was available without paying {1}")
		}
		g.Players[game.Player1].ManaPool.Add(mana.C, 1)
		if !containsAction(engine.legalActions(g, game.Player1), activation) {
			t.Fatal("color ability was unavailable with {1} and priority")
		}
		if !engine.applyAction(g, game.Player1, activation) {
			t.Fatal("color ability activation failed")
		}
		if !g.Players[game.Player1].ManaPool.IsEmpty() {
			t.Fatal("color ability did not pay {1}")
		}
		if got := permanentEffectiveColors(g, source); !slices.Equal(got, []color.Color{color.Blue}) {
			t.Fatalf("colors before ability resolution = %v, want [Blue]", got)
		}
		choice := &colorChoiceProbeAgent{wanted: color.Red}
		resolveColorChoiceAbility(t, engine, g, choice)
		if got := permanentEffectiveColors(g, source); !slices.Equal(got, []color.Color{color.Red}) {
			t.Fatalf("colors after choosing red = %v, want [Red]", got)
		}
		if !hasKeyword(g, source, game.Flying) {
			t.Fatal("changing color removed flying")
		}
	})
}

// Source review: Caldera Kavu, Oracle ID 7cdcfbdf-5ec7-451b-8c96-f19d75a4d76c,
// printing revision fcad32aa-2ce1-402d-a9d8-ad5c81fe4c5b; pinned Oracle text:
// "{1}{B}: This creature gets +1/+1 until end of turn.\n{G}: This creature becomes the color of your choice until end of turn."
// Scryfall rulings https://api.scryfall.com/cards/fcad32aa-2ce1-402d-a9d8-ad5c81fe4c5b/rulings
// retrieved 2026-12-24; 2004-10-04: "You choose a color on resolution."
// Raw response retained at .cardwork/source/caldera-kavu-rulings.json.
// Official Wizards Comprehensive Rules effective 2026-11-06,
// https://media.wizards.com/2026/downloads/MagicCompRules%2020261106.txt; verified local copy
// .cardwork/source/MagicCompRules-20261106.txt, SHA-256 524f5195a1e5f54bb13c735edf399ac717a4458e2713f398d1a3e6877186b829.
// Read CR 113.3b, 117.1a-b, 601.2a/f/g, 602.1a/602.2a-b, 608.2d, 105.2-3,
// 611.2a/c, 613.1e/g, 613.4c, and 514.2: cast and pay for the creature, pay the
// declared cost for either activation; the pump adds +1/+1 and the color choice
// replaces previous colors until cleanup.
func TestCalderaKavuColorChoiceActivation(t *testing.T) {
	t.Run("Caldera Kavu", func(t *testing.T) {
		engine, def := colorChoiceTestCard(t, authored.CalderaKavu)
		g := game.NewGame([game.NumPlayers]game.PlayerConfig{})
		setMainPhasePriority(g, game.Player1)
		g.Players[game.Player1].ManaPool.Add(mana.C, 2)
		g.Players[game.Player1].ManaPool.Add(mana.R, 1)
		source := castColorChoiceCreature(t, engine, g, def)

		boost := action.ActivateAbility(source.ObjectID, 0, nil, 0)
		if containsAction(engine.legalActions(g, game.Player1), boost) {
			t.Fatal("+1/+1 ability was available without paying {1}{B}")
		}
		g.Players[game.Player1].ManaPool.Add(mana.C, 1)
		g.Players[game.Player1].ManaPool.Add(mana.B, 1)
		if !containsAction(engine.legalActions(g, game.Player1), boost) {
			t.Fatal("+1/+1 ability was unavailable with {1}{B} and priority")
		}
		if !engine.applyAction(g, game.Player1, boost) {
			t.Fatal("+1/+1 ability activation failed")
		}
		if !g.Players[game.Player1].ManaPool.IsEmpty() {
			t.Fatal("+1/+1 ability did not pay {1}{B}")
		}
		engine.resolveTopOfStack(g, &TurnLog{})
		if gotPower, gotToughness := effectivePower(g, source), effectiveToughnessMust(t, g, source); gotPower != 3 || gotToughness != 3 {
			t.Fatalf("stats after +1/+1 activation = %d/%d, want 3/3", gotPower, gotToughness)
		}

		changeColor := action.ActivateAbility(source.ObjectID, 1, nil, 0)
		if containsAction(engine.legalActions(g, game.Player1), changeColor) {
			t.Fatal("color ability was available without paying {G}")
		}
		g.Players[game.Player1].ManaPool.Add(mana.G, 1)
		if !containsAction(engine.legalActions(g, game.Player1), changeColor) {
			t.Fatal("color ability was unavailable with {G} and priority")
		}
		if !engine.applyAction(g, game.Player1, changeColor) {
			t.Fatal("color ability activation failed")
		}
		if !g.Players[game.Player1].ManaPool.IsEmpty() {
			t.Fatal("color ability did not pay {G}")
		}
		choice := &colorChoiceProbeAgent{wanted: color.Green}
		resolveColorChoiceAbility(t, engine, g, choice)
		if got := permanentEffectiveColors(g, source); !slices.Equal(got, []color.Color{color.Green}) {
			t.Fatalf("colors after choosing green = %v, want [Green]", got)
		}
		if gotPower, gotToughness := effectivePower(g, source), effectiveToughnessMust(t, g, source); gotPower != 3 || gotToughness != 3 {
			t.Fatalf("stats after color activation = %d/%d, want 3/3", gotPower, gotToughness)
		}
	})
}

// Source review: Kavu Chameleon, Oracle ID 82c583ab-8158-4074-a3ff-b7a05ecc8ab1,
// printing revision f726437b-a41a-4ee9-b0ee-e09327508615; pinned Oracle text:
// "This spell can't be countered.\n{G}: This creature becomes the color of your choice until end of turn."
// Scryfall rulings https://api.scryfall.com/cards/f726437b-a41a-4ee9-b0ee-e09327508615/rulings
// retrieved 2026-12-24; 2004-10-04: the new color replaces all previous colors;
// counterspells may target the spell but don't counter it on resolution. Raw response
// retained at .cardwork/source/kavu-chameleon-rulings.json.
// Official Wizards Comprehensive Rules effective 2026-11-06,
// https://media.wizards.com/2026/downloads/MagicCompRules%2020261106.txt; verified local copy
// .cardwork/source/MagicCompRules-20261106.txt, SHA-256 524f5195a1e5f54bb13c735edf399ac717a4458e2713f398d1a3e6877186b829.
// Read CR 113.3b/113.6g, 117.1a-b, 601.2a/f/g, 602.1a/602.2a-b, 608.2d,
// 105.2-3, 611.2a/c, 613.1e, 701.6a, and 514.2: cast and pay for the creature;
// its spell ability functions on the stack and resists countering; its {G}
// activation chooses one of five colors on resolution and replaces its prior
// color until cleanup.
func TestKavuChameleonColorChoiceActivation(t *testing.T) {
	t.Run("Kavu Chameleon", func(t *testing.T) {
		engine, def := colorChoiceTestCard(t, authored.KavuChameleon)
		g := game.NewGame([game.NumPlayers]game.PlayerConfig{})
		setMainPhasePriority(g, game.Player1)
		g.Players[game.Player1].ManaPool.Add(mana.C, 3)
		g.Players[game.Player1].ManaPool.Add(mana.G, 2)
		sourceCardID := addCardToHand(g, game.Player1, def)
		cast := action.CastSpellFaceFromZone(sourceCardID, zone.Hand, game.FaceFront, nil, 0, nil)
		if !containsAction(engine.legalActions(g, game.Player1), cast) {
			t.Fatal("Kavu Chameleon spell was unavailable with {3}{G}{G} and priority")
		}
		if !engine.applyAction(g, game.Player1, cast) {
			t.Fatal("Kavu Chameleon spell failed to cast")
		}
		if !g.Players[game.Player1].ManaPool.IsEmpty() {
			t.Fatal("Kavu Chameleon did not pay {3}{G}{G}")
		}
		targetSpell, ok := g.Stack.Peek()
		if !ok || targetSpell.Kind != game.StackSpell {
			t.Fatal("Kavu Chameleon spell was not on the stack")
		}

		counterDef := colorChoiceCounterspell()
		counterCardID := addCardToHand(g, game.Player2, counterDef)
		g.Players[game.Player2].ManaPool.Add(mana.U, 2)
		g.Turn.PriorityPlayer = game.Player2
		counter := action.CastSpellFaceFromZone(counterCardID, zone.Hand, game.FaceFront,
			[]game.Target{game.StackObjectTarget(targetSpell.ID)}, 0, nil)
		if !containsAction(engine.legalActions(g, game.Player2), counter) {
			t.Fatal("counterspell could not target the uncounterable Kavu Chameleon spell")
		}
		if !engine.applyAction(g, game.Player2, counter) {
			t.Fatal("counterspell failed to cast targeting Kavu Chameleon")
		}
		engine.resolveTopOfStack(g, &TurnLog{})
		if _, ok := stackObjectByID(g, targetSpell.ID); !ok {
			t.Fatal("counterspell removed Kavu Chameleon from the stack")
		}
		engine.resolveTopOfStack(g, &TurnLog{})
		var source *game.Permanent
		for _, permanent := range g.Battlefield {
			if permanent.CardInstanceID == sourceCardID {
				source = permanent
				break
			}
		}
		if source == nil {
			t.Fatal("Kavu Chameleon did not resolve onto the battlefield")
		}

		activation := action.ActivateAbility(source.ObjectID, 0, nil, 0)
		g.Turn.PriorityPlayer = game.Player1
		if containsAction(engine.legalActions(g, game.Player1), activation) {
			t.Fatal("color ability was available without paying {G}")
		}
		g.Players[game.Player1].ManaPool.Add(mana.G, 1)
		if !containsAction(engine.legalActions(g, game.Player1), activation) {
			t.Fatal("color ability was unavailable with {G} and priority")
		}
		if !engine.applyAction(g, game.Player1, activation) {
			t.Fatal("color ability activation failed")
		}
		if !g.Players[game.Player1].ManaPool.IsEmpty() {
			t.Fatal("color ability did not pay {G}")
		}
		choice := &colorChoiceProbeAgent{wanted: color.Blue}
		resolveColorChoiceAbility(t, engine, g, choice)
		if got := permanentEffectiveColors(g, source); !slices.Equal(got, []color.Color{color.Blue}) {
			t.Fatalf("colors after choosing blue = %v, want [Blue]", got)
		}
	})
}

func colorChoiceTestCard(t *testing.T, entry cardset.Entry) (*Engine, *game.CardDef) {
	t.Helper()
	catalog, err := cardprogram.NewCatalog(entry.Programs)
	if err != nil {
		t.Fatal(err)
	}
	def, err := cards.NewDefaultRegistry().LookupOracleID(entry.OracleID)
	if err != nil {
		t.Fatalf("exact default-registry lookup for %q failed: %v", entry.Name, err)
	}
	if def.Name != entry.Name {
		t.Fatalf("exact default-registry lookup returned %q, want %q", def.Name, entry.Name)
	}
	return NewEngineWithPrograms(nil, catalog), def
}

func castColorChoiceCreature(t *testing.T, engine *Engine, g *game.Game, def *game.CardDef) *game.Permanent {
	t.Helper()
	cardID := addCardToHand(g, game.Player1, def)
	cast := action.CastSpellFaceFromZone(cardID, zone.Hand, game.FaceFront, nil, 0, nil)
	if !containsAction(engine.legalActions(g, game.Player1), cast) {
		t.Fatalf("%s was unavailable with its printed mana cost and priority", def.Name)
	}
	if !engine.applyAction(g, game.Player1, cast) {
		t.Fatalf("%s failed to cast", def.Name)
	}
	if !g.Players[game.Player1].ManaPool.IsEmpty() {
		t.Fatalf("%s did not pay its printed mana cost", def.Name)
	}
	engine.resolveTopOfStack(g, &TurnLog{})
	for _, permanent := range g.Battlefield {
		if permanent.CardInstanceID == cardID {
			return permanent
		}
	}
	t.Fatalf("%s did not resolve onto the battlefield", def.Name)
	return nil
}

func resolveColorChoiceAbility(t *testing.T, engine *Engine, g *game.Game, choice *colorChoiceProbeAgent) {
	t.Helper()
	var agents [game.NumPlayers]PlayerAgent
	agents[game.Player1] = choice
	engine.resolveTopOfStackWithChoices(g, agents, &TurnLog{})
	if choice.request.Kind != game.ChoiceResolution || choice.request.DecisionKind != game.DecisionRules {
		t.Fatalf("choice request = %+v, want rules choice during resolution", choice.request)
	}
	if len(choice.request.Options) != len(color.AllColors()) {
		t.Fatalf("offered %d colors, want all five", len(choice.request.Options))
	}
	for _, c := range color.AllColors() {
		found := false
		for _, option := range choice.request.Options {
			if option.Label == string(c) {
				found = true
				break
			}
		}
		if !found {
			t.Fatalf("color %s was not offered: %+v", c, choice.request.Options)
		}
	}
}

type colorChoiceProbeAgent struct {
	firstLegalAgent
	wanted  color.Color
	request game.ChoiceRequest
}

func (a *colorChoiceProbeAgent) ChooseChoice(_ PlayerObservation, request game.ChoiceRequest) []int {
	a.request = request
	for _, option := range request.Options {
		if option.Label == string(a.wanted) {
			return []int{option.Index}
		}
	}
	return request.DefaultSelection
}

func colorChoiceCounterspell() *game.CardDef {
	const text = "Counter target spell."
	return &game.CardDef{CardFace: game.CardFace{
		Name:       "Color Choice Counterspell Test",
		ManaCost:   opt.Val(cost.Mana{cost.U, cost.U}),
		Types:      []types.Card{types.Instant},
		Colors:     []color.Color{color.Blue},
		OracleText: text,
		SpellAbility: opt.Val(game.Mode{
			Text: text,
			Targets: []game.TargetSpec{{
				MinTargets: 1,
				MaxTargets: 1,
				Constraint: "target spell",
				Allow:      game.TargetAllowStackObject,
				Predicate: game.TargetPredicate{
					StackObjectKinds: []game.StackObjectKind{game.StackSpell},
				},
			}},
			Sequence: []game.Instruction{{
				Primitive: game.CounterObject{Object: game.TargetStackObjectReference(0)},
			}},
		}.Ability()),
	}}
}
