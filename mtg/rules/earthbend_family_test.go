package rules

import (
	"slices"
	"testing"

	"github.com/natefinch/council4/mtg/cards"
	"github.com/natefinch/council4/mtg/game"
	"github.com/natefinch/council4/mtg/game/action"
	"github.com/natefinch/council4/mtg/game/color"
	"github.com/natefinch/council4/mtg/game/cost"
	"github.com/natefinch/council4/mtg/game/counter"
	"github.com/natefinch/council4/mtg/game/id"
	"github.com/natefinch/council4/mtg/game/mana"
	"github.com/natefinch/council4/mtg/game/types"
	"github.com/natefinch/council4/mtg/game/zone"
	"github.com/natefinch/council4/opt"
)

func TestBadgermoleEarthbendAndTrample(t *testing.T) {
	t.Run("Badgermole", func(t *testing.T) {
		// Source review: pinned Oracle corpus SHA-256
		// 6da9ced0e19bd384771ab8f14051cc45a8dc90302082b875fa6e039d2399a1b4;
		// Oracle ID 2084a7f6-226b-4fb4-a30e-703f674d33b4, revision
		// aabbd420-b7fc-496f-9168-bad823d51d9e, printing
		// aabbd420-b7fc-496f-9168-bad823d51d9e. Its current Scryfall rulings
		// URL https://api.scryfall.com/cards/aabbd420-b7fc-496f-9168-bad823d51d9e/rulings
		// returned six WotC rulings dated 2025-10-02, including that
		// earthbend keeps the land type and its other characteristics and
		// returns the departed land tapped. Official Wizards Comprehensive
		// Rules effective November 6, 2026,
		// https://media.wizards.com/2026/downloads/MagicCompRules%2020261106.txt,
		// linked from https://magic.wizards.com/en/rules, read 701.66
		// (earthbend), 400.7 (new objects after zone changes),
		// 603.2/603.6-603.7 (trigger conditions and zone-change triggers),
		// 613.1/613.4 (layers and power/toughness), and 702.10/702.19
		// (haste/trample). These require a targeted controlled land to remain a
		// land, become a hasty 0/0 creature, receive two counters, and return
		// tapped after dying; the trample grant applies to controlled creatures
		// with +1/+1 counters. Oracle text:
		// "When this creature enters, earthbend 2. (Target land you control
		// becomes a 0/0 creature with haste that's still a land. Put two +1/+1
		// counters on it. When it dies or is exiled, return it to the
		// battlefield tapped.) Creatures you control with +1/+1 counters on
		// them have trample."
		g, engine, land, landCardID, _ := castEarthbendFamilyMember(t, "Badgermole", "2084a7f6-226b-4fb4-a30e-703f674d33b4",
			4, earthbendDeathManaLandDef())
		friend := addCombatPermanent(g, game.Player1, earthbendTestCreature("Countered ally"))
		friend.Counters.Add(counter.PlusOnePlusOne, 1)
		opponent := addCombatPermanent(g, game.Player2, earthbendTestCreature("Opponent"))
		opponent.Counters.Add(counter.PlusOnePlusOne, 1)

		if !permanentHasType(g, land, types.Land) || !permanentHasType(g, land, types.Creature) {
			t.Fatal("earthbent permanent types do not include both land and creature")
		}
		if got := effectivePower(g, land); got != 2 {
			t.Fatalf("earthbent land power = %d, want 2", got)
		}
		if got, ok := effectiveToughness(g, land); !ok || got != 2 {
			t.Fatalf("earthbent land toughness = %d, ok %t, want 2", got, ok)
		}
		if got := land.Counters.Get(counter.PlusOnePlusOne); got != 2 {
			t.Fatalf("earthbend counters = %d, want 2", got)
		}
		if !hasKeyword(g, land, game.Haste) || !hasKeyword(g, land, game.Trample) {
			t.Fatal("earthbent land lacks haste or Badgermole-granted trample")
		}
		if !hasKeyword(g, friend, game.Trample) {
			t.Fatal("controlled creature with a +1/+1 counter did not gain trample")
		}
		if hasKeyword(g, opponent, game.Trample) {
			t.Fatal("opponent's countered creature incorrectly gained trample")
		}

		// Sacrificing the earthbent land through its own mana ability exercises
		// the dies return clause and the printed mana ability in one game.
		if !engine.applyAction(g, game.Player1, action.ActivateAbility(land.ObjectID, 0, nil, 0)) {
			t.Fatal("activating the earthbent land's sacrifice-for-mana ability = false")
		}
		if !g.Players[game.Player1].Graveyard.Contains(landCardID) {
			t.Fatal("sacrificed earthbent land did not enter its owner's graveyard")
		}
		if !engine.putTriggeredAbilitiesOnStack(g) {
			t.Fatal("earthbend death trigger was not put on the stack")
		}
		engine.resolveTopOfStack(g, &TurnLog{})

		returned := permanentForCard(g, landCardID)
		if returned == nil {
			t.Fatal("earthbent land did not return after dying")
		}
		if returned.ObjectID == land.ObjectID {
			t.Fatal("returned land reused the departed permanent object")
		}
		if !returned.Tapped {
			t.Fatal("land returned from death untapped, want tapped")
		}
		if !permanentHasType(g, returned, types.Land) || permanentHasType(g, returned, types.Creature) {
			t.Fatal("returned permanent should be a land and no longer be a creature")
		}
		if got := returned.Counters.Get(counter.PlusOnePlusOne); got != 0 {
			t.Fatalf("returned land has %d +1/+1 counters, want 0", got)
		}
	})
}

func TestBadgermoleCubEarthbendAndCreatureMana(t *testing.T) {
	t.Run("Badgermole_Cub", func(t *testing.T) {
		// Source review: pinned Oracle corpus SHA-256
		// 6da9ced0e19bd384771ab8f14051cc45a8dc90302082b875fa6e039d2399a1b4;
		// Oracle ID 2b0afb89-0944-4861-b9c3-e909e2ac215e, revision
		// 340c5799-4964-44dd-8c48-8f3f3aba5211, printing
		// 340c5799-4964-44dd-8c48-8f3f3aba5211. Its current Scryfall rulings
		// URL https://api.scryfall.com/cards/340c5799-4964-44dd-8c48-8f3f3aba5211/rulings
		// returned eight WotC rulings dated 2025-10-02; the Cub's trigger
		// requires the creature itself to be tapped for its own mana ability,
		// not tapped to pay for another object's mana ability. Official Wizards
		// Comprehensive Rules effective November 6, 2026,
		// https://media.wizards.com/2026/downloads/MagicCompRules%2020261106.txt,
		// read 701.66 (earthbend), 605.1 (mana abilities), 603.2 (trigger
		// conditions), 613.1/613.4 (layers and counters), and 702.10 (haste).
		// The land remains a land, is a 1/1 hasty creature after one counter,
		// and a tapped creature's own mana ability adds the Cub's extra {G}.
		// Oracle text: "When this creature enters, earthbend 1. (Target land
		// you control becomes a 0/0 creature with haste that's still a land.
		// Put a +1/+1 counter on it. When it dies or is exiled, return it to
		// the battlefield tapped.) Whenever you tap a creature for mana, add
		// an additional {G}."
		g, engine, land, _, cub := castEarthbendFamilyMember(t, "Badgermole Cub", "2b0afb89-0944-4861-b9c3-e909e2ac215e",
			1, earthbendManaLandDef())

		if !permanentHasType(g, land, types.Land) || !permanentHasType(g, land, types.Creature) {
			t.Fatal("earthbent land does not retain land type and gain creature type")
		}
		if got := effectivePower(g, land); got != 1 {
			t.Fatalf("earthbent land power = %d, want 1", got)
		}
		if got, ok := effectiveToughness(g, land); !ok || got != 1 {
			t.Fatalf("earthbent land toughness = %d, ok %t, want 1", got, ok)
		}
		if got := land.Counters.Get(counter.PlusOnePlusOne); got != 1 {
			t.Fatalf("earthbend counters = %d, want 1", got)
		}

		if !engine.applyAction(g, game.Player1, action.ActivateAbility(land.ObjectID, 0, nil, 0)) {
			t.Fatal("activating the earthbent creature's own mana ability = false")
		}
		if got := g.Players[game.Player1].ManaPool.Amount(mana.G); got != 2 {
			t.Fatalf("green mana after creature taps for its own mana = %d, want 2", got)
		}
		if got := g.Stack.Size(); got != 0 {
			t.Fatalf("stack size after Cub mana trigger = %d, want 0 for a mana ability trigger", got)
		}

		manaRock := addCombatPermanent(g, game.Player1, earthbendManaRockTapsCreatureDef())
		if !engine.applyAction(g, game.Player1, action.ActivateAbility(manaRock.ObjectID, 0, nil, 0)) {
			t.Fatal("activating artifact mana ability that taps another creature = false")
		}
		cubAfterCost, exists := permanentByObjectID(g, cub.ObjectID)
		if !exists || !cubAfterCost.Tapped {
			t.Fatal("artifact mana ability did not tap Badgermole Cub as an additional cost")
		}
		if got := g.Players[game.Player1].ManaPool.Amount(mana.G); got != 3 {
			t.Fatalf("green mana after artifact taps another creature = %d, want 3 (Cub must not trigger)", got)
		}
		if got := g.Stack.Size(); got != 0 {
			t.Fatalf("stack size after artifact taps another creature = %d, want 0", got)
		}
	})
}

func TestEarthbendingStudentVigilanceAndEarthbend(t *testing.T) {
	t.Run("Earthbending_Student", func(t *testing.T) {
		// Source review: pinned Oracle corpus SHA-256
		// 6da9ced0e19bd384771ab8f14051cc45a8dc90302082b875fa6e039d2399a1b4;
		// Oracle ID 8f8fd2ba-df0e-49bd-a916-cc4f50b9fa24, revision
		// 1f068ce9-f4c2-4d40-bfa3-7f21f6d3b0b7, printing
		// 1f068ce9-f4c2-4d40-bfa3-7f21f6d3b0b7. Its current Scryfall rulings
		// URL https://api.scryfall.com/cards/1f068ce9-f4c2-4d40-bfa3-7f21f6d3b0b7/rulings
		// returned six WotC rulings dated 2025-10-02, clarifying that the
		// earthbent permanent remains a land and returns tapped after exile.
		// Official Wizards Comprehensive Rules effective November 6, 2026,
		// https://media.wizards.com/2026/downloads/MagicCompRules%2020261106.txt,
		// read 701.66 (earthbend), 302.6 (summoning sickness),
		// 400.7 (new object), 603.2/603.6-603.7 (triggers),
		// 613.1/613.4 (layers), and 702.10/702.20 (haste/vigilance). These
		// require the targeted land to be a hasty creature that remains a land,
		// and require a land creature's attack to leave it untapped before it is
		// exiled and returned tapped. Oracle text: "When this creature enters,
		// earthbend 2. (Target land you control becomes a 0/0 creature with
		// haste that's still a land. Put two +1/+1 counters on it. When it
		// dies or is exiled, return it to the battlefield tapped.) Land
		// creatures you control have vigilance. (Attacking doesn't cause them
		// to tap.)"
		g, engine, land, landCardID, _ := castEarthbendFamilyMember(t, "Earthbending Student", "8f8fd2ba-df0e-49bd-a916-cc4f50b9fa24",
			2, earthbendExileLandDef())

		if !permanentHasType(g, land, types.Land) || !permanentHasType(g, land, types.Creature) {
			t.Fatal("earthbent permanent types do not include both land and creature")
		}
		if got := land.Counters.Get(counter.PlusOnePlusOne); got != 2 {
			t.Fatalf("earthbend counters = %d, want 2", got)
		}
		if !hasKeyword(g, land, game.Haste) || !hasKeyword(g, land, game.Vigilance) {
			t.Fatal("earthbent land lacks haste or Earthbending Student-granted vigilance")
		}
		if !slices.Contains(effectivePermanentValues(g, land).colors, color.Green) {
			t.Fatal("earthbend changed the target land's color")
		}

		g.Turn.ActivePlayer = game.Player1
		g.Turn.PriorityPlayer = game.Player1
		g.Turn.Phase = game.PhaseCombat
		g.Turn.Step = game.StepDeclareAttackers
		g.Combat = &game.CombatState{}
		if !engine.applyAction(g, game.Player1, action.DeclareAttackers([]game.AttackDeclaration{{
			Attacker: land.ObjectID,
			Target:   game.AttackTarget{Player: game.Player2},
		}})) {
			t.Fatal("declaring the newly earthbent land creature as an attacker = false")
		}
		attackingLand, exists := permanentByObjectID(g, land.ObjectID)
		if !exists {
			t.Fatal("attacking earthbent land left the battlefield")
		}
		if attackingLand.Tapped {
			t.Fatal("vigilance land creature tapped to attack")
		}

		if !engine.applyAction(g, game.Player1, action.ActivateAbility(land.ObjectID, 0, nil, 0)) {
			t.Fatal("activating the untapped land's tap-to-exile ability = false")
		}
		engine.resolveTopOfStack(g, &TurnLog{})
		if !g.Players[game.Player1].Exile.Contains(landCardID) {
			t.Fatal("land's activated ability did not exile it")
		}
		if !engine.putTriggeredAbilitiesOnStack(g) {
			t.Fatal("earthbend exile trigger was not put on the stack")
		}
		engine.resolveTopOfStack(g, &TurnLog{})

		returned := permanentForCard(g, landCardID)
		if returned == nil {
			t.Fatal("earthbent land did not return after exile")
		}
		if !returned.Tapped {
			t.Fatal("land returned from exile untapped, want tapped")
		}
		if !permanentHasType(g, returned, types.Land) || permanentHasType(g, returned, types.Creature) {
			t.Fatal("returned permanent should be a land and no longer be a creature")
		}
		if got := effectivePermanentValues(g, returned).colors; !slices.Equal(got, []color.Color{color.Green}) {
			t.Fatalf("returned land colors = %v, want its original green color", got)
		}
	})
}

func castEarthbendFamilyMember(t *testing.T, name, oracleID string, generic int, landDef *game.CardDef) (*game.Game, *Engine, *game.Permanent, id.ID, *game.Permanent) {
	t.Helper()
	registry := cards.NewDefaultRegistry()
	def, err := registry.LookupOracleID(oracleID)
	if err != nil {
		t.Fatalf("look up registered %s (%s): %v", name, oracleID, err)
	}
	if def.Name != name {
		t.Fatalf("registered Oracle ID %s resolves to %q, want %q", oracleID, def.Name, name)
	}

	g := game.NewGame([game.NumPlayers]game.PlayerConfig{})
	engine := NewEngineWithPrograms(nil, registry.Programs())
	land := addCombatPermanent(g, game.Player1, landDef)
	cardID := addCardToHand(g, game.Player1, def)
	g.Turn.Phase = game.PhasePrecombatMain
	g.Turn.Step = game.StepNone
	g.Players[game.Player1].ManaPool.Add(mana.C, generic)
	g.Players[game.Player1].ManaPool.Add(mana.G, 1)

	if !engine.applyAction(g, game.Player1, action.CastSpell(cardID, nil, 0, nil)) {
		t.Fatalf("casting registered %s = false", name)
	}
	engine.resolveTopOfStack(g, &TurnLog{})
	source := permanentForCard(g, cardID)
	if source == nil {
		t.Fatalf("%s did not resolve to the battlefield", name)
	}
	if !engine.putTriggeredAbilitiesOnStack(g) {
		t.Fatalf("%s's earthbend enter trigger was not put on the stack", name)
	}
	engine.resolveTopOfStack(g, &TurnLog{})
	return g, engine, land, land.CardInstanceID, source
}

func earthbendTestCreature(name string) *game.CardDef {
	return &game.CardDef{CardFace: game.CardFace{
		Name:      name,
		Types:     []types.Card{types.Creature},
		Power:     opt.Val(game.PT{Value: 2}),
		Toughness: opt.Val(game.PT{Value: 2}),
	}}
}

func earthbendManaLandDef() *game.CardDef {
	return &game.CardDef{CardFace: game.CardFace{
		Name:          "Earthbend Test Forest",
		Types:         []types.Card{types.Land},
		Subtypes:      []types.Sub{types.Forest},
		ManaAbilities: []game.ManaAbility{game.TapManaAbility(mana.G)},
	}}
}

func earthbendDeathManaLandDef() *game.CardDef {
	return &game.CardDef{CardFace: game.CardFace{
		Name:     "Death-Return Test Forest",
		Types:    []types.Card{types.Land},
		Subtypes: []types.Sub{types.Forest},
		ManaAbilities: []game.ManaAbility{{
			Text:            "Sacrifice this land: Add {G}.",
			AdditionalCosts: []cost.Additional{{Kind: cost.AdditionalSacrificeSource, Text: "Sacrifice this land"}},
			Content: game.Mode{Sequence: []game.Instruction{{
				Primitive: game.AddMana{Amount: game.Fixed(1), ManaColor: mana.G},
			}}}.Ability(),
		}},
	}}
}

func earthbendExileLandDef() *game.CardDef {
	return &game.CardDef{
		ColorIdentity: color.NewIdentity(color.Green),
		CardFace: game.CardFace{
			Name:     "Exile-Return Test Forest",
			Types:    []types.Card{types.Land},
			Subtypes: []types.Sub{types.Forest},
			Colors:   []color.Color{color.Green},
			ActivatedAbilities: []game.ActivatedAbility{{
				Text:            "{T}: Exile this land.",
				AdditionalCosts: cost.Tap,
				ZoneOfFunction:  zone.Battlefield,
				Content: game.Mode{Sequence: []game.Instruction{{
					Primitive: game.MovePermanent{Object: game.SourcePermanentReference(), Destination: zone.Exile},
				}}}.Ability(),
			}},
		},
	}
}

func earthbendManaRockTapsCreatureDef() *game.CardDef {
	return &game.CardDef{CardFace: game.CardFace{
		Name:  "Mana Rock that Taps a Creature",
		Types: []types.Card{types.Artifact},
		ManaAbilities: []game.ManaAbility{{
			Text: "{T}, Tap an untapped creature you control: Add {G}.",
			AdditionalCosts: []cost.Additional{
				{Kind: cost.AdditionalTap},
				{
					Kind:               cost.AdditionalTapPermanents,
					Text:               "Tap an untapped creature you control",
					Amount:             1,
					MatchPermanentType: true,
					PermanentType:      types.Creature,
				},
			},
			Content: game.Mode{Sequence: []game.Instruction{{
				Primitive: game.AddMana{Amount: game.Fixed(1), ManaColor: mana.G},
			}}}.Ability(),
		}},
	}}
}
