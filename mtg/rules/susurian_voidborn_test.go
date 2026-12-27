package rules

import (
	"testing"

	"github.com/natefinch/council4/mtg/cards"
	"github.com/natefinch/council4/mtg/game"
	"github.com/natefinch/council4/mtg/game/action"
	"github.com/natefinch/council4/mtg/game/mana"
	"github.com/natefinch/council4/mtg/game/types"
	"github.com/natefinch/council4/mtg/game/zone"
)

const susurianVoidbornOracleID = "4f754f11-3b6d-4a4e-86d7-7495e475ef74"

// Source review: pinned Oracle corpus SHA-256
// 6da9ced0e19bd384771ab8f14051cc45a8dc90302082b875fa6e039d2399a1b4;
// Susurian Voidborn Oracle ID 4f754f11-3b6d-4a4e-86d7-7495e475ef74, EOE #118,
// printing revision beb97e7b-0ae7-4b08-9ceb-6a7f825bcd49. The current Scryfall
// card response retrieved 2026-12-26 from
// https://api.scryfall.com/cards/beb97e7b-0ae7-4b08-9ceb-6a7f825bcd49 confirms
// {2}{B}, Creature — Vampire Soldier, 2/2, and the exact Oracle text:
// “Whenever this creature or another creature or artifact you control dies,
// target opponent loses 1 life and you gain 1 life. Warp {B} (You may cast this
// card from your hand for its warp cost. Exile this creature at the beginning
// of the next end step, then you may cast it from exile on a later turn.)”
// Its rulings URI
// https://api.scryfall.com/cards/beb97e7b-0ae7-4b08-9ceb-6a7f825bcd49/rulings
// returned two WotC rulings dated 2025-07-25: this ability triggers for the
// source and each other matching permanent that dies simultaneously; if its
// target opponent is illegal on resolution, the ability does not resolve and
// you do not gain life.
// Wizards Comprehensive Rules effective 2026-11-06, current edition linked
// from https://magic.wizards.com/en/rules and read from
// https://media.wizards.com/2026/downloads/MagicCompRules%2020261106.txt:
// 700.4, 603.2/2c/3d/6c/10/10a (a dies trigger looks back at a permanent put into
// a graveyard from the battlefield and triggers for each matching occurrence;
// the target opponent is chosen as the trigger is put on the stack); 115.1d
// and 608.2b (a triggered ability targets and does not resolve if its sole
// target is illegal); 119.3 (life loss/gain adjusts life totals). Warp uses
// 702.185a, alternative-cost steps 601.2b/f-h and casting permission 601.3;
// delayed exile and its timing
// use 603.7a-c and 513.1-2. These require a hand-only {B} Warp cast, an exile
// at the next end step if the same permanent remains, later-turn cast
// permission, and separate target-choice, opponent life-loss and controller
// life-gain steps.
func TestSusurianVoidbornWarpAndDeathDrain(t *testing.T) {
	t.Run("Susurian Voidborn", func(t *testing.T) {
		registry := cards.NewDefaultRegistry()
		def, err := registry.LookupOracleID(susurianVoidbornOracleID)
		if err != nil {
			t.Fatalf("exact Susurian Voidborn registry lookup failed: %v", err)
		}
		if def.Name != "Susurian Voidborn" {
			t.Fatalf("Oracle ID lookup returned %q, want Susurian Voidborn", def.Name)
		}

		naturalize := registry.Lookup("Naturalize")
		terminate := registry.Lookup("Terminate")
		if naturalize == nil || terminate == nil {
			t.Fatal("registered Naturalize or Terminate helper is missing")
		}
		engine := NewEngineWithPrograms(nil, registry.Programs())
		g := game.NewGame([game.NumPlayers]game.PlayerConfig{})
		setMainPhasePriority(g, game.Player1)
		card := addCardToHand(g, game.Player1, def)
		agent := &susurianVoidbornChoiceAgent{
			evokeCostAgent: evokeCostAgent{costLabel: "Warp"},
			t:              t,
		}
		var agents [game.NumPlayers]PlayerAgent
		agents[game.Player1] = agent

		fuseAddMana(g, game.Player1, mana.B)
		if !engine.applyActionWithChoices(g, game.Player1, action.CastSpell(card, nil, 0, nil), agents, &TurnLog{}) {
			t.Fatal("Susurian Voidborn could not be cast from hand for Warp")
		}
		spell, ok := g.Stack.Peek()
		if !ok || !spell.Warped || g.Players[game.Player1].ManaPool.Total() != 0 {
			t.Fatalf("Warp cast = %+v, mana = %d; want {B} paid", spell, g.Players[game.Player1].ManaPool.Total())
		}
		resolveStackWithTriggers(engine, g, agents)
		voidborn := permanentForCard(g, card)
		if voidborn == nil {
			t.Fatal("Warped Susurian Voidborn did not resolve as a permanent")
		}

		startingControllerLife := g.Players[game.Player1].Life
		startingTargetLife := g.Players[game.Player3].Life
		startingUntargetedLife := g.Players[game.Player2].Life
		expectDrain := func(count int) {
			t.Helper()
			if got := g.Players[game.Player1].Life; got != startingControllerLife+count {
				t.Errorf("controller life = %d after %d deaths, want %d", got, count, startingControllerLife+count)
			}
			if got := g.Players[game.Player3].Life; got != startingTargetLife-count {
				t.Errorf("chosen opponent life = %d after %d deaths, want %d", got, count, startingTargetLife-count)
			}
			if got := g.Players[game.Player2].Life; got != startingUntargetedLife {
				t.Errorf("untargeted opponent life = %d, want unchanged at %d", got, startingUntargetedLife)
			}
		}
		castRemoval := func(removal *game.CardDef, target *game.Permanent, payment ...mana.Color) {
			t.Helper()
			setMainPhasePriority(g, game.Player1)
			fuseAddMana(g, game.Player1, payment...)
			spellID := addCardToHand(g, game.Player1, removal)
			if !engine.applyActionWithChoices(g, game.Player1,
				action.CastSpell(spellID, []game.Target{game.PermanentTarget(target.ObjectID)}, 0, nil),
				agents, &TurnLog{}) {
				t.Fatalf("%s could not destroy its test permanent", removal.Name)
			}
			resolveStackWithTriggers(engine, g, agents)
		}

		otherCreature := addCombatPermanent(g, game.Player1, vanillaCreature("Another Creature", 2, 2))
		castRemoval(terminate, otherCreature, mana.B, mana.R)
		expectDrain(1)

		artifact := addCombatPermanent(g, game.Player1, &game.CardDef{CardFace: game.CardFace{
			Name:  "Test Artifact",
			Types: []types.Card{types.Artifact},
		}})
		castRemoval(naturalize, artifact, mana.C, mana.G)
		expectDrain(2)

		blitzEndStep(engine, g)
		if g.Stack.Size() != 1 || permanentForCard(g, card) != voidborn {
			t.Fatal("Warp did not trigger at the next end step while the permanent remained")
		}
		resolveStackWithTriggers(engine, g, agents)
		if permanentForCard(g, card) != nil ||
			!g.Players[game.Player1].Exile.Contains(card) ||
			g.Players[game.Player1].Exile.IsFaceDown(card) {
			t.Fatal("Warp did not exile Susurian Voidborn face up")
		}

		g.Turn.TurnNumber++
		setSorceryTiming(g, game.Player1)
		fuseAddMana(g, game.Player1, mana.C, mana.C, mana.B)
		recast := action.CastSpellFromZone(card, zone.Exile, nil, 0, nil)
		if !engine.applyActionWithChoices(g, game.Player1, recast, agents, &TurnLog{}) {
			t.Fatal("Susurian Voidborn could not be cast from exile on a later turn")
		}
		spell, ok = g.Stack.Peek()
		if !ok || spell.Warped || g.Players[game.Player1].ManaPool.Total() != 0 {
			t.Fatalf("later cast = %+v, mana = %d; want normal {2}{B} cost",
				spell, g.Players[game.Player1].ManaPool.Total())
		}
		resolveStackWithTriggers(engine, g, agents)
		voidborn = permanentForCard(g, card)
		if voidborn == nil {
			t.Fatal("normal later cast did not return Susurian Voidborn to the battlefield")
		}

		castRemoval(terminate, voidborn, mana.B, mana.R)
		expectDrain(3)
		if len(agent.targets) != 3 {
			t.Fatalf("target opponent choices = %v, want one opponent choice per matching death", agent.targets)
		}
	})
}

type susurianVoidbornChoiceAgent struct {
	evokeCostAgent
	t       *testing.T
	targets []game.PlayerID
}

func (a *susurianVoidbornChoiceAgent) ChooseChoice(obs PlayerObservation, request game.ChoiceRequest) []int {
	if request.Kind == game.ChoiceTarget {
		hasPlayerTarget := false
		for _, option := range request.Options {
			if len(option.Targets) == 1 && option.Targets[0].Kind == game.TargetPlayer {
				hasPlayerTarget = true
				if option.Targets[0].PlayerID == game.Player1 {
					a.t.Error("Susurian Voidborn offered its controller as an opponent target")
				}
				if option.Targets[0].PlayerID == game.Player3 {
					a.targets = append(a.targets, option.Targets[0].PlayerID)
					return []int{option.Index}
				}
			}
		}
		if !hasPlayerTarget {
			return request.DefaultSelection
		}
		a.t.Fatalf("Susurian Voidborn did not offer Player 3 as an opponent target: %+v", request.Options)
	}
	return a.evokeCostAgent.ChooseChoice(obs, request)
}
