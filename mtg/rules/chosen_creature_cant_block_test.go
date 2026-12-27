package rules

import (
	"testing"

	"github.com/natefinch/council4/mtg/cards"
	"github.com/natefinch/council4/mtg/game"
	"github.com/natefinch/council4/mtg/game/action"
	"github.com/natefinch/council4/mtg/game/mana"
	"github.com/natefinch/council4/mtg/game/types"
	"github.com/natefinch/council4/opt"
)

// Source review: pinned Oracle corpus SHA-256
// 6da9ced0e19bd384771ab8f14051cc45a8dc90302082b875fa6e039d2399a1b4.
// Goblin War Cry (Oracle a6c8c660-2b06-4395-8c86-dd540760d9ae; printing
// 3822880c-a559-409c-8390-6d57eacc3a7c) is {2}{R}, Sorcery, and reads:
// "Target opponent chooses a creature they control. Other creatures they
// control can't block this turn." Scryfall's current printing and rulings
// responses, checked 2026-12-27 at
// https://api.scryfall.com/cards/3822880c-a559-409c-8390-6d57eacc3a7c and
// https://api.scryfall.com/cards/3822880c-a559-409c-8390-6d57eacc3a7c/rulings,
// confirm this text and have no rulings.
// Source review: Eunuchs' Intrigues (Oracle e34f8aae-bf55-4bba-9524-c841591bb14b;
// printing 5e7ca92f-770d-4147-8eaf-f1fa69340dc9) has the same {2}{R} Sorcery
// text. Its current Scryfall printing and rulings responses, checked 2026-12-27
// at https://api.scryfall.com/cards/5e7ca92f-770d-4147-8eaf-f1fa69340dc9 and
// https://api.scryfall.com/cards/5e7ca92f-770d-4147-8eaf-f1fa69340dc9/rulings,
// confirm that text and have no rulings.
// Official Wizards Comprehensive Rules effective November 6, 2026, verified
// from https://magic.wizards.com/en/rules and read at
// https://media.wizards.com/2026/downloads/MagicCompRules%2020261106.txt:
// 115.1a and 601.2c make the opponent the spell's target; 608.2c-d place the
// creature choice during resolution; 400.7 distinguishes the selected
// battlefield object if it leaves and returns; 611.2a,c make the restriction
// last until end of turn and apply to later objects; 509.1a-b enforce it when
// blockers are declared.
func TestChosenCreatureCantBlockSorceries(t *testing.T) {
	for _, test := range []struct {
		name     string
		oracleID string
	}{
		{name: "Goblin War Cry", oracleID: "a6c8c660-2b06-4395-8c86-dd540760d9ae"},
		{name: "Eunuchs' Intrigues", oracleID: "e34f8aae-bf55-4bba-9524-c841591bb14b"},
	} {
		t.Run(test.name, func(t *testing.T) {
			registry := cards.NewDefaultRegistry()
			spellDef, err := registry.LookupOracleID(test.oracleID)
			if err != nil {
				t.Fatalf("exact card lookup failed: %v", err)
			}
			if spellDef.Name != test.name {
				t.Fatalf("exact Oracle lookup returned %q, want %q", spellDef.Name, test.name)
			}

			g := game.NewGame([game.NumPlayers]game.PlayerConfig{})
			chosen := addCombatPermanent(g, game.Player2, namedTestCreature("Chosen defender"))
			other := addCombatPermanent(g, game.Player2, namedTestCreature("Other defender"))
			spellID := addCardToHand(g, game.Player1, spellDef)
			g.Players[game.Player1].ManaPool.Add(mana.C, 2)
			g.Players[game.Player1].ManaPool.Add(mana.R, 1)
			setMainPhasePriority(g, game.Player1)

			engine := NewEngineWithPrograms(nil, registry.Programs())
			if !engine.applyAction(g, game.Player1, action.CastSpell(
				spellID, []game.Target{game.PlayerTarget(game.Player2)}, 0, nil,
			)) {
				t.Fatal("could not cast the sorcery for {2}{R} targeting the opponent")
			}

			chooser := &chooseNamedCreatureAgent{creatureName: "Chosen defender"}
			policies := simPassPolicies()
			policies[game.Player2] = chooser
			engine.resolveTopOfStackWithChoices(g, policies, &TurnLog{})

			if len(chooser.requests) != 1 {
				t.Fatalf("resolution choices = %d, want exactly one", len(chooser.requests))
			}
			request := chooser.requests[0]
			if request.Kind != game.ChoiceResolution || request.Player != game.Player2 || !chooser.selected {
				t.Fatalf("choice request = %+v, selected = %v; want the target opponent to choose the named creature during resolution", request, chooser.selected)
			}
			attacker := addCombatCreaturePermanentWithPower(g, game.Player1, 2)
			if !groupCantBlockDeclarationLegal(g, game.Player2, attacker, chosen) {
				t.Fatal("the opponent's chosen creature could not block")
			}
			if groupCantBlockDeclarationLegal(g, game.Player2, attacker, other) {
				t.Fatal("another creature controlled by the opponent could block")
			}
			if !g.Players[game.Player1].Graveyard.Contains(spellID) {
				t.Fatal("resolved sorcery did not go to its owner's graveyard")
			}
		})
	}
}

type chooseNamedCreatureAgent struct {
	simPassPolicy
	creatureName string
	requests     []game.ChoiceRequest
	selected     bool
}

func (a *chooseNamedCreatureAgent) ChooseChoice(_ PlayerObservation, request game.ChoiceRequest) []int {
	a.requests = append(a.requests, request)
	for _, option := range request.Options {
		if option.Label == a.creatureName {
			a.selected = true
			return []int{option.Index}
		}
	}
	return request.DefaultSelection
}

func namedTestCreature(name string) *game.CardDef {
	pt := game.PT{Value: 2}
	return &game.CardDef{CardFace: game.CardFace{
		Name:      name,
		Types:     []types.Card{types.Creature},
		Power:     opt.Val(pt),
		Toughness: opt.Val(pt),
	}}
}
