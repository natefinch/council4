package rules

import (
	"slices"
	"testing"

	"github.com/natefinch/council4/mtg/game"
	"github.com/natefinch/council4/mtg/game/action"
	"github.com/natefinch/council4/mtg/game/cost"
	"github.com/natefinch/council4/mtg/game/id"
	"github.com/natefinch/council4/mtg/game/mana"
	"github.com/natefinch/council4/mtg/game/types"
	"github.com/natefinch/council4/mtg/game/zone"
	"github.com/natefinch/council4/mtg/rules/payment"
	"github.com/natefinch/council4/opt"
)

// Source review: pinned Oracle corpus 6da9ced0e19bd384771ab8f14051cc45a8dc90302082b875fa6e039d2399a1b4.
// Broken Fall (Oracle 79791c7f-dd33-406a-8c2e-6b722abd5161, printing
// d43f5349-a3f8-492d-a835-24a9f948741c) and Molting Skin (Oracle
// 8262dbb3-7abb-4de8-9a1d-edee71906a10, printing f0797186-01ae-4de0-b188-7fc3079b2800)
// are green {2}{G} Enchantments with the same text:
// “Return this enchantment to its owner's hand: Regenerate target creature.”
// https://api.scryfall.com/cards/d43f5349-a3f8-492d-a835-24a9f948741c/rulings
// https://api.scryfall.com/cards/f0797186-01ae-4de0-b188-7fc3079b2800/rulings
// Both exact-printing rulings lists were empty.
// Official CR effective November 6, 2026, linked at https://magic.wizards.com/en/rules:
// https://media.wizards.com/2026/downloads/MagicCompRules%2020261106.txt
// SHA-256 524f5195a1e5f54bb13c735edf399ac717a4458e2713f398d1a3e6877186b829.
// 602.2a–b and 601.2c,h put the ability on the stack, choose the target and
// pay the cost. 700.7 binds "this enchantment" by identity, not by current
// type. 400.3 and 400.7 send the source to its owner's hand as a
// new object. The ability exists independently of its source (113.7a);
// it rechecks the target (608.2b) and creates a regeneration shield (701.19a).
func TestReturnSourceActivationCostRegenerates(t *testing.T) {
	for _, name := range []string{"Broken Fall", "Molting Skin"} {
		t.Run(name, func(t *testing.T) {
			g := game.NewGame([game.NumPlayers]game.PlayerConfig{})
			engine := NewEngine(nil)
			// Earlier permanent with the same characteristics, even the same name.
			def := returnSourceRegenerationFixture(name)
			other := addCombatPermanent(g, game.Player1, def)
			source := addCombatPermanent(g, game.Player1, def)
			owner := game.Player1
			if name == "Molting Skin" {
				owner = game.Player2
				source.Owner = owner
				g.CardInstances[source.CardInstanceID].Owner = owner
			}
			oldZoneVersion := g.CardInstances[source.CardInstanceID].ZoneVersion
			target := addCombatPermanent(g, game.Player2, &game.CardDef{CardFace: game.CardFace{
				Name:      "Target Creature",
				Types:     []types.Card{types.Creature},
				Power:     opt.Val(game.PT{Value: 2}),
				Toughness: opt.Val(game.PT{Value: 2}),
			}})
			setMainPhasePriority(g, game.Player1)

			act := action.ActivateAbility(source.ObjectID, 0, []game.Target{game.PermanentTarget(target.ObjectID)}, 0)
			if !containsAction(engine.legalActions(g, game.Player1), act) {
				t.Fatal("self-return activation not offered")
			}
			if !engine.applyAction(g, game.Player1, act) {
				t.Fatal("self-return activation rejected")
			}
			if !g.Players[owner].Hand.Contains(source.CardInstanceID) ||
				owner != game.Player1 && g.Players[game.Player1].Hand.Contains(source.CardInstanceID) {
				t.Fatalf("source was not returned during activation; other enchantment returned=%v",
					g.Players[game.Player1].Hand.Contains(other.CardInstanceID))
			}
			if g.CardInstances[source.CardInstanceID].ZoneVersion != oldZoneVersion+1 {
				t.Fatal("return did not advance the source card's zone identity")
			}
			if _, ok := g.PermanentByID(source.ObjectID); ok {
				t.Fatal("old source permanent is still on the battlefield")
			}
			if _, ok := g.PermanentByID(other.ObjectID); !ok {
				t.Fatal("payment removed the other enchantment")
			}
			if g.Stack.Size() != 1 || target.RegenerationShields != 0 {
				t.Fatal("activation should put the ability on the stack without regenerating yet")
			}
			engine.resolveTopOfStack(g, &TurnLog{})
			if target.RegenerationShields != 1 {
				t.Fatalf("target regeneration shields = %d, want 1", target.RegenerationShields)
			}
		})
	}
}

func TestReturnSourceActivationCostRejectsSubstitute(t *testing.T) {
	g := game.NewGame([game.NumPlayers]game.PlayerConfig{})
	def := returnSourceRegenerationFixture("Self-return fixture")
	other := addCombatPermanent(g, game.Player1, def)
	source := addCombatPermanent(g, game.Player1, def)
	req := payment.AbilityRequest{
		PlayerID: game.Player1, Source: source, AdditionalCosts: def.ActivatedAbilities[0].AdditionalCosts,
	}
	planner := paymentOrch.planner(g)
	request := payment.ForAbility(req)
	options := planner.Options(request, payment.Partial{}, payment.Step{Kind: payment.StepComponent})
	if len(options) != 1 || !slices.Equal(options[0].Component.Objects, []id.ID{source.ObjectID}) {
		t.Fatalf("offered payment = %v, want only the source", options)
	}
	for _, substitute := range []id.ID{other.ObjectID, source.CardInstanceID} {
		fixed := payment.Partial{Components: map[int]payment.ComponentChoice{0: {Objects: []id.ID{substitute}, Finished: true}}}
		if _, ok, _ := planner.Complete(request, fixed); ok {
			t.Fatalf("accepted substitute %v instead of source object %v", substitute, source.ObjectID)
		}
	}
	req.Source, req.SourceCardID = nil, source.CardInstanceID
	if _, ok, _ := planner.Complete(payment.ForAbility(req), payment.Partial{}); ok {
		t.Fatal("a source card ID without a battlefield source object paid the cost")
	}

	if !movePermanentToZone(g, source, zone.Hand) {
		t.Fatal("could not move the original source to hand")
	}
	g.Players[game.Player1].Hand.Remove(source.CardInstanceID)
	reentered, ok := createCardPermanentFaceWithOptions(NewEngine(nil), g, g.CardInstances[source.CardInstanceID],
		game.Player1, zone.Hand, game.FaceFront, nil, permanentCreationOptions{}, [game.NumPlayers]PlayerAgent{}, nil)
	if !ok || reentered.ObjectID == source.ObjectID {
		t.Fatal("source card did not reenter as a new object")
	}
	if _, ok, _ := planner.Complete(request, payment.Partial{}); ok {
		t.Fatal("the old source's activation tried to use the new incarnation")
	}
	req.Source = reentered
	options = planner.Options(payment.ForAbility(req), payment.Partial{}, payment.Step{Kind: payment.StepComponent})
	if len(options) != 1 || !slices.Equal(options[0].Component.Objects, []id.ID{reentered.ObjectID}) {
		t.Fatalf("offered payment = %v, want the new activation's source object", options)
	}
}

func TestReturnSourceActivationCostCombinedReplay(t *testing.T) {
	for _, branch := range []string{"return-source", "pay-life-instead"} {
		t.Run(branch, func(t *testing.T) {
			g, engine := game.NewGame([game.NumPlayers]game.PlayerConfig{}), NewEngine(nil)
			setMainPhasePriority(g, game.Player1)
			payer := g.Players[game.Player1]
			const loose = "Return an enchantment you control"
			def := &game.CardDef{CardFace: game.CardFace{
				Name:  "Combined return fixture",
				Types: []types.Card{types.Enchantment},
				ActivatedAbilities: []game.ActivatedAbility{{
					ManaCost: opt.Val(cost.Mana{cost.O(1)}),
					AdditionalCosts: []cost.Additional{
						{Kind: cost.AdditionalReturnToHand, RequireSource: true, ChoiceGroup: 1},
						{Kind: cost.AdditionalPayLife, Amount: 2, ChoiceGroup: 1},
						{Kind: cost.AdditionalReturnToHand, Text: loose, MatchPermanentType: true, PermanentType: types.Enchantment},
					},
					Content: game.Mode{Sequence: []game.Instruction{{Primitive: game.GainLife{
						Amount: game.Fixed(1), Player: game.ControllerReference(),
					}}}}.Ability(),
				}},
			}}
			source := addCombatPermanent(g, game.Player1, def)
			act := action.ActivateAbility(source.ObjectID, 0, nil, 0)

			// With mana but no spare enchantment or life the source cannot pay
			// both return components.
			payer.ManaPool.Add(mana.C, 1)
			payer.Life = 1
			if containsAction(engine.legalActions(g, game.Player1), act) || engine.applyAction(g, game.Player1, act) ||
				payer.ManaPool.Total() != 1 || payer.Life != 1 || payer.Hand.Size() != 0 || !g.Stack.IsEmpty() {
				t.Fatal("unaffordable activation was offered, paid, or partially committed")
			}

			payer.Life = 10
			other := addCombatPermanent(g, game.Player1, def)
			chosen := addCombatPermanent(g, game.Player1, def)
			replay := g.Clone()
			returnSelf := branch == "return-source"
			groupPrompt, objectPrompt := false, false
			agents := [game.NumPlayers]PlayerAgent{game.Player1: &authoredCopyChoiceAgent{choose: func(req game.ChoiceRequest) []int {
				switch req.Prompt {
				case "Choose cost":
					groupPrompt = true
					if len(req.Options) != 2 {
						t.Fatalf("expected both cost branches, got %v", req.Options)
					}
					if returnSelf {
						return []int{0}
					}
					return []int{1}
				case loose:
					objectPrompt = true
					var selected []int
					for _, option := range req.Options {
						if slices.Contains(option.Targets, game.PermanentTarget(source.ObjectID)) && returnSelf {
							t.Fatal("loose return offered the source already reserved by self-return")
						}
						if slices.Contains(option.Targets, game.PermanentTarget(chosen.ObjectID)) {
							selected = []int{option.Index}
						}
					}
					if len(selected) != 1 {
						t.Fatal("loose return did not offer the chosen enchantment")
					}
					return selected
				}
				return req.DefaultSelection
			}}}
			log := &TurnLog{}
			if !engine.applyActionWithChoices(g, game.Player1, act, agents, log) || !groupPrompt || !objectPrompt ||
				!engine.applyActionWithChoices(replay, game.Player1, act, replayAgentsFromTurnLog(log), &TurnLog{}) {
				t.Fatal("combined payment did not offer, pay and replay the selected costs")
			}
			for _, played := range []*game.Game{g, replay} {
				p := played.Players[game.Player1]
				wantLife := 10
				if !returnSelf {
					wantLife -= 2
				}
				if p.Life != wantLife || p.ManaPool.Total() != 0 ||
					p.Hand.Contains(source.CardInstanceID) != returnSelf ||
					!p.Hand.Contains(chosen.CardInstanceID) || p.Hand.Contains(other.CardInstanceID) ||
					played.Stack.Size() != 1 {
					t.Fatal("payment or replay lost the mana, chosen branch or distinct return subjects")
				}
			}
		})
	}
}

func returnSourceRegenerationFixture(name string) *game.CardDef {
	const text = "Return this enchantment to its owner's hand: Regenerate target creature."
	return &game.CardDef{CardFace: game.CardFace{
		Name:       name,
		Types:      []types.Card{types.Enchantment},
		OracleText: text,
		ActivatedAbilities: []game.ActivatedAbility{{
			Text:           text,
			ZoneOfFunction: zone.Battlefield,
			AdditionalCosts: []cost.Additional{{
				Kind:          cost.AdditionalReturnToHand,
				Text:          "Return this enchantment to its owner's hand",
				RequireSource: true,
			}},
			Content: game.Mode{
				Targets: []game.TargetSpec{{
					MinTargets: 1,
					MaxTargets: 1,
					Constraint: "target creature",
					Allow:      game.TargetAllowPermanent,
					Selection: opt.Val(game.Selection{
						RequiredTypes: []types.Card{types.Creature},
					}),
				}},
				Sequence: []game.Instruction{{
					Primitive: game.Regenerate{Object: game.TargetPermanentReference(0)},
				}},
			}.Ability(),
		}},
	}}
}
