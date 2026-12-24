package rules

import (
	"testing"

	"github.com/natefinch/council4/mtg/game"
	"github.com/natefinch/council4/mtg/game/action"
	"github.com/natefinch/council4/mtg/game/color"
	"github.com/natefinch/council4/mtg/game/cost"
	"github.com/natefinch/council4/mtg/game/mana"
	"github.com/natefinch/council4/mtg/game/types"
	"github.com/natefinch/council4/opt"
)

const damageLifeFloorText = "Damage that would reduce your life total to less than 1 reduces it to 1 instead."

// Source review: Ali from Cairo, Oracle 6517edb3-30e2-40ba-b6e4-4554b4bbb342,
// printing 2719516a-7a47-413e-b1a3-15543d229e08. The pinned corpus and
// https://api.scryfall.com/cards/2719516a-7a47-413e-b1a3-15543d229e08/rulings
// (verified 2026-12-23) give {2}{R}{R}, 0/1 Human, the text above,
// and three 2004-10-04 rulings: only damage-induced life loss changes, the
// full damage is dealt, and Ali still works during its own lethal damage.
// The same floor on Sustaining Spirit (9fe9e2e6-c430-4806-b833-dc6d91f7ed80,
// 2008-10-01) and Fortune Thief (b9700b3c-c309-4305-8761-3cf3ec902639,
// 2018-03-16) expressly works on unpreventable damage and doesn't apply below
// 1. See https://media.wizards.com/2026/downloads/MagicCompRules%2020261106.txt,
// 119.2–4, 120.3a/f, 120.4b–d (Worship example), 614.1, and 615.12.
func TestDamageLifeFloorRepresentative(t *testing.T) {
	t.Run("Ali from Cairo", func(t *testing.T) {
		g := game.NewGame([game.NumPlayers]game.PlayerConfig{})
		engine := NewEngine(nil)
		cardID := addCardToHand(g, game.Player1, &game.CardDef{CardFace: game.CardFace{
			Name:                 "Ali from Cairo",
			ManaCost:             opt.Val(cost.Mana{cost.O(2), cost.R, cost.R}),
			Types:                []types.Card{types.Creature},
			Subtypes:             []types.Sub{types.Human},
			Colors:               []color.Color{color.Red},
			Power:                opt.Val(game.PT{Value: 0}),
			Toughness:            opt.Val(game.PT{Value: 1}),
			ReplacementAbilities: []game.ReplacementAbility{game.DamageLifeFloorReplacement(damageLifeFloorText)},
		}})
		setMainPhasePriority(g, game.Player1)
		g.Players[game.Player1].ManaPool.Add(mana.C, 2)
		g.Players[game.Player1].ManaPool.Add(mana.R, 2)
		g.Players[game.Player1].Life = 2
		if !engine.applyAction(g, game.Player1, action.CastSpell(cardID, nil, 0, nil)) {
			t.Fatal("casting Ali for {2}{R}{R} failed")
		}
		engine.resolveTopOfStack(g, &TurnLog{})
		if len(g.Battlefield) != 1 || g.Battlefield[0].CardInstanceID != cardID {
			t.Fatal("Ali did not resolve onto the battlefield")
		}
		ali := g.Battlefield[0]
		source := addColoredSourceCard(g, game.Player2, color.Red)
		dealt := resolveDamageBatch(g, []damageEvent{
			{sourceID: source, controller: game.Player2, amount: 5, player: game.Player1},
			{sourceID: source, controller: game.Player2, amount: 5, permanent: ali},
		}, g.IDGen.Next(), false, nil)
		if dealt[0].amount != 5 || dealt[1].amount != 5 || g.Players[game.Player1].Life != 1 {
			t.Fatalf("damage to player/Ali = %d/%d, life = %d; want 5/5 damage and 1 life",
				dealt[0].amount, dealt[1].amount, g.Players[game.Player1].Life)
		}
		engine.applyStateBasedActions(g)
		if !g.Players[game.Player1].Graveyard.Contains(cardID) || !isPlayerAlive(g, game.Player1) {
			t.Fatal("Ali should die to lethal damage while its controller survives")
		}
		dealPlayerDamage(g, source, 0, game.Player2, game.Player1, 1, false)
		if got := g.Players[game.Player1].Life; got != 0 {
			t.Fatalf("life after further damage without Ali = %d, want 0", got)
		}
	})
}

func addDamageLifeFloor(t *testing.T, g *game.Game, player game.PlayerID) {
	t.Helper()
	addReplacementPermanent(t, g, player, &game.CardDef{CardFace: game.CardFace{
		Name:                 "Life floor fixture",
		Types:                []types.Card{types.Enchantment},
		ReplacementAbilities: []game.ReplacementAbility{game.DamageLifeFloorReplacement(damageLifeFloorText)},
	}})
}

func TestDamageLifeFloorPreservesUnpreventableDamageResults(t *testing.T) {
	g := game.NewGame([game.NumPlayers]game.PlayerConfig{})
	engine := NewEngine(nil)
	source := addCombatCreaturePermanentWithPower(g, game.Player2, 5, game.Lifelink)
	addDamageLifeFloor(t, g, game.Player1)
	addTriggeredPermanent(g, game.Player2, &game.TriggerPattern{
		Event: game.EventDamageDealt, Player: game.TriggerPlayerOpponent, DamageRecipient: game.DamageRecipientPlayer,
	}, []game.Instruction{{Primitive: game.Draw{Amount: game.Fixed(1), Player: game.ControllerReference()}}}, nil)
	resolveInstruction(engine, g, &game.StackObject{Controller: game.Player1}, game.PreventDamage{All: true, Global: true}, nil)
	g.Players[game.Player1].Life = 2
	resolvePermanentDamage(engine, g, source, game.Damage{
		Amount: game.Fixed(5), Recipient: game.PlayerDamageRecipient(game.TargetPlayerReference(0)), CantBePrevented: true,
	}, game.PlayerTarget(game.Player1))

	if p1, p2 := lifeTotals(g); p1 != 1 || p2 != 45 {
		t.Fatalf("life totals = %d/%d, want 1/45 (1 life lost and full lifelink)", p1, p2)
	}
	if countEventsOfKind(g.Events, game.EventDamagePrevented) != 0 {
		t.Fatal("the floor must not create a damage prevention event")
	}
	if !engine.putTriggeredAbilitiesOnStack(g) {
		t.Fatal("the damage trigger did not fire")
	}
	if trigger, ok := g.Stack.Peek(); !ok || trigger.TriggerEvent.Amount != 5 {
		t.Fatalf("damage trigger = %+v, want the full 5 damage", trigger)
	}
}

func TestDamageLifeFloorStartsWhenMorphTurnsFaceUp(t *testing.T) {
	g := game.NewGame([game.NumPlayers]game.PlayerConfig{})
	engine := NewEngine(nil)
	def := morphCreature(cost.Mana{cost.R, cost.R})
	def.ReplacementAbilities = []game.ReplacementAbility{game.DamageLifeFloorReplacement(damageLifeFloorText)}
	cardID := addCardToHand(g, game.Player1, def)
	setMainPhasePriority(g, game.Player1)
	g.Players[game.Player1].ManaPool.Add(mana.C, 3)
	g.Players[game.Player1].Life = 2
	if !engine.applyAction(g, game.Player1, action.CastFaceDown(cardID, game.FaceFront, game.FaceDownMorph)) {
		t.Fatal("casting the face-down permanent failed")
	}
	engine.resolveTopOfStack(g, &TurnLog{})
	if len(g.Battlefield) != 1 {
		t.Fatal("the face-down spell did not become a permanent")
	}
	permanent := g.Battlefield[0]
	if !permanent.FaceDown {
		t.Fatal("the permanent should be face down")
	}
	g.Players[game.Player1].ManaPool.Add(mana.R, 2)
	if !engine.applyAction(g, game.Player1, action.TurnFaceUp(permanent.ObjectID)) {
		t.Fatal("paying {R}{R} to turn the permanent face up failed")
	}
	if dealt := dealPlayerDamage(g, 0, 0, game.Player2, game.Player1, 5, false); dealt != 5 || g.Players[game.Player1].Life != 1 {
		t.Fatalf("after turning face up, damage = %d, life = %d; want 5 and 1", dealt, g.Players[game.Player1].Life)
	}
}

func TestDamageLifeFloorScope(t *testing.T) {
	for _, tt := range []struct {
		name        string
		start, want int
		player      game.PlayerID
	}{
		{"nonlethal", 9, 4, game.Player1},
		{"already at one", 1, 1, game.Player1},
		{"already below one", 0, -5, game.Player1},
		{"opponent unprotected", 2, -3, game.Player2},
	} {
		t.Run(tt.name, func(t *testing.T) {
			g := game.NewGame([game.NumPlayers]game.PlayerConfig{})
			g.Players[tt.player].Life = tt.start
			addDamageLifeFloor(t, g, game.Player1)
			if dealt := dealPlayerDamage(g, 0, 0, game.Player3, tt.player, 5, false); dealt != 5 {
				t.Fatalf("damage dealt = %d, want 5", dealt)
			}
			if got := g.Players[tt.player].Life; got != tt.want {
				t.Fatalf("life = %d, want %d", got, tt.want)
			}
			if tt.start == tt.want && countEventsOfKind(g.Events, game.EventLifeLost) != 0 {
				t.Fatal("no life-loss event should occur at the floor")
			}
		})
	}
}

func TestDamageLifeFloorDoesNotReplaceNonDamageLifeLossOrPayment(t *testing.T) {
	t.Run("effect loss", func(t *testing.T) {
		g := game.NewGame([game.NumPlayers]game.PlayerConfig{})
		addDamageLifeFloor(t, g, game.Player1)
		g.Players[game.Player1].Life = 2
		if lost := loseLife(g, game.Player1, 3); lost != 3 || g.Players[game.Player1].Life != -1 {
			t.Fatalf("life lost = %d, life = %d; want 3 and -1", lost, g.Players[game.Player1].Life)
		}
	})
	t.Run("pay last life", func(t *testing.T) {
		g := game.NewGame([game.NumPlayers]game.PlayerConfig{})
		addDamageLifeFloor(t, g, game.Player1)
		g.Players[game.Player1].Life = 1
		source := addComplexManaAbilityPermanent(g, game.Player1,
			&game.CardDef{CardFace: game.CardFace{Name: "Pay-life fixture", Types: []types.Card{types.Land}}},
			&game.ManaAbility{
				AdditionalCosts: []cost.Additional{cost.T, {Kind: cost.AdditionalPayLife, Amount: 1}},
				Content:         game.TapManaChoiceAbility(mana.U, mana.R).Content,
			})
		if !NewEngine(nil).applyAction(g, game.Player1, action.ActivateAbility(source.ObjectID, 0, nil, 0)) {
			t.Fatal("paying the last life for a mana ability failed")
		}
		if got := g.Players[game.Player1].Life; got != 0 {
			t.Fatalf("life after payment = %d, want 0", got)
		}
	})
}

func TestDamageLifeFloorWithOtherDamageResults(t *testing.T) {
	t.Run("combat damage from multiple sources", func(t *testing.T) {
		g := game.NewGame([game.NumPlayers]game.PlayerConfig{})
		addDamageLifeFloor(t, g, game.Player2)
		g.Players[game.Player2].Life = 5
		first := addCombatCreaturePermanentWithPower(g, game.Player1, 3)
		second := addCombatCreaturePermanentWithPower(g, game.Player1, 3)
		g.Combat = &game.CombatState{Attackers: []game.AttackDeclaration{
			{Attacker: first.ObjectID, Target: game.AttackTarget{Player: game.Player2}},
			{Attacker: second.ObjectID, Target: game.AttackTarget{Player: game.Player2}},
		}}
		NewEngine(nil).resolveCombatDamage(g, &TurnLog{})
		if got := g.Players[game.Player2].Life; got != 1 {
			t.Fatalf("life = %d, want 1 after two simultaneous packets of 3", got)
		}
	})
	for _, tt := range []struct {
		name        string
		damage      game.Damage
		creatureHit int
	}{
		{"single target", game.Damage{
			Amount: game.Fixed(5), Recipient: game.PlayerDamageRecipient(game.TargetPlayerReference(0)),
		}, 0},
		{"each target", eachTargetDamage(5), 5},
		{"divided", dividedDamage(6), 1},
		{"excess", game.Damage{
			Amount: game.Fixed(6), Recipient: game.ObjectDamageRecipient(game.TargetPermanentReference(0)),
			ExcessRecipient: game.PlayerDamageRecipient(game.ObjectControllerReference(game.TargetPermanentReference(0))),
		}, 1},
	} {
		t.Run("same-event lifelink offsets loss/"+tt.name, func(t *testing.T) {
			g := game.NewGame([game.NumPlayers]game.PlayerConfig{})
			addDamageLifeFloor(t, g, game.Player1)
			g.Players[game.Player1].Life = 2
			source := addCombatCreaturePermanentWithPower(g, game.Player1, 5, game.Lifelink)
			creature := addCombatCreaturePermanentWithPower(g, game.Player1, 1)
			targets := []game.Target{game.PlayerTarget(game.Player1)}
			if tt.creatureHit > 0 {
				targets = append([]game.Target{game.PermanentTarget(creature.ObjectID)}, targets...)
			}
			resolvePermanentDamage(NewEngine(nil), g, source, tt.damage, targets...)
			if life, marked := g.Players[game.Player1].Life, creature.MarkedDamage; life != 2+tt.creatureHit || marked != tt.creatureHit {
				t.Fatalf("life = %d, marked damage = %d; want %d/%d after full 5 life loss and simultaneous lifelink",
					life, marked, 2+tt.creatureHit, tt.creatureHit)
			}
			if got := countEventsOfKind(g.Events, game.EventLifeGained); got != 1 {
				t.Fatalf("life gain events = %d, want one from the same source", got)
			}
		})
	}
	t.Run("same-event prevention gain offsets loss", func(t *testing.T) {
		g := game.NewGame([game.NumPlayers]game.PlayerConfig{})
		engine := NewEngine(nil)
		addDamageLifeFloor(t, g, game.Player2)
		g.Players[game.Player2].Life = 2
		first := addCombatCreaturePermanentWithPower(g, game.Player1, 5)
		second := addCombatCreaturePermanentWithPower(g, game.Player1, 5)
		_, ability := protectionShieldSource(g, game.Player2)
		createOneShotShield(t, engine, g, ability, riderShield(game.PreventedDamageRiderControllerGainsLife),
			sourceChoiceAgent(t, first.CardInstanceID, nil))
		g.Combat = &game.CombatState{Attackers: []game.AttackDeclaration{
			{Attacker: first.ObjectID, Target: game.AttackTarget{Player: game.Player2}},
			{Attacker: second.ObjectID, Target: game.AttackTarget{Player: game.Player2}},
		}}
		engine.resolveCombatDamage(g, &TurnLog{})
		if got := g.Players[game.Player2].Life; got != 2 {
			t.Fatalf("life = %d, want 2 after losing 5 to one attacker and gaining 5 from preventing the other", got)
		}
	})
	t.Run("infect does not become life loss", func(t *testing.T) {
		g := game.NewGame([game.NumPlayers]game.PlayerConfig{})
		addDamageLifeFloor(t, g, game.Player2)
		g.Players[game.Player2].Life = 2
		source := addCombatCreaturePermanentWithPower(g, game.Player1, 5, game.Infect)
		markPlayerCombatDamage(g, source, game.Player2, 5, &TurnLog{})
		player := g.Players[game.Player2]
		if player.Life != 2 || player.PoisonCounters != 5 {
			t.Fatalf("life/poison = %d/%d, want 2/5", player.Life, player.PoisonCounters)
		}
	})
}
