package rules

import (
	"testing"

	"github.com/natefinch/council4/mtg/game"
	"github.com/natefinch/council4/mtg/game/action"
	"github.com/natefinch/council4/mtg/game/color"
	"github.com/natefinch/council4/mtg/game/id"
)

// Source review: Scryfall card record https://api.scryfall.com/cards/e65356e6-0ead-49fd-b069-be1ea9b1c105,
// Oracle ID 4b9922b9-c5b5-467e-8a5b-1e45e862194d, printing e65356e6-0ead-49fd-b069-be1ea9b1c105:
// "White legendary creatures you control have 'bands with other legendary creatures.'" Scryfall
// rulings URL https://api.scryfall.com/cards/e65356e6-0ead-49fd-b069-be1ea9b1c105/rulings,
// retrieved 2026-12-26: empty list. Official Comprehensive Rules effective 2026-11-06,
// https://magic.wizards.com/en/rules, TXT
// https://media.wizards.com/2026/downloads/MagicCompRules%2020261106.txt (retained at
// .cardwork/MagicCompRules-20261106.txt, SHA256 524f5195a1e5f54bb13c735edf399ac717a4458e2713f398d1a3e6877186b829).
// Read CR 305.1-2, 604.1-2, 611.3, 613.1f/5-6, 508.1e, 702.22a-c/e/h/k/m and 510.1c-d:
// play the land from hand as a main-phase special action; its static layer-6 effect grants the
// keyword to controlled white legendary creatures while active. The holder can band with other
// attacking legendary creatures, the band is blocked as a group, and the active player divides
// a blocking creature's damage among the creatures it blocks.
func TestCathedralOfSerraGrantsBandsWithOther(t *testing.T) {
	t.Run("Cathedral of Serra", func(t *testing.T) {
		testLegendaryBandsWithOtherLand(t, "Cathedral of Serra", color.White, color.Blue, color.Red)
	})
}

// Source review: Scryfall card record https://api.scryfall.com/cards/314fd1d7-4bd8-4d95-b7c2-1aa6660ab88a,
// Oracle ID af147bb6-aa46-4fc9-af96-de3740c19fd5, printing 314fd1d7-4bd8-4d95-b7c2-1aa6660ab88a:
// "Red legendary creatures you control have 'bands with other legendary creatures.'" Scryfall
// rulings URL https://api.scryfall.com/cards/314fd1d7-4bd8-4d95-b7c2-1aa6660ab88a/rulings,
// retrieved 2026-12-26: empty list. Official Comprehensive Rules effective 2026-11-06,
// https://magic.wizards.com/en/rules, TXT
// https://media.wizards.com/2026/downloads/MagicCompRules%2020261106.txt (retained at
// .cardwork/MagicCompRules-20261106.txt, SHA256 524f5195a1e5f54bb13c735edf399ac717a4458e2713f398d1a3e6877186b829).
// Read CR 305.1-2, 604.1-2, 611.3, 613.1f/5-6, 508.1e, 702.22a-c/e/h/k/m and 510.1c-d:
// play the land from hand as a main-phase special action; its static layer-6 effect grants the
// keyword to controlled red legendary creatures while active. The holder can band with other
// attacking legendary creatures, the band is blocked as a group, and the active player divides
// a blocking creature's damage among the creatures it blocks.
func TestMountainStrongholdGrantsBandsWithOther(t *testing.T) {
	t.Run("Mountain Stronghold", func(t *testing.T) {
		testLegendaryBandsWithOtherLand(t, "Mountain Stronghold", color.Red, color.Green, color.Blue)
	})
}

// Source review: Scryfall card record https://api.scryfall.com/cards/32865e68-5842-4f17-b2ea-4ffa743b511f,
// Oracle ID bf29b215-d4f5-4641-97ef-b65d4c463e72, printing 32865e68-5842-4f17-b2ea-4ffa743b511f:
// "Green legendary creatures you control have 'bands with other legendary creatures.'" Scryfall
// rulings URL https://api.scryfall.com/cards/32865e68-5842-4f17-b2ea-4ffa743b511f/rulings,
// retrieved 2026-12-26: empty list. Official Comprehensive Rules effective 2026-11-06,
// https://magic.wizards.com/en/rules, TXT
// https://media.wizards.com/2026/downloads/MagicCompRules%2020261106.txt (retained at
// .cardwork/MagicCompRules-20261106.txt, SHA256 524f5195a1e5f54bb13c735edf399ac717a4458e2713f398d1a3e6877186b829).
// Read CR 305.1-2, 604.1-2, 611.3, 613.1f/5-6, 508.1e, 702.22a-c/e/h/k/m and 510.1c-d:
// play the land from hand as a main-phase special action; its static layer-6 effect grants the
// keyword to controlled green legendary creatures while active. The holder can band with other
// attacking legendary creatures, the band is blocked as a group, and the active player divides
// a blocking creature's damage among the creatures it blocks.
func TestAdventurersGuildhouseGrantsBandsWithOther(t *testing.T) {
	t.Run("Adventurers' Guildhouse", func(t *testing.T) {
		testLegendaryBandsWithOtherLand(t, "Adventurers' Guildhouse", color.Green, color.Black, color.Blue)
	})
}

// Source review: Scryfall card record https://api.scryfall.com/cards/9de534ff-fb48-4692-bd0f-dd237ca28502,
// Oracle ID d410027b-1c22-461e-939d-06a2c851352e, printing 9de534ff-fb48-4692-bd0f-dd237ca28502:
// "Black legendary creatures you control have 'bands with other legendary creatures.'" Scryfall
// rulings URL https://api.scryfall.com/cards/9de534ff-fb48-4692-bd0f-dd237ca28502/rulings,
// retrieved 2026-12-26: empty list. Official Comprehensive Rules effective 2026-11-06,
// https://magic.wizards.com/en/rules, TXT
// https://media.wizards.com/2026/downloads/MagicCompRules%2020261106.txt (retained at
// .cardwork/MagicCompRules-20261106.txt, SHA256 524f5195a1e5f54bb13c735edf399ac717a4458e2713f398d1a3e6877186b829).
// Read CR 305.1-2, 604.1-2, 611.3, 613.1f/5-6, 508.1e, 702.22a-c/e/h/k/m and 510.1c-d:
// play the land from hand as a main-phase special action; its static layer-6 effect grants the
// keyword to controlled black legendary creatures while active. The holder can band with other
// attacking legendary creatures, the band is blocked as a group, and the active player divides
// a blocking creature's damage among the creatures it blocks.
func TestUnholyCitadelGrantsBandsWithOther(t *testing.T) {
	t.Run("Unholy Citadel", func(t *testing.T) {
		testLegendaryBandsWithOtherLand(t, "Unholy Citadel", color.Black, color.Blue, color.Green)
	})
}

// Source review: pinned Oracle printing 66641d88-b3f0-4bcd-8d2d-29aa2de69e30,
// Oracle ID f71f01bc-caae-426b-a25a-bfbfeb9feb67: "Blue legendary creatures
// you control have \"bands with other legendary creatures.\" (Any legendary
// creatures can attack in a band as long as at least one has \"bands with other
// legendary creatures.\" Bands are blocked as a group. If at least two
// legendary creatures you control, one of which has \"bands with other
// legendary creatures,\" are blocking or being blocked by the same creature,
// you divide that creature's combat damage, not its controller, among any of
// the creatures it's being blocked by or is blocking.)" Scryfall rulings URL
// https://api.scryfall.com/cards/66641d88-b3f0-4bcd-8d2d-29aa2de69e30/rulings,
// retrieved 2026-12-26: empty list. Official Comprehensive Rules effective
// 2026-11-06, https://magic.wizards.com/en/rules, TXT
// https://media.wizards.com/2026/downloads/MagicCompRules%2020261106.txt
// (retained at .cardwork/MagicCompRules-20261106.txt, SHA256
// 524f5195a1e5f54bb13c735edf399ac717a4458e2713f398d1a3e6877186b829).
// Read CR 305.1 (land special action), 604.1-2 and 611.3a-b (static effect
// applies while the land is on the battlefield to matching creatures),
// 613.1f (ability-grant layer), 508.1e and 702.22a-c/h/k (forming a band,
// group blocking and damage assignment), and 510.1c-d (ordinary damage
// assignment). The scenario plays the land and exercises its grant in combat.
func TestSeafarersQuayGrantsBandsWithOther(t *testing.T) {
	t.Run("Seafarer's Quay", func(t *testing.T) {
		testLegendaryBandsWithOtherLand(t, "Seafarer's Quay", color.Blue, color.Red, color.Green)
	})
}

func testLegendaryBandsWithOtherLand(t *testing.T, landName string, grantColor, otherColor, outsideColor color.Color) {
	t.Helper()
	g := game.NewGame([game.NumPlayers]game.PlayerConfig{})
	g.Turn.ActivePlayer, g.Turn.PriorityPlayer = game.Player1, game.Player1
	g.Turn.Phase, g.Turn.Step = game.PhasePrecombatMain, game.StepNone
	landID := addCardToHand(g, game.Player1, registryCardDef(t, landName))
	engine := NewEngine(nil)
	if !engine.applyAction(g, game.Player1, action.PlayLand(landID)) {
		t.Fatalf("Engine rejected playing %s from hand in the precombat main phase", landName)
	}
	if g.Players[game.Player1].Hand.Contains(landID) {
		t.Fatalf("%s remained in hand after being played", landName)
	}

	holder := bwoCreature(g, game.Player1, bwoFace{
		name: "Grant-color Legend", colors: []color.Color{grantColor}, legendary: true, power: 2, toughness: 4,
	})
	bandmate := bwoCreature(g, game.Player1, bwoFace{
		name: "Other-color Legend", colors: []color.Color{otherColor}, legendary: true, power: 2, toughness: 4,
	})
	wrongColor := bwoCreature(g, game.Player1, bwoFace{
		name: "Unmatched-color Legend", colors: []color.Color{outsideColor}, legendary: true, power: 2, toughness: 4,
	})
	notLegendary := bwoCreature(g, game.Player1, bwoFace{
		name: "Grant-color Nonlegend", colors: []color.Color{grantColor}, power: 2, toughness: 4,
	})
	if !hasKeyword(g, holder, game.BandsWithOther) {
		t.Fatalf("%s did not grant bands with other to its matching legendary creature", landName)
	}
	for _, permanent := range []*game.Permanent{bandmate, wrongColor, notLegendary} {
		if hasKeyword(g, permanent, game.BandsWithOther) {
			t.Fatalf("%s incorrectly granted bands with other to %v", landName, permanent.CardInstanceID)
		}
	}

	g.Turn.Phase, g.Turn.Step = game.PhaseCombat, game.StepDeclareAttackers
	g.Combat = &game.CombatState{}
	blocker := bandingTestCreature(g, game.Player2, 3, 3)
	attacker := &bandingDivisionAgent{answer: func(request game.ChoiceRequest) []int {
		return divisionSelection(request, map[id.ID]int{holder.CardInstanceID: 3})
	}}
	defender := &bandBlockingAgent{blocks: []game.BlockDeclaration{{
		Blocker: blocker.ObjectID, Blocking: bandmate.ObjectID,
	}}}
	policies := simPassPolicies()
	policies[game.Player1], policies[game.Player2] = attacker, defender
	after, ok := engine.Simulator().ResolveCombatWithAttackers(g, game.Player1, bandAttack(holder, bandmate), policies)
	if !ok {
		t.Fatalf("%s scenario's legal attacking band was rejected", landName)
	}

	becameBlocked := blockEvents(after.Events, game.EventAttackerBecameBlocked)
	for _, member := range []*game.Permanent{holder, bandmate} {
		if _, found := becameBlocked[[2]id.ID{blocker.ObjectID, member.ObjectID}]; !found {
			t.Fatalf("blocker did not block the entire band; missing blocked event for %v", member.CardInstanceID)
		}
	}
	if len(attacker.requests) != 1 {
		t.Fatalf("active-player choices = %d, want one division of blocker damage", len(attacker.requests))
	}
	division := attacker.requests[0]
	if division.Kind != game.ChoiceCombatDamageDivision || division.Player != game.Player1 ||
		division.CombatBlocker != blocker.ObjectID {
		t.Fatalf("damage division request = %+v, want the active player dividing the blocker’s damage", division)
	}
	if got := markedDamage(t, after, holder); got != 3 {
		t.Fatalf("holder marked damage = %d, want active player's assigned 3", got)
	}
	if got := markedDamage(t, after, bandmate); got != 0 {
		t.Fatalf("bandmate marked damage = %d, want 0", got)
	}
}
