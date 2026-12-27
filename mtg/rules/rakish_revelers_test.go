package rules

import (
	"slices"
	"testing"

	"github.com/natefinch/council4/mtg/cards/authored"
	"github.com/natefinch/council4/mtg/game"
	"github.com/natefinch/council4/mtg/game/action"
	"github.com/natefinch/council4/mtg/game/color"
	"github.com/natefinch/council4/mtg/game/mana"
	"github.com/natefinch/council4/mtg/game/types"
	"github.com/natefinch/council4/mtg/game/zone"
)

// Source review: pinned Oracle corpus SHA-256
// 6da9ced0e19bd384771ab8f14051cc45a8dc90302082b875fa6e039d2399a1b4;
// Rakish Revelers Oracle ID 7db1402e-a434-45d2-9d21-9e0faeeaff10, printing
// 9c74197a-367c-40a4-9eb5-6943490bba09. The pinned face is {2}{R}{G}{W},
// Creature — Elf Druid Rogue, 5/3; its exact text is “When this creature
// enters, create a 1/1 green and white Citizen creature token. {2}, Exile this
// card from your hand: Target land gains '{T}: Add {R}, {G}, or {W}' until
// this card is cast from exile. You may cast this card for as long as it
// remains exiled.” The Scryfall printing record at
// https://api.scryfall.com/cards/9c74197a-367c-40a4-9eb5-6943490bba09 and
// rulings at https://api.scryfall.com/cards/9c74197a-367c-40a4-9eb5-6943490bba09/rulings
// were retrieved 2026-12-27; the full rulings response contains two WotC
// rulings, both dated 2022-04-29: the granted mana ability can pay for the
// exile cast, and moving the card from exile without casting it leaves the
// land's ability in place.
// Official Comprehensive Rules linked from https://magic.wizards.com/en/rules:
// https://media.wizards.com/2026/downloads/MagicCompRules%2020261106.txt,
// retrieved 2026-12-27, effective November 6, 2026. Read 111.1-3, 113.1a,
// 113.3b, 113.6b, 113.7a, 115.1c/2, 117.1b, 118.3, 400.7/400.7j,
// 601.2a/g-i, 601.3, 602.2, 602.2a-b, 603.2-3, 605.1a, 608.2b, 611.2a-c
// and 613.1f. These require an owned,
// defined 1/1 green-white Citizen token; activation from hand with priority,
// the {2} and exile costs, and a legal land target; an ability that resolves
// after its source moves; a layer-6 granted mana ability usable during cast
// payment; permission to cast from exile; and the grant ending when the exact
// card is cast from exile, but not when it merely leaves exile.
func TestRakishRevelersLandManaAbilityEndsWhenCastFromExile(t *testing.T) {
	def := authored.RakishRevelers.New()
	g := game.NewGame([game.NumPlayers]game.PlayerConfig{})
	engine := NewEngine(nil)
	setMainPhasePriority(g, game.Player1)
	cardID := addCardToHand(g, game.Player1, def)
	land := addCombatPermanent(g, game.Player1, &game.CardDef{CardFace: game.CardFace{
		Name: "Target land", Types: []types.Card{types.Land},
	}})
	g.Players[game.Player1].ManaPool.Add(mana.C, 2)

	activate := action.ActivateAbility(
		cardID,
		def.ActivatedAbilityIndex(0),
		[]game.Target{game.PermanentTarget(land.ObjectID)},
		0,
	)
	if !containsAction(engine.legalActions(g, game.Player1), activate) {
		t.Fatal("the {2}, exile-from-hand activation was not legal targeting a land")
	}
	if !engine.applyAction(g, game.Player1, activate) {
		t.Fatal("Rakish Revelers activation failed")
	}
	if !g.Players[game.Player1].Exile.Contains(cardID) {
		t.Fatal("activation cost did not exile Rakish Revelers from hand")
	}
	engine.resolveTopOfStack(g, &TurnLog{})
	if _, ok := rakishRevelersLandManaAbilityIndex(g, land); !ok {
		t.Fatal("resolving the ability did not grant the land its colored mana ability")
	}
	if permissions := castWhileExiledPermissions(g, cardID); len(permissions) != 1 {
		t.Fatalf("cast-from-exile permissions = %+v, want exactly one for Rakish Revelers", permissions)
	}

	t.Run("cast_from_exile_uses_granted_mana_then_ends_grant", func(t *testing.T) {
		casting := g.Clone()
		castingLand, ok := permanentByObjectID(casting, land.ObjectID)
		if !ok {
			t.Fatal("target land was lost from the cast branch")
		}
		casting.Players[game.Player1].ManaPool.Add(mana.C, 2)
		casting.Players[game.Player1].ManaPool.Add(mana.G, 1)
		casting.Players[game.Player1].ManaPool.Add(mana.W, 1)
		cast := action.CastSpellFromZone(cardID, zone.Exile, nil, 0, nil)
		if !containsAction(engine.legalActions(casting, game.Player1), cast) {
			t.Fatal("the card was not castable from exile with the granted land mana ability")
		}
		if !engine.applyAction(casting, game.Player1, cast) {
			t.Fatal("casting Rakish Revelers from exile using its granted mana ability failed")
		}
		spell, ok := casting.Stack.Peek()
		if !ok || spell.Kind != game.StackSpell || spell.SourceID != cardID || spell.SourceZone != zone.Exile {
			t.Fatalf("exile cast stack object = %+v, want Rakish Revelers cast from exile", spell)
		}
		if !castingLand.Tapped {
			t.Fatal("casting Rakish Revelers did not use the granted land mana ability to pay {R}")
		}
		if _, stillGranted := rakishRevelersLandManaAbilityIndex(casting, castingLand); stillGranted {
			t.Fatal("the land still has the granted mana ability after Rakish Revelers was cast from exile")
		}
		if permissions := castWhileExiledPermissions(casting, cardID); len(permissions) != 0 {
			t.Fatalf("cast permission survived its card being cast: %+v", permissions)
		}

		engine.resolveTopOfStack(casting, &TurnLog{})
		if !engine.putTriggeredAbilitiesOnStack(casting) {
			t.Fatal("Rakish Revelers's enters trigger was not put on the stack")
		}
		engine.resolveTopOfStack(casting, &TurnLog{})
		citizens := 0
		for _, permanent := range casting.Battlefield {
			if permanent.TokenDef == nil || permanent.TokenDef.Name != "Citizen" {
				continue
			}
			citizens++
			if permanent.Owner != game.Player1 || permanent.Controller != game.Player1 ||
				!slices.Equal(permanent.TokenDef.Colors, []color.Color{color.Green, color.White}) ||
				!permanent.TokenDef.HasType(types.Creature) ||
				!permanent.TokenDef.HasSubtype(types.Sub("Citizen")) ||
				permanent.TokenDef.Power.Val.Value != 1 ||
				permanent.TokenDef.Toughness.Val.Value != 1 {
				t.Fatalf("created Citizen token has incorrect characteristics: %+v", permanent.TokenDef.CardFace)
			}
		}
		if citizens != 1 {
			t.Fatalf("Rakish Revelers created %d Citizen tokens, want 1", citizens)
		}
	})

	t.Run("leaving_exile_without_cast_retains_grant", func(t *testing.T) {
		uncast := g.Clone()
		uncastLand, ok := permanentByObjectID(uncast, land.ObjectID)
		if !ok {
			t.Fatal("target land was lost from the uncast branch")
		}
		moveCardBetweenZones(uncast, game.Player1, cardID, zone.Exile, zone.Graveyard)
		if permissions := castWhileExiledPermissions(uncast, cardID); len(permissions) != 0 {
			t.Fatalf("cast permission survived the card leaving exile: %+v", permissions)
		}
		index, ok := rakishRevelersLandManaAbilityIndex(uncast, uncastLand)
		if !ok {
			t.Fatal("the land lost its ability when Rakish Revelers left exile without being cast")
		}
		agents := [game.NumPlayers]PlayerAgent{
			game.Player1: &choiceOnlyAgent{choices: [][]int{{1}}},
		}
		if !engine.applyActionWithChoices(uncast, game.Player1, action.ActivateAbility(uncastLand.ObjectID, index, nil, 0), agents, &TurnLog{}) {
			t.Fatal("the land could not activate its granted ability after Rakish Revelers left exile")
		}
		if got := uncast.Players[game.Player1].ManaPool.Amount(mana.G); got != 1 {
			t.Fatalf("green mana from the retained ability = %d, want 1", got)
		}
	})
}

func rakishRevelersLandManaAbilityIndex(g *game.Game, land *game.Permanent) (int, bool) {
	for index, ability := range permanentEffectiveAbilities(g, land) {
		if body, ok := ability.(*game.ManaAbility); ok && body.Text == "{T}: Add {R}, {G}, or {W}" {
			return index, true
		}
	}
	return 0, false
}
