package rules

import (
	"testing"

	"github.com/natefinch/council4/mtg/cards"
	"github.com/natefinch/council4/mtg/game"
	"github.com/natefinch/council4/mtg/game/action"
	"github.com/natefinch/council4/mtg/game/id"
	"github.com/natefinch/council4/mtg/game/mana"
	"github.com/natefinch/council4/mtg/game/zone"
)

// Source review: pinned Oracle corpus SHA-256
// 6da9ced0e19bd384771ab8f14051cc45a8dc90302082b875fa6e039d2399a1b4;
// Sinister Cryologist Oracle ID be3038ff-b39e-4d2e-97ee-85de074ccfd3,
// printing revision e8fbe740-05ec-4ced-bb9d-3084c8c2b631: {2}{U}, Creature —
// Jellyfish Wizard, 2/3, blue. Oracle text: “When this creature enters, target
// creature an opponent controls gets -3/-0 until end of turn. Warp {U} (You may
// cast this card from your hand for its warp cost. Exile this creature at the
// beginning of the next end step, then you may cast it from exile on a later
// turn.)”
// Scryfall rulings URI
// https://api.scryfall.com/cards/e8fbe740-05ec-4ced-bb9d-3084c8c2b631/rulings
// returned an empty list on 2026-12-19. Official Wizards Comprehensive Rules,
// effective 2026-11-06, verified from https://magic.wizards.com/en/rules and
// read at https://media.wizards.com/2026/downloads/MagicCompRules%2020261106.txt:
// 702.185a and 601.2b/f-h require Warp's alternative cost to be paid for a hand
// cast and schedule the next-end-step exile plus owner-only later-turn cast
// permission; 603.2, 603.3d, 115.1d, and 608.2b govern the ETB trigger, choosing
// its opposing-creature target as it goes on the stack, and rechecking that
// target on resolution; 611.2a and 613.4c require the -3/0 effect to last until
// end of turn as a power/toughness modification; 603.7a-d and 400.7 govern the
// delayed exile trigger and the object it affects; 514.2 ends the duration at
// cleanup. The scenario below exercises the card's Warp payment, target choice,
// debuff and later recast through the Engine.
const sinisterCryologistTestOracleID = "be3038ff-b39e-4d2e-97ee-85de074ccfd3"

type sinisterCryologistAgent struct {
	evokeCostAgent
	target   id.ID
	friendly id.ID
	t        *testing.T
}

func (a sinisterCryologistAgent) ChooseChoice(obs PlayerObservation, request game.ChoiceRequest) []int {
	if request.Kind == game.ChoiceTarget {
		var selected []int
		foundTarget := false
		for _, option := range request.Options {
			if len(option.Targets) != 1 || option.Targets[0].Kind != game.TargetPermanent {
				continue
			}
			switch option.Targets[0].PermanentID {
			case a.target:
				foundTarget = true
				selected = []int{option.Index}
			case a.friendly:
				a.t.Errorf("friendly creature %d was offered as a legal target", a.friendly)
			}
		}
		if !foundTarget {
			a.t.Errorf("opponent creature %d was not offered as a legal target", a.target)
		}
		return selected
	}
	return a.evokeCostAgent.ChooseChoice(obs, request)
}

func TestSinisterCryologistWarpDebuffAndLaterRecast(t *testing.T) {
	t.Run("Sinister Cryologist", func(t *testing.T) {
		registry := cards.NewDefaultRegistry()
		def, err := registry.LookupOracleID(sinisterCryologistTestOracleID)
		if err != nil {
			t.Fatal(err)
		}
		if def.Name != "Sinister Cryologist" {
			t.Fatalf("Oracle ID lookup returned %q, want Sinister Cryologist", def.Name)
		}

		engine := NewEngineWithPrograms(nil, registry.Programs())
		g := game.NewGame([game.NumPlayers]game.PlayerConfig{})
		setMainPhasePriority(g, game.Player1)

		opponentCreature := addCombatCreaturePermanentWithPower(g, game.Player2, 4)
		friendlyCreature := addCombatCreaturePermanentWithPower(g, game.Player1, 4)
		beforeToughness, ok := effectiveToughness(g, opponentCreature)
		if !ok {
			t.Fatal("opponent target has no effective toughness")
		}

		card := addCardToHand(g, game.Player1, def)
		fuseAddMana(g, game.Player1, mana.U)
		agents := [game.NumPlayers]PlayerAgent{game.Player1: sinisterCryologistAgent{
			evokeCostAgent: evokeCostAgent{costLabel: "Warp"},
			target:         opponentCreature.ObjectID,
			friendly:       friendlyCreature.ObjectID,
			t:              t,
		}}
		if !engine.applyActionWithChoices(g, game.Player1, action.CastSpell(card, nil, 0, nil), agents, &TurnLog{}) {
			t.Fatal("Sinister Cryologist could not be cast for Warp")
		}
		spell, ok := g.Stack.Peek()
		if !ok || !spell.Warped || g.Players[game.Player1].ManaPool.Total() != 0 {
			t.Fatalf("Warp cast = %+v, mana = %d; want {U} paid",
				spell, g.Players[game.Player1].ManaPool.Total())
		}
		resolveStackWithTriggers(engine, g, agents)

		permanent := permanentForCard(g, card)
		if permanent == nil {
			t.Fatal("Warp did not resolve with Sinister Cryologist on the battlefield")
		}
		if got := effectivePower(g, opponentCreature); got != 1 {
			t.Fatalf("opponent target power = %d, want 1 after -3", got)
		}
		if got, ok := effectiveToughness(g, opponentCreature); !ok || got != beforeToughness {
			t.Fatalf("opponent target toughness = %d (valid=%t), want unchanged %d",
				got, ok, beforeToughness)
		}
		if got := effectivePower(g, friendlyCreature); got != 4 {
			t.Fatalf("friendly creature power = %d, want unchanged 4", got)
		}

		blitzEndStep(engine, g)
		if g.Stack.Size() != 1 || permanentForCard(g, card) != permanent {
			t.Fatal("Warp should put its next-end-step exile trigger on the stack")
		}
		resolveStackWithTriggers(engine, g, agents)
		if permanentForCard(g, card) != nil || !g.Players[game.Player1].Exile.Contains(card) ||
			g.Players[game.Player1].Exile.IsFaceDown(card) {
			t.Fatal("Warp did not exile Sinister Cryologist face up")
		}
		if canCastFromZoneByRuleEffect(g, game.Player1, card, zone.Exile, game.FaceFront) {
			t.Fatal("Warp granted a cast during the turn it exiled Sinister Cryologist")
		}

		laterTurn := g.Clone()
		laterTurn.Turn.TurnNumber++
		setSorceryTiming(laterTurn, game.Player1)
		fuseAddMana(laterTurn, game.Player1, mana.U, mana.C, mana.C)
		recast := action.CastSpellFromZone(card, zone.Exile, nil, 0, nil)
		if !engine.applyActionWithChoices(laterTurn, game.Player1, recast, agents, &TurnLog{}) {
			t.Fatal("Sinister Cryologist could not be recast from exile on a later turn")
		}
		spell, ok = laterTurn.Stack.Peek()
		if !ok || spell.Warped || laterTurn.Players[game.Player1].ManaPool.Total() != 0 {
			t.Fatalf("later cast = %+v, mana = %d; want normal {2}{U} cost",
				spell, laterTurn.Players[game.Player1].ManaPool.Total())
		}
		resolveStackWithTriggers(engine, laterTurn, agents)
		blitzEndStep(engine, laterTurn)
		if permanentForCard(laterTurn, card) == nil || laterTurn.Stack.Size() != 0 {
			t.Fatal("normal later cast incorrectly scheduled another Warp exile")
		}
	})
}
