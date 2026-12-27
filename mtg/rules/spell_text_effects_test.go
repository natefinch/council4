package rules

import (
	"slices"
	"testing"

	"github.com/natefinch/council4/mtg/cardprogram"
	cardp "github.com/natefinch/council4/mtg/cards/p"
	"github.com/natefinch/council4/mtg/game"
	"github.com/natefinch/council4/mtg/game/action"
	"github.com/natefinch/council4/mtg/game/color"
	"github.com/natefinch/council4/mtg/game/cost"
	"github.com/natefinch/council4/mtg/game/mana"
	"github.com/natefinch/council4/mtg/game/types"
	"github.com/natefinch/council4/mtg/game/zone"
	"github.com/natefinch/council4/opt"
)

// Source review: Alter Reality, Oracle 054c00b4-c940-455a-ad88-b8aa35931ecf,
// Torment revision 64cd68be-6e6a-4577-8465-a892463b6d6c. Pinned and live
// Oracle agree: {1}{U} instant, replace one color word with another in
// target spell or permanent's text indefinitely; flashback {1}{U}.
// https://api.scryfall.com/cards/64cd68be-6e6a-4577-8465-a892463b6d6c/rulings
// (13 WotC rulings, verified 2026-12-27): the words are chosen on resolution
// and must differ; the target need not contain the word. The effect follows a
// resolving permanent spell, affects printed text (including the type line),
// not other effects or already-chosen targets. Flashback uses an alternative
// cost, normal timing and replaces any departure from the stack with exile.
// Official CR effective 2026-11-06, linked by https://magic.wizards.com/en/rules:
// https://media.wizards.com/2026/downloads/MagicCompRules%2020261106.txt
// 115.1a/601.2c/608.2b: choose targets on cast, recheck on resolution;
// 611.2a/c, 612.1/2, 613.1c/3/7b: fix the affected object, apply text effects
// in layer 3 and preserve the timestamp and duration. 400.7a, 608.3,
// 614.12: the effect applies to the permanent as it enters, not a later
// zone incarnation. 707.2/10 and 111.13: it isn't copied, but an independently
// targeted copy can carry its own effect to the token. 708.2a/4: face-down
// spells have no printed text to expose. 702.140f: effects reach the merged
// permanent. 702.34a: flashback payment and departure replacement.
// 612.3, 702.11d, 702.16a–f: a color word in a printed hexproof or
// protection ability changes its rules behavior, but grants are unchanged.

const blueCreatureText = "Whenever this creature is blue, it gets +1/+0."
const redCreatureText = "Whenever this creature is red, it gets +1/+0."

// This unregistered fixture plays the part of Alter Reality exercised by
// #4368. Registration and the complete card definition belong to card work.
func alterRealityTextFixture(t *testing.T) (*Engine, *game.CardDef) {
	t.Helper()
	ref := game.ProgramReference{ID: "test/alter-reality/stack-text", Version: "1"}
	catalog, err := cardprogram.NewCatalog([]cardprogram.Program{{
		Reference: ref,
		Resolve: func(ctx cardprogram.Context) error {
			choose := func(prompt string, words []string) (int, error) {
				options := make([]game.ChoiceOption, len(words))
				for i, word := range words {
					options[i] = game.ChoiceOption{Index: i, Label: word}
				}
				selected, err := ctx.Ask(game.ChoiceRequest{
					Kind: game.ChoiceResolution, Player: ctx.View().Source().Controller,
					Prompt: prompt, Options: options, MinChoices: 1, MaxChoices: 1,
					DefaultSelection: []int{0},
				})
				if err != nil {
					return 0, err
				}
				return selected[0], nil
			}
			words := []string{"white", "blue", "black", "red", "green"}
			from, err := choose("Color word to replace", words)
			if err != nil {
				return err
			}
			replacements := append(append([]string(nil), words[:from]...), words[from+1:]...)
			to, err := choose("Replacement color word", replacements)
			if err != nil {
				return err
			}
			_, err = ctx.Execute(game.ApplyContinuous{
				Object: opt.Val(game.TargetObjectReference(0)),
				ContinuousEffects: []game.ContinuousEffect{{
					Layer: game.LayerText, TextFrom: words[from], TextTo: replacements[to],
				}},
				Duration: game.DurationPermanent,
			})
			return err
		},
	}})
	if err != nil {
		t.Fatal(err)
	}
	return NewEngineWithPrograms(nil, catalog), &game.CardDef{CardFace: game.CardFace{
		Name: "Alter Reality", Types: []types.Card{types.Instant}, ManaCost: opt.Val(cost.Mana{cost.O(1), cost.U}),
		SpellAbility: opt.Val(game.Mode{
			Targets: []game.TargetSpec{{
				MinTargets: 1, MaxTargets: 1,
				Allow:     game.TargetAllowStackObject | game.TargetAllowPermanent,
				Predicate: game.TargetPredicate{StackObjectKinds: []game.StackObjectKind{game.StackSpell}},
			}},
			Program: ref,
		}.Ability()),
	}}
}

func requireSpellText(t *testing.T, g *game.Game, spell *game.StackObject, want string) {
	t.Helper()
	def, ok := stackSpellCharacteristicsDef(g, spell)
	if !ok {
		t.Fatal("spell characteristics not found")
	}
	if def.OracleText != want {
		t.Fatalf("effective spell text = %q, want %q", def.OracleText, want)
	}
}

func requirePermanentText(t *testing.T, g *game.Game, permanent *game.Permanent, want string) {
	t.Helper()
	if permanent == nil {
		t.Fatal("permanent not found")
	}
	if got := effectivePermanentValues(g, permanent).oracleText; got != want {
		t.Fatalf("effective permanent text = %q, want %q", got, want)
	}
}

func resolveSpellTextEffect(g *game.Game, engine *Engine, spell *game.StackObject, from, to string, duration game.EffectDuration) {
	addEffectSpellToStack(g, game.Player2, game.ApplyContinuous{
		Object: opt.Val(game.TargetObjectReference(0)),
		ContinuousEffects: []game.ContinuousEffect{{
			Layer: game.LayerText, TextFrom: from, TextTo: to,
		}},
		Duration: duration,
	}, []game.Target{game.StackObjectTarget(spell.ID)})
	engine.resolveTopOfStack(g, &TurnLog{})
}

func castTextProbeCreature(t *testing.T, g *game.Game, engine *Engine) *game.StackObject {
	t.Helper()
	def := vanillaCreature("Blue text fixture", 2, 2)
	def.OracleText, def.ManaCost = blueCreatureText, opt.Val(cost.Mana{cost.O(1)})
	cardID := addCardToHand(g, game.Player1, def)
	g.Players[game.Player1].ManaPool.Add(mana.C, 1)
	setMainPhasePriority(g, game.Player1)
	if !engine.applyAction(g, game.Player1, action.CastSpell(cardID, nil, 0, nil)) {
		t.Fatal("casting the creature failed")
	}
	return lastSpellCastStackObject(t, g)
}

func TestAlterRealityTextChangeFollowsPermanentSpell(t *testing.T) {
	for _, onStack := range []bool{true, false} {
		name := "battlefield control"
		if onStack {
			name = "permanent spell"
		}
		t.Run(name, func(t *testing.T) {
			engine, alterReality := alterRealityTextFixture(t)
			g := game.NewGame([game.NumPlayers]game.PlayerConfig{})
			def := vanillaCreature("Blue creature", 2, 2)
			def.OracleText = blueCreatureText
			def.Colors = []color.Color{color.Blue}
			def.ManaCost = zeroManaCost()
			var spell *game.StackObject
			var permanent *game.Permanent
			var target game.Target
			if onStack {
				cardID := addCardToHand(g, game.Player2, def)
				setMainPhasePriority(g, game.Player2)
				if !engine.applyAction(g, game.Player2, action.CastSpell(cardID, nil, 0, nil)) {
					t.Fatal("casting the target creature failed")
				}
				spell = lastSpellCastStackObject(t, g)
				target = game.StackObjectTarget(spell.ID)
			} else {
				permanent = addCombatPermanent(g, game.Player2, def)
				target = game.PermanentTarget(permanent.ObjectID)
			}
			alterID := addCardToHand(g, game.Player1, alterReality)
			g.Players[game.Player1].ManaPool.Add(mana.U, 1)
			g.Players[game.Player1].ManaPool.Add(mana.R, 1)
			g.Turn.PriorityPlayer = game.Player1
			if !engine.applyAction(g, game.Player1, action.CastSpell(alterID, []game.Target{target}, 0, nil)) ||
				g.Players[game.Player1].ManaPool.Total() != 0 {
				t.Fatal("Alter Reality did not target and pay {1}{U}")
			}
			log := TurnLog{}
			engine.resolveTopOfStackWithChoices(g, [game.NumPlayers]PlayerAgent{
				game.Player1: &choiceOnlyAgent{choices: [][]int{{1}, {2}}},
			}, &log)
			if len(log.Choices) != 2 || !slices.Equal(log.Choices[0].Selected, []int{1}) ||
				!slices.Equal(log.Choices[1].Selected, []int{2}) ||
				!g.Players[game.Player1].Graveyard.Contains(alterID) {
				t.Fatalf("Alter Reality did not choose blue then red and resolve: %+v", log.Choices)
			}
			if onStack {
				requireSpellText(t, g, spell, redCreatureText)
				requireSpellColors(t, g, spell, color.Blue)
				engine.resolveTopOfStack(g, &TurnLog{})
				permanent = permanentByCardID(g, spell.SourceID)
				if permanent == nil || permanent.ObjectID == spell.ID {
					t.Fatal("the permanent spell did not resolve into a new object")
				}
			}
			requirePermanentText(t, g, permanent, redCreatureText)
			expireCleanupDurations(g)
			requirePermanentText(t, g, permanent, redCreatureText)
			if !slices.Equal(permanentEffectiveColors(g, permanent), []color.Color{color.Blue}) {
				t.Fatal("changing the text changed the permanent's color")
			}
			if def.OracleText != blueCreatureText {
				t.Fatal("the effect mutated the printed card definition")
			}
		})
	}
}

func TestResolvingSpellTextChangesPrintedColorKeywords(t *testing.T) {
	g := game.NewGame([game.NumPlayers]game.PlayerConfig{})
	engine := NewEngine(nil)
	def := vanillaCreature("Color-qualified abilities", 8, 8)
	def.ManaCost = zeroManaCost()
	def.OracleText = "Flying, protection from blue and from white, hexproof from blue and from black"
	def.StaticAbilities = []game.StaticAbility{
		game.FlyingStaticBody,
		game.ProtectionFromColorsStaticAbility(color.Blue, color.White),
		game.HexproofFromColorsStaticAbility(color.Blue, color.Black),
	}
	cardID := addCardToHand(g, game.Player1, def)
	setMainPhasePriority(g, game.Player1)
	if !engine.applyAction(g, game.Player1, action.CastSpell(cardID, nil, 0, nil)) {
		t.Fatal("casting the creature failed")
	}
	spell := lastSpellCastStackObject(t, g)
	resolveSpellTextEffect(g, engine, spell, "blue", "red", game.DurationPermanent)
	resolveSpellTextEffect(g, engine, spell, "red", "green", game.DurationUntilEndOfTurn)
	changed, ok := stackSpellCharacteristicsDef(g, spell)
	if !ok {
		t.Fatal("spell characteristics not found")
	}
	protection, _ := game.StaticBodyProtectionKeyword(&changed.StaticAbilities[1])
	hexproof, _ := game.StaticBodyHexproofFromKeyword(&changed.StaticAbilities[2])
	if !slices.Equal(protection.FromColors, []color.Color{color.Green, color.White}) ||
		!slices.Equal(hexproof.FromColors, []color.Color{color.Green, color.Black}) {
		t.Fatalf("stack keyword colors = protection %v, hexproof %v", protection.FromColors, hexproof.FromColors)
	}
	engine.resolveTopOfStack(g, &TurnLog{})
	permanent := permanentByCardID(g, cardID)
	if permanent == nil || !hasKeyword(g, permanent, game.Flying) {
		t.Fatal("the text change should not remove an unrelated ability")
	}
	// Add protection from blue in layer 6. Both substitutions apply to the
	// printed abilities only (CR 612.3).
	grant := game.ProtectionFromColorsStaticAbility(color.Blue)
	addEffectSpellToStack(g, game.Player1, game.ApplyContinuous{
		Object: opt.Val(game.TargetPermanentReference(0)),
		ContinuousEffects: []game.ContinuousEffect{{
			Layer: game.LayerAbility, AddAbilities: []game.Ability{&grant},
		}},
		Duration: game.DurationPermanent,
	}, []game.Target{game.PermanentTarget(permanent.ObjectID)})
	engine.resolveTopOfStack(g, &TurnLog{})

	checkDamage := func(c color.Color, want int) {
		t.Helper()
		source := addColoredSourceCard(g, game.Player2, c)
		if got := dealPermanentDamage(g, source, 0, game.Player2, permanent, 1, false); got != want {
			t.Errorf("damage dealt by a %s source = %d, want %d", c, got, want)
		}
	}
	checkTargeting := func(c color.Color, caster game.PlayerID, want bool) {
		t.Helper()
		source := targetCreatureInstant()
		source.Colors = []color.Color{c}
		sourceID := addCardToHand(g, caster, source)
		setMainPhasePriority(g, caster)
		targets := []game.Target{game.PermanentTarget(permanent.ObjectID)}
		if got := engine.canCastSpell(g, caster, sourceID, targets, 0, nil); got != want {
			t.Errorf("targeting with %s spell controlled by %v: legal = %t, want %t", c, caster, got, want)
		}
	}
	checkDamage(color.Blue, 0)  // granted
	checkDamage(color.White, 0) // unchanged
	checkDamage(color.Green, 0) // changed twice
	checkDamage(color.Red, 1)
	checkDamage(color.Black, 1) // hexproof does not prevent damage
	checkTargeting(color.Black, game.Player2, false)
	checkTargeting(color.Black, game.Player1, true)
	checkTargeting(color.Red, game.Player2, true)
	if got := permanentHexproofFromColors(g, permanent); !slices.Equal(got, []color.Color{color.Green, color.Black}) {
		t.Errorf("hexproof colors before cleanup = %v, want green and black", got)
	}
	expireCleanupDurations(g)
	checkDamage(color.Green, 1)
	checkDamage(color.Red, 0)
	checkTargeting(color.Green, game.Player2, true)
	checkTargeting(color.Red, game.Player2, false)
	if got := permanentHexproofFromColors(g, permanent); !slices.Equal(got, []color.Color{color.Red, color.Black}) {
		t.Errorf("hexproof colors after cleanup = %v, want red and black", got)
	}
	printedProtection, _ := game.StaticBodyProtectionKeyword(&def.StaticAbilities[1])
	printedHexproof, _ := game.StaticBodyHexproofFromKeyword(&def.StaticAbilities[2])
	if !slices.Equal(printedProtection.FromColors, []color.Color{color.Blue, color.White}) ||
		!slices.Equal(printedHexproof.FromColors, []color.Color{color.Blue, color.Black}) {
		t.Fatalf("modified the backing definition's keyword colors: %v, %v", printedProtection.FromColors, printedHexproof.FromColors)
	}
}

func TestResolvingSpellTextCloneAndDuration(t *testing.T) {
	const greenText = "Whenever this creature is green, it gets +1/+0."
	g := game.NewGame([game.NumPlayers]game.PlayerConfig{})
	engine := NewEngine(nil)
	spell := castTextProbeCreature(t, g, engine)
	resolveSpellTextEffect(g, engine, spell, "blue", "red", game.DurationPermanent)
	branch := g.Clone()
	replaySpell, _ := branch.Stack.Peek()
	resolveSpellTextEffect(branch, engine, replaySpell, "red", "green", game.DurationUntilEndOfTurn)
	requireSpellText(t, g, spell, redCreatureText)
	requireSpellText(t, branch, replaySpell, greenText)

	engine.resolveTopOfStack(branch, &TurnLog{})
	replayPermanent := permanentByCardID(branch, spell.SourceID)
	requirePermanentText(t, branch, replayPermanent, greenText)
	expireCleanupDurations(branch)
	requirePermanentText(t, branch, replayPermanent, redCreatureText)

	// Resolving the cloned branch must not have rebound the original effect.
	requireSpellText(t, g, spell, redCreatureText)
	engine.resolveTopOfStack(g, &TurnLog{})
	permanent := permanentByCardID(g, spell.SourceID)
	requirePermanentText(t, g, permanent, redCreatureText)
	if !movePermanentToZone(g, permanent, zone.Graveyard) ||
		!moveCardBetweenZones(g, game.Player1, spell.SourceID, zone.Graveyard, zone.Exile) {
		t.Fatal("could not move the resolved permanent to exile via the graveyard")
	}
	recastTextProbeFromExile(t, g, engine, spell)
}

func TestResolvingSpellTextCopyRoutes(t *testing.T) {
	t.Run("stack copy becomes a token", func(t *testing.T) {
		g := game.NewGame([game.NumPlayers]game.PlayerConfig{})
		engine := NewEngine(nil)
		original := castTextProbeCreature(t, g, engine)
		resolveSpellTextEffect(g, engine, original, "blue", "red", game.DurationPermanent)
		copy := copyStackObject(engine, g, original)
		if copy == nil || !copy.Copy || copy.ID == original.ID {
			t.Fatal("expected a distinct stack copy")
		}
		requireSpellText(t, g, copy, blueCreatureText)
		resolveSpellTextEffect(g, engine, copy, "blue", "green", game.DurationPermanent)
		engine.resolveTopOfStack(g, &TurnLog{})
		if len(g.Battlefield) != 1 || !g.Battlefield[0].Token ||
			g.Battlefield[0].TokenDef.OracleText != blueCreatureText || spellCastEventCount(g) != 1 {
			t.Fatal("expected a non-cast copy to become a token without baking in text changes")
		}
		requirePermanentText(t, g, g.Battlefield[0], "Whenever this creature is green, it gets +1/+0.")
		requireSpellText(t, g, original, redCreatureText)
	})
	t.Run("storm copy", func(t *testing.T) {
		g := game.NewGame([game.NumPlayers]game.PlayerConfig{})
		engine := NewEngine(nil)
		original := pushStackSpell(g, game.Player1, "Storm fixture", types.Instant)
		g.CardInstances[original.SourceID].Def.OracleText = "Destroy target blue creature."
		resolveSpellTextEffect(g, engine, original, "blue", "red", game.DurationPermanent)
		trigger := &game.StackObject{Controller: game.Player1, HasTriggerEvent: true, TriggerEvent: game.Event{
			StackObjectID: original.ID, SpellsCastBeforeThisTurn: opt.Val(1),
		}}
		engine.resolveStormTriggeredAbility(g, trigger, [game.NumPlayers]PlayerAgent{}, &TurnLog{})
		copy, _ := g.Stack.Peek()
		if copy == nil || !copy.Copy || spellCastEventCount(g) != 0 {
			t.Fatal("storm should put a non-cast copy onto the stack")
		}
		requireSpellText(t, g, copy, "Destroy target blue creature.")
		requireSpellText(t, g, original, "Destroy target red creature.")
	})
	t.Run("cast copy of a card", func(t *testing.T) {
		engine, g := newEffectiveCascadeGame()
		def := vanillaCreature("Prepared text fixture", 2, 2)
		def.Layout, def.Alternate = game.LayoutPrepare, opt.Val(game.CardFace{
			Name: "Prepared instant", Types: []types.Card{types.Instant},
			OracleText: "Destroy target blue creature.", ManaCost: opt.Val(cost.Mana{cost.U}),
		})
		source := addCombatPermanent(g, game.Player1, def)
		source.Prepared = true
		g.Players[game.Player1].ManaPool.Add(mana.U, 1)
		cast := action.CastSpellFaceFromZone(source.CardInstanceID, zone.Battlefield, game.FaceAlternate, nil, 0, nil)
		if !engine.applyAction(g, game.Player1, cast) {
			t.Fatal("casting the prepared spell copy failed")
		}
		spell := lastSpellCastStackObject(t, g)
		if !spell.Copy || !spell.CastCopy || spell.ManaSpentToCast != 1 || spellCastEventCount(g) != 1 {
			t.Fatal("expected a paid cast copy with one real cast event")
		}
		resolveSpellTextEffect(g, engine, spell, "blue", "red", game.DurationPermanent)
		requireSpellText(t, g, spell, "Destroy target red creature.")
		if def.Alternate.Val.OracleText != "Destroy target blue creature." || spellCastEventCount(g) != 1 {
			t.Fatal("text change altered the source or announcement history")
		}
	})
}

func recastTextProbeFromExile(t *testing.T, g *game.Game, engine *Engine, original *game.StackObject) {
	t.Helper()
	if !engine.chooseAndCastFreeSpellFromSourceMay(g, g.Players[game.Player1], game.Player1, original.SourceID,
		zone.Exile, game.Selection{}, opt.V[int]{}, false, true, [game.NumPlayers]PlayerAgent{}, &TurnLog{}) {
		t.Fatal("could not free-cast the card from exile")
	}
	recast := lastSpellCastStackObject(t, g)
	if recast.ID == original.ID || recast.ManaSpentToCast != 0 {
		t.Fatal("free cast did not make a fresh unpaid spell")
	}
	requireSpellText(t, g, recast, blueCreatureText)
	engine.resolveTopOfStack(g, &TurnLog{})
	requirePermanentText(t, g, permanentByCardID(g, recast.SourceID), blueCreatureText)
}

func TestResolvingSpellTextDoesNotFollowFailedEntry(t *testing.T) {
	for _, route := range []string{"counter", "entry redirected to exile"} {
		t.Run(route, func(t *testing.T) {
			g := game.NewGame([game.NumPlayers]game.PlayerConfig{})
			engine := NewEngine(nil)
			spell := castTextProbeCreature(t, g, engine)
			resolveSpellTextEffect(g, engine, spell, "blue", "red", game.DurationPermanent)
			requireSpellText(t, g, spell, redCreatureText)
			if route == "counter" {
				addEffectSpellToStack(g, game.Player2,
					game.CounterObject{Object: game.TargetStackObjectReference(0)}, []game.Target{game.StackObjectTarget(spell.ID)})
				engine.resolveTopOfStack(g, &TurnLog{})
				if !moveCardBetweenZones(g, game.Player1, spell.SourceID, zone.Graveyard, zone.Exile) {
					t.Fatal("countered spell did not go to the graveyard")
				}
			} else {
				g.ReplacementEffects = append(g.ReplacementEffects, game.ReplacementEffect{
					ID: g.IDGen.Next(), MatchEvent: game.EventPermanentEnteredBattlefield,
					EntersTapped: true, EntersTappedOthers: true, ReplaceToZone: zone.Exile,
					EntersTappedSelection: &game.Selection{ColorsAny: []color.Color{color.Red}},
				})
				paintSpellRed(g, engine, spell)
				engine.resolveTopOfStack(g, &TurnLog{})
			}
			if len(g.Battlefield) != 0 || !g.Players[game.Player1].Exile.Contains(spell.SourceID) {
				t.Fatal("spell should be in exile without having entered")
			}
			recastTextProbeFromExile(t, g, engine, spell)
		})
	}
	t.Run("Aura fizzles", func(t *testing.T) {
		g := game.NewGame([game.NumPlayers]game.PlayerConfig{})
		engine := NewEngine(nil)
		target := addCreaturePermanent(g, game.Player2)
		def := cardp.Pacifism()
		def.OracleText = "Enchanted creature can't attack or block. It is still blue."
		cardID := addCardToHand(g, game.Player1, def)
		g.Players[game.Player1].ManaPool.Add(mana.W, 1)
		g.Players[game.Player1].ManaPool.Add(mana.C, 1)
		setMainPhasePriority(g, game.Player1)
		if !engine.applyAction(g, game.Player1, action.CastSpell(cardID, []game.Target{game.PermanentTarget(target.ObjectID)}, 0, nil)) {
			t.Fatal("could not cast the Aura")
		}
		spell := lastSpellCastStackObject(t, g)
		resolveSpellTextEffect(g, engine, spell, "blue", "red", game.DurationPermanent)
		requireSpellText(t, g, spell, "Enchanted creature can't attack or block. It is still red.")
		if !movePermanentToZone(g, target, zone.Graveyard) {
			t.Fatal("could not remove the Aura's target")
		}
		engine.resolveTopOfStack(g, &TurnLog{})
		if !g.Players[game.Player1].Graveyard.Contains(cardID) || len(g.Battlefield) != 0 {
			t.Fatal("Aura with a missing target did not fizzle")
		}
		assertNoEvent(t, g.Events, game.EventPermanentEnteredBattlefield, func(event game.Event) bool {
			return event.CardID == cardID
		})
	})
}

func TestResolvingSpellTextFaceDownAndMutate(t *testing.T) {
	t.Run("face-down spell", func(t *testing.T) {
		g := game.NewGame([game.NumPlayers]game.PlayerConfig{})
		engine := NewEngine(nil)
		def := morphCreature(cost.Mana{cost.U})
		def.OracleText = blueCreatureText
		cardID := addCardToHand(g, game.Player1, def)
		g.Players[game.Player1].ManaPool.Add(mana.C, 3)
		setMainPhasePriority(g, game.Player1)
		if !engine.applyAction(g, game.Player1, action.CastFaceDown(cardID, game.FaceFront, game.FaceDownMorph)) {
			t.Fatal("could not cast the creature face down")
		}
		spell := lastSpellCastStackObject(t, g)
		resolveSpellTextEffect(g, engine, spell, "blue", "red", game.DurationPermanent)
		requireSpellText(t, g, spell, "")
		engine.resolveTopOfStack(g, &TurnLog{})
		permanent := permanentByCardID(g, cardID)
		requirePermanentText(t, g, permanent, "")
		g.Turn.PriorityPlayer = game.Player1
		g.Players[game.Player1].ManaPool.Add(mana.U, 1)
		if !engine.applyAction(g, game.Player1, action.TurnFaceUp(permanent.ObjectID)) {
			t.Fatal("could not turn the permanent face up")
		}
		requirePermanentText(t, g, permanent, redCreatureText)
	})
	t.Run("mutating creature spell", func(t *testing.T) {
		g := game.NewGame([game.NumPlayers]game.PlayerConfig{})
		engine := NewEngine(nil)
		target := addCreaturePermanent(g, game.Player1)
		def := mutateCard()
		def.OracleText = blueCreatureText
		cardID := addCardToHand(g, game.Player1, def)
		g.Players[game.Player1].ManaPool.Add(mana.G, 1)
		setMainPhasePriority(g, game.Player1)
		if !engine.applyAction(g, game.Player1, action.CastMutateSpell(cardID, target.ObjectID)) {
			t.Fatal("could not cast the mutating spell")
		}
		spell := lastSpellCastStackObject(t, g)
		resolveSpellTextEffect(g, engine, spell, "blue", "red", game.DurationPermanent)
		engine.resolveTopOfStack(g, &TurnLog{})
		if len(target.MergedCards) != 1 || permanentByCardID(g, cardID) != target || target.ObjectID == spell.ID {
			t.Fatal("mutating spell did not merge on top of the existing permanent")
		}
		requirePermanentText(t, g, target, redCreatureText)
	})
}
