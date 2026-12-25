package rules

import (
	"testing"

	"github.com/natefinch/council4/mtg/cards"
	"github.com/natefinch/council4/mtg/game"
	"github.com/natefinch/council4/mtg/game/action"
	"github.com/natefinch/council4/mtg/game/color"
	"github.com/natefinch/council4/mtg/game/mana"
	"github.com/natefinch/council4/mtg/game/types"
	"github.com/natefinch/council4/opt"
)

func TestColorGatedRemovalSpells(t *testing.T) {
	t.Run("Terminal_Criticism", func(t *testing.T) {
		// Source review: pinned corpus SHA-256 6da9ced0e19bd384771ab8f14051cc45a8dc90302082b875fa6e039d2399a1b4;
		// Terminal Criticism, Oracle ID 213b0814-f768-4408-9cb7-6f5960bcbb7a,
		// printing 7ebd7e38-b27c-4c6e-aaea-e8ee5ba5e5df (FRA 68), exact text:
		// "{1}{B} — Instant — Destroy target creature or planeswalker that's blue or red. You gain 1 life."
		// Scryfall rulings URL https://api.scryfall.com/cards/7ebd7e38-b27c-4c6e-aaea-e8ee5ba5e5df/rulings,
		// retrieved 2026-12-25; complete response: {"object":"list","has_more":false,"data":[]}.
		// Read the official Wizards Comprehensive Rules effective 2026-11-06 at
		// https://media.wizards.com/2026/downloads/MagicCompRules%2020261106.txt
		// (SHA-256 524f5195a1e5f54bb13c735edf399ac717a4458e2713f398d1a3e6877186b829):
		// 105.2/202.2 define colors, 115.1a/601.2c make the spell target the
		// announced permanent, 304.1 and 601.2f/h govern instant casting and
		// paying {1}{B}, 608.2b/c revalidate and resolve instructions in order,
		// 701.8a-c defines destruction, and 119.3 applies the separate life gain.
		runColorGatedDestroyAndGainLifeScenario(t, "213b0814-f768-4408-9cb7-6f5960bcbb7a",
			"Terminal Criticism", types.Creature, types.Planeswalker,
			[]color.Color{color.Red}, []color.Color{color.Blue}, []color.Color{color.Green})
	})

	t.Run("Noxious_Grasp", func(t *testing.T) {
		// Source review: pinned corpus SHA-256 6da9ced0e19bd384771ab8f14051cc45a8dc90302082b875fa6e039d2399a1b4;
		// Noxious Grasp, Oracle ID b17f4960-9603-4a81-8dc8-e09e8b822357,
		// printing 8e5758cc-1f84-455d-a983-8ec471727eaf (M20 110), exact text:
		// "{1}{B} — Instant — Destroy target creature or planeswalker that's green or white. You gain 1 life."
		// Scryfall rulings URL https://api.scryfall.com/cards/8e5758cc-1f84-455d-a983-8ec471727eaf/rulings,
		// retrieved 2026-12-25; complete response:
		// {"object":"list","has_more":false,"data":[{"object":"ruling","oracle_id":"b17f4960-9603-4a81-8dc8-e09e8b822357","source":"wotc","published_at":"2019-07-12","comment":"If the target creature or planeswalker is an illegal target by the time Noxious Grasp tries to resolve, the spell doesn’t resolve. You won’t gain life. If the target is legal but not destroyed (most likely because it has indestructible), you will gain life."}]}.
		// Read the official Wizards Comprehensive Rules effective 2026-11-06 at
		// https://media.wizards.com/2026/downloads/MagicCompRules%2020261106.txt
		// (SHA-256 524f5195a1e5f54bb13c735edf399ac717a4458e2713f398d1a3e6877186b829):
		// 105.2/202.2 define colors, 115.1a/601.2c make the spell target the
		// announced permanent, 304.1 and 601.2f/h govern instant casting and
		// paying {1}{B}, 608.2b/c revalidate and resolve instructions in order,
		// 701.8a-c defines destruction, and 119.3 applies the separate life gain.
		// The ruling confirms no gain when all targets are illegal, but gain
		// when a legal target is indestructible.
		runColorGatedDestroyAndGainLifeScenario(t, "b17f4960-9603-4a81-8dc8-e09e8b822357",
			"Noxious Grasp", types.Planeswalker, types.Creature,
			[]color.Color{color.Green}, []color.Color{color.White}, []color.Color{color.Blue})
	})
}

func runColorGatedDestroyAndGainLifeScenario(t *testing.T, oracleID, name string, validType, alternateType types.Card, validColors, alternateColors, invalidColors []color.Color) {
	t.Helper()
	registry := cards.NewDefaultRegistry()
	def, err := registry.LookupOracleID(oracleID)
	if err != nil {
		t.Fatal(err)
	}
	if def.Name != name {
		t.Fatalf("default registry name = %q, want %q", def.Name, name)
	}
	engine := NewEngineWithPrograms(nil, registry.Programs())
	g := game.NewGame([game.NumPlayers]game.PlayerConfig{})

	validTarget := colorGatedTestPermanent(g, name+" legal target", validType, validColors)
	alternateColorTarget := colorGatedTestPermanent(g, name+" alternate-color target", validType, alternateColors)
	alternateTypeTarget := colorGatedTestPermanent(g, name+" alternate-type target", alternateType, validColors)
	wrongColor := colorGatedTestPermanent(g, name+" wrong-color target", validType, invalidColors)
	wrongType := colorGatedTestPermanent(g, name+" wrong-type target", types.Artifact, validColors)
	spell := addCardToHand(g, game.Player1, def)
	g.Players[game.Player1].ManaPool.Add(mana.B, 1)
	g.Players[game.Player1].ManaPool.Add(mana.C, 1)
	setMainPhasePriority(g, game.Player2)
	g.Turn.PriorityPlayer = game.Player1

	validCast := action.CastSpell(spell, []game.Target{game.PermanentTarget(validTarget.ObjectID)}, 0, nil)
	alternateColorCast := action.CastSpell(spell, []game.Target{game.PermanentTarget(alternateColorTarget.ObjectID)}, 0, nil)
	alternateTypeCast := action.CastSpell(spell, []game.Target{game.PermanentTarget(alternateTypeTarget.ObjectID)}, 0, nil)
	wrongColorCast := action.CastSpell(spell, []game.Target{game.PermanentTarget(wrongColor.ObjectID)}, 0, nil)
	wrongTypeCast := action.CastSpell(spell, []game.Target{game.PermanentTarget(wrongType.ObjectID)}, 0, nil)
	legal := engine.legalActions(g, game.Player1)
	if !containsAction(legal, validCast) {
		t.Fatalf("%s was not offered with a legal target and {1}{B} available", name)
	}
	if !containsAction(legal, alternateColorCast) {
		t.Fatalf("%s rejected its other listed target color", name)
	}
	if !containsAction(legal, alternateTypeCast) {
		t.Fatalf("%s rejected its other listed target type", name)
	}
	if containsAction(legal, wrongColorCast) {
		t.Fatalf("%s allowed a target outside its listed colors", name)
	}
	if containsAction(legal, wrongTypeCast) {
		t.Fatalf("%s allowed a permanent that is neither a creature nor a planeswalker", name)
	}

	initialLife := g.Players[game.Player1].Life
	if !engine.applyAction(g, game.Player1, validCast) {
		t.Fatalf("%s failed to cast for {1}{B}", name)
	}
	stacked, ok := g.Stack.Peek()
	if !ok || stacked.ManaSpentToCast != 2 || stacked.ManaSpentByColorToCast[color.Black] != 1 {
		t.Fatalf("%s payment = %+v, want {1}{B}", name, stacked)
	}
	if !g.Players[game.Player1].ManaPool.IsEmpty() {
		t.Fatalf("%s did not spend its full mana cost", name)
	}

	engine.resolveTopOfStack(g, &TurnLog{})
	if !g.Players[game.Player2].Graveyard.Contains(validTarget.CardInstanceID) {
		t.Fatalf("%s did not destroy its legal target", name)
	}
	if got, want := g.Players[game.Player1].Life, initialLife+1; got != want {
		t.Fatalf("%s caster life = %d, want %d", name, got, want)
	}
	if !g.Players[game.Player1].Graveyard.Contains(spell) {
		t.Fatalf("%s did not finish in its owner's graveyard", name)
	}
}

func colorGatedTestPermanent(g *game.Game, name string, typ types.Card, colors []color.Color) *game.Permanent {
	def := &game.CardDef{CardFace: game.CardFace{
		Name:   name,
		Types:  []types.Card{typ},
		Colors: colors,
	}}
	if typ == types.Planeswalker {
		def.CardFace.Loyalty = opt.Val(4)
	}
	return addCombatPermanent(g, game.Player2, def)
}
