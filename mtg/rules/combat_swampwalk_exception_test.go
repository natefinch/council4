package rules

import (
	"testing"

	"github.com/natefinch/council4/mtg/game"
	"github.com/natefinch/council4/mtg/game/action"
	"github.com/natefinch/council4/mtg/game/types"
)

func TestSwampwalkBlockingException(t *testing.T) {
	tests := []struct {
		name                 string
		extraAbility         *game.StaticAbility
		extraLand            types.Sub
		islandException      bool
		phasedOut            bool
		sourceLosesAbilities bool
		sourceLeaves         bool
		defenderSource       bool
		wantBlock            bool
	}{
		{name: "swampwalk", wantBlock: true},
		{name: "forestwalk without forest", extraAbility: &game.ForestwalkStaticBody, wantBlock: true},
		{name: "forestwalk with forest", extraAbility: &game.ForestwalkStaticBody, extraLand: types.Forest},
		{name: "islandwalk with island", extraAbility: &game.IslandwalkStaticBody, extraLand: types.Island},
		{name: "both exceptions", extraAbility: &game.IslandwalkStaticBody, extraLand: types.Island, islandException: true, wantBlock: true},
		{name: "generic landwalk", extraAbility: &game.LandwalkStaticBody},
		{name: "flying", extraAbility: &game.FlyingStaticBody},
		{name: "phased out source", phasedOut: true},
		{name: "source loses abilities", sourceLosesAbilities: true},
		{name: "source leaves", sourceLeaves: true},
		{name: "defender controls source", defenderSource: true, wantBlock: true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			g := game.NewGame([game.NumPlayers]game.PlayerConfig{})
			abilities := []game.StaticAbility{game.SwampwalkStaticBody}
			if tt.extraAbility != nil {
				abilities = append(abilities, *tt.extraAbility)
			}
			attacker := addCombatPermanent(g, game.Player1, evasionTestCreature("Walker", abilities...))
			blocker := addCombatCreaturePermanentWithPower(g, game.Player2, 2)
			addLandPermanent(g, game.Player2, "Swamp", types.Swamp)
			if tt.extraLand != "" {
				addLandPermanent(g, game.Player2, "Other land", tt.extraLand)
			}
			if canBlockAttacker(g, blocker, attacker) {
				t.Fatal("swampwalk did not prevent the block before the exception")
			}
			controller := game.Player1
			if tt.defenderSource {
				controller = game.Player2
			}
			effects := []game.RuleEffect{{Kind: game.RuleEffectCanBeBlockedAsThoughNoSwampwalk}}
			if tt.islandException {
				effects = append(effects, game.RuleEffect{Kind: game.RuleEffectCanBeBlockedAsThoughNoIslandwalk})
			}
			source := addCombatPermanent(g, controller, &game.CardDef{CardFace: game.CardFace{
				Name: "Swampwalk exception", Types: []types.Card{types.Enchantment},
				StaticAbilities: []game.StaticAbility{{RuleEffects: effects}},
			}})
			source.PhasedOut = tt.phasedOut
			if tt.sourceLosesAbilities {
				addResolvedAbilityEffect(g, source, game.ContinuousEffect{RemoveAllAbilities: true})
			}
			if tt.sourceLeaves {
				g.Battlefield = removePermanent(g.Battlefield, source)
			}
			if !hasKeyword(g, attacker, game.Landwalk) {
				t.Fatal("exception removed the landwalk keyword")
			}
			foundSwampwalk := false
			for _, ability := range effectivePermanentValues(g, attacker).abilities {
				if body, ok := ability.(*game.StaticAbility); ok {
					keyword, ok := game.StaticBodyLandwalkKeyword(body)
					if ok && keyword == (game.LandwalkKeyword{Subtype: types.Swamp}) {
						foundSwampwalk = true
					}
				}
			}
			if !foundSwampwalk {
				t.Fatal("exception removed the swampwalk ability")
			}
			g.Turn.Phase = game.PhaseCombat
			g.Turn.Step = game.StepDeclareBlockers
			g.Combat = &game.CombatState{Attackers: []game.AttackDeclaration{{
				Attacker: attacker.ObjectID, Target: game.AttackTarget{Player: game.Player2},
			}}}
			if got := NewEngine(nil).applyAction(g, game.Player2, action.DeclareBlockers([]game.BlockDeclaration{{
				Blocker: blocker.ObjectID, Blocking: attacker.ObjectID,
			}})); got != tt.wantBlock {
				t.Fatalf("block accepted = %v, want %v", got, tt.wantBlock)
			}
		})
	}
}
