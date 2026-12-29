package rules

import (
	"iter"
	"slices"

	"github.com/natefinch/council4/mtg/game"
	"github.com/natefinch/council4/mtg/game/action"
	"github.com/natefinch/council4/mtg/game/cost"
	"github.com/natefinch/council4/mtg/game/id"
	"github.com/natefinch/council4/mtg/game/types"
	"github.com/natefinch/council4/mtg/rules/payment"
)

// combatEngine concentrates combat-phase behaviour for Engine. It is created
// once per combat phase and owns combat orchestration, declaration
// validation/application, legal-action enumeration, damage resolution, and
// attack-tax integration. Priority-loop management is delegated back to the
// outer Engine.
//
// Keeping the type in-package lets later work extract it to a subpackage once
// the surface area and dependencies are stable. The extraction decision
// criteria are documented in README.md.
type combatEngine struct {
	// e is required for phase orchestration and declaration application. Legal
	// action enumeration helpers used by tests may use a zero combatEngine.
	e *Engine
}

// runPhase drives the full combat phase: beginning-of-combat priority,
// attacker declaration, blocker declaration, optional first-strike damage,
// normal-damage, and end-of-combat priority. It initialises and clears
// g.Combat; callers must not touch g.Combat while this is running.
// runPhase runs the combat phase and its five steps in order (CR 506.1):
// beginning of combat (CR 507), declare attackers (CR 508), declare blockers
// (CR 509), combat damage (CR 510), and end of combat (CR 511). A first or double
// strike creature adds a second combat damage step (CR 510.4): the first pass
// deals first/double strike damage, the second deals the rest.
//
// CR 508.8: if no creature is attacking after the declare attackers step (none
// were declared and none were put onto the battlefield attacking), the declare
// blockers and combat damage steps are skipped and the phase proceeds directly to
// end of combat.
func (ce combatEngine) runPhase(g *game.Game, agents [game.NumPlayers]PlayerAgent, log *TurnLog) {
	g.Turn.Phase = game.PhaseCombat
	log.addPhase(game.PhaseCombat)
	g.Turn.CombatPhasesThisTurn++
	g.Combat = &game.CombatState{}
	defer ce.completePhase(g)

	if !ce.runPriorityStep(g, agents, log, game.StepBeginningOfCombat) {
		return
	}

	g.Turn.Step = game.StepDeclareAttackers
	log.addStep(game.StepDeclareAttackers)
	ce.declareAttackers(g, agents, log)
	ce.resolveCombatAfterAttackers(g, agents, log)
}

func (combatEngine) completePhase(g *game.Game) {
	expireEndOfCombatRuleEffects(g)
	for _, player := range g.Players {
		player.ManaPool.ClearUntilEndOfCombat()
	}
	completeTurnBoundary(g)
	g.Combat = nil
}

// resolveCombatAfterAttackers runs the combat phase from the post-declare-
// attackers priority window through end of combat: the attack-declaration
// priority window, then (when a creature attacked, CR 508.8) the declare-blockers
// step, the first-strike and normal combat-damage steps with their priority
// windows, and finally the end-of-combat step. It assumes attackers have already
// been declared for the current combat and g is in the declare-attackers step.
//
// It is the resumable tail of runPhase, split out so a search agent's Simulator
// can play a candidate attack out to its combat result (see
// Simulator.ResolveCombatWithAttackers) using the same authoritative sequence
// real games use. runPhase is its only in-engine caller, so extracting it does
// not change real-game combat.
func (ce combatEngine) resolveCombatAfterAttackers(g *game.Game, agents [game.NumPlayers]PlayerAgent, log *TurnLog) {
	if !ce.runPriority(g, agents, log) {
		return
	}
	completeTurnBoundary(g)

	// CR 508.8: skip the declare blockers and combat damage steps if no creature
	// is attacking (none declared and none put onto the battlefield attacking).
	// This is a historical check (g.Combat.AttackersDeclared), not the current
	// attacker list, which can empty out as attackers leave combat.
	if g.Combat.AttackersDeclared {
		g.Turn.Step = game.StepDeclareBlockers
		g.Combat.DeclareBlockersStepStarted = true
		log.addStep(game.StepDeclareBlockers)
		ce.declareBlockers(g, agents, log)
		if !ce.runPriority(g, agents, log) {
			return
		}
		completeTurnBoundary(g)

		if combatHasFirstStrikeDamage(g) {
			g.Turn.Step = game.StepFirstStrikeDamage
			log.addStep(game.StepFirstStrikeDamage)
			ce.resolveDamagePassWithAgents(g, firstStrikeCombatDamage, agents, log)
			ce.e.applyStateBasedActionsWithLog(g, log)
			if g.IsGameOver() {
				return
			}
			if !ce.runPriority(g, agents, log) {
				return
			}
			completeTurnBoundary(g)
		}

		g.Turn.Step = game.StepCombatDamage
		log.addStep(game.StepCombatDamage)
		ce.resolveDamagePassWithAgents(g, normalCombatDamage, agents, log)
		ce.e.applyStateBasedActionsWithLog(g, log)
		if g.IsGameOver() {
			return
		}
		if !ce.runPriority(g, agents, log) {
			return
		}
		completeTurnBoundary(g)
	}

	ce.runPriorityStep(g, agents, log, game.StepEndOfCombat)
}

// runPriorityStep sets the current step, emits the beginning-of-step event,
// runs the priority loop, and empties mana pools. It returns false if the game
// ended during the priority window.
func (ce combatEngine) runPriorityStep(g *game.Game, agents [game.NumPlayers]PlayerAgent, log *TurnLog, step game.Step) bool {
	g.Turn.Step = step
	log.addStep(step)
	emitBeginningOfStepEvent(g, step)
	if !ce.runPriority(g, agents, log) {
		return false
	}
	completeTurnBoundary(g)
	return true
}

// runPriority gives priority to the active player and runs the priority loop.
// It returns false if the game ended during the window. After every combat
// turn-based action (declaring attackers/blockers, dealing combat damage) it is
// the active player who receives priority (CR 508.2, CR 509.2, CR 510.3,
// CR 511.1).
func (ce combatEngine) runPriority(g *game.Game, agents [game.NumPlayers]PlayerAgent, log *TurnLog) bool {
	g.Turn.PriorityPlayer = g.Turn.ActivePlayer
	ce.e.runPriorityLoop(g, agents, log)
	return !g.IsGameOver()
}

// declareAttackers runs the declare-attackers turn-based action (CR 508.1: the
// active player declares attackers; this does not use the stack): it enumerates
// legal attacker choices, asks the active player to pick one, logs it, and
// applies it. Legality enforces CR 508.1a (chosen creatures are untapped and have
// haste or were controlled since the turn began) and the attack restrictions and
// requirements (CR 508.1b-d).
func (ce combatEngine) declareAttackers(g *game.Game, agents [game.NumPlayers]PlayerAgent, log *TurnLog) {
	playerID := g.Turn.ActivePlayer
	for {
		legal := ce.legalAttackers(g, playerID)
		if len(legal) == 0 {
			return
		}

		chosen := ce.e.chooseAction(g, agents, playerID, legal, legal[len(legal)-1], action.ActionDeclareAttackers)
		chosen = ce.completeDeclaration(g, playerID, chosen, agents, log)

		actionLog := combatActionLog(g, playerID, chosen)
		actionLog.DecisionMaker = g.DecisionMaker(playerID, game.DecisionRules)
		log.addAction(&actionLog)

		attackers, ok := chosen.DeclareAttackersPayload()
		if !ok {
			panic("invalid attacker declaration")
		}
		if !ce.applyAttackersWithChoices(g, playerID, attackers, agents, log) {
			// Only an opaque mana activation can lose the validated payment
			// witness. The shared procedure reversed it; declare again.
			continue
		}
		ce.e.notifyActionObservers(g, agents, playerID, chosen)
		return
	}
}

// declareBlockers runs the declare-blockers turn-based action for each defending
// player in turn order (CR 509.1: each defending player declares blockers; this
// does not use the stack). Legality enforces CR 509.1a (chosen blockers are
// untapped and assigned to an attacker that is attacking that player or a
// planeswalker/battle they control or protect) and the block restrictions and
// requirements (CR 509.1b-c). After all blockers are declared, attackers with no
// blockers become unblocked (CR 509.1h).
func (ce combatEngine) declareBlockers(g *game.Game, agents [game.NumPlayers]PlayerAgent, log *TurnLog) {
	for _, playerID := range defendingPlayersInOrder(g) {
		legal := ce.legalBlockers(g, playerID)
		if len(legal) == 0 {
			continue
		}

		chosen := ce.e.chooseAction(g, agents, playerID, legal, legal[len(legal)-1], action.ActionDeclareBlockers)
		chosen = ce.completeDeclaration(g, playerID, chosen, agents, log)

		actionLog := combatActionLog(g, playerID, chosen)
		actionLog.DecisionMaker = g.DecisionMaker(playerID, game.DecisionRules)
		log.addAction(&actionLog)

		blockers, ok := chosen.DeclareBlockersPayload()
		if !ok || !ce.applyBlockers(g, playerID, blockers) {
			panic("applyBlockers failed for validated action")
		}
		ce.e.notifyActionObservers(g, agents, playerID, chosen)
	}
	emitUnblockedAttackerEvents(g)
}

// attackerDefendingPlayer returns the defending player an attacker was declared
// against (AttackTarget.Player holds it even when a planeswalker or battle is the
// direct target). A blocked attacker is always a current declared attacker, so
// the lookup succeeds; it falls back to the active player only if no declaration
// matches.
func attackerDefendingPlayer(g *game.Game, attackerObjectID id.ID) game.PlayerID {
	if g.Combat != nil {
		for _, declaration := range g.Combat.Attackers {
			if declaration.Attacker == attackerObjectID {
				return declaration.Target.Player
			}
		}
	}
	return g.Turn.ActivePlayer
}

// emitUnblockedAttackerEvents fires EventAttackerBecameUnblocked once for each
// attacker that no creature blocked, after every defending player has finished
// declaring blockers (CR 509.1h). The events share a simultaneous batch so
// "whenever this creature attacks and isn't blocked" triggers all see a single
// declare-blockers boundary.
func emitUnblockedAttackerEvents(g *game.Game) {
	if g.Combat == nil || len(g.Combat.Attackers) == 0 {
		return
	}
	batchID := g.IDGen.Next()
	for _, declaration := range g.Combat.Attackers {
		if g.Combat.BlockedAttackers[declaration.Attacker] {
			continue
		}
		attacker, ok := permanentByObjectID(g, declaration.Attacker)
		if !ok {
			continue
		}
		emitEvent(g, game.Event{
			Kind:           game.EventAttackerBecameUnblocked,
			SourceID:       attacker.CardInstanceID,
			SourceObjectID: attacker.ObjectID,
			Controller:     effectiveController(g, attacker),
			Player:         declaration.Target.Player,
			PermanentID:    attacker.ObjectID,
			AttackTarget:   declaration.Target,
			SimultaneousID: batchID,
		})
	}
}

// legalAttackers returns bounded complete policy samples, not the legal envelope.
// The final sample is also the deterministic fallback.
func (ce combatEngine) legalAttackers(g *game.Game, playerID game.PlayerID) []action.Action {
	g.BeginStaticSourceFrame()
	defer g.EndStaticSourceFrame()
	if !canDeclareAttackers(g, playerID) {
		return nil
	}

	attackers := eligibleAttackers(g, playerID)
	targets := legalAttackTargets(g, playerID)
	actions := make([]action.Action, 0, len(targets)+1)
	eligibleByID := permanentMapByObjectID(attackers)
	if len(attackers) > 0 {
		for _, target := range targets {
			declarations := make([]game.AttackDeclaration, 0, len(attackers))
			for _, attacker := range attackers {
				single := []game.AttackDeclaration{{
					Attacker: attacker.ObjectID,
					Target:   target,
				}}
				if !canAttackTarget(g, attacker, target) {
					continue
				}
				if len(attackers) > 1 && ce.declareAttackersSatisfiesRequirements(g, playerID, single, eligibleByID) &&
					attackDeclarationsSatisfyAloneRestriction(g, single, eligibleByID) {
					act := actionBuild.declareAttackers(single)
					if !containsAction(actions, act) && ce.canPayAttackTax(g, playerID, single) {
						actions = append(actions, act)
					}
				}
				declarations = append(declarations, single[0])
			}
			if ce.declareAttackersSatisfiesRequirements(g, playerID, declarations, eligibleByID) &&
				attackDeclarationsSatisfyAloneRestriction(g, declarations, eligibleByID) {
				act := actionBuild.declareAttackers(declarations)
				if !containsAction(actions, act) && ce.canPayAttackTax(g, playerID, declarations) {
					actions = append(actions, act)
				}
			}
		}
	}
	if ce.declareAttackersSatisfiesRequirements(g, playerID, nil, eligibleByID) {
		actions = append(actions, actionBuild.declareAttackers(nil))
	} else if len(actions) == 0 {
		if declarations := preferredRequiredAttackDeclarations(g, playerID, attackers); len(declarations) > 0 &&
			attackDeclarationsSatisfyAloneRestriction(g, declarations, eligibleByID) {
			if ce.canPayAttackTax(g, playerID, declarations) {
				actions = append(actions, actionBuild.declareAttackers(declarations))
			}
		}
	}
	problem := newAttackDeclarationProblem(g, playerID)
	if preferred, found := problem.complete(nil, problem.maximum(), true); found {
		candidate := actionBuild.declareAttackers(preferred)
		if !containsAction(actions, candidate) {
			actions = append(actions, candidate)
		}
	}
	return actions
}

// legalBlockers returns bounded complete policy samples, not the legal envelope.
// The final sample is also the deterministic fallback.
func (combatEngine) legalBlockers(g *game.Game, playerID game.PlayerID) []action.Action {
	g.BeginStaticSourceFrame()
	defer g.EndStaticSourceFrame()
	if !canDeclareBlockers(g, playerID) {
		return nil
	}

	attackers := attacksAgainstPlayer(g, playerID)
	blockers := eligibleBlockers(g, playerID)
	problem := newBlockDeclarationProblem(g, playerID)
	maximum, preferred := problem.maximum()
	required := mustBlockRequirements(g, attackers)
	actions := make([]action.Action, 0, len(attackers)*len(blockers)+1)
	for _, attacker := range attackers {
		var allBlockers []game.BlockDeclaration
		attackingPermanent, ok := permanentByObjectID(g, attacker.Attacker)
		if !ok {
			continue
		}
		for _, blocker := range blockers {
			if !canBlockAttacker(g, blocker, attackingPermanent) {
				continue
			}
			block := game.BlockDeclaration{
				Blocker:  blocker.ObjectID,
				Blocking: attacker.Attacker,
			}
			allBlockers = append(allBlockers, block)
			if !attackerRequiresMultipleBlockers(g, attackingPermanent) {
				declaration := []game.BlockDeclaration{block}
				if problem.score(declaration) == maximum && problem.restricted(declaration) {
					actions = append(actions, actionBuild.declareBlockers(declaration))
				}
			}
		}
		if len(allBlockers) > 1 && !ruleEffectLimitsBlockersToOne(g, attackingPermanent) {
			if problem.score(allBlockers) == maximum && problem.restricted(allBlockers) {
				actions = append(actions, actionBuild.declareBlockers(allBlockers))
			}
		}
	}
	actions = append(actions, multiAttackerBlockActions(g, attackers, blockers, problem, maximum)...)
	requiredDeclarations := [][]game.BlockDeclaration{preferred}
	if problem.unit && unitMustBlockRequirements(required) {
		requiredDeclarations = maximumUnitMustBlockDeclarations(g, required, blockers, maximum)
	}
	for _, declaration := range requiredDeclarations {
		if len(declaration) > 1 && problem.score(declaration) == maximum && problem.restricted(declaration) {
			actions = append(actions, actionBuild.declareBlockers(declaration))
		}
	}
	if maximum == 0 {
		actions = append(actions, actionBuild.declareBlockers(nil))
	}
	actions = append(actions, actionBuild.declareBlockers(preferred))
	var valid []action.Action
	for _, candidate := range actions {
		declaration, present := candidate.DeclareBlockersPayload()
		if present && (combatEngine{}).blockersLegal(g, playerID, declaration) && !containsAction(valid, candidate) {
			valid = append(valid, candidate)
		}
	}
	return valid
}

// multiAttackerBlockActions enumerates declare-blockers actions in which a single
// creature with extra or unbounded capacity blocks a subset of the attackers it
// can legally block. Sampling is bounded independently of exact legality and
// staged choices. Menace attackers are excluded because a lone blocker can't
// satisfy them, and every declaration is validated against the same must-block,
// lure, and alone restrictions as the single-attacker declarations.
func multiAttackerBlockActions(g *game.Game, attackers []game.AttackDeclaration, blockers []*game.Permanent, problem *blockDeclarationProblem, maximum int) []action.Action {
	var actions []action.Action
	const sampledSubsetBudget = 64
	examined := 0
	for _, blocker := range blockers {
		limit := blockerBlockCapacity(g, blocker, len(attackers))
		if limit < 2 {
			continue
		}
		var blockable []game.AttackDeclaration
		for _, attacker := range attackers {
			attackingPermanent, ok := permanentByObjectID(g, attacker.Attacker)
			if !ok || attackerRequiresMultipleBlockers(g, attackingPermanent) {
				continue
			}
			if canBlockAttacker(g, blocker, attackingPermanent) {
				blockable = append(blockable, attacker)
			}
		}
		if len(blockable) < 2 {
			continue
		}
		for subset := range attackerSubsets(blockable, 2, min(limit, len(blockable))) {
			if examined == sampledSubsetBudget {
				return actions
			}
			examined++
			declaration := make([]game.BlockDeclaration, 0, len(subset))
			for _, attacker := range subset {
				declaration = append(declaration, game.BlockDeclaration{
					Blocker:  blocker.ObjectID,
					Blocking: attacker.Attacker,
				})
			}
			if problem.score(declaration) == maximum && problem.restricted(declaration) {
				actions = append(actions, actionBuild.declareBlockers(declaration))
			}
		}
	}
	return actions
}

// attackerSubsets returns every subset of items whose size is between minSize and
// maxSize inclusive, preserving the input (attacker declaration) order within each
// subset so the generated block declarations are deterministic.
func attackerSubsets(items []game.AttackDeclaration, minSize, maxSize int) iter.Seq[[]game.AttackDeclaration] {
	return func(yield func([]game.AttackDeclaration) bool) {
		var build func(int, []game.AttackDeclaration) bool
		build = func(start int, current []game.AttackDeclaration) bool {
			if len(current) >= minSize && !yield(append([]game.AttackDeclaration(nil), current...)) {
				return false
			}
			if len(current) == maxSize {
				return true
			}
			for index := start; index < len(items); index++ {
				if !build(index+1, append(current, items[index])) {
					return false
				}
			}
			return true
		}
		build(0, nil)
	}
}

// trueLureAttackers returns the set of attacker object IDs whose true-lure
// requirement is active and satisfiable (every creature able to block them must
// do so, CR 509.1c). A lure whose block-count constraints make the
// every-able-blocker requirement impossible — a menaced lure with fewer than two
// legal blockers, or a lure that can be blocked by at most one creature while
// more than one is able — is excluded so it fails open as an ordinary attacker
// rather than forcing blocks or invalidating other attackers' legal blocks.
func trueLureAttackers(g *game.Game, attackers []game.AttackDeclaration, blockers []*game.Permanent) map[id.ID]bool {
	var lures map[id.ID]bool
	for _, attack := range attackers {
		attacker, ok := permanentByObjectID(g, attack.Attacker)
		if !ok || !ruleEffectRequiresBeingBlockedByAllAble(g, attacker) {
			continue
		}
		if !lureRequirementSatisfiable(g, attacker, blockers) {
			continue
		}
		if lures == nil {
			lures = make(map[id.ID]bool)
		}
		lures[attack.Attacker] = true
	}
	return lures
}

// lureRequirementSatisfiable reports whether every creature able to block the
// lure attacker can legally do so simultaneously, given the attacker's
// block-count constraints. It mirrors satisfiableMustBlockAttackers' menace
// guard and additionally rejects the limit-to-one conflict.
func lureRequirementSatisfiable(g *game.Game, attacker *game.Permanent, blockers []*game.Permanent) bool {
	legalBlockerCount := 0
	for _, blocker := range blockers {
		if canBlockAttacker(g, blocker, attacker) {
			legalBlockerCount++
		}
	}
	if legalBlockerCount == 0 {
		return false
	}
	if attackerRequiresMultipleBlockers(g, attacker) && legalBlockerCount < 2 {
		return false
	}
	if ruleEffectLimitsBlockersToOne(g, attacker) && legalBlockerCount > 1 {
		return false
	}
	return true
}

// lureForcesAnyBlocker reports whether at least one eligible blocker is able to
// block a true-lure attacker, so the defending player can't decline to block.
func lureForcesAnyBlocker(g *game.Game, lures map[id.ID]bool, blockers []*game.Permanent) bool {
	if len(lures) == 0 {
		return false
	}
	for _, blocker := range blockers {
		if blockerCanBlockAnyLure(g, lures, blocker) {
			return true
		}
	}
	return false
}

// blockerCanBlockAnyLure reports whether blocker is able to block any of the
// true-lure attackers.
func blockerCanBlockAnyLure(g *game.Game, lures map[id.ID]bool, blocker *game.Permanent) bool {
	for lureID := range lures {
		lure, ok := permanentByObjectID(g, lureID)
		if ok && canBlockAttacker(g, blocker, lure) {
			return true
		}
	}
	return false
}

// blockDeclarationsSatisfyLures reports whether the block declarations honor every
// true-lure requirement: each eligible blocker able to block a lure attacker is
// declared blocking one of the lure attackers it can block (CR 509.1c).
func blockDeclarationsSatisfyLures(g *game.Game, lures map[id.ID]bool, blockers []*game.Permanent, declarations []game.BlockDeclaration) bool {
	if len(lures) == 0 {
		return true
	}
	declaredBlocking := make(map[id.ID]id.ID, len(declarations))
	for _, declaration := range declarations {
		declaredBlocking[declaration.Blocker] = declaration.Blocking
	}
	for _, blocker := range blockers {
		if !blockerCanBlockAnyLure(g, lures, blocker) {
			continue
		}
		blocking, ok := declaredBlocking[blocker.ObjectID]
		if !ok || !lures[blocking] {
			return false
		}
	}
	return true
}

// mustBlockRequirements returns each attacker's minimum legal blocker count for
// satisfying its "must be blocked if able" requirement. An internally
// contradictory requirement (menace plus at-most-one) is omitted because no
// legal declaration can satisfy it.
func mustBlockRequirements(g *game.Game, attackers []game.AttackDeclaration) map[id.ID]int {
	required := make(map[id.ID]int)
	for _, attack := range attackers {
		attacker, ok := permanentByObjectID(g, attack.Attacker)
		if !ok || !ruleEffectRequiresBeingBlocked(g, attacker) {
			continue
		}
		minimum := 1
		if attackerRequiresMultipleBlockers(g, attacker) {
			minimum = 2
		}
		if minimum > 1 && ruleEffectLimitsBlockersToOne(g, attacker) {
			continue
		}
		required[attack.Attacker] = minimum
	}
	return required
}

// blockDeclarationsSatisfyMustBlockRequirements enforces CR 509.1c by requiring
// a declaration to satisfy the maximum number of simultaneously satisfiable
// must-block requirements.
func blockDeclarationsSatisfyMustBlockRequirements(required map[id.ID]int, maximum int, declarations []game.BlockDeclaration) bool {
	if len(required) == 0 {
		return true
	}
	counts := make(map[id.ID]int)
	for _, declaration := range declarations {
		counts[declaration.Blocking]++
	}
	satisfied := 0
	for attackerID, minimum := range required {
		if counts[attackerID] >= minimum {
			satisfied++
		}
	}
	return satisfied == maximum
}

// attackersLegal is a pure validator for a complete declaration.
func (ce combatEngine) attackersLegal(g *game.Game, playerID game.PlayerID, declare action.DeclareAttackersAction) bool {
	g.BeginStaticSourceFrame()
	defer g.EndStaticSourceFrame()
	if declare.Staged || !canDeclareAttackers(g, playerID) {
		return false
	}

	eligibleByID := make(map[id.ID]*game.Permanent)
	for _, attacker := range eligibleAttackers(g, playerID) {
		eligibleByID[attacker.ObjectID] = attacker
	}

	seen := make(map[id.ID]bool)
	for _, declaration := range declare.Attackers {
		if seen[declaration.Attacker] {
			return false
		}
		seen[declaration.Attacker] = true

		if eligibleByID[declaration.Attacker] == nil {
			return false
		}
		if !isLegalAttackTarget(g, playerID, declaration.Target) {
			return false
		}
		if !canAttackTarget(g, eligibleByID[declaration.Attacker], declaration.Target) {
			return false
		}
	}
	if !ce.declareAttackersSatisfiesRequirements(g, playerID, declare.Attackers, eligibleByID) {
		return false
	}
	if !attackDeclarationsSatisfyAloneRestriction(g, declare.Attackers, eligibleByID) {
		return false
	}
	if !attackingBandsLegal(g, declare.Attackers, declare.Bands, eligibleByID) {
		return false
	}
	return ce.canPayAttackTax(g, playerID, declare.Attackers)
}

// applyAttackersWithChoices applies a declaration and then offers the
// attackers' optional costs to attack (CR 508.1g, 508.1j) to the attacking
// player: exert-as-it-attacks, then enlist. Without agents both are declined.
func (ce combatEngine) applyAttackersWithChoices(g *game.Game, playerID game.PlayerID, declare action.DeclareAttackersAction, agents [game.NumPlayers]PlayerAgent, log *TurnLog) bool {
	simultaneousID, ok := ce.applyAttackersWithPayment(g, playerID, declare, agents, log)
	if !ok {
		return false
	}
	ce.chooseAttackExertions(g, playerID, g.Combat.Attackers, simultaneousID, agents, log)
	ce.payEnlistCosts(g, playerID, g.Combat.Attackers, agents, log)
	return true
}

// applyAttackers validates, pays attack taxes, taps and emits declaration events.
func (ce combatEngine) applyAttackers(g *game.Game, playerID game.PlayerID, declare action.DeclareAttackersAction) bool {
	_, ok := ce.applyAttackersWithPayment(g, playerID, declare, [game.NumPlayers]PlayerAgent{}, nil)
	return ok
}

// applyAttackersWithPayment returns the SimultaneousID shared by the
// declaration's attack events, which the attackers' exert events join. It is
// allocated when several creatures attack or any of them may be exerted as it
// attacks; otherwise it is 0.
func (ce combatEngine) applyAttackersWithPayment(g *game.Game, playerID game.PlayerID, declare action.DeclareAttackersAction, agents [game.NumPlayers]PlayerAgent, log *TurnLog) (id.ID, bool) {
	if !ce.attackersLegal(g, playerID, declare) {
		return 0, false
	}
	// Tap before locking and paying sacrifice and Phyrexian taxes (CR 508.1f–j).
	// A chosen attacker can itself be a payment object. Keep the legacy
	// generic-only route's timing unchanged.
	earlyTaps := earlyAttackTaxTaps(g, declare.Attackers)
	before := g.Events
	for _, attacker := range earlyTaps {
		setPermanentTapped(g, attacker, true)
	}
	afterTaps := len(g.Events)
	if tax, ok := attackTaxCostFromState(g, declare.Attackers); ok {
		if !ce.payAttackTax(g, playerID, declare.Attackers, tax, earlyTaps != nil, agents, log) {
			reverseAttackTaxTaps(g, earlyTaps, before, afterTaps)
			return 0, false
		}
	}

	var attackers []game.AttackDeclaration
	eligibleByID := make(map[id.ID]*game.Permanent, len(declare.Attackers))
	g.Combat.Bands = game.CloneAttackingBands(declare.Bands)
	for _, declaration := range declare.Attackers {
		// CR 508.1k: a chosen creature can itself be sacrificed to pay a
		// cost to attack. Only battlefield objects still under the active
		// player's control become attackers.
		attacker, ok := permanentByObjectID(g, declaration.Attacker)
		if !ok || !activeBattlefieldPermanent(attacker) || effectiveController(g, attacker) != playerID ||
			!permanentHasType(g, attacker, types.Creature) {
			removeFromAttackingBands(g.Combat, declaration.Attacker)
			continue
		}
		attackers = append(attackers, declaration)
		eligibleByID[declaration.Attacker] = attacker
	}
	g.Combat.Attackers = attackers
	g.Combat.AttackDeclarationComplete = true
	if len(attackers) > 0 {
		// CR 508.8: record that creatures attacked so the declare blockers and
		// combat damage steps run even if those attackers later leave combat.
		g.Combat.AttackersDeclared = true
	}
	if g.Combat.PlayersAttacked == nil {
		g.Combat.PlayersAttacked = make(map[game.PlayerID]bool)
	}
	for _, declaration := range attackers {
		g.Combat.PlayersAttacked[declaration.Target.Player] = true
		if declaration.Target.IsPlayerAttack() {
			g.Combat.DeclaredPlayerAttacks[playerID][declaration.Target.Player] = true
		}
		recordAttackCombatants(g, declaration)
	}
	simultaneousID := id.ID(0)
	if len(attackers) > 1 || attackDeclarationMayExert(g, attackers, eligibleByID) {
		simultaneousID = g.IDGen.Next()
	}
	for _, declaration := range attackers {
		attacker := eligibleByID[declaration.Attacker]
		if earlyTaps == nil && !hasKeyword(g, attacker, game.Vigilance) {
			setPermanentTapped(g, attacker, true)
		}

		emitEvent(g, game.Event{
			Kind:               game.EventAttackerDeclared,
			SourceID:           attacker.CardInstanceID,
			SourceObjectID:     attacker.ObjectID,
			Controller:         effectiveController(g, attacker),
			Player:             declaration.Target.Player,
			PermanentID:        attacker.ObjectID,
			SubjectGoaded:      isGoadedNow(g, attacker),
			SubjectGoadedKnown: true,
			AttackTarget:       declaration.Target,
			SimultaneousID:     simultaneousID,
		})
	}
	return simultaneousID, true
}

// blockersLegal is a pure validator for a complete declaration.
func (combatEngine) blockersLegal(g *game.Game, playerID game.PlayerID, declare action.DeclareBlockersAction) bool {
	g.BeginStaticSourceFrame()
	defer g.EndStaticSourceFrame()
	if declare.Staged || !canDeclareBlockers(g, playerID) {
		return false
	}

	eligibleByID := make(map[id.ID]*game.Permanent)
	for _, blocker := range eligibleBlockers(g, playerID) {
		eligibleByID[blocker.ObjectID] = blocker
	}
	attackersByID := make(map[id.ID]bool)
	for _, attack := range attacksAgainstPlayer(g, playerID) {
		attackersByID[attack.Attacker] = true
	}
	alreadyBlocking := make(map[id.ID]int)
	blockerCounts := make(map[id.ID]int)
	for _, block := range g.Combat.Blockers {
		alreadyBlocking[block.Blocker]++
		blockerCounts[block.Blocking]++
	}

	seenBlockers := make(map[id.ID]int)
	seenPairs := make(map[[2]id.ID]bool)
	for _, block := range g.Combat.Blockers {
		seenPairs[[2]id.ID{block.Blocker, block.Blocking}] = true
	}
	for _, block := range declare.Blockers {
		pair := [2]id.ID{block.Blocker, block.Blocking}
		if seenPairs[pair] {
			return false
		}
		// Declaring a blocker against a second member of a band it already
		// blocks is redundant: blocking one member blocks the band (CR 702.22h).
		for _, member := range attackingBandMembers(g.Combat, block.Blocking) {
			if seenPairs[[2]id.ID{block.Blocker, member}] {
				return false
			}
		}
		seenPairs[pair] = true
		seenBlockers[block.Blocker]++
		if eligibleByID[block.Blocker] == nil {
			return false
		}
		requested := seenBlockers[block.Blocker] + alreadyBlocking[block.Blocker]
		if blockerBlockCapacity(g, eligibleByID[block.Blocker], requested) < requested {
			return false
		}
		if !attackersByID[block.Blocking] {
			return false
		}
		attacker, ok := permanentByObjectID(g, block.Blocking)
		if !ok || !canBlockAttacker(g, eligibleByID[block.Blocker], attacker) {
			return false
		}
		blockerCounts[block.Blocking]++
	}
	for attackerID, count := range blockerCounts {
		attacker, ok := permanentByObjectID(g, attackerID)
		if !ok || count == 0 {
			continue
		}
		if count < 2 && attackerRequiresMultipleBlockers(g, attacker) {
			return false
		}
		if count > 1 && ruleEffectLimitsBlockersToOne(g, attacker) {
			return false
		}
	}
	allBlockers := append([]game.BlockDeclaration(nil), g.Combat.Blockers...)
	allBlockers = append(allBlockers, declare.Blockers...)
	if !blockDeclarationsSatisfyAloneRestriction(g, allBlockers) {
		return false
	}
	if !blockRequirementsSatisfied(g, playerID, allBlockers) {
		return false
	}
	return true
}

func (ce combatEngine) applyBlockers(g *game.Game, playerID game.PlayerID, declare action.DeclareBlockersAction) bool {
	if !ce.blockersLegal(g, playerID, declare) {
		return false
	}
	eligibleByID := permanentMapByObjectID(eligibleBlockers(g, playerID))
	g.Combat.BlockDeclarationsComplete[playerID] = true
	if len(declare.Blockers) > 0 && g.Combat.BlockedAttackers == nil {
		g.Combat.BlockedAttackers = make(map[id.ID]bool)
	}
	if len(declare.Blockers) > 0 && g.Combat.BlockerOrder == nil {
		g.Combat.BlockerOrder = make(map[id.ID][]id.ID)
	}
	if len(declare.Blockers) > 0 && g.Combat.BlockDeclarationBatchID == 0 {
		g.Combat.BlockDeclarationBatchID = g.IDGen.Next()
	}
	// A blocker declared against one member of a band also blocks every other
	// member of that band (CR 702.22h). Every block is recorded before any
	// block event, since all blocks are declared simultaneously (CR 509.1h-i).
	var blocks []game.BlockDeclaration
	for _, declared := range declare.Blockers {
		for _, member := range attackingBandMembers(g.Combat, declared.Blocking) {
			block := game.BlockDeclaration{Blocker: declared.Blocker, Blocking: member}
			if member != declared.Blocking && (slices.Contains(g.Combat.Blockers, block) || slices.Contains(blocks, block)) {
				continue
			}
			blocks = append(blocks, block)
		}
	}
	blocking := make(map[id.ID]bool, len(g.Combat.Blockers)+len(blocks))
	for _, block := range g.Combat.Blockers {
		blocking[block.Blocker] = true
	}
	g.Combat.Blockers = append(g.Combat.Blockers, blocks...)
	for _, block := range blocks {
		recordCombatantController(g, block.Blocker)
	}
	newlyBlocked := make([]bool, len(blocks))
	newlyBlocking := make([]bool, len(blocks))
	for i, block := range blocks {
		newlyBlocked[i] = !g.Combat.BlockedAttackers[block.Blocking]
		newlyBlocking[i] = !blocking[block.Blocker]
		blocking[block.Blocker] = true
		g.Combat.BlockedAttackers[block.Blocking] = true
		g.Combat.BlockerOrder[block.Blocking] = append(g.Combat.BlockerOrder[block.Blocking], block.Blocker)
	}
	for i, block := range blocks {
		emitBlockEvents(g, block, eligibleByID[block.Blocker], newlyBlocked[i], newlyBlocking[i], g.Combat.BlockDeclarationBatchID)
	}
	return true
}

// emitBlockEvents emits one block's events in the batch simultaneousID: the
// attacker becoming blocked by this blocker, marked when the attacker was
// already blocked, then the blocker blocking it, marked when this is the
// blocker's first block (CR 509.3). A nil blocker emits only the attacker's
// event, for a creature put onto the battlefield blocking (CR 509.4).
func emitBlockEvents(g *game.Game, block game.BlockDeclaration, blocker *game.Permanent, attackerBecameBlocked, blockerBecameBlocking bool, simultaneousID id.ID) {
	if attacker, ok := permanentByObjectID(g, block.Blocking); ok {
		attackTarget, _ := attackTargetForAttacker(g, attacker.ObjectID)
		emitEvent(g, game.Event{
			Kind:                   game.EventAttackerBecameBlocked,
			SourceID:               attacker.CardInstanceID,
			SourceObjectID:         attacker.ObjectID,
			Controller:             effectiveController(g, attacker),
			Player:                 attackerDefendingPlayer(g, attacker.ObjectID),
			PermanentID:            attacker.ObjectID,
			RelatedPermanentID:     block.Blocker,
			AttackTarget:           attackTarget,
			SimultaneousID:         simultaneousID,
			AttackerAlreadyBlocked: !attackerBecameBlocked,
		})
	}
	if blocker == nil {
		return
	}
	emitEvent(g, game.Event{
		Kind:                  game.EventBlockerDeclared,
		SourceID:              blocker.CardInstanceID,
		SourceObjectID:        blocker.ObjectID,
		Controller:            effectiveController(g, blocker),
		PermanentID:           blocker.ObjectID,
		SubjectGoaded:         isGoadedNow(g, blocker),
		SubjectGoadedKnown:    true,
		RelatedPermanentID:    block.Blocking,
		BlockedAttackerID:     block.Blocking,
		SimultaneousID:        simultaneousID,
		BlockerBecameBlocking: blockerBecameBlocking,
	})
}

// resolveDamagePass assigns and marks combat damage for all attackers in the
// given damage pass without player agents, so every damage-assignment decision
// takes its deterministic default.
func (ce combatEngine) resolveDamagePass(g *game.Game, pass combatDamagePass, log *TurnLog) {
	ce.resolveDamagePassWithAgents(g, pass, [game.NumPlayers]PlayerAgent{}, log)
}

// resolveDamagePassWithAgents assigns and marks combat damage for all attackers
// in the given damage pass (first-strike or normal), implementing the combat
// damage step (CR 510). Combat damage is assigned per CR 510.1 (unblocked
// creatures to the player/planeswalker/battle they attack, blocked creatures to
// their blockers), attacking creatures' assignments before blocking creatures',
// and then all of it is dealt simultaneously (CR 510.2). A division a player
// chooses (CR 702.22j-k) is asked of that player's agent.
func (ce combatEngine) resolveDamagePassWithAgents(g *game.Game, pass combatDamagePass, agents [game.NumPlayers]PlayerAgent, log *TurnLog) {
	if g.Combat == nil {
		return
	}
	if pass == firstStrikeCombatDamage {
		captureFirstStrikeEligibility(g)
	}
	chooser := combatDamageChooser{engine: ce.e, agents: agents, log: log}
	type attackerDamage struct {
		attacker *game.Permanent
		blockers []*game.Permanent
		blocked  bool
		events   []damageEvent
	}
	var attackerDamages []attackerDamage
	// CR 702.19b: a trampler's lethal damage counts the damage all other
	// creatures assign in this step, so the blocked tramplers assign after
	// every other attacker, jointly (see trampleStep). Whether each assigns as
	// though it weren't blocked is decided first, since only the others assign
	// damage to their blockers.
	type tramplerDamage struct {
		index       int
		target      game.AttackTarget
		deals       bool
		asUnblocked bool
	}
	var tramplers []tramplerDamage
	step := newTrampleStep()
	blockerMap := blockersByAttacker(g)
	for _, declaration := range g.Combat.Attackers {
		attacker, ok := permanentByObjectID(g, declaration.Attacker)
		if !ok || attacker.PhasedOut {
			continue
		}
		blockers := blockerMap[declaration.Attacker]
		if attackerWasBlocked(g, declaration.Attacker) {
			damage := attackerDamage{attacker: attacker, blockers: blockers, blocked: true}
			if hasKeyword(g, attacker, game.Trample) {
				tramplers = append(tramplers, tramplerDamage{index: len(attackerDamages), target: declaration.Target})
			} else {
				damage.events = blockedAttackerCombatDamageEvents(g, chooser, attacker, blockers, declaration.Target, pass)
				step.record(g, attacker, damage.events)
			}
			attackerDamages = append(attackerDamages, damage)
			continue
		}
		if !attackTargetReceivesCombatDamage(g, effectiveController(g, attacker), declaration.Target) {
			continue
		}
		if dealsCombatDamageInPass(g, attacker, pass) {
			if event, ok := attackTargetCombatDamageEvent(g, attacker, declaration.Target, combatDamageAssignedBy(g, attacker)); ok {
				attackerDamages = append(attackerDamages, attackerDamage{attacker: attacker, events: []damageEvent{event}})
			}
		}
	}
	for i := range tramplers {
		trampler := &tramplers[i]
		damage := attackerDamages[trampler.index]
		trampler.deals = dealsCombatDamageInPass(g, damage.attacker, pass)
		if !trampler.deals {
			continue
		}
		trampler.asUnblocked = blockedAttackerAssignsAsThoughUnblocked(g, chooser, damage.attacker, damage.blockers)
		if !trampler.asUnblocked {
			step.addPending(g, damage.attacker, damage.blockers)
		}
	}
	for _, trampler := range tramplers {
		if trampler.deals {
			damage := &attackerDamages[trampler.index]
			damage.events = blockedAttackerAssignedDamageEvents(g, chooser, damage.attacker, damage.blockers, trampler.target, trampler.asUnblocked, step)
		}
	}
	blockerDamage := blockerCombatDamageAssignments(g, chooser, blockerMap, pass)
	var assignments []damageEvent
	for _, damage := range attackerDamages {
		assignments = append(assignments, damage.events...)
		if damage.blocked {
			assignments = append(assignments, blockerCombatDamageEvents(g, damage.attacker, damage.blockers, blockerDamageForAttacker(blockerDamage, damage.attacker.ObjectID))...)
		}
	}
	if len(assignments) > 0 {
		resolveDamageBatch(g, assignments, g.IDGen.Next(), true, log)
	}
}

// canPayAttackTax reports whether playerID can currently pay the attack tax
// for the given attack declarations.
func (ce combatEngine) canPayAttackTax(g *game.Game, playerID game.PlayerID, declarations []game.AttackDeclaration) bool {
	g = attackTaxPreview(g, declarations)
	tax, ok := attackTaxCostFromState(g, declarations)
	if !ok {
		return true
	}
	return paymentOrch.canPayGenericCost(g, tax.request(playerID, declarations))
}

// payAttackTax pays the attack tax for the given attack declarations.
func (ce combatEngine) payAttackTax(g *game.Game, playerID game.PlayerID, declarations []game.AttackDeclaration, tax attackTax, afterDeclarationTaps bool, agents [game.NumPlayers]PlayerAgent, log *TurnLog) bool {
	present := func(g *game.Game) bool {
		// After declaration taps, a Phyrexian tax's mana abilities may
		// consume a chosen creature. CR 508.1k checks who is still around
		// after paying; losing a creature doesn't undo the declaration.
		if len(tax.phyrexian) > 0 {
			return true
		}
		for _, declaration := range declarations {
			attacker, ok := permanentByObjectID(g, declaration.Attacker)
			if !ok || attacker.Tapped && !afterDeclarationTaps || attacker.PhasedOut || effectiveController(g, attacker) != playerID {
				return false
			}
		}
		return true
	}
	return ce.e.costedAction(g, playerID, costedAction{cost: genericRequestCost(tax.request(playerID, declarations), present)}, agents, log) == actionApplied
}

// Nil means the legacy generic-only route; a non-nil empty slice means all chosen
// creatures already skipped tapping under vigilance.
func earlyAttackTaxTaps(g *game.Game, declarations []game.AttackDeclaration) []*game.Permanent {
	if len(declarations) == 0 || !slices.ContainsFunc(activeRuleEffects(g), func(effect game.RuleEffect) bool {
		if effect.Kind != game.RuleEffectAttackTaxPerCreature {
			return false
		}
		return effect.AttackTaxSacrificeType != "" ||
			effect.AttackTaxPhyrexianColor != "" && slices.ContainsFunc(declarations, func(declaration game.AttackDeclaration) bool {
				return ruleEffectPerCreatureAttackTaxApplies(g, &effect, declaration)
			})
	}) {
		return nil
	}
	taps := make([]*game.Permanent, 0, len(declarations))
	for _, declaration := range declarations {
		if attacker, ok := permanentByObjectID(g, declaration.Attacker); ok && !attacker.Tapped && !hasKeyword(g, attacker, game.Vigilance) {
			taps = append(taps, attacker)
		}
	}
	return taps
}

// attackTaxPreview makes affordability pure while letting the planner see
// the state after the turn-based taps of CR 508.1f.
func attackTaxPreview(g *game.Game, declarations []game.AttackDeclaration) *game.Game {
	taps := earlyAttackTaxTaps(g, declarations)
	if len(taps) == 0 {
		return g
	}
	projection := game.ResourceProjection{Permanents: make(map[id.ID]game.PermanentResources, len(taps))}
	for _, attacker := range taps {
		projection.Permanents[attacker.ObjectID] = game.PermanentResources{Tapped: true, Counters: attacker.Counters.All()}
	}
	return g.ResourceView(projection)
}

// On a failed declaration, costedAction has already handled any mana
// activations. Undo only the turn-based taps (CR 734.1), leaving any retained
// legal mana actions and their events alone.
func reverseAttackTaxTaps(g *game.Game, taps []*game.Permanent, before []game.Event, afterTaps int) {
	if len(taps) == 0 {
		return
	}
	for _, attacker := range taps {
		if current, ok := permanentByObjectID(g, attacker.ObjectID); ok {
			current.Tapped = false
		}
	}
	start := len(before)
	g.Events = slices.Delete(g.Events, start, afterTaps)
	if len(g.Events) == 0 && before == nil {
		g.Events = nil
	}
	g.TriggerEventCursor -= max(0, min(g.TriggerEventCursor, afterTaps)-start)
	g.CommanderEventCursor -= max(0, min(g.CommanderEventCursor, afterTaps)-start)
}

type attackTax struct {
	generic    int
	phyrexian  cost.Mana
	sacrifices []cost.Additional
}

func (t attackTax) request(player game.PlayerID, declarations []game.AttackDeclaration) payment.GenericRequest {
	request := payment.GenericRequest{PlayerID: player, AdditionalCosts: t.sacrifices}
	if len(t.phyrexian) == 0 {
		request.Exclude = attackingPermanentExclusions(declarations)
	}
	manaCost := slices.Clone(t.phyrexian)
	if t.generic > 0 {
		manaCost = append(manaCost, cost.O(t.generic))
	}
	if len(manaCost) > 0 {
		request.Cost = &manaCost
	}
	return request
}

// attackTaxCost computes the total attack-tax cost for the given declarations.
// The payment planner receives all costs in one request (CR 508.1h–j).
func (combatEngine) attackTaxCost(g *game.Game, declarations []game.AttackDeclaration) (attackTax, bool) {
	return attackTaxCostFromState(attackTaxPreview(g, declarations), declarations)
}

func attackTaxCostFromState(g *game.Game, declarations []game.AttackDeclaration) (attackTax, bool) {
	var tax attackTax
	if len(declarations) == 0 {
		return tax, false
	}
	g.BeginStaticSourceFrame()
	defer g.EndStaticSourceFrame()
	effects := activeRuleEffects(g)
	for i := range effects {
		effect := &effects[i]
		if effect.Kind != game.RuleEffectAttackTaxPerCreature && effect.Kind != game.RuleEffectAttackTax {
			continue
		}
		matching := 0
		for _, declaration := range declarations {
			if ruleEffectAttackTaxApplies(effect, declaration) {
				tax.generic += effect.AttackTaxGeneric
			}
			if ruleEffectPerCreatureAttackTaxApplies(g, effect, declaration) {
				matching++
			}
		}
		if matching == 0 {
			continue
		}
		switch {
		case effect.AttackTaxSacrificeType != "":
			tax.sacrifices = append(tax.sacrifices, cost.Additional{
				Kind: cost.AdditionalSacrifice, Amount: matching,
				MatchPermanentType: true, PermanentType: effect.AttackTaxSacrificeType,
			})
		case effect.AttackTaxPhyrexianColor != "":
			for range matching {
				tax.phyrexian = append(tax.phyrexian, cost.PhyrexianMana(effect.AttackTaxPhyrexianColor))
			}
		default:
			tax.generic += matching * perCreatureAttackTaxAmount(g, effect)
		}
	}
	return tax, tax.generic > 0 || len(tax.phyrexian) != 0 || len(tax.sacrifices) != 0
}

func ruleEffectAttackTaxApplies(effect *game.RuleEffect, declaration game.AttackDeclaration) bool {
	return effect != nil &&
		effect.Kind == game.RuleEffectAttackTax &&
		effect.AttackTaxGeneric > 0 &&
		declaration.Target.IsPlayerAttack() &&
		playerRelationMatches(effect.Controller, declaration.Target.Player, effect.AffectedPlayer)
}

// ruleEffectPerCreatureAttackTaxApplies reports whether a per-creature attack
// tax charges the given attacker, by defender scope and live characteristics.
func ruleEffectPerCreatureAttackTaxApplies(g *game.Game, effect *game.RuleEffect, declaration game.AttackDeclaration) bool {
	if effect == nil || effect.Kind != game.RuleEffectAttackTaxPerCreature || declaration.Target.NoTarget {
		return false
	}
	if !playerRelationMatches(effect.Controller, declaration.Target.Player, effect.AffectedPlayer) {
		return false
	}
	if effect.AffectedPlayer != game.PlayerAny &&
		!declaration.Target.IsPlayerAttack() &&
		(!effect.AttackTaxIncludesPlaneswalkers || declaration.Target.BattleID != 0) {
		return false
	}
	if effect.AffectedSelection.Empty() {
		return true
	}
	attacker, ok := permanentByObjectID(g, declaration.Attacker)
	return ok && ruleEffectAffectedSelectionMatches(g, effect, attacker)
}

// perCreatureAttackTaxAmount evaluates the per-attacker generic mana a
// per-creature attack tax charges, from its single configured amount source: a
// CardSelection permanent count ("for each of those creatures, where X is the
// number of enchantments you control", Sphere of Safety), a board-derived
// aggregate ("where X is the number of basic land types among lands you
// control", Collective Restraint), or a fixed generic value ("pays {1} for each
// of those creatures", Baird, Archon of Absolution).
func perCreatureAttackTaxAmount(g *game.Game, effect *game.RuleEffect) int {
	if !effect.CardSelection.Empty() {
		return countPermanentsMatchingGroup(g, nil, effect.Controller, game.BattlefieldGroup(effect.CardSelection))
	}
	if effect.AttackTaxScaledAmount != game.AggregateNone {
		value, ok := aggregateValue(g, conditionContext{controller: effect.Controller}, effect.AttackTaxScaledAmount)
		if !ok {
			return 0
		}
		return value
	}
	return effect.AttackTaxGeneric
}

// attackingPermanentExclusions returns a set of permanent object IDs that are
// excluded from mana-payment plans because they are declared attackers.
func attackingPermanentExclusions(declarations []game.AttackDeclaration) map[id.ID]bool {
	excluded := make(map[id.ID]bool, len(declarations))
	for _, declaration := range declarations {
		excluded[declaration.Attacker] = true
	}
	return excluded
}
