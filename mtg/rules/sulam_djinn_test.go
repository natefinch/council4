package rules

import (
	"testing"

	"github.com/natefinch/council4/mtg/cards"
	"github.com/natefinch/council4/mtg/game"
	"github.com/natefinch/council4/mtg/game/action"
	"github.com/natefinch/council4/mtg/game/color"
	"github.com/natefinch/council4/mtg/game/mana"
	"github.com/natefinch/council4/mtg/game/types"
)

// Source review: pinned Oracle corpus (SHA-256
// 6da9ced0e19bd384771ab8f14051cc45a8dc90302082b875fa6e039d2399a1b4),
// Oracle ID 01e311d2-8fe6-4e64-9575-3ef266985f0b, printing
// 7aeab16f-e104-47e7-81c7-b6e0123120d7 (INV 212): {5}{G}, Creature — Djinn,
// 6/6, “Trample. This creature gets -2/-2 as long as green is the most common
// color among all permanents or is tied for most common.” The printing's
// Scryfall rulings URI was fetched 2026-12-26 and returned no rulings:
// https://api.scryfall.com/cards/7aeab16f-e104-47e7-81c7-b6e0123120d7/rulings.
// Official Comprehensive Rules, effective 2026-11-06, linked from
// https://magic.wizards.com/en/rules and read at
// https://media.wizards.com/2026/downloads/MagicCompRules%2020261106.txt:
// 105.1-3 (five colors and color changes), 110.1 (battlefield cards and tokens
// are permanents), 604.1-2 and 611.3a-b (static abilities generate continuous
// effects that apply dynamically while their source qualifies), 613.1e and
// 613.4c (color is evaluated before P/T modification), and 702.26b (phased-out
// permanents do not exist). Thus the live green-color count across all
// permanents determines whether this source gets -2/-2; a tie qualifies.
func TestSulamDjinnMostCommonPermanentColor(t *testing.T) {
	s := newScenario(t)
	g := s.game()
	registry := cards.NewDefaultRegistry()
	djinn, err := registry.LookupOracleID("01e311d2-8fe6-4e64-9575-3ef266985f0b")
	if err != nil {
		t.Fatalf("exact Sulam Djinn registry lookup failed: %v", err)
	}
	if djinn.Name != "Sulam Djinn" {
		t.Fatalf("exact Sulam Djinn lookup returned %q", djinn.Name)
	}

	redPermanent := func(name string) *game.CardDef {
		return &game.CardDef{CardFace: game.CardFace{
			Name: name, Types: []types.Card{types.Artifact}, Colors: []color.Color{color.Red},
		}}
	}
	s.permanent(game.Player2, redPermanent("Crimson Relic"))
	s.permanent(game.Player3, redPermanent("Ruby Relic"))

	setMainPhasePriority(g, game.Player1)
	g.Players[game.Player1].ManaPool.Add(mana.C, 5)
	g.Players[game.Player1].ManaPool.Add(mana.G, 1)
	cardID := s.hand(game.Player1, djinn)
	if !s.engine().applyAction(g, game.Player1, action.CastSpell(cardID, nil, 0, nil)) {
		t.Fatal("could not cast Sulam Djinn for {5}{G}")
	}
	s.resolveTop()
	source := permanentByCardID(g, cardID)
	if source == nil {
		t.Fatal("Sulam Djinn did not enter the battlefield")
	}
	if !hasKeyword(g, source, game.Trample) {
		t.Fatal("Sulam Djinn lacks trample")
	}

	checkPT := func(board string, want int) {
		t.Helper()
		values := effectivePermanentValues(g, source)
		if !values.powerOK || !values.toughnessOK || values.power != want || values.toughness != want {
			t.Fatalf("%s: Sulam Djinn is %d/%d, want %d/%d", board, values.power, values.toughness, want, want)
		}
	}
	checkPT("red leads across opponents, green does not qualify", 6)

	s.permanent(game.Player4, &game.CardDef{CardFace: game.CardFace{
		Name: "Emerald Relic", Types: []types.Card{types.Artifact}, Colors: []color.Color{color.Green},
	}})
	checkPT("green ties red among all players", 4)

	s.permanent(game.Player2, &game.CardDef{CardFace: game.CardFace{
		Name: "Green-blue Relic", Types: []types.Card{types.Artifact},
		Colors: []color.Color{color.Green, color.Blue},
	}})
	checkPT("green leads, with a multicolored permanent counting for green", 4)

	s.permanent(game.Player3, redPermanent("Garnet Relic"))
	checkPT("green and red tie again", 4)

	s.permanent(game.Player4, redPermanent("Scarlet Relic"))
	checkPT("red leads and the static bonus turns off", 6)
}
