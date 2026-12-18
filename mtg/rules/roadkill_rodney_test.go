package rules

import (
	"testing"

	"github.com/natefinch/council4/mtg/cards"
	"github.com/natefinch/council4/mtg/game"
	"github.com/natefinch/council4/mtg/game/action"
	"github.com/natefinch/council4/mtg/game/counter"
	"github.com/natefinch/council4/mtg/game/mana"
	"github.com/natefinch/council4/mtg/game/types"
	"github.com/natefinch/council4/mtg/game/zone"
	"github.com/natefinch/council4/opt"
)

// Source review: Pinned Oracle print 3fc23e7a-5059-4c8d-85bd-224f4c1bfc1c
// for Roadkill Rodney (Oracle cd8761ef-b57b-456b-aa12-374ac825087e), from
// corpus 6da9ced0e19bd384771ab8f14051cc45a8dc90302082b875fa6e039d2399a1b4.
// Retrieved on 2026-12-18: 7 Scryfall rulings from
// https://api.scryfall.com/cards/3fc23e7a-5059-4c8d-85bd-224f4c1bfc1c/rulings:
// Squad creates one copy per payment; Mutagen is a colorless artifact token
// with its defined counter ability; copies aren't cast; combat damage to a
// player creates the trigger; countering the spell or losing Squad prevents it.
// Oracle text: “Squad {3} (As an additional cost to cast this spell, you may
// pay {3} any number of times. When this creature enters, create that many
// tokens that are copies of it.)
// Deathtouch
// Whenever this creature deals combat damage to a player, create a Mutagen token.”
// Read the official Magic Comprehensive Rules effective 2026-11-06 at
// https://media.wizards.com/2026/downloads/MagicCompRules%2020261106.txt,
// §§ 601.2b/f-h, 602.2a, 603.1-3, 510.1a, 510.2, 702.157a-b, 702.2a-b, 704.5h,
// 111.1-3, 118.3, and 707.2. Squad is paid on casting and creates copies on
// entry; only combat damage to a player triggers Mutagen creation, while
// Deathtouch destroys a creature damaged by Roadkill Rodney as a state-based
// action. The Mutagen token is the predefined artifact with its activated
// counter ability, which uses the normal activation and full-cost rules.
func TestAuthoredRoadkillRodneyScenario(t *testing.T) {
	registry := cards.NewDefaultRegistry()
	def, err := registry.LookupOracleID("cd8761ef-b57b-456b-aa12-374ac825087e")
	if err != nil {
		t.Fatal(err)
	}
	g := game.NewGame([game.NumPlayers]game.PlayerConfig{})
	engine := NewEngineWithPrograms(nil, registry.Programs())

	blocker := addCombatPermanent(g, game.Player2, &game.CardDef{CardFace: game.CardFace{
		Name: "Blocker", Types: []types.Card{types.Creature},
		Power: opt.Val(game.PT{Value: 1}), Toughness: opt.Val(game.PT{Value: 1}),
	}})
	cardID := addCardToHand(g, game.Player1, def)
	setMainPhasePriority(g, game.Player1)
	g.Players[game.Player1].ManaPool.Add(mana.C, 5)
	cast := action.AnnounceSpell(action.CastSpellAction{
		CardID: cardID, SourceZone: zone.Hand, SquadCounts: []int{1},
	})
	if !containsAction(engine.legalCastActions(g, game.Player1), cast) ||
		!engine.applyAction(g, game.Player1, cast) {
		t.Fatal("could not cast Roadkill Rodney and pay Squad {3} once")
	}
	if got := g.Players[game.Player1].ManaPool.Total(); got != 0 {
		t.Fatalf("cast left %d mana, want the {2} spell and {3} Squad cost paid", got)
	}
	engine.resolveTopOfStack(g, &TurnLog{})
	if !engine.putTriggeredAbilitiesOnStack(g) || g.Stack.Size() != 1 {
		t.Fatal("paying Squad once did not trigger its entry copy")
	}
	engine.resolveTopOfStack(g, &TurnLog{})

	source := permanentForCard(g, cardID)
	var squadCopy *game.Permanent
	for _, permanent := range g.Battlefield {
		if permanent.Token && effectivePermanentValues(g, permanent).name == "Roadkill Rodney" {
			squadCopy = permanent
		}
	}
	if source == nil || squadCopy == nil {
		t.Fatal("Squad did not leave the original and its copy on the battlefield")
	}
	if !hasKeyword(g, source, game.Deathtouch) || !hasKeyword(g, squadCopy, game.Deathtouch) {
		t.Fatal("Roadkill Rodney and its copy must have Deathtouch")
	}

	source.SummoningSick = false
	squadCopy.SummoningSick = false
	g.Turn.ActivePlayer = game.Player1
	g.Turn.PriorityPlayer = game.Player1
	g.Turn.Phase = game.PhaseCombat
	g.Turn.Step = game.StepDeclareAttackers
	g.Combat = &game.CombatState{}
	attack := action.DeclareAttackers([]game.AttackDeclaration{
		{Attacker: source.ObjectID, Target: game.AttackTarget{Player: game.Player2}},
		{Attacker: squadCopy.ObjectID, Target: game.AttackTarget{Player: game.Player2}},
	})
	if !containsAction(legalDeclareAttackersActions(g, game.Player1), attack) ||
		!engine.applyAction(g, game.Player1, attack) {
		t.Fatal("Roadkill Rodney and its Squad copy were not accepted as attackers")
	}

	g.Turn.PriorityPlayer = game.Player2
	g.Turn.Step = game.StepDeclareBlockers
	block := action.DeclareBlockers([]game.BlockDeclaration{{
		Blocker: blocker.ObjectID, Blocking: squadCopy.ObjectID,
	}})
	if !containsAction(legalDeclareBlockersActions(g, game.Player2), block) ||
		!engine.applyAction(g, game.Player2, block) {
		t.Fatal("the creature could not block the Roadkill Rodney copy")
	}

	lifeBefore := g.Players[game.Player2].Life
	g.Turn.Step = game.StepCombatDamage
	engine.resolveCombatDamage(g, &TurnLog{})
	engine.applyStateBasedActions(g)
	if _, stillOnBattlefield := permanentByObjectID(g, blocker.ObjectID); stillOnBattlefield {
		t.Fatal("Deathtouch damage did not destroy the blocking creature")
	}
	if g.Players[game.Player2].Life != lifeBefore-2 {
		t.Fatalf("player took %d combat damage, want 2 from unblocked Roadkill Rodney", lifeBefore-g.Players[game.Player2].Life)
	}
	if !engine.putTriggeredAbilitiesOnStack(g) || g.Stack.Size() != 1 {
		t.Fatal("combat damage to a player did not put Roadkill Rodney's Mutagen trigger on the stack")
	}
	engine.resolveTopOfStack(g, &TurnLog{})

	var mutagen *game.Permanent
	for _, permanent := range g.Battlefield {
		if permanent.Token && effectivePermanentValues(g, permanent).name == "Mutagen" {
			mutagen = permanent
			break
		}
	}
	if mutagen == nil || !permanentHasType(g, mutagen, types.Artifact) || !permanentHasSubtype(g, mutagen, types.Mutagen) {
		t.Fatal("Roadkill Rodney did not create an artifact Mutagen token")
	}

	setMainPhasePriority(g, game.Player1)
	g.Players[game.Player1].ManaPool.Add(mana.C, 1)
	activateMutagen := action.ActivateAbility(
		mutagen.ObjectID, 0, []game.Target{game.PermanentTarget(source.ObjectID)}, 0,
	)
	if !containsAction(engine.legalActions(g, game.Player1), activateMutagen) ||
		!engine.applyAction(g, game.Player1, activateMutagen) {
		t.Fatal("could not pay for the Mutagen token's sorcery-speed counter ability")
	}
	engine.resolveTopOfStack(g, &TurnLog{})
	if source.Counters.Get(counter.PlusOnePlusOne) != 1 {
		t.Fatalf("Mutagen ability added %d counters to Roadkill Rodney, want 1", source.Counters.Get(counter.PlusOnePlusOne))
	}
	if _, stillOnBattlefield := permanentByObjectID(g, mutagen.ObjectID); stillOnBattlefield {
		t.Fatal("Mutagen token was not sacrificed as part of activating its ability")
	}
}
