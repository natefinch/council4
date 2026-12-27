package rules

import (
	"math/rand/v2"
	"slices"
	"strings"
	"testing"

	"github.com/natefinch/council4/mtg/cards"
	"github.com/natefinch/council4/mtg/game"
	"github.com/natefinch/council4/mtg/game/action"
	"github.com/natefinch/council4/mtg/game/color"
	"github.com/natefinch/council4/mtg/game/id"
	"github.com/natefinch/council4/mtg/game/mana"
	"github.com/natefinch/council4/mtg/game/types"
	"github.com/natefinch/council4/mtg/game/zone"
)

// Source review: pinned Oracle corpus 6da9ced0e19bd384771ab8f14051cc45a8dc90302082b875fa6e039d2399a1b4
// and Scryfall's current exact printing de89e9e1-485b-42e5-9728-5d6f948999e1
// (Ice Age #290; Oracle ID 413172aa-b508-4e67-b68e-6a749d2e8130) agree on
// {2}{U}{B}, Enchantment, and: "Green creatures can't attack unless their
// controller sacrifices a land of their choice for each green creature they
// control that's attacking. (This cost is paid as attackers are declared.)"
// https://api.scryfall.com/cards/de89e9e1-485b-42e5-9728-5d6f948999e1 was
// retrieved 2026-12-27; its rulings URI
// https://api.scryfall.com/cards/de89e9e1-485b-42e5-9728-5d6f948999e1/rulings
// returned {"object":"list","has_more":false,"data":[]}.
// Read Wizards' official Comprehensive Rules, effective 2026-11-06, TXT linked
// by https://magic.wizards.com/en/rules:
// https://media.wizards.com/2026/downloads/MagicCompRules%2020261106.txt.
// CR 508.1a-m requires choosing attackers and checking restrictions/requirements,
// then locking applicable costs, activating mana abilities if needed, paying
// all costs without partial payment, and only then making surviving creatures
// attacking; 508.1d does not require paying a tax to satisfy an attack
// requirement. CR 105.2 and 613.1e use current colors after layer 5; 118.3
// requires sufficient resources; 118.11 says modified payment actions still
// count as paying the cost. CR 701.21a and 400.7 make sacrifice use a permanent
// its controller controls and move it to its owner's graveyard as a new object.
// CR 702.20b exempts vigilance creatures from the attacker-tap action in 508.1f.
func TestFloodedWoodlandsSacrificesLandPerAttackingGreenCreature(t *testing.T) {
	t.Run("Flooded_Woodlands", func(t *testing.T) {
		registry := cards.NewDefaultRegistry()
		def, err := registry.LookupOracleID("413172aa-b508-4e67-b68e-6a749d2e8130")
		if err != nil || def.Name != "Flooded Woodlands" {
			t.Fatalf("exact Flooded Woodlands lookup = %v, %v", def, err)
		}

		g := game.NewGame([game.NumPlayers]game.PlayerConfig{})
		engine := NewEngineWithPrograms(nil, registry.Programs())
		setMainPhasePriority(g, game.Player2)
		cardID := addCardToHand(g, game.Player2, def)
		g.Players[game.Player2].ManaPool.Add(mana.C, 2)
		g.Players[game.Player2].ManaPool.Add(mana.U, 1)
		g.Players[game.Player2].ManaPool.Add(mana.B, 1)
		if !engine.applyAction(g, game.Player2, action.CastSpell(cardID, nil, 0, nil)) {
			t.Fatal("Flooded Woodlands could not be cast for {2}{U}{B}")
		}
		if !g.Players[game.Player2].ManaPool.IsEmpty() {
			t.Fatalf("mana after casting Flooded Woodlands = %v, want empty", g.Players[game.Player2].ManaPool)
		}
		engine.resolveTopOfStack(g, &TurnLog{})
		if _, ok := findPermanentByCardID(g, cardID); !ok {
			t.Fatal("Flooded Woodlands did not resolve onto the battlefield")
		}

		green := addCombatPermanent(g, game.Player1, registryCardDef(t, "Grizzly Bears"))
		painted := addCombatPermanent(g, game.Player1, registryCardDef(t, "Grizzly Bears"))
		red := addCombatPermanent(g, game.Player1, registryCardDef(t, "Grizzly Bears"))
		g.ContinuousEffects = append(g.ContinuousEffects,
			game.ContinuousEffect{Layer: game.LayerColor, AffectedObjectID: painted.ObjectID, SetColors: []color.Color{color.Blue, color.Green}},
			game.ContinuousEffect{Layer: game.LayerColor, AffectedObjectID: red.ObjectID, SetColors: []color.Color{color.Red}},
		)
		planeswalker := addCombatPermanent(g, game.Player3, registryCardDef(t, "Jace Beleren"))
		battle := addCombatPermanent(g, game.Player4, &game.CardDef{CardFace: game.CardFace{Name: "Protected battle", Types: []types.Card{types.Battle}}})
		spare := addBasicLandPermanent(g, game.Player1, types.Forest)
		island := addBasicLandPermanent(g, game.Player1, types.Island)
		island.Tapped = true
		// A land controlled but not owned by the attacker is a legal payment.
		swamp := addBasicLandPermanent(g, game.Player2, types.Swamp)
		swamp.Controller = game.Player1
		addBasicLandPermanent(g, game.Player2, types.Mountain)
		declare := action.DeclareAttackersAction{Attackers: []game.AttackDeclaration{
			{Attacker: green.ObjectID, Target: game.AttackTarget{Player: game.Player4, BattleID: battle.ObjectID}},
			{Attacker: painted.ObjectID, Target: game.AttackTarget{Player: game.Player3, PlaneswalkerID: planeswalker.ObjectID}},
			{Attacker: red.ObjectID, Target: game.AttackTarget{Player: game.Player2}},
		}}
		chosen := []id.ID{swamp.ObjectID, island.ObjectID}
		var picks []id.ID
		agent := &costedObservationAgent{t: t, choose: func(_ PlayerObservation, req game.ChoiceRequest) []int {
			if req.Player != game.Player1 || req.Prompt != "Sacrifice a permanent" || len(picks) >= len(chosen) {
				t.Fatalf("unexpected attack payment choice: %+v", req)
			}
			want := chosen[len(picks)]
			index := -1
			for _, option := range req.Options {
				if len(option.Targets) != 1 {
					t.Fatalf("expected one permanent identity in each choice: %+v", option)
				}
				object := option.Targets[0].PermanentID
				if object != spare.ObjectID && !slices.Contains(chosen[len(picks):], object) {
					t.Fatalf("ineligible or already chosen permanent offered: %v", object)
				}
				if object == want {
					index = option.Index
				}
			}
			if index < 0 {
				t.Fatalf("chosen land %v not offered", want)
			}
			picks = append(picks, want)
			return []int{index}
		}}
		g.Turn.ActivePlayer, g.Turn.PriorityPlayer = game.Player1, game.Player1
		g.Turn.Phase, g.Turn.Step = game.PhaseCombat, game.StepDeclareAttackers
		g.Combat = &game.CombatState{}
		declareEngine := combatEngine{engine}
		if !declareEngine.applyAttackersWithChoices(g, game.Player1, declare, reboundKickerAgents(agent), &TurnLog{}) ||
			!slices.Equal(picks, chosen) {
			t.Fatalf("expected three attackers and two chosen-land payments, chose %v", picks)
		}
		if !slices.Equal(g.Combat.Attackers, declare.Attackers) ||
			!g.Players[game.Player1].Graveyard.Contains(island.CardInstanceID) ||
			!g.Players[game.Player2].Graveyard.Contains(swamp.CardInstanceID) {
			t.Fatal("combat or chosen lands' owner-zone destinations differ")
		}
		if forest, ok := permanentByObjectID(g, spare.ObjectID); !ok || forest.Tapped {
			t.Fatal("unchosen land was tapped for mana or sacrificed")
		}
		var sacrifices, attacks []id.ID
		for _, event := range g.Events {
			switch event.Kind {
			case game.EventPermanentSacrificed:
				if len(attacks) != 0 {
					t.Fatal("a sacrifice was paid after the attack was declared")
				}
				sacrifices = append(sacrifices, event.PermanentID)
			case game.EventAttackerDeclared:
				attacks = append(attacks, event.PermanentID)
			}
		}
		if !slices.Equal(sacrifices, chosen) || len(attacks) != 3 {
			t.Fatalf("sacrifices %v, attack events %v", sacrifices, attacks)
		}
	})
}

func newSacrificeAttackTaxCombat() (*game.Game, combatEngine) {
	g := game.NewGame([game.NumPlayers]game.PlayerConfig{})
	g.Combat = &game.CombatState{}
	g.Turn.Phase, g.Turn.Step, g.Turn.ActivePlayer = game.PhaseCombat, game.StepDeclareAttackers, game.Player1
	addSacrificeAttackTaxFixture(g)
	return g, combatEngine{NewEngine(nil)}
}

func addSacrificeAttackTaxFixture(g *game.Game) {
	addCombatPermanent(g, game.Player2, &game.CardDef{CardFace: game.CardFace{
		Name: "Flooded Woodlands", Types: []types.Card{types.Enchantment},
		StaticAbilities: []game.StaticAbility{{RuleEffects: []game.RuleEffect{{
			Kind:                   game.RuleEffectAttackTaxPerCreature,
			AffectedPlayer:         game.PlayerAny,
			AffectedSelection:      game.Selection{ColorsAny: []color.Color{color.Green}},
			AttackTaxSacrificeType: types.Land,
		}}}},
	}})
}

func TestSacrificeAttackTaxWithholdsIncompletePayment(t *testing.T) {
	g, ce := newSacrificeAttackTaxCombat()
	first := addCombatPermanent(g, game.Player1, registryCardDef(t, "Grizzly Bears"))
	second := addCombatPermanent(g, game.Player1, registryCardDef(t, "Grizzly Bears"))
	forest := addBasicLandPermanent(g, game.Player1, types.Forest)
	phased := addBasicLandPermanent(g, game.Player1, types.Island)
	phased.PhasedOut = true
	addCombatPermanent(g, game.Player1, &game.CardDef{CardFace: game.CardFace{
		Name: "Land that cannot be sacrificed", Types: []types.Card{types.Land},
		StaticAbilities: []game.StaticAbility{{RuleEffects: []game.RuleEffect{{
			Kind: game.RuleEffectCantBeSacrificed, AffectedSource: true,
		}}}},
	}})
	addBasicLandPermanent(g, game.Player2, types.Mountain)
	addAttackTaxPermanent(g, game.Player2, 1)
	payer := g.Players[game.Player1]
	payer.ManaPool.Add(mana.C, 2)
	target := game.AttackTarget{Player: game.Player2}
	attackers := []game.AttackDeclaration{{Attacker: first.ObjectID, Target: target}, {Attacker: second.ObjectID, Target: target}}
	for _, act := range ce.legalAttackers(g, game.Player1) {
		payload, _ := act.DeclareAttackersPayload()
		if len(payload.Attackers) > 1 {
			t.Fatal("the same eligible land was counted twice for an offered declaration")
		}
	}
	events := len(g.Events)
	if ce.applyAttackers(g, game.Player1, action.DeclareAttackersAction{Attackers: attackers}) ||
		first.Tapped || second.Tapped || forest.Tapped || payer.Graveyard.Size() != 0 ||
		payer.ManaPool.Total() != 2 || g.Combat.AttackDeclarationComplete || len(g.Events) != events {
		t.Fatal("unaffordable declaration mutated resources, tapped attackers, or emitted events")
	}
	// Having an affordable taxed attack never obliges a player to attack.
	if !ce.applyAttackers(g, game.Player1, action.DeclareAttackersAction{}) || payer.Graveyard.Size() != 0 || payer.ManaPool.Total() != 2 {
		t.Fatal("declining to attack paid part of an attack tax")
	}
}

func TestSacrificeAttackTaxCombinesWithGenericMana(t *testing.T) {
	g, ce := newSacrificeAttackTaxCombat()
	bear := addCombatPermanent(g, game.Player1, registryCardDef(t, "Grizzly Bears"))
	forest := addBasicLandPermanent(g, game.Player1, types.Forest)
	addCombatPermanent(g, game.Player2, registryCardDef(t, "Propaganda"))
	payer := g.Players[game.Player1]
	declare := action.DeclareAttackersAction{Attackers: []game.AttackDeclaration{{
		Attacker: bear.ObjectID, Target: game.AttackTarget{Player: game.Player2},
	}}}
	if ce.applyAttackers(g, game.Player1, declare) || bear.Tapped || forest.Tapped ||
		payer.Graveyard.Size() != 0 || payer.ManaPool.Total() != 0 {
		t.Fatal("a payable sacrifice was consumed even though the mana tax was short")
	}
	payer.ManaPool.Add(mana.C, 1)
	// The land can tap for mana before being sacrificed, but cannot be used
	// as two consuming payments.
	if !ce.applyAttackers(g, game.Player1, declare) || !bear.Tapped || !forest.Tapped ||
		!payer.Graveyard.Contains(forest.CardInstanceID) || payer.ManaPool.Total() != 0 {
		t.Fatal("did not pay both the generic tax and the land sacrifice as one payment")
	}
}

func TestSacrificeAttackTaxDoesNotForcePaymentForMustAttack(t *testing.T) {
	g, ce := newSacrificeAttackTaxCombat()
	addRequired := func(c color.Color) *game.Permanent {
		return addCombatPermanent(g, game.Player1, &game.CardDef{CardFace: game.CardFace{
			Name: "Required attacker", Types: []types.Card{types.Creature}, Colors: []color.Color{c},
			StaticAbilities: []game.StaticAbility{game.MustAttackStaticBody},
		}})
	}
	green, red := addRequired(color.Green), addRequired(color.Red)
	forest := addBasicLandPermanent(g, game.Player1, types.Forest)
	if ce.attackersLegal(g, game.Player1, action.DeclareAttackersAction{}) {
		t.Fatal("tax on the green creature excused the untaxed red creature")
	}
	target := game.AttackTarget{Player: game.Player2}
	declare := action.DeclareAttackersAction{Attackers: []game.AttackDeclaration{{Attacker: red.ObjectID, Target: target}}}
	if !ce.applyAttackers(g, game.Player1, declare) || green.Tapped || !red.Tapped || forest.Tapped ||
		g.Players[game.Player1].Graveyard.Size() != 0 {
		t.Fatal("must attack required paying the tax, or taxed the red creature")
	}
}

func TestSacrificeAttackTaxCanConsumeChosenAttacker(t *testing.T) {
	g, ce := newSacrificeAttackTaxCombat()
	landCreature := addCombatPermanent(g, game.Player1, &game.CardDef{CardFace: game.CardFace{
		Name: "Animated green land", Types: []types.Card{types.Land, types.Creature}, Colors: []color.Color{color.Green},
	}})
	declare := action.DeclareAttackersAction{Attackers: []game.AttackDeclaration{{
		Attacker: landCreature.ObjectID, Target: game.AttackTarget{Player: game.Player2},
	}}}
	if !ce.applyAttackers(g, game.Player1, declare) || !g.Players[game.Player1].Graveyard.Contains(landCreature.CardInstanceID) ||
		len(g.Combat.Attackers) != 0 || g.Combat.AttackersDeclared || g.Combat.PlayersAttacked[game.Player2] ||
		!g.Combat.AttackDeclarationComplete || !landCreature.Tapped {
		t.Fatal("a land sacrificed during payment was recorded as an attacking creature")
	}
	tap, sacrifice := -1, -1
	for i, event := range g.Events {
		switch event.Kind {
		case game.EventAttackerDeclared:
			t.Fatal("an attack event was emitted for a sacrificed land creature")
		case game.EventPermanentTapped:
			tap = i
		case game.EventPermanentSacrificed:
			sacrifice = i
		}
	}
	if tap < 0 || sacrifice <= tap {
		t.Fatal("the chosen attacker did not tap before it was sacrificed")
	}
}

func TestSacrificeAttackTaxAllowsReplacedDestination(t *testing.T) {
	g, ce := newSacrificeAttackTaxCombat()
	bear := addCombatPermanent(g, game.Player1, registryCardDef(t, "Grizzly Bears"))
	land := addBasicLandPermanent(g, game.Player1, types.Forest)
	rip := addCombatPermanent(g, game.Player2, registryCardDef(t, "Rest in Peace"))
	registerPermanentReplacementEffects(g, rip)
	declare := action.DeclareAttackersAction{Attackers: []game.AttackDeclaration{{
		Attacker: bear.ObjectID, Target: game.AttackTarget{Player: game.Player2},
	}}}
	payer := g.Players[game.Player1]
	if !ce.applyAttackers(g, game.Player1, declare) || !bear.Tapped ||
		!payer.Exile.Contains(land.CardInstanceID) || payer.Graveyard.Size() != 0 ||
		!slices.ContainsFunc(g.Events, func(e game.Event) bool {
			return e.Kind == game.EventPermanentSacrificed && e.PermanentID == land.ObjectID && e.ToZone == zone.Exile
		}) {
		t.Fatal("the exile replacement erased the sacrifice or prevented the attack")
	}
}

func TestSacrificeAttackTaxOpaqueFailureUndoesDeclarationTaps(t *testing.T) {
	g, engine, _, _ := costedOpaqueFixture(t, rand.New(&costedOpaqueSource{word: 37}), "battlefield")
	ce := combatEngine{engine}
	addSacrificeAttackTaxFixture(g)
	addCombatPermanent(g, game.Player2, registryCardDef(t, "Propaganda"))
	forest := addBasicLandPermanent(g, game.Player1, types.Forest)
	attacker := addCombatPermanent(g, game.Player1, registryCardDef(t, "Grizzly Bears"))
	g.Combat = &game.CombatState{}
	g.Turn.Phase, g.Turn.Step, g.Turn.ActivePlayer = game.PhaseCombat, game.StepDeclareAttackers, game.Player1
	declare := action.DeclareAttackersAction{Attackers: []game.AttackDeclaration{{
		Attacker: attacker.ObjectID, Target: game.AttackTarget{Player: game.Player2},
	}}}
	triedOpaque := false
	agent := &costedObservationAgent{t: t, choose: func(_ PlayerObservation, req game.ChoiceRequest) []int {
		for _, option := range req.Options {
			if strings.Contains(option.Label, "(opaque)") {
				triedOpaque = true
				if !attacker.Tapped {
					t.Fatal("mana ability window opened before the attacker tapped")
				}
				return []int{option.Index}
			}
		}
		return req.DefaultSelection
	}}
	events := len(g.Events)
	if ce.applyAttackersWithChoices(g, game.Player1, declare, reboundKickerAgents(agent), &TurnLog{}) ||
		!triedOpaque || attacker.Tapped || forest.Tapped || countTokenPermanentsNamed(g, "Opaque token") != 0 ||
		g.Players[game.Player1].Graveyard.Size() != 0 || g.Players[game.Player1].ManaPool.Total() != 0 ||
		g.Combat.AttackDeclarationComplete || len(g.Events) != events {
		t.Fatal("failed combined payment did not restore the whole declaration")
	}
	if !ce.applyAttackers(g, game.Player1, declare) || !attacker.Tapped || g.Players[game.Player1].Graveyard.Size() != 1 {
		t.Fatal("restored combat could not redeclare and pay both costs")
	}
}
