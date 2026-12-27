package rules

import (
	"slices"
	"testing"

	"github.com/natefinch/council4/mtg/cards"
	"github.com/natefinch/council4/mtg/game"
	"github.com/natefinch/council4/mtg/game/action"
	"github.com/natefinch/council4/mtg/game/color"
	"github.com/natefinch/council4/mtg/game/cost"
	"github.com/natefinch/council4/mtg/game/id"
	"github.com/natefinch/council4/mtg/game/mana"
	"github.com/natefinch/council4/mtg/game/types"
	"github.com/natefinch/council4/mtg/game/zone"
	"github.com/natefinch/council4/opt"
)

func TestHandGraveyardExileSpellsGrantAnyColorCasting(t *testing.T) {
	// Source review: Covetous Urge, pinned Oracle corpus
	// 6da9ced0e19bd384771ab8f14051cc45a8dc90302082b875fa6e039d2399a1b4,
	// Oracle 6f52008f-3365-4cf9-9cae-8e761d657902, printing
	// f3b4871d-4d74-411b-88e0-9a9d386cafe1, {U/B}{U/B}{U/B}{U/B} Sorcery:
	// "Target opponent reveals their hand. You choose a nonland card from that
	// player's graveyard or hand and exile it. You may cast that card for as
	// long as it remains exiled, and you may spend mana as though it were mana
	// of any color to cast that spell." Rulings at
	// https://api.scryfall.com/cards/f3b4871d-4d74-411b-88e0-9a9d386cafe1/rulings
	// (read 2026-12-27): cast timing is unchanged; casting moves the card from
	// exile, so it can't be cast twice; the effect's controller, not the owner,
	// casts an Adventure creature later. The multiplayer leaving-game ruling
	// also distinguishes the caster from the owner.
	// CR effective November 6, 2026, official TXT linked by
	// https://magic.wizards.com/en/rules:
	// https://media.wizards.com/2026/downloads/MagicCompRules%2020261106.txt
	// (SHA-256 524f5195a1e5f54bb13c735edf399ac717a4458e2713f398d1a3e6877186b829).
	// Read 115.1a and 601.2c (the opponent is a spell target), 117.1a and
	// 307.1 (sorcery timing), 601.2a/f-i and 601.3 (casting moves the card,
	// follows normal costs and requires permission), 701.20a-b (reveal shows
	// the hand without moving its cards), 400.7, 404.1, 406.1 and 406.3
	// (zone changes create a new object; graveyards and face-up exile are
	// public), 611.2b (the permission's "for as long as" duration is not
	// indefinite), 118.14 and 609.4b (the any-color rider changes eligible mana
	// spent, not the cost or the mana's actual color).
	t.Run("Covetous Urge", func(t *testing.T) {
		verifyHandGraveyardCastPermission(t,
			"6f52008f-3365-4cf9-9cae-8e761d657902",
			"Covetous Urge",
			zone.Hand,
			cost.Mana{
				cost.HybridMana(mana.U, mana.B),
				cost.HybridMana(mana.U, mana.B),
				cost.HybridMana(mana.U, mana.B),
				cost.HybridMana(mana.U, mana.B),
			},
		)
	})

	// Source review: pinned Oracle corpus 6da9ced0e19bd384771ab8f14051cc45a8dc90302082b875fa6e039d2399a1b4.
	// Psychic Intrusion (Oracle fdb10291-b5e0-4da8-a103-8e7ac7f8177b,
	// printing 2b6e1d03-ad24-4bde-ab3c-28f94e776a4e), {3}{U}{B} Sorcery:
	// "Target opponent reveals their hand. You choose a nonland card from that
	// player's graveyard or hand and exile it. You may cast that card for as
	// long as it remains exiled, and you may spend mana as though it were mana
	// of any color to cast that spell." Its rulings endpoint
	// https://api.scryfall.com/cards/2b6e1d03-ad24-4bde-ab3c-28f94e776a4e/rulings
	// returned no rulings on 2026-12-27. The same verified November 6, 2026
	// Comprehensive Rules document and SHA-256 cited above; read 115.1a and
	// 601.2c, 117.1a and 307.1, 601.2a/f-i and 601.3, 701.20a-b, 400.7,
	// 404.1, 406.1 and 406.3, 611.2b, 118.14 and 609.4b. These require a
	// targeted opponent, a resolution choice from that opponent's revealed
	// hand or graveyard, ordinary sorcery costs/timing for the later cast,
	// permission only while the chosen card remains exiled, and payment with
	// mana of any color without changing the spell's cost or actual mana color.
	t.Run("Psychic Intrusion", func(t *testing.T) {
		verifyHandGraveyardCastPermission(t,
			"fdb10291-b5e0-4da8-a103-8e7ac7f8177b",
			"Psychic Intrusion",
			zone.Graveyard,
			cost.Mana{cost.O(3), cost.U, cost.B},
		)
	})
}

func verifyHandGraveyardCastPermission(t *testing.T, oracleID, name string, chosenZone zone.Type, manaCost cost.Mana) {
	t.Helper()
	registry := cards.NewDefaultRegistry()
	def, err := registry.LookupOracleID(oracleID)
	if err != nil {
		t.Fatal(err)
	}
	if def.Name != name || !def.ManaCost.Exists || !slices.Equal(def.ManaCost.Val, manaCost) {
		t.Fatalf("registry returned %q with cost %v, want %q with cost %v", def.Name, def.ManaCost, name, manaCost)
	}

	engine := NewEngineWithPrograms(nil, registry.Programs())
	g := game.NewGame([game.NumPlayers]game.PlayerConfig{})
	const chosenName = "Stolen Verdant Insight"
	chosen := exileCastTestSorcery(chosenName)
	var chosenID id.ID
	if chosenZone == zone.Hand {
		chosenID = addCardToHand(g, game.Player2, chosen)
	} else {
		chosenID = addCardToGraveyard(g, game.Player2, chosen)
	}
	handLand := addCardToHand(g, game.Player2, revealHandLand())
	handDecoy := addCardToHand(g, game.Player2, exileCastDecoy("Hand Decoy"))
	graveyardLand := addCardToGraveyard(g, game.Player2, revealHandLand())
	graveyardDecoy := addCardToGraveyard(g, game.Player2, exileCastDecoy("Graveyard Decoy"))
	handBefore := slices.Clone(g.Players[game.Player2].Hand.All())
	spellID := addCardToHand(g, game.Player1, def)
	initialLife := g.Players[game.Player1].Life

	setMainPhasePriority(g, game.Player1)
	if name == "Covetous Urge" {
		g.Players[game.Player1].ManaPool.Add(mana.U, 4)
	} else {
		g.Players[game.Player1].ManaPool.Add(mana.C, 3)
		g.Players[game.Player1].ManaPool.Add(mana.U, 1)
		g.Players[game.Player1].ManaPool.Add(mana.B, 1)
	}
	if !engine.applyAction(g, game.Player1, action.CastSpell(
		spellID, []game.Target{game.PlayerTarget(game.Player2)}, 0, nil,
	)) {
		t.Fatalf("%s could not be cast for its printed cost targeting an opponent", name)
	}
	if g.Players[game.Player1].ManaPool.Total() != 0 {
		t.Fatalf("%s did not pay its printed cost: mana pool = %v", name, g.Players[game.Player1].ManaPool)
	}

	chosenLabel := chosenName + " (Hand)"
	if chosenZone == zone.Graveyard {
		chosenLabel = chosenName + " (Graveyard)"
	}
	asked := 0
	chooser := &controlScript{choice: func(_ PlayerObservation, req game.ChoiceRequest) []int {
		asked++
		if req.Player != game.Player1 || req.Kind != game.ChoiceZoneSelection || req.Private ||
			req.MinChoices != 1 || req.MaxChoices != 1 {
			t.Fatalf("%s did not offer one public mandatory choice to its caster: %+v", name, req)
		}
		labels := make([]string, len(req.Options))
		for index, option := range req.Options {
			labels[index] = option.Label
		}
		slices.Sort(labels)
		wantLabels := []string{
			chosenName + " (Hand)", "Hand Decoy (Hand)", "Graveyard Decoy (Graveyard)",
		}
		if chosenZone == zone.Graveyard {
			wantLabels = []string{
				"Hand Decoy (Hand)", chosenName + " (Graveyard)", "Graveyard Decoy (Graveyard)",
			}
		}
		slices.Sort(wantLabels)
		if !slices.Equal(labels, wantLabels) {
			t.Fatalf("%s offered %v, want only nonland cards from the target's hand and graveyard %v", name, labels, wantLabels)
		}
		if !slices.Equal(choiceCardNames(t, req.RevealedCards), cardNames(g, handBefore)) {
			t.Fatalf("%s did not reveal the target's whole hand: %v", name, choiceCardNames(t, req.RevealedCards))
		}
		for index, option := range req.Options {
			if option.Label == chosenLabel {
				return []int{index}
			}
		}
		t.Fatalf("%s did not offer the chosen card %q", name, chosenLabel)
		return nil
	}}
	engine.resolveTopOfStackWithChoices(g, [game.NumPlayers]PlayerAgent{chooser}, &TurnLog{})

	if asked != 1 || !g.Players[game.Player2].Exile.Contains(chosenID) || g.Players[game.Player2].Exile.Size() != 1 ||
		!g.Players[game.Player2].Hand.Contains(handLand) || !g.Players[game.Player2].Graveyard.Contains(graveyardLand) ||
		!g.Players[game.Player2].Hand.Contains(handDecoy) || !g.Players[game.Player2].Graveyard.Contains(graveyardDecoy) ||
		!g.Players[game.Player1].Graveyard.Contains(spellID) {
		t.Fatalf("%s did not exile only the chosen nonland card or finish resolving: asked=%d exile=%v", name, asked, g.Players[game.Player2].Exile.All())
	}

	permissions := castWhileExiledPermissions(g, chosenID)
	if len(permissions) != 1 {
		t.Fatalf("%s created %d cast permissions for the exiled card, want one", name, len(permissions))
	}
	permission := permissions[0]
	if permission.Controller != game.Player1 || permission.AffectedPlayer != game.PlayerYou ||
		permission.CastFromZone != zone.Exile || permission.SpendAnyMana != game.ManaSpendAsAnyColor ||
		permission.Duration != game.DurationPermanent || permission.AffectedCardID != chosenID {
		t.Fatalf("%s permission = %+v, want caster-only permission to cast this exiled card with any-color mana", name, permission)
	}

	// The chosen spell costs green mana, but the spell's rider lets its caster
	// cast it using blue mana. Casting the stolen card uses its normal cost and
	// resolves under the caster's control while the physical card remains owned
	// by the opponent.
	setMainPhasePriority(g, game.Player1)
	g.Players[game.Player1].ManaPool.Add(mana.U, 1)
	castStolen := action.CastSpellFromZone(chosenID, zone.Exile, nil, 0, nil)
	if !engine.applyAction(g, game.Player1, castStolen) {
		t.Fatalf("%s did not allow its caster to pay the exiled green spell's cost with blue mana", name)
	}
	stackSpell, ok := g.Stack.Peek()
	if !ok || stackSpell.SourceID != chosenID || stackSpell.Controller != game.Player1 ||
		stackSpell.SourceZone != zone.Exile || g.Players[game.Player1].ManaPool.Total() != 0 {
		t.Fatalf("%s's exiled card was not cast from exile by its controller for its normal cost: %+v", name, stackSpell)
	}
	castLog := &TurnLog{}
	engine.resolveTopOfStack(g, castLog)
	if g.Players[game.Player1].Life != initialLife+2 || !g.Players[game.Player2].Graveyard.Contains(chosenID) {
		t.Fatalf("%s's exiled spell did not resolve under its caster while returning to its owner's graveyard: life=%d owner-graveyard=%v resolves=%+v",
			name, g.Players[game.Player1].Life, g.Players[game.Player2].Graveyard.Contains(chosenID), castLog.Resolves)
	}
}

func exileCastTestSorcery(name string) *game.CardDef {
	return &game.CardDef{
		ColorIdentity: color.NewIdentity(color.Green),
		CardFace: game.CardFace{
			Name: name, ManaCost: opt.Val(cost.Mana{cost.G}), Types: []types.Card{types.Sorcery},
			Colors: []color.Color{color.Green}, OracleText: "You gain 2 life.",
			SpellAbility: opt.Val(game.Mode{
				Text: "You gain 2 life.",
				Sequence: []game.Instruction{{Primitive: game.GainLife{
					Player: game.ControllerReference(), Amount: game.Fixed(2),
				}}},
			}.Ability()),
		},
	}
}

func exileCastDecoy(name string) *game.CardDef {
	return &game.CardDef{CardFace: game.CardFace{
		Name: name, ManaCost: opt.Val(cost.Mana{cost.O(2)}), Types: []types.Card{types.Instant},
	}}
}
