package rules

import (
	"math/rand/v2"
	"slices"
	"strings"
	"testing"

	"github.com/natefinch/council4/mtg/game"
	"github.com/natefinch/council4/mtg/game/action"
	"github.com/natefinch/council4/mtg/game/cost"
	"github.com/natefinch/council4/mtg/game/mana"
	"github.com/natefinch/council4/mtg/game/types"
)

// Source review: Norn's Annex, Oracle 9a1fbe72-4a17-42be-8e23-d7d30a5e59c1,
// Commander Masters printing d25bbe18-709c-4ed3-a047-5578ecfaaba7, {3}{W/P}{W/P} Artifact.
// Pinned Oracle (matches the current printing API):
// "({W/P} can be paid with either {W} or 2 life.)\nCreatures can't attack you or planeswalkers you control unless their controller pays {W/P} for each of those creatures."
// https://api.scryfall.com/cards/d25bbe18-709c-4ed3-a047-5578ecfaaba7/rulings
// (WotC, 2011-06-01): choose each payment independently across attackers and
// sources; a must-attack creature needn't pay; 1 life cannot pay 2 life.
// Official CR, effective November 6, 2026:
// https://media.wizards.com/2026/downloads/MagicCompRules%2020261106.txt
// 107.4f, 118.3–3b and 119.8: one white mana or a payable 2 life per symbol.
// 508.1b–d: check defender and requirements without forcing a taxed attack.
// 508.1f–k, 605.3a and 734.1: tap, lock the combined tax, allow mana abilities
// for mana payments, and pay in full before attackers are declared or undo.
func TestNornsAnnexPhyrexianAttackTaxPaidWithLife(t *testing.T) {
	g, ce := newPhyrexianAttackTaxCombat()
	attacker := addCombatCreaturePermanentWithPower(g, game.Player1, 2)
	addPhyrexianAttackTaxFixture(g, "Norn's Annex")
	planeswalker := addCombatPermanent(g, game.Player2, &game.CardDef{CardFace: game.CardFace{
		Name: "Protected planeswalker", Types: []types.Card{types.Planeswalker},
	}})
	g.Players[game.Player1].Life = 10
	declaration := action.DeclareAttackersAction{Attackers: []game.AttackDeclaration{{
		Attacker: attacker.ObjectID,
		Target:   game.AttackTarget{Player: game.Player2, PlaneswalkerID: planeswalker.ObjectID},
	}}}
	if !ce.attackersLegal(g, game.Player1, declaration) {
		t.Fatal("a creature with 10 life and no mana should be able to pay Norn's Annex's {W/P} tax with 2 life and attack its controller's planeswalker")
	}
	agent := &controlScript{
		action: func(_ PlayerObservation, legal []action.Action) action.Action {
			for _, candidate := range legal {
				if declare, ok := candidate.DeclareAttackersPayload(); ok && len(declare.Attackers) == 1 &&
					declare.Attackers[0] == declaration.Attackers[0] {
					return candidate
				}
			}
			t.Fatal("the Engine did not offer the life-payable planeswalker attack")
			return action.Pass()
		},
		choice: func(_ PlayerObservation, req game.ChoiceRequest) []int {
			t.Fatalf("life-only attack tax unexpectedly prompted for %q", req.Prompt)
			return nil
		},
	}
	start := len(g.Events)
	ce.declareAttackers(g, reboundKickerAgents(agent), &TurnLog{})
	if got := g.Players[game.Player1].Life; got != 8 {
		t.Fatalf("attacker life = %d, want 8 after paying 2 life", got)
	}
	if len(g.Combat.Attackers) != 1 || g.Combat.Attackers[0] != declaration.Attackers[0] {
		t.Fatal("the attacker was not declared against the protected planeswalker")
	}
	var events []game.EventKind
	for _, ev := range g.Events[start:] {
		switch ev.Kind {
		case game.EventPermanentTapped, game.EventLifeLost, game.EventAttackerDeclared:
			events = append(events, ev.Kind)
		}
	}
	if !slices.Equal(events, []game.EventKind{game.EventPermanentTapped, game.EventLifeLost, game.EventAttackerDeclared}) {
		t.Fatalf("want declaration tap, life payment, then attacker event; got %v", events)
	}
}

func newPhyrexianAttackTaxCombat() (*game.Game, combatEngine) {
	g := game.NewGame([game.NumPlayers]game.PlayerConfig{})
	g.Combat = &game.CombatState{}
	g.Turn.Phase, g.Turn.Step, g.Turn.ActivePlayer = game.PhaseCombat, game.StepDeclareAttackers, game.Player1
	return g, combatEngine{NewEngine(nil)}
}

func addPhyrexianAttackTaxFixture(g *game.Game, name string) {
	addCombatPermanent(g, game.Player2, &game.CardDef{CardFace: game.CardFace{
		Name: name, Types: []types.Card{types.Artifact},
		StaticAbilities: []game.StaticAbility{{RuleEffects: []game.RuleEffect{{
			Kind: game.RuleEffectAttackTaxPerCreature, AffectedPlayer: game.PlayerYou,
			AttackTaxIncludesPlaneswalkers: true, AttackTaxPhyrexianColor: mana.W,
		}}}},
	}})
}

func TestPhyrexianAttackTaxChoicesAndLifeBudget(t *testing.T) {
	for _, tc := range []struct {
		name                                string
		attackers, taxes, life, white, blue int
		firstChoice                         string
		lifeLocked, otherDefender           bool
		wantLegal                           bool
		wantLife, wantWhite                 int
	}{
		{name: "force white mana", attackers: 1, taxes: 1, life: 1, white: 1, wantLegal: true, wantLife: 1},
		{name: "choose life over available white", attackers: 1, taxes: 1, life: 4, white: 1, firstChoice: "Pay 2 life", wantLegal: true, wantLife: 2, wantWhite: 1},
		{name: "mix across attackers", attackers: 2, taxes: 1, life: 3, white: 1, firstChoice: "Pay with mana", wantLegal: true, wantLife: 1},
		{name: "mix across sources", attackers: 1, taxes: 2, life: 3, white: 1, firstChoice: "Pay 2 life", wantLegal: true, wantLife: 1},
		{name: "shared life budget is short", attackers: 2, taxes: 1, life: 3, wantLife: 3},
		{name: "exact life is payable", attackers: 1, taxes: 2, life: 4, wantLegal: true},
		{name: "wrong color and not enough life", attackers: 1, taxes: 1, life: 1, blue: 1, wantLife: 1},
		{name: "life cannot change", attackers: 1, taxes: 1, life: 10, lifeLocked: true, wantLife: 10},
		{name: "different defender pays nothing", attackers: 1, taxes: 1, life: 1, otherDefender: true, wantLegal: true, wantLife: 1},
	} {
		t.Run(tc.name, func(t *testing.T) {
			g, ce := newPhyrexianAttackTaxCombat()
			payer := g.Players[game.Player1]
			payer.Life = tc.life
			payer.ManaPool.Add(mana.W, tc.white)
			payer.ManaPool.Add(mana.U, tc.blue)
			for range tc.taxes {
				addPhyrexianAttackTaxFixture(g, "Phyrexian attack tax")
			}
			if tc.lifeLocked {
				addCombatPermanent(g, game.Player1, &game.CardDef{CardFace: game.CardFace{
					Name: "Life lock", Types: []types.Card{types.Enchantment},
					StaticAbilities: []game.StaticAbility{{RuleEffects: []game.RuleEffect{{
						Kind: game.RuleEffectLifeTotalCantChange, AffectedPlayer: game.PlayerYou,
					}}}},
				}})
			}
			defender := game.Player2
			if tc.otherDefender {
				defender = game.Player3
			}
			var declaration action.DeclareAttackersAction
			var attackers []*game.Permanent
			for range tc.attackers {
				attacker := addCombatCreaturePermanentWithPower(g, game.Player1, 2)
				attackers = append(attackers, attacker)
				declaration.Attackers = append(declaration.Attackers, game.AttackDeclaration{
					Attacker: attacker.ObjectID, Target: game.AttackTarget{Player: defender},
				})
			}
			events := len(g.Events)
			if got := ce.attackersLegal(g, game.Player1, declaration); got != tc.wantLegal {
				t.Fatalf("legal = %v, want %v", got, tc.wantLegal)
			}
			if payer.Life != tc.life || payer.ManaPool.Total() != tc.white+tc.blue || len(g.Events) != events {
				t.Fatal("attack legality spent resources or emitted events")
			}
			choices := 0
			agent := &controlScript{choice: func(_ PlayerObservation, req game.ChoiceRequest) []int {
				if req.Prompt == "Choose Phyrexian payment" {
					choices++
					for _, option := range req.Options {
						if option.Label == tc.firstChoice {
							return []int{option.Index}
						}
					}
					t.Fatalf("did not offer %q: %+v", tc.firstChoice, req.Options)
				}
				return req.DefaultSelection
			}}
			if got := ce.applyAttackersWithChoices(g, game.Player1, declaration, reboundKickerAgents(agent), &TurnLog{}); got != tc.wantLegal {
				t.Fatalf("paid declaration = %v, want %v", got, tc.wantLegal)
			}
			if (tc.firstChoice != "" && choices != 1) || (tc.firstChoice == "" && choices != 0) {
				t.Fatalf("unexpected number of payment choices: %d", choices)
			}
			if payer.Life != tc.wantLife || payer.ManaPool.Amount(mana.W) != tc.wantWhite || payer.ManaPool.Amount(mana.U) != tc.blue {
				t.Fatalf("after declaration: life=%d, white=%d, blue=%d", payer.Life, payer.ManaPool.Amount(mana.W), payer.ManaPool.Amount(mana.U))
			}
			if tc.wantLegal && len(g.Combat.Attackers) != tc.attackers ||
				!tc.wantLegal && (g.Combat.AttackDeclarationComplete || len(g.Events) != events) {
				t.Fatal("combat or event state disagreed with the payment outcome")
			}
			for _, attacker := range attackers {
				if attacker.Tapped != tc.wantLegal {
					t.Fatal("chosen attacker tapped without paying, or did not tap on attack")
				}
			}
		})
	}
}

func TestPhyrexianAttackTaxCombinesWithGenericAndSacrifice(t *testing.T) {
	g, ce := newPhyrexianAttackTaxCombat()
	addPhyrexianAttackTaxFixture(g, "Phyrexian attack tax")
	addSacrificeAttackTaxFixture(g)
	addFixedPlaneswalkerAttackTaxPermanent(g, game.Player2)
	attacker := addCombatPermanent(g, game.Player1, registryCardDef(t, "Grizzly Bears"))
	plains := addBasicLandPermanent(g, game.Player1, types.Plains)
	payer := g.Players[game.Player1]
	payer.Life = 1
	declaration := action.DeclareAttackersAction{Attackers: []game.AttackDeclaration{{
		Attacker: attacker.ObjectID, Target: game.AttackTarget{Player: game.Player2},
	}}}
	if ce.applyAttackers(g, game.Player1, declaration) || attacker.Tapped || plains.Tapped || payer.Graveyard.Size() != 0 {
		t.Fatal("one white mana cannot pay both the generic and Phyrexian components")
	}
	payer.ManaPool.Add(mana.C, 1)
	if !ce.applyAttackers(g, game.Player1, declaration) || !attacker.Tapped || !plains.Tapped ||
		payer.Life != 1 || payer.ManaPool.Total() != 0 || !payer.Graveyard.Contains(plains.CardInstanceID) ||
		len(g.Combat.Attackers) != 1 {
		t.Fatal("did not pay the whole tax with {C}, Plains's {W}, and sacrificing Plains")
	}
}

func TestPhyrexianAttackTaxAllowsDecliningMustAttack(t *testing.T) {
	g, ce := newPhyrexianAttackTaxCombat()
	addPhyrexianAttackTaxFixture(g, "Phyrexian attack tax")
	for _, player := range []game.PlayerID{game.Player3, game.Player4} {
		g.Players[player].Eliminated = true
		g.TurnOrder.Eliminate(player)
	}
	attacker := addCombatPermanent(g, game.Player1, &game.CardDef{CardFace: game.CardFace{
		Name: "Required attacker", Types: []types.Card{types.Creature},
		StaticAbilities: []game.StaticAbility{game.MustAttackStaticBody},
	}})
	life := g.Players[game.Player1].Life
	if !ce.applyAttackers(g, game.Player1, action.DeclareAttackersAction{}) ||
		attacker.Tapped || len(g.Combat.Attackers) != 0 || g.Players[game.Player1].Life != life {
		t.Fatal("must attack cannot force payment of a Phyrexian tax")
	}
}

func TestPhyrexianAttackTaxManaFromChosenCreature(t *testing.T) {
	for _, mode := range []string{"taps to attack", "vigilance", "sacrifice for mana"} {
		t.Run(mode, func(t *testing.T) {
			g, ce := newPhyrexianAttackTaxCombat()
			addPhyrexianAttackTaxFixture(g, "Phyrexian attack tax")
			g.Players[game.Player1].Life = 1
			additional := cost.AdditionalTap
			if mode == "sacrifice for mana" {
				additional = cost.AdditionalSacrificeSource
			}
			face := game.CardFace{Name: "Mana creature", Types: []types.Card{types.Creature},
				ManaAbilities: []game.ManaAbility{{
					AdditionalCosts: []cost.Additional{{Kind: additional, Amount: 1}},
					Content: game.Mode{Sequence: []game.Instruction{{
						Primitive: game.AddMana{ManaColor: mana.W, Amount: game.Fixed(1)},
					}}}.Ability(),
				}},
			}
			if mode == "vigilance" {
				face.StaticAbilities = []game.StaticAbility{{KeywordAbilities: game.SimpleKeywords(game.Vigilance)}}
			}
			attacker := addCombatPermanent(g, game.Player1, &game.CardDef{CardFace: face})
			declaration := action.DeclareAttackersAction{Attackers: []game.AttackDeclaration{{
				Attacker: attacker.ObjectID, Target: game.AttackTarget{Player: game.Player2},
			}}}
			legal := mode != "taps to attack"
			if ce.attackersLegal(g, game.Player1, declaration) != legal || attacker.Tapped {
				t.Fatal("forecast did not use declaration tap state or mutated the live attacker")
			}
			if ce.applyAttackers(g, game.Player1, declaration) != legal {
				t.Fatal("mana use disagreed with the forecast after declaration taps")
			}
			switch mode {
			case "vigilance":
				if !attacker.Tapped || len(g.Combat.Attackers) != 1 {
					t.Fatal("vigilant attacker did not tap for white mana and attack")
				}
			case "sacrifice for mana":
				if !g.Players[game.Player1].Graveyard.Contains(attacker.CardInstanceID) || len(g.Combat.Attackers) != 0 {
					t.Fatal("sacrificed mana source incorrectly became an attacker")
				}
			}
		})
	}
}

func TestPhyrexianAttackTaxFailureReversesDeclarationTaps(t *testing.T) {
	g, engine, _, _ := costedOpaqueFixture(t, rand.New(&costedOpaqueSource{word: 37}), "battlefield")
	ce := combatEngine{engine}
	addPhyrexianAttackTaxFixture(g, "Phyrexian attack tax")
	plains := addBasicLandPermanent(g, game.Player1, types.Plains)
	attacker := addCombatCreaturePermanentWithPower(g, game.Player1, 2)
	g.Players[game.Player1].Life = 1
	g.Combat = &game.CombatState{}
	g.Turn.Phase, g.Turn.Step, g.Turn.ActivePlayer = game.PhaseCombat, game.StepDeclareAttackers, game.Player1
	declaration := action.DeclareAttackersAction{Attackers: []game.AttackDeclaration{{
		Attacker: attacker.ObjectID, Target: game.AttackTarget{Player: game.Player2},
	}}}
	triedOpaque := false
	agent := &controlScript{choice: func(_ PlayerObservation, req game.ChoiceRequest) []int {
		for _, option := range req.Options {
			if strings.Contains(option.Label, "(opaque)") {
				triedOpaque = true
				if !attacker.Tapped {
					t.Fatal("mana window opened before the attacker tapped")
				}
				return []int{option.Index}
			}
		}
		return req.DefaultSelection
	}}
	events := len(g.Events)
	if ce.applyAttackersWithChoices(g, game.Player1, declaration, reboundKickerAgents(agent), &TurnLog{}) ||
		!triedOpaque || attacker.Tapped || plains.Tapped || g.Players[game.Player1].Life != 1 ||
		g.Players[game.Player1].ManaPool.Total() != 0 || g.Combat.AttackDeclarationComplete || len(g.Events) != events {
		t.Fatal("failed white mana payment did not reverse the declaration")
	}
	if !ce.applyAttackers(g, game.Player1, declaration) || !plains.Tapped || !attacker.Tapped {
		t.Fatal("revised declaration did not pay with Plains's white mana")
	}
}
