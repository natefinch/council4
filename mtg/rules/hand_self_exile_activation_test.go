package rules

import (
	"slices"
	"testing"

	"github.com/natefinch/council4/mtg/game"
	"github.com/natefinch/council4/mtg/game/action"
	"github.com/natefinch/council4/mtg/game/cost"
	"github.com/natefinch/council4/mtg/game/id"
	"github.com/natefinch/council4/mtg/game/mana"
	"github.com/natefinch/council4/mtg/game/types"
	"github.com/natefinch/council4/mtg/game/zone"
	"github.com/natefinch/council4/opt"
)

// Source review: Rakish Revelers (Oracle 7db1402e-a434-45d2-9d21-9e0faeeaff10,
// printing 9c74197a-367c-40a4-9eb5-6943490bba09) has a targeted, non-mana
// ability requiring {2} and exiling itself from hand. Pinned Oracle corpus:
// 6da9ced0e19bd384771ab8f14051cc45a8dc90302082b875fa6e039d2399a1b4.
// The two WotC rulings at https://api.scryfall.com/cards/9c74197a-367c-40a4-9eb5-6943490bba09/rulings
// concern the granted mana ability's lifetime, not the activation cost.
// Official CR effective 2026-11-06, linked by https://magic.wizards.com/en/rules:
// https://media.wizards.com/2026/downloads/MagicCompRules%2020261106.txt
// 113.6b, 115.1c, 117.1b, 118.3, 602.2 and 601.2c/g/h: with priority, announce
// the ability from hand, reveal the source, choose a land and pay the whole cost.
// 113.7a, 400.7j and 608.2b: the ability is independent of its source, may
// find the incarnation exiled by its cost, and won't resolve if its only target
// is illegal. The synthetic fixture exercises that shared route, not the
// card's cast-dependent duration or enters trigger.
func handSelfExileTestCard() *game.CardDef {
	return &game.CardDef{CardFace: game.CardFace{
		Name:  "Hand Self-Exile Fixture",
		Types: []types.Card{types.Creature},
		ActivatedAbilities: []game.ActivatedAbility{{
			ManaCost:       opt.Val(cost.Mana{cost.O(2)}),
			ZoneOfFunction: zone.Hand,
			AdditionalCosts: []cost.Additional{{
				Kind: cost.AdditionalExileSource, Source: zone.Hand, Amount: 1,
			}},
			Content: game.Mode{
				Targets: []game.TargetSpec{{
					MinTargets: 1, MaxTargets: 1, Allow: game.TargetAllowPermanent,
					Selection: opt.Val(game.Selection{RequiredTypes: []types.Card{types.Land}}),
				}},
				Sequence: []game.Instruction{
					{Primitive: game.Tap{Object: game.TargetPermanentReference(0)}},
					{Primitive: game.GrantCastPermission{
						Card: game.CardReference{Kind: game.CardReferenceSource}, FromZone: zone.Exile,
						Face: game.FaceFront, Duration: game.DurationPermanent,
					}},
				},
			}.Ability(),
		}},
	}}
}

func TestHandActivatedAbilityExilesSourceAndResolves(t *testing.T) {
	g, eng := game.NewGame([game.NumPlayers]game.PlayerConfig{}), NewEngine(nil)
	setMainPhasePriority(g, game.Player2) // Not sorcery timing for Player1.
	g.Turn.PriorityPlayer = game.Player1
	def := handSelfExileTestCard()
	source := addCardToHand(g, game.Player1, def)
	other := addCardToHand(g, game.Player1, def)
	card, _ := g.GetCardInstance(source)
	handVersion := card.ZoneVersion
	landDef := &game.CardDef{CardFace: game.CardFace{Name: "Target Land", Types: []types.Card{types.Land}}}
	land := addCombatPermanent(g, game.Player2, landDef)
	secondLand := addCombatPermanent(g, game.Player2, landDef)
	nonland := addCombatPermanent(g, game.Player2, def)
	wantTarget := game.PermanentTarget(land.ObjectID)
	activate := action.ActivateAbility(source, def.ActivatedAbilityIndex(0), []game.Target{wantTarget}, 0)
	player := g.Players[game.Player1]
	player.ManaPool.Add(mana.C, 1)
	reject := func(act action.Action, wantMana int) {
		t.Helper()
		if containsAction(eng.legalActions(g, game.Player1), act) || eng.applyAction(g, game.Player1, act) {
			t.Fatal("invalid activation was offered or accepted")
		}
		if !player.Hand.Contains(source) || player.Exile.Contains(source) ||
			player.ManaPool.Amount(mana.C) != wantMana || g.Stack.Size() != 0 {
			t.Fatal("invalid activation changed payment or stack state")
		}
	}
	reject(activate, 1)
	player.ManaPool.Add(mana.C, 1)
	reject(action.ActivateAbility(source, def.ActivatedAbilityIndex(0), []game.Target{game.PermanentTarget(nonland.ObjectID)}, 0), 2)
	g.Turn.PriorityPlayer = game.Player2
	reject(activate, 2)
	g.Turn.PriorityPlayer = game.Player1

	initial := g.Clone()
	log := &TurnLog{}
	announce := func(t *testing.T, state *game.Game, agents [game.NumPlayers]PlayerAgent, log *TurnLog) {
		t.Helper()
		if !containsAction(eng.legalActions(state, game.Player1), activate) ||
			!eng.applyActionWithChoices(state, game.Player1, activate, agents, log) {
			t.Fatal("{2}, exile-from-hand activation was not offered or could not be paid")
		}
		payer := state.Players[game.Player1]
		if payer.ManaPool.Amount(mana.C) != 0 || payer.Hand.Contains(source) ||
			!payer.Exile.Contains(source) || !payer.Hand.Contains(other) {
			t.Fatal("activation did not pay both {2} and its exact source card")
		}
		obj, ok := state.Stack.Peek()
		if !ok || obj.Kind != game.StackActivatedAbility || obj.SourceID != source ||
			obj.SourceCardID != source || obj.SourceZone != zone.Hand || obj.SourceZoneVersion != handVersion ||
			!slices.Equal(obj.Targets, []game.Target{wantTarget}) || !slices.Equal(obj.ExiledAsCostIDs, []id.ID{source}) {
			t.Fatal("the stack did not preserve the activated ability's source, target and paid exile")
		}
		assertEvent(t, state.Events, game.EventCardRevealed, func(event game.Event) bool {
			return event.CardID == source && event.FromZone == zone.Hand && event.Announcement
		})
		assertNoEvent(t, state.Events, game.EventSpellCast, func(event game.Event) bool {
			return event.CardID == source
		})
	}
	announce(t, g, [game.NumPlayers]PlayerAgent{}, log)

	t.Run("copy retargets and does not repay", func(t *testing.T) {
		branch := g.Clone()
		original, _ := branch.Stack.Peek()
		copy := copyStackObject(eng, branch, original, game.PermanentTarget(secondLand.ObjectID))
		if copy == nil || !copy.Copy || copy.Kind != game.StackActivatedAbility || copy.SourceCardID != source {
			t.Fatal("the copied ability lost its original hand source")
		}
		eng.resolveTopOfStack(branch, &TurnLog{})
		first, _ := permanentByObjectID(branch, land.ObjectID)
		second, _ := permanentByObjectID(branch, secondLand.ObjectID)
		if first.Tapped || !second.Tapped || branch.Stack.Size() != 1 ||
			len(castWhileExiledPermissions(branch, source)) != 1 || !branch.Players[game.Player1].Hand.Contains(other) {
			t.Fatal("copied ability did not resolve on the exiled incarnation and new target")
		}
	})
	t.Run("exile round trip loses the source reference", func(t *testing.T) {
		branch := g.Clone()
		moveCardBetweenZones(branch, game.Player1, source, zone.Exile, zone.Graveyard)
		moveCardBetweenZones(branch, game.Player1, source, zone.Graveyard, zone.Exile)
		eng.resolveTopOfStack(branch, &TurnLog{})
		target, _ := permanentByObjectID(branch, land.ObjectID)
		if !target.Tapped || len(castWhileExiledPermissions(branch, source)) != 0 {
			t.Fatal("resolving ability found a later exile incarnation or lost its valid target")
		}
	})
	t.Run("illegal target leaves paid costs spent", func(t *testing.T) {
		branch := g.Clone()
		target, _ := permanentByObjectID(branch, land.ObjectID)
		movePermanentToZone(branch, target, zone.Graveyard)
		eng.resolveTopOfStack(branch, &TurnLog{})
		if len(castWhileExiledPermissions(branch, source)) != 0 || !branch.Players[game.Player1].Exile.Contains(source) ||
			branch.Players[game.Player1].ManaPool.Amount(mana.C) != 0 || branch.Stack.Size() != 0 {
			t.Fatal("a fizzled activation granted permission or refunded its payment")
		}
	})
	t.Run("countering leaves paid costs spent", func(t *testing.T) {
		branch := g.Clone()
		original, _ := branch.Stack.Peek()
		addEffectSpellToStack(branch, game.Player2, game.CounterObject{Object: game.TargetStackObjectReference(0)},
			[]game.Target{game.StackObjectTarget(original.ID)})
		eng.resolveTopOfStack(branch, &TurnLog{})
		target, _ := permanentByObjectID(branch, land.ObjectID)
		if target.Tapped || len(castWhileExiledPermissions(branch, source)) != 0 ||
			!branch.Players[game.Player1].Exile.Contains(source) || branch.Players[game.Player1].ManaPool.Amount(mana.C) != 0 ||
			branch.Stack.Size() != 0 {
			t.Fatal("countering the activation resolved an effect or refunded its payment")
		}
	})
	t.Run("replay and resolve", func(t *testing.T) {
		replay := initial.Clone()
		announce(t, replay, replayAgentsFromTurnLog(log), &TurnLog{})
		for _, state := range []*game.Game{g, replay} {
			eng.resolveTopOfStack(state, &TurnLog{})
			target, _ := permanentByObjectID(state, land.ObjectID)
			if !target.Tapped || len(castWhileExiledPermissions(state, source)) != 1 ||
				len(castWhileExiledPermissions(state, other)) != 0 {
				t.Fatal("resolution did not affect the announced target and the exact exiled source")
			}
		}
	})
}

func TestHandSelfExileActivationCannotFundItselfWithSource(t *testing.T) {
	g, eng := game.NewGame([game.NumPlayers]game.PlayerConfig{}), NewEngine(nil)
	setMainPhasePriority(g, game.Player1)
	def := handSelfExileTestCard()
	def.ManaAbilities = spiritGuideHandCard("Hand Mana Fixture", mana.R).ManaAbilities
	source := addCardToHand(g, game.Player1, def)
	land := addBasicLandPermanent(g, game.Player1, types.Forest)
	activate := action.ActivateAbility(source, def.ActivatedAbilityIndex(0), []game.Target{game.PermanentTarget(land.ObjectID)}, 0)
	if containsAction(eng.legalActions(g, game.Player1), activate) || eng.applyAction(g, game.Player1, activate) {
		t.Fatal("the planner allowed exiling the same card for mana and for the stack ability")
	}
	if land.Tapped || !g.Players[game.Player1].Hand.Contains(source) || g.Stack.Size() != 0 {
		t.Fatal("the impossible joint payment changed game state")
	}
	other := addCardToHand(g, game.Player1, spiritGuideHandCard("Other Hand Mana Source", mana.R))
	if !containsAction(eng.legalActions(g, game.Player1), activate) || !eng.applyAction(g, game.Player1, activate) {
		t.Fatal("a distinct hand mana source and an untapped Forest should fund the activation")
	}
	if !land.Tapped || !g.Players[game.Player1].Exile.Contains(source) || !g.Players[game.Player1].Exile.Contains(other) {
		t.Fatal("payment did not tap the Forest and exile both cards for their respective costs")
	}
}
