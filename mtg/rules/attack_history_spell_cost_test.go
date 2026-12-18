package rules

import (
	"testing"

	"github.com/natefinch/council4/mtg/cards"
	"github.com/natefinch/council4/mtg/game"
	"github.com/natefinch/council4/mtg/game/action"
	"github.com/natefinch/council4/mtg/game/cost"
	"github.com/natefinch/council4/mtg/game/id"
	"github.com/natefinch/council4/mtg/game/mana"
	"github.com/natefinch/council4/mtg/game/types"
	"github.com/natefinch/council4/mtg/game/zone"
	"github.com/natefinch/council4/opt"
)

// Source review: #4252. Pinned Oracle corpus SHA-256
// 6da9ced0e19bd384771ab8f14051cc45a8dc90302082b875fa6e039d2399a1b4:
// Rowdy Research (1a33a5c2-5aa1-48e5-95a8-d52cdce980de, printing
// 89b7e901-5ba4-4374-9eeb-96354279a123), The Mary Janes
// (f2f4e14d-1ce8-41b3-b907-03ff561b42f7, 88ede451-65c2-4169-b7a1-34edfc4e92ce)
// and Witchstalker Frenzy (f46befcb-6a7f-4f5e-8634-393cbf4b3308,
// 649025a7-79d1-4d7c-b1db-d46bcf5a1ae2) all say "This spell costs {1} less
// to cast for each creature that attacked this turn." Scryfall lists no
// rulings for the first two; Witchstalker Frenzy's 2023-09-01 rulings preserve
// mana value and the {R} floor. Official CR effective 2026-11-06
// (https://media.wizards.com/2026/downloads/MagicCompRules%2020261106.txt):
// 118.7a and 601.2f apply the generic discount to the total cost before
// payment. 508.1k/508.4 distinguish declared attackers from attacking
// entrants; 400.7 gives a returned card a new object identity.

func attackHistoryCostProbe() *game.CardDef {
	def := sourceSpellDynamicReductionCard("Attack History Cost Probe", cost.Mana{cost.O(3), cost.R},
		&game.DynamicAmount{Kind: game.DynamicAmountCreaturesAttackedThisTurn})
	def.Types = []types.Card{types.Instant}
	def.SpellAbility = simpleGainLifeInstant("Gain Life").SpellAbility
	return def
}

func registeredAttackHistoryCard(t *testing.T, oracleID, name string) *game.CardDef {
	t.Helper()
	def, err := cards.NewDefaultRegistry().LookupOracleID(oracleID)
	if err != nil {
		t.Fatalf("exact %s registry lookup failed: %v", name, err)
	}
	if def.Name != name {
		t.Fatalf("exact Oracle ID returned %q, want %q", def.Name, name)
	}
	return def
}

func declareAttackHistoryCostCombat(t *testing.T, e *Engine, g *game.Game, attackers ...*game.Permanent) {
	t.Helper()
	g.Turn.ActivePlayer = game.Player2
	g.Turn.Phase, g.Turn.Step = game.PhaseCombat, game.StepDeclareAttackers
	g.Combat = &game.CombatState{}
	var declarations []game.AttackDeclaration
	for _, attacker := range attackers {
		declarations = append(declarations, attackAt(attacker, game.AttackTarget{Player: game.Player1}))
	}
	if !e.applyDeclareAttackers(g, game.Player2, action.DeclareAttackersAction{Attackers: declarations}) {
		t.Fatal("declaring attackers failed")
	}
	g.Turn.PriorityPlayer = game.Player1
}

func TestAttackHistorySpellCostDistinctObjects(t *testing.T) {
	g, e := bandCombatGame(), NewEngine(nil)
	survivor := addCombatCreaturePermanent(g, game.Player2, game.Vigilance)
	departed := addCombatCreaturePermanent(g, game.Player2, game.Haste)
	def := attackHistoryCostProbe()
	if issues := game.ValidateCardDef(def); len(issues) != 0 {
		t.Fatalf("attack-history spell cost rejected by card admission: %v", issues)
	}
	check := func(stage string, want int) {
		t.Helper()
		if got := sourceSpellGenericReduction(g, game.Player1, def); got != want {
			t.Fatalf("%s: generic reduction = %d, want %d", stage, got, want)
		}
	}

	check("before combat", 0)
	declareAttackHistoryCostCombat(t, e, g, survivor, departed)
	check("two opponent attackers on the battlefield", 2)

	resolveInstruction(e, g, &game.StackObject{Controller: game.Player2}, game.CreateToken{
		Amount: game.Fixed(1), Source: game.TokenDef(attackingTokenDef()), EntryAttacking: true,
	}, &TurnLog{})
	token := newlyCreatedToken(g)
	if token == nil {
		t.Fatal("no attacking token created")
	}
	if _, attacking := attackerDeclarationFor(g, token.ObjectID); !attacking {
		t.Fatal("the token did not enter attacking")
	}
	check("token entered attacking but was not declared", 2)

	if !movePermanentToZone(g, departed, zone.Graveyard) {
		t.Fatal("attacker did not leave the battlefield")
	}
	check("one of two attackers left the battlefield", 2)
	spell := addCardToHand(g, game.Player1, def)
	act := action.CastSpell(spell, nil, 0, nil)
	pool := &g.Players[game.Player1].ManaPool
	pool.Add(mana.C, 1)
	if containsAction(e.legalActions(g, game.Player1), act) {
		t.Fatal("the reduction removed the red requirement")
	}
	pool.Add(mana.R, 1)
	branch := g.Clone()
	if !containsAction(e.legalActions(g, game.Player1), act) ||
		!containsAction(e.legalActions(branch, game.Player1), act) || !e.applyAction(branch, game.Player1, act) {
		t.Fatal("the reduced {1}{R} cast was not available on both the original and the clone")
	}
	obj, _ := branch.Stack.Peek()
	if obj.ManaSpentToCast != 2 || spellCastEvents(branch, obj.ID) != 1 {
		t.Fatalf("discounted cast spent %d mana with %d cast events, want 2 mana and 1 cast", obj.ManaSpentToCast, spellCastEvents(branch, obj.ID))
	}

	returned, ok := createCardPermanent(g, g.CardInstances[departed.CardInstanceID], game.Player2, zone.Graveyard)
	if !ok || returned.ObjectID == departed.ObjectID {
		t.Fatal("the departed card did not return as a new object")
	}
	declareAttackHistoryCostCombat(t, e, g, survivor)
	check("same survivor attacked again; returned creature has not attacked", 2)
	declareAttackHistoryCostCombat(t, e, g, survivor, returned)
	check("the returned creature attacked as a new object", 3)
	e.advanceToNextTurn(g)
	check("the next turn", 0)
}

func TestAttackHistorySpellCostCombinedCosts(t *testing.T) {
	g, e := bandCombatGame(), NewEngine(nil)
	attacker := addCombatCreaturePermanent(g, game.Player2)
	declareAttackHistoryCostCombat(t, e, g, attacker)
	if !movePermanentToZone(g, attacker, zone.Graveyard) {
		t.Fatal("attacker did not leave the battlefield")
	}
	def := attackHistoryCostProbe()
	def.AdditionalCosts = []cost.Additional{
		{Kind: cost.AdditionalPayLife, Amount: 2, ChoiceGroup: 1},
		{Kind: cost.AdditionalDiscard, Amount: 1, ChoiceGroup: 1},
	}
	def.StaticAbilities = append(def.StaticAbilities, game.StaticAbility{
		KeywordAbilities: []game.KeywordAbility{game.KickerKeyword{Cost: cost.Mana{cost.O(1)}}},
	})
	spell := addCardToHand(g, game.Player1, def)
	normal, kicked := action.CastSpell(spell, nil, 0, nil), action.CastKickedSpell(spell, nil, 0, nil)
	pool := &g.Players[game.Player1].ManaPool
	pool.Add(mana.C, 1)
	pool.Add(mana.R, 1)
	if containsAction(e.legalActions(g, game.Player1), normal) {
		t.Fatal("the spell was offered with too little mana even after reduction")
	}
	pool.Add(mana.C, 1)
	if containsAction(e.legalActions(g, game.Player1), kicked) {
		t.Fatal("kicker was offered without enough mana to pay its additional cost")
	}
	declined := g.Clone()
	pool.Add(mana.C, 1)
	for _, tc := range []struct {
		g      *game.Game
		cast   action.Action
		kicked bool
		spent  int
	}{{declined, normal, false, 3}, {g, kicked, true, 4}} {
		life := tc.g.Players[game.Player1].Life
		if !containsAction(e.legalActions(tc.g, game.Player1), tc.cast) || !e.applyAction(tc.g, game.Player1, tc.cast) {
			t.Fatalf("casting with kicker=%t failed at the reduced cost", tc.kicked)
		}
		obj, _ := tc.g.Stack.Peek()
		if obj.KickerPaid != tc.kicked || obj.ManaSpentToCast != tc.spent || tc.g.Players[game.Player1].Life != life-2 {
			t.Fatalf("kicker=%t, mana spent=%d, life=%d; want %t, %d, %d",
				obj.KickerPaid, obj.ManaSpentToCast, tc.g.Players[game.Player1].Life, tc.kicked, tc.spent, life-2)
		}
	}
}

func TestAttackHistorySpellCostAlternativeCastRoutes(t *testing.T) {
	for _, tc := range []struct {
		name string
		zone zone.Type
		cast func(*testing.T, *Engine, *game.Game, *game.CardDef)
		mana int
		copy bool
	}{
		{"paid exile", zone.Exile, func(t *testing.T, e *Engine, g *game.Game, def *game.CardDef) {
			spell := addExiledInstant(g, game.Player1, def)
			if !e.castPaidSpellFromSource(g, g.Players[game.Player1], game.Player1, spell, zone.Exile,
				[game.NumPlayers]PlayerAgent{}, &TurnLog{}) {
				t.Fatal("discounted paid cast from exile failed")
			}
		}, 3, false},
		{"flashback", zone.Graveyard, func(t *testing.T, e *Engine, g *game.Game, def *game.CardDef) {
			def.AlternativeCosts = []cost.Alternative{{
				Label: "Flashback", Mechanic: cost.AlternativeMechanicFlashback, ManaCost: opt.Val(cost.Mana{cost.O(2), cost.R}),
			}}
			def.StaticAbilities = append(def.StaticAbilities, game.StaticAbility{KeywordAbilities: game.SimpleKeywords(game.Flashback)})
			spell := addCardToGraveyard(g, game.Player1, def)
			act := action.CastSpellFromZone(spell, zone.Graveyard, nil, 0, nil)
			if !containsAction(e.legalActions(g, game.Player1), act) || !e.applyAction(g, game.Player1, act) {
				t.Fatal("the attack discount was not applied to the flashback cost")
			}
		}, 2, false},
		{"free exile", zone.Exile, func(t *testing.T, e *Engine, g *game.Game, def *game.CardDef) {
			spell := addExiledInstant(g, game.Player1, def)
			if !e.castFreeOption(g, g.Players[game.Player1], game.Player1, g.CardInstances[spell],
				action.CastSpellAction{CardID: spell, SourceZone: zone.Exile}, false, [game.NumPlayers]PlayerAgent{}, &TurnLog{}) {
				t.Fatal("attack discount did not offset the tax on a free cast")
			}
		}, 0, false},
		{"free card copy", zone.Exile, func(t *testing.T, e *Engine, g *game.Game, def *game.CardDef) {
			castCopyOfExiledCard(t, e, g, addExiledInstant(g, game.Player1, def))
		}, 0, true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			g, e := bandCombatGame(), NewEngine(nil)
			attacker := addCombatCreaturePermanent(g, game.Player2)
			declareAttackHistoryCostCombat(t, e, g, attacker)
			if !movePermanentToZone(g, attacker, zone.Graveyard) {
				t.Fatal("attacker did not leave the battlefield")
			}
			if tc.mana > 0 {
				pool := &g.Players[game.Player1].ManaPool
				pool.Add(mana.R, 1)
				pool.Add(mana.C, tc.mana-1)
			} else {
				g.CostModifiers = append(g.CostModifiers, game.CostModifier{Kind: game.CostModifierSpell, GenericIncrease: 1})
			}
			tc.cast(t, e, g, attackHistoryCostProbe())
			obj, ok := g.Stack.Peek()
			if !ok || obj.SourceZone != tc.zone || obj.CastCopy != tc.copy ||
				obj.ManaSpentToCast != tc.mana || spellCastEvents(g, obj.ID) != 1 {
				t.Fatalf("unexpected cast: %+v; want source %v, castCopy=%t, %d mana spent, one cast event", obj, tc.zone, tc.copy, tc.mana)
			}
		})
	}
}

// Source review: pinned Oracle corpus SHA-256
// 6da9ced0e19bd384771ab8f14051cc45a8dc90302082b875fa6e039d2399a1b4,
// Rowdy Research Oracle ID 1a33a5c2-5aa1-48e5-95a8-d52cdce980de,
// printing 89b7e901-5ba4-4374-9eeb-96354279a123. The current exact Scryfall
// card record was retrieved 2026-12-18 from
// https://api.scryfall.com/cards/89b7e901-5ba4-4374-9eeb-96354279a123 and
// confirms "{6}{U} Instant" with Oracle text "This spell costs {1} less to
// cast for each creature that attacked this turn. Draw three cards." Its
// rulings endpoint returned an empty list that day.
// Official Wizards Comprehensive Rules effective 2026-11-06,
// https://media.wizards.com/2026/downloads/MagicCompRules%2020261106.txt,
// linked from https://magic.wizards.com/en/rules: 118.7a and 601.2a/f/g/h
// make the discount generic and lock the resulting cost before payment;
// 508.1a/k and 508.4 distinguish declared attackers from creatures put onto
// the battlefield attacking, while 400.7 gives a returned card a new object;
// 121.1-2 make drawing three cards three individual draws.
func TestRowdyResearchDiscountsAndDrawsThree(t *testing.T) {
	t.Run("Rowdy Research", func(t *testing.T) {
		def := registeredAttackHistoryCard(t, "1a33a5c2-5aa1-48e5-95a8-d52cdce980de", "Rowdy Research")
		g, e := bandCombatGame(), NewEngine(nil)
		attacker := addCombatCreaturePermanent(g, game.Player2)
		declareAttackHistoryCostCombat(t, e, g, attacker)

		drawn := []id.ID{
			addCardToLibrary(g, game.Player1, &game.CardDef{CardFace: game.CardFace{Name: "Rowdy Research draw one"}}),
			addCardToLibrary(g, game.Player1, &game.CardDef{CardFace: game.CardFace{Name: "Rowdy Research draw two"}}),
			addCardToLibrary(g, game.Player1, &game.CardDef{CardFace: game.CardFace{Name: "Rowdy Research draw three"}}),
		}
		cardID := addCardToHand(g, game.Player1, def)
		g.Players[game.Player1].ManaPool.Add(mana.C, 5)
		g.Players[game.Player1].ManaPool.Add(mana.U, 1)
		cast := action.CastSpell(cardID, nil, 0, nil)
		if !containsAction(e.legalActions(g, game.Player1), cast) || !e.applyAction(g, game.Player1, cast) {
			t.Fatal("Rowdy Research was not castable for {5}{U} after one creature attacked")
		}
		spell, ok := g.Stack.Peek()
		if !ok || spell.ManaSpentToCast != 6 || g.Players[game.Player1].ManaPool.Total() != 0 {
			t.Fatalf("Rowdy Research paid %d mana with %d remaining; want {5}{U} and no mana",
				spell.ManaSpentToCast, g.Players[game.Player1].ManaPool.Total())
		}

		e.resolveTopOfStack(g, &TurnLog{})
		if g.Players[game.Player1].Hand.Size() != 3 || g.Players[game.Player1].Library.Size() != 0 {
			t.Fatalf("Rowdy Research left %d cards in hand and %d in library; want three cards drawn",
				g.Players[game.Player1].Hand.Size(), g.Players[game.Player1].Library.Size())
		}
		for _, card := range drawn {
			if !g.Players[game.Player1].Hand.Contains(card) {
				t.Fatalf("Rowdy Research did not draw card %d", card)
			}
		}
	})
}

// Source review: pinned Oracle corpus SHA-256
// 6da9ced0e19bd384771ab8f14051cc45a8dc90302082b875fa6e039d2399a1b4,
// The Mary Janes Oracle ID f2f4e14d-1ce8-41b3-b907-03ff561b42f7,
// printing 88ede451-65c2-4169-b7a1-34edfc4e92ce. The current exact Scryfall
// card record was retrieved 2026-12-18 from
// https://api.scryfall.com/cards/88ede451-65c2-4169-b7a1-34edfc4e92ce and
// confirms "{3}{R} Legendary Creature — Human Bard Performer 3/3" with Oracle
// text "This spell costs {1} less to cast for each creature that attacked
// this turn. Menace (This creature can't be blocked except by two or more
// creatures.)" Its rulings endpoint returned an empty list that day.
// Official Wizards Comprehensive Rules effective
// 2026-11-06, https://media.wizards.com/2026/downloads/MagicCompRules%2020261106.txt,
// linked from https://magic.wizards.com/en/rules: 118.7a and 601.2a/f/g/h
// require the generic reduction to leave {R} payable; 508.1a/k, 508.4, and
// 400.7 define the counted declared attackers and object identity; 302.6
// governs when this creature may attack, and 702.111b/509.1 require two
// blockers for menace.
func TestTheMaryJanesDiscountAndMenace(t *testing.T) {
	t.Run("The Mary Janes", func(t *testing.T) {
		def := registeredAttackHistoryCard(t, "f2f4e14d-1ce8-41b3-b907-03ff561b42f7", "The Mary Janes")
		g, e := game.NewGame([game.NumPlayers]game.PlayerConfig{}), NewEngine(nil)
		setMainPhasePriority(g, game.Player1)

		firstAttacker := addCombatCreaturePermanent(g, game.Player1)
		g.Turn.Phase, g.Turn.Step = game.PhaseCombat, game.StepDeclareAttackers
		g.Combat = &game.CombatState{}
		if !e.applyDeclareAttackers(g, game.Player1, action.DeclareAttackersAction{
			Attackers: []game.AttackDeclaration{attackAt(firstAttacker, game.AttackTarget{Player: game.Player2})},
		}) {
			t.Fatal("could not declare the first attacker")
		}

		addCardToLibrary(g, game.Player1, &game.CardDef{CardFace: game.CardFace{Name: "Player 1 next-turn draw"}})
		g.Turn.Phase, g.Turn.Step, g.Turn.PriorityPlayer = game.PhasePostcombatMain, game.StepNone, game.Player1
		cardID := addCardToHand(g, game.Player1, def)
		g.Players[game.Player1].ManaPool.Add(mana.C, 2)
		g.Players[game.Player1].ManaPool.Add(mana.R, 1)
		cast := action.CastSpell(cardID, nil, 0, nil)
		if !containsAction(e.legalActions(g, game.Player1), cast) || !e.applyAction(g, game.Player1, cast) {
			t.Fatal("The Mary Janes was not castable for {2}{R} after one creature attacked")
		}
		spell, ok := g.Stack.Peek()
		if !ok || spell.ManaSpentToCast != 3 || g.Players[game.Player1].ManaPool.Total() != 0 {
			t.Fatalf("The Mary Janes paid %d mana with %d remaining; want {2}{R} and no mana",
				spell.ManaSpentToCast, g.Players[game.Player1].ManaPool.Total())
		}
		e.resolveTopOfStack(g, &TurnLog{})
		maryJanes := permanentForCard(g, cardID)
		if maryJanes == nil {
			t.Fatal("The Mary Janes did not enter the battlefield")
		}

		agents := [game.NumPlayers]PlayerAgent{}
		for i := 0; i < game.NumPlayers; i++ {
			e.advanceToNextTurn(g)
		}
		e.runBeginningPhase(g, agents, &TurnLog{})
		if permanentSummoningSick(g, maryJanes) {
			t.Fatal("The Mary Janes remained summoning sick on its controller's next turn")
		}
		g.Turn.Phase, g.Turn.Step, g.Turn.PriorityPlayer = game.PhaseCombat, game.StepDeclareAttackers, game.Player1
		g.Combat = &game.CombatState{}
		if !e.applyDeclareAttackers(g, game.Player1, action.DeclareAttackersAction{
			Attackers: []game.AttackDeclaration{attackAt(maryJanes, game.AttackTarget{Player: game.Player2})},
		}) {
			t.Fatal("The Mary Janes could not attack on its controller's next turn")
		}

		firstBlocker := addCombatCreaturePermanent(g, game.Player2)
		secondBlocker := addCombatCreaturePermanent(g, game.Player2)
		g.Turn.Step, g.Turn.PriorityPlayer = game.StepDeclareBlockers, game.Player2
		singleBlock := mustDeclareBlockersPayload(t, action.DeclareBlockers([]game.BlockDeclaration{
			{Blocker: firstBlocker.ObjectID, Blocking: maryJanes.ObjectID},
		}))
		if e.applyDeclareBlockers(g, game.Player2, singleBlock) {
			t.Fatal("one creature blocked The Mary Janes")
		}
		twoBlockers := mustDeclareBlockersPayload(t, action.DeclareBlockers([]game.BlockDeclaration{
			{Blocker: firstBlocker.ObjectID, Blocking: maryJanes.ObjectID},
			{Blocker: secondBlocker.ObjectID, Blocking: maryJanes.ObjectID},
		}))
		if !e.applyDeclareBlockers(g, game.Player2, twoBlockers) {
			t.Fatal("two creatures could not block The Mary Janes")
		}
	})
}

// Source review: pinned Oracle corpus SHA-256
// 6da9ced0e19bd384771ab8f14051cc45a8dc90302082b875fa6e039d2399a1b4,
// Witchstalker Frenzy Oracle ID f46befcb-6a7f-4f5e-8634-393cbf4b3308,
// printing 649025a7-79d1-4d7c-b1db-d46bcf5a1ae2. The current exact Scryfall
// card record was retrieved 2026-12-18 from
// https://api.scryfall.com/cards/649025a7-79d1-4d7c-b1db-d46bcf5a1ae2 and
// confirms "{3}{R} Instant" with Oracle text "This spell costs {1} less to
// cast for each creature that attacked this turn. Witchstalker Frenzy deals 5
// damage to target creature." The exact-printing rulings endpoint, retrieved
// the same day, returned two WotC rulings dated 2023-09-01: its discount
// leaves mana value 4 and cannot reduce the cost below {R}. Official Wizards
// Comprehensive Rules effective 2026-11-06,
// https://media.wizards.com/2026/downloads/MagicCompRules%2020261106.txt,
// linked from https://magic.wizards.com/en/rules: 118.7a and 601.2a/c/f/g/h
// govern generic cost calculation and target announcement; 508.1a/k, 508.4,
// and 400.7 distinguish declared attackers from attacking entrants and new
// objects; 608.2b rechecks the creature target on resolution, and 120.1a/120.3e
// require five damage to be marked on the legal creature.
func TestWitchstalkerFrenzyDiscountAndDamagesTargetCreature(t *testing.T) {
	t.Run("Witchstalker Frenzy", func(t *testing.T) {
		def := registeredAttackHistoryCard(t, "f46befcb-6a7f-4f5e-8634-393cbf4b3308", "Witchstalker Frenzy")
		g, e := bandCombatGame(), NewEngine(nil)
		attacker := addCombatCreaturePermanent(g, game.Player2)
		declareAttackHistoryCostCombat(t, e, g, attacker)

		target := addCombatPermanent(g, game.Player2, &game.CardDef{CardFace: game.CardFace{
			Name:      "Witchstalker Frenzy target",
			Types:     []types.Card{types.Creature},
			Toughness: opt.Val(game.PT{Value: 6}),
		}})
		cardID := addCardToHand(g, game.Player1, def)
		g.Players[game.Player1].ManaPool.Add(mana.C, 2)
		g.Players[game.Player1].ManaPool.Add(mana.R, 1)
		cast := action.CastSpell(cardID, []game.Target{game.PermanentTarget(target.ObjectID)}, 0, nil)
		if !containsAction(e.legalActions(g, game.Player1), cast) || !e.applyAction(g, game.Player1, cast) {
			t.Fatal("Witchstalker Frenzy was not castable for {2}{R} targeting a creature after one creature attacked")
		}
		spell, ok := g.Stack.Peek()
		if !ok || spell.ManaSpentToCast != 3 || g.Players[game.Player1].ManaPool.Total() != 0 {
			t.Fatalf("Witchstalker Frenzy paid %d mana with %d remaining; want {2}{R} and no mana",
				spell.ManaSpentToCast, g.Players[game.Player1].ManaPool.Total())
		}

		e.resolveTopOfStack(g, &TurnLog{})
		damaged, present := permanentByObjectID(g, target.ObjectID)
		if !present || damaged.MarkedDamage != 5 {
			t.Fatalf("target creature damage = %+v (present %t), want five marked damage",
				damaged, present)
		}
	})
}
