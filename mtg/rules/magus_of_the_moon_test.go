package rules

import (
	"testing"

	"github.com/natefinch/council4/mtg/game"
	"github.com/natefinch/council4/mtg/game/action"
	"github.com/natefinch/council4/mtg/game/mana"
	"github.com/natefinch/council4/mtg/game/types"
)

// Source review: TSR 175, printing 7c9bd75c-9606-4607-bfa6-d6acdee12820;
// https://api.scryfall.com/cards/7c9bd75c-9606-4607-bfa6-d6acdee12820 gives the
// exact {2}{R}, Creature — Human Wizard, 2/2 face, “Nonbasic lands are Mountains.”
// Its rulings URL, https://api.scryfall.com/cards/7c9bd75c-9606-4607-bfa6-d6acdee12820/rulings,
// returned five WotC rulings dated 2021-03-19 (retrieved 2026-12-18): entry abilities
// can be lost before triggering or
// applying; old land types and text abilities are lost, Mountain mana is gained,
// names/supertypes and externally granted abilities remain, and ability loss
// after layer 4 does not stop the type effect. Official WotC rules page
// https://magic.wizards.com/en/rules (retrieved 2026-12-18) lists the current
// Comprehensive Rules effective 2026-11-06 at
// https://media.wizards.com/2026/downloads/MagicCompRules%2020261106.txt. Read
// 305.6–305.7, 604.1, 613.1d–f, 613.3, and 613.5–.6: the battlefield static
// continuously sets each nonbasic land's land subtype to Mountain in layer 4;
// this replaces other land types and rules-text abilities, grants Mountain's
// intrinsic red-mana ability, but preserves card types, supertypes, and external
// grants. Continuous layer results apply automatically and instantaneously.
const magusOfTheMoonOracleID = "6800d01c-345d-4932-a2a4-8df0fb1902f2"

func TestMagusOfTheMoonCastingAppliesMountainStaticAbility(t *testing.T) {
	g, e, registry := lifetimeGame(t)
	land := addCombatPermanent(g, game.Player1, &game.CardDef{CardFace: game.CardFace{
		Name: "Frost Island", Types: []types.Card{types.Land}, Subtypes: []types.Sub{types.Island},
	}})
	basic := addBasicLandWithManaPermanent(g, game.Player2, "Snow-Covered Island", types.Island, mana.U)
	card := addCardToHand(g, game.Player1, lifetimeDefinition(t, registry, magusOfTheMoonOracleID))
	g.Players[game.Player1].ManaPool.Add(mana.C, 2)
	g.Players[game.Player1].ManaPool.Add(mana.R, 1)
	if !e.applyAction(g, game.Player1, action.CastSpell(card, nil, 0, nil)) {
		t.Fatal("could not cast Magus of the Moon for {2}{R}")
	}
	if got := g.Players[game.Player1].ManaPool.Total(); got != 0 {
		t.Fatalf("mana remaining after casting Magus of the Moon = %d, want 0", got)
	}
	e.resolveTopOfStack(g, &TurnLog{})
	if permanentByCardID(g, card) == nil {
		t.Fatal("Magus of the Moon did not resolve onto the battlefield")
	}
	if !permanentHasSubtype(g, land, types.Mountain) || permanentHasSubtype(g, land, types.Island) {
		t.Fatal("Magus of the Moon did not make the nonbasic land a Mountain")
	}
	if !permanentHasSubtype(g, basic, types.Island) || permanentHasSubtype(g, basic, types.Mountain) {
		t.Fatal("Magus of the Moon changed a basic land")
	}
}
