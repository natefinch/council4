package rules

import (
	"testing"

	"github.com/natefinch/council4/mtg/cards"
	"github.com/natefinch/council4/mtg/game"
	"github.com/natefinch/council4/mtg/game/action"
	"github.com/natefinch/council4/mtg/game/counter"
	"github.com/natefinch/council4/mtg/game/id"
	"github.com/natefinch/council4/mtg/game/mana"
)

// Source review: pinned printing 9f1772bc-3330-4a10-9524-5bdcbd50c871,
// Oracle 43f89524-4b22-4707-9aba-6eb4c01d75dc. The live Scryfall card record at
// https://api.scryfall.com/cards/9f1772bc-3330-4a10-9524-5bdcbd50c871 matched
// the pinned {G}{G}, 1/1 Human Monk and full Oracle text. Its rulings URI
// https://api.scryfall.com/cards/9f1772bc-3330-4a10-9524-5bdcbd50c871/rulings
// returned three WotC rulings dated 2021-03-19 (shared with Dunerider Outlaw):
// one counter despite multiple opponents, damage still counts if the damaged
// opponent leaves before end step, and the damaged player must be an opponent
// of the source's controller when the ability checks. The second ruling's text
// names Dunerider Outlaw.
// The official Wizards Comprehensive Rules 2026-11-06
// (https://media.wizards.com/2026/downloads/MagicCompRules%2020261106.txt) was
// read at 102.2-3, 120.1, 120.4b, 122.1a, 513.1-2, 603.2b, 603.3a, 603.4, and
// 702.16a-f. Those sections require actual damage to a player who is an
// opponent, one trigger at each beginning of an end step, an intervening-if
// check both when it triggers and resolves, +1/+1 counter stat changes, and
// protection's static effects.
//
// Source review: pinned printing 42f6f584-9ed3-4e93-ac1a-31878a6b7118,
// Oracle 934808a1-31d9-4b82-9626-5f1286a52f1d. The live Scryfall card record at
// https://api.scryfall.com/cards/42f6f584-9ed3-4e93-ac1a-31878a6b7118 matched
// the pinned {B}{B}, 1/1 Human Rebel Rogue and full Oracle text. Its rulings URI
// https://api.scryfall.com/cards/42f6f584-9ed3-4e93-ac1a-31878a6b7118/rulings
// returned three WotC rulings dated 2021-03-19: one counter despite multiple
// opponents, damage still counts if the damaged opponent leaves before end
// step, and the damaged player must be an opponent of the source's controller
// when the ability checks.
// The same official Comprehensive Rules edition and sections listed above
// govern this card's end-step trigger, conditional check, counter, and
// protection from green.
func TestDamageGrowthEndStepScenario(t *testing.T) {
	for _, test := range []struct {
		name      string
		oracleID  string
		cardName  string
		manaColor mana.Color
	}{
		{
			name:      "Whirling Dervish",
			oracleID:  "43f89524-4b22-4707-9aba-6eb4c01d75dc",
			cardName:  "Whirling Dervish",
			manaColor: mana.G,
		},
		{
			name:      "Dunerider Outlaw",
			oracleID:  "934808a1-31d9-4b82-9626-5f1286a52f1d",
			cardName:  "Dunerider Outlaw",
			manaColor: mana.B,
		},
	} {
		t.Run(test.name, func(t *testing.T) {
			playAndGrowAfterCombatDamage(t, test.oracleID, test.cardName, test.manaColor)
		})
	}
}

func playAndGrowAfterCombatDamage(t *testing.T, oracleID, cardName string, manaColor mana.Color) {
	t.Helper()

	registry := cards.NewDefaultRegistry()
	def, err := registry.LookupOracleID(oracleID)
	if err != nil {
		t.Fatalf("exact %s default-registry lookup failed: %v", cardName, err)
	}
	if def.Name != cardName {
		t.Fatalf("exact Oracle lookup returned %q, want %q", def.Name, cardName)
	}

	g := game.NewGame([game.NumPlayers]game.PlayerConfig{})
	engine := NewEngineWithPrograms(nil, registry.Programs())
	addCardToLibrary(g, game.Player1, &game.CardDef{CardFace: game.CardFace{Name: "Next-turn draw"}})
	cardID := addCardToHand(g, game.Player1, def)
	g.Players[game.Player1].ManaPool.Add(manaColor, 2)
	setMainPhasePriority(g, game.Player1)

	if !engine.applyAction(g, game.Player1, action.CastSpell(cardID, nil, 0, nil)) {
		t.Fatalf("%s could not be cast by paying its two colored mana", cardName)
	}
	spell, ok := g.Stack.Peek()
	if !ok || spell.SourceID != cardID || spell.ManaSpentToCast != 2 {
		t.Fatalf("%s cast = %+v, want its spell with two mana spent", cardName, spell)
	}
	engine.resolveTopOfStack(g, &TurnLog{})

	var creature *game.Permanent
	for _, permanent := range g.Battlefield {
		if permanent.CardInstanceID == cardID {
			creature = permanent
			break
		}
	}
	if creature == nil {
		t.Fatalf("%s did not resolve onto the battlefield", cardName)
	}
	if got := creature.Counters.Get(counter.PlusOnePlusOne); got != 0 {
		t.Fatalf("%s entered with %d +1/+1 counters, want none", cardName, got)
	}

	// Take the next turn so the creature can attack through the normal combat
	// engine, then let that turn's ending phase process the card's own trigger.
	g.Turn.TurnNumber++
	markCurrentTurnEventStart(g)
	engine.runBeginningPhase(g, [game.NumPlayers]PlayerAgent{}, &TurnLog{})
	if creature.SummoningSick {
		t.Fatalf("%s remained summoning sick after its controller's next untap", cardName)
	}

	agents := simPassPolicies()
	agents[game.Player1] = damageGrowthAttackPolicy{
		attacker: creature.ObjectID,
		defender: game.Player2,
	}
	engine.runCombatPhase(g, agents, &TurnLog{})

	if got := g.Players[game.Player2].Life; got != 39 {
		t.Fatalf("%s's unblocked combat damage left Player 2 at %d life, want 39", cardName, got)
	}
	engine.runEndingPhaseWithLog(g, agents, &TurnLog{})

	if got := creature.Counters.Get(counter.PlusOnePlusOne); got != 1 {
		t.Fatalf("%s has %d +1/+1 counters after its end step, want 1", cardName, got)
	}
}

type damageGrowthAttackPolicy struct {
	attacker id.ID
	defender game.PlayerID
}

func (p damageGrowthAttackPolicy) ChooseAction(_ PlayerObservation, legal []action.Action) action.Action {
	for _, candidate := range legal {
		if candidate.Kind != action.ActionDeclareAttackers {
			continue
		}
		payload, ok := candidate.DeclareAttackersPayload()
		if !ok {
			continue
		}
		for _, declaration := range payload.Attackers {
			if declaration.Attacker == p.attacker && declaration.Target.Player == p.defender {
				return candidate
			}
		}
	}
	for _, candidate := range legal {
		if candidate.Kind == action.ActionPass {
			return candidate
		}
	}
	return legal[len(legal)-1]
}
