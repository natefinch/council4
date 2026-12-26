package rules

import (
	"slices"
	"testing"

	"github.com/natefinch/council4/mtg/cards/authored"
	"github.com/natefinch/council4/mtg/game"
	"github.com/natefinch/council4/mtg/game/action"
	"github.com/natefinch/council4/mtg/game/id"
	"github.com/natefinch/council4/mtg/game/mana"
	"github.com/natefinch/council4/mtg/game/types"
	"github.com/natefinch/council4/opt"
)

// Source review: pinned Oracle corpus SHA-256
// 6da9ced0e19bd384771ab8f14051cc45a8dc90302082b875fa6e039d2399a1b4;
// Magus of the Abyss Oracle ID 66958c48-3ac7-4f41-aa3e-adacaa24ea4f, printing
// revision 9954157a-0c05-4788-8a0f-6093ebbb38c3: {3}{B}, Creature — Human
// Wizard, 4/3. Oracle: “At the beginning of each player's upkeep, destroy target
// nonartifact creature that player controls of their choice. It can't be
// regenerated.” The printing's Scryfall rulings URI
// https://api.scryfall.com/cards/9954157a-0c05-4788-8a0f-6093ebbb38c3/rulings
// returned two WotC rulings dated 2020-08-07 when checked 2026-12-25: an
// indestructible creature may be targeted but is not destroyed; the upkeep
// player chooses the target even though this permanent's controller controls
// the ability, so they cannot target a creature with their own hexproof.
// Read the official Comprehensive Rules effective 2026-11-06, linked at
// https://magic.wizards.com/en/rules and retrieved from
// https://media.wizards.com/2026/downloads/MagicCompRules%2020261106.txt
// (SHA-256 524f5195a1e5f54bb13c735edf399ac717a4458e2713f398d1a3e6877186b829):
// 113.8 and 603.3a keep control with the source's controller; 115.1d, 601.2c,
// and 603.3d put target choice on the stack; 603.2b triggers at upkeep; 608.2b
// rechecks the target; 205.2a identifies the creature card type; and 701.8a-c,
// 614.8, and 701.19a/c govern destruction and the no-regeneration rider.
func TestMagusOfTheAbyssUpkeepPlayerChoosesAndDestroysTarget(t *testing.T) {
	exerciseAbyssUpkeepScenario(t, "66958c48-3ac7-4f41-aa3e-adacaa24ea4f")
}

// Source review: pinned Oracle corpus SHA-256
// 6da9ced0e19bd384771ab8f14051cc45a8dc90302082b875fa6e039d2399a1b4;
// The Abyss Oracle ID a02a7816-c967-4503-bb08-f8db44915250, printing revision
// f11db51c-bbbc-4890-960e-d8a3eacca1e5: {3}{B}, World Enchantment. Oracle:
// “At the beginning of each player's upkeep, destroy target nonartifact
// creature that player controls of their choice. It can't be regenerated.” Its
// Scryfall rulings URI
// https://api.scryfall.com/cards/f11db51c-bbbc-4890-960e-d8a3eacca1e5/rulings
// returned two WotC rulings (2008-10-01 and 2004-10-04) when checked
// 2026-12-26: World permanents obey the world rule; The Abyss's controller
// controls its ability, but the current upkeep player chooses what is destroyed.
// Read the official Comprehensive Rules effective 2026-11-06, linked at
// https://magic.wizards.com/en/rules and retrieved from
// https://media.wizards.com/2026/downloads/MagicCompRules%2020261106.txt
// (SHA-256 524f5195a1e5f54bb13c735edf399ac717a4458e2713f398d1a3e6877186b829):
// 113.8 and 603.3a keep control with the source's controller; 115.1d, 601.2c,
// and 603.3d put target choice on the stack; 603.2b triggers at upkeep; 608.2b
// rechecks the target; 205.2a identifies enchantment and 205.4a-b define the
// World supertype; 704.5k keeps the World permanent that gained the supertype
// most recently, or puts all World permanents into their owners' graveyards
// when that gain is tied. The rulings and this rules text support both the
// card-specific World-rule scenario and its upkeep ability scenario below.
// Destruction and its no-regeneration rider are covered by 701.8a-c, 614.8,
// and 701.19a/c as in the Magus scenario.
func TestTheAbyssUpkeepPlayerChoosesAndDestroysTarget(t *testing.T) {
	t.Run("The Abyss", func(t *testing.T) {
		exerciseAbyssUpkeepScenario(t, authored.TheAbyss.OracleID)
	})
}

func TestTheAbyssWorldRuleRemovesOlderWorld(t *testing.T) {
	g := game.NewGame([game.NumPlayers]game.PlayerConfig{})
	engine := NewEngine(nil)
	olderWorld := addCombatPermanent(g, game.Player3, &game.CardDef{CardFace: game.CardFace{
		Name: "Older World", Supertypes: []types.Super{types.World}, Types: []types.Card{types.Enchantment},
	}})
	engine.applyStateBasedActions(g)
	if _, remains := permanentByObjectID(g, olderWorld.ObjectID); !remains {
		t.Fatal("a lone World permanent must stay on the battlefield")
	}
	def := authored.TheAbyss.New()
	if !slices.Contains(def.CardFace.Supertypes, types.World) {
		t.Fatal("The Abyss draft is missing its World supertype")
	}
	cardID := addCardToHand(g, game.Player1, def)
	g.Players[game.Player1].ManaPool.Add(mana.C, 3)
	g.Players[game.Player1].ManaPool.Add(mana.B, 1)
	setMainPhasePriority(g, game.Player1)
	if !engine.applyAction(g, game.Player1, action.CastSpell(cardID, nil, 0, nil)) {
		t.Fatal("The Abyss could not be cast for {3}{B}")
	}
	if g.Players[game.Player1].ManaPool.Total() != 0 {
		t.Fatal("The Abyss did not pay its printed {3}{B} cost")
	}
	engine.resolveTopOfStack(g, &TurnLog{})
	if permanentByCardID(g, cardID) == nil {
		t.Fatal("The Abyss did not resolve onto the battlefield")
	}
	if _, remains := permanentByObjectID(g, olderWorld.ObjectID); !remains {
		t.Fatal("the world rule ran before the post-resolution priority check")
	}
	log := &TurnLog{}
	engine.runPriorityLoop(g, [game.NumPlayers]PlayerAgent{}, log)
	if permanentByCardID(g, cardID) == nil || !g.Players[game.Player3].Graveyard.Contains(olderWorld.CardInstanceID) {
		t.Fatal("the priority check did not keep The Abyss and put the older World in its owner's graveyard")
	}
	if len(log.Deaths) != 1 || log.Deaths[0].Reason != PermanentDeathReasonWorldRule {
		t.Fatalf("expected one world-rule departure, got %+v", log.Deaths)
	}
	if len(log.Entries) == 0 || log.Entries[0].Kind != TurnLogEntryDeath {
		t.Fatal("the World rule did not run before the first priority action")
	}
}

type abyssTargetChoiceAgent struct {
	target   id.ID
	requests []game.ChoiceRequest
}

func (a *abyssTargetChoiceAgent) ChooseAction(_ PlayerObservation, legal []action.Action) action.Action {
	return legal[0]
}

func (a *abyssTargetChoiceAgent) ChooseChoice(_ PlayerObservation, request game.ChoiceRequest) []int {
	if request.Kind != game.ChoiceTarget {
		return request.DefaultSelection
	}
	a.requests = append(a.requests, request)
	for _, option := range request.Options {
		if len(option.Targets) == 1 &&
			option.Targets[0].Kind == game.TargetPermanent &&
			option.Targets[0].PermanentID == a.target {
			return []int{option.Index}
		}
	}
	return request.DefaultSelection
}

func exerciseAbyssUpkeepScenario(t *testing.T, oracleID string) {
	t.Helper()
	g := game.NewGame([game.NumPlayers]game.PlayerConfig{})
	engine := NewEngine(nil)
	source := castUpkeepEdictCard(t, g, engine, oracleID, 3, mana.B)

	first := addCombatPermanent(g, game.Player2, abyssScenarioCreature("First upkeep creature", types.Creature))
	chosen := addCombatPermanent(g, game.Player2, abyssScenarioCreature("Chosen upkeep creature", types.Creature))
	artifactCreature := addCombatPermanent(g, game.Player2, abyssScenarioCreature(
		"Artifact creature", types.Artifact, types.Creature,
	))
	bystander := addCombatPermanent(g, game.Player3, abyssScenarioCreature("Bystander creature", types.Creature))

	controllerAgent := &abyssTargetChoiceAgent{target: first.ObjectID}
	upkeepAgent := &abyssTargetChoiceAgent{target: chosen.ObjectID}
	var agents [game.NumPlayers]PlayerAgent
	for i := range agents {
		agents[i] = &abyssTargetChoiceAgent{}
	}
	agents[game.Player1] = controllerAgent
	agents[game.Player2] = upkeepAgent

	g.Turn.Phase = game.PhaseBeginning
	g.Turn.Step = game.StepUpkeep
	g.Turn.ActivePlayer = game.Player2
	emitBeginningOfStepEvent(g, game.StepUpkeep)
	if !engine.putTriggeredAbilitiesOnStackWithChoices(g, agents, &TurnLog{}) {
		t.Fatal("upkeep ability did not trigger")
	}
	trigger, ok := g.Stack.Peek()
	if !ok {
		t.Fatal("upkeep trigger was not put on the stack")
	}
	if trigger.Controller != game.Player1 {
		t.Errorf("trigger controller = %v, want source controller Player1", trigger.Controller)
	}
	if len(trigger.Targets) != 1 || trigger.Targets[0].PermanentID != chosen.ObjectID {
		t.Errorf("trigger targets = %+v, want Player2's selected creature %v", trigger.Targets, chosen.ObjectID)
	}
	if len(controllerAgent.requests) != 0 {
		t.Errorf("source controller received %d target requests, want none", len(controllerAgent.requests))
	}
	if len(upkeepAgent.requests) != 1 {
		t.Fatalf("upkeep player received %d target requests, want one", len(upkeepAgent.requests))
	}
	request := upkeepAgent.requests[0]
	if request.Player != game.Player2 {
		t.Errorf("target choice player = %v, want upkeep player Player2", request.Player)
	}
	if len(request.Options) != 2 ||
		!abyssChoiceHasTarget(request.Options, first.ObjectID) ||
		!abyssChoiceHasTarget(request.Options, chosen.ObjectID) {
		t.Errorf("target options = %+v, want only the two nonartifact creatures controlled by Player2", request.Options)
	}

	engine.resolveTopOfStack(g, &TurnLog{})
	engine.applyStateBasedActions(g)
	if _, remains := permanentByObjectID(g, chosen.ObjectID); remains {
		t.Error("the upkeep player's chosen creature survived destruction")
	}
	for _, unchosen := range []*game.Permanent{source, first, artifactCreature, bystander} {
		if _, remains := permanentByObjectID(g, unchosen.ObjectID); !remains {
			t.Errorf("unchosen permanent %v left the battlefield", unchosen.ObjectID)
		}
	}
}

func abyssScenarioCreature(name string, cardTypes ...types.Card) *game.CardDef {
	return &game.CardDef{CardFace: game.CardFace{
		Name: name, Types: cardTypes,
		Power: opt.Val(game.PT{Value: 2}), Toughness: opt.Val(game.PT{Value: 2}),
	}}
}

func abyssChoiceHasTarget(options []game.ChoiceOption, target id.ID) bool {
	return slices.ContainsFunc(options, func(option game.ChoiceOption) bool {
		return len(option.Targets) == 1 &&
			option.Targets[0].Kind == game.TargetPermanent &&
			option.Targets[0].PermanentID == target
	})
}
