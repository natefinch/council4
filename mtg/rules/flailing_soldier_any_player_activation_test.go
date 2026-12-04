package rules

import (
	"testing"

	"github.com/natefinch/council4/mtg/game"
	"github.com/natefinch/council4/mtg/game/action"
	"github.com/natefinch/council4/mtg/game/color"
	"github.com/natefinch/council4/mtg/game/cost"
	"github.com/natefinch/council4/mtg/game/mana"
	"github.com/natefinch/council4/mtg/game/types"
	"github.com/natefinch/council4/mtg/game/zone"
	"github.com/natefinch/council4/opt"
)

const (
	flailingSoldierPumpText   = "{1}: This creature gets +1/+1 until end of turn. Any player may activate this ability."
	flailingSoldierShrinkText = "{1}: This creature gets -1/-1 until end of turn. Any player may activate this ability."
)

// Source review: pinned Oracle corpus SHA-256
// 6da9ced0e19bd384771ab8f14051cc45a8dc90302082b875fa6e039d2399a1b4;
// Flailing Soldier Oracle ID 2c1dd6f4-2db5-449d-9ed8-579d98cfcfb8, assigned
// Mercadian Masques printing fb44b0f6-0608-40d6-9eaa-48e5a834701f, {R}, 2/2
// Creature — Human Soldier. The two Oracle paragraphs above match the pin and
// https://api.scryfall.com/cards/fb44b0f6-0608-40d6-9eaa-48e5a834701f (2026-12-03);
// its /rulings response was empty. Verified CR effective 2026-09-25,
// https://media.wizards.com/2026/downloads/MagicCompRules%2020260925.docx,
// SHA-256 201037368d45407f271733a0575b756b3a868ce5e8024cf24aa1f30d48ecb960,
// §§117.1b, 602.1a–b, 602.2–602.2b, 611.2a–c, 613.4c and 514.2:
// each {1} activation is paid by its activator; the post-effect instruction
// authorizes any player with priority, who controls the ability on the stack.
// The resolving effect modifies the source's P/T in layer 7c until cleanup.
// This unregistered fixture proves the shared behavior for #4146.
func TestFlailingSoldierAnyPlayerActivation(t *testing.T) {
	def := &game.CardDef{
		ColorIdentity: color.NewIdentity(color.Red),
		CardFace: game.CardFace{
			Name:       "Flailing Soldier",
			ManaCost:   opt.Val(cost.Mana{cost.R}),
			Types:      []types.Card{types.Creature},
			Subtypes:   []types.Sub{types.Human, types.Soldier},
			Colors:     []color.Color{color.Red},
			Power:      opt.Val(game.PT{Value: 2}),
			Toughness:  opt.Val(game.PT{Value: 2}),
			OracleText: flailingSoldierPumpText + "\n" + flailingSoldierShrinkText,
			ActivatedAbilities: []game.ActivatedAbility{
				flailingSoldierPumpAbility(flailingSoldierPumpText, 1),
				flailingSoldierPumpAbility(flailingSoldierShrinkText, -1),
			},
		},
	}
	for _, tt := range []struct {
		name      string
		index     int
		activator game.PlayerID
		wantPT    int
		useLand   bool
	}{
		{name: "pump", index: 0, activator: game.Player2, wantPT: 3},
		{name: "shrink", index: 1, activator: game.Player3, wantPT: 1, useLand: true},
	} {
		t.Run(tt.name, func(t *testing.T) {
			g := game.NewGame([game.NumPlayers]game.PlayerConfig{})
			source := addCombatPermanent(g, game.Player1, def)
			engine := NewEngine(nil)
			setMainPhasePriority(g, game.Player1)
			g.Players[game.Player1].ManaPool.Add(mana.C, 1)
			activate := action.ActivateAbility(source.ObjectID, tt.index, nil, 0)

			g.Turn.PriorityPlayer = tt.activator
			if containsAction(engine.legalActions(g, tt.activator), activate) || engine.applyAction(g, tt.activator, activate) {
				t.Fatal("opponent without {1} could activate using the source controller's mana")
			}
			var land *game.Permanent
			if tt.useLand {
				land = addBasicLandPermanent(g, tt.activator, types.Forest)
			} else {
				g.Players[tt.activator].ManaPool.Add(mana.C, 1)
			}
			g.Turn.PriorityPlayer = game.Player1
			if containsAction(engine.legalActions(g, tt.activator), activate) || engine.applyAction(g, tt.activator, activate) {
				t.Fatal("opponent could activate without priority")
			}
			g.Turn.PriorityPlayer = tt.activator
			if !containsAction(engine.legalActions(g, tt.activator), activate) {
				t.Fatal("Flailing Soldier's activation was not offered to the opponent with priority and {1}")
			}
			if !engine.applyAction(g, tt.activator, activate) {
				t.Fatal("opponent could not pay {1} to activate Flailing Soldier")
			}
			if payer, controller := g.Players[tt.activator].ManaPool.Total(), g.Players[game.Player1].ManaPool.Total(); payer != 0 || controller != 1 {
				t.Fatalf("remaining mana: activator = %d, source controller = %d; want 0 and 1", payer, controller)
			}
			if land != nil && !land.Tapped {
				t.Fatal("activator's Forest did not tap to pay the {1} cost")
			}
			obj, ok := g.Stack.Peek()
			if !ok || obj.Kind != game.StackActivatedAbility || obj.Controller != tt.activator || obj.SourceID != source.ObjectID {
				t.Fatalf("stack top = %+v, want ability controlled by %v from %v", obj, tt.activator, source.ObjectID)
			}
			checkPT := func(want int) {
				t.Helper()
				power := effectivePower(g, source)
				toughness, ok := effectiveToughness(g, source)
				if power != want || !ok || toughness != want {
					t.Fatalf("Flailing Soldier P/T = %d/%d (valid toughness = %v), want %d/%d", power, toughness, ok, want, want)
				}
			}
			checkPT(2)
			engine.resolveTopOfStack(g, nil)
			checkPT(tt.wantPT)
			engine.runCleanupStep(g, [game.NumPlayers]PlayerAgent{}, &TurnLog{})
			checkPT(2)
		})
	}
}

func flailingSoldierPumpAbility(text string, delta int) game.ActivatedAbility {
	return game.ActivatedAbility{
		Text:                 text,
		ManaCost:             opt.Val(cost.Mana{cost.O(1)}),
		ZoneOfFunction:       zone.Battlefield,
		AnyPlayerMayActivate: true,
		Content: game.Mode{Sequence: []game.Instruction{{
			Primitive: game.ApplyContinuous{
				Object: opt.Val(game.SourcePermanentReference()),
				ContinuousEffects: []game.ContinuousEffect{{
					Layer:          game.LayerPowerToughnessModify,
					PowerDelta:     delta,
					ToughnessDelta: delta,
				}},
				Duration: game.DurationUntilEndOfTurn,
			},
		}}}.Ability(),
	}
}
