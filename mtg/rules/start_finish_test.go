package rules

import (
	"testing"

	"github.com/natefinch/council4/mtg/cards"
	"github.com/natefinch/council4/mtg/game"
	"github.com/natefinch/council4/mtg/game/action"
	"github.com/natefinch/council4/mtg/game/color"
	"github.com/natefinch/council4/mtg/game/mana"
	"github.com/natefinch/council4/mtg/game/types"
	"github.com/natefinch/council4/mtg/game/zone"
	"github.com/natefinch/council4/opt"
)

// Source review: Oracle corpus SHA-256 6da9ced0e19bd384771ab8f14051cc45a8dc90302082b875fa6e039d2399a1b4;
// AKH 215 printing 9c6f5433-57cc-4cb3-8621-2575fcbff392, Oracle ID
// 4ae2750e-3650-42df-a539-ea4cb72fa136: Start {2}{W}, instant, "Create two
// 1/1 white Warrior creature tokens with vigilance."; Finish {2}{B}, sorcery,
// "Aftermath (Cast this spell only from your graveyard. Then exile it.)
// As an additional cost to cast this spell, sacrifice a creature.
// Destroy target creature." Rulings at
// https://api.scryfall.com/cards/9c6f5433-57cc-4cb3-8621-2575fcbff392/rulings
// returned 10 WotC rulings on 2026-12-26 (2017-04-18 and 2017-07-14). The
// relevant rulings clarify that only the chosen split half exists on the
// stack, an aftermath half is cast from the graveyard and exiled when it
// leaves the stack, and the card moves to the stack as casting begins. The
// related Warrior token printing (Scryfall ID
// 2d1446ed-f114-421d-bb60-9aeb655e5adb) is a 1/1 white Warrior with vigilance.
// Official Wizards Comprehensive Rules effective 2026-11-06, verified at
// https://magic.wizards.com/en/rules and read from
// https://media.wizards.com/2026/downloads/MagicCompRules%2020261106.txt
// (local .cardwork/MagicCompRules-20261106.txt, SHA-256
// 524f5195a1e5f54bb13c735edf399ac717a4458e2713f398d1a3e6877186b829):
// 111.1/111.3-4 require the token's characteristics and name; 115.1a and
// 601.2c choose a creature target on casting; 118.8/118.8a/d and 601.2f-i
// require the additional sacrifice and mana to be paid as casting costs;
// 608.2b-c and 701.8a-c govern target legality and destruction; 701.21a
// distinguishes the cost's sacrifice from destruction; 702.20a-b gives the
// token vigilance; 702.127a permits only graveyard casting and exiles the
// aftermath spell as it leaves the stack; 709.1-4c defines one split card and
// the characteristics of only the chosen half on the stack.
func TestStartFinishCastBothHalves(t *testing.T) {
	t.Run("Start_Finish", func(t *testing.T) {
		registry := cards.NewDefaultRegistry()
		def, err := registry.LookupOracleID("4ae2750e-3650-42df-a539-ea4cb72fa136")
		if err != nil {
			t.Fatalf("exact Start // Finish registry lookup failed: %v", err)
		}
		if def.Name != "Start" || def.Layout != game.LayoutSplit {
			t.Fatalf("registry returned %q with layout %q, want Start with split layout", def.Name, def.Layout)
		}

		g := game.NewGame([game.NumPlayers]game.PlayerConfig{})
		engine := NewEngine(nil)
		cardID := addCardToHand(g, game.Player1, def)
		g.Players[game.Player1].ManaPool.Add(mana.W, 1)
		g.Players[game.Player1].ManaPool.Add(mana.C, 2)
		setMainPhasePriority(g, game.Player1)
		if !engine.applyAction(g, game.Player1, action.CastSpellFace(
			cardID, game.FaceFront, nil, 0, nil,
		)) {
			t.Fatal("Start could not be cast from hand for {2}{W}")
		}
		if g.Players[game.Player1].ManaPool.Total() != 0 {
			t.Fatal("Start did not pay its printed {2}{W} cost")
		}
		engine.resolveTopOfStack(g, &TurnLog{})
		if !g.Players[game.Player1].Graveyard.Contains(cardID) {
			t.Fatal("resolved Start did not put the split card into its owner's graveyard")
		}

		tokens := startFinishWarriorTokens(g)
		if len(tokens) != 2 {
			t.Fatalf("Start created %d Warrior tokens, want two", len(tokens))
		}
		for _, token := range tokens {
			if token.Controller != game.Player1 || token.Owner != game.Player1 ||
				!hasKeyword(g, token, game.Vigilance) {
				t.Fatalf("Start token has wrong control or lacks vigilance: %+v", token)
			}
			def := token.TokenDef
			if def.Name != "Warrior Token" || len(def.Colors) != 1 || def.Colors[0] != color.White ||
				len(def.Types) != 1 || def.Types[0] != types.Creature ||
				len(def.Subtypes) != 1 || def.Subtypes[0] != types.Warrior ||
				!def.Power.Exists || def.Power.Val.Value != 1 ||
				!def.Toughness.Exists || def.Toughness.Val.Value != 1 {
				t.Fatalf("Start created a Warrior token with wrong characteristics: %+v", def)
			}
		}

		target := addCombatPermanent(g, game.Player2, &game.CardDef{CardFace: game.CardFace{
			Name: "Finish target", Types: []types.Card{types.Creature},
			Power: opt.Val(game.PT{Value: 2}), Toughness: opt.Val(game.PT{Value: 2}),
		}})
		g.Players[game.Player1].ManaPool.Add(mana.B, 1)
		g.Players[game.Player1].ManaPool.Add(mana.C, 2)
		setMainPhasePriority(g, game.Player1)
		finish := action.CastSpellFaceFromZone(
			cardID, zone.Graveyard, game.FaceAlternate,
			[]game.Target{game.PermanentTarget(target.ObjectID)}, 0, nil,
		)
		if !engine.applyAction(g, game.Player1, finish) {
			t.Fatal("Finish could not be cast from the graveyard with its creature sacrifice cost")
		}
		if g.Players[game.Player1].ManaPool.Total() != 0 {
			t.Fatal("Finish did not pay its printed {2}{B} cost")
		}
		if got := len(startFinishWarriorTokens(g)); got != 1 {
			t.Fatalf("Finish's additional sacrifice left %d Start-created creatures, want one", got)
		}
		remainingToken := startFinishWarriorTokens(g)[0]
		if !hasKeyword(g, remainingToken, game.Vigilance) {
			t.Fatal("Finish's additional sacrifice removed vigilance from the remaining Warrior")
		}
		if _, targetStillOnBattlefield := permanentByObjectID(g, target.ObjectID); !targetStillOnBattlefield {
			t.Fatal("Finish destroyed its target before the spell resolved")
		}
		spell, ok := g.Stack.Peek()
		if !ok || spell.SourceZone != zone.Graveyard || spell.Face != game.FaceAlternate ||
			len(spell.AdditionalCostsPaid) != 1 {
			t.Fatalf("Finish stack object = %+v, want aftermath face and one paid additional cost", spell)
		}

		engine.resolveTopOfStack(g, &TurnLog{})
		if !g.Players[game.Player2].Graveyard.Contains(target.CardInstanceID) {
			t.Fatal("Finish did not destroy its target creature")
		}
		if !g.Players[game.Player1].Exile.Contains(cardID) ||
			g.Players[game.Player1].Graveyard.Contains(cardID) {
			t.Fatal("Finish cast from the graveyard did not exile the split card after resolving")
		}
	})
}

func startFinishWarriorTokens(g *game.Game) []*game.Permanent {
	var tokens []*game.Permanent
	for _, permanent := range g.Battlefield {
		if permanent.Token && permanent.TokenDef.Name == "Warrior Token" {
			tokens = append(tokens, permanent)
		}
	}
	return tokens
}
