package rules

import (
	"testing"

	"github.com/natefinch/council4/mtg/cards"
	"github.com/natefinch/council4/mtg/game"
	"github.com/natefinch/council4/mtg/game/action"
	"github.com/natefinch/council4/mtg/game/types"
	"github.com/natefinch/council4/opt"
)

func runRegisteredSelfReturnRegenerationScenario(t *testing.T, oracleID, name string) {
	t.Helper()

	def, err := cards.NewDefaultRegistry().LookupOracleID(oracleID)
	if err != nil {
		t.Fatalf("exact %s registry lookup failed: %v", name, err)
	}
	if def.Name != name {
		t.Fatalf("exact Oracle ID %s returned %q, want %q", oracleID, def.Name, name)
	}

	g := game.NewGame([game.NumPlayers]game.PlayerConfig{})
	source := addCombatPermanent(g, game.Player1, def)
	target := addCombatPermanent(g, game.Player2, &game.CardDef{CardFace: game.CardFace{
		Name:      "Target Creature",
		Types:     []types.Card{types.Creature},
		Power:     opt.Val(game.PT{Value: 2}),
		Toughness: opt.Val(game.PT{Value: 2}),
	}})
	engine := NewEngine(nil)
	setMainPhasePriority(g, game.Player1)

	act := action.ActivateAbility(source.ObjectID, 0, []game.Target{
		game.PermanentTarget(target.ObjectID),
	}, 0)
	if !engine.applyAction(g, game.Player1, act) {
		t.Fatalf("%s activation with a legal creature target failed", name)
	}
	if !g.Players[game.Player1].Hand.Contains(source.CardInstanceID) {
		t.Fatalf("%s did not return to its owner's hand as its activation cost", name)
	}
	if _, exists := g.PermanentByID(source.ObjectID); exists {
		t.Fatalf("%s source remained on the battlefield after its cost", name)
	}
	if target.RegenerationShields != 0 || g.Stack.Size() != 1 {
		t.Fatalf("%s regenerated before resolution or its ability was not put on the stack", name)
	}

	engine.resolveTopOfStack(g, &TurnLog{})
	if target.RegenerationShields != 1 {
		t.Fatalf("%s regeneration shields = %d after resolution, want 1", name, target.RegenerationShields)
	}
}
