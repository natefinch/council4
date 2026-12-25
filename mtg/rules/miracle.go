package rules

import (
	"slices"

	"github.com/natefinch/council4/mtg/game"
	"github.com/natefinch/council4/mtg/game/action"
	"github.com/natefinch/council4/mtg/game/cost"
	"github.com/natefinch/council4/mtg/game/id"
	"github.com/natefinch/council4/mtg/game/zone"
	"github.com/natefinch/council4/opt"
)

var miracleCastAbility = &game.TriggeredAbility{
	Text:    "When you reveal this card for its miracle ability, you may cast it for its miracle cost.",
	Content: game.Mode{}.Ability(),
}

func (e *Engine) offerMiracleReveal(g *game.Game, draw game.Event, agents [game.NumPlayers]PlayerAgent, log *TurnLog) {
	if draw.PlayerEventOrdinalThisTurn != 1 {
		return
	}
	card, ok := g.GetCardInstance(draw.CardID)
	if !ok || card.ZoneVersion != draw.CardZoneVersion || !card.Def.MiracleCost.Exists ||
		!g.Players[draw.Player].Hand.Contains(card.ID) {
		return
	}
	request := mayChoiceRequest(draw.Player, "Reveal the drawn card for miracle?")
	request.Subject = cardChoiceInfo(g, card.ID)
	request.Private = true
	request.DefaultSelection = []int{0}
	// Even the existence of the choice is private until the player reveals.
	if selected := e.chooseUnloggedChoice(g, agents, request, log); selected[0] != 1 {
		return
	}

	g.MiracleRevealScopes = append(g.MiracleRevealScopes, game.ZoneCardSnapshot{CardID: card.ID, ZoneVersion: card.ZoneVersion})
	emitEvent(g, game.Event{
		Kind: game.EventCardRevealed, Player: draw.Player, Controller: draw.Player, FromZone: zone.Hand,
		CardID: card.ID, CardZoneVersion: card.ZoneVersion,
		Announcement: true, Unidentified: true, RevealedCardDef: card.Def,
		TriggeredAbilities: []game.EventTriggeredAbility{{
			Controller: draw.Player, SourceID: card.ID, SourceCardID: card.ID,
			SourceZone: zone.Hand, SourceZoneVersion: card.ZoneVersion, Ability: miracleCastAbility,
			Miracle: true, TriggerMultiplierCaptured: true,
		}},
	})
}

// Keep pending reveals through trigger ordering choices, then let the original
// stack object own the window. If the trigger never stacks, the reveal ends.
func finishPendingMiracleReveals(g *game.Game, events []game.Event) {
	if len(g.MiracleRevealScopes) == 0 {
		return
	}
	for _, event := range events {
		if event.Kind == game.EventCardRevealed && slices.ContainsFunc(event.TriggeredAbilities, func(trigger game.EventTriggeredAbility) bool {
			return trigger.Miracle
		}) {
			endMiracleReveal(g, game.ZoneCardSnapshot{CardID: event.CardID, ZoneVersion: event.CardZoneVersion})
		}
	}
}

func endMiracleReveal(g *game.Game, reveal game.ZoneCardSnapshot) {
	if i := slices.Index(g.MiracleRevealScopes, reveal); i >= 0 {
		g.MiracleRevealScopes = slices.Delete(g.MiracleRevealScopes, i, i+1)
	}
}

func miracleSource(obj *game.StackObject) game.ZoneCardSnapshot {
	return game.ZoneCardSnapshot{CardID: obj.SourceCardID, ZoneVersion: obj.SourceZoneVersion}
}

func miracleHandCard(g *game.Game, reveal game.ZoneCardSnapshot) (*game.CardInstance, bool) {
	card, ok := g.GetCardInstance(reveal.CardID)
	if !ok || card.ZoneVersion != reveal.ZoneVersion {
		return nil, false
	}
	owner, ok := playerByID(g, card.Owner)
	return card, ok && owner.Hand.Contains(card.ID)
}

func revealedMiracleCards(g *game.Game, player game.PlayerID) []id.ID {
	if len(g.MiracleRevealScopes) == 0 && g.Stack.IsEmpty() {
		return nil
	}
	var cards []id.ID
	add := func(reveal game.ZoneCardSnapshot) {
		if card, ok := miracleHandCard(g, reveal); ok && card.Owner == player && !slices.Contains(cards, card.ID) {
			cards = append(cards, card.ID)
		}
	}
	for _, reveal := range g.MiracleRevealScopes {
		add(reveal)
	}
	for object := range g.Stack.Iter {
		if object.Miracle && !object.Copy {
			add(miracleSource(object))
		}
	}
	return cards
}

func (e *Engine) resolveMiracleTrigger(g *game.Game, obj *game.StackObject, agents [game.NumPlayers]PlayerAgent, log *TurnLog) string {
	reveal := miracleSource(obj)
	card, ok := miracleHandCard(g, reveal)
	if !ok {
		return "resolved"
	}
	// The Engine pops the ability to resolve it. It still maintains the
	// reveal until the resolution ends or the linked card leaves its hand.
	if !obj.Copy {
		g.MiracleRevealScopes = append(g.MiracleRevealScopes, reveal)
		defer endMiracleReveal(g, reveal)
	}
	def := obj.TriggerEvent.RevealedCardDef
	if def == nil || !def.MiracleCost.Exists || castFromZoneProhibited(g, obj.Controller, zone.Hand) ||
		!freeCastFaceCastable(g, obj.Controller, card.ID, card.Def) {
		return "resolved"
	}
	holder := g.Players[card.Owner]
	cast := action.CastSpellAction{CardID: card.ID, SourceZone: zone.Hand}
	request := priorityCastRequest(obj.Controller, card.Def, zone.Hand, cast, nil, nil)
	request.Alternative = opt.Val(cost.Alternative{Label: "Miracle", ManaCost: def.MiracleCost})
	proposed := &game.StackObject{Kind: game.StackSpell, SourceID: card.ID, SourceZone: zone.Hand, Controller: obj.Controller}
	if len(e.resolutionSpellChoices(priorityCastView(g, proposed, holder.ID), cast, request, true)) == 0 {
		return "resolved"
	}
	consent := mayChoiceRequest(obj.Controller, "Cast the card for its miracle cost "+def.MiracleCost.Val.String()+"?")
	consent.DefaultSelection = []int{0}
	if answer := e.chooseChoice(g, agents, consent, log); answer[0] != 1 {
		return "declined"
	}
	e.resolutionSpell(g, holder, card, cast, request, freeCastSpell{}, true, agents, log)
	return "resolved"
}
