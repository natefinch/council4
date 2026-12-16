package rules

import (
	"slices"
	"testing"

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

// Source review: #4186, Knight Luminary (11809d9b-30f3-49d5-9119-e45b4de044c8),
// revision 34334971-c1b7-4506-a6dd-77f66b3ae4e7, pinned corpus
// 6da9ced0e19bd384771ab8f14051cc45a8dc90302082b875fa6e039d2399a1b4.
// Oracle: {3}{W}, Creature — Human Knight, 3/2. "When this creature enters,
// create a 1/1 white Human Soldier creature token." Warp {1}{W}.
// https://api.scryfall.com/cards/34334971-c1b7-4506-a6dd-77f66b3ae4e7/rulings
// returned no rulings on 2026-12-16. The same day's verified Wizards CR text
// (https://media.wizards.com/2026/downloads/MagicCompRules%2020261106.txt,
// effective 2026-11-06): 702.185a, 601.2b/f–h (hand-only alternative cost);
// 117.1a, 601.3, 514.1–3 (normal timing, no permission during the exile turn);
// 513.1, 603.7a–d, 400.7, 406.7, 614.6 (next end step, exact object, no
// permission if exile is replaced or the card leaves exile); 707.10/12,
// 111.7/8/13 (stack copies keep the cost; a separately cast copy pays its own
// costs; a resolving permanent spell copy is a token and cannot be recast).
// https://magic.wizards.com/en/news/feature/edge-of-eternities-release-notes
// confirms ordinary timing and no permission when something else exiles it.
// This fixture is not a registered card.
func TestWarpKnightLuminaryFlow(t *testing.T) {
	e, g := NewEngine(nil), castCopyProvenanceGame()
	const etb = "When this creature enters, create a 1/1 white Human Soldier creature token."
	def := warpFixture()
	def.Name, def.Subtypes = "Knight Luminary", []types.Sub{"Human", "Knight"}
	def.OracleText = etb + "\nWarp {1}{W} (You may cast this card from your hand for its warp cost. Exile this creature at the beginning of the next end step, then you may cast it from exile on a later turn.)"
	def.Colors, def.ColorIdentity = []color.Color{color.White}, color.NewIdentity(color.White)
	soldier := vanillaCreature("Human Soldier", 1, 1)
	soldier.Colors, soldier.Subtypes = []color.Color{color.White}, []types.Sub{"Human", "Soldier"}
	def.TriggeredAbilities = []game.TriggeredAbility{{
		Text: etb,
		Trigger: game.TriggerCondition{
			Type:    game.TriggerWhen,
			Pattern: game.TriggerPattern{Event: game.EventPermanentEnteredBattlefield, Source: game.TriggerSourceSelf},
		},
		Content: game.Mode{Sequence: []game.Instruction{{
			Primitive: game.CreateToken{Amount: game.Fixed(1), Source: game.TokenDef(soldier)},
		}}}.Ability(),
	}}
	card := addCardToHand(g, game.Player1, def)
	agents := warpAgents("Warp")
	fuseAddMana(g, game.Player1, mana.C, mana.W)
	castWarpFixture(t, e, g, card)
	if g.Players[game.Player1].ManaPool.Total() != 0 {
		t.Fatal("Warp should cost {1}{W}")
	}
	resolveStackWithTriggers(e, g, agents)
	permanent := permanentForCard(g, card)
	if permanent == nil || newestTokenNamed(g, soldier.Name) == nil {
		t.Fatal("Warp did not resolve with Knight Luminary's Soldier token")
	}

	blitzEndStep(e, g)
	if g.Stack.Size() != 1 || permanentForCard(g, card) != permanent {
		t.Fatal("the Warp exile must be a respondable next-end-step ability")
	}
	resolveStackWithTriggers(e, g, agents)
	p := g.Players[game.Player1]
	if permanentForCard(g, card) != nil || !p.Exile.Contains(card) || p.Exile.IsFaceDown(card) {
		t.Fatal("Warp did not exile Knight Luminary face up")
	}
	if canCastFromZoneByRuleEffect(g, game.Player1, card, zone.Exile, game.FaceFront) {
		t.Fatal("Warp authorized a cast during the exile turn")
	}

	branch := g.Clone()
	branch.Turn.TurnNumber++
	fuseAddMana(branch, game.Player1, mana.W, mana.C, mana.C, mana.C)
	cast := action.CastSpellFromZone(card, zone.Exile, nil, 0, nil)
	if e.applyActionWithChoices(branch, game.Player1, cast, agents, &TurnLog{}) {
		t.Fatal("the exile permission must not grant flash")
	}
	setSorceryTiming(branch, game.Player2)
	fuseAddMana(branch, game.Player2, mana.W, mana.C, mana.C, mana.C)
	if e.applyActionWithChoices(branch, game.Player2, cast, agents, &TurnLog{}) {
		t.Fatal("Warp allowed someone other than the owner to cast the card")
	}
	setSorceryTiming(branch, game.Player1)
	if !slices.ContainsFunc(e.legalActions(branch, game.Player1), func(a action.Action) bool {
		payload, ok := a.CastSpellPayload()
		return ok && payload.CardID == card && payload.SourceZone == zone.Exile
	}) || !e.applyActionWithChoices(branch, game.Player1, cast, agents, &TurnLog{}) {
		t.Fatal("the owner could not cast Knight Luminary from exile on a later turn")
	}
	spell, _ := branch.Stack.Peek()
	if spell.Warped || spellCastEvents(branch, spell.ID) != 1 || branch.Players[game.Player1].ManaPool.Total() != 0 {
		t.Fatal("the recast must pay {3}{W}, count as a cast and not select Warp again")
	}
	resolveStackWithTriggers(e, branch, agents)
	blitzEndStep(e, branch)
	if permanentForCard(branch, card) == nil || len(branch.Battlefield) != 3 || branch.Stack.Size() != 0 {
		t.Fatal("normal recast did not keep the Knight and both Soldiers without another Warp trigger")
	}

	g.Turn.TurnNumber++
	if !moveCardBetweenZones(g, game.Player1, card, zone.Exile, zone.Exile) ||
		canCastFromZoneByRuleEffect(g, game.Player1, card, zone.Exile, game.FaceFront) {
		t.Fatal("the original permission followed the physical card into a new exile incarnation")
	}
}

func warpFixture() *game.CardDef {
	def := vanillaCreature("Warp fixture", 3, 2)
	def.ManaCost = opt.Val(cost.Mana{cost.O(3), cost.W})
	def.AlternativeCosts = []cost.Alternative{cost.WarpAlternative(cost.Mana{cost.O(1), cost.W})}
	return def
}

func warpAgents(label string) [game.NumPlayers]PlayerAgent {
	return [game.NumPlayers]PlayerAgent{game.Player1: evokeCostAgent{costLabel: label}}
}

func castWarpFixture(t *testing.T, e *Engine, g *game.Game, card id.ID) *game.StackObject {
	t.Helper()
	if !e.applyActionWithChoices(g, game.Player1, action.CastSpell(card, nil, 0, nil), warpAgents("Warp"), &TurnLog{}) {
		t.Fatal("Warp cast failed")
	}
	spell, ok := g.Stack.Peek()
	if !ok || !spell.Warped || spellCastEvents(g, spell.ID) != 1 {
		t.Fatal("expected a genuine Warp cast")
	}
	return spell
}

func TestWarpCombinedCostsAndReplay(t *testing.T) {
	e, g := NewEngine(nil), castCopyProvenanceGame()
	def := warpFixture()
	def.AlternativeCosts[0].Label = "Alternate fixture cost"
	def.AdditionalCosts = []cost.Additional{
		{Kind: cost.AdditionalPayLife, Amount: 2, ChoiceGroup: 1},
		{Kind: cost.AdditionalDiscard, Amount: 1, ChoiceGroup: 1},
	}
	def.StaticAbilities = []game.StaticAbility{{KeywordAbilities: []game.KeywordAbility{game.KickerKeyword{
		Cost: cost.Mana{cost.U},
		AdditionalCosts: []cost.Additional{
			{Kind: cost.AdditionalPayLife, Amount: 3, ChoiceGroup: 1},
			{Kind: cost.AdditionalDiscard, Amount: 1, ChoiceGroup: 1},
		},
	}}}}
	card := addCardToHand(g, game.Player1, def)
	fuseAddMana(g, game.Player1, mana.W, mana.C)
	cast := action.CastKickedSpell(card, nil, 0, nil)
	if e.applyActionWithChoices(g, game.Player1, cast, warpAgents("Alternate fixture cost"), &TurnLog{}) ||
		g.Players[game.Player1].ManaPool.Total() != 2 || !g.Players[game.Player1].Hand.Contains(card) {
		t.Fatal("unaffordable Warp plus Kicker should fail without spending mana or moving the card")
	}
	fuseAddMana(g, game.Player1, mana.U, mana.C, mana.C)
	replay, life := g.Clone(), g.Players[game.Player1].Life
	log := &TurnLog{}
	if !e.applyActionWithChoices(g, game.Player1, cast, warpAgents("Alternate fixture cost"), log) ||
		len(log.Choices) == 0 ||
		!e.applyActionWithChoices(replay, game.Player1, cast, replayAgentsFromTurnLog(log), &TurnLog{}) {
		t.Fatal("Warp plus Kicker could not be paid and replayed")
	}
	for _, branch := range []*game.Game{g, replay} {
		spell, ok := branch.Stack.Peek()
		p := branch.Players[game.Player1]
		if !ok || !spell.Warped || !spell.KickerPaid || p.Life != life-5 || p.ManaPool.Total() != 2 {
			t.Fatal("expected Warp plus Kicker to pay {1}{W}{U} and both nonmana groups")
		}
	}
}

func TestWarpStackCopies(t *testing.T) {
	for _, route := range []string{"direct", "storm"} {
		t.Run(route, func(t *testing.T) {
			e, g := permanentCopyEngine(t), castCopyProvenanceGame()
			def := warpFixture()
			if route == "storm" {
				def.StaticAbilities = []game.StaticAbility{{KeywordAbilities: game.SimpleKeywords(game.Storm)}}
				prior := addCardToHand(g, game.Player1, simpleGainLifeInstant("Prior cast"))
				if !e.applyAction(g, game.Player1, action.CastSpell(prior, nil, 0, nil)) {
					t.Fatal("could not set storm count with a real cast")
				}
				e.resolveTopOfStack(g, &TurnLog{})
			}
			card := addCardToHand(g, game.Player1, def)
			fuseAddMana(g, game.Player1, mana.W, mana.C)
			original := castWarpFixture(t, e, g, card)
			if route == "direct" {
				copyPermanentSpell(t, e, g, original, game.Player2)
			} else {
				e.putTriggeredAbilitiesOnStack(g)
				e.resolveTopOfStack(g, &TurnLog{})
			}
			branch := g.Clone()
			copied, ok := branch.Stack.Peek()
			if !ok || !copied.Copy || !copied.Warped || spellCastEvents(branch, copied.ID) != 0 {
				t.Fatal("stack copy lost the Warp payment or was counted as a cast")
			}
			resolveStackWithTriggers(e, branch, [game.NumPlayers]PlayerAgent{})
			if len(branch.Battlefield) != 2 || newestTokenNamed(branch, def.Name) == nil {
				t.Fatal("the original and the stack copy must both enter")
			}
			blitzEndStep(e, branch)
			if branch.Stack.Size() != 2 {
				t.Fatal("both warped spells must schedule exile")
			}
			resolveStackWithTriggers(e, branch, [game.NumPlayers]PlayerAgent{})
			e.applyStateBasedActions(branch)
			if len(branch.Battlefield) != 0 || !slices.Equal(branch.Players[game.Player1].Exile.All(), []id.ID{card}) ||
				len(branch.Players[game.Player2].Exile.All()) != 0 {
				t.Fatalf("Warp left %d permanents; exile P1=%v P2=%v, want only card %d in exile",
					len(branch.Battlefield), branch.Players[game.Player1].Exile.All(), branch.Players[game.Player2].Exile.All(), card)
			}
		})
	}
}

func TestWarpAlternativeCastRoutes(t *testing.T) {
	t.Run("paid hand cast stolen after the end step begins", func(t *testing.T) {
		e, g := stolenCasterEngine(), castCopyProvenanceGame()
		card := addCardToHand(g, game.Player1, warpFixture())
		fuseAddMana(g, game.Player1, mana.W, mana.C)
		blitzEndStep(e, g)
		if !e.castPaidTargetedSpell(g, game.Player1, card, zone.Hand, warpAgents("Warp"), &TurnLog{}) {
			t.Fatal("resolution offered a hand cast but could not pay Warp")
		}
		spell, _ := g.Stack.Peek()
		snatchSpell(t, e, g, game.Player2, spell)
		e.resolveTopOfStack(g, &TurnLog{})
		if e.putTriggeredAbilitiesOnStack(g) || permanentForCard(g, card) == nil {
			t.Fatal("Warp looked back to the current step's beginning")
		}
		g.Turn.TurnNumber++
		g.Turn.ActivePlayer = game.Player2
		blitzEndStep(e, g)
		if trigger, ok := g.Stack.Peek(); !ok || trigger.Controller != game.Player2 {
			t.Fatal("Warp's delayed trigger should be controlled by the resolving spell's controller")
		}
		e.resolveTopOfStack(g, &TurnLog{})
		if !g.Players[game.Player1].Exile.Contains(card) ||
			canCastFromZoneByRuleEffect(g, game.Player1, card, zone.Exile, game.FaceFront) {
			t.Fatal("Warp must exile at the next end step without authorizing a cast that turn")
		}
		g.Turn.TurnNumber++
		if !canCastFromZoneByRuleEffect(g, game.Player1, card, zone.Exile, game.FaceFront) ||
			canCastFromZoneByRuleEffect(g, game.Player2, card, zone.Exile, game.FaceFront) {
			t.Fatal("only the owner gets the permission, even when another player controlled the spell")
		}
	})
	t.Run("free hand cast", func(t *testing.T) {
		e, g := NewEngine(nil), castCopyProvenanceGame()
		card := addCardToHand(g, game.Player1, warpFixture())
		fuseAddMana(g, game.Player1, mana.W, mana.C)
		if !e.chooseAndCastFreeSpellFromSource(g, g.Players[game.Player1], game.Player1, card, zone.Hand,
			game.Selection{}, opt.V[int]{}, false, warpAgents("Warp"), &TurnLog{}) {
			t.Fatal("could not exercise the without-paying route")
		}
		spell, _ := g.Stack.Peek()
		if spell.Warped || g.Players[game.Player1].ManaPool.Total() != 2 {
			t.Fatal("the free hand cast cannot also pay Warp")
		}
		e.resolveTopOfStack(g, &TurnLog{})
		blitzEndStep(e, g)
		if permanentForCard(g, card) == nil || g.Stack.Size() != 0 {
			t.Fatal("free cast incorrectly scheduled an exile")
		}
	})
	t.Run("paid exile cast and cast copy", func(t *testing.T) {
		e, g := NewEngine(nil), castCopyProvenanceGame()
		def := warpFixture()
		card := addCardToExile(g, game.Player1, def)
		fuseAddMana(g, game.Player1, mana.W, mana.C)
		if e.castPaidTargetedSpell(g, game.Player1, card, zone.Exile, warpAgents("Warp"), &TurnLog{}) {
			t.Fatal("Warp must not make an otherwise unaffordable paid exile cast legal")
		}
		spell := castCopyOfExiledCard(t, e, g, card)
		if spell.Warped || spellCastEvents(g, spell.ID) != 1 || g.Players[game.Player1].ManaPool.Total() != 2 {
			t.Fatal("the free cast copy from exile must count as a cast without spending Warp mana")
		}
		e.resolveTopOfStack(g, &TurnLog{})
		blitzEndStep(e, g)
		if g.Stack.Size() != 0 || newestTokenNamed(g, def.Name) == nil || !g.Players[game.Player1].Exile.Contains(card) {
			t.Fatal("the cast copy gained Warp or moved the original card")
		}
	})
}

func TestWarpOnlyExilesAndGrantsPermissionForItsOwnObject(t *testing.T) {
	t.Run("normal cost and unrelated exile", func(t *testing.T) {
		e, g := NewEngine(nil), castCopyProvenanceGame()
		card := addCardToHand(g, game.Player1, warpFixture())
		fuseAddMana(g, game.Player1, mana.W, mana.C, mana.C, mana.C)
		if !e.applyActionWithChoices(g, game.Player1, action.CastSpell(card, nil, 0, nil), warpAgents("Normal cost"), &TurnLog{}) {
			t.Fatal("normal cast failed")
		}
		e.resolveTopOfStack(g, &TurnLog{})
		blitzEndStep(e, g)
		if permanentForCard(g, card) == nil || g.Stack.Size() != 0 {
			t.Fatal("normal cast scheduled a Warp exile")
		}
		movePermanentToZone(g, permanentForCard(g, card), zone.Exile)
		g.Turn.TurnNumber++
		if canCastFromZoneByRuleEffect(g, game.Player1, card, zone.Exile, game.FaceFront) {
			t.Fatal("an unrelated exile gained Warp's permission")
		}
	})
	t.Run("countered spell", func(t *testing.T) {
		e, g := NewEngine(nil), castCopyProvenanceGame()
		card := addCardToHand(g, game.Player1, warpFixture())
		fuseAddMana(g, game.Player1, mana.W, mana.C)
		spell := castWarpFixture(t, e, g, card)
		if !counterStackObject(g, spell.ID) {
			t.Fatal("could not counter the Warp spell")
		}
		blitzEndStep(e, g)
		if g.Stack.Size() != 0 || !g.Players[game.Player1].Graveyard.Contains(card) {
			t.Fatal("the countered spell scheduled a Warp exile")
		}
	})
	t.Run("entry replaced with exile", func(t *testing.T) {
		e, g := NewEngine(nil), castCopyProvenanceGame()
		def := warpFixture()
		def.ReplacementAbilities = []game.ReplacementAbility{game.EntersUnlessPaidElseZoneReplacement(
			"Exile this instead unless you pay {1}.",
			game.ResolutionPayment{ManaCost: opt.Val(cost.Mana{cost.O(1)})}, zone.Exile,
		)}
		card := addCardToHand(g, game.Player1, def)
		fuseAddMana(g, game.Player1, mana.W, mana.C)
		castWarpFixture(t, e, g, card)
		e.resolveTopOfStack(g, &TurnLog{})
		blitzEndStep(e, g)
		g.Turn.TurnNumber++
		if !g.Players[game.Player1].Exile.Contains(card) || g.Stack.Size() != 0 ||
			canCastFromZoneByRuleEffect(g, game.Player1, card, zone.Exile, game.FaceFront) {
			t.Fatal("a replaced entry must not grant Warp's pending exile or later cast")
		}
	})
	t.Run("same card reenters", func(t *testing.T) {
		e, g := NewEngine(nil), castCopyProvenanceGame()
		card := addCardToHand(g, game.Player1, warpFixture())
		fuseAddMana(g, game.Player1, mana.W, mana.C)
		castWarpFixture(t, e, g, card)
		e.resolveTopOfStack(g, &TurnLog{})
		blitzEndStep(e, g)
		permanent := permanentForCard(g, card)
		if g.Stack.Size() != 1 || !movePermanentToZone(g, permanent, zone.Exile) {
			t.Fatal("could not respond to Warp's triggered ability")
		}
		instance, _ := g.GetCardInstance(card)
		returned, ok := createCardPermanent(g, instance, game.Player1, zone.Exile)
		if !ok || returned.ObjectID == permanent.ObjectID {
			t.Fatal("blink did not produce a new object")
		}
		e.resolveTopOfStack(g, &TurnLog{})
		if permanentForCard(g, card) != returned {
			t.Fatal("Warp followed the physical card to its new battlefield incarnation")
		}
	})
	t.Run("exile replacement", func(t *testing.T) {
		e, g := NewEngine(nil), castCopyProvenanceGame()
		card := addCardToHand(g, game.Player1, warpFixture())
		fuseAddMana(g, game.Player1, mana.W, mana.C)
		castWarpFixture(t, e, g, card)
		e.resolveTopOfStack(g, &TurnLog{})
		g.ReplacementEffects = []game.ReplacementEffect{{
			ID: g.IDGen.Next(), MatchEvent: game.EventZoneChanged, MatchFromZone: true, FromZone: zone.Battlefield,
			MatchToZone: true, ToZone: zone.Exile, ReplaceToZone: zone.Graveyard,
		}}
		blitzEndStep(e, g)
		e.resolveTopOfStack(g, &TurnLog{})
		if !g.Players[game.Player1].Graveyard.Contains(card) ||
			!moveCardBetweenZones(g, game.Player1, card, zone.Graveyard, zone.Exile) {
			t.Fatal("expected the replaced Warp move and then an independent exile")
		}
		g.Turn.TurnNumber++
		if canCastFromZoneByRuleEffect(g, game.Player1, card, zone.Exile, game.FaceFront) {
			t.Fatal("replaced exile left a dormant permission that activated during an unrelated exile")
		}
	})
}
