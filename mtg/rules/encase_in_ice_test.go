package rules

import (
	"testing"

	"github.com/natefinch/council4/mtg/cards"
	"github.com/natefinch/council4/mtg/game"
	"github.com/natefinch/council4/mtg/game/action"
	"github.com/natefinch/council4/mtg/game/color"
	"github.com/natefinch/council4/mtg/game/mana"
	"github.com/natefinch/council4/mtg/game/types"
)

const encaseInIceTestOracleID = "a61277d6-a27d-45d1-ba2a-7afe1b8f5ce1"

// Source review: pinned Oracle corpus SHA-256 6da9ced0e19bd384771ab8f14051cc45a8dc90302082b875fa6e039d2399a1b4; Oracle ID a61277d6-a27d-45d1-ba2a-7afe1b8f5ce1, printing revision bcad5bd9-3236-48d4-920f-c3ed12d5f329. The current Scryfall printing fetched 2026-12-16 matches the pinned text: {1}{U}; “Flash (You may cast this spell any time you could cast an instant.) / Enchant red or green creature / When this Aura enters, tap enchanted creature. / Enchanted creature doesn't untap during its controller's untap step.” Rulings URI https://api.scryfall.com/cards/bcad5bd9-3236-48d4-920f-c3ed12d5f329/rulings fetched 2026-12-16 returned two WotC rulings dated 2015-02-25: if the enchanted creature stops being red or green or stops being a creature, the Aura is put into its owner's graveyard; other spells and abilities can still untap the creature.
// Official Wizards Comprehensive Rules effective 2026-09-25 per the pinned rules edition; https://media.wizards.com/2026/downloads/MagicCompRules%2020260925.txt (verified retained copy: .cardwork/source-review/red-green-aura-family/MagicCompRules-20260925.txt). Read 702.8a (flash timing), 303.4a-b/c/e and 702.5a-b (Aura targeting/attachment), 601.2c, 608.2b, 603.2 (entry trigger), 701.26a (tap), and 502.3-4 (untap-step restriction and priority): the Aura targets a legal red or green creature at cast, enters attached, then its entry event triggers a tap of that attached creature; the permanent's own untap-step restriction does not prevent other spells or abilities from untapping it.
func TestEncaseInIceFlashesInAndTapsEnchantedCreature(t *testing.T) {
	def, err := cards.NewDefaultRegistry().LookupOracleID(encaseInIceTestOracleID)
	if err != nil {
		t.Fatalf("default registry lookup for Encase in Ice: %v", err)
	}

	g := game.NewGame([game.NumPlayers]game.PlayerConfig{})
	engine := NewEngine(nil)
	target := addCombatPermanent(g, game.Player2, &game.CardDef{CardFace: game.CardFace{
		Name: "red target", Types: []types.Card{types.Creature}, Colors: []color.Color{color.Red},
	}})
	spellID := addCardToHand(g, game.Player1, def)
	g.Players[game.Player1].ManaPool.Add(mana.C, 1)
	g.Players[game.Player1].ManaPool.Add(mana.U, 1)
	setMainPhasePriority(g, game.Player2)
	g.Turn.PriorityPlayer = game.Player1

	cast := action.CastSpell(spellID, []game.Target{game.PermanentTarget(target.ObjectID)}, 0, nil)
	if !containsAction(engine.legalActions(g, game.Player1), cast) {
		t.Fatal("Encase in Ice was not castable with flash during an opponent's main phase")
	}
	if !engine.applyAction(g, game.Player1, cast) {
		t.Fatal("casting Encase in Ice failed")
	}
	if g.Players[game.Player1].ManaPool.Total() != 0 {
		t.Fatal("Encase in Ice did not pay its {1}{U} mana cost")
	}

	engine.resolveTopOfStack(g, &TurnLog{})
	aura, ok := findPermanentByCardID(g, spellID)
	if !ok || !aura.AttachedTo.Exists || aura.AttachedTo.Val != target.ObjectID {
		t.Fatal("Encase in Ice did not enter attached to its targeted red creature")
	}
	if !engine.putTriggeredAbilitiesOnStack(g) {
		t.Fatal("Encase in Ice's entry trigger was not put on the stack")
	}
	engine.resolveTopOfStack(g, &TurnLog{})
	if !target.Tapped {
		t.Fatal("Encase in Ice's entry trigger did not tap the enchanted creature")
	}
}
