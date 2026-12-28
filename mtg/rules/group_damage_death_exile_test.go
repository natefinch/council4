package rules

import (
	"testing"

	"github.com/natefinch/council4/mtg/cardprogram"
	"github.com/natefinch/council4/mtg/game"
	"github.com/natefinch/council4/mtg/game/action"
	"github.com/natefinch/council4/mtg/game/cost"
	"github.com/natefinch/council4/mtg/game/counter"
	"github.com/natefinch/council4/mtg/game/id"
	"github.com/natefinch/council4/mtg/game/mana"
	"github.com/natefinch/council4/mtg/game/types"
	"github.com/natefinch/council4/mtg/game/zone"
	"github.com/natefinch/council4/opt"
)

// Source review: #1966 shared Engine fixtures, not card registrations.
// Pinned Oracle corpus 6da9ced0e19bd384771ab8f14051cc45a8dc90302082b875fa6e039d2399a1b4
// and current Scryfall Oracle agree: each damages all creatures, then exiles
// creatures dealt that damage if they would die this turn. Reviewed printings
// and their https://api.scryfall.com/cards/{printing-id}/rulings responses:
//   - Anger of the Gods, 2X2 102 (f92088c2-74c2-4e63-8a54-83d39f9d6ad6):
//     {1}{R}{R}, 3 damage; 2021-03-19 ruling: a later death for any reason counts.
//   - Yamabushi's Storm, CHK 199 (0a5a930d-ae59-47e2-9b98-f703e308b5c0):
//     {1}{R}, 1 damage; no rulings.
//   - Crush the Weak, KHM 128 (875a20c2-1d17-46ea-b4d2-3e70bc05aae3):
//     {2}{R}, 2 damage, foretell {R}; 2021-02-05 rulings confirm later deaths
//     count and foretell is a special action followed by a later alternative cast.
//
// CR effective 2026-11-06, official TXT linked at https://magic.wizards.com/en/rules:
// https://media.wizards.com/2026/downloads/MagicCompRules%2020261106.txt.
// Read 608.2c,f (ordered instructions and simultaneous damage), 120.4b–d, 120.8,
// 614.9 and 615.6 (actual positive damage to the final recipients), 400.7 (new
// zone, new object), 614.1a,3,4,6, 616.1 and 700.4 (replace death, not a
// trigger), 704.3–4,5g (lethal damage checked after resolution), 514.2 (cleanup),
// 702.143a–b (foretell) and 707.10 (a stack copy resolves as its own spell).
func groupDamageDeathExile(amount int, selection game.Selection) game.Damage {
	return game.Damage{
		Amount: game.Fixed(amount), Recipient: game.GroupDamageRecipient(game.BattlefieldGroup(selection)),
		ExileDamagedCreaturesThisTurn: true,
	}
}

func groupDeathExileCreatureSelection() game.Selection {
	return game.Selection{RequiredTypes: []types.Card{types.Creature}}
}

func groupDeathExileSpell(t *testing.T, g *game.Game, amount int, manaCost cost.Mana, foretell bool) (*Engine, id.ID) {
	t.Helper()
	ref := game.ProgramReference{ID: "test/group-damage-death-exile", Version: "1"}
	catalog, err := cardprogram.NewCatalog([]cardprogram.Program{{Reference: ref, Resolve: func(ctx cardprogram.Context) error {
		_, err := ctx.Execute(groupDamageDeathExile(amount, groupDeathExileCreatureSelection()))
		return err
	}}})
	if err != nil {
		t.Fatal(err)
	}
	face := game.CardFace{
		Name: "Group damage rider fixture", Types: []types.Card{types.Sorcery},
		ManaCost: opt.Val(manaCost), SpellAbility: opt.Val(game.Mode{Program: ref}.Ability()),
	}
	if foretell {
		face.StaticAbilities = []game.StaticAbility{{
			KeywordAbilities: []game.KeywordAbility{game.ForetellKeyword{Cost: cost.Mana{cost.R}}},
		}}
	}
	setMainPhasePriority(g, game.Player1)
	return NewEngineWithPrograms(nil, catalog), addCardToHand(g, game.Player1, &game.CardDef{CardFace: face})
}

func TestGroupDamageDeathExileNamedPlays(t *testing.T) {
	for _, tc := range []struct {
		name     string
		damage   int
		manaCost cost.Mana
		foretell bool
	}{
		{"Anger of the Gods", 3, cost.Mana{cost.O(1), cost.R, cost.R}, false},
		{"Yamabushi's Storm", 1, cost.Mana{cost.O(1), cost.R}, false},
		{"Crush the Weak", 2, cost.Mana{cost.O(2), cost.R}, true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			g := game.NewGame([game.NumPlayers]game.PlayerConfig{})
			engine, spell := groupDeathExileSpell(t, g, tc.damage, tc.manaCost, tc.foretell)
			lethal := addCombatCreaturePermanentWithPower(g, game.Player2, tc.damage)
			token, ok := createTokenPermanent(g, game.Player3, vanillaCreature("rider token", 1, 1))
			if !ok {
				t.Fatal("could not create the lethal-damage token fixture")
			}
			later := addCombatCreaturePermanentWithPower(g, game.Player1, tc.damage+1)
			cast := action.CastSpell(spell, nil, 0, nil)
			if tc.foretell {
				g.Players[game.Player1].ManaPool.Add(mana.C, 2)
				if !engine.applyAction(g, game.Player1, action.ForetellCard(spell)) ||
					!g.Players[game.Player1].Exile.Contains(spell) || g.Players[game.Player1].ManaPool.Total() != 0 {
					t.Fatal("foretell did not pay {2} and exile the spell")
				}
				g.Turn.TurnNumber++
				setMainPhasePriority(g, game.Player1)
				g.Players[game.Player1].ManaPool.Add(mana.R, 1)
				cast = action.CastSpellFaceFromZone(spell, zone.Exile, game.FaceFront, nil, 0, nil)
			} else {
				g.Players[game.Player1].ManaPool.Add(mana.C, 1)
				red := 1
				if tc.damage == 3 {
					red = 2
				}
				g.Players[game.Player1].ManaPool.Add(mana.R, red)
			}
			if !engine.applyAction(g, game.Player1, cast) || g.Players[game.Player1].ManaPool.Total() != 0 {
				t.Fatal("cast did not pay the expected cost")
			}
			skip := len(g.Events)
			engine.resolveTopOfStack(g, &TurnLog{})
			if !g.Players[game.Player1].Graveyard.Contains(spell) || later.MarkedDamage != tc.damage {
				t.Fatal("spell did not finish resolving with nonlethal damage on the survivor")
			}
			requireOneDamageBatch(t, g, skip, 3)
			if len(g.ReplacementEffects) != 1 {
				t.Fatalf("group created %d replacements; want one", len(g.ReplacementEffects))
			}
			engine.applyStateBasedActions(g)
			first := assertDamageDeathDestination(t, g, lethal, zone.Exile)
			second := assertDamageDeathDestination(t, g, token, zone.Exile)
			if first.SimultaneousID == 0 || first.SimultaneousID != second.SimultaneousID {
				t.Fatal("lethal creatures did not move as one state-based action batch")
			}
			destroyGroupDamageVictim(t, g, later, zone.Exile)
		})
	}
}

func destroyGroupDamageVictim(t *testing.T, g *game.Game, p *game.Permanent, destination zone.Type) {
	t.Helper()
	if _, ok := destroyPermanent(g, p.ObjectID); !ok {
		t.Fatal("destroy did not move the permanent")
	}
	assertDamageDeathDestination(t, g, p, destination)
}

func TestGroupDamageDeathExileCapturesActualCreatureRecipients(t *testing.T) {
	g := game.NewGame([game.NumPlayers]game.PlayerConfig{})
	engine := NewEngine(nil)
	redirected := addCombatCreaturePermanentWithPower(g, game.Player2, 8)
	split := addCombatCreaturePermanentWithPower(g, game.Player3, 8)
	prevented := addCombatCreaturePermanentWithPower(g, game.Player4, 8)
	flyer := addCombatCreaturePermanentWithPower(g, game.Player2, 8, game.Flying)
	unrelated := addCombatCreaturePermanentWithPower(g, game.Player4, 8, game.Flying)
	walker := addCombatPermanent(g, game.Player3, &game.CardDef{CardFace: game.CardFace{
		Name: "Redirected damage walker", Types: []types.Card{types.Planeswalker}, Loyalty: opt.Val(2),
	}})
	obj := &game.StackObject{ID: g.IDGen.Next(), Kind: game.StackSpell, Controller: game.Player1}
	// This same source also dealt damage in a different instruction. Neither
	// earlier marked damage nor this turn's source history binds these objects.
	for _, other := range []*game.Permanent{prevented, unrelated} {
		if got := dealPermanentDamage(g, 0, obj.ID, obj.Controller, other, 1, false); got != 1 {
			t.Fatalf("prior damage = %d, want 1", got)
		}
	}
	prevented.Counters.Add(counter.Shield, 1)
	redirect := func(from, to *game.Permanent, amount int) {
		resolveInstruction(engine, g, &game.StackObject{Controller: from.Controller,
			Targets: []game.Target{game.PermanentTarget(from.ObjectID), game.PermanentTarget(to.ObjectID)}},
			game.PreventDamage{Amount: game.Fixed(amount), Object: game.TargetPermanentReference(0),
				Redirect: game.DamageRedirectToObject, RedirectObject: game.TargetPermanentReference(1)}, nil)
	}
	redirect(redirected, walker, 2)
	redirect(split, flyer, 1)
	selection := groupDeathExileCreatureSelection()
	selection.ExcludedKeyword = game.Flying
	resolveInstruction(engine, g, obj, groupDamageDeathExile(2, selection), nil)
	if redirected.MarkedDamage != 0 || flyer.MarkedDamage != 1 || split.MarkedDamage != 1 ||
		prevented.MarkedDamage != 1 || walker.Counters.Get(counter.Loyalty) != 0 {
		t.Fatal("redirection and prevention did not produce the expected final damage")
	}
	engine.applyStateBasedActions(g)
	assertDamageDeathDestination(t, g, walker, zone.Graveyard)
	for _, p := range []*game.Permanent{flyer, split} {
		destroyGroupDamageVictim(t, g, p, zone.Exile)
	}
	for _, p := range []*game.Permanent{redirected, prevented, unrelated} {
		destroyGroupDamageVictim(t, g, p, zone.Graveyard)
	}
}

func TestGroupDamageDeathExileRejectsChosenTargets(t *testing.T) {
	primitive := groupDamageDeathExile(2, groupDeathExileCreatureSelection())
	primitive.Recipient = game.AnyTargetDamageRecipient(0)
	primitive.EachTarget = true
	specs := []game.TargetSpec{{Allow: game.TargetAllowPlayer | game.TargetAllowPermanent, MinTargets: 1, MaxTargets: 2}}
	// The multi-target damage declaration itself remains supported; only the
	// group rider is outside the chosen-target route.
	if err := game.ValidatePrimitive(primitive, specs); err == nil {
		t.Fatal("rider silently accepted on an unsupported chosen-target route")
	}
	primitive.ExileDamagedCreaturesThisTurn = false
	if err := game.ValidatePrimitive(primitive, specs); err != nil {
		t.Fatalf("ordinary each-target damage was rejected: %v", err)
	}
}

func TestGroupDamageDeathExileIdentityAndCleanup(t *testing.T) {
	g := game.NewGame([game.NumPlayers]game.PlayerConfig{})
	engine := NewEngine(nil)
	bounced := addCombatCreaturePermanentWithPower(g, game.Player2, 8)
	changesType := addCombatCreaturePermanentWithPower(g, game.Player3, 8)
	survivor := addCombatCreaturePermanentWithPower(g, game.Player4, 8)
	resolveInstruction(engine, g, &game.StackObject{ID: g.IDGen.Next(), Kind: game.StackSpell, Controller: game.Player1},
		groupDamageDeathExile(1, groupDeathExileCreatureSelection()), nil)

	if !movePermanentToZone(g, bounced, zone.Hand) {
		t.Fatal("bounce failed")
	}
	assertDamageDeathDestination(t, g, bounced, zone.Hand)
	returned := returnDamageDeathPermanent(t, g, bounced)
	destroyGroupDamageVictim(t, g, returned, zone.Graveyard)

	changeEntryHistoryTypes(g, changesType, game.ContinuousEffect{SetTypes: []types.Card{types.Artifact}})
	if permanentHasType(g, changesType, types.Creature) {
		t.Fatal("type change failed")
	}
	destroyGroupDamageVictim(t, g, changesType, zone.Exile)

	branch := g.Clone()
	branchSurvivor, ok := permanentByObjectID(branch, survivor.ObjectID)
	if !ok {
		t.Fatal("clone lost the surviving creature")
	}
	destroyGroupDamageVictim(t, branch, branchSurvivor, zone.Exile)
	engine.runCleanupStep(g, simPassPolicies(), &TurnLog{})
	if survivor.MarkedDamage != 0 || len(g.ReplacementEffects) != 0 {
		t.Fatal("cleanup did not end both damage and the replacement")
	}
	destroyGroupDamageVictim(t, g, survivor, zone.Graveyard)
}

func TestGroupDamageDeathExileCompetingReplacement(t *testing.T) {
	g := game.NewGame([game.NumPlayers]game.PlayerConfig{})
	engine := NewEngine(nil)
	first := addCombatCreaturePermanentWithPower(g, game.Player2, 8)
	second := addCombatCreaturePermanentWithPower(g, game.Player3, 8)
	resolveInstruction(engine, g, &game.StackObject{ID: g.IDGen.Next(), Kind: game.StackSpell, Controller: game.Player1},
		groupDamageDeathExile(1, groupDeathExileCreatureSelection()), nil)
	resolveInstruction(engine, g, &game.StackObject{Controller: game.Player1, Targets: []game.Target{game.PermanentTarget(first.ObjectID)}},
		game.CreateReplacement{Object: game.TargetPermanentReference(0), Duration: game.DurationThisTurn,
			Replacement: &game.ReplacementEffect{
				Description: "Return to hand", MatchEvent: game.EventZoneChanged, MatchFromZone: true, FromZone: zone.Battlefield,
				MatchToZone: true, ToZone: zone.Graveyard, ReplaceToZone: zone.Hand,
			}}, nil)
	engine.setReplacementChoiceContext(g, [game.NumPlayers]PlayerAgent{
		game.Player2: replacementChoosingAgent{prefer: "return to hand"},
	}, &TurnLog{})
	defer g.ClearChoiceContext()
	destroyGroupDamageVictim(t, g, first, zone.Hand)
	destroyGroupDamageVictim(t, g, second, zone.Exile)
	if len(g.ReplacementDecisions) != 1 || g.ReplacementDecisions[0].Player != game.Player2 || g.ReplacementDecisions[0].UsedFallback {
		t.Fatalf("expected one choice by the controller of the contested creature, got %+v", g.ReplacementDecisions)
	}
}

func TestGroupDamageDeathExileCopiesResolveIndependently(t *testing.T) {
	for _, route := range []string{"stack copy", "storm copy", "cast copy from exile"} {
		t.Run(route, func(t *testing.T) {
			g := game.NewGame([game.NumPlayers]game.PlayerConfig{})
			engine, spell := groupDeathExileSpell(t, g, 1, cost.Mana{cost.R}, false)
			if route == "cast copy from exile" {
				card, _ := g.GetCardInstance(spell)
				exiled := addCardToExile(g, game.Player1, card.Def)
				copied := castCopyOfExiledCard(t, engine, g, exiled)
				if spellCastEvents(g, copied.ID) != 1 || !g.Players[game.Player1].Exile.Contains(exiled) {
					t.Fatal("cast copy was not cast from the exiled fixture")
				}
			} else {
				g.Players[game.Player1].ManaPool.Add(mana.R, 1)
				if !engine.applyAction(g, game.Player1, action.CastSpell(spell, nil, 0, nil)) {
					t.Fatal("fixture could not cast")
				}
				original, _ := g.Stack.Peek()
				if route == "storm copy" {
					resolveStormTriggerFor(engine, g, original, 1)
				} else {
					copyStackObject(engine, g, original)
				}
				copied, _ := g.Stack.Peek()
				if !copied.Copy || copied.ID == original.ID || spellCastEvents(g, copied.ID) != 0 {
					t.Fatal("fixture did not create an uncast spell copy")
				}
				defer func() {
					if !counterStackObject(g, original.ID) {
						t.Error("original spell did not remain on the stack")
					}
				}()
			}
			// A creature entering after the copy was put on the stack is still
			// in the copy's set; a creature entering after it resolves is not.
			victim := addCombatCreaturePermanentWithPower(g, game.Player2, 8)
			engine.resolveTopOfStack(g, &TurnLog{})
			bystander := addCombatCreaturePermanentWithPower(g, game.Player3, 8)
			if victim.MarkedDamage != 1 {
				t.Fatal("copy did not deal its own group damage")
			}
			destroyGroupDamageVictim(t, g, victim, zone.Exile)
			destroyGroupDamageVictim(t, g, bystander, zone.Graveyard)
		})
	}
}

func TestGroupDamageDeathExileEmptyOrCountered(t *testing.T) {
	for _, scenario := range []string{"all prevented", "zero damage", "countered"} {
		t.Run(scenario, func(t *testing.T) {
			g := game.NewGame([game.NumPlayers]game.PlayerConfig{})
			amount := 2
			if scenario == "zero damage" {
				amount = 0
			}
			engine, spell := groupDeathExileSpell(t, g, amount, cost.Mana{cost.R}, false)
			victim := addCombatCreaturePermanentWithPower(g, game.Player2, 8)
			if scenario == "all prevented" {
				victim.Counters.Add(counter.Shield, 1)
			}
			g.Players[game.Player1].ManaPool.Add(mana.R, 1)
			if !engine.applyAction(g, game.Player1, action.CastSpell(spell, nil, 0, nil)) {
				t.Fatal("fixture could not cast")
			}
			if scenario == "countered" {
				stackSpell, _ := g.Stack.Peek()
				if !counterStackObject(g, stackSpell.ID) {
					t.Fatal("fixture could not be countered")
				}
			} else {
				engine.resolveTopOfStack(g, &TurnLog{})
			}
			if victim.MarkedDamage != 0 || len(g.ReplacementEffects) != 0 {
				t.Fatal("no damage was expected; no replacement should be installed")
			}
			destroyGroupDamageVictim(t, g, victim, zone.Graveyard)
		})
	}
}
