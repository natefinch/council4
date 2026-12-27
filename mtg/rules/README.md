# rules package

`mtg/rules` contains the Magic rules engine. It owns turn progression, priority, state-based actions, effect execution, and the game loop that asks agents to choose actions.

The package operates on the core data types from `mtg/game`. The `game` package stores state; `rules` changes that state according to Magic rules.

## Gameplay regression fixtures

Ordinary tests use focused transitions and small seeded games, not large
simulation sweeps. The game-invariant fuzz targets run their representative seed
corpus during normal tests; broader exploration is explicit:

```bash
go test ./mtg/rules -run '^$' -fuzz '^FuzzRandomGamesPreserveInvariants$' -fuzztime=30s
go test ./mtg/rules -run '^$' -fuzz '^FuzzZoneMovesConserveCards$' -fuzztime=30s
```

These are optional stress runs, not additional completion gates. Follow the
[repository validation policy](../../.github/copilot-instructions.md#verify-proportionally)
for normal checks.

## Main types

### Engine

`Engine` is the entry point for rules execution:

```go
rng := rand.New(rand.NewPCG(1, 2))
engine := rules.NewEngine(rng)
gameState := engine.NewGame(configs)
result := engine.RunGame(gameState, agents)
```

The engine receives a `*rand.Rand` so simulations and tests can be deterministic. Passing `nil` uses a deterministic default seed.

Use `Engine.NewGame` when you want the engine's RNG to control both initial library shuffles and later in-game randomness.

Use `Engine.NewGoldfishGame` and `Engine.RunGoldfish` to play one deck without
opponents for a fixed number of complete turns. Goldfish observations expose
only Player 1, opponent targets are unavailable, and reaching the turn limit is
recorded separately from winning or losing.

Use `Engine.RegisterCardImplementation` to attach rules-side hand-written implementations for card definitions whose `CardDef.ImplementationID` is set. A registered implementation owns spell-effect resolution for that card and should mutate state only through `CardContext` helpers so draw logs, events, prevention/replacement hooks, and zone changes stay coherent with declarative effect primitives. Duplicate, empty, nil, or missing implementation registrations panic because those are card implementation bugs rather than legal in-game outcomes.

`RunGame` currently supports opening hands, turn progression, drawing, passing priority, playing lands, mana abilities, spell casting and resolution, common permanent interactions, state-based actions, combat, game termination, and typed game-event emission at key mutation boundaries.

### PlayerAgent

`PlayerAgent` is the interface the engine consumes when it needs a player decision:

```go
type PlayerAgent interface {
	ChooseAction(obs PlayerObservation, legal []action.Action) action.Action
}
```

The interface lives here because `rules.Engine` consumes it. Concrete agents live in `mtg/agent` later.

Agents may also implement `ChoiceAgent` to answer bounded non-action choices such as triggered-ability target selection, ordering simultaneous triggers, or optional "you may" decisions. If an agent does not implement it, the engine records and uses deterministic fallback choices.

The action list contains bounded policy samples, not every numeric announcement.
An agent can return `action.AnnounceSpell` or `action.AnnounceAbility` with exact
X, multikicker count, modes and targets; live priority and `Simulator.Apply`
validate that complete proposal through the same timing, target and payment
operations. Rejection does not partially pay a cost. During resolution,
`ChoiceNumber` carries an exact scalar domain with no enumerated options; its
one returned integer is the value, not an option index. Count-dependent targets
are bound to that value, including zero, rather than legacy sample-width hints.
Replay records out-of-sample typed proposals and exact scalar choices.

Resolution choices over a player's hidden hand go to their rules decision maker,
using that player's permitted information. Mindslaver redirects decisions without
changing the actor/payer or object control; Opposition Agent temporarily overrides
that policy during a library search. Uninvolved players never receive private
card options. Personal/concession decisions are never redirected. See
[the authored program protocol](../cardprogram/README.md#next-turn-player-decision-control).

`BuybackKeyword` exposes an optional additional cost in the ordinary recorded
spell-payment choice, not in the resolving card body. The planner combines that
cost with the normal/alternative cost, kicker and mandatory costs before applying
taxes or reductions; paid results retain the underlying alternative-cost identity.
Only a successfully resolving instant/sorcery offers its paid buyback replacement
for the final stack-to-graveyard move. Competing graveyard redirects use the
spell controller's normal replacement choice, and the resulting card goes to its
owner's zone. Countered/all-illegal spells never receive that replacement;
Flashback still exiles any stack departure. Stack copies and game clones retain
the paid announcement and payment subjects without paying again or moving the
original physical card, including storm copies. Casting a copy of an exiled
card is different: it uses the same
free-cast payment path as a physical card, with fresh additional-cost choices
and taxes, while preserving the exiled card's zone incarnation and permissions.
That genuine cast also receives normal cascade handling; non-cast stack/storm
copies do not enter the cast path or trigger cascade.
Shared cast-event hooks also consume next-spell effects and capture cast-only,
cast-or-copy and the spell's own cast triggers from the copied definition,
without borrowing the physical exiled card's identity.
Buyback's non-mana choice groups remain independent of mandatory and kicker cost
components even when their local group numbers coincide.
The [Engine proving fixture](buyback_test.go) and
[retained independent probes](buyback_independent_test.go) cover the shared
prerequisite; the production Reiterate, Allay, and Capsize registrations and
their named-card scenarios are in [buyback_interaction_test.go](buyback_interaction_test.go).
Shattering Pulse, Whispers of the Muse, and Disturbed Burial extend those
scenarios with destruction, private draws, and exact public-graveyard returns
in [buyback_value_test.go](buyback_value_test.go).
This does not add generalized recasting or compiler support.
Multiple Buyback instances and buyback-specific X announcements remain rejected;
this does not add a parser, generalized cast-source policy, or new Rebound,
Adventure or other mechanic-specific resolution policies.

Private tutor placements keep the found card in its real source zone while
replacement choices are made, then use authoritative movement to the actual
destination and a new zone incarnation. Opposition Agent grants play permission
only for an actual exile arrival. Search option names are available to the
entitled decision maker, not persisted in choice logs; replay retains indices.
Unrestricted searches require a find from nonempty libraries, qualified searches
may fail to find, and private searches do not reveal merely to obtain a handle.

### PlayerObservation

`PlayerObservation` is the fog-of-war-safe view passed to an agent. It starts minimal and should grow only as agents need more information.

Do not pass `*game.Game` directly to agents; agents should not see hidden information such as opponents' hands or library order.

### GameResult

`GameResult` is the structured output from a completed game. It records the winner, elimination order, loss reasons, turn count, turn-limit completion, and per-turn draw/loss/action/choice/resolve/combat-damage/creature-damage/permanent-death logs. `TurnLog.Entries` preserves those per-turn facts in chronological order while the category-specific slices remain available for analytics and tests. The `report` package will consume `[]GameResult` to produce deck analytics.

Its full authoritative event stream and card-name table support postgame
analytics; they are not live public observations and must not be passed to agents.

## Shared zone transitions

Ordinary card placements use `moveCardBetweenZonesWithEvent` or its
`moveCardBetweenZonesInBatch` convenience wrapper. Keep the card in its source
zone until this operation applies replacements and the owner's choices, checks
the source incarnation again, and commits the actual destination. Source event
metadata, simultaneous batch IDs, bottom placement and face-down exile
visibility stay in that shared path. Battlefield entry and resolving-stack
transactions use the corresponding shared entry/pending-move machinery.

Commander handling is Engine-owned. Hand/library destinations offer the owner's
optional replacement before movement (CR 903.9b). Graveyard/exile arrivals
record their exact zone incarnation for the next normal SBA checkpoint
(CR 903.9a); neither card code nor an individual move runs that SBA in the
middle of resolution. Declined and stale arrivals are not offered repeatedly,
and pending eligibility is clone-safe. Exile-to-exile movement creates a new
incarnation and invalidates the old permissions. Reordering within a library
does neither.

The zone-movement contract tests cover the shared operations and real compiled
Dig cards. The raw-arrival architecture guard rejects new direct/local-aliased
zone additions outside reviewed movement transactions, library reordering,
setup, hidden-state projection and rollback. It is a source-level regression
guard, not a whole-program proof; do not add an exception for a new card or
effect instead of using shared movement.

If a replacement prevents a mandatory iterative library operation from making
progress, the Engine reports an unsupported continuation rather than hanging,
claiming success or inventing a rules draw.

## Current implementation status

Implemented now:

- `Engine` skeleton and deterministic RNG configuration.
- `Engine.NewGame` for deterministic game setup using the engine RNG.
- `PlayerAgent`, `PlayerObservation`, and result/log data types.
- `ChoiceAgent` support for non-action decisions with deterministic fallback and per-turn choice logging, including trigger targets/order, optional effects, payment choices, resolution/proliferate choices, commander-color mana choices, and scry/surveil decisions.
- Opening hand setup and card drawing.
- Phase helpers for beginning, main, combat, ending, cleanup, and advancing to the next turn, including Saga lore advancement at precombat-main entry and Read ahead entry-chapter choices. Phased-out permanents remain stored for identity, attachments, and last-known-information paths but are excluded from ordinary battlefield matching, effects, triggers, and state-based actions; the untap step phases in all scheduled permanents before evaluating untap restrictions. Cleanup-step discard-to-maximum-hand-size is suppressed for a player affected by a `RuleEffectNoMaximumHandSize` rule effect ("You have no maximum hand size.").
- Extra turn handling in LIFO order, skipping eliminated players.
- Game-owned next-turn decision control, skipped-turn retention, clone-safe
  scoped search control and directed information permissions. End-step priority
  is offered even on an empty stack, and cleanup choices/triggers use the same
  agents until the next actual turn begins.
- Priority loop with multiplayer pass-around-table behavior and stack-aware all-pass handling.
- State-based actions for player elimination from 0 life, lethal poison, lethal commander damage, and failed draws.
- Conservative Commander deck legality validation for 99-card decks plus commander, singleton nonbasic names, simple legendary-creature commanders, and trusted color identity data.
- Permanent state-based actions for 0 toughness, lethal damage, deathtouch damage, 0 planeswalker loyalty, 0 battle defense, completed Sagas, illegal Auras/attachments, token cleanup, legendary-rule duplicates, and +1/+1/-1/-1 counter cancellation.
- Legal action generation for passing, playing lands, casting supported spells from hand, graveyard when permitted, prepared battlefield permanents, or a commander from the command zone with player or permanent targets, casting Morph/Disguise cards face-down, casting Mutate spells targeting owned non-Human creatures, turning face-down permanents face up, activating simple, modal, and choice-bearing mana/equip/loyalty/general abilities from the battlefield or graveyard, Cycling and Ninjutsu from hand, Kicker spell variants, and richer attacker declarations.
- Action application for passing, playing lands, casting supported spells and prepared spell copies, command-zone commander casts with tax/count tracking, Morph/Disguise face-down casts and turn-face-up special actions, activating simple and choice-bearing mana/equip/loyalty/general abilities from the battlefield or graveyard, Cycling and Ninjutsu from hand, paying attack taxes, and declaring attackers.
- Complete cost payment plans with pool-first allocation, automatic lands/rocks,
  explicit side-effecting mana sources, cost modifiers, source reservations,
  face-down turn-up costs and attack-tax exclusions.
- Stack resolution for creature spells entering the battlefield, face-down permanent spells entering as hidden 2/2 creatures, Mutate spells merging over or under their target while preserving the target object's battlefield state, instant/sorcery spells moving to graveyard, modal spell effects, triggered abilities, equip activated abilities, Cycling abilities, Ninjutsu creatures entering tapped and attacking, Kicker effects, loyalty abilities, delayed triggers, and general non-mana activated abilities. A Mutate spell whose target is illegal on resolution enters as an ordinary creature.
- Delayed beginning-of-next-turn-upkeep triggers wait for a strictly later turn,
  fire once, and use normal APNAP stack ordering. Their controller is resolved
  from the spell or ability that created them. Targeted stack-object controller
  LKI is carried into the delayed trigger so a different referenced player can
  make a bounded number choice and receive the effect without becoming the
  trigger's controller.
- Effect primitive execution for drawing cards, gaining life, losing life, player damage, permanent damage, destroy, counter, exile, bounce, sacrifice, discard, tap/untap (including distinct bounded "up to" group choices made in instruction order with one untap event per changed permanent), adding/removing/moving permanent counters, adding poison/energy/experience counters to referenced players, exact-zone referenced-card movement, whole-graveyard exile that atomically moves every card in a targeted player's graveyard to exile as one simultaneous zone-change batch ("Exile target player's graveyard.", empty graveyard is a legal no-op), card- and face-specific bounded cast permissions, mass permanent/player selector effects, token creation/investigate with referenced recipients and optional tapped and attacking (CR 508.4) entry, supported library search with card-type/card-type-union/permanent/supertype/subtype/max-mana-value filters that lets the searching player choose which matching cards to find or legally fail to find while unrestricted exact-card searches require one choice whenever the library is nonempty, including singular shuffle-then-library-top tutors with optional public reveal, singular battlefield searches that publish the newly created permanent for a later linked effect, split-destination "up to two" tutors that distribute the found cards across two single-card slots — one onto the battlefield (optionally tapped), the other into hand — with the searching player assigning the two cards or choosing which slot a lone found card fills (Cultivate, Kodama's Reach), including correlated "share a land type" tutors that pick the found basic lands through a staged choice only ever offering cards still able to share a land subtype with those already chosen, so an illegal pair can never be assembled (Myriad Landscape), reveal, discover, linked reveal-to-battlefield flows including target-owner shuffle/reveal/permanent-hit sequences whose linked card keeps its identity through the type check and becomes a fresh battlefield object under that owner, linked exile-then-return (blink) flows that return the exiled card on a fresh object honoring entered-tapped, entry counters, and the under-your-control recipient, shuffle-permanent-into-library, runtime P/T modifiers, declarative runtime continuous and rule effects from battlefield permanents and stack-zone spell abilities, condition-gated effects, referenced damage sources for creature-sourced damage, event-derived/opponent-count/excess-damage dynamic amounts, scry/surveil/mill, look-at-top-N impulse dig flows that let the player keep chosen cards in hand and put the rest into the graveyard, fight, transform, phase out, emblems, proliferate, goad, prevention, regeneration, and delayed triggers. Resolving group `ApplyContinuous` effects snapshot matching permanent object IDs at resolution, so temporary group keyword grants affect current members through cleanup but not later entrants. Player counter placement emits typed counter-addition events, and poison loss remains a state-based action. Source-scoped uncounterable rule effects prevent only their own spell from being countered. Unsupported effect primitives and unsupported variants are logged instead of silently no-oping.
- Hand-written spell implementation escape hatch through `CardDef.ImplementationID`, `Engine.RegisterCardImplementation`, and `CardContext` mutation helpers.
- Typed `game.Event` emission for spell casts/resolutions, ETB, death, damage,
  draw, discard, sacrifice, scry, surveil, activated abilities, counters, reveal,
  face-up turns, zone changes, combat declarations and supported step events.
  Draw/life/scry/surveil events retain their affected player's turn ordinal.
  Zone changes preserve controller, owner, zones, face-down state and batch
  identity. Sacrifice has its own authoritative event for effects and costs;
  scry/surveil each have an action event independent of their card movements.
  Activated-ability events retain player, source, index, object and mana
  classification, including planned payment-time activations. Mana triggers
  resolve immediately through the canonical operation. Turned-face-up events
  use the changed permanent; combat events retain exact recipients, combatants
  and declaration/resolution/pass batch IDs.
- Triggered ability detection from `game.TriggerPattern`, including permanent-zone-change origin/destination and excluded-destination filters, face-down filters, event-subject Selection, attached/departed sources, LKI event-permanent references, and explicit simultaneous one-or-more coalescing. Draw and beginning-of-step events capture matching battlefield trigger abilities, source identity, and effective controller at event time, so delayed priority processing preserves triggers across source departure/control changes and orders them with trigger-time APNAP ownership. Combat matching uses typed Selections for the attacker/blocker, related combatant, damage source/recipient, and attacked permanent; exact player and recipient relations; combat/noncombat filters; per-attack-target batches; attacker-count relations ("attacks alone" requires exactly one declared attacker, "attack with N or more creatures" requires at least N) read from `game.CombatState.Attackers`; and source/attachment-bound relations. Queued events without a nonzero batch ID are never inferred to be simultaneous. Detection also covers Saga chapter crossings, choice-mediated target selection, APNAP stack placement with choice-mediated same-controller ordering, optional-trigger resolution choices, source-exclusion filters for "another" trigger wording, and structured intervening-if conditions including kicked or cast permanent entry, referenced source live state, event-permanent current/LKI Selection matching and counters, controller-permanent checks, counter-kind absence from event-permanent last-known information, and event-history conditions. Event-history conditions (`Condition.EventHistory`) use `triggerMatchesEvent` over `EventsThisTurn()` or `EventsPreviousTurn()` with the source permanent as the resolution context; a nil source fails closed. Intervening conditions are enforced both when creating and resolving the trigger. Supported beginning-of-step triggers, latched state triggers, implicit Prowess triggers, and resolution through `StackTriggeredAbility` use the same event pipeline.
- Chosen-creature-type trigger multipliers read the static source's recorded entry subtype, require another creature controlled by the same player with that event-time/LKI subtype, coalesce one-or-more batches before adding occurrences, and apply max-per-turn limits afterward. Each qualifying doubler adds exactly one original-derived occurrence before APNAP ordering and target preparation, so multiple doublers are additive and every occurrence chooses independently. Draw and beginning-of-step captures preserve the multiplier decision at event time.
- Player- and permanent-targeted spell action generation using `TargetSpec` and runtime `game.Target` values, including min/max target counts, mixed target slots, structured target predicates with legacy string fallback, Shroud, Hexproof, Protection, and exact-one target slots chosen by an opponent during spell or ability announcement. Non-controller chooser support currently covers cast and activated ability announcement; triggered-ability stack placement remains on the existing controller-choice path.
- Resolution-time target re-checking with counter-by-rules behavior when all targets become illegal.
- `Condition.AnyAggregates` requires one comparison to match alongside all other
  condition checks. For an intervening-if cast trigger such as Increment, compare
  `AggregateEventSpellManaSpentToCast` against source power and toughness in
  that group. The triggering event retains the paid amount; the thresholds
  read the source creature's current signed stats at each check (CR 603.4).
- Colorless and X-cost payment, with legal X choices capped for action generation and dynamic X-based effect amounts on resolution.
- Joint sacrifice/mana cost reservations: a legal tap then sacrifice can share
  a permanent, while two consumptions cannot.
- Modal spell and non-mana activated-ability support using `Mode`, `ChosenModes`, min/max mode counts, duplicate-mode flags, and mode-specific target validation/resolution.
- Prepare support for permanents that enter prepared or become prepared via `game.Prepare`. For “if this creature isn't prepared,” use `Condition.SourceNotPrepared` as the trigger's intervening condition. A prepared permanent's current controller may cast the alternate spell copy from exile, paying its cost at normal timing. Casting it unprepares the source without moving it. Preparation currently uses the native prepare face; prepare faces gained or changed through battlefield copy effects are not supported.
- Flash timing for non-instant cards with the Flash keyword, and typed fixed-mana `FlashbackKeyword` graveyard casting with forced flashback payment, stack marking, and exile whenever the spell leaves the stack. Legacy explicit `Flashback` alternative costs remain compatible.
- Combat step structure, summoning-sickness clearing, single/all attacker choices, multi-blocks, goad and source-scoped must-attack requirements, attack taxes, Flying/Reach/Menace block legality, static attack/block prohibitions, planeswalker and battle attack targets, first strike/double strike damage passes, Trample/Deathtouch combat damage assignment including validated attacker-provided assignments, Lifelink, Toxic, Wither and Infect creature-damage counters, and commander combat damage, Indestructible/regeneration survival from destroy/lethal damage, phasing checks, combat damage to players and permanents, and lethal permanent cleanup.
- Effective characteristic calculation through runtime continuous effects: copy/control/text/type/color/ability/P-T layers, timestamps/dependencies, face-down baseline values, dynamic star P/T, counters, temporary modifiers, static `EffectModifyPT` effects from battlefield permanents, and Mutate's top-component characteristics plus all-component abilities.
- Dependency-sensitive type, color and ability layers retain candidates before
  matching, evaluate the whole battlefield from the preceding layer, and
  rediscover dependencies after each application (CR 613.8). This includes
  newly matching keyword/color/type selections, conditional statics reading the
  current or hypothetical board, and source ability removal. Strongly connected
  dependency loops use timestamp fallback; independent fixed grants keep the
  direct path. Effects begun in these layers retain their original recipients
  in later layers (CR 613.6). Board results belong only to unchanged-state
  static-source frames, including cloned and prospective-entry queries. This
  does not introduce a text interpreter or claim universal dependency discovery
  for every other layer or dynamic numeric operation; their existing typed
  operations, CDA handling and explicit dependencies remain authoritative.
- Permanent static-source discovery shares the authoritative layer-1 copiable
  values used by copy chains and token copies, replacing overwritten intrinsic
  and merged abilities while retaining the physical source identity and live
  controller. Conditions such as max speed gate the static grant (CR 702.178a),
  not resolution of an already captured trigger. Copied Aura attachment
  restrictions remain separate work (#3227).
- Type-layer effects may add the subtype recorded under a source permanent's `EntryTypeChoiceKey`; missing sources, keys, or non-subtype results fail closed without changing characteristics.
- Battlefield zone-change helpers for moving card-backed permanents, tokens, and every component of a merged Mutate permanent to destination zones, detaching attachments, applying per-card commander replacement, applying ETB tapped/counter/payment replacements and entry-time "choose a color"/"choose a color other than <color>"/"choose a creature type" choices (recorded on the permanent under `EntryColorChoiceKey`/`EntryTypeChoiceKey` for later abilities), clearing Adventure and Suspend state when cards leave exile, and removing tokens from non-battlefield zones as an SBA.
- Deterministic Commander command-zone replacement for supported battlefield, stack, discard, mill, and surveil zone changes.
- Commander mulligan scaffolding with first-free multiplayer mulligan and deterministic bottoming; default simulations currently keep opening seven.
- Aura and Equipment skeleton support with attach/unattach helpers, attach-on-resolution for targeted permanent spells, basic creature-only attachment legality, and illegal attachment/aura SBAs.
- Cleanup-step maximum hand-size discard to seven cards, runtime duration/prevention/regeneration expiry, and marked-damage removal.

Not implemented yet:

- Full attachment legality beyond basic creature-only Aura/Equipment support.
- Agent-driven mulligan decisions, choice-based sacrifice/exile/reveal/tutor decisions, agent-selected replacement ordering, state triggers, copy triggers, and generic APNAP simultaneous choices beyond trigger ordering.
- Escape, Foretell, Evoke, copy-on-stack, cast-without-paying, and choice-rich keyword-action variants beyond the currently supported deterministic primitives.
- Play-vs-cast effects, other nonstandard Saga timing, DFC back-face characteristics, day/night transitions, exile-on-resolution replacements beyond Flashback, unsupported search destinations, and stack-copy effects.

## Game events

Rules helpers append `game.Event` values to `game.Game.Events` as mutations happen. Events are the rules-facing stream for triggered abilities, replacement/prevention effects, analytics, and derived logging. They intentionally differ from `TurnLog` and `GameResult`: logs summarize a completed turn or game for reports, while events describe exact facts at the state-change boundary.

Event data types live in `mtg/game` because card definitions and trigger patterns need to reference the same vocabulary. Emission and later consumers live here in `mtg/rules`.

`game.RuleEffectSuppressCreatureEnteringTriggers` is a static declaration that
prevents abilities from triggering on a creature's arrival, regardless of
controller. It checks post-entry types and active effects, including simultaneous
entrants. The entry is still recorded, and its replacements and as-enters
choices still apply. A zone change can still trigger abilities that watch for
cards leaving a graveyard rather than for permanents entering the battlefield.
Use `game.RuleEffectSuppressOpponentEnteringTriggers` for
the distinct restriction on opponents' triggers from any permanent entering.

After state-based actions are checked in the priority loop, the engine consumes unprocessed events from `Game.TriggerEventCursor`, detects matching triggered abilities on battlefield permanents, chooses legal targets through the choice protocol when an agent can answer and deterministic fallback otherwise, and puts those abilities on the stack in APNAP order. Subject-controller and cause-controller filters are matched independently, including for targeted-object events. When one player controls multiple simultaneous triggers, that player can choose their relative order; fallback preserves detection order. Optional triggered abilities still go on the stack and ask the controller whether to apply their effects as they resolve.

## Legal actions

The current engine generates these actions:

- `action.PlayLand(cardID)` for lands in the active player's hand during a main phase when the stack is empty and the land drop is available.
- `action.CastSpell(cardID, targets, xValue, modes)` for supported creature, instant, and sorcery spells. Current cast support covers colored, colorless, generic, and X costs; simple player/permanent targets; choose-one modal spells; Flash timing; simple sacrifice-as-cost; and color-based Protection targeting restrictions.
- `action.CastMutateSpell(cardID, targetID)` for a creature card in hand with a
  typed Mutate cost and an owned non-Human creature target. The over-or-under
  placement is a resolution-time `ChoiceAgent` decision.
- `action.CastFaceDown(cardID, face, kind)` for Morph/Disguise cards in hand, using the face-down `{3}` alternative cost. Timing permissions (sorcery speed or an as-though-flash effect) and casting prohibitions are judged against the colorless 2/2 face-down creature spell, not the hidden card (CR 702.37c, 708.4).
- `action.TurnFaceUp(permanentID)` for controlled face-down permanents whose Morph/Disguise turn-up cost is payable. This is a special action and does not use the stack.
- `action.ActivateAbility(sourceID, abilityIndex, targets, xValue)` and
  `action.ActivateAbilityWithModes(sourceID, abilityIndex, targets, xValue,
  modes)` (or the target-partition-preserving variant generated for ambiguous
  optional modal targets) for simple mana abilities, Equip abilities, Cycling
  and Ninjutsu abilities, and general non-mana activated abilities from the
  battlefield or graveyard. Mana abilities resolve immediately without using
  the stack; Equip, Cycling, and general non-mana abilities use the stack and
  re-check chosen mode-specific targets, including Protection restrictions, on
  resolution.
- `action.DeclareAttackers(attackers)` during the declare attackers turn-based action. Current attack generation is intentionally compact: all eligible attackers attack one alive opponent, or no attackers; attack requirements filter out illegal no-attack choices, and goad also filters out goading-player choices when a legal alternative exists.
- `action.Pass()` for every player with priority.

Legal actions are ordered as play land, cast spell, face-down cast, activate ability, Cycling/Suspend/special actions, then pass so simple agents develop mana before spending it and choose productive actions before passing.

The priority loop treats agent output as untrusted: if an agent returns an action not present in the legal action list, the engine substitutes `Pass`.

When all active players pass in succession, the loop ends the current phase or step only if the stack is empty. If the stack has an object, the engine resolves the top object, resets the pass count, returns priority to the active player, and continues.

## Mana payment

The mana-payment layer supports colored, true colorless, generic, X, hybrid,
mono-hybrid, Phyrexian and snow costs. The complete planner uses current mana
first and preserves scarce colored/snow resources when allocating automatic
sources. Strategic sources retain explicit completion-preserving choices.
Basic land mana is inferred from its name or subtype: Plains for white, Island
for blue, Swamp for black, Mountain for red and Forest for green.

Mana abilities satisfy current CR 605.1a: no target, no loyalty cost, possible
mana production, and no intrinsic library-moving cost or effect. Simple
fixed-output tap/untap sources can be used automatically; side-effecting or
choice-bearing sources are planned with explicit choices. Creature tap costs
respect summoning sickness, and explicit activation and planning share timing
and activation-condition checks.

A mana ability may also carry a self-damage rider — a source-dealt, controller-targeting `game.Damage` instruction alongside its add-mana output, as on the painlands and Ancient Tomb. Such an ability is still a mana ability (CR 605.1a) that resolves immediately, dealing the rider damage to its controller, but it is never auto-used during cost payment; only single-instruction add-mana abilities are taken automatically, so the engine never inflicts that damage without an explicit activation.

The dynamic lands-produce mana ability (`game.TapManaLandsProduceAbility`; Exotic Orchard, Reflecting Pool, Fellwar Stone) computes its choosable mana at resolution from the colors every battlefield land matching its player scope (you control / an opponent controls) could currently produce, unioned in WUBRG order (CR 106.7); the "any type" wording also offers colorless when a matching land could produce it. A land whose own mana ability derives its color from this same source contributes nothing, matching the loop-avoidance ruling for two opposing Exotic Orchards. When no matching land could produce mana the choice is empty and the ability is unactivatable (CR 605.1a).

A mana ability may carry a mana-spend rider, such as Path of Ancestry's
commander-identity mana that scries when spent on a qualifying creature spell.
`handleAddMana` tags each exact produced unit with its source and rider identity.
`ApplyResult.ManaBefore` records the pool after planned production and before the
final spend; spell commits use it with `Spell.PoolSpend`, not a gross pool delta.
Filter inputs and nonspell payments consume riders during application without
firing them; all spell routes, including madness, use the spell firing path.
Identical units are fungible (CR 106.6, 106.12): qualifying payments consume tagged
units first, while other payments preserve them when possible. A spent rider
never attaches to later mana of the same color. Fired riders enter
`Game.FiredManaSpendRiders` for normal APNAP trigger placement, not direct stack
insertion. Qualification reads the commander's current face and effective
subtypes, including merged permanents, and fails closed when there is no single
modeled commander. Rider-bearing sources remain strategic rather than automatic;
their planned activations use the normal tagging operation.

General activated abilities support mana costs, X costs, tap costs, typed sacrifice/discard/exile additional costs, timing restrictions (`NoTimingRestriction`, sorcery-only, combat, upkeep, during-your-turn, and once-per-turn variants), structured activation conditions, modal content with mode-specific target generation, target generation from `TargetSpec`, and stack resolution through the same effect primitives used by spells and triggers. Graveyard activated abilities can exile their own source card as a cost; discard-self Channel abilities can function from hand. If a source leaves its zone while costs are paid, the source card or token definition is preserved on the stack so the ability can still resolve.

Cards in hand with the `Cycling` keyword, a mana cost and a typed discard-self
cost activate at instant speed through the shared procedure. Their
`StackActivatedAbility` is announced before payment (CR 602.2a); payment
discards the source with normal discard/zone-change events, preserving
`SourceCardID` for resolution, usually drawing a card.

Spell cost payment supports typed additional costs, `ChoiceAgent` choices,
binding Phyrexian intentions, alternative costs preserving required additional
costs, kicker and cost increases/reductions/set/minimum effects. Deterministic
fallback chooses the first complete option. Resources are reserved jointly:
a tap then sacrifice may share a permanent, but two consumptions cannot.
Declared attackers are excluded from attack-tax mana sources.

Cost modifiers run after normal/alternative/kicker cost selection and before additional/mana payment planning. Current modifiers cover generic increases, reductions, set values, and minimum generic rules for spells. Source-scoped per-object reductions on spells and activated abilities use the source's own `CostModifier`: `PerObjectReduction` and `CountSelection` count matching battlefield permanents at cost time, and the resolved reduction applies only to that source's cost. Generic reductions floor at zero and never touch colored requirements. Ghostly Prison-style costs are independent `RuleEffectAttackTax` values rather than cost modifiers.

Ordinary mana pools empty at phase and step boundaries before later priority
windows can use stale mana. Discarded units also lose their spend riders, so
leftover ordinary Path of Ancestry mana never fires a later scry.

Live steps/phases and Simulator main-phase continuation share
`completeTurnBoundary`. Upkeep and each extra upkeep complete before the next
step, even when draw is skipped. `ResolvePriority` remains inside its current
window; `PlayForward` completes an already-resolved main phase before running
queued phases and explicitly rejects unsupported resume positions. Live and
Simulator combat use the same phase teardown. Cleanup mana empties after any
exceptional cleanup priority, before another cleanup begins.

Mana units retain exact snow, creature-source and turn-long-retention identity.
Retained units keep only their own backed spend riders across boundaries; an
ordinary same-color rider cannot migrate onto them. Cleanup ends turn-long
retention but does not discard the mana before cleanup priority. Payments still
record the exact units spent and do not reset their spent totals at boundaries.

Saga lore is a turn-based action at the first actual main-phase entry, after
beginning-of-main triggers fire but before priority (CR 505.4, 714.3c). Chapter
and main-entry triggers use ordinary pending/APNAP placement together. Skipping
draw does not skip lore, and changes during draw priority affect which controlled
Saga enchantments still have effective chapters when the main phase begins.
Entry lore/read ahead remain separate operations.

`MainPhasesThisTurn` classifies only the first actual main as precombat; later
inserted mains are postcombat regardless of their requested scheduling enum.
`MainPhaseContinuation` separately retains the next regular schedule position
for clone/Simulator continuation. Chronological cast/activation windows consult
that continuation rather than assuming a postcombat-classified main must follow
combat. Resuming an already-entered main never repeats its lore action.

## Payment planner

`Engine.costedAction` is the one announcement/target/locked-total/payment/commit
procedure for all priority and resolution casts, activated abilities, costed
special actions, and generic rule/effect/attack payments. Routes supply
descriptors, not payment loops. `Engine.PaymentPlanner(g, log)` adapts canonical
rules through `rulesPaymentState` to `mtg/rules/payment`.

`Complete(request, partial)` supplies an immutable witness covering the exact
caller data, cost option, Phyrexian intentions, components, nonmana mechanics and
mana allocations. `Options` offers only extensions with a joint completion;
target prefixes use the same exact completion checks, never policy samples.
Each mana-ability occurrence owns independent costs and outputs. `Apply`
revalidates the exact witness and rejects stale plans before mutating, then commits in
CR 601.2h order, preserving locked totals, late source events and cast receipts.

Planning uses read-only copy-on-write resource projections and canonical
life/counter/damage/mana/trigger evaluators. Projections clear all derived read
caches. Query-local read frames end before agent callbacks or mutations.
Present-pool payments and canonically checked automatic histories precede the
complete resource search; fixed-depth receipts and exhausted resource graphs,
not arbitrary run limits, bound its work.

Only a selected opaque mana ability during payment can open the shared
whole-world checkpoint and exact custom-RNG word journal. Failure restores
IDs, logs and live references, or retains legal mana actions when CR 734.1
forbids their reversal. No normal payment clones, probes, partial replay,
withheld proposals or per-route checkpoints remain. Invalid source
announcements are still canceled under CR 601.2/602.2 and 734.1–2 before payment.

Payment request types:

- `payment.SpellRequest` — bundles player, card, source zone, X value, kicker flag, and optional preferences for checking or paying a spell's mana and additional costs.
- `payment.AbilityRequest` — bundles player, ability source permanent, ability definition, X value, and optional preferences for checking or paying an activated-ability cost.
- `payment.GenericRequest` — covers generic mana payments such as attack taxes, Cycling, Ward, Madness, Suspend, and resolution-payment effects.

`paymentOrch` retains compatibility cost-check/payment entry points for existing
callers and characterization tests. Its generic payments delegate to the shared
procedure. It is not a second casting or activation implementation.

The payment package keeps payment-plan internals private: mana source discovery,
Convoke/Delve selection, additional-cost matching, and plan application are
implementation details behind `payment.Planner`.

Rules read: [official Comprehensive Rules effective 2026-11-06](https://media.wizards.com/2026/downloads/MagicCompRules%2020261106.txt),
SHA-256 `524f5195a1e5f54bb13c735edf399ac717a4458e2713f398d1a3e6877186b829`;
sections 601.2, 602.2, 605.1a/605.3, 608.2g and 734.1–2. The current
illegal-action section is **734**, not 733. Millikin, Deranged Assistant and the
old #3628 Milling Prism example are not mana abilities under current 605.1a.
Standalone/enclosing library-top window rules remain; #3628's residual claim
needs a valid current-edition gameplay reproduction and is not claimed fixed.
See the implemented [design record](../../docs/adr/0013-plan-then-commit-payment.md)
and [planner details](payment/README.md).

## Combat

Combat follows the real step sequence: beginning of combat, declare attackers, declare blockers, combat damage, and end of combat. The engine initializes `game.CombatState` for the duration of the combat phase, asks the active player to declare attackers, gives players priority in each combat step, applies state-based actions after combat damage, and clears combat state when combat ends.

The current combat implementation supports single-attacker, all-attacker, and no-attacker declaration actions. Goaded and `RuleEffectMustAttack`-affected eligible attackers must attack; goaded attackers prefer non-goading players when such a target is available. Each active `RuleEffectAttackTax` contributes its fixed generic amount independently for every creature declared directly against its affected player; taxes stack, use normal generic payment planning/application, exclude declared attackers as mana sources, and do not apply to attacks on planeswalkers or battles. An unaffordable declaration is absent or rejected without spending mana, while choosing the no-attack declaration declines payment. Blockers can gang-block a single attacker, and blocker order is recorded for deterministic or attacker-provided damage assignment. Flying attackers can be blocked only by creatures with Flying or Reach, Horsemanship attackers can be blocked only by creatures with Horsemanship, Menace attackers require at least two blockers, `RuleEffectCantBeBlockedByMoreThanOne` attackers may be blocked by at most one creature (the inverse of menace, used for "can't be blocked by more than one creature"), `RuleEffectCantBeBlockedByCreaturesWith` attackers carry a `BlockerRestriction` that forbids blockers matching a single bounded characteristic ("can't be blocked by creatures with flying", "... with power N or less", "... with power N or greater", "... by <color> creatures", or "... by artifact creatures"), and object-bound `RuleEffectCantBeBlocked` effects prevent blockers from being legally declared for the affected attacker. An object-bound `RuleEffectCantBeBlocked` applied with a `DurationThisTurn`/`DurationUntilEndOfTurn` duration (the resolving "Target creature can't be blocked this turn." effect, e.g. Rogue's Passage) makes the targeted creature unblockable by every legal blocker for the turn and is removed by the cleanup-step rule-effect expiry, after which the creature is blockable again. `RuleEffectCantBeBlockedExceptBy` attackers allow only blockers matching their `BlockerRestriction`; `BlockerRestrictionSelection` describes those blockers with a `game.Selection` read from the blocker's current characteristics (changeling and type-, color- or keyword-changing effects count), covering creature types and and/or unions such as "except by Walls", "except by artifact creatures and/or white creatures" and "except by Walls and/or creatures with flying". Like every block restriction it is checked only when blockers are declared (CR 509.1b). A `RuleEffectCantAttack` effect may carry a `DefendingPlayer` restriction so a "can't attack you or planeswalkers you control" Aura removes only the attacks that target its controller (and that player's planeswalkers), leaving other attack targets legal.

Unblocked attackers deal their nonnegative power-based damage amount to their attack target: the defending player, a planeswalker, or a battle. A blocked creature's controller may divide damage freely among its blockers (CR 510.1c); without an explicit choice, the deterministic fallback assigns lethal through the recorded blocker order, with non-trample excess assigned to the last blocker. Trample assigns only lethal damage to blockers and sends the remainder to the attack target; Deathtouch makes 1 damage lethal for assignment, and Deathtouch plus Trample combines accordingly. First Strike and Double Strike use a first-strike combat damage step only when at least one attacker or blocker has First Strike or Double Strike. Lifelink gains life as combat damage is dealt, Wither and Infect sources put -1/-1 counters on creatures instead of marking damage, commander combat damage is tracked for actual commander card instances, and prevented damage does not grant lifelink, mark deathtouch damage, or count as commander damage.

Power characteristics can be negative (CR 107.1b). Rules comparisons, including
evolve, read signed `effectivePermanentValues`; `effectivePower` is the clamped
power-based amount helper and must not be used as the comparison surface.

Each damage pass collects all assignments before processing replacement and
prevention choices, then prepares and commits their actual results as one
simultaneous event (CR 510.1-2, 120.4). Wither counters or lifelink from one source
cannot change another source's assignments or damage characteristics. Damage
and prevention facts carry the event's identity when emitted; identifiers are
not assigned retroactively to sequential damage. Finite prevention permits
affected-player source allocation (CR 615.7), and replacement choices use APNAP.
One shield protects against all applicable simultaneous damage to its permanent.
Prevention's additional effects follow the damage event (CR 615.5), including
shield removal even for unpreventable damage (CR 615.12). First-strike and normal
passes, and independent spell damage calls, remain distinct events. Lifelink
produces one life-gain event per source, even when its damage has several
recipients. Live combat and Simulator use this same operation.

Player-directed Infect damage gives replacement-aware poison counters instead
of life loss after damage modification, prevention and redirection
(CR 120.3b, 702.90). Infect and lifelink are damage results, not extra replacement
ordering choices. Actual damage still counts for lifelink, commander damage and
independent Toxic poison. A life-loss prohibition does not prevent Infect poison;
Wither alone still causes ordinary player life loss. Source keywords and controller
come from the exact live object or its LKI, including the resolving spell's
selected-face/copy snapshot, never a later incarnation of the same physical card.
One simultaneous noncombat damage instruction aggregates its source's actual
dealt amounts before applying lifelink once, including grouped, divided,
each-target and split-excess recipients.

Before the first combat-damage assignment, `CombatState` captures first/double
strike eligibility by the original ObjectID. Second-step assignment belongs to
remaining combatants that originally had neither keyword, plus those that
currently have double strike (CR 510.4). Losing a strike keyword cannot create
another assignment; gaining first strike cannot remove an ordinary participant's
second-step assignment. Zero or prevented damage does not erase eligibility.
This history is independently cloned and resets with each new combat; a reentered
object does not inherit its previous incarnation's entry.

Global prevention preserves each affected player's ordering choices; a
single-source one-shot shield prevents only its selected source's instance,
not every simultaneous source's damage.

The monarch's inherent end-step draw and creature combat-damage transfer are
source-less triggered abilities (CR 725.2). Events capture their controller as
the trigger-time monarch and preserve the draw player or damage source's exact
ObjectID independently. Transfer reads the creature's current controller or LKI
at resolution (CR 608.2h). Their inline bodies use ordinary
pending/APNAP placement, responses, counters, copies and resolution without a
synthetic permanent or source ID. Every qualifying simultaneous damage source
creates an occurrence, including repeated beneficiaries. Changing the crown
does not suppress an existing trigger; changing the ability's controller does
not change which creature its transfer refers to.

`setMonarch` and direct BecomeMonarch instructions remain immediate resolving
operations and enforce cannot-become restrictions at that point. Captured
abilities controlled by a departed player are not placed, and a departed
beneficiary cannot become monarch or draw.

State-based actions destroy creatures with lethal marked damage or 0 effective toughness. Indestructible prevents destroy effects and lethal/deathtouch-damage destruction, but not 0-toughness death; marked damage remains until cleanup. Shield counters prevent damage and replace destruction by removing one shield counter before the permanent moves zones. Effective power and toughness currently include base numeric P/T, +1/+1 and -1/-1 counters, simple until-end-of-turn P/T modifiers, and initial static P/T continuous effects from battlefield permanents. Runtime permanent state also tracks class level and whether a permanent is monstrous; player state tracks Speed and the once-per-turn speed increase guard for Start Your Engines. Card-backed permanents move to their owner's graveyard; tokens move through the destination zone and then cease to exist as an SBA.

This slice intentionally omits conditional, planeswalker-inclusive, and non-mana attack-cost variants.

## Combat in-place module

Combat behavior is concentrated in `combatEngine` (`combat_engine.go`), an in-place module following the same seam pattern as `effectResolver` and `paymentOrchestratorType`. `Engine.runCombatPhase` is a one-liner that constructs `combatEngine{e}` and calls `runPhase`; all combat logic lives on `combatEngine`.

Complete `action.DeclareAttackers` and `action.DeclareBlockers` proposals are
validated independently of policy samples, including arbitrary subsets, mixed
player/planeswalker/battle defenders and alternate blocker permutations. Agents
can instead select `action.ChooseAttackers()` or `action.ChooseBlockers()` from
the declaration window. The Engine asks `ChoiceCombatDeclaration` questions:
one stay-back/defender choice per eligible attacker, or one yes/no decision per
legal blocker-attacker edge. `CombatAttacker`, `CombatBlocker` and the option's
typed `Attack`/`Block` describe each decision without parsing labels. Only
prefixes with a legal globally maximum-requirement completion are offered.
Attack taxes remain voluntary, but paying one creature's tax does not waive
another creature's freely satisfiable attack requirement. Joint blocker
feasibility includes lure, menace, maximum-one, blocker capacity and distinct
creature alone restrictions. `RuleEffectCanBlockAdditional` adds a finite
number of blocks; `RuleEffectCanBlockAnyNumber` (e.g. `AffectedSource: true`
for Palace Guard) removes only the numerical limit. Both are honored by
complete declarations, policy samples and staged choices. Ordinary must-block
assignments use residual bipartite b-matching rather than factorial enumeration.
Blocker-side requirements (CR 509.1c) come from `RuleEffectMustBlock`, created by
`ApplyRule`: without `RequiredBlockAttackerRef` the creature must block some
attacker; with it the reference is resolved once to the named permanent and the
creature must block that object. Each obeyed requirement counts once beside lure
requirements, a requirement does nothing when every way to obey it would break
a restriction, and a new object after a zone change is unaffected (CR 400.7).
"Attacks or blocks this combat if able" is `RuleEffectMustAttack` plus
`RuleEffectMustBlock` until end of combat.

"This creature assigns no combat damage this turn/combat" is
`RuleEffectAssignNoCombatDamage`, created by `ApplyRule` with
`AffectedSource` or an `Object` reference and a this-turn or end-of-combat
duration. `combatDamageAssignedBy` returns 0 for an affected attacker or
blocker, so it assigns no combat damage at all (CR 510.1a) in every damage
step, including trample and banding assignment. Nothing is assigned, so
prevention, "can't be prevented" effects and lifelink don't apply. The effect
follows the exact object (CR 400.7) and outlasts its source.

Attacking bands (CR 508.1e, 702.22c-f) are announced with the attack
declaration: `action.DeclareAttackersWithBands` carries them in a complete
proposal, and a staged declaration asks `ChoiceAttackingBand` questions after
the attack targets are fixed. Each creature not yet banded that has banding, or
a "bands with other [quality]" ability while having that quality, may start a
band. A band is legal with at least one member with banding and at most one
without, or with every member of one [quality] and at least one of them having
"bands with other [quality]" (702.22c). Only creatures that keep the band legal
(and share its attack target and aren't in another band) are offered, and the
default forms no band. `game.BandsWithOtherStaticAbility` builds the keyword;
its quality is a `Selection` read from current characteristics. A layer-6
removal of banding also removes every "bands with other" ability (702.22b),
while removing `BandsWithOther` keeps banding; abilities gained later in
timestamp order still apply. Bands live in
`CombatState.Bands`, survive members losing banding, lose members removed from
combat or leaving the battlefield and dissolve at one member, and appear in
`PlayerObservation.Combat()`.
A blocker declared against one band member blocks every member (CR 702.22h).
Restrictions, requirements and evasion are checked only for the declared
attacker, and declaring one blocker against two members of a band is illegal
and never offered. `applyBlockers` records every propagated pair in
`Blockers`, `BlockedAttackers` and `BlockerOrder` before emitting any block
event. Each pair gets its own blocker-declared event (CR 509.3b/d), and each
newly blocked member gets a becomes-blocked event (509.3c). All of these events
share the declaration batch. Combat damage then uses the existing
division paths: the active player divides a blocker's damage among the
attackers it blocks while one has banding, or a [quality] creature with "bands
with other [quality]" and another [quality] creature are among them (702.22k);
blockers give the defending player an attacker's division the same way
(702.22j). Otherwise the blocker's controller
is asked to divide it (510.1d); the default assigns lethal damage in order.
A band member with trample counts damage the other members assign to a shared
blocker (702.19c).

Live play and `Simulator.Apply` use the same completion and application paths,
including controlled-player routing, actor-owned payment, explicit invalid
choice fallback and clone-independent declaration-window completion. Exact
out-of-sample proposals and staged choices round-trip through JSON game replay.
Policy samples remain bounded and do not define rules legality; unusual
constraint combinations may require exact backtracking rather than the common
matching fast path. No policy work budget lowers the required maximum.

`combatEngine` methods and their responsibilities:

- `runPhase` — full combat-phase sequence: step setup, priority windows, attacker/blocker declaration, first-strike and normal damage passes, mana-pool draining.
- `runPriorityStep` — set step, emit beginning-of-step event, run priority loop, drain mana pools.
- `runPriority` — grant priority to the active player and run the priority loop.
- `declareAttackers` — enumerate legal attacker choices, ask the active player's agent, log and apply the chosen declaration.
- `declareBlockers` — same for each defending player in priority order.
- `legalAttackers` — enumerate legal `DeclareAttackers` actions, including attack requirements, goad target constraints, and attack-tax affordability checks.
- `legalBlockers` — enumerate legal `DeclareBlockers` actions, including Flying/Reach/Menace restrictions.
- `applyAttackers` — validate and apply a `DeclareAttackersAction`: attack requirements,
  attack-tax payment via `costedAction`, tapping non-Vigilance attackers and
  recipient-aware attacker events with one declaration batch ID.
- `applyBlockers` — validate and apply a `DeclareBlockersAction`: eligibility re-check, Menace count enforcement, blocker-order tracking, and related-combatant event emission with one declaration batch ID across defending players.
- `resolveDamagePass` — assign and mark combat damage for all attackers in one first-strike or normal pass, dispatch to the package-level `resolveBlockedCombatDamage` / `resolveUnblockedCombatDamage` helpers, and batch the pass's damage events.
- `canPayAttackTax` / `payAttackTax` / `attackTaxCost` / `attackingPermanentExclusions`
  — active-`RuleEffect` attack taxes through complete plans and the shared procedure.

`Engine` methods `applyDeclareAttackers` and `applyDeclareBlockers` and the package-level functions `legalDeclareAttackersActions` and `legalDeclareBlockersActions` are thin wrappers that preserve the existing call surface used by `actions.go` and tests.

Pure game-state helpers (eligibility predicates, damage computation, goad bookkeeping, blocker ordering) remain as package-level free functions in `combat.go` because they carry no `combatEngine` state and are independently useful.

### Extraction decision criteria

Promote `combatEngine` to a `mtg/rules/combat` subpackage when **all** of the following hold:

1. The subpackage boundary removes a meaningful coupling (the pure helpers in `combat.go` would move with it, or their callers are already isolated).
2. At least one non-combat caller (e.g. a card implementation) needs to import a combat type that is currently unexported. Moving avoids awkward re-exports.
3. The subpackage would have its own tests that are faster to run in isolation than the full `mtg/rules` suite.
4. The interface surface is stable enough that further churn won't force repeated cross-package changes.

Do **not** extract solely to reduce file size or to match the `payment` precedent; `payment` moved because it has a well-defined algorithmic boundary and no direct game-mutation needs. Combat orchestration calls `Engine` methods (`runPriorityLoop`, `applyStateBasedActionsWithLog`) and mutates `*game.Game` directly, so extraction would require passing either an `Engine` interface or callbacks — that interface should be designed only when the payoff is clear.

## Static and continuous effects

The continuous-effect layer derives effective permanent values on demand rather than mutating printed card definitions. Runtime `ContinuousEffect` values cover copy, control, text, type, color, ability, and P/T layers with timestamp/dependency ordering. The ability layer can both grant abilities/keywords and, via `RemoveAllAbilities`, strip every ability and keyword the affected object has (the polymorph "loses all abilities" effect printed on Auras such as Frogify), while the type and color layers can either add to or set (replace) an object's characteristics. Battlefield static abilities contribute through source-aware groups and selections or through `AffectedSource` templates bound to the specific source permanent. `StaticAbility.Condition` gates both forms dynamically, including controller checks for permanent types, subtypes, colors, and colorless permanents. If the source leaves the battlefield or a condition becomes false, the next effective-value calculation naturally stops applying the effect.

For a P/T modifier gated by a color being most common or tied for most common,
set `Condition.MostCommonPermanentColor` to the required color. The condition
compares the five color counts across all controllers after layer 5; a
multicolored permanent counts once for each of its colors, and colorless and
phased-out permanents contribute nothing.

Standalone characteristic, controller, before-layer and rule-effect queries open
a read-only static-source frame so nested evaluations reuse sources and derived
values. The frame ends with the query; callers may explicitly group multiple pure
reads in a longer frame, but must close it before any game mutation. No cached
value survives a standalone query or is shared with a cloned game. Effect
gathering appends into one owned buffer instead of copying large effect values
through intermediate slices. Grant bodies and provenance are prepared only after
the effect matches its recipient. Conditional-anthem and copied-Opalescence benchmarks
in `continuous_bench_test.go` cover these paths alongside the vanilla-board cases.

Casting candidates share permission routes and target declarations within the
same pure-read frame, keyed by player/card/zone/face/cost mode or card/modes/cast
branch respectively. Target legality and payment are still checked separately for
every announcement; neither is cached across targets or game mutations. The
announcement, prepared-copy and free-cast paths share one target-layout pass for
legality, X, multikicker counts and X-bound mana value. Exhaustive blocker sweeps
likewise share a frame only while their source board remains unchanged.

When the type layer adds a basic land subtype to a permanent that did not print it (the continuous "Each land is a <basic land type> in addition to its other land types" cluster: Yavimaya, Cradle of Growth; Urborg, Tomb of Yawgmoth; Blanket of Night), the effective-value calculation also grants that subtype's intrinsic mana ability (CR 305.6) — Plains→{W}, Island→{U}, Swamp→{B}, Mountain→{R}, Forest→{G}. The grant is scoped to subtypes added beyond the base (printed) subtypes, so a land that already prints the subtype keeps its single printed mana ability rather than gaining a duplicate.

The layer system still has carry-forward work for richer CDA forms, exact copy/back-face interactions, and performance memoization as card coverage grows.

## Selection matching

`Selection` is defined as pure data in `mtg/game`; the single rules-side interpreter lives in `selection.go` here. `matchSelection(*selectionSubject, *game.Selection)` implements every Selection field semantic exactly once, and the legacy target, controller-controls, trigger, and mass-effect paths route through it via thin adapters rather than re-implementing characteristic checks.

`selectionSubject` is a tagged struct (not an interface) that captures the genuine per-context differences while the field logic stays shared:

- **Kind** (`subjectPermanent`, `subjectEventPermanent`, `subjectCastSpell`) selects the characteristic source: a live permanent's effective/base value set, a triggering event's permanent (including last-known information, the cast card, or a `TokenDef`), or a cast spell's card types, supertypes, subtypes, colors, and mana value. Event-permanent Selection reads live or last-known type, supertype, subtype, color, tapped state, combat state, keyword, power, and toughness, plus printed mana value; this preserves exact departed-subject matching. The `subjectCastSpell` kind reads `event.CardTypes` for type-based predicates, `event.CardSupertypes`/`event.CardSubtypes` for supertype/subtype predicates, `event.Colors` for color predicates, and `event.ManaValue` for mana-value predicates, so cast triggers are matched against characteristics recorded on the `EventSpellCast` at cast time.
- **`clampPower`** distinguishes the target read (power clamped to ≥ 0 and always applicable) from the strict controller-controls read (requires printed power). **`useBase`** forfeits power and toughness, preserving the base-characteristic condition behavior.
- **`controller`/`viewer`** carry controller relativity so `ControllerYou`/`ControllerOpponent` resolve against the correct player (chooser for opponent-chosen targets), and **`sourceObjectID`** drives `ExcludeSource`.

The adapters are: `targetSelection` (targets, `clampPower`), `controllerControlsMatchingSelection` (conditions, base/effective and counting/total-power kept outside the matcher), referenced-condition object matching after `resolveObjectReference`, `triggerSubjectSelection`/`triggerCardSelection` (trigger event subject and cast-spell filters), and `selectorSelection` (mass effects). `selectorSelection` returns fixed package-level `Selection` values so the hot continuous-matching path stays allocation-free, and it returns `ok=false` for the domain selectors (`EquippedCreature`, `AllCreaturesExceptTarget`, `OtherCreaturesDefendingPlayerControls`) whose candidate-domain semantics are expressed by `game.GroupReference` and resolved by the reference resolver's `groupMembers`. The effect-selector path also short-circuits to no match when an `Other...` selector has no source permanent, a divergence from target "another" wording that `ExcludeSource` alone cannot express; the reference resolver preserves that divergence for `ExcludeSource` groups. `selection_parity_test.go` characterizes every legacy `TargetPredicate`, condition controls-matching filter, trigger filter, and `EffectSelector` constant against reference oracles to prove the shared matcher is behavior-preserving, and `reference_resolver_test.go` proves `groupMembers(selector.GroupReference())` matches the legacy mass-effect enumeration for every selector.

## Reference resolution

`referenceResolver` (`references.go`) is the internal module that binds a `*game.Game` and the resolving `*game.StackObject` and owns every runtime reference lookup. It is constructed per resolution by `newReferenceResolver(g, obj)` and exposes:

- `object(game.ObjectReference)` — resolves a target-slot, source, attached, linked, or event object to a live `*game.Permanent` or its last-known-information snapshot (`resolvedObjectReference`).
- `player(game.PlayerReference)` — resolves the controller, a target player, or an object's controller/owner, rejecting eliminated players.
- `permanentAt`/`playerAt` — target-slot and sentinel (`TargetIndexController`, `TargetIndexSourcePermanent`) lookups.
- `groupMembers(game.GroupReference)` — enumerates a group's object IDs in battlefield order, owning candidate-domain enumeration (battlefield, attached object, object-controlled), `Selection` matching, and object-reference exclusions that Selection deliberately keeps outside itself.

The free functions `resolveObjectReference`, `resolvePlayerReference`, `resolvePermanentOrLastKnown`, and `targetPermanentObjectID` are thin adapters that delegate to the module, and `effectResolver.permanentAt`/`playerAt` and the mass-effect enumeration in `selectedPermanentIDsForSelector` route through it. The continuous-effect hot path keeps using `selectorSelection` directly and is intentionally not routed through `GroupReference`, so its allocation behavior is unchanged.

## Targeting result semantics

Target enumeration uses an explicit `targetChoiceResult` struct so callers never infer outcome from nil-slice shape. The `kind` field carries one of four states:

- `targetNoTargetsRequired` — the spell or ability has no target specs; the single legal choice is nil (cast with no targets).
- `targetLegalChoicesFound` — at least one legal target combination exists; `choices` contains one entry per combination. Optional specs with no board candidates produce a single nil choice (no targets selected).
- `targetNoLegalChoices` — specs are present and valid but no legal candidates exist on the current board state.
- `targetInvalidSpec` — a spec has an invalid min/max range (e.g. min > max); `err` describes the problem. This represents a card-definition bug rather than a board-state outcome.

The entry points for action enumeration and trigger target selection consume `targetChoiceResult` directly:

- `targetChoicesForSpell` — resolves target specs for a spell given its card def and chosen modes.
- `targetChoicesForAbilityFromSourceObject` — resolves target specs for an ability with an explicit source object ID (used when the source permanent's identity must be excluded via the "another" predicate).
- `targetChoicesForSpecs` — low-level entry point for tests and special cases.

Callers iterate `result.choices` to produce one legal action per target combination. Action enumeration callers (`legalCastActions`, `legalCommanderCastActions`, `legalActivateAbilityActions`, `firstLegalSpellCastChoice`) check `result.kind` before ranging over `result.choices`: `targetInvalidSpec` is an explicit branch with diagnostic `err` context, although current runtime behavior still skips those actions the same way it skips no-legal-target board states. `triggerTargets` returns `(nil, false)` when the result kind is `targetNoLegalChoices` or `targetInvalidSpec`, keeping those triggers off the stack until a board state with legal targets exists.

## Effect resolver

Instruction resolution is structured around `effectResolver` in `effects.go`. The resolver bundles the per-resolution context (`*Engine`, `*game.Game`, `*game.StackObject`, agents array, `*TurnLog`) so primitive handlers do not repeat those parameters.

`effectResolver` exposes convenience methods used by primitive handlers:

- `quantity(q)` — resolves a fixed or dynamic `game.Quantity`.
- `permanentAt(index)` — looks up a target permanent from the stack object's target list, delegating to the reference resolver module.
- `playerAt(index)` — looks up a target player or the instruction controller, delegating to the reference resolver module.

Resolution follows a two-step call chain:

1. `resolveInstruction` checks instruction conditions and result gates, handles optional instructions, and finds the handler registered for the primitive's sealed `PrimitiveKind`.
2. The typed handler in `primitive_handlers.go` performs the action and returns an `effectResolved` outcome.

`effectResolved` captures whether the instruction was accepted, whether it applied, and any computed amount or excess damage. Named results are written to the stack object so later "if you do" and "that much" instructions observe the actual outcome (CR 608.2c).

The positive-`Amount` player-zone form of `MoveCard` implements ordered
hand-to-library placement. It builds one exact-cardinality choice from the
player's current hand, caps the requirement at the available hand size, rejects
duplicate/invalid answers through the shared choice validator, and moves the
selected cards in reverse insertion order so the first selected card remains on
top. Every move uses the normal zone-change replacement/event path and shares a
simultaneous ID.

The `Discard` handler similarly asks the affected player to choose exactly the
required number of distinct cards from their current hand, capped at the number
available. All selected cards move through the normal discard replacement and
event path with one shared simultaneous ID, so draw-then-discard sequences expose
newly drawn cards and emit one `EventCardDiscarded` per card.

The `Pay` handler resolves an explicit payer reference before consulting the
generic payment planner. For an event-player payment tax, the triggering event
stored on the triggered stack object supplies the payer; payment is offered only
when payable, and its published failure result then permits the controller's
separate optional or mandatory benefit. Card draws emit one event per card, so
an opponent drawing multiple cards produces independent payment/consequence
triggers with the correct drawing player. Trigger event data, controller, and
source-card identity remain on the stack object, so this flow survives the source
leaving the battlefield and follows normal APNAP/same-controller trigger
ordering.
For cumulative upkeep, the ordinary triggered-ability sequence first adds one
age counter to the same source object, then materializes its exact fixed mana
cost multiplied by the resulting count. Decline or inability publishes payment
failure and routes sacrifice through the normal zone-change and event helpers.

`Instruction.CardCondition` (a `game.CardSelection`) gates a primitive against a
referenced card before its handler runs: its `Card` names which linked card to
read and its `Selection` is the per-card predicate. Linked reveal sequences use it
to test the revealed card for permanent card types without losing the linked card
ID; a passing
`PutOnBattlefield` creates a fresh permanent object and applies its explicit
recipient as controller. It may publish that object for a linked dynamic amount;
the instruction result records success only when the card actually reaches the
battlefield. A zone-change replacement that diverts the card applies the
replacement destination but publishes no permanent and leaves a success-gated
follow-up, such as Reanimate's mana-value life loss, unapplied.

If a replacement moves a played land to another zone instead of the battlefield,
the play still uses the player's land allowance and emits `EventLandPlayed`,
but no permanent enters. A rejected entry that did not move the card restores
it to its source without spending the allowance.

Damage helpers apply prevention before mutating life totals, counters, marked damage, combat logs, or damage events. Prevention shields track remaining amount and expire with turn duration. Shield counters prevent the next damage event to that permanent and emit `EventDamagePrevented` instead of `EventDamageDealt`. Color-based Protection, represented by `ProtectionKeyword`, prevents damage from matching colored sources and makes those permanents illegal targets for matching spells and abilities both when chosen and when resolved.

Destroy effects use a pre-zone-change replacement hook. If multiple supported replacement effects apply, the engine records deterministic fallback ordering in `Game.ReplacementDecisions`. Shield counters and regeneration shields can replace destruction; regeneration taps the permanent, removes it from combat, and clears marked damage. A `game.Destroy` whose `PreventRegeneration` is set ("Destroy target creature. It can't be regenerated.") bypasses regeneration shields only; indestructibility and shield counters still apply, and state-based destruction is unaffected. Destruction replacement only applies to destroy events; 0 toughness, 0 loyalty, 0 defense, illegal Auras, sacrifice, exile, and bounce still move through their normal zone-change paths.

## Hand-written card implementations

Most cards should be represented declaratively with categorized ability bodies on `CardFace` and typed `game.Primitive` instructions. Cards that need behavior outside the current primitive set may set `CardDef.ImplementationID` and register a matching `CardImplementation` on the `Engine`.

This hook currently covers instant and sorcery spell-effect resolution after normal target re-checking. Permanents, triggered abilities, and activated abilities still resolve through the existing declarative paths. Hand-written implementations receive a `CardContext` instead of `*game.Game`; context methods wrap the same rules helpers used by declarative effects, so custom code participates in draw logging, events, damage prevention, and other mutation-boundary behavior.

## State-based actions

`applyStateBasedActions` loops until stable and panics if state-based actions do not converge. Current checks eliminate players for:

- Life total 0 or less.
- 10 or more poison counters.
- 21 or more commander damage from one commander.
- A failed draw from an empty library (`game.Game.FailedDraws`).

Permanent SBAs handle lethal and deathtouch-marked creature damage, 0 toughness, 0 loyalty planeswalkers, 0 defense battles, illegal Auras, illegal non-Aura attachments, legendary-rule duplicates, +1/+1 and -1/-1 counter cancellation, and tokens ceasing to exist outside the battlefield. Every permanent that dies in one state-based-action pass is moved with one shared simultaneous event ID, so "another creature dies" triggers on a departed source and "one or more creatures die" coalescing see the simultaneous death batch. Permanent death logs record the permanent object ID, source card ID when present, token name when needed, owner/controller, and death reason.

Each pass selects all applicable categories from one pre-pass state before any
mutation, including legend choices and commander-zone decisions. Movement and
destruction replacements are prepared before commitment; duplicate movements
share one actual operation. Newly created conditions belong to the next pass:
an Aura made unattached by its host's death leaves in a later batch. Departure
LKI retains pre-pass characteristics and counters, while simultaneous counter
cancellation affects the counters a counter-retaining card actually carries.
Completed Sagas emit an actual sacrifice fact. Shield counters replace
destruction by an effect, not lethal-damage SBA destruction (CR 122.1c).
Priority and cleanup converge through the same pass operation before granting
priority or resolving triggers.

Player departure is an immediate consequence, not another SBA pass (CR 800.4).
Owned live objects leave the game without ordinary zone replacements or exile
facts; a phased-in departing permanent can still trigger LTB abilities through
`EventObjectLeftGame`. Card definitions remain in the historical registry for
surviving abilities and LKI, but their live zones and incarnations are cleared.
After control grants to the departing player end, non-card stack objects cease
and remaining controlled card spells/permanents use normal replacement-aware
exile. Spell/ability copies and abilities retain their fixed owner across
control changes. `Permanent.Controller` remains the default controller, not an ownership
fallback. Losing the last surviving control effect over a departed-default
object also exiles it at the movement/expiry seam (CR 800.4c).

A departed active player's turn still completes, without decisions from that
player. Next-turn durations bound to a departed seat end when that seat's next
regular or queued extra turn would have begun, without beginning that turn
(CR 800.4j-m). Search-control overrides are disabled in place so nested search
scopes retain their valid unwind boundaries.

## Action builder

All `action.Action` values produced inside the `rules` package must be constructed through the package-local `actionBuild` singleton (`actionBuilderType`). `actionBuild` is the only place in the package that calls `mtg/game/action` constructors directly.

Every builder method calls `Action.Validate()` on the newly-constructed action and panics if validation fails — this catches programming errors (e.g. zero card IDs) at the construction site rather than silently emitting invalid actions.

The action package constructors already copy all slice arguments; the builder provides an additional validation layer without duplicating those copies.

## Payment orchestration

The [shared costed-action procedure](#payment-planner) owns all Engine payment
routes. Use its descriptor and `Engine.PaymentPlanner`, not a route-specific
choice/payment/rollback sequence. `paymentOrch` preserves compatibility helpers
where callers still need them; lower-level planner and characterization tests
can exercise those APIs directly.

`Engine.applyActionWithChoices` validates incoming actions before applying them. Invalid or hand-built actions that do not match the `action.Action` constructor invariants are rejected instead of being applied with zero-valued payloads.

Requests are `payment.SpellRequest`, `payment.AbilityRequest` and
`payment.GenericRequest`, unified by `payment.Request`. The orchestrator remains
package-local.

## Effect resolver

All effect-primitive execution routes through the package-local `effectResolver` struct (`effects.go`). `Engine.resolveEffect` and `Engine.resolveEffectWithChoices` construct an `effectResolver` via `newEffectResolver(e, g, obj, agents, log)` and then call `resolver.resolve(effect)`.

`effectResolver` bundles the five parameters that every effect case previously threaded individually:

```go
type effectResolver struct {
    engine *Engine
    game   *game.Game
    obj    *game.StackObject
    agents [game.NumPlayers]PlayerAgent
    log    *TurnLog
}
```

The `resolve` method contains the full resolution body: condition guards, optional/choice/payment handling, the amount-and-result-remembering defer (CR 608.2c), the unsupported-effect log path, selector-driven mass effects, and the per-type switch covering all current primitives.

This struct is the intended seam for a future effect pipeline: middleware, logging wrappers, cached target lookup, or per-effect handler methods can be introduced here without changing `Engine`'s public resolution entry points.

## Mutation boundaries

`mutations.go` defines the package-local helpers that form the intended mutation boundaries for high-churn `game.Game` state changes. New rules code must route through these helpers rather than calling stack, zone, or event primitives directly.

### Stack push helpers

Costed actions put their announced spell/ability object on the stack through
`Engine.costedAction`, before announcement callbacks or payment. Their commit
step clears `Casting` on the same spell and calls `emitSpellCastEventsWithTargets`
after successful payment; face-specific event characteristics preserve filtered
triggers, while face-down spells record creature type and mana value zero.
This covers priority, free, paid resolution, madness, prepared-copy and
face-down routes. Storm records the prior cast count on the event and copies
the spell (or its LKI) when its trigger resolves, allowing new targets.
Copies of face-down spells use the anonymous creature's copiable values,
including disguise ward, rather than the printed face or face-down status.
They resolve as face-up tokens. Their stack ID identifies the spell without
linking public events, choices or logs to the hidden card.

`pushAbilityToStack(g, obj)` pushes a non-costed ability object and emits its
target events, notably for triggered abilities. Compatibility stack-push helpers
are not an alternative casting/payment procedure.

Delayed triggered abilities with no targets may call `g.Stack.Push` directly (no target events to emit). Spell copies, including those a resolving storm trigger creates, call `g.Stack.Push` directly because copies are silent (no zone-change or cast events).

### Card lookup helper

**`cardInstanceFaceDef(g, cardID, face)`** retrieves a `*CardInstance` and its `*CardDef` face in one call. Returns `(nil, nil, false)` when the card is absent or has no such face. Use this instead of the two-step `GetCardInstance` + `cardFaceDef` pattern in resolution paths where both the card and its face def are needed.

### Existing mutation helpers

The following helpers in `zones.go`, `events.go`, and `payment_apply.go` predate Phase 4 and follow the same boundary convention:

- `createCardPermanentFace` — moves a card to the battlefield and emits `EventZoneChanged` + `EventPermanentEnteredBattlefield`.
- `removePermanentFromBattlefield` — removes a permanent from `g.Battlefield` without events (callers emit events via `emitPermanentLeaveEvents`).
- `movePermanentToZone` — handles replacement effects, commander zone replacement, detachment, and zone-change events for battlefield exits.
- `discardCardFromHand` — moves a card hand→destination with replacement and commander zone replacement, emits `EventZoneChanged` + `EventCardDiscarded`.
- `moveStackCardToGraveyard` — moves a spell from the stack to its destination zone (respecting Flashback exile replacement) with `EventZoneChanged`.
- `moveExiledCardToGraveyard` — moves a card exile→graveyard with `EventZoneChanged`.
- `setPermanentTapped` — sets tapped state and emits `EventPermanentTapped` or `EventPermanentUntapped`.
- `emitEvent` / `emitZoneChangeEvent` — the only two paths that may append to `g.Events`.

### Conventions

- Emit `EventZoneChanged` before the domain-specific event for the same transition (e.g. emit zone change before `EventSpellCast`).
- Do not append directly to `g.Events` outside `emitEvent`.
- Do not call `g.Stack.Push` outside `pushSpellToStack`, `pushAbilityToStack`, or the two explicit exceptions above (delayed triggers and spell copies).

## Scenario fixtures (tests)

Growing-registry tests check exact identities and program admission independently
of gameplay prerequisites. Gameplay tests name their fixtures, establish legal
actions and targets, and assert their specific outcomes; lands are not spells,
and one prepared board cannot make every future card castable. Fallback-policy
tests describe the selected deterministic policy, not a universal rules ordering.
Card conservation counts physical cards, never a spell copy's source provenance.

`scenario_test.go` provides a small fluent builder for rules regression tests. It assembles a specific board, hand, library, graveyard, and life state without scripting a whole game, then exposes the engine so a step or action can be run and the outcome asserted — keeping regressions concise and reproducible.

```go
s := newScenario(t)
bear := s.permanent(game.Player1, scenarioCreature("Grizzly Bears", 2, 2)).
    counter(counter.PlusOnePlusOne, 1).
    damage(2)
s.life(game.Player2, 0)

losses := s.applyStateBasedActions()
// assert on losses, bear.permanent(), or s.game()
```

- State setup: `permanent` (returns a `permanentHandle` with `tapped`/`summoningSick`/`faceDown`/`counter`/`damage`), `hand`, `library`, `graveyard`, `life`, `monarch`.
- Runners: `applyStateBasedActions`, `legalActions`, `resolveTop`; `game()`/`engine()` expose the underlying state for anything else.

See `scenario_example_test.go` for worked examples (lethal damage, counters raising toughness, zero-life loss).

## Package boundaries

`rules` may import `mtg/game` and `mtg/game/action`. It should keep engine internals unexported unless another package genuinely needs them.

The `game` package must remain pure data and should not import `rules`.
