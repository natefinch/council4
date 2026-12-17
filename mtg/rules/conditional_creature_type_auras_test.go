package rules

import (
	"testing"

	"github.com/natefinch/council4/mtg/cards"
	"github.com/natefinch/council4/mtg/game"
	"github.com/natefinch/council4/mtg/game/action"
	"github.com/natefinch/council4/mtg/game/id"
	"github.com/natefinch/council4/mtg/game/mana"
	"github.com/natefinch/council4/mtg/game/types"
	"github.com/natefinch/council4/opt"
)

// Source review: pinned Oracle corpus SHA-256
// 6da9ced0e19bd384771ab8f14051cc45a8dc90302082b875fa6e039d2399a1b4,
// Sea Legs Oracle ID 2e66dc2f-44f3-44f1-8ed7-7f991b3718be, printing revision
// ae48b747-b9ea-4af1-84c5-3f5835d1ba1f: {U}; “Flash / Enchant creature /
// Enchanted creature gets +0/+2 as long as it's a Pirate. Otherwise, it gets
// -2/-0.” Rulings URI
// https://api.scryfall.com/cards/ae48b747-b9ea-4af1-84c5-3f5835d1ba1f/rulings
// returned an empty list (data: []) on 2026-12-16. Official Comprehensive Rules
// edition 2026-11-06, https://media.wizards.com/2026/downloads/MagicCompRules%2020261106.txt,
// read 117.1a and 702.8a (Flash permits instant timing), 205.3m (Pirate is a
// creature type), 303.4a-b and 702.5a (an Aura targets according to its Enchant
// ability and attaches to that target), 601.2c and 601.2f-h (target selection,
// total cost determination and payment), 608.3b-c (target legality and Aura
// attachment on resolution), 611.3a-b (static continuous effects are live while
// their source is on the battlefield), and 613.4c (P/T modifiers apply in layer
// 7c). Sea Legs pays {U}, can be cast at instant timing, and gives its attached
// creature +0/+2 if it is a Pirate and -2/-0 otherwise.
func TestSeaLegsFlashesAndAppliesItsCreatureTypeBranch(t *testing.T) {
	runConditionalCreatureTypeAuraScenario(t, "2e66dc2f-44f3-44f1-8ed7-7f991b3718be", "Sea Legs",
		types.Pirate, 0, 2, -2, 0, mana.U, 1, 0, true)
}

// Source review: pinned Oracle corpus SHA-256
// 6da9ced0e19bd384771ab8f14051cc45a8dc90302082b875fa6e039d2399a1b4,
// Clutch of Undeath Oracle ID 5a68c925-db79-44f2-a5c1-5a607298f6cf, printing
// revision 7301fdec-ca17-47ae-9a0a-84ea8665ece1: {3}{B}{B}; “Enchant creature /
// Enchanted creature gets +3/+3 as long as it's a Zombie. Otherwise, it gets
// -3/-3.” Rulings URI
// https://api.scryfall.com/cards/7301fdec-ca17-47ae-9a0a-84ea8665ece1/rulings
// returned an empty list (data: []) on 2026-12-16. Official Comprehensive Rules
// edition 2026-11-06, https://media.wizards.com/2026/downloads/MagicCompRules%2020261106.txt,
// read 205.3m (Zombie is a creature type), 303.4a-b and 702.5a (Enchant defines
// Aura targets and attachments), 601.2c and 601.2f-h (target selection, total
// cost determination and payment), 608.3b-c (target legality and Aura attachment
// on resolution), 611.3a-b (the static condition is continuously evaluated
// while the Aura is on the battlefield), and 613.4c (P/T modifiers apply in
// layer 7c). Clutch of Undeath pays {3}{B}{B}, gives an enchanted Zombie +3/+3,
// and gives any other enchanted creature -3/-3.
func TestClutchOfUndeathAppliesItsCreatureTypeBranch(t *testing.T) {
	runConditionalCreatureTypeAuraScenario(t, "5a68c925-db79-44f2-a5c1-5a607298f6cf", "Clutch of Undeath",
		types.Zombie, 3, 3, -3, -3, mana.B, 2, 3, false)
}

// Source review: pinned Oracle corpus SHA-256
// 6da9ced0e19bd384771ab8f14051cc45a8dc90302082b875fa6e039d2399a1b4,
// Gift of Fangs Oracle ID 901f0a8f-7462-4970-8d21-265c8c0188e6, printing
// revision a864375f-99c3-4c68-9440-bc25ff6d0dc0: {B}; “Enchant creature /
// Enchanted creature gets +2/+2 as long as it's a Vampire. Otherwise, it gets
// -2/-2.” Rulings URI
// https://api.scryfall.com/cards/a864375f-99c3-4c68-9440-bc25ff6d0dc0/rulings
// returned an empty list (data: []) on 2026-12-16. Official Comprehensive Rules
// edition 2026-11-06, https://media.wizards.com/2026/downloads/MagicCompRules%2020261106.txt,
// read 205.3m (Vampire is a creature type), 303.4a-b and 702.5a (Enchant
// defines Aura targets and attachments), 601.2c and 601.2f-h (target selection,
// total cost determination and payment), 608.3b-c (target legality and Aura
// attachment on resolution), 611.3a-b (the static condition is continuously
// evaluated while the Aura is on the battlefield), and 613.4c (P/T modifiers
// apply in layer 7c). Gift of Fangs pays {B}, gives an enchanted Vampire +2/+2,
// and gives any other enchanted creature -2/-2.
func TestGiftOfFangsAppliesItsCreatureTypeBranch(t *testing.T) {
	runConditionalCreatureTypeAuraScenario(t, "901f0a8f-7462-4970-8d21-265c8c0188e6", "Gift of Fangs",
		types.Vampire, 2, 2, -2, -2, mana.B, 1, 0, false)
}

func runConditionalCreatureTypeAuraScenario(
	t *testing.T,
	oracleID, name string,
	subtype types.Sub,
	positivePower, positiveToughness, negativePower, negativeToughness int,
	coloredMana mana.Color,
	coloredCost, genericCost int,
	castWithFlash bool,
) {
	t.Helper()
	def, err := cards.NewDefaultRegistry().LookupOracleID(oracleID)
	if err != nil {
		t.Fatalf("default registry lookup for %s: %v", name, err)
	}
	if def.Name != name {
		t.Fatalf("Oracle ID lookup returned %q, want %q", def.Name, name)
	}

	g := game.NewGame([game.NumPlayers]game.PlayerConfig{})
	engine := NewEngine(nil)
	matching := addCombatPermanent(g, game.Player2, conditionalAuraTestCreature(name+" matching creature", subtype))
	other := addCombatPermanent(g, game.Player2, conditionalAuraTestCreature(name+" other creature", types.Human))
	auraIDs := []id.ID{
		addCardToHand(g, game.Player1, def),
		addCardToHand(g, game.Player1, def),
	}
	g.Players[game.Player1].ManaPool.Add(coloredMana, (coloredCost+genericCost)*len(auraIDs))

	targets := []*game.Permanent{matching, other}
	for i, target := range targets {
		if castWithFlash {
			g.Turn.ActivePlayer = game.Player2
			g.Turn.Phase = game.PhasePrecombatMain
			g.Turn.Step = game.StepNone
			g.Turn.PriorityPlayer = game.Player1
		} else {
			setMainPhasePriority(g, game.Player1)
		}
		if !engine.applyAction(g, game.Player1, action.CastSpell(
			auraIDs[i], []game.Target{game.PermanentTarget(target.ObjectID)}, 0, nil,
		)) {
			t.Fatalf("%s could not be cast targeting creature %v", name, target.ObjectID)
		}
		costPerCast := coloredCost + genericCost
		if got, want := g.Players[game.Player1].ManaPool.Total(), costPerCast*(len(auraIDs)-i-1); got != want {
			t.Fatalf("%s left %d mana after cast, want %d", name, got, want)
		}
		if got, want := g.Players[game.Player1].ManaPool.Spent(), costPerCast*(i+1); got != want {
			t.Fatalf("%s spent %d mana after cast, want %d", name, got, want)
		}
		engine.resolveTopOfStack(g, &TurnLog{})

		aura, ok := findPermanentByCardID(g, auraIDs[i])
		if !ok || !aura.AttachedTo.Exists || aura.AttachedTo.Val != target.ObjectID {
			t.Fatalf("%s did not resolve attached to its selected creature: %+v", name, aura)
		}
		powerDelta, toughnessDelta := positivePower, positiveToughness
		if i == 1 {
			powerDelta, toughnessDelta = negativePower, negativeToughness
		}
		if got, want := effectivePower(g, target), 5+powerDelta; got != want {
			t.Fatalf("%s gives creature %v power %d, want %d", name, target.ObjectID, got, want)
		}
		if got, ok := effectiveToughness(g, target); !ok || got != 5+toughnessDelta {
			t.Fatalf("%s gives creature %v toughness %d (exists %v), want %d", name, target.ObjectID, got, ok, 5+toughnessDelta)
		}
	}
}

func conditionalAuraTestCreature(name string, subtype types.Sub) *game.CardDef {
	return &game.CardDef{CardFace: game.CardFace{
		Name:      name,
		Types:     []types.Card{types.Creature},
		Subtypes:  []types.Sub{subtype},
		Power:     opt.Val(game.PT{Value: 5}),
		Toughness: opt.Val(game.PT{Value: 5}),
	}}
}
