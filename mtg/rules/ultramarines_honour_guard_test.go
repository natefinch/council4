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

// Source review: Pinned Oracle print 8e1915c3-6dda-49fd-be5e-9d4713f00cfd
// for Ultramarines Honour Guard (Oracle 74cd099c-8476-4f75-bc1a-8b166f696163),
// from corpus 6da9ced0e19bd384771ab8f14051cc45a8dc90302082b875fa6e039d2399a1b4.
// Retrieved on 2026-12-18: 4 Scryfall rulings from
// https://api.scryfall.com/cards/8e1915c3-6dda-49fd-be5e-9d4713f00cfd/rulings:
// each Squad payment yields a copy; countered spells and permanents without Squad
// don't trigger, and the copies aren't cast. Oracle text: “Squad {2} (As an
// additional cost to cast this spell, you may pay {2} any number of times.
// When this creature enters, create that many tokens that are copies of it.)
// Other creatures you control get +1/+1.” Read the
// official Magic Comprehensive Rules effective 2026-11-06 at
// https://media.wizards.com/2026/downloads/MagicCompRules%2020261106.txt,
// §§ 601.2b/f-h, 603.1-3, 702.157a-b, 109.5, 111.1-3, 613.4c, and 707.2.
// Squad payments are made while casting; entry creates copy tokens, while the
// static bonus applies in layer 7c to other creatures controlled by its source.
func TestAuthoredUltramarinesHonourGuardScenario(t *testing.T) {
	registry := cards.NewDefaultRegistry()
	def, err := registry.LookupOracleID("74cd099c-8476-4f75-bc1a-8b166f696163")
	if err != nil {
		t.Fatal(err)
	}
	g := game.NewGame([game.NumPlayers]game.PlayerConfig{})
	engine := NewEngineWithPrograms(nil, registry.Programs())

	ally := addCombatPermanent(g, game.Player1, &game.CardDef{CardFace: game.CardFace{
		Name: "Friendly creature", Types: []types.Card{types.Creature},
		Power: opt.Val(game.PT{Value: 1}), Toughness: opt.Val(game.PT{Value: 1}),
	}})
	opponent := addCombatPermanent(g, game.Player2, &game.CardDef{CardFace: game.CardFace{
		Name: "Opponent creature", Types: []types.Card{types.Creature},
		Power: opt.Val(game.PT{Value: 1}), Toughness: opt.Val(game.PT{Value: 1}),
	}})

	cardID := addCardToHand(g, game.Player1, def)
	setMainPhasePriority(g, game.Player1)
	g.Players[game.Player1].ManaPool.Add(mana.C, 5)
	g.Players[game.Player1].ManaPool.Add(mana.W, 1)
	cast := action.AnnounceSpell(action.CastSpellAction{
		CardID: cardID, SourceZone: zone.Hand, SquadCounts: []int{1},
	})
	if !containsAction(engine.legalCastActions(g, game.Player1), cast) ||
		!engine.applyAction(g, game.Player1, cast) {
		t.Fatal("could not cast Ultramarines Honour Guard and pay Squad {2} once")
	}
	if got := g.Players[game.Player1].ManaPool.Total(); got != 0 {
		t.Fatalf("cast left %d mana, want the {3}{W} spell and {2} Squad cost paid", got)
	}
	engine.resolveTopOfStack(g, &TurnLog{})
	if !engine.putTriggeredAbilitiesOnStack(g) || g.Stack.Size() != 1 {
		t.Fatal("paying Squad once did not trigger its entry copy")
	}
	engine.resolveTopOfStack(g, &TurnLog{})

	source := permanentForCard(g, cardID)
	var squadCopy *game.Permanent
	for _, permanent := range g.Battlefield {
		if permanent.Token && effectivePermanentValues(g, permanent).name == "Ultramarines Honour Guard" {
			squadCopy = permanent
		}
	}
	if source == nil || squadCopy == nil {
		t.Fatal("Squad did not leave the original and its copy on the battlefield")
	}
	for _, permanent := range []*game.Permanent{source, squadCopy} {
		values := effectivePermanentValues(g, permanent)
		if values.power != 3 || values.toughness != 3 {
			t.Fatalf("Honour Guard copy/source is %d/%d, want 3/3 from the other copy", values.power, values.toughness)
		}
	}
	if values := effectivePermanentValues(g, ally); values.power != 3 || values.toughness != 3 {
		t.Fatalf("other friendly creature is %d/%d, want 3/3", values.power, values.toughness)
	}
	if values := effectivePermanentValues(g, opponent); values.power != 1 || values.toughness != 1 {
		t.Fatalf("opponent creature is %d/%d, want unchanged 1/1", values.power, values.toughness)
	}
}
