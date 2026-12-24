package rules

import (
	"testing"

	"github.com/natefinch/council4/mtg/cards/authored"
	"github.com/natefinch/council4/mtg/game"
	"github.com/natefinch/council4/mtg/game/action"
	"github.com/natefinch/council4/mtg/game/color"
	"github.com/natefinch/council4/mtg/game/cost"
	"github.com/natefinch/council4/mtg/game/id"
	"github.com/natefinch/council4/mtg/game/types"
	"github.com/natefinch/council4/opt"
)

// Source review: pinned oracle-cards.json SHA-256 6da9ced0e19bd384771ab8f14051cc45a8dc90302082b875fa6e039d2399a1b4;
// Nourishing Shoal Oracle ID 2aa0e0e5-cb6d-4518-8eff-d29f935486e0, printing
// revision 9472cd09-0b0a-49c9-ab10-ec5b73ddb74b. Current Scryfall text
// retrieved 2026-12-23: "You may exile a green card with mana value X from your
// hand rather than pay this spell's mana cost. You gain X life." Rulings URI
// https://api.scryfall.com/cards/9472cd09-0b0a-49c9-ab10-ec5b73ddb74b/rulings
// returned two WotC rulings: X in a card's hand mana cost is 0, and the chosen
// X remains in a spell's mana value when cast for an alternative cost. Official
// Wizards CR effective 2026-11-06, https://media.wizards.com/2026/downloads/MagicCompRules%2020261106.txt
// (SHA-256 524f5195a1e5f54bb13c735edf399ac717a4458e2713f398d1a3e6877186b829):
// read 107.3a, 118.9a/c/d, 202.3e, 601.2b/f/h, and 119.3. Announce X, exile
// one green card in hand whose mana value equals X instead of paying {X}{G}{G},
// then gain X life.
func TestNourishingShoalScenario(t *testing.T) {
	g := game.NewGame([game.NumPlayers]game.PlayerConfig{})
	engine := NewEngine(nil)
	beforeLife := g.Players[game.Player1].Life
	spell := addCardToHand(g, game.Player1, authored.NourishingShoal.New())
	pitch := addShoalPitchCard(g, game.Player1, color.Green, cost.G)
	setMainPhasePriority(g, game.Player1)

	castShoalWithExactPitch(t, g, engine, spell, pitch, nil)
	engine.resolveTopOfStack(g, &TurnLog{})

	if got := g.Players[game.Player1].Life; got != beforeLife+2 {
		t.Fatalf("Nourishing Shoal life = %d, want %d", got, beforeLife+2)
	}
	if !g.Players[game.Player1].Graveyard.Contains(spell) {
		t.Fatal("resolved Nourishing Shoal did not go to its owner's graveyard")
	}
}

// Source review: pinned oracle-cards.json SHA-256 6da9ced0e19bd384771ab8f14051cc45a8dc90302082b875fa6e039d2399a1b4;
// Sickening Shoal Oracle ID 2da8e9d6-e8a8-46a5-a478-3e81098d2a08, printing
// revision d92f4129-19fc-4ee9-9e3d-77fcf1563e4b. Current Scryfall text
// retrieved 2026-12-23: "You may exile a black card with mana value X from your
// hand rather than pay this spell's mana cost. Target creature gets -X/-X
// until end of turn." Rulings URI
// https://api.scryfall.com/cards/d92f4129-19fc-4ee9-9e3d-77fcf1563e4b/rulings
// returned no rulings. Official Wizards CR effective 2026-11-06,
// https://media.wizards.com/2026/downloads/MagicCompRules%2020261106.txt
// (SHA-256 524f5195a1e5f54bb13c735edf399ac717a4458e2713f398d1a3e6877186b829):
// read 107.3a, 118.9a/c/d, 202.3e, 601.2b/c/f/h, 608.2b/c, 611.2a, and
// 613.4c. Announce X and target a creature; exile one black hand card with
// mana value X instead of paying {X}{B}{B}, then apply -X/-X until end of turn.
func TestSickeningShoalScenario(t *testing.T) {
	g := game.NewGame([game.NumPlayers]game.PlayerConfig{})
	engine := NewEngine(nil)
	target := addCombatPermanent(g, game.Player2, vanillaCreature("Sickening target", 3, 3))
	spell := addCardToHand(g, game.Player1, authored.SickeningShoal.New())
	pitch := addShoalPitchCard(g, game.Player1, color.Black, cost.B)
	setMainPhasePriority(g, game.Player1)

	castShoalWithExactPitch(t, g, engine, spell, pitch, []game.Target{
		game.PermanentTarget(target.ObjectID),
	})
	engine.resolveTopOfStack(g, &TurnLog{})

	if got := effectivePower(g, target); got != 1 {
		t.Fatalf("Sickening Shoal target power = %d, want 1 after -2/-2", got)
	}
	if got, ok := effectiveToughness(g, target); !ok || got != 1 {
		t.Fatalf("Sickening Shoal target toughness = %d ok=%v, want 1 true after -2/-2", got, ok)
	}
	if !g.Players[game.Player1].Graveyard.Contains(spell) {
		t.Fatal("resolved Sickening Shoal did not go to its owner's graveyard")
	}
}

// Source review: pinned oracle-cards.json SHA-256 6da9ced0e19bd384771ab8f14051cc45a8dc90302082b875fa6e039d2399a1b4;
// Blazing Shoal Oracle ID ccba143d-ed9b-4044-bdad-f010a0e38e47, printing
// revision 8b915daa-d239-4460-bd6b-e1327fdf7f51. Current Scryfall text
// retrieved 2026-12-23: "You may exile a red card with mana value X from your
// hand rather than pay this spell's mana cost. Target creature gets +X/+0
// until end of turn." Rulings URI
// https://api.scryfall.com/cards/8b915daa-d239-4460-bd6b-e1327fdf7f51/rulings
// returned no rulings. Official Wizards CR effective 2026-11-06,
// https://media.wizards.com/2026/downloads/MagicCompRules%2020261106.txt
// (SHA-256 524f5195a1e5f54bb13c735edf399ac717a4458e2713f398d1a3e6877186b829):
// read 107.3a, 118.9a/c/d, 202.3e, 601.2b/c/f/h, 608.2b/c, 611.2a, and
// 613.4c. Announce X and target a creature; exile one red hand card with mana
// value X instead of paying {X}{R}{R}, then apply +X/+0 until end of turn.
func TestBlazingShoalScenario(t *testing.T) {
	g := game.NewGame([game.NumPlayers]game.PlayerConfig{})
	engine := NewEngine(nil)
	target := addCombatPermanent(g, game.Player2, vanillaCreature("Blazing target", 3, 3))
	spell := addCardToHand(g, game.Player1, authored.BlazingShoal.New())
	pitch := addShoalPitchCard(g, game.Player1, color.Red, cost.R)
	setMainPhasePriority(g, game.Player1)

	castShoalWithExactPitch(t, g, engine, spell, pitch, []game.Target{
		game.PermanentTarget(target.ObjectID),
	})
	engine.resolveTopOfStack(g, &TurnLog{})

	if got := effectivePower(g, target); got != 5 {
		t.Fatalf("Blazing Shoal target power = %d, want 5 after +2/+0", got)
	}
	if got, ok := effectiveToughness(g, target); !ok || got != 3 {
		t.Fatalf("Blazing Shoal target toughness = %d ok=%v, want 3 true", got, ok)
	}
	if !g.Players[game.Player1].Graveyard.Contains(spell) {
		t.Fatal("resolved Blazing Shoal did not go to its owner's graveyard")
	}
}

func addShoalPitchCard(g *game.Game, player game.PlayerID, cardColor color.Color, symbol cost.Symbol) id.ID {
	return addCardToHand(g, player, &game.CardDef{CardFace: game.CardFace{
		Name:     "Exact Shoal pitch",
		ManaCost: opt.Val(cost.Mana{cost.O(1), symbol}),
		Types:    []types.Card{types.Instant},
		Colors:   []color.Color{cardColor},
	}})
}

func castShoalWithExactPitch(t *testing.T, g *game.Game, engine *Engine, spell, pitch id.ID, targets []game.Target) {
	t.Helper()
	agents := [game.NumPlayers]PlayerAgent{
		game.Player1: &choiceOnlyAgent{choices: [][]int{{1}}},
	}
	act := action.CastSpell(spell, targets, 2, nil)
	if !engine.applyActionWithChoices(g, game.Player1, act, agents, &TurnLog{}) {
		t.Fatal("Shoal did not cast using its exact-mana-value pitch alternative")
	}
	obj, ok := g.Stack.Peek()
	if !ok || obj.XValue != 2 || obj.AlternativeCost != 1 || obj.ManaSpentToCast != 0 {
		t.Fatalf("Shoal stack object = %+v, want X=2, pitch alternative and no mana spent", obj)
	}
	if !g.Players[game.Player1].Exile.Contains(pitch) {
		t.Fatal("Shoal did not exile its matching card from the caster's hand")
	}
}
