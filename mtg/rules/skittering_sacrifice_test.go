package rules

import (
	"testing"

	"github.com/natefinch/council4/mtg/cards"
	"github.com/natefinch/council4/mtg/game"
	"github.com/natefinch/council4/mtg/game/action"
	"github.com/natefinch/council4/mtg/game/color"
	"github.com/natefinch/council4/mtg/game/cost"
	"github.com/natefinch/council4/mtg/game/mana"
	"github.com/natefinch/council4/mtg/game/types"
	"github.com/natefinch/council4/opt"
)

// Source review: pinned Oracle corpus SHA-256 6da9ced0e19bd384771ab8f14051cc45a8dc90302082b875fa6e039d2399a1b4;
// Skittering Horror Oracle ID 4344abeb-47ab-4638-b50f-dd502f14c1af,
// printing 80cd2771-9681-4b4a-8c2c-a2ffd7361c35, {2}{B} 4/3. Current
// Scryfall printing text, “When you cast a creature spell, sacrifice this
// creature,” matched the pinned face. Its rulings URI
// https://api.scryfall.com/cards/80cd2771-9681-4b4a-8c2c-a2ffd7361c35/rulings
// was retrieved 2026-12-24 and returned one WotC ruling (2004-10-04): the
// trigger occurs on announcement and resolves before the creature enters.
// Official WotC Comprehensive Rules, effective 2026-09-25, verified copy
// https://media.wizards.com/2026/downloads/MagicCompRules%2020260925.docx;
// read 601.2i, 603.1–603.3, 113.7a, and 701.21a: casting completion triggers
// the ability, which is stacked above its spell; its source sacrifice moves a
// controlled permanent directly to its owner's graveyard.
func TestSkitteringHorrorSacrificesWhenControllerCastsCreatureSpell(t *testing.T) {
	runSkitteringSacrificeScenario(t, "Skittering Horror", "4344abeb-47ab-4638-b50f-dd502f14c1af", 3, false)
}

// Source review: pinned Oracle corpus SHA-256 6da9ced0e19bd384771ab8f14051cc45a8dc90302082b875fa6e039d2399a1b4;
// Skittering Monstrosity Oracle ID c6cd6934-b661-455a-8de5-ceb920664bbe,
// printing fb6f872f-adfa-4d29-87df-9d39fb06b5be, {3}{B}{B} 5/5. Current
// Scryfall printing text, “When you cast a creature spell, sacrifice this
// creature,” matched the pinned face. Its rulings URI
// https://api.scryfall.com/cards/fb6f872f-adfa-4d29-87df-9d39fb06b5be/rulings
// was retrieved 2026-12-24 and returned one WotC ruling (2021-03-19): the
// cast trigger resolves before its spell, even if that spell is countered.
// Official WotC Comprehensive Rules, effective 2026-09-25, verified copy
// https://media.wizards.com/2026/downloads/MagicCompRules%2020260925.docx;
// read 601.2i, 603.1–603.3, 113.7a, and 701.21a: casting completion triggers
// the ability, which is stacked above its spell; its source sacrifice moves a
// controlled permanent directly to its owner's graveyard.
func TestSkitteringMonstrositySacrificesWhenControllerCastsCreatureSpell(t *testing.T) {
	runSkitteringSacrificeScenario(t, "Skittering Monstrosity", "c6cd6934-b661-455a-8de5-ceb920664bbe", 5, false)
}

// Source review: pinned Oracle corpus SHA-256 6da9ced0e19bd384771ab8f14051cc45a8dc90302082b875fa6e039d2399a1b4;
// Skittering Skirge Oracle ID fae1d5d9-a50e-423e-8692-3e41f39df081,
// printing 93aba9d5-5f96-4aba-8248-74398b8bfe9d, {B}{B} 3/2 flying. Current
// Scryfall printing text, “Flying. When you cast a creature spell, sacrifice
// this creature,” matched the pinned face. Its rulings URI
// https://api.scryfall.com/cards/93aba9d5-5f96-4aba-8248-74398b8bfe9d/rulings
// was retrieved 2026-12-24 and returned two WotC rulings: creature spells have
// the Creature type even if they have other types (2008-04-01), and this
// trigger is put on the stack before responses (2004-10-04). Official WotC
// Comprehensive Rules, effective 2026-09-25, verified copy
// https://media.wizards.com/2026/downloads/MagicCompRules%2020260925.docx;
// read 205.2a, 601.2i, 603.1–603.3, 113.7a, and 701.21a: creature type is a
// spell characteristic; the cast event triggers the ability above that spell,
// and sacrificing the source moves a controlled permanent to its owner's
// graveyard.
func TestSkitteringSkirgeFliesAndSacrificesWhenControllerCastsCreatureSpell(t *testing.T) {
	runSkitteringSacrificeScenario(t, "Skittering Skirge", "fae1d5d9-a50e-423e-8692-3e41f39df081", 2, true)
}

func runSkitteringSacrificeScenario(t *testing.T, name, oracleID string, blackMana int, flying bool) {
	t.Helper()

	registry := cards.NewDefaultRegistry()
	def, err := registry.LookupOracleID(oracleID)
	if err != nil || def == nil {
		t.Fatalf("default registry lookup for %s = %v, %v", oracleID, def, err)
	}
	if def.Name != name {
		t.Fatalf("default registry returned %q for %s, want %q", def.Name, oracleID, name)
	}
	engine := NewEngine(nil)
	g := game.NewGame([game.NumPlayers]game.PlayerConfig{})

	sourceID := addCardToHand(g, game.Player1, def)
	g.Players[game.Player1].ManaPool.Add(mana.B, blackMana)
	setMainPhasePriority(g, game.Player1)
	spentBefore := g.Players[game.Player1].ManaPool.Spent()
	if !engine.applyAction(g, game.Player1, action.CastSpell(sourceID, nil, 0, nil)) {
		t.Fatalf("casting %s for its printed black mana cost failed", def.Name)
	}
	if got := g.Players[game.Player1].ManaPool.Spent() - spentBefore; got != blackMana {
		t.Fatalf("mana spent to cast %s = %d, want %d", def.Name, got, blackMana)
	}
	engine.resolveTopOfStack(g, &TurnLog{})
	source := permanentForCard(g, sourceID)
	if source == nil {
		t.Fatalf("%s did not resolve onto the battlefield", def.Name)
	}
	if flying && !hasKeyword(g, source, game.Flying) {
		t.Fatal("Skittering Skirge did not have flying after entering")
	}

	creature := &game.CardDef{CardFace: game.CardFace{
		Name:      "Skittering test creature",
		ManaCost:  opt.Val(cost.Mana{cost.O(1)}),
		Types:     []types.Card{types.Creature},
		Colors:    []color.Color{color.Black},
		Power:     opt.Val(game.PT{Value: 1}),
		Toughness: opt.Val(game.PT{Value: 1}),
	}}
	creatureID := addCardToHand(g, game.Player1, creature)
	g.Players[game.Player1].ManaPool.Add(mana.C, 1)
	setMainPhasePriority(g, game.Player1)
	spentBefore = g.Players[game.Player1].ManaPool.Spent()
	if !engine.applyAction(g, game.Player1, action.CastSpell(creatureID, nil, 0, nil)) {
		t.Fatal("casting the creature spell for {1} failed")
	}
	if got := g.Players[game.Player1].ManaPool.Spent() - spentBefore; got != 1 {
		t.Fatalf("mana spent to cast creature spell = %d, want 1", got)
	}
	if !engine.putTriggeredAbilitiesOnStack(g) {
		t.Fatalf("%s did not trigger when its controller cast a creature spell", def.Name)
	}
	if got := g.Stack.Size(); got != 2 {
		t.Fatalf("stack size after the creature-cast trigger = %d, want trigger above creature spell", got)
	}

	engine.resolveTopOfStack(g, &TurnLog{})
	if !g.Players[game.Player1].Graveyard.Contains(sourceID) {
		t.Fatalf("%s did not sacrifice itself when the trigger resolved", def.Name)
	}
	spell, ok := g.Stack.Peek()
	if !ok || spell.Kind != game.StackSpell || spell.SourceID != creatureID {
		t.Fatal("the creature spell did not remain below the resolved sacrifice trigger")
	}

	engine.resolveTopOfStack(g, &TurnLog{})
	if permanentForCard(g, creatureID) == nil {
		t.Fatal("the creature spell did not resolve after the sacrifice trigger")
	}
}
