package rules

import (
	"testing"

	"github.com/natefinch/council4/mtg/cards"
	"github.com/natefinch/council4/mtg/game"
	"github.com/natefinch/council4/mtg/game/action"
	"github.com/natefinch/council4/mtg/game/cost"
	"github.com/natefinch/council4/mtg/game/mana"
	"github.com/natefinch/council4/mtg/game/types"
	"github.com/natefinch/council4/mtg/game/zone"
)

const stupefyingTouchTestOracleID = "566eafea-c8c2-43d6-b491-f20de276cdb6"

// Source review: pinned Oracle corpus SHA-256
// 6da9ced0e19bd384771ab8f14051cc45a8dc90302082b875fa6e039d2399a1b4;
// Stupefying Touch Oracle ID 566eafea-c8c2-43d6-b491-f20de276cdb6, printing
// 6355ae63-3072-4c6f-bf46-ee6e9c4fedba. Its exact pinned text is {1}{U},
// “Enchant creature / When this Aura enters, draw a card. / Enchanted
// creature's activated abilities can't be activated.” Scryfall rulings at
// https://api.scryfall.com/cards/6355ae63-3072-4c6f-bf46-ee6e9c4fedba/rulings
// fetched 2026-12-26 returned two WotC rulings dated 2016-06-08: activated
// abilities contain a colon; unlike many similar abilities, this ability also
// stops mana abilities.
// Official Wizards Comprehensive Rules, effective 2026-11-06, verified from
// https://magic.wizards.com/en/rules and read at
// https://media.wizards.com/2026/downloads/MagicCompRules%2020261106.txt:
// 113.3b and 602.2a-b (activated abilities and their activation); 605.1a and
// 605.3a-b (mana abilities are activated abilities and resolve immediately);
// 303.4a-b, 601.2c and 702.5a-b (Enchant sets Aura target legality); 603.2a
// (an activation prohibition does not suppress the entry trigger); 604.1-.2
// and 611.3a (a static ability continuously applies to the currently enchanted
// creature); 121.1-.2 (draw one card at a time).
func TestStupefyingTouchOracleBehavior(t *testing.T) {
	t.Run("Stupefying Touch", func(t *testing.T) {
		def, err := cards.NewDefaultRegistry().LookupOracleID(stupefyingTouchTestOracleID)
		if err != nil {
			t.Fatalf("default-registry lookup for Stupefying Touch: %v", err)
		}
		if def.Name != "Stupefying Touch" {
			t.Fatalf("Oracle ID lookup returned %q, want Stupefying Touch", def.Name)
		}

		g := game.NewGame([game.NumPlayers]game.PlayerConfig{})
		engine := NewEngine(nil)
		targetDef := &game.CardDef{CardFace: game.CardFace{
			Name:  "Creature with activated abilities",
			Types: []types.Card{types.Creature},
			ActivatedAbilities: []game.ActivatedAbility{{
				Text:            "{T}: This creature gets +1/+0 until end of turn.",
				AdditionalCosts: cost.Tap,
				ZoneOfFunction:  zone.Battlefield,
				Content: game.Mode{Sequence: []game.Instruction{{
					Primitive: game.ModifyPT{
						Object:     game.SourcePermanentReference(),
						PowerDelta: game.Fixed(1),
						Duration:   game.DurationUntilEndOfTurn,
					},
				}}}.Ability(),
			}},
			ManaAbilities: []game.ManaAbility{game.TapManaAbility(mana.G)},
		}}
		target := addCombatPermanent(g, game.Player2, targetDef)
		drawn := addCardToLibrary(g, game.Player1, &game.CardDef{CardFace: game.CardFace{Name: "Drawn card"}})
		auraID := addCardToHand(g, game.Player1, def)

		setMainPhasePriority(g, game.Player2)
		activated := action.ActivateAbility(target.ObjectID, 0, nil, 0)
		if !containsAction(engine.legalActions(g, game.Player2), activated) {
			t.Fatal("the creature's non-mana activated ability was not legal before Stupefying Touch")
		}
		if !canActivateManaAbility(g, game.Player2, target, &targetDef.ManaAbilities[0], 0) {
			t.Fatal("the creature's mana ability was not legal before Stupefying Touch")
		}

		setMainPhasePriority(g, game.Player1)
		g.Players[game.Player1].ManaPool.Add(mana.C, 1)
		g.Players[game.Player1].ManaPool.Add(mana.U, 1)
		cast := action.CastSpell(auraID, []game.Target{game.PermanentTarget(target.ObjectID)}, 0, nil)
		if !containsAction(engine.legalActions(g, game.Player1), cast) || !engine.applyAction(g, game.Player1, cast) {
			t.Fatal("Stupefying Touch could not be cast for {1}{U} targeting the creature")
		}
		if got := g.Players[game.Player1].ManaPool.Total(); got != 0 {
			t.Fatalf("mana remaining after casting Stupefying Touch = %d, want 0", got)
		}

		engine.resolveTopOfStack(g, &TurnLog{})
		aura, ok := findPermanentByCardID(g, auraID)
		if !ok || !aura.AttachedTo.Exists || aura.AttachedTo.Val != target.ObjectID {
			t.Fatal("Stupefying Touch did not enter attached to its targeted creature")
		}
		if !engine.putTriggeredAbilitiesOnStack(g) {
			t.Fatal("Stupefying Touch's entry trigger was not put on the stack")
		}
		engine.resolveTopOfStack(g, &TurnLog{})
		if g.Players[game.Player1].Hand.Size() != 1 || !g.Players[game.Player1].Hand.Contains(drawn) {
			t.Fatal("Stupefying Touch's entry trigger did not draw the top library card")
		}

		setMainPhasePriority(g, game.Player2)
		if containsAction(engine.legalActions(g, game.Player2), activated) {
			t.Fatal("Stupefying Touch left the enchanted creature's activated ability available")
		}
		if canActivateManaAbility(g, game.Player2, target, &targetDef.ManaAbilities[0], 0) {
			t.Fatal("Stupefying Touch did not prohibit the enchanted creature's mana ability")
		}
	})
}
