package rules

import (
	"strings"
	"testing"

	"github.com/natefinch/council4/mtg/game"
	"github.com/natefinch/council4/mtg/game/action"
	"github.com/natefinch/council4/mtg/game/cost"
	"github.com/natefinch/council4/mtg/game/id"
	"github.com/natefinch/council4/mtg/game/mana"
	"github.com/natefinch/council4/mtg/game/types"
	"github.com/natefinch/council4/mtg/game/zone"
	"github.com/natefinch/council4/opt"
)

// Source review: Stingcaster Mage, Oracle 056b651e-e0e2-4333-9235-d1ffe8fcca29,
// printing 2d8e8e5f-3bf5-490d-aa9c-9df2b26f1460; {1}{R} Creature — Human
// Wizard 2/1; Oracle: “Haste. When this creature enters, target instant or
// sorcery card in your graveyard gains flashback until end of turn. The
// flashback cost is equal to its mana cost. (You may cast that card from your
// graveyard for its flashback cost. Then exile it.)”
// https://api.scryfall.com/cards/2d8e8e5f-3bf5-490d-aa9c-9df2b26f1460/rulings
// retrieved 2026-12-23: six WotC rulings dated 2026-08-21. Official CR
// 2026-11-06, https://media.wizards.com/2026/downloads/MagicCompRules%2020261106.txt:
// read 115.1d, 115.2, 304.1, 307.1, 400.7/400.7g, 601.2a-i, 601.3, 603.2-603.3d,
// 611.2a, 514.2, and 702.34a. The ETB trigger targets as it is put on the stack;
// the chosen graveyard card is a new object when cast, and Flashback permits
// casting it for its mana cost while exiling it whenever it leaves the stack.
// The normal instant/sorcery timing restrictions still apply.
//
// Source review: Snapcaster Mage, Oracle 2bb2eda7-3b38-4c56-870f-c3218a1056f5,
// printing 22b36ad5-bf4d-436a-9c3c-fa4acd0052fe; {1}{U} Creature — Human
// Wizard 2/1; Oracle: “Flash. When this creature enters, target instant or
// sorcery card in your graveyard gains flashback until end of turn. The
// flashback cost is equal to its mana cost. (You may cast that card from your
// graveyard for its flashback cost. Then exile it.)”
// https://api.scryfall.com/cards/22b36ad5-bf4d-436a-9c3c-fa4acd0052fe/rulings
// retrieved 2026-12-23: eleven WotC rulings dated 2025-06-06. The same official
// CR 2026-11-06 passages listed above govern its matching ETB Flashback grant.
//
// Source review: Slickshot Lockpicker, Oracle e6e4ad3c-079d-429b-9f29-b9e42a1a236f,
// printing 109a9464-ce30-4747-874e-3bbf75913081; {2}{U} Creature — Human
// Rogue 2/3; Oracle: “When this creature enters, target instant or sorcery card
// in your graveyard gains flashback until end of turn. The flashback cost is
// equal to its mana cost. (You may cast that card from your graveyard for its
// flashback cost. Then exile it.) Plot {2}{U} (You may pay {2}{U} and exile
// this card from your hand. Cast it as a sorcery on a later turn without paying
// its mana cost. Plot only as a sorcery.)”
// https://api.scryfall.com/cards/109a9464-ce30-4747-874e-3bbf75913081/rulings
// retrieved 2026-12-23: fourteen WotC rulings dated 2024-04-12. The same
// Flashback passages apply; its Plot clause is governed by CR 116.2k and
// 702.170a-e, which make plotting a sorcery-speed special action paid from hand
// and allow the plotted card to be cast without paying its mana cost on a later
// turn during a main phase with the stack empty.
func TestTemporaryFlashbackGrantProbe(t *testing.T) {
	g, engine := temporaryFlashbackGame()
	def := simpleGainLifeInstant("Temporary flashback spell")
	def.ManaCost = opt.Val(cost.Mana{cost.R})
	spell := addCardToGraveyard(g, game.Player1, def)
	otherPlayer := addCardToGraveyard(g, game.Player2, def)
	source := putTemporaryFlashbackTriggerOnStack(t, g, engine, spell)
	if _, ok := destroyPermanent(g, source); !ok {
		t.Fatal("could not remove the granting creature before its trigger resolved")
	}
	engine.resolveTopOfStack(g, &TurnLog{})
	g.Players[game.Player1].ManaPool.Add(mana.R, 1)
	g.Turn.ActivePlayer = game.Player2
	g.Turn.Phase = game.PhaseCombat
	g.Turn.PriorityPlayer = game.Player1
	other := addCardToGraveyard(g, game.Player1, def)
	cast := action.CastSpellFromZone(spell, zone.Graveyard, nil, 0, nil)
	if !containsAction(engine.legalActions(g, game.Player1), cast) {
		t.Fatal("the granted instant was not offered with priority on an opponent's turn")
	}
	for _, notGranted := range []id.ID{other, otherPlayer} {
		if engine.applyAction(g, game.Player1, action.CastSpellFromZone(notGranted, zone.Graveyard, nil, 0, nil)) {
			t.Fatal("the grant leaked to a different card")
		}
	}
	if !engine.applyAction(g, game.Player1, cast) {
		t.Fatal("granted instant did not cast")
	}
	obj, _ := g.Stack.Peek()
	if !obj.Flashback || obj.ManaSpentToCast != 1 || obj.SourceZone != zone.Graveyard {
		t.Fatalf("cast did not pay for Flashback from the graveyard: %+v", obj)
	}
	engine.resolveTopOfStack(g, &TurnLog{})
	if !g.Players[game.Player1].Exile.Contains(spell) || g.Players[game.Player1].Life <= 40 {
		t.Fatal("the spell did not resolve and go to exile")
	}
}

func temporaryFlashbackGame() (*game.Game, *Engine) {
	g := game.NewGame([game.NumPlayers]game.PlayerConfig{})
	setMainPhasePriority(g, game.Player1)
	return g, NewEngine(nil)
}

func putTemporaryFlashbackTriggerOnStack(t *testing.T, g *game.Game, engine *Engine, target id.ID) id.ID {
	t.Helper()
	def := vanillaCreature("Flashback grant fixture", 2, 1)
	def.TriggeredAbilities = []game.TriggeredAbility{{
		Trigger: game.TriggerCondition{Pattern: game.TriggerPattern{
			Event: game.EventPermanentEnteredBattlefield, Source: game.TriggerSourceSelf,
		}},
		Content: game.Mode{
			Targets: []game.TargetSpec{{
				MinTargets: 1, MaxTargets: 1, Allow: game.TargetAllowCard, TargetZone: zone.Graveyard,
				Selection: opt.Val(game.Selection{
					RequiredTypesAny: []types.Card{types.Instant, types.Sorcery},
					Controller:       game.ControllerYou,
				}),
			}},
			Sequence: []game.Instruction{{Primitive: game.GrantFlashbackUntilEndOfTurn{
				Card: game.CardReference{Kind: game.CardReferenceTarget},
			}}},
		}.Ability(),
	}}
	if issues := game.ValidateCardDef(def); len(issues) != 0 {
		t.Fatalf("the triggered grant declaration does not validate: %+v", issues)
	}
	source := enterBattlefieldFromHand(t, engine, g, game.Player1, def)
	if !engine.putTriggeredAbilitiesOnStack(g) {
		t.Fatal("no grant trigger on stack")
	}
	spell, ok := g.Stack.Peek()
	if !ok || len(spell.Targets) != 1 || spell.Targets[0] != currentCardTarget(t, g, target) {
		t.Fatal("the triggered grant did not target the chosen graveyard card")
	}
	return source.ObjectID
}

func grantTemporaryFlashback(t *testing.T, g *game.Game, engine *Engine, target id.ID) {
	t.Helper()
	putTemporaryFlashbackTriggerOnStack(t, g, engine, target)
	engine.resolveTopOfStack(g, &TurnLog{})
}

func TestTemporaryFlashbackGrantLifetime(t *testing.T) {
	for _, path := range []string{"cleanup", "new object before resolution", "new object after resolution", "cast from hand", "no mana cost", "explicit zero"} {
		t.Run(path, func(t *testing.T) {
			g, engine := temporaryFlashbackGame()
			def := simpleGainLifeInstant("Graveyard incarnation")
			def.ManaCost = opt.Val(cost.Mana{cost.O(0)})
			if path == "no mana cost" {
				def.ManaCost = opt.V[cost.Mana]{}
			}
			target := addCardToGraveyard(g, game.Player1, def)
			putTemporaryFlashbackTriggerOnStack(t, g, engine, target)
			roundTrip := func() {
				if !moveCardBetweenZones(g, game.Player1, target, zone.Graveyard, zone.Exile) ||
					!moveCardBetweenZones(g, game.Player1, target, zone.Exile, zone.Graveyard) {
					t.Fatal("could not return the same physical card as a new graveyard object")
				}
			}
			if path == "new object before resolution" {
				roundTrip()
			}
			engine.resolveTopOfStack(g, &TurnLog{})
			switch path {
			case "cleanup":
				expireRuleEffects(g)
			case "new object after resolution":
				roundTrip()
			case "cast from hand":
				if !moveCardBetweenZones(g, game.Player1, target, zone.Graveyard, zone.Hand) ||
					!engine.applyAction(g, game.Player1, action.CastSpell(target, nil, 0, nil)) {
					t.Fatal("could not cast the card normally from hand")
				}
				obj, _ := g.Stack.Peek()
				engine.resolveTopOfStack(g, &TurnLog{})
				if obj.Flashback || !g.Players[game.Player1].Graveyard.Contains(target) {
					t.Fatal("a normal cast inherited the graveyard grant")
				}
				return
			}
			cast := action.CastSpellFromZone(target, zone.Graveyard, nil, 0, nil)
			want := path == "explicit zero"
			if containsAction(engine.legalActions(g, game.Player1), cast) != want || engine.applyAction(g, game.Player1, cast) != want {
				t.Fatalf("cast availability, want %t", want)
			}
		})
	}
}

func TestTemporaryFlashbackGrantSorceryTiming(t *testing.T) {
	g, engine := temporaryFlashbackGame()
	def := simpleGainLifeInstant("Sorcery timing")
	def.Types = []types.Card{types.Sorcery}
	def.ManaCost = opt.Val(cost.Mana{cost.O(0)})
	target := addCardToGraveyard(g, game.Player1, def)
	grantTemporaryFlashback(t, g, engine, target)
	cast := action.CastSpellFromZone(target, zone.Graveyard, nil, 0, nil)
	g.Turn.ActivePlayer = game.Player2
	if engine.applyAction(g, game.Player1, cast) {
		t.Fatal("Flashback allowed a sorcery on an opponent's turn")
	}
	setMainPhasePriority(g, game.Player1)
	addEffectSpellToStack(g, game.Player2, game.Draw{Amount: game.Fixed(0), Player: game.ControllerReference()}, nil)
	if engine.applyAction(g, game.Player1, cast) {
		t.Fatal("Flashback allowed a sorcery with a nonempty stack")
	}
	engine.resolveTopOfStack(g, &TurnLog{})
	if !engine.applyAction(g, game.Player1, cast) {
		t.Fatal("Flashback sorcery did not cast in its normal timing window")
	}
}

func TestTemporaryFlashbackGrantCombinedPayment(t *testing.T) {
	for _, path := range []string{"paid buyback", "declined buyback", "unaffordable buyback", "unaffordable flashback"} {
		t.Run(path, func(t *testing.T) {
			g, engine := temporaryFlashbackGame()
			def := simpleGainLifeInstant("Combined Flashback costs")
			def.ManaCost = opt.Val(cost.Mana{cost.X, cost.R})
			def.AdditionalCosts = []cost.Additional{{Kind: cost.AdditionalDiscard, Amount: 1}}
			def.StaticAbilities = []game.StaticAbility{{KeywordAbilities: []game.KeywordAbility{
				game.KickerKeyword{Cost: cost.Mana{cost.O(1)}},
				game.BuybackKeyword{AdditionalCosts: []cost.Additional{
					{Kind: cost.AdditionalSacrifice, Amount: 1, MatchPermanentType: true, PermanentType: types.Artifact},
					{Kind: cost.AdditionalPayLife, Amount: 2, ChoiceGroup: 1},
					{Kind: cost.AdditionalPayLife, Amount: 5, ChoiceGroup: 1},
				}},
			}}}
			target := addCardToGraveyard(g, game.Player1, def)
			grantTemporaryFlashback(t, g, engine, target)
			discardID := addCardToHand(g, game.Player1, vanillaCreature("Mandatory discard", 1, 1))
			var artifactID id.ID
			if path == "paid buyback" || path == "declined buyback" {
				artifactID = addBattlefieldPermanent(g, game.Player1, "Optional sacrifice", []types.Card{types.Artifact}).CardInstanceID
			}
			red := 1
			if path == "unaffordable flashback" {
				red = 0
			}
			player := g.Players[game.Player1]
			player.ManaPool.Add(mana.R, red)
			player.ManaPool.Add(mana.C, 3)
			wantBuyback := path == "paid buyback"
			wantLife := 40
			if wantBuyback {
				wantLife -= 2
			}
			cast := action.CastSpellAction{CardID: target, SourceZone: zone.Graveyard, KickerPaid: true, XValue: 2}
			agents := [game.NumPlayers]PlayerAgent{game.Player1: &authoredCopyChoiceAgent{choose: func(req game.ChoiceRequest) []int {
				if req.Kind == game.ChoicePayment && req.Prompt == "Choose spell cost" {
					for _, option := range req.Options {
						if strings.Contains(option.Label, "Buyback") == wantBuyback {
							return []int{option.Index}
						}
					}
					t.Fatal("expected cost option is missing")
				}
				return req.DefaultSelection
			}}}
			castOK := engine.applyCastSpellWithChoices(g, game.Player1, cast, agents, &TurnLog{})
			if path == "unaffordable flashback" {
				if castOK || !player.Hand.Contains(discardID) || !player.Graveyard.Contains(target) || player.ManaPool.Total() != 3 {
					t.Fatal("unpayable Flashback mutated the game")
				}
				return
			}
			if !castOK {
				t.Fatal("combined Flashback payment failed")
			}
			obj, _ := g.Stack.Peek()
			if !obj.Flashback || !obj.KickerPaid || obj.XValue != 2 || obj.ManaSpentToCast != 4 ||
				obj.BuybackPaid != wantBuyback || !player.Graveyard.Contains(discardID) ||
				player.Graveyard.Contains(artifactID) != wantBuyback || player.Life != wantLife {
				t.Fatalf("incorrect combined Flashback payment (life %d, want %d): %+v", player.Life, wantLife, obj)
			}
			engine.resolveTopOfStack(g, &TurnLog{})
			if !player.Exile.Contains(target) || player.Hand.Contains(target) {
				t.Fatal("paid buyback defeated Flashback's exile rider")
			}
		})
	}
}

func TestTemporaryFlashbackGrantCompetingRoutes(t *testing.T) {
	for _, path := range []string{"granted", "printed", "both flashback costs", "free"} {
		t.Run(path, func(t *testing.T) {
			g, engine := temporaryFlashbackGame()
			def := simpleGainLifeInstant("Multiple casting routes")
			def.ManaCost = opt.Val(cost.Mana{cost.R})
			def.Overload = opt.Val(game.OverloadAbility{Cost: cost.Mana{cost.O(0)}, SpellAbility: def.SpellAbility.Val})
			def.StaticAbilities = []game.StaticAbility{{KeywordAbilities: []game.KeywordAbility{
				game.FlashbackKeyword{Cost: cost.Mana{cost.U}},
			}}}
			target := addCardToGraveyard(g, game.Player1, def)
			grantTemporaryFlashback(t, g, engine, target)
			player := g.Players[game.Player1]
			switch path {
			case "granted":
				player.ManaPool.Add(mana.R, 1)
			case "printed":
				player.ManaPool.Add(mana.U, 1)
			case "both flashback costs":
				player.ManaPool.Add(mana.U, 1)
				player.ManaPool.Add(mana.R, 1)
			}
			g.RuleEffects = append(g.RuleEffects, game.RuleEffect{
				Kind: game.RuleEffectPlayFromZone, Controller: game.Player1, AffectedPlayer: game.PlayerYou,
				AffectedCardID: target, CastFromZone: zone.Graveyard, WithoutPayingManaCost: true,
			})
			if engine.applyCastSpellWithChoices(g, game.Player1,
				action.CastSpellAction{CardID: target, SourceZone: zone.Graveyard, Overloaded: true},
				[game.NumPlayers]PlayerAgent{}, &TurnLog{}) {
				t.Fatal("overload improperly borrowed a Flashback or free cast permission")
			}
			var agents [game.NumPlayers]PlayerAgent
			agents[game.Player1] = &authoredCopyChoiceAgent{choose: func(req game.ChoiceRequest) []int {
				if req.Kind == game.ChoicePayment && req.Prompt == "Choose spell cost" {
					if path == "both flashback costs" {
						red, blue := -1, -1
						for _, option := range req.Options {
							if strings.Contains(option.Label, "Flashback") {
								switch {
								case strings.Contains(option.Label, "{R}"):
									red = option.Index
								case strings.Contains(option.Label, "{U}"):
									blue = option.Index
								}
							}
						}
						if red == -1 || blue == -1 {
							t.Fatalf("the printed and granted Flashback costs were not both offered: %+v", req.Options)
						}
						return []int{red}
					}
					for _, option := range req.Options {
						if strings.Contains(option.Label, "Flashback") {
							return []int{option.Index}
						}
					}
					t.Fatal("payable Flashback choice was hidden behind the free cast")
				}
				return req.DefaultSelection
			}}
			play := func(state *game.Game, agents [game.NumPlayers]PlayerAgent) *TurnLog {
				t.Helper()
				log := &TurnLog{}
				if !engine.applyActionWithChoices(state, game.Player1, action.CastSpellFromZone(target, zone.Graveyard, nil, 0, nil), agents, log) {
					t.Fatal("competing graveyard route could not cast")
				}
				obj, _ := state.Stack.Peek()
				wantFlashback := path != "free"
				engine.resolveTopOfStack(state, log)
				p := state.Players[game.Player1]
				wantRemaining := 0
				if path == "both flashback costs" {
					wantRemaining = 1
					if p.ManaPool.Amount(mana.U) != 1 {
						t.Fatal("the chosen granted cost did not spend red mana")
					}
				}
				if obj.Flashback != wantFlashback || p.ManaPool.Total() != wantRemaining ||
					p.Exile.Contains(target) != wantFlashback || p.Graveyard.Contains(target) == wantFlashback {
					t.Fatal("free and Flashback casts did not keep separate cost and destination")
				}
				return log
			}
			replay := g.Clone()
			log := play(g, agents)
			cursor := 0
			agents[game.Player1] = &authoredCopyChoiceAgent{choose: func(req game.ChoiceRequest) []int {
				if cursor >= len(log.Choices) {
					t.Fatalf("unexpected replay choice: %s", req.Prompt)
				}
				selected := log.Choices[cursor].Selected
				cursor++
				return selected
			}}
			play(replay, agents)
			if cursor != len(log.Choices) || path != "free" && cursor == 0 {
				t.Fatal("the recorded route was not replayed on the cloned grant")
			}
		})
	}
}

func TestTemporaryFlashbackGrantSplitHalf(t *testing.T) {
	g, engine := temporaryFlashbackGame()
	target := addCardToGraveyard(g, game.Player1, splitCard())
	grantTemporaryFlashback(t, g, engine, target)
	g.Players[game.Player1].ManaPool.Add(mana.B, 1)
	g.Players[game.Player1].ManaPool.Add(mana.C, 1)
	cast := action.CastSpellFaceFromZone(target, zone.Graveyard, game.FaceAlternate, nil, 0, nil)
	if !containsAction(engine.legalActions(g, game.Player1), cast) || !engine.applyAction(g, game.Player1, cast) {
		t.Fatal("could not Flashback the alternate half paying only its mana cost")
	}
	engine.resolveTopOfStack(g, &TurnLog{})
	if !g.Players[game.Player1].Exile.Contains(target) || g.Players[game.Player1].Life != 42 {
		t.Fatal("the chosen half did not resolve and go to exile")
	}
}

func TestTemporaryFlashbackGrantAllTargetsIllegal(t *testing.T) {
	g, engine := temporaryFlashbackGame()
	def := stormTargetCreatureInstant()
	def.StaticAbilities = nil
	def.ManaCost = opt.Val(cost.Mana{cost.O(0)})
	target := addCardToGraveyard(g, game.Player1, def)
	creature := addCreaturePermanent(g, game.Player2)
	grantTemporaryFlashback(t, g, engine, target)
	if !engine.applyAction(g, game.Player1, action.CastSpellFromZone(target, zone.Graveyard,
		[]game.Target{game.PermanentTarget(creature.ObjectID)}, 0, nil)) {
		t.Fatal("targeted Flashback cast failed")
	}
	if _, ok := destroyPermanent(g, creature.ObjectID); !ok {
		t.Fatal("could not remove the spell's only target")
	}
	engine.resolveTopOfStack(g, &TurnLog{})
	if !g.Players[game.Player1].Exile.Contains(target) || countEventsOfKind(g.Events, game.EventSpellResolved) != 0 {
		t.Fatal("Flashback spell with no legal targets resolved or failed to exile")
	}
}

func TestTemporaryFlashbackGrantCopiesAndCounter(t *testing.T) {
	g, engine := temporaryFlashbackGame()
	def := stormGainLifeInstant()
	def.ManaCost = opt.Val(cost.Mana{cost.R})
	target := addCardToGraveyard(g, game.Player1, def)
	grantTemporaryFlashback(t, g, engine, target)
	castInstantFor(t, engine, g, game.Player1, "Earlier spell")
	engine.resolveTopOfStack(g, &TurnLog{})
	g.Players[game.Player1].ManaPool.Add(mana.R, 1)
	if !engine.applyAction(g, game.Player1, action.CastSpellFromZone(target, zone.Graveyard, nil, 0, nil)) {
		t.Fatal("storm spell did not cast using its granted Flashback")
	}
	original, _ := g.Stack.Peek()
	if !engine.putTriggeredAbilitiesOnStack(g) {
		t.Fatal("Flashback cast did not trigger storm")
	}
	storm, _ := g.Stack.Peek()
	if !isStormTrigger(storm) || storm.TriggerEvent.SpellsCastBeforeThisTurn != opt.Val(1) {
		t.Fatalf("storm did not count the one preceding cast: %+v", storm.TriggerEvent.SpellsCastBeforeThisTurn)
	}
	addEffectSpellToStack(g, game.Player3, game.CopyStackObject{
		Object: game.TargetStackObjectReference(0),
	}, []game.Target{game.StackObjectTarget(original.ID)})
	engine.resolveTopOfStack(g, &TurnLog{})
	direct, _ := g.Stack.Peek()
	if !direct.Copy || !direct.Flashback {
		t.Fatal("direct copy did not retain the original Flashback choice")
	}
	engine.resolveTopOfStack(g, &TurnLog{})
	if g.Players[game.Player1].Exile.Contains(target) || g.Players[game.Player3].Life != 41 {
		t.Fatal("the direct copy did not resolve for its controller without moving the card")
	}
	for _, branch := range []*game.Game{g, g.Clone()} {
		if !counterStackObjectWithDestination(branch, original.ID, false, game.CounteredSpellHand) ||
			!branch.Players[game.Player1].Exile.Contains(target) {
			t.Fatal("countered Flashback spell went to hand instead of exile")
		}
		engine.resolveTopOfStack(branch, &TurnLog{})
		copies := stormCopiesOf(branch, target)
		if len(copies) != 1 || spellCastEventCount(branch) != 2 {
			t.Fatalf("expected one storm copy and two casts; got %d copies and %d casts", len(copies), spellCastEventCount(branch))
		}
		if !copies[0].Flashback || copies[0].CastCopy {
			t.Fatal("storm copy lost the Flashback choice or was marked as cast")
		}
		engine.resolveTopOfStack(branch, &TurnLog{})
		if branch.Players[game.Player1].Life != 42 || !branch.Players[game.Player1].Exile.Contains(target) {
			t.Fatal("storm copy did not resolve independently of the exiled original")
		}
	}
}
