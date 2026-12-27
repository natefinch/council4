package rules

import (
	"slices"
	"testing"

	"github.com/natefinch/council4/mtg/cards"
	"github.com/natefinch/council4/mtg/game"
	"github.com/natefinch/council4/mtg/game/action"
	"github.com/natefinch/council4/mtg/game/color"
	"github.com/natefinch/council4/mtg/game/id"
	"github.com/natefinch/council4/mtg/game/mana"
	"github.com/natefinch/council4/mtg/game/types"
	"github.com/natefinch/council4/mtg/game/zone"
	"github.com/natefinch/council4/opt"
)

// Source review: exact Oracle identities, printing revisions, type lines and
// text are from pinned corpus SHA-256
// 6da9ced0e19bd384771ab8f14051cc45a8dc90302082b875fa6e039d2399a1b4.
// Heart of Yavimaya, Oracle ID 6c9a854c-0509-4ed4-9d94-c45b823b65e5,
// printing c05b097f-5b76-49b7-88fb-aef56431df39, Land, green color identity:
// "If this land would enter, sacrifice a Forest instead. If you do, put this
// land onto the battlefield. If you don't, put it into its owner's graveyard.
// {T}: Add {G}.
// {T}: Target creature gets +1/+1 until end of turn."
// Its rulings URI
// https://api.scryfall.com/cards/c05b097f-5b76-49b7-88fb-aef56431df39/rulings
// returned one WotC ruling dated 2004-10-04: "You have to sacrifice a forest
// before this card is put onto the battlefield, and no matter how it is put
// onto the battlefield."
// Kjeldoran Outpost, Oracle ID 8b370db5-dfb9-4ea0-9017-bae3e767b041,
// printing db90c357-26e3-4ab2-a280-0d8d74b95048, Land, white color identity:
// "If this land would enter, sacrifice a Plains instead. If you do, put this
// land onto the battlefield. If you don't, put it into its owner's graveyard.
// {T}: Add {W}.
// {1}{W}, {T}: Create a 1/1 white Soldier creature token."
// Its rulings URI
// https://api.scryfall.com/cards/db90c357-26e3-4ab2-a280-0d8d74b95048/rulings
// returned one WotC ruling dated 2004-10-04: "You have to sacrifice a plains
// before this card is put onto the battlefield. You have to do this no matter
// how it is put onto the battlefield."
// Lotus Vale, Oracle ID 01fc5bb3-ebd7-4ab4-8aef-2ece1e1d9b7c, printing
// 2e5cd12a-2a07-44a8-8eac-de00d26fe9e3, Land, colorless identity:
// "If this land would enter, sacrifice two untapped lands instead. If you do,
// put this land onto the battlefield. If you don't, put it into its owner's
// graveyard.
// {T}: Add three mana of any one color."
// Its rulings URI
// https://api.scryfall.com/cards/2e5cd12a-2a07-44a8-8eac-de00d26fe9e3/rulings
// returned one WotC ruling dated 2008-04-01: "If you don't sacrifice the lands,
// Lotus Vale never enters — it goes directly to your graveyard."
// Scorched Ruins, Oracle ID 6ee68855-c8c5-422b-88da-163c09a96416, printing
// 75a4e843-937c-47fb-8768-0f42c5cb4e4f, Land, colorless identity:
// "If this land would enter, sacrifice two untapped lands instead. If you do,
// put this land onto the battlefield. If you don't, put it into its owner's
// graveyard.
// {T}: Add {C}{C}{C}{C}."
// Its rulings URI
// https://api.scryfall.com/cards/75a4e843-937c-47fb-8768-0f42c5cb4e4f/rulings
// returned one WotC ruling dated 2008-04-01: "If you don't sacrifice the lands,
// Scorched Ruins never enters — it goes directly to your graveyard."
// All four full rulings responses were retrieved 2026-12-26 from their printing
// URIs and contained exactly the one ruling summarized above.
//
// Rules source: current official Wizards Comprehensive Rules, effective
// November 6, 2026, linked from https://magic.wizards.com/en/rules and read at
// https://media.wizards.com/2026/downloads/MagicCompRules%2020261106.txt
// (SHA-256 524f5195a1e5f54bb13c735edf399ac717a4458e2713f398d1a3e6877186b829).
// Read 614.1a and 614.12/12a: "instead" makes these replacement effects, their
// applicability is checked using the would-be entrant, and entry choices occur
// before battlefield publication; 701.21a and 118.3 require paying sacrifice by
// moving controlled permanents to their owners' graveyards, and prohibit
// choosing resources that cannot pay the whole cost. Read 117.1b and 602.1a-b
// for priority and activation costs; 605.1a/3a-b classify the untargeted mana
// abilities and make them resolve immediately. Read 115.1c and 608.2b for
// Heart's target declaration and resolution legality; 613.4c, 611.2a and 514.2
// require its +1/+1 to apply as a temporary power/toughness effect through end
// of turn. CR 111.4 defines the unnamed Soldier token's name and subtype.

func sacrificeEntryLandCard(t *testing.T, oracleID, name string) *game.CardDef {
	t.Helper()
	def, err := cards.NewDefaultRegistry().LookupOracleID(oracleID)
	if err != nil {
		t.Fatalf("default-registry lookup for %s (%s): %v", name, oracleID, err)
	}
	if def.Name != name {
		t.Fatalf("oracle %s resolved to %q, want %q", oracleID, def.Name, name)
	}
	return def
}

func sacrificeEntryChoices(t *testing.T, manaChoice int) [game.NumPlayers]PlayerAgent {
	t.Helper()
	agent := &costedObservationAgent{t: t, choose: func(_ PlayerObservation, request game.ChoiceRequest) []int {
		if request.Kind == game.ChoiceMay {
			return []int{1}
		}
		if request.Kind == game.ChoiceResolution && request.Prompt == "Choose a color" {
			return []int{manaChoice}
		}
		return request.DefaultSelection
	}}
	return reboundKickerAgents(agent)
}

func playSacrificeEntryLand(
	t *testing.T,
	g *game.Game,
	engine *Engine,
	def *game.CardDef,
	agents [game.NumPlayers]PlayerAgent,
) (*game.Permanent, id.ID) {
	t.Helper()
	cardID := addCardToHand(g, game.Player1, def)
	setMainPhasePriority(g, game.Player1)
	if !engine.applyActionWithChoices(g, game.Player1, action.PlayLand(cardID), agents, &TurnLog{}) {
		t.Fatalf("playing %s failed", def.Name)
	}
	permanent := permanentByCardID(g, cardID)
	if permanent == nil {
		t.Fatalf("%s did not enter the battlefield", def.Name)
	}
	return permanent, cardID
}

func TestHeartOfYavimayaPaysForestAndUsesBothAbilities(t *testing.T) {
	t.Run("Heart_of_Yavimaya", func(t *testing.T) {
		testHeartOfYavimayaPaysForestAndUsesBothAbilities(t)
	})
}

func testHeartOfYavimayaPaysForestAndUsesBothAbilities(t *testing.T) {
	g := game.NewGame([game.NumPlayers]game.PlayerConfig{})
	engine := NewEngine(nil)
	def := sacrificeEntryLandCard(t, "6c9a854c-0509-4ed4-9d94-c45b823b65e5", "Heart of Yavimaya")
	g.Turn.LandsAllowedThisTurn = 2

	nonForest1 := addBasicLandPermanent(g, game.Player1, types.Mountain)
	forest1 := addBasicLandPermanent(g, game.Player1, types.Forest)
	nonForest2 := addBasicLandPermanent(g, game.Player1, types.Island)
	forest2 := addBasicLandPermanent(g, game.Player1, types.Forest)
	heartForMana, _ := playSacrificeEntryLand(t, g, engine, def, sacrificeEntryChoices(t, -1))
	heartForPump, _ := playSacrificeEntryLand(t, g, engine, def, sacrificeEntryChoices(t, -1))

	for _, forest := range []*game.Permanent{forest1, forest2} {
		if !g.Players[game.Player1].Graveyard.Contains(forest.CardInstanceID) {
			t.Fatalf("Forest %v was not sacrificed as the entry replacement cost", forest.CardInstanceID)
		}
	}
	for _, other := range []*game.Permanent{nonForest1, nonForest2} {
		if _, remains := permanentByObjectID(g, other.ObjectID); !remains {
			t.Fatalf("non-Forest land %v was incorrectly sacrificed", other.ObjectID)
		}
	}

	setMainPhasePriority(g, game.Player1)
	if !engine.applyActionWithChoices(g, game.Player1, action.ActivateAbility(
		heartForMana.ObjectID, def.ManaAbilityIndex(0), nil, 0,
	), sacrificeEntryChoices(t, -1), &TurnLog{}) {
		t.Fatal("activating Heart of Yavimaya's green mana ability failed")
	}
	if got := g.Players[game.Player1].ManaPool.Amount(mana.G); got != 1 {
		t.Fatalf("green mana = %d, want 1", got)
	}

	target := addCombatPermanent(g, game.Player1, &game.CardDef{CardFace: game.CardFace{
		Name:      "Pump Target",
		Types:     []types.Card{types.Creature},
		Power:     opt.Val(game.PT{Value: 2}),
		Toughness: opt.Val(game.PT{Value: 2}),
	}})
	setMainPhasePriority(g, game.Player1)
	if !engine.applyActionWithChoices(g, game.Player1, action.ActivateAbility(
		heartForPump.ObjectID,
		def.ActivatedAbilityIndex(0),
		[]game.Target{game.PermanentTarget(target.ObjectID)},
		0,
	), sacrificeEntryChoices(t, -1), &TurnLog{}) {
		t.Fatal("activating Heart of Yavimaya's targeted pump failed")
	}
	engine.resolveTopOfStackWithChoices(g, sacrificeEntryChoices(t, -1), &TurnLog{})
	if got := effectivePower(g, target); got != 3 {
		t.Fatalf("target power = %d, want 3", got)
	}
	if got, ok := effectiveToughness(g, target); !ok || got != 3 {
		t.Fatalf("target toughness = %d (valid %v), want 3", got, ok)
	}
	if !heartForMana.Tapped || !heartForPump.Tapped {
		t.Fatal("each Heart ability must pay its own tap cost")
	}
}

func TestKjeldoranOutpostWithoutPlainsUsesLandPlay(t *testing.T) {
	g := game.NewGame([game.NumPlayers]game.PlayerConfig{})
	def := sacrificeEntryLandCard(t, "8b370db5-dfb9-4ea0-9017-bae3e767b041", "Kjeldoran Outpost")
	cardID := addCardToHand(g, game.Player1, def)
	setMainPhasePriority(g, game.Player1)

	if !NewEngine(nil).applyAction(g, game.Player1, action.PlayLand(cardID)) {
		t.Fatal("playing Kjeldoran Outpost without a Plains was rejected")
	}
	player := g.Players[game.Player1]
	if player.Hand.Contains(cardID) || !player.Graveyard.Contains(cardID) || permanentByCardID(g, cardID) != nil {
		t.Fatal("Outpost must go directly from hand to graveyard")
	}
	if got := g.Turn.LandsPlayedThisTurn; got != 1 {
		t.Fatalf("lands played = %d, want 1", got)
	}
	assertEvent(t, g.Events, game.EventZoneChanged, func(event game.Event) bool {
		return event.CardID == cardID && event.FromZone == zone.Hand && event.ToZone == zone.Graveyard
	})
	isOutpost := func(event game.Event) bool { return event.CardID == cardID }
	assertEvent(t, g.Events, game.EventLandPlayed, isOutpost)
	assertNoEvent(t, g.Events, game.EventPermanentEnteredBattlefield, isOutpost)
}

func TestKjeldoranOutpostPaysPlainsAndCreatesSoldier(t *testing.T) {
	t.Run("Kjeldoran_Outpost", func(t *testing.T) {
		testKjeldoranOutpostPaysPlainsAndCreatesSoldier(t)
	})
}

func testKjeldoranOutpostPaysPlainsAndCreatesSoldier(t *testing.T) {
	g := game.NewGame([game.NumPlayers]game.PlayerConfig{})
	engine := NewEngine(nil)
	def := sacrificeEntryLandCard(t, "8b370db5-dfb9-4ea0-9017-bae3e767b041", "Kjeldoran Outpost")
	g.Turn.LandsAllowedThisTurn = 2

	nonPlains1 := addBasicLandPermanent(g, game.Player1, types.Mountain)
	plains1 := addBasicLandPermanent(g, game.Player1, types.Plains)
	nonPlains2 := addBasicLandPermanent(g, game.Player1, types.Island)
	plains2 := addBasicLandPermanent(g, game.Player1, types.Plains)
	manaOutpost, _ := playSacrificeEntryLand(t, g, engine, def, sacrificeEntryChoices(t, -1))
	tokenOutpost, _ := playSacrificeEntryLand(t, g, engine, def, sacrificeEntryChoices(t, -1))

	for _, plains := range []*game.Permanent{plains1, plains2} {
		if !g.Players[game.Player1].Graveyard.Contains(plains.CardInstanceID) {
			t.Fatalf("Plains %v was not sacrificed as the entry replacement cost", plains.CardInstanceID)
		}
	}
	for _, other := range []*game.Permanent{nonPlains1, nonPlains2} {
		if _, remains := permanentByObjectID(g, other.ObjectID); !remains {
			t.Fatalf("non-Plains land %v was incorrectly sacrificed", other.ObjectID)
		}
	}

	setMainPhasePriority(g, game.Player1)
	if !engine.applyActionWithChoices(g, game.Player1, action.ActivateAbility(
		manaOutpost.ObjectID, def.ManaAbilityIndex(0), nil, 0,
	), sacrificeEntryChoices(t, -1), &TurnLog{}) {
		t.Fatal("activating Kjeldoran Outpost's white mana ability failed")
	}
	if got := g.Players[game.Player1].ManaPool.Amount(mana.W); got != 1 {
		t.Fatalf("white mana = %d, want 1", got)
	}

	g.Players[game.Player1].ManaPool.Add(mana.C, 1)
	setMainPhasePriority(g, game.Player1)
	if !engine.applyActionWithChoices(g, game.Player1, action.ActivateAbility(
		tokenOutpost.ObjectID, def.ActivatedAbilityIndex(0), nil, 0,
	), sacrificeEntryChoices(t, -1), &TurnLog{}) {
		t.Fatal("activating Kjeldoran Outpost's Soldier ability failed")
	}
	engine.resolveTopOfStackWithChoices(g, sacrificeEntryChoices(t, -1), &TurnLog{})
	if !g.Players[game.Player1].ManaPool.IsEmpty() {
		t.Fatalf("mana left after paying {1}{W}: %+v", g.Players[game.Player1].ManaPool)
	}

	var soldier *game.Permanent
	for _, permanent := range g.Battlefield {
		if permanentHasSubtype(g, permanent, types.Soldier) {
			soldier = permanent
			break
		}
	}
	if soldier == nil || permanentEffectiveName(g, soldier) != "Soldier Token" ||
		!permanentHasType(g, soldier, types.Creature) ||
		!slices.Contains(permanentEffectiveColors(g, soldier), color.White) ||
		effectivePower(g, soldier) != 1 {
		t.Fatalf("created token = %+v, want a 1/1 white Soldier creature token", soldier)
	}
	if got, ok := effectiveToughness(g, soldier); !ok || got != 1 {
		t.Fatalf("Soldier toughness = %d (valid %v), want 1", got, ok)
	}
	if !manaOutpost.Tapped || !tokenOutpost.Tapped {
		t.Fatal("each Kjeldoran Outpost ability must pay its own tap cost")
	}
}

func TestLotusValePaysTwoUntappedLandsForChosenMana(t *testing.T) {
	t.Run("Lotus_Vale", func(t *testing.T) {
		testLotusValePaysTwoUntappedLandsForChosenMana(t)
	})
}

func testLotusValePaysTwoUntappedLandsForChosenMana(t *testing.T) {
	g := game.NewGame([game.NumPlayers]game.PlayerConfig{})
	engine := NewEngine(nil)
	def := sacrificeEntryLandCard(t, "01fc5bb3-ebd7-4ab4-8aef-2ece1e1d9b7c", "Lotus Vale")

	tapped := addBasicLandPermanent(g, game.Player1, types.Island)
	tapped.Tapped = true
	untapped1 := addBasicLandPermanent(g, game.Player1, types.Mountain)
	untapped2 := addBasicLandPermanent(g, game.Player1, types.Forest)
	vale, _ := playSacrificeEntryLand(t, g, engine, def, sacrificeEntryChoices(t, 2))

	for _, land := range []*game.Permanent{untapped1, untapped2} {
		if !g.Players[game.Player1].Graveyard.Contains(land.CardInstanceID) {
			t.Fatalf("untapped land %v was not sacrificed for Lotus Vale", land.CardInstanceID)
		}
	}
	if _, remains := permanentByObjectID(g, tapped.ObjectID); !remains || g.Players[game.Player1].Graveyard.Contains(tapped.CardInstanceID) {
		t.Fatal("Lotus Vale's entry cost sacrificed a tapped land")
	}

	setMainPhasePriority(g, game.Player1)
	if !engine.applyActionWithChoices(g, game.Player1, action.ActivateAbility(
		vale.ObjectID, def.ManaAbilityIndex(0), nil, 0,
	), sacrificeEntryChoices(t, 2), &TurnLog{}) {
		t.Fatal("activating Lotus Vale's mana ability failed")
	}
	if got := g.Players[game.Player1].ManaPool.Amount(mana.B); got != 3 {
		t.Fatalf("blue mana = %d, want 3 from one chosen color", got)
	}
	if !vale.Tapped {
		t.Fatal("Lotus Vale did not pay its tap cost")
	}
}

func TestScorchedRuinsPaysTwoUntappedLandsForColorlessMana(t *testing.T) {
	t.Run("Scorched_Ruins", func(t *testing.T) {
		testScorchedRuinsPaysTwoUntappedLandsForColorlessMana(t)
	})
}

func testScorchedRuinsPaysTwoUntappedLandsForColorlessMana(t *testing.T) {
	g := game.NewGame([game.NumPlayers]game.PlayerConfig{})
	engine := NewEngine(nil)
	def := sacrificeEntryLandCard(t, "6ee68855-c8c5-422b-88da-163c09a96416", "Scorched Ruins")

	tapped := addBasicLandPermanent(g, game.Player1, types.Island)
	tapped.Tapped = true
	untapped1 := addBasicLandPermanent(g, game.Player1, types.Mountain)
	untapped2 := addBasicLandPermanent(g, game.Player1, types.Forest)
	ruins, _ := playSacrificeEntryLand(t, g, engine, def, sacrificeEntryChoices(t, -1))

	for _, land := range []*game.Permanent{untapped1, untapped2} {
		if !g.Players[game.Player1].Graveyard.Contains(land.CardInstanceID) {
			t.Fatalf("untapped land %v was not sacrificed for Scorched Ruins", land.CardInstanceID)
		}
	}
	if _, remains := permanentByObjectID(g, tapped.ObjectID); !remains || g.Players[game.Player1].Graveyard.Contains(tapped.CardInstanceID) {
		t.Fatal("Scorched Ruins' entry cost sacrificed a tapped land")
	}

	setMainPhasePriority(g, game.Player1)
	if !engine.applyActionWithChoices(g, game.Player1, action.ActivateAbility(
		ruins.ObjectID, def.ManaAbilityIndex(0), nil, 0,
	), sacrificeEntryChoices(t, -1), &TurnLog{}) {
		t.Fatal("activating Scorched Ruins' mana ability failed")
	}
	if got := g.Players[game.Player1].ManaPool.Amount(mana.C); got != 4 {
		t.Fatalf("colorless mana = %d, want 4", got)
	}
	if !ruins.Tapped {
		t.Fatal("Scorched Ruins did not pay its tap cost")
	}
}
