package rules

import (
	"testing"

	"github.com/natefinch/council4/mtg/game"
	"github.com/natefinch/council4/mtg/game/action"
	"github.com/natefinch/council4/mtg/game/types"
)

// Source review: Pinned Oracle corpus SHA-256
// 6da9ced0e19bd384771ab8f14051cc45a8dc90302082b875fa6e039d2399a1b4;
// Quagmire Oracle ID 0fb54ed7-4c64-4029-b52d-2bf5343e7426, printing
// 94e2aa9e-af6a-41c6-99a8-ca9335730ddb. The exact pinned face is {2}{B}
// Enchantment, "Creatures with swampwalk can be blocked as though they didn't
// have swampwalk." Its exact-printing rulings URI,
// https://api.scryfall.com/cards/94e2aa9e-af6a-41c6-99a8-ca9335730ddb/rulings,
// returned {"object":"list","has_more":false,"data":[]}. Read the current
// official Comprehensive Rules effective November 6, 2026,
// https://media.wizards.com/2026/downloads/MagicCompRules%2020261106.txt:
// 509.1b-c require checking blocking restrictions and requirements when
// blockers are declared; 604.1-2 and 611.3a-b make Quagmire's static effect
// continuously active while it is on the battlefield; 702.14a-d defines
// landwalk as evasion, makes swampwalk conditional on the defender controlling
// a Swamp, and says distinct landwalk abilities do not cancel each other.
// Quagmire therefore needs to ignore swampwalk for blocking without removing
// that ability or suppressing any other landwalk restriction.
func TestQuagmireCanBeBlockedAsThoughNoSwampwalk(t *testing.T) {
	t.Run("Quagmire", func(t *testing.T) {
		g := game.NewGame([game.NumPlayers]game.PlayerConfig{})
		attacker := addLandwalkAttacker(g, game.Player1, &game.SwampwalkStaticBody)
		blocker := addCombatCreaturePermanentWithPower(g, game.Player2, 2)
		addLandPermanent(g, game.Player2, "Swamp", types.Swamp)

		if canBlockAttacker(g, blocker, attacker) {
			t.Fatal("fixture is wrong: the defending player's Swamp should prevent blocking the swampwalker before Quagmire")
		}

		addCombatPermanent(g, game.Player1, &game.CardDef{CardFace: game.CardFace{
			Name:       "Quagmire",
			Types:      []types.Card{types.Enchantment},
			OracleText: "Creatures with swampwalk can be blocked as though they didn't have swampwalk.",
			StaticAbilities: []game.StaticAbility{{
				Text: "Creatures with swampwalk can be blocked as though they didn't have swampwalk.",
				RuleEffects: []game.RuleEffect{{
					Kind: game.RuleEffectCanBeBlockedAsThoughNoSwampwalk,
				}},
			}},
		}})

		g.Turn.Phase = game.PhaseCombat
		g.Turn.Step = game.StepDeclareBlockers
		g.Combat = &game.CombatState{Attackers: []game.AttackDeclaration{{
			Attacker: attacker.ObjectID,
			Target:   game.AttackTarget{Player: game.Player2},
		}}}
		if !NewEngine(nil).applyAction(g, game.Player2, action.DeclareBlockers([]game.BlockDeclaration{{
			Blocker: blocker.ObjectID, Blocking: attacker.ObjectID,
		}})) {
			t.Fatal("Quagmire should let the blocker be declared against a swampwalker despite the defending player's Swamp")
		}
	})
}
