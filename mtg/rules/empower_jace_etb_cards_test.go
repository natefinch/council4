package rules

import (
	"slices"
	"testing"

	"github.com/natefinch/council4/mtg/cards"
	"github.com/natefinch/council4/mtg/cards/authored"
	"github.com/natefinch/council4/mtg/cards/cardset"
	"github.com/natefinch/council4/mtg/game"
	"github.com/natefinch/council4/mtg/game/action"
	"github.com/natefinch/council4/mtg/game/color"
	"github.com/natefinch/council4/mtg/game/counter"
	"github.com/natefinch/council4/mtg/game/mana"
	"github.com/natefinch/council4/mtg/game/types"
	"github.com/natefinch/council4/opt"
)

// Source review: pinned corpus SHA-256
// 6da9ced0e19bd384771ab8f14051cc45a8dc90302082b875fa6e039d2399a1b4.
// Arcane Amphisbaena, Oracle ID 5c151e3b-fcf2-4adb-a60b-9eff0c360705,
// printing 1bf923c4-f0b7-4271-978c-fd2e79fe1cc8: “Deathtouch
// When this creature enters, empower Jace 2. (Put two loyalty counters on a
// Jace token you control. If you don't control one, first create a blue Jace
// planeswalker token with ‘[−1]: Surveil 1’ and ‘[−3]: Draw a card.’)”
// Current printing response: .cardwork/oracle-1bf923c4-f0b7-4271-978c-fd2e79fe1cc8.json.
// Rulings URL https://api.scryfall.com/cards/1bf923c4-f0b7-4271-978c-fd2e79fe1cc8/rulings,
// retrieved 2026-12-23 (4 entries, all published 2026-08-21); they define
// empower Jace, require existing Jace tokens to receive counters, exclude
// nontoken Jaces, and clarify copied-token eligibility.
// Raw response: .cardwork/arcane-amphisbaena-rulings.json.
//
// Source review: Mindseeker Oculus, Oracle ID aa9547b3-e4e4-4557-9dd1-3aa9a7cb9937,
// printing f5324741-353a-4a70-adb2-b631b00806dd: “When this creature enters,
// empower Jace 4. (Put four loyalty counters on a Jace token you control. If
// you don't control one, first create a blue Jace planeswalker token with
// ‘[−1]: Surveil 1’ and ‘[−3]: Draw a card.’)”
// Current printing response: .cardwork/oracle-f5324741-353a-4a70-adb2-b631b00806dd.json.
// Rulings URL https://api.scryfall.com/cards/f5324741-353a-4a70-adb2-b631b00806dd/rulings,
// retrieved 2026-12-23 (4 entries, all published 2026-08-21); same empower
// Jace definition and token-selection rulings as Arcane Amphisbaena.
// Raw response: .cardwork/mindseeker-oculus-rulings.json.
//
// Source review: Keeper of the Quiet Hour, Oracle ID ecdfee75-15fd-41ea-89d4-4bfc1fa4d032,
// printing b6331218-dbb8-44a9-8ba5-5fb1ab41c5c0: “When this creature enters,
// empower Jace 2. (Put two loyalty counters on a Jace token you control. If
// you don't control one, first create a blue Jace planeswalker token with
// ‘[−1]: Surveil 1’ and ‘[−3]: Draw a card.’)”
// Current printing response: .cardwork/oracle-b6331218-dbb8-44a9-8ba5-5fb1ab41c5c0.json.
// Rulings URL https://api.scryfall.com/cards/b6331218-dbb8-44a9-8ba5-5fb1ab41c5c0/rulings,
// retrieved 2026-12-23 (4 entries, all published 2026-08-21); same empower
// Jace definition and token-selection rulings as Arcane Amphisbaena.
// Raw response: .cardwork/keeper-quiet-hour-rulings.json.
//
// Rules review: official Wizards Comprehensive Rules effective 2026-11-06,
// verified from https://magic.wizards.com/en/rules on 2026-12-23:
// https://media.wizards.com/2026/downloads/MagicCompRules%2020261106.txt
// (local copy .cardwork/MagicCompRules-2026-11-06.txt,
// SHA-256 524f5195a1e5f54bb13c735edf399ac717a4458e2713f398d1a3e6877186b829).
// Read 601.2a/b/e/f/h (casting and payment), 603.2/603.3/603.6a (an entering
// permanent's own ability triggers and is put on the stack), 111.1-4 (token
// ownership and characteristics), 701.71a (Empower Jace definition), 122.1e
// and 704.4/704.5i (loyalty and the timing of state-based actions), and
// 702.2a-c/704.5h (deathtouch and lethal combat damage).
func TestEmpowerJaceETBCards(t *testing.T) {
	tests := []struct {
		name       string
		entry      cardset.Entry
		manaColor  mana.Color
		manaCount  int
		manaSpent  int
		amount     int
		power      int
		toughness  int
		cardTypes  []types.Card
		subtypes   []types.Sub
		colors     []color.Color
		deathtouch bool
	}{
		{
			name:       "Arcane Amphisbaena",
			entry:      authored.ArcaneAmphisbaena,
			manaColor:  mana.G,
			manaCount:  2,
			manaSpent:  2,
			amount:     2,
			power:      1,
			toughness:  1,
			cardTypes:  []types.Card{types.Creature},
			subtypes:   []types.Sub{types.Snake},
			colors:     []color.Color{color.Green},
			deathtouch: true,
		},
		{
			name:      "Mindseeker Oculus",
			entry:     authored.MindseekerOculus,
			manaColor: mana.U,
			manaCount: 3,
			manaSpent: 3,
			amount:    4,
			power:     2,
			toughness: 1,
			cardTypes: []types.Card{types.Creature},
			subtypes:  []types.Sub{types.Homunculus},
			colors:    []color.Color{color.Blue},
		},
		{
			name:      "Keeper of the Quiet Hour",
			entry:     authored.KeeperOfTheQuietHour,
			manaColor: mana.C,
			manaCount: 3,
			manaSpent: 3,
			amount:    2,
			power:     3,
			toughness: 2,
			cardTypes: []types.Card{types.Artifact, types.Creature},
			subtypes:  []types.Sub{types.Chimera},
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			registry := cards.NewDefaultRegistry()
			def, err := registry.LookupOracleID(tc.entry.OracleID)
			if err != nil || def == nil || def.Name != tc.name {
				t.Fatalf("exact %s lookup = %v, %v", tc.name, def, err)
			}

			g := mainPhaseGame(game.Player1)
			engine := NewEngineWithPrograms(nil, registry.Programs())
			g.Players[game.Player1].ManaPool.Add(tc.manaColor, tc.manaCount)
			card := addCardToHand(g, game.Player1, def)
			cast := action.CastSpell(card, nil, 0, nil)
			if !actionsContain(engine.legalActions(g, game.Player1), cast) {
				t.Fatalf("%s was not offered for its printed mana cost", tc.name)
			}
			if !engine.applyAction(g, game.Player1, cast) {
				t.Fatalf("casting %s for its printed mana cost failed", tc.name)
			}
			spell, ok := g.Stack.Peek()
			if !ok || spell.Kind != game.StackSpell || spell.ManaSpentToCast != tc.manaSpent {
				t.Fatalf("%s stack object = %+v, want a spell cast for %d mana", tc.name, spell, tc.manaSpent)
			}
			if g.Players[game.Player1].ManaPool.Total() != 0 {
				t.Fatalf("%s left %d mana unpaid", tc.name, g.Players[game.Player1].ManaPool.Total())
			}

			engine.resolveTopOfStackWithChoices(g, simPassPolicies(), &TurnLog{})
			permanent := permanentForCard(g, card)
			if permanent == nil || !slices.Equal(permanentEffectiveColors(g, permanent), tc.colors) {
				t.Fatalf("%s resolved with unexpected permanent characteristics: %+v", tc.name, permanent)
			}
			for _, cardType := range tc.cardTypes {
				if !permanentHasType(g, permanent, cardType) {
					t.Errorf("%s is missing card type %s", tc.name, cardType)
				}
			}
			for _, subtype := range tc.subtypes {
				if !permanentHasSubtype(g, permanent, subtype) {
					t.Errorf("%s is missing subtype %s", tc.name, subtype)
				}
			}
			if effectivePower(g, permanent) != tc.power || effectiveToughnessMust(t, g, permanent) != tc.toughness {
				t.Fatalf("%s resolved with unexpected power/toughness", tc.name)
			}
			if hasKeyword(g, permanent, game.Deathtouch) != tc.deathtouch {
				t.Fatalf("%s deathtouch = %t, want %t", tc.name, hasKeyword(g, permanent, game.Deathtouch), tc.deathtouch)
			}

			if !engine.putTriggeredAbilitiesOnStackWithChoices(g, simPassPolicies(), &TurnLog{}) {
				t.Fatalf("%s did not trigger its printed enters ability", tc.name)
			}
			trigger, ok := g.Stack.Peek()
			if !ok || trigger.Kind != game.StackTriggeredAbility || trigger.SourceID != permanent.ObjectID || len(trigger.Targets) != 0 {
				t.Fatalf("%s entry trigger = %+v, want its own nontargeted trigger", tc.name, trigger)
			}
			engine.resolveTopOfStackWithChoices(g, simPassPolicies(), &TurnLog{})

			jaces := controlledJacePlaneswalkerTokens(g, game.Player1)
			if len(jaces) != 1 {
				t.Fatalf("%s created %d Jace planeswalker tokens, want one", tc.name, len(jaces))
			}
			jace := jaces[0]
			if permanentEffectiveName(g, jace) != "Jace" ||
				!slices.Equal(permanentEffectiveColors(g, jace), []color.Color{color.Blue}) ||
				jace.Counters.Get(counter.Loyalty) != tc.amount {
				t.Fatalf("%s empowered Jace as %q %v with %d loyalty, want blue Jace with %d",
					tc.name, permanentEffectiveName(g, jace), permanentEffectiveColors(g, jace),
					jace.Counters.Get(counter.Loyalty), tc.amount)
			}

			if tc.deathtouch {
				permanent.SummoningSick = false
				blocker := addCombatPermanent(g, game.Player2, &game.CardDef{CardFace: game.CardFace{
					Name: "2/2 blocker", Types: []types.Card{types.Creature},
					Power: opt.Val(game.PT{Value: 2}), Toughness: opt.Val(game.PT{Value: 2}),
				}})
				g.Turn.ActivePlayer, g.Turn.Phase, g.Turn.Step = game.Player1, game.PhaseCombat, game.StepDeclareAttackers
				g.Combat = &game.CombatState{}
				policies := simPassPolicies()
				policies[game.Player2] = blockingPolicy{blocker: blocker.ObjectID, attacker: permanent.ObjectID}
				resolved, ok := engine.Simulator().ResolveCombatWithAttackers(g, game.Player1, action.DeclareAttackersAction{
					Attackers: []game.AttackDeclaration{{
						Attacker: permanent.ObjectID,
						Target:   game.AttackTarget{Player: game.Player2},
					}},
				}, policies)
				if !ok {
					t.Fatal("Arcane Amphisbaena could not attack")
				}
				if permanentStillPresent(resolved, blocker.ObjectID) {
					t.Fatal("Arcane Amphisbaena's deathtouch damage did not destroy the 2/2 blocker")
				}
				if permanentStillPresent(resolved, permanent.ObjectID) {
					t.Fatal("the 1/1 Arcane Amphisbaena survived the blocker's 2 combat damage")
				}
			}
		})
	}
}
