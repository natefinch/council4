package rules

import (
	"testing"

	"github.com/natefinch/council4/mtg/cards/authored"
)

// Source review: Rapid Rescue, Oracle ID de1ad369-5aa3-4c54-8fb1-30b7f1d4d542,
// pinned Oracle corpus SHA-256 6da9ced0e19bd384771ab8f14051cc45a8dc90302082b875fa6e039d2399a1b4,
// printing/revision d739e636-681e-4423-84e3-91efd02b2c94; Scryfall record
// https://api.scryfall.com/cards/d739e636-681e-4423-84e3-91efd02b2c94, retrieved
// 2026-12-27, confirms the same text. Its rulings URL
// https://api.scryfall.com/cards/d739e636-681e-4423-84e3-91efd02b2c94/rulings
// returned an empty data list on 2026-12-27. Official Comprehensive Rules,
// effective November 6, 2026:
// https://media.wizards.com/2026/downloads/MagicCompRules%2020261106.txt.
// Read 601.2f-i (pay {G} when casting), 110.4a (permanent-card types), 701.17a-c
// (mill from the top, mill as many as possible, and find publicly moved milled
// cards), 608.2c-d (follow effect order and make resolution choices), 119.3
// (+2 life), and 121.5 (putting a card into hand is not drawing).
func TestAuthoredRapidRescueScenario(t *testing.T) {
	t.Run("Rapid Rescue", func(t *testing.T) {
		runMillRecoverPermanentAndGainLife(t, "Rapid Rescue", authored.RapidRescue.Programs, authored.RapidRescue.New())
	})
}
