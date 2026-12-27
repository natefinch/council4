//go:build card_support_gap_probe

package rules

import (
	"testing"

	"github.com/natefinch/council4/mtg/game"
	"github.com/natefinch/council4/mtg/game/id"
)

func TestWarbreakTrumpeterMorphXFaceUpTriggerProbe(t *testing.T) {
	// Source review: pinned Oracle corpus SHA-256
	// 6da9ced0e19bd384771ab8f14051cc45a8dc90302082b875fa6e039d2399a1b4,
	// Oracle ID 40e5c7fe-4d7a-41c0-8b90-ea0b46a01c9d, printing
	// fc942957-1067-428c-8ee1-01f9e260efe1. Oracle text: “Morph
	// {X}{X}{R} (You may cast this card face down as a 2/2 creature for
	// {3}. Turn it face up any time for its morph cost.) / When this
	// creature is turned face up, create X 1/1 red Goblin creature
	// tokens.” Scryfall rulings URL
	// https://api.scryfall.com/cards/fc942957-1067-428c-8ee1-01f9e260efe1/rulings
	// retrieved 2026-12-26 returned two WotC rulings dated 2004-10-04:
	// the trigger happens when Morph or another effect turns it face up, not
	// on reveal or leaving; its X equals X paid in the Morph ability. Official
	// Wizards Comprehensive Rules effective November 6, 2026,
	// https://media.wizards.com/2026/downloads/MagicCompRules%2020261106.txt,
	// read 603.2c, 603.3d, 702.37e-f and 708.8. CR 702.37f requires X paid
	// to turn this permanent face up to be available to its other abilities.
	//
	// This retained #4478 probe supplies event-time X to isolate the trigger
	// handoff; TestMorphTurnFaceUpX exercises the paid special action.
	const x = 2
	source := id.ID(1)
	trigger := &pendingTriggeredAbility{
		sourceID: source,
		hasEvent: true,
		event: game.Event{
			Kind:        game.EventPermanentTurnedFaceUp,
			PermanentID: source,
			XValue:      x,
		},
	}

	if got := triggeredAbilityXValue(trigger); got != x {
		t.Fatalf("Warbreak Trumpeter face-up trigger X = %d, want paid Morph X %d", got, x)
	}
	trigger.sourceID++
	if got := triggeredAbilityXValue(trigger); got != 0 {
		t.Fatalf("another permanent's trigger inherited X = %d, want 0", got)
	}
}
