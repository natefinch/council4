package rules

import (
	"testing"

	"github.com/natefinch/council4/mtg/cards"
	"github.com/natefinch/council4/mtg/game"
	"github.com/natefinch/council4/mtg/game/action"
	"github.com/natefinch/council4/mtg/game/mana"
	"github.com/natefinch/council4/mtg/game/types"
)

// Source review: Champion Lancer, Oracle ID
// 2681bfb5-127b-4046-85ac-72be584999cb, printing
// ed5dc388-bf84-46cd-a05e-1fe5fe2a666c. The pinned Oracle corpus (SHA-256
// 6da9ced0e19bd384771ab8f14051cc45a8dc90302082b875fa6e039d2399a1b4) and the
// current Scryfall card endpoint
// https://api.scryfall.com/cards/ed5dc388-bf84-46cd-a05e-1fe5fe2a666c were
// checked 2026-12-27. Oracle text: "Prevent all damage that would be dealt to
// this creature by creatures." The printing's rulings endpoint
// https://api.scryfall.com/cards/ed5dc388-bf84-46cd-a05e-1fe5fe2a666c/rulings
// returned no rulings. The current official Wizards Comprehensive Rules,
// effective November 6, 2026, are linked from https://magic.wizards.com/en/rules
// and verified at https://media.wizards.com/2026/downloads/MagicCompRules%2020261106.txt
// (local copy .cardwork/MagicCompRules-20261106.txt; SHA-256
// 524f5195a1e5f54bb13c735edf399ac717a4458e2713f398d1a3e6877186b829).
// Read 120.1, 120.2b, 120.4b, 609.7c, 615.1, 615.1a, 615.2, 615.4, 615.6,
// 615.12, 616.1, and 616.1e-f: the source's creature type restricts which
// damage events match, while an always-present prevention effect applies as
// each qualifying event would happen; it prevents the damage rather than
// changing the source, and it does not prevent events from noncreature sources.

// Source review: Uncle Istvan, Oracle ID
// 44e855a4-95f9-4515-a868-a8ad7a2db751, printing
// 9bf85d06-9efe-488d-9af0-fb945b346524. The pinned Oracle corpus (SHA-256
// 6da9ced0e19bd384771ab8f14051cc45a8dc90302082b875fa6e039d2399a1b4) and the
// current Scryfall card endpoint
// https://api.scryfall.com/cards/9bf85d06-9efe-488d-9af0-fb945b346524 were
// checked 2026-12-27. Oracle text: "Prevent all damage that would be dealt to
// this creature by creatures." Its rulings endpoint
// https://api.scryfall.com/cards/9bf85d06-9efe-488d-9af0-fb945b346524/rulings
// returned the 2004-10-04 ruling: "Works even on damage from activated
// abilities of creatures such as Prodigal Sorcerer." The current official
// Wizards Comprehensive Rules, effective November 6, 2026, are linked from
// https://magic.wizards.com/en/rules and verified at
// https://media.wizards.com/2026/downloads/MagicCompRules%2020261106.txt
// (local copy .cardwork/MagicCompRules-20261106.txt; SHA-256
// 524f5195a1e5f54bb13c735edf399ac717a4458e2713f398d1a3e6877186b829).
// Read 120.1, 120.2b, 120.4b, 609.7c, 615.1, 615.1a, 615.2, 615.4, 615.6,
// 615.12, 616.1, and 616.1e-f: creature-source damage is prevented whether
// combat or noncombat, including damage dealt by a creature's ability; other
// source types are unaffected, and multiple applicable effects follow the
// affected permanent's controller choice.
func TestCreatureSourceDamagePrevention(t *testing.T) {
	tests := []struct {
		name             string
		oracleID         string
		genericMana      int
		coloredMana      mana.Color
		coloredManaCount int
	}{
		{
			name:             "Champion Lancer",
			oracleID:         "2681bfb5-127b-4046-85ac-72be584999cb",
			genericMana:      4,
			coloredMana:      mana.W,
			coloredManaCount: 2,
		},
		{
			name:             "Uncle Istvan",
			oracleID:         "44e855a4-95f9-4515-a868-a8ad7a2db751",
			genericMana:      1,
			coloredMana:      mana.B,
			coloredManaCount: 3,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			registry := cards.NewDefaultRegistry()
			def, err := registry.LookupOracleID(tt.oracleID)
			if err != nil {
				t.Fatal(err)
			}
			if def.Name != tt.name {
				t.Fatalf("Oracle ID lookup returned %q, want %q", def.Name, tt.name)
			}

			g := game.NewGame([game.NumPlayers]game.PlayerConfig{})
			cardID := addCardToHand(g, game.Player1, def)
			setMainPhasePriority(g, game.Player1)
			g.Players[game.Player1].ManaPool.Add(mana.C, tt.genericMana)
			g.Players[game.Player1].ManaPool.Add(tt.coloredMana, tt.coloredManaCount)
			engine := NewEngineWithPrograms(nil, registry.Programs())
			if !engine.applyAction(g, game.Player1, action.CastSpell(cardID, nil, 0, nil)) {
				t.Fatalf("%s could not be cast for its printed mana cost", tt.name)
			}
			if got := g.Players[game.Player1].ManaPool.Total(); got != 0 {
				t.Fatalf("mana remaining after casting %s = %d, want 0", tt.name, got)
			}
			engine.resolveTopOfStack(g, &TurnLog{})

			var protected *game.Permanent
			for _, permanent := range g.Battlefield {
				if permanent.CardInstanceID == cardID {
					protected = permanent
					break
				}
			}
			if protected == nil {
				t.Fatalf("%s did not resolve onto the battlefield", tt.name)
			}

			creatureSource := addCombatCreaturePermanentWithPower(g, game.Player2, 2)
			if dealt := dealPermanentDamage(
				g, creatureSource.CardInstanceID, creatureSource.ObjectID,
				game.Player2, protected, 2, false,
			); dealt != 0 {
				t.Fatalf("noncombat damage from a creature = %d, want 0", dealt)
			}
			if protected.MarkedDamage != 0 {
				t.Fatalf("damage marked on %s after creature-source damage = %d, want 0", tt.name, protected.MarkedDamage)
			}

			artifactSource := addCombatPermanent(g, game.Player2, &game.CardDef{CardFace: game.CardFace{
				Name:  "Noncreature Damage Source",
				Types: []types.Card{types.Artifact},
			}})
			if dealt := dealPermanentDamage(
				g, artifactSource.CardInstanceID, artifactSource.ObjectID,
				game.Player2, protected, 2, false,
			); dealt != 2 {
				t.Fatalf("noncombat damage from a noncreature = %d, want 2", dealt)
			}
			if protected.MarkedDamage != 2 {
				t.Fatalf("damage marked on %s after noncreature-source damage = %d, want 2", tt.name, protected.MarkedDamage)
			}
		})
	}
}
