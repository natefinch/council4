package rules

import (
	"testing"

	cards "github.com/natefinch/council4/mtg/cards/l"
	"github.com/natefinch/council4/mtg/game"
	"github.com/natefinch/council4/mtg/game/action"
	"github.com/natefinch/council4/mtg/game/color"
	"github.com/natefinch/council4/mtg/game/cost"
	"github.com/natefinch/council4/mtg/game/id"
	"github.com/natefinch/council4/mtg/game/mana"
	"github.com/natefinch/council4/mtg/game/types"
	"github.com/natefinch/council4/mtg/game/zone"
	"github.com/natefinch/council4/opt"
)

// Source review: Illusory Angel, Oracle ID 6ee32b5e-3b29-47ff-87f8-913ec05f6b2f,
// IMA #59 revision 0a88a855-827c-4b08-bc1c-2c8f7cf92660; pinned corpus
// SHA-256 6da9ced0e19bd384771ab8f14051cc45a8dc90302082b875fa6e039d2399a1b4.
// The retained Scryfall printing and rulings responses (retrieved 2026-12-04)
// confirm a {2}{U} Angel Illusion creature, 4/4, with flying and the restriction
// “Cast this spell only if you've cast another spell this turn.” Both WotC
// rulings (2017-11-17 and 2014-07-18) confirm that the previous spell can be
// countered or can still be on the stack. Verified official CR 2026-09-25,
// https://media.wizards.com/2026/downloads/MagicCompRules%2020260925.txt
// (SHA-256 8d860e451f20f38865b725b42d82feb714c725373dd8f3b32b8652b3eeb070ca):
// 101.2, 117.1a and 601.2/601.3 distinguish restrictions from timing permission;
// 601.2i records casting after payment; 707.10/707.12 distinguish a spell copy
// from casting a copy of a card; 702.9a-b defines flying. The fixture isn't
// registered; this scenario exercises the Engine declaration for #4164.
func TestIllusoryAngelPriorSpellCastRestriction(t *testing.T) {
	g := game.NewGame([game.NumPlayers]game.PlayerConfig{})
	e := NewEngine(nil)
	setMainPhasePriority(g, game.Player1)
	def := priorSpellCreature("Illusory Angel")
	def.Subtypes = []types.Sub{types.Angel, types.Illusion}
	angel := addCardToHand(g, game.Player1, def)
	cast := action.CastSpell(angel, nil, 0, nil)
	pool := &g.Players[game.Player1].ManaPool
	pool.Add(mana.C, 2)
	pool.Add(mana.U, 1)

	land := addCardToHand(g, game.Player1, &game.CardDef{CardFace: game.CardFace{
		Name: "Island", Types: []types.Card{types.Land}, Subtypes: []types.Sub{types.Island},
	}})
	if containsAction(e.legalActions(g, game.Player1), cast) {
		t.Fatal("Angel was offered as the first spell of the turn")
	}
	if !e.applyAction(g, game.Player1, action.PlayLand(land)) {
		t.Fatal("failed to play the setup land")
	}
	if containsAction(e.legalActions(g, game.Player1), cast) || e.applyAction(g, game.Player1, cast) ||
		!g.Players[game.Player1].Hand.Contains(angel) || g.Stack.Size() != 0 || g.Players[game.Player1].ManaPool.Total() != 3 {
		t.Fatal("land play incorrectly unlocked Angel or the illegal attempt changed the game")
	}

	earlier := castSurgeSetupSpell(t, e, g, game.Player1)
	if containsAction(e.legalActions(g, game.Player1), cast) {
		t.Fatal("the restriction incorrectly granted flash timing")
	}
	top, _ := g.Stack.Peek()
	if !counterStackObject(g, top.ID) || !g.Players[game.Player1].Graveyard.Contains(earlier) {
		t.Fatal("the earlier spell was not countered")
	}
	if !containsAction(e.legalActions(g, game.Player1), cast) || !e.applyAction(g, game.Player1, cast) {
		t.Fatal("Angel was not castable for its normal cost after the caster's countered spell")
	}
	top, ok := g.Stack.Peek()
	if !ok || top.SourceID != angel || top.AlternativeCost != 0 || top.ManaSpentToCast != 3 ||
		top.ManaSpentByColorToCast[color.Blue] != 1 || g.Players[game.Player1].ManaPool.Total() != 0 {
		t.Fatal("Angel did not spend {2}{U} and go onto the stack")
	}
	e.resolveTopOfStack(g, &TurnLog{})
	for _, p := range g.Battlefield {
		if p.CardInstanceID == angel && p.Controller == game.Player1 && hasKeyword(g, p, game.Flying) &&
			effectivePower(g, p) == 4 && effectiveToughnessMust(t, g, p) == 4 {
			return
		}
	}
	t.Fatal("Angel did not enter as a flying 4/4 under its caster's control")
}

func priorSpellCreature(name string) *game.CardDef {
	def := vanillaCreature(name, 4, 4, game.Flying)
	def.ColorIdentity = color.NewIdentity(color.Blue)
	def.ManaCost = opt.Val(cost.Mana{cost.O(2), cost.U})
	def.StaticAbilities = append(def.StaticAbilities, game.StaticAbility{
		CastRestriction: opt.Val(game.Condition{EventHistory: opt.Val(game.EventHistoryCondition{
			Pattern: game.TriggerPattern{Event: game.EventSpellCast, Controller: game.TriggerControllerYou},
		})}),
	})
	return def
}

func TestPriorSpellCastRestrictionWithFlashPermission(t *testing.T) {
	g := game.NewGame([game.NumPlayers]game.PlayerConfig{})
	e := NewEngine(nil)
	setMainPhasePriority(g, game.Player2)
	addCombatPermanent(g, game.Player1, cards.LeylineOfAnticipation())
	g.Players[game.Player1].ManaPool.Add(mana.U, 3)
	card := addCardToExile(g, game.Player1, priorSpellCreature("Restricted exile creature"))
	grantCastFromExile(g, game.Player1, card)
	cast := action.CastSpellFromZone(card, zone.Exile, nil, 0, nil)

	castSurgeSetupSpell(t, e, g, game.Player2)
	g.Turn.PriorityPlayer = game.Player1
	if containsAction(e.legalActions(g, game.Player1), cast) {
		t.Fatal("opponent's cast unlocked the creature")
	}
	opposing, _ := g.Stack.Peek()
	if copy := copyStackObject(e, g, opposing); copy == nil || !copy.Copy || copy.Controller != game.Player1 {
		t.Fatal("failed to put a spell copy under Player1's control")
	}
	if containsAction(e.legalActions(g, game.Player1), cast) || e.applyAction(g, game.Player1, cast) {
		t.Fatal("putting a spell copy on the stack unlocked the creature")
	}

	castSurgeSetupSpell(t, e, g, game.Player1)
	branch := g.Clone()
	if !containsAction(e.legalActions(branch, game.Player1), cast) || !e.applyAction(branch, game.Player1, cast) {
		t.Fatal("the caster's still-pending spell did not unlock the cast on a cloned branch")
	}
	if top, ok := branch.Stack.Peek(); !ok || top.SourceID != card || top.SourceZone != zone.Exile {
		t.Fatal("the cast did not use the granted exile permission")
	}
	for g.Stack.Size() > 0 {
		e.resolveTopOfStack(g, &TurnLog{})
	}
	e.advanceToNextTurn(g)
	setMainPhasePriority(g, g.Turn.ActivePlayer)
	g.Turn.PriorityPlayer = game.Player1
	g.Players[game.Player1].ManaPool.Empty()
	g.Players[game.Player1].ManaPool.Add(mana.U, 3)
	if containsAction(e.legalActions(g, game.Player1), cast) || e.applyAction(g, game.Player1, cast) {
		t.Fatal("the caster's previous-turn spell unlocked the creature")
	}
}

func TestPriorSpellCastRestrictionDuringResolution(t *testing.T) {
	for _, route := range []string{"free from exile", "copy from exile", "paid from graveyard"} {
		t.Run(route, func(t *testing.T) {
			g := game.NewGame([game.NumPlayers]game.PlayerConfig{})
			e := NewEngine(nil)
			setMainPhasePriority(g, game.Player2)
			g.Turn.PriorityPlayer = game.Player1
			player := g.Players[game.Player1]
			player.ManaPool.Add(mana.U, 3)
			log := &TurnLog{}
			casterEffect := func(def *game.CardDef) (id.ID, func() bool) {
				if route == "paid from graveyard" {
					card := addCardToGraveyard(g, game.Player1, def)
					return card, func() bool {
						return e.castPaidSpellFromSource(g, player, game.Player1, card, zone.Graveyard, simPassPolicies(), log)
					}
				}

				if route == "copy from exile" {
					card := addCardToExile(g, game.Player2, def)
					return card, func() bool { return castExiledCardCopy(e, g, game.Player1, card, nil) }
				}
				card := addCardToExile(g, game.Player1, def)
				return card, func() bool {
					return e.chooseAndCastFreeSpellFromSource(g, player, game.Player1, card, zone.Exile,
						game.Selection{}, opt.V[int]{}, false, simPassPolicies(), log)
				}
			}
			card, cast := casterEffect(priorSpellCreature("Restricted resolving cast"))
			if cast() || g.Stack.Size() != 0 || player.ManaPool.Total() != 3 {
				t.Fatal("a resolving cast bypassed the restriction")
			}
			_, castSetup := casterEffect(simpleGainLifeInstantWithManaValue("Earlier resolving cast", 0))
			if !castSetup() {
				t.Fatal("failed to cast the setup spell during resolution")
			}
			if !cast() {
				t.Fatal("the earlier cast during resolution did not unlock the restricted cast")
			}
			top, ok := g.Stack.Peek()
			wantCopy := route == "copy from exile"
			if !ok || top.Controller != game.Player1 || top.CastCopy != wantCopy || (!wantCopy && top.SourceID != card) {
				t.Fatalf("wrong spell on the stack: %+v", top)
			}
			if wantCopy && !g.Players[game.Player2].Exile.Contains(card) {
				t.Fatal("casting the copy moved the original card")
			}
		})
	}
}

func TestPriorSpellCastRestrictionDuringLibrarySearch(t *testing.T) {
	g := game.NewGame([game.NumPlayers]game.PlayerConfig{})
	e := NewEngine(nil)
	setMainPhasePriority(g, game.Player1)
	def := priorSpellCreature("Restricted library cast")
	def.StaticAbilities = append(def.StaticAbilities, game.StaticAbility{
		ZoneOfFunction: zone.Library, CastWhileSearchingOwnLibrary: true,
	})
	card := addCardToLibrary(g, game.Player1, def)
	addCardToLibrary(g, game.Player1, vanillaCreature("Other search candidate", 1, 1))
	g.Players[game.Player1].ManaPool.Add(mana.U, 3)
	search := func() {
		policies := simPassPolicies()
		policies[game.Player1] = &controlScript{choice: panglacialCastChoices}
		e.searchLibraryRevealOnlyCards(g, &game.StackObject{Controller: game.Player1}, policies, &TurnLog{},
			game.Player1, game.SearchSpec{RevealOnly: true}, 1)
	}

	search()
	if !g.Players[game.Player1].Library.Contains(card) || g.Stack.Size() != 0 {
		t.Fatal("searching bypassed the restriction")
	}
	castSurgeSetupSpell(t, e, g, game.Player1)
	search()
	if top, ok := g.Stack.Peek(); !ok || top.SourceID != card || top.SourceZone != zone.Library {
		t.Fatal("an earlier cast did not unlock the cast during search")
	}
}
