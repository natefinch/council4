package rules

import (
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

// Source review: official Wizards CR effective 2026-11-06, linked from
// https://magic.wizards.com/en/rules:
// https://media.wizards.com/2026/downloads/MagicCompRules%2020261106.txt.
// 702.81a, 118.8/9d, 601.2b/f–i: Retrace adds a land discard to a cast from
// the caster's graveyard, retaining other costs and emitting the normal cast
// event. 117.1a, 304.1 and 307.1: normal priority and timing; 608.2b/n and
// 701.6a/b: normal graveyard destinations without refunding costs; 702.40a
// and 707.10/12: stack copies aren't casts, unlike casts of card copies.
// Glamerdye's exact Oracle and WotC rulings are recorded and played in
// color_word_changes_test.go. The fixtures here test the shared routes.
func retraceFixture(kind types.Card) *game.CardDef {
	def := simpleGainLifeInstant("Retrace probe")
	def.Types = []types.Card{kind}
	def.ManaCost = opt.Val(cost.Mana{cost.U})
	def.StaticAbilities = []game.StaticAbility{game.RetraceStaticBody}
	return def
}

func TestIntrinsicRetraceTiming(t *testing.T) {
	for _, tc := range []struct {
		name                string
		kind                types.Card
		active, priority    game.PlayerID
		combat, stack, want bool
	}{
		{"instant in response on opponent's turn", types.Instant, game.Player2, game.Player1, true, true, true},
		{"instant without priority", types.Instant, game.Player2, game.Player2, true, true, false},
		{"sorcery in response", types.Sorcery, game.Player1, game.Player1, false, true, false},
		{"sorcery on opponent's turn", types.Sorcery, game.Player2, game.Player1, false, false, false},
		{"sorcery in own combat with empty stack", types.Sorcery, game.Player1, game.Player1, true, false, false},
		{"sorcery in own main with empty stack", types.Sorcery, game.Player1, game.Player1, false, false, true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			g, e := game.NewGame([game.NumPlayers]game.PlayerConfig{}), NewEngine(nil)
			setMainPhasePriority(g, tc.active)
			g.Turn.PriorityPlayer = tc.priority
			if tc.combat {
				g.Turn.Phase, g.Turn.Step = game.PhaseCombat, game.StepDeclareBlockers
			}
			if tc.stack {
				addEffectSpellToStack(g, tc.active, game.GainLife{Player: game.ControllerReference(), Amount: game.Fixed(1)}, nil)
			}
			card := addCardToGraveyard(g, game.Player1, retraceFixture(tc.kind))
			addCardToHand(g, game.Player1, sixGraveLand())
			g.Players[game.Player1].ManaPool.Add(mana.U, 1)
			cast := action.CastSpellFromZone(card, zone.Graveyard, nil, 0, nil)
			if tc.priority == game.Player1 && containsAction(e.legalActions(g, game.Player1), cast) != tc.want {
				t.Fatal("legal actions disagree with normal timing")
			}
			if e.applyAction(g, game.Player1, cast) != tc.want {
				t.Fatal("cast did not follow normal timing")
			}
		})
	}
}

func TestIntrinsicRetraceCannotCastFromAnOpponentsGraveyard(t *testing.T) {
	g, e := game.NewGame([game.NumPlayers]game.PlayerConfig{}), NewEngine(nil)
	setMainPhasePriority(g, game.Player1)
	card := addCardToGraveyard(g, game.Player2, retraceFixture(types.Instant))
	land := addCardToHand(g, game.Player1, sixGraveLand())
	player := g.Players[game.Player1]
	player.ManaPool.Add(mana.U, 1)
	cast := action.CastSpellFromZone(card, zone.Graveyard, nil, 0, nil)
	if containsAction(e.legalActions(g, game.Player1), cast) || e.applyAction(g, game.Player1, cast) ||
		!player.Hand.Contains(land) || player.ManaPool.Total() != 1 || !g.Players[game.Player2].Graveyard.Contains(card) {
		t.Fatal("retrace granted a cast from another player's graveyard or spent costs trying")
	}
}

func TestIntrinsicRetraceCombinesCosts(t *testing.T) {
	for _, tc := range []struct {
		name                             string
		kicked, blue, land, other, legal bool
	}{
		{"kicked with discard branch", true, true, true, true, true},
		{"declined kicker with mana branch", false, true, true, false, true},
		{"one land cannot pay both discards", true, true, true, false, false},
		{"nonland cannot pay retrace", true, true, false, true, false},
		{"missing blue mana", true, false, true, true, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			g, e := game.NewGame([game.NumPlayers]game.PlayerConfig{}), NewEngine(nil)
			setMainPhasePriority(g, game.Player1)
			def := retraceFixture(types.Instant)
			def.StaticAbilities = append(def.StaticAbilities, game.StaticAbility{
				KeywordAbilities: []game.KeywordAbility{game.KickerKeyword{Cost: cost.Mana{cost.G}}},
			})
			def.AdditionalCostChoices = []cost.AdditionalChoice{{Options: []cost.AdditionalChoiceOption{
				{Label: "Pay one mana", Mana: cost.Mana{cost.O(1)}},
				{Label: "Discard a card", Costs: []cost.Additional{{Kind: cost.AdditionalDiscard, Amount: 1}}},
			}}}
			card := addCardToGraveyard(g, game.Player1, def)
			if tc.land {
				addCardToHand(g, game.Player1, sixGraveLand())
			}
			if tc.other {
				addCardToHand(g, game.Player1, discardableCard("Nonland"))
			}
			player := g.Players[game.Player1]
			if tc.blue {
				player.ManaPool.Add(mana.U, 1)
			} else {
				player.ManaPool.Add(mana.C, 1)
			}
			player.ManaPool.Add(mana.G, 1)
			handSize := player.Hand.Size()
			cast := action.CastSpellFromZone(card, zone.Graveyard, nil, 0, nil)
			if tc.kicked {
				cast = action.CastKickedSpellFaceFromZone(card, zone.Graveyard, game.FaceFront, nil, 0, nil)
			}
			if containsAction(e.legalActions(g, game.Player1), cast) != tc.legal ||
				e.applyAction(g, game.Player1, cast) != tc.legal {
				t.Fatal("listed or executed cast disagrees with combined affordability")
			}
			if !tc.legal {
				if player.Hand.Size() != handSize || player.ManaPool.Total() != 2 ||
					!player.Graveyard.Contains(card) || !g.Stack.IsEmpty() || spellsCastThisTurn(g, game.Player1) != 0 {
					t.Fatal("rejected cast spent costs or moved the card")
				}
				return
			}
			spell, _ := g.Stack.Peek()
			if spell.SourceID != card || spell.SourceZone != zone.Graveyard || spell.KickerPaid != tc.kicked ||
				spell.ManaSpentToCast != 2 || spell.Escaped || spell.Flashback ||
				player.Hand.Size() != 0 || player.Graveyard.Size() != handSize {
				t.Fatal("cast did not pay the base, kicker/choice and retrace costs on their own route")
			}
		})
	}
}

func TestIntrinsicRetraceAlternativeRoutes(t *testing.T) {
	for _, name := range []string{"hand", "independent paying permission", "independent free permission", "choose retrace over free", "replace only base mana cost", "cast copy from exile"} {
		t.Run(name, func(t *testing.T) {
			g, e := game.NewGame([game.NumPlayers]game.PlayerConfig{}), NewEngine(nil)
			setMainPhasePriority(g, game.Player1)
			player := g.Players[game.Player1]
			life := player.Life
			def := retraceFixture(types.Instant)
			def.AdditionalCosts = []cost.Additional{{Kind: cost.AdditionalPayLife, Amount: 2}}
			if name == "cast copy from exile" {
				card := addCardToExile(g, game.Player1, def)
				if !e.castFreeCopyOfCard(g, game.Player1, card, [game.NumPlayers]PlayerAgent{}, &TurnLog{}) {
					t.Fatal("free cast of exiled card copy incorrectly required a land discard")
				}
				obj, _ := g.Stack.Peek()
				if !obj.CastCopy || player.Life != life-2 || spellsCastThisTurn(g, game.Player1) != 1 {
					t.Fatal("card copy did not pay its ordinary additional cost and count as a cast")
				}
				e.resolveTopOfStack(g, &TurnLog{})
				if !player.Exile.Contains(card) || player.Life != life-1 {
					t.Fatal("exiled original moved or its copy did not resolve")
				}
				return
			}

			var cast action.Action
			wantMana, wantDiscard := 1, false
			if name == "hand" {
				cast = action.CastSpell(addCardToHand(g, game.Player1, def), nil, 0, nil)
			} else {
				if name == "replace only base mana cost" {
					def.ManaCost = opt.Val(cost.Mana{cost.O(6)})
				}
				card := addCardToGraveyard(g, game.Player1, def)
				cast = action.CastSpellFromZone(card, zone.Graveyard, nil, 0, nil)
				if name != "replace only base mana cost" {
					g.RuleEffects = append(g.RuleEffects, game.RuleEffect{
						ID: g.IDGen.Next(), Duration: game.DurationPermanent,
						Kind: game.RuleEffectPlayFromZone, Controller: game.Player1, AffectedPlayer: game.PlayerYou,
						CastFromZone: zone.Graveyard, AffectedCardID: card,
						WithoutPayingManaCost: name != "independent paying permission",
					})
				}
			}
			var agents [game.NumPlayers]PlayerAgent
			switch name {
			case "independent free permission":
				wantMana = 0
				addCardToHand(g, game.Player1, sixGraveLand())
			case "choose retrace over free":
				wantDiscard = true
				addCardToHand(g, game.Player1, sixGraveLand())
				agents[game.Player1] = &authoredCopyChoiceAgent{choose: func(req game.ChoiceRequest) []int {
					if req.Prompt == "Choose spell cost" {
						for _, option := range req.Options {
							if strings.Contains(option.Label, "Retrace") {
								return []int{option.Index}
							}
						}
						t.Fatal("retrace cost was not offered alongside the free permission")
					}
					return req.DefaultSelection
				}}
			case "replace only base mana cost":
				wantMana, wantDiscard = 5, true
				addPermanentForSBA(g, game.Player1, staticAlternativeSource(types.Artifact))
				fundStaticAlternative(g, game.Player1)
				if e.applyAction(g, game.Player1, cast) {
					t.Fatal("static replacement of the mana cost waived the mandatory land discard")
				}
				addCardToHand(g, game.Player1, sixGraveLand())
			}
			if wantMana == 1 {
				player.ManaPool.Add(mana.U, 1)
			}
			handSize := player.Hand.Size()
			if !e.applyActionWithChoices(g, game.Player1, cast, agents, &TurnLog{}) {
				t.Fatal("cast failed on its chosen route")
			}
			obj, _ := g.Stack.Peek()
			if name == "hand" || wantDiscard {
				handSize--
			}
			if obj.ManaSpentToCast != wantMana || player.Life != life-2 || player.Hand.Size() != handSize {
				t.Fatal("chosen cast route lost its costs or took costs from another route")
			}
		})
	}
}

func TestIntrinsicRetraceDoesNotChangeFlashback(t *testing.T) {
	g, e := game.NewGame([game.NumPlayers]game.PlayerConfig{}), NewEngine(nil)
	setMainPhasePriority(g, game.Player1)
	def := retraceFixture(types.Instant)
	def.StaticAbilities = append(def.StaticAbilities, game.StaticAbility{
		KeywordAbilities: []game.KeywordAbility{game.FlashbackKeyword{Cost: cost.Mana{cost.U}}},
	})
	player := g.Players[game.Player1]
	player.ManaPool.Add(mana.U, 1)
	card := addCardToGraveyard(g, game.Player1, def)
	if !e.applyAction(g, game.Player1, action.CastSpellFromZone(card, zone.Graveyard, nil, 0, nil)) {
		t.Fatal("flashback was unavailable without a land to discard")
	}
	obj, _ := g.Stack.Peek()
	e.resolveTopOfStack(g, &TurnLog{})
	if !obj.Flashback || obj.ManaSpentToCast != 1 || !player.Exile.Contains(card) || player.Graveyard.Contains(card) {
		t.Fatal("the flashback cast took Retrace's cost or destination instead of its own")
	}
}

func TestIntrinsicRetraceStackCopiesAndClone(t *testing.T) {
	g, e := game.NewGame([game.NumPlayers]game.PlayerConfig{}), NewEngine(nil)
	setMainPhasePriority(g, game.Player1)
	first := addCardToHand(g, game.Player1, simpleGainLifeInstant("Prior spell"))
	if !e.applyAction(g, game.Player1, action.CastSpell(first, nil, 0, nil)) {
		t.Fatal("setup cast failed")
	}
	e.resolveTopOfStack(g, &TurnLog{})
	def := retraceFixture(types.Instant)
	def.StaticAbilities = append(def.StaticAbilities, game.StaticAbility{KeywordAbilities: game.SimpleKeywords(game.Storm)})
	def.AdditionalCosts = []cost.Additional{{Kind: cost.AdditionalDiscard, Amount: 1, SubjectKey: "other-discard"}}
	card := addCardToGraveyard(g, game.Player1, def)
	land := addCardToHand(g, game.Player1, sixGraveLand())
	other := addCardToHand(g, game.Player1, discardableCard("Other paid subject"))
	g.Players[game.Player1].ManaPool.Add(mana.U, 1)
	if !e.applyAction(g, game.Player1, action.CastSpellFromZone(card, zone.Graveyard, nil, 0, nil)) {
		t.Fatal("retrace cast failed")
	}
	for _, branch := range []*game.Game{g.Clone(), g} {
		player := branch.Players[game.Player1]
		life := player.Life
		original, _ := branch.Stack.Peek()
		if !e.putTriggeredAbilitiesOnStack(branch) {
			t.Fatal("retrace cast did not trigger storm")
		}
		e.resolveTopOfStack(branch, &TurnLog{})
		storm, _ := branch.Stack.Peek()
		if branch.Stack.Size() != 2 {
			t.Fatal("storm did not count exactly one prior cast")
		}
		direct := copyStackObject(e, branch, original)
		for _, copy := range []*game.StackObject{storm, direct} {
			if !copy.Copy || len(copy.PaidCostSubjects) != 1 || copy.PaidCostSubjects[0].Snapshot.CardID != other {
				t.Fatal("copy lost the original paid-cost choice")
			}
			e.resolveTopOfStack(branch, &TurnLog{})
			if player.Graveyard.Contains(card) {
				t.Fatal("a copy moved the physical card")
			}
		}
		e.resolveTopOfStack(branch, &TurnLog{})
		if player.Life != life+3 || spellsCastThisTurn(branch, game.Player1) != 2 ||
			!player.Graveyard.Contains(card) || !player.Graveyard.Contains(land) || !player.Graveyard.Contains(other) {
			t.Fatal("copy or replay did not preserve the cast count, payment and original destination")
		}
	}
}

func TestIntrinsicRetraceReturnsAfterCounterOrIllegalTarget(t *testing.T) {
	for _, name := range []string{"countered", "illegal target"} {
		t.Run(name, func(t *testing.T) {
			g, e := game.NewGame([game.NumPlayers]game.PlayerConfig{}), NewEngine(nil)
			setMainPhasePriority(g, game.Player1)
			player := g.Players[game.Player1]
			def := retraceFixture(types.Instant)
			def.SpellAbility.Val.Modes[0].Targets = []game.TargetSpec{{MinTargets: 1, MaxTargets: 1, Allow: game.TargetAllowPermanent}}
			card := addCardToGraveyard(g, game.Player1, def)
			for range 2 {
				target := addCombatCreaturePermanent(g, game.Player2)
				land := addCardToHand(g, game.Player1, sixGraveLand())
				player.ManaPool.Add(mana.U, 1)
				life := player.Life
				if !e.applyAction(g, game.Player1, action.CastSpellFromZone(card, zone.Graveyard,
					[]game.Target{game.PermanentTarget(target.ObjectID)}, 0, nil)) {
					t.Fatal("could not retrace (or retrace again)")
				}
				if name == "countered" {
					obj, _ := g.Stack.Peek()
					if !counterStackObject(g, obj.ID) {
						t.Fatal("could not counter the retraced spell")
					}
				} else {
					movePermanentToZone(g, target, zone.Graveyard)
					e.resolveTopOfStack(g, &TurnLog{})
				}
				if !g.Stack.IsEmpty() || player.Life != life || !player.ManaPool.IsEmpty() ||
					!player.Graveyard.Contains(card) || !player.Graveyard.Contains(land) {
					t.Fatal("nonresolving spell did not return to the graveyard with costs still paid")
				}
			}
		})
	}
}
