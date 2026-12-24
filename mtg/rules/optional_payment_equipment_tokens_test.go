package rules

import (
	"testing"

	"github.com/natefinch/council4/mtg/cards"
	"github.com/natefinch/council4/mtg/game"
	"github.com/natefinch/council4/mtg/game/action"
	"github.com/natefinch/council4/mtg/game/color"
	"github.com/natefinch/council4/mtg/game/mana"
	"github.com/natefinch/council4/mtg/game/types"
	"github.com/natefinch/council4/opt"
)

// Source review: pinned corpus SHA-256 6da9ced0e19bd384771ab8f14051cc45a8dc90302082b875fa6e039d2399a1b4;
// Elven Bow Oracle 43daed96-2216-4f17-82ce-3eccd5d69936 / printing 34c599c7-bcc1-4005-b830-1fa4811af66e.
// Retrieved https://api.scryfall.com/cards/34c599c7-bcc1-4005-b830-1fa4811af66e and https://api.scryfall.com/cards/34c599c7-bcc1-4005-b830-1fa4811af66e/rulings
// 2026-12-24 (2 rulings, 2021-02-05): payment is chosen while the entry trigger resolves, without a response
// window; the Elf token enters as 1/1 before attachment.
// Official Comprehensive Rules effective 2026-11-06, from https://magic.wizards.com/en/rules
// (PDF https://media.wizards.com/2026/downloads/MagicCompRules%2020261106.pdf; local .cardwork/sources/MagicCompRules-20261106.pdf):
// 111.2-4 token ownership and characteristics; 301.5a-b Equipment attachment; 603.2 triggering;
// 608.2c instruction order; 613.4c P/T modification; 701.3a-c attachment; 702.6a Equip; 702.17 reach.
// Source review: pinned corpus SHA-256 6da9ced0e19bd384771ab8f14051cc45a8dc90302082b875fa6e039d2399a1b4;
// Draugr's Helm Oracle 8762e9ec-e026-45aa-9c7b-d894d17c75a2 / printing fd4aade3-b1e3-43d1-b4a8-6b55ecdb4327.
// Retrieved https://api.scryfall.com/cards/fd4aade3-b1e3-43d1-b4a8-6b55ecdb4327 and https://api.scryfall.com/cards/fd4aade3-b1e3-43d1-b4a8-6b55ecdb4327/rulings
// 2026-12-24 (2 rulings, 2021-02-05): payment is chosen while the entry trigger resolves, without a response
// window; the Zombie token enters as 2/2 before attachment.
// Official Comprehensive Rules effective 2026-11-06, from https://magic.wizards.com/en/rules
// (PDF https://media.wizards.com/2026/downloads/MagicCompRules%2020261106.pdf; local .cardwork/sources/MagicCompRules-20261106.pdf):
// 111.2-4 token ownership and characteristics; 301.5a-b Equipment attachment; 603.2 triggering;
// 608.2c instruction order; 613.4c P/T modification; 701.3a-c attachment; 702.6a Equip; 702.111 menace.
// Source review: pinned corpus SHA-256 6da9ced0e19bd384771ab8f14051cc45a8dc90302082b875fa6e039d2399a1b4;
// Dwarven Hammer Oracle a6365f98-f652-492b-81de-5f8cd6fe0a1c / printing c47f7ea0-3cda-4e62-bd10-32854ed2e260.
// Retrieved https://api.scryfall.com/cards/c47f7ea0-3cda-4e62-bd10-32854ed2e260 and https://api.scryfall.com/cards/c47f7ea0-3cda-4e62-bd10-32854ed2e260/rulings
// 2026-12-24 (2 rulings, 2021-02-05): payment is chosen while the entry trigger resolves, without a response
// window; the Dwarf token enters as 2/1 before attachment.
// Official Comprehensive Rules effective 2026-11-06, from https://magic.wizards.com/en/rules
// (PDF https://media.wizards.com/2026/downloads/MagicCompRules%2020261106.pdf; local .cardwork/sources/MagicCompRules-20261106.pdf):
// 111.2-4 token ownership and characteristics; 301.5a-b Equipment attachment; 603.2 triggering;
// 608.2c instruction order; 613.4c P/T modification; 701.3a-c attachment; 702.6a Equip; 702.19 trample.
type equipmentTokenPaymentAgent struct{}

func (equipmentTokenPaymentAgent) ChooseAction(PlayerObservation, []action.Action) action.Action {
	return action.Pass()
}

func (equipmentTokenPaymentAgent) ChooseChoice(_ PlayerObservation, request game.ChoiceRequest) []int {
	if request.Kind == game.ChoiceMay {
		return []int{1}
	}
	return request.DefaultSelection
}

func TestOptionalPaymentEquipmentTokenOwnText(t *testing.T) {
	tests := []struct {
		name              string
		oracleID          string
		castGeneric       int
		castColor         mana.Color
		paymentGeneric    int
		paymentColor      mana.Color
		paymentColorCount int
		equipGeneric      int
		tokenName         string
		tokenColor        color.Color
		tokenSubtypes     []types.Sub
		tokenPower        int
		tokenToughness    int
		powerBonus        int
		toughnessBonus    int
		grantedKeyword    game.Keyword
	}{
		{
			name: "Elven_Bow", oracleID: "43daed96-2216-4f17-82ce-3eccd5d69936",
			castColor: mana.G, paymentGeneric: 2, equipGeneric: 3,
			tokenName: "Elf Warrior Token", tokenColor: color.Green,
			tokenSubtypes: []types.Sub{types.Elf, types.Warrior}, tokenPower: 1, tokenToughness: 1,
			powerBonus: 1, toughnessBonus: 2, grantedKeyword: game.Reach,
		},
		{
			name: "Draugrs_Helm", oracleID: "8762e9ec-e026-45aa-9c7b-d894d17c75a2",
			castGeneric: 1, castColor: mana.B, paymentGeneric: 2, paymentColor: mana.B, paymentColorCount: 1, equipGeneric: 4,
			tokenName: "Zombie Berserker Token", tokenColor: color.Black,
			tokenSubtypes: []types.Sub{types.Zombie, types.Berserker}, tokenPower: 2, tokenToughness: 2,
			powerBonus: 2, toughnessBonus: 2, grantedKeyword: game.Menace,
		},
		{
			name: "Dwarven_Hammer", oracleID: "a6365f98-f652-492b-81de-5f8cd6fe0a1c",
			castGeneric: 2, castColor: mana.R, paymentGeneric: 2, equipGeneric: 3,
			tokenName: "Dwarf Berserker Token", tokenColor: color.Red,
			tokenSubtypes: []types.Sub{types.Dwarf, types.Berserker}, tokenPower: 2, tokenToughness: 1,
			powerBonus: 3, grantedKeyword: game.Trample,
		},
	}

	registry := cards.NewDefaultRegistry()
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			g := game.NewGame([game.NumPlayers]game.PlayerConfig{})
			engine := NewEngineWithPrograms(nil, registry.Programs())
			g.Turn.ActivePlayer = game.Player1
			g.Turn.Phase = game.PhasePrecombatMain
			g.Turn.Step = game.StepNone
			g.Turn.PriorityPlayer = game.Player1

			def, err := registry.LookupOracleID(tt.oracleID)
			if err != nil {
				t.Fatal(err)
			}
			spell := addCardToHand(g, game.Player1, def)
			g.Players[game.Player1].ManaPool.Add(mana.C, tt.castGeneric+tt.paymentGeneric+tt.equipGeneric)
			castColorCount := 1
			if tt.castColor == tt.paymentColor {
				castColorCount += tt.castGeneric
			}
			g.Players[game.Player1].ManaPool.Add(tt.castColor, castColorCount)
			if tt.paymentColorCount > 0 {
				g.Players[game.Player1].ManaPool.Add(tt.paymentColor, tt.paymentColorCount)
			}
			if !engine.applyAction(g, game.Player1, action.CastSpell(spell, nil, 0, nil)) {
				t.Fatalf("could not cast the registered %s using its printed cost", def.Name)
			}
			if got, want := g.Players[game.Player1].ManaPool.Spent(), tt.castGeneric+1; got != want {
				t.Fatalf("mana spent on the printed casting cost = %d, want %d", got, want)
			}

			engine.resolveTopOfStack(g, &TurnLog{})
			log := TurnLog{}
			if !engine.putTriggeredAbilitiesOnStackWithChoices(g, [game.NumPlayers]PlayerAgent{}, &log) {
				t.Fatalf("%s did not trigger when it entered", def.Name)
			}
			agents := [game.NumPlayers]PlayerAgent{game.Player1: equipmentTokenPaymentAgent{}}
			engine.resolveTopOfStackWithChoices(g, agents, &log)
			if got, want := g.Players[game.Player1].ManaPool.Spent(), tt.castGeneric+1+tt.paymentGeneric+tt.paymentColorCount; got != want {
				t.Fatalf("mana spent on cast and optional entry payment = %d, want %d", got, want)
			}
			if len(log.Choices) == 0 || log.Choices[0].UsedFallback {
				t.Fatal("optional entry payment was not an explicit player choice")
			}

			equipment := permanentByCardID(g, spell)
			var token *game.Permanent
			for _, permanent := range g.Battlefield {
				if permanent.Token && permanent.TokenDef != nil && permanent.TokenDef.Name == tt.tokenName {
					token = permanent
					break
				}
			}
			if equipment == nil || token == nil {
				t.Fatalf("%s did not create its specified token and remain on the battlefield", def.Name)
			}
			if equipment.AttachedTo != opt.Val(token.ObjectID) || !permanentIDsContain(token.Attachments, equipment.ObjectID) {
				t.Fatalf("%s was not attached to its own token", def.Name)
			}
			if token.Controller != game.Player1 || !permanentHasType(g, token, types.Creature) {
				t.Fatalf("%s token has the wrong controller or is not a creature", def.Name)
			}
			if !token.TokenDef.Power.Exists || token.TokenDef.Power.Val.Value != tt.tokenPower ||
				!token.TokenDef.Toughness.Exists || token.TokenDef.Toughness.Val.Value != tt.tokenToughness {
				t.Fatalf("%s token base size = %v/%v, want %d/%d", def.Name, token.TokenDef.Power, token.TokenDef.Toughness, tt.tokenPower, tt.tokenToughness)
			}
			for _, subtype := range tt.tokenSubtypes {
				if !permanentHasSubtype(g, token, subtype) {
					t.Errorf("%s token is missing subtype %s", def.Name, subtype)
				}
			}
			if got, want := effectivePower(g, token), tt.tokenPower+tt.powerBonus; got != want {
				t.Errorf("%s equipped token power = %d, want %d", def.Name, got, want)
			}
			if got, ok := effectiveToughness(g, token); !ok || got != tt.tokenToughness+tt.toughnessBonus {
				t.Errorf("%s equipped token toughness = %d (ok=%v), want %d", def.Name, got, ok, tt.tokenToughness+tt.toughnessBonus)
			}
			if !hasKeyword(g, token, tt.grantedKeyword) {
				t.Errorf("%s did not grant %v to its equipped token", def.Name, tt.grantedKeyword)
			}
			values := effectivePermanentValues(g, token)
			if len(values.colors) != 1 || values.colors[0] != tt.tokenColor {
				t.Errorf("%s token color = %v, want %v", def.Name, values.colors, tt.tokenColor)
			}

			target := addCombatPermanent(g, game.Player1, &game.CardDef{CardFace: game.CardFace{
				Name: "Equip target", Types: []types.Card{types.Creature},
				Power: opt.Val(game.PT{Value: 2}), Toughness: opt.Val(game.PT{Value: 2}),
			}})
			equip := action.ActivateAbility(equipment.ObjectID, 0, []game.Target{game.PermanentTarget(target.ObjectID)}, 0)
			if !engine.applyAction(g, game.Player1, equip) {
				t.Fatalf("%s Equip ability was not usable for its printed cost and target", def.Name)
			}
			engine.resolveTopOfStack(g, &TurnLog{})
			if equipment.AttachedTo != opt.Val(target.ObjectID) {
				t.Fatalf("%s Equip ability did not attach to its chosen creature", def.Name)
			}
			if !permanentIDsContain(target.Attachments, equipment.ObjectID) || permanentIDsContain(token.Attachments, equipment.ObjectID) {
				t.Fatalf("%s attachment relation did not move from the token to the chosen creature", def.Name)
			}
			if got, want := effectivePower(g, target), 2+tt.powerBonus; got != want {
				t.Errorf("%s equipped creature power = %d, want %d", def.Name, got, want)
			}
			if got, ok := effectiveToughness(g, target); !ok || got != 2+tt.toughnessBonus {
				t.Errorf("%s equipped creature toughness = %d (ok=%v), want %d", def.Name, got, ok, 2+tt.toughnessBonus)
			}
			if !hasKeyword(g, target, tt.grantedKeyword) || hasKeyword(g, token, tt.grantedKeyword) {
				t.Errorf("%s's keyword did not follow the Equipment to its new creature", def.Name)
			}
			if got, want := effectivePower(g, token), tt.tokenPower; got != want {
				t.Errorf("%s token retained the Equipment's power bonus after it moved: got %d, want %d", def.Name, got, want)
			}
			if got, ok := effectiveToughness(g, token); !ok || got != tt.tokenToughness {
				t.Errorf("%s token retained the Equipment's toughness bonus after it moved: got %d (ok=%v), want %d", def.Name, got, ok, tt.tokenToughness)
			}
			if got, want := g.Players[game.Player1].ManaPool.Spent(), tt.castGeneric+1+tt.paymentGeneric+tt.paymentColorCount+tt.equipGeneric; got != want {
				t.Errorf("%s spent %d mana after Equip, want %d", def.Name, got, want)
			}
		})
	}
}
