package rules

import (
	"testing"

	"github.com/natefinch/council4/mtg/cards/authored"
	"github.com/natefinch/council4/mtg/game"
	"github.com/natefinch/council4/mtg/game/action"
	"github.com/natefinch/council4/mtg/game/mana"
	"github.com/natefinch/council4/mtg/game/types"
	"github.com/natefinch/council4/mtg/game/zone"
)

// Source review: pinned Oracle corpus SHA-256
// 6da9ced0e19bd384771ab8f14051cc45a8dc90302082b875fa6e039d2399a1b4;
// Masked Bandits Oracle ID 84ac3096-098a-477a-8907-fc30ac15f00f, printing
// 03757415-6b58-42d3-9452-a862e90647ee. Exact face: {3}{B}{R}{G},
// Creature — Raccoon Rogue, 5/5; “Vigilance / Menace (This creature can't be
// blocked except by two or more creatures.) / {2}, Exile this card from your
// hand: Target land gains "{T}: Add {B}, {R}, or {G}" until this card is cast
// from exile. You may cast this card for as long as it remains exiled.”
// Rulings URL https://api.scryfall.com/cards/03757415-6b58-42d3-9452-a862e90647ee/rulings
// returned 2026-12-28:
// {"object":"list","has_more":false,"data":[{"object":"ruling","oracle_id":"84ac3096-098a-477a-8907-fc30ac15f00f","source":"wotc","published_at":"2022-04-29","comment":"You may use the mana ability Masked Bandits grants to the land while casting Masked Bandits from exile."},{"object":"ruling","oracle_id":"84ac3096-098a-477a-8907-fc30ac15f00f","source":"wotc","published_at":"2022-04-29","comment":"If Masked Bandits is removed from exile without being cast, the land will continue to have this ability."}]}
// Official Comprehensive Rules linked from https://magic.wizards.com/en/rules:
// https://media.wizards.com/2026/downloads/MagicCompRules%2020261106.txt,
// retrieved 2026-12-28, effective November 6, 2026. Read 113.6j/m, 113.7a,
// 115.1c, 117.1, 118.3, 400.7/400.7g-h, 601.2a-c/f-i, 601.3, 602.2a-b,
// 605.1a/605.3b, 611.2a-c, 613.1f, 702.20a-b, and 702.111a-b. They require
// hand-zone activation with its {2} and exile costs, a legal target land, and
// an independent ability that can resolve after its source moves; a granted
// tap mana ability can be used during the exile cast's cost payment; the
// casting permission follows the card to the stack; and the land's granted
// ability lasts until that card is cast from exile. Vigilance prevents the
// attack from tapping the creature, while menace requires two or more blockers.
func TestMaskedBanditsLandManaCastFromExile(t *testing.T) {
	t.Run("Masked Bandits", func(t *testing.T) {
		g, permanent, _ := castLandManaCreatureFromExile(
			t,
			authored.MaskedBandits.OracleID,
			"Masked Bandits",
			3,
			mana.R,
			mana.G,
		)

		if !hasKeyword(g, permanent, game.Vigilance) || !hasKeyword(g, permanent, game.Menace) {
			t.Fatal("Masked Bandits entered without vigilance and menace")
		}
		if power, toughness := effectivePower(g, permanent), effectiveToughnessMust(t, g, permanent); power != 5 || toughness != 5 {
			t.Fatalf("Masked Bandits entered as %d/%d, want 5/5", power, toughness)
		}
	})
}

// Source review: pinned Oracle corpus SHA-256
// 6da9ced0e19bd384771ab8f14051cc45a8dc90302082b875fa6e039d2399a1b4;
// Shattered Seraph Oracle ID 92eae6af-b915-4eb8-93c4-527f732bb712, printing
// cc75ba0d-230e-4ca4-bb40-bd05af2a4457. Exact face: {4}{W}{U}{B},
// Creature — Angel Rogue, 4/4; “Flying / When this creature enters, you gain
// 3 life. / {2}, Exile this card from your hand: Target land gains
// "{T}: Add {W}, {U}, or {B}" until this card is cast from exile. You may cast
// this card for as long as it remains exiled.”
// Rulings URL https://api.scryfall.com/cards/cc75ba0d-230e-4ca4-bb40-bd05af2a4457/rulings
// returned 2026-12-28:
// {"object":"list","has_more":false,"data":[{"object":"ruling","oracle_id":"92eae6af-b915-4eb8-93c4-527f732bb712","source":"wotc","published_at":"2022-04-29","comment":"You may use the mana ability Shattered Seraph grants to the land while casting Shattered Seraph from exile."},{"object":"ruling","oracle_id":"92eae6af-b915-4eb8-93c4-527f732bb712","source":"wotc","published_at":"2022-04-29","comment":"If Shattered Seraph is removed from exile without being cast, the land will continue to have this ability."}]}
// Official Comprehensive Rules linked from https://magic.wizards.com/en/rules:
// https://media.wizards.com/2026/downloads/MagicCompRules%2020261106.txt,
// retrieved 2026-12-28, effective November 6, 2026. Read 113.6j/m, 113.7a,
// 115.1c, 117.1, 118.3, 400.7/400.7g-h, 601.2a-c/f-i, 601.3, 602.2a-b,
// 603.2, 603.6a, 605.1a/605.3b, 608.2c, 611.2a-c, 613.1f, 702.9a-b, and
// 119.3. They require hand-zone activation with its {2} and exile costs, a
// legal target land, and an independent ability that can resolve after its
// source moves; the granted tap mana ability can pay for casting this card
// from exile; and the casting permission follows the card to the stack. The
// granted ability ends when this card is cast from exile, but not when it
// merely leaves exile. The creature's flying restricts blockers; its own
// enters trigger goes on the stack when it enters, and gains 3 life on
// resolution.
func TestShatteredSeraphLandManaCastFromExileAndLifeGain(t *testing.T) {
	t.Run("Shattered Seraph", func(t *testing.T) {
		g, permanent, engine := castLandManaCreatureFromExile(
			t,
			authored.ShatteredSeraph.OracleID,
			"Shattered Seraph",
			4,
			mana.U,
			mana.B,
		)

		if !hasKeyword(g, permanent, game.Flying) {
			t.Fatal("Shattered Seraph entered without flying")
		}
		beforeLife := g.Players[game.Player1].Life
		if !engine.putTriggeredAbilitiesOnStack(g) {
			t.Fatal("Shattered Seraph's enters trigger was not put on the stack")
		}
		engine.resolveTopOfStack(g, &TurnLog{})
		if got := g.Players[game.Player1].Life; got != beforeLife+3 {
			t.Fatalf("Shattered Seraph's enters trigger changed life from %d to %d, want %d", beforeLife, got, beforeLife+3)
		}
	})
}

func castLandManaCreatureFromExile(
	t *testing.T,
	oracleID string,
	name string,
	generic int,
	otherColors ...mana.Color,
) (*game.Game, *game.Permanent, *Engine) {
	t.Helper()
	def := authoredParagraphCard(t, oracleID, name)
	g := game.NewGame([game.NumPlayers]game.PlayerConfig{})
	engine := NewEngine(nil)
	setMainPhasePriority(g, game.Player1)
	cardID := addCardToHand(g, game.Player1, def)
	land := addCombatPermanent(g, game.Player1, &game.CardDef{CardFace: game.CardFace{
		Name:  name + " target land",
		Types: []types.Card{types.Land},
	}})
	g.Players[game.Player1].ManaPool.Add(mana.C, 2)

	activate := action.ActivateAbility(
		cardID,
		def.ActivatedAbilityIndex(0),
		[]game.Target{game.PermanentTarget(land.ObjectID)},
		0,
	)
	if !containsAction(engine.legalActions(g, game.Player1), activate) {
		t.Fatalf("%s's {2}, exile-from-hand ability was not legal targeting a land", name)
	}
	if !engine.applyAction(g, game.Player1, activate) {
		t.Fatalf("%s's hand ability failed to activate", name)
	}
	if !g.Players[game.Player1].Exile.Contains(cardID) {
		t.Fatalf("%s was not exiled from hand as its activation cost", name)
	}
	engine.resolveTopOfStack(g, &TurnLog{})

	g.Players[game.Player1].ManaPool.Add(mana.C, generic)
	for _, color := range otherColors {
		g.Players[game.Player1].ManaPool.Add(color, 1)
	}
	cast := action.CastSpellFromZone(cardID, zone.Exile, nil, 0, nil)
	if !containsAction(engine.legalActions(g, game.Player1), cast) {
		t.Fatalf("%s was not castable from exile using its granted land mana ability", name)
	}
	if !engine.applyAction(g, game.Player1, cast) {
		t.Fatalf("%s failed to cast from exile", name)
	}
	spell, ok := g.Stack.Peek()
	if !ok || spell.Kind != game.StackSpell || spell.SourceID != cardID || spell.SourceZone != zone.Exile {
		t.Fatalf("%s exile cast stack object = %+v", name, spell)
	}
	if !land.Tapped {
		t.Fatalf("casting %s did not use the granted land mana ability", name)
	}
	engine.resolveTopOfStack(g, &TurnLog{})

	for _, permanent := range g.Battlefield {
		if permanent != nil && permanent.CardInstanceID == cardID {
			return g, permanent, engine
		}
	}
	t.Fatalf("%s did not enter the battlefield after resolving its exile cast", name)
	return nil, nil, nil
}
