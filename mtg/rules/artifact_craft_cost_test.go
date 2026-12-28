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
	"github.com/natefinch/council4/mtg/rules/payment"
	"github.com/natefinch/council4/opt"
)

// Source review: pinned Oracle corpus SHA-256
// 6da9ced0e19bd384771ab8f14051cc45a8dc90302082b875fa6e039d2399a1b4,
// Oteclan Landmark // Oteclan Levitator (Oracle
// 2420828e-b886-42d3-81ba-8ee81b6e1eb8, printing
// 099a1d1c-72ba-468e-9385-8f93e1fce001): front face says “When this artifact
// enters, scry 2. Craft with artifact {2}{W} ({2}{W}, Exile this artifact,
// Exile another artifact you control or an artifact card from your graveyard:
// Return this card transformed under its owner's control. Craft only as a
// sorcery.)”; back-face Oracle text is “Flying\nWhenever this creature
// attacks, target attacking creature without flying gains flying until end of
// turn.”
// Retrieved four WotC rulings, all dated 2023-11-10, from
// https://api.scryfall.com/cards/099a1d1c-72ba-468e-9385-8f93e1fce001/rulings.
// The ruling on multiple materials confirms that battlefield permanents and
// graveyard cards may be mixed; the other rulings address used-to-craft links,
// tokens, and copies.
// Official Comprehensive Rules effective 2026-11-06, linked by
// https://magic.wizards.com/en/rules:
// https://media.wizards.com/2026/downloads/MagicCompRules%2020261106.txt.
// Sections 702.167a-b require paying {2}{W}, exiling this permanent, and
// choosing the artifact material among controlled permanents and/or graveyard
// cards; “artifact” without “card” includes either zone. Sections 307.5 and
// 602.5d require priority in the active player's main phase with an empty
// stack. Sections 118.3, 602.2b and 601.2f,h require full payment before
// resolution. Sections 400.7, 701.13a, 712.6d and 712.11a cover exile and
// return as a new permanent with the back face up. These are Engine payment
// probes, not complete card definitions or registration scenarios.

// Source review: pinned Oracle corpus SHA-256
// 6da9ced0e19bd384771ab8f14051cc45a8dc90302082b875fa6e039d2399a1b4,
// Idol of the Deep King // Sovereign's Macuahuitl (Oracle
// e7ba349e-b9c1-4373-b79f-755688138b7c, printing
// d1d8d8ef-c8b2-4e7c-89e4-b381dff20584): front face has flash, an enter
// trigger that deals 2 damage to any target, and “Craft with artifact {2}{R}
// ({2}{R}, Exile this artifact, Exile another artifact you control or an
// artifact card from your graveyard: Return this card transformed under its
// owner's control. Craft only as a sorcery.)”; back-face Oracle text is “When
// this Equipment enters, attach it to target creature you control. Equipped
// creature gets +2/+0. Equip {2} ({2}: Attach to target creature you control.
// Equip only as a sorcery.)”
// Retrieved four WotC rulings, all dated 2023-11-10, from
// https://api.scryfall.com/cards/d1d8d8ef-c8b2-4e7c-89e4-b381dff20584/rulings.
// The ruling on multiple materials confirms that battlefield permanents and
// graveyard cards may be mixed; the other rulings address used-to-craft links,
// tokens, and copies.
// Official Comprehensive Rules effective 2026-11-06, linked by
// https://magic.wizards.com/en/rules:
// https://media.wizards.com/2026/downloads/MagicCompRules%2020261106.txt.
// Sections 702.167a-b require paying {2}{R}, exiling this permanent, and
// choosing the artifact material among controlled permanents and/or graveyard
// cards; “artifact” without “card” includes either zone. Sections 307.5 and
// 602.5d require priority in the active player's main phase with an empty
// stack. Sections 118.3, 602.2b and 601.2f,h require full payment before
// resolution. Sections 400.7, 701.13a, 712.6d and 712.11a cover exile and
// return as a new permanent with the back face up. These are Engine payment
// probes, not complete card definitions or registration scenarios.

const craftMaterialPrompt = "Exile artifact material"

func artifactCraftCostProbe(frontName, backName string, coloredCost cost.Symbol) *game.CardDef {
	front := game.CardFace{
		Name:     frontName,
		ManaCost: opt.Val(cost.Mana{cost.O(1)}),
		Types:    []types.Card{types.Artifact},
		ActivatedAbilities: []game.ActivatedAbility{{
			Text: "Craft with artifact",
			ManaCost: opt.Val(cost.Mana{
				cost.O(2),
				coloredCost,
			}),
			Timing: game.SorceryOnly,
			AdditionalCosts: []cost.Additional{
				{
					Kind:   cost.AdditionalExileSource,
					Source: zone.Battlefield,
					Amount: 1,
				},
				{
					Kind:               cost.AdditionalExile,
					Text:               craftMaterialPrompt,
					Source:             zone.Battlefield,
					IncludeGraveyard:   true,
					Amount:             1,
					MatchPermanentType: true,
					PermanentType:      types.Artifact,
					ExcludeSource:      true,
				},
			},
			Content: game.Mode{Sequence: []game.Instruction{{
				Primitive: game.PutOnBattlefield{
					Source:            game.CardBattlefieldSource(game.CardReference{Kind: game.CardReferenceSource}),
					Recipient:         opt.Val(game.ObjectOwnerReference(game.SourcePermanentReference())),
					LinkedReturnZones: []zone.Type{zone.Exile},
					EntryTransformed:  true,
				},
			}}}.Ability(),
		}},
	}
	return &game.CardDef{
		CardFace: front,
		Layout:   game.LayoutTransform,
		Back: opt.Val(game.CardFace{
			Name:  backName,
			Types: []types.Card{types.Artifact},
		}),
	}
}

func craftMaterial(name string, typ types.Card) *game.CardDef {
	return &game.CardDef{CardFace: game.CardFace{Name: name, Types: []types.Card{typ}}}
}

func assertCraftCanUseControlledArtifact(t *testing.T, def *game.CardDef, colored mana.Color) {
	t.Helper()

	g, engine := game.NewGame([game.NumPlayers]game.PlayerConfig{}), NewEngine(nil)
	setMainPhasePriority(g, game.Player1)
	source := addCombatPermanent(g, game.Player2, def)
	source.Controller = game.Player1
	material := addCombatPermanent(g, game.Player2, craftMaterial("Controlled Artifact Material", types.Artifact))
	material.Controller = game.Player1
	g.Players[game.Player1].ManaPool.Add(mana.C, 2)
	g.Players[game.Player1].ManaPool.Add(colored, 1)

	activate := action.ActivateAbility(source.ObjectID, def.ActivatedAbilityIndex(0), nil, 0)
	if !containsAction(engine.legalActions(g, game.Player1), activate) {
		t.Fatal("craft was not offered with a controlled artifact available; expected the battlefield material branch to be payable")
	}
	if !engine.applyAction(g, game.Player1, activate) {
		t.Fatal("craft activation was offered but could not pay its battlefield material cost")
	}
	if owner := g.Players[game.Player2]; !owner.Exile.Contains(source.CardInstanceID) || !owner.Exile.Contains(material.CardInstanceID) {
		t.Fatal("activation did not exile both source and controlled artifact in their owner's exile")
	}
	assertCraftPaidAndReturns(t, g, engine, source)
}

func assertCraftPaidAndReturns(t *testing.T, g *game.Game, engine *Engine, source *game.Permanent) {
	t.Helper()
	if g.Stack.Size() != 1 || !g.Players[game.Player1].ManaPool.IsEmpty() ||
		permanentForCard(g, source.CardInstanceID) != nil || countEventsOfKind(g.Events, game.EventPermanentSacrificed) != 0 {
		t.Fatal("craft must spend mana and exile its source before resolution, without sacrifice")
	}
	engine.resolveTopOfStack(g, &TurnLog{})
	returned := permanentForCard(g, source.CardInstanceID)
	if returned == nil || returned.ObjectID == source.ObjectID || returned.Face != game.FaceBack ||
		effectiveController(g, returned) != source.Owner || g.Players[source.Owner].Exile.Contains(source.CardInstanceID) {
		t.Fatalf("source did not return as a new transformed permanent under its owner: %+v", returned)
	}
}

func TestOteclanLandmarkCraftCanExileControlledArtifact(t *testing.T) {
	assertCraftCanUseControlledArtifact(t,
		artifactCraftCostProbe("Oteclan Landmark", "Oteclan Levitator", cost.W),
		mana.W,
	)
}

func TestIdolOfTheDeepKingCraftCanExileControlledArtifact(t *testing.T) {
	assertCraftCanUseControlledArtifact(t,
		artifactCraftCostProbe("Idol of the Deep King", "Sovereign's Macuahuitl", cost.R),
		mana.R,
	)
}

func TestAdditionalExileCraftMaterialChoice(t *testing.T) {
	for _, amount := range []int{1, 2} {
		name := "graveyard_choice_and_replay"
		if amount == 2 {
			name = "mixed_origins_in_one_component"
		}
		t.Run(name, func(t *testing.T) {
			g, engine := mainPhaseGame(game.Player1), NewEngine(nil)
			setMainPhasePriority(g, game.Player1)
			def := artifactCraftCostProbe("Craft payment fixture", "Craft back face", cost.R)
			def.ActivatedAbilities[0].AdditionalCosts[1].Amount = amount
			source := addCombatPermanent(g, game.Player1, def)
			artifact := craftMaterial("Artifact", types.Artifact)
			otherPermanent := addCombatPermanent(g, game.Player1, artifact)
			token, ok := createTokenPermanent(g, game.Player1, artifact)
			if !ok {
				t.Fatal("could not create artifact token fixture")
			}
			graveyard := addCardToGraveyard(g, game.Player1, artifact)
			addCardToGraveyard(g, game.Player2, artifact)
			addCombatPermanent(g, game.Player2, artifact)
			addCombatPermanent(g, game.Player1, craftMaterial("Creature permanent", types.Creature))
			addCardToGraveyard(g, game.Player1, craftMaterial("Creature card", types.Creature))
			addCardToHand(g, game.Player1, artifact)
			addCombatPermanent(g, game.Player1, artifact).PhasedOut = true
			payer := g.Players[game.Player1]
			payer.ManaPool.Add(mana.C, 2)
			payer.ManaPool.Add(mana.R, 1)
			want := []id.ID{graveyard, token.ObjectID}
			prompts := 0
			agent := &authoredCopyChoiceAgent{choose: func(req game.ChoiceRequest) []int {
				if req.Kind != game.ChoicePayment || req.Prompt != craftMaterialPrompt {
					return req.DefaultSelection
				}
				expected := []id.ID{otherPermanent.ObjectID, token.ObjectID, graveyard}
				if prompts == 1 {
					expected = expected[:2]
				}
				if prompts >= amount || req.Private || len(req.Options) != len(expected) {
					t.Fatalf("material choices were not exactly the public eligible objects: %+v", req)
				}
				var choice []int
				for _, opt := range req.Options {
					var object id.ID
					if len(opt.Targets) == 1 {
						object = opt.Targets[0].PermanentID
					} else if opt.Card.Exists {
						object = opt.Card.Val.CardID
					}
					if !slices.Contains(expected, object) {
						t.Fatalf("unexpected material %v: %+v", object, opt)
					}
					if object == want[prompts] {
						choice = []int{opt.Index}
					}
				}
				if choice == nil {
					t.Fatalf("material %v was not offered", want[prompts])
				}
				prompts++
				return choice
			}}
			activate := action.ActivateAbility(source.ObjectID, def.ActivatedAbilityIndex(0), nil, 0)
			replay, log := g.Clone(), &TurnLog{}
			if !containsAction(engine.legalActions(g, game.Player1), activate) ||
				!engine.applyActionWithChoices(g, game.Player1, activate, reboundKickerAgents(agent), log) ||
				prompts != amount ||
				!engine.applyActionWithChoices(replay, game.Player1, activate, replayAgentsFromTurnLog(log), &TurnLog{}) {
				t.Fatal("craft could not offer, pay and replay the chosen materials")
			}
			for _, branch := range []*game.Game{g, replay} {
				paid := branch.Players[game.Player1]
				_, tokenLive := permanentByObjectID(branch, token.ObjectID)
				if !paid.Exile.Contains(source.CardInstanceID) || !paid.Exile.Contains(graveyard) ||
					permanentForCard(branch, otherPermanent.CardInstanceID) == nil || tokenLive != (amount == 1) {
					t.Fatal("exile payment or replay moved the wrong objects")
				}
				if amount == 2 {
					assertCraftMaterialBatch(t, branch, token.ObjectID, graveyard)
				}
				assertCraftPaidAndReturns(t, branch, engine, source)
			}
		})
	}
}

func assertCraftMaterialBatch(t *testing.T, g *game.Game, token, card id.ID) {
	t.Helper()
	var battlefieldBatch, graveyardBatch id.ID
	for _, event := range g.Events {
		if event.Kind != game.EventZoneChanged || event.ToZone != zone.Exile {
			continue
		}
		if event.FromZone == zone.Battlefield && event.PermanentID == token {
			battlefieldBatch = event.SimultaneousID
		}
		if event.FromZone == zone.Graveyard && event.CardID == card {
			graveyardBatch = event.SimultaneousID
		}
	}
	if battlefieldBatch == 0 || battlefieldBatch != graveyardBatch {
		t.Fatalf("mixed materials must leave in one batch: battlefield=%v graveyard=%v", battlefieldBatch, graveyardBatch)
	}
}

func TestAdditionalExileCraftRejectsUnpayableActivation(t *testing.T) {
	for _, tc := range []struct {
		name        string
		hasMana     bool
		hasMaterial bool
	}{
		{name: "source_is_not_another_material", hasMana: true},
		{name: "material_does_not_replace_mana", hasMaterial: true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			g, engine := mainPhaseGame(game.Player1), NewEngine(nil)
			setMainPhasePriority(g, game.Player1)
			def := artifactCraftCostProbe("Craft payment fixture", "Craft back face", cost.R)
			source := addCombatPermanent(g, game.Player1, def)
			payer := g.Players[game.Player1]
			payer.ManaPool.Add(mana.C, 2)
			if tc.hasMana {
				payer.ManaPool.Add(mana.R, 1)
			}
			if tc.hasMaterial {
				addCardToGraveyard(g, game.Player1, craftMaterial("Artifact", types.Artifact))
			}
			initialMana, initialGraveyard := payer.ManaPool.Total(), payer.Graveyard.Size()
			activate := action.ActivateAbility(source.ObjectID, def.ActivatedAbilityIndex(0), nil, 0)
			if containsAction(engine.legalActions(g, game.Player1), activate) || engine.applyAction(g, game.Player1, activate) {
				t.Fatal("unpayable activation was offered or accepted")
			}
			if payer.ManaPool.Total() != initialMana || g.Stack.Size() != 0 || payer.Exile.Size() != 0 ||
				permanentForCard(g, source.CardInstanceID) != source || payer.Graveyard.Size() != initialGraveyard {
				t.Fatal("failed activation partially paid its cost")
			}
		})
	}
}

func TestAdditionalExileCraftRejectsStaleMaterial(t *testing.T) {
	for _, origin := range []zone.Type{zone.Battlefield, zone.Graveyard} {
		t.Run(origin.String(), func(t *testing.T) {
			g, engine := mainPhaseGame(game.Player1), NewEngine(nil)
			def := artifactCraftCostProbe("Craft payment fixture", "Craft back face", cost.R)
			source := addCombatPermanent(g, game.Player1, def)
			payer := g.Players[game.Player1]
			payer.ManaPool.Add(mana.C, 2)
			payer.ManaPool.Add(mana.R, 1)
			artifact := craftMaterial("Artifact", types.Artifact)
			var object id.ID
			var stale func()
			if origin == zone.Battlefield {
				material := addCombatPermanent(g, game.Player1, artifact)
				object = material.ObjectID
				stale = func() { material.Controller = game.Player2 }
			} else {
				object = addCardToGraveyard(g, game.Player1, artifact)
				stale = func() {
					if !moveCardBetweenZones(g, game.Player1, object, zone.Graveyard, zone.Exile) ||
						!moveCardBetweenZones(g, game.Player1, object, zone.Exile, zone.Graveyard) {
						t.Fatal("could not replace graveyard card with a new incarnation")
					}
				}
			}
			addCardToGraveyard(g, game.Player1, artifact)
			body := def.ActivatedAbilities[0]
			request := payment.ForAbility(payment.AbilityRequest{PlayerID: game.Player1, Source: source, ManaCost: body.ManaCost, AdditionalCosts: body.AdditionalCosts})
			plan := requireCompletePayment(t, g, request, payment.Partial{Components: map[int]payment.ComponentChoice{
				1: {Objects: []id.ID{object}, Finished: true},
			}})
			stale()
			if _, ok, _ := engine.PaymentPlanner(g).Apply(plan); ok {
				t.Fatal("stale material was accepted or replaced by an unchosen material")
			}
			if payer.ManaPool.Total() != 3 || g.Stack.Size() != 0 || payer.Exile.Size() != 0 ||
				permanentForCard(g, source.CardInstanceID) != source {
				t.Fatal("stale payment plan partially spent resources")
			}
		})
	}
}

func TestAdditionalExileCraftCombinedCosts(t *testing.T) {
	g, engine := mainPhaseGame(game.Player1), NewEngine(nil)
	setMainPhasePriority(g, game.Player1)
	def := artifactCraftCostProbe("Craft payment fixture", "Craft back face", cost.R)
	// Reserve the only graveyard artifact for the existing card-zone cost.
	// The conflicting group choice must not consume the only other artifact.
	def.ActivatedAbilities[0].AdditionalCosts = append(def.ActivatedAbilities[0].AdditionalCosts,
		cost.Additional{Kind: cost.AdditionalExile, Source: zone.Graveyard, Amount: 1, MatchCardType: true, CardType: types.Artifact},
		cost.Additional{Kind: cost.AdditionalSacrifice, Amount: 1, MatchPermanentType: true, PermanentType: types.Artifact, ChoiceGroup: 1},
		cost.Additional{Kind: cost.AdditionalPayLife, Amount: 2, ChoiceGroup: 1},
	)
	source := addCombatPermanent(g, game.Player1, def)
	artifact := craftMaterial("Artifact", types.Artifact)
	graveyard := addCardToGraveyard(g, game.Player1, artifact)
	permanent := addCombatPermanent(g, game.Player1, artifact)
	payer := g.Players[game.Player1]
	payer.ManaPool.Add(mana.C, 2)
	payer.ManaPool.Add(mana.R, 1)
	body := def.ActivatedAbilities[0]
	req := payment.ForAbility(payment.AbilityRequest{PlayerID: game.Player1, Source: source, ManaCost: body.ManaCost, AdditionalCosts: body.AdditionalCosts})
	planner := engine.PaymentPlanner(g)
	materials := planner.Options(req, payment.Partial{}, payment.Step{Kind: payment.StepComponent, Index: 1})
	groups := planner.Options(req, payment.Partial{}, payment.Step{Kind: payment.StepCostGroup, Index: 1})
	if len(materials) != 1 || !slices.Equal(materials[0].Component.Objects, []id.ID{permanent.ObjectID}) ||
		len(groups) != 1 || groups[0].Value != 4 {
		t.Fatalf("choices did not reserve both origins and exclude double payment: materials=%+v groups=%+v", materials, groups)
	}
	life := payer.Life
	activate := action.ActivateAbility(source.ObjectID, def.ActivatedAbilityIndex(0), nil, 0)
	if !engine.applyAction(g, game.Player1, activate) || payer.Life != life-2 ||
		!payer.Exile.Contains(graveyard) || !payer.Exile.Contains(permanent.CardInstanceID) {
		t.Fatal("activation did not pay the disjoint material, graveyard exile, and life costs")
	}
	assertCraftPaidAndReturns(t, g, engine, source)
}

func TestAdditionalExileCraftManaMaterial(t *testing.T) {
	t.Run("tap_then_exile", func(t *testing.T) {
		g, engine := mainPhaseGame(game.Player1), NewEngine(nil)
		setMainPhasePriority(g, game.Player1)
		def := artifactCraftCostProbe("Craft payment fixture", "Craft back face", cost.R)
		source := addCombatPermanent(g, game.Player1, def)
		ring := addCombatPermanent(g, game.Player1, registryCardDef(t, "Sol Ring"))
		g.Players[game.Player1].ManaPool.Add(mana.R, 1)
		activate := action.ActivateAbility(source.ObjectID, def.ActivatedAbilityIndex(0), nil, 0)
		if !containsAction(engine.legalActions(g, game.Player1), activate) || !engine.applyAction(g, game.Player1, activate) ||
			!g.Players[game.Player1].Exile.Contains(ring.CardInstanceID) || !ring.Tapped {
			t.Fatal("artifact that taps for mana must still be eligible for exile as a material")
		}
		assertCraftPaidAndReturns(t, g, engine, source)
	})
	t.Run("cannot_sacrifice_and_exile", func(t *testing.T) {
		g, engine := mainPhaseGame(game.Player1), NewEngine(nil)
		setMainPhasePriority(g, game.Player1)
		def := artifactCraftCostProbe("Craft payment fixture", "Craft back face", cost.R)
		source := addCombatPermanent(g, game.Player1, def)
		treasure := addTreasureTokenPermanent(g, game.Player1)
		treasure.TokenDef = testTreasureToken()
		payer := g.Players[game.Player1]
		payer.ManaPool.Add(mana.C, 1)
		payer.ManaPool.Add(mana.R, 1)
		activate := action.ActivateAbility(source.ObjectID, def.ActivatedAbilityIndex(0), nil, 0)
		if containsAction(engine.legalActions(g, game.Player1), activate) || engine.applyAction(g, game.Player1, activate) ||
			payer.ManaPool.Total() != 2 || treasure.Tapped || payer.Exile.Size() != 0 || g.Stack.Size() != 0 {
			t.Fatal("the sole material cannot also be spent on mana, and failed payment must be atomic")
		}
		payer.ManaPool.Add(mana.C, 1)
		if !engine.applyAction(g, game.Player1, activate) ||
			countEventsOfKind(g.Events, game.EventPermanentSacrificed) != 0 {
			t.Fatal("with full mana already available, Treasure must be exiled rather than sacrificed")
		}
		assertCraftPaidAndReturns(t, g, engine, source)
	})
}

// CR 118.11 and 614.6 allow a replacement to modify the exile move without
// unpaying the cost.
func TestAdditionalExileCraftBattlefieldOnlyWithReplacement(t *testing.T) {
	g, engine := mainPhaseGame(game.Player1), NewEngine(nil)
	setMainPhasePriority(g, game.Player1)
	def := artifactCraftCostProbe("Craft payment fixture", "Craft back face", cost.R)
	def.ActivatedAbilities[0].AdditionalCosts[1].IncludeGraveyard = false
	source := addCombatPermanent(g, game.Player1, def)
	artifact := craftMaterial("Artifact", types.Artifact)
	graveyard := addCardToGraveyard(g, game.Player1, artifact)
	payer := g.Players[game.Player1]
	payer.ManaPool.Add(mana.C, 2)
	payer.ManaPool.Add(mana.R, 1)
	activate := action.ActivateAbility(source.ObjectID, def.ActivatedAbilityIndex(0), nil, 0)
	if containsAction(engine.legalActions(g, game.Player1), activate) {
		t.Fatal("battlefield-only cost did not require a permanent besides the source")
	}

	material := addCombatPermanent(g, game.Player1, artifact)
	resolveInstruction(engine, g, &game.StackObject{
		Kind: game.StackActivatedAbility, Controller: game.Player1, SourceID: material.ObjectID,
	}, game.CreateReplacement{
		Object: game.SourcePermanentReference(),
		Replacement: &game.ReplacementEffect{
			MatchEvent: game.EventZoneChanged, MatchFromZone: true, FromZone: zone.Battlefield,
			MatchToZone: true, ToZone: zone.Exile, ReplaceToZone: zone.Hand,
		},
	}, nil)
	if !containsAction(engine.legalActions(g, game.Player1), activate) || !engine.applyAction(g, game.Player1, activate) ||
		!payer.Hand.Contains(material.CardInstanceID) || !payer.Graveyard.Contains(graveyard) || !payer.Exile.Contains(source.CardInstanceID) {
		t.Fatal("battlefield exile cost must use the chosen permanent and honor its replacement")
	}
	assertCraftPaidAndReturns(t, g, engine, source)
}
