package rules

import (
	"testing"

	"github.com/natefinch/council4/mtg/cards"
	"github.com/natefinch/council4/mtg/game"
	"github.com/natefinch/council4/mtg/game/action"
	"github.com/natefinch/council4/mtg/game/mana"
	"github.com/natefinch/council4/mtg/game/types"
)

// Source review: pinned Oracle corpus SHA-256 6da9ced0e19bd384771ab8f14051cc45a8dc90302082b875fa6e039d2399a1b4,
// Theft of Dreams Oracle ID 008011e2-7b82-4962-af6e-be627112f37f, printing
// 5aa9adcd-af58-4055-902c-806a2787c3bd. Pinned Oracle text and Scryfall card
// endpoint https://api.scryfall.com/cards/5aa9adcd-af58-4055-902c-806a2787c3bd
// fetched 2026-12-25 agree: “Draw a card for each tapped creature target
// opponent controls.” Its Scryfall rulings endpoint
// https://api.scryfall.com/cards/5aa9adcd-af58-4055-902c-806a2787c3bd/rulings
// returned an empty data list on 2026-12-25. Official Wizards Comprehensive
// Rules effective 2026-11-06, verified from https://magic.wizards.com/en/rules
// and read at https://media.wizards.com/2026/downloads/MagicCompRules%2020261106.txt:
// 102.1-4, 109.2, 110.1, 110.5, 115.1a, 115.2, 601.2c, 608.2b-c, and 121.1-2.
// These define opponents, “creature” here as a battlefield permanent, tapped
// status, choosing/rechecking the target, resolution-time counting, and
// individual draws from the library into hand.
// Source review: pinned Oracle corpus SHA-256 6da9ced0e19bd384771ab8f14051cc45a8dc90302082b875fa6e039d2399a1b4,
// Borrowing 100,000 Arrows Oracle ID a3f10772-d055-419d-a535-4f094eaf437c,
// printing 26334142-e9a2-4bf0-983e-dca4b4d817d7. Pinned Oracle text and Scryfall
// card endpoint https://api.scryfall.com/cards/26334142-e9a2-4bf0-983e-dca4b4d817d7
// fetched 2026-12-25 agree: “Draw a card for each tapped creature target
// opponent controls.” Its Scryfall rulings endpoint
// https://api.scryfall.com/cards/26334142-e9a2-4bf0-983e-dca4b4d817d7/rulings
// returned an empty data list on 2026-12-25. Official Wizards Comprehensive
// Rules effective 2026-11-06, verified from https://magic.wizards.com/en/rules
// and read at https://media.wizards.com/2026/downloads/MagicCompRules%2020261106.txt:
// 102.1-4, 109.2, 110.1, 110.5, 115.1a, 115.2, 601.2c, 608.2b-c, and 121.1-2.
// These define opponents, “creature” here as a battlefield permanent, tapped
// status, choosing/rechecking the target, resolution-time counting, and
// individual draws from the library into hand.
func TestDrawForTappedTargetOpponentCreatures(t *testing.T) {
	for _, card := range []struct {
		name     string
		oracleID string
	}{
		{name: "Theft of Dreams", oracleID: "008011e2-7b82-4962-af6e-be627112f37f"},
		{name: "Borrowing 100,000 Arrows", oracleID: "a3f10772-d055-419d-a535-4f094eaf437c"},
	} {
		t.Run(card.name, func(t *testing.T) {
			drawTappedTargetOpponentScenario(t, card.name, card.oracleID)
		})
	}
}

func drawTappedTargetOpponentScenario(t *testing.T, name, oracleID string) {
	t.Helper()

	def, err := cards.NewDefaultRegistry().LookupOracleID(oracleID)
	if err != nil {
		t.Fatalf("exact %s registry lookup failed: %v", name, err)
	}
	if def.Name != name {
		t.Fatalf("exact Oracle ID lookup returned %q, want %q", def.Name, name)
	}

	g := game.NewGame([game.NumPlayers]game.PlayerConfig{})
	spellID := addCardToHand(g, game.Player1, def)
	for range 6 {
		addCardToLibrary(g, game.Player1, &game.CardDef{
			CardFace: game.CardFace{Name: "Library card"},
		})
	}

	tappedCreatureA := addCreaturePermanent(g, game.Player2)
	tappedCreatureA.Tapped = true
	tappedCreatureB := addCreaturePermanent(g, game.Player2)
	tappedCreatureB.Tapped = true
	addCreaturePermanent(g, game.Player2) // Untapped creature does not count.
	addTappedArtifactPermanent(g, game.Player2)
	addCreaturePermanent(g, game.Player1).Tapped = true
	addCreaturePermanent(g, game.Player3).Tapped = true

	g.Players[game.Player1].ManaPool.Add(mana.C, 2)
	g.Players[game.Player1].ManaPool.Add(mana.U, 1)
	engine := NewEngine(nil)
	setMainPhasePriority(g, game.Player1)
	if !engine.applyAction(g, game.Player1, action.CastSpell(
		spellID,
		[]game.Target{game.PlayerTarget(game.Player2)},
		0,
		nil,
	)) {
		t.Fatalf("%s failed to cast for {2}{U} targeting Player 2", name)
	}

	log := &TurnLog{}
	engine.resolveTopOfStack(g, log)

	if g.Players[game.Player1].Hand.Size() != 2 {
		t.Fatalf("%s left hand size %d, want two cards drawn for Player 2's tapped creatures", name, g.Players[game.Player1].Hand.Size())
	}
	if g.Players[game.Player1].Library.Size() != 4 {
		t.Fatalf("%s left library size %d, want four after two draws", name, g.Players[game.Player1].Library.Size())
	}
	if !g.Players[game.Player1].Graveyard.Contains(spellID) {
		t.Fatalf("%s did not finish resolving to its owner's graveyard", name)
	}
	if len(log.Draws) != 2 {
		t.Fatalf("%s draw log has %d entries, want 2", name, len(log.Draws))
	}
	for i, draw := range log.Draws {
		if draw.Player != game.Player1 || draw.Failed {
			t.Fatalf("%s draw %d = %+v, want successful draw by caster", name, i, draw)
		}
	}
}

func addTappedArtifactPermanent(g *game.Game, controller game.PlayerID) {
	cardID := g.IDGen.Next()
	g.CardInstances[cardID] = &game.CardInstance{
		ID: cardID,
		Def: &game.CardDef{CardFace: game.CardFace{
			Name:  "Test Artifact",
			Types: []types.Card{types.Artifact},
		}},
		Owner: controller,
	}
	g.Battlefield = append(g.Battlefield, &game.Permanent{
		ObjectID:       g.IDGen.Next(),
		CardInstanceID: cardID,
		Owner:          controller,
		Controller:     controller,
		Tapped:         true,
	})
}
