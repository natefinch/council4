package rules

import (
	"testing"

	"github.com/natefinch/council4/mtg/cards"
	"github.com/natefinch/council4/mtg/cards/authored"
	"github.com/natefinch/council4/mtg/cards/cardset"
	"github.com/natefinch/council4/mtg/game"
	"github.com/natefinch/council4/mtg/game/action"
	"github.com/natefinch/council4/mtg/game/mana"
)

// Source review: pinned Oracle corpus SHA-256
// 6da9ced0e19bd384771ab8f14051cc45a8dc90302082b875fa6e039d2399a1b4;
// Defend the Hearth (Oracle 1dd64972-5713-4c25-b7a5-a35a56886ef4, printing
// c3e4c4c3-db3c-49d4-8080-1c93470f8b4d): {1}{G}, Instant, "Prevent all
// combat damage that would be dealt to players this turn." Its printing-specific
// Scryfall rulings URI
// https://api.scryfall.com/cards/c3e4c4c3-db3c-49d4-8080-1c93470f8b4d/rulings
// returned {"object":"list","has_more":false,"data":[]} on 2026-12-27.
// The official Wizards rules index https://magic.wizards.com/en/rules linked
// the Comprehensive Rules effective 2026-11-06, read from
// https://media.wizards.com/2026/downloads/MagicCompRules%2020261106.txt
// (SHA-256 524f5195a1e5f54bb13c735edf399ac717a4458e2713f398d1a3e6877186b829).
// Read 304.1-2, 601.2a/f-h, 608.2c, 510.1b-2, 611.1-2a/c, 615.1-1a,
// 615.3-4, 615.6, and 514.2: cast and pay for the instant, then on resolution
// establish all-player, combat-only prevention until cleanup; combat damage
// to players is assigned and dealt under the combat damage rules, and prevented
// damage is not dealt.
//
// Source review: pinned Oracle corpus SHA-256
// 6da9ced0e19bd384771ab8f14051cc45a8dc90302082b875fa6e039d2399a1b4;
// Commencement of Festivities (Oracle 56ea8f6b-a765-44e7-bf0e-4d4a2405684b,
// printing f1724602-2ae1-40a4-aeb0-51a483a6948c): {1}{G}, Instant, "Prevent all
// combat damage that would be dealt to players this turn." Its printing-specific
// Scryfall rulings URI
// https://api.scryfall.com/cards/f1724602-2ae1-40a4-aeb0-51a483a6948c/rulings
// returned {"object":"list","has_more":false,"data":[]} on 2026-12-27.
// The same official Comprehensive Rules effective 2026-11-06 and SHA-256 above
// were read for 304.1-2, 601.2a/f-h, 608.2c, 510.1b-2, 611.1-2a/c, 615.1-1a,
// 615.3-4, 615.6, and 514.2: the resolving instant shields every player from
// combat damage for the rest of this turn, not from damage to permanents or
// from noncombat damage.

// Source review: pinned Oracle corpus SHA-256
// 6da9ced0e19bd384771ab8f14051cc45a8dc90302082b875fa6e039d2399a1b4;
// Restrain (Oracle 5aa66cb0-86b9-4e85-9a17-df78416d682d, printing
// f6b5c765-619c-4db9-b509-91892fb65e8f): {2}{W}, Instant, "Prevent all
// combat damage that would be dealt by target attacking creature this turn.
// Draw a card." Scryfall's printing-specific rulings URI
// https://api.scryfall.com/cards/f6b5c765-619c-4db9-b509-91892fb65e8f/rulings
// returned an empty list when retrieved 2026-12-27.
// The official Wizards rules index https://magic.wizards.com/en/rules linked
// the Comprehensive Rules effective 2026-11-06 on 2026-12-27. Read the official
// TXT at https://media.wizards.com/2026/downloads/MagicCompRules%2020261106.txt
// (SHA-256 524f5195a1e5f54bb13c735edf399ac717a4458e2713f398d1a3e6877186b829):
// 115.1a, 117.1a, 121.1, 304.2, 506.4, 508.1a/d, 510.1a-b, 601.2c/f-h,
// 608.2b-c, 609.7a-b, 615.1-4, and 514.2. They require casting the instant
// with priority, choosing a creature that is attacking, rechecking that target
// on resolution, and establishing a source-specific prevention shield before
// combat damage; it prevents all combat damage dealt by that attacker until
// end of turn, then Restrain draws the top library card in printed order.
//
// Source review: pinned Oracle corpus SHA-256
// 6da9ced0e19bd384771ab8f14051cc45a8dc90302082b875fa6e039d2399a1b4;
// Warning (Oracle c5ba0f0f-65c5-4ffa-987a-f320b401ec8f, printing
// 5cfbcb49-a640-4c0d-800f-482b813369a3): {W}, Instant, "Prevent all combat
// damage that would be dealt by target attacking creature this turn."
// Scryfall's printing-specific rulings URI
// https://api.scryfall.com/cards/5cfbcb49-a640-4c0d-800f-482b813369a3/rulings
// returned an empty list when retrieved 2026-12-27. The same official
// 2026-11-06 rules document and SHA-256 above were read for 115.1a, 506.4,
// 117.1a, 304.2, 508.1a/d, 510.1a-b, 601.2c/f-h, 608.2b, 609.7a-b, 615.1-4,
// and 514.2: cast with priority, choose an attacking creature, recheck target
// legality on resolution, and prevent that source's combat damage for the rest
// of this turn.

func TestRestrainPreventsAttackingCreatureDamageAndDraws(t *testing.T) {
	t.Run("Restrain", func(t *testing.T) {
		testAttackingCreatureDamagePreventionSpell(
			t, authored.Restrain.OracleID, "Restrain", []mana.Color{mana.C, mana.C, mana.W}, true,
		)
	})
}

func TestWarningPreventsAttackingCreatureDamage(t *testing.T) {
	t.Run("Warning", func(t *testing.T) {
		testAttackingCreatureDamagePreventionSpell(
			t, authored.Warning.OracleID, "Warning", []mana.Color{mana.W}, false,
		)
	})
}

func TestCombatDamagePreventionToPlayers(t *testing.T) {
	for _, tt := range []struct {
		name  string
		entry cardset.Entry
	}{
		{name: "Defend the Hearth", entry: authored.DefendTheHearth},
		{name: "Commencement of Festivities", entry: authored.CommencementOfFestivities},
	} {
		t.Run(tt.name, func(t *testing.T) {
			testCombatDamagePreventionToPlayers(t, tt.entry)
		})
	}
}

func testCombatDamagePreventionToPlayers(t *testing.T, entry cardset.Entry) {
	t.Helper()

	registry := cards.NewDefaultRegistry()
	def, err := registry.LookupOracleID(entry.OracleID)
	if err != nil || def == nil || def.Name != entry.Name {
		t.Fatalf("checked %s identity lookup = %v, %v", entry.Name, def, err)
	}

	g := game.NewGame([game.NumPlayers]game.PlayerConfig{})
	engine := NewEngineWithPrograms(nil, registry.Programs())
	spellID := addCardToHand(g, game.Player1, def)
	sources := map[game.PlayerID]*game.Permanent{
		game.Player1: addCombatCreaturePermanentWithPower(g, game.Player1, 4),
		game.Player2: addCombatCreaturePermanentWithPower(g, game.Player2, 4),
		game.Player3: addCombatCreaturePermanentWithPower(g, game.Player3, 4),
		game.Player4: addCombatCreaturePermanentWithPower(g, game.Player4, 4),
	}
	g.Players[game.Player1].ManaPool.Add(mana.C, 1)
	g.Players[game.Player1].ManaPool.Add(mana.G, 1)
	setMainPhasePriority(g, game.Player1)

	manaBefore := g.Players[game.Player1].ManaPool.Total()
	if !engine.applyAction(g, game.Player1, action.CastSpell(spellID, nil, 0, nil)) {
		t.Fatalf("%s could not be cast", entry.Name)
	}
	if spent := manaBefore - g.Players[game.Player1].ManaPool.Total(); spent != 2 {
		t.Fatalf("%s spent %d mana, want its full {1}{G} cost", entry.Name, spent)
	}
	engine.resolveTopOfStack(g, &TurnLog{})
	if !g.Players[game.Player1].Graveyard.Contains(spellID) {
		t.Fatalf("%s did not resolve to its owner's graveyard", entry.Name)
	}

	players := []game.PlayerID{game.Player1, game.Player2, game.Player3, game.Player4}
	for _, recipient := range players {
		sourcePlayer := game.Player1
		if recipient == sourcePlayer {
			sourcePlayer = game.Player2
		}
		source := sources[sourcePlayer]
		lifeBefore := g.Players[recipient].Life
		if dealt := dealPlayerDamage(
			g, source.CardInstanceID, source.ObjectID, sourcePlayer, recipient, 4, true,
		); dealt != 0 {
			t.Errorf("%s allowed %d combat damage to player %d", entry.Name, dealt, recipient)
		}
		if got := g.Players[recipient].Life; got != lifeBefore {
			t.Errorf("%s changed player %d life from %d to %d", entry.Name, recipient, lifeBefore, got)
		}
	}

	creature := addCombatCreaturePermanentWithPower(g, game.Player4, 2)
	source := sources[game.Player1]
	if dealt := dealPermanentDamage(
		g, source.CardInstanceID, source.ObjectID, game.Player1, creature, 1, true,
	); dealt != 1 {
		t.Fatalf("%s prevented combat damage to a creature: got %d, want 1", entry.Name, dealt)
	}
	if creature.MarkedDamage != 1 {
		t.Fatalf("%s marked %d damage on a creature, want 1", entry.Name, creature.MarkedDamage)
	}

	lifeBefore := g.Players[game.Player2].Life
	if dealt := dealPlayerDamage(
		g, source.CardInstanceID, source.ObjectID, game.Player1, game.Player2, 2, false,
	); dealt != 2 {
		t.Fatalf("%s prevented noncombat damage to a player: got %d, want 2", entry.Name, dealt)
	}
	if got := g.Players[game.Player2].Life; got != lifeBefore-2 {
		t.Fatalf("%s left player 2 at %d life, want %d after noncombat damage",
			entry.Name, got, lifeBefore-2)
	}
}

func testAttackingCreatureDamagePreventionSpell(
	t *testing.T,
	oracleID, name string,
	manaCost []mana.Color,
	draws bool,
) {
	t.Helper()

	registry := cards.NewDefaultRegistry()
	def, err := registry.LookupOracleID(oracleID)
	if err != nil {
		t.Fatalf("lookup %s by Oracle ID: %v", name, err)
	}
	if def.Name != name {
		t.Fatalf("Oracle ID resolved to %q, want %q", def.Name, name)
	}

	g := game.NewGame([game.NumPlayers]game.PlayerConfig{})
	engine := NewEngineWithPrograms(nil, registry.Programs())
	spellID := addCardToHand(g, game.Player1, def)
	targetAttacker := addCombatCreaturePermanentWithPower(g, game.Player2, 5)
	unaffectedAttacker := addCombatCreaturePermanentWithPower(g, game.Player2, 2)
	drawnCard := addCardToLibrary(g, game.Player1, &game.CardDef{
		CardFace: game.CardFace{Name: "Card drawn by " + name},
	})
	for _, color := range manaCost {
		g.Players[game.Player1].ManaPool.Add(color, 1)
	}

	g.Turn.ActivePlayer = game.Player2
	g.Turn.PriorityPlayer = game.Player2
	g.Turn.Phase = game.PhaseCombat
	g.Turn.Step = game.StepDeclareAttackers
	g.Combat = &game.CombatState{}
	declaration, ok := action.DeclareAttackers([]game.AttackDeclaration{
		{Attacker: targetAttacker.ObjectID, Target: game.AttackTarget{Player: game.Player1}},
		{Attacker: unaffectedAttacker.ObjectID, Target: game.AttackTarget{Player: game.Player1}},
	}).DeclareAttackersPayload()
	if !ok || !engine.applyDeclareAttackers(g, game.Player2, declaration) {
		t.Fatal("could not declare the two creatures as attackers")
	}
	g.Turn.Step = game.StepDeclareBlockers
	g.Turn.PriorityPlayer = game.Player1

	manaBefore := g.Players[game.Player1].ManaPool.Total()
	target := game.PermanentTarget(targetAttacker.ObjectID)
	if !engine.applyAction(g, game.Player1, action.CastSpell(spellID, []game.Target{target}, 0, nil)) {
		t.Fatalf("could not cast %s targeting the attacking creature", name)
	}
	if spent := manaBefore - g.Players[game.Player1].ManaPool.Total(); spent != len(manaCost) {
		t.Fatalf("%s spent %d mana, want %d", name, spent, len(manaCost))
	}
	spell, ok := g.Stack.Peek()
	if !ok || spell.Kind != game.StackSpell || len(spell.Targets) != 1 || spell.Targets[0] != target {
		t.Fatalf("%s did not retain its chosen attacker target: %+v", name, spell)
	}

	engine.resolveTopOfStack(g, &TurnLog{})
	if !g.Players[game.Player1].Graveyard.Contains(spellID) {
		t.Fatalf("%s did not resolve to its owner's graveyard", name)
	}
	if draws && !g.Players[game.Player1].Hand.Contains(drawnCard) {
		t.Fatalf("%s did not draw the top card of its controller's library", name)
	}
	if !draws && !g.Players[game.Player1].Library.Contains(drawnCard) {
		t.Fatalf("%s unexpectedly drew from its controller's library", name)
	}

	lifeBeforeDamage := g.Players[game.Player1].Life
	g.Turn.Step = game.StepCombatDamage
	engine.resolveCombatDamage(g, &TurnLog{})
	if got, want := g.Players[game.Player1].Life, lifeBeforeDamage-2; got != want {
		t.Fatalf("%s left defending player at %d life, want %d from only the other attacker",
			name, got, want)
	}
}
