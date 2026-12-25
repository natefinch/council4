package rules

import (
	"testing"

	"github.com/natefinch/council4/mtg/cards"
	"github.com/natefinch/council4/mtg/game"
	"github.com/natefinch/council4/mtg/game/action"
	"github.com/natefinch/council4/mtg/game/cost"
	"github.com/natefinch/council4/mtg/game/mana"
	"github.com/natefinch/council4/mtg/game/types"
	"github.com/natefinch/council4/opt"
)

const trappedInTheTowerTestOracleID = "55746bf4-86e0-489b-b9dc-eba5f5b401dd"

// Source review: pinned Oracle corpus SHA-256 6da9ced0e19bd384771ab8f14051cc45a8dc90302082b875fa6e039d2399a1b4; Trapped in the Tower Oracle ID 55746bf4-86e0-489b-b9dc-eba5f5b401dd, printing revision 974e84ce-5b51-4bd7-9a4d-b64d8f8f62d4. The current Scryfall printing fetched 2026-12-25 matches the pinned {1}{W} Enchantment — Aura text exactly: “Enchant creature without flying / Enchanted creature can't attack or block, and its activated abilities can't be activated.” Rulings URL https://api.scryfall.com/cards/974e84ce-5b51-4bd7-9a4d-b64d8f8f62d4/rulings fetched 2026-12-25 returned two WotC rulings dated 2019-10-04: “If the enchanted creature gains flying, Trapped in the Tower is put into your graveyard as a state-based action. The creature won't get stuck in the tower again when it loses flying.” and “Activated abilities contain a colon. They're generally written ‘[Cost]: [Effect].’ Some keyword abilities are activated abilities and will have colons in their reminder text. Triggered abilities (starting with ‘when,’ ‘whenever,’ or ‘at’) are unaffected by Trapped in the Tower.”
// Official Wizards Comprehensive Rules, edition effective 2026-11-06, verified on https://magic.wizards.com/en/rules; read https://media.wizards.com/2026/downloads/MagicCompRules%2020261106.txt, 303.4 and 303.4a-c, 601.2c, 608.2b, 608.3b, 611.3a-b, 508.1c, 509.1b, 602.2, and 702.5a-b/702.9a-b. These define the Aura's target and attachment, continuing static restrictions, the attack/block declaration checks, and activated-ability activation.
func TestTrappedInTheTowerEnchantsAndRestrictsCreature(t *testing.T) {
	t.Run("Trapped in the Tower", func(t *testing.T) {
		def, err := cards.NewDefaultRegistry().LookupOracleID(trappedInTheTowerTestOracleID)
		if err != nil {
			t.Fatalf("default registry lookup for Trapped in the Tower: %v", err)
		}
		if def.Name != "Trapped in the Tower" {
			t.Fatalf("Oracle ID lookup returned %q, want Trapped in the Tower", def.Name)
		}

		g := game.NewGame([game.NumPlayers]game.PlayerConfig{})
		engine := NewEngine(nil)
		target := addCombatPermanent(g, game.Player1, &game.CardDef{CardFace: game.CardFace{
			Name:      "Creature with an activated ability",
			Types:     []types.Card{types.Creature},
			Power:     opt.Val(game.PT{Value: 2}),
			Toughness: opt.Val(game.PT{Value: 2}),
			ActivatedAbilities: []game.ActivatedAbility{{
				Text:            "{T}: This creature gets +1/+0 until end of turn.",
				AdditionalCosts: []cost.Additional{{Kind: cost.AdditionalTap, Text: "{T}"}},
				Content: game.Mode{Sequence: []game.Instruction{{
					Primitive: game.ModifyPT{
						Object:     game.SourcePermanentReference(),
						PowerDelta: game.Fixed(1),
						Duration:   game.DurationUntilEndOfTurn,
					},
				}}}.Ability(),
			}},
		}})
		flyer := addCombatPermanent(g, game.Player3, &game.CardDef{CardFace: game.CardFace{
			Name:            "Flying target",
			Types:           []types.Card{types.Creature},
			StaticAbilities: []game.StaticAbility{game.FlyingStaticBody},
		}})
		attacker := addCombatCreaturePermanentWithPower(g, game.Player2, 2)
		setMainPhasePriority(g, game.Player1)
		ability := action.ActivateAbility(target.ObjectID, 0, nil, 0)
		if !containsAction(engine.legalActions(g, game.Player1), ability) {
			t.Fatal("the creature's activated ability was not otherwise legal before Trapped in the Tower")
		}

		attack := action.DeclareAttackers([]game.AttackDeclaration{{
			Attacker: target.ObjectID,
			Target:   game.AttackTarget{Player: game.Player2},
		}})
		g.Turn.Phase, g.Turn.Step = game.PhaseCombat, game.StepDeclareAttackers
		g.Turn.ActivePlayer, g.Turn.PriorityPlayer = game.Player1, game.Player1
		g.Combat = &game.CombatState{}
		if !containsAction(legalDeclareAttackersActions(g, game.Player1), attack) {
			t.Fatal("the creature was not otherwise able to attack before Trapped in the Tower")
		}
		block := action.DeclareBlockers([]game.BlockDeclaration{{Blocker: target.ObjectID, Blocking: attacker.ObjectID}})
		g.Turn.Step = game.StepDeclareBlockers
		g.Turn.ActivePlayer, g.Turn.PriorityPlayer = game.Player2, game.Player1
		g.Combat = &game.CombatState{Attackers: []game.AttackDeclaration{{
			Attacker: attacker.ObjectID,
			Target:   game.AttackTarget{Player: game.Player1},
		}}}
		if !containsAction(legalDeclareBlockersActions(g, game.Player1), block) {
			t.Fatal("the creature was not otherwise able to block before Trapped in the Tower")
		}

		auraID := addCardToHand(g, game.Player1, def)
		g.Players[game.Player1].ManaPool.Add(mana.C, 1)
		g.Players[game.Player1].ManaPool.Add(mana.W, 1)
		setMainPhasePriority(g, game.Player1)
		g.Combat = nil
		flyingTarget := action.CastSpell(auraID, []game.Target{game.PermanentTarget(flyer.ObjectID)}, 0, nil)
		if containsAction(engine.legalActions(g, game.Player1), flyingTarget) {
			t.Fatal("Trapped in the Tower could target a creature with flying")
		}
		cast := action.CastSpell(auraID, []game.Target{game.PermanentTarget(target.ObjectID)}, 0, nil)
		if !containsAction(engine.legalActions(g, game.Player1), cast) || !engine.applyAction(g, game.Player1, cast) {
			t.Fatal("Trapped in the Tower could not be cast targeting the nonflying creature")
		}
		if got := g.Players[game.Player1].ManaPool.Total(); got != 0 {
			t.Fatalf("mana remaining after Trapped in the Tower cast = %d, want 0 after paying {1}{W}", got)
		}
		engine.resolveTopOfStack(g, &TurnLog{})
		aura, ok := findPermanentByCardID(g, auraID)
		if !ok || !aura.AttachedTo.Exists || aura.AttachedTo.Val != target.ObjectID {
			t.Fatal("Trapped in the Tower did not enter attached to its targeted creature")
		}

		if containsAction(engine.legalActions(g, game.Player1), ability) {
			t.Fatal("Trapped in the Tower left the enchanted creature's activated ability available")
		}
		g.Turn.Phase, g.Turn.Step = game.PhaseCombat, game.StepDeclareAttackers
		g.Turn.ActivePlayer, g.Turn.PriorityPlayer = game.Player1, game.Player1
		g.Combat = &game.CombatState{}
		if containsAction(legalDeclareAttackersActions(g, game.Player1), attack) {
			t.Fatal("the enchanted creature could attack through Trapped in the Tower")
		}
		g.Turn.Step = game.StepDeclareBlockers
		g.Turn.ActivePlayer, g.Turn.PriorityPlayer = game.Player2, game.Player1
		g.Combat = &game.CombatState{Attackers: []game.AttackDeclaration{{
			Attacker: attacker.ObjectID,
			Target:   game.AttackTarget{Player: game.Player1},
		}}}
		if containsAction(legalDeclareBlockersActions(g, game.Player1), block) {
			t.Fatal("the enchanted creature could block through Trapped in the Tower")
		}
	})
}
