package rules

import (
	"testing"

	"github.com/natefinch/council4/mtg/cards"
	"github.com/natefinch/council4/mtg/game"
	"github.com/natefinch/council4/mtg/game/action"
	"github.com/natefinch/council4/mtg/game/mana"
	"github.com/natefinch/council4/mtg/game/types"
	"github.com/natefinch/council4/mtg/game/zone"
	"github.com/natefinch/council4/opt"
)

// Source review: Pinned Oracle print d1ac1534-ce78-467d-abf4-67a2e11cfac5
// for Galadhrim Brigade (Oracle da4bf807-93f3-41b7-8bfd-aa63a551754e), from
// corpus 6da9ced0e19bd384771ab8f14051cc45a8dc90302082b875fa6e039d2399a1b4.
// Retrieved on 2026-12-18: 4 Scryfall rulings from
// https://api.scryfall.com/cards/d1ac1534-ce78-467d-abf4-67a2e11cfac5/rulings:
// each Squad payment yields one copy, multiple copies enter simultaneously,
// countered spells or permanents without Squad don't trigger, and copies aren't
// cast. Oracle text: “Squad {1}{G} (As an additional cost to cast this spell,
// you may pay {1}{G} any number of times. When this creature enters, create
// that many tokens that are copies of it.) Other Elves you control get +1/+1.”
// Read the official Magic Comprehensive Rules
// effective 2026-11-06 at
// https://media.wizards.com/2026/downloads/MagicCompRules%2020261106.txt,
// §§ 601.2b/f-h, 603.1-3, 702.157a-b, 109.5, 111.1-3, 613.4c, and 707.2.
// Squad is paid while casting and creates copies on entry; the layer-7c bonus
// affects other controlled Elves, not the source itself or other creature types.
func TestAuthoredGaladhrimBrigadeScenario(t *testing.T) {
	registry := cards.NewDefaultRegistry()
	def, err := registry.LookupOracleID("da4bf807-93f3-41b7-8bfd-aa63a551754e")
	if err != nil {
		t.Fatal(err)
	}
	g := game.NewGame([game.NumPlayers]game.PlayerConfig{})
	engine := NewEngineWithPrograms(nil, registry.Programs())

	elf := addCombatPermanent(g, game.Player1, &game.CardDef{CardFace: game.CardFace{
		Name: "Friendly Elf", Types: []types.Card{types.Creature}, Subtypes: []types.Sub{types.Elf},
		Power: opt.Val(game.PT{Value: 1}), Toughness: opt.Val(game.PT{Value: 1}),
	}})
	nonElf := addCombatPermanent(g, game.Player1, &game.CardDef{CardFace: game.CardFace{
		Name: "Friendly Human", Types: []types.Card{types.Creature}, Subtypes: []types.Sub{types.Human},
		Power: opt.Val(game.PT{Value: 1}), Toughness: opt.Val(game.PT{Value: 1}),
	}})

	cardID := addCardToHand(g, game.Player1, def)
	setMainPhasePriority(g, game.Player1)
	g.Players[game.Player1].ManaPool.Add(mana.C, 3)
	g.Players[game.Player1].ManaPool.Add(mana.G, 2)
	cast := action.AnnounceSpell(action.CastSpellAction{
		CardID: cardID, SourceZone: zone.Hand, SquadCounts: []int{1},
	})
	if !containsAction(engine.legalCastActions(g, game.Player1), cast) ||
		!engine.applyAction(g, game.Player1, cast) {
		t.Fatal("could not cast Galadhrim Brigade and pay Squad {1}{G} once")
	}
	if got := g.Players[game.Player1].ManaPool.Total(); got != 0 {
		t.Fatalf("cast left %d mana, want the {2}{G} spell and {1}{G} Squad cost paid", got)
	}
	engine.resolveTopOfStack(g, &TurnLog{})
	if !engine.putTriggeredAbilitiesOnStack(g) || g.Stack.Size() != 1 {
		t.Fatal("paying Squad once did not trigger its entry copy")
	}
	engine.resolveTopOfStack(g, &TurnLog{})

	source := permanentForCard(g, cardID)
	var squadCopy *game.Permanent
	for _, permanent := range g.Battlefield {
		if permanent.Token && effectivePermanentValues(g, permanent).name == "Galadhrim Brigade" {
			squadCopy = permanent
		}
	}
	if source == nil || squadCopy == nil {
		t.Fatal("Squad did not leave the original and its copy on the battlefield")
	}
	for _, permanent := range []*game.Permanent{source, squadCopy} {
		values := effectivePermanentValues(g, permanent)
		if values.power != 3 || values.toughness != 3 {
			t.Fatalf("Brigade source/copy is %d/%d, want 3/3 from the other copy", values.power, values.toughness)
		}
	}
	if values := effectivePermanentValues(g, elf); values.power != 3 || values.toughness != 3 {
		t.Fatalf("other Elf is %d/%d, want 3/3", values.power, values.toughness)
	}
	if values := effectivePermanentValues(g, nonElf); values.power != 1 || values.toughness != 1 {
		t.Fatalf("non-Elf creature is %d/%d, want unchanged 1/1", values.power, values.toughness)
	}
}
