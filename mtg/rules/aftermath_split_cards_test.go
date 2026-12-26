package rules

import (
	"testing"

	"github.com/natefinch/council4/mtg/cards"
	"github.com/natefinch/council4/mtg/game"
	"github.com/natefinch/council4/mtg/game/action"
	"github.com/natefinch/council4/mtg/game/cost"
	"github.com/natefinch/council4/mtg/game/id"
	"github.com/natefinch/council4/mtg/game/mana"
	"github.com/natefinch/council4/mtg/game/types"
	"github.com/natefinch/council4/mtg/game/zone"
	"github.com/natefinch/council4/opt"
)

func TestAftermathSplitCards(t *testing.T) {
	t.Run("Onward_Victory", func(t *testing.T) {
		// Source review: pinned Oracle corpus
		// 6da9ced0e19bd384771ab8f14051cc45a8dc90302082b875fa6e039d2399a1b4,
		// printing 517b32e4-4b34-431f-8f3b-98a6cffc245a, retrieved 2026-12-26:
		// Onward {2}{R}, instant, "Target creature gets +X/+0 until end of turn,
		// where X is its power."; Victory {2}{W}, sorcery, Aftermath, "Target
		// creature gains double strike until end of turn." Rulings at
		// https://api.scryfall.com/cards/517b32e4-4b34-431f-8f3b-98a6cffc245a/rulings
		// returned 11 WotC rulings; the 2017-04-18 rulings say Onward's X is
		// determined only as it resolves and an aftermath half cast from a
		// graveyard is exiled whenever it leaves the stack. Wizards Comprehensive
		// Rules, effective 2026-11-06, verified at https://magic.wizards.com/en/rules
		// and read from
		// https://media.wizards.com/2026/downloads/MagicCompRules%2020261106.txt
		// (SHA-256 524f5195a1e5f54bb13c735edf399ac717a4458e2713f398d1a3e6877186b829):
		// 601.2a/c/f-h/i, 608.2c/h, 611.2a, 702.4a-b, 702.127a, 709.3a-b/709.4b-c.
		// These require the chosen split face's cost and characteristics, a
		// resolution-time power value, end-of-turn effects, graveyard-only
		// Aftermath casting with exile on leaving the stack, and double strike.
		engine, g, spellID := aftermathSplitSetup(t,
			"9a52c1ea-35ac-4028-8c1f-b7971c1df886", "Onward")
		target := addCreatureWithPowerToughness(g, game.Player2, 3, 7)
		targets := []game.Target{game.PermanentTarget(target.ObjectID)}

		// Make the forbidden hand cast otherwise payable and legal in timing and
		// targeting; only Aftermath's zone restriction should reject it.
		other := g.Clone()
		other.Players[game.Player1].ManaPool.Add(mana.W, 1)
		other.Players[game.Player1].ManaPool.Add(mana.C, 2)
		if engine.applyAction(other, game.Player1,
			action.CastSpellFace(spellID, game.FaceAlternate, targets, 0, nil)) {
			t.Fatal("Victory was castable from hand")
		}

		g.Players[game.Player1].ManaPool.Add(mana.R, 1)
		g.Players[game.Player1].ManaPool.Add(mana.C, 2)
		onward := castAftermathSplitFace(t, engine, g, spellID, zone.Hand,
			game.FaceFront, targets, 0)
		if onward.Face != game.FaceFront || g.Players[game.Player1].ManaPool.Total() != 0 {
			t.Fatalf("Onward stack object/mana = %+v/%d, want front face and exact {2}{R} payment",
				onward, g.Players[game.Player1].ManaPool.Total())
		}
		engine.resolveTopOfStack(g, &TurnLog{})
		if got := effectivePower(g, target); got != 6 {
			t.Fatalf("Onward target power=%d, want base 3 plus its power 3", got)
		}
		if got, defined := effectiveToughness(g, target); !defined || got != 7 {
			t.Fatalf("Onward target toughness=%d (defined=%t), want unchanged 7", got, defined)
		}
		if !g.Players[game.Player1].Graveyard.Contains(spellID) {
			t.Fatal("Onward did not put the split card into its owner's graveyard")
		}

		g.Players[game.Player1].ManaPool.Add(mana.W, 1)
		g.Players[game.Player1].ManaPool.Add(mana.C, 2)
		victory := castAftermathSplitFace(t, engine, g, spellID, zone.Graveyard,
			game.FaceAlternate, targets, 0)
		if victory.Face != game.FaceAlternate || victory.SourceZone != zone.Graveyard ||
			g.Players[game.Player1].ManaPool.Total() != 0 {
			t.Fatalf("Victory stack object/mana = %+v/%d, want aftermath face from graveyard and exact {2}{W} payment",
				victory, g.Players[game.Player1].ManaPool.Total())
		}
		engine.resolveTopOfStack(g, &TurnLog{})
		view := findPermanentView(t, observe(g, game.Player2), target.ObjectID)
		if !view.HasKeyword(game.DoubleStrike) {
			t.Fatal("Victory did not grant double strike to its target")
		}
		if !g.Players[game.Player1].Exile.Contains(spellID) ||
			g.Players[game.Player1].Graveyard.Contains(spellID) {
			t.Fatal("Victory cast from the graveyard did not exile the split card")
		}

		expireCleanupDurations(g)
		view = findPermanentView(t, observe(g, game.Player2), target.ObjectID)
		if effectivePower(g, target) != 3 || view.HasKeyword(game.DoubleStrike) {
			t.Fatal("Onward's power bonus or Victory's double strike lasted beyond end of turn")
		}
	})

	t.Run("Heaven_Earth", func(t *testing.T) {
		// Source review: Scryfall printing b0bd107d-3915-4177-aa02-9106f3abbd86,
		// Oracle ID 03d3fee8-f7de-4152-8c18-6d279cc6c125, retrieved 2026-12-26:
		// Heaven {X}{G}, instant, "Heaven deals X damage to each creature with flying.";
		// Earth {X}{R}{R}, sorcery, Aftermath, "Earth deals X damage to each
		// creature without flying." Rulings at
		// https://api.scryfall.com/cards/b0bd107d-3915-4177-aa02-9106f3abbd86/rulings
		// returned 11 WotC rulings; among them, Earth may use a different X from
		// Heaven, and an aftermath half cast from a graveyard is exiled whenever
		// it leaves the stack. Official Wizards Comprehensive Rules, effective
		// 2026-11-06, verified at https://magic.wizards.com/en/rules and read from
		// https://media.wizards.com/2026/downloads/MagicCompRules%2020261106.txt
		// (SHA-256 524f5195a1e5f54bb13c735edf399ac717a4458e2713f398d1a3e6877186b829):
		// 107.3a, 120.3e, 601.2a-b/f-i, 608.2c/h, 702.127a, 709.3a-b/709.4b-c.
		// These require independent X values, chosen-face characteristics, damage
		// to only the matched creatures, and the graveyard-cast exile.
		engine, g, spellID := aftermathSplitSetup(t,
			"03d3fee8-f7de-4152-8c18-6d279cc6c125", "Heaven")

		flyerDef := &game.CardDef{CardFace: game.CardFace{
			Name: "Flying creature", Types: []types.Card{types.Creature},
			Power: opt.Val(game.PT{Value: 2}), Toughness: opt.Val(game.PT{Value: 2}),
			StaticAbilities: []game.StaticAbility{game.FlyingStaticBody},
		}}
		smallFlyer := addCombatPermanent(g, game.Player2, flyerDef)
		largeFlyerDef := &game.CardDef{CardFace: game.CardFace{
			Name: "Large flying creature", Types: []types.Card{types.Creature},
			Power: opt.Val(game.PT{Value: 4}), Toughness: opt.Val(game.PT{Value: 4}),
			StaticAbilities: []game.StaticAbility{game.FlyingStaticBody},
		}}
		largeFlyer := addCombatPermanent(g, game.Player2, largeFlyerDef)
		groundVictim := addCreatureWithPowerToughness(g, game.Player2, 1, 1)
		groundSurvivor := addCreatureWithPowerToughness(g, game.Player2, 3, 3)

		g.Players[game.Player1].ManaPool.Add(mana.G, 1)
		g.Players[game.Player1].ManaPool.Add(mana.C, 2)
		heaven := castAftermathSplitFace(t, engine, g, spellID, zone.Hand,
			game.FaceFront, nil, 2)
		if heaven.XValue != 2 || g.Players[game.Player1].ManaPool.Total() != 0 {
			t.Fatalf("Heaven stack object/mana = %+v/%d, want X=2 and exact {2}{G} payment",
				heaven, g.Players[game.Player1].ManaPool.Total())
		}
		engine.resolveTopOfStack(g, &TurnLog{})
		engine.applyStateBasedActions(g)
		if !g.Players[game.Player2].Graveyard.Contains(smallFlyer.CardInstanceID) ||
			largeFlyer.MarkedDamage != 2 || groundVictim.MarkedDamage != 0 ||
			groundSurvivor.MarkedDamage != 0 {
			t.Fatalf("Heaven result: small flyer in graveyard=%t, large flyer damage=%d, ground damages=%d/%d",
				g.Players[game.Player2].Graveyard.Contains(smallFlyer.CardInstanceID),
				largeFlyer.MarkedDamage, groundVictim.MarkedDamage, groundSurvivor.MarkedDamage)
		}
		if !g.Players[game.Player1].Graveyard.Contains(spellID) {
			t.Fatal("Heaven did not put the split card into its owner's graveyard")
		}

		g.Players[game.Player1].ManaPool.Add(mana.R, 2)
		g.Players[game.Player1].ManaPool.Add(mana.C, 1)
		earth := castAftermathSplitFace(t, engine, g, spellID, zone.Graveyard,
			game.FaceAlternate, nil, 1)
		if earth.XValue != 1 || g.Players[game.Player1].ManaPool.Total() != 0 {
			t.Fatalf("Earth stack object/mana = %+v/%d, want independently chosen X=1 and {1}{R}{R}",
				earth, g.Players[game.Player1].ManaPool.Total())
		}
		engine.resolveTopOfStack(g, &TurnLog{})
		engine.applyStateBasedActions(g)
		if !g.Players[game.Player2].Graveyard.Contains(groundVictim.CardInstanceID) ||
			groundSurvivor.MarkedDamage != 1 || largeFlyer.MarkedDamage != 2 {
			t.Fatal("Earth did not deal its chosen X only to creatures without flying")
		}
		if !g.Players[game.Player1].Exile.Contains(spellID) ||
			g.Players[game.Player1].Graveyard.Contains(spellID) {
			t.Fatal("Earth cast from the graveyard did not exile the card after resolving")
		}
	})

	t.Run("Struggle_Survive", func(t *testing.T) {
		// Source review: Scryfall printing bf909dbb-6e49-4556-a37a-2738889915d1,
		// Oracle ID 0b1f2522-960c-405f-9622-4cadbc7ba545, retrieved 2026-12-26:
		// Struggle {2}{R}, instant, "Struggle deals damage to target creature
		// equal to the number of lands you control."; Survive {1}{G}, sorcery,
		// Aftermath, "Each player shuffles their graveyard into their library."
		// Rulings at https://api.scryfall.com/cards/bf909dbb-6e49-4556-a37a-2738889915d1/rulings
		// returned 11 WotC rulings, including that an empty graveyard still
		// results in its player's library being shuffled, and that an aftermath
		// spell is exiled regardless of how it leaves the stack. Official Wizards
		// Comprehensive Rules, effective 2026-11-06, verified at
		// https://magic.wizards.com/en/rules and read from
		// https://media.wizards.com/2026/downloads/MagicCompRules%2020261106.txt
		// (SHA-256 524f5195a1e5f54bb13c735edf399ac717a4458e2713f398d1a3e6877186b829):
		// 601.2a-b/f-i, 608.2c/h, 701.24a/d-e, 702.127a, 709.3a-b/709.4b-c.
		// These require a resolution-time count of the caster's lands, movement of
		// each player's graveyard cards into their own library, and aftermath exile.
		engine, g, spellID := aftermathSplitSetup(t,
			"0b1f2522-960c-405f-9622-4cadbc7ba545", "Struggle")
		addBasicLandPermanent(g, game.Player1, types.Plains)
		addBasicLandPermanent(g, game.Player1, types.Island)
		addBasicLandPermanent(g, game.Player2, types.Forest)
		target := addCreatureWithPowerToughness(g, game.Player2, 3, 3)

		g.Players[game.Player1].ManaPool.Add(mana.C, 2)
		g.Players[game.Player1].ManaPool.Add(mana.R, 1)
		castAftermathSplitFace(t, engine, g, spellID, zone.Hand, game.FaceFront,
			[]game.Target{game.PermanentTarget(target.ObjectID)}, 0)
		if g.Players[game.Player1].ManaPool.Total() != 0 {
			t.Fatal("Struggle did not pay its printed {2}{R} cost")
		}
		engine.resolveTopOfStack(g, &TurnLog{})
		if target.MarkedDamage != 2 {
			t.Fatalf("Struggle marked %d damage, want exactly the two lands Player1 controls", target.MarkedDamage)
		}
		if !g.Players[game.Player1].Graveyard.Contains(spellID) {
			t.Fatal("Struggle did not put the split card into its owner's graveyard")
		}

		ownCard := addCardToGraveyard(g, game.Player1, &game.CardDef{CardFace: game.CardFace{Name: "Player one graveyard card"}})
		opponentCard := addCardToGraveyard(g, game.Player2, &game.CardDef{CardFace: game.CardFace{Name: "Player two graveyard card"}})
		g.Players[game.Player1].ManaPool.Add(mana.C, 1)
		g.Players[game.Player1].ManaPool.Add(mana.G, 1)
		castAftermathSplitFace(t, engine, g, spellID, zone.Graveyard,
			game.FaceAlternate, nil, 0)
		if g.Players[game.Player1].ManaPool.Total() != 0 {
			t.Fatal("Survive did not pay its printed {1}{G} cost")
		}
		engine.resolveTopOfStack(g, &TurnLog{})
		if !g.Players[game.Player1].Library.Contains(ownCard) ||
			!g.Players[game.Player2].Library.Contains(opponentCard) ||
			g.Players[game.Player1].Graveyard.Contains(ownCard) ||
			g.Players[game.Player2].Graveyard.Contains(opponentCard) {
			t.Fatal("Survive did not move each player's graveyard cards into that player's library")
		}
		if !g.Players[game.Player1].Exile.Contains(spellID) {
			t.Fatal("Survive cast from the graveyard did not exile the split card")
		}
	})

	t.Run("Claim_Fame", func(t *testing.T) {
		// Source review: Scryfall printing 15b0f214-8668-4921-88ba-7ccf38c9f770,
		// Oracle ID 16da9e4b-c6ee-4e70-8653-31ca147f3b01, retrieved 2026-12-26:
		// Claim {B}, sorcery, "Return target creature card with mana value 2 or
		// less from your graveyard to the battlefield."; Fame {1}{R}, sorcery,
		// Aftermath, "Target creature gets +2/+0 and gains haste until end of
		// turn." Rulings at
		// https://api.scryfall.com/cards/15b0f214-8668-4921-88ba-7ccf38c9f770/rulings
		// returned 10 WotC rulings; the relevant aftermath rulings restrict the
		// second half to graveyard casting and exile it whenever the spell leaves
		// the stack. Official Wizards Comprehensive Rules, effective 2026-11-06,
		// verified at https://magic.wizards.com/en/rules and read from
		// https://media.wizards.com/2026/downloads/MagicCompRules%2020261106.txt
		// (SHA-256 524f5195a1e5f54bb13c735edf399ac717a4458e2713f398d1a3e6877186b829):
		// 115.1a/115.2, 400.7, 601.2a-c/f-i, 608.2b-c, 611.2a/c, 613.4c,
		// 702.10a-b, 702.127a, 709.3a-b/709.4b-c. These require the target card
		// to be in its owner's graveyard, the creature to enter, and Fame's
		// temporary power and haste changes to expire at end of turn.
		engine, g, spellID := aftermathSplitSetup(t,
			"16da9e4b-c6ee-4e70-8653-31ca147f3b01", "Claim")
		lowValue := addCardToGraveyard(g, game.Player1,
			aftermathSplitCreatureCard("Two mana creature", 2, 2, 2))
		highValue := addCardToGraveyard(g, game.Player1,
			aftermathSplitCreatureCard("Three mana creature", 3, 3, 3))
		opponentCard := addCardToGraveyard(g, game.Player2,
			aftermathSplitCreatureCard("Opponent's creature", 1, 1, 1))
		g.Players[game.Player1].ManaPool.Add(mana.B, 1)

		claim := action.CastSpellFace(spellID, game.FaceFront,
			[]game.Target{game.CardTarget(lowValue)}, 0, nil)
		if engine.applyAction(g.Clone(), game.Player1, action.CastSpellFace(spellID,
			game.FaceFront, []game.Target{game.CardTarget(highValue)}, 0, nil)) {
			t.Fatal("Claim accepted a creature card with mana value 3")
		}
		if engine.applyAction(g.Clone(), game.Player1, action.CastSpellFace(spellID,
			game.FaceFront, []game.Target{game.CardTarget(opponentCard)}, 0, nil)) {
			t.Fatal("Claim accepted a creature card in an opponent's graveyard")
		}
		if !engine.applyAction(g, game.Player1, claim) {
			t.Fatal("Claim could not target its owner's creature card with mana value 2")
		}
		if g.Players[game.Player1].ManaPool.Total() != 0 {
			t.Fatal("Claim did not pay its printed {B} cost")
		}
		engine.resolveTopOfStack(g, &TurnLog{})
		returned := aftermathSplitPermanentForCard(g, lowValue)
		if returned == nil || returned.Controller != game.Player1 ||
			g.Players[game.Player1].Graveyard.Contains(lowValue) ||
			!g.Players[game.Player1].Graveyard.Contains(highValue) ||
			!g.Players[game.Player2].Graveyard.Contains(opponentCard) {
			t.Fatal("Claim did not return the chosen low-mana-value creature from its owner's graveyard")
		}
		if !g.Players[game.Player1].Graveyard.Contains(spellID) {
			t.Fatal("Claim did not put the split card into its owner's graveyard")
		}

		g.Players[game.Player1].ManaPool.Add(mana.C, 1)
		g.Players[game.Player1].ManaPool.Add(mana.R, 1)
		castAftermathSplitFace(t, engine, g, spellID, zone.Graveyard,
			game.FaceAlternate, []game.Target{game.PermanentTarget(returned.ObjectID)}, 0)
		if g.Players[game.Player1].ManaPool.Total() != 0 {
			t.Fatal("Fame did not pay its printed {1}{R} cost")
		}
		engine.resolveTopOfStack(g, &TurnLog{})
		view := findPermanentView(t, observe(g, game.Player1), returned.ObjectID)
		if got := effectivePower(g, returned); got != 4 ||
			view.HasKeyword(game.Haste) == false {
			t.Fatalf("Fame result power=%d haste=%t, want +2/+0 and haste", got, view.HasKeyword(game.Haste))
		}
		if got, defined := effectiveToughness(g, returned); !defined || got != 2 {
			t.Fatalf("Fame toughness=%d (defined=%t), want unchanged 2", got, defined)
		}
		if !g.Players[game.Player1].Exile.Contains(spellID) {
			t.Fatal("Fame cast from the graveyard did not exile the split card")
		}
		expireCleanupDurations(g)
		view = findPermanentView(t, observe(g, game.Player1), returned.ObjectID)
		if effectivePower(g, returned) != 2 || view.HasKeyword(game.Haste) {
			t.Fatal("Fame's +2/+0 or haste lasted beyond end of turn")
		}
	})

	t.Run("Farm_Market", func(t *testing.T) {
		// Source review: Scryfall printing fe3b32dc-f7e6-455c-b9d1-c7f8d6259179,
		// Oracle ID 2ab857cc-64b9-4115-8fa5-6dfae9edbdb5, retrieved 2026-12-26:
		// Farm {2}{W}, instant, "Destroy target attacking or blocking creature.";
		// Market {2}{U}, sorcery, Aftermath, "Draw two cards, then discard two
		// cards." Rulings at
		// https://api.scryfall.com/cards/fe3b32dc-f7e6-455c-b9d1-c7f8d6259179/rulings
		// returned 10 WotC rulings; the relevant aftermath rulings restrict the
		// second half to graveyard casting and exile it whenever it leaves the
		// stack. Official Wizards Comprehensive Rules, effective 2026-11-06,
		// verified at https://magic.wizards.com/en/rules and read from
		// https://media.wizards.com/2026/downloads/MagicCompRules%2020261106.txt
		// (SHA-256 524f5195a1e5f54bb13c735edf399ac717a4458e2713f398d1a3e6877186b829):
		// 115.1a/115.2, 506.1, 508.1, 509.1, 601.2a-c/f-i, 608.2b-c/e, 701.8a-c,
		// 701.9a-b, 701.24a/d-e, 702.127a, 709.3a-b/709.4b-c, 121.1-2. These
		// require combat-state target legality, destruction, two individual draws,
		// the player's choice of two discards after drawing, and aftermath exile.
		engine, g, spellID := aftermathSplitSetup(t,
			"2ab857cc-64b9-4115-8fa5-6dfae9edbdb5", "Farm")
		attacker := addCombatCreaturePermanentWithPower(g, game.Player2, 2)
		g.Turn.ActivePlayer = game.Player2
		g.Turn.PriorityPlayer = game.Player2
		g.Turn.Phase = game.PhaseCombat
		g.Turn.Step = game.StepDeclareAttackers
		g.Combat = &game.CombatState{}
		attack := mustDeclareAttackersPayload(t, action.DeclareAttackers([]game.AttackDeclaration{{
			Attacker: attacker.ObjectID,
			Target:   game.AttackTarget{Player: game.Player1},
		}}))
		if !engine.applyDeclareAttackers(g, game.Player2, attack) {
			t.Fatal("could not establish an attacking creature for Farm's target")
		}
		g.Turn.PriorityPlayer = game.Player1
		g.Players[game.Player1].ManaPool.Add(mana.C, 2)
		g.Players[game.Player1].ManaPool.Add(mana.W, 1)
		castAftermathSplitFace(t, engine, g, spellID, zone.Hand, game.FaceFront,
			[]game.Target{game.PermanentTarget(attacker.ObjectID)}, 0)
		if g.Players[game.Player1].ManaPool.Total() != 0 {
			t.Fatal("Farm did not pay its printed {2}{W} cost")
		}
		engine.resolveTopOfStack(g, &TurnLog{})
		if !g.Players[game.Player2].Graveyard.Contains(attacker.CardInstanceID) ||
			!g.Players[game.Player1].Graveyard.Contains(spellID) {
			t.Fatal("Farm did not destroy its attacking target and go to its owner's graveyard")
		}

		setMainPhasePriority(g, game.Player1)
		oldHandCard := addCardToHand(g, game.Player1, &game.CardDef{CardFace: game.CardFace{Name: "Earlier hand card"}})
		drawA := addCardToLibrary(g, game.Player1, &game.CardDef{CardFace: game.CardFace{Name: "Market draw A"}})
		drawB := addCardToLibrary(g, game.Player1, &game.CardDef{CardFace: game.CardFace{Name: "Market draw B"}})
		g.Players[game.Player1].ManaPool.Add(mana.C, 2)
		g.Players[game.Player1].ManaPool.Add(mana.U, 1)
		market := castAftermathSplitFace(t, engine, g, spellID, zone.Graveyard,
			game.FaceAlternate, nil, 0)
		if market.SourceZone != zone.Graveyard || g.Players[game.Player1].ManaPool.Total() != 0 {
			t.Fatalf("Market stack object/cost = %+v/%d, want graveyard cast paying {2}{U}",
				market, g.Players[game.Player1].ManaPool.Total())
		}
		discardRequests := 0
		agents := conspireTestAgent(func(request game.ChoiceRequest) []int {
			discardRequests++
			if discardRequests != 1 {
				t.Fatalf("Market discard requests = %d, want one two-card choice", discardRequests)
			}
			wanted := map[string]bool{
				"Earlier hand card": true,
				"Market draw A":     true,
				"Market draw B":     true,
			}
			observed := make(map[string]bool, len(wanted))
			var choices []int
			for _, option := range request.Options {
				if option.Card.Exists && wanted[option.Card.Val.Name] {
					observed[option.Card.Val.Name] = true
					if option.Card.Val.Name == "Market draw B" {
						continue
					}
					delete(wanted, option.Card.Val.Name)
					choices = append(choices, option.Index)
				}
			}
			if len(choices) != 2 || !observed["Earlier hand card"] ||
				!observed["Market draw A"] || !observed["Market draw B"] {
				t.Fatalf("Market did not offer the earlier card and both draws before discarding: %+v",
					request.Options)
			}
			return choices
		})
		engine.resolveTopOfStackWithChoices(g, agents, &TurnLog{})
		if discardRequests != 1 ||
			!g.Players[game.Player1].Graveyard.Contains(oldHandCard) ||
			!g.Players[game.Player1].Graveyard.Contains(drawA) ||
			g.Players[game.Player1].Graveyard.Contains(drawB) ||
			!g.Players[game.Player1].Hand.Contains(drawB) ||
			g.Players[game.Player1].Hand.Size() != 1 {
			t.Fatal("Market did not draw two before choosing and discarding exactly two cards")
		}
		if !g.Players[game.Player1].Exile.Contains(spellID) {
			t.Fatal("Market cast from the graveyard did not exile the split card")
		}
	})
}

func aftermathSplitSetup(t *testing.T, oracleID, frontName string) (*Engine, *game.Game, id.ID) {
	t.Helper()
	registry := cards.NewDefaultRegistry()
	def, err := registry.LookupOracleID(oracleID)
	if err != nil {
		t.Fatalf("exact Oracle-ID lookup for %s failed: %v", frontName, err)
	}
	if def == nil || def.Name != frontName {
		t.Fatalf("Oracle ID %s returned definition %v, want front face %q", oracleID, def, frontName)
	}
	engine := NewEngineWithPrograms(nil, registry.Programs())
	g := game.NewGame([game.NumPlayers]game.PlayerConfig{})
	setMainPhasePriority(g, game.Player1)
	spellID := addCardToHand(g, game.Player1, def)
	return engine, g, spellID
}

func castAftermathSplitFace(
	t *testing.T,
	engine *Engine,
	g *game.Game,
	spellID id.ID,
	source zone.Type,
	face game.FaceIndex,
	targets []game.Target,
	x int,
) *game.StackObject {
	t.Helper()
	var cast action.Action
	switch source {
	case zone.Hand:
		cast = action.CastSpellFace(spellID, face, targets, x, nil)
	case zone.Graveyard:
		cast = action.CastSpellFaceFromZone(spellID, source, face, targets, x, nil)
	default:
		t.Fatalf("test cast helper does not support source zone %v", source)
	}
	if !engine.applyAction(g, game.Player1, cast) {
		t.Fatalf("could not cast face %v of card %v from %v", face, spellID, source)
	}
	obj, ok := g.Stack.Peek()
	if !ok || obj.Face != face || obj.SourceZone != source {
		t.Fatalf("stack object = %+v, want face %v cast from %v", obj, face, source)
	}
	return obj
}

func aftermathSplitCreatureCard(name string, manaValue, power, toughness int) *game.CardDef {
	return &game.CardDef{CardFace: game.CardFace{
		Name:      name,
		ManaCost:  opt.Val(cost.Mana{cost.O(manaValue)}),
		Types:     []types.Card{types.Creature},
		Power:     opt.Val(game.PT{Value: power}),
		Toughness: opt.Val(game.PT{Value: toughness}),
	}}
}

func aftermathSplitPermanentForCard(g *game.Game, cardID id.ID) *game.Permanent {
	for _, permanent := range g.Battlefield {
		if permanent.CardInstanceID == cardID {
			return permanent
		}
	}
	return nil
}
