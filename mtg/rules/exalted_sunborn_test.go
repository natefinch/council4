package rules

import (
	"testing"

	"github.com/natefinch/council4/mtg/cards"
	"github.com/natefinch/council4/mtg/game"
	"github.com/natefinch/council4/mtg/game/action"
	"github.com/natefinch/council4/mtg/game/color"
	"github.com/natefinch/council4/mtg/game/mana"
	"github.com/natefinch/council4/mtg/game/types"
	"github.com/natefinch/council4/mtg/game/zone"
	"github.com/natefinch/council4/opt"
)

// Source review: pinned corpus SHA-256 6da9ced0e19bd384771ab8f14051cc45a8dc90302082b875fa6e039d2399a1b4;
// Exalted Sunborn Oracle ID 43febbcd-ecbe-4edb-ad90-7fc6dc381d05, printing
// 7e1fe101-f634-41e5-9aa4-e8d7474535dc: {3}{W}{W}, Creature — Angel Wizard 4/5.
// Exact Oracle text: “Flying, lifelink
// If one or more tokens would be created under your control, twice that many of
// those tokens are created instead.
// Warp {1}{W} (You may cast this card from your hand for its warp cost. Exile
// this creature at the beginning of the next end step, then you may cast it from
// exile on a later turn.)”
// Scryfall rulings
// https://api.scryfall.com/cards/7e1fe101-f634-41e5-9aa4-e8d7474535dc/rulings
// returned one WotC ruling dated 2025-07-25: extra tokens inherit the original
// token's characteristics and instructions (including tapped/attacking status
// or counters); retrieved 2026-12-18.
// Official Wizards Comprehensive Rules effective 2026-11-06, linked from
// https://magic.wizards.com/en/rules and read at
// https://media.wizards.com/2026/downloads/MagicCompRules%2020261106.txt
// (verified local copy .cardwork/MagicCompRules-20261106.txt, SHA-256
// 524f5195a1e5f54bb13c735edf399ac717a4458e2713f398d1a3e6877186b829), matching
// the edition cited by docs/adr/0013-plan-then-commit-payment.md: 702.185a and
// 601.2b/f-h require Warp's hand-only alternative cost, next-end-step exile,
// and owner cast permission on a later turn; 603.7a-c governs that delayed
// trigger and its object-zone check. Rules 614.1, 614.5, 614.16 and 111.1-4
// require a live replacement that doubles tokens under the controller and
// preserves token definitions. Rules 702.9a-b and 702.15a-b define the tested
// flying and lifelink abilities.
func TestExaltedSunbornWarpTokenReplacementAndKeywords(t *testing.T) {
	registry := cards.NewDefaultRegistry()
	def, err := registry.LookupOracleID("43febbcd-ecbe-4edb-ad90-7fc6dc381d05")
	if err != nil {
		t.Fatal(err)
	}
	if def.Name != "Exalted Sunborn" {
		t.Fatalf("Oracle ID lookup returned %q, want Exalted Sunborn", def.Name)
	}

	engine := NewEngine(nil)
	g := game.NewGame([game.NumPlayers]game.PlayerConfig{})
	setMainPhasePriority(g, game.Player1)
	cardID := addCardToHand(g, game.Player1, def)
	g.Players[game.Player1].ManaPool.Add(mana.C, 1)
	g.Players[game.Player1].ManaPool.Add(mana.W, 1)
	agents := warpAgents("Warp")
	if !engine.applyActionWithChoices(g, game.Player1, action.CastSpell(cardID, nil, 0, nil), agents, &TurnLog{}) {
		t.Fatal("could not cast Exalted Sunborn from hand for Warp")
	}
	spell, ok := g.Stack.Peek()
	if !ok || !spell.Warped || g.Players[game.Player1].ManaPool.Total() != 0 {
		t.Fatalf("Warp cast = %+v, mana = %d; want Warp chosen and {1}{W} paid",
			spell, g.Players[game.Player1].ManaPool.Total())
	}
	resolveStackWithTriggers(engine, g, agents)
	sunborn := permanentForCard(g, cardID)
	if sunborn == nil {
		t.Fatal("Exalted Sunborn did not enter the battlefield")
	}
	toughness, hasToughness := effectiveToughness(g, sunborn)
	if !hasKeyword(g, sunborn, game.Flying) ||
		!hasKeyword(g, sunborn, game.Lifelink) || effectivePower(g, sunborn) != 4 ||
		!hasToughness || toughness != 5 {
		t.Fatalf("warped Exalted Sunborn = %+v, want a flying lifelink 4/5", sunborn)
	}

	groundBlocker := addCombatCreaturePermanentWithPower(g, game.Player2, 2)
	ordinaryAttacker := addCombatCreaturePermanentWithPower(g, game.Player1, 2)
	if !canBlockAttacker(g, groundBlocker, ordinaryAttacker) {
		t.Fatal("positive control: ground creature could not block a nonflying attacker")
	}
	if canBlockAttacker(g, groundBlocker, sunborn) {
		t.Fatal("ground creature could block Exalted Sunborn despite its flying")
	}
	playerOneLife := g.Players[game.Player1].Life
	markPlayerCombatDamage(g, sunborn, game.Player2, 4, &TurnLog{})
	if got := g.Players[game.Player1].Life; got != playerOneLife+4 {
		t.Fatalf("Exalted Sunborn's lifelink changed Player1 life to %d, want %d", got, playerOneLife+4)
	}

	token := &game.CardDef{CardFace: game.CardFace{
		Name: "Test Soldier", Types: []types.Card{types.Creature}, Subtypes: []types.Sub{types.Soldier},
		Colors: []color.Color{color.White}, Power: opt.Val(game.PT{Value: 1}), Toughness: opt.Val(game.PT{Value: 1}),
	}}
	if !createTokenPermanentsWithChoices(engine, g, game.Player1, token, 1, false, [game.NumPlayers]PlayerAgent{}, nil) {
		t.Fatal("Engine token creation failed under Exalted Sunborn")
	}
	if got := countTokenPermanentsNamed(g, "Test Soldier"); got != 2 {
		t.Fatalf("one token created under Exalted Sunborn produced %d tokens, want 2", got)
	}

	blitzEndStep(engine, g)
	if g.Stack.Size() != 1 || permanentForCard(g, cardID) != sunborn {
		t.Fatal("Warp did not trigger at the next end step while Exalted Sunborn remained")
	}
	resolveStackWithTriggers(engine, g, agents)
	if permanentForCard(g, cardID) != nil ||
		!g.Players[game.Player1].Exile.Contains(cardID) ||
		g.Players[game.Player1].Exile.IsFaceDown(cardID) {
		t.Fatal("Warp did not exile Exalted Sunborn face up")
	}

	g.Turn.TurnNumber++
	setSorceryTiming(g, game.Player1)
	g.Players[game.Player1].ManaPool.Add(mana.C, 3)
	g.Players[game.Player1].ManaPool.Add(mana.W, 2)
	if !engine.applyActionWithChoices(g, game.Player1,
		action.CastSpellFromZone(cardID, zone.Exile, nil, 0, nil), agents, &TurnLog{}) {
		t.Fatal("owner could not cast Exalted Sunborn from exile on a later turn")
	}
	spell, ok = g.Stack.Peek()
	if !ok || spell.Warped || spell.AlternativeCost != 0 || g.Players[game.Player1].ManaPool.Total() != 0 {
		t.Fatalf("later cast = %+v, mana = %d; want normal {3}{W}{W} cost",
			spell, g.Players[game.Player1].ManaPool.Total())
	}
	resolveStackWithTriggers(engine, g, agents)
	sunborn = permanentForCard(g, cardID)
	if sunborn == nil || !hasKeyword(g, sunborn, game.Flying) || !hasKeyword(g, sunborn, game.Lifelink) {
		t.Fatal("normal later cast did not return Exalted Sunborn with flying and lifelink")
	}
	blitzEndStep(engine, g)
	if g.Stack.Size() != 0 || permanentForCard(g, cardID) != sunborn {
		t.Fatal("normal later cast incorrectly scheduled another Warp exile")
	}
}
