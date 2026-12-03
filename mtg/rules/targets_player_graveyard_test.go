package rules

import (
	"slices"
	"testing"

	"github.com/natefinch/council4/mtg/game"
	"github.com/natefinch/council4/mtg/game/action"
	"github.com/natefinch/council4/mtg/game/cost"
	"github.com/natefinch/council4/mtg/game/mana"
	"github.com/natefinch/council4/mtg/game/types"
	"github.com/natefinch/council4/mtg/game/zone"
	"github.com/natefinch/council4/opt"
)

func playerGraveyardTargetSpell() *game.CardDef {
	return &game.CardDef{CardFace: game.CardFace{
		Name:     "Linked graveyard targeting fixture",
		Types:    []types.Card{types.Instant},
		ManaCost: opt.Val(cost.Mana{cost.O(1), cost.G}),
		StaticAbilities: []game.StaticAbility{{
			KeywordAbilities: []game.KeywordAbility{game.FlashbackKeyword{Cost: cost.Mana{cost.G}}},
		}},
		SpellAbility: opt.Val(game.Mode{
			Targets: []game.TargetSpec{
				{MinTargets: 1, MaxTargets: 1, Allow: game.TargetAllowPlayer},
				{MaxTargets: 2, Allow: game.TargetAllowCard, TargetZone: zone.Graveyard, GraveyardOfPreviousTargetPlayer: true},
			},
			Sequence: []game.Instruction{
				{Primitive: game.GainLife{Player: game.TargetPlayerReference(0), Amount: game.Fixed(1)}},
				{Primitive: game.MoveCard{Card: game.CardReference{Kind: game.CardReferenceTarget}, FromZone: zone.Graveyard, Destination: zone.Hand}},
				{Primitive: game.MoveCard{Card: game.CardReference{Kind: game.CardReferenceTarget, TargetIndex: 1}, FromZone: zone.Graveyard, Destination: zone.Hand}},
			},
		}.Ability()),
	}}
}

func TestLinkedGraveyardTargetsCast(t *testing.T) {
	for _, from := range []zone.Type{zone.Hand, zone.Graveyard} {
		t.Run(from.String(), func(t *testing.T) {
			g := game.NewGame([game.NumPlayers]game.PlayerConfig{})
			engine := NewEngine(nil)
			setMainPhasePriority(g, game.Player1)
			g.Players[game.Player1].ManaPool.Add(mana.G, 1)
			var cast action.Action
			def := playerGraveyardTargetSpell()
			card := &game.CardDef{CardFace: game.CardFace{Name: "Graveyard card"}}
			own := currentCardTarget(t, g, addCardToGraveyard(g, game.Player1, card))
			first := currentCardTarget(t, g, addCardToGraveyard(g, game.Player2, card))
			second := currentCardTarget(t, g, addCardToGraveyard(g, game.Player2, card))
			if from == zone.Hand {
				g.Players[game.Player1].ManaPool.Add(mana.C, 1)
				cast = action.CastSpell(addCardToHand(g, game.Player1, def), nil, 0, nil)
			} else {
				cast = action.CastSpellFromZone(addCardToGraveyard(g, game.Player1, def), from, nil, 0, nil)
			}
			payload, _ := cast.CastSpellPayload()
			player := game.PlayerTarget(game.Player2)
			withTargets := func(targets ...game.Target) action.Action {
				payload.Targets = append([]game.Target{player}, targets...)
				return action.AnnounceSpell(payload)
			}
			legal := engine.legalActions(g, game.Player1)
			for _, illegal := range []action.Action{withTargets(own), withTargets(first, own)} {
				if containsAction(legal, illegal) || engine.applyAction(g, game.Player1, illegal) {
					t.Fatal("cast offered or accepted a target in the wrong graveyard")
				}
			}
			if !containsAction(legal, withTargets()) {
				t.Fatal("cast did not offer zero card targets")
			}
			zero := g.Clone()
			life := zero.Players[game.Player2].Life
			if !engine.applyAction(zero, game.Player1, withTargets()) {
				t.Fatal("zero-card cast was rejected")
			}
			engine.resolveTopOfStack(zero, &TurnLog{})
			if zero.Players[game.Player2].Life != life+1 || !zero.Players[game.Player2].Graveyard.Contains(first.CardID) {
				t.Fatal("zero-card cast did not resolve with only the player target")
			}
			if !containsAction(legal, withTargets(first, second)) || !engine.applyAction(g, game.Player1, withTargets(first, second)) {
				t.Fatal("cast did not offer and accept two cards from the targeted player's graveyard")
			}
			engine.resolveTopOfStack(g, &TurnLog{})
			if !g.Players[game.Player2].Hand.Contains(first.CardID) || !g.Players[game.Player2].Hand.Contains(second.CardID) {
				t.Fatal("matching graveyard targets did not resolve")
			}
			if from == zone.Graveyard && !g.Players[game.Player1].Exile.Contains(payload.CardID) {
				t.Fatal("flashback spell did not exile after resolution")
			}
		})
	}
}

func TestLinkedGraveyardTargetsRetargetCanKeepAlreadyIllegalCard(t *testing.T) {
	g := game.NewGame([game.NumPlayers]game.PlayerConfig{})
	def := playerGraveyardTargetSpell()
	card := currentCardTarget(t, g, addCardToGraveyard(g, game.Player2, &game.CardDef{CardFace: game.CardFace{Name: "Graveyard card"}}))
	if !moveCardBetweenZones(g, game.Player2, card.CardID, zone.Graveyard, zone.Exile) ||
		!moveCardBetweenZones(g, game.Player2, card.CardID, zone.Exile, zone.Graveyard) {
		t.Fatal("could not replace the original target incarnation")
	}
	specs := stackObjectSpecs{def: def, specs: spellTargetSpecs(def, nil, game.CastBranch{})}
	want := []game.Target{game.PlayerTarget(game.Player3), card}
	choices := retargetChoices(g, game.Player1, specs, game.Event{}, []game.Target{game.PlayerTarget(game.Player2), card}, []int{1, 1}, 0, game.RetargetChooseNewTargets)
	if !slices.ContainsFunc(choices.choices, func(choice []game.Target) bool { return slices.Equal(choice, want) }) {
		t.Fatal("choosing a new player must allow retaining the original, already illegal card incarnation")
	}
}

func TestLinkedGraveyardTargetsResolution(t *testing.T) {
	g := game.NewGame([game.NumPlayers]game.PlayerConfig{})
	engine := NewEngine(nil)
	def := playerGraveyardTargetSpell()
	card := &game.CardDef{CardFace: game.CardFace{Name: "Graveyard card"}}
	first := currentCardTarget(t, g, addCardToGraveyard(g, game.Player2, card))
	second := currentCardTarget(t, g, addCardToGraveyard(g, game.Player2, card))
	other := currentCardTarget(t, g, addCardToGraveyard(g, game.Player3, card))
	player := game.PlayerTarget(game.Player2)
	specs := spellTargetSpecs(def, nil, game.CastBranch{})
	counts := []int{1, 2}

	// A mismatched card is illegal independently of the other card in its spec.
	checked := rescreenTargetsAtResolution(g, game.Player1, def, 0, game.Event{}, 0, specs, []game.Target{player, first, other}, counts)
	if !checked.valid || !checked.anyLegal || !slices.Equal(checked.targets, []game.Target{player, first, game.DeferredTargetFrom(other)}) {
		t.Fatalf("mismatched card rescreened as %+v", checked)
	}
	applyPlayerRuleEffect(engine, g, game.Player2, game.RuleEffectPlayerHexproof)
	checked = rescreenTargetsAtResolution(g, game.Player1, def, 0, game.Event{}, 0, specs, []game.Target{player, first, second}, counts)
	if !checked.valid || !checked.anyLegal || !slices.Equal(checked.targets, []game.Target{game.DeferredTargetFrom(player), first, second}) {
		t.Fatalf("player hexproof should not invalidate the graveyard's card targets: %+v", checked)
	}
}

func TestLinkedGraveyardTargetsCopiesAndCloneReplay(t *testing.T) {
	for _, route := range []string{"copy", "storm"} {
		t.Run(route, func(t *testing.T) {
			g := game.NewGame([game.NumPlayers]game.PlayerConfig{})
			engine := NewEngine(nil)
			setMainPhasePriority(g, game.Player1)
			g.Players[game.Player1].ManaPool.Add(mana.G, 1)
			g.Players[game.Player1].ManaPool.Add(mana.C, 1)
			card := &game.CardDef{CardFace: game.CardFace{Name: "Graveyard card"}}
			originalTarget := currentCardTarget(t, g, addCardToGraveyard(g, game.Player2, card))
			newTarget := currentCardTarget(t, g, addCardToGraveyard(g, game.Player3, card))
			def := playerGraveyardTargetSpell()
			if route == "storm" {
				def.StaticAbilities = append(def.StaticAbilities, game.StormStaticBody)
				prior := addCardToHand(g, game.Player1, simpleGainLifeInstant("Prior spell"))
				if !engine.applyAction(g, game.Player1, action.CastSpell(prior, nil, 0, nil)) {
					t.Fatal("could not cast prior spell for storm")
				}
				engine.resolveTopOfStack(g, &TurnLog{})
			}
			spell := addCardToHand(g, game.Player1, def)
			if !engine.applyAction(g, game.Player1, action.CastSpell(spell, []game.Target{game.PlayerTarget(game.Player2), originalTarget}, 0, nil)) {
				t.Fatal("original cast failed")
			}
			if route == "storm" {
				engine.putTriggeredAbilitiesOnStack(g)
			} else {
				original, _ := g.Stack.Peek()
				addEffectSpellToStack(g, game.Player1, game.CopyStackObject{
					Object: game.TargetStackObjectReference(0), MayChooseNewTargets: true,
				}, []game.Target{game.StackObjectTarget(original.ID)})
			}
			want := []game.Target{game.PlayerTarget(game.Player3), newTarget}
			castCount := spellCastEventCount(g)
			for _, state := range []*game.Game{g.Clone(), g} {
				agent := &authoredCopyChoiceAgent{choose: func(request game.ChoiceRequest) []int {
					selected := -1
					for _, option := range request.Options {
						if len(option.Targets) != 2 {
							continue
						}
						player, card := option.Targets[0], option.Targets[1]
						if player.PlayerID == game.Player3 && card.CardID == originalTarget.CardID {
							t.Fatal("retarget offered changing the player while retaining a newly illegal card target")
						}
						if player == want[0] && card.CardID == newTarget.CardID {
							selected = option.Index
						}
					}
					if selected >= 0 {
						return []int{selected}
					}
					return request.DefaultSelection
				}}
				engine.resolveTopOfStackWithChoices(state, [game.NumPlayers]PlayerAgent{game.Player1: agent}, &TurnLog{})
				copyObj, ok := state.Stack.Peek()
				if !ok || !copyObj.Copy || !slices.Equal(copyObj.Targets, want) || spellCastEventCount(state) != castCount {
					t.Fatalf("copy did not retain the chosen linked targets without casting: %+v", copyObj)
				}
				engine.resolveTopOfStack(state, &TurnLog{})
				if !state.Players[game.Player3].Hand.Contains(newTarget.CardID) || !state.Players[game.Player2].Graveyard.Contains(originalTarget.CardID) {
					t.Fatal("copy did not resolve against the new linked targets independently of the original")
				}
			}
		})
	}
}

func TestLinkedGraveyardTargetsCastFreeCardCopy(t *testing.T) {
	g := game.NewGame([game.NumPlayers]game.PlayerConfig{})
	engine := NewEngine(nil)
	scepter := addCombatPermanent(g, game.Player1, isochronScepterDef())
	obj := activatedObjFor(scepter)
	exiled := addExiledInstant(g, game.Player1, playerGraveyardTargetSpell())
	imprintLink(g, obj, exiled)
	card := &game.CardDef{CardFace: game.CardFace{Name: "Graveyard card"}}
	valid := addCardToGraveyard(g, game.Player2, card)
	invalid := addCardToGraveyard(g, game.Player3, card)
	agent := &authoredCopyChoiceAgent{choose: func(request game.ChoiceRequest) []int {
		if request.Prompt == "Choose the number of targets." {
			for _, option := range request.Options {
				if option.Label == "1" {
					return []int{option.Index}
				}
			}
		}
		selected := -1
		for _, option := range request.Options {
			for _, target := range option.Targets {
				if target.Kind == game.TargetCard && target.CardID == invalid {
					t.Fatal("free card copy offered a card outside the targeted player's graveyard")
				}
				if target.Kind == game.TargetPlayer && target.PlayerID == game.Player2 ||
					target.Kind == game.TargetCard && target.CardID == valid {
					selected = option.Index
				}
			}
		}
		if selected >= 0 {
			return []int{selected}
		}
		return request.DefaultSelection
	}}
	engine.resolveAbilityContentWithChoices(g, obj, imprintCopyCastAbility(), [game.NumPlayers]PlayerAgent{game.Player1: agent}, &TurnLog{})
	if spellCastEventCount(g) != 1 || g.Stack.Size() != 1 {
		t.Fatal("free cast of copied card did not produce a cast event and stack object")
	}
	engine.resolveTopOfStack(g, &TurnLog{})
	if !g.Players[game.Player2].Hand.Contains(valid) || !g.Players[game.Player1].Exile.Contains(exiled) {
		t.Fatal("free cast did not move the matching target while leaving the original card exiled")
	}
}
