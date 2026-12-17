package rules

import (
	"slices"
	"testing"

	"github.com/natefinch/council4/mtg/cardprogram"
	"github.com/natefinch/council4/mtg/game"
	"github.com/natefinch/council4/mtg/game/action"
	"github.com/natefinch/council4/mtg/game/color"
	"github.com/natefinch/council4/mtg/game/compare"
	"github.com/natefinch/council4/mtg/game/cost"
	"github.com/natefinch/council4/mtg/game/mana"
	"github.com/natefinch/council4/mtg/game/types"
	"github.com/natefinch/council4/mtg/game/zone"
	"github.com/natefinch/council4/opt"
)

// Source review: Dragon Fangs, Scales, Wings, and Shadow (pinned corpus
// 6da9ced0; exact Oracle revisions and individual rulings are recorded in the
// retained dragon_aura_returns_test.go). Wizards CR 2026-11-06: 113.6m,
// 202.3, 303.4i, 400.7, 603.5, 603.6a, 603.10. This unregistered fixture
// proves their shared graveyard trigger and specified non-targeting Aura entry.
func TestGraveyardEntryTriggerReturnsAuraAttached(t *testing.T) {
	const owner = game.Player2
	def, engine := graveyardEntryAuraFixture(t)
	for _, tc := range []struct {
		name        string
		manaValue   int
		entrantType types.Card
		decline     bool
		protect     bool
		leave       bool
		reincarnate bool
		divert      bool
		suppress    bool
	}{
		{name: "accept exact shrouded entrant", manaValue: 6, entrantType: types.Creature},
		{name: "below threshold", manaValue: 5, entrantType: types.Creature},
		{name: "noncreature", manaValue: 6, entrantType: types.Artifact},
		{name: "decline", manaValue: 6, entrantType: types.Creature, decline: true},
		{name: "protected entrant", manaValue: 6, entrantType: types.Creature, protect: true},
		{name: "entrant left", manaValue: 6, entrantType: types.Creature, leave: true},
		{name: "source changed incarnation before priority", manaValue: 6, entrantType: types.Creature, reincarnate: true},
		{name: "replacement diverts entry", manaValue: 6, entrantType: types.Creature, divert: true},
		{name: "creature entry cannot trigger abilities in graveyards", manaValue: 6, entrantType: types.Creature, suppress: true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			g := game.NewGame([game.NumPlayers]game.PlayerConfig{})
			if tc.suppress {
				addCombatPermanent(g, owner, creatureEnteringSuppressorDef())
			}
			source := addCardToGraveyard(g, owner, def)
			version := g.CardInstances[source].ZoneVersion
			late := addCardToHand(g, owner, def)
			otherHost := addCombatPermanent(g, owner, vanillaCreature("Other legal host", 2, 2))
			entrantDef := vanillaCreature("Entering fixture", 3, 3)
			entrantDef.Types = []types.Card{tc.entrantType}
			entrantDef.ManaCost = opt.Val(cost.Mana{cost.O(tc.manaValue)})
			entrantDef.StaticAbilities = []game.StaticAbility{game.ShroudStaticBody}
			if tc.protect {
				entrantDef.StaticAbilities = append(entrantDef.StaticAbilities, game.StaticAbility{
					KeywordAbilities: []game.KeywordAbility{game.ProtectionKeyword{FromColors: []color.Color{color.Green}}},
				})
			}
			entrantCard := addCardToHand(g, game.Player1, entrantDef)
			g.Players[game.Player1].ManaPool.Add(mana.C, tc.manaValue)
			setMainPhasePriority(g, game.Player1)
			if !engine.applyAction(g, game.Player1, action.CastSpell(entrantCard, nil, 0, nil)) {
				t.Fatal("could not cast entry fixture")
			}
			log := &TurnLog{}
			engine.resolveTopOfStack(g, log)
			entrant := permanentForCard(g, entrantCard)
			if entrant == nil {
				t.Fatal("entrant spell did not reach the battlefield")
			}
			if !moveCardBetweenZonesWithPlacement(g, owner, late, zone.Hand, zone.Graveyard, false) {
				t.Fatal("could not add the identical late source")
			}
			if tc.reincarnate {
				if !moveCardBetweenZonesWithPlacement(g, owner, source, zone.Graveyard, zone.Exile, false) ||
					!moveCardBetweenZonesWithPlacement(g, owner, source, zone.Exile, zone.Graveyard, false) {
					t.Fatal("could not change the source's incarnation")
				}
				g = g.Clone()
			}
			agent := &graveyardEntryChoiceAgent{t: t, accept: !tc.decline}
			agents := [game.NumPlayers]PlayerAgent{owner: agent}
			placed := engine.putTriggeredAbilitiesOnStackWithChoices(g, agents, log)
			if tc.manaValue < 6 || tc.entrantType != types.Creature || tc.suppress {
				if placed || !g.Stack.IsEmpty() || !g.Players[owner].Graveyard.Contains(source) {
					t.Fatal("ineligible or suppressed entry triggered the Aura")
				}
				return
			}
			trigger, _ := g.Stack.Peek()
			if !placed || g.Stack.Size() != 1 || trigger.Kind != game.StackTriggeredAbility ||
				trigger.Controller != owner || trigger.SourceCardID != source || trigger.SourceZone != zone.Graveyard ||
				trigger.SourceZoneVersion != version || trigger.TriggerEvent.PermanentID != entrant.ObjectID ||
				len(trigger.Targets) != 0 || agent.asked != 0 {
				t.Fatalf("wrong trigger identity, target, or choice timing: %+v", trigger)
			}
			if tc.leave && !movePermanentToZone(g, entrant, zone.Exile) {
				t.Fatal("could not remove the entrant before the Aura returned")
			}
			if tc.divert {
				g.ReplacementEffects = append(g.ReplacementEffects, game.ReplacementEffect{
					MatchEvent: game.EventZoneChanged, MatchFromZone: true, FromZone: zone.Graveyard,
					MatchToZone: true, ToZone: zone.Battlefield, ReplaceToZone: zone.Exile,
				})
			}
			resolutionStart := len(g.Events)
			engine.resolveTopOfStackWithChoices(g, agents, log)
			if agent.asked != 1 || !g.Players[owner].Graveyard.Contains(late) || len(otherHost.Attachments) != 0 {
				t.Fatal("resolution did not ask exactly once or affected an unrelated object")
			}
			returned := permanentForCard(g, source)
			if tc.decline || tc.protect || tc.leave || tc.reincarnate || tc.divert {
				wantZone := zone.Graveyard
				if tc.divert {
					wantZone = zone.Exile
				}
				if got, _ := cardZone(g, source); returned != nil || got != wantZone {
					t.Fatalf("source ended in %v, want %v", got, wantZone)
				}
				if !tc.divert {
					for _, event := range g.Events[resolutionStart:] {
						if event.CardID == source && (event.Kind == game.EventZoneChanged || event.Kind == game.EventPermanentEnteredBattlefield) {
							t.Fatal("refused Aura entry emitted a move or entry event")
						}
					}
				}
				return
			}
			if returned == nil || returned.Controller != owner || !returned.AttachedTo.Exists ||
				returned.AttachedTo.Val != entrant.ObjectID || !slices.Contains(entrant.Attachments, returned.ObjectID) {
				t.Fatalf("the exact Aura did not enter attached to the exact entrant: %+v", returned)
			}
			if !engine.putTriggeredAbilitiesOnStackWithChoices(g, agents, log) || g.Stack.Size() != 1 {
				t.Fatal("the Aura's own intervening-if ETB did not see its attachment at entry")
			}
			observer, _ := g.Stack.Peek()
			if observer.SourceID != returned.ObjectID {
				t.Fatal("the attached Aura's ETB was not the captured trigger")
			}
		})
	}
}

func graveyardEntryAuraFixture(t *testing.T) (*game.CardDef, *Engine) {
	t.Helper()
	ref := game.ProgramReference{ID: "test/graveyard-entry-aura", Version: "1"}
	program := cardprogram.Program{Reference: ref, Resolve: func(ctx cardprogram.Context) error {
		selected, err := ctx.Ask(game.ChoiceRequest{
			Kind: game.ChoiceMay, Player: ctx.View().Source().Controller, Prompt: "Return the Aura?",
			Options:    []game.ChoiceOption{{Index: 0, Label: "No"}, {Index: 1, Label: "Yes"}},
			MinChoices: 1, MaxChoices: 1, DefaultSelection: []int{0},
		})
		if err != nil || len(selected) != 1 || selected[0] == 0 {
			return err
		}
		_, err = ctx.Execute(game.PutOnBattlefield{
			Source:          game.CardBattlefieldSource(game.CardReference{Kind: game.CardReferenceSource}),
			EntryAttachedTo: opt.Val(game.EventPermanentReference()),
		})
		return err
	}}
	catalog, err := cardprogram.NewCatalog([]cardprogram.Program{program})
	if err != nil {
		t.Fatal(err)
	}
	creature := game.Selection{RequiredTypes: []types.Card{types.Creature}}
	def := &game.CardDef{CardFace: game.CardFace{
		Name: "Graveyard Entry Aura", Types: []types.Card{types.Enchantment}, Subtypes: []types.Sub{types.Aura},
		Colors: []color.Color{color.Green},
		StaticAbilities: []game.StaticAbility{game.EnchantStaticAbility(&game.TargetSpec{
			Allow: game.TargetAllowPermanent, Selection: opt.Val(creature),
		})},
		TriggeredAbilities: []game.TriggeredAbility{{
			ZoneOfFunction: zone.Graveyard,
			Trigger: game.TriggerCondition{Type: game.TriggerWhen, Pattern: game.TriggerPattern{
				Event: game.EventPermanentEnteredBattlefield,
				SubjectSelection: game.Selection{
					RequiredTypes: []types.Card{types.Creature},
					ManaValue:     opt.Val(compare.Int{Op: compare.GreaterOrEqual, Value: 6}),
				},
			}},
			Content: game.Mode{Program: ref}.Ability(),
		}, {
			Trigger: game.TriggerCondition{
				Type:    game.TriggerWhen,
				Pattern: game.TriggerPattern{Event: game.EventPermanentEnteredBattlefield, Source: game.TriggerSourceSelf},
				InterveningCondition: opt.Val(game.Condition{
					Object: opt.Val(game.SourceAttachedPermanentReference()), ObjectMatches: opt.Val(creature),
				}),
			},
			Content: game.Mode{Sequence: []game.Instruction{{
				Primitive: game.GainLife{Amount: game.Fixed(1), Player: game.ControllerReference()},
			}}}.Ability(),
		}},
	}}
	if issues := game.ValidateCardDef(def); len(issues) != 0 {
		t.Fatalf("graveyard entry fixture not admitted: %+v", issues)
	}
	return def, NewEngineWithPrograms(nil, catalog)
}

type graveyardEntryChoiceAgent struct {
	simPassPolicy
	t      *testing.T
	accept bool
	asked  int
}

func (a *graveyardEntryChoiceAgent) ChooseChoice(_ PlayerObservation, request game.ChoiceRequest) []int {
	if request.Kind != game.ChoiceMay {
		a.t.Fatalf("unexpected choice for a specified non-targeting attachment: %+v", request)
	}
	a.asked++
	if a.accept {
		return []int{1}
	}
	return []int{0}
}
