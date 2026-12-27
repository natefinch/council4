package rules

import "testing"

// Source review: pinned Oracle corpus SHA-256
// 6da9ced0e19bd384771ab8f14051cc45a8dc90302082b875fa6e039d2399a1b4.
// Molting Skin (Oracle ID 8262dbb3-7abb-4de8-9a1d-edee71906a10; printing
// f0797186-01ae-4de0-b188-7fc3079b2800) is a green {2}{G} Enchantment with
// Oracle text “Return this enchantment to its owner's hand: Regenerate target
// creature.” Its printing-specific Scryfall rulings URI
// https://api.scryfall.com/cards/f0797186-01ae-4de0-b188-7fc3079b2800/rulings
// returned an empty data list.
// Read the official Comprehensive Rules effective November 6, 2026, linked at
// https://magic.wizards.com/en/rules:
// https://media.wizards.com/2026/downloads/MagicCompRules%2020261106.txt
// (SHA-256 524f5195a1e5f54bb13c735edf399ac717a4458e2713f398d1a3e6877186b829).
// Rule 109.2 interprets the enchantment reference as a battlefield permanent;
// 602.2a-b and 601.2c,h sequence activation, target choice, and payment of this
// source's return cost. Rule 400.7 makes the returned source a new object,
// while 113.7a keeps its activated ability independent. Rule 608.2b rechecks
// the target and 701.19a creates the regeneration replacement effect for the
// turn.
func TestMoltingSkinReturnsItselfAndRegenerates(t *testing.T) {
	t.Run("Molting Skin", func(t *testing.T) {
		runRegisteredSelfReturnRegenerationScenario(t, "8262dbb3-7abb-4de8-9a1d-edee71906a10", "Molting Skin")
	})
}
