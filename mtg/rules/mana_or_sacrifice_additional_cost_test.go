package rules

import (
	"slices"
	"testing"

	"github.com/natefinch/council4/mtg/cards"
	"github.com/natefinch/council4/mtg/game"
	"github.com/natefinch/council4/mtg/game/action"
	"github.com/natefinch/council4/mtg/game/mana"
	"github.com/natefinch/council4/mtg/game/types"
	"github.com/natefinch/council4/opt"
)

// Source review: pinned Oracle corpus SHA-256
// 6da9ced0e19bd384771ab8f14051cc45a8dc90302082b875fa6e039d2399a1b4.
// Annihilating Glare, Oracle ID a75087aa-41bd-4e0f-a118-61b5209356f5,
// printing revision be5d0b95-ec12-4e8e-99a0-7aca457f9107: “As an additional
// cost to cast this spell, pay {4} or sacrifice an artifact or creature.
// Destroy target creature or planeswalker.” Current Scryfall card JSON was
// retrieved 2026-12-24 and matched the pinned face. Its rulings URL,
// https://api.scryfall.com/cards/be5d0b95-ec12-4e8e-99a0-7aca457f9107/rulings,
// returned an empty list.
// Official Wizards Comprehensive Rules, effective November 6, 2026:
// https://magic.wizards.com/en/rules and
// https://media.wizards.com/2026/downloads/MagicCompRules%2020261106.txt.
// Read 118.8/118.8a-d and 601.2b-c/e-i: announce one additional-cost choice,
// add its {4} to {B} or sacrifice a permanent you control during payment, and
// choose the spell's target while casting. Rules 608.2b, 701.8a-c, and 701.21a
// require the still-legal target to be destroyed and distinguish sacrificing
// the chosen permanent as a cost from destroying it.
func TestAnnihilatingGlareManaOrSacrificeDestroyTarget(t *testing.T) {
	t.Parallel()
	t.Run("Annihilating Glare", func(t *testing.T) {
		t.Parallel()
		for _, scenario := range []struct {
			name       string
			option     string
			targetType types.Card
		}{
			{name: "Pay four and destroy creature", option: "Pay {4}", targetType: types.Creature},
			{name: "Sacrifice artifact and destroy planeswalker", option: "Sacrifice an artifact or creature", targetType: types.Planeswalker},
		} {
			t.Run(scenario.name, func(t *testing.T) {
				t.Parallel()
				playManaOrSacrificeDestroySpell(t,
					"a75087aa-41bd-4e0f-a118-61b5209356f5",
					"Annihilating Glare",
					scenario.option,
					scenario.targetType,
					types.Artifact,
				)
			})
		}
	})
}

// Source review: pinned Oracle corpus SHA-256
// 6da9ced0e19bd384771ab8f14051cc45a8dc90302082b875fa6e039d2399a1b4.
// Deadly Precision, Oracle ID d23ca3d2-0731-4df4-a3c6-69ddf0c58601,
// printing revision 4661daf6-d960-4278-8946-70948efaf99d: “As an additional
// cost to cast this spell, pay {4} or sacrifice an artifact or creature.
// Destroy target creature.” Current Scryfall card JSON was retrieved
// 2026-12-24 and matched the pinned face. Its rulings URL,
// https://api.scryfall.com/cards/4661daf6-d960-4278-8946-70948efaf99d/rulings,
// returned an empty list.
// Official Wizards Comprehensive Rules, effective November 6, 2026:
// https://magic.wizards.com/en/rules and
// https://media.wizards.com/2026/downloads/MagicCompRules%2020261106.txt.
// Read 118.8/118.8a-d and 601.2b-c/e-i: announce one additional-cost choice,
// add its {4} to {B} or sacrifice a permanent you control during payment, and
// choose the spell's target while casting. Rules 608.2b, 701.8a-c, and 701.21a
// require the still-legal creature target to be destroyed and distinguish
// sacrificing the chosen permanent as a cost from destroying it.
func TestDeadlyPrecisionManaOrSacrificeDestroyTarget(t *testing.T) {
	t.Parallel()
	t.Run("Deadly Precision", func(t *testing.T) {
		t.Parallel()
		for _, scenario := range []struct {
			name   string
			option string
		}{
			{name: "Pay four and destroy creature", option: "Pay {4}"},
			{name: "Sacrifice creature and destroy target", option: "Sacrifice an artifact or creature"},
		} {
			t.Run(scenario.name, func(t *testing.T) {
				t.Parallel()
				playManaOrSacrificeDestroySpell(t,
					"d23ca3d2-0731-4df4-a3c6-69ddf0c58601",
					"Deadly Precision",
					scenario.option,
					types.Creature,
					types.Creature,
				)
			})
		}
	})
}

type manaOrSacrificeChoiceAgent struct {
	simPassPolicy
	wantLabel string
	selected  string
	options   []string
}

func (a *manaOrSacrificeChoiceAgent) ChooseChoice(_ PlayerObservation, request game.ChoiceRequest) []int {
	if request.Kind != game.ChoicePayment || request.Prompt != "Choose spell cost" {
		return request.DefaultSelection
	}
	selected := -1
	for _, option := range request.Options {
		a.options = append(a.options, option.Label)
		if option.Label == a.wantLabel {
			a.selected = option.Label
			selected = option.Index
		}
	}
	if selected < 0 {
		return nil
	}
	return []int{selected}
}

func playManaOrSacrificeDestroySpell(
	t *testing.T,
	oracleID string,
	name string,
	costOption string,
	targetType types.Card,
	sacrificeType types.Card,
) {
	t.Helper()

	registry := cards.NewDefaultRegistry()
	def, err := registry.LookupOracleID(oracleID)
	if err != nil || def.Name != name {
		t.Fatalf("exact %s lookup = %v, %v", name, def, err)
	}

	g := mainPhaseGame(game.Player1)
	engine := NewEngineWithPrograms(nil, registry.Programs())
	var targetDef *game.CardDef
	if targetType == types.Planeswalker {
		targetDef = &game.CardDef{CardFace: game.CardFace{
			Name:    "Target planeswalker",
			Types:   []types.Card{types.Planeswalker},
			Loyalty: opt.Val(4),
		}}
	} else {
		targetDef = vanillaCreature("Target creature", 3, 3)
	}
	target := addCombatPermanent(g, game.Player2, targetDef)

	sacrificeDef := &game.CardDef{CardFace: game.CardFace{
		Name:  "Permanent to sacrifice",
		Types: []types.Card{sacrificeType},
	}}
	if sacrificeType == types.Creature {
		sacrificeDef = vanillaCreature("Creature to sacrifice", 2, 2)
	}
	sacrifice := addCombatPermanent(g, game.Player1, sacrificeDef)
	spell := addCardToHand(g, game.Player1, def)
	g.Players[game.Player1].ManaPool.Add(mana.B, 1)
	g.Players[game.Player1].ManaPool.Add(mana.C, 4)
	setMainPhasePriority(g, game.Player1)

	choiceAgent := &manaOrSacrificeChoiceAgent{wantLabel: costOption}
	agents := simPassPolicies()
	agents[game.Player1] = choiceAgent
	cast := action.CastSpell(spell, []game.Target{game.PermanentTarget(target.ObjectID)}, 0, nil)
	legalActions := engine.legalActions(g, game.Player1)
	if !actionsContain(legalActions, cast) {
		t.Fatalf("%s was not offered with both additional-cost branches payable", name)
	}
	log := &TurnLog{}
	if !engine.applyActionWithChoices(g, game.Player1, cast, agents, log) {
		t.Fatalf("%s could not be cast using %q", name, costOption)
	}
	if choiceAgent.selected != costOption ||
		!slices.Contains(choiceAgent.options, "Pay {4}") ||
		!slices.Contains(choiceAgent.options, "Sacrifice an artifact or creature") {
		t.Fatalf("%s additional-cost options = %v, selected %q; want both branches and %q",
			name, choiceAgent.options, choiceAgent.selected, costOption)
	}

	stackSpell, ok := g.Stack.Peek()
	if !ok || stackSpell.Kind != game.StackSpell || len(stackSpell.Targets) != 1 ||
		stackSpell.Targets[0].PermanentID != target.ObjectID {
		t.Fatalf("%s stack object = %+v, want its chosen target", name, stackSpell)
	}
	wantMana := 5
	wantPool := 0
	if costOption == "Sacrifice an artifact or creature" {
		wantMana = 1
		wantPool = 4
		if !g.Players[game.Player1].Graveyard.Contains(sacrifice.CardInstanceID) {
			t.Fatalf("%s did not sacrifice its chosen artifact/creature as a cost", name)
		}
	} else if _, exists := permanentByObjectID(g, sacrifice.ObjectID); !exists {
		t.Fatalf("%s sacrificed a permanent after choosing the mana branch", name)
	}
	if stackSpell.ManaSpentToCast != wantMana || g.Players[game.Player1].ManaPool.Total() != wantPool {
		t.Fatalf("%s spent %d mana and left %d floating, want %d spent and %d floating",
			name, stackSpell.ManaSpentToCast, g.Players[game.Player1].ManaPool.Total(), wantMana, wantPool)
	}

	engine.resolveTopOfStack(g, &TurnLog{})
	if _, exists := permanentByObjectID(g, target.ObjectID); exists {
		t.Fatalf("%s did not destroy its legal target", name)
	}
	if !g.Players[game.Player2].Graveyard.Contains(target.CardInstanceID) {
		t.Fatalf("%s target did not reach its owner's graveyard", name)
	}
	if !g.Players[game.Player1].Graveyard.Contains(spell) {
		t.Fatalf("resolved %s did not reach its owner's graveyard", name)
	}
}
