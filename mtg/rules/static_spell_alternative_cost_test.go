package rules

import (
	"reflect"
	"slices"
	"strings"
	"testing"

	"github.com/natefinch/council4/mtg/game"
	"github.com/natefinch/council4/mtg/game/action"
	"github.com/natefinch/council4/mtg/game/cost"
	"github.com/natefinch/council4/mtg/game/mana"
	"github.com/natefinch/council4/mtg/game/types"
	"github.com/natefinch/council4/mtg/game/zone"
	"github.com/natefinch/council4/opt"
)

// Source review: #4352; pinned Oracle and the printing rulings endpoints
// (https://api.scryfall.com/cards/<printing>/rulings) checked for:
// Fist of Suns (6fd5e591-fae8-4128-a4d3-a848c8a8ffda / 2a499b65-8a7e-4fbc-a09b-826b8454d857),
// Jodah, Archmage Eternal (8be4745e-36d8-430f-945e-c8a7fde9b4f6 / 73c18cb4-96b1-4af2-912e-974e22877ede),
// and Leyline of Mutation (caab67eb-65e7-4755-b116-6977e97f0844 / 2359b670-41f0-4ec7-8db9-3f87f7577bc3).
// All say "You may pay {W}{U}{B}{R}{G} rather than pay the mana cost for spells you cast."
// Jodah also has "Flying"; Leyline adds "If this card is in your opening hand,
// you may begin the game with it on the battlefield." Their rulings (Fist
// 2004-12-01 and 2014-02-01, Jodah 2018-04-27, Leyline 2024-09-20) confirm one
// alternative, additional costs, X=0, and any-color spending permissions.
// Official CR effective 2026-11-06, linked by https://magic.wizards.com/en/rules:
// https://media.wizards.com/2026/downloads/MagicCompRules%2020261106.txt
// (SHA-256 524f5195a1e5f54bb13c735edf399ac717a4458e2713f398d1a3e6877186b829).
// CR 103.6/103.6a (pregame placement), 113.6/604.2 (effective static ability),
// 107.3b/118.9/601.2b,f–i (fixed alternative, announce, modify, lock and pay),
// 707.10/707.12 (stack versus cast copies), and 702.40a (storm counts casts).
// Also 608.2b,g (all targets illegal; instructed casting), 702.34a (flashback's
// mandatory alternative), and 903.8 (commander tax).
// These are shared Engine fixtures only; none of the named cards are registered.
var fiveColorStaticPrice = cost.Mana{cost.W, cost.U, cost.B, cost.R, cost.G}

func staticAlternativeSource(cardType types.Card) *game.CardDef {
	return &game.CardDef{CardFace: game.CardFace{
		Name: "Alternative source", Types: []types.Card{cardType},
		StaticAbilities: []game.StaticAbility{{RuleEffects: []game.RuleEffect{{
			Kind: game.RuleEffectGrantSpellAlternativeManaCost, GrantedAlternativeManaCost: fiveColorStaticPrice,
		}}}},
	}}
}

func staticAlternativeSpell() *game.CardDef {
	return &game.CardDef{CardFace: game.CardFace{
		Name: "Six-Mana Test Sorcery", ManaCost: opt.Val(cost.Mana{cost.O(6)}), Types: []types.Card{types.Sorcery},
	}}
}

func fundStaticAlternative(g *game.Game, player game.PlayerID) {
	for _, color := range []mana.Color{mana.W, mana.U, mana.B, mana.R, mana.G} {
		g.Players[player].ManaPool.Add(color, 1)
	}
}

func requirePaidStaticAlternative(t *testing.T, g *game.Game, spent int) *game.StackObject {
	t.Helper()
	obj, ok := g.Stack.Peek()
	if !ok || obj.Kind != game.StackSpell || obj.AlternativeCost != 0 ||
		!slices.Equal(obj.GrantedAlternativeCost, fiveColorStaticPrice) || obj.ManaSpentToCast != spent ||
		spellCastEvents(g, obj.ID) != 1 {
		t.Fatalf("stack top = %+v, want the static grant paid with %d mana and one cast event", obj, spent)
	}
	return obj
}

// Source review: CR 118.6, 118.6a and 601.2f,h (2026-11-06, URL above);
// Ancestral Vision (9728dec9-d482-4c7a-8cdc-44d010dc878d), Scryfall
// /cards/9ec075ba-db56-4dcf-b1dc-fe6270b7ab36/rulings: no normal cost;
// suspend and other alternatives do not require paying that absent cost.
func TestAncestralVisionNeedsAnAlternative(t *testing.T) {
	g, e := game.NewGame([game.NumPlayers]game.PlayerConfig{}), NewEngine(nil)
	player := game.Player1
	giveMainPhasePriority(g, player)
	card := addCardToHand(g, player, registryCardDef(t, "Ancestral Vision"))
	cast := action.CastSpell(card, []game.Target{game.PlayerTarget(game.Player2)}, 0, nil)
	fundStaticAlternative(g, player)
	if containsAction(e.legalActions(g, player), cast) || e.applyAction(g, player, cast) {
		t.Fatal("offered or accepted an ordinary cast without a mana cost")
	}
	addCombatPermanent(g, player, registryCardDef(t, "Fist of Suns"))
	if !containsAction(e.legalActions(g, player), cast) || !e.applyAction(g, player, cast) {
		t.Fatal("could not cast for the granted WUBRG alternative")
	}
	requirePaidStaticAlternative(t, g, 5)
}

func TestStaticSpellAlternativeNamedPlays(t *testing.T) {
	for _, tc := range []struct {
		name    string
		kind    types.Card
		pregame bool
	}{
		{"Artifact source", types.Artifact, false},
		{"Creature source", types.Creature, false},
		{"Opening-hand enchantment", types.Enchantment, true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			g, e := game.NewGame([game.NumPlayers]game.PlayerConfig{}), NewEngine(nil)
			player := game.Player1
			card := addCardToHand(g, player, staticAlternativeSpell())
			cast := action.CastSpell(card, nil, 0, nil)
			source := staticAlternativeSource(tc.kind)
			if tc.pregame {
				source.StaticAbilities = append(source.StaticAbilities, game.StaticAbility{BeginsGameOnBattlefield: true})
			}
			if issues := game.ValidateCardDef(source); len(issues) != 0 {
				t.Fatalf("valid static declaration rejected: %v", issues)
			}
			if tc.pregame {
				sourceCard := addCardToHand(g, player, source)
				declined := g.Clone()
				e.performOpeningHandBattlefieldActions(declined, agentsAll(&recordingChoiceAgent{answer: []int{0}}))
				e.performOpeningHandBattlefieldActions(g, agentsAll(&recordingChoiceAgent{answer: []int{1}}))
				if permanentForCard(g, sourceCard) == nil {
					t.Fatal("opening-hand enchantment did not enter")
				}
				giveMainPhasePriority(declined, player)
				fundStaticAlternative(declined, player)
				if containsAction(e.legalActions(declined, player), cast) || e.applyAction(declined, player, cast) {
					t.Fatal("source granted a payment option from hand after declining pregame placement")
				}
			} else {
				addCombatPermanent(g, player, source)
			}
			giveMainPhasePriority(g, player)
			fundStaticAlternative(g, player)
			if !containsAction(e.legalActions(g, player), cast) || !e.applyAction(g, player, cast) {
				t.Fatal("unrelated {6} sorcery was not castable for {W}{U}{B}{R}{G}")
			}
			spell := requirePaidStaticAlternative(t, g, 5)
			if spell.SourceID != card || stackObjectKnownManaValue(g, spell) != opt.Val(6) || g.Players[player].ManaPool.Total() != 0 {
				t.Fatal("the choice changed the spell's mana value or did not spend the complete grant price")
			}
			e.resolveTopOfStack(g, &TurnLog{})
			if !g.Players[player].Graveyard.Contains(card) {
				t.Fatal("cast for the grant did not resolve to the ordinary destination")
			}
		})
	}
}

func TestStaticSpellAlternativeFixedX(t *testing.T) {
	g, e := game.NewGame([game.NumPlayers]game.PlayerConfig{}), NewEngine(nil)
	player := game.Player1
	giveMainPhasePriority(g, player)
	fundStaticAlternative(g, player)
	addCombatPermanent(g, player, staticAlternativeSource(types.Artifact))
	def := staticAlternativeSpell()
	def.ManaCost = opt.Val(cost.Mana{cost.O(6), cost.X})
	def.AdditionalCosts = []cost.Additional{{Kind: cost.AdditionalPayLife, AmountFromX: true}}
	card := addCardToHand(g, player, def)
	positive := action.CastSpell(card, nil, 1, nil)
	if containsAction(e.legalActions(g, player), positive) || e.applyAction(g, player, positive) {
		t.Fatal("a separate X-dependent additional cost let the fixed grant replace printed X at X>0")
	}
	zero := action.CastSpell(card, nil, 0, nil)
	if !containsAction(e.legalActions(g, player), zero) || !e.applyAction(g, player, zero) {
		t.Fatal("fixed grant was not legal at X=0")
	}
	if got := requirePaidStaticAlternative(t, g, 5).XValue; got != 0 {
		t.Fatalf("X = %d, want 0", got)
	}
}

func TestStaticSpellAlternativeLockedBeforeManaAbilities(t *testing.T) {
	g, e := game.NewGame([game.NumPlayers]game.PlayerConfig{}), NewEngine(nil)
	player := game.Player1
	giveMainPhasePriority(g, player)
	sourceDef := staticAlternativeSource(types.Artifact)
	sourceDef.ManaAbilities = []game.ManaAbility{game.TapSacrificeAnyColorManaAbility("{T}, Sacrifice this artifact: Add one mana of any color.")}
	source := addCombatPermanent(g, player, sourceDef)
	for _, color := range []mana.Color{mana.W, mana.U, mana.B, mana.R} {
		g.Players[player].ManaPool.Add(color, 1)
	}
	card := addCardToHand(g, player, staticAlternativeSpell())
	cast := action.CastSpell(card, nil, 0, nil)
	agent := &paymentManaAgent{ability: "Sacrifice this artifact"}
	if !containsAction(e.legalActions(g, player), cast) ||
		!e.applyActionWithChoices(g, player, cast, reboundKickerAgents(agent), &TurnLog{}) {
		t.Fatal("cast failed when the source sacrificed itself for the missing color")
	}
	requirePaidStaticAlternative(t, g, 5)
	if !g.Players[player].Graveyard.Contains(source.CardInstanceID) || g.Players[player].ManaPool.Total() != 0 {
		t.Fatal("the source did not leave during payment or the locked price was not paid")
	}
}

func TestStaticSpellAlternativeOtherCastRoutes(t *testing.T) {
	for _, route := range []string{
		"Paid exile any color", "Instructed paid exile", "Prepared card copy",
		"Free only exile", "Free card copy", "Flashback only", "Paid graveyard",
	} {
		t.Run(route, func(t *testing.T) {
			g, e := game.NewGame([game.NumPlayers]game.PlayerConfig{}), NewEngine(nil)
			player := game.Player1
			giveMainPhasePriority(g, player)
			addCombatPermanent(g, player, staticAlternativeSource(types.Artifact))
			if route != "Paid exile any color" {
				fundStaticAlternative(g, player)
			}
			def := staticAlternativeSpell()
			switch route {
			case "Paid exile any color":
				card := riderExileCard(g, def, game.ManaSpendAsAnyColor)
				g.Players[player].ManaPool.Add(mana.U, 5)
				cast := action.CastSpellFaceFromZone(card, zone.Exile, game.FaceFront, nil, 0, nil)
				if !containsAction(e.legalActions(g, player), cast) || !e.applyAction(g, player, cast) {
					t.Fatal("paid permission with any-color rider did not let five blue mana pay WUBRG")
				}
				if obj := requirePaidStaticAlternative(t, g, 5); obj.SourceZone != zone.Exile || obj.SourceID != card {
					t.Fatal("exile provenance was lost")
				}
			case "Instructed paid exile":
				card := addCardToExile(g, player, def)
				g.Turn.Phase, g.Turn.Step = game.PhaseBeginning, game.StepUpkeep
				cast := action.CastSpellFaceFromZone(card, zone.Exile, game.FaceFront, nil, 0, nil)
				if e.applyAction(g, player, cast) {
					t.Fatal("grant alone gave permission to cast from exile outside a main phase")
				}
				if !e.castPaidTargetedSpell(g, player, card, zone.Exile, [game.NumPlayers]PlayerAgent{}, &TurnLog{}) {
					t.Fatal("instructed paid cast could not choose the grant")
				}
				requirePaidStaticAlternative(t, g, 5)
			case "Prepared card copy":
				source := prepareCard()
				source.Alternate = opt.Val(def.CardFace)
				permanent := addCombatPermanent(g, player, source)
				permanent.Prepared = true
				cast := action.CastSpellFaceFromZone(permanent.CardInstanceID, zone.Battlefield, game.FaceAlternate, nil, 0, nil)
				if !containsAction(e.legalActions(g, player), cast) || !e.applyAction(g, player, cast) {
					t.Fatal("the prepared copy could not use the grant")
				}
				if obj := requirePaidStaticAlternative(t, g, 5); !obj.Copy || !obj.CastCopy || permanent.Prepared {
					t.Fatal("prepared copy did not count as cast or consume the designation")
				}
			case "Free only exile", "Free card copy":
				card := addCardToExile(g, player, def)
				agents := conspireTestAgent(func(req game.ChoiceRequest) []int {
					if req.Prompt == "Choose spell cost" {
						t.Fatal("a free-only route offered another base cost")
					}
					return req.DefaultSelection
				})
				copy := route == "Free card copy"
				if copy {
					if !e.castFreeCopyOfCard(g, player, card, agents, &TurnLog{}) {
						t.Fatal("could not cast free copy")
					}
				} else {
					freePlayPermission(g, card)
					cast := action.CastSpellFaceFromZone(card, zone.Exile, game.FaceFront, nil, 0, nil)
					if !containsAction(e.legalActions(g, player), cast) || !e.applyActionWithChoices(g, player, cast, agents, &TurnLog{}) {
						t.Fatal("could not use the mandatory free alternative")
					}
				}
				obj, ok := g.Stack.Peek()
				if !ok || obj.CastCopy != copy || obj.ManaSpentToCast != 0 || len(obj.GrantedAlternativeCost) != 0 ||
					spellCastEvents(g, obj.ID) != 1 || g.Players[player].ManaPool.Total() != 5 {
					t.Fatal("free alternative was replaced, took mana, or did not count as cast")
				}
			case "Flashback only":
				def.StaticAbilities = []game.StaticAbility{{
					KeywordAbilities: []game.KeywordAbility{game.FlashbackKeyword{Cost: cost.Mana{cost.O(6)}}},
				}}
				card := addCardToGraveyard(g, player, def)
				cast := action.CastSpellFaceFromZone(card, zone.Graveyard, game.FaceFront, nil, 0, nil)
				if containsAction(e.legalActions(g, player), cast) || e.applyAction(g, player, cast) {
					t.Fatal("static grant incorrectly paid for a flashback-only permission")
				}
				g.Players[player].ManaPool.Add(mana.C, 1)
				if !e.applyAction(g, player, cast) {
					t.Fatal("could not cast for the mandatory flashback cost")
				}
				obj, _ := g.Stack.Peek()
				if !obj.Flashback || len(obj.GrantedAlternativeCost) != 0 {
					t.Fatal("flashback did not remain independent of the grant")
				}
				e.resolveTopOfStack(g, &TurnLog{})
				if !g.Players[player].Exile.Contains(card) {
					t.Fatal("flashback lost its normal destination")
				}
			case "Paid graveyard":
				def.StaticAbilities = []game.StaticAbility{{
					KeywordAbilities: []game.KeywordAbility{game.FlashbackKeyword{Cost: cost.Mana{cost.O(6)}}},
				}}
				card := addCardToGraveyard(g, player, def)
				g.RuleEffects = append(g.RuleEffects, game.RuleEffect{
					ID: g.IDGen.Next(), Kind: game.RuleEffectCastFromZone, Controller: player,
					AffectedPlayer: game.PlayerYou, CastFromZone: zone.Graveyard, AffectedCardID: card,
				})
				cast := action.CastSpellFaceFromZone(card, zone.Graveyard, game.FaceFront, nil, 0, nil)
				if !containsAction(e.legalActions(g, player), cast) || !e.applyAction(g, player, cast) {
					t.Fatal("an independent graveyard permission did not allow the grant")
				}
				if requirePaidStaticAlternative(t, g, 5).Flashback {
					t.Fatal("grant counted as flashback")
				}
				e.resolveTopOfStack(g, &TurnLog{})
				if !g.Players[player].Graveyard.Contains(card) {
					t.Fatal("grant inherited flashback's exile rider")
				}
			}
		})
	}
}

func TestStaticSpellAlternativeStackCopies(t *testing.T) {
	for _, route := range []string{"Direct copy", "Storm"} {
		t.Run(route, func(t *testing.T) {
			g, e := game.NewGame([game.NumPlayers]game.PlayerConfig{}), NewEngine(nil)
			player := game.Player1
			giveMainPhasePriority(g, player)
			source := addCombatPermanent(g, player, staticAlternativeSource(types.Artifact))
			fundStaticAlternative(g, player)
			def := staticAlternativeSpell()
			if route == "Storm" {
				castInstantFor(t, e, g, player, "Earlier spell")
				e.resolveTopOfStack(g, &TurnLog{})
				def.StaticAbilities = []game.StaticAbility{{KeywordAbilities: game.SimpleKeywords(game.Storm)}}
			}
			card := addCardToHand(g, player, def)
			if !e.applyAction(g, player, action.CastSpell(card, nil, 0, nil)) {
				t.Fatal("original cast failed")
			}
			original := requirePaidStaticAlternative(t, g, 5)
			if !movePermanentToZone(g, source, zone.Graveyard) {
				t.Fatal("could not remove source after the cost was paid")
			}
			if route == "Storm" {
				e.putTriggeredAbilitiesOnStack(g)
				trigger, _ := g.Stack.Peek()
				if !isStormTrigger(trigger) || trigger.TriggerEvent.SpellsCastBeforeThisTurn != opt.Val(1) {
					t.Fatal("the granted cast did not trigger storm with the right count")
				}
			} else {
				copier := &game.CardDef{CardFace: game.CardFace{
					Name: "Copy fixture", Types: []types.Card{types.Instant}, ManaCost: opt.Val(cost.Mana{}),
					SpellAbility: opt.Val(game.Mode{
						Targets: []game.TargetSpec{{
							Allow: game.TargetAllowStackObject, MinTargets: 1, MaxTargets: 1,
							Predicate: game.TargetPredicate{StackObjectKinds: []game.StackObjectKind{game.StackSpell}},
						}},
						Sequence: []game.Instruction{{Primitive: game.CopyStackObject{Object: game.TargetStackObjectReference(0)}}},
					}.Ability()),
				}}
				copierID := addCardToHand(g, player, copier)
				if !e.applyAction(g, player, action.CastSpell(copierID, []game.Target{game.StackObjectTarget(original.ID)}, 0, nil)) {
					t.Fatal("could not cast the copying spell")
				}
			}
			e.resolveTopOfStack(g, &TurnLog{})
			copy, ok := g.Stack.Peek()
			if !ok || copy.ID == original.ID || !copy.Copy || copy.CastCopy || spellCastEvents(g, copy.ID) != 0 ||
				!slices.Equal(copy.GrantedAlternativeCost, fiveColorStaticPrice) || spellsCastEarlierThisTurn(g) != 2 ||
				g.Players[player].ManaPool.Total() != 0 {
				t.Fatal("non-cast copy lost the recorded choice, attempted payment, or counted as cast")
			}
		})
	}
}

func TestStaticSpellAlternativeCommandTax(t *testing.T) {
	def := greenCommanderWithCost()
	def.ManaCost = opt.Val(cost.Mana{cost.O(6)})
	g, e := newCommanderCastGame(def), NewEngine(nil)
	player := g.Players[game.Player1]
	giveMainPhasePriority(g, player.ID)
	addCombatPermanent(g, player.ID, staticAlternativeSource(types.Artifact))
	player.CommanderCastCount = 1
	fundStaticAlternative(g, player.ID)
	cast := action.CastCommanderSpell(player.CommanderInstanceID, nil, 0, nil)
	if containsAction(e.legalActions(g, player.ID), cast) || e.applyAction(g, player.ID, cast) {
		t.Fatal("the grant waived commander tax")
	}
	player.ManaPool.Add(mana.C, 2)
	if !containsAction(e.legalActions(g, player.ID), cast) || !e.applyAction(g, player.ID, cast) {
		t.Fatal("the command-zone spell could not pay the grant plus the tax")
	}
	if obj := requirePaidStaticAlternative(t, g, 7); obj.SourceZone != zone.Command || player.CommanderCastCount != 2 {
		t.Fatal("cast did not keep command-zone provenance and history")
	}
}

func TestStaticSpellAlternativeCounterAndFizzle(t *testing.T) {
	for _, route := range []string{"Countered", "Fizzled"} {
		t.Run(route, func(t *testing.T) {
			g, e := game.NewGame([game.NumPlayers]game.PlayerConfig{}), NewEngine(nil)
			player := game.Player1
			giveMainPhasePriority(g, player)
			addCombatPermanent(g, player, staticAlternativeSource(types.Artifact))
			fundStaticAlternative(g, player)
			target := addCreaturePermanent(g, player)
			def := staticAlternativeSpell()
			def.SpellAbility = opt.Val(game.Mode{
				Targets:  []game.TargetSpec{{Allow: game.TargetAllowPermanent, MinTargets: 1, MaxTargets: 1}},
				Sequence: []game.Instruction{{Primitive: game.GainLife{Player: game.ControllerReference(), Amount: game.Fixed(2)}}},
			}.Ability())
			card := addCardToHand(g, player, def)
			life := g.Players[player].Life
			if !e.applyAction(g, player, action.CastSpell(card, []game.Target{game.PermanentTarget(target.ObjectID)}, 0, nil)) {
				t.Fatal("targeted grant payment failed")
			}
			obj := requirePaidStaticAlternative(t, g, 5)
			if route == "Countered" {
				if !counterStackObject(g, obj.ID) {
					t.Fatal("countering the spell failed")
				}
			} else {
				if !movePermanentToZone(g, target, zone.Graveyard) {
					t.Fatal("removing the only target failed")
				}
				e.resolveTopOfStack(g, &TurnLog{})
			}
			if !g.Players[player].Graveyard.Contains(card) || g.Players[player].Life != life ||
				g.Players[player].ManaPool.Total() != 0 {
				t.Fatal("the grant changed the destination, refunded mana or let the spell resolve")
			}
		})
	}
}

func TestStaticSpellAlternativeScopeAndTiming(t *testing.T) {
	player, opponent := game.Player1, game.Player2
	g, e := game.NewGame([game.NumPlayers]game.PlayerConfig{}), NewEngine(nil)
	fundStaticAlternative(g, player)
	fundStaticAlternative(g, opponent)
	source := addCombatPermanent(g, player, staticAlternativeSource(types.Artifact))
	cast := action.CastSpell(addCardToHand(g, player, staticAlternativeSpell()), nil, 0, nil)
	otherCast := action.CastSpell(addCardToHand(g, opponent, staticAlternativeSpell()), nil, 0, nil)
	assertCast := func(g *game.Game, who game.PlayerID, proposed action.Action, want bool) {
		t.Helper()
		if got := containsAction(e.legalActions(g, who), proposed); got != want {
			t.Fatalf("listed = %t, want %t", got, want)
		}
		if got := e.applyAction(g.Clone(), who, proposed); got != want {
			t.Fatalf("accepted = %t, want %t", got, want)
		}
	}
	giveMainPhasePriority(g, opponent)
	assertCast(g, opponent, otherCast, false)
	giveMainPhasePriority(g, player)
	assertCast(g, player, cast, true)
	g.Turn.Phase, g.Turn.Step = game.PhaseBeginning, game.StepUpkeep
	assertCast(g, player, cast, false)
	g.ContinuousEffects = append(g.ContinuousEffects, game.ContinuousEffect{
		ID: g.IDGen.Next(), Layer: game.LayerControl, Duration: game.DurationPermanent,
		AffectedObjectID: source.ObjectID, NewController: opt.Val(opponent),
	})
	giveMainPhasePriority(g, player)
	assertCast(g, player, cast, false)
	giveMainPhasePriority(g, opponent)
	assertCast(g, opponent, otherCast, true)
	stillActive := g.Clone()
	addResolvedAbilityEffect(g, source, game.ContinuousEffect{RemoveAllAbilities: true})
	assertCast(g, opponent, otherCast, false)
	source, _ = permanentByObjectID(stillActive, source.ObjectID)
	if !movePermanentToZone(stillActive, source, zone.Graveyard) {
		t.Fatal("could not move the source off the battlefield")
	}
	assertCast(stillActive, opponent, otherCast, false)
}

func TestStaticSpellAlternativeCombinedCostsAndReplay(t *testing.T) {
	g, e := game.NewGame([game.NumPlayers]game.PlayerConfig{}), NewEngine(nil)
	player := game.Player1
	giveMainPhasePriority(g, player)
	fundStaticAlternative(g, player)
	addCombatPermanent(g, player, staticAlternativeSource(types.Artifact))
	def := staticAlternativeSpell()
	def.AdditionalCosts = []cost.Additional{{Kind: cost.AdditionalPayLife, Amount: 1}}
	def.AdditionalCostChoices = []cost.AdditionalChoice{{Options: []cost.AdditionalChoiceOption{
		{Label: "Pay mana and 2 life", Mana: cost.Mana{cost.O(1)}, Costs: []cost.Additional{{Kind: cost.AdditionalPayLife, Amount: 2}}},
		{Label: "Pay 4 life", Costs: []cost.Additional{{Kind: cost.AdditionalPayLife, Amount: 4}}},
	}}}
	def.StaticAbilities = []game.StaticAbility{{KeywordAbilities: []game.KeywordAbility{game.KickerKeyword{Cost: cost.Mana{cost.O(2)}}}}}
	card := addCardToHand(g, player, def)
	cast := action.AnnounceSpell(action.CastSpellAction{CardID: card, SourceZone: zone.Hand, KickerPaid: true})
	addCombatPermanent(g, player, &game.CardDef{CardFace: game.CardFace{
		Name: "Spell fee and discount", Types: []types.Card{types.Enchantment},
		StaticAbilities: []game.StaticAbility{{RuleEffects: []game.RuleEffect{
			{Kind: game.RuleEffectCostModifier, AffectedPlayer: game.PlayerYou, CostModifier: game.CostModifier{Kind: game.CostModifierSpell, GenericIncrease: 2}},
			{Kind: game.RuleEffectCostModifier, AffectedPlayer: game.PlayerYou, CostModifier: game.CostModifier{Kind: game.CostModifierSpell, GenericReduction: 1}},
		}}},
	}})
	if containsAction(e.legalActions(g, player), cast) || e.applyAction(g, player, cast) {
		t.Fatal("the base grant price alone paid a kicked, taxed spell")
	}
	// WUBRG + {2} kicker + {1} choice + {2} increase - {1} reduction.
	g.Players[player].ManaPool.Add(mana.C, 4)
	life := g.Players[player].Life
	replayGame := g.Clone()
	play := func(g *game.Game, choose func(game.ChoiceRequest) []int) *TurnLog {
		t.Helper()
		log := &TurnLog{}
		if !e.applyActionWithChoices(g, player, cast, conspireTestAgent(choose), log) {
			t.Fatal("combined costs were not payable")
		}
		obj := requirePaidStaticAlternative(t, g, 9)
		cloned, _ := g.Clone().Stack.Peek()
		if !obj.KickerPaid || !slices.Equal(cloned.GrantedAlternativeCost, fiveColorStaticPrice) ||
			g.Players[player].Life != life-3 || g.Players[player].ManaPool.Total() != 0 {
			t.Fatal("wrong kicked choice, mandatory life cost, adjusted mana, or cloned record")
		}
		return log
	}
	choseGrant := false
	log := play(g, func(req game.ChoiceRequest) []int {
		if req.Prompt == "Choose spell cost" {
			for _, option := range req.Options {
				if strings.Contains(option.Label, "Granted alternative cost + Pay mana and 2 life") {
					choseGrant = true
					return []int{option.Index}
				}
			}
		}
		return req.DefaultSelection
	})
	at := 0
	replayed := play(replayGame, func(game.ChoiceRequest) []int {
		if at >= len(log.Choices) {
			t.Fatal("unexpected replay choice")
		}
		record := log.Choices[at]
		at++
		return record.Selected
	})
	if !choseGrant || !reflect.DeepEqual(log.Choices, replayed.Choices) {
		t.Fatal("cost choice was not recorded and replayed")
	}
}

func TestStaticSpellAlternativeExclusiveChoices(t *testing.T) {
	for _, choose := range []string{"Normal cost", "Printed alternative", "Granted alternative cost"} {
		t.Run(choose, func(t *testing.T) {
			g, e := game.NewGame([game.NumPlayers]game.PlayerConfig{}), NewEngine(nil)
			player := game.Player1
			giveMainPhasePriority(g, player)
			addCombatPermanent(g, player, staticAlternativeSource(types.Artifact))
			fundStaticAlternative(g, player)
			g.Players[player].ManaPool.Add(mana.C, 1)
			def := staticAlternativeSpell()
			def.AlternativeCosts = []cost.Alternative{{
				Label: "Printed alternative", ManaCost: opt.Val(cost.Mana{cost.O(1)}),
				AdditionalCosts: []cost.Additional{{Kind: cost.AdditionalPayLife, Amount: 2}},
			}}
			card := addCardToHand(g, player, def)
			life := g.Players[player].Life
			agents := conspireTestAgent(func(req game.ChoiceRequest) []int {
				if req.Prompt == "Choose spell cost" {
					if len(req.Options) != 3 {
						t.Fatalf("expected exactly three mutually exclusive base choices, got %v", req.Options)
					}
					for _, option := range req.Options {
						if option.Label == choose {
							return []int{option.Index}
						}
					}
					t.Fatalf("missing %q from %v", choose, req.Options)
				}
				return req.DefaultSelection
			})
			if !e.applyActionWithChoices(g, player, action.CastSpell(card, nil, 0, nil), agents, &TurnLog{}) {
				t.Fatal("could not choose base payment")
			}
			obj, _ := g.Stack.Peek()
			wantSpend, wantAlt, wantLife := 6, cost.AlternativeIndex(0), life
			if choose == "Printed alternative" {
				wantSpend, wantAlt, wantLife = 1, 1, life-2
			} else if choose == "Granted alternative cost" {
				requirePaidStaticAlternative(t, g, 5)
				wantSpend = 5
			}
			if obj.ManaSpentToCast != wantSpend || obj.AlternativeCost != wantAlt || g.Players[player].Life != wantLife ||
				(choose != "Granted alternative cost" && len(obj.GrantedAlternativeCost) != 0) {
				t.Fatal("another option's price or cost choice leaked into the cast")
			}
		})
	}
}
