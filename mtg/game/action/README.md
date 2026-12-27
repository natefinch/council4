# action package

`mtg/game/action` defines the data shape for player decisions. Actions are produced by the rules engine, evaluated by agents, and applied back to the game by the rules engine.

This package intentionally contains data types only. It does not decide whether an action is legal and does not mutate game state.

## When to use it

Use this package anywhere code needs to represent a player choice:

- `rules.Engine` returns legal actions to an agent.
- An agent chooses one action from the legal set.
- Game logs record which action a player took.
- Future replay/debug tooling serializes action sequences.

## Design

`Action` is a tagged struct:

```go
act := action.PlayLand(cardID)
switch act.Kind {
case action.ActionPlayLand:
	playLand, ok := act.PlayLandPayload()
	// use playLand.CardID when ok
case action.ActionPass:
	// pass priority
}
```

The top-level `Kind` field says which payload is meaningful. Payloads are grouped by kind (`PlayLandAction`, `CastSpellAction`, etc.) so action data stays explicit without using an interface hierarchy.

Construct actions with the package constructors (`action.CastSpell`, `action.ActivateAbility`, and so on) instead of struct literals. Constructors copy caller-owned slices such as targets, target-count partitions, chosen modes, attackers, and blockers, so later mutation of the input slices cannot change the action. Payloads are stored privately; use the comma-ok payload accessors (`CastSpellPayload`, `DeclareAttackersPayload`, etc.) to read them. Accessors return copied slice fields so callers cannot mutate action-owned slices.

Use `act.Validate()` at package boundaries that accept untrusted or hand-built actions. Validation checks that `Kind` matches the populated payload, unrelated payloads are empty, and required IDs and non-negative choice values are present.

## Current action kinds

- `ActionPass` - pass priority or decline to take an available action.
- `ActionPlayLand` - play a land card from hand.
- `ActionCastSpell` - cast a spell with chosen runtime `game.Target` values.
- `ActionActivateAbility` - activate an ability from a permanent or other source with chosen runtime `game.Target` values and modal choices.
- `ActionSuspendCard` - take the special suspend action from hand.
- `ActionCastFaceDown` - cast a card face-down via Morph or Disguise.
- `ActionTurnFaceUp` - take the special action to turn a face-down permanent face up.
- `ActionDeclareAttackers` - declare attackers as the active player's combat turn-based action.
- `ActionDeclareBlockers` - declare blockers as a defending player's combat turn-based action.
- `ActionEndContinuousEffect` - pay to end a particular live continuous effect as a special action; its payload identifies the effect and its source.

## Package boundaries

`action` imports `mtg/game` for shared domain types such as `AttackDeclaration`, `BlockDeclaration`, and runtime `Target` values. The dependency intentionally points from action data to core game data; `mtg/game` must not import `mtg/game/action`.

The rules engine validates action legality. Agents should normally return one of the legal actions they were given, but the engine still treats returned actions as untrusted input.

Cast-spell actions identify the card to cast, the source zone (`SourceZone`, defaulting to hand), selected printed face (`Face`, defaulting to `game.FaceFront`), chosen targets, chosen modes, X value, and whether Kicker is paid (`KickerPaid`, usually via `action.CastKickedSpell`). Use `action.CastSpellFace` / `action.CastSpellFaceFromZone` when an action intentionally chooses a modal DFC face. `CastFaceDown` is separate because Morph/Disguise uses hidden characteristics and a fixed `{3}` alternative cost. The rules engine currently generates supported casts for simple targeted or untargeted spells, choose-one modal spells, X spells, Kicker spell variants, modal DFC faces, face-down Morph/Disguise casts, and command-zone commander casts.

`TurnFaceUpWithX` announces X for a variable morph cost. `TurnFaceUp` uses
X=0 and still permits other applicable turn-face-up costs, such as a
manifested creature's mana cost.

Activate-ability actions identify the source object, ability index, chosen
targets, chosen modes, and X value. `action.ActivateAbility` builds the common
non-modal form; `action.ActivateAbilityWithModes` locks modal choices into the
action. When selected modes contain target specs whose flattened targets have
ambiguous ownership, `action.ActivateAbilityWithModesAndTargetCounts` preserves
the count for each target spec. The rules engine currently uses them for simple
mana abilities, which resolve immediately, plus Equip and general non-mana
activated abilities, which use the stack.

Declare-attackers actions carry concrete `game.AttackDeclaration` values. The rules engine offers them only during the declare attackers turn-based action, before the declare attackers priority window; they are not normal priority actions. The current generator keeps attack choices compact and filters them through attack restrictions and goad requirements.

Declare-blockers actions carry concrete `game.BlockDeclaration` values. The rules engine offers them only to defending players during the declare blockers turn-based action, before the declare blockers priority window. Multiple blockers can block one attacker, and declaration order becomes the deterministic blocker order used by combat damage assignment.
