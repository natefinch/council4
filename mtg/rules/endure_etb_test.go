package rules

import (
	"testing"

	"github.com/natefinch/council4/mtg/cards"
	"github.com/natefinch/council4/mtg/game"
	"github.com/natefinch/council4/mtg/game/action"
	"github.com/natefinch/council4/mtg/game/color"
	"github.com/natefinch/council4/mtg/game/counter"
	"github.com/natefinch/council4/mtg/game/mana"
	"github.com/natefinch/council4/mtg/game/types"
	"github.com/natefinch/council4/mtg/game/zone"
)

// Source review: TDM #141, pinned Oracle ID 387b12b1-d8f5-487b-972f-5303b23eed5a,
// printing revision b98ecc96-f557-479a-8685-2b5487d5b407. The rulings URL
// returned three WotC rulings, all published 2025-04-04, reviewed 2026-12-03;
// they require the resolution-time choice, no action between choice and effect,
// and a Spirit token if counters cannot be added. Official WotC Comprehensive
// Rules TXT effective 2026-11-06,
// https://media.wizards.com/2026/downloads/MagicCompRules%2020261106.txt:
// 603.3a, 603.6a, 608.2c-d, 701.63a, 111.1-4, and 122.1/122.1a govern its
// self-entry trigger, resolution, Endure choice, token, and +1/+1 counters;
// 702.17a-b defines Reach.
// https://api.scryfall.com/cards/b98ecc96-f557-479a-8685-2b5487d5b407/rulings
func TestDusyutEarthcarverOwnText(t *testing.T) {
	g, engine, source := castEndureCard(t, "387b12b1-d8f5-487b-972f-5303b23eed5a", mana.G, 5)
	agent := resolveEndureForTest(t, g, engine, 0)
	requireEndureChoice(t, agent, game.Player1)
	if got := source.Counters.Get(counter.PlusOnePlusOne); got != 3 {
		t.Fatalf("Dusyut Earthcarver has %d +1/+1 counters, want 3", got)
	}
	if power, toughness := effectivePower(g, source), effectiveToughnessMust(t, g, source); power != 7 || toughness != 7 {
		t.Fatalf("Dusyut Earthcarver is %d/%d after enduring, want 7/7", power, toughness)
	}
	if got := countTokenNamed(g, "Spirit Token", game.Player1); got != 0 {
		t.Fatalf("Dusyut Earthcarver created %d Spirit tokens after choosing counters, want 0", got)
	}
}

// Source review: TDM #83, pinned Oracle ID ad28a1f9-8893-4693-9464-c32ed760f6b1,
// printing revision 2177ef64-28bf-4acf-b1f1-c1408f03c411. The rulings URL
// returned three WotC rulings, all published 2025-04-04, reviewed 2026-12-03;
// they require the resolution-time choice, no action between choice and effect,
// and a Spirit token if counters cannot be added. Official WotC Comprehensive
// Rules TXT effective 2026-11-06,
// https://media.wizards.com/2026/downloads/MagicCompRules%2020261106.txt:
// 603.3a, 603.6a, 608.2c-d, 701.63a, 111.1-4, and 122.1/122.1a govern its
// self-entry trigger, resolution, Endure choice, token, and +1/+1 counters;
// 702.15a-b defines Lifelink.
// https://api.scryfall.com/cards/2177ef64-28bf-4acf-b1f1-c1408f03c411/rulings
func TestKinTreeNurturerOwnText(t *testing.T) {
	g, engine, source := castEndureCard(t, "ad28a1f9-8893-4693-9464-c32ed760f6b1", mana.B, 2)
	agent := resolveEndureForTest(t, g, engine, 1)
	requireEndureChoice(t, agent, game.Player1)
	if got := source.Counters.Get(counter.PlusOnePlusOne); got != 0 {
		t.Fatalf("Kin-Tree Nurturer has %d +1/+1 counters after choosing a token, want 0", got)
	}
	if power, toughness := effectivePower(g, source), effectiveToughnessMust(t, g, source); power != 2 || toughness != 1 {
		t.Fatalf("Kin-Tree Nurturer is %d/%d after choosing a token, want 2/1", power, toughness)
	}
	assertEndureSpiritToken(t, g, 1, game.Player1)
}

// Source review: TDM #89, pinned Oracle ID eae480fe-d9fe-4dbe-8b78-b65f398b0af3,
// printing revision 1c4bfebe-f10f-44bd-9368-33e273ba5a55. The rulings URL
// returned three WotC rulings, all published 2025-04-04, reviewed 2026-12-03;
// they require the resolution-time choice, no action between choice and effect,
// and a Spirit token if counters cannot be added. Official WotC Comprehensive
// Rules TXT effective 2026-11-06,
// https://media.wizards.com/2026/downloads/MagicCompRules%2020261106.txt:
// 603.3a, 603.6a, 608.2c-d, 701.63a, 111.1-4, and 122.1/122.1a govern its
// self-entry trigger, resolution, Endure choice, token, and +1/+1 counters;
// 702.111a-b defines Menace.
// https://api.scryfall.com/cards/1c4bfebe-f10f-44bd-9368-33e273ba5a55/rulings
func TestSandskitterOutriderOwnText(t *testing.T) {
	g, engine, source := castEndureCard(t, "eae480fe-d9fe-4dbe-8b78-b65f398b0af3", mana.B, 3)
	agent := resolveEndureForTest(t, g, engine, 1)
	requireEndureChoice(t, agent, game.Player1)
	if got := source.Counters.Get(counter.PlusOnePlusOne); got != 0 {
		t.Fatalf("Sandskitter Outrider has %d +1/+1 counters after choosing a token, want 0", got)
	}
	assertEndureSpiritToken(t, g, 2, game.Player1)
}

// Source review: TDM #12, pinned Oracle ID fa3ed0f6-e44e-433d-80d3-824de5e6135a,
// printing revision b647a018-1d70-43a1-a265-928bcd863689. The rulings URL
// returned three WotC rulings, all published 2025-04-04, reviewed 2026-12-03;
// they require the resolution-time choice, no action between choice and effect,
// and a Spirit token if counters cannot be added. Official WotC Comprehensive
// Rules TXT effective 2026-11-06,
// https://media.wizards.com/2026/downloads/MagicCompRules%2020261106.txt:
// 603.3a, 603.6a, 608.2c-d, 701.63a, 111.1-4, and 122.1/122.1a govern its
// self-entry trigger, resolution, Endure choice, token, and +1/+1 counters.
// https://api.scryfall.com/cards/b647a018-1d70-43a1-a265-928bcd863689/rulings
func TestFortressKinGuardOwnText(t *testing.T) {
	g, engine, source := castEndureCard(t, "fa3ed0f6-e44e-433d-80d3-824de5e6135a", mana.W, 1)
	agent := resolveEndureForTest(t, g, engine, 0)
	requireEndureChoice(t, agent, game.Player1)
	if got := source.Counters.Get(counter.PlusOnePlusOne); got != 1 {
		t.Fatalf("Fortress Kin-Guard has %d +1/+1 counters, want 1", got)
	}
	if power, toughness := effectivePower(g, source), effectiveToughnessMust(t, g, source); power != 2 || toughness != 3 {
		t.Fatalf("Fortress Kin-Guard is %d/%d after enduring, want 2/3", power, toughness)
	}
}

func TestDusyutEarthcarverLeavesBeforeEndureResolves(t *testing.T) {
	g, engine, source := castEndureCard(t, "387b12b1-d8f5-487b-972f-5303b23eed5a", mana.G, 5)
	if !engine.putTriggeredAbilitiesOnStackWithChoices(g, simPassPolicies(), &TurnLog{}) {
		t.Fatal("Dusyut Earthcarver did not trigger when it entered")
	}
	if !movePermanentsToZoneSimultaneously(g, []*game.Permanent{source}, zone.Graveyard) {
		t.Fatal("moving Dusyut Earthcarver off the battlefield failed")
	}
	engine.resolveTopOfStackWithChoices(g, simPassPolicies(), &TurnLog{})
	if got := countTokenNamed(g, "Spirit Token", game.Player1); got != 1 {
		t.Fatalf("Dusyut Earthcarver created %d Spirit tokens after leaving, want 1", got)
	}
	if got := g.Players[game.Player1].Hand.Size(); got != 0 {
		t.Fatalf("resolving Endure after source departure changed hand size to %d", got)
	}
}

type endureChoiceAgent struct {
	simPassPolicy
	selected int
	requests []game.ChoiceRequest
}

func (a *endureChoiceAgent) ChooseChoice(_ PlayerObservation, request game.ChoiceRequest) []int {
	a.requests = append(a.requests, request)
	return []int{a.selected}
}

func castEndureCard(t *testing.T, oracleID string, color mana.Color, generic int) (*game.Game, *Engine, *game.Permanent) {
	t.Helper()
	g := game.NewGame([game.NumPlayers]game.PlayerConfig{})
	registry := cards.NewDefaultRegistry()
	engine := NewEngineWithPrograms(nil, registry.Programs())
	def, err := registry.LookupOracleID(oracleID)
	if err != nil {
		t.Fatalf("default registry lookup for %s failed: %v", oracleID, err)
	}
	cardID := addCardToHand(g, game.Player1, def)
	if generic > 0 {
		g.Players[game.Player1].ManaPool.Add(mana.C, generic)
	}
	g.Players[game.Player1].ManaPool.Add(color, 1)
	setMainPhasePriority(g, game.Player1)
	if !engine.applyAction(g, game.Player1, action.CastSpell(cardID, nil, 0, nil)) {
		t.Fatalf("casting %s failed", def.Name)
	}
	engine.resolveTopOfStackWithChoices(g, simPassPolicies(), &TurnLog{})
	if got := g.Players[game.Player1].ManaPool.Total(); got != 0 {
		t.Fatalf("casting %s left %d mana, want exact payment", def.Name, got)
	}
	for _, permanent := range g.Battlefield {
		if permanent.CardInstanceID == cardID {
			return g, engine, permanent
		}
	}
	t.Fatalf("%s did not enter the battlefield", def.Name)
	return nil, nil, nil
}

func resolveEndureForTest(t *testing.T, g *game.Game, engine *Engine, choice int) *endureChoiceAgent {
	t.Helper()
	if !engine.putTriggeredAbilitiesOnStackWithChoices(g, simPassPolicies(), &TurnLog{}) {
		t.Fatal("the card did not trigger when it entered")
	}
	agent := &endureChoiceAgent{selected: choice}
	policies := simPassPolicies()
	policies[game.Player1] = agent
	engine.resolveTopOfStackWithChoices(g, policies, &TurnLog{})
	return agent
}

func requireEndureChoice(t *testing.T, agent *endureChoiceAgent, player game.PlayerID) {
	t.Helper()
	if len(agent.requests) != 1 {
		t.Fatalf("Endure choices = %d, want one", len(agent.requests))
	}
	request := agent.requests[0]
	if request.Kind != game.ChoiceResolution || request.Player != player ||
		request.MinChoices != 1 || request.MaxChoices != 1 || len(request.Options) != 2 {
		t.Fatalf("Endure choice request = %+v, want one resolution choice between two options for %v", request, player)
	}
}

func assertEndureSpiritToken(t *testing.T, g *game.Game, size int, controller game.PlayerID) {
	t.Helper()
	if got := countTokenNamed(g, "Spirit Token", controller); got != 1 {
		t.Fatalf("created %d Spirit tokens for player %v, want 1", got, controller)
	}
	for _, permanent := range g.Battlefield {
		if !permanent.Token || permanent.Controller != controller ||
			permanentEffectiveName(g, permanent) != "Spirit Token" {
			continue
		}
		if effectivePower(g, permanent) != size || effectiveToughnessMust(t, g, permanent) != size ||
			!permanentHasType(g, permanent, types.Creature) ||
			!permanentHasSubtype(g, permanent, types.Spirit) ||
			!hasEffectiveColor(g, permanent, color.White) {
			t.Fatalf("Endure token is not a %d/%d white Spirit creature", size, size)
		}
		return
	}
	t.Fatal("created Spirit Token was not found")
}

var _ PlayerAgent = (*endureChoiceAgent)(nil)
