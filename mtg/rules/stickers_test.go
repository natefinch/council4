package rules

import (
	"fmt"
	"math/rand/v2"
	"slices"
	"testing"

	"github.com/natefinch/council4/mtg/cardprogram"
	"github.com/natefinch/council4/mtg/game"
	"github.com/natefinch/council4/mtg/game/action"
	"github.com/natefinch/council4/mtg/game/color"
	"github.com/natefinch/council4/mtg/game/cost"
	"github.com/natefinch/council4/mtg/game/counter"
	"github.com/natefinch/council4/mtg/game/id"
	"github.com/natefinch/council4/mtg/game/mana"
	"github.com/natefinch/council4/mtg/game/types"
	"github.com/natefinch/council4/mtg/game/zone"
	"github.com/natefinch/council4/opt"
)

// Source review: Aerialephant (UNF 2, Oracle 20046568-b067-49fb-93b4-2ee86421f14b,
// printing 1a2f4abd-089e-4015-a207-8a62616668b1) pinned corpus 6da9ced0… and
// Scryfall agree on {3}{W}, 3/2 Elephant Performer with flying and “When
// Aerialephant enters, you get {TK}, then you may put a sticker on a nonland
// permanent you own.” The printing's /rulings response is empty. SUNF 23
// (Ancestral Hot Dog Minotaur) supplies Ancestral, Flying (3 TK) and 1/4
// (2 TK); SUNF 7 (Carnival Elephant Meteor) supplies 4/1 (2 TK).
// Official CR effective 2026-11-06,
// https://media.wizards.com/2026/downloads/MagicCompRules%2020261106.pdf:
// 103.2d, 107.17a, 111.7, 123.1–9, 400.2, 406.3, 603.2–3, 608.2d,
// 613.1c/f, 613.4b, 613.7k, 702.9 and 704.5d govern access, payment,
// nontargeted resolution, characteristic layers and independent lifetimes.
// This test-only spell shape proves the Engine route without registering or
// authoring Aerialephant as a production card.
func newStickerScenario(t *testing.T, sheets ...game.StickerSheet) (*game.Game, *Engine, *game.CardDef) {
	t.Helper()
	ref := game.ProgramReference{ID: "test/sticker-placement", Version: "1"}
	controller := game.ControllerReference()
	catalog, err := cardprogram.NewCatalog([]cardprogram.Program{{Reference: ref, Resolve: func(ctx cardprogram.Context) error {
		if _, err := ctx.Execute(game.AddPlayerCounter{
			Amount: game.Fixed(1), Player: controller, CounterKind: counter.Ticket,
		}); err != nil {
			return err
		}
		_, err := ctx.PutSticker(controller, game.BattlefieldGroup(game.Selection{ExcludedTypes: []types.Card{types.Land}}))
		return err
	}}})
	if err != nil {
		t.Fatal(err)
	}
	def := &game.CardDef{CardFace: game.CardFace{
		Name: "Sticker placement probe", ManaCost: opt.Val(cost.Mana{cost.O(3), cost.W}),
		Colors: []color.Color{color.White}, Types: []types.Card{types.Creature},
		Subtypes: []types.Sub{types.Elephant, types.Performer},
		Power:    opt.Val(game.PT{Value: 3}), Toughness: opt.Val(game.PT{Value: 2}),
		StaticAbilities: []game.StaticAbility{stickerFlyingBody()},
		TriggeredAbilities: []game.TriggeredAbility{{
			Text: "When this creature enters, you get {TK}, then you may put a sticker on a nonland permanent you own.",
			Trigger: game.TriggerCondition{Type: game.TriggerWhen, Pattern: game.TriggerPattern{
				Event: game.EventPermanentEnteredBattlefield, Source: game.TriggerSourceSelf,
			}},
			Content: game.Mode{Program: ref}.Ability(),
		}},
	}}
	var cfg [game.NumPlayers]game.PlayerConfig
	cfg[0].Stickers = game.StickerSetup{Sheets: sheets, Limited: true}
	engine := NewEngineWithPrograms(rand.New(rand.NewPCG(1, 2)), catalog)
	return engine.NewGame(cfg), engine, def
}

func stickerFlyingBody() game.StaticAbility {
	body, _ := game.KeywordStaticBody(game.Flying)
	return body
}

func stickerSheet(defs ...game.Sticker) game.StickerSheet {
	return game.StickerSheet{ID: "SUNF 23", Stickers: defs}
}

func stickerChoiceAgents(t *testing.T, recipient id.ID, slot, word int) [game.NumPlayers]PlayerAgent {
	t.Helper()
	agents := simPassPolicies()
	agents[0] = &controlScript{choice: func(_ PlayerObservation, req game.ChoiceRequest) []int {
		switch req.Prompt {
		case "Choose a permanent to put a sticker on, or decline.":
			for _, option := range req.Options {
				if option.Card.Val.CardID == recipient {
					return []int{option.Index}
				}
			}
			t.Fatalf("permanent %d was not offered: %+v", recipient, req.Options)
		case "Choose a sticker to place, or decline.":
			if slot < 0 {
				return nil
			}
			for _, option := range req.Options {
				if option.Sticker.Val.ID.Slot == slot {
					return []int{option.Index}
				}
			}
			t.Fatalf("sticker slot %d was not offered: %+v", slot, req.Options)
		case "Choose the permanent's new name.":
			return []int{word}
		}
		return req.DefaultSelection
	}}
	return agents
}

func castStickerProbe(t *testing.T, g *game.Game, e *Engine, def *game.CardDef, agents [game.NumPlayers]PlayerAgent) *TurnLog {
	t.Helper()
	setMainPhasePriority(g, game.Player1)
	p := g.Players[0]
	before := p.TicketCounters
	probe := addCardToHand(g, game.Player1, def)
	p.ManaPool.Add(mana.C, 3)
	p.ManaPool.Add(mana.W, 1)
	if !e.applyAction(g, game.Player1, action.CastSpell(probe, nil, 0, nil)) || !p.ManaPool.IsEmpty() {
		t.Fatal("probe did not cast for exactly {3}{W}")
	}
	log := &TurnLog{}
	e.resolveTopOfStackWithChoices(g, agents, log)
	entered := g.Battlefield[len(g.Battlefield)-1]
	if entered.CardInstanceID != probe || !hasKeyword(g, entered, game.Flying) || p.TicketCounters != before {
		t.Fatal("casting did not produce the flyer with its ticket trigger still pending")
	}
	if !e.putTriggeredAbilitiesOnStackWithChoices(g, agents, log) {
		t.Fatal("self-entry trigger did not go onto the stack")
	}
	trigger, _ := g.Stack.Peek()
	if trigger.SourceID != entered.ObjectID || len(trigger.Targets) != 0 || len(log.Choices) != 0 || p.TicketCounters != before {
		t.Fatal("sticker or ticket moved before the untargeted trigger resolved")
	}
	e.resolveTopOfStackWithChoices(g, agents, log)
	return log
}

func TestUnfinityStickerPlacement(t *testing.T) {
	for _, test := range []struct {
		name                 string
		start, slot, balance int
		unaffordable         bool
	}{
		{"new ticket pays exact printed cost", 1, 1, 0, false},
		{"decline keeps newly earned ticket", 1, -1, 2, false},
		{"unaffordable sticker omitted", 0, -1, 1, true},
	} {
		t.Run(test.name, func(t *testing.T) {
			g, e, def := newStickerScenario(t, stickerSheet(
				game.Sticker{Kind: game.StickerName, Text: "Ancestral"},
				game.Sticker{Kind: game.StickerPowerToughness, TicketCost: 2, Power: 1, Toughness: 4},
			))
			g.Players[0].TicketCounters = test.start
			ours := addCombatPermanent(g, game.Player1, creatureDef("Owned Bear"))
			ours.Controller = game.Player2
			theirs := addCombatPermanent(g, game.Player2, creatureDef("Borrowed Bear"))
			theirs.Controller = game.Player1
			land := addCombatPermanent(g, game.Player1, &game.CardDef{CardFace: game.CardFace{Name: "Land Creature", Types: []types.Card{types.Land, types.Creature}}})
			agents := stickerChoiceAgents(t, ours.CardInstanceID, test.slot, 0)
			log := castStickerProbe(t, g, e, def, agents)
			if len(log.Choices) != 2 || len(log.Choices[0].Request.Options) != 2 {
				t.Fatalf("recipient and sticker choices = %+v", log.Choices)
			}
			for _, option := range log.Choices[0].Request.Options {
				if option.Card.Val.CardID == theirs.CardInstanceID || option.Card.Val.CardID == land.CardInstanceID || len(option.Targets) != 0 {
					t.Fatalf("illegal recipient or target offered: %+v", option)
				}
			}
			options := log.Choices[1].Request.Options
			if offered := len(options) == 2; offered == test.unaffordable {
				t.Fatalf("paid option offered = %v with starting balance %d", offered, test.start)
			}
			if balance := g.Players[0].TicketCounters; balance != test.balance || g.Players[1].TicketCounters != 0 {
				t.Fatalf("ticket balance = %d (other controller %d), want %d", balance, g.Players[1].TicketCounters, test.balance)
			}
			if test.slot == 1 {
				if len(ours.Stickers) != 1 || ours.Stickers[0].ID.Slot != 1 || effectivePower(g, ours) != 1 {
					t.Fatalf("paid sticker did not change the owned, opponent-controlled recipient: %+v", ours.Stickers)
				}
				var ticketEvents []game.Event
				for _, event := range g.Events {
					if event.CounterKind == counter.Ticket && (event.Kind == game.EventCountersAdded || event.Kind == game.EventCountersRemoved) {
						ticketEvents = append(ticketEvents, event)
					}
				}
				if len(ticketEvents) != 2 || ticketEvents[0].Kind != game.EventCountersAdded ||
					ticketEvents[1].Kind != game.EventCountersRemoved || ticketEvents[1].PreviousCounterAmount != 2 || ticketEvents[1].Amount != 2 {
					t.Fatalf("ticket gain and spend did not occur in order: %+v", ticketEvents)
				}
			} else if len(ours.Stickers) != 0 {
				t.Fatal("declining placed a sticker")
			}
		})
	}
}

func TestUnfinityStickerIdentityAndPublicZoneRoutes(t *testing.T) {
	g, e, def := newStickerScenario(t, stickerSheet(
		game.Sticker{Kind: game.StickerName, Text: "Ancestral"},
		game.Sticker{Kind: game.StickerName, Text: "Ancestral"}, // Same text, separate physical identifiers.
	))
	recipientDef := creatureDef("Owned Bear")
	recipientDef.ManaCost = opt.Val(cost.Mana{cost.O(1)})
	recipientDef.StaticAbilities = []game.StaticAbility{{
		Text: "You may cast this card from your graveyard.", ZoneOfFunction: zone.Graveyard,
		RuleEffects: []game.RuleEffect{{Kind: game.RuleEffectCastFromZone, AffectedSource: true, AffectedPlayer: game.PlayerYou, CastFromZone: zone.Graveyard}},
	}}
	original := addCombatPermanent(g, game.Player1, recipientDef)
	cid := original.CardInstanceID
	original.Controller = game.Player2
	agents := stickerChoiceAgents(t, cid, 0, 0)
	var wordChoices int
	agents[1] = &controlScript{choice: func(_ PlayerObservation, req game.ChoiceRequest) []int {
		if req.Prompt != "Choose the permanent's new name." {
			return req.DefaultSelection
		}
		wordChoices++
		return []int{1}
	}}
	castStickerProbe(t, g, e, def, agents)
	if wordChoices != 1 || permanentEffectiveName(g, original) != "Owned Ancestral Bear" {
		t.Fatal("recipient controller did not choose the layer-3 insertion point")
	}
	copyDef, _ := permanentCopyDef(g, original)
	token, ok := createTokenPermanent(g, game.Player1, copyDef)
	if !ok || permanentEffectiveName(g, token) != "Owned Bear" || len(token.Stickers) != 0 {
		t.Fatal("permanent copy inherited the name sticker")
	}
	if !movePermanentToZone(g, original, zone.Graveyard) {
		t.Fatal("failed to move stickered object into a public zone")
	}
	graveyard := NewObservation(g, game.Player2).Graveyard(game.Player1)
	if len(graveyard) != 1 || graveyard[0].Name != "Owned Ancestral Bear" || len(graveyard[0].Stickers) != 1 {
		t.Fatalf("graveyard did not expose the retained sticker: %+v", graveyard)
	}
	if offered, _ := availableStickers(g, game.Player1); len(offered) != 1 || offered[0].Sticker.Val.ID.Slot != 1 {
		t.Fatal("graveyard sticker was reusable, or a same-text sticker was wrongly excluded")
	}
	setMainPhasePriority(g, game.Player1)
	g.Players[0].ManaPool.Add(mana.C, 1)
	if !e.applyAction(g, game.Player1, action.CastSpellFromZone(cid, zone.Graveyard, nil, 0, nil)) {
		t.Fatal("stickered spell was not cast from its graveyard")
	}
	spell, _ := g.Stack.Peek()
	if def, ok := stackSpellCharacteristicsDef(g, spell); !ok || def.Name != "Owned Ancestral Bear" {
		t.Fatal("sticker not effective on the physical spell")
	}
	clone := g.Clone()
	if !attemptCounterUncounterableScenarioSpell(t, e, clone, game.Player2, spell) || len(clone.CardStickers[cid]) != 1 {
		t.Fatal("countered spell did not retain sticker on new graveyard object in clone")
	}
	if g.CardStickers[cid][0].Timestamp == clone.CardStickers[cid][0].Timestamp {
		t.Fatal("countering did not refresh the sticker timestamp independently of the original branch")
	}
	copy := game.NewStackObjectCopy(spell, g.IDGen.Next())
	if _, ok := prepareStackSpellCopy(g, spell, copy, nil); !ok {
		t.Fatal("spell copy could not be made")
	}
	g.Stack.Push(copy)
	e.resolveTopOfStack(g, &TurnLog{})
	copyToken := g.Battlefield[len(g.Battlefield)-1]
	if !copyToken.Token || permanentEffectiveName(g, copyToken) != "Owned Bear" || len(copyToken.Stickers) != 0 {
		t.Fatal("stack copy carried the original spell's sticker")
	}
	e.resolveTopOfStack(g, &TurnLog{})
	returned := g.Battlefield[len(g.Battlefield)-1]
	if returned.CardInstanceID != cid || returned.ObjectID == original.ObjectID ||
		permanentEffectiveName(g, returned) != "Owned Ancestral Bear" || len(g.CardStickers[cid]) != 0 {
		t.Fatal("sticker did not follow the physical card to its new permanent incarnation")
	}
	if !movePermanentToZone(g, returned, zone.Hand) {
		t.Fatal("failed to move stickered object to hidden zone")
	}
	if offered, _ := availableStickers(g, game.Player1); len(offered) != 2 || len(g.CardStickers[cid]) != 0 ||
		!slices.ContainsFunc(NewObservation(g, game.Player1).Hand(), func(view CardView) bool {
			return view.CardInstanceID == cid && view.Name == "Owned Bear" && len(view.Stickers) == 0
		}) {
		t.Fatal("hand transition did not strip and release the sticker")
	}
}

func TestUnfinityStickerLayersAndFaceDownVisibility(t *testing.T) {
	flying := stickerFlyingBody()
	g, e, def := newStickerScenario(t, stickerSheet(
		game.Sticker{Kind: game.StickerName, Text: "Ancestral"},
		game.Sticker{Kind: game.StickerAbility, Text: "Flying", TicketCost: 3, Abilities: []game.Ability{&flying}},
		game.Sticker{Kind: game.StickerPowerToughness, TicketCost: 2, Power: 1, Toughness: 4},
		game.Sticker{Kind: game.StickerPowerToughness, TicketCost: 2, Power: 4, Toughness: 1},
		game.Sticker{Kind: game.StickerArt, Text: "Hot dog"},
	))
	g.Players[0].TicketCounters = 3
	p := addCombatPermanent(g, game.Player1, creatureDef("Unrevealed Beast"))
	cid := p.CardInstanceID
	for slot := range 5 {
		castStickerProbe(t, g, e, def, stickerChoiceAgents(t, cid, slot, 1))
	}
	addCountersToPermanent(g, p, counter.PlusOnePlusOne, 1)
	if !hasKeyword(g, p, game.Flying) || effectivePower(g, p) != 5 {
		t.Fatal("sticker ability or latest base P/T did not apply before the counter")
	}
	obj := &game.StackObject{Controller: game.Player2, Targets: []game.Target{game.PermanentTarget(p.ObjectID)}}
	r := newEffectResolver(e, g, obj, simPassPolicies(), &TurnLog{})
	before := p.Stickers[0].Timestamp
	if !handleTurnFaceDown(r, game.TurnFaceDown{Object: game.TargetPermanentReference(0)}).succeeded {
		t.Fatal("failed to turn stickered creature face down")
	}
	view := NewObservation(g, game.Player2).permanentView(p)
	if view.Name != "Ancestral" || len(view.FaceDownCards) != 0 || !view.FaceDown ||
		!hasKeyword(g, p, game.Flying) || view.Power != 5 || view.Toughness != 2 ||
		len(view.Stickers) != 5 || view.Stickers[4].Kind != game.StickerArt || p.Stickers[0].Timestamp <= before {
		t.Fatalf("face-down object did not retain only its public sticker effects: %+v", view)
	}
	if !movePermanentToZone(g, p, zone.Exile) {
		t.Fatal("exile move failed")
	}
	g.Players[0].Exile.SetFaceDown(cid, true)
	exile := NewObservation(g, game.Player2).Exile(game.Player1)
	if len(exile) != 1 || exile[0].Name != "" || len(exile[0].Stickers) != 5 {
		t.Fatalf("face-down exile disclosed hidden identity or stripped visible markers: %+v", exile)
	}
}

func TestUnfinityStickerAbilityLayerAffectsDeathTrigger(t *testing.T) {
	// SUNF 21 (Demonic Tourist Laser): {TK}{TK}{TK} — When this permanent
	// dies, you get seven {TK}.
	death := &game.TriggeredAbility{
		Text: "When this permanent dies, you get seven {TK}.",
		Trigger: game.TriggerCondition{Type: game.TriggerWhen, Pattern: game.TriggerPattern{
			Event: game.EventPermanentDied, Source: game.TriggerSourceSelf,
		}},
		Content: game.Mode{Sequence: []game.Instruction{{Primitive: game.AddPlayerCounter{
			Amount: game.Fixed(7), Player: game.ControllerReference(), CounterKind: counter.Ticket,
		}}}}.Ability(),
	}
	g, e, def := newStickerScenario(t, stickerSheet(
		game.Sticker{Kind: game.StickerAbility, Text: death.Text, TicketCost: 3, Abilities: []game.Ability{death}},
	))
	g.Players[0].TicketCounters = 2
	p := addCombatPermanent(g, game.Player1, creatureDef("Witness Beast"))
	castStickerProbe(t, g, e, def, stickerChoiceAgents(t, p.CardInstanceID, 0, 0))
	clone := g.Clone()
	clone.ContinuousEffects = append(clone.ContinuousEffects, game.ContinuousEffect{
		Layer: game.LayerAbility, AffectedObjectID: p.ObjectID, RemoveAllAbilities: true,
		Timestamp: game.Timestamp(clone.IDGen.Next()),
	})
	for _, test := range []struct {
		name string
		game *game.Game
		want int
	}{{"granted", g, 7}, {"removed", clone, 0}} {
		t.Run(test.name, func(t *testing.T) {
			p, _ := permanentByObjectID(test.game, p.ObjectID)
			if !movePermanentToZone(test.game, p, zone.Graveyard) {
				t.Fatal("failed to move stickered permanent to graveyard")
			}
			if e.putTriggeredAbilitiesOnStackWithChoices(test.game, simPassPolicies(), &TurnLog{}) {
				e.resolveTopOfStack(test.game, &TurnLog{})
			}
			if balance := test.game.Players[0].TicketCounters; balance != test.want {
				t.Fatalf("ticket balance after death = %d, want %d", balance, test.want)
			}
		})
	}
}

func TestUnfinityStickerConstructedAccessAndTokenLifetime(t *testing.T) {
	var cfg [game.NumPlayers]game.PlayerConfig
	for i := range 10 {
		cfg[0].Stickers.Sheets = append(cfg[0].Stickers.Sheets, game.StickerSheet{
			ID: fmt.Sprint(i), Stickers: []game.Sticker{{Kind: game.StickerName, Text: fmt.Sprintf("Word%d", i)}},
		})
	}
	newGame := func() *game.Game {
		return NewEngine(rand.New(rand.NewPCG(29, 11))).NewGame(cfg)
	}
	g, other := newGame(), newGame()
	revealed := NewObservation(g, game.Player2).PlayerState(game.Player1).StickerSheets
	offered, _ := availableStickers(g, game.Player1)
	replayed, _ := availableStickers(other, game.Player1)
	if len(revealed) != 3 || len(offered) != 3 || len(replayed) != 3 {
		t.Fatalf("Constructed revealed %d sheets and offered %d/%d slots, want 3", len(revealed), len(offered), len(replayed))
	}
	for i, option := range offered {
		if option.Sticker.Val != revealed[i][0] || option.Sticker.Val != replayed[i].Sticker.Val {
			t.Fatal("offers did not match revealed and reproducibly selected sheets")
		}
	}
	g, e, def := newStickerScenario(t, stickerSheet(game.Sticker{Kind: game.StickerArt, Text: "Hot dog"}))
	token, ok := createTokenPermanent(g, game.Player1, creatureDef("Stickered Token"))
	if !ok {
		t.Fatal("could not create token")
	}
	agents := stickerChoiceAgents(t, token.CardInstanceID, 0, 0)
	castStickerProbe(t, g, e, def, agents)
	if !movePermanentToZone(g, token, zone.Graveyard) || len(g.CardStickers[token.ObjectID]) != 1 {
		t.Fatal("the sticker did not follow the token until state-based cleanup")
	}
	if offered, _ := availableStickers(g, game.Player1); len(offered) != 0 {
		t.Fatal("token's sticker released before the token ceased to exist")
	}
	e.applyStateBasedActions(g)
	if offered, _ := availableStickers(g, game.Player1); len(offered) != 1 || len(g.CardStickers[token.ObjectID]) != 0 {
		t.Fatal("token's sticker did not become usable after the token ceased to exist")
	}
}

func TestUnfinityStickerResolvingCastAndCopyRoutes(t *testing.T) {
	g, e, def := newStickerScenario(t, stickerSheet(game.Sticker{Kind: game.StickerName, Text: "Ancestral"}))
	body := creatureDef("Cast Beast")
	body.ManaCost = opt.Val(cost.Mana{cost.O(5)})
	body.TriggeredAbilities = []game.TriggeredAbility{{
		Text: "When you cast this spell, you get {TK}.",
		Trigger: game.TriggerCondition{Type: game.TriggerWhen, Pattern: game.TriggerPattern{
			Event: game.EventSpellCast, Source: game.TriggerSourceSelf, SelfWasCast: true,
		}},
		Content: game.Mode{Sequence: []game.Instruction{{Primitive: game.AddPlayerCounter{
			Amount: game.Fixed(1), Player: game.ControllerReference(), CounterKind: counter.Ticket,
		}}}}.Ability(),
	}}
	p := addCombatPermanent(g, game.Player1, body)
	cid := p.CardInstanceID
	agents := stickerChoiceAgents(t, cid, 0, 0)
	castStickerProbe(t, g, e, def, agents)
	if !movePermanentToZone(g, p, zone.Exile) {
		t.Fatal("exile move failed")
	}
	card, _ := g.GetCardInstance(cid)
	cast := action.CastSpellAction{CardID: cid, SourceZone: zone.Exile, Face: game.FaceFront}
	tickets := g.Players[0].TicketCounters
	for _, copyCard := range []bool{true, false} {
		if !e.castFreeOptionWithCopy(g, g.Players[0], game.Player1, card, cast, false, copyCard, agents, &TurnLog{}) {
			t.Fatalf("free cast (copy %v) failed", copyCard)
		}
		spell, _ := g.Stack.Peek()
		if !e.putTriggeredAbilitiesOnStackWithChoices(g, agents, &TurnLog{}) {
			t.Fatal("a cast, including a cast card copy, must fire the printed cast trigger")
		}
		e.resolveTopOfStackWithChoices(g, agents, &TurnLog{})
		tickets++
		view := NewObservation(g, game.Player2).stackObjectView(spell)
		if copyCard {
			if view.Name != body.Name || len(view.Stickers) != 0 || !g.Players[0].Exile.Contains(cid) {
				t.Fatal("copy-cast acquired the original card's sticker or consumed the original")
			}
		} else {
			if view.Name != "Ancestral Cast Beast" || len(view.Stickers) != 1 {
				t.Fatal("actual free cast dropped the sticker")
			}
			resolveStormTriggerFor(e, g, spell, 1)
			copySpell, _ := g.Stack.Peek()
			copyView := NewObservation(g, game.Player2).stackObjectView(copySpell)
			if !copySpell.Copy || copyView.Name != body.Name || len(copyView.Stickers) != 0 {
				t.Fatal("storm copy acquired the physical source's sticker")
			}
			if e.putTriggeredAbilitiesOnStackWithChoices(g, agents, &TurnLog{}) {
				t.Fatal("storm copy fired a cast-only trigger")
			}
			e.resolveTopOfStack(g, &TurnLog{})
		}
		e.resolveTopOfStack(g, &TurnLog{})
	}
	if g.Players[0].TicketCounters != tickets {
		t.Fatal("cast triggers did not resolve exactly once for each actual cast")
	}
	if permanent := permanentByCardID(g, cid); permanent == nil || permanentEffectiveName(g, permanent) != "Ancestral Cast Beast" {
		t.Fatal("actual resolving-cast card lost its sticker upon entry")
	}
}

func TestUnfinityStickerMutateAndSplit(t *testing.T) {
	g, e, def := newStickerScenario(t, stickerSheet(
		game.Sticker{Kind: game.StickerName, Text: "Ancestral"},
		game.Sticker{Kind: game.StickerArt, Text: "Hot dog"},
	))
	target := addCombatPermanent(g, game.Player1, mutateTargetCard())
	mutatorDef := mutateCard()
	mutatorDef.StaticAbilities = append(mutatorDef.StaticAbilities, game.StaticAbility{
		ZoneOfFunction: zone.Graveyard,
		RuleEffects:    []game.RuleEffect{{Kind: game.RuleEffectCastFromZone, AffectedSource: true, AffectedPlayer: game.PlayerYou, CastFromZone: zone.Graveyard}},
	})
	mutator := addCombatPermanent(g, game.Player1, mutatorDef)
	mutatorID, targetID := mutator.CardInstanceID, target.CardInstanceID
	castStickerProbe(t, g, e, def, stickerChoiceAgents(t, targetID, 0, 1))
	castStickerProbe(t, g, e, def, stickerChoiceAgents(t, mutatorID, 1, 0))
	if !movePermanentToZone(g, mutator, zone.Graveyard) {
		t.Fatal("could not prepare stickered mutate source")
	}
	g.Players[0].ManaPool.Add(mana.G, 1)
	cast := action.CastMutateSpellFromZone(mutatorID, zone.Graveyard, target.ObjectID)
	if !e.applyAction(g, game.Player1, cast) {
		t.Fatal("could not cast stickered mutating creature from graveyard")
	}
	agents := [game.NumPlayers]PlayerAgent{game.Player1: &choiceOnlyAgent{choices: [][]int{{0}, {1}}}}
	log := &TurnLog{}
	e.resolveTopOfStackWithChoices(g, agents, log)
	merged, ok := permanentByObjectID(g, target.ObjectID)
	if !ok || permanentEffectiveName(g, merged) != "Mutating Ancestral Beast" ||
		len(merged.Stickers) != 2 || len(g.CardStickers[mutatorID]) != 0 {
		t.Fatal("mutate did not combine both sticker cohorts on the existing object")
	}
	e.setReplacementChoiceContext(g, agents, log)
	defer g.ClearChoiceContext()
	if !movePermanentToZone(g, merged, zone.Graveyard) {
		t.Fatal("could not split merged permanent")
	}
	if len(g.CardStickers[targetID]) != 2 || len(g.CardStickers[mutatorID]) != 0 {
		t.Fatal("the owner did not keep both stickers together on the selected lower component")
	}
}
