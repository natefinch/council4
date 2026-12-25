package rules

import (
	"testing"

	"github.com/natefinch/council4/mtg/cards"
	"github.com/natefinch/council4/mtg/game"
	"github.com/natefinch/council4/mtg/game/action"
	"github.com/natefinch/council4/mtg/game/color"
	"github.com/natefinch/council4/mtg/game/types"
)

// Source review: pinned Oracle corpus SHA-256
// 6da9ced0e19bd384771ab8f14051cc45a8dc90302082b875fa6e039d2399a1b4,
// Angelic Favor Oracle ID 37162c6e-ac31-4386-9d1e-76aa66070b35, printing
// revision 871ad2f3-1dd2-45ea-881d-529aad3b76ec: "{3}{W}; If you control a
// Plains, you may tap an untapped creature you control rather than pay this
// spell's mana cost. Cast this spell only during combat. Create a 4/4 white
// Angel creature token with flying. Exile it at the beginning of the next end
// step." Rulings URI
// https://api.scryfall.com/cards/871ad2f3-1dd2-45ea-881d-529aad3b76ec/rulings
// returned an empty list on 2026-12-03. Official Comprehensive Rules effective
// 2026-11-06, https://media.wizards.com/2026/downloads/MagicCompRules%2020261106.txt,
// read 111.2, 118.9 and 118.9a-d, 601.2b/f/h, 603.7a-c, 513.2, 701.7a-b,
// 702.9a-b, and 400.7. The alternate cost is available only with a controlled
// Plains and taps one untapped creature; the spell is restricted to combat,
// creates its white 4/4 flying Angel, and captures that token for exile at the
// next end step.
func TestAuthoredAngelicFavorScenario(t *testing.T) {
	t.Run("AngelicFavor", func(t *testing.T) {
		registry := cards.NewDefaultRegistry()
		def, err := registry.LookupOracleID("37162c6e-ac31-4386-9d1e-76aa66070b35")
		if err != nil {
			t.Fatal(err)
		}
		if def.Name != "Angelic Favor" {
			t.Fatalf("Oracle ID lookup returned %q, want Angelic Favor", def.Name)
		}

		engine := NewEngineWithPrograms(nil, registry.Programs())
		g := game.NewGame([game.NumPlayers]game.PlayerConfig{})
		addBasicLandPermanent(g, game.Player1, types.Plains)
		costCreature := addCombatPermanent(g, game.Player1, creatureWithPT("Cost creature", 2, 2))
		spell := addCardToHand(g, game.Player1, def)
		g.Turn.ActivePlayer = game.Player1
		g.Turn.Phase = game.PhaseCombat
		g.Turn.Step = game.StepDeclareBlockers
		g.Turn.PriorityPlayer = game.Player1

		agents := [game.NumPlayers]PlayerAgent{
			game.Player1: evokeCostAgent{costLabel: "Tap an untapped creature you control"},
		}
		if !engine.applyActionWithChoices(g, game.Player1, action.CastSpell(spell, nil, 0, nil), agents, &TurnLog{}) {
			t.Fatal("Angelic Favor could not be cast during combat for its Plains-gated creature-tap alternative")
		}
		if !costCreature.Tapped {
			t.Fatal("the untapped creature was not tapped to pay the chosen alternative cost")
		}

		engine.resolveTopOfStack(g, &TurnLog{})
		var angel *game.Permanent
		for _, permanent := range g.Battlefield {
			if permanent.Token && permanent.Controller == game.Player1 && permanent.TokenDef != nil &&
				permanent.TokenDef.Name == "Angel" {
				angel = permanent
				break
			}
		}
		if angel == nil || angel.TokenDef == nil ||
			!angel.TokenDef.HasType(types.Creature) ||
			len(angel.TokenDef.Colors) != 1 || angel.TokenDef.Colors[0] != color.White ||
			len(angel.TokenDef.Subtypes) != 1 || angel.TokenDef.Subtypes[0] != types.Angel ||
			!angel.TokenDef.Power.Exists || angel.TokenDef.Power.Val.Value != 4 ||
			!angel.TokenDef.Toughness.Exists || angel.TokenDef.Toughness.Val.Value != 4 ||
			!hasKeyword(g, angel, game.Flying) {
			t.Fatalf("created token = %#v, want a 4/4 white Angel creature token with flying", angel)
		}
		if len(g.DelayedTriggers) != 1 ||
			len(g.DelayedTriggers[0].CapturedObjectIDs) != 1 ||
			g.DelayedTriggers[0].CapturedObjectIDs[0] != angel.ObjectID {
			t.Fatalf("delayed triggers = %+v, want the next-end-step exile bound to Angel %d", g.DelayedTriggers, angel.ObjectID)
		}

		fireEndStep(t, g, engine)
		engine.resolveTopOfStack(g, &TurnLog{})
		for _, permanent := range g.Battlefield {
			if permanent.ObjectID == angel.ObjectID {
				t.Fatal("the Angel was not exiled at the beginning of the next end step")
			}
		}
	})
}
