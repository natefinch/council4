package rules

import (
	"testing"

	"github.com/natefinch/council4/mtg/cards"
	"github.com/natefinch/council4/mtg/game"
	"github.com/natefinch/council4/mtg/game/action"
	"github.com/natefinch/council4/mtg/game/mana"
)

// Source review: Star Whale, Oracle ID 3e84d719-bb76-43a4-b61a-fee30c3aac68,
// printing revision 82dca4c3-efd6-4b6b-ac49-5a916135a592 (Doctor Who #55);
// pinned Oracle corpus 6da9ced0e19bd384771ab8f14051cc45a8dc90302082b875fa6e039d2399a1b4.
// Current Scryfall card and rulings records were retrieved 2026-12-26 from
// https://api.scryfall.com/cards/82dca4c3-efd6-4b6b-ac49-5a916135a592 and
// https://api.scryfall.com/cards/82dca4c3-efd6-4b6b-ac49-5a916135a592/rulings
// (both HTTP 200). The current Oracle text matches the pin: an 8/8 blue Alien
// Whale with flying, vigilance, other creatures you control having ward {2},
// and Suspend 6—{1}{U} with haste on a creature cast this way.
// The rulings response contained 13 WotC rulings dated 2024-02-02. They confirm
// Suspend's three abilities, face-up no-stack suspension, the last-counter
// optional free cast, and haste for a creature cast by Suspend.
// The official WotC rules page https://magic.wizards.com/en/rules links the
// Comprehensive Rules TXT effective 2026-11-06:
// https://media.wizards.com/2026/downloads/MagicCompRules%2020261106.txt
// (SHA-256 524f5195a1e5f54bb13c735edf399ac717a4458e2713f398d1a3e6877186b829).
// Read 113.10, 116.2f, 302.6, 601.2b/f-h, 611.1, 611.3a-c, 613.1f, 613.6,
// 702.9a-b, 702.10a-b, 702.20a-b, 702.21a-b, and 702.62a-d. These require
// Suspend to be a no-stack special action available only when the card could
// begin to be cast, paying {1}{U} for six time counters, removing one at each
// upkeep, and optionally casting for free when the last is removed (with haste).
// The grant is a live static continuous effect in layer 6, applying ward only
// to other creatures controlled by Star Whale's controller while Star Whale is
// on the battlefield.
// Ward triggers when an opponent targets a warded permanent and counters the
// spell unless that opponent pays {2}; flying and vigilance retain their usual
// combat effects.
func TestStarWhaleNormalCastGrantsOtherCreaturesWard(t *testing.T) {
	registry := cards.NewDefaultRegistry()
	whaleDef, err := registry.LookupOracleID("3e84d719-bb76-43a4-b61a-fee30c3aac68")
	if err != nil || whaleDef == nil || whaleDef.Name != "Star Whale" {
		t.Fatalf("exact Star Whale registry lookup = %v, %v", whaleDef, err)
	}

	engine := NewEngineWithPrograms(nil, registry.Programs())
	g := game.NewGame([game.NumPlayers]game.PlayerConfig{})
	whaleCard := addCardToHand(g, game.Player1, whaleDef)
	setMainPhasePriority(g, game.Player1)
	g.Players[game.Player1].ManaPool.Add(mana.C, 6)
	g.Players[game.Player1].ManaPool.Add(mana.U, 2)
	if !engine.applyAction(g, game.Player1, action.CastSpell(whaleCard, nil, 0, nil)) {
		t.Fatal("Star Whale could not be cast for {6}{U}{U}")
	}
	spell, ok := g.Stack.Peek()
	if !ok || spell.SourceID != whaleCard || spell.ManaSpentToCast != 8 ||
		g.Players[game.Player1].ManaPool.Total() != 0 {
		t.Fatalf("Star Whale cast = %+v; remaining mana %d, want eight spent and none remaining",
			spell, g.Players[game.Player1].ManaPool.Total())
	}
	engine.resolveTopOfStack(g, &TurnLog{})
	whale := permanentForCard(g, whaleCard)
	if whale == nil {
		t.Fatal("resolved Star Whale did not become a permanent")
	}
	if got := effectivePower(g, whale); got != 8 {
		t.Fatalf("Star Whale power = %d, want 8", got)
	}
	if got, ok := effectiveToughness(g, whale); !ok || got != 8 {
		t.Fatalf("Star Whale toughness = %d (available=%t), want 8", got, ok)
	}
	for _, keyword := range []game.Keyword{game.Flying, game.Vigilance} {
		if !hasKeyword(g, whale, keyword) {
			t.Errorf("Star Whale lacks %v", keyword)
		}
	}

	beneficiary := addVanillaCreature(g, game.Player1)
	opponentCreature := addVanillaCreature(g, game.Player2)
	if !hasKeyword(g, beneficiary, game.Ward) {
		t.Fatal("another creature controlled by Star Whale's controller lacks ward")
	}
	if hasKeyword(g, whale, game.Ward) {
		t.Fatal("Star Whale gained ward from its own 'other creatures' ability")
	}
	if hasKeyword(g, opponentCreature, game.Ward) {
		t.Fatal("an opponent's creature gained ward")
	}

	spellCard := addCardToHand(g, game.Player2, targetCreatureInstant())
	g.Players[game.Player2].ManaPool.Add(mana.C, 2)
	g.Turn.PriorityPlayer = game.Player2
	if !engine.applyAction(g, game.Player2, action.CastSpell(
		spellCard, []game.Target{game.PermanentTarget(beneficiary.ObjectID)}, 0, nil,
	)) {
		t.Fatal("opponent could not cast a spell targeting the warded creature")
	}
	if !engine.putTriggeredAbilitiesOnStack(g) {
		t.Fatal("ward did not trigger when the opponent targeted the other creature")
	}
	engine.resolveTopOfStack(g, &TurnLog{})
	if g.Players[game.Player2].ManaPool.Total() != 0 || g.Stack.Size() != 1 ||
		g.Players[game.Player2].Graveyard.Contains(spellCard) {
		t.Fatal("paying Star Whale's ward {2} did not use two mana and leave the targeted spell on the stack")
	}
}

func TestStarWhaleSuspendCastGrantsHaste(t *testing.T) {
	g, engine, cardID, _ := suspendFamilyCast(
		t,
		"Star Whale",
		"3e84d719-bb76-43a4-b61a-fee30c3aac68",
		6,
		[]mana.Color{mana.C, mana.U},
		nil,
	)
	engine.resolveTopOfStack(g, &TurnLog{})
	whale := suspendFamilyPermanent(t, g, cardID)
	if !canAttackWith(g, whale, game.Player1) {
		t.Fatal("Star Whale cast from Suspend lacks haste")
	}
}
