package rules

import (
	"testing"

	"github.com/natefinch/council4/mtg/cards"
	"github.com/natefinch/council4/mtg/game"
	"github.com/natefinch/council4/mtg/game/action"
	"github.com/natefinch/council4/mtg/game/id"
	"github.com/natefinch/council4/mtg/game/mana"
)

// Source review: pinned Oracle corpus SHA-256
// 6da9ced0e19bd384771ab8f14051cc45a8dc90302082b875fa6e039d2399a1b4.
// Misleading Motes Oracle ID 09eec5a2-7835-4b24-9dd1-594612ee9152, printing
// 4c6c7a43-c3d1-450e-834a-54e1b9def1cd: "Target creature's owner puts it on
// their choice of the top or bottom of their library." Its Scryfall rulings URI
// https://api.scryfall.com/cards/4c6c7a43-c3d1-450e-834a-54e1b9def1cd/rulings
// returned one WotC ruling (2023-09-01; retrieved 2026-12-27): the creature's
// owner chooses the end for every card of a melded permanent, may order those
// cards, and does not reveal that order.
// Uncharted Voyage Oracle ID 1d6796ce-9316-430a-8126-8b0414cf181c, printing
// e0846820-e595-4743-8a28-29c57d728677: "Target creature's owner puts it on
// their choice of the top or bottom of their library. Surveil 1. (Look at the
// top card of your library. You may put it into your graveyard.)" Its Scryfall
// rulings URI https://api.scryfall.com/cards/e0846820-e595-4743-8a28-29c57d728677/rulings
// returned one WotC ruling (2024-11-08; retrieved 2026-12-27): every card of a
// melded permanent uses the chosen end, the owner may order them, and the order
// is not revealed.
// Official Comprehensive Rules effective 2026-11-06, verified at
// https://magic.wizards.com/en/rules and read at
// https://media.wizards.com/2026/downloads/MagicCompRules%2020261106.txt.
// Sections 108.3, 401.2-5, 601.2c/f-h, 608.2b-d/n, and 713.8/8a require using
// the card owner, announcing a legal target and paying the printed cost,
// choosing the destination during resolution, moving melded cards together to
// the chosen end with an unrevealed owner-selected order, and putting the spell
// into its owner's graveyard. For Uncharted Voyage, 608.2e and 701.25a also
// require resolving the placement before its controller surveils one card.
func TestOwnerChosenLibraryPlacement(t *testing.T) {
	t.Run("Misleading_Motes", func(t *testing.T) {
		g, engine, target, spellID, ownerOlder, ownerTop := ownerLibraryPlacementScenario(t,
			"09eec5a2-7835-4b24-9dd1-594612ee9152", "Misleading Motes")
		spell := castOwnerLibraryPlacementSpell(t, g, engine, spellID, target)

		var chosenBy game.PlayerID
		owner := &controlScript{choice: func(obs PlayerObservation, request game.ChoiceRequest) []int {
			chosenBy = request.Player
			if obs.Player != game.Player3 || request.Player != game.Player3 ||
				request.Kind != game.ChoiceResolution || request.DecisionKind != game.DecisionRules ||
				request.MinChoices != 1 || request.MaxChoices != 1 || len(request.Options) != 2 ||
				request.Options[0].Index != 0 || request.Options[1].Index != 1 {
				t.Fatalf("library-position choice = %+v for player %d; want target owner %d and top/bottom options",
					request, obs.Player, game.Player3)
			}
			return []int{1}
		}}
		agents := simPassPolicies()
		agents[game.Player3] = owner
		engine.resolveTopOfStackWithChoices(g, agents, &TurnLog{})

		if chosenBy != game.Player3 || len(owner.choices) != 1 {
			t.Fatalf("choice was made by %d in %d requests, want the target owner", chosenBy, len(owner.choices))
		}
		if _, stillOnBattlefield := permanentByObjectID(g, target.ObjectID); stillOnBattlefield {
			t.Fatal("Misleading Motes left its target on the battlefield")
		}
		library := g.Players[game.Player3].Library.All()
		if len(library) != 3 || library[0] != ownerTop || library[1] != ownerOlder ||
			library[2] != target.CardInstanceID {
			t.Fatalf("owner's bottom placement = %v, want [%d %d %d]", library, ownerTop, ownerOlder, target.CardInstanceID)
		}
		if g.Players[game.Player2].Library.Contains(target.CardInstanceID) ||
			!g.Players[game.Player1].Graveyard.Contains(spellID) ||
			spell.ManaSpentToCast != 4 || !g.Players[game.Player1].ManaPool.IsEmpty() {
			t.Fatal("Misleading Motes did not move the target to its owner's library after paying {3}{U}")
		}
	})

	t.Run("Uncharted_Voyage", func(t *testing.T) {
		g, engine, target, spellID, ownerOlder, ownerTop := ownerLibraryPlacementScenario(t,
			"1d6796ce-9316-430a-8126-8b0414cf181c", "Uncharted Voyage")
		surveilBelow := addCardToLibrary(g, game.Player1, &game.CardDef{CardFace: game.CardFace{Name: "Surveil remainder"}})
		surveilTop := addCardToLibrary(g, game.Player1, &game.CardDef{CardFace: game.CardFace{Name: "Surveil choice"}})
		spell := castOwnerLibraryPlacementSpell(t, g, engine, spellID, target)

		var choices []game.PlayerID
		owner := &controlScript{choice: func(obs PlayerObservation, request game.ChoiceRequest) []int {
			choices = append(choices, request.Player)
			if obs.Player != game.Player3 || request.Player != game.Player3 ||
				request.Kind != game.ChoiceResolution || request.DecisionKind != game.DecisionRules ||
				request.MinChoices != 1 || request.MaxChoices != 1 || len(request.Options) != 2 {
				t.Fatalf("library-position choice = %+v for player %d; want target owner %d",
					request, obs.Player, game.Player3)
			}
			return []int{0}
		}}
		caster := &controlScript{choice: func(obs PlayerObservation, request game.ChoiceRequest) []int {
			choices = append(choices, request.Player)
			if obs.Player != game.Player1 || request.Player != game.Player1 ||
				request.Kind != game.ChoiceSurveil || request.MinChoices != 1 ||
				request.MaxChoices != 1 || len(request.Options) != 2 {
				t.Fatalf("surveil choice = %+v for player %d; want spell controller %d to surveil one card",
					request, obs.Player, game.Player1)
			}
			top, ok := g.Players[game.Player3].Library.Top()
			if _, stillOnBattlefield := permanentByObjectID(g, target.ObjectID); stillOnBattlefield ||
				!ok || top != target.CardInstanceID {
				t.Fatal("surveil was chosen before the target reached its owner's library top")
			}
			return []int{1}
		}}
		agents := simPassPolicies()
		agents[game.Player1] = caster
		agents[game.Player3] = owner
		engine.resolveTopOfStackWithChoices(g, agents, &TurnLog{})

		if len(choices) != 2 || choices[0] != game.Player3 || choices[1] != game.Player1 {
			t.Fatalf("resolution choices were made by %v, want target owner then spell controller", choices)
		}
		ownerLibrary := g.Players[game.Player3].Library.All()
		if len(ownerLibrary) != 3 || ownerLibrary[0] != target.CardInstanceID ||
			ownerLibrary[1] != ownerTop || ownerLibrary[2] != ownerOlder {
			t.Fatalf("owner's top placement = %v, want [%d %d %d]", ownerLibrary, target.CardInstanceID, ownerTop, ownerOlder)
		}
		if _, stillOnBattlefield := permanentByObjectID(g, target.ObjectID); stillOnBattlefield ||
			!g.Players[game.Player1].Graveyard.Contains(surveilTop) ||
			!g.Players[game.Player1].Library.Contains(surveilBelow) ||
			g.Players[game.Player1].Library.Contains(surveilTop) {
			t.Fatal("Uncharted Voyage did not move the target first, then surveil its controller's top card")
		}
		if !g.Players[game.Player1].Graveyard.Contains(spellID) ||
			spell.ManaSpentToCast != 4 || !g.Players[game.Player1].ManaPool.IsEmpty() {
			t.Fatal("Uncharted Voyage did not finish after paying {3}{U}")
		}
	})
}

func ownerLibraryPlacementScenario(t *testing.T, oracleID, cardName string) (*game.Game, *Engine, *game.Permanent, id.ID, id.ID, id.ID) {
	t.Helper()
	registry := cards.NewDefaultRegistry()
	def, err := registry.LookupOracleID(oracleID)
	if err != nil {
		t.Fatalf("lookup %s by Oracle ID: %v", cardName, err)
	}
	if def.Name != cardName {
		t.Fatalf("Oracle ID %s resolved to %q, want %q", oracleID, def.Name, cardName)
	}
	g := game.NewGame([game.NumPlayers]game.PlayerConfig{})
	engine := NewEngineWithPrograms(nil, registry.Programs())
	spellID := addCardToHand(g, game.Player1, def)
	target := addCreaturePermanent(g, game.Player2)
	target.Owner = game.Player3
	g.CardInstances[target.CardInstanceID].Owner = game.Player3
	ownerOlder := addCardToLibrary(g, game.Player3, &game.CardDef{CardFace: game.CardFace{Name: "Owner library older card"}})
	ownerTop := addCardToLibrary(g, game.Player3, &game.CardDef{CardFace: game.CardFace{Name: "Owner library top card"}})
	g.Players[game.Player1].ManaPool.Add(mana.C, 3)
	g.Players[game.Player1].ManaPool.Add(mana.U, 1)
	setMainPhasePriority(g, game.Player1)
	return g, engine, target, spellID, ownerOlder, ownerTop
}

func castOwnerLibraryPlacementSpell(t *testing.T, g *game.Game, engine *Engine, spellID id.ID, target *game.Permanent) *game.StackObject {
	t.Helper()
	cast := action.CastSpell(spellID, []game.Target{game.PermanentTarget(target.ObjectID)}, 0, nil)
	if !engine.applyAction(g, game.Player1, cast) {
		t.Fatal("could not cast the registered instant at its target creature")
	}
	spell, ok := g.Stack.Peek()
	if !ok || spell.Kind != game.StackSpell || len(spell.Targets) != 1 ||
		spell.Targets[0].PermanentID != target.ObjectID || spell.ManaSpentToCast != 4 ||
		!g.Players[game.Player1].ManaPool.IsEmpty() {
		t.Fatalf("spell did not pay {3}{U} targeting the creature: %+v", spell)
	}
	return spell
}
