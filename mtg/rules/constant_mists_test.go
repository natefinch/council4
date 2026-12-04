package rules

import (
	"testing"

	"github.com/natefinch/council4/mtg/cards/authored"
	"github.com/natefinch/council4/mtg/game"
	"github.com/natefinch/council4/mtg/game/mana"
	"github.com/natefinch/council4/mtg/game/types"
)

// Source review: pinned Oracle corpus SHA-256 6da9ced0e19bd384771ab8f14051cc45a8dc90302082b875fa6e039d2399a1b4;
// Constant Mists, STH #104, Oracle ID c850a29e-dc40-4ab6-89f1-d501a1a350d1,
// printing revision 97a8a5fe-0391-489b-9556-0a1bf7e1900d. Oracle text:
// "Buyback—Sacrifice a land. (You may sacrifice a land in addition to any other
// costs as you cast this spell. If you do, put this card into your hand as it
// resolves.)\nPrevent all combat damage that would be dealt this turn."
// Scryfall confirmed this printing and text on 2026-12-04; its rulings URI
// https://api.scryfall.com/cards/97a8a5fe-0391-489b-9556-0a1bf7e1900d/rulings
// returned an empty list. Read the official Wizards Magic Comprehensive Rules,
// 2026-11-06 edition, from
// https://media.wizards.com/2026/downloads/MagicCompRules%2020261106.pdf
// (verified local copy: .cardwork/MagicCompRules-20261106.pdf): 118.8, 601.2b/f/h,
// and 702.27a require announcing and paying the optional land sacrifice as an
// additional casting cost and returning the spell to its owner's hand as it
// resolves when buyback was paid. Rules 510.1a-b define creature combat damage;
// 615.1, 615.3-4 govern prevention effects, and 514.2 ends this-turn effects
// during cleanup.
func TestConstantMistsBuybackPreventsAllCombatDamage(t *testing.T) {
	t.Parallel()

	g := game.NewGame([game.NumPlayers]game.PlayerConfig{})
	land := addBattlefieldPermanent(g, game.Player1, "Constant Mists land", []types.Card{types.Land})
	attacker := addCombatCreaturePermanentWithPower(g, game.Player1, 5)
	unblocked := addCombatCreaturePermanentWithPower(g, game.Player1, 2)
	blocker := addCombatCreaturePermanentWithPower(g, game.Player2, 4)
	g.Combat = &game.CombatState{
		Attackers: []game.AttackDeclaration{
			{Attacker: attacker.ObjectID, Target: game.AttackTarget{Player: game.Player2}},
			{Attacker: unblocked.ObjectID, Target: game.AttackTarget{Player: game.Player2}},
		},
		Blockers: []game.BlockDeclaration{{Blocker: blocker.ObjectID, Blocking: attacker.ObjectID}},
	}

	registry, engine := buybackInteractionRuntime(t)
	cardID, spell := castSupportedBuybackSpell(
		t, g, registry, engine, authored.ConstantMists, nil, []mana.Color{mana.C, mana.G},
	)
	if !spell.BuybackPaid {
		t.Fatal("Constant Mists did not record its buyback payment")
	}
	if !g.Players[game.Player1].Graveyard.Contains(land.CardInstanceID) {
		t.Fatal("Constant Mists did not sacrifice the land as an additional casting cost")
	}

	playerTwoLife := g.Players[game.Player2].Life
	engine.resolveTopOfStack(g, &TurnLog{})
	engine.resolveCombatDamage(g, &TurnLog{})

	if g.Players[game.Player2].Life != playerTwoLife {
		t.Fatalf("combat damage to player changed life from %d to %d", playerTwoLife, g.Players[game.Player2].Life)
	}
	if attacker.MarkedDamage != 0 || blocker.MarkedDamage != 0 || unblocked.MarkedDamage != 0 {
		t.Fatalf("combat damage marked attacker/blocker/unblocked attacker: %d/%d/%d",
			attacker.MarkedDamage, blocker.MarkedDamage, unblocked.MarkedDamage)
	}
	assertBuybackSpellReturned(t, g, cardID)
}
