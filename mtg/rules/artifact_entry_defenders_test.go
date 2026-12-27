package rules

import (
	"testing"

	"github.com/natefinch/council4/mtg/cards"
	"github.com/natefinch/council4/mtg/game"
	"github.com/natefinch/council4/mtg/game/action"
	"github.com/natefinch/council4/mtg/game/cost"
	"github.com/natefinch/council4/mtg/game/id"
	"github.com/natefinch/council4/mtg/game/mana"
	"github.com/natefinch/council4/mtg/game/types"
	"github.com/natefinch/council4/opt"
)

// Source review: the pinned Oracle corpus (SHA-256
// 6da9ced0e19bd384771ab8f14051cc45a8dc90302082b875fa6e039d2399a1b4) agrees
// with the current Scryfall record for Mechan Shieldmate, printing
// 745b2119-4d9f-431f-89b9-10ad48b6dc47, retrieved 2026-12-26 from
// https://api.scryfall.com/cards/745b2119-4d9f-431f-89b9-10ad48b6dc47:
// {1}{U}, Artifact Creature — Robot Soldier, 3/2, “Defender / As long as an
// artifact entered the battlefield under your control this turn, this creature
// can attack as though it didn't have defender.” The printing's rulings endpoint
// https://api.scryfall.com/cards/745b2119-4d9f-431f-89b9-10ad48b6dc47/rulings
// returned WotC's 2025-07-25 ruling: after an artifact enters under your
// control, Shieldmate can attack that turn even if that artifact stops being an
// artifact or stops being under your control. The official Wizards rules page
// https://magic.wizards.com/en/rules links CR 2026-11-06 at
// https://media.wizards.com/2026/downloads/MagicCompRules%2020261106.txt; read
// 302.6, 508.1a,c, 604.1-2, 611.3a-b, and 702.3a-b. These passages govern
// summoning sickness, checking attack restrictions, continuously functioning
// static abilities, and Defender's attack prohibition.
//
// Source review: the pinned Oracle corpus (same SHA-256 above) agrees with the
// current Scryfall record for Shipwreck Sentry, printing
// 814803bc-72cd-46db-b957-4322f2a7b28a, retrieved 2026-12-26 from
// https://api.scryfall.com/cards/814803bc-72cd-46db-b957-4322f2a7b28a:
// {1}{U}, Creature — Human Pirate, 3/3, with the same two Oracle lines above.
// Its rulings endpoint
// https://api.scryfall.com/cards/814803bc-72cd-46db-b957-4322f2a7b28a/rulings
// returned WotC's 2023-11-10 ruling with the same past-entry interpretation.
// The governing official CR edition and sections read are the 2026-11-06
// Wizards text source and sections cited for Mechan Shieldmate above.
func TestArtifactEntryDefenderAttack(t *testing.T) {
	t.Run("Mechan Shieldmate", func(t *testing.T) {
		artifactEntryDefenderAttackScenario(t,
			"d0025d29-d652-4af8-b367-13142d5532df", "Mechan Shieldmate",
		)
	})
	t.Run("Shipwreck Sentry", func(t *testing.T) {
		artifactEntryDefenderAttackScenario(t,
			"f05575f8-4961-4780-83fc-3584d9146a14", "Shipwreck Sentry",
		)
	})
}

func artifactEntryDefenderAttackScenario(t *testing.T, oracleID, name string) {
	t.Helper()

	registry := cards.NewDefaultRegistry()
	def, err := registry.LookupOracleID(oracleID)
	if err != nil || def == nil || def.Name != name {
		t.Fatalf("checked %s identity lookup = %v, %v", name, def, err)
	}
	engine := NewEngineWithPrograms(nil, registry.Programs())
	g := game.NewGame([game.NumPlayers]game.PlayerConfig{})

	cardID := addCardToHand(g, game.Player1, def)
	setMainPhasePriority(g, game.Player1)
	g.Players[game.Player1].ManaPool.Add(mana.C, 1)
	g.Players[game.Player1].ManaPool.Add(mana.U, 1)
	if !engine.applyAction(g, game.Player1, action.CastSpell(cardID, nil, 0, nil)) {
		t.Fatalf("%s could not be cast for its printed {1}{U} cost", name)
	}
	if !g.Players[game.Player1].ManaPool.IsEmpty() {
		t.Fatalf("mana after casting %s = %v, want empty", name, g.Players[game.Player1].ManaPool)
	}
	engine.resolveTopOfStack(g, &TurnLog{})

	var attacker *game.Permanent
	for _, permanent := range g.Battlefield {
		if permanent.CardInstanceID == cardID {
			attacker = permanent
			break
		}
	}
	if attacker == nil {
		t.Fatalf("%s did not resolve onto the battlefield", name)
	}

	// Begin a later turn so summoning sickness cannot hide the Defender rule.
	g.Turn.TurnNumber++
	g.EventTurnStarts = append(g.EventTurnStarts, len(g.Events))
	g.Turn.ActivePlayer = game.Player1
	attacker.SummoningSick = false
	attacker.SicknessController = opt.Val(game.Player1)
	setMainPhasePriority(g, game.Player1)

	attack := action.DeclareAttackers([]game.AttackDeclaration{{
		Attacker: attacker.ObjectID,
		Target:   game.AttackTarget{Player: game.Player2},
	}})
	g.Turn.Phase, g.Turn.Step = game.PhaseCombat, game.StepDeclareAttackers
	g.Combat = &game.CombatState{}
	if containsAction(legalDeclareAttackersActions(g, game.Player1), attack) {
		t.Fatalf("%s could attack before an artifact entered under its controller", name)
	}

	// Casting a zero-cost artifact exercises a real battlefield-entry event in
	// this turn; the card's static ability should now permit its attack.
	g.Turn.Phase, g.Turn.Step = game.PhasePrecombatMain, game.StepNone
	g.Combat = nil
	setMainPhasePriority(g, game.Player1)
	artifactID := addCardToHand(g, game.Player1, &game.CardDef{CardFace: game.CardFace{
		Name:     "Artifact Witness",
		ManaCost: opt.Val(cost.Mana{}),
		Types:    []types.Card{types.Artifact},
	}})
	if !engine.applyAction(g, game.Player1, action.CastSpell(artifactID, nil, 0, nil)) {
		t.Fatal("could not cast the artifact witness")
	}
	engine.resolveTopOfStack(g, &TurnLog{})
	if !hasPermanentEntryEvent(g, artifactID) {
		t.Fatal("artifact witness did not enter the battlefield through the Engine")
	}

	g.Turn.Phase, g.Turn.Step = game.PhaseCombat, game.StepDeclareAttackers
	g.Combat = &game.CombatState{}
	if !containsAction(legalDeclareAttackersActions(g, game.Player1), attack) {
		t.Fatalf("%s was not offered as an attacker after your artifact entered", name)
	}
	if !engine.applyAction(g, game.Player1, attack) {
		t.Fatalf("Engine rejected %s's legal attack after the artifact entered", name)
	}
	if len(g.Combat.Attackers) != 1 {
		t.Fatalf("declared attackers = %d, want %s attacking", len(g.Combat.Attackers), name)
	}
}

func hasPermanentEntryEvent(g *game.Game, cardID id.ID) bool {
	for _, event := range g.Events {
		if event.Kind == game.EventPermanentEnteredBattlefield && event.CardID == cardID {
			return true
		}
	}
	return false
}
