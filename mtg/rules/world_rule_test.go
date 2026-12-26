package rules

import (
	"slices"
	"testing"

	"github.com/natefinch/council4/mtg/game"
	"github.com/natefinch/council4/mtg/game/id"
	"github.com/natefinch/council4/mtg/game/types"
	"github.com/natefinch/council4/mtg/game/zone"
	"github.com/natefinch/council4/opt"
)

// Rules source: Wizards' Comprehensive Rules effective 2026-11-06,
// https://media.wizards.com/2026/downloads/MagicCompRules%2020261106.txt.
// 704.5k removes every World permanent when the most recent gain is tied;
// 704.3–4 and 704.8 make this a simultaneous post-resolution event with pre-pass
// LKI. 701.8b–c distinguish the move from destruction and regeneration.
func TestWorldRuleSimultaneousEntry(t *testing.T) {
	g := game.NewGame([game.NumPlayers]game.PlayerConfig{})
	engine := NewEngine(nil)
	def := worldRuleTestCreature("Older World")
	def.StaticAbilities = []game.StaticAbility{game.IndestructibleStaticBody}
	older := enterWorldRuleTestPermanent(t, g, game.Player1, game.Player2, def)
	older.RegenerationShields = 1
	first := addCardToGraveyard(g, game.Player1, worldRuleTestCreature("First entrant"))
	second := addCardToGraveyard(g, game.Player3, worldRuleTestCreature("Second entrant"))
	lethal := addCombatPermanent(g, game.Player4, &game.CardDef{CardFace: game.CardFace{
		Name: "Lethally damaged creature", Types: []types.Card{types.Creature},
		Power: opt.Val(game.PT{Value: 1}), Toughness: opt.Val(game.PT{Value: 1}),
	}})
	lethal.MarkedDamage = 1

	engine.resolveInstructionWithChoices(g, triggeredObjFor(older), allGraveyardsMassReturnInstruction(true),
		[game.NumPlayers]PlayerAgent{}, &TurnLog{})
	for _, card := range []id.ID{older.CardInstanceID, first, second, lethal.CardInstanceID} {
		if permanentByCardID(g, card) == nil {
			t.Fatalf("card %v is missing before the state-based action check", card)
		}
	}

	start := len(g.Events)
	engine.applyStateBasedActions(g)
	cards := map[id.ID]game.PlayerID{
		older.CardInstanceID: game.Player1, first: game.Player1, second: game.Player3, lethal.CardInstanceID: game.Player4,
	}
	var batch id.ID
	died := make(map[id.ID]bool)
	for _, event := range g.Events[start:] {
		if event.Kind != game.EventPermanentDied {
			continue
		}
		if batch == 0 {
			batch = event.SimultaneousID
		}
		if batch == 0 || event.SimultaneousID != batch || died[event.CardID] {
			t.Fatalf("unexpected death event for %v in batch %v (expected %v)", event.CardID, event.SimultaneousID, batch)
		}
		died[event.CardID] = true
	}
	for card, owner := range cards {
		if !g.Players[owner].Graveyard.Contains(card) || !died[card] {
			t.Errorf("card %v did not die in the shared SBA pass and go to owner %v", card, owner)
		}
	}
	if older.RegenerationShields != 1 || g.Players[game.Player2].Graveyard.Contains(older.CardInstanceID) {
		t.Fatal("world-rule departure used destruction or the controller's graveyard")
	}
	snapshot, ok := lastKnownObject(g, older.ObjectID)
	if !ok || snapshot.Controller != game.Player2 || !slices.Contains(snapshot.Supertypes, types.World) {
		t.Fatalf("world-rule departure lost the pre-pass controller or supertype: %+v", snapshot)
	}
}

func TestWorldRuleEffectiveSupertypeDuration(t *testing.T) {
	for _, tc := range []struct {
		name string
		lost bool
	}{
		{name: "regaining_world_restarts_duration", lost: true},
		{name: "redundant_world_effect_does_not_restart_duration"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			g := game.NewGame([game.NumPlayers]game.PlayerConfig{})
			engine := NewEngine(nil)
			first := enterWorldRuleTestPermanent(t, g, game.Player1, game.Player1, worldRuleTestCreature("First World"))
			obj := triggeredObjFor(first)
			if tc.lost {
				effect := game.ContinuousEffect{Layer: game.LayerType, RemoveSupertypes: []types.Super{types.World}}
				if !applyTypedContinuousEffects(g, obj, first, []game.ContinuousEffect{effect}, game.DurationUntilEndOfTurn) {
					t.Fatal("failed to suppress World")
				}
			}
			second := enterWorldRuleTestPermanent(t, g, game.Player2, game.Player2, worldRuleTestCreature("Second World"))
			if tc.lost {
				expireCleanupDurations(g)
			} else {
				effect := game.ContinuousEffect{Layer: game.LayerType, AddSupertypes: []types.Super{types.World}}
				if !applyTypedContinuousEffects(g, obj, first, []game.ContinuousEffect{effect}, game.DurationPermanent) {
					t.Fatal("failed to apply redundant World effect")
				}
			}
			// Check both the live board and a clone: history, not just
			// current characteristics, must survive a game clone.
			for _, board := range []*game.Game{g.Clone(), g} {
				engine.applyStateBasedActions(board)
				survivor, removed := second, first
				if tc.lost {
					survivor, removed = first, second
				}
				if permanentByCardID(board, survivor.CardInstanceID) == nil ||
					!board.Players[removed.Owner].Graveyard.Contains(removed.CardInstanceID) {
					t.Fatalf("expected %v to survive and %v in its owner's graveyard", survivor.ObjectID, removed.ObjectID)
				}
			}
		})
	}
}

func TestWorldRuleCopyBeforeLaterEntry(t *testing.T) {
	g := game.NewGame([game.NumPlayers]game.PlayerConfig{})
	engine := NewEngine(nil)
	mirror := enterWorldRuleTestPermanent(t, g, game.Player1, game.Player1, &game.CardDef{CardFace: game.CardFace{
		Name: "Mirror", Types: []types.Card{types.Artifact},
	}})
	model := enterWorldRuleTestPermanent(t, g, game.Player2, game.Player2, worldRuleTestCreature("Model"))
	obj := triggeredObjFor(mirror)
	obj.Targets = []game.Target{game.PermanentTarget(model.ObjectID)}
	first := addCardToGraveyard(g, game.Player3, worldRuleTestCreature("Later entrant"))
	// Separate events within one resolution: Mirror gains World before the
	// return instruction, so the two cannot be tied at the next SBA check.
	engine.resolveInstructionSequence(g, obj, []game.Instruction{
		{Primitive: game.BecomeCopy{Object: game.TargetPermanentReference(0), UntilEndOfTurn: true}},
		*allGraveyardsMassReturnInstruction(true),
	}, [game.NumPlayers]PlayerAgent{}, &TurnLog{})
	if !permanentHasSupertype(g, mirror, types.World) || permanentByCardID(g, first) == nil {
		t.Fatal("copy and later entry did not both occur during resolution")
	}
	engine.applyStateBasedActions(g)
	if permanentByCardID(g, first) == nil || !g.Players[game.Player1].Graveyard.Contains(mirror.CardInstanceID) ||
		!g.Players[game.Player2].Graveyard.Contains(model.CardInstanceID) {
		t.Fatal("the later entrant did not outlast both earlier World gains")
	}
}

func TestWorldRuleSimultaneousTokenEntry(t *testing.T) {
	g := game.NewGame([game.NumPlayers]game.PlayerConfig{})
	engine := NewEngine(nil)
	tokens, ok := createTokenPermanentsCollectingWithChoices(engine, g, game.Player1,
		worldRuleTestCreature("World token"), 2, false, [game.NumPlayers]PlayerAgent{}, &TurnLog{})
	if !ok || len(tokens) != 2 || len(g.Battlefield) != 2 {
		t.Fatal("two World tokens did not enter before the SBA check")
	}
	_, deaths := engine.applyStateBasedActionsWithDeaths(g)
	if len(deaths) != 2 || len(g.Battlefield) != 0 || len(g.Players[game.Player1].Graveyard.All()) != 0 {
		t.Fatalf("both tokens must depart in the tie and cease to exist; departures=%+v", deaths)
	}
}

func TestWorldRulePhasedOutPermanent(t *testing.T) {
	g := game.NewGame([game.NumPlayers]game.PlayerConfig{})
	engine := NewEngine(nil)
	older := enterWorldRuleTestPermanent(t, g, game.Player1, game.Player1, worldRuleTestCreature("Older World"))
	applyPhasing(g, []phaseOutCandidate{{permanent: older, phaseInFor: game.Player1}}, nil, game.Player1)
	newer := enterWorldRuleTestPermanent(t, g, game.Player2, game.Player2, worldRuleTestCreature("Newer World"))
	engine.applyStateBasedActions(g)
	if !older.PhasedOut || len(g.Battlefield) != 2 {
		t.Fatal("the World rule did not ignore a phased-out permanent")
	}
	applyPhasing(g, nil, []*game.Permanent{older}, game.Player1)
	engine.applyStateBasedActions(g)
	if permanentByCardID(g, newer.CardInstanceID) == nil || !g.Players[game.Player1].Graveyard.Contains(older.CardInstanceID) {
		t.Fatal("phasing back in reset the older World permanent's duration")
	}
}

func enterWorldRuleTestPermanent(t *testing.T, g *game.Game, owner, controller game.PlayerID, def *game.CardDef) *game.Permanent {
	t.Helper()
	cardID := addCardToHand(g, owner, def)
	g.Players[owner].Hand.Remove(cardID)
	permanent, ok := createCardPermanent(g, g.CardInstances[cardID], controller, zone.Hand)
	if !ok {
		t.Fatalf("failed to put %s onto the battlefield", def.Name)
	}
	return permanent
}

func worldRuleTestCreature(name string) *game.CardDef {
	return &game.CardDef{CardFace: game.CardFace{
		Name: name, Supertypes: []types.Super{types.World}, Types: []types.Card{types.Enchantment, types.Creature},
		Power: opt.Val(game.PT{Value: 1}), Toughness: opt.Val(game.PT{Value: 1}),
	}}
}
