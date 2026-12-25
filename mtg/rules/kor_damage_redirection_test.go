package rules

import (
	"testing"

	"github.com/natefinch/council4/mtg/cards"
	"github.com/natefinch/council4/mtg/game"
	"github.com/natefinch/council4/mtg/game/action"
	"github.com/natefinch/council4/mtg/game/mana"
	"github.com/natefinch/council4/mtg/game/types"
	"github.com/natefinch/council4/opt"
)

// Source review: pinned Oracle corpus SHA-256
// 6da9ced0e19bd384771ab8f14051cc45a8dc90302082b875fa6e039d2399a1b4;
// Kor Dirge, printing revision e55cf5e9-b343-4307-a379-925d94a8a003. The
// Scryfall record retrieved 2026-12-24 at
// https://api.scryfall.com/cards/e55cf5e9-b343-4307-a379-925d94a8a003 matched
// the pinned name, {2}{B} cost, instant type, and Oracle text:
// "All damage that would be dealt this turn to target creature you control by
// a source of your choice is dealt to another target creature instead." Its rulings URI
// https://api.scryfall.com/cards/e55cf5e9-b343-4307-a379-925d94a8a003/rulings
// returned three WotC rulings dated 2021-03-19: "You choose the two target
// creatures as you cast Kor Dirge, but you choose the source as it resolves";
// "The damage dealt to the second target creature is dealt by the original
// source of damage, not by Kor Dirge"; and if the second target is no longer on
// the battlefield, or is no longer a creature or planeswalker, when damage is
// dealt, the damage is not redirected away from its original recipient.
// The complete retrieved JSON records are retained under
// .cardwork/sources/kor-dirge-{oracle,rulings}.json.
// Read the official Wizards Comprehensive Rules effective September 25, 2026
// (matching testdata/card-preservation/corpus.json rules_edition) from
// https://media.wizards.com/2026/downloads/MagicCompRules%2020260925.docx
// (retrieved 2026-12-24; SHA-256
// 201037368d45407f271733a0575b756b3a868ce5e8024cf24aa1f30d48ecb960).
// Read 115.1a, 601.2c, 608.2b, 609.7a-b, 611.2a, 614.9, and 514.2. These
// require choosing both targets while casting ("another" makes the second
// distinct), rechecking target legality on resolution, choosing the source
// when the effect is created, redirecting damage without changing its source,
// retaining the effect for its stated duration, and ending this-turn effects
// in cleanup.
func TestKorDirgeRedirectsChosenSourceDamage(t *testing.T) {
	t.Run("Kor Dirge", func(t *testing.T) {
		korDamageRedirectionScenario(t, "44ae1c25-8622-4a58-92e0-12d76f084718", "Kor Dirge", mana.B)
	})
}

// Source review: pinned Oracle corpus SHA-256
// 6da9ced0e19bd384771ab8f14051cc45a8dc90302082b875fa6e039d2399a1b4;
// Kor Chant, printing revision 27e20ee1-ab61-463b-b516-0a883d9c7c39. The
// Scryfall record retrieved 2026-12-24 at
// https://api.scryfall.com/cards/27e20ee1-ab61-463b-b516-0a883d9c7c39 matched
// the pinned name, {2}{W} cost, instant type, and Oracle text:
// "All damage that would be dealt this turn to target creature you control by
// a source of your choice is dealt to another target creature instead." Its rulings URI
// https://api.scryfall.com/cards/27e20ee1-ab61-463b-b516-0a883d9c7c39/rulings
// returned three WotC rulings dated 2021-03-19: "You choose the two target
// creatures as you cast Kor Chant, but you choose the source as it resolves";
// "The damage dealt to the second target creature is dealt by the original
// source of damage, not by Kor Chant"; and if the second target is no longer on
// the battlefield, or is no longer a creature or planeswalker, when damage is
// dealt, the damage is not redirected away from its original recipient.
// The complete retrieved JSON records are retained under
// .cardwork/sources/kor-chant-{oracle,rulings}.json.
// Read the official Wizards Comprehensive Rules effective September 25, 2026
// (matching testdata/card-preservation/corpus.json rules_edition) from
// https://media.wizards.com/2026/downloads/MagicCompRules%2020260925.docx
// (retrieved 2026-12-24; SHA-256
// 201037368d45407f271733a0575b756b3a868ce5e8024cf24aa1f30d48ecb960).
// Read 115.1a, 601.2c, 608.2b, 609.7a-b, 611.2a, 614.9, and 514.2. These
// require choosing both targets while casting ("another" makes the second
// distinct), rechecking target legality on resolution, choosing the source
// when the effect is created, redirecting damage without changing its source,
// retaining the effect for its stated duration, and ending this-turn effects
// in cleanup.
func TestKorChantRedirectsChosenSourceDamage(t *testing.T) {
	t.Run("Kor Chant", func(t *testing.T) {
		korDamageRedirectionScenario(t, "5b3f6817-5d7a-4d83-ad1d-df75b4e1970b", "Kor Chant", mana.W)
	})
}

func korDamageRedirectionScenario(t *testing.T, oracleID, name string, color mana.Color) {
	t.Helper()

	registry := cards.NewDefaultRegistry()
	def, err := registry.LookupOracleID(oracleID)
	if err != nil {
		t.Fatal(err)
	}
	if def.Name != name {
		t.Fatalf("Oracle ID lookup returned %q, want %q", def.Name, name)
	}

	g := game.NewGame([game.NumPlayers]game.PlayerConfig{})
	engine := NewEngine(nil)
	protected := addCombatPermanent(g, game.Player2, &game.CardDef{CardFace: game.CardFace{
		Name: "Protected creature", Types: []types.Card{types.Creature},
		Power: opt.Val(game.PT{Value: 2}), Toughness: opt.Val(game.PT{Value: 2}),
	}})
	destination := addCombatPermanent(g, game.Player1, &game.CardDef{CardFace: game.CardFace{
		Name: "Destination creature", Types: []types.Card{types.Creature},
		Power: opt.Val(game.PT{Value: 4}), Toughness: opt.Val(game.PT{Value: 4}),
	}})
	bolt := boltOnStack(g, game.Player1, game.PermanentTarget(protected.ObjectID))
	spell := addCardToHand(g, game.Player2, def)

	setMainPhasePriority(g, game.Player2)
	g.Players[game.Player2].ManaPool.Add(mana.C, 2)
	g.Players[game.Player2].ManaPool.Add(color, 1)
	targets := []game.Target{
		game.PermanentTarget(protected.ObjectID),
		game.PermanentTarget(destination.ObjectID),
	}
	if !engine.applyAction(g, game.Player2, action.CastSpell(spell, targets, 0, nil)) {
		t.Fatalf("%s did not cast targeting the controlled creature and a distinct creature", name)
	}
	if got := g.Players[game.Player2].ManaPool.Total(); got != 0 {
		t.Fatalf("%s left %d mana after paying its {2} and colored cost", name, got)
	}

	agents := [game.NumPlayers]PlayerAgent{
		game.Player2: sourceChoiceAgent(t, bolt, nil),
	}
	resolveStackWithTriggers(engine, g, agents)
	if protected.MarkedDamage != 0 || destination.MarkedDamage != 3 {
		t.Fatalf("after %s and Lightning Bolt: protected/destination damage = %d/%d, want 0/3",
			name, protected.MarkedDamage, destination.MarkedDamage)
	}
}
