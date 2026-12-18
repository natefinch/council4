package rules

// Source review: pinned Oracle 3c51b991-f6fa-44d2-81a3-0894939f3c22, printing 9974a543-7429-458b-a24f-c84cbffbb54d; pinned text and current Scryfall card endpoint verified 2026-12-18, rulings endpoint https://api.scryfall.com/cards/9974a543-7429-458b-a24f-c84cbffbb54d/rulings returned no rulings. Oracle: "Ripple 4 (When you cast this spell, you may reveal the top four cards of your library. You may cast spells with the same name as this spell from among those cards without paying their mana costs. Put the rest on the bottom of your library.) / Surging Flame deals 2 damage to any target." Official Comprehensive Rules effective 2026-11-06, https://media.wizards.com/2026/downloads/MagicCompRules%2020261106.txt (verified local copy read from the retained handoff at .cardwork/MagicCompRules-20261106.txt): read 702.60a, 603.2-3, 601.2a-i, 118.9a-d, 608.2g, 115.1a, 115.4, 608.2b, and 120.3a/e. These require the optional cast-triggered Ripple sequence, a target among creatures/players/planeswalkers/battles, target revalidation, and 2 damage producing the applicable game result.

import (
	"testing"

	"github.com/natefinch/council4/mtg/cards/authored"
	"github.com/natefinch/council4/mtg/game"
	"github.com/natefinch/council4/mtg/game/action"
	"github.com/natefinch/council4/mtg/game/mana"
	"github.com/natefinch/council4/mtg/game/types"
	"github.com/natefinch/council4/opt"
)

func TestSurgingFlameScenario(t *testing.T) {
	t.Run("Surging Flame", func(t *testing.T) {
		g := game.NewGame([game.NumPlayers]game.PlayerConfig{})
		engine := surgingScenarioEngine(t, authored.SurgingFlame)
		copyTarget := addCombatPermanent(g, game.Player1, &game.CardDef{CardFace: game.CardFace{
			Name: "Ripple copy target", Types: []types.Card{types.Creature},
			Power: opt.Val(game.PT{Value: 6}), Toughness: opt.Val(game.PT{Value: 6}),
		}})
		spellTarget := addCombatPermanent(g, game.Player2, &game.CardDef{CardFace: game.CardFace{
			Name: "Target creature", Types: []types.Card{types.Creature},
			Power: opt.Val(game.PT{Value: 6}), Toughness: opt.Val(game.PT{Value: 6}),
		}})
		copyID := addSurgingRippleCards(g, authored.SurgingFlame.New(), 3)
		spellID := addCardToHand(g, game.Player1, authored.SurgingFlame.New())
		g.Players[game.Player1].ManaPool.Add(mana.C, 1)
		g.Players[game.Player1].ManaPool.Add(mana.R, 1)
		setSurgingMainPhase(g)

		cast := action.CastSpell(spellID, []game.Target{game.PermanentTarget(spellTarget.ObjectID)}, 0, nil)
		if !engine.applyAction(g, game.Player1, cast) {
			t.Fatal("could not cast Surging Flame for {1}{R} targeting a creature")
		}
		if !g.Players[game.Player1].ManaPool.IsEmpty() {
			t.Fatal("Surging Flame did not pay its {1}{R} cost")
		}
		resolveSurgingStack(engine, g)

		damage := copyTarget.MarkedDamage + spellTarget.MarkedDamage
		for _, player := range g.Players {
			damage += 40 - player.Life
		}
		if damage != 4 || spellTarget.MarkedDamage < 2 {
			t.Fatalf("total damage to the legal target set = %d (creatures %d + %d), want two 2-damage spell results including the announced target", damage, copyTarget.MarkedDamage, spellTarget.MarkedDamage)
		}
		if !g.Players[game.Player1].Graveyard.Contains(spellID) || !g.Players[game.Player1].Graveyard.Contains(copyID) {
			t.Fatal("the original and Ripple-cast Surging Flame did not finish in their owner's graveyard")
		}
		if got := g.Players[game.Player1].Library.Size(); got != 3 {
			t.Fatalf("library has %d cards after Ripple, want the three uncast revealed cards", got)
		}
	})
}

func TestSurgingFlameMayDeclineRippleReveal(t *testing.T) {
	g := game.NewGame([game.NumPlayers]game.PlayerConfig{})
	engine := surgingScenarioEngine(t, authored.SurgingFlame)
	target := addCombatPermanent(g, game.Player2, &game.CardDef{CardFace: game.CardFace{
		Name: "Target creature", Types: []types.Card{types.Creature},
		Power: opt.Val(game.PT{Value: 6}), Toughness: opt.Val(game.PT{Value: 6}),
	}})
	copyID := addSurgingRippleCards(g, authored.SurgingFlame.New(), 0)
	spellID := addCardToHand(g, game.Player1, authored.SurgingFlame.New())
	g.Players[game.Player1].ManaPool.Add(mana.C, 1)
	g.Players[game.Player1].ManaPool.Add(mana.R, 1)
	setSurgingMainPhase(g)

	cast := action.CastSpell(spellID, []game.Target{game.PermanentTarget(target.ObjectID)}, 0, nil)
	if !engine.applyAction(g, game.Player1, cast) {
		t.Fatal("could not cast Surging Flame for {1}{R} targeting a creature")
	}
	if !engine.putTriggeredAbilitiesOnStack(g) {
		t.Fatal("Surging Flame did not trigger Ripple")
	}
	agents := [game.NumPlayers]PlayerAgent{game.Player1: declineSurgingRippleRevealAgent{}}
	log := &TurnLog{}
	engine.resolveTopOfStackWithChoices(g, agents, log)
	if !g.Players[game.Player1].Library.Contains(copyID) || g.Players[game.Player1].Library.Size() != 4 {
		t.Fatal("declining Ripple still revealed, cast, or moved cards from the library")
	}
	engine.resolveTopOfStack(g, log)
	if target.MarkedDamage != 2 || !g.Players[game.Player1].Graveyard.Contains(spellID) {
		t.Fatal("declining Ripple prevented Surging Flame's own spell effect from resolving")
	}
}

type declineSurgingRippleRevealAgent struct{}

func (declineSurgingRippleRevealAgent) ChooseAction(PlayerObservation, []action.Action) action.Action {
	return action.Action{}
}

func (declineSurgingRippleRevealAgent) ChooseChoice(_ PlayerObservation, request game.ChoiceRequest) []int {
	if request.Kind == game.ChoiceMay {
		return []int{0}
	}
	return request.DefaultSelection
}
