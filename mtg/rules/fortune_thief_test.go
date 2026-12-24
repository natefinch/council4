package rules

import (
	"testing"

	"github.com/natefinch/council4/mtg/cards"
	"github.com/natefinch/council4/mtg/game"
	"github.com/natefinch/council4/mtg/game/color"
	"github.com/natefinch/council4/mtg/game/mana"
)

// Source review: the pinned Oracle corpus (SHA-256 6da9ced0e19bd384771ab8f14051cc45a8dc90302082b875fa6e039d2399a1b4) and current Scryfall card JSON fetched 2026-12-23 agree on Fortune Thief, Oracle ID 860add4f-8fe4-4441-b394-f3a48d610b90, printing b9700b3c-c309-4305-8761-3cf3ec902639: {4}{R}, Creature — Human Rogue, 0/1, “Damage that would reduce your life total to less than 1 reduces it to 1 instead. Morph {R}{R} (You may cast this card face down as a 2/2 creature for {3}. Turn it face up any time for its morph cost.)” Scryfall rulings at https://api.scryfall.com/cards/b9700b3c-c309-4305-8761-3cf3ec902639/rulings fetched 2026-12-23 returned five 2018-03-16 rulings: the floor applies only to damage, also covers unpreventable damage, preserves full damage/lifelink, and does not help below 1.
// The official Wizards rules page https://magic.wizards.com/en/rules was checked 2026-12-23 and linked the 2026-11-06 Comprehensive Rules at https://media.wizards.com/2026/downloads/MagicCompRules%2020261106.txt. The verified local copy is .cardwork/sources/CR-2026-11-06.txt (SHA-256 524f5195a1e5f54bb13c735edf399ac717a4458e2713f398d1a3e6877186b829). Read 119.2-4/6, 120.3a/f, 120.4b-d, 614.1/5-6, 615.12, 702.37a/c/e, 116.2b, and 708.2/4-8: morph casts the card face down for {3}, then allows a priority special action to reveal and pay {R}{R}; the life floor becomes active after it turns face up and changes damage's life-loss result, not damage itself.
func TestFortuneThiefMorphsAndKeepsItsControllerAtOneFromDamage(t *testing.T) {
	const oracleID = "860add4f-8fe4-4441-b394-f3a48d610b90"
	registry := cards.NewDefaultRegistry()
	def, err := registry.LookupOracleID(oracleID)
	if err != nil || def == nil || def.Name != "Fortune Thief" {
		t.Fatalf("exact Fortune Thief lookup = %v, %v", def, err)
	}
	engine := NewEngineWithPrograms(nil, registry.Programs())
	g := game.NewGame([game.NumPlayers]game.PlayerConfig{})
	setMainPhasePriority(g, game.Player1)
	cardID := addCardToHand(g, game.Player1, def)
	g.Players[game.Player1].ManaPool.Add(mana.C, 3)
	if !engine.applyAction(g, game.Player1, actionBuild.castFaceDown(cardID, game.FaceFront, game.FaceDownMorph)) {
		t.Fatal("Fortune Thief could not be cast face down for {3}")
	}
	if !g.Players[game.Player1].ManaPool.IsEmpty() {
		t.Fatalf("mana after face-down cast = %v, want empty", g.Players[game.Player1].ManaPool)
	}
	engine.resolveTopOfStack(g, &TurnLog{})
	thief, ok := findPermanentByCardID(g, cardID)
	if !ok || !thief.FaceDown || thief.FaceDownKind != game.FaceDownMorph {
		t.Fatalf("resolved Fortune Thief = %+v, want a face-down morph permanent", thief)
	}

	g.Players[game.Player1].ManaPool.Add(mana.R, 2)
	g.Turn.PriorityPlayer = game.Player1
	if !engine.applyAction(g, game.Player1, actionBuild.turnFaceUp(thief.ObjectID)) {
		t.Fatal("Fortune Thief could not be turned face up for {R}{R}")
	}
	if !g.Players[game.Player1].ManaPool.IsEmpty() || thief.FaceDown || permanentEffectiveName(g, thief) != "Fortune Thief" {
		t.Fatalf("after morph action mana/down/name = %v/%t/%q, want paid cost and face-up Fortune Thief",
			g.Players[game.Player1].ManaPool, thief.FaceDown, permanentEffectiveName(g, thief))
	}

	g.Players[game.Player1].Life = 2
	sourceID := addColoredSourceCard(g, game.Player2, color.Red)
	if dealt := dealPlayerDamage(g, sourceID, 0, game.Player2, game.Player1, 5, false); dealt != 5 {
		t.Fatalf("damage dealt = %d, want all 5", dealt)
	}
	if got := g.Players[game.Player1].Life; got != 1 {
		t.Fatalf("Fortune Thief's controller life after 5 damage from 2 = %d, want 1", got)
	}
}
