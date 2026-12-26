package rules

import (
	"slices"
	"testing"

	"github.com/natefinch/council4/mtg/cards"
	"github.com/natefinch/council4/mtg/game"
	"github.com/natefinch/council4/mtg/game/action"
	"github.com/natefinch/council4/mtg/game/id"
	"github.com/natefinch/council4/mtg/game/mana"
	"github.com/natefinch/council4/mtg/game/zone"
)

// Source review: Mephitic Vapors, RVR 85, pinned Oracle 5731ecb5-6ddc-4452-990c-b69986367f25.
// https://api.scryfall.com/cards/20770a2a-0138-430b-a45d-96bd2e3e5b6b/rulings:
// WotC rulings (2018-10-05, 2024-01-12) confirm the debuff precedes surveil,
// dying creatures stay through resolution, later creatures are unaffected,
// and any subset may go to the graveyard.
// CR 2026-11-06, https://media.wizards.com/2026/downloads/MagicCompRules%2020261106.txt
// (linked at https://magic.wizards.com/en/rules): 701.25a,d, 401.2, 401.4,
// 404.3, 603.2c, 608.2c,f, 700.1 and 704.4 govern private ordering,
// simultaneous moves and the timing of the debuff, surveil and deaths.
func TestRecoveryMephiticVapors(t *testing.T) {
	def := cards.NewDefaultRegistry().Lookup("Mephitic Vapors")
	if def == nil {
		t.Fatal("Mephitic Vapors is missing from the default registry")
	}
	for _, binBoth := range []bool{false, true} {
		name := "KeepAndReorder"
		if binBoth {
			name = "BinBothTogether"
		}
		t.Run(name, func(t *testing.T) {
			g := game.NewGame([game.NumPlayers]game.PlayerConfig{})
			creature := addCombatPermanent(g, game.Player2, vanillaCreature("Vapors victim", 1, 1))
			watcher := addTriggeredPermanent(g, game.Player2, &game.TriggerPattern{
				Event: game.EventZoneChanged, OneOrMore: true,
				MatchFromZone: true, FromZone: zone.Library, MatchToZone: true, ToZone: zone.Graveyard,
			}, []game.Instruction{{Primitive: game.GainLife{Player: game.ControllerReference(), Amount: game.Fixed(1)}}}, nil)
			second := addCardToLibrary(g, game.Player1, vanillaCreature("Second looked-at card", 2, 2))
			first := addCardToLibrary(g, game.Player1, vanillaCreature("First looked-at card", 2, 2))
			vapors := addCardToHand(g, game.Player1, def)
			g.Players[game.Player1].ManaPool.Add(mana.C, 2)
			g.Players[game.Player1].ManaPool.Add(mana.B, 1)
			setMainPhasePriority(g, game.Player1)
			engine := NewEngine(nil)
			if !engine.applyAction(g, game.Player1, action.CastSpell(vapors, nil, 0, nil)) {
				t.Fatal("Mephitic Vapors cast failed")
			}

			var requests []game.ChoiceRequest
			agent := &controlScript{choice: func(_ PlayerObservation, request game.ChoiceRequest) []int {
				requests = append(requests, request)
				switch request.Kind {
				case game.ChoiceSurveil:
					if _, stillThere := permanentByObjectID(g, creature.ObjectID); !stillThere {
						t.Fatal("creature died before surveil")
					}
					if toughness, ok := effectiveToughness(g, creature); !ok || toughness != 0 {
						t.Fatalf("creature toughness during surveil = %d, want 0", toughness)
					}
					if binBoth {
						if request.Subject.Exists {
							return []int{1} // Baseline one-card prompt, to reproduce batching independently.
						}
						return []int{0, 1}
					}
				case game.ChoiceOrder:
					return []int{1, 0}
				}
				return request.DefaultSelection
			}}
			engine.resolveTopOfStackWithChoices(g, [game.NumPlayers]PlayerAgent{agent}, &TurnLog{})
			engine.applyStateBasedActions(g)
			if _, stillThere := permanentByObjectID(g, creature.ObjectID); stillThere ||
				!g.Players[game.Player2].Graveyard.Contains(creature.CardInstanceID) {
				t.Fatal("the creature with zero toughness did not die after resolution")
			}
			if binBoth {
				if !g.Players[game.Player1].Graveyard.Contains(first) || !g.Players[game.Player1].Graveyard.Contains(second) {
					t.Fatal("both surveilled cards did not reach the graveyard")
				}
				engine.putTriggeredAbilitiesOnStack(g)
				count := 0
				for _, obj := range g.Stack.Objects() {
					if obj.SourceID == watcher.ObjectID {
						count++
					}
				}
				if count != 1 {
					t.Fatalf("one-or-more library-to-graveyard triggers = %d, want 1", count)
				}
				return
			}
			if len(requests) != 2 || requests[0].Kind != game.ChoiceSurveil || requests[0].Subject.Exists ||
				requests[1].Kind != game.ChoiceOrder {
				var kinds []game.ChoiceKind
				for _, request := range requests {
					kinds = append(kinds, request.Kind)
				}
				t.Fatalf("want one two-card subset prompt then an order prompt; got kinds %v, library %v",
					kinds, g.Players[game.Player1].Library.All())
			}
			if got := g.Players[game.Player1].Library.All(); !slices.Equal(got, []id.ID{second, first}) {
				t.Fatalf("library = %v, want %v", got, []id.ID{second, first})
			}
		})
	}
}
