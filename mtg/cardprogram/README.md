# Authored Go card programs

`game.Mode.Program` is a data-only `ProgramReference{ID, Version}`. Costs,
targets, triggers and mode selection stay in the ordinary Card Definition.
The Engine resolves the selected mode synchronously through an installed
immutable `cardprogram.Catalog`, using the same rules as declarative cards.
No parser, interpreter, coroutine or copied Go call stack is involved.

## Capability lookup

Start with the rules concept, then inspect the declaration and its behavioral
test. This index includes **declarative** capabilities as well as native Go
operations; needing no Go program is a valid implementation. Follow the
[authoring workflow](../../docs/card-authoring.md) and read the relevant official
rules before designing the card. A row is navigation, not a promise that every
Oracle variant in that family is supported.

| Rules concept / wording | Existing hook | Working example / behavioral evidence | Boundary to check |
| --- | --- | --- | --- |
| Printed costs, targets, modes, timing | [`AbilityContent`, `Mode`, `TargetSpec`](../game/ability.go), ordinary activated/static declarations | [copy spells](../cards/authored/copy_spells.go), [paid spell scenarios](../rules/authored_copy_spells_test.go) | Announcement and target revalidation belong to the Engine, not a resolving callback. |
| "Cast this spell only if you've cast another spell this turn" | [`StaticAbility.CastRestriction`](../game/ability_body.go) with a current-turn `EventHistoryCondition` matching `EventSpellCast` and `TriggerControllerYou` | [Hewed Stone Retainers](../rules/hewed_stone_retainers_test.go), [shared restriction probes](../rules/prior_spell_cast_restriction_test.go) | Requires the would-be caster's earlier spell cast this turn; a countered or unresolved spell counts. It does not grant flash. |
| Power-up | Set `ReduceBySourceManaCostIfEnteredThisTurn` and `ActivateOnlyOnce` on the same [`ActivatedAbility`](../game/ability_body.go); declare its printed activation cost normally | [Power-up Engine scenarios](../rules/power_up_activation_test.go) | The discount uses the current mana cost of that exact battlefield object, not a fixed replacement cost. This operation supports generic and ordinary single-color symbols in that source cost. |
| Firebending mana lasting until end of combat | Ordinary self `EventAttackerDeclared` trigger resolving [`AddMana`](../game/primitive.go) with `ManaColor: mana.R`, `Amount: game.Fixed(N)` and `PersistUntilEndOfCombat: true` | [Combat mana scenarios](../rules/combat_mana_test.go) | Use a normal stack trigger, not a mana ability. The mana is still available during end-of-combat priority and expires before the next phase. |
| "Target creature with power X or less" | [`TargetSpec.PowerAtMostX`](../game/ability.go) alongside the ordinary creature `Selection` | [Killing Glare and Minamo Sightbender Engine scenarios](../rules/target_mana_value_x_test.go) | Compares current battlefield power with the announced X when choosing targets and again on resolution; it is not a filter in the resolving effect. |
| "This creature can block any number of creatures" | `StaticAbility.RuleEffects` with `RuleEffectCanBlockAnyNumber` | [Palace Guard paid-cast and blocking scenario](../rules/palace_guard_test.go), [blocker capacity and requirements](../rules/combat_blockers_test.go) | Removes only the numerical limit; ordinary blocking restrictions and requirements still apply. |
| "Target player ... target cards from their graveyard" | Declare a required single-player `TargetSpec` immediately followed by a graveyard-card spec with `GraveyardOfPreviousTargetPlayer: true` | [Linked graveyard target scenarios](../rules/targets_player_graveyard_test.go) | The Engine ties card targets to the announced player on announcement, retargeting and resolution. A player becoming illegal does not by itself invalidate the card targets. If the effect makes that player act, return without acting when the player target is illegal. |
| "Two target creature cards that share a creature type from your graveyard" | On one `TargetSpec`, set `MinTargets: 2`, `MaxTargets: 2`, `Allow: TargetAllowCard`, `TargetZone: zone.Graveyard`, and `ShareCreatureSubtype: true`; use `Selection` to require `types.Creature` and `ControllerYou` | [Shared subtype scenarios](../rules/targets_shared_subtype_test.go) | Engine validates the pair on announcement and when targets change. At resolution a departed card is illegal, but its effective subtypes as it left still determine whether the surviving card shares a creature type. Use `View().TargetCards()` and `MoveCards` to move the still-legal targets together. |
| "If an opponent controls an Island and you control a Mountain, you may cast this spell without paying its mana cost" | [`cost.Alternative.Conditions`](../game/cost/additional.go) with one `AlternativePredicate` per requirement and a present empty `ManaCost` | [conditional alternative-cost Engine scenarios](../rules/conditional_alternative_cost_test.go) | All predicates must hold at casting. Use the actual caster and current effective controllers/subtypes; the opponent need not control the spell's target. The predicates do not grant permission to cast from another zone or change mana value. |
| "You may exile a [color] card with mana value X from your hand rather than pay this spell's mana cost" | [`cost.Alternative`](../game/cost/additional.go) with `AdditionalExile`, `Source: zone.Hand`, `Amount: 1`, `MatchCardColor`, `CardColor` and `ManaValueEqualsX` | [exact-mana-value pitch scenarios](../rules/payment_exact_exile_test.go) | X is announced for the spell. Exile exactly one matching card, even for X = 0. X symbols in a pitched card's own mana cost contribute zero. Do not combine with `AmountFromX` or `TotalManaValueAtLeast`. |
| Surge | [`cost.Alternative`](../game/cost/additional.go) with the Surge mana cost and `AlternativeConditionYourTeamCastSpellThisTurn` | [Surge Engine scenarios](../rules/jwar_isle_avenger_surge_test.go) | In free-for-all, only the caster's earlier completed casts this turn qualify (including spells that are still on the stack or were countered). Team games aren't modeled. |
| Harmonize | Put [`cost.HarmonizeAlternative`](../game/cost/additional.go) in the face's `AlternativeCosts` | [Harmonize Engine scenarios](../rules/harmonize_test.go) | This declaration supplies the graveyard permission and stack exit replacement. The caster may decline or choose one untapped creature they control. The engine locks a generic reduction from that creature's effective power and taps that same creature during payment. Do not add a separate reduction or tap cost. |
| A target required only when a declared alternative is selected (e.g. Awaken) | Set `TargetSpec.AlternativeCost` to the one-based index in that face's `AlternativeCosts`; check `ctx.View().Source().AlternativeCost` before performing the corresponding effect | [alternative-cost target scenarios](../rules/cast_branch_target_gate_test.go) | The normal and externally substituted cost branches do not activate that target. Stack copies inherit the choice; a copy of a card being cast makes its own choice. |
| "Whenever you commit a crime" | [`EventCrimeCommitted`, `TriggerPlayerYou`](../game/event.go), ordinary triggered abilities | [crime event scenarios](../rules/commit_crime_test.go), [Marchesa scenarios](../rules/marchesa_dealer_of_death_test.go) | A crime occurs when a spell or ability is put on the stack, once per announcement. Include spells, activated and triggered abilities; copies and later target changes don't create or undo the crime. |
| "Put a counter on each of up to N target creatures"; proliferate | [`AddCounter`](../game/primitive.go) with [`AllTargetPermanentsReference`](../game/reference.go); [`Proliferate`](../game/primitive.go) | [Unbounded Potential](../rules/unbounded_potential_test.go), [proliferate scenarios](../rules/proliferate_test.go) | Put counters on the still-legal targets together. Proliferate does not target; the resolving controller chooses any number of eligible permanents and players, then adds one counter of each existing kind to each. |
| "You get {TK}, then you may put a sticker on a nonland permanent you own" | Execute [`AddPlayerCounter`](../game/primitive.go) with `counter.Ticket`, then call [`Context.PutSticker`](context.go) with `BattlefieldGroup(Selection{ExcludedTypes: []types.Card{types.Land}})` | [Unfinity sticker placement](../rules/stickers_test.go) | The recipient is chosen at resolution, not targeted. `PutSticker` checks ownership, unused slots, and current affordability. Supply printed sheet definitions in [`PlayerConfig.Stickers`](../game/sticker.go); a zero setup opts out. Stickers follow physical cards through public zones but aren't copied. |
| Bloodthirst X | [`game.BloodthirstXReplacement`](../game/ability_body.go) in `ReplacementAbilities` | [Bloodthirst X scenarios](../rules/bloodthirst_x_test.go) | At entry, sum actual damage dealt this turn to the entering permanent's controller's opponents. Combat and noncombat damage count even without life loss. This is not cast-time X. |
| "That player controls" on a trigger | [`Selection.ControlledByEventPlayer`](../game/selection.go) | [Garland scenarios](../rules/garland_royal_kidnapper_test.go), [damaged-player targeting](../rules/damaged_player_target_test.go) | Keep the ability controller as chooser; match and recheck the captured event player, not any opponent. |
| "Cast this spell only during an opponent's turn. … target permanent that player controls" | [`TargetSpec.ControlledByActivePlayer`](../game/ability.go) and `StaticAbility.CastRestriction` with `Condition{OpponentTurn: true}` | [active-player target scenarios](../rules/active_player_targets_test.go) | The target's current controller must be the active player when chosen and on resolution. The separate cast restriction bars casting on your own turn; it does not restrict putting an uncast copy on the stack. |
| "Target ... of that player's choice" on a trigger | [`TriggeredAbility.TargetsChosenByEventPlayer`](../game/ability_body.go) | [Upkeep target choice](../rules/trigger_target_chooser_test.go) | The captured event player chooses during stack preparation. The ability controller still determines target legality (including hexproof). Use `ControlledByEventPlayer` separately if the target must be controlled by that player. |
| "Defending player controls" | [`Selection.ControlledByDefendingPlayer`](../game/selection.go) | [Spear of Bashenga](../rules/the_spear_of_bashenga_test.go) | Attack events distinguish the attacker from the defending player. |
| "The next N damage that would be dealt to this creature this turn is dealt to target creature you control instead" | [`PreventDamage`](../game/primitive.go) with `Amount: Fixed(N)`, `Object: SourcePermanentReference()`, `Redirect: DamageRedirectToObject`, and `RedirectObject: TargetPermanentReference(0)` | [Fixed-amount redirect scenarios](../rules/prevent_next_source_redirect_test.go) | Leave `All` and `OneShot` unset. The ability targets normally; the shield does not choose a damage source until damage from multiple sources would occur simultaneously. Only the redirected share changes recipient. It combines with other simultaneous damage from the same source to its final recipient before damage triggers are captured. |
| "Prevent the next N damage this turn to any number of targets, divided as you choose" | On the spell's [`TargetSpec`](../game/ability.go), set `DamageDivision: N`, `MinTargets: 0`, `MaxTargets: N` and the normal any-target selection. Execute [`PreventDamage`](../game/primitive.go) with `Divided: true`, `AnyTarget: AnyTargetDamageRecipient(specIndex)` and no `Amount`. | [Announcement and prevention scenarios](../rules/damage_allocation_test.go) | The spec index includes shared and inactive gated specs, then the current mode's local specs. The Engine records the split during casting, copies it by slot, and creates shields only for still-legal targets. For dealt damage use `Damage{Divided: true, Amount: Fixed(N), Recipient: AnyTargetDamageRecipient(specIndex)}` with the same declaration. Do not ask at resolution. |
| "All damage that would be dealt to you is dealt to this creature instead" | Static [`RuleEffectRedirectDamageToSource`](../game/cost_modifier.go) with `AffectedPlayer: PlayerYou` | [Protector of the Crown and Earthquake](../rules/damage_redirect_test.go) | This changes the recipient, not the source or combat status. After damage replacement and prevention, redirected damage combines with simultaneous damage from that source to the same recipient before damage triggers are captured. Assignment totals remain separate. |
| "Prevent all combat damage that would be dealt to and dealt by enchanted creature" | [`game.CombatDamagePreventionToOrByAttachedReplacement`](../game/ability_body.go) in `ReplacementAbilities` | [Aura combat prevention scenario](../rules/aura_combat_damage_prevention_test.go) | One continuous prevention follows the Aura's current attachment, matching its exact object as either the source or recipient. Other creatures' damage to other recipients and all noncombat damage are unaffected. |
| "Creatures banded with it/this creature"; "damage Deserts would deal" | [`Selection.BandedWithSource`](../game/selection.go) in groups, statics and [`ReplacementEffect.DamageRecipientSelection`/`DamageSourceSelection`](../game/replacement.go) | [band trigger, activated grant and Desert prevention scenarios](../rules/banded_with_relation_test.go) | Reads the public attacking-band record: other current members only, never the source; nothing outside combat or without a band. Resolving grants fix their members (CR 611.2c); statics and preventions re-read it, so a creature removed from combat drops out. Bands survive losing banding (CR 702.22e). Not a trigger-subject predicate. "Bands with other [quality]" is the separate [`game.BandsWithOtherStaticAbility`](../game/keyword.go) keyword ([scenarios](../rules/combat_bands_with_other_test.go)). |
| Intervening "if", distinct card types, event history | [`TriggerCondition.InterveningCondition`](../game/ability.go), [`Condition`](../game/condition.go) | [intervening-if tests](../rules/triggers_interveningif_test.go) | Conditions that govern triggering must also recheck on resolution. Inspect the complete aggregate/selection declarations. |
| Compare players' life, hand size, lands, or creatures | [`PlayerComparison`](../game/player_comparison.go) in `Condition.PlayerComparison` or `TriggerPattern.AttackComparison`; `UniqueLeaderReference`, `Context.ChooseLeadingPlayer`, `LifeExtremumAmount`, `SetAllLifeTotals` | [comparison Engine scenarios](../rules/player_comparison_test.go) | Only living players count. Use a trigger filter for an attack-time check, an intervening condition to check twice, or an instruction condition for a live resolution check. A unique reference cannot bind on a tie; `ChooseLeadingPlayer` asks the resolving controller only on ties. Setting all life totals uses simultaneous life gain/loss. |
| Resolve an event player or current target controller | [`EventPlayerReference`, `ObjectControllerReference`](../game/reference.go), `View().Player` | [Nim Deathmantle](../cards/authored/nim_deathmantle.go), [lifetime tests](../rules/authored_lifetime_test.go) | Historical identity, current controller, owner, payer and decision maker are different concepts. |
| Optional resolving payment, including mana and life | [`Pay`, `ResolutionPayment`](../game/primitive.go) through `Execute` | [Nim Deathmantle](../cards/authored/nim_deathmantle.go), [resolving-payment tests](../rules/resolution_payment_energy_test.go) | Use one Engine payment for a combined cost; ask a choice only after legality/affordability is established. |
| Buyback additional cost / successful-resolution hand replacement | [`BuybackKeyword`](../game/keyword.go), Engine payment options and stack destination replacements | [production Reiterate, Allay, and Capsize scenarios](../rules/buyback_interaction_test.go), [Engine proving fixture](../rules/buyback_test.go), [locked payment totals](../rules/payment/buyback_test.go) | One parameterized static keyword on an instant/sorcery, without buyback-specific X. Normal and buyback payment choices combine with other costs before taxes/reductions. Countered/all-illegal spells do not return. Copies inherit the announcement and payment subjects but never move a physical card. Graveyard redirects compete normally; Flashback still exiles. The bounded #170 Engine prerequisite is now exercised by production-card scenarios; this does not add generalized recasting or compiler support. |
| Conspire optional tap cost and self-cast copy | [`game.ConspireStaticBody`](../game/ability.go) in `CardFace.StaticAbilities` | [Engine Conspire scenarios](../rules/conspire_test.go) | Declaring the keyword handles both halves; do not add a separate card-level copy trigger. The payable branch taps two distinct untapped creatures you control that each share a color with the spell. Copies inherit the paid decision without being cast. |
| Assist shared generic mana payment | [`game.AssistStaticBody`](../game/ability.go) in `CardFace.StaticAbilities` | [Bring Down Engine probe](../rules/bring_down_assist_test.go), [Assist routes](../rules/assist_test.go) | After targets and the total cost are locked, the caster may invite one other player. The helper can activate mana abilities before the caster and may pay only generic mana. Cast availability forecasts eligible public mana; deterministic fallback follows the witnessed activation costs and outputs for each payer. Private sources are available to the invited helper in their own mana window. Do not implement it as a reduction or a resolving effect. |
| Kicker payment count from a spell-cast trigger | [`DynamicAmountEventSpellTimesKicked`](../game/dynamic_amount.go), `TriggerPattern.RequireKickerPaid`, `EventStackObjectReference` | [Engine cast-payment scenarios](../rules/cast_kicker_count_test.go) | Reads the triggering spell's paid count, not the resolving ability's. A `CopyStackObject` can use it in `DynamicCount`; set `UseTriggerSpellLKI` to copy even if the cast spell has left the stack. This does not declare a non-kicker cost. |
| Replicate | [`game.ReplicateKeyword`](../game/keyword.go), `action.CastSpellAction.ReplicateCounts` | [Engine Replicate scenarios](../rules/replicate_test.go) | Declare each fixed mana cost in the spell face's `StaticAbilities`; the Engine supplies the cast trigger and makes retargetable copies. Exact cast announcements give one count per declared instance, in declaration order; omit the list to decline all. Do not declare a separate trigger or use Kicker. |
| "Look at the top N; put one in hand and the rest in your graveyard" | [`Dig`](../game/primitive.go), gated by `Pay` when payment is optional | [dig scenarios](../rules/effects_dig_test.go), [Marchesa scenarios](../rules/marchesa_dealer_of_death_test.go) | `Dig` keeps the look private unless `Reveal` is set, chooses among available cards, and routes any unchosen cards to the graveyard; a short library is handled by the shared operation. |
| Scry; "each opponent may scry" | [`Scry`](../game/primitive.go), `GroupOfferMemberReference` with [`Instruction.OptionalActorGroup` or `ForEachPlayerGroup`](../game/instruction.go) | [Myr Custodian](../cards/authored/myr_custodian.go), [private choices/replay](../rules/scry_privacy_test.go), [simultaneous scry](../rules/scry_group_test.go) | Single, partition and top/bottom ordering requests keep identities with the deciding agent, not returned logs. Group-member scry gathers participation first, then private APNAP choices, then simultaneous placement/events. `ChoiceRequest.ScryDecisions` exposes earlier public participation and placement counts, never identities/order. Other group primitives retain their existing semantics. |
| "Each opponent sacrifices a creature with the greatest power among creatures they control" | [`SacrificePermanents`](../game/primitive.go) with `Extremum` | [greatest-power edict scenarios](../rules/greatest_power_edict_test.go) | Each player's pool is their own matching permanents tied for the greatest signed effective value; an unsacrificeable greatest leaves nothing. APNAP choices expose earlier choices through `ChoiceRequest.SacrificeDecisions`, then one simultaneous sacrifice; `Outcome.Objects` carry last-known power. |
| "Each opponent sacrifices a permanent of their choice unless they pay {N}" | [`SacrificePermanents`](../game/primitive.go) with `PlayerGroup: OpponentsReference()`, `Amount: Fixed(1)`, and `UnlessPaysGenericMana: N` | [payment and simultaneous edict scenarios](../rules/group_sacrifice_unless_pay_test.go) | Offer each opponent payment in APNAP order during resolution. `ChoiceRequest.PaymentDecisions` shows earlier payment outcomes and the full set when nonpayers choose what to sacrifice. Nonpayers choose in APNAP order, then all chosen permanents are sacrificed in one batch. Leave `Selection` unset for any permanent. |
| "Clash with an opponent. If you win, …" (CR 701.30) | `Context.Clash` returning [`ClashResult`](context.go) | [Research the Deep, Pulling Teeth and Oaken Brawler proving scenarios](../rules/card_program_clash_test.go) | The controller chooses among living opponents (one is used unasked); both top cards are revealed publicly, then APNAP top/bottom choices see every revealed card and earlier placements through `ChoiceRequest.ClashDecisions`, then the cards move together. Every later decision in the same resolving effect, by any player, sees each clash's reveals and final placements through `ChoiceRequest.ClashDecisions` and `PlayerObservation.ClashReveals` (CR 701.20a); they end with the effect. An empty library reveals nothing and is not a draw. Only a strictly highest library mana value wins; ties and no reveals have no winner. "Whenever you clash" / "clash and win" triggers use `EventClashed` with `RequireClashWon`, reading `Source().EventClash` ([Rebellion of the Flamekin and Sylvan Echoes proving scenarios](../rules/card_program_clash_trigger_test.go)). |
| "Target opponent reveals their hand. You choose a nonland card from it. Exile that card."; "... a nonland card from it or a card from their graveyard"; "exile all <filter> cards from that player's hand and graveyard"; "That player exiles a card from it, then you exile a card from it. Repeat this process ..." (CR 701.20) | `Context.RevealHand` with [`HandReveal`](context.go), then `MoveCards` of `HandRevealResult.Chosen` | [Castigate, Appetite for Brains, Severance Priest, Soul Search, Agonizing Remorse, Thought Distortion and Struggle for Sanity proving scenarios](../rules/card_program_reveal_hand_test.go) | Every card in the hand gets a public announcement `EventCardRevealed` that every player's `PlayerObservation.AnnouncedCards` keeps, whether or not a choice follows, and every player's `PlayerObservation.HandOf` shows the hand until the choice is made. An asked choice's `ChoiceRequest.RevealedCards` (and its public log entry) lists the whole revealed hand, nonmatching cards included. These public records, the revealed `HandOf` views and the choice's option cards carry characteristics but no card instance ID for players who can't otherwise see the hand, so a revealed card can't be tracked into a later hidden object such as a face-down foretold card (CR 406.3); the chooser picks by option index. The source's controller then makes one public choice among cards matching `Filter`: a mandatory choice takes all matches unasked when no more than `Max` match, and nothing when none match; `Optional` allows none; `All` takes every match unasked. `Graveyard` adds the revealed player's graveyard cards matching its own filter to the same choice; those options are public cards (CR 400.2) and keep their identities, and labels name each option's zone. Cards stay where they are (CR 701.20b); `Revealed`, `Matching`, `GraveyardMatching` and `Chosen` (hand matches first) are handles for one later placement, which moves hand and graveyard cards in one simultaneous event, and `MoveCards` arrival handles carry the exiled card's info for follow-ups. `Chooser` makes another player (such as the revealing player) the chooser while `Filter` stays relative to the source's controller; `KeepRevealed` keeps the hand shown to every player until the program finishes or a later reveal finds it empty (so cards then returned to it stay hidden), and later `RevealHand` calls for that hand continue the same reveal without re-announcing its cards, so a program loops Struggle for Sanity's alternating exile choices from one revealed hand. Cast-from-exile grants are not part of this operation. |
| "Exile that card. When this leaves the battlefield, return the exiled card to its owner's hand" / "the exiled card's owner creates …" (CR 607.1-3); "exile that card until this leaves the battlefield" (CR 610.3) | `MoveCards` exile placement with `CardPlacement.PublishLinkedProducer` (declared in the enters ability body's `LinkedProducers`), read by the leaves ability with `Context.LinkedExiledCards`; or `CardPlacement.UntilSourceLeaves` for hand handles | [Tidehollow Sculler, Severance Priest, Brain Maggot and Kitesail Freebooter proving scenarios](../rules/card_program_linked_hand_exile_test.go) | The linked set belongs to the original source occurrence, so an enters ability that resolves after its source left still publishes (indefinite exile) and a later incarnation can't read it. `LinkedExiledCards` returns only linked cards still in exile as the same face-up objects (CR 400.7, 607.2a), with their current characteristics and `Owner`, as handles for one later `MoveCards`; sum every returned card for a CR 607.3 variable. `UntilSourceLeaves` moves nothing when the source already left (CR 610.3a-b); otherwise the cards return to their owners' hands immediately after the source leaves, as one simultaneous event without the stack. A spell, an undeclared producer, or an until placement outside exile or of non-hand handles fails explicitly. |
| "Each player chooses N <permanents> they control, then sacrifices the rest" (exactly or up to N), or any number with total power at most N | [`KeepPermanents`](../game/primitive.go), `MaxTotalPower` for the power-bounded form | [keep scenarios](../rules/keep_permanents_test.go) | Each player's pool is their own matching permanents. APNAP choices expose earlier kept identities through `ChoiceRequest.KeepDecisions`; a count-based player with no more than N keeps everything unasked unless `UpTo` lets them keep fewer. Power-bounded choices use current signed power, including negative power, and can keep none. Unkept permanents are sacrificed in one simultaneous batch (indestructible ones too); can't-be-sacrificed permanents stay. `Outcome.Objects` carry the sacrificed permanents' last-known information. Fewest-count equalization uses the row below. |
| "Each opponent chooses a creature card in their graveyard. Put those cards onto the battlefield under your control"; "each player puts a creature card from their graveyard onto the battlefield" | [`ChooseFromZone.Choosers`](../game/choose_from_zone.go) with `Riders.EntryController` or `Riders.UnderOwnerControl` | [group zone-choice scenarios](../rules/group_choose_from_zone_test.go) | Each group member chooses from their own zone in APNAP order; a member with no matching card chooses nothing. Later choosers see earlier choices through `ChoiceRequest.ZoneChoiceDecisions` (card identities from a public zone, only counts from a hidden one, whose decisions are never recorded in the public log). Every chosen card then moves together as one simultaneous event (battlefield entry is one batch), under the chooser unless a rider names another controller, and `PublishLinked` remembers the whole set. Do not wrap `ChooseFromZone` in `ForEachPlayerGroup`. |
| Balance-style equalization: "a number ... equal to the number ... controlled by the player who controls the fewest"; "discard cards the same way" | `KeepPermanents.Keep` from [`DynamicAmountFewestPermanentsControlled`](../game/dynamic_amount.go); [`Discard.KeepInHand`](../game/primitive.go) with `DynamicAmountFewestCardsInHand` | [Balance, Balancing Act and Restore Balance scenarios](../rules/balance_equalization_test.go) | Each step counts every non-eliminated player (one with none counts as zero) as that instruction resolves, so later steps see earlier sacrifices and discards (a land creature sacrificed as a land is gone). A nil `Selection` counts all permanents. `KeepInHand` treats `Amount` as the cards each player keeps: APNAP players privately choose the rest with no earlier choice revealed, then all discards are one simultaneous batch. |
| Destroy, then act on what actually moved | `Context.Destroy`, [`Departure.Cards`](context.go) | [Terastodon](../cards/authored/terastodon.go), [arrival composition](../rules/card_program_arrivals_test.go) | Use actual destination and minted public-arrival handles. Protected creatures, tokens and unrelated graveyard cards are not returns. |
| "Choose a card put into a graveyard this way" | `Destroy` receipts, `Ask`, `MoveCards` | [paid destruction/choice/reanimation composition and clones](../rules/card_program_arrivals_test.go) | Choices use normal Engine requests; do not turn arbitrary snapshots into movement authority. |
| Return actual cards with a controller/type/color/counter modification | [`CardPlacement`](context.go) with `Recipient`, `ContinuousEffects`, `EntryCounters`, `EntryTapped` | [modified simultaneous entry](../rules/card_program_arrivals_test.go) | One modified battlefield placement contains the entire simultaneous batch; all handles must belong to this invocation. Entry changes use the shared pre-entry path. |
| Public graveyard/exile targets | `View().TargetCards()`, `MoveCards` | [numeric target spells](../cards/authored/numeric_targets.go), [real target scenarios](../rules/numeric_target_cards_test.go) | Handles are exact incarnations. A card that leaves and returns is not the old target. |
| Revealed or private library search | `Context.Search` for revealed handles; declarative [`Search`](../game/primitive.go) for private placement | [qualified/private tutors](../cards/authored/production_tutors.go), [private-search scenarios](../rules/production_private_tutors_test.go) | Do not reveal a private find to obtain a handle. Unrestricted mandatory finds differ from qualified fail-to-find. |
| "Search your library for N cards, exile them, then shuffle." (CR 701.23d–e, 701.24a, 406.3) | [`Search`](../game/primitive.go) in an instruction sequence or `Context.Execute`, with `Amount: game.Fixed(N)`, `SourceZone: zone.Library`, `Destination: zone.Exile` | [printed plays and replacement scenarios](../rules/search_face_up_exile_test.go) | An unrestricted search requires N cards or all that are available. No reveal or linked result is needed: the selected cards move together to face-up exile, subject to replacements, then the library is shuffled. |
| Copy a spell/ability or choose new targets | `Context.Copy`, [`CopyStackObject`](../game/primitive.go) | [copy spells](../cards/authored/copy_spells.go), [copy scenarios](../rules/authored_copy_spells_test.go) | Copies are not casts; preserve modes, X, illegal targets that may be retained, and recorded choices. |
| Create tokens together, including for multiple players | `CreateTokens` and [`CreateToken`](../game/primitive.go) | [removal/token spells](../cards/authored/removal_token_spells.go), [replacement scenarios](../rules/removal_token_spells_test.go) | Token/entry replacements and simultaneous cohorts are Engine-owned; do not loop independently completed batches. |
| "Empower Jace N" (CR 701.71a) | [`EmpowerJace`](../game/primitive.go) | [empower Jace scenarios](../rules/empower_jace_test.go) | Creates the predefined blue 0-loyalty Jace planeswalker token only when the controller controls no Jace planeswalker token, then puts N loyalty counters on a chosen one in the same resolution (no state-based check in between). Nontoken Jace planeswalkers neither receive counters nor stop creation; token copies of a Jace planeswalker count. Several tokens ask the controller. |
| Exchange control | `Context.Exchange` | [Gilded Drake](../cards/authored/gilded_drake.go), [choice-program scenarios](../rules/authored_choices_program_test.go) | Exchange is all-or-nothing and uses current effective controllers. |
| "Exiled with this" across different activations | [`MoveCard.PublishLinkedProducer`, `AbilityContent.LinkedProducers`](../game/primitive.go), original-source linked battlefield sources | [Worldgorger Dragon](../cards/authored/worldgorger_dragon.go), [linked-producer scenarios](../rules/linked_producer_test.go) | State is owned by the original source occurrence, not a mutable program closure or physical-card ID. |
| Return only matching linked exiles with entry changes | [`PutOnBattlefield.Selection`](../game/primitive.go), original-source sources, existing `ContinuousEffects`/`Recipient`/`EntryCounters` | [Ghost Vacuum operation composition](../rules/linked_producer_ghost_vacuum_test.go) | Filter each current linked card; do not use a whole-instruction gate as a per-card filter. Only noncontextual card predicates are supported here; unreturned cards retain their exact link. |
| "When that creature dies this turn, …" | [`CreateDelayedTrigger`](../game/primitive.go) with `TriggerPattern.DyingObjectCaptured`, [`DelayedTriggerDef.CapturedDyingObject`](../game/duration.go) and `DelayedWindowThisTurn`; content reads the dead object through `EventPermanentReference`/`CardReferenceEvent` | [spell, attack-trigger, activated and program scenarios](../rules/delayed_dies_this_turn_test.go), [Fight for the Throne](../rules/fight_for_the_throne_test.go) | Resolution only schedules; nothing happens immediately. The binding is that exact object: other deaths, leaving without dying, a later turn, or an illegal target do not fire it. "Its controller"/"its power" use last-known information; the dead card returned is a new object. |
| Blitz | Declare [`cost.BlitzAlternative`](../game/cost/additional.go) in `AlternativeCosts` and [`game.BlitzStaticAbility`](../game/mechanic_template.go) in `StaticAbilities` on the same face | [Blitz payment and permanent scenarios](../rules/blitz_test.go) | Paying Blitz gives the permanent immediate haste and its own dies trigger. Resolution schedules the next-end-step sacrifice separately, bound to that object. Stack copies keep the cost choice; copies of a permanent do not. |
| Warp | Declare [`cost.WarpAlternative`](../game/cost/additional.go) in `AlternativeCosts` on the cast face | [Warp casting and exile scenarios](../rules/warp_test.go) | The alternative cost is available only from hand. The resolving spell schedules exile of the resulting permanent at the next end step; only its owner can cast the card exiled this way, using ordinary timing and costs starting on a later turn. |
| "When it leaves" versus "until it leaves" | Existing [`LinkedKey`, `LinkedProducerKey`](../game/primitive.go), delayed declarations; [`MovePermanent.UntilSourceLeaves`](../game/primitive_move_permanent.go) | [Worldgorger and Nim](../rules/authored_lifetime_test.go), [delayed programs](../rules/authored_delayed_program_test.go), [until-source-leaves](../rules/until_source_leaves_test.go) | CR 607 linked triggers and CR 610.3 durations have different order/lifetime behavior. |
| "Creatures lose abilities", base P/T, colors or types | [`StaticAbility`](../game/ability_body.go), [`ContinuousEffect`](../game/continuous.go), `ApplyContinuous` | [Humility/Opalescence](../cards/authored/humility_opalescence.go), [layer scenarios](../rules/humility_opalescence_test.go) | Static groups stay live; resolving characteristic effects snapshot their recipients. Check timestamps, dependencies and additive versus replacing fields. |
| "Sacrifice those creatures at the beginning of the next end step" | `ApplyContinuous` with effect groups or `PutOnBattlefield.Sources`, `PublishLinked`, `DelayedTriggerDef.CapturedObjectGroup` | [Group capture scenarios](../rules/delayed_sacrifice_group_test.go) | Capture the distinct affected or newly entered objects when scheduling. Use `Sacrifice{Group: game.CapturedObjectsGroup()}` at resolution, not a fresh selection. |
| "You may pay {W} to end this effect" on a resolving battlefield activation | [`ApplyContinuous`](../game/primitive.go) on `SourcePermanentReference()` with `EndCost`; use `RemoveResolvingAbility` when it loses that activation | [Quickening Licid Engine scenario](../rules/end_continuous_effect_test.go) | Declare the relevant layers in one operation, e.g. becoming an Aura and gaining the Enchant static, then use `Attach`. The resolving ability's controller can pay to end that application at priority without using the stack. |
| "Your maximum hand size is reduced by N" | Battlefield [`StaticAbility.RuleEffects`](../game/ability_body.go) with [`RuleEffectReduceMaximumHandSize`](../game/cost_modifier.go), `AffectedPlayer: game.PlayerYou`, and `MaximumHandSizeAmount: N` | [Cleanup scenarios](../rules/maximum_hand_size_test.go) | Cleanup applies reductions, fixed limits (`RuleEffectSetMaximumHandSize`), and no maximum in timestamp order (CR 613.11). A reduction can't make a finite limit negative or make an unlimited hand finite. |
| "Target spell or permanent becomes [color]" | [`ApplyContinuous`](../game/primitive.go) with `TargetObjectReference` and `LayerColor` | [Resolving spell color scenarios](../rules/spell_color_effects_test.go) | Bind the effect to the chosen object, not the card. Rechecks use the spell's effective color. The change is not copied and follows a resolving permanent spell to the permanent it becomes. |
| "Until your next turn", unblockability, goad | [`ApplyRule`, `Goad`](../game/primitive.go), [`EffectDuration`](../game/duration.go) | [goad attack tests](../rules/goaded_subject_attack_test.go) | Goad and can't-be-blocked are not ordinary granted abilities. Duration is tied to the creating effect's controller. |
| Replace an individual draw | [`ReplacementEffect.Program`](../game/replacement.go) with inspectable applicability | [Abundance](../cards/authored/abundance.go), [draw replacement tests](../rules/draw_replacement_program_test.go) | This program seam is for individual draws, not arbitrary replacement categories; preserve lineage and first-actual-draw rules. |
| Spell self-exile / return to hand / shuffle away | [`MoveResolvingSpell`](../game/primitive.go) | [stack resolution](../rules/stack.go), [self-shuffle scenarios](../rules/self_shuffle_into_library_test.go) | Use the resolving-spell operation, not `MoveCard` pretending a popped resolving spell is in a player zone. Copies have no physical card to move. |
| Cast while searching / graveyard play permission | Inspectable static permissions | [Panglacial Wurm](../cards/authored/panglacial_wurm.go), [Muldrotha](../cards/authored/muldrotha.go), [search scenarios](../rules/panglacial_wurm_test.go) | Authorization, mana-payment windows and usage records are not ordinary priority or card-owned state. |
| Commander choices, replacements, identity and simultaneous moves | [shared zone transition machinery](../rules/README.md#shared-zone-transitions) via Engine operations | [cross-operation movement contracts](../rules/zone_movement_contract_test.go), [lifecycle scenarios](../rules/zone_movement_lifecycle_test.go) | No card-specific commander logic or immediate SBA inside resolution. Library reorders are not zone changes. |
| "If a creature dealt damage by this creature this turn would die, exile it instead" | Add [`DamagedCreatureDeathExileReplacement`](../game/ability_body.go) to the face's `ReplacementAbilities` | [combat, activated damage, and history scenarios](../rules/source_damage_death_replacement_test.go) | Matches actual current-turn damage between those battlefield objects. The source must still supply the ability as the move is replaced; it can leave in the same cohort, but damage from an earlier incarnation does not count. Do not use a damage or dies trigger. |
| "Deals N damage to each creature. If a creature dealt damage this way would die this turn, exile it instead" | Execute [`game.Damage`](../game/primitive.go) with a `GroupDamageRecipient` and `ExileDamagedCreaturesThisTurn: true` | [Group damage and death replacement scenarios](../rules/group_damage_death_exile_test.go) | One replacement covers the creatures actually dealt positive damage by that operation, after prevention and redirection. It applies before lethal-damage state-based actions, follows only those battlefield objects until cleanup, and does not rely on the spell remaining on the stack. This option is not for chosen-target groups. |
| Explicit identity/program/evidence admission | [`cardset.Entry`](../cards/cardset/cardset.go), checked registry | [verification admission tests](../cards/verification_registry_test.go) | New authored identities need explicit card-specific `Verification`; a string alone does not prove rules correctness. |

If a concept is not obvious here, use symbol lookup on the linked type, read its
**complete** declaration, then follow the Engine implementation and tests.
Do not infer absence from one truncated read or a guessed identifier. Before
declaring a blocker, check for an existing canonical issue and establish the
actual missing behavior as described in the authoring guide.

For the phasing keyword, add [`game.PhasingStaticBody`](../game/ability.go) to
the face's `StaticAbilities`. The Engine handles both directions simultaneously
before untapping. Use `game.PhaseOut` instead when a resolving spell or ability
instructs a permanent to phase out.

## An ordinary body

```go
var drawThree = game.ProgramReference{
    ID: "oracle-uuid/spell/0",
    Version: "1",
}

func resolveDrawThree(ctx cardprogram.Context) error {
    outcome, err := ctx.Execute(game.Draw{
        Amount: game.Fixed(3),
        Player: game.TargetPlayerReference(0),
    })
    if err != nil {
        return err
    }
    // Ordinary Go may branch on actual outcomes or keep local variables.
    // Draw's scalar receipt is not exposed as a universal mutation count.
    _ = outcome
    return nil
}
```

Declare the target in `game.Mode.Targets` and bind its `Program` instead of a
`Sequence`. A mode cannot contain both. Attach that content to a spell,
activation, trigger or chapter as usual; declaration, costs, announcement,
target revalidation and priority remain Engine responsibilities.

**Mana abilities require inspectable declarative instructions.** A
`ManaAbility.Content` containing a Go program is unsupported, even when the
program is installed and would execute `AddMana`. Card-definition validation,
checked registry lookup and Engine preflight reject that representation with an
explicit diagnostic. This includes declared granted, copied, token and delayed
ability templates; runtime token/grant operations validate introduced
program-bearing declarations before mutation. Use the existing tap-for-mana
helpers or supported `ManaAbility` instruction sequences instead. The Engine
does not run opaque Go speculatively to classify mana abilities or put them on
the stack as a workaround.

Register a `cardset.Entry` with its exact `OracleID`, constructor, and
`Programs: []cardprogram.Program{{Reference: drawThree, Resolve: resolveDrawThree}}`.
Authored sources belong in `mtg/cards/authored`, not generated letter files.
The default registry includes those entries and exposes its `Programs()`.
Duplicate code IDs and duplicate Oracle identities fail; replacing a unique
legacy name requires explicit `ReplaceLegacy`. Use `LookupOracleID` to resolve
an exact authored identity when printed names are shared.

The synthetic parity card in tests is **not** production support. A new real
card is added only after its entire behavior and relevant scenarios are complete.

## Execution and ownership

- `View().Source()` returns captured card/object/stack IDs, controller, X and the
  triggering event's historical player identity (even after that player leaves).
  It does not expose a live permanent or Game pointer.
- `View().Targets()` returns a copy of the declared runtime targets. Rules operations
  still revalidate references; do not use plain Go writes as targeting/mutation.
- `View().ActivePlayer()` returns the current turn's player identity without
  exposing turn state; like other queries it fails after the context expires.
- `View().Player(reference)` resolves a currently available player;
  `View().Players(group)` returns living members in APNAP order.
- `View().Permanents(group)` returns immutable current public snapshots,
  including ownership and token identity, before a later operation changes them.
  Battlefield snapshots expose only the top card in `ZoneCards`; lower merged
  components remain private (including when the top component is a token).
  Native bodies can use `CapturedPlayerReference` for a resolved seat; it retains
  that seat rather than substituting its controller/decision maker, and becomes
  unavailable when that player leaves.
- `View().Source().MutateCount` is the source permanent's number of mutations
  when the program starts resolving, using last-known information after it
  leaves. It supplies a scalar without exposing merged component identities;
  spells and unmerged or unavailable sources report zero.
- `Execute(primitive)` validates the operation's target scope and dispatches
  the existing Effect Resolver. Its `Outcome` distinguishes unavailable from
  executed-but-ineffective, with copied public result snapshots. It does not
  promise that every legacy scalar is an actual mutation count.
  `Execute(Reveal)` also returns `Outcome.Cards`: minted, exact invocation-local
  handles for the actual revealed library cards, including explicit-card reveals.
  Departed tokens awaiting SBA do not consume a revealed-card count.
- `Ask(request)` uses normal ChoiceAgent observations, validation, logging and
  recorded fallbacks. It does not choose a strategic answer inside card code.
  `ChoiceNumber` uses `NumberRange`, empty `Options`, and one returned scalar
  rather than an option index. An unset maximum does not enumerate possible
  values; the enclosing operation still validates its exact costs and targets.
- `Destroy(operation)` performs one simultaneous batch through the shared
  destruction, replacement and zone-change machinery. Each member preserves
  its pre-action incarnation, characteristics and controller, whether it moved,
  its actual destination, and its arrived card incarnations. Protected members
  remain correlated but have no arrival; an unavailable single reference is
  distinct from an available empty group. `Before.ZoneCards` uses the actual
  pre-move top-card version, not LKI's predicted destination versions; it does
  not expose lower merged components.
  Each member's `Cards` mints placement authority for its actual still-current
  graveyard/face-up-exile arrivals. Filter by the actual `Destination`, then
  compose recorded choices and `MoveCards`; never rebuild handles from raw
  snapshot IDs. Hidden-zone redirects and departed tokens mint no such authority.
- `CreateTokens(definition, recipients...)` creates one simultaneous event across
  the declared `TokenRecipient{Player, Count}` quantities, using token/entry replacements
  and returns copied snapshots of the tokens actually created. Invalid inputs
  fail; a valid effect for a departed player produces no tokens (CR 800.4).
  Identity, quantity and cross-type additions modify one evolving creation
  event; applicability is recomputed after each chosen replacement and inherited
  applied-effect identities prevent self-recursion. Entry choices for every
  resulting token precede all arrivals, so newly entering replacement sources
  cannot affect other members of their own simultaneous entry.
- `Copy(operation, copier)` reuses stack copying and optional retargeting, returning
  the IDs actually created. Each copier has its own recorded choice, inherits modes,
  X and additional-cost/payment subjects, and owns its spell copies independently
  of later control changes. Copies produce copy events, never cast events.
  Retargeting preserves target counts and may keep illegal targets unchanged
  while selecting legal replacements for other slots (CR 707.10c).
- `Clash(opponent)` makes the source's controller clash (CR 701.30). An unset
  reference asks the controller to choose a living opponent; a set reference
  names one, and an unavailable, departed or self reference clashes with nobody
  (`Available` false). `Reveals` are in APNAP order with each revealed card's
  public info and library mana value (split halves combined) and its top/bottom
  placement; `Won(player)` reads the strict-highest winner. After the whole
  clash ends, each participant gets one `game.EventClashed` (player, other
  clasher, won), sharing a SimultaneousID, so both players' "whenever you clash"
  abilities trigger after the clash. Patterns use `Event: EventClashed,
  Player: TriggerPlayerYou`; "clash and win" adds `RequireClashWon`. The
  resolving trigger reads its captured fact from `Source().EventClash`.
- `RevealHand(reveal)` has one player reveal their whole hand to every player
  (CR 701.20a), then the source's controller chooses up to `Max` revealed cards
  matching `Filter` (mandatory unless `Optional`). Every player's
  `AnnouncedCards` keeps each revealed card; the hand itself is visible to
  every observer only until that choice is made, whose request lists the whole
  hand in `RevealedCards`. Those public views carry no card instance IDs
  (CR 406.3). `Graveyard` also offers that player's matching graveyard cards
  in the same choice, and `All` takes every match unasked. The result's
  handles and their `Info` carry what was revealed. An unavailable player
  reveals nothing (`Available` false). `Chooser` hands the choice to another
  player ("That player exiles a card from it"); `KeepRevealed` keeps the hand
  revealed until the program finishes or a later reveal finds it empty, and
  later reveals of that hand in the same program continue it, announcing only
  cards not yet revealed, so a program can loop alternating choices from one
  revealed hand.
- `Exchange(first, second)` atomically exchanges both live permanents' current
  layer-2 controllers, with copied before/after snapshots and a typed `Exchanged`
  outcome. A missing/phased object, identical object, same controller or departed
  recipient produces no partial change. Successful changes reset sickness and
  remove both permanents from combat.
- `Search(operation)` performs a reveal-only search and returns local `FoundCard`
  incarnation handles. Search options disclose the library only to the authorized
  chooser; controlled searches use the searcher's information permissions.
  Distinct-name searches use the existing staged choices and permit fail-to-find.
  Reveal-only searches with `SearchMustFindIfAvailable` require a fixed positive,
  unrestricted quantity; the minimum is the full count, clamped to availability
  (CR 701.23d), rather than merely one card.
  Every real library-search path opens the same Engine-owned before-find
  opportunity for `StaticAbility{ZoneOfFunction: zone.Library,
  CastWhileSearchingOwnLibrary: true}`. Panglacial Wurm uses this inspectable
  static permission and trample, with no dummy resolving program. A look at the
  top, another player's search, ordinary priority, or an already closed search
  grants no permission. Cast cards leave the library before payment and cannot
  be found; candidates are rebuilt after mana abilities change the library.
  The searching actor pays ordinary announced costs, even when another player
  controls the decisions. Total costs are fixed before manual mana activations;
  only that payer receives mana-ability choices, not ordinary priority.
  Unpaid proposals restore the original library position and reverse reversible
  mana activations. CR 733.1's irreversible draws/library moves/reveals/shuffles
  are retained, including mana consumed by those activations. Cast spells and
  their triggers wait for the enclosing search's normal completion boundary.
  Scope metadata clones by value for observations and supported outer simulation
  boundaries; a mid-search/payment clone is not a saved Go call stack.
  Ordinary actions are rejected there, and attempts to resume priority/turn
  execution report unsupported continuation explicitly.
- `View().TargetCards()` mints exact invocation-local handles for the still-legal
  announced cards in public graveyards or face-up exile. Illegal targets and
  departed incarnations are omitted; hidden-zone cards are not disclosed.
- `CastRevealedCardsForFree(player, candidates)` lets a player cast any number of
  their own library cards from exact `Execute(game.Reveal)` handles that you pass
  in. Filter those handles to match the effect (for ripple, matching the spell's
  name). The player chooses each next card or stops; the Engine handles targets,
  costs and restrictions without giving priority. Pass the original reveal list
  to `MoveCards` with `Destination: zone.Library` and `LibraryBottom: true` to
  order the uncast cards on the bottom.
- `MoveCards(placements...)` assigns search/target/revealed handles to hand/graveyard/exile in one
  simultaneous placement, applying zone replacements before committing the moves.
  After replacements, each owner orders their actual simultaneous graveyard
  arrivals under CR 404.3; redirected cards participate only in their real zone.
  Replacement shuffles wait until the full placement finishes. Handles cannot be
  forged, reused across invocations, or followed through a zone change or a later
  shuffle. Target handles also retain their actual source zones. Clone preserves
  the library's shuffle-correlation epoch. For simultaneous battlefield entry,
  programs use the existing `Execute(PutOnBattlefield{Sources: ...})` operation.
  Actual public graveyard/exile arrival receipts are minted for another
  placement in the same invocation, including replacement redirects. Old
  handles cannot follow those cards through a later zone change.
  An exile placement made by an ability may set `PublishLinkedProducer` to
  remember the cards that actually reach face-up exile in the original source's
  CR 607 linked set, and/or `UntilSourceLeaves` (hand handles only) to return
  them to their owners' hands immediately after the source permanent leaves
  (CR 610.3).
- `LinkedExiledCards(producer)` mints handles for the original source's linked
  cards still in exile as the same face-up objects (CR 607.2a), carrying current
  `Info` and `Owner`; a spell finds nothing.

`MoveCards` also accepts a battlefield-only placement across owners, using the
same shared simultaneous entry pipeline. Aura admission/attachment choices are
APNAP and non-targeting, against the pre-entry board; host attachment links are
not published during another cohort member's entry replacement. Optional
entry-to-zone replacements make their payment decisions before the cohort
moves, and only actual battlefield arrivals are returned. A library-only
`CardPlacement{Destination: zone.Library, LibraryBottom: true}` instead reorders
still-current revealed library cards in their owners' chosen bottom order,
without inventing a zone change or a new incarnation. Battlefield entry and
bottom reordering each require their own placement, rather than approximating a
mixed-destination batch.

A single battlefield `CardPlacement` may set `Recipient`, `ContinuousEffects`,
`EntryCounters` and `EntryTapped` for its entire simultaneous batch. Without a
recipient, the owners control their respective arrivals. These are ordinary
shared-entry changes, not a callback after entry; modified entries cannot be
split into multiple independent placement batches. Invalid non-battlefield
options or malformed entry declarations fail before mutation. Returned
battlefield snapshots describe arrivals, not reusable public-zone handles.

Warp World composes these operations in ordinary Go: snapshot per-owner counts,
move all permanents simultaneously and shuffle, reveal exact cards, enter all
artifact/creature/land cards together, then all remaining enchantments together,
then bottom the remainder. Multi-type cards participate in only the first
applicable stage. Event-time ETB and zone-change source capture prevents
later-stage witnesses from observing earlier events while retaining original
LKI sources and trigger multipliers; triggers still wait for normal priority.

Contexts expire when the synchronous handler returns. Never retain them,
live pointers or mutable per-game state in a closure/global. Named pure
resolution functions and immutable declarations are the default. Shared
primitive payloads must also be treated as immutable. Linked/deferred state
belongs in game-owned records, not the Go stack.

Target choices, payments and replacements are not ad-hoc card callbacks.
Simultaneous operations must use a batch-capable Engine operation, not a loop
of independently completed removals. Terastodon is the first production example
of correlated batch outcomes; a real graveyard arrival qualifies even if the
commander later moves to command as an SBA (CR 903.9a). Hand/library command-zone
handling remains an optional replacement, not that SBA (CR 903.9b).
Card programs do not implement these commander checks or invoke SBAs themselves;
the shared movement/entry operations record actual arrivals and the Engine
processes them at the proper checkpoint. See the
[shared transition contract](../rules/README.md#shared-zone-transitions).
Following epic slices deepen policy extensions.

Generous Gift, Pongify, Rapid Hybridization and Resculpt are complete authored
spell registrations. Their single targets and printed costs are ordinary
declarations. Unlike Terastodon, the three destruction spells create a token
for a legal target even when it does not move: they use `Destroy`'s frozen
controller for a departed target without requiring a graveyard arrival. A
surviving target uses its current controller after replacements (CR 608.2h),
including umbra armor destroying a control-changing Aura. Pongify and Rapid
Hybridization set `PreventRegeneration`; shields and umbra armor still apply.
Resculpt captures the target's controller with
`View().Player(ObjectControllerReference(...))` before executing `MovePermanent`
to exile, then uses `CreateTokens` regardless of a replacement's destination.
All four retain normal all-illegal-target rules, token/entry replacements and
CR 111.4 token names. `mtg/rules/removal_token_spells_test.go` covers real casts,
target-type changes, retargeted copies/clones, protection, controller snapshots,
zone/token replacements and commander/token SBAs using the pinned Oracle corpus
and official CR effective 2026-09-25. Each entry preserves its explicit
`Verification` references when registered.

Hive Mind, Gifts Ungiven and Gilded Drake are the next production compositions.
Gilded Drake's `ResolveWithIllegalTargets` declaration is inspectable rule data:
illegal slots are still rescreened, but the sacrifice consequence can resolve
when all targets became illegal. Other triggered abilities retain normal
all-illegal resolution rules.

## Linked and delayed lifetimes

Worldgorger Dragon and Nim Deathmantle are complete production registrations,
not compiler admissions. Their costs, Flying/Trample, Equipment statics, Equip
and trigger filters are ordinary declarations. Oracle input is the pinned corpus
in `testdata/card-preservation/corpus.json`; lifetime scenarios use the official
Comprehensive Rules effective 2026-09-25 (400.7, 607 and 610.3).

- Worldgorger's entry body owns an implementation-qualified
  `AbilityContent.LinkedProducers` channel. `MovePermanent.PublishLinkedProducer`
  accumulates actual exile incarnations under the original permanent ObjectID;
  `OriginalSourceLinkedBattlefieldSource` returns only those exact incarnations
  still in exile, simultaneously and under their owners' control. Copies of the
  same trigger accumulate; a new permanent occurrence owns a different namespace.
  Explicit source-reference exclusion still works after the source leaves and
  does not exclude a later reentry of the same physical card.
- These are CR 607 linked abilities, **not** CR 610.3 "until" effects. If the
  leave trigger resolves before the entry trigger, the latter still exiles.
  Tokens cease to exist at SBA and cannot return as cards. Replaced exiles do
  not publish intended arrivals; replaced returns and moved exiled cards cannot
  be reclaimed through their physical CardIDs.
- A CR 610.3 "exile ... until this leaves the battlefield" uses
  `MovePermanent{Destination: zone.Exile, UntilSourceLeaves: true}` from the
  source's triggered or activated ability, with no paired return trigger. If
  the source already left, nothing is exiled (610.3a-b). Otherwise the Engine
  records the exact exiled incarnations in game-owned, clone-safe state and
  returns those still in exile, under their owners' control and as one
  simultaneous entry per checkpoint (610.3c-d), immediately after the source
  leaves: after the resolving instruction, at the start of each SBA pass, or
  before triggered abilities are put on the stack. No stack object is created.
  Departures inside cost payment return at that next checkpoint, before any
  player receives priority.
- Nim's `Execute(Pay)` uses the Engine's optional resolution payment planner;
  only actual successful payment enables return. The death event freezes the
  public graveyard incarnation (400.7e). A normal `PutOnBattlefield` publishes the
  actual arrived permanent into an Engine-owned link; attachment follows that
  ObjectID, never a later physical-card reentry. A missing/blinked Equipment
  cannot attach its new occurrence through the old trigger. The black Zombie
  effect replaces creature subtypes without removing other subtype families.
  Engine attachment legality enforces protection against the Equipment's
  effective characteristics; failure to attach does not undo payment or return.
- `Program.Dependencies` declares handlers created by opaque Go resolution.
  Catalog construction checks exact versions and copies dependency slices.
  `Execute` preflights nested handlers before scheduling; loaded games and
  Simulator mutation seams also validate pending delayed, reflexive and inline
  stack bodies. Missing entries fail explicitly.
- Existing `CreateDelayedTrigger` stores stable program bindings and typed
  captured CardIDs/zone versions, object IDs and historical values in Game state.
  The registered delayed linked-return fixture uses named, noncapturing functions,
  survives source departure and multiple same-turn activations, and proves clone
  independence both before scheduling and with scheduled/on-stack handlers.
  No closure, coroutine, VM or live stack pointer is retained.

The production Worldgorger plus declarative reanimation-fixture test stops at
stable priority seams after several recurrences; it is not an Animate Dead
certification or a runtime iteration cap. No Worldgorger trigger is dropped,
no card-specific cap is installed and no timeout is reported as a rules draw.

## Individual draw replacement programs

Abundance is a complete production registration using
`ReplacementEffect.Program`. This narrow seam currently accepts individual
`EventCardDrawn` actions, not arbitrary event mutation policies. Printed
`MatchEvent`, `ControllerFilter`, source-relative `Condition`, zone filters,
`Optional`, `SelfReplacement` and duration remain inspectable data. Persistent
source abilities are registered from active battlefield permanents and follow
their current controller; phased/departed sources cannot apply.

The Engine owns the pending draw and CR 616 selection/recomputation. Draw
doublers, dig replacements, empty-library wins and dredge compete there;
prohibitions on drawing apply before replacements. Self-replacements have
CR 616.1a precedence. Applied effect identities follow each derived event
(CR 614.5), but sibling events receive independent lineage. A declined optional
action is skipped for the unchanged pending event, not falsely marked applied.
Replacement-created draws still use the same Engine loop and inherited lineage,
never a card-owned loop.
First-draw exemptions are derived from actual draws since the current draw-step
boundary, including separate later spells after Abundance replaced the turn-based
draw. An extra draw step starts a fresh exemption.

The installed immutable program uses the ordinary controlled context.
`View().Source().EventPlayer` and `EventPlayerReference()` identify the affected
player; the source controller remains the effect's controller, not the chooser.
There is no real stack object for this invocation (`StackID` is zero).
Returning without error consumes the pending draw even if no card was found:
decline is decided by the Engine **before** invocation and is not the same result.
Contexts, choices and nested draw lineage expire synchronously and are not
retained by Game clones or immutable catalogs. Missing bindings/unsupported
event categories/mixed legacy and program actions fail explicitly.

Abundance chooses land/nonland only after accepting the replacement.
`Execute(RevealUntil{MatchToDestinationRestChosenBottom: true})` reveals through
the first match or exhaustion, moves only the match through ordinary zone
replacement handling, and offers the shared exact-order choice for the remainder.
Remainder cards stay in the library; reordering them is not a zone change.
Putting the match into hand is not drawing (CR 121.5), so it neither triggers
draw abilities nor causes a failed-draw loss on an empty/nonmatching library.
Every individual draw finishes these operations before the next draw begins.
The corpus pin remains `testdata/card-preservation/corpus.json`; these scenarios
use CR 121, 614.5, 614.11 and 616 from the 2026-09-25 rules.

## Consumers, errors and portability

`rules.NewEngineWithPrograms(rng, catalog)` installs code before loading a
game. `ValidatePrograms(configs)` reports missing/mismatched code before setup;
`NewGame` also enforces that preflight. Checked registry lookup and deck loading
report program errors as unresolved definitions, not playable partial cards.
Malformed operations fail explicitly. Invocation errors surface through the
existing unsupported-game failure path, never a successful-looking fallback.

The CLI passes the loaded registry's catalog. `sim.Config`, `GoldfishConfig`
and `Matchup` accept an optional immutable catalog; nil uses the production
catalog. Simulator/search Engines share code while retaining independent
contexts and mutable game state. Replay records carry program IDs/versions,
including transitive delayed-handler dependencies; missing IDs or wrong versions
fail explicitly. Custom replays may provide a catalog as the third `Replay`
argument. Exact replay requires the same code revision, inputs and configuration:
these references are compatibility checks, not hashes of executable behavior.

Program references and authored declaration data round-trip through JSON. Installed Go
functions do not: serializing a Catalog fails explicitly. A consumer needs the
matching compiled catalog to load those references. Version changes must be
intentional; do not reuse a version to pretend different code is the same
implementation. Existing legacy cards and APIs remain available.

Validate through actual stack/choice/clone/parallel/replay scenarios under the
[repository policy](../../.github/copilot-instructions.md#verify-proportionally).
Metadata and Go compilation are not rules certification.

## Source-scoped graveyard play permissions

Muldrotha, the Gravetide is a complete authored production entry using
`RuleEffectPlayFromGraveyardPerPermanentType`, not a resolving program or
card-name exception. Its inspectable `PermissionKey` names an allowance on the
source's current battlefield object. Permission discovery uses effective
abilities, including copied/granted statics and ability removal.

Legal land and cast actions carry a `game.PlayPermission` with source object,
key and the **one** permanent type the player chooses. A multi-type card offers
separate branches; Bestow and face-down casting use the announced spell types,
not the printed types. Agents/Simulator can inspect and select these payloads.
Direct Engine callers use the ordinary choice callback when a selection is
needed. Independent permissions are offered separately without spending this
allowance. Copies of spells are not casts.

`Game.PermanentTypePlayUsesThisTurn` owns successful-use records per source,
player and type; Clone isolates them and every new turn (including extra turns)
resets them. Blink creates a fresh source object, but losing/regaining control
or removing/restoring an ability does not erase the same player's prior usage.
Announcement, costs, timing, cast prohibitions, land-play limits and payment
rollback remain Engine responsibilities. Usage is captured before costs (the
source can leave while paying), committed only after success, and retained if
the spell is countered. Morph/disguise graveyard casts use the existing spell
payment planner, with normal taxes and the announced creature characteristics.

Scenarios use `.cardwork/corpus/oracle-cards.json` and the official rules
effective 2026-09-25 (CR 601, 305, 400.7, 702.37 and 708); registry admission is
not inferred from Oracle compiler recognition.

## Next-turn player decision control

Mindslaver is a complete production entry with its ordinary six-mana casting
cost, four-mana/tap/sacrifice activation, and one player target. The Go body
calls `ControlNextTurn(PlayerReference)`. The Engine captures the resolving
ability's controller and source card/object IDs into a data-only
`game.PlayerControlEffect`, independent of source departure. No player agents,
observations, Game pointers, seat swaps or object-control changes are captured.

The next **actual** turn consumes pending control, including extra turns.
Skipped turns leave it pending; competing pending effects overwrite by creation,
not source-entry timestamp. Control lasts through every cleanup/cleanup-priority
step until the next turn begins. A departing controller or target removes it
without reviving overwritten effects. Clone copies both pending/active records
and scoped search permissions; the Simulator uses the same common dispatch.

`Game.DecisionMaker` is the shared policy for priority, attackers/blockers and
all engine `ChoiceAgent` callbacks (modes, targets, payments, replacement order
and resolving choices). The action actor, payer and object controllers are
unchanged. `PlayerObservation.Player` / `ChoiceRequest.Player` identify the actor;
`PlayerObservation.DecisionMaker`, `ActionLog.DecisionMaker` and
`ChoiceDecision.DecisionMaker` identify the deciding seat. `Hand()` is the actor's
hand, while permission-filtered `HandOf` also exposes the deciding player's own
hand and any players they control. Private top, face-down permanent/spell and
foretell permissions are shared directionally under CR 723.4, never with
uninvolved seats.

Opposition Agent remains a distinct **search-only** override. It can replace
Mindslaver's decision maker during the search, retains its own exile/play
beneficiary, and cannot leak control or library visibility afterward.
`LibraryLookable` exposes the entire searched library, not just matching cards,
only during a real search. Turn control alone grants no library visibility.
SearchContext keeps actor and decision maker separate; determinizations preserve
known hands/top cards and sample unrelated hidden hands/face-down identities.
Publicly designated commander identities are never reassigned.

Concession remains the affected seat's personal action (`Engine.Concede`),
never a controlling agent's legal action. Personal/tournament decisions use
`DecisionPersonal` and are not redirected or used to expose outside-game cards.
The Engine has no outside-game card selection operation.

Acceptance scenarios use `.cardwork/corpus/oracle-cards.json`, current Oracle
rulings retrieved from Scryfall, and official Comprehensive Rules effective
2026-09-25 (CR 723, 800.4a, 614.10 and 513–514). Scripted production activation,
resolution, actual turns/combat/payments/replacements/observers and search/clone
tests, not winning-game smoke results, certify this admission.

## Permanent-spell copies

Resolving a permanent-spell copy uses normal battlefield-entry replacements and
ETB events, but is not token creation (CR 111.13): token quantity, identity and
addition replacements do not apply, and no token-created event is emitted.
Entry preserves announced X and copied additional/alternative cost decisions
(including kicker) independently of actual casting. `HasSpellAnnouncement` and
`EnterHasSpellAnnouncement` include spell copies; `EnteredFromCast`/`EnterWasCast`,
cast origin and actual mana spending do not. Ordinary copies of battlefield
permanents do not inherit historical X or paid-cost decisions.

## Event-time trigger capture

Rules-emitted events capture matching ordinary trigger bodies, source incarnation,
controller, entry choices and applicable multipliers before later instructions can
change the battlefield. Choices of modes/targets, APNAP ordering and stack
placement still wait until priority; intervening-if conditions are checked at
trigger time and again on resolution.
ETB suppression is decided at that same capture boundary, using the post-event
board (including a simultaneous entering cohort). A later suppressor cannot erase
an existing trigger, and removing a suppressor cannot resurrect a prevented one.
Suppression precedes multiplication; only uncaptured synthetic events use live
compatibility filtering at placement.
Both the explicit permanent-entered event and the legacy battlefield zone-change
event use this same suppression and ETB-multiplier policy.

The capture policy covers every emitted event kind, not an ETB/damage-only
allowlist. Previously late-detected families include cast/resolved/copied spells,
life changes, counters, tap/untap, discard/cycling/reveal/land and exile plays,
blockers/blocked/unblocked attackers, scry/surveil, activation/mana production,
prevention/destruction replacement, face-up/mutate/phasing/Class/monstrous,
token creation/library search, and monarch/blessing/initiative/dungeon events.
Color-dependent legacy tapped-for-mana declarations observe the completed mana
production event, when its colors are known.

Cycled-card and cast-spell self triggers, graveyard step and dies sources, and
explicit leave/dies look-back exceptions use the shared source matcher. For
Recover, declare a `TriggeredAbility` with `ZoneOfFunction: zone.Graveyard`,
`EventPermanentDied`, `Player: TriggerPlayerYou` (the dying creature's owner,
not its battlefield controller), and a creature `SubjectSelection`. The source
must already be in the graveyard before the death, including for a simultaneous
batch. Use `Pay` and `MoveCard` with `CardReferenceSource` for the two resolution
branches; those moves require the exact captured graveyard incarnation.
Damage captures active ability sources before damage consequences; source-characteristic LKI does
not restore abilities that left before the damage. Library-to-graveyard
self triggers and inherent monarch abilities retain their dedicated capture.
Saga chapters preserve their classification. State, madness, delayed, reflexive,
room and mana-spend-rider queues retain their separate priority-boundary handling.
Raw synthetic events appended outside rules emission retain a compatibility scan;
they are not a substitute for emitting real gameplay events.
