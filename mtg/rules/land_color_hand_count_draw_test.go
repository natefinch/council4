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
	"github.com/natefinch/council4/mtg/game/zone"
	"github.com/natefinch/council4/opt"
)

// Source review: pinned Oracle corpus SHA-256
// 6da9ced0e19bd384771ab8f14051cc45a8dc90302082b875fa6e039d2399a1b4.
// Baleful Stare Oracle ID 4135131d-4653-4767-ad1d-68c9bf393c3a, printing
// 118b1df0-1838-40df-af62-08a73c3d8033: "Target opponent reveals their hand.
// You draw a card for each Mountain and red card in it." Withering Gaze Oracle
// ID 9225016d-adfd-43c6-99cd-d41a7e0d35d6, printing
// f25580a6-e687-4da5-85f4-07d940acda95: "Target opponent reveals their hand.
// You draw a card for each Forest and green card in it." Their respective
// Scryfall rulings URLs returned empty lists (data: []) on 2026-12-27:
// https://api.scryfall.com/cards/118b1df0-1838-40df-af62-08a73c3d8033/rulings
// https://api.scryfall.com/cards/f25580a6-e687-4da5-85f4-07d940acda95/rulings
// Official Comprehensive Rules effective November 6, 2026,
// https://media.wizards.com/2026/downloads/MagicCompRules%2020261106.txt:
// 117.1a and 307.1 (sorcery timing), 601.2a/c/f/h (casting, target choice, and
// paying the total cost), 608.2b-c (target revalidation and following the
// resolving instructions), 701.20a-b (revealing cards without moving them),
// 202.2 (color), 205.3i (land subtypes), and 121.1-2 (individual card draws).
// These passages require casting each spell for {2}{U} at sorcery timing,
// revealing the targeted opponent's hand while it remains in that zone, and
// drawing separately for each card in the named land category and each card in
// the named color category; a card in both categories contributes twice.
func TestLandAndColorHandCountDraw(t *testing.T) {
	t.Run("Baleful Stare", func(t *testing.T) {
		assertLandColorHandCountDraw(t,
			"4135131d-4653-4767-ad1d-68c9bf393c3a",
			"Baleful Stare",
			"Target opponent reveals their hand. You draw a card for each Mountain and red card in it.",
			types.Mountain,
			color.Red,
		)
	})
	t.Run("Withering Gaze", func(t *testing.T) {
		assertLandColorHandCountDraw(t,
			"9225016d-adfd-43c6-99cd-d41a7e0d35d6",
			"Withering Gaze",
			"Target opponent reveals their hand. You draw a card for each Forest and green card in it.",
			types.Forest,
			color.Green,
		)
	})
}

func assertLandColorHandCountDraw(
	t *testing.T,
	oracleID, name, text string,
	landType types.Sub,
	cardColor color.Color,
) {
	t.Helper()

	registry := cards.NewDefaultRegistry()
	def, err := registry.LookupOracleID(oracleID)
	if err != nil {
		t.Fatalf("exact %s registry lookup failed: %v", name, err)
	}
	if def.Name != name || def.CardFace.OracleText != text {
		t.Fatalf("exact %s lookup returned unexpected definition: %+v", name, def.CardFace)
	}
	engine := NewEngineWithPrograms(nil, registry.Programs())

	g := game.NewGame([game.NumPlayers]game.PlayerConfig{})
	g.Players[game.Player1].ManaPool.Add(mana.C, 2)
	g.Players[game.Player1].ManaPool.Add(mana.U, 1)

	hand := []id.ID{
		addCardToHand(g, game.Player2, handCountTestCard(string(landType), []types.Card{types.Land}, []types.Sub{landType})),
		addCardToHand(g, game.Player2, handCountTestCard("Color-only card", []types.Card{types.Sorcery}, nil, cardColor)),
		addCardToHand(g, game.Player2, handCountTestCard("Land and color card", []types.Card{types.Land}, []types.Sub{landType}, cardColor)),
		addCardToHand(g, game.Player2, handCountTestCard("Unmatched card", []types.Card{types.Sorcery}, nil, color.Blue)),
	}

	var library []id.ID
	for i := range 5 {
		library = append(library, addCardToLibrary(g, game.Player1, &game.CardDef{CardFace: game.CardFace{
			Name:     "Draw result " + string(rune('A'+i)),
			ManaCost: opt.Val(cost.Mana{cost.O(0)}),
			Types:    []types.Card{types.Sorcery},
		}}))
	}

	spell := addCardToHand(g, game.Player1, def)
	setMainPhasePriority(g, game.Player1)
	if !engine.applyAction(g, game.Player1, action.CastSpell(
		spell, []game.Target{game.PlayerTarget(game.Player2)}, 0, nil,
	)) {
		t.Fatalf("%s did not cast with its {2}{U} cost and target opponent", name)
	}
	if !g.Players[game.Player1].ManaPool.IsEmpty() {
		t.Fatalf("%s did not pay exactly the available {2}{U}", name)
	}

	engine.resolveTopOfStack(g, &TurnLog{})

	drawn := 0
	for _, cardID := range library {
		if g.Players[game.Player1].Hand.Contains(cardID) {
			drawn++
		}
	}
	if drawn != 4 || g.Players[game.Player1].Library.Size() != 1 {
		t.Fatalf("%s drew %d cards and left %d in its library, want 4 draws and 1 card remaining",
			name, drawn, g.Players[game.Player1].Library.Size())
	}
	if !slices.Equal(sortedIDs(g.Players[game.Player2].Hand.All()), sortedIDs(hand)) {
		t.Fatalf("%s moved cards out of the revealed opponent's hand: got %v, want %v",
			name, g.Players[game.Player2].Hand.All(), hand)
	}

	var revealed []id.ID
	for _, event := range g.Events {
		if event.Kind == game.EventCardRevealed && event.FromZone == zone.Hand &&
			event.Player == game.Player2 {
			revealed = append(revealed, event.CardID)
		}
	}
	if !slices.Equal(sortedIDs(revealed), sortedIDs(hand)) {
		t.Fatalf("%s revealed opponent's hand cards %v, want %v", name, revealed, hand)
	}
}

func handCountTestCard(name string, cardTypes []types.Card, subtypes []types.Sub, colors ...color.Color) *game.CardDef {
	return &game.CardDef{CardFace: game.CardFace{
		Name:     name,
		Types:    cardTypes,
		Subtypes: subtypes,
		Colors:   colors,
	}}
}
