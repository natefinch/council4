package rules

import (
	"slices"
	"testing"

	"github.com/natefinch/council4/mtg/game"
	"github.com/natefinch/council4/mtg/game/action"
	"github.com/natefinch/council4/mtg/game/cost"
	"github.com/natefinch/council4/mtg/game/id"
	"github.com/natefinch/council4/mtg/game/mana"
	"github.com/natefinch/council4/mtg/game/types"
	"github.com/natefinch/council4/mtg/game/zone"
	"github.com/natefinch/council4/opt"
)

// Source review: pinned Oracle corpus SHA-256
// 6da9ced0e19bd384771ab8f14051cc45a8dc90302082b875fa6e039d2399a1b4;
// Quickening Licid (2bdd9ca3-542a-43c0-9831-c6add23890d6), Tempest 36
// (e6e91f3d-5a23-4df1-a879-d18a3af92a28): "{1}{W}, {T}: This creature
// loses this ability and becomes an Aura enchantment with enchant creature.
// Attach it to target creature. You may pay {W} to end this effect.
// Enchanted creature has first strike." WotC rulings dated 2013-04-15
// (https://api.scryfall.com/cards/e6e91f3d-5a23-4df1-a879-d18a3af92a28/rulings)
// confirm the payment doesn't use the stack and can make an enchantment-only
// target illegal. Wizards CR 2026-09-25 (verified SHA-256
// 8d860e451f20f38865b725b42d82feb714c725373dd8f3b32b8652b3eeb070ca)
// https://media.wizards.com/2026/downloads/MagicCompRules%2020260925.txt:
// 109.5, 116.1/2c/3, 117.3c, 400.7, 605.3a, 608.2b, 611.2a/c,
// 613.1d/f, 701.3a/b, 702.5a, 702.61b and 704.5p govern the payer,
// priority, mana abilities, effect identity, effective Aura eligibility
// and the SBA that detaches the creature before priority returns.
func TestPaidContinuousEffectEnd(t *testing.T) {
	t.Run("Quickening Licid", func(t *testing.T) {
		g, e, licid, host, activate := paidEffectFixture(t)
		if !containsAction(e.legalActions(g, game.Player1), activate) || !e.applyAction(g, game.Player1, activate) {
			t.Fatal("cannot activate Quickening Licid for {1}{W}, {T}")
		}
		if !licid.Tapped || g.Players[game.Player1].ManaPool.Total() != 0 ||
			g.Stack.Size() != 1 || isAuraPermanent(g, licid) || len(effectEndActions(e, g, game.Player1)) != 0 {
			t.Fatal("activation did not pay, or the effect began before resolution")
		}
		e.resolveTopOfStack(g, nil)
		requireAttachedTo(t, licid, host)
		spec, hasEnchant := enchantTargetSpecForPermanent(g, licid)
		if !isAuraPermanent(g, licid) || permanentHasType(g, licid, types.Creature) ||
			!hasEnchant || spec.Constraint != "creature" || !hasKeyword(g, host, game.FirstStrike) {
			t.Fatal("resolution did not make the Licid an enchant-creature Aura granting first strike")
		}
		if findLicidActivation(g, licid) != -1 {
			t.Fatal("the transformed Licid did not lose exactly its resolving activation")
		}
		g.Players[game.Player1].ManaPool.Add(mana.U, 1)
		if len(effectEndActions(e, g, game.Player1)) != 0 {
			t.Fatal("the {W} end cost was payable with only blue mana")
		}
		plains := addBasicLandPermanent(g, game.Player1, types.Plains)

		// Cast an enchantment-only spell in normal priority, then take the
		// special action with that split-second spell still on the stack.
		g.Turn.ActivePlayer, g.Turn.PriorityPlayer = game.Player2, game.Player2
		g.Turn.Phase, g.Turn.Step = game.PhaseBeginning, game.StepUpkeep
		spell := addCardToHand(g, game.Player2, &game.CardDef{CardFace: game.CardFace{
			Name: "Enchantment-only response", ManaCost: zeroManaCost(), Types: []types.Card{types.Instant},
			StaticAbilities: []game.StaticAbility{game.SplitSecondStaticBody},
			SpellAbility: opt.Val(game.Mode{
				Targets:  []game.TargetSpec{{MinTargets: 1, MaxTargets: 1, Constraint: "enchantment"}},
				Sequence: []game.Instruction{{Primitive: game.Destroy{Object: game.TargetPermanentReference(0)}}},
			}.Ability()),
		}})
		cast := action.CastSpell(spell, []game.Target{game.PermanentTarget(licid.ObjectID)}, 0, nil)
		if !e.applyAction(g, game.Player2, cast) {
			t.Fatal("cannot cast an enchantment-only response targeting the Licid")
		}
		g.Players[game.Player2].ManaPool.Add(mana.W, 1)
		if len(effectEndActions(e, g, game.Player2)) != 0 {
			t.Fatal("an opponent can pay to end someone else's effect")
		}
		g.Turn.PriorityPlayer = game.Player1
		end := requireOneEffectEnd(t, e, g)
		g.Turn.PriorityPlayer = game.Player2
		if e.applyAction(g, game.Player2, end) {
			t.Fatal("forged payment by an opponent was accepted")
		}
		g.Turn.PriorityPlayer = game.Player1

		agent := &endEffectPriorityAgent{
			t: t, g: g, want: end, licid: licid, host: host, plains: plains, spell: spell,
		}
		log := &TurnLog{}
		e.runPriorityLoop(g, [game.NumPlayers]PlayerAgent{game.Player1: agent}, log)
		if !agent.checked || !g.Players[game.Player2].Graveyard.Contains(spell) ||
			!slices.ContainsFunc(log.Entries, func(entry TurnLogEntry) bool {
				return entry.Resolve.SourceID == spell && entry.Resolve.Result == "countered by rules"
			}) {
			t.Fatal("did not verify priority returned before the enchantment-only spell fizzled")
		}
		if current, ok := permanentByObjectID(g, licid.ObjectID); !ok || current != licid {
			t.Fatal("the enchantment-only spell removed the restored creature")
		}
	})

	t.Run("effect identity and clone", func(t *testing.T) {
		g, e, licid, host, activate := paidEffectFixture(t)
		if !e.applyAction(g, game.Player1, activate) {
			t.Fatal("first activation failed")
		}
		e.resolveTopOfStack(g, nil)
		second := addCombatPermanent(g, game.Player1, quickeningLicidEffectFixture())
		otherHost := addPaidEffectHost(g)
		g.Players[game.Player1].ManaPool.Add(mana.W, 3)
		if !e.applyAction(g, game.Player1, action.ActivateAbility(second.ObjectID, findLicidActivation(g, second), []game.Target{game.PermanentTarget(otherHost.ObjectID)}, 0)) {
			t.Fatal("second activation failed")
		}
		e.resolveTopOfStack(g, nil)
		actions := effectEndActions(e, g, game.Player1)
		if len(actions) != 2 {
			t.Fatalf("end actions = %v, want one per resolution", actions)
		}
		first, _ := actions[0].EndContinuousEffectPayload()
		g.Turn.PriorityPlayer = game.Player2
		if e.applyAction(g, game.Player1, actions[0]) {
			t.Fatal("player without priority ended an effect")
		}
		g.Turn.PriorityPlayer = game.Player1
		forged := action.EndContinuousEffect(first.EffectID, second.ObjectID)
		if e.applyAction(g, game.Player1, forged) {
			t.Fatal("effect ID accepted with a different source ID")
		}
		clone, ok := e.Simulator().Apply(g, game.Player1, actions[0], [game.NumPlayers]PlayerAgent{})
		if !ok {
			t.Fatal("Simulator did not apply the enumerated effect-ending action")
		}
		clonedFirst, _ := permanentByObjectID(clone, licid.ObjectID)
		clonedSecond, _ := permanentByObjectID(clone, second.ObjectID)
		if isAuraPermanent(clone, clonedFirst) || !isAuraPermanent(clone, clonedSecond) ||
			!isAuraPermanent(g, licid) || !hasKeyword(g, host, game.FirstStrike) {
			t.Fatal("ending one cloned effect changed a different effect or the original game")
		}
		clone.Players[game.Player1].ManaPool.Add(mana.W, 1)
		if e.applyAction(clone, game.Player1, actions[0]) || !containsAction(effectEndActions(e, clone, game.Player1), actions[1]) {
			t.Fatal("ended effect was reusable or the distinct effect was lost")
		}
		if !movePermanentToZone(g, licid, zone.Graveyard) {
			t.Fatal("moving the transformed source off the battlefield failed")
		}
		if e.applyAction(g, game.Player1, actions[0]) || !containsAction(effectEndActions(e, g, game.Player1), actions[1]) {
			t.Fatal("source departure left its end action usable or invalidated an unrelated one")
		}
	})

	t.Run("copied activation retains distinct resolution and payer", func(t *testing.T) {
		g, e, licid, host, activate := paidEffectFixture(t)
		if !e.applyAction(g, game.Player1, activate) {
			t.Fatal("activation failed")
		}
		original, _ := g.Stack.Peek()
		addEffectSpellToStack(g, game.Player2, game.CopyStackObject{Object: game.TargetStackObjectReference(0)},
			[]game.Target{game.StackObjectTarget(original.ID)})
		e.resolveTopOfStack(g, nil)
		copy, ok := g.Stack.Peek()
		if !ok || !copy.Copy || copy.Controller != game.Player2 {
			t.Fatal("copy operation did not create the opponent's copy of the activation")
		}
		e.resolveTopOfStack(g, nil)
		e.resolveTopOfStack(g, nil)
		requireAttachedTo(t, licid, host)
		g.Players[game.Player1].ManaPool.Add(mana.W, 1)
		g.Players[game.Player2].ManaPool.Add(mana.W, 1)
		endOriginal := requireOneEffectEnd(t, e, g)
		g.Turn.PriorityPlayer = game.Player2
		actions := effectEndActions(e, g, game.Player2)
		if len(actions) != 1 || actionsEqual(actions[0], endOriginal) {
			t.Fatal("the copy did not grant its controller a distinct payment")
		}
		if e.applyAction(g, game.Player2, endOriginal) || !e.applyAction(g, game.Player2, actions[0]) ||
			!isAuraPermanent(g, licid) || !hasKeyword(g, host, game.FirstStrike) {
			t.Fatal("ending one application also ended the other application")
		}
		g.Turn.PriorityPlayer = game.Player1
		if !e.applyAction(g, game.Player1, endOriginal) || !permanentHasType(g, licid, types.Creature) {
			t.Fatal("ending the remaining application did not restore the creature")
		}
	})
}

func quickeningLicidEffectFixture() *game.CardDef {
	target := game.TargetSpec{MinTargets: 1, MaxTargets: 1, Constraint: "creature"}
	enchant := game.EnchantStaticAbility(&target)
	return &game.CardDef{CardFace: game.CardFace{
		Name: "Quickening Licid", Types: []types.Card{types.Creature},
		Power: opt.Val(game.PT{Value: 1}), Toughness: opt.Val(game.PT{Value: 1}),
		StaticAbilities: []game.StaticAbility{{ContinuousEffects: []game.ContinuousEffect{{
			Group: game.AttachedObjectGroup(game.SourcePermanentReference()), Layer: game.LayerAbility,
			AddKeywords: []game.Keyword{game.FirstStrike},
		}}}},
		ActivatedAbilities: []game.ActivatedAbility{{
			ManaCost: opt.Val(cost.Mana{{Kind: cost.GenericSymbol, Generic: 1}, {Color: mana.W}}), AdditionalCosts: cost.Tap,
			Content: game.Mode{Targets: []game.TargetSpec{target}, Sequence: []game.Instruction{
				{Primitive: game.ApplyContinuous{
					Object: opt.Val(game.SourcePermanentReference()), EndCost: opt.Val(cost.Mana{{Color: mana.W}}),
					RemoveResolvingAbility: true,
					ContinuousEffects: []game.ContinuousEffect{
						{Layer: game.LayerType, SetTypes: []types.Card{types.Enchantment}, SetSubtypes: []types.Sub{types.Aura}},
						{Layer: game.LayerAbility, AddAbilities: []game.Ability{&enchant}},
					},
				}},
				{Primitive: game.Attach{Attachment: game.SourcePermanentReference(), Target: game.TargetPermanentReference(0)}},
			}}.Ability(),
		}},
	}}
}

func paidEffectFixture(t *testing.T) (*game.Game, *Engine, *game.Permanent, *game.Permanent, action.Action) {
	t.Helper()
	g, e := grantedStaticGame(game.Player1)
	def := quickeningLicidEffectFixture()
	if issues := game.ValidateCardDef(def); len(issues) != 0 {
		t.Fatalf("fixture is not an admissible declaration: %v", issues)
	}
	licid := addCombatPermanent(g, game.Player1, def)
	host := addPaidEffectHost(g)
	g.Players[game.Player1].ManaPool.Add(mana.W, 1)
	g.Players[game.Player1].ManaPool.Add(mana.C, 1)
	return g, e, licid, host, action.ActivateAbility(licid.ObjectID, findLicidActivation(g, licid), []game.Target{game.PermanentTarget(host.ObjectID)}, 0)
}

func addPaidEffectHost(g *game.Game) *game.Permanent {
	return addCombatPermanent(g, game.Player2, &game.CardDef{CardFace: game.CardFace{
		Name: "Host creature", Types: []types.Card{types.Creature},
		Power: opt.Val(game.PT{Value: 2}), Toughness: opt.Val(game.PT{Value: 2}),
	}})
}

func findLicidActivation(g *game.Game, source *game.Permanent) int {
	return slices.IndexFunc(permanentEffectiveAbilitiesView(g, source), func(body game.Ability) bool {
		_, ok := body.(*game.ActivatedAbility)
		return ok
	})
}

func effectEndActions(e *Engine, g *game.Game, player game.PlayerID) []action.Action {
	return slices.DeleteFunc(e.legalActions(g, player), func(act action.Action) bool {
		return act.Kind != action.ActionEndContinuousEffect
	})
}

func requireOneEffectEnd(t *testing.T, e *Engine, g *game.Game) action.Action {
	t.Helper()
	acts := effectEndActions(e, g, game.Player1)
	if len(acts) != 1 {
		t.Fatalf("got %d end actions, want exactly one", len(acts))
	}
	return acts[0]
}

type endEffectPriorityAgent struct {
	t                   *testing.T
	g                   *game.Game
	want                action.Action
	licid, host, plains *game.Permanent
	spell               id.ID
	taken, checked      bool
}

func (a *endEffectPriorityAgent) ChooseAction(_ PlayerObservation, legal []action.Action) action.Action {
	if !a.taken {
		a.taken = true
		if !containsAction(legal, a.want) {
			a.t.Fatal("paid ending not offered with a split-second spell on the stack")
		}
		return a.want
	}
	if !a.checked {
		a.checked = true
		top, ok := a.g.Stack.Peek()
		if !ok || top.SourceID != a.spell || a.g.Stack.Size() != 1 || a.g.Turn.PriorityPlayer != game.Player1 {
			a.t.Fatal("special action changed the pending spell or did not return priority")
		}
		if !a.plains.Tapped || a.g.Players[game.Player1].ManaPool.Amount(mana.W) != 0 ||
			a.g.Players[game.Player1].ManaPool.Amount(mana.U) != 1 ||
			!permanentHasType(a.g, a.licid, types.Creature) || isAuraPermanent(a.g, a.licid) ||
			a.licid.AttachedTo.Exists || slices.Contains(a.host.Attachments, a.licid.ObjectID) ||
			hasKeyword(a.g, a.host, game.FirstStrike) || findLicidActivation(a.g, a.licid) == -1 {
			a.t.Fatal("payment did not immediately restore and detach the Licid and revoke first strike")
		}
	}
	return action.Pass()
}
