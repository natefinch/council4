package rules

import (
	"testing"

	"github.com/natefinch/council4/mtg/game"
	"github.com/natefinch/council4/mtg/game/action"
	"github.com/natefinch/council4/mtg/game/color"
	"github.com/natefinch/council4/mtg/game/cost"
	"github.com/natefinch/council4/mtg/game/mana"
	"github.com/natefinch/council4/mtg/game/types"
	"github.com/natefinch/council4/mtg/game/zone"
	"github.com/natefinch/council4/opt"
)

// Source review: Zanam Djinn (INV 90), Oracle ID 049fc248-4e46-43de-986d-fa023a3e8792,
// printing 57a3c1d5-0ca8-443b-ae7a-66e0363e377b. Pinned corpus and current
// Scryfall record agree: {5}{U}, Creature — Djinn, 5/6, “Flying. This creature
// gets -2/-2 as long as blue is the most common color among all permanents
// or is tied for most common.” Scryfall printing rulings fetched 2026-12-04:
// none (https://api.scryfall.com/cards/57a3c1d5-0ca8-443b-ae7a-66e0363e377b/rulings).
// Official CR 2026-09-25 (https://media.wizards.com/2026/downloads/MagicCompRules%2020260925.pdf):
// 105.1–3 (five colors; a permanent can have
// several or none; effects can change them), 110.1 (battlefield cards and
// tokens are permanents), 604.1–2 and 611.3a–b (live static effects),
// 613.1e and 613.4c (color before P/T modification), and 702.26b (phased-out
// permanents are treated as nonexistent). The definition here is a test
// fixture for #4153; it does not register Zanam Djinn.
func TestZanamDjinnMostCommonPermanentColor(t *testing.T) {
	s := newScenario(t)
	g := s.game()
	const dominance = "This creature gets -2/-2 as long as blue is the most common color among all permanents or is tied for most common."
	djinn := &game.CardDef{CardFace: game.CardFace{
		Name:       "Zanam Djinn",
		OracleText: "Flying\n" + dominance,
		Types:      []types.Card{types.Creature},
		Subtypes:   []types.Sub{types.Djinn},
		Colors:     []color.Color{color.Blue},
		ManaCost:   opt.Val(cost.Mana{cost.O(5), cost.U}),
		Power:      opt.Val(game.PT{Value: 5}),
		Toughness:  opt.Val(game.PT{Value: 6}),
		StaticAbilities: []game.StaticAbility{
			{KeywordAbilities: game.SimpleKeywords(game.Flying)},
			{
				Text:      dominance,
				Condition: opt.Val(game.Condition{MostCommonPermanentColor: opt.Val(color.Blue)}),
				ContinuousEffects: []game.ContinuousEffect{{
					Layer: game.LayerPowerToughnessModify, AffectedSource: true, PowerDelta: -2, ToughnessDelta: -2,
				}},
			},
		},
	}}
	multicolor := s.permanent(game.Player2, &game.CardDef{CardFace: game.CardFace{
		Name: "Blue-red artifact", Types: []types.Card{types.Artifact}, Colors: []color.Color{color.Blue, color.Red},
	}}).permanent()
	colorless := &game.CardDef{CardFace: game.CardFace{Name: "Colorless artifact", Types: []types.Card{types.Artifact}}}
	for range 3 {
		s.permanent(game.Player4, colorless)
	}
	red := &game.CardDef{CardFace: game.CardFace{
		Name: "Red enchantment", Types: []types.Card{types.Enchantment}, Colors: []color.Color{color.Red},
		ManaCost: opt.Val(cost.Mana{cost.R}),
	}}
	s.hand(game.Player4, red)
	s.graveyard(game.Player4, red)

	cast := func(player game.PlayerID, def *game.CardDef, manaColor mana.Color) *game.Permanent {
		t.Helper()
		setMainPhasePriority(g, player)
		g.Players[player].ManaPool.Add(manaColor, 1)
		cardID := s.hand(player, def)
		if !s.engine().applyAction(g, player, action.CastSpell(cardID, nil, 0, nil)) {
			t.Fatalf("could not cast %s", def.Name)
		}
		s.resolveTop()
		permanent := permanentByCardID(g, cardID)
		if permanent == nil {
			t.Fatalf("%s did not enter the battlefield", def.Name)
		}
		return permanent
	}
	g.Players[game.Player1].ManaPool.Add(mana.C, 5)
	source := cast(game.Player1, djinn, mana.U)
	if !hasKeyword(g, source, game.Flying) {
		t.Fatal("Zanam Djinn lacks flying")
	}
	checkPT := func(board string, wantPower, wantToughness int) {
		t.Helper()
		values := effectivePermanentValues(g, source)
		if !values.powerOK || !values.toughnessOK || values.power != wantPower || values.toughness != wantToughness {
			t.Fatalf("%s: Zanam Djinn is %d/%d, want %d/%d", board, values.power, values.toughness, wantPower, wantToughness)
		}
	}
	checkPT("blue leads 2–1", 3, 4)
	firstRed := cast(game.Player2, red, mana.R)
	checkPT("blue ties red 2–2", 3, 4)
	secondRed := cast(game.Player3, red, mana.R)
	checkPT("red leads 3–2", 5, 6)
	movePermanentToZone(g, secondRed, zone.Graveyard)
	checkPT("red permanent leaves, restoring the tie", 3, 4)

	addEffectSpellToStack(g, game.Player1, game.ApplyContinuous{
		Object:   opt.Val(game.TargetPermanentReference(0)),
		Duration: game.DurationThisTurn,
		ContinuousEffects: []game.ContinuousEffect{{
			Layer: game.LayerColor, SetColors: []color.Color{color.Red},
		}},
	}, []game.Target{game.PermanentTarget(multicolor.ObjectID)})
	s.resolveTop()
	checkPT("layer-5 color change gives red a 2–1 lead", 5, 6)
	phaseOutForTest(t, g, firstRed)
	checkPT("phasing out a red permanent restores the tie", 3, 4)
}
