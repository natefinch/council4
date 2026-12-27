package rules

import (
	"math/rand/v2"
	"slices"
	"strings"
	"testing"

	"github.com/natefinch/council4/mtg/game"
	"github.com/natefinch/council4/mtg/game/action"
	"github.com/natefinch/council4/mtg/game/color"
	"github.com/natefinch/council4/mtg/game/id"
	"github.com/natefinch/council4/mtg/game/mana"
	"github.com/natefinch/council4/mtg/game/types"
	"github.com/natefinch/council4/mtg/game/zone"
)

// Source review: Flooded Woodlands, pinned Oracle corpus 6da9ced0e19bd384771ab8f14051cc45a8dc90302082b875fa6e039d2399a1b4,
// Oracle ID 413172aa-b508-4e67-b68e-6a749d2e8130, printing de89e9e1-485b-42e5-9728-5d6f948999e1 (Ice Age #290).
// "Green creatures can't attack unless their controller sacrifices a land of
// their choice for each green creature they control that's attacking. (This
// cost is paid as attackers are declared.)" The printing's
// https://api.scryfall.com/cards/de89e9e1-485b-42e5-9728-5d6f948999e1/rulings returned no rulings (2026-12-27).
// Wizards' Comprehensive Rules, effective 2026-11-06, linked TXT from
// https://magic.wizards.com/en/rules: https://media.wizards.com/2026/downloads/MagicCompRules%2020261106.txt.
// CR 508.1a–m: choose creatures and defenders, check restrictions and
// requirements (taxes need not be paid to satisfy a requirement), tap the
// chosen creatures unless they have vigilance (702.20b), lock the total cost,
// activate mana abilities if needed, pay all costs or none, then declare the
// surviving attackers. Colors are not exclusive and use the current layer-5
// result (105.2, 613.1e). CR 118.3/118.11, 400.7 and 701.21a: payment needs
// sufficient legal resources; a replacement can modify its result; sacrifice
// uses the current controlled permanent, moving the card to its owner's
// graveyard as a new object.
func TestFloodedWoodlandsSacrificesLandPerAttackingGreenCreature(t *testing.T) {
	g, ce := newSacrificeAttackTaxCombat()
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
	replay := g.Clone()
	log := &TurnLog{}
	if !ce.applyAttackersWithChoices(g, game.Player1, declare, reboundKickerAgents(agent), log) || !slices.Equal(picks, chosen) {
		t.Fatalf("expected three attackers and two chosen-land payments, chose %v", picks)
	}
	if !ce.applyAttackersWithChoices(replay, game.Player1, declare, replayAgentsFromTurnLog(log), &TurnLog{}) {
		t.Fatal("recorded sacrifice choices did not replay")
	}
	for _, branch := range []*game.Game{g, replay} {
		if !slices.Equal(branch.Combat.Attackers, declare.Attackers) ||
			!branch.Players[game.Player1].Graveyard.Contains(island.CardInstanceID) ||
			!branch.Players[game.Player2].Graveyard.Contains(swamp.CardInstanceID) {
			t.Fatal("combat or chosen lands' owner-zone destinations differ")
		}
		if forest, ok := permanentByObjectID(branch, spare.ObjectID); !ok || forest.Tapped {
			t.Fatal("unchosen land was tapped for mana or sacrificed")
		}
		var sacrifices, attacks []id.ID
		for _, event := range branch.Events {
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
	}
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
