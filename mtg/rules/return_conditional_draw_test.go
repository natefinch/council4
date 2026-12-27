package rules

import (
	"testing"

	"github.com/natefinch/council4/mtg/cards"
	"github.com/natefinch/council4/mtg/game"
	"github.com/natefinch/council4/mtg/game/action"
	"github.com/natefinch/council4/mtg/game/mana"
	"github.com/natefinch/council4/mtg/game/types"
)

// Source review: pinned Oracle corpus SHA-256
// 6da9ced0e19bd384771ab8f14051cc45a8dc90302082b875fa6e039d2399a1b4,
// Geistwave Oracle ID 14d5ed90-0aa7-48f0-9017-83912b9e89d1, printing
// f0e3d1ac-bec2-4bba-a6cf-a823996dde2d: "{1}{U}; Return target nonland
// permanent to its owner's hand. If you controlled that permanent, draw a
// card." Scryfall rulings
// https://api.scryfall.com/cards/f0e3d1ac-bec2-4bba-a6cf-a823996dde2d/rulings
// retrieved 2026-12-27 and returned one WotC ruling dated 2021-09-24: "You
// won't draw a card if you don't control the target permanent as Geistwave
// resolves, even if you controlled that permanent at some previous point."
// Official Comprehensive
// Rules effective November 6, 2026,
// https://media.wizards.com/2026/downloads/MagicCompRules%2020261106.txt,
// sections 108.4 and 110.2 (object/permanent controllers), 117.1a and 304.1
// (instant timing), 601.2a/c/f/h (spell controller, target announcement and
// payment), 608.2b-c (target revalidation and instruction order), and 121.1
// (drawing) require evaluating the target's controller as the spell resolves,
// returning it to its owner's hand, then drawing only when its controller at
// that time is the spell's controller.

// Source review: pinned Oracle corpus SHA-256
// 6da9ced0e19bd384771ab8f14051cc45a8dc90302082b875fa6e039d2399a1b4,
// Boomerang Basics Oracle ID acd881eb-f3b4-4174-9fc2-e3c7c213886b, printing
// 17ab958a-abc6-472e-ad6a-97c731d89c74: "{U}; Return target nonland
// permanent to its owner's hand. If you controlled that permanent, draw a
// card." Scryfall rulings
// https://api.scryfall.com/cards/17ab958a-abc6-472e-ad6a-97c731d89c74/rulings
// returned an empty list (data: []) on 2026-12-27. Official Comprehensive
// Rules effective November 6, 2026,
// https://media.wizards.com/2026/downloads/MagicCompRules%2020261106.txt,
// sections 108.4 and 110.2 (object/permanent controllers), 307.1 (sorcery
// timing), 601.2a/c/f/h (spell controller, target announcement and payment),
// 608.2b-c (target revalidation and instruction order), and 121.1 (drawing)
// require evaluating the target's controller as the spell resolves, returning
// it to its owner's hand, then drawing only when its controller at that time
// is the spell's controller.
func TestReturnConditionalDrawCards(t *testing.T) {
	t.Run("Geistwave", func(t *testing.T) {
		assertReturnConditionalDrawCard(
			t,
			"14d5ed90-0aa7-48f0-9017-83912b9e89d1",
			"Geistwave",
			true,
		)
	})
	t.Run("Boomerang Basics", func(t *testing.T) {
		assertReturnConditionalDrawCard(
			t,
			"acd881eb-f3b4-4174-9fc2-e3c7c213886b",
			"Boomerang Basics",
			false,
		)
	})
}

func assertReturnConditionalDrawCard(t *testing.T, oracleID, name string, genericCost bool) {
	t.Helper()

	registry := cards.NewDefaultRegistry()
	def, err := registry.LookupOracleID(oracleID)
	if err != nil {
		t.Fatalf("exact %s registry lookup failed: %v", name, err)
	}
	if def.Name != name || def.CardFace.OracleText != "Return target nonland permanent to its owner's hand. If you controlled that permanent, draw a card." {
		t.Fatalf("exact %s lookup returned unexpected card definition: %+v", name, def.CardFace)
	}
	engine := NewEngineWithPrograms(nil, registry.Programs())

	for _, scenario := range []struct {
		name             string
		owner            game.PlayerID
		changeController bool
		wantDraw         bool
	}{
		{
			name:     "caster controls another player's permanent",
			owner:    game.Player2,
			wantDraw: true,
		},
		{
			name:             "control changes before resolution",
			owner:            game.Player1,
			changeController: true,
			wantDraw:         false,
		},
	} {
		g := game.NewGame([game.NumPlayers]game.PlayerConfig{})
		target := addCombatPermanent(g, game.Player1, &game.CardDef{CardFace: game.CardFace{
			Name:  name + " target",
			Types: []types.Card{types.Creature},
		}})
		target.Owner = scenario.owner
		g.CardInstances[target.CardInstanceID].Owner = scenario.owner

		spellID := addCardToHand(g, game.Player1, def)
		drawnID := addCardToLibrary(g, game.Player1, &game.CardDef{
			CardFace: game.CardFace{Name: name + " drawn card"},
		})
		g.Players[game.Player1].ManaPool.Add(mana.U, 1)
		if genericCost {
			g.Players[game.Player1].ManaPool.Add(mana.C, 1)
		}
		setMainPhasePriority(g, game.Player1)
		if !engine.applyAction(g, game.Player1, action.CastSpell(
			spellID, []game.Target{game.PermanentTarget(target.ObjectID)}, 0, nil,
		)) {
			t.Fatalf("%s: could not cast targeting a nonland permanent", scenario.name)
		}
		if g.Players[game.Player1].ManaPool.Amount(mana.U) != 0 ||
			g.Players[game.Player1].ManaPool.Amount(mana.C) != 0 {
			t.Fatalf("%s: did not pay the printed mana cost", scenario.name)
		}
		if scenario.changeController {
			target.Controller = game.Player2
		}

		engine.resolveTopOfStack(g, &TurnLog{})
		if !g.Stack.IsEmpty() {
			t.Fatalf("%s: spell remained on the stack", scenario.name)
		}
		if !g.Players[scenario.owner].Hand.Contains(target.CardInstanceID) {
			t.Fatalf("%s: target was not returned to its owner's hand", scenario.name)
		}
		if g.Players[game.Player1].Hand.Contains(drawnID) != scenario.wantDraw ||
			g.Players[game.Player1].Library.Contains(drawnID) == scenario.wantDraw {
			t.Fatalf("%s: draw in hand = %t, want %t", scenario.name,
				g.Players[game.Player1].Hand.Contains(drawnID), scenario.wantDraw)
		}
		if !g.Players[game.Player1].Graveyard.Contains(spellID) {
			t.Fatalf("%s: resolved spell did not go to its owner's graveyard", scenario.name)
		}
	}
}
