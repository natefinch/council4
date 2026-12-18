package rules

import (
	"testing"

	"github.com/natefinch/council4/mtg/cards"
	"github.com/natefinch/council4/mtg/game"
	"github.com/natefinch/council4/mtg/game/action"
	"github.com/natefinch/council4/mtg/game/mana"
)

// Source review: Guard Gomazoa, Oracle 7c565975-aebc-4599-ac32-5594c718e2cb,
// printing 505969a2-0869-461e-a69a-3b380579e00a. The pinned corpus
// (SHA-256 6da9ced0e19bd384771ab8f14051cc45a8dc90302082b875fa6e039d2399a1b4)
// and Scryfall's current card endpoint
// https://api.scryfall.com/cards/505969a2-0869-461e-a69a-3b380579e00a were
// checked 2026-12-18. Oracle: "Defender, flying / Prevent all combat damage
// that would be dealt to this creature." Rulings endpoint
// https://api.scryfall.com/cards/505969a2-0869-461e-a69a-3b380579e00a/rulings
// returned an empty list. Official CR effective 2026-09-25 (the corpus rules
// pin), linked from https://magic.wizards.com/en/rules; verified DOCX
// https://media.wizards.com/2026/downloads/MagicCompRules%2020260925.docx
// (local extraction .cardwork/source-review/MagicCompRules-20260925.txt,
// SHA-256 6b93d3f8c647dd480ecf82c2405f06a48f78b9c3bb82f59aa7c774b9ca9e44c8).
// Read 120.2a, 120.3e, 120.4b, 510.1a-d, 510.2, 614.1a, 614.5, 615.1,
// 615.1a, 615.4, 615.6, 616.1e-f, 702.3a-b, 702.9a-b, and 702.19a-b:
// combat damage is assigned before prevention, prevention stops the assigned
// damage from being dealt, and defender/flying retain their usual meanings.
//
// Source review: Seraph of the Sword, Oracle 84ee74e9-b3e3-4f47-8b3c-5c1a70f5cad6,
// printing d9789cac-5774-4f72-82c3-18f11f9d4a62. The pinned corpus
// (SHA-256 6da9ced0e19bd384771ab8f14051cc45a8dc90302082b875fa6e039d2399a1b4)
// and Scryfall's current card endpoint
// https://api.scryfall.com/cards/d9789cac-5774-4f72-82c3-18f11f9d4a62 were
// checked 2026-12-18. Oracle: "Flying / Prevent all combat damage that would
// be dealt to this creature." Rulings endpoint
// https://api.scryfall.com/cards/d9789cac-5774-4f72-82c3-18f11f9d4a62/rulings
// returned the 2013-07-01 ruling: if Seraph blocks a trample creature, that
// creature must assign 3 damage to Seraph and may assign the remainder to
// the defending player or planeswalker. The pinned official CR is effective
// 2026-09-25, linked from https://magic.wizards.com/en/rules; verified DOCX
// https://media.wizards.com/2026/downloads/MagicCompRules%2020260925.docx
// (local extraction .cardwork/source-review/MagicCompRules-20260925.txt,
// SHA-256 6b93d3f8c647dd480ecf82c2405f06a48f78b9c3bb82f59aa7c774b9ca9e44c8).
// Read 120.2a, 120.3e, 120.4b, 510.1a-d, 510.2, 614.1a, 614.5, 615.1,
// 615.1a, 615.4, 615.6, 616.1e-f, 702.9a-b, and 702.19a-b: trample's lethal
// assignment is determined before damage-prevention effects modify the event.
//
// Source review: Everdawn Champion, Oracle 964e065f-380d-491b-9225-244c5f9edda7,
// printing 46c38e2a-3a82-402f-a436-f9ebb2ba2ea4. The pinned corpus
// (SHA-256 6da9ced0e19bd384771ab8f14051cc45a8dc90302082b875fa6e039d2399a1b4)
// and Scryfall's current card endpoint
// https://api.scryfall.com/cards/46c38e2a-3a82-402f-a436-f9ebb2ba2ea4 were
// checked 2026-12-18. Oracle: "Prevent all combat damage that would be dealt
// to this creature." Rulings endpoint
// https://api.scryfall.com/cards/46c38e2a-3a82-402f-a436-f9ebb2ba2ea4/rulings
// returned the 2018-01-19 ruling: combat damage is assigned to Everdawn
// Champion normally despite prevention; against a 4/4 trampler, 2 damage may
// be assigned to Champion and 2 to the defending player or planeswalker. The
// pinned official CR is effective 2026-09-25, linked from
// https://magic.wizards.com/en/rules; verified DOCX
// https://media.wizards.com/2026/downloads/MagicCompRules%2020260925.docx
// (local extraction .cardwork/source-review/MagicCompRules-20260925.txt,
// SHA-256 6b93d3f8c647dd480ecf82c2405f06a48f78b9c3bb82f59aa7c774b9ca9e44c8).
// Read 120.2a, 120.3e, 120.4b, 510.1a-d, 510.2, 614.1a, 614.5, 615.1,
// 615.1a, 615.4, 615.6, 616.1e-f, and 702.19a-b. Prevention removes assigned
// damage from the dealt event; it does not change lethal/trample assignment.
func TestSelfCombatDamagePrevention(t *testing.T) {
	tests := []struct {
		name                 string
		oracleID             string
		generic, white, blue int
		power                int
		trampleToPlayer      int
		keywords             []game.Keyword
		attackerKeywords     []game.Keyword
	}{
		{
			name:            "Guard Gomazoa",
			oracleID:        "7c565975-aebc-4599-ac32-5594c718e2cb",
			generic:         2,
			blue:            1,
			power:           1,
			trampleToPlayer: 1,
			keywords:        []game.Keyword{game.Defender, game.Flying},
			attackerKeywords: []game.Keyword{
				game.Flying,
				game.Trample,
			},
		},
		{
			name:            "Seraph of the Sword",
			oracleID:        "84ee74e9-b3e3-4f47-8b3c-5c1a70f5cad6",
			generic:         3,
			white:           1,
			power:           3,
			trampleToPlayer: 1,
			keywords:        []game.Keyword{game.Flying},
			attackerKeywords: []game.Keyword{
				game.Flying,
				game.Trample,
			},
		},
		{
			name:            "Everdawn Champion",
			oracleID:        "964e065f-380d-491b-9225-244c5f9edda7",
			generic:         1,
			white:           2,
			power:           2,
			trampleToPlayer: 2,
			attackerKeywords: []game.Keyword{
				game.Trample,
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			registry := cards.NewDefaultRegistry()
			def, err := registry.LookupOracleID(tt.oracleID)
			if err != nil || def == nil || def.Name != tt.name {
				t.Fatalf("checked %s identity lookup = %v, %v", tt.name, def, err)
			}
			engine := NewEngineWithPrograms(nil, registry.Programs())
			g := game.NewGame([game.NumPlayers]game.PlayerConfig{})
			card := addCardToHand(g, game.Player2, def)
			setMainPhasePriority(g, game.Player2)
			if tt.generic > 0 {
				g.Players[game.Player2].ManaPool.Add(mana.C, tt.generic)
			}
			if tt.white > 0 {
				g.Players[game.Player2].ManaPool.Add(mana.W, tt.white)
			}
			if tt.blue > 0 {
				g.Players[game.Player2].ManaPool.Add(mana.U, tt.blue)
			}
			if !engine.applyAction(g, game.Player2, action.CastSpell(card, nil, 0, nil)) {
				t.Fatalf("%s could not be cast for its printed mana cost", tt.name)
			}
			if !g.Players[game.Player2].ManaPool.IsEmpty() {
				t.Fatalf("mana after casting %s = %v, want empty", tt.name, g.Players[game.Player2].ManaPool)
			}
			engine.resolveTopOfStack(g, &TurnLog{})

			var blocker *game.Permanent
			for _, permanent := range g.Battlefield {
				if permanent.CardInstanceID == card {
					blocker = permanent
					break
				}
			}
			if blocker == nil {
				t.Fatalf("%s did not resolve onto the battlefield", tt.name)
			}
			for _, keyword := range tt.keywords {
				if !hasKeyword(g, blocker, keyword) {
					t.Errorf("%s is missing keyword %v", tt.name, keyword)
				}
			}

			if tt.name == "Guard Gomazoa" {
				blocker.SummoningSick = false
				g.Turn.ActivePlayer = game.Player2
				g.Turn.Phase, g.Turn.Step = game.PhaseCombat, game.StepDeclareAttackers
				g.Combat = &game.CombatState{}
				if declareAttackersActionsContainTarget(
					legalDeclareAttackersActions(g, game.Player2),
					blocker.ObjectID,
					game.AttackTarget{Player: game.Player1},
				) {
					t.Fatal("Guard Gomazoa with defender was offered as an attacker")
				}
			}

			attacker := addCombatCreaturePermanentWithPower(g, game.Player1, 4, tt.attackerKeywords...)
			g.Turn.ActivePlayer = game.Player1
			g.Turn.TurnNumber++
			g.Turn.Phase, g.Turn.Step = game.PhaseCombat, game.StepDeclareBlockers
			g.Combat = &game.CombatState{Attackers: []game.AttackDeclaration{{
				Attacker: attacker.ObjectID,
				Target:   game.AttackTarget{Player: game.Player2},
			}}}
			block := game.BlockDeclaration{Blocker: blocker.ObjectID, Blocking: attacker.ObjectID}
			if !containsAction(legalDeclareBlockersActions(g, game.Player2), action.DeclareBlockers([]game.BlockDeclaration{block})) {
				t.Fatalf("%s could not legally block a trampling attacker", tt.name)
			}
			if !engine.applyAction(g, game.Player2, action.DeclareBlockers([]game.BlockDeclaration{block})) {
				t.Fatalf("%s could not block the trampling attacker", tt.name)
			}

			g.Turn.Step = game.StepCombatDamage
			life := g.Players[game.Player2].Life
			engine.resolveCombatDamage(g, &TurnLog{})
			if lost := life - g.Players[game.Player2].Life; lost != tt.trampleToPlayer {
				t.Errorf("trample damage to defending player = %d, want %d", lost, tt.trampleToPlayer)
			}
			if blocker.MarkedDamage != 0 {
				t.Errorf("combat damage marked on %s = %d, want 0", tt.name, blocker.MarkedDamage)
			}
			if attacker.MarkedDamage != tt.power {
				t.Errorf("damage from %s to attacker = %d, want %d", tt.name, attacker.MarkedDamage, tt.power)
			}
		})
	}
}
