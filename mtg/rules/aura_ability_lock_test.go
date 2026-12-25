package rules

import (
	"testing"

	"github.com/natefinch/council4/mtg/cards"
	"github.com/natefinch/council4/mtg/game"
	"github.com/natefinch/council4/mtg/game/action"
	"github.com/natefinch/council4/mtg/game/mana"
	"github.com/natefinch/council4/mtg/game/types"
)

const (
	stopColdTestOracleID       = "e0206af2-8034-4351-a797-a1d996f080b5"
	floodTheEngineTestOracleID = "e16e2199-d821-49fd-94a0-30ecebd8bd4c"
)

func TestAuraAbilityLockCards(t *testing.T) {
	t.Run("StopCold", testStopColdFlashesEnchantsAndLocksCreature)
	t.Run("FloodTheEngine", testFloodTheEngineEnchantsVehicleTapsAndLocksIt)
}

// Source review: pinned Oracle corpus SHA-256 6da9ced0e19bd384771ab8f14051cc45a8dc90302082b875fa6e039d2399a1b4; Stop Cold Oracle ID e0206af2-8034-4351-a797-a1d996f080b5, printing 9ff9c158-0080-427c-8cf9-0289011ea63e, {3}{U}, “Flash / Enchant artifact or creature / When this Aura enters, tap enchanted permanent. / Enchanted permanent loses all abilities and doesn't untap during its controller's untap step.” Its Scryfall rulings URI https://api.scryfall.com/cards/9ff9c158-0080-427c-8cf9-0289011ea63e/rulings was fetched 2026-12-25 and returned one WotC ruling dated 2024-04-12: if the affected permanent gains an ability after Stop Cold becomes attached, it keeps that ability. Official Wizards Comprehensive Rules effective 2026-09-25, https://media.wizards.com/2026/downloads/MagicCompRules%2020260925.txt. Read 303.4a-c, 502.3, 601.2c/f-h, 603.2-3, 608.2b, 611.3a-b, 613.1f, 613.3, 613.7e, 701.26a-b, 702.5a-b, and 702.8a: the Aura targets an artifact or creature, costs {3}{U}, may be cast at instant timing, attaches to the legal target, its entry event triggers a tap of the attached permanent, its continuous effects apply while it remains on the battlefield and remove abilities in layer 6, and it prevents that permanent from untapping during its controller's untap step.
func testStopColdFlashesEnchantsAndLocksCreature(t *testing.T) {
	def := abilityLockAuraCard(t, stopColdTestOracleID, "Stop Cold")
	g := game.NewGame([game.NumPlayers]game.PlayerConfig{})
	engine := NewEngine(nil)
	target := addCombatPermanent(g, game.Player2, &game.CardDef{CardFace: game.CardFace{
		Name:            "Stop Cold creature",
		Types:           []types.Card{types.Creature},
		StaticAbilities: []game.StaticAbility{game.FlyingStaticBody},
	}})
	if !hasKeyword(g, target, game.Flying) {
		t.Fatal("test creature did not have its setup flying ability")
	}
	otherLegalTarget := addCombatPermanent(g, game.Player2, &game.CardDef{CardFace: game.CardFace{
		Name:  "Stop Cold artifact",
		Types: []types.Card{types.Artifact},
	}})
	invalidTarget := addCombatPermanent(g, game.Player2, &game.CardDef{CardFace: game.CardFace{
		Name:  "Stop Cold land",
		Types: []types.Card{types.Land},
	}})
	auraID := addCardToHand(g, game.Player1, def)
	g.Players[game.Player1].ManaPool.Add(mana.C, 3)
	g.Players[game.Player1].ManaPool.Add(mana.U, 1)
	setMainPhasePriority(g, game.Player2)
	g.Turn.PriorityPlayer = game.Player1

	invalidCast := action.CastSpell(auraID, []game.Target{game.PermanentTarget(invalidTarget.ObjectID)}, 0, nil)
	if containsAction(engine.legalActions(g, game.Player1), invalidCast) {
		t.Fatal("Stop Cold could target a land")
	}
	artifactCast := action.CastSpell(auraID, []game.Target{game.PermanentTarget(otherLegalTarget.ObjectID)}, 0, nil)
	if !containsAction(engine.legalActions(g, game.Player1), artifactCast) {
		t.Fatal("Stop Cold could not target an artifact")
	}
	cast := action.CastSpell(auraID, []game.Target{game.PermanentTarget(target.ObjectID)}, 0, nil)
	if !containsAction(engine.legalActions(g, game.Player1), cast) || !engine.applyAction(g, game.Player1, cast) {
		t.Fatal("Stop Cold could not be cast with flash targeting a creature during an opponent's main phase")
	}
	if g.Players[game.Player1].ManaPool.Total() != 0 {
		t.Fatal("Stop Cold did not pay its {3}{U} mana cost")
	}

	engine.resolveTopOfStack(g, &TurnLog{})
	aura, ok := findPermanentByCardID(g, auraID)
	if !ok || !aura.AttachedTo.Exists || aura.AttachedTo.Val != target.ObjectID {
		t.Fatal("Stop Cold did not enter attached to its targeted creature")
	}
	if hasKeyword(g, target, game.Flying) {
		t.Fatal("Stop Cold did not remove the enchanted creature's abilities")
	}
	if !engine.putTriggeredAbilitiesOnStack(g) {
		t.Fatal("Stop Cold's enters trigger was not put on the stack")
	}
	engine.resolveTopOfStack(g, &TurnLog{})
	if !target.Tapped {
		t.Fatal("Stop Cold's enters trigger did not tap the enchanted permanent")
	}

	addCardToLibrary(g, game.Player2, &game.CardDef{CardFace: game.CardFace{Name: "Stop Cold draw step card"}})
	g.Turn.ActivePlayer = game.Player2
	g.Turn.PriorityPlayer = game.Player2
	engine.runBeginningPhase(g, [game.NumPlayers]PlayerAgent{}, &TurnLog{})
	if !target.Tapped {
		t.Fatal("Stop Cold did not prevent the enchanted creature from untapping during its controller's untap step")
	}
}

// Source review: pinned Oracle corpus SHA-256 6da9ced0e19bd384771ab8f14051cc45a8dc90302082b875fa6e039d2399a1b4; Flood the Engine Oracle ID e16e2199-d821-49fd-94a0-30ecebd8bd4c, printing 57402f7c-5d4c-4f1e-8bce-a2328a297111, {2}{U}, “Enchant creature or Vehicle / When this Aura enters, tap enchanted permanent. / Enchanted permanent loses all abilities and doesn't untap during its controller's untap step.” Its Scryfall rulings URI https://api.scryfall.com/cards/57402f7c-5d4c-4f1e-8bce-a2328a297111/rulings was fetched 2026-12-25 and returned an empty list. Official Wizards Comprehensive Rules effective 2026-09-25, https://media.wizards.com/2026/downloads/MagicCompRules%2020260925.txt. Read 205.3g, 301.7, 303.4a-c, 502.3, 601.2c/f-h, 603.2-3, 608.2b, 611.3a-b, 613.1f, 613.3, 613.7e, 701.26a-b, and 702.5a-b: a Vehicle is an artifact subtype and can be a noncreature permanent; the Aura targets a creature or Vehicle, costs {2}{U}, attaches to the legal target, its entry event triggers a tap of the attached permanent, its continuous effects apply while it remains on the battlefield and remove abilities in layer 6, and it prevents that permanent from untapping during its controller's untap step.
func testFloodTheEngineEnchantsVehicleTapsAndLocksIt(t *testing.T) {
	def := abilityLockAuraCard(t, floodTheEngineTestOracleID, "Flood the Engine")
	g := game.NewGame([game.NumPlayers]game.PlayerConfig{})
	engine := NewEngine(nil)
	target := addCombatPermanent(g, game.Player2, &game.CardDef{CardFace: game.CardFace{
		Name:            "Flood the Engine Vehicle",
		Types:           []types.Card{types.Artifact},
		Subtypes:        []types.Sub{types.Vehicle},
		StaticAbilities: []game.StaticAbility{game.FlyingStaticBody},
	}})
	if !hasKeyword(g, target, game.Flying) {
		t.Fatal("test Vehicle did not have its setup flying ability")
	}
	otherLegalTarget := addCombatPermanent(g, game.Player2, &game.CardDef{CardFace: game.CardFace{
		Name:  "Flood the Engine creature",
		Types: []types.Card{types.Creature},
	}})
	invalidTarget := addCombatPermanent(g, game.Player2, &game.CardDef{CardFace: game.CardFace{
		Name:     "Flood the Engine artifact",
		Types:    []types.Card{types.Artifact},
		Subtypes: []types.Sub{types.Clue},
	}})
	auraID := addCardToHand(g, game.Player1, def)
	g.Players[game.Player1].ManaPool.Add(mana.C, 2)
	g.Players[game.Player1].ManaPool.Add(mana.U, 1)
	setMainPhasePriority(g, game.Player1)

	invalidCast := action.CastSpell(auraID, []game.Target{game.PermanentTarget(invalidTarget.ObjectID)}, 0, nil)
	if containsAction(engine.legalActions(g, game.Player1), invalidCast) {
		t.Fatal("Flood the Engine could target an artifact that was neither a creature nor a Vehicle")
	}
	creatureCast := action.CastSpell(auraID, []game.Target{game.PermanentTarget(otherLegalTarget.ObjectID)}, 0, nil)
	if !containsAction(engine.legalActions(g, game.Player1), creatureCast) {
		t.Fatal("Flood the Engine could not target a creature")
	}
	cast := action.CastSpell(auraID, []game.Target{game.PermanentTarget(target.ObjectID)}, 0, nil)
	if !containsAction(engine.legalActions(g, game.Player1), cast) || !engine.applyAction(g, game.Player1, cast) {
		t.Fatal("Flood the Engine could not be cast targeting a noncreature Vehicle")
	}
	if g.Players[game.Player1].ManaPool.Total() != 0 {
		t.Fatal("Flood the Engine did not pay its {2}{U} mana cost")
	}

	engine.resolveTopOfStack(g, &TurnLog{})
	aura, ok := findPermanentByCardID(g, auraID)
	if !ok || !aura.AttachedTo.Exists || aura.AttachedTo.Val != target.ObjectID {
		t.Fatal("Flood the Engine did not enter attached to its targeted Vehicle")
	}
	if permanentHasType(g, target, types.Creature) || !permanentHasSubtype(g, target, types.Vehicle) {
		t.Fatal("the target did not remain a noncreature Vehicle")
	}
	if hasKeyword(g, target, game.Flying) {
		t.Fatal("Flood the Engine did not remove the Vehicle's abilities")
	}
	if !engine.putTriggeredAbilitiesOnStack(g) {
		t.Fatal("Flood the Engine's enters trigger was not put on the stack")
	}
	engine.resolveTopOfStack(g, &TurnLog{})
	if !target.Tapped {
		t.Fatal("Flood the Engine's enters trigger did not tap the enchanted Vehicle")
	}

	addCardToLibrary(g, game.Player2, &game.CardDef{CardFace: game.CardFace{Name: "Flood the Engine draw step card"}})
	g.Turn.ActivePlayer = game.Player2
	g.Turn.PriorityPlayer = game.Player2
	engine.runBeginningPhase(g, [game.NumPlayers]PlayerAgent{}, &TurnLog{})
	if !target.Tapped {
		t.Fatal("Flood the Engine did not prevent the Vehicle from untapping during its controller's untap step")
	}
}

func abilityLockAuraCard(t *testing.T, oracleID, name string) *game.CardDef {
	t.Helper()
	def, err := cards.NewDefaultRegistry().LookupOracleID(oracleID)
	if err != nil {
		t.Fatalf("default-registry lookup for %s: %v", name, err)
	}
	if def.Name != name {
		t.Fatalf("Oracle ID %s resolved to %q, want %q", oracleID, def.Name, name)
	}
	return def
}
