package rules

import (
	"testing"

	"github.com/natefinch/council4/mtg/cards"
	"github.com/natefinch/council4/mtg/game"
	"github.com/natefinch/council4/mtg/game/action"
)

// Source review: AKH 144 printing 96569dc0-ea94-4a43-b002-85c5066e5386,
// Oracle 04dc245b-011f-4207-ab5c-1528037200f5, pinned Oracle text read verbatim.
// https://api.scryfall.com/cards/96569dc0-ea94-4a43-b002-85c5066e5386/rulings
// returned four WotC rulings dated 2017-04-18: exert requires permission; its
// untap effect expires even if already untapped; the exerting player's untap
// step governs after control changes; exert is chosen only during attacker
// declaration and its linked trigger resolves before blockers.
// CR effective November 6, 2026, official current document linked at
// https://magic.wizards.com/en/rules (TXT:
// https://media.wizards.com/2026/downloads/MagicCompRules%2020261106.txt).
// Read 502.3, 508.1g/h/j/k, 508.2b, 508.4, 603.3, 607.2h, 608.2c, 611.2a,
// 613.4c, 701.43a-d, 702.19a-b, 509.1a-b, 510.1a-c/510.2, and 514.2: exert is
// an optional cost at declaration, creates the linked trigger only when
// chosen, prevents untapping during the exerting player's next untap step, and
// the +1/+2 resolves as a layer-7c effect until end of turn. Trample assigns
// excess combat damage only after lethal damage is assigned to blockers.
// Source review: AKH 173 printing 1b4dab03-abf1-4c8f-983e-77dffcfb1578,
// Oracle 4e40a68a-5e0c-4f4f-9757-02f8139797e2, pinned Oracle text read verbatim.
// https://api.scryfall.com/cards/1b4dab03-abf1-4c8f-983e-77dffcfb1578/rulings
// returned four WotC rulings dated 2017-04-18: exert requires permission; its
// untap effect expires even if already untapped; the exerting player's untap
// step governs after control changes; exert is chosen only during attacker
// declaration and its linked trigger resolves before blockers.
// CR effective November 6, 2026, official current document linked at
// https://magic.wizards.com/en/rules (TXT:
// https://media.wizards.com/2026/downloads/MagicCompRules%2020261106.txt).
// Read 502.3, 508.1g/h/j/k, 508.2b, 603.3, 607.2h, 608.2c, 611.2a, 613.4c,
// 701.43a-d, and 514.2: exert is an optional cost at declaration, creates the
// linked trigger only when chosen, prevents untapping during the exerting
// player's next untap step, and the +2/+2 resolves as a layer-7c effect until
// end of turn.
// Source review: HOU 100 printing e5d4caac-95e8-47a5-a8c4-3bf877afdc57,
// Oracle 6ab8958b-10a2-4601-a609-7a372a47f36c, pinned Oracle text read verbatim.
// https://api.scryfall.com/cards/e5d4caac-95e8-47a5-a8c4-3bf877afdc57/rulings
// returned four WotC rulings dated 2017-04-18: exert requires permission; its
// untap effect expires even if already untapped; the exerting player's untap
// step governs after control changes; exert is chosen only during attacker
// declaration and its linked trigger resolves before blockers.
// CR effective November 6, 2026, official current document linked at
// https://magic.wizards.com/en/rules (TXT:
// https://media.wizards.com/2026/downloads/MagicCompRules%2020261106.txt).
// Read 502.3, 508.1g/h/j/k, 508.2b, 509.1a-b, 603.3, 607.2h, 608.2c, 611.2a,
// 613.4c, 701.43a-d, 702.111a-b, and 514.2: exert is an optional cost at
// declaration, creates the linked trigger only when chosen, prevents untapping
// during the exerting player's next untap step, and the +2/+0 resolves as a
// layer-7c effect until end of turn. Menace requires two or more blockers.
func TestExertPumpCreaturesUseTheirAttackAbilities(t *testing.T) {
	tests := []struct {
		name                         string
		oracleID                     string
		basePower, baseToughness     int
		pumpedPower, pumpedToughness int
	}{
		{"Nef-Crop Entangler", "04dc245b-011f-4207-ab5c-1528037200f5", 2, 1, 3, 3},
		{"Hooded Brawler", "4e40a68a-5e0c-4f4f-9757-02f8139797e2", 3, 2, 5, 4},
		{"Khenra Scrapper", "6ab8958b-10a2-4601-a609-7a372a47f36c", 2, 3, 4, 3},
	}

	registry := cards.NewDefaultRegistry()
	engine := NewEngine(nil)
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			def, err := registry.LookupOracleID(test.oracleID)
			if err != nil {
				t.Fatalf("exact Oracle lookup failed: %v", err)
			}
			if def.Name != test.name {
				t.Fatalf("Oracle identity returned %q, want %q", def.Name, test.name)
			}

			g := newEnlistCombatGame()
			attacker := addCombatPermanent(g, game.Player1, def)
			var blocker, firstBlocker, secondBlocker *game.Permanent
			switch test.name {
			case "Nef-Crop Entangler":
				blocker = addCombatCreaturePermanentWithPower(g, game.Player2, 1)
			case "Khenra Scrapper":
				firstBlocker = addCombatCreaturePermanentWithPower(g, game.Player2, 2)
				secondBlocker = addCombatCreaturePermanentWithPower(g, game.Player2, 2)
			}

			policy := &chosenTapPolicy{pick: pickExertOptions(attacker)}
			var agents [game.NumPlayers]PlayerAgent
			agents[game.Player1] = policy
			declareExertAttack(t, g, engine, game.Player1, agents, game.Player2, attacker)

			if !attacker.Tapped || !attacker.ExertedBy[game.Player1] {
				t.Fatalf("after the optional exert-as-it-attacks choice, tapped=%v exerted=%v",
					attacker.Tapped, attacker.ExertedBy[game.Player1])
			}
			requests := policy.tapRequests()
			if len(requests) != 1 || requests[0].MinChoices != 0 || requests[0].MaxChoices != 1 ||
				len(requests[0].Options) != 1 ||
				!requests[0].Options[0].Card.Exists ||
				requests[0].Options[0].Card.Val.CardID != attacker.CardInstanceID {
				t.Fatalf("attack exert choice = %+v, want one optional choice for %s", requests, test.name)
			}
			engine.putTriggeredAbilitiesOnStackWithChoices(g, agents, &TurnLog{})
			if g.Stack.Size() != 1 {
				t.Fatalf("stack size = %d, want the chosen exert's linked trigger", g.Stack.Size())
			}
			engine.resolveTopOfStackWithChoices(g, agents, &TurnLog{})

			power := effectivePower(g, attacker)
			toughness, _ := effectiveToughness(g, attacker)
			if power != test.pumpedPower || toughness != test.pumpedToughness {
				t.Fatalf("%s after its exert trigger is %d/%d, want %d/%d (base %d/%d)",
					test.name, power, toughness, test.pumpedPower, test.pumpedToughness,
					test.basePower, test.baseToughness)
			}

			switch test.name {
			case "Nef-Crop Entangler":
				g.Turn.Step = game.StepDeclareBlockers
				payload := mustDeclareBlockersPayload(t, action.DeclareBlockers([]game.BlockDeclaration{
					{Blocker: blocker.ObjectID, Blocking: attacker.ObjectID},
				}))
				if !engine.applyDeclareBlockers(g, game.Player2, payload) {
					t.Fatal("a legal blocker could not block Nef-Crop Entangler")
				}
				startingLife := g.Players[game.Player2].Life
				engine.resolveCombatDamage(g, &TurnLog{})
				if blocker.MarkedDamage != 1 || g.Players[game.Player2].Life != startingLife-2 {
					t.Fatalf("trample dealt %d to blocker and %d to player, want 1 and 2",
						blocker.MarkedDamage, startingLife-g.Players[game.Player2].Life)
				}
			case "Khenra Scrapper":
				testSingleBlockOtherwiseLegal(t)
				g.Turn.Step = game.StepDeclareBlockers
				single := mustDeclareBlockersPayload(t, action.DeclareBlockers([]game.BlockDeclaration{
					{Blocker: firstBlocker.ObjectID, Blocking: attacker.ObjectID},
				}))
				if engine.applyDeclareBlockers(g, game.Player2, single) {
					t.Fatal("one blocker illegally blocked menace Khenra Scrapper")
				}
				pair := mustDeclareBlockersPayload(t, action.DeclareBlockers([]game.BlockDeclaration{
					{Blocker: firstBlocker.ObjectID, Blocking: attacker.ObjectID},
					{Blocker: secondBlocker.ObjectID, Blocking: attacker.ObjectID},
				}))
				if !engine.applyDeclareBlockers(g, game.Player2, pair) {
					t.Fatal("two blockers could not block menace Khenra Scrapper")
				}
			}

			g.Combat = nil
			engine.runCleanupStep(g, agents, &TurnLog{})
			power = effectivePower(g, attacker)
			toughness, _ = effectiveToughness(g, attacker)
			if power != test.basePower || toughness != test.baseToughness {
				t.Fatalf("after cleanup %s is %d/%d, want base %d/%d",
					test.name, power, toughness, test.basePower, test.baseToughness)
			}
		})
	}
}

func testSingleBlockOtherwiseLegal(t *testing.T) {
	t.Helper()
	g := game.NewGame([game.NumPlayers]game.PlayerConfig{})
	attacker := addCombatCreaturePermanentWithPower(g, game.Player1, 4)
	blocker := addCombatCreaturePermanentWithPower(g, game.Player2, 2)
	g.Turn.Phase = game.PhaseCombat
	g.Turn.Step = game.StepDeclareBlockers
	g.Combat = &game.CombatState{
		Attackers: []game.AttackDeclaration{{
			Attacker: attacker.ObjectID,
			Target:   game.AttackTarget{Player: game.Player2},
		}},
	}
	payload := mustDeclareBlockersPayload(t, action.DeclareBlockers([]game.BlockDeclaration{
		{Blocker: blocker.ObjectID, Blocking: attacker.ObjectID},
	}))
	if !NewEngine(nil).applyDeclareBlockers(g, game.Player2, payload) {
		t.Fatal("the same single-block action was not legal without menace")
	}
}
