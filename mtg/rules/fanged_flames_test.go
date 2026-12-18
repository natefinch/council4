package rules

import (
	"testing"

	"github.com/natefinch/council4/mtg/game"
	"github.com/natefinch/council4/mtg/game/action"
	"github.com/natefinch/council4/mtg/game/color"
	"github.com/natefinch/council4/mtg/game/mana"
	"github.com/natefinch/council4/mtg/game/types"
	"github.com/natefinch/council4/mtg/game/zone"
	"github.com/natefinch/council4/opt"
)

// Source review: MH3 118 printing fcfac301-55db-49a7-9a0d-918c907703da,
// Oracle ID 46515251-2172-4b0a-81ac-4c0120b73360; pinned corpus SHA-256
// 6da9ced0e19bd384771ab8f14051cc45a8dc90302082b875fa6e039d2399a1b4. Exact
// Oracle text, two paragraphs: Devoid (This card has no color.) and Fanged
// Flames deals 4 damage to target creature or planeswalker. If that creature
// or planeswalker would die this turn, exile it instead. Scryfall rulings
// https://api.scryfall.com/cards/fcfac301-55db-49a7-9a0d-918c907703da/rulings
// returned six WotC rulings dated 2024-06-07: Devoid makes the object colorless
// everywhere, and the target's death is exiled for any reason this turn.
// Official CR effective 2026-09-25 (the corpus rules pin),
// https://media.wizards.com/2026/downloads/MagicCompRules%2020260925.txt
// (SHA-256 8d860e451f20f38865b725b42d82feb714c725373dd8f3b32b8652b3eeb070ca):
// read 115.1a, 601.2c, 608.2b, 120.3c and 120.3e, 614.1 and 614.1a,
// 700.4, 702.114a,
// 704.5g/i. They require a colorless sorcery targeting a creature or planeswalker,
// dealing the appropriate damage, then replacing that target's battlefield-to-
// graveyard death with exile until end of turn.
func TestFangedFlamesScenario(t *testing.T) {
	def := authoredParagraphCard(t, "46515251-2172-4b0a-81ac-4c0120b73360", "Fanged Flames")

	t.Run("devoid damage and later death", func(t *testing.T) {
		g := game.NewGame([game.NumPlayers]game.PlayerConfig{})
		engine := NewEngine(nil)
		target := addCombatPermanent(g, game.Player2, &game.CardDef{CardFace: game.CardFace{
			Name:      "Red-protected creature",
			Types:     []types.Card{types.Creature},
			Power:     opt.Val(game.PT{Value: 5}),
			Toughness: opt.Val(game.PT{Value: 5}),
			StaticAbilities: []game.StaticAbility{
				game.ProtectionFromColorsStaticAbility(color.Red),
			},
		}})
		spell := addCardToHand(g, game.Player1, def)
		g.Players[game.Player1].ManaPool.Add(mana.C, 1)
		g.Players[game.Player1].ManaPool.Add(mana.R, 1)
		setMainPhasePriority(g, game.Player1)

		if !engine.applyAction(g, game.Player1, action.CastSpell(
			spell, []game.Target{game.PermanentTarget(target.ObjectID)}, 0, nil,
		)) {
			t.Fatal("Fanged Flames did not cast targeting a creature with protection from red")
		}
		if g.Players[game.Player1].ManaPool.Total() != 0 {
			t.Fatal("Fanged Flames did not pay {1}{R}")
		}
		engine.resolveTopOfStack(g, &TurnLog{})
		if target.MarkedDamage != 4 {
			t.Fatalf("Fanged Flames marked %d damage, want 4 through protection from red", target.MarkedDamage)
		}
		foundReplacement := false
		for _, replacement := range g.ReplacementEffects {
			if replacement.SourceCardID == spell && replacement.AffectedObjectID == target.ObjectID &&
				replacement.Duration == game.DurationThisTurn && replacement.ReplaceToZone == zone.Exile {
				foundReplacement = true
				break
			}
		}
		if !foundReplacement {
			t.Fatal("Fanged Flames did not create its turn-long exile replacement for the target")
		}

		addEffectSpellToStack(g, game.Player1, game.Destroy{
			Object: game.TargetPermanentReference(0),
		}, []game.Target{game.PermanentTarget(target.ObjectID)})
		engine.resolveTopOfStack(g, &TurnLog{})
		if !g.Players[game.Player2].Exile.Contains(target.CardInstanceID) {
			t.Fatal("Fanged Flames did not exile its surviving target when it later died")
		}
		if g.Players[game.Player2].Graveyard.Contains(target.CardInstanceID) {
			t.Fatal("Fanged Flames target went to the graveyard instead of exile")
		}
	})

	t.Run("planeswalker damage", func(t *testing.T) {
		g := game.NewGame([game.NumPlayers]game.PlayerConfig{})
		engine := NewEngine(nil)
		target := addCombatPermanent(g, game.Player2, &game.CardDef{CardFace: game.CardFace{
			Name:    "Four-loyalty planeswalker",
			Types:   []types.Card{types.Planeswalker},
			Loyalty: opt.Val(4),
		}})
		spell := addCardToHand(g, game.Player1, def)
		g.Players[game.Player1].ManaPool.Add(mana.C, 1)
		g.Players[game.Player1].ManaPool.Add(mana.R, 1)
		setMainPhasePriority(g, game.Player1)

		if !engine.applyAction(g, game.Player1, action.CastSpell(
			spell, []game.Target{game.PermanentTarget(target.ObjectID)}, 0, nil,
		)) {
			t.Fatal("Fanged Flames did not cast targeting a planeswalker")
		}
		if g.Players[game.Player1].ManaPool.Total() != 0 {
			t.Fatal("Fanged Flames did not pay {1}{R}")
		}
		engine.resolveTopOfStack(g, &TurnLog{})
		engine.applyStateBasedActions(g)
		if !g.Players[game.Player2].Exile.Contains(target.CardInstanceID) {
			t.Fatal("Fanged Flames did not exile the planeswalker after its loyalty reached zero")
		}
		if g.Players[game.Player2].Graveyard.Contains(target.CardInstanceID) {
			t.Fatal("Fanged Flames planeswalker target went to the graveyard instead of exile")
		}
	})
}
