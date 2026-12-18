package rules

import (
	"reflect"
	"slices"
	"strings"
	"testing"

	"github.com/natefinch/council4/mtg/cardprogram"
	"github.com/natefinch/council4/mtg/game"
	"github.com/natefinch/council4/mtg/game/id"
	"github.com/natefinch/council4/mtg/game/zone"
)

// Source review: Ripple 4 on Surging Might (aa51adee-b343-4a03-8fa0-0d86244db5b7),
// Surging Aether (bfba9fc2-8746-4693-bb75-01b5d78f7fee), Surging Sentinels
// (264d120a-d7e2-4b9e-ac85-c66e976c577b) and Surging Flame
// (9974a543-7429-458b-a24f-c84cbffbb54d), checked at Scryfall on 2026-12-18
// (no rulings). Official CR effective 2026-11-06,
// https://media.wizards.com/2026/downloads/MagicCompRules%2020261106.txt:
// 400.7, 401.5, 601.2a–i, 608.2g, 701.20a–d and 702.60a–b. This test-local
// resolution uses the Ripple candidate and bottom rules without authoring the
// cards. Lightning Axe (90911c79-24c3-4566-b72c-02ccde083f1b) tests targets
// and its additional cost (discard a card or pay {5}); Grafdigger's Cage
// (0a135e09-b534-4836-9a10-3a9a4a9f8c53) forbids casts from the library.
func TestCastRevealedCardsForFree(t *testing.T) {
	player := game.ControllerReference()
	reference := game.ProgramReference{ID: "test/cast-revealed-cards", Version: "1"}
	program := cardprogram.Program{Reference: reference, Resolve: func(ctx cardprogram.Context) error {
		revealed, err := ctx.Execute(game.Reveal{Player: player, Amount: game.Fixed(4)})
		if err != nil {
			return err
		}
		matching := slices.DeleteFunc(slices.Clone(revealed.Cards), func(card cardprogram.FoundCard) bool {
			return card.Info.Name != "Lightning Axe"
		})
		if err := ctx.CastRevealedCardsForFree(player, matching); err != nil {
			return err
		}
		_, err = ctx.MoveCards(cardprogram.CardPlacement{Cards: revealed.Cards, Destination: zone.Library, LibraryBottom: true})
		return err
	}}
	for _, tt := range []struct {
		name                string
		discards, casts     int
		decline, prohibited bool
	}{
		{name: "both in reverse reveal order", discards: 2, casts: 2},
		{name: "decline the second", discards: 2, casts: 1, decline: true},
		{name: "second additional cost no longer payable", discards: 1, casts: 1},
		{name: "library casts prohibited", discards: 2, prohibited: true},
	} {
		t.Run(tt.name, func(t *testing.T) {
			e := revealHandEngine(t, program)
			g := game.NewGame([game.NumPlayers]game.PlayerConfig{})
			g.Turn.PriorityPlayer = game.Player2
			axe := *registryCardDef(t, "Lightning Axe")
			axe.TriggeredAbilities = []game.TriggeredAbility{{
				Trigger: game.TriggerCondition{Pattern: game.TriggerPattern{
					Event: game.EventSpellCast, Source: game.TriggerSourceSelf, SelfWasCast: true,
				}},
				Content: game.Mode{Sequence: []game.Instruction{{
					Primitive: game.GainLife{Player: player, Amount: game.Fixed(1)},
				}}}.Ability(),
			}}
			deep := addCardToLibrary(g, game.Player1, &axe)
			bottom := addCardToLibraryNamed(g, game.Player1, "Revealed fourth")
			second := addCardToLibrary(g, game.Player1, &axe)
			first := addCardToLibrary(g, game.Player1, &axe)
			top := addCardToLibraryNamed(g, game.Player1, "Revealed first")
			for range tt.discards {
				addCardToHand(g, game.Player1, registryCardDef(t, "Forest"))
			}
			addCreaturePermanent(g, game.Player2)
			target := game.PermanentTarget(addCreaturePermanent(g, game.Player2).ObjectID)
			if tt.prohibited {
				addCombatPermanent(g, game.Player2, registryCardDef(t, "Grafdigger's Cage"))
			}
			ability := game.TriggeredAbility{Content: game.Mode{Program: reference}.Ability()}
			g.Stack.Push(&game.StackObject{
				ID: g.IDGen.Next(), Kind: game.StackTriggeredAbility, Controller: game.Player1, InlineTrigger: &ability,
			})
			before := g.Clone()
			log := &TurnLog{}
			castChoices := 0
			casts := []id.ID{second, first}[:tt.casts]
			a := &controlScript{choice: func(_ PlayerObservation, req game.ChoiceRequest) []int {
				switch {
				case strings.HasPrefix(req.Prompt, "Choose the next revealed card"):
					want := []id.ID{first, second}
					if castChoices > 0 {
						want = []id.ID{first}
					}
					var got []id.ID
					for _, option := range req.Options {
						got = append(got, option.Card.Val.CardID)
					}
					if !req.Private || req.MinChoices != 0 || !slices.Equal(got, want) ||
						spellCastEventCount(g) != castChoices || g.Turn.PriorityPlayer != game.Player2 {
						t.Fatalf("cast choice %d: options %v (want %v), state or priority incorrect", castChoices, got, want)
					}
					castChoices++
					if castChoices == 1 {
						return []int{1}
					}
					if tt.decline {
						return nil
					}
					return []int{0}
				case req.Kind == game.ChoiceOrder:
					if spellCastEventCount(g) != tt.casts {
						t.Fatal("bottom placement started before all chosen cards were cast")
					}
					ordered := slices.Clone(req.DefaultSelection)
					slices.Reverse(ordered)
					return ordered
				case req.Kind == game.ChoiceTarget:
					for _, option := range req.Options {
						if slices.Equal(option.Targets, []game.Target{target}) {
							return []int{option.Index}
						}
					}
					t.Fatal("legal creature target wasn't offered for the revealed spell")
				}
				return fallbackChoice(req)
			}}
			e.resolveTopOfStackWithChoices(g, [game.NumPlayers]PlayerAgent{game.Player1: a}, log)
			wantChoices := tt.casts
			if tt.decline {
				wantChoices++
			}
			if castChoices != wantChoices || len(a.actions) != 0 || g.Turn.PriorityPlayer != game.Player2 {
				t.Fatalf("cast decisions=%d, want %d without a priority action", castChoices, wantChoices)
			}
			assertResult := func(g *game.Game) {
				t.Helper()
				var castEvents []id.ID
				for _, event := range g.Events {
					if event.Kind == game.EventSpellCast {
						if event.FromZone != zone.Library || event.Controller != game.Player1 {
							t.Fatalf("wrong cast event: %+v", event)
						}
						castEvents = append(castEvents, event.CardID)
					}
				}
				if !slices.Equal(castEvents, casts) || g.Stack.Size() != tt.casts {
					t.Fatalf("cast events %v and stack size %d, want casts %v", castEvents, g.Stack.Size(), casts)
				}
				for i, spell := range g.Stack.Objects() {
					if spell.SourceID != casts[i] || spell.Casting || spell.Copy || spell.ManaSpentToCast != 0 ||
						!slices.Equal(spell.Targets, []game.Target{target}) {
						t.Fatalf("spell %d: card=%d, mana=%d, targets=%v", i, spell.SourceID, spell.ManaSpentToCast, spell.Targets)
					}
				}
				if got := g.Players[game.Player1].Graveyard.Size(); got != tt.casts {
					t.Fatalf("discarded %d cards, want exactly one per cast (%d)", got, tt.casts)
				}
				wantLibrary := []id.ID{deep, bottom}
				for _, card := range []id.ID{second, first} {
					if !slices.Contains(casts, card) {
						wantLibrary = append(wantLibrary, card)
					}
				}
				wantLibrary = append(wantLibrary, top)
				if got := g.Players[game.Player1].Library.All(); !slices.Equal(got, wantLibrary) {
					t.Fatalf("library %v, want unrevealed card followed by ordered uncast reveals %v", got, wantLibrary)
				}
			}
			assertResult(g)
			if tt.casts == 2 {
				cursor := 0
				replay := &controlScript{choice: func(_ PlayerObservation, _ game.ChoiceRequest) []int {
					if cursor >= len(log.Choices) {
						t.Fatal("replay made an extra choice")
					}
					selected := log.Choices[cursor].Selected
					cursor++
					return selected
				}}
				replayed := &TurnLog{}
				e.resolveTopOfStackWithChoices(before, [game.NumPlayers]PlayerAgent{game.Player1: replay}, replayed)
				assertResult(before)
				if cursor != len(log.Choices) || !reflect.DeepEqual(replayed.Choices, log.Choices) {
					t.Fatal("cloned pending ability did not replay the exact cast and placement choices")
				}
			}
			if added := e.putTriggeredAbilitiesOnStack(g); added != (tt.casts > 0) || g.Stack.Size() != 2*tt.casts {
				t.Fatal("each revealed cast must generate its own self-cast trigger after the ability resolves")
			}
		})
	}
}

func TestCastRevealedCardsRejectsUnrevealedAndSkipsShuffledHandles(t *testing.T) {
	g := game.NewGame([game.NumPlayers]game.PlayerConfig{})
	e := NewEngine(nil)
	spell := simpleGainLifeInstant("Reveal candidate")
	hidden := addCardToLibrary(g, game.Player1, spell)
	addCardToLibrary(g, game.Player1, spell)
	ctx := &programContext{engine: e, game: g, obj: &game.StackObject{Controller: game.Player1}, active: true, log: &TurnLog{}}
	player := game.ControllerReference()
	result, err := ctx.Execute(game.Reveal{Player: player, Amount: game.Fixed(1)})
	if err != nil || len(result.Cards) != 1 {
		t.Fatalf("reveal = %+v, %v", result, err)
	}
	card, _ := g.GetCardInstance(hidden)
	forged := result.Cards[0]
	forged.Identity = game.ZoneCardSnapshot{CardID: hidden, ZoneVersion: card.ZoneVersion}
	if err := ctx.CastRevealedCardsForFree(player, []cardprogram.FoundCard{result.Cards[0], forged}); err == nil {
		t.Fatal("accepted a hidden same-name card mixed with a genuine reveal")
	}
	if _, err := ctx.Execute(game.ShuffleLibrary{Player: player}); err != nil {
		t.Fatal(err)
	}
	if err := ctx.CastRevealedCardsForFree(player, result.Cards); err != nil {
		t.Fatal(err)
	}
	if g.Stack.Size() != 0 || len(ctx.log.Choices) != 0 || g.Players[game.Player1].Library.Size() != 2 {
		t.Fatal("an unauthorized card was offered or cast")
	}
	revealedAgain, err := ctx.Execute(game.Reveal{Player: player, Amount: game.Fixed(1)})
	if err != nil || len(revealedAgain.Cards) != 1 {
		t.Fatalf("re-reveal = %+v, %v", revealedAgain, err)
	}
	moved, err := ctx.MoveCards(cardprogram.CardPlacement{Cards: revealedAgain.Cards, Destination: zone.Library, LibraryBottom: true})
	if err != nil || len(moved) != 1 {
		t.Fatalf("bottom placement = %+v, %v", moved, err)
	}
	if err := ctx.CastRevealedCardsForFree(player, revealedAgain.Cards); err == nil || len(ctx.log.Choices) != 0 {
		t.Fatal("bottoming a card must end that reveal's cast permission")
	}
}
