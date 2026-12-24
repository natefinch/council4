package rules

import (
	"testing"

	"github.com/natefinch/council4/mtg/cards"
	"github.com/natefinch/council4/mtg/game"
	"github.com/natefinch/council4/mtg/game/action"
	"github.com/natefinch/council4/mtg/game/color"
	"github.com/natefinch/council4/mtg/game/counter"
	"github.com/natefinch/council4/mtg/game/mana"
)

// Source review: the pinned Oracle corpus (SHA-256 6da9ced0e19bd384771ab8f14051cc45a8dc90302082b875fa6e039d2399a1b4) and current Scryfall card JSON fetched 2026-12-23 agree on Sustaining Spirit, Oracle ID 683c81ae-38cd-4db1-b7e7-a09d34b6431e, printing 9fe9e2e6-c430-4806-b833-dc6d91f7ed80: {1}{W}, Creature — Angel Spirit, 0/3, “Cumulative upkeep {1}{W} (At the beginning of your upkeep, put an age counter on this permanent, then sacrifice it unless you pay its upkeep cost for each age counter on it.) Damage that would reduce your life total to less than 1 reduces it to 1 instead.” Scryfall rulings at https://api.scryfall.com/cards/9fe9e2e6-c430-4806-b833-dc6d91f7ed80/rulings fetched 2026-12-23 returned seven WotC rulings from 2004-10-04 and 2008-10-01: the floor modifies damage-caused loss only, does not prevent damage, also applies to unpreventable damage, preserves full damage/lifelink, and does not protect a player already below 1; cumulative upkeep adds the age counter before an optional all-or-nothing payment or sacrifice.
// The official Wizards rules page https://magic.wizards.com/en/rules was checked 2026-12-23 and linked the 2026-11-06 Comprehensive Rules at https://media.wizards.com/2026/downloads/MagicCompRules%2020261106.txt. The verified local copy is .cardwork/sources/CR-2026-11-06.txt (SHA-256 524f5195a1e5f54bb13c735edf399ac717a4458e2713f398d1a3e6877186b829). Read 119.2-4/6, 120.3a/f, 120.4b-d, 614.1/5-6, 615.12, and 702.24a-b: damage's life-loss result is modified only after full damage is dealt; upkeep triggers add age before charging {1}{W} for each age counter, and failure to pay the complete cost sacrifices the Spirit.
func TestSustainingSpiritCastsFloorsDamageAndPaysCumulativeUpkeep(t *testing.T) {
	const oracleID = "683c81ae-38cd-4db1-b7e7-a09d34b6431e"
	registry := cards.NewDefaultRegistry()
	def, err := registry.LookupOracleID(oracleID)
	if err != nil || def == nil || def.Name != "Sustaining Spirit" {
		t.Fatalf("exact Sustaining Spirit lookup = %v, %v", def, err)
	}
	engine := NewEngineWithPrograms(nil, registry.Programs())
	g := game.NewGame([game.NumPlayers]game.PlayerConfig{})
	setMainPhasePriority(g, game.Player1)
	g.Players[game.Player1].Life = 2

	cardID := addCardToHand(g, game.Player1, def)
	g.Players[game.Player1].ManaPool.Add(mana.C, 1)
	g.Players[game.Player1].ManaPool.Add(mana.W, 1)
	if !engine.applyAction(g, game.Player1, action.CastSpell(cardID, nil, 0, nil)) {
		t.Fatal("Sustaining Spirit could not be cast for {1}{W}")
	}
	if !g.Players[game.Player1].ManaPool.IsEmpty() {
		t.Fatalf("mana after casting Sustaining Spirit = %v, want empty", g.Players[game.Player1].ManaPool)
	}
	engine.resolveTopOfStack(g, &TurnLog{})
	spirit, ok := findPermanentByCardID(g, cardID)
	if !ok {
		t.Fatal("Sustaining Spirit did not resolve onto the battlefield")
	}

	sourceID := addColoredSourceCard(g, game.Player2, color.Red)
	if dealt := dealPlayerDamage(g, sourceID, 0, game.Player2, game.Player1, 5, false); dealt != 5 {
		t.Fatalf("damage dealt = %d, want all 5", dealt)
	}
	if got := g.Players[game.Player1].Life; got != 1 {
		t.Fatalf("Sustaining Spirit's controller life after 5 damage from 2 = %d, want 1", got)
	}

	g.Players[game.Player1].ManaPool.Add(mana.C, 1)
	g.Players[game.Player1].ManaPool.Add(mana.W, 1)
	emitBeginningOfStepEvent(g, game.StepUpkeep)
	if !engine.putTriggeredAbilitiesOnStack(g) {
		t.Fatal("Sustaining Spirit cumulative upkeep did not trigger")
	}
	log := TurnLog{}
	agents := [game.NumPlayers]PlayerAgent{
		game.Player1: &choiceOnlyAgent{choices: [][]int{{1}}},
	}
	engine.resolveTopOfStackWithChoices(g, agents, &log)
	if got := spirit.Counters.Get(counter.Age); got != 1 {
		t.Fatalf("Sustaining Spirit age counters = %d, want 1", got)
	}
	if _, ok := g.PermanentByID(spirit.ObjectID); !ok || !g.Players[game.Player1].ManaPool.IsEmpty() {
		t.Fatal("Sustaining Spirit was sacrificed or failed to pay its first cumulative upkeep")
	}
	if len(log.Choices) != 1 || log.Choices[0].Request.Prompt != "Pay {1}{W}?" {
		t.Fatalf("cumulative upkeep choices = %+v, want one {1}{W} payment", log.Choices)
	}
}
