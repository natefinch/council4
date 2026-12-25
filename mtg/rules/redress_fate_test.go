package rules

import (
	"slices"
	"strings"
	"testing"

	"github.com/natefinch/council4/mtg/game"
	"github.com/natefinch/council4/mtg/game/id"
	"github.com/natefinch/council4/mtg/game/mana"
	"github.com/natefinch/council4/mtg/game/types"
	"github.com/natefinch/council4/opt"
)

// Source review: Redress Fate, Oracle e8ff6780-5f22-42fa-a7c1-7406e8203063,
// printing 19f56096-f692-4719-af38-6a4955f2b65c; pinned corpus SHA-256
// 6da9ced0e19bd384771ab8f14051cc45a8dc90302082b875fa6e039d2399a1b4.
// Scryfall card endpoint https://api.scryfall.com/cards/19f56096-f692-4719-af38-6a4955f2b65c
// checked 2026-12-25 matches the pinned text: {6}{W}{W} Sorcery; “Return all
// artifact and enchantment cards from your graveyard to the battlefield.
// Miracle {3}{W} (You may cast this card for its miracle cost when you draw it
// if it's the first card you drew this turn.)”
// Rulings URL https://api.scryfall.com/cards/19f56096-f692-4719-af38-6a4955f2b65c/rulings
// fetched 2026-12-25 returned two WotC rulings dated 2024-09-20:
// “If an Aura is put onto the battlefield without being cast, the Aura's
// controller-to-be chooses what it will enchant as it comes back onto the
// battlefield. An Aura put onto the battlefield this way doesn't target
// anything (so it could be attached to an opponent's permanent with hexproof,
// for example), but the Aura's enchant ability restricts what it can be attached
// to. If the Aura can't legally be attached to anything, it remains in its
// current zone.” “If an Aura is being put onto the battlefield at the same time
// as a creature, that Aura can't enchant that creature.”
// Official CR effective 2026-11-06 (repository rules pin),
// https://media.wizards.com/2026/downloads/MagicCompRules%2020261106.txt
// (verified local copy .cardwork/MagicCompRules-20261106.txt): read 118.9a-d,
// 303.4f-g, 400.7, 601.2a-i, 603.6a, 608.2c/f/g, and 702.94a-b. These require
// Miracle to reveal only on the first draw and allow casting during its trigger
// resolution for the alternative cost; the spell resolves its instructions,
// moving all matching cards together as new objects. Each returned Aura chooses
// a legal attachment as it enters, remains in its current zone if none exists,
// and cannot attach to a creature entering in that same batch.
func TestAuthoredRedressFateMiracleScenario(t *testing.T) {
	t.Run("Redress Fate", func(t *testing.T) {
		def := authoredParagraphCard(t, "e8ff6780-5f22-42fa-a7c1-7406e8203063", "Redress Fate")
		g := game.NewGame([game.NumPlayers]game.PlayerConfig{})
		engine := NewEngine(nil)
		log := &TurnLog{}

		firstHost := addCombatPermanent(g, game.Player1, &game.CardDef{CardFace: game.CardFace{
			Name: "Existing Aura host A", Types: []types.Card{types.Creature},
			Power: opt.Val(game.PT{Value: 2}), Toughness: opt.Val(game.PT{Value: 2}),
		}})
		chosenHost := addCombatPermanent(g, game.Player1, &game.CardDef{CardFace: game.CardFace{
			Name: "Existing Aura host B", Types: []types.Card{types.Creature},
			Power: opt.Val(game.PT{Value: 2}), Toughness: opt.Val(game.PT{Value: 2}),
		}})

		// The artifact creature is listed before the Auras in graveyard order.
		// It still can't be an Aura host because all returned cards enter together
		// and the attachment choice is made before that batch enters.
		returnedArtifactCreature := addCardToGraveyard(g, game.Player1, &game.CardDef{CardFace: game.CardFace{
			Name: "Returned artifact creature", Types: []types.Card{types.Artifact, types.Creature},
			Power: opt.Val(game.PT{Value: 2}), Toughness: opt.Val(game.PT{Value: 2}),
		}})
		returnedArtifact := addCardToGraveyard(g, game.Player1, &game.CardDef{CardFace: game.CardFace{
			Name: "Returned artifact", Types: []types.Card{types.Artifact},
		}})
		returnedEnchantment := addCardToGraveyard(g, game.Player1, &game.CardDef{CardFace: game.CardFace{
			Name: "Returned enchantment", Types: []types.Card{types.Enchantment},
		}})
		returnedAura := addCardToGraveyard(g, game.Player1, redressFateAura("Returned Aura", types.Creature))
		noHostAura := addCardToGraveyard(g, game.Player1, redressFateAura("No-host Aura", types.Artifact))
		nonmatchingCreature := addCardToGraveyard(g, game.Player1, &game.CardDef{CardFace: game.CardFace{
			Name: "Nonmatching creature", Types: []types.Card{types.Creature},
		}})

		g.Players[game.Player1].ManaPool.Add(mana.C, 3)
		g.Players[game.Player1].ManaPool.Add(mana.W, 1)
		card, _ := putMiracleOnStack(t, g, engine, def, log)
		miracleOffers, auraChoices := 0, 0
		agents := [game.NumPlayers]PlayerAgent{}
		agents[game.Player1] = miraclePolicy(func(_ PlayerObservation, req game.ChoiceRequest) []int {
			switch {
			case strings.HasPrefix(req.Prompt, "Cast the card for its miracle cost"):
				miracleOffers++
				return []int{1}
			case req.Prompt == "Choose what the Aura enchants.":
				auraChoices++
				if len(req.Options) != 2 {
					t.Fatalf("Aura choices = %+v; only the two pre-existing creatures are legal hosts", req.Options)
				}
				chosenIndex := -1
				for index, option := range req.Options {
					isExistingHost := slices.Equal(option.Targets, []game.Target{game.PermanentTarget(firstHost.ObjectID)}) ||
						slices.Equal(option.Targets, []game.Target{game.PermanentTarget(chosenHost.ObjectID)})
					if !isExistingHost {
						t.Fatalf("Aura was offered a target other than a pre-existing creature: %+v", option.Targets)
					}
					if slices.Equal(option.Targets, []game.Target{game.PermanentTarget(chosenHost.ObjectID)}) {
						chosenIndex = index
					}
				}
				if chosenIndex < 0 {
					t.Fatal("the legal existing creature was not offered to the returning Aura")
				}
				return []int{chosenIndex}
			default:
				return req.DefaultSelection
			}
		})

		engine.resolveTopOfStackWithChoices(g, agents, log)
		spell, ok := g.Stack.Peek()
		if !ok || spell.Kind != game.StackSpell || spell.SourceID != card ||
			spell.ManaSpentToCast != 4 || g.Players[game.Player1].ManaPool.Total() != 0 ||
			miracleOffers != 1 {
			t.Fatalf("Redress Fate miracle cast = %+v; offers=%d; mana=%d",
				spell, miracleOffers, g.Players[game.Player1].ManaPool.Total())
		}

		engine.resolveTopOfStackWithChoices(g, agents, log)
		for _, returned := range []struct {
			name   string
			cardID id.ID
		}{
			{name: "artifact creature", cardID: returnedArtifactCreature},
			{name: "artifact", cardID: returnedArtifact},
			{name: "enchantment", cardID: returnedEnchantment},
			{name: "Aura", cardID: returnedAura},
		} {
			if permanentForCard(g, returned.cardID) == nil {
				t.Fatalf("matching %s card did not return to the battlefield", returned.name)
			}
		}
		enteredAura := permanentForCard(g, returnedAura)
		if !enteredAura.AttachedTo.Exists || enteredAura.AttachedTo.Val != chosenHost.ObjectID ||
			auraChoices != 1 || len(firstHost.Attachments) != 0 {
			t.Fatalf("returned Aura attachment = %+v, choices=%d; want chosen host %d",
				enteredAura.AttachedTo, auraChoices, chosenHost.ObjectID)
		}
		if permanentForCard(g, noHostAura) != nil || !g.Players[game.Player1].Graveyard.Contains(noHostAura) {
			t.Fatal("Aura with no pre-existing legal artifact host did not remain in the graveyard")
		}
		if permanentForCard(g, nonmatchingCreature) != nil ||
			!g.Players[game.Player1].Graveyard.Contains(nonmatchingCreature) {
			t.Fatal("nonmatching creature left the graveyard")
		}
		if !g.Players[game.Player1].Graveyard.Contains(card) {
			t.Fatal("resolved Redress Fate did not reach its owner's graveyard")
		}
	})
}

func redressFateAura(name string, enchantType types.Card) *game.CardDef {
	return &game.CardDef{CardFace: game.CardFace{
		Name: name, Types: []types.Card{types.Enchantment}, Subtypes: []types.Sub{types.Aura},
		StaticAbilities: []game.StaticAbility{game.EnchantStaticAbility(&game.TargetSpec{
			MinTargets: 1,
			MaxTargets: 1,
			Allow:      game.TargetAllowPermanent,
			Selection:  opt.Val(game.Selection{RequiredTypesAny: []types.Card{enchantType}}),
		})},
	}}
}
