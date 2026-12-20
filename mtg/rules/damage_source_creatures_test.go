package rules

import (
	"testing"

	"github.com/natefinch/council4/mtg/cards"
	"github.com/natefinch/council4/mtg/game"
	"github.com/natefinch/council4/mtg/game/action"
	"github.com/natefinch/council4/mtg/game/mana"
	"github.com/natefinch/council4/mtg/game/zone"
)

// Source review: Incendiary Oracle (THB 140), Oracle ID 2c3ed6b9-1a2b-42ad-baa9-ee2a0ad505a7,
// printing eb6b9b5c-35ff-47ac-9b04-71257314b686, retrieved from Scryfall on 2026-12-20.
// Exact text: "{1}{R}: This creature gets +1/+0 until end of turn. If a creature dealt
// damage by this creature this turn would die, exile it instead." The rulings endpoint
// https://api.scryfall.com/cards/eb6b9b5c-35ff-47ac-9b04-71257314b686/rulings returned
// two WotC rulings dated 2020-01-24: a creature dying with Oracle is exiled, but a later
// death after Oracle leaves is not. Raw card/rulings responses are in .cardwork/sources/.
// Official CR effective 2026-11-06, linked from https://magic.wizards.com/en/rules,
// read at https://media.wizards.com/2026/downloads/MagicCompRules%2020261106.txt
// (local SHA-256 524f5195a1e5f54bb13c735edf399ac717a4458e2713f398d1a3e6877186b829):
// 601.2f-h/602.2a-b govern casting and paying the pump cost; 611.2a/514.2 give its
// until-end-of-turn duration. 113.6/604.2/611.3b keep the static replacement active only
// while its source is on the battlefield; 120.4b, 510.2, 614.1/4-7, 616.1, 700.4,
// 704.3/5g require actual damage to be replaced before lethal damage puts the creature
// into a graveyard. 400.7 makes a source that changes zones a new object.
func TestIncendiaryOraclePumpDamageDeathExile(t *testing.T) {
	def := registeredDamageSourceCard(t, "2c3ed6b9-1a2b-42ad-baa9-ee2a0ad505a7", "Incendiary Oracle")
	g := game.NewGame([game.NumPlayers]game.PlayerConfig{})
	engine := NewEngine(nil)
	source := castDamageSourceCreature(t, g, engine, def, 1, 1)

	setMainPhasePriority(g, game.Player1)
	g.Players[game.Player1].ManaPool.Add(mana.C, 1)
	g.Players[game.Player1].ManaPool.Add(mana.R, 1)
	if !engine.applyAction(g, game.Player1, action.ActivateAbility(source.ObjectID, 0, nil, 0)) {
		t.Fatal("could not pay Incendiary Oracle's {1}{R} pump cost")
	}
	if !g.Players[game.Player1].ManaPool.IsEmpty() {
		t.Fatal("Incendiary Oracle's pump did not pay {1}{R}")
	}
	engine.resolveTopOfStack(g, &TurnLog{})
	if got := effectivePower(g, source); got != 3 {
		t.Fatalf("Incendiary Oracle power after its ability = %d, want 3", got)
	}

	victim := addCombatCreaturePermanentWithPower(g, game.Player2, 1)
	g.Combat = blockedCombat(victim, source)
	engine.resolveCombatDamage(g, &TurnLog{})
	engine.applyStateBasedActionsWithDeaths(g)

	assertDamageDeathDestination(t, g, victim, zone.Exile)
	if _, ok := permanentByObjectID(g, source.ObjectID); !ok {
		t.Fatal("Incendiary Oracle did not remain on the battlefield")
	}
}

// Source review: Kumano's Pupils (CHK 177), Oracle ID f7f8a186-313e-4a29-bf4e-b6a200dfd1ed,
// printing c62b233e-95fe-4cfd-ad89-86e07656bf8b, retrieved from Scryfall on 2026-12-20.
// Exact text: "If a creature dealt damage by this creature this turn would die, exile it
// instead." The rulings endpoint
// https://api.scryfall.com/cards/c62b233e-95fe-4cfd-ad89-86e07656bf8b/rulings returned
// two WotC rulings dated 2004-12-01: simultaneous deaths still exile the damaged creature,
// but Pupils must be on the battlefield when it would be put into a graveyard. Raw card
// and rulings responses are in .cardwork/sources/.
// Official CR effective 2026-11-06, linked from https://magic.wizards.com/en/rules,
// read at https://media.wizards.com/2026/downloads/MagicCompRules%2020261106.txt
// (local SHA-256 524f5195a1e5f54bb13c735edf399ac717a4458e2713f398d1a3e6877186b829):
// 113.6/604.2/611.3b keep the static replacement active only while its source is on the
// battlefield; 120.4b, 510.2, 614.1/4-7, 616.1, 700.4, 704.3/5g require actual combat
// damage to be replaced before lethal damage puts the creature into a graveyard. 400.7
// makes a source that changes zones a new object.
func TestKumanosPupilsCombatDamageDeathExile(t *testing.T) {
	def := registeredDamageSourceCard(t, "f7f8a186-313e-4a29-bf4e-b6a200dfd1ed", "Kumano's Pupils")
	g := game.NewGame([game.NumPlayers]game.PlayerConfig{})
	engine := NewEngine(nil)
	source := castDamageSourceCreature(t, g, engine, def, 4, 1)

	victim := addCombatCreaturePermanentWithPower(g, game.Player2, 1)
	g.Combat = blockedCombat(victim, source)
	engine.resolveCombatDamage(g, &TurnLog{})
	engine.applyStateBasedActionsWithDeaths(g)

	assertDamageDeathDestination(t, g, victim, zone.Exile)
	if _, ok := permanentByObjectID(g, source.ObjectID); !ok {
		t.Fatal("Kumano's Pupils did not remain on the battlefield")
	}
}

// Source review: Frostwielder (CHK 167), Oracle ID f895ec2e-7481-4280-a5c0-38b58c440faf,
// printing a54df527-6949-4b74-821b-b051f493f3c5, retrieved from Scryfall on 2026-12-20.
// Exact text: "If a creature dealt damage by this creature this turn would die, exile it
// instead. {T}: This creature deals 1 damage to any target." The rulings endpoint
// https://api.scryfall.com/cards/a54df527-6949-4b74-821b-b051f493f3c5/rulings returned one
// WotC ruling dated 2004-12-01: Frostwielder must be on the battlefield when the creature
// would be put into a graveyard. Raw card and rulings responses are in .cardwork/sources/.
// Official CR effective 2026-11-06, linked from https://magic.wizards.com/en/rules,
// read at https://media.wizards.com/2026/downloads/MagicCompRules%2020261106.txt
// (local SHA-256 524f5195a1e5f54bb13c735edf399ac717a4458e2713f398d1a3e6877186b829):
// 115.1c/115.4 define the target choice for "any target"; 302.6 and 602.2a-b govern the
// creature's tap cost and activation. 113.6/604.2/611.3b keep its static replacement live
// only on the battlefield; 120.4b, 614.1/4-7, 616.1, 700.4, 704.3/5g require the damage
// to be replaced before lethal damage puts the target into a graveyard. 400.7 makes a
// source that changes zones a new object.
func TestFrostwielderTargetedDamageDeathExile(t *testing.T) {
	def := registeredDamageSourceCard(t, "f895ec2e-7481-4280-a5c0-38b58c440faf", "Frostwielder")
	g := game.NewGame([game.NumPlayers]game.PlayerConfig{})
	engine := NewEngine(nil)
	source := castDamageSourceCreature(t, g, engine, def, 2, 2)
	g.Turn.TurnNumber++
	markCurrentTurnEventStart(g)
	source.SummoningSick = false
	victim := addCombatCreaturePermanentWithPower(g, game.Player2, 1)
	setMainPhasePriority(g, game.Player1)

	if !engine.applyAction(g, game.Player1, action.ActivateAbility(
		source.ObjectID, 0, []game.Target{game.PermanentTarget(victim.ObjectID)}, 0,
	)) {
		t.Fatal("could not activate Frostwielder's targeted damage ability")
	}
	if !source.Tapped {
		t.Fatal("Frostwielder did not pay its tap cost")
	}
	engine.resolveTopOfStack(g, &TurnLog{})
	engine.applyStateBasedActionsWithDeaths(g)

	assertDamageDeathDestination(t, g, victim, zone.Exile)
	if _, ok := permanentByObjectID(g, source.ObjectID); !ok {
		t.Fatal("Frostwielder did not remain on the battlefield")
	}
}

func registeredDamageSourceCard(t *testing.T, oracleID, name string) *game.CardDef {
	t.Helper()
	def, err := cards.NewDefaultRegistry().LookupOracleID(oracleID)
	if err != nil {
		t.Fatalf("lookup %s by Oracle ID: %v", name, err)
	}
	if def.Name != name {
		t.Fatalf("Oracle ID %s resolved to %q, want %q", oracleID, def.Name, name)
	}
	return def
}

func castDamageSourceCreature(t *testing.T, g *game.Game, engine *Engine, def *game.CardDef, generic, red int) *game.Permanent {
	t.Helper()
	cardID := addCardToHand(g, game.Player1, def)
	setMainPhasePriority(g, game.Player1)
	if generic > 0 {
		g.Players[game.Player1].ManaPool.Add(mana.C, generic)
	}
	if red > 0 {
		g.Players[game.Player1].ManaPool.Add(mana.R, red)
	}
	if !engine.applyAction(g, game.Player1, action.CastSpell(cardID, nil, 0, nil)) {
		t.Fatalf("could not cast %s for its printed mana cost", def.Name)
	}
	if !g.Players[game.Player1].ManaPool.IsEmpty() {
		t.Fatalf("%s did not pay its printed mana cost", def.Name)
	}
	engine.resolveTopOfStack(g, &TurnLog{})
	source := permanentForCard(g, cardID)
	if source == nil {
		t.Fatalf("%s did not resolve as a permanent", def.Name)
	}
	return source
}
