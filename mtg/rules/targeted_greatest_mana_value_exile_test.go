package rules

import (
	"testing"

	"github.com/natefinch/council4/mtg/cards"
	"github.com/natefinch/council4/mtg/cards/authored"
	"github.com/natefinch/council4/mtg/game"
	"github.com/natefinch/council4/mtg/game/action"
	"github.com/natefinch/council4/mtg/game/mana"
	"github.com/natefinch/council4/mtg/game/types"
)

// Source review: pinned Oracle corpus SHA-256
// 6da9ced0e19bd384771ab8f14051cc45a8dc90302082b875fa6e039d2399a1b4.
// End of the Hunt, Oracle ID 74b8182e-54be-444a-97b1-84fc5fd3c290, printing
// revision 0809b51a-6a05-4f18-9bf4-1b8382da648f; Sorcery, {1}{B}: "Target
// opponent exiles a creature or planeswalker they control with the greatest
// mana value among creatures and planeswalkers they control." Its current rulings endpoint,
// https://api.scryfall.com/cards/0809b51a-6a05-4f18-9bf4-1b8382da648f/rulings,
// retrieved 2026-12-27, returned one Wizards ruling dated 2026-03-20: "If the
// target opponent has multiple creatures and/or planeswalkers tied for the
// greatest mana value, that player chooses which one to exile."
// Official Wizards Comprehensive Rules, effective November 6, 2026:
// https://magic.wizards.com/en/rules and
// https://media.wizards.com/2026/downloads/MagicCompRules%2020261106.txt.
// Read 101.3 (an impossible instruction has no effect), 115.1a/115.10a (the
// opponent, not a permanent, is targeted), 304.1/307.1 (instant and sorcery
// timing), 601.2c/f-h (announce the target and pay the spell's cost), 202.3
// (mana value), 608.2b/c/d/h (recheck the player target, follow the resolving
// instruction with replacement effects, make the choice on resolution, and use
// current game information), 406.1-2 and 701.13a (move the selected object to
// exile). These require the targeted opponent to choose on resolution from
// their current creature/planeswalker group, narrowed to greatest-mana-value
// ties, and exile exactly one choice if one exists.
func TestEndOfTheHuntTargetedGreatestManaValueExile(t *testing.T) {
	t.Run("End_of_the_Hunt", func(t *testing.T) {
		playTargetedGreatestManaValueExile(t, authored.EndOfTheHunt.OracleID, authored.EndOfTheHunt.Name, 2, types.Sorcery)
	})
}

// Source review: pinned Oracle corpus SHA-256
// 6da9ced0e19bd384771ab8f14051cc45a8dc90302082b875fa6e039d2399a1b4.
// Blot Out, Oracle ID 9609cd5c-b537-4cb2-9dde-4b12795531f7, printing revision
// 424eb4c7-647e-4168-9471-f299e8e77f5f; Instant, {2}{B}: "Target opponent
// exiles a creature or planeswalker they control with the greatest mana value
// among creatures and planeswalkers they control." Its current rulings endpoint,
// https://api.scryfall.com/cards/424eb4c7-647e-4168-9471-f299e8e77f5f/rulings,
// retrieved 2026-12-27, returned these Wizards rulings dated 2023-05-12:
// "Which creature or planeswalker will be exiled is determined as Blot Out
// resolves."; "Blot Out targets only the opponent, not any permanent. A
// permanent with hexproof may be exiled this way if its mana value is the
// greatest, for example."; and "Consider all creatures and planeswalkers the
// target opponent controls as one group to see which one has the greatest mana
// value. For example, if the opponent controls a creature with mana value 3 and
// a planeswalker with mana value 5, they must exile the planeswalker."
// Official Wizards Comprehensive Rules, effective November 6, 2026:
// https://magic.wizards.com/en/rules and
// https://media.wizards.com/2026/downloads/MagicCompRules%2020261106.txt.
// Read 101.3 (an impossible instruction has no effect), 115.1a/115.10a (the
// opponent, not a permanent, is targeted), 304.1/307.1 (instant and sorcery
// timing), 601.2c/f-h (announce the target and pay the spell's cost), 202.3
// (mana value), 608.2b/c/d/h (recheck the player target, follow the resolving
// instruction with replacement effects, make the choice on resolution, and use
// current game information), 406.1-2 and 701.13a (move the selected object to
// exile). These require the targeted opponent to choose on resolution from
// their current combined creature/planeswalker group, narrowed to greatest-
// mana-value ties, and exile exactly one choice if one exists.
func TestBlotOutTargetedGreatestManaValueExile(t *testing.T) {
	t.Run("Blot_Out", func(t *testing.T) {
		playTargetedGreatestManaValueExile(t, authored.BlotOut.OracleID, authored.BlotOut.Name, 3, types.Instant)
	})
}

func playTargetedGreatestManaValueExile(t *testing.T, oracleID, name string, manaValue int, cardType types.Card) {
	t.Helper()
	registry := cards.NewDefaultRegistry()
	def, err := registry.LookupOracleID(oracleID)
	if err != nil || def == nil || def.Name != name {
		t.Fatalf("exact %s registry lookup = %v, %v", name, def, err)
	}
	if len(def.Types) != 1 || def.Types[0] != cardType {
		t.Fatalf("%s card type = %v, want %s", name, def.Types, cardType)
	}

	g := mainPhaseGame(game.Player1)
	engine := NewEngineWithPrograms(nil, registry.Programs())
	tiedCreature := addManaValueEdictPermanent(g, game.Player2, "P2 tied creature", 5, types.Creature)
	tiedPlaneswalker := addManaValueEdictPermanent(g, game.Player2, "P2 tied planeswalker", 5, types.Planeswalker)
	lowerCreature := addManaValueEdictPermanent(g, game.Player2, "P2 lower creature", 2, types.Creature)
	artifact := addManaValueEdictPermanent(g, game.Player2, "P2 higher artifact", 9, types.Artifact)
	otherOpponentCreature := addManaValueEdictPermanent(g, game.Player3, "P3 higher creature", 8, types.Creature)
	spellID := addCardToHand(g, game.Player1, def)
	g.Players[game.Player1].ManaPool.Add(mana.B, 1)
	g.Players[game.Player1].ManaPool.Add(mana.C, manaValue-1)
	setMainPhasePriority(g, game.Player1)

	cast := action.CastSpell(spellID, []game.Target{game.PlayerTarget(game.Player2)}, 0, nil)
	if !actionsContain(engine.legalActions(g, game.Player1), cast) {
		t.Fatalf("%s was not offered with its printed cost and target opponent payable", name)
	}
	if !engine.applyAction(g, game.Player1, cast) {
		t.Fatalf("%s could not be cast targeting Player 2", name)
	}
	spell, ok := g.Stack.Peek()
	if !ok || spell.ManaSpentToCast != manaValue || g.Players[game.Player1].ManaPool.Total() != 0 {
		t.Fatalf("%s paid-cost result = %+v; mana pool = %d", name, spell, g.Players[game.Player1].ManaPool.Total())
	}
	if len(spell.Targets) != 1 || spell.Targets[0] != game.PlayerTarget(game.Player2) {
		t.Fatalf("%s stack target = %v, want only Player 2", name, spell.Targets)
	}

	player2 := &edictChoiceRecorder{g: g, t: t, choice: []int{1}}
	agents := simPassPolicies()
	agents[game.Player2] = player2
	engine.resolveTopOfStackWithChoices(g, agents, &TurnLog{})
	if len(player2.requests) != 1 || len(player2.requests[0].Options) != 2 {
		t.Fatalf("Player 2 choice = %#v, want a choice between the tied greatest creature and planeswalker", player2.requests)
	}
	if !g.Players[game.Player2].Exile.Contains(tiedPlaneswalker.CardInstanceID) ||
		permanentStillPresent(g, tiedPlaneswalker.ObjectID) {
		t.Fatalf("%s did not exile Player 2's chosen tied planeswalker", name)
	}
	if !permanentStillPresent(g, tiedCreature.ObjectID) ||
		!permanentStillPresent(g, lowerCreature.ObjectID) ||
		!permanentStillPresent(g, artifact.ObjectID) ||
		!permanentStillPresent(g, otherOpponentCreature.ObjectID) {
		t.Fatalf("%s moved a nonchosen, ineligible, or nontargeted permanent", name)
	}
}
