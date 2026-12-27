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

const detainmentSpellTestOracleID = "b46526af-6b88-42c4-b317-4b499f151ff0"

// Source review: pinned Oracle corpus SHA-256
// 6da9ced0e19bd384771ab8f14051cc45a8dc90302082b875fa6e039d2399a1b4;
// Detainment Spell Oracle ID b46526af-6b88-42c4-b317-4b499f151ff0, printing
// c467446b-0168-4c7d-9ab6-57ad8b664877. Its exact pinned text is {W},
// “Enchant creature / Enchanted creature's activated abilities can't be
// activated. / {1}{W}: Attach this Aura to target creature.” Scryfall rulings
// at https://api.scryfall.com/cards/c467446b-0168-4c7d-9ab6-57ad8b664877/rulings
// fetched 2026-12-26 returned three WotC rulings dated 2006-09-25: the Aura
// prohibits the enchanted creature's mana abilities; morph is not an
// activated ability; moving the Aura in response to an already-activated
// ability does not affect that ability.
// Official Wizards Comprehensive Rules, effective 2026-11-06, verified from
// https://magic.wizards.com/en/rules and read at
// https://media.wizards.com/2026/downloads/MagicCompRules%2020261106.txt:
// 113.3b and 602.2a-b (activated ability costs, targets and stack); 605.1a and
// 605.3a-b (mana abilities are activated abilities and resolve immediately);
// 303.4a-b, 601.2c and 702.5a-b (Enchant restricts Aura targets); 604.1-.2,
// 611.3a and 701.3a-b (the static prohibition tracks the enchanted creature as
// the Aura moves, and attaching it changes its attachment); 608.2b-c (target
// legality and resolving instructions).
func TestDetainmentSpellOracleBehavior(t *testing.T) {
	t.Run("Detainment Spell", func(t *testing.T) {
		def, err := cards.NewDefaultRegistry().LookupOracleID(detainmentSpellTestOracleID)
		if err != nil {
			t.Fatalf("default-registry lookup for Detainment Spell: %v", err)
		}
		if def.Name != "Detainment Spell" {
			t.Fatalf("Oracle ID lookup returned %q, want Detainment Spell", def.Name)
		}

		g := game.NewGame([game.NumPlayers]game.PlayerConfig{})
		engine := NewEngine(nil)
		creatureDef := func(name string) *game.CardDef {
			return &game.CardDef{CardFace: game.CardFace{
				Name:  name,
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
			}}
		}
		first := addCombatPermanent(g, game.Player2, creatureDef("Initially enchanted creature"))
		second := addCombatPermanent(g, game.Player3, creatureDef("Newly enchanted creature"))
		auraID := addCardToHand(g, game.Player1, def)

		setMainPhasePriority(g, game.Player2)
		firstAbility := action.ActivateAbility(first.ObjectID, 0, nil, 0)
		if !containsAction(engine.legalActions(g, game.Player2), firstAbility) {
			t.Fatal("the first creature's activated ability was not legal before Detainment Spell")
		}
		setMainPhasePriority(g, game.Player1)
		cast := action.CastSpell(auraID, []game.Target{game.PermanentTarget(first.ObjectID)}, 0, nil)
		g.Players[game.Player1].ManaPool.Add(mana.W, 1)
		if !containsAction(engine.legalActions(g, game.Player1), cast) || !engine.applyAction(g, game.Player1, cast) {
			t.Fatal("Detainment Spell could not be cast for {W} targeting the first creature")
		}
		if got := g.Players[game.Player1].ManaPool.Total(); got != 0 {
			t.Fatalf("mana remaining after casting Detainment Spell = %d, want 0", got)
		}
		engine.resolveTopOfStack(g, &TurnLog{})
		aura, ok := findPermanentByCardID(g, auraID)
		if !ok || !aura.AttachedTo.Exists || aura.AttachedTo.Val != first.ObjectID {
			t.Fatal("Detainment Spell did not enter attached to its targeted creature")
		}
		setMainPhasePriority(g, game.Player2)
		if containsAction(engine.legalActions(g, game.Player2), firstAbility) {
			t.Fatal("the initially enchanted creature's activated ability was available")
		}

		setMainPhasePriority(g, game.Player1)
		g.Players[game.Player1].ManaPool.Add(mana.C, 1)
		g.Players[game.Player1].ManaPool.Add(mana.W, 1)
		reattach := action.ActivateAbility(
			aura.ObjectID,
			0,
			[]game.Target{game.PermanentTarget(second.ObjectID)},
			0,
		)
		if !containsAction(engine.legalActions(g, game.Player1), reattach) || !engine.applyAction(g, game.Player1, reattach) {
			t.Fatal("Detainment Spell could not pay {1}{W} and target the second creature with its attach ability")
		}
		if got := g.Players[game.Player1].ManaPool.Total(); got != 0 {
			t.Fatalf("mana remaining after activating Detainment Spell = %d, want 0", got)
		}
		engine.resolveTopOfStack(g, &TurnLog{})
		if !aura.AttachedTo.Exists || aura.AttachedTo.Val != second.ObjectID {
			t.Fatal("Detainment Spell's activated ability did not attach it to the targeted second creature")
		}

		setMainPhasePriority(g, game.Player2)
		if !containsAction(engine.legalActions(g, game.Player2), firstAbility) {
			t.Fatal("the first creature's activated ability remained prohibited after Detainment Spell moved")
		}
		setMainPhasePriority(g, game.Player3)
		if containsAction(engine.legalActions(g, game.Player3), action.ActivateAbility(second.ObjectID, 0, nil, 0)) {
			t.Fatal("Detainment Spell did not prohibit the newly enchanted creature's activated ability")
		}
	})
}
