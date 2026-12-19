package rules

import (
	"strings"
	"testing"

	"github.com/natefinch/council4/mtg/game"
	"github.com/natefinch/council4/mtg/game/action"
	"github.com/natefinch/council4/mtg/game/cost"
	"github.com/natefinch/council4/mtg/game/mana"
	"github.com/natefinch/council4/mtg/game/types"
	"github.com/natefinch/council4/mtg/rules/payment"
	"github.com/natefinch/council4/opt"
)

func combinationManaSource(colors []mana.Color, amount int) *game.CardDef {
	return &game.CardDef{CardFace: game.CardFace{
		Name:  "Test Combination Source",
		Types: []types.Card{types.Land},
		ManaAbilities: []game.ManaAbility{{
			AdditionalCosts: cost.Tap,
			Content: game.Mode{Sequence: []game.Instruction{{
				Primitive: game.AddMana{Amount: game.Fixed(amount), CombinationColors: colors},
			}}}.Ability(),
		}},
	}}
}

func addXManaAbilitySource(g *game.Game, controller game.PlayerID) *game.Permanent {
	return addComplexManaAbilityPermanent(g, controller,
		&game.CardDef{CardFace: game.CardFace{Name: "Variable Mana Source", Types: []types.Card{types.Artifact}}},
		&game.ManaAbility{
			Text:     "{X}, {T}, Sacrifice this artifact: Add X mana in any combination of red, green, and blue.",
			ManaCost: opt.Val(cost.Mana{cost.X}),
			AdditionalCosts: []cost.Additional{
				cost.T,
				{Kind: cost.AdditionalSacrificeSource, Amount: 1},
			},
			Content: game.Mode{Sequence: []game.Instruction{{
				Primitive: game.AddMana{
					Amount:            game.Dynamic(game.DynamicAmount{Kind: game.DynamicAmountX}),
					CombinationColors: []mana.Color{mana.R, mana.G, mana.U},
				},
			}}}.Ability(),
		})
}

// CR 107.3a, 602.2b and 605.3a–b (2026-11-06): announce X and pay the
// activation cost even at X=0; the mana ability itself resolves immediately.
func TestManualManaAbilityAnnouncedX(t *testing.T) {
	for _, tc := range []struct {
		name        string
		x           int
		splitSecond bool
	}{
		{name: "priority X=0"},
		{name: "priority X=2", x: 2},
		{name: "split second X=2", x: 2, splitSecond: true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			g := mainPhaseGame(game.Player1)
			e := NewEngine(nil)
			source := addXManaAbilitySource(g, game.Player1)
			g.Players[game.Player1].ManaPool.Add(mana.C, 2)
			if tc.splitSecond {
				spell := &game.CardDef{CardFace: game.CardFace{
					Name:            "Split Second Spell",
					Types:           []types.Card{types.Instant},
					StaticAbilities: []game.StaticAbility{game.SplitSecondStaticBody},
				}}
				cardID := addCardToHand(g, game.Player2, spell)
				g.Stack.Push(&game.StackObject{
					ID: g.IDGen.Next(), Kind: game.StackSpell, SourceID: cardID, Controller: game.Player2,
				})
			}
			stackSize := g.Stack.Size()
			activate := func(x int) action.Action { return action.ActivateAbility(source.ObjectID, 0, nil, x) }
			legal := e.legalActions(g, game.Player1)
			for x := 0; x <= 3; x++ {
				if got, want := actionsContain(legal, activate(x)), x <= 2; got != want {
					t.Errorf("X=%d offered = %t, want %t", x, got, want)
				}
			}
			source.Tapped = true
			if actionsContain(e.legalActions(g, game.Player1), activate(tc.x)) ||
				e.applyAction(g, game.Player1, activate(tc.x)) {
				t.Fatal("tapped source could be activated")
			}
			source.Tapped = false
			for _, invalidX := range []int{-1, 3} {
				if e.applyAction(g, game.Player1, activate(invalidX)) {
					t.Fatalf("invalid X=%d was accepted", invalidX)
				}
			}
			if source.Tapped || g.Players[game.Player1].ManaPool.Amount(mana.C) != 2 {
				t.Fatal("rejected activation consumed a cost")
			}

			agents := [game.NumPlayers]PlayerAgent{
				game.Player1: &choiceOnlyAgent{choices: [][]int{{1, 2}}},
			}
			if !e.applyActionWithChoices(g, game.Player1, activate(tc.x), agents, &TurnLog{}) {
				t.Fatalf("could not activate at X=%d", tc.x)
			}
			assertEvent(t, g.Events, game.EventPermanentTapped, func(event game.Event) bool {
				return event.PermanentID == source.ObjectID && event.TappedForMana
			})
			if _, found := permanentByObjectID(g, source.ObjectID); found ||
				!g.Players[game.Player1].Graveyard.Contains(source.CardInstanceID) {
				t.Fatal("activation did not sacrifice the source")
			}
			pool := g.Players[game.Player1].ManaPool
			if pool.Total() != 2 || pool.Amount(mana.C) != 2-tc.x ||
				pool.Amount(mana.G) != tc.x/2 || pool.Amount(mana.U) != tc.x/2 {
				t.Fatalf("X=%d did not spend colorless and immediately produce the chosen colors: %+v", tc.x, pool)
			}
			if g.Stack.Size() != stackSize {
				t.Fatalf("mana ability used the stack: size = %d, want %d", g.Stack.Size(), stackSize)
			}
		})
	}
}

func TestManualManaAbilityAnnouncedXWhilePaying(t *testing.T) {
	g := mainPhaseGame(game.Player2)
	e := NewEngine(nil)
	source := addXManaAbilitySource(g, game.Player1)
	g.Players[game.Player1].ManaPool.Add(mana.C, 2)
	const manaPrompt = "Activate a mana ability while paying?"
	choseSource := false
	agent := authoredChoicePolicy{choose: func(_ PlayerObservation, req game.ChoiceRequest) []int {
		if req.Kind == game.ChoiceManaCombination {
			return []int{1, 1}
		}
		if req.Prompt == manaPrompt && !choseSource {
			for _, option := range req.Options {
				if option.SourcePermanent == source.ObjectID && strings.Contains(option.Label, " (X=2)") {
					choseSource = true
					return []int{option.Index}
				}
			}
			t.Errorf("payment window did not offer a distinct X=2 activation: %+v", req.Options)
		}
		return req.DefaultSelection
	}}
	log := &TurnLog{}
	price := cost.Mana{cost.O(1)}
	_, accepted, paid := e.genericPayment(g, payment.GenericRequest{PlayerID: game.Player1, Cost: &price}, "",
		[game.NumPlayers]PlayerAgent{game.Player1: agent}, log)
	if !choseSource || !accepted || !paid {
		t.Fatal("could not select and execute the X=2 activation while paying without priority")
	}
	pool := g.Players[game.Player1].ManaPool
	if pool.Total() != 1 || pool.Amount(mana.G) != 1 || !g.Players[game.Player1].Graveyard.Contains(source.CardInstanceID) || !g.Stack.IsEmpty() {
		t.Fatal("expected to sacrifice the source, spend its two colorless mana, then pay the outer cost with one of two green mana")
	}
	var recorded []action.Action
	for _, entry := range log.Entries {
		if entry.Kind == TurnLogEntryAction && entry.Action.Action.Kind == action.ActionActivateAbility {
			recorded = append(recorded, entry.Action.Action)
		}
	}
	if len(recorded) != 1 || !actionsContain(recorded, action.ActivateAbility(source.ObjectID, 0, nil, 2)) {
		t.Fatalf("payment log did not preserve the announced activation: %v", recorded)
	}
}

func TestExactManualManaAbilityXAtPriority(t *testing.T) {
	const x = 47
	for _, name := range []string{"Simulator", "priority", "split second", "pending ability"} {
		t.Run(name, func(t *testing.T) {
			g := mainPhaseGame(game.Player1)
			e := NewEngine(nil)
			source := addXManaAbilitySource(g, game.Player1)
			sacrifices := name != "pending ability"
			if !sacrifices {
				card, _ := g.GetCardInstance(source.CardInstanceID)
				card.Def.ManaAbilities[0].Text = "{X}: Add X mana in any combination of red, green, and blue."
				card.Def.ManaAbilities[0].AdditionalCosts = nil
			}
			g.Players[game.Player1].ManaPool.Add(mana.C, x)
			if name == "split second" {
				card := addCardToHand(g, game.Player2, &game.CardDef{CardFace: game.CardFace{
					Name:            "Split Second Spell",
					Types:           []types.Card{types.Instant},
					StaticAbilities: []game.StaticAbility{game.SplitSecondStaticBody},
				}})
				g.Stack.Push(&game.StackObject{
					ID: g.IDGen.Next(), Kind: game.StackSpell, SourceID: card, Controller: game.Player2,
				})
				if !splitSecondOnStack(g) {
					t.Fatal("split second fixture did not constrain priority")
				}
			}
			stackSize := g.Stack.Size()
			sim := e.Simulator()
			activation := action.ActivateAbility(source.ObjectID, 0, nil, x)
			if actionsContain(sim.LegalActions(g, game.Player1), activation) {
				t.Fatal("exact X was included in the bounded policy samples")
			}
			unpayable := action.ActivateAbility(source.ObjectID, 0, nil, x+1)
			if _, ok := sim.Apply(g, game.Player1, unpayable, simPassPolicies()); ok {
				t.Fatal("accepted exact X beyond the source's available payment")
			}
			agents := simPassPolicies()
			agent := &controlScript{choice: func(_ PlayerObservation, req game.ChoiceRequest) []int {
				if req.Prompt == "Activate a mana ability while paying?" {
					for _, option := range req.Options {
						if option.SourcePermanent == source.ObjectID {
							t.Fatal("the pending ability was offered again during its own payment")
						}
					}
				}
				return req.DefaultSelection
			}}
			agents[game.Player1] = agent
			var next *game.Game
			if name == "priority" {
				agent.action = func(_ PlayerObservation, _ []action.Action) action.Action {
					if len(agent.actions) == 1 {
						return activation
					}
					return action.Pass()
				}
				next = sim.ResolvePriority(g, agents)
				if next.Execution.InvalidActions != 0 {
					t.Fatal("priority rejected the exact announcement")
				}
			} else {
				var ok bool
				next, ok = sim.Apply(g, game.Player1, activation, agents)
				if !ok {
					t.Fatal("Simulator rejected a payable exact X")
				}
			}
			pool := next.Players[game.Player1].ManaPool
			if pool.Total() != x || pool.Amount(mana.C) != 0 || next.Players[game.Player1].Graveyard.Contains(source.CardInstanceID) != sacrifices ||
				next.Stack.Size() != stackSize {
				t.Fatalf("exact activation did not pay and resolve immediately: %+v", pool)
			}
			if source.Tapped || g.Players[game.Player1].ManaPool.Amount(mana.C) != x ||
				g.Players[game.Player1].Graveyard.Contains(source.CardInstanceID) {
				t.Fatal("Simulator mutated the original position")
			}
		})
	}
}

func TestExactManualManaAbilityXWhilePaying(t *testing.T) {
	const x = 43
	for _, tc := range []struct {
		name         string
		payer        game.PlayerID
		prompt       string
		announcement int
		wantMana     int
	}{
		{"casting", game.Player1, "Activate a mana ability while paying?", x, x - 1},
		{"unpayable", game.Player1, "Activate a mana ability while paying?", x + 1, x - 1},
		{"assisting", game.Player2, assistManaPrompt, x, x - 3},
	} {
		t.Run(tc.name, func(t *testing.T) {
			g := mainPhaseGame(game.Player1)
			e := NewEngine(nil)
			source := addXManaAbilitySource(g, tc.payer)
			g.Players[tc.payer].ManaPool.Add(mana.C, x)
			def := simpleGainLifeInstant("Exact X payment test")
			def.ManaCost = opt.Val(cost.Mana{cost.O(1)})
			if tc.payer == game.Player2 {
				def = assistTestSpell()
				g.Players[game.Player1].ManaPool.Add(mana.W, 1)
			}
			card := addCardToHand(g, game.Player1, def)
			announced := false
			agent := authoredChoicePolicy{choose: func(_ PlayerObservation, req game.ChoiceRequest) []int {
				switch {
				case req.Prompt == assistPlayerPrompt:
					return []int{1}
				case req.Prompt == tc.prompt && !announced:
					for _, option := range req.Options {
						if option.SourcePermanent == source.ObjectID && strings.HasPrefix(option.Label, "Choose exact X: ") {
							return []int{option.Index}
						}
					}
					t.Error("payment window offered no exact X announcement")
				case req.Prompt == "Choose X for this mana ability.":
					if req.Kind != game.ChoiceNumber || len(req.Options) != 0 || req.Player != tc.payer {
						t.Fatalf("expected a compact number choice for the payer: %+v", req)
					}
					announced = true
					return []int{tc.announcement}
				case req.Kind == game.ChoiceManaCombination:
					split := make([]int, x)
					for i := range split {
						split[i] = 1 // Green
					}
					return split
				case req.Prompt == assistContributionPrompt:
					return []int{3}
				}
				return req.DefaultSelection
			}}
			log := &TurnLog{}
			agents := [game.NumPlayers]PlayerAgent{game.Player1: agent}
			agents[tc.payer] = agent
			if !e.applyActionWithChoices(g, game.Player1, action.CastSpell(card, nil, 0, nil), agents, log) || !announced || g.Stack.Size() != 1 {
				t.Fatal("could not finish the spell payment after announcing exact X")
			}
			recorded := false
			for _, entry := range log.Entries {
				if entry.Kind == TurnLogEntryAction {
					act, ok := entry.Action.Action.ActivateAbilityPayload()
					recorded = recorded || ok && act.SourceID == source.ObjectID && act.XValue == x
				}
			}
			pool := g.Players[tc.payer].ManaPool
			if tc.announcement == x {
				if !recorded || pool.Amount(mana.G) != tc.wantMana || pool.Total() != tc.wantMana ||
					!g.Players[tc.payer].Graveyard.Contains(source.CardInstanceID) {
					t.Fatalf("did not pay X and resolve the selected mana output before the enclosing payment: %+v", pool)
				}
			} else if recorded || source.Tapped || pool.Amount(mana.C) != tc.wantMana || g.Execution.InvalidChoices != 1 ||
				g.Players[tc.payer].Graveyard.Contains(source.CardInstanceID) {
				t.Fatal("rejected announcement paid activation costs instead of falling back to the original spell payment")
			}
		})
	}
}

// TestCombinationManaAbilityHonorsChosenSplit proves the recipient of an "add N
// mana in any combination of <colors>" ability distributes the produced mana
// across the offered colors exactly as chosen, including sending every unit to a
// single color (a zero share for the other colors is legal).
func TestCombinationManaAbilityHonorsChosenSplit(t *testing.T) {
	t.Parallel()
	cases := []struct {
		name  string
		split []int
		wantR int
		wantG int
	}{
		{"all red", []int{0, 0, 0}, 3, 0},
		{"one red two green", []int{0, 1, 1}, 1, 2},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			g := game.NewGame([game.NumPlayers]game.PlayerConfig{})
			engine := NewEngine(nil)
			source := addCombatPermanent(g, game.Player1,
				combinationManaSource([]mana.Color{mana.R, mana.G}, 3))
			activate := action.ActivateAbility(source.ObjectID, 0, nil, 0)
			agents := [game.NumPlayers]PlayerAgent{
				game.Player1: &choiceOnlyAgent{choices: [][]int{tc.split}},
			}
			if !engine.applyActionWithChoices(g, game.Player1, activate, agents, &TurnLog{}) {
				t.Fatal("combination mana activation failed")
			}
			pool := g.Players[game.Player1].ManaPool
			if got := pool.Amount(mana.R); got != tc.wantR {
				t.Fatalf("red mana = %d, want %d", got, tc.wantR)
			}
			if got := pool.Amount(mana.G); got != tc.wantG {
				t.Fatalf("green mana = %d, want %d", got, tc.wantG)
			}
			if got := pool.Total(); got != 3 {
				t.Fatalf("total mana = %d, want 3", got)
			}
		})
	}
}

// TestCombinationManaAbilityDefaultSplit proves that with no answering agent the
// engine falls back to the deterministic round-robin default, producing the full
// requested amount split across the offered colors.
func TestCombinationManaAbilityDefaultSplit(t *testing.T) {
	t.Parallel()
	g := game.NewGame([game.NumPlayers]game.PlayerConfig{})
	engine := NewEngine(nil)
	source := addCombatPermanent(g, game.Player1,
		combinationManaSource([]mana.Color{mana.R, mana.G}, 3))
	activate := action.ActivateAbility(source.ObjectID, 0, nil, 0)
	if !engine.applyAction(g, game.Player1, activate) {
		t.Fatal("combination mana activation failed")
	}
	pool := g.Players[game.Player1].ManaPool
	if got := pool.Total(); got != 3 {
		t.Fatalf("total mana = %d, want 3", got)
	}
	// Round-robin over [R, G] for three units is R, G, R.
	if got := pool.Amount(mana.R); got != 2 {
		t.Fatalf("red mana = %d, want 2 (round-robin default)", got)
	}
	if got := pool.Amount(mana.G); got != 1 {
		t.Fatalf("green mana = %d, want 1 (round-robin default)", got)
	}
}

// TestDefaultManaCombination pins the round-robin default and its zero-total and
// zero-color guards so the fallback never panics or over-produces.
func TestDefaultManaCombination(t *testing.T) {
	t.Parallel()
	if got := defaultManaCombination(0, 3); got != nil {
		t.Fatalf("defaultManaCombination(0,3) = %v, want nil", got)
	}
	if got := defaultManaCombination(3, 0); got != nil {
		t.Fatalf("defaultManaCombination(3,0) = %v, want nil", got)
	}
	got := defaultManaCombination(5, 2)
	want := []int{0, 1, 0, 1, 0}
	if len(got) != len(want) {
		t.Fatalf("defaultManaCombination(5,2) = %v, want %v", got, want)
	}
	for i := range want {
		if got[i] != want[i] {
			t.Fatalf("defaultManaCombination(5,2) = %v, want %v", got, want)
		}
	}
}
