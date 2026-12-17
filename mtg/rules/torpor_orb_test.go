package rules

import (
	"testing"

	"github.com/natefinch/council4/mtg/cards"
	"github.com/natefinch/council4/mtg/game"
	"github.com/natefinch/council4/mtg/game/action"
	"github.com/natefinch/council4/mtg/game/mana"
	"github.com/natefinch/council4/mtg/game/types"
)

const torporOrbOracleID = "97326cad-b13c-4e52-82ce-850a39e5ff08"

// Source review: pinned Oracle corpus SHA256 6da9ced0e19bd384771ab8f14051cc45a8dc90302082b875fa6e039d2399a1b4;
// BIG 27 printing dbf02a38-d10d-463e-ab99-e7fd848a1bd3, Oracle ID 97326cad-b13c-4e52-82ce-850a39e5ff08.
// Current Scryfall card and rulings endpoints retrieved 2026-12-16:
// https://api.scryfall.com/cards/dbf02a38-d10d-463e-ab99-e7fd848a1bd3 and
// https://api.scryfall.com/cards/dbf02a38-d10d-463e-ab99-e7fd848a1bd3/rulings.
// Oracle: {2} Artifact; "Creatures entering don't cause abilities to trigger."
// Seven WotC rulings dated 2024-04-12: triggered abilities use when/whenever/at;
// Orb suppresses a creature's own ETB triggers and other triggers caused by a
// creature entering; replacement effects and as-enters abilities are unaffected;
// an event need not mention creatures if the entering permanent is a creature;
// use the permanent's post-entry characteristics, including continuous effects;
// and a creature entering simultaneously with Orb is suppressed.
// Official CR 2026-11-06, reached through https://magic.wizards.com/en/rules:
// https://media.wizards.com/2026/downloads/MagicCompRules%2020261106.txt
// (SHA256 524f5195a1e5f54bb13c735edf399ac717a4458e2713f398d1a3e6877186b829).
// Read §§603.2, 603.6a-d, 603.10a, and 614.12. They require checking entrants
// and existing permanents for ETB triggers, using post-entry characteristics,
// distinguish look-back departure triggers and static/as-enters abilities from
// ETB triggers, and distinguish ETB replacement effects from trigger suppression.
func TestTorporOrbSuppressesItsControllerCreatureEntryTrigger(t *testing.T) {
	def, err := cards.NewDefaultRegistry().LookupOracleID(torporOrbOracleID)
	if err != nil {
		t.Fatal(err)
	}

	g := game.NewGame([game.NumPlayers]game.PlayerConfig{})
	engine := NewEngine(nil)
	orbID := addCardToHand(g, game.Player1, def)
	g.Players[game.Player1].ManaPool.Add(mana.C, 2)
	setMainPhasePriority(g, game.Player1)
	if !engine.applyAction(g, game.Player1, action.CastSpell(orbID, nil, 0, nil)) {
		t.Fatal("could not cast Torpor Orb for {2}")
	}
	engine.resolveTopOfStack(g, &TurnLog{})
	if permanentForCard(g, orbID) == nil {
		t.Fatal("Torpor Orb did not resolve onto the battlefield")
	}

	if _, ok := createTokenPermanentWithChoices(
		engine,
		g,
		game.Player1,
		selfEntersTriggerSourceDef([]types.Card{types.Creature}),
		[game.NumPlayers]PlayerAgent{},
		&TurnLog{},
	); !ok {
		t.Fatal("could not create the entering creature")
	}
	if engine.putTriggeredAbilitiesOnStack(g) {
		t.Fatalf(
			"Torpor Orb failed to suppress its controller's creature-entry trigger (%d stack object(s)); want none",
			g.Stack.Size(),
		)
	}
}
