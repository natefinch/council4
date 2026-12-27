package rules

import (
	"testing"

	"github.com/natefinch/council4/mtg/cardprogram"
	"github.com/natefinch/council4/mtg/game"
	"github.com/natefinch/council4/mtg/game/action"
	"github.com/natefinch/council4/mtg/game/cost"
	"github.com/natefinch/council4/mtg/game/types"
	"github.com/natefinch/council4/mtg/game/zone"
	"github.com/natefinch/council4/opt"
)

// Source review: pinned Oracle corpus SHA-256
// 6da9ced0e19bd384771ab8f14051cc45a8dc90302082b875fa6e039d2399a1b4.
// Goblin War Cry (Oracle ID a6c8c660-2b06-4395-8c86-dd540760d9ae, printing
// 3822880c-a559-409c-8390-6d57eacc3a7c) and Eunuchs' Intrigues (Oracle ID
// e34f8aae-bf55-4bba-9524-c841591bb14b, printing
// 5e7ca92f-770d-4147-8eaf-f1fa69340dc9) both read: {2}{R}, Sorcery, "Target
// opponent chooses a creature they control. Other creatures they control can't
// block this turn." Scryfall current printing responses and rulings responses
// were retrieved on 2026-12-27; both rulings lists are empty.
// Official Wizards Comprehensive Rules effective November 6, 2026, verified
// from https://magic.wizards.com/en/rules and read at
// https://media.wizards.com/2026/downloads/MagicCompRules%2020261106.txt:
// 115.1a, 601.2c, 608.2b-d (only the opponent is a target; the creature choice
// is made on resolution); 609.3 (do as much as possible if there is no choice);
// 611.2a,c, 514.2 (dynamic rules effect ending in cleanup); 509.1a-b, 101.2
// (legal blocks still obey independent restrictions); 400.7 (a returning card
// is a new object); 702.11b (hexproof doesn't stop a nontargeted choice).
// The test spell is a fixture, not a registered Oracle implementation.
func TestGroupCantBlockExceptChosenTargetPlayerCreature(t *testing.T) {
	t.Run("ExactObjectDynamicControlAndCleanup", func(t *testing.T) {
		g := game.NewGame([game.NumPlayers]game.PlayerConfig{})
		other := addCombatCreaturePermanentWithPower(g, game.Player2, 2)
		unaffected := addCombatCreaturePermanentWithPower(g, game.Player3, 2)
		attacker := addCombatCreaturePermanentWithPower(g, game.Player1, 2)
		engine := castGroupCantBlockFixture(t, g)

		// This same-named creature wasn't there at announcement and has hexproof.
		// The defending player can still choose it: the spell didn't target it.
		chosen := addCombatCreaturePermanentWithPower(g, game.Player2, 2, game.Hexproof)
		log := TurnLog{}
		engine.resolveTopOfStackWithChoices(g, [game.NumPlayers]PlayerAgent{
			game.Player2: &choiceOnlyAgent{choices: [][]int{{1}}},
		}, &log)
		if len(log.Choices) != 1 || log.Choices[0].Request.Player != game.Player2 ||
			len(log.Choices[0].Request.Options) != 2 {
			t.Fatalf("want only the target opponent asked to choose between their two creatures; got %+v", log.Choices)
		}
		later := enterGroupCantBlockFixtureCreature(t, g)
		check := func(g *game.Game, player game.PlayerID, blocker *game.Permanent, want bool, reason string) {
			t.Helper()
			if got := groupCantBlockDeclarationLegal(g, player, attacker, blocker); got != want {
				t.Errorf("%s: block legality = %v, want %v", reason, got, want)
			}
		}
		check(g, game.Player2, chosen, true, "chosen object")
		check(g, game.Player2, other, false, "same-name unchosen creature")
		check(g, game.Player2, later, false, "creature entering after resolution")
		check(g, game.Player3, unaffected, true, "untargeted opponent")

		fork := g.Clone()
		gainControl := func(p *game.Permanent, player game.PlayerID) {
			resolveInstruction(engine, g, &game.StackObject{
				Controller: game.Player1,
				Targets:    []game.Target{game.PermanentTarget(p.ObjectID)},
			}, game.ApplyContinuous{
				Object: opt.Val(game.TargetPermanentReference(0)),
				ContinuousEffects: []game.ContinuousEffect{{
					Layer: game.LayerControl, NewController: opt.Val(player),
				}},
				Duration: game.DurationThisTurn,
			}, nil)
			if got := effectiveController(g, p); got != player {
				t.Fatalf("fixture failed to move control of %d to %d: controller is %d", p.ObjectID, player, got)
			}
		}
		gainControl(other, game.Player3)
		check(g, game.Player3, other, true, "unchosen creature leaves target player's control")
		gainControl(unaffected, game.Player2)
		check(g, game.Player2, unaffected, false, "already-present creature enters target player's control")
		gainControl(chosen, game.Player3)
		gainControl(chosen, game.Player2)
		check(g, game.Player2, chosen, true, "chosen object changes control and comes back without changing zones")

		if !movePermanentToZone(g, chosen, zone.Exile) {
			t.Fatal("chosen creature did not leave the battlefield")
		}
		card, _ := g.GetCardInstance(chosen.CardInstanceID)
		returned, ok := createCardPermanent(g, card, game.Player2, zone.Exile)
		if !ok || returned.ObjectID == chosen.ObjectID || returned.CardInstanceID != chosen.CardInstanceID {
			t.Fatal("fixture did not return the same card as a new permanent object")
		}
		check(g, game.Player2, returned, false, "returned card is not the chosen object")
		check(g, game.Player2, later, false, "restriction survives departure of the chosen object")
		engine.runCleanupStep(g, [game.NumPlayers]PlayerAgent{}, &TurnLog{})
		check(g, game.Player2, returned, true, "restriction ended during cleanup")
		check(g, game.Player2, later, true, "later entrant can block after cleanup")

		check(fork, game.Player2, chosen, true, "cloned game retains the exact exemption")
		check(fork, game.Player2, other, false, "cleanup in original does not expire cloned restriction")
		resolveInstruction(engine, fork, &game.StackObject{
			Controller: game.Player1,
			Targets:    []game.Target{game.PermanentTarget(chosen.ObjectID)},
		}, game.ApplyRule{
			Object:      opt.Val(game.TargetPermanentReference(0)),
			RuleEffects: []game.RuleEffect{{Kind: game.RuleEffectCantBlock}},
			Duration:    game.DurationThisTurn,
		}, nil)
		check(fork, game.Player2, chosen, false, "the exemption does not override a separate prohibition")
	})

	t.Run("NoCreatureAtResolution", func(t *testing.T) {
		g := game.NewGame([game.NumPlayers]game.PlayerConfig{})
		engine := castGroupCantBlockFixture(t, g)
		log := TurnLog{}
		engine.resolveTopOfStack(g, &log)
		if len(log.Choices) != 0 {
			t.Fatal("an opponent without creatures was asked to choose one")
		}
		attacker := addCombatCreaturePermanentWithPower(g, game.Player1, 2)
		later := enterGroupCantBlockFixtureCreature(t, g)
		if groupCantBlockDeclarationLegal(g, game.Player2, attacker, later) {
			t.Fatal("an entrant could block even though no creature was exempted")
		}
	})
}

func enterGroupCantBlockFixtureCreature(t *testing.T, g *game.Game) *game.Permanent {
	t.Helper()
	token, ok := createTokenPermanent(g, game.Player2, &game.CardDef{CardFace: game.CardFace{
		Name: "Late arrival", Types: []types.Card{types.Creature},
		Power: opt.Val(game.PT{Value: 2}), Toughness: opt.Val(game.PT{Value: 2}),
	}})
	if !ok {
		t.Fatal("fixture could not create a later creature")
	}
	return token
}

func groupCantBlockDeclarationLegal(g *game.Game, defending game.PlayerID, attacker, blocker *game.Permanent) bool {
	g.Turn.Phase, g.Turn.Step = game.PhaseCombat, game.StepDeclareBlockers
	g.Combat = &game.CombatState{Attackers: []game.AttackDeclaration{{
		Attacker: attacker.ObjectID, Target: game.AttackTarget{Player: defending},
	}}}
	return (combatEngine{}).blockersLegal(g, defending, action.DeclareBlockersAction{
		Blockers: []game.BlockDeclaration{{Blocker: blocker.ObjectID, Blocking: attacker.ObjectID}},
	})
}

func castGroupCantBlockFixture(t *testing.T, g *game.Game) *Engine {
	t.Helper()
	ref := game.ProgramReference{ID: "test/group-cant-block", Version: "1"}
	catalog, err := cardprogram.NewCatalog([]cardprogram.Program{{Reference: ref, Resolve: resolveGroupCantBlockFixture}})
	if err != nil {
		t.Fatal(err)
	}
	engine := NewEngineWithPrograms(nil, catalog)
	def := &game.CardDef{CardFace: game.CardFace{
		Name:     "Group blocking fixture",
		Types:    []types.Card{types.Sorcery},
		ManaCost: opt.Val(cost.Mana{}),
		SpellAbility: opt.Val(game.Mode{
			Targets: []game.TargetSpec{{
				MinTargets: 1, MaxTargets: 1, Constraint: "target opponent",
				Allow: game.TargetAllowPlayer, Selection: opt.Val(game.Selection{Player: game.PlayerOpponent}),
			}},
			Program: ref,
		}.Ability()),
	}}
	spell := addCardToHand(g, game.Player1, def)
	setMainPhasePriority(g, game.Player1)
	if !engine.applyAction(g, game.Player1, action.CastSpell(spell, []game.Target{game.PlayerTarget(game.Player2)}, 0, nil)) {
		t.Fatal("could not cast fixture targeting player 2")
	}
	return engine
}

func resolveGroupCantBlockFixture(ctx cardprogram.Context) error {
	target := game.TargetPlayerReference(0)
	player, ok, err := ctx.View().Player(target)
	if err != nil || !ok {
		return err
	}
	creatures := []types.Card{types.Creature}
	candidates, err := ctx.View().Permanents(game.PlayerControlledGroup(target, game.Selection{RequiredTypes: creatures}))
	if err != nil {
		return err
	}
	effect := game.RuleEffect{
		Kind:              game.RuleEffectCantBlock,
		AffectedPlayerRef: target,
		PermanentTypes:    creatures,
	}
	if len(candidates) != 0 {
		options := make([]game.ChoiceOption, len(candidates))
		for i, candidate := range candidates {
			options[i] = game.ChoiceOption{Index: i, Label: candidate.Name}
		}
		selected, err := ctx.Ask(game.ChoiceRequest{
			Kind: game.ChoiceResolution, Player: player, Prompt: "Choose a creature you control.",
			Options: options, MinChoices: 1, MaxChoices: 1, DefaultSelection: []int{0},
		})
		if err != nil {
			return err
		}
		effect.ExemptBlockerID = candidates[selected[0]].ObjectID
	}
	_, err = ctx.Execute(game.ApplyRule{RuleEffects: []game.RuleEffect{effect}, Duration: game.DurationThisTurn})
	return err
}
