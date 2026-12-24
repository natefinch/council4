package rules

import (
	"testing"

	"github.com/natefinch/council4/mtg/cards"
	"github.com/natefinch/council4/mtg/game"
	"github.com/natefinch/council4/mtg/game/action"
	"github.com/natefinch/council4/mtg/game/color"
	"github.com/natefinch/council4/mtg/game/mana"
)

// Source review: the pinned Oracle corpus (SHA-256 6da9ced0e19bd384771ab8f14051cc45a8dc90302082b875fa6e039d2399a1b4) and current Scryfall card JSON fetched 2026-12-23 agree on Ali from Cairo, Oracle ID 6517edb3-30e2-40ba-b6e4-4554b4bbb342, printing 2719516a-7a47-413e-b1a3-15543d229e08: {2}{R}{R}, Creature — Human, 0/1, “Damage that would reduce your life total to less than 1 reduces it to 1 instead.” Scryfall rulings at https://api.scryfall.com/cards/2719516a-7a47-413e-b1a3-15543d229e08/rulings fetched 2026-12-23 returned three 2004-10-04 rulings: the ability applies to damage-caused life loss only; it does not prevent damage, so full damage and damage triggers remain; and it continues to apply during simultaneous lethal damage until Ali leaves the battlefield.
// The official Wizards rules page https://magic.wizards.com/en/rules was checked 2026-12-23 and linked the 2026-11-06 Comprehensive Rules at https://media.wizards.com/2026/downloads/MagicCompRules%2020261106.txt. The verified local copy is .cardwork/sources/CR-2026-11-06.txt (SHA-256 524f5195a1e5f54bb13c735edf399ac717a4458e2713f398d1a3e6877186b829). Read 119.2-4/6, 120.3a/f, 120.4b-d, 614.1/5-6, and 615.12: damage's life-loss result is replaced after the damage is dealt, so this floor neither prevents damage nor alters non-damage life loss and only protects a player who was above zero.
func TestAliFromCairoKeepsItsControllerAtOneFromDamage(t *testing.T) {
	const oracleID = "6517edb3-30e2-40ba-b6e4-4554b4bbb342"
	registry := cards.NewDefaultRegistry()
	def, err := registry.LookupOracleID(oracleID)
	if err != nil || def == nil || def.Name != "Ali from Cairo" {
		t.Fatalf("exact Ali from Cairo lookup = %v, %v", def, err)
	}
	engine := NewEngineWithPrograms(nil, registry.Programs())
	g := game.NewGame([game.NumPlayers]game.PlayerConfig{})
	setMainPhasePriority(g, game.Player1)
	g.Players[game.Player1].Life = 2

	cardID := addCardToHand(g, game.Player1, def)
	g.Players[game.Player1].ManaPool.Add(mana.C, 2)
	g.Players[game.Player1].ManaPool.Add(mana.R, 2)
	if !engine.applyAction(g, game.Player1, action.CastSpell(cardID, nil, 0, nil)) {
		t.Fatal("Ali from Cairo could not be cast for {2}{R}{R}")
	}
	if !g.Players[game.Player1].ManaPool.IsEmpty() {
		t.Fatalf("mana after casting Ali = %v, want empty", g.Players[game.Player1].ManaPool)
	}
	engine.resolveTopOfStack(g, &TurnLog{})
	if _, ok := findPermanentByCardID(g, cardID); !ok {
		t.Fatal("Ali from Cairo did not resolve onto the battlefield")
	}

	sourceID := addColoredSourceCard(g, game.Player2, color.Red)
	if dealt := dealPlayerDamage(g, sourceID, 0, game.Player2, game.Player1, 5, false); dealt != 5 {
		t.Fatalf("damage dealt = %d, want all 5", dealt)
	}
	if got := g.Players[game.Player1].Life; got != 1 {
		t.Fatalf("Ali's controller life after 5 damage from 2 = %d, want 1", got)
	}
}
