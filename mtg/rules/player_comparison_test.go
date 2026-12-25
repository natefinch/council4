package rules

import (
	"slices"
	"testing"

	"github.com/natefinch/council4/mtg/cardprogram"
	"github.com/natefinch/council4/mtg/game"
	"github.com/natefinch/council4/mtg/game/action"
	"github.com/natefinch/council4/mtg/game/compare"
	"github.com/natefinch/council4/mtg/game/cost"
	"github.com/natefinch/council4/mtg/game/id"
	"github.com/natefinch/council4/mtg/game/mana"
	"github.com/natefinch/council4/mtg/game/types"
	"github.com/natefinch/council4/opt"
)

// Source review: test-only fixtures, not registry entries. Current Scryfall
// Oracle and /rulings for the pinned printings below were checked 2026-12-25
// against corpus 6da9ced0e19bd384771ab8f14051cc45a8dc90302082b875fa6e039d2399a1b4.
// Official CR effective 2026-11-06: https://media.wizards.com/2026/downloads/MagicCompRules%2020261106.txt
// 503.1 and 603.2–4 govern upkeep, trigger control and intervening if;
// 508.1b/m and 702.105a govern attack and dethrone matching; 608.2c/d/h
// govern ordered instructions, resolution choices and when information is read.
// 110.2, 402.3 and 702.26b distinguish control from ownership, public hand
// counts from card identities, and phased-out permanents from counted ones.
// 611.2a/c, 613.1b and 800.4a/b govern persistent control and departures;
// 119.3/5/7–9 govern setting a total via actual life gain/loss.

var comparisonMaxLife = game.PlayerComparison{Measure: game.PlayerLife}

func comparisonState(lives [game.NumPlayers]int) *game.Game {
	g := game.NewGame([game.NumPlayers]game.PlayerConfig{})
	for i, life := range lives {
		g.Players[i].Life = life
	}
	return g
}

func comparisonValidate(t *testing.T, def *game.CardDef) {
	t.Helper()
	if issues := game.ValidateCardDef(def); len(issues) != 0 {
		t.Fatalf("%s comparison fixture is invalid: %+v", def.Name, issues)
	}
}

func comparisonTrigger(text string, pattern game.TriggerPattern, condition opt.V[game.Condition], seq ...game.Instruction) game.TriggeredAbility {
	return game.TriggeredAbility{
		Text: text, Trigger: game.TriggerCondition{Type: game.TriggerWhenever, Pattern: pattern, InterveningCondition: condition},
		Content: game.Mode{Sequence: seq}.Ability(),
	}
}

func comparisonGainControl(ref game.PlayerReference) game.ApplyContinuous {
	return game.ApplyContinuous{
		Object: opt.Val(game.SourcePermanentReference()), Duration: game.DurationPermanent,
		ContinuousEffects: []game.ContinuousEffect{{Layer: game.LayerControl, NewControllerRef: opt.Val(ref)}},
	}
}

func comparisonUpkeep() game.TriggerPattern {
	return game.TriggerPattern{Event: game.EventBeginningOfStep, Step: game.StepUpkeep, Player: game.TriggerPlayerYou}
}

func comparisonEntry() game.TriggerPattern {
	return game.TriggerPattern{Event: game.EventPermanentEnteredBattlefield, Source: game.TriggerSourceSelf}
}

func comparisonCondition(comparison game.PlayerComparison, relation game.PlayerComparisonRelation) game.Condition {
	return game.Condition{PlayerComparison: opt.Val(game.PlayerComparisonCondition{Comparison: comparison, Relation: relation})}
}

func comparisonOpponent(measure game.PlayerMeasure, extremum game.PlayerExtremum) game.Condition {
	return comparisonCondition(game.PlayerComparison{Measure: measure, Scope: game.CompareOpponents, Extremum: extremum},
		game.OpponentOutranksController)
}

func comparisonIf(primitive game.Primitive, condition game.Condition) game.Instruction {
	return game.Instruction{Primitive: primitive, Condition: opt.Val(game.EffectCondition{Condition: opt.Val(condition)})}
}

func comparisonToken(name string, amount, size int, subtypes ...types.Sub) game.CreateToken {
	def := vanillaCreature(name, size, size)
	def.Subtypes = subtypes
	return game.CreateToken{Amount: game.Fixed(amount), Source: game.TokenDef(def)}
}

func comparisonCountTokens(g *game.Game, player game.PlayerID, subtype types.Sub) int {
	count := 0
	for _, p := range g.Battlefield {
		if p.TokenDef != nil && effectiveController(g, p) == player && permanentHasSubtype(g, p, subtype) {
			count++
		}
	}
	return count
}

func comparisonPutEntry(g *game.Game, def *game.CardDef) *game.Permanent {
	p := addCombatPermanent(g, game.Player1, def)
	emitBattlefieldEntryEvents(g, game.Event{
		Kind: game.EventZoneChanged, PermanentID: p.ObjectID, CardID: p.CardInstanceID,
		Player: game.Player1, Controller: game.Player1,
	}, nil)
	return p
}

// Source review: Wild Dogs (faa526aa-f569-486a-8712-47c972481cd4).
// WotC 2022-12-08: tie at upkeep means no trigger; tie at resolution means
// no effect; a different player can lead on resolution. Cycling is unchanged.
func TestComparisonWildDogsUpkeep(t *testing.T) {
	e := NewEngine(nil)
	def := vanillaCreature("Wild Dogs", 2, 1)
	upkeep := comparisonTrigger("At the beginning of your upkeep, if a player has more life than each other player, the player with the most life gains control of this creature.",
		comparisonUpkeep(), opt.Val(comparisonCondition(comparisonMaxLife, game.UniquePlayerLeader)),
		game.Instruction{Primitive: comparisonGainControl(game.UniqueLeaderReference(comparisonMaxLife))})
	upkeep.Trigger.Type = game.TriggerAt
	def.TriggeredAbilities = []game.TriggeredAbility{upkeep}
	comparisonValidate(t, def)

	t.Run("no trigger on a tie or another players upkeep", func(t *testing.T) {
		g := comparisonState([4]int{20, 30, 30, 90})
		eliminatePlayer(g, game.Player4)
		addCombatPermanent(g, game.Player1, def)
		emitBeginningOfStepEvent(g, game.StepUpkeep)
		if e.putTriggeredAbilitiesOnStack(g) {
			t.Fatal("tie (with a departed solo leader) triggered")
		}
		gainLife(g, game.Player2, 1)
		g.Turn.ActivePlayer = game.Player2
		emitBeginningOfStepEvent(g, game.StepUpkeep)
		if e.putTriggeredAbilitiesOnStack(g) {
			t.Fatal("another player's upkeep triggered")
		}
	})

	t.Run("recheck tie and give control to the current leader", func(t *testing.T) {
		g := comparisonState([4]int{20, 30, 28, 90})
		eliminatePlayer(g, game.Player4)
		dog := addCombatPermanent(g, game.Player1, def)
		emitBeginningOfStepEvent(g, game.StepUpkeep)
		if !e.putTriggeredAbilitiesOnStack(g) || len(g.Stack.Objects()) != 1 {
			t.Fatal("unique leader did not trigger exactly once")
		}
		tied := g.Clone()
		gainLife(tied, game.Player3, 2)
		if obj, _ := tied.Stack.Peek(); obj != nil {
			if _, ok := resolvePlayerReference(tied, obj, game.UniqueLeaderReference(comparisonMaxLife)); ok {
				t.Fatal("unique-leader reference bound to a tied player")
			}
		}
		tiedLog := &TurnLog{}
		e.resolveTopOfStack(tied, tiedLog)
		tiedDog, _ := permanentByObjectID(tied, dog.ObjectID)
		if effectiveController(tied, tiedDog) != game.Player1 ||
			len(tiedLog.Resolves) != 1 || tiedLog.Resolves[0].Result != "intervening if false" {
			t.Fatalf("resolution tie changed control or did not fail intervening-if: %+v", tiedLog.Resolves)
		}
		gainLife(g, game.Player3, 3)
		e.resolveTopOfStack(g, &TurnLog{})
		if effectiveController(g, dog) != game.Player3 || dog.Owner != game.Player1 {
			t.Fatal("did not give control of the original Dogs to the new leader")
		}
		gainLife(g, game.Player2, 10)
		if effectiveController(g, dog) != game.Player3 {
			t.Fatal("control effect tracked a later leader instead of the resolved seat")
		}
		emitBeginningOfStepEvent(g, game.StepUpkeep)
		if e.putTriggeredAbilitiesOnStack(g) {
			t.Fatal("Dogs still triggered on its owner's upkeep after changing control")
		}
		g.Turn.ActivePlayer = game.Player3
		emitBeginningOfStepEvent(g, game.StepUpkeep)
		if !e.putTriggeredAbilitiesOnStack(g) {
			t.Fatal("Dogs did not trigger on its new controller's upkeep")
		}
		obj, _ := g.Stack.Peek()
		if obj.Controller != game.Player3 {
			t.Fatalf("upkeep trigger controller = %v, want the new controller", obj.Controller)
		}
		e.resolveTopOfStack(g, &TurnLog{})
		if effectiveController(g, dog) != game.Player2 {
			t.Fatal("new controller's upkeep did not give Dogs to the leader")
		}
	})
}

// Source review: Preacher of the Schism (89345f55-2b32-4356-945a-d56dded39909).
// WotC 2023-11-10: both may trigger on a tie; only the controller route
// allows attacking a planeswalker or battle; neither rechecks life on resolution.
func TestComparisonPreacherOfTheSchismAttacks(t *testing.T) {
	vampire := game.CreateToken{Amount: game.Fixed(1),
		Source: game.TokenDef(vanillaCreatureWithSubtype("Vampire", 1, 1, types.Vampire, game.Lifelink))}
	def := vanillaCreature("Preacher of the Schism", 2, 4, game.Deathtouch)
	for _, subject := range []game.AttackComparisonSubject{game.AttackedPlayerComparison, game.AttackAbilityControllerComparison} {
		pattern := game.TriggerPattern{Event: game.EventAttackerDeclared, Source: game.TriggerSourceSelf,
			AttackComparison: opt.Val(game.AttackPlayerComparison{Comparison: comparisonMaxLife, Subject: subject})}
		if subject == game.AttackedPlayerComparison {
			def.TriggeredAbilities = append(def.TriggeredAbilities, comparisonTrigger("Attack a leading player", pattern,
				opt.V[game.Condition]{}, game.Instruction{Primitive: vampire}))
		} else {
			def.TriggeredAbilities = append(def.TriggeredAbilities, comparisonTrigger("Attack while leading", pattern,
				opt.V[game.Condition]{},
				game.Instruction{Primitive: game.Draw{Amount: game.Fixed(1), Player: game.ControllerReference()}},
				game.Instruction{Primitive: game.LoseLife{Amount: game.Fixed(1), Player: game.ControllerReference()}}))
		}
	}
	comparisonValidate(t, def)
	for _, test := range []struct {
		name                        string
		mine, theirs                int
		recipient                   types.Card
		wantVampire, wantController bool
	}{
		{"both tied", 30, 30, "", true, true},
		{"defender only", 25, 30, "", true, false},
		{"controller only", 30, 25, "", false, true},
		{"attacking a planeswalker", 30, 30, types.Planeswalker, false, true},
		{"attacking a battle", 30, 30, types.Battle, false, true},
	} {
		t.Run(test.name, func(t *testing.T) {
			g := comparisonState([4]int{test.mine, test.theirs, 20, 90})
			eliminatePlayer(g, game.Player4)
			stockLibrary(g, game.Player1, 1)
			preacher := addCombatPermanent(g, game.Player1, def)
			target := game.AttackTarget{Player: game.Player2}
			if test.recipient != "" {
				permanent := addCombatPermanent(g, game.Player2, &game.CardDef{CardFace: game.CardFace{
					Name: "Nonplayer defender", Types: []types.Card{test.recipient},
				}})
				if test.recipient == types.Battle {
					target.BattleID = permanent.ObjectID
				} else {
					target.PlaneswalkerID = permanent.ObjectID
				}
			}
			g.Turn.Phase, g.Turn.Step = game.PhaseCombat, game.StepDeclareAttackers
			g.Combat = &game.CombatState{}
			e := NewEngine(nil)
			if !(combatEngine{e}).applyAttackers(g, game.Player1, action.DeclareAttackersAction{
				Attackers: []game.AttackDeclaration{{Attacker: preacher.ObjectID, Target: target}},
			}) {
				t.Fatal("could not declare the intended attack")
			}
			e.putTriggeredAbilitiesOnStack(g)
			wantTriggers := 0
			if test.wantVampire {
				wantTriggers++
			}
			if test.wantController {
				wantTriggers++
			}
			if len(g.Stack.Objects()) != wantTriggers {
				t.Fatalf("attack put %d abilities on the stack, want %d", len(g.Stack.Objects()), wantTriggers)
			}
			gainLife(g, game.Player3, 40)
			for range wantTriggers {
				e.resolveTopOfStack(g, &TurnLog{})
			}
			vampires := comparisonCountTokens(g, game.Player1, types.Vampire)
			if (vampires == 1) != test.wantVampire || vampires > 1 ||
				(g.Players[game.Player1].Hand.Size() == 1) != test.wantController ||
				(g.Players[game.Player1].Life == test.mine-1) != test.wantController {
				t.Fatalf("wrong attack payoffs: vampires=%d, hand=%d, life=%d", vampires,
					g.Players[game.Player1].Hand.Size(), g.Players[game.Player1].Life)
			}
		})
	}
}

func vanillaCreatureWithSubtype(name string, power, toughness int, subtype types.Sub, keyword game.Keyword) *game.CardDef {
	def := vanillaCreature(name, power, toughness, keyword)
	def.Subtypes = []types.Sub{subtype}
	return def
}

// Source review: Linvala, the Preserver (ef0dbb08-d124-46da-bfb1-af7ef4a18179).
// WotC 2016-01-22: each distinct trigger checks twice; in multiplayer the
// condition can be true with respect to different opponents at the two checks.
func TestComparisonLinvalaThePreserverSeparateInterveningIfs(t *testing.T) {
	def := vanillaCreature("Linvala, the Preserver", 5, 5, game.Flying)
	// The existing selection/count route already expresses this condition.
	creatures := game.Condition{ControlComparison: opt.Val(game.ControlCountComparison{
		Selection: game.Selection{RequiredTypesAny: []types.Card{types.Creature}},
		Left:      game.ControlPlayerAnyOpponent, Right: game.ControlPlayerController, Op: compare.GreaterThan,
	})}
	angel := game.CreateToken{Amount: game.Fixed(1),
		Source: game.TokenDef(vanillaCreatureWithSubtype("Angel", 3, 3, types.Angel, game.Flying))}
	def.TriggeredAbilities = []game.TriggeredAbility{
		comparisonTrigger("Life", comparisonEntry(), opt.Val(comparisonOpponent(game.PlayerLife, game.PlayerMaximum)),
			game.Instruction{Primitive: game.GainLife{Player: game.ControllerReference(), Amount: game.Fixed(5)}}),
		comparisonTrigger("Creatures", comparisonEntry(), opt.Val(creatures), game.Instruction{Primitive: angel}),
	}
	comparisonValidate(t, def)
	for _, test := range []struct {
		name                                                 string
		initialLife, initialCreatures, endLife, endCreatures bool
	}{
		{"life fails its recheck", true, true, false, true},
		{"creatures fail their recheck", true, true, true, false},
		{"only life triggers", true, false, true, true},
		{"only creatures trigger", false, true, true, true},
	} {
		t.Run(test.name, func(t *testing.T) {
			g := comparisonState([4]int{30, 30, 30, 99})
			eliminatePlayer(g, game.Player4)
			if test.initialLife {
				gainLife(g, game.Player2, 5)
			}
			makeCreaturePermanent(g, game.Player3, "One creature")
			var second *game.Permanent
			if test.initialCreatures {
				second = makeCreaturePermanent(g, game.Player3, "Second creature")
			}
			e := NewEngine(nil)
			comparisonPutEntry(g, def)
			e.putTriggeredAbilitiesOnStack(g)
			var wantTriggers int
			if test.initialLife {
				wantTriggers++
			}
			if test.initialCreatures {
				wantTriggers++
			}
			if len(g.Stack.Objects()) != wantTriggers {
				t.Fatalf("Linvala stacked %d abilities, want %d", len(g.Stack.Objects()), wantTriggers)
			}
			if test.initialLife {
				loseLife(g, game.Player2, 5)
			}
			if test.endLife {
				gainLife(g, game.Player3, 5)
			}
			if !test.endCreatures {
				second.PhasedOut = true
			} else if second == nil {
				makeCreaturePermanent(g, game.Player3, "New creature")
			}
			for range wantTriggers {
				e.resolveTopOfStack(g, &TurnLog{})
			}
			if (g.Players[game.Player1].Life == 35) != (test.initialLife && test.endLife) ||
				(comparisonCountTokens(g, game.Player1, types.Angel) == 1) != (test.initialCreatures && test.endCreatures) {
				t.Fatal("Linvala's trigger-time and resolution checks did not gate their own payoffs")
			}
		})
	}
}

// Source review: Beza, the Bounding Spring (fc310a26-b6a0-4e42-98ab-bdfd7b06cb63).
// WotC 2024-07-26: different opponents can qualify; each check is made in
// order without intervening priority, so a Treasure that is a creature
// can affect the later Fish check.
func TestComparisonBezaTheBoundingSpringResolutionOrder(t *testing.T) {
	treasure := &game.CardDef{CardFace: game.CardFace{
		Name: "Treasure", Types: []types.Card{types.Artifact}, Subtypes: []types.Sub{types.Treasure},
	}}
	def := vanillaCreature("Beza, the Bounding Spring", 4, 5)
	def.TriggeredAbilities = []game.TriggeredAbility{comparisonTrigger("Compare lands, life, creatures and hand size", comparisonEntry(),
		opt.V[game.Condition]{},
		comparisonIf(game.CreateToken{Amount: game.Fixed(1), Source: game.TokenDef(treasure)}, comparisonOpponent(game.PlayerLandCount, game.PlayerMaximum)),
		comparisonIf(game.GainLife{Amount: game.Fixed(4), Player: game.ControllerReference()}, comparisonOpponent(game.PlayerLife, game.PlayerMaximum)),
		comparisonIf(comparisonToken("Fish", 2, 1, types.Fish), comparisonOpponent(game.PlayerCreatureCount, game.PlayerMaximum)),
		comparisonIf(game.Draw{Amount: game.Fixed(1), Player: game.ControllerReference()}, comparisonOpponent(game.PlayerHandSize, game.PlayerMaximum)))}
	comparisonValidate(t, def)
	for _, animate := range []bool{false, true} {
		name := "all four awards"
		if animate {
			name = "animated Treasure prevents Fish"
		}
		t.Run(name, func(t *testing.T) {
			g := comparisonState([4]int{30, 30, 30, 99})
			eliminatePlayer(g, game.Player4)
			stockLibrary(g, game.Player1, 1)
			if animate {
				animation := &game.CardDef{CardFace: game.CardFace{
					Name: "Test Treasure animation", Types: []types.Card{types.Enchantment},
					StaticAbilities: []game.StaticAbility{{
						ContinuousEffects: []game.ContinuousEffect{
							{Layer: game.LayerType, Group: game.BattlefieldGroup(game.Selection{SubtypesAny: []types.Sub{types.Treasure}}), AddTypes: []types.Card{types.Creature}},
							{Layer: game.LayerPowerToughnessSet, Group: game.BattlefieldGroup(game.Selection{SubtypesAny: []types.Sub{types.Treasure}}),
								SetPower: opt.Val(game.PT{Value: 1}), SetToughness: opt.Val(game.PT{Value: 1})},
						},
					}},
				}}
				addCombatPermanent(g, game.Player1, animation)
			}
			e := NewEngine(nil)
			comparisonPutEntry(g, def)
			if !e.putTriggeredAbilitiesOnStack(g) {
				t.Fatal("Beza did not trigger when initially qualifying for none of the effects")
			}
			// All differences arise after the trigger has been put on the stack.
			addBasicLandPermanent(g, game.Player2, types.Forest)
			gainLife(g, game.Player3, 2)
			makeCreaturePermanent(g, game.Player2, "One creature")
			makeCreaturePermanent(g, game.Player2, "Second creature")
			addCardToHand(g, game.Player3, vanillaCreature("Unknown hand card", 1, 1))
			e.resolveTopOfStack(g, &TurnLog{})
			wantFish := 2
			if animate {
				wantFish = 0
			}
			if comparisonCountTokens(g, game.Player1, types.Treasure) != 1 || g.Players[game.Player1].Life != 34 ||
				comparisonCountTokens(g, game.Player1, types.Fish) != wantFish || g.Players[game.Player1].Hand.Size() != 1 {
				t.Fatalf("unexpected Beza results: treasures %d, life %d, fish %d, hand %d",
					comparisonCountTokens(g, game.Player1, types.Treasure), g.Players[game.Player1].Life,
					comparisonCountTokens(g, game.Player1, types.Fish), g.Players[game.Player1].Hand.Size())
			}
		})
	}
}

func comparisonCast(t *testing.T, e *Engine, g *game.Game, def *game.CardDef, generic int, color mana.Color, colored int) id.ID {
	t.Helper()
	comparisonValidate(t, def)
	card := addCardToHand(g, game.Player1, def)
	g.Turn.Phase, g.Turn.Step = game.PhasePrecombatMain, game.StepNone
	g.Players[game.Player1].ManaPool.Add(mana.C, generic)
	g.Players[game.Player1].ManaPool.Add(color, colored)
	if !e.applyAction(g, game.Player1, action.CastSpell(card, nil, 0, nil)) || !g.Players[game.Player1].ManaPool.IsEmpty() {
		t.Fatalf("failed to cast %s for its mana cost", def.Name)
	}
	return card
}

// Source review: Feudkiller's Verdict (f2993319-5b3d-48ca-b78d-563a8b66d76d).
// WotC 2013-06-07: any opponent suffices and the player is not targeted;
// the comparison is made in the second instruction, after gaining life.
func TestComparisonFeudkillersVerdictAfterGain(t *testing.T) {
	body := game.Mode{Sequence: []game.Instruction{
		{Primitive: game.GainLife{Amount: game.Fixed(10), Player: game.ControllerReference()}},
		comparisonIf(comparisonToken("Giant Warrior", 1, 5, types.Giant, types.Warrior), comparisonOpponent(game.PlayerLife, game.PlayerMinimum)),
	}}.Ability()
	def := &game.CardDef{CardFace: game.CardFace{
		Name: "Feudkiller's Verdict", Types: []types.Card{types.Kindred, types.Sorcery}, Subtypes: []types.Sub{types.Giant},
		ManaCost: opt.Val(cost.Mana{cost.O(4), cost.W, cost.W}), SpellAbility: opt.Val(body),
	}}
	for _, test := range []struct {
		name                 string
		opponentLife, tokens int
	}{{"gain gets past one opponent", 29, 1}, {"gain only ties the lowest living opponent", 30, 0}} {
		t.Run(test.name, func(t *testing.T) {
			g := comparisonState([4]int{20, 60, test.opponentLife, 5})
			eliminatePlayer(g, game.Player4)
			e := NewEngine(nil)
			comparisonCast(t, e, g, def, 4, mana.W, 2)
			e.resolveTopOfStack(g, &TurnLog{})
			if g.Players[game.Player1].Life != 30 || comparisonCountTokens(g, game.Player1, types.Giant) != test.tokens {
				t.Fatal("Verdict did not compare strictly with living opponents after its gain")
			}
		})
	}
}

// Source review: Loxodon Peacekeeper (9c9e7029-bea3-4a33-bd05-774e802616d4).
// No card-specific rulings; CR 603.3a and 608.2d fix the chooser as the
// trigger's controller and put the non-targeting choice at resolution.
func TestComparisonLoxodonPeacekeeperChoosesAtResolution(t *testing.T) {
	reference := game.ProgramReference{ID: "test/loxodon-peacekeeper-comparison", Version: "1"}
	catalog, err := cardprogram.NewCatalog([]cardprogram.Program{{Reference: reference, Resolve: func(ctx cardprogram.Context) error {
		player, ok, err := ctx.ChooseLeadingPlayer(game.PlayerComparison{Measure: game.PlayerLife, Extremum: game.PlayerMinimum})
		if err != nil || !ok {
			return err
		}
		_, err = ctx.Execute(comparisonGainControl(game.CapturedPlayerReference(player)))
		return err
	}}})
	if err != nil {
		t.Fatal(err)
	}
	def := vanillaCreature("Loxodon Peacekeeper", 4, 4)
	def.TriggeredAbilities = []game.TriggeredAbility{{
		Text:    "Your upkeep: give Peacekeeper to the lowest-life player, choosing among ties.",
		Trigger: game.TriggerCondition{Type: game.TriggerAt, Pattern: comparisonUpkeep()},
		Content: game.Mode{Program: reference}.Ability(),
	}}
	comparisonValidate(t, def)
	for _, tie := range []bool{false, true} {
		name := "one current leader needs no choice"
		if tie {
			name = "controller chooses from the tied current leaders"
		}
		t.Run(name, func(t *testing.T) {
			g := comparisonState([4]int{40, 22, 20, 5})
			eliminatePlayer(g, game.Player4)
			elephant := addCombatPermanent(g, game.Player1, def)
			e := NewEngineWithPrograms(nil, catalog)
			agent := &recordingChoiceAgent{answer: []int{int(game.Player3)}}
			agents := [game.NumPlayers]PlayerAgent{game.Player1: agent}
			emitBeginningOfStepEvent(g, game.StepUpkeep)
			if !e.putTriggeredAbilitiesOnStackWithChoices(g, agents, &TurnLog{}) || len(agent.requests) != 0 {
				t.Fatal("the trigger failed or asked for the player at announcement")
			}
			want := game.Player2
			loseLife(g, game.Player2, 3)
			if tie {
				loseLife(g, game.Player3, 1)
				want = game.Player3
				// The pending upkeep trigger is still Player1's even if
				// another player gains control of the source in response.
				if !applyTypedContinuousEffects(g, &game.StackObject{Controller: game.Player2}, elephant,
					[]game.ContinuousEffect{{Layer: game.LayerControl, NewControllerRef: opt.Val(game.ControllerReference())}},
					game.DurationPermanent) || effectiveController(g, elephant) != game.Player2 {
					t.Fatal("fixture did not change the source controller in response")
				}
			}
			e.resolveTopOfStackWithChoices(g, agents, &TurnLog{})
			if effectiveController(g, elephant) != want {
				t.Fatalf("Peacekeeper controller = %v, want %v", effectiveController(g, elephant), want)
			}
			if !tie {
				if len(agent.requests) != 0 {
					t.Fatal("unique leader should not need a choice")
				}
				return
			}
			if len(agent.requests) != 1 {
				t.Fatalf("expected one resolution choice, got %d", len(agent.requests))
			}
			request := agent.requests[0]
			if request.Kind != game.ChoicePlayer || request.Player != game.Player1 ||
				len(request.Options) != 2 || request.Options[0].Index != int(game.Player2) ||
				request.Options[1].Index != int(game.Player3) || len(request.Options[0].Targets) != 0 ||
				len(request.Options[1].Targets) != 0 {
				t.Fatalf("wrong non-targeting options or chooser: %+v", request)
			}
		})
	}
}

// Source review: Arbiter of Knollridge (1fc2e7c4-5dbe-49f4-8c3f-192e7544df74)
// and Repay in Kind (90d1db4c-1e79-410a-92ab-c9d58c5e58a6). WotC Arbiter
// 2007-10-01: gains are simultaneous and trigger life gain abilities. Repay
// 2010-06-15: the reductions are life loss, not direct writes to life totals.
func TestComparisonLifeExtremaSetTotalsAsLifeChanges(t *testing.T) {
	t.Run("Arbiter of Knollridge", func(t *testing.T) {
		g := comparisonState([4]int{20, 33, 29, 99})
		eliminatePlayer(g, game.Player4)
		addReplacementPermanent(t, g, game.Player1, lifeGainReplacementCardDef(2, 0))
		e := NewEngine(nil)
		watcher := vanillaCreature("Life gain observer", 1, 1)
		watcher.TriggeredAbilities = []game.TriggeredAbility{
			comparisonTrigger("An opponent gains life while you have at least 33 life.",
				game.TriggerPattern{Event: game.EventLifeGained, Player: game.TriggerPlayerOpponent},
				opt.Val(game.Condition{Aggregates: []game.AggregateComparison{
					{Aggregate: game.AggregateControllerLife, Op: compare.GreaterOrEqual, Value: 33},
				}}),
				game.Instruction{Primitive: game.Draw{Amount: game.Fixed(1), Player: game.ControllerReference()}}),
		}
		addCombatPermanent(g, game.Player3, watcher)
		stockLibrary(g, game.Player3, 1)
		def := vanillaCreature("Arbiter of Knollridge", 5, 5, game.Vigilance)
		def.TriggeredAbilities = []game.TriggeredAbility{comparisonTrigger("Set to highest life", comparisonEntry(),
			opt.V[game.Condition]{}, game.Instruction{Primitive: game.SetAllLifeTotals{
				Total: game.LifeExtremumAmount(game.PlayerMaximum),
			}})}
		comparisonValidate(t, def)
		comparisonPutEntry(g, def)
		if !e.putTriggeredAbilitiesOnStack(g) {
			t.Fatal("Arbiter did not trigger")
		}
		e.resolveTopOfStack(g, &TurnLog{})
		assertComparisonLifeBatch(t, g, [4]int{46, 33, 33, 99}, game.EventLifeGained, map[game.PlayerID]int{game.Player1: 26, game.Player3: 4})
		if !e.putTriggeredAbilitiesOnStack(g) {
			t.Fatal("life-gain trigger did not observe the other simultaneous gain")
		}
		e.resolveTopOfStack(g, &TurnLog{})
		if g.Players[game.Player3].Hand.Size() != 1 {
			t.Fatal("life-gain trigger did not resolve")
		}
	})
	t.Run("Repay in Kind", func(t *testing.T) {
		g := comparisonState([4]int{15, 33, 29, -1})
		eliminatePlayer(g, game.Player4)
		addReplacementPermanent(t, g, game.Player1, lifeLossReplacementCardDef(2, 0, true, true))
		e := NewEngine(nil)
		def := &game.CardDef{CardFace: game.CardFace{
			Name: "Repay in Kind", Types: []types.Card{types.Sorcery},
			ManaCost: opt.Val(cost.Mana{cost.O(5), cost.B, cost.B}),
			SpellAbility: opt.Val(game.Mode{Sequence: []game.Instruction{{Primitive: game.SetAllLifeTotals{
				Total: game.LifeExtremumAmount(game.PlayerMinimum),
			}}}}.Ability()),
		}}
		comparisonCast(t, e, g, def, 5, mana.B, 2)
		e.resolveTopOfStack(g, &TurnLog{})
		assertComparisonLifeBatch(t, g, [4]int{15, -3, 1, -1}, game.EventLifeLost, map[game.PlayerID]int{game.Player2: 36, game.Player3: 28})
	})
}

func assertComparisonLifeBatch(t *testing.T, g *game.Game, lives [game.NumPlayers]int, kind game.EventKind, amounts map[game.PlayerID]int) {
	t.Helper()
	var batch id.ID
	var players []game.PlayerID
	for _, event := range g.EventsThisTurn() {
		if event.Kind != kind {
			continue
		}
		if amounts[event.Player] != event.Amount || slices.Contains(players, event.Player) ||
			event.SimultaneousID == 0 || batch != 0 && batch != event.SimultaneousID {
			t.Fatalf("life event not in the expected simultaneous batch: %+v", event)
		}
		batch = event.SimultaneousID
		players = append(players, event.Player)
	}
	if len(players) != len(amounts) {
		t.Fatalf("life change players = %v, want %v", players, amounts)
	}
	for player, want := range lives {
		if g.Players[player].Life != want {
			t.Fatalf("player %d life = %d, want %d", player, g.Players[player].Life, want)
		}
	}
}
