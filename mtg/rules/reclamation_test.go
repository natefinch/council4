package rules

import (
	"slices"
	"testing"

	"github.com/natefinch/council4/mtg/cards"
	"github.com/natefinch/council4/mtg/game"
	"github.com/natefinch/council4/mtg/game/action"
	"github.com/natefinch/council4/mtg/game/color"
	"github.com/natefinch/council4/mtg/game/id"
	"github.com/natefinch/council4/mtg/game/mana"
	"github.com/natefinch/council4/mtg/game/types"
)

// Source review: pinned Oracle corpus 6da9ced0e19bd384771ab8f14051cc45a8dc90302082b875fa6e039d2399a1b4
// and Scryfall's current exact printing ca335f4f-d345-4eb9-9bc6-74595c501078
// (Ice Age #300; Oracle ID ff942899-a70d-4fca-b125-9712aa635fff) agree on
// {2}{G}{W}, Enchantment, and: "Black creatures can't attack unless their
// controller sacrifices a land of their choice for each black creature they
// control that's attacking. (This cost is paid as attackers are declared.)"
// https://api.scryfall.com/cards/ca335f4f-d345-4eb9-9bc6-74595c501078 was
// retrieved 2026-12-28; its rulings URI
// https://api.scryfall.com/cards/ca335f4f-d345-4eb9-9bc6-74595c501078/rulings
// returned {"object":"list","has_more":false,"data":[]}.
// Read Wizards' official Comprehensive Rules, effective 2026-11-06, TXT linked
// by https://magic.wizards.com/en/rules:
// https://media.wizards.com/2026/downloads/MagicCompRules%2020261106.txt.
// CR 105.2 and 613.1e use current colors after layer 5. CR 508.1a-m checks
// attacker restrictions, locks applicable costs, taps attackers, pays costs
// without partial payment before declaring attackers, and then triggers
// attacker abilities; 508.1d does not require paying a tax to satisfy an attack
// requirement. CR 118.3 requires resources to pay costs fully, and 118.11 says
// modified payment actions still count as paying the cost. CR 701.21a requires
// sacrificing a permanent controlled by its controller and moves it to its
// owner's graveyard; CR 400.7 makes it a new object.
func TestReclamationSacrificesLandPerAttackingBlackCreature(t *testing.T) {
	t.Run("Reclamation", func(t *testing.T) {
		registry := cards.NewDefaultRegistry()
		def, err := registry.LookupOracleID("ff942899-a70d-4fca-b125-9712aa635fff")
		if err != nil || def.Name != "Reclamation" {
			t.Fatalf("exact Reclamation lookup = %v, %v", def, err)
		}

		g := game.NewGame([game.NumPlayers]game.PlayerConfig{})
		engine := NewEngineWithPrograms(nil, registry.Programs())
		setMainPhasePriority(g, game.Player2)
		cardID := addCardToHand(g, game.Player2, def)
		g.Players[game.Player2].ManaPool.Add(mana.C, 2)
		g.Players[game.Player2].ManaPool.Add(mana.G, 1)
		g.Players[game.Player2].ManaPool.Add(mana.W, 1)
		if !engine.applyAction(g, game.Player2, action.CastSpell(cardID, nil, 0, nil)) {
			t.Fatal("Reclamation could not be cast for {2}{G}{W}")
		}
		if !g.Players[game.Player2].ManaPool.IsEmpty() {
			t.Fatalf("mana after casting Reclamation = %v, want empty", g.Players[game.Player2].ManaPool)
		}
		engine.resolveTopOfStack(g, &TurnLog{})
		if _, ok := findPermanentByCardID(g, cardID); !ok {
			t.Fatal("Reclamation did not resolve onto the battlefield")
		}

		blackOne := addCombatPermanent(g, game.Player1, &game.CardDef{CardFace: game.CardFace{
			Name: "First black attacker", Types: []types.Card{types.Creature}, Colors: []color.Color{color.Black},
		}})
		blackTwo := addCombatPermanent(g, game.Player1, &game.CardDef{CardFace: game.CardFace{
			Name: "Second black attacker", Types: []types.Card{types.Creature}, Colors: []color.Color{color.Black},
		}})
		nonblack := addCombatPermanent(g, game.Player1, &game.CardDef{CardFace: game.CardFace{
			Name: "Nonblack attacker", Types: []types.Card{types.Creature}, Colors: []color.Color{color.Red},
		}})
		forest := addBasicLandPermanent(g, game.Player1, types.Forest)
		swamp := addBasicLandPermanent(g, game.Player1, types.Swamp)
		spare := addBasicLandPermanent(g, game.Player1, types.Island)
		declare := action.DeclareAttackersAction{Attackers: []game.AttackDeclaration{
			{Attacker: blackOne.ObjectID, Target: game.AttackTarget{Player: game.Player2}},
			{Attacker: blackTwo.ObjectID, Target: game.AttackTarget{Player: game.Player2}},
			{Attacker: nonblack.ObjectID, Target: game.AttackTarget{Player: game.Player2}},
		}}
		chosen := []id.ID{forest.ObjectID, swamp.ObjectID}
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
			!g.Players[game.Player1].Graveyard.Contains(forest.CardInstanceID) ||
			!g.Players[game.Player1].Graveyard.Contains(swamp.CardInstanceID) {
			t.Fatal("attack declaration or chosen lands' graveyard destinations differ")
		}
		if _, ok := permanentByObjectID(g, spare.ObjectID); !ok ||
			!blackOne.Tapped || !blackTwo.Tapped || !nonblack.Tapped {
			t.Fatal("unchosen land was sacrificed or an attacker was not declared")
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
