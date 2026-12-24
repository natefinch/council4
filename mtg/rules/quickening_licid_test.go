package rules

import (
	"testing"

	"github.com/natefinch/council4/mtg/cards"
	"github.com/natefinch/council4/mtg/game"
	"github.com/natefinch/council4/mtg/game/action"
	"github.com/natefinch/council4/mtg/game/mana"
	"github.com/natefinch/council4/mtg/game/types"
)

// Source review: pinned Oracle corpus SHA-256
// 6da9ced0e19bd384771ab8f14051cc45a8dc90302082b875fa6e039d2399a1b4,
// Quickening Licid Oracle ID 2bdd9ca3-542a-43c0-9831-c6add23890d6, Tempest
// 36 printing e6e91f3d-5a23-4df1-a879-d18a3af92a28, released 1997-10-14:
// "{1}{W}, {T}: This creature loses this ability and becomes an Aura
// enchantment with enchant creature. Attach it to target creature. You may pay
// {W} to end this effect. Enchanted creature has first strike." The current
// Scryfall printing response and its rulings
// (https://api.scryfall.com/cards/e6e91f3d-5a23-4df1-a879-d18a3af92a28 and
// https://api.scryfall.com/cards/e6e91f3d-5a23-4df1-a879-d18a3af92a28/rulings)
// were retrieved 2026-12-24. WotC rulings dated 2013-04-15 state that paying
// {W} to end the effect is a special action that can't be responded to, and
// that it can make an enchantment-only spell's target illegal. Wizards
// Comprehensive Rules, 2026-09-25 edition
// (https://media.wizards.com/2026/downloads/MagicCompRules%2020260925.txt;
// local verified copy .cardwork/MagicCompRules-20260925.txt, SHA-256
// 8d860e451f20f38865b725b42d82feb714c725373dd8f3b32b8652b3eeb070ca):
// 113.10a-b and 602.2a-b require the resolving activation object to remain on
// the stack even after the source loses that ability; 116.2c makes paying to
// end the continuous effect a special action taken with priority; 303.4b/j,
// 613.1d/f, 701.3a-b, and 702.5a require the transformed permanent to be an
// Aura with the declared Enchant restriction before attachment; 611.2a/c
// describes the resolving ability's continuous effect; 702.7a-b defines the
// first-strike combat-damage rules granted to the attached creature.
func TestQuickeningLicidEndsItsAuraEffect(t *testing.T) {
	def, err := cards.NewDefaultRegistry().LookupOracleID("2bdd9ca3-542a-43c0-9831-c6add23890d6")
	if err != nil {
		t.Fatalf("look up registered Quickening Licid: %v", err)
	}

	g, engine := grantedStaticGame(game.Player1)
	host := addPaidEffectHost(g)
	g.Players[game.Player1].ManaPool.Add(mana.W, 1)
	g.Players[game.Player1].ManaPool.Add(mana.C, 1)
	cardID := addCardToHand(g, game.Player1, def)
	cast := action.CastSpell(cardID, nil, 0, nil)
	if !containsAction(engine.legalActions(g, game.Player1), cast) ||
		!engine.applyAction(g, game.Player1, cast) {
		t.Fatal("could not cast Quickening Licid for {1}{W}")
	}
	if !g.Players[game.Player1].ManaPool.IsEmpty() || g.Stack.Size() != 1 {
		t.Fatal("casting Quickening Licid did not pay {1}{W} and create its spell")
	}
	engine.resolveTopOfStack(g, nil)
	licid := permanentByCardID(g, cardID)
	if licid == nil {
		t.Fatal("Quickening Licid did not resolve onto the battlefield")
	}
	toughness, hasToughness := effectiveToughness(g, licid)
	if !permanentHasType(g, licid, types.Creature) ||
		effectivePower(g, licid) != 1 || !hasToughness || toughness != 1 {
		t.Fatal("Quickening Licid did not resolve as a 1/1 creature")
	}

	addCardToLibrary(g, game.Player1, &game.CardDef{CardFace: game.CardFace{Name: "Player 1 draw"}})
	addCardToLibrary(g, game.Player2, &game.CardDef{CardFace: game.CardFace{Name: "Player 2 draw"}})
	g.Turn.ActivePlayer, g.Turn.PriorityPlayer = game.Player2, game.Player2
	engine.runBeginningPhase(g, [game.NumPlayers]PlayerAgent{}, &TurnLog{})
	g.Turn.ActivePlayer, g.Turn.PriorityPlayer = game.Player1, game.Player1
	engine.runBeginningPhase(g, [game.NumPlayers]PlayerAgent{}, &TurnLog{})
	setMainPhasePriority(g, game.Player1)

	g.Players[game.Player1].ManaPool.Add(mana.W, 1)
	g.Players[game.Player1].ManaPool.Add(mana.C, 1)

	activate := action.ActivateAbility(
		licid.ObjectID,
		findLicidActivation(g, licid),
		[]game.Target{game.PermanentTarget(host.ObjectID)},
		0,
	)
	if !containsAction(engine.legalActions(g, game.Player1), activate) ||
		!engine.applyAction(g, game.Player1, activate) {
		t.Fatal("could not activate Quickening Licid for {1}{W}, {T} targeting a creature")
	}
	if !licid.Tapped || !g.Players[game.Player1].ManaPool.IsEmpty() ||
		g.Stack.Size() != 1 || isAuraPermanent(g, licid) {
		t.Fatal("activation did not pay its cost or transformed the Licid before resolution")
	}

	engine.resolveTopOfStack(g, nil)
	requireAttachedTo(t, licid, host)
	enchant, hasEnchant := enchantTargetSpecForPermanent(g, licid)
	if !isAuraPermanent(g, licid) || permanentHasType(g, licid, types.Creature) ||
		!hasEnchant || enchant.Constraint != "creature" ||
		!hasKeyword(g, host, game.FirstStrike) || findLicidActivation(g, licid) != -1 {
		t.Fatal("resolving the activation did not transform, attach, and grant first strike")
	}

	g.Players[game.Player1].ManaPool.Add(mana.W, 1)
	endEffect := requireOneEffectEnd(t, engine, g)
	agent := &quickeningLicidEndPriorityAgent{
		t: t, g: g, want: endEffect, licid: licid, host: host,
	}
	engine.runPriorityLoop(g, [game.NumPlayers]PlayerAgent{game.Player1: agent}, &TurnLog{})
	if !agent.checked {
		t.Fatal("priority did not return after the effect-ending special action")
	}
}

type quickeningLicidEndPriorityAgent struct {
	t              *testing.T
	g              *game.Game
	want           action.Action
	licid, host    *game.Permanent
	taken, checked bool
}

func (a *quickeningLicidEndPriorityAgent) ChooseAction(_ PlayerObservation, legal []action.Action) action.Action {
	if !a.taken {
		a.taken = true
		if !containsAction(legal, a.want) {
			a.t.Fatal("effect-ending special action was not available at priority")
		}
		return a.want
	}
	if !a.checked {
		a.checked = true
		if a.g.Players[game.Player1].ManaPool.Amount(mana.W) != 0 ||
			a.g.Stack.Size() != 0 || !a.licid.Tapped ||
			!permanentHasType(a.g, a.licid, types.Creature) || isAuraPermanent(a.g, a.licid) ||
			a.licid.AttachedTo.Exists || hasKeyword(a.g, a.host, game.FirstStrike) ||
			findLicidActivation(a.g, a.licid) == -1 {
			a.t.Fatal("effect end did not restore the Licid, detach it, and remove first strike before priority")
		}
	}
	return action.Pass()
}
