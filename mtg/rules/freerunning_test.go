package rules

import (
	"testing"

	"github.com/natefinch/council4/mtg/game"
	"github.com/natefinch/council4/mtg/game/action"
	"github.com/natefinch/council4/mtg/game/color"
	"github.com/natefinch/council4/mtg/game/cost"
	"github.com/natefinch/council4/mtg/game/mana"
	"github.com/natefinch/council4/mtg/game/types"
	"github.com/natefinch/council4/mtg/game/zone"
	"github.com/natefinch/council4/opt"
)

// Source review:
// Merciless Harlequin (oracle 10e0ccdf-9a31-402a-9fbf-f501ce63fa52,
// printing 1bb19a35-7224-4fe2-a0c0-17b93d2837ad; {2}{B}, Creature — Human
// Assassin, 2/1): "Freerunning {1}{B}
// (You may cast this spell for its freerunning cost if you dealt combat damage
// to a player this turn with an Assassin or commander.) When this creature
// enters, you draw a card and you lose 1 life."
// Distract the Guards (oracle 5b3687e5-546f-4a70-aa5c-b7db3300a3f4,
// printing 5554433e-0dee-4960-a58c-c4a24e01a989; {1}{W}{W}, Sorcery):
// "Freerunning {1}{W}
// (You may cast this spell for its freerunning cost if you dealt combat damage
// to a player this turn with an Assassin or commander.) Create three 1/1 white
// Human Rogue creature tokens."
// Brotherhood Ambushers (oracle aea65f96-3c76-4761-9a7a-2d5c10d75ca0,
// printing 91ef922e-81b4-47e6-bd37-8ec0cb29700a; {4}{B}, Creature — Human
// Assassin, 6/3): "Freerunning {3}{B}
// (You may cast this spell for its freerunning cost if you dealt combat damage
// to a player this turn with an Assassin or commander.)"
// Achilles Davenport (oracle b921a672-721e-4bd8-a10b-a6de8c13c7d8,
// printing f8ead24c-dd4a-40cd-839e-de08017a7c29; {2}{U}{B}, Legendary Creature
// — Human Assassin, 3/3): "Freerunning {U}{B}
// (You may cast this spell for its freerunning cost if you dealt combat damage
// to a player this turn with an Assassin or commander.) Menace (This creature
// can't be blocked except by two or more creatures.) Other Assassins you
// control get +1/+1."
// Scryfall rulings retrieved 2026-12-18 from:
// https://api.scryfall.com/cards/1bb19a35-7224-4fe2-a0c0-17b93d2837ad/rulings
// https://api.scryfall.com/cards/5554433e-0dee-4960-a58c-c4a24e01a989/rulings
// https://api.scryfall.com/cards/91ef922e-81b4-47e6-bd37-8ec0cb29700a/rulings
// https://api.scryfall.com/cards/f8ead24c-dd4a-40cd-839e-de08017a7c29/rulings
// Each 2024-07-05 ruling says qualifying damage enables freerunning for the
// rest of the turn even if the source later changes or leaves.
// Official WotC Comprehensive Rules, effective 2026-11-06:
// https://media.wizards.com/2026/downloads/MagicCompRules%2020261106.txt.
// Read 702.173a, 601.2b/f-h, and 118.9a-d (conditional alternative cost);
// 510.2, 120.3a-b, 120.4b-d, and 614.6 (actual combat damage, not life
// loss); 903.3/d and 903.8 (commander designation and tax); and 707.10/12
// (copy routes).
// This unregistered Merciless Harlequin fixture probes only the shared cost.
func mercilessHarlequinFreerunningProbe() *game.CardDef {
	return &game.CardDef{CardFace: game.CardFace{
		Name:       "Merciless Harlequin",
		ManaCost:   opt.Val(cost.Mana{cost.O(2), cost.B}),
		Colors:     []color.Color{color.Black},
		Types:      []types.Card{types.Creature},
		Subtypes:   []types.Sub{types.Human, types.Assassin},
		Power:      opt.Val(game.PT{Value: 2}),
		Toughness:  opt.Val(game.PT{Value: 1}),
		OracleText: "Freerunning {1}{B} (You may cast this spell for its freerunning cost if you dealt combat damage to a player this turn with an Assassin or commander.)\nWhen this creature enters, you draw a card and you lose 1 life.",
		AlternativeCosts: []cost.Alternative{{
			Label:     "Freerunning {1}{B}",
			ManaCost:  opt.Val(cost.Mana{cost.O(1), cost.B}),
			Condition: cost.AlternativeConditionFreerunning,
		}},
	}}
}

func TestFreerunningRequiresAssassinOrCommanderCombatDamage(t *testing.T) {
	tests := []struct {
		name string
		play func(*game.Game, *Engine, *game.Permanent)
	}{
		{"unrelated life loss", func(g *game.Game, _ *Engine, _ *game.Permanent) {
			loseLife(g, game.Player2, 1)
		}},
		{"noncombat Assassin damage", func(g *game.Game, _ *Engine, source *game.Permanent) {
			dealPlayerDamage(g, source.CardInstanceID, source.ObjectID, game.Player1, game.Player2, 2, false)
		}},
		{"became Assassin after damage", func(g *game.Game, _ *Engine, source *game.Permanent) {
			changeEntryHistoryTypes(g, source, game.ContinuousEffect{SetSubtypes: []types.Sub{types.Human}})
			markPlayerCombatDamage(g, source, game.Player2, 2, &TurnLog{})
			changeEntryHistoryTypes(g, source, game.ContinuousEffect{AddSubtypes: []types.Sub{types.Assassin}})
		}},
		{"controlled by someone else at damage time", func(g *game.Game, _ *Engine, source *game.Permanent) {
			gainEntryHistoryControl(g, source, game.Player2)
			markPlayerCombatDamage(g, source, game.Player1, 2, &TurnLog{})
			gainEntryHistoryControl(g, source, game.Player1)
		}},
		{"all damage prevented", func(g *game.Game, e *Engine, source *game.Permanent) {
			resolveInstruction(e, g, &game.StackObject{Controller: game.Player2},
				game.PreventDamage{All: true, CombatOnly: true, Global: true}, nil)
			markPlayerCombatDamage(g, source, game.Player2, 2, &TurnLog{})
		}},
		{"all damage redirected to a permanent", func(g *game.Game, _ *Engine, source *game.Permanent) {
			protector := addCreaturePermanent(g, game.Player2)
			g.RuleEffects = append(g.RuleEffects, game.RuleEffect{
				Kind: game.RuleEffectRedirectDamageToSource, Controller: game.Player2,
				AffectedPlayer: game.PlayerYou, SourceObjectID: protector.ObjectID,
			})
			markPlayerCombatDamage(g, source, game.Player2, 2, &TurnLog{})
		}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			g := game.NewGame([game.NumPlayers]game.PlayerConfig{})
			e := NewEngine(nil)
			cast := freerunningProbeCast(g)
			source := addCombatPermanent(g, game.Player1, freerunningAttacker(types.Assassin))
			if containsAction(e.legalActions(g, game.Player1), cast) {
				t.Fatal("Freerunning was offered without damage")
			}
			tt.play(g, e, source)
			if containsAction(e.legalActions(g, game.Player1), cast) || e.applyAction(g, game.Player1, cast) {
				t.Fatal("Freerunning was usable without qualifying combat damage")
			}
		})
	}
}

func TestFreerunningUsesDamageTimeCharacteristicsAndControl(t *testing.T) {
	g := game.NewGame([game.NumPlayers]game.PlayerConfig{})
	e := NewEngine(nil)
	cast := freerunningProbeCast(g)
	def := freerunningAttacker(types.Human)
	def.StaticAbilities = []game.StaticAbility{{KeywordAbilities: game.SimpleKeywords(game.Infect)}}
	source := addCombatPermanent(g, game.Player1, def)
	changeEntryHistoryTypes(g, source, game.ContinuousEffect{AddSubtypes: []types.Sub{types.Assassin}})
	resolveFreerunningCombat(g, e, source, game.Player2)
	if p := g.Players[game.Player2]; p.Life != 40 || p.PoisonCounters != 2 {
		t.Fatal("setup failed to deal combat damage without life loss")
	}
	changeEntryHistoryTypes(g, source, game.ContinuousEffect{SetSubtypes: []types.Sub{types.Human}})
	gainEntryHistoryControl(g, source, game.Player2)
	if !movePermanentToZone(g, source, zone.Graveyard) {
		t.Fatal("setup failed to remove the damage source")
	}
	branch := g.Clone()
	if !containsAction(e.legalActions(branch, game.Player1), cast) || !e.applyAction(branch, game.Player1, cast) {
		t.Fatal("qualifying damage did not survive the source changing, leaving, and game cloning")
	}
	obj, _ := branch.Stack.Peek()
	if obj.AlternativeCost != 1 || obj.ManaSpentToCast != 2 {
		t.Fatalf("paid alternative %d, spent %d mana; want Freerunning {1}{B}", obj.AlternativeCost, obj.ManaSpentToCast)
	}
	e.advanceToNextTurn(g)
	setMainPhasePriority(g, game.Player1)
	if containsAction(e.legalActions(g, game.Player1), cast) {
		t.Fatal("Freerunning was offered based on damage in the preceding turn")
	}
}

func TestFreerunningBorrowedCommanderDamageAndCommandZoneTax(t *testing.T) {
	g := game.NewGame([game.NumPlayers]game.PlayerConfig{})
	e := NewEngine(nil)
	setMainPhasePriority(g, game.Player1)
	def := freerunningAttacker(types.Human)
	def.Name = "Freerunning commander fixture"
	def.Supertypes = []types.Super{types.Legendary}
	def.ManaCost = opt.Val(cost.Mana{cost.O(2), cost.B})
	def.AlternativeCosts = []cost.Alternative{{
		Label: "Freerunning", ManaCost: opt.Val(cost.Mana{cost.O(1), cost.B}), Condition: cost.AlternativeConditionFreerunning,
	}}
	card := addCommanderToCommandZone(g, game.Player1, def)
	cast := action.CastCommanderSpell(card, nil, 0, nil)
	player := g.Players[game.Player1]
	player.RecordCommanderCast(card)
	player.ManaPool.Add(mana.B, 1)
	player.ManaPool.Add(mana.C, 2)

	source := addCombatPermanent(g, game.Player2, freerunningAttacker(types.Human))
	g.Players[game.Player2].CommanderInstanceID = source.CardInstanceID
	gainEntryHistoryControl(g, source, game.Player1)
	resolveFreerunningCombat(g, e, source, game.Player2)
	if damage := g.Players[game.Player2].CommanderDamage[source.CardInstanceID]; damage != 2 {
		t.Fatalf("setup failed to deal combat damage with a borrowed commander: %d", damage)
	}
	if containsAction(e.legalActions(g, game.Player1), cast) {
		t.Fatal("Freerunning commander cast was offered without enough mana for commander tax")
	}
	player.ManaPool.Add(mana.C, 1)
	if !containsAction(e.legalActions(g, game.Player1), cast) || !e.applyAction(g, game.Player1, cast) {
		t.Fatal("borrowed commander damage did not enable casting with Freerunning plus commander tax")
	}
	obj, _ := g.Stack.Peek()
	if obj.AlternativeCost != 1 || obj.ManaSpentToCast != 4 || player.CommanderCastCountFor(card) != 2 {
		t.Fatalf("wrong Freerunning payment or commander cast count: %+v", obj)
	}
}

func freerunningProbeCast(g *game.Game) action.Action {
	spellID := addCardToHand(g, game.Player1, mercilessHarlequinFreerunningProbe())
	addBasicLandPermanent(g, game.Player1, types.Swamp)
	addBasicLandPermanent(g, game.Player1, types.Forest)
	setMainPhasePriority(g, game.Player1)
	return action.CastSpell(spellID, nil, 0, nil)
}

func freerunningAttacker(subtype types.Sub) *game.CardDef {
	return &game.CardDef{CardFace: game.CardFace{
		Name: "Combat damage fixture", Types: []types.Card{types.Creature}, Subtypes: []types.Sub{subtype},
		Power: opt.Val(game.PT{Value: 2}), Toughness: opt.Val(game.PT{Value: 2}),
	}}
}

func resolveFreerunningCombat(g *game.Game, e *Engine, source *game.Permanent, defender game.PlayerID) {
	g.Combat = &game.CombatState{Attackers: []game.AttackDeclaration{{
		Attacker: source.ObjectID, Target: game.AttackTarget{Player: defender},
	}}}
	g.Turn.Phase = game.PhaseCombat
	g.Turn.Step = game.StepCombatDamage
	e.resolveCombatDamage(g, &TurnLog{})
	g.Combat = nil
	g.Turn.Phase = game.PhasePostcombatMain
	g.Turn.Step = game.StepNone
}

func TestFreerunningSpellRoutes(t *testing.T) {
	const condition = cost.AlternativeConditionFreerunning
	t.Run("announcement and destinations", func(t *testing.T) {
		testAlternativeCostTargetAnnouncementAndResolution(t, condition)
	})
	t.Run("combined payment and replay", func(t *testing.T) {
		testAlternativeCostTargetCombinedPaymentAndReplay(t, condition)
	})
	t.Run("direct and storm copies", func(t *testing.T) {
		testAlternativeCostTargetStackCopies(t, condition)
	})
	t.Run("other cast routes", func(t *testing.T) {
		testAlternativeCostTargetOtherCastRoutes(t, condition)
	})
}
