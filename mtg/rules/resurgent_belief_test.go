package rules

import (
	"testing"

	"github.com/natefinch/council4/mtg/game"
	"github.com/natefinch/council4/mtg/game/mana"
	"github.com/natefinch/council4/mtg/game/types"
	"github.com/natefinch/council4/mtg/game/zone"
	"github.com/natefinch/council4/opt"
)

// Source review: pinned Oracle corpus SHA-256
// 6da9ced0e19bd384771ab8f14051cc45a8dc90302082b875fa6e039d2399a1b4;
// Resurgent Belief Oracle ID 0fcfef04-a954-4423-82b0-c70dc64a8fbc, printing
// revision 01880c6f-be00-48b5-913f-ec6c80ced184. Exact pinned text:
// "Suspend 2—{1}{W} (Rather than cast this card from your hand, pay {1}{W} and
// exile it with two time counters on it. At the beginning of your upkeep,
// remove a time counter. When the last is removed, you may cast it without
// paying its mana cost.)
// Return all enchantment cards from your graveyard to the battlefield. (Auras
// with nothing to enchant remain in your graveyard.)"
// Scryfall rulings URI
// https://api.scryfall.com/cards/01880c6f-be00-48b5-913f-ec6c80ced184/rulings
// was fetched 2026-12-26 (HTTP 200; full JSON retained at
// .cardwork/resurgent-belief-rulings.json) and returned 17 WotC rulings dated
// 2021-06-18 and 2024-02-02. They confirm the no-mana-cost card needs an
// alternative/free cast, suspend is a no-stack hand action with upkeep counter
// removal and an optional cast when its last counter is removed, and all
// returnable enchantment cards must return; Auras choose legal attachments as
// they enter and stay in the graveyard when there is no legal object.
// Current official WotC Comprehensive Rules, effective 2026-11-06, linked from
// https://magic.wizards.com/en/rules:
// https://media.wizards.com/2026/downloads/MagicCompRules%2020261106.txt
// (SHA-256 524f5195a1e5f54bb13c735edf399ac717a4458e2713f398d1a3e6877186b829;
// verified local copy .cardwork/MagicCompRules-20261106.txt). Read 110.1/110.2a
// (a returning card becomes a permanent under the effect's controller),
// 118.9a-d and 601.2a-i (suspend casts without paying mana cost), 303.4f-g
// (choose legal Aura attachments on entry; if none, it stays in its current
// zone), 400.6-7 (zone changes and replacements create new objects), 608.2c/f
// (follow spell instructions; process actions on multiple objects
// simultaneously), and 702.62a-d (suspend setup, upkeep counter, final-counter
// cast).
func TestResurgentBeliefSuspendsAndReturnsEnchantments(t *testing.T) {
	t.Run("Resurgent_Belief", func(t *testing.T) {
		var host *game.Permanent
		var otherHost *game.Permanent
		var returnedEnchantment, returnedAura, noHostAura, ignoredArtifact, opponentEnchantment game.ObjectID
		setup := func(g *game.Game) {
			host = addCombatPermanent(g, game.Player1, &game.CardDef{CardFace: game.CardFace{
				Name: "Resurgent Belief Aura host", Types: []types.Card{types.Creature},
				Power: opt.Val(game.PT{Value: 2}), Toughness: opt.Val(game.PT{Value: 2}),
			}})
			otherHost = addCombatPermanent(g, game.Player2, &game.CardDef{CardFace: game.CardFace{
				Name: "Alternate Resurgent Belief Aura host", Types: []types.Card{types.Creature},
				Power: opt.Val(game.PT{Value: 2}), Toughness: opt.Val(game.PT{Value: 2}),
			}})
			returnedEnchantment = addCardToGraveyard(g, game.Player1, &game.CardDef{CardFace: game.CardFace{
				Name: "Returning enchantment", Types: []types.Card{types.Enchantment},
			}})
			returnedAura = addCardToGraveyard(g, game.Player1, resurgentBeliefAura("Returning creature Aura", types.Creature))
			noHostAura = addCardToGraveyard(g, game.Player1, resurgentBeliefAura("Unattachable artifact Aura", types.Artifact))
			ignoredArtifact = addCardToGraveyard(g, game.Player1, &game.CardDef{CardFace: game.CardFace{
				Name: "Non-enchantment artifact", Types: []types.Card{types.Artifact},
			}})
			opponentEnchantment = addCardToGraveyard(g, game.Player2, &game.CardDef{CardFace: game.CardFace{
				Name: "Opponent's enchantment", Types: []types.Card{types.Enchantment},
			}})
		}

		g, engine, spellID, spell := suspendFamilyCastWithSetup(
			t, "Resurgent Belief", "0fcfef04-a954-4423-82b0-c70dc64a8fbc", 2,
			[]mana.Color{mana.C, mana.W}, nil, setup,
		)
		if !spell.Suspend || spell.SourceZone != zone.Exile || spell.ManaSpentToCast != 0 {
			t.Fatalf("Resurgent Belief spell = %+v; want its free cast from suspend in exile", spell)
		}
		if got := g.Players[game.Player1].ManaPool.Total(); got != 0 {
			t.Fatalf("mana after paying suspend cost = %d, want 0", got)
		}

		choices := &resurgentBeliefAuraChoiceAgent{host: host.ObjectID}
		agents := simPassPolicies()
		agents[game.Player1] = choices
		engine.resolveTopOfStackWithChoices(g, agents, &TurnLog{})

		if permanentForCard(g, returnedEnchantment) == nil {
			t.Fatal("enchantment from your graveyard did not return")
		}
		aura := permanentForCard(g, returnedAura)
		if aura == nil || !aura.AttachedTo.Exists || aura.AttachedTo.Val != host.ObjectID ||
			choices.auraChoiceRequests != 1 || choices.auraChoiceOptions != 2 ||
			len(host.Attachments) != 1 || len(otherHost.Attachments) != 0 {
			t.Fatalf("returned Aura = %+v with %d choices over %d options; want it attached to %d (not %d)",
				aura, choices.auraChoiceRequests, choices.auraChoiceOptions, host.ObjectID, otherHost.ObjectID)
		}
		if permanentForCard(g, noHostAura) != nil || !g.Players[game.Player1].Graveyard.Contains(noHostAura) {
			t.Fatal("Aura with no legal artifact to enchant did not remain in the graveyard")
		}
		if permanentForCard(g, ignoredArtifact) != nil || !g.Players[game.Player1].Graveyard.Contains(ignoredArtifact) {
			t.Fatal("non-enchantment card incorrectly returned from the graveyard")
		}
		if permanentForCard(g, opponentEnchantment) != nil || !g.Players[game.Player2].Graveyard.Contains(opponentEnchantment) {
			t.Fatal("enchantment from an opponent's graveyard incorrectly returned")
		}
		if !g.Players[game.Player1].Graveyard.Contains(spellID) {
			t.Fatal("resolved Resurgent Belief did not go to its owner's graveyard")
		}
	})
}

type resurgentBeliefAuraChoiceAgent struct {
	simPassPolicy
	host               game.ObjectID
	auraChoiceRequests int
	auraChoiceOptions  int
}

func (a *resurgentBeliefAuraChoiceAgent) ChooseChoice(_ PlayerObservation, request game.ChoiceRequest) []int {
	if request.Prompt != "Choose what the Aura enchants." {
		return request.DefaultSelection
	}
	a.auraChoiceRequests++
	a.auraChoiceOptions = len(request.Options)
	for _, option := range request.Options {
		if len(option.Targets) == 1 && option.Targets[0] == game.PermanentTarget(a.host) {
			return []int{option.Index}
		}
	}
	return request.DefaultSelection
}

func resurgentBeliefAura(name string, enchantType types.Card) *game.CardDef {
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
