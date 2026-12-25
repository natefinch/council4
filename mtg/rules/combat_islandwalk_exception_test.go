package rules

import (
	"testing"

	"github.com/natefinch/council4/mtg/game"
	"github.com/natefinch/council4/mtg/game/action"
	"github.com/natefinch/council4/mtg/game/types"
)

// TestIslandwalkBlockingException exercises Undertow's static rule using
// synthetic definitions, leaving the actual card to the card author.
func TestIslandwalkBlockingException(t *testing.T) {
	tests := []struct {
		name                 string
		abilities            []game.StaticAbility
		forest               bool
		phasedOut            bool
		otherPlayer          bool
		sourceLosesAbilities bool
		wantBlock            bool
	}{
		{name: "islandwalk", abilities: []game.StaticAbility{game.IslandwalkStaticBody}, wantBlock: true},
		{name: "islandwalk and forestwalk without forest", abilities: []game.StaticAbility{game.IslandwalkStaticBody, game.ForestwalkStaticBody}, wantBlock: true},
		{name: "islandwalk and forestwalk with forest", abilities: []game.StaticAbility{game.IslandwalkStaticBody, game.ForestwalkStaticBody}, forest: true},
		{name: "islandwalk and generic landwalk", abilities: []game.StaticAbility{game.IslandwalkStaticBody, game.LandwalkStaticBody}},
		{name: "islandwalk and flying", abilities: []game.StaticAbility{game.IslandwalkStaticBody, game.FlyingStaticBody}},
		{name: "phased out source", abilities: []game.StaticAbility{game.IslandwalkStaticBody}, phasedOut: true},
		{name: "source loses abilities", abilities: []game.StaticAbility{game.IslandwalkStaticBody}, sourceLosesAbilities: true},
		{name: "opponent affected", abilities: []game.StaticAbility{game.IslandwalkStaticBody}, otherPlayer: true, wantBlock: true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			g := game.NewGame([game.NumPlayers]game.PlayerConfig{})
			attacker := addCombatPermanent(g, game.Player1, evasionTestCreature("Walker", tt.abilities...))
			blocker := addCombatCreaturePermanentWithPower(g, game.Player2, 2)
			addLandPermanent(g, game.Player2, "Island", types.Island)
			if tt.forest {
				addLandPermanent(g, game.Player2, "Forest", types.Forest)
			}
			// The Island makes every fixture unblockable before the exception.
			if canBlockAttacker(g, blocker, attacker) {
				t.Fatal("islandwalk did not prevent the block before the exception")
			}
			controller := game.Player1
			if tt.otherPlayer {
				controller = game.Player2
			}
			source := addCombatPermanent(g, controller, &game.CardDef{CardFace: game.CardFace{
				Name:  "Islandwalk exception",
				Types: []types.Card{types.Enchantment},
				StaticAbilities: []game.StaticAbility{{RuleEffects: []game.RuleEffect{{
					Kind: game.RuleEffectCanBeBlockedAsThoughNoIslandwalk,
				}}}},
			}})
			source.PhasedOut = tt.phasedOut
			if tt.sourceLosesAbilities {
				addResolvedAbilityEffect(g, source, game.ContinuousEffect{RemoveAllAbilities: true})
			}

			// The rule changes blocking only, not the attacker's ability.
			if !hasKeyword(g, attacker, game.Landwalk) {
				t.Fatal("exception removed the landwalk keyword")
			}
			foundIslandwalk := false
			for _, ability := range effectivePermanentValues(g, attacker).abilities {
				if body, ok := ability.(*game.StaticAbility); ok {
					keyword, ok := game.StaticBodyLandwalkKeyword(body)
					if ok && keyword == (game.LandwalkKeyword{Subtype: types.Island}) {
						foundIslandwalk = true
					}
				}
			}
			if !foundIslandwalk {
				t.Fatal("exception removed the islandwalk ability")
			}

			g.Turn.Phase = game.PhaseCombat
			g.Turn.Step = game.StepDeclareBlockers
			g.Combat = &game.CombatState{Attackers: []game.AttackDeclaration{{
				Attacker: attacker.ObjectID, Target: game.AttackTarget{Player: game.Player2},
			}}}
			declaration := mustDeclareBlockersPayload(t, action.DeclareBlockers([]game.BlockDeclaration{{
				Blocker: blocker.ObjectID, Blocking: attacker.ObjectID,
			}}))
			if got := NewEngine(nil).applyDeclareBlockers(g, game.Player2, declaration); got != tt.wantBlock {
				t.Fatalf("block accepted = %v, want %v", got, tt.wantBlock)
			}
		})
	}
}
