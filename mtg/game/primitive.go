package game

import (
	"github.com/natefinch/council4/mtg/game/color"
	"github.com/natefinch/council4/mtg/game/cost"
	"github.com/natefinch/council4/mtg/game/counter"
	"github.com/natefinch/council4/mtg/game/mana"
	"github.com/natefinch/council4/mtg/game/types"
	"github.com/natefinch/council4/mtg/game/zone"
	"github.com/natefinch/council4/opt"
)

// PrimitiveKind identifies the variant of a Primitive.
type PrimitiveKind int

// PrimitiveKind values identify each supported primitive variant.
const (
	PrimitiveUnknown PrimitiveKind = iota
	PrimitiveDamage
	PrimitiveDraw
	PrimitiveDiscard
	PrimitiveDestroy
	PrimitiveAddMana
	PrimitiveAddCounter
	PrimitiveAddPlayerCounter
	PrimitiveMoveCounters
	PrimitiveApplyContinuous
	PrimitiveApplyRule
	PrimitiveModifyPT
	PrimitiveFight
	PrimitiveTap
	PrimitiveTapOrUntap
	PrimitiveSearch
	PrimitiveReveal
	PrimitivePutOnBattlefield
	PrimitiveCreateToken
	PrimitiveShufflePermanentIntoLibrary
	PrimitiveStartEngines
	PrimitiveSetClassLevel
	PrimitiveMonstrosity
	PrimitiveDiscoverCards
	PrimitivePay
	PrimitiveChoose
	PrimitiveGainLife
	PrimitiveLoseLife
	PrimitiveMovePermanent
	PrimitiveMoveResolvingSpell
	PrimitiveSacrifice
	PrimitiveUntap
	PrimitiveCounterObject
	PrimitiveMoveTopOfLibrary
	PrimitiveScry
	PrimitiveSurveil
	PrimitiveInvestigate
	PrimitiveProliferate
	PrimitiveGoad
	PrimitiveRemoveCounter
	PrimitiveTransform
	PrimitivePhaseOut
	PrimitiveRegenerate
	PrimitiveSkipStep
	PrimitiveCreateEmblem
	PrimitiveCreateDelayedTrigger
	PrimitiveCreateReplacement
	PrimitivePreventDamage
	PrimitiveMoveCard
	PrimitiveGrantCastPermission
	PrimitiveExplore
	PrimitiveManifest
	PrimitiveSacrificePermanents
	PrimitiveSkipNextUntap
	PrimitiveDig
	PrimitiveImpulseExile
	PrimitiveReorderLibraryTop
	PrimitiveShuffleLibrary
	PrimitiveLookAtLibraryTop
	PrimitiveCastForFree
	PrimitivePlayerLosesGame
	PrimitiveAttach
	PrimitiveMoveCommander
	PrimitiveChooseNewTargets
	PrimitiveGroupSourceDamage
	PrimitiveMassReturnFromGraveyard
	PrimitivePlayerWinsGame
	PrimitivePunisherEachLoseLife
	PrimitiveMassReanimationExchange
	PrimitiveRepeatProcess
	PrimitiveCopyStackObject
	PrimitiveBecomeCopy
	PrimitiveAmass
	PrimitiveRenown
	PrimitivePutHandOnLibraryThenDraw
	PrimitiveDiscardThenDraw
	PrimitiveRevealUntil
	PrimitiveBecomeSaddled
	PrimitiveAddExtraPhases
	PrimitiveAddExtraUpkeepStep
	PrimitiveLookAtHand
	PrimitiveRollDie
	PrimitiveRemoveFromCombat
	PrimitiveChooseDiscardFromHand
	PrimitiveShuffleGraveyardIntoLibrary
	PrimitiveGroupSelfPowerDamage
	PrimitiveBecomeMonarch
	PrimitiveCantBecomeMonarch
	PrimitiveRingTempts
	PrimitiveVote
	PrimitiveExileEntireHand
	PrimitiveReturnExiledCardsToHand
	PrimitivePutLinkedExiledCardsInLibrary
	PrimitiveConditionalDestinationPlace
	PrimitiveReturnLinkedExiledCardsToBattlefield
	PrimitiveCreateTokenForEachDestroyed
	PrimitiveRemoveTargetsForToken
	PrimitiveAdapt
	PrimitiveConnive
	PrimitivePayRepeatedly
	PrimitiveExileForPlay
	// PrimitiveHideawayExile is the Hideaway N enters action (look at top N,
	// exile one face down linked to the source, rest to bottom in random order).
	PrimitiveHideawayExile
	// PrimitivePlayHideawayCard plays the source's hidden-away exiled card
	// without paying its mana cost, gated by the enclosing instruction condition.
	PrimitivePlayHideawayCard
	// PrimitiveChooseFromZone is the single canonical "player chooses cards from
	// a zone matching a filter, then those cards move to a destination" primitive
	// (game.ChooseFromZone). It supersedes the retired per-family wrapper
	// primitives ExileFromHand, ExileFromGraveyard, PutFromHand, and
	// ReturnFromGraveyard, which now lower to a ChooseFromZone envelope.
	PrimitiveChooseFromZone
	// PrimitivePileSplit reveals the top N cards of a player's library, has the
	// separating player split them into two piles, has the choosing player pick
	// one pile, and routes the kept and other piles to their destinations
	// (game.PileSplit). It models the "Fact or Fiction" family.
	PrimitivePileSplit
	// PrimitiveRevealTopPartition reveals the top N cards of a player's library,
	// puts every revealed card matching a typed filter into that player's hand,
	// and routes the rest to a remainder destination (game.RevealTopPartition).
	// It models the "Reveal the top N cards of your library. Put all <type>
	// cards revealed this way into your hand and the rest <remainder>." family.
	PrimitiveRevealTopPartition
	// PrimitiveChampionExile is the Champion keyword enters action (CR 702.71):
	// the controller exiles another permanent they control matching the keyword's
	// type under an exile-until-leaves link, sacrificing the source when no
	// eligible permanent exists (game.ChampionExile).
	PrimitiveChampionExile
	// PrimitiveExileLibraryUntilNonlandCast exiles cards from the top of a
	// player's library until a nonland card is exiled, then lets that player cast
	// the nonland card without paying its mana cost (game.ExileLibraryUntilNonlandCast).
	PrimitiveExileLibraryUntilNonlandCast
	// PrimitiveDiscardUnlessType discards a fixed number of cards unless the
	// player instead discards a single card of an exempt type (game.DiscardUnlessType).
	PrimitiveDiscardUnlessType
	// PrimitiveEachPlayerChooseDestroy has every player, in turn order starting
	// with the resolving controller, choose up to one permanent from a shared
	// controller-relative pool, then destroys every chosen permanent
	// simultaneously (game.EachPlayerChooseDestroy).
	PrimitiveEachPlayerChooseDestroy
	// PrimitivePlayerMayPayGenericOrRule offers a referenced player the option to
	// pay a generic mana amount and, when they decline or cannot pay, installs a
	// set of rule effects on that player's permanents for a duration
	// (game.PlayerMayPayGenericOrRule). It models the "that opponent may pay {X},
	// where X is the number of cards in their hand. If they don't, they can't
	// attack you this combat." punisher (Champions of Minas Tirith).
	PrimitivePlayerMayPayGenericOrRule
	// PrimitivePartitionExiledCostCards disposes of the cards exiled to pay the
	// resolving ability's cost: one player chooses one card, which goes to the
	// bottom (or top) of its owner's library, and every other exiled card
	// returns to the battlefield under the controller's control, optionally
	// tapped (game.PartitionExiledCostCards). It models "An opponent chooses one
	// of the exiled cards. You put that card on the bottom of your library and
	// return the other to the battlefield tapped." (Coin of Fate).
	PrimitivePartitionExiledCostCards
	// PrimitiveDrawForEachExiled has each linked exiled permanent's last-known
	// controller draw one card, consuming the LinkedKey a sibling
	// ExileForEachOpponent published (game.DrawForEachExiled). It models "For
	// each permanent exiled this way, its controller draws a card." (King
	// Solomon's Frogs).
	PrimitiveDrawForEachExiled
	// PrimitiveCreateReflexiveTrigger puts a reflexive triggered ability
	// (CR 603.11) on the stack: "When you do, <effect>." following an optional
	// enabling action in the same resolution. Unlike CreateDelayedTrigger (which
	// is timed or event-based), the reflexive trigger is queued immediately when
	// the enabling action was performed and put on the stack the next time a
	// player would receive priority, with its targets chosen then — after the
	// enabling action has resolved (game.CreateReflexiveTrigger).
	PrimitiveCreateReflexiveTrigger

	// PrimitiveExilePermanentForPlay exiles a target permanent from the
	// battlefield and grants that card's owner permission to play it from exile
	// for as long as it remains exiled ("exile up to one other target tapped
	// creature or Vehicle. For as long as that card remains exiled, its owner may
	// play it.", Prowl, Stoic Strategist).
	PrimitiveExilePermanentForPlay

	// PrimitivePlayChosenExiledCard has the resolving controller choose one card
	// in exile that a scoped player owns and that bears a named exile counter,
	// then grants the controller permission to play the chosen card for a bounded
	// duration, optionally without paying its mana cost ("Choose an exiled card an
	// opponent owns with a void counter on it. You may play it this turn without
	// paying its mana cost.", Dauthi Voidwalker).
	PrimitivePlayChosenExiledCard

	// PrimitiveReturnExiledCardsWithCounter returns every card Player owns in
	// exile that bears a named marker counter to Player's hand ("Put all exiled
	// cards you own with intel counters on them into your hand.", Flamewar, Brash
	// Veteran). It is the return companion to the exile-with-named-counter
	// substrate (game.ReturnExiledCardsWithCounter).
	PrimitiveReturnExiledCardsWithCounter

	// PrimitiveBolster performs the bolster keyword action (game.Bolster).
	PrimitiveBolster

	// PrimitiveChooseDrawnPayLifeOrTop has Player choose ChooseCount cards in
	// their hand that were drawn this turn and, for each chosen card, pay LifeCost
	// life to keep it or put it on top of their library ("choose two cards in your
	// hand drawn this turn. For each of those cards, pay 4 life or put the card on
	// top of your library.", Sylvan Library).
	PrimitiveChooseDrawnPayLifeOrTop

	// PrimitiveExileTopEachLibraryCastFree exiles the top Amount cards of every
	// player's library into their owners' exile and then lets the resolving
	// controller cast any number of those just-exiled cards without paying their
	// mana costs ("exile the top card of each player's library, then you may cast
	// any number of spells from among those cards without paying their mana
	// costs.", Etali, Primal Storm). It is game.ExileTopEachLibraryCastFree.
	PrimitiveExileTopEachLibraryCastFree

	// PrimitiveExchangeLifeTotalWithSourceCharacteristic exchanges a player's
	// life total with the resolving source permanent's power or toughness.
	PrimitiveExchangeLifeTotalWithSourceCharacteristic

	// PrimitiveGainCityBlessing is the spell form of ascend (CR 702.131a). As the
	// spell resolves, before its other instructions, its controller gets the
	// city's blessing if they control ten or more permanents and don't already
	// have it. The primitive carries no payload; it always acts on the resolving
	// object's controller.
	PrimitiveGainCityBlessing

	// PrimitiveCopyCard offers the resolving controller the chance to copy the
	// card exiled by this source under an object-scoped link (the imprinted card,
	// CR 707.12). It is the enabling half of the "You may copy the exiled card. If
	// you do, you may cast the copy without paying its mana cost." imprint idiom
	// (Isochron Scepter, Spellbinder): it succeeds only when a linked exiled card
	// still rests in exile, so a following PlayLinkedExiledCard cast is gated on a
	// copy actually being available. The copy itself is materialized and cast by
	// that following instruction; a copy never cast ceases to exist (CR 707.12a),
	// so this consent step performs no observable game action of its own.
	PrimitiveCopyCard

	// PrimitivePlayLinkedExiledCard casts the card exiled by this source under an
	// object-scoped link (the imprinted card) without paying its mana cost when
	// WithoutPayingManaCost is set, choosing the first legal targets and modes with
	// X treated as 0. When Copy is set it casts a copy of the linked exiled card
	// (Isochron Scepter, Spellbinder) rather than the card itself: the copy is a
	// spell that carries the exiled card's copiable values and ceases to exist when
	// it leaves the stack, leaving the original card in exile (CR 707.12). It is
	// the consequence half of the imprint copy/cast idiom, gated by a preceding
	// CopyCard.
	PrimitivePlayLinkedExiledCard

	// PrimitiveTapChosenGroup lets the resolving controller choose any number of
	// permanents from a group the enclosing ability restricts to untapped
	// permanents they control matching a subtype or other selection, and taps
	// each chosen permanent, publishing the number tapped for later scaled
	// effects (Myr Battlesphere's "you may tap X untapped Myr you control").
	PrimitiveTapChosenGroup
	// PrimitiveIterativeLibraryProcess exiles or reveals cards from the top of a
	// player's library one at a time, tracking the cards processed this way,
	// until a name-based stop predicate fires (Tainted Pact, Demonic
	// Consultation). It is the generic iterative library processor.
	PrimitiveIterativeLibraryProcess
	// PrimitiveManifestForEachLinked manifests or cloaks one card for each object
	// a prior instruction published under LinkedKey, using each linked object's
	// last-known controller as the manifesting player.
	PrimitiveManifestForEachLinked
	// PrimitiveIncubate performs the incubate keyword action (CR 701.55): the
	// recipient creates an Incubator token with Amount +1/+1 counters on it
	// (game.Incubate). Added last so existing kinds keep their wire values.
	PrimitiveIncubate
	// PrimitiveCorrelatedFight pairs the permanents of two object-scoped linked
	// groups by shared list position and makes each pair fight (game.CorrelatedFight).
	// It backs "Each of those tokens fights a different one of those creatures."
	// (Ezuri's Predation). Added last so existing kinds keep their wire values.
	PrimitiveCorrelatedFight
	// PrimitiveExileTargetSpells exiles the targeted spell or every spell in a
	// referenced target group from the stack (game.ExileTargetSpells). It backs
	// "Exile any number of target spells." (Mindbreak Trap). Unlike a counter it
	// removes the physical cards to exile with normal zone replacements, so it
	// hits spells that can't be countered; spell copies simply cease to exist.
	// Added last so existing kinds keep their wire values.
	PrimitiveExileTargetSpells
	// PrimitiveVentureIntoDungeon performs the "venture into the dungeon" keyword
	// action (CR 309.6, game.VentureIntoDungeon): the referenced player enters a
	// dungeon of their choice (one of the three ordinary dungeons) if not already
	// in one, or advances to the next room of their current dungeon. Added last so
	// existing kinds keep their wire values.
	PrimitiveVentureIntoDungeon
	// PrimitiveVentureIntoUndercity performs the "venture into Undercity" keyword
	// action (game.VentureIntoUndercity): the referenced player advances their
	// current dungeon if in one, or enters the Undercity dungeon if not. Undercity
	// can be entered only through this action.
	PrimitiveVentureIntoUndercity
	// PrimitiveTakeInitiative makes the referenced player take the initiative (CR
	// 720, game.TakeInitiative), even if they already have it, and then venture
	// into Undercity.
	PrimitiveTakeInitiative
	// PrimitiveRevealPutOntoBattlefield reveals the top N cards, puts a chosen
	// matching card onto the battlefield with counters and a granted keyword, and
	// shuffles (game.RevealPutOntoBattlefield). It backs Undercity's Throne of the
	// Dead Three.
	PrimitiveRevealPutOntoBattlefield
	// PrimitiveCastLinkedCardForFree lets the resolving controller cast one card
	// from a linked group (cards drawn/revealed this way) without paying its mana
	// cost (game.CastLinkedCardForFree). It backs Dungeon of the Mad Mage's Mad
	// Wizard's Lair.
	PrimitiveCastLinkedCardForFree
	// PrimitiveRollDiceCreateTokens rolls dice, sums the results, and creates that
	// many tokens (game.RollDiceCreateTokens). It backs Baldur's Gate Wilderness's
	// Reithwin Tollhouse ("Roll 2d4 and create that many Treasure tokens.").
	PrimitiveRollDiceCreateTokens
	// PrimitiveRevealToHandDrainManaValue reveals the top N cards, puts them into
	// the player's hand, and makes each opponent lose life equal to their total
	// mana value (game.RevealToHandDrainManaValue). It backs Baldur's Gate
	// Wilderness's Ansur's Sanctum.
	PrimitiveRevealToHandDrainManaValue
	// PrimitiveGoadForEachOpponent goads up to one creature each opponent controls,
	// chosen by the resolving controller (game.GoadForEachOpponent). It backs
	// Baldur's Gate Wilderness's Grymforge.
	PrimitiveGoadForEachOpponent
	// PrimitiveCreateCommanderCopyToken creates a token that is a copy of one of
	// the resolving controller's commanders, except it is not legendary
	// (game.CreateCommanderCopyToken). It backs Baldur's Gate Wilderness's Circus
	// of the Last Days.
	PrimitiveCreateCommanderCopyToken
	// PrimitiveOptionalCounterForEachPlayer offers each member of a player group,
	// in APNAP order, the option to choose one matching permanent they control and
	// put counters on it (game.OptionalCounterForEachPlayer).
	PrimitiveOptionalCounterForEachPlayer
	// PrimitiveKeepOnePerType has each affected player keep one permanent of each
	// named permanent type they control and sacrifice the rest, gathering every
	// choice in APNAP order before sacrificing all unkept permanents
	// simultaneously (game.KeepOnePerType). It backs the "keep one of each type"
	// family (Liliana, Dreadhorde General's −9; Cataclysm; Cataclysmic Gearhulk).
	// Added last so existing kinds keep their wire values.
	PrimitiveKeepOnePerType
	// PrimitiveChangeStackObjectController changes who controls a referenced
	// spell or ability on the stack without changing its owner, source card, or
	// stack identity (game.ChangeStackObjectController).
	PrimitiveChangeStackObjectController
	// PrimitiveChooseCardFromEachGraveyard has one chooser pick a matching card in
	// each player's (or opponent's) graveyard in APNAP order, remembering the
	// chosen cards under a linked key for a paired ReanimateLinkedCards
	// (game.ChooseCardFromEachGraveyard). It backs the mass reanimation base
	// "For each player, choose a creature card in that player's graveyard."
	// (Breach the Multiverse). Added last so existing kinds keep their wire values.
	PrimitiveChooseCardFromEachGraveyard
	// PrimitiveReanimateLinkedCards puts every card a ChooseCardFromEachGraveyard
	// remembered onto the battlefield at once under one player's control, entering
	// as a single simultaneous batch (game.ReanimateLinkedCards). It backs
	// "Put those cards onto the battlefield under your control." Added last so
	// existing kinds keep their wire values.
	PrimitiveReanimateLinkedCards
	// PrimitiveTurnFaceDown turns a referenced battlefield permanent face down.
	PrimitiveTurnFaceDown
	// PrimitiveReplaceLinkedExiledCard atomically establishes one current
	// object-scoped linked exile.
	PrimitiveReplaceLinkedExiledCard
	// PrimitiveForEachPlayer walks each player in Scope and, for each, has
	// Chooser select from that player's own pool of permanents matching
	// Selection and applies Removal, publishing every removed permanent under
	// LinkedKey (game.ForEachPlayer). It models the whole distributive removal
	// template "For each player, <verb> up to one target permanent that player
	// controls."
	PrimitiveForEachPlayer
	// PrimitiveKeepPermanents has each affected player choose a number of
	// permanents they control to keep and sacrifice the rest, gathering every
	// choice in APNAP order before sacrificing all unkept permanents
	// simultaneously (game.KeepPermanents). It backs "Each player chooses three
	// permanents they control, then sacrifices the rest." (Razia's Purification).
	PrimitiveKeepPermanents
	// PrimitiveEmpowerJace performs the empower Jace keyword action (CR 701.71):
	// the controller puts Amount loyalty counters on a Jace planeswalker token
	// they control, first creating one if they control none (game.EmpowerJace).
	PrimitiveEmpowerJace
	// PrimitiveTakeExtraTurn has a player take an extra turn after this one
	// (CR 500.7), with optional effects and end-step delayed triggers scoped to
	// that specific turn (game.TakeExtraTurn).
	PrimitiveTakeExtraTurn
	// PrimitivePrepare gives a permanent with a prepare spell the prepared
	// designation (CR 723.3a).
	PrimitivePrepare
	PrimitiveGrantFlashbackUntilEndOfTurn
	PrimitiveSetAllLifeTotals
	PrimitiveSolveCase
)

// primitiveKindCount is the number of supported primitive kinds.
const primitiveKindCount = int(PrimitiveSolveCase) + 1

// PrimitiveKindCount exposes primitiveKindCount to packages that need fixed-size tables.
const PrimitiveKindCount = primitiveKindCount

// Primitive is a sealed data-only interface for a single effect building block.
// Only types in this package may implement it.
type Primitive interface {
	Kind() PrimitiveKind
	isPrimitive()
	instructionRefs() primitiveRefs
	validatePrimitive([]TargetSpec, bool) error
}

// primitiveRefs describes what keys a Primitive consumes and publishes
// (distinct from the Instruction envelope's PublishResult).
type primitiveRefs struct {
	consumesResults     []ResultKey
	consumesCardResults []ResultKey
	publishesResults    []ResultKey
	consumesChoices     []ChoiceKey
	consumesLinked      []LinkedKey
	publishesChoice     ChoiceKey
	publishesLinked     LinkedKey
	// publishesLinkedGroup is a second linked key a primitive records under, used
	// by a primitive that publishes two independent object-scoped linked groups
	// in one resolution (CreateToken's created tokens and its counted-permanent
	// snapshot). It is validated and registered alongside publishesLinked; it is
	// the empty key for the common single-publish case.
	publishesLinkedGroup LinkedKey
}

// Damage deals an amount of damage to a target.
type Damage struct {
	Amount           Quantity
	Recipient        DamageRecipient
	DamageSource     opt.V[ObjectReference]
	ResultAmountKind EffectResultAmountKind

	// ExcessRecipient redirects the portion of Amount beyond what is lethal to a
	// single permanent recipient onto this player instead, modeling "Excess
	// damage is dealt to that creature's controller instead." (Pigment Storm,
	// Flame Spill). When set, the permanent recipient is dealt only its lethal
	// damage and the remainder is dealt to this player as a single damage event.
	// It is valid only with a single-permanent (object or any-target) recipient
	// and a player ExcessRecipient. The zero value leaves damage undivided.
	ExcessRecipient DamageRecipient

	// Divided deals the announced shares of Amount to the still-legal targets
	// of the spec addressed by Recipient (CR 601.2d, 608.2b). Set that spec's
	// DamageDivision to Amount. Legacy definitions without an announcement
	// declaration still ask for the split during resolution.
	Divided bool

	// EachTarget reports that the full Amount is dealt independently to every
	// target chosen for the recipient's target spec ("deals X damage to each of
	// them", Comet Storm). Unlike Divided, the amount is not split: each
	// still-legal chosen target is dealt the whole Amount as its own damage
	// event, and a target that became illegal since announcement is simply
	// skipped (CR 608.2b). It is valid only with an any-target recipient that
	// addresses a multi-target spec and is mutually exclusive with Divided.
	EachTarget bool

	// CantBePrevented marks every damage event this instruction deals as
	// unpreventable ("... and the damage can't be prevented.", Combust, Urza's
	// Rage). Prevention effects, including protection and prevention shields,
	// still apply but prevent nothing; their additional effects still happen and
	// finite shields are not reduced (CR 615.12). Replacement and redirection
	// effects that don't use the word "prevent" apply normally, and redirected
	// damage stays unpreventable.
	CantBePrevented bool

	// CreatureDamageCantBePreventedOrRedirected makes each damage event this
	// instruction deals to a creature unpreventable and not subject to
	// redirection effects ("If Lava Burst would deal damage to a creature, that
	// damage can't be prevented or dealt instead to another permanent or
	// player."). It is checked against the event's recipient as each
	// prevention or redirection effect would apply (CR 615.12, 614.9): damage
	// to a player is prevented and redirected normally, and damage redirected
	// from a player to a creature is locked there.
	CreatureDamageCantBePreventedOrRedirected bool

	// ExileDamagedCreaturesThisTurn replaces battlefield-to-graveyard moves
	// this turn for the creatures actually dealt damage by this instruction.
	// It is valid with a GroupDamageRecipient only. Membership is fixed after
	// damage redirection and prevention, before checking state-based actions.
	ExileDamagedCreaturesThisTurn bool
}

// GroupSourceDamage has each permanent in a battlefield group deal an amount of
// damage to its own controller, or its owner when ToOwner is set. It models
// "Each creature deals 1 damage to its controller.": every group member is the
// damage source and the recipient is the player who controls (or owns) that
// member.
type GroupSourceDamage struct {
	Group   GroupReference
	Amount  Quantity
	ToOwner bool
}

// GroupSelfPowerDamage has each permanent in a battlefield group deal damage to
// itself equal to its own power, evaluated per member ("Each creature deals
// damage to itself equal to its power.", Wave of Reckoning; "Each tapped
// creature deals damage to itself equal to its power.", The Akroan War chapter
// III). Every group member is both the damage source and the recipient, and the
// amount is that member's power computed individually rather than a single
// group-wide value.
type GroupSelfPowerDamage struct {
	Group GroupReference
}

// Draw draws cards for a referenced player, or for every player in a referenced
// group ("each player draws", "each opponent draws"). Exactly one of Player or
// PlayerGroup is set.
type Draw struct {
	Amount      Quantity
	Player      PlayerReference      // single player; zero if PlayerGroup is set
	PlayerGroup PlayerGroupReference // opponents or all players; zero if Player is set
	// PublishLinked, when set, records the cards drawn by a single player under
	// this source-scoped linked key so a later instruction can act on exactly
	// those cards ("Draw three cards and reveal them. You may cast one of them
	// without paying its mana cost.", Mad Wizard's Lair). It is meaningful only
	// for a single-player draw and empty for the common draw.
	PublishLinked LinkedKey
}

// ReorderLibraryTop privately shows Chooser up to Amount cards from the top of
// Player's library and puts those exact cards back in the chosen top-first
// order. If Chooser is unset, Player makes the choice.
type ReorderLibraryTop struct {
	Amount  Quantity
	Player  PlayerReference
	Chooser PlayerReference
}

// LookAtLibraryTop privately shows the top card of Player's library to the
// resolving controller and links its observed identity and zone version for
// later instructions. It does not reveal the card or move it.
type LookAtLibraryTop struct {
	Player                 PlayerReference
	PublishLinked          LinkedKey
	PublishCharacteristics LibraryCardCharacteristics
}

// ShuffleLibrary randomizes a referenced player's library.
type ShuffleLibrary struct {
	Player PlayerReference
}

// ShuffleGraveyardIntoLibrary moves every card in a referenced player's
// graveyard into that player's library and then shuffles it ("shuffle your
// graveyard into your library", The Mending of Dominaria). The library is
// shuffled even when the graveyard is empty (CR 701.x shuffle).
//
// IncludeHand additionally moves every card in the player's hand into the
// library before shuffling ("shuffle your hand and graveyard into your
// library", Midnight Clock). It is false for the graveyard-only shuffle, so the
// zero value preserves the original single-zone behavior.
type ShuffleGraveyardIntoLibrary struct {
	Player      PlayerReference
	PlayerGroup PlayerGroupReference
	IncludeHand bool
}

// LookAtHand lets the source's controller privately look at a referenced
// player's hand. It conveys hidden information only and does not change game
// state (CR 701.x look effects).
type LookAtHand struct {
	Player PlayerReference
}

// ChooseDiscardFromHand makes the resolving spell's controller choose a card
// from a referenced player's revealed hand, which that player then discards
// (the Duress / Thoughtseize / Coercion targeted-discard family). The chooser
// is always the controller; Player names the discarding player. ExcludeCreature
// and ExcludeLand restrict the eligible cards ("noncreature card" /
// "nonland card"), and MaxManaValue, when set, bounds the chosen card's mana
// value ("with mana value N or less", Inquisition of Kozilek).
//
// Selection further restricts the eligible cards to those matching a typed card
// filter ("a creature card", "a land card", "a nonland card"). It is the
// general filter used by the controller's own filtered self-discard ("you may
// discard a creature card") and composes with the exclude flags above: a card
// must satisfy both. The zero Selection imposes no constraint.
type ChooseDiscardFromHand struct {
	Player          PlayerReference
	ExcludeCreature bool
	ExcludeLand     bool
	MaxManaValue    opt.V[int]
	Selection       Selection
}

// Discard causes a referenced player, or every player in a referenced group
// ("each player discards", "each opponent discards"), to discard cards. A
// single referenced player chooses exactly Amount distinct cards when available,
// or every available card when fewer remain. Exactly one of Player or
// PlayerGroup is set.
//
// EntireHand marks a "discard their hand" effect ("Each player discards their
// hand", "Discard your hand"): the affected player discards every card in hand
// and Amount is ignored.
//
// AtRandom marks an "at random" discard ("Discard a card at random."): the
// discarded cards are chosen at random rather than by the player.
//
// KeepInHand marks a hand-equalizing discard (Balance: "Players discard cards
// the same way"): Amount is the number of cards each affected player keeps, and
// each discards the rest of their hand. Each player in APNAP order privately
// chooses which cards to discard, no choice is revealed to the others, and all
// chosen cards are then discarded simultaneously (CR 101.4, 101.4b, 701.9b).
//
// PublishLinked, when set, remembers each discarded card under this key so a
// later instruction can read it ("Discard a card, then ... deals damage equal
// to that card's mana value ..."). It is meaningful only for a single-player,
// non-entire-hand discard.
type Discard struct {
	Amount        Quantity
	Player        PlayerReference      // single player; zero if PlayerGroup is set
	PlayerGroup   PlayerGroupReference // opponents or all players; zero if Player is set
	EntireHand    bool
	AtRandom      bool
	PublishLinked LinkedKey
	// KeepInHand is added last so existing positional definitions keep their meaning.
	KeepInHand bool
}

// Destroy destroys one referenced permanent or every permanent in a referenced group.
type Destroy struct {
	Object ObjectReference
	Group  GroupReference
	// PreventRegeneration marks a destruction that can't be regenerated
	// ("Destroy target creature. It can't be regenerated."). Regeneration
	// shields cannot replace the destruction; indestructibility and shield
	// counters still apply.
	PreventRegeneration bool
}

// AddMana adds mana to the controller's pool.
type AddMana struct {
	Amount Quantity
	// ManaColor is the color of mana produced.
	ManaColor mana.Color
	// ChoiceFrom links a prior Choose{Choice: ResolutionChoiceMana} result
	// to determine the mana color dynamically.
	ChoiceFrom ChoiceKey
	// EntryChoiceFrom reads the mana color from a choice made as the source
	// permanent entered the battlefield (its Permanent.EntryChoices), such as
	// "{T}: Add one mana of the chosen color." Unlike ChoiceFrom, the choice is
	// not published within this instruction sequence; the rules engine seeds it
	// from the source permanent before resolving the ability.
	EntryChoiceFrom ChoiceKey
	// SpendRider, when present, tags each unit of mana produced by this
	// instruction with exact spend-linked semantics. It models triggered riders
	// such as Path of Ancestry and restricted spell effects such as Cavern of
	// Souls while preserving the producing mana ability (CR 605).
	SpendRider opt.V[ManaSpendRider]
	// Player, when present, overrides the recipient of the produced mana. It
	// models triggered abilities that add mana to a referenced object's
	// controller ("its controller adds an additional {G}", Wild Growth) rather
	// than the ability's controller. When absent, mana goes to the controller.
	Player opt.V[PlayerReference]
	// EachControlledColor, when non-nil, makes this instruction produce Amount
	// mana of EACH color among the permanents the recipient controls matching
	// the Selection, rather than a single color ("For each color among
	// permanents you control, add one mana of that color", Bloom Tender). The
	// colors are recomputed at resolution as the union of the matching
	// permanents' colors; an empty set produces no mana (CR 202.2, 605).
	EachControlledColor *Selection
	// CombinationColors, when non-empty, makes this instruction produce Amount
	// mana distributed freely by the recipient among these colors ("add three
	// mana in any combination of {R} and/or {G}", Goblin Clearcutter; "add two
	// mana in any combination of colors", Manamorphose). Each of the Amount mana
	// is independently one of these colors, chosen by the recipient at
	// resolution (CR 106.1b), so a color may receive any share from zero up to
	// the whole amount. It holds two or more distinct basic colors and is
	// mutually exclusive with ManaColor, ChoiceFrom, EntryChoiceFrom,
	// EachControlledColor, and SpendRider. Amount may be fixed or dynamic.
	CombinationColors []mana.Color
	// PersistUntilEndOfTurn, when set, makes the mana produced by this
	// instruction not empty as steps and phases end for the rest of the turn
	// (the CR 500.5 exception used by "Until end of turn, you don't lose this
	// mana as steps and phases end", Grand Warlord Radha). The mana is added to
	// the recipient's pool as persistent mana (Pool.AddPersistent); it is
	// released at end-of-turn cleanup so it empties normally thereafter.
	PersistUntilEndOfTurn bool
	// PersistUntilEndOfCombat, when set, keeps mana produced during combat
	// through its step boundaries, including end-of-combat priority (CR
	// 500.5a, 511.2, 702.189a). Unspent mana empties as the combat phase
	// ends. If both fields are set, the longer turn duration prevails.
	PersistUntilEndOfCombat bool
}

// AddCounter places counters on a referenced permanent. An all-target-permanents
// Object places the stated amount on each legal target simultaneously unless
// Distribute is set. A target Object whose slot holds a targeted exiled card
// ("target permanent or suspended card") puts the counters on that card instead.
type AddCounter struct {
	Amount      Quantity
	Object      ObjectReference // single permanent or targeted exiled card; zero if Group is set
	Group       GroupReference  // every permanent in a group; zero if Object is set
	CounterKind counter.Kind
	// AllKinds doubles every kind of counter already on Object: the runtime adds,
	// for each counter kind present, that many more, ignoring Amount and
	// CounterKind. It backs "double the number of each kind of counter on
	// <permanent>" (Vorel of the Hull Clade) and is set only with a single
	// Object, never a Group.
	AllKinds bool
	// ChooseOne makes the resolving controller choose exactly one permanent from
	// Group to receive the counters, rather than every member ("put a vigilance
	// counter on a creature you control", Ajani Fells the Godsire chapter II). It
	// is set only with a Group and an empty Object; when no group member exists
	// the effect does nothing.
	ChooseOne bool
	// KindChoices, when non-empty, lets the resolving controller choose one
	// counter kind from this list to place, ignoring CounterKind ("Put a +1/+1
	// counter or a loyalty counter on it.", Elspeth Conquers Death chapter III).
	// It holds two or more distinct, permanent-placeable kinds and is set only
	// with a single Object, never a Group or AllKinds.
	KindChoices []counter.Kind
	// Distribute makes the resolving controller split Amount counters among the
	// permanents chosen for a target spec, each receiving at least one ("Distribute
	// three +1/+1 counters among one, two, or three target creatures"). It is the
	// counter analog of Damage.Divided: Object addresses the target spec through an
	// AllTargetPermanents reference, and it is set only with that Object, never a
	// Group, AllKinds, ChooseOne, or KindChoices.
	Distribute bool
	// DoubleKind doubles the CounterKind already on each permanent in Group: every
	// member receives as many more counters of CounterKind as it currently has,
	// ignoring Amount. It backs "double the number of +1/+1 counters on each
	// creature you control" (Bristly Bill, Spine Sower). It is set only with a
	// Group, never an Object, AllKinds, ChooseOne, KindChoices, or Distribute. The
	// single-object and one-target forms use a dynamic ObjectCounters Amount.
	DoubleKind bool
	// PublishLinked, when set, remembers the single permanent the counters were
	// placed on under this key so a later linked effect (such as a delayed
	// attacker-declared trigger that binds to that creature) can resolve it. It is
	// set only with a single Object, never a Group.
	PublishLinked LinkedKey
}

// AddPlayerCounter places counters on a referenced player or group of players.
// Exactly one of Player or PlayerGroup must be set.
type AddPlayerCounter struct {
	Amount      Quantity
	Player      PlayerReference
	PlayerGroup PlayerGroupReference
	CounterKind counter.Kind
}

// MoveCounters moves counters from a source to a target permanent. When AllKinds
// is set every counter on the source moves regardless of kind and Amount is
// ignored ("Move all counters from this permanent onto target creature.");
// otherwise only Amount counters of CounterKind move ("Move a +1/+1 counter from
// this creature onto target creature."). When Distribute is set the counters are
// not moved to a single Object but distributed by the controller among the
// permanents of Group, one counter at a time, until the controller stops or the
// source runs out ("move any number of +1/+1 counters from this creature onto
// other creatures.").
type MoveCounters struct {
	Amount      Quantity
	Object      ObjectReference
	CounterKind counter.Kind
	Source      CounterSourceSpec
	AllKinds    bool
	// Group is the destination group of a distributed move ("move any number of
	// counters ... onto other creatures"); the controller distributes the
	// source's counters among its members. It is nil for the single-target forms.
	// It is held by pointer so the embedded GroupReference does not inflate the
	// heavily value-passed MoveCounters past the by-value size budget.
	Group      *GroupReference
	Distribute bool
	// ChooseKind moves one counter of a single kind the controller chooses among
	// the kinds present on the source ("Move a counter from target permanent you
	// control onto a second target permanent."). Amount counters of the chosen
	// kind move; CounterKind and AllKinds are ignored. It is false for a
	// named-kind move and the kind-agnostic AllKinds move.
	ChooseKind bool
}

// ApplyContinuous applies continuous effects to a target (or globally).
// A single Object may also refer to a spell for LayerColor effects.
// PublishLinked remembers the affected permanent or the distinct members of
// the applied groups for a later linked effect, such as a delayed sacrifice.
//
// When ChooseFrom is set, the resolving controller instead chooses up to
// ChooseUpTo distinct permanents from that group at resolution and the
// continuous effects are applied to each chosen permanent ("up to that many
// target lands you control become 3/3 creatures ...", Primal Adversary). The
// ChooseUpTo amount may be dynamic, so a payment-count or other resolution
// number can bound the selection. Object and ChooseFrom are mutually exclusive.
type ApplyContinuous struct {
	Object            opt.V[ObjectReference]
	ContinuousEffects []ContinuousEffect
	Duration          EffectDuration
	PublishLinked     LinkedKey

	// EndCost lets the resolving ability's controller pay to end all layers
	// of this effect as one special action (CR 116.2c). The operation must
	// affect its battlefield source and have no other duration.
	EndCost opt.V[cost.Mana]
	// RemoveResolvingAbility makes a source lose the ordinary (non-keyword)
	// activated ability that created the effect, but no other abilities.
	RemoveResolvingAbility bool

	ChooseFrom GroupReference
	ChooseUpTo Quantity
	Prompt     string
}

// ApplyRule creates rule effects for a target (or globally).
type ApplyRule struct {
	Object      opt.V[ObjectReference]
	RuleEffects []RuleEffect
	Duration    EffectDuration
}

// PlayerMayPayGenericOrRule offers Player the option to pay a generic mana
// amount. When Player declines or cannot pay, it installs RuleEffects on that
// player's permanents for Duration. It models the "that opponent may pay {X},
// where X is the number of cards in their hand. If they don't, they can't
// attack you this combat." punisher (Champions of Minas Tirith), where Amount
// is the payer's hand size and RuleEffects prohibit that player's creatures
// from attacking the resolving controller.
type PlayerMayPayGenericOrRule struct {
	Player      PlayerReference
	Amount      Quantity
	RuleEffects []RuleEffect
	Duration    EffectDuration
}

// ModifyPT modifies a permanent's power and/or toughness.
type ModifyPT struct {
	Object         ObjectReference
	PowerDelta     Quantity
	ToughnessDelta Quantity
	Duration       EffectDuration
	PublishLinked  LinkedKey
}

// Fight makes two permanents fight each other.
type Fight struct {
	Object        ObjectReference
	RelatedObject ObjectReference
}

// CorrelatedFight pairs the permanents of two object-scoped linked groups by
// shared list position and makes each pair fight (CR 701.12). It backs "Each of
// those tokens fights a different one of those creatures." (Ezuri's Predation):
// Subjects names the linked group of tokens a prior CreateToken published under
// PublishLinked, and Objects names the linked group of counted permanents the
// same CreateToken snapshotted under PublishCountGroup. Both groups preserve the
// order in which the CreateToken remembered them, so pairing by position gives a
// stable one-to-one correspondence between each token and the counted creature
// it was created for. Pairs are formed over the shorter of the two lists, so
// extra tokens minted by a token-doubling replacement (more subjects than
// objects) or counted permanents with no surviving token stay unpaired and never
// fight. Each pair fights only while both permanents are still creatures on the
// battlefield, so a permanent that left the battlefield between creation and the
// fight simply skips its pair rather than fighting a stale object.
type CorrelatedFight struct {
	Subjects LinkedKey
	Objects  LinkedKey
}

// Tap taps one referenced permanent or every permanent in a referenced group
// ("Tap all creatures your opponents control."). Exactly one of Object or Group
// is set.
//
// When Choose is set, the Chooser (the resolving controller when unset)
// instead chooses which untapped members of Group to tap, without targeting
// ("you may tap an untapped creature you control. If you do, ..."). The chosen
// permanents become tapped simultaneously. The instruction's result succeeds
// only when the chosen tap was performed, so it can gate an "if you do" or
// reflexive "when you do" tail, and its amount is the number tapped. When
// PublishLinked is set, the tapped permanents are recorded under that key.
type Tap struct {
	Object ObjectReference
	Group  GroupReference

	Choose        TapChoice
	Amount        Quantity
	Chooser       PlayerReference
	PublishLinked LinkedKey
}

// TapChoice selects how many untapped members of a Tap group the chooser taps.
type TapChoice uint8

// TapChoice values.
const (
	// TapChoiceNone taps the referenced object or every group member.
	TapChoiceNone TapChoice = iota
	// TapChoiceExactly taps exactly Amount chosen untapped members ("tap two
	// untapped creatures you control"). With fewer eligible members nothing is
	// tapped and the result fails.
	TapChoiceExactly
	// TapChoiceUpTo taps zero through Amount chosen untapped members.
	TapChoiceUpTo
	// TapChoiceAnyNumber taps any number of chosen untapped members. The
	// number tapped is the result amount, the X of "tap X untapped ...".
	TapChoiceAnyNumber
)

// TapOrUntap lets the controller choose to tap or untap the referenced
// permanent ("Tap or untap target creature."). The choice is made when the
// instruction resolves.
type TapOrUntap struct {
	Object ObjectReference
}

// Search searches a player's library for cards matching spec. PublishLinked may
// retain the permanent created by an exact singular battlefield search. When
// Controller is set, a found card put onto the battlefield enters under that
// player's control instead of the searching player's ("put it onto the
// battlefield ... under target player's control", Yavimaya Dryad).
// Search has one referenced player, or every player in a referenced group
// ("each player searches their library"), search a library. Exactly one of
// Player or PlayerGroup is set. When PlayerGroup is set every member searches
// their own library and any found permanent enters under that searcher's
// control, so Controller must be unset.
type Search struct {
	Player        PlayerReference
	PlayerGroup   PlayerGroupReference
	Spec          SearchSpec
	Amount        Quantity
	Controller    opt.V[PlayerReference]
	PublishLinked LinkedKey
}

// Reveal reveals cards from a player's zone and optionally links them.
type Reveal struct {
	Amount                 Quantity
	Player                 PlayerReference
	Recipient              opt.V[PlayerReference]
	PublishLinked          LinkedKey
	Card                   CardReference
	PublishCharacteristics LibraryCardCharacteristics
}

// PutOnBattlefield puts a card or linked object onto the battlefield. Sources
// moves multiple referenced cards simultaneously; exactly one of Source or
// Sources must be set.
// PublishLinked retains every fresh permanent that actually entered.
type PutOnBattlefield struct {
	Source BattlefieldSource
	// Sources selects a simultaneous batch of referenced cards or exclusively
	// original-source producer channels. The latter return their exact exile
	// union under each card's owner's control unless Recipient overrides it.
	Sources   []BattlefieldSource
	Recipient opt.V[PlayerReference]
	// Selection filters each original-source producer candidate in exile before
	// entry. It supports the noncontextual characteristics accepted by
	// ValidateResultObjectSelection; other source namespaces must leave it unset.
	Selection         Selection
	ContinuousEffects []ContinuousEffect
	EntryTapped       bool
	// EntryAttacking puts each creature that enters onto the battlefield
	// attacking (CR 508.4), the "return that card to the battlefield tapped and
	// attacking" rider; it composes with EntryTapped. Each entered creature's
	// controller chooses its defender through the same entry-attack choice as
	// CreateToken.EntryAttacking. It never "attacked", and outside a combat in
	// which that controller is the attacking player, or with no defender to
	// attack, the permanent simply enters without attacking (CR 506.3, 508.4a).
	EntryAttacking bool
	// EntryTransformed makes a transforming double-faced card enter the
	// battlefield converted, as its back face, backing "return it to the
	// battlefield converted" (CR 712). It is honored only for a transforming
	// double-faced card entering from its front face and is ignored otherwise.
	EntryTransformed bool
	// EntryAttachedTo makes a single referenced Aura card enter attached to
	// this permanent without targeting it. If the attachment is undefined or
	// illegal, the Aura stays in its current zone (CR 303.4i).
	EntryAttachedTo opt.V[ObjectReference]
	EntryCounters   []CounterPlacement
	PublishLinked   LinkedKey
	// LinkedReturnZones is the ordered set of non-battlefield zones a
	// LinkedBattlefieldSource return may pull its linked card from. nil means
	// exile-only, the default for exile-until and blink returns (Palace Jailer,
	// Oblivion Ring), which must return the card only while it remains the same
	// object in exile and do nothing once it has left. A sacrifice-then-return
	// effect that put the card into the graveyard sets {zone.Graveyard} so it
	// returns that card from the graveyard. When Source is a captured-card
	// reference, an explicitly non-empty list applies the same zone restriction.
	LinkedReturnZones []zone.Type
}

// LinkedReturnZonesOrExile returns the ordered non-battlefield zones a
// LinkedBattlefieldSource return may pull its linked card from, defaulting to
// exile-only when unset.
func (p PutOnBattlefield) LinkedReturnZonesOrExile() []zone.Type {
	if len(p.LinkedReturnZones) == 0 {
		return []zone.Type{zone.Exile}
	}
	return p.LinkedReturnZones
}

// CreateToken creates one or more tokens. EntryTapped makes every created token
// enter the battlefield tapped, matching "Create a tapped ... token." wording.
// EntryAttacking puts every created token onto the battlefield already attacking
// (CR 508.4), matching "... token that's tapped and attacking." wording; it has
// effect only while the token's controller is the attacking player in an active
// combat and is otherwise ignored, leaving the token to enter normally.
type CreateToken struct {
	Amount    Quantity
	Source    TokenSource
	Recipient opt.V[PlayerReference]
	// RecipientGroup, when set, creates the token for each player in the group
	// rather than for a single recipient ("Each player creates a 1/1 white
	// Soldier creature token.", "Each opponent creates a Treasure token."). The
	// handler resolves the group and creates the token amount for every member in
	// APNAP order. It is mutually exclusive with Recipient and unset for the
	// single-recipient forms.
	RecipientGroup PlayerGroupReference
	EntryTapped    bool
	EntryAttacking bool
	// EntryAttachedTo, when set, makes each created token enter attached to the
	// referenced permanent. The attachment is established before enter-the-
	// battlefield and token-created events are emitted, so event snapshots observe
	// the token in its entered-attached state.
	EntryAttachedTo opt.V[ObjectReference]
	// EntryAttackingDefender, when set, puts every created token onto the
	// battlefield attacking the referenced defending player instead of asking
	// its controller to choose among combat defenders. It is used by effects whose
	// attack trigger and token entry name the same player ("attacking that
	// opponent"). It is mutually exclusive with EntryAttacking,
	// AttackEachOtherOpponent, and AttackSameAsSource.
	EntryAttackingDefender opt.V[PlayerReference]

	// AttackEachOtherOpponent, when set, creates one token for each opponent of
	// the ability's controller other than the defending player of the attack
	// that triggered the ability, offering the controller a separate "you may"
	// for each such opponent and putting each accepted token onto the
	// battlefield tapped and attacking that opponent (CR 508.4). It backs the
	// myriad keyword (CR 702.116): "for each opponent other than the defending
	// player, you may create a token that's a copy of this creature that's
	// tapped and attacking that player." The recipient of every token is the
	// controller regardless of which opponent it attacks; Recipient and
	// RecipientGroup are ignored. It is unset for ordinary token creation.
	AttackEachOtherOpponent bool

	// AttackSameAsSource, when set, puts each created token onto the battlefield
	// attacking the same player or planeswalker the ability's source creature is
	// attacking in the current combat (CR 508.4, CR 702.169b). It backs the
	// mobilize keyword's "create N tapped and attacking 1/1 red Warrior creature
	// tokens": the tokens join the source's attack rather than being declared
	// against a freely chosen defender. It reads the source's live attack
	// declaration, falling back to the defending player recorded on the trigger
	// event if the source has left combat. Unlike EntryAttacking it never prompts
	// for a defender. It is unset for ordinary token creation and is mutually
	// exclusive with EntryAttacking and AttackEachOtherOpponent.
	AttackSameAsSource bool
	// AttackSameAsObject, when set, puts each created token onto the battlefield
	// attacking the same player, planeswalker, or battle as the referenced
	// attacking permanent. It is mutually exclusive with every other attack-entry
	// mode.
	AttackSameAsObject opt.V[ObjectReference]

	// EntryBlocking, when set, puts each created token onto the battlefield
	// blocking the referenced attacking creature ("create a 1/1 ... token that's
	// blocking that creature", CR 509.4). A token blocks only if that creature is
	// still attacking and the token's controller is a defending player for it
	// (CR 509.4a); otherwise it simply enters. It is mutually exclusive with every
	// attack-entry mode and with EntryBlockingCopySource.
	EntryBlocking opt.V[ObjectReference]
	// EntryBlockingCopySource, for a TokenCopySourceEachInGroup copy, puts each
	// created copy onto the battlefield blocking the creature it copies ("create
	// a token that's a copy of that creature that's blocking that creature",
	// Mirror Match), under the same CR 509.4a conditions as EntryBlocking.
	EntryBlockingCopySource bool

	// MustAttackEachOpponentThisTurn, when set, creates Amount tokens for each
	// living opponent of the ability's controller ("For each opponent, create a
	// token copy that attacks that opponent this turn if able.", Encore,
	// CR 702.141a). Every token is created under the controller in one
	// simultaneous event and enters untapped unless EntryTapped is set; it does
	// not enter attacking. Each created token is then bound to exactly one of
	// those opponents by its own directed must-attack requirement lasting this
	// turn (CR 508.1d), so the requirement follows that token rather than the
	// cohort. Opponents are visited in APNAP order, and the created tokens are
	// assigned to them round-robin in creation order so token-creation
	// replacement effects that add tokens still give every opponent its share.
	// It is mutually exclusive with Recipient, RecipientGroup and every
	// attack-entry mode, and is unset for ordinary token creation.
	MustAttackEachOpponentThisTurn bool

	// Power and Toughness, when set, override the source definition's printed
	// power and toughness with a dynamic amount evaluated once at creation
	// ("create an X/X ... token, where X is the amount of life you gained this
	// turn."). Both are set together; the handler clones the token definition and
	// fixes its power and toughness to the resolved value so the token keeps that
	// size for its lifetime. They are unset for tokens with a printed
	// power/toughness.
	Power     opt.V[Quantity]
	Toughness opt.V[Quantity]

	// PublishLinked, when set, remembers each created token as an object-scoped
	// linked object so a later instruction can reference it ("create a 0/0 black
	// Phyrexian Germ creature token, then attach this Equipment to it.", Living
	// weapon). It is unused when empty.
	PublishLinked LinkedKey

	// PublishCountGroup, when set, remembers the permanents counted by a
	// DynamicAmountCountSelector Amount as an object-scoped linked group under
	// this key, snapshotting exactly the permanents whose count set the token
	// amount. It lets a later correlated instruction ("Each of those tokens
	// fights a different one of those creatures.", Ezuri's Predation) pair each
	// created token with a distinct counted permanent by shared list position. It
	// is honored only when Amount is a DynamicAmountCountSelector dynamic amount
	// and is unused when empty.
	PublishCountGroup LinkedKey
}

// ShufflePermanentIntoLibrary shuffles the referenced permanent into its owner's library.
type ShufflePermanentIntoLibrary struct {
	Object ObjectReference
}

// PutLinkedExiledCardsInLibrary moves every card a sibling clause exiled under
// LinkedKey from exile to its owner's library, to the bottom when Bottom is set.
// RandomOrder puts each owner's arriving cards in a hidden random order;
// otherwise each owner privately chooses the order of their cards arriving
// together (CR 401.4). Either is decided after the replacement choices so
// those choices do not reveal it.
// The legacy LinkedKey form reads and then clears one resolution's published
// link (Tibalt's Trickery's "the exiled cards").
//
// LinkedProducer instead reads the declared original-source channel every
// resolution and copy of the producing body accumulates on this permanent
// occurrence (CR 607.2a), backing "The owner of each card exiled with <this
// permanent> puts that card on the bottom of their library." (Trial of a Time
// Lord, whose chapters I, II and III each exile a card). Only the exact exiled
// incarnations still in exile move; the channel is not consumed. Exactly one of
// LinkedKey and LinkedProducer is set.
type PutLinkedExiledCardsInLibrary struct {
	LinkedKey      LinkedKey
	LinkedProducer LinkedProducerKey
	Bottom         bool
	RandomOrder    bool
}

// PartitionExiledCostCards disposes of the cards exiled to pay the resolving
// ability's activation cost by having one player choose a single card ("that
// card") and routing it and the remaining cards to two destinations. When
// ChooserOpponent is set, the next opponent of the ability's controller in turn
// order chooses; otherwise the controller chooses. The chosen card goes to the
// bottom of its owner's library when ChosenToLibraryBottom is set (top
// otherwise); every other exiled card returns to the battlefield under the
// controller's control, tapped when OtherEntersTapped is set. It backs "An
// opponent chooses one of the exiled cards. You put that card on the bottom of
// your library and return the other to the battlefield tapped." (Coin of Fate),
// reading the resolving object's cost-exiled card IDs. Only cards still in exile
// are considered, so a card that already moved is skipped.
type PartitionExiledCostCards struct {
	ChooserOpponent       bool
	ChosenToLibraryBottom bool
	OtherEntersTapped     bool
}

// StartEngines starts engine effects for a player.
type StartEngines struct {
	Player PlayerReference
}

// BecomeMonarch makes the referenced player the monarch (CR 720). At most one
// player is the monarch at a time, so the runtime clears any prior monarch when
// it applies this primitive. It backs "you become the monarch" and "target
// player becomes the monarch".
type BecomeMonarch struct {
	Player PlayerReference
}

// CantBecomeMonarch blocks the referenced player from becoming the monarch for
// the rest of the turn ("You can't become the monarch this turn.", Jared
// Carthalion). The runtime sets a per-turn flag the monarch-designation code
// honors; it is cleared as the next turn begins.
type CantBecomeMonarch struct {
	Player PlayerReference
}

// VentureIntoDungeon performs the "venture into the dungeon" keyword action (CR
// 309.6). If the referenced player is not in a dungeon, they choose one of the
// three ordinary dungeons and enter its first room; if they are already in a
// dungeon, they advance to the next room (choosing among branches). The entered
// room's ability then triggers on the stack. It backs "venture into the
// dungeon".
type VentureIntoDungeon struct {
	Player PlayerReference
}

// VentureIntoUndercity performs the "venture into Undercity" keyword action. If
// the referenced player is already in a dungeon, they advance that dungeon; if
// not, they enter the Undercity dungeon (the only way to enter it). It backs
// "venture into Undercity".
type VentureIntoUndercity struct {
	Player PlayerReference
}

// TakeInitiative makes the referenced player take the initiative (CR 720), even
// if they already have it, and then venture into Undercity. At most one living
// player has the initiative at a time, so the runtime clears any prior holder.
// It backs "you take the initiative" and "target player takes the initiative".
type TakeInitiative struct {
	Player PlayerReference
}

// RevealPutOntoBattlefield reveals the top Look cards of a player's library,
// lets that player put one card matching Selection from among them onto the
// battlefield with Counters counters of CounterKind and, when GrantKeyword is
// set, that keyword until KeywordDuration expires, then shuffles the library
// when Shuffle is set. It backs Undercity's Throne of the Dead Three ("Reveal
// the top ten cards of your library. Put a creature card from among them onto
// the battlefield with three +1/+1 counters on it. It gains hexproof until your
// next turn. Then shuffle.").
type RevealPutOntoBattlefield struct {
	Player          PlayerReference
	Look            Quantity
	Selection       Selection
	Counters        Quantity
	CounterKind     counter.Kind
	GrantKeyword    opt.V[Keyword]
	KeywordDuration EffectDuration
	Shuffle         bool
}

// CastLinkedCardForFree lets the resolving controller cast, without paying its
// mana cost, up to one card from the object-scoped linked group named LinkID
// (the cards a prior instruction published, such as the cards just drawn). Only
// cards still in Player's hand are castable. It backs "you may cast one of them
// without paying its mana cost" (Dungeon of the Mad Mage's Mad Wizard's Lair).
type CastLinkedCardForFree struct {
	Player PlayerReference
	LinkID LinkedKey
}

// RollDiceCreateTokens rolls Dice dice with Sides sides each, sums the results,
// and creates that many tokens from Source for the resolving controller. It
// backs "Roll 2d4 and create that many Treasure tokens." (Baldur's Gate
// Wilderness's Reithwin Tollhouse).
type RollDiceCreateTokens struct {
	Dice   int
	Sides  int
	Source TokenSource
}

// RevealToHandDrainManaValue reveals the top Amount cards of the resolving
// controller's library, puts them into their hand, and makes each opponent lose
// life equal to the total mana value of those cards. It backs Baldur's Gate
// Wilderness's Ansur's Sanctum ("Reveal the top four cards of your library and
// put them into your hand. Each opponent loses life equal to those cards' total
// mana value.").
type RevealToHandDrainManaValue struct {
	Amount Quantity
}

// GoadForEachOpponent goads up to one creature each opponent of the resolving
// controller controls, chosen by the controller. It backs Baldur's Gate
// Wilderness's Grymforge ("For each opponent, goad up to one target creature
// that player controls.").
type GoadForEachOpponent struct{}

// CreateCommanderCopyToken creates a token that is a copy of one of the resolving
// controller's commanders, except it is not legendary. It backs Baldur's Gate
// Wilderness's Circus of the Last Days.
type CreateCommanderCopyToken struct{}

// GainCityBlessing is the spell form of ascend (CR 702.131a): as the spell
// resolves, before its other instructions, its controller gets the city's
// blessing if they control ten or more permanents and don't already have it.
// The city's blessing is player-level persistent state that is never removed.
// It always acts on the resolving object's controller and carries no payload.
type GainCityBlessing struct{}

// SetClassLevel sets the class level of a referenced Class permanent.
type SetClassLevel struct {
	Object ObjectReference
	Amount Quantity
}

// Monstrosity makes a referenced creature monstrous.
type Monstrosity struct {
	Object ObjectReference
	Amount Quantity
}

// DiscoverCards performs a discover for N.
type DiscoverCards struct {
	Amount Quantity
}

// Amass performs the amass keyword action (CR 701.44): the controller puts
// Amount +1/+1 counters on an Army they control, first creating a 0/0 black
// Army creature token of Subtype if they control none.
type Amass struct {
	Amount  Quantity
	Subtype types.Sub
}

// Incubate performs the incubate keyword action (CR 701.55): the recipient
// creates an Incubator token with Amount +1/+1 counters on it. An Incubator
// token is a colorless artifact with "{2}: Transform this artifact." whose back
// face is a 0/0 colorless Phyrexian artifact creature (CR 701.55a-c); the
// +1/+1 counters carry through the transform, so the creature side has power
// and toughness equal to Amount. Recipient names the creating player when set
// (an exiled permanent's controller for "its controller incubates X"); it
// defaults to the resolving object's controller. Incubate 0 still creates the
// token with no counters (CR 701.55a places no minimum).
type Incubate struct {
	Amount    Quantity
	Recipient opt.V[PlayerReference]
}

// EmpowerJace performs the empower Jace keyword action (CR 701.71a): if the
// resolving controller doesn't control a Jace planeswalker token, they create a
// blue Jace planeswalker token with 0 loyalty, "[−1]: Surveil 1," and
// "[−3]: Draw a card." They then choose a Jace planeswalker token they control
// and put Amount loyalty counters on it. Only tokens qualify: a nontoken Jace
// planeswalker neither receives the counters nor prevents the token's creation,
// while a Jace planeswalker token obtained another way (such as a token copy)
// does. Several controlled Jace planeswalker tokens give the controller a choice.
type EmpowerJace struct {
	Amount Quantity
}

// Renown performs the renown keyword action (CR 702.111): if the referenced
// permanent is not already renowned, the controller puts Amount +1/+1 counters
// on it and it becomes renowned. A renowned permanent is left unchanged, so the
// effect applies at most once.
type Renown struct {
	Object ObjectReference
	Amount Quantity
}

// Adapt performs the Adapt keyword action (CR 701.43): if the referenced
// creature has no +1/+1 counters on it, the controller puts Amount +1/+1
// counters on it. A creature that already has a +1/+1 counter is left
// unchanged, so the effect applies only while the creature is uncountered.
type Adapt struct {
	Object ObjectReference
	Amount Quantity
}

// Bolster performs the bolster keyword action (CR 701.37): the controller
// chooses a creature with the least toughness among creatures they control,
// then puts Amount +1/+1 counters on that creature. If several creatures are
// tied for the least toughness, the controller chooses one of them; if the
// controller controls no creatures, nothing happens. When PublishLinked is set,
// the chosen creature is remembered under that key so a later linked effect
// (such as "the chosen creature gains trample" or a delayed trigger watching
// that creature deal combat damage) can resolve it.
type Bolster struct {
	Amount        Quantity
	PublishLinked LinkedKey
}

// Connive performs the connive keyword action (CR 702.154): the controller of
// the conniving permanent draws Amount cards, then discards Amount cards, and a
// +1/+1 counter is placed on Object for each nonland card discarded this way.
// Player draws and discards (the conniving permanent's controller) and Object is
// the conniving permanent that receives the counters.
type Connive struct {
	Object ObjectReference
	Player PlayerReference
	Amount Quantity
}

// BecomeSaddled performs the Saddle keyword action (CR 702.166): the referenced
// Mount becomes saddled until end of turn. The saddled state is cleared during
// cleanup. The effect is idempotent; saddling an already-saddled Mount leaves it
// unchanged.
type BecomeSaddled struct {
	Object ObjectReference
}

// Pay prompts the controller to pay an optional cost during resolution.
// The instruction's Optional field controls whether declining is allowed.
// Results are published via the Instruction.PublishResult for downstream ResultGate checks.
type Pay struct {
	Payment ResolutionPayment
	Prompt  string
}

// PayRepeatedly prompts the controller to pay an optional cost any number of
// times during resolution and records how many times it was paid ("you may pay
// {1}{G} any number of times.", the Adversary cycle; "you may pay {2} any number
// of times.", Squad; "you may pay {1}{G} any number of times.", Taste of
// Paradise). The controller is offered Payment repeatedly; each accepted and
// successful payment increases the recorded count by one, and the loop stops the
// first time the controller declines or can no longer pay. The final count is
// published under PublishCount as a ResolutionChoiceNumber result so a later
// instruction reads it through DynamicAmountChosenNumber ("put that many +1/+1
// counters on this creature", "create that many tokens"). A count of zero is
// published when the controller never pays, which lets a gated reflexive payoff
// resolve to nothing. The loop is bounded by an internal cap so a free or
// fully-affordable cost cannot iterate without limit.
//
// MaxCount, when set, bounds the number of payments to a rules-derived amount
// evaluated as the instruction resolves (negative values are treated as zero).
// It backs "pay {X}, where X is less than or equal to <triggering amount>"
// (Well of Lost Dreams' "pay {X}, where X is less than or equal to the amount of
// life you gained"): the per-unit cost is offered up to that many times so the
// published count is the chosen X, never exceeding the triggering quantity. When
// MaxCount is absent the loop uses only the internal cap.
type PayRepeatedly struct {
	Payment      ResolutionPayment
	PublishCount ResultKey
	Prompt       string
	MaxCount     opt.V[*DynamicAmount]
}

// Choose makes a resolution-time choice and publishes it via PublishChoice.
type Choose struct {
	Choice        ResolutionChoice
	PublishChoice ChoiceKey
}

// GainLife causes a referenced player or group of players to gain life.
// Exactly one of Player or PlayerGroup must be set.
type GainLife struct {
	Amount      Quantity
	Player      PlayerReference
	PlayerGroup PlayerGroupReference
}

// LoseLife causes a referenced player or group of players to lose life.
// Exactly one of Player or PlayerGroup must be set.
type LoseLife struct {
	Amount      Quantity
	Player      PlayerReference
	PlayerGroup PlayerGroupReference
}

// SourcePowerToughness identifies which source characteristic participates in
// a numerical exchange.
type SourcePowerToughness int

// Source power/toughness choices.
const (
	SourcePowerToughnessNone SourcePowerToughness = iota
	SourcePower
	SourceToughness
)

// ExchangeLifeTotalWithSourceCharacteristic exchanges Player's life total with
// the resolving source permanent's current power or toughness.
type ExchangeLifeTotalWithSourceCharacteristic struct {
	Player         PlayerReference
	Characteristic SourcePowerToughness
}

// PlayerLosesGame causes a referenced player to lose the game (CR 104.3a). The
// player is marked to lose; state-based actions remove them the next time they
// are checked.
type PlayerLosesGame struct {
	Player PlayerReference
}

// PlayerWinsGame causes a referenced player to win the game (CR 104.2a). A
// player winning a two-or-more-player game means every other player loses, so
// each other still-active player is marked to lose; state-based actions remove
// them the next time they are checked, leaving the referenced player as the
// last one standing.
type PlayerWinsGame struct {
	Player PlayerReference
}

// ExileEntireHand exiles every card in Player's hand at once with no choice,
// modeling the involuntary whole-hand wording "exile all cards from your hand."
// (Wormfang Behemoth). Each exiled card is remembered under LinkedKey, keyed by
// the source permanent's card identity, so a paired ReturnExiledCardsToHand on
// the same face returns exactly that set when the source leaves. LinkedKey must
// be set; the exiled cards are otherwise unrecoverable.
type ExileEntireHand struct {
	Player    PlayerReference
	LinkedKey LinkedKey
}

// ReturnExiledCardsToHand returns the cards an earlier ExileEntireHand exiled
// under LinkedKey to their owners' hands, modeling "return the exiled cards to
// their owner's hand." (Wormfang Behemoth). It consumes the source-keyed linked
// set the paired exile published and clears it after returning; cards no longer
// in exile are skipped. LinkedKey must be set.
type ReturnExiledCardsToHand struct {
	LinkedKey LinkedKey
}

// ReturnExiledCardsWithCounter moves every card that Player owns in the exile
// zone bearing at least one Counter-kind named marker counter to Player's hand
// ("Put all exiled cards you own with intel counters on them into your hand.",
// Flamewar, Brash Veteran). It is the return companion to the exile-with-named-
// counter substrate: the counters recorded in Game.CardCounters when the cards
// were exiled select exactly which cards return, so any card that uses a named
// marker counter (croak, intel, void, collection, ...) benefits without the
// primitive naming a specific counter. Cards without the counter, and cards
// owned by other players, are unaffected; an empty result is a legal no-op. The
// counters are cleared as the cards leave exile.
type ReturnExiledCardsWithCounter struct {
	Player  PlayerReference
	Counter counter.Kind
}

// ChampionExile is the Champion keyword enters-the-battlefield action (CR
// 702.71): the source's controller exiles another permanent they control
// matching Selection, remembering it under LinkedKey (an exile-until-leaves
// link) so the paired return brings it back when the source leaves. When the
// controller controls no other matching permanent, they instead sacrifice the
// source so nothing is championed. Selection's ExcludeSource models the
// "another" qualifier. LinkedKey must be set; the exiled card is otherwise
// unrecoverable.
type ChampionExile struct {
	Selection Selection
	LinkedKey LinkedKey
}

// ReturnLinkedExiledCardsToBattlefield returns up to Amount cards a sibling
// exile-until-leaves clause exiled under LinkedKey to the battlefield under
// their owners' control; Chooser picks which cards return when more than Amount
// remain in exile. When RestToLibraryBottom is set, every remaining linked card
// moves to the bottom of its owner's library. It models the partial Saga payoff
// "Return N cards exiled with this Saga to the battlefield under their owners'
// control and put the rest on the bottom of their owners' libraries." (Vault 13:
// Dweller's Journey). It consumes and clears the link after resolving, so the
// synthesized leaves-the-battlefield safety-net return finds nothing left.
// LinkedKey must be set.
type ReturnLinkedExiledCardsToBattlefield struct {
	Chooser             PlayerReference
	LinkedKey           LinkedKey
	Amount              Quantity
	RestToLibraryBottom bool
}

// EachPlayerChooseDestroy has every player, in turn order starting with the
// resolving controller, choose up to one permanent from a single shared
// candidate pool — the battlefield permanents matching Selection evaluated
// relative to the ability's controller — and then destroys every chosen
// permanent simultaneously. It models "Starting with you, each player may
// choose an artifact or enchantment you don't control. Destroy each permanent
// chosen this way." (Druid of Purification): each player is their own chooser,
// the pool is controller-relative and identical for every chooser (so
// Selection's Controller resolves against the source, letting "you don't
// control" offer the same permanents to all), and a permanent chosen by more
// than one player is destroyed once. Optional models the "may" so a player may
// decline even when the pool is non-empty; when false every player with a
// non-empty pool must choose one. PreventRegeneration carries a "can't be
// regenerated" rider onto the simultaneous destroy.
type EachPlayerChooseDestroy struct {
	Selection           Selection
	Optional            bool
	PreventRegeneration bool
}

// OptionalCounterForEachPlayer offers each member of Players, in APNAP order,
// the option to choose one permanent they control matching Selection and put
// Amount counters of CounterKind on it. A player with no matching permanent is
// not offered the choice. Each accepting member is both the chooser and the
// counter-placement controller, so replacement effects use that player's
// semantics rather than the resolving ability's controller. PublishLinked, when
// set, is cleared before the offers begin and records only permanents that
// actually received at least one counter after replacements.
type OptionalCounterForEachPlayer struct {
	Players       PlayerGroupReference
	Selection     Selection
	Amount        Quantity
	CounterKind   counter.Kind
	PublishLinked LinkedKey
}

// PermanentChoiceExtremum restricts a permanent-choice pool to the objects tied
// for an extreme characteristic value before the chooser selects among them.
type PermanentChoiceExtremum uint8

// Permanent choice extrema.
const (
	PermanentChoiceExtremumNone PermanentChoiceExtremum = iota
	PermanentChoiceGreatestPower
	PermanentChoiceGreatestToughness
	PermanentChoiceGreatestManaValue
)

func (e PermanentChoiceExtremum) valid() bool {
	return e <= PermanentChoiceGreatestManaValue
}

// CreateTokenForEachDestroyed creates one token defined by Source for each
// permanent a sibling DestroyForEachPlayer recorded under LinkedKey, giving each
// token to that destroyed permanent's last-known controller. It models the per-
// controller Saga payoff "For each creature destroyed this way, its controller
// creates a <token>." (The Curse of Fenric, chapter I). It consumes and clears
// the link after resolving. LinkedKey must be set and Source must be valid.
type CreateTokenForEachDestroyed struct {
	Source    TokenSource
	LinkedKey LinkedKey
}

// DrawForEachExiled has each permanent a sibling ExileForEachOpponent recorded
// under LinkedKey draw one card for that permanent's last-known controller. It
// models the per-controller payoff "For each permanent exiled this way, its
// controller draws a card." (King Solomon's Frogs). It consumes and clears the
// link after resolving. LinkedKey must be set.
type DrawForEachExiled struct {
	LinkedKey LinkedKey
}

// ManifestForEachLinked manifests or cloaks one card for each permanent a prior
// linked removal recorded under LinkedKey, using that permanent's last-known
// controller as the acting player. It consumes and clears the linked set.
type ManifestForEachLinked struct {
	Dread     bool
	Cloak     bool
	LinkedKey LinkedKey
}

// RemoveTargetsForToken destroys (or, when Exile is set, exiles) every permanent
// chosen for the spell's single variable-count target spec, remembering each
// removed permanent under LinkedKey keyed by the source so a paired
// CreateTokenForEachDestroyed clause mints one token for each under that
// permanent's last-known controller. It models the variable-target removal-token
// family "Destroy any number of target creatures. For each creature destroyed
// this way, its controller creates a <token>." (Descent of the Dragons) and
// "Exile X target creatures. For each creature exiled this way, its controller
// creates a <token>." (Curse of the Swine). All chosen targets leave together as
// one simultaneous event; PreventRegeneration applies to the destroy form.
// LinkedKey must be set; the removed permanents are otherwise unrecoverable for
// the token payoff.
type RemoveTargetsForToken struct {
	Exile               bool
	PreventRegeneration bool
	LinkedKey           LinkedKey
}

// CastForFree has Player cast one card from Zone without paying its mana cost,
// modeling "(You may) cast a spell [with mana value N or less] from your hand
// without paying its mana cost." and similar free-cast effects. The enclosing
// Instruction's Optional flag expresses a "you may" wrapper, so the engine
// gathers consent before this runs.
//
// When Card is unset (CardReferenceNone), the resolving player chooses which
// eligible card matching Selection to cast from their own Zone; no eligible card
// casts nothing. When Card is set, that one referenced card is cast instead —
// the spell-or-ability already targeted it (Memory Plunder targets an instant or
// sorcery card in an opponent's graveyard), so Selection is ignored and the card
// is cast from whichever player's Zone currently holds it.
//
// ExileOnResolution sets the cast spell to move to exile instead of its owner's
// graveyard after it resolves or is countered, modeling the recurring rider "If
// that spell would be put into your graveyard, exile it instead." (Torrential
// Gearhulk).
//
// PayManaCost has the resolving player pay the card's normal mana and additional
// costs instead of casting it for free, modeling "you may cast that card"
// (Conduit of Worlds) rather than "... without paying its mana cost." The cast
// still ignores timing (it happens during resolution) but obeys cast
// prohibitions and per-turn cast limits, and declining or being unable to pay
// casts nothing. It is only meaningful with a set Card reference (the targeted
// card to cast); Selection-driven choice casts remain free.
type CastForFree struct {
	Player    PlayerReference
	Selection Selection
	Zone      zone.Type
	Card      CardReference
	// MaxManaValueFromX bounds a selection-driven cast by the resolving source
	// spell or ability's X value. The chosen spell face is compared, so modal
	// double-faced, split, and Adventure cards use the face actually cast.
	MaxManaValueFromX bool
	ExileOnResolution bool
	PayManaCost       bool
}

// MassReturnFromGraveyard returns every card in Player's graveyard matching
// Selection to Destination at once, modeling the non-target mass recursion
// wording "Return all <filter> cards from your graveyard to the battlefield"
// (Brilliant Restoration) or "... to your hand". Unlike ReturnFromGraveyard,
// the resolving player makes no choice: all matching cards move. Destination is
// either zone.Hand (each card returns to its owner's hand) or zone.Battlefield
// (each card enters under Player's control, tapped when EntryTapped is set). An
// empty or fully unmatched graveyard is a legal no-op.
//
// SourceGroup widens the scanned graveyards beyond Player's own: when its Kind
// is not None, every matching card in each member player's graveyard moves at
// once ("... from all graveyards", Rise of the Dark Realms, Open the Vaults).
// When ControlledByOwner is set, each card entering the battlefield does so
// under its own owner's control rather than Player's ("... under their owners'
// control").
//
// FromTriggerBatch restricts the moved cards to those that triggered the
// enclosing one-or-more zone-change ability, modeling "Whenever one or more
// <filter> cards are put into your graveyard ..., put them onto the
// battlefield" (Hedge Shredder). "Them" denotes exactly the coalesced batch
// of triggering cards rather than the whole graveyard, so only cards still in
// the graveyard whose IDs appear in that batch move.
type MassReturnFromGraveyard struct {
	Player            PlayerReference
	Selection         Selection
	Destination       zone.Type
	EntryTapped       bool
	SourceGroup       PlayerGroupReference
	ControlledByOwner bool
	FromTriggerBatch  bool
}

// MassReanimationExchange resolves the symmetric mass-reanimation exchange "Each
// player exiles all <type> cards from their graveyard, then sacrifices all
// <type> they control, then puts all cards they exiled this way onto the
// battlefield." (Living Death, Living End, Scrap Mastery). For every player at
// once it (1) exiles each graveyard card matching Selection, (2) sacrifices each
// battlefield permanent matching Selection, then (3) returns the cards exiled in
// step 1 to the battlefield under their owners' control. Exiling before
// sacrificing keeps the freshly sacrificed permanents out of the returned set,
// realizing the "cards they exiled this way" back-reference without tracking it
// across separate effects. Selection carries only the card-type filter (creature
// or artifact); it never narrows by controller.
type MassReanimationExchange struct {
	Selection Selection
}

// MoveCard moves cards between two non-battlefield zones. It has two forms,
// distinguished by which reference is set (exactly one must be):
//
//   - Single-card form: Card references one card; that card moves from FromZone
//     to Destination ("Exile target card from a graveyard.").
//   - Player-zone group form: Player references a player. With zero Amount, every
//     card currently in that player's FromZone moves to Destination at once
//     ("Exile target player's graveyard."). With positive Amount, that player
//     chooses up to Amount cards from their hand and orders them on top of their
//     library; the first selected card becomes the top card. An empty source zone
//     is a legal no-op.
type MoveCard struct {
	Card CardReference
	// Player selects the player whose entire FromZone is moved. It is set only
	// for the player-zone group form; Card must be unset when Player is set.
	Player PlayerReference
	// PlayerGroup selects every player whose entire FromZone is moved at once
	// ("Exile all graveyards."). It is set only for the player-group zone form;
	// Card and Player must be unset when PlayerGroup is set.
	PlayerGroup       PlayerGroupReference
	Amount            Quantity
	FromZone          zone.Type
	Destination       zone.Type
	DestinationBottom bool
	// Counter names a named marker counter placed on the moved card when
	// Destination is the exile zone ("exile it with a croak counter on it.",
	// Grolnok, the Omnivore). The counter is recorded in Game.CardCounters so
	// the source's paired play/cast/return ability can later select "cards ... in
	// exile with <name> counters on them". It is unset for every move that places
	// no counter, and meaningful only for the single-card exile form.
	Counter opt.V[counter.Kind]
	// PublishLinked remembers a successfully exiled single card under a
	// source-scoped linked key.
	PublishLinked LinkedKey
	// ReplacePublishedLinked clears the source-scoped linked group before this
	// move resolves, then publishes only the card that actually reaches exile.
	// It backs one-resolution "exile it; if you do, use that object" sequences
	// without retaining a prior resolution's card under the same internal key.
	ReplacePublishedLinked bool
	// IncludeEventPermanentComponents moves every exact card incarnation produced
	// by the triggering permanent's battlefield departure. It gives merged
	// permanents the CR 727.3c behavior where an effect tracking "it" finds all
	// component cards in the destination zone.
	IncludeEventPermanentComponents bool
	// PublishLinkedObjectScoped keys PublishLinked by the source permanent's
	// current object identity, so a re-entered source starts with a fresh pool.
	PublishLinkedObjectScoped bool
	// PublishLinkedProducer accumulates exact successful exiles under a declared
	// producer and the original source permanent ObjectID, including after departure.
	PublishLinkedProducer LinkedProducerKey
	// PublishDepartureCharacteristics captures this exact card immediately before
	// its move, for a later printed-point read of its departure information.
	PublishDepartureCharacteristics LibraryCardCharacteristics
}

// ReplaceLinkedExiledCard moves Card from FromZone to exile and, only when the
// card actually reaches exile, returns every other card previously exiled under
// LinkID by this source object to its owner's graveyard. The old link is then
// replaced by the newly exiled card.
type ReplaceLinkedExiledCard struct {
	Card     CardReference
	FromZone zone.Type
	LinkID   LinkedKey
}

// MoveCommander moves Player's commander(s) from the command zone to
// Destination, modeling "Put your commander into your hand from the command
// zone." (Command Beacon, Road of Return, Netherborn Altar). Only the player's
// own commander cards currently in their command zone move; other command-zone
// objects are left in place. The commander-replacement effect (CR 903.9) does
// not redirect the move, because the effect explicitly relocates the commander.
type MoveCommander struct {
	Player      PlayerReference
	Destination zone.Type
}

// GrantCastPermission allows a referenced card to be cast from a specific zone
// using a specific face. Graveyard permissions have a bounded turn duration;
// exile permissions last only while that exact card remains exiled.
type GrantCastPermission struct {
	Card     CardReference
	FromZone zone.Type
	Face     FaceIndex
	Duration EffectDuration
}

// GrantFlashbackUntilEndOfTurn gives the referenced instant or sorcery card in
// the resolving controller's graveyard flashback equal to its mana cost.
type GrantFlashbackUntilEndOfTurn struct {
	Card CardReference
}

// ExileForPlay exiles a referenced card from a specific zone and grants the
// resolving controller permission to play (or, when Cast is set, cast) it for a
// bounded duration. The move and the permission grant happen atomically: the
// card identity is captured before the move so the permission binds by identity
// rather than through the pre-exile event reference, which the move would
// otherwise invalidate by advancing the card's zone version.
//
// When SelectFromBatch is set the exiled card is not read from Card; instead the
// resolving controller chooses one card from the triggering batch event still in
// FromZone ("you may exile one of them from your graveyard" over a "discard one
// or more cards" batch). Card is ignored in that mode.
type ExileForPlay struct {
	Card            CardReference
	FromZone        zone.Type
	Duration        EffectDuration
	Cast            bool
	SelectFromBatch bool
}

// ExilePermanentForPlay exiles a target permanent from the battlefield and
// grants that card's owner permission to play it from exile for as long as it
// remains exiled ("exile up to one other target tapped creature or Vehicle. For
// as long as that card remains exiled, its owner may play it.", Prowl, Stoic
// Strategist). The owner scope is what distinguishes it from ExileForPlay, whose
// permission binds to the resolving controller: here the exiled card's owner —
// who may be an opponent — gains the permission. Each exiled card is remembered
// under LinkedKey, keyed by the source permanent, so a paired "whenever a player
// plays a card exiled with this" trigger can recognize that provenance. Object
// selects up to one target permanent, so an unresolved or absent target exiles
// nothing.
type ExilePermanentForPlay struct {
	Object    ObjectReference
	LinkedKey LinkedKey

	// CastOnLaterTurns grants only casting, starting after the exile turn (Warp).
	CastOnLaterTurns bool
}

// PlayChosenExiledCard has Player choose one card resting in Zone that is owned
// by a player matching OwnerScope (evaluated relative to Player) and, when
// Counter is set, bears at least one Counter-kind exile marker counter, then
// grants Player permission to play that chosen card for Duration. When
// WithoutPayingManaCost is set the chosen card's spell is cast without paying its
// mana cost (a played land has no mana cost regardless). It models the
// resolution-time "Choose an exiled card an opponent owns with a <kind> counter
// on it. You may play it this turn without paying its mana cost." activated
// ability (Dauthi Voidwalker).
//
// The choice is mandatory when at least one eligible card exists; the granted
// permission is optional to use. With no eligible card the effect is a legal
// no-op. The chosen card commonly rests in an opponent's exile bucket, and the
// granted per-card RuleEffectPlayFromZone authorizes Player through the ordinary
// cross-player exile play/cast machinery.
type PlayChosenExiledCard struct {
	Player                PlayerReference
	Zone                  zone.Type
	OwnerScope            PlayerRelation
	Counter               opt.V[counter.Kind]
	Duration              EffectDuration
	WithoutPayingManaCost bool
}

// CopyCard offers Player the chance to copy the card exiled by the resolving
// source under the object-scoped link named LinkID (the imprinted card). It is
// the enabling half of the imprint copy/cast idiom ("You may copy the exiled
// card. If you do, you may cast the copy without paying its mana cost." —
// Isochron Scepter, Spellbinder): resolution succeeds only when a card linked to
// this source under LinkID still rests in exile, so the following optional
// PlayLinkedExiledCard cast is gated (via prior-instruction acceptance) on a
// copy actually being available. Because a copy that is never cast ceases to
// exist (CR 707.12a), the consent step itself performs no observable action; the
// paired PlayLinkedExiledCard materializes and casts the copy.
type CopyCard struct {
	Player PlayerReference
	// LinkID is the object-scoped link key under which the source published its
	// imprinted card (for example, the imprint link established by the ETB
	// exile-from-hand choice).
	LinkID string
}

// PlayLinkedExiledCard casts the card exiled by the resolving source under the
// object-scoped link named LinkID (the imprinted card). With Copy set it casts a
// copy of that card (CR 707.12) rather than the card itself: the linked card
// stays in exile and a spell carrying its copiable values is put on the stack,
// ceasing to exist when it leaves the stack. WithoutPayingManaCost casts it for
// free. The cast chooses the first legal targets and modes with any X treated as
// 0; when no legal way to cast exists the effect is a legal no-op. It is the
// consequence half of the imprint copy/cast idiom, paired with a preceding
// CopyCard whose acceptance gates it.
type PlayLinkedExiledCard struct {
	Player PlayerReference
	// LinkID is the object-scoped link key under which the source published its
	// imprinted card.
	LinkID string
	// Copy casts a copy of the linked exiled card rather than the card itself,
	// leaving the original in exile.
	Copy bool
	// WithoutPayingManaCost casts the copy (or card) without paying its mana cost.
	WithoutPayingManaCost bool
}

// Sacrifice sacrifices one referenced permanent or every permanent in a
// referenced group. When neither is set, the controller's first permanent is
// used.
type Sacrifice struct {
	Object ObjectReference
	Group  GroupReference
	// ByItsController, when set, makes the referenced object's current
	// controller sacrifice it rather than requiring the ability's controller to
	// control it ("that creature's controller sacrifices it" — Animate Dead's
	// leaves-the-battlefield trigger). Without it a plain Sacrifice only affects
	// an object the ability controller still controls, so a reanimated creature
	// whose control had changed would incorrectly survive. It applies to the
	// single-object form only (Group unset).
	ByItsController bool
}

// SacrificePermanents causes the referenced player (or every player in a group)
// to choose and sacrifice the required number of eligible permanents during resolution.
type SacrificePermanents struct {
	Player      PlayerReference      // single player; zero if PlayerGroup is set
	PlayerGroup PlayerGroupReference // opponents or all players; zero if Player is set
	Amount      Quantity             // number of permanents to sacrifice
	Selection   Selection            // eligible permanent filter; zero = any permanent
	// UnlessPaysGenericMana offers each affected player this optional generic
	// mana payment in APNAP order before the nonpayers choose and sacrifice.
	// Zero means no payment offer.
	UnlessPaysGenericMana int
	// All, when set, sacrifices every permanent each affected player controls
	// that matches Selection rather than a chosen Amount ("Each player sacrifices
	// all permanents they control that are one or more colors." — All Is Dust).
	// Amount is ignored when All is set, and no per-player choice is offered.
	All bool
	// AnyNumber, when set, lets each affected player choose any number of
	// permanents matching Selection to sacrifice, from none up to all eligible,
	// rather than a fixed Amount ("Sacrifice any number of lands, then add that
	// much {C}." — Mana Seism). Amount is ignored when AnyNumber is set. The
	// number actually sacrificed is reported as the instruction's resolved
	// amount, so a later count-scaled effect published off this instruction
	// ("add that much", "draw that many", "create that many") reads it through
	// DynamicAmountPreviousEffectResult. It is mutually exclusive with All.
	AnyNumber bool
	// Fallback is applied to each affected player who controls no permanent
	// matching Selection, i.e. who can't satisfy the edict ("Each player who
	// can't discards a card."). SacrificeFallbackNone leaves no rider.
	Fallback SacrificeFallback
	// Extremum narrows each affected player's pool, independently and as the
	// edict resolves, to the permanents matching Selection tied for the extreme
	// effective characteristic among every matching permanent that player
	// controls ("Each opponent sacrifices a creature with the greatest power
	// among creatures that player controls." — Crackling Doom). If none of those
	// tied permanents can be sacrificed, the player sacrifices nothing rather
	// than a lesser permanent, and counts as unable to satisfy the edict for
	// Fallback. The sacrificing player chooses among ties. It requires a fixed
	// Amount of 1 and is mutually exclusive with All and AnyNumber.
	Extremum PermanentChoiceExtremum
	// PublishLinked, when set, records the permanents sacrificed by this edict as
	// linked objects under the given key so a later instruction can read them
	// through last-known information once they have left the battlefield. It
	// backs an optional resolving sacrifice whose follow-up effect is scaled by
	// the sacrificed permanent ("you may sacrifice another creature. If you do,
	// you gain X life and draw X cards, where X is that creature's power." —
	// Disciple of Freyalise). Empty when no downstream effect reads the
	// sacrificed permanent.
	PublishLinked LinkedKey
	// PublishObjectBinding, when set, records each PublishLinked object by its
	// ObjectID even for a token (CardInstanceID == 0), the way
	// permanentObjectBindingRef binds it, rather than dropping tokens the way the
	// default permanentLinkedObjectRef does. Set it only when the downstream
	// reader resolves the sacrificed permanent by ObjectID through last-known
	// information (Braids, Arisen Nightmare reads the sacrificed permanent's card
	// types so each opponent's shared-card-type offer works when a token such as a
	// Treasure is sacrificed). Leave it unset when the downstream reader needs the
	// card instance itself, e.g. to return the sacrificed card from a zone
	// (Heart-Shaped Herb returns it from the graveyard by CardID), because a token
	// has no card instance to return. It is inert without PublishLinked.
	PublishObjectBinding bool
}

// KeepOnePerType has each affected player keep one permanent of each named
// permanent type they control within the affected pool and sacrifice the rest.
// It models the "keep one of each type" family: "Each opponent chooses a
// permanent they control of each permanent type and sacrifices the rest."
// (Liliana, Dreadhorde General's −9), "Each player chooses from among the
// permanents they control an artifact, a creature, an enchantment, and a land,
// then sacrifices the rest." (Cataclysm), and the nonland variant "each player
// chooses an artifact, a creature, an enchantment, and a planeswalker from among
// the nonland permanents they control, then sacrifices the rest." (Cataclysmic
// Gearhulk).
//
// For each affected player, and for each type in Types that the player controls
// at least one permanent of within the affected pool, the chooser selects one
// such permanent to keep. A single permanent that has several of the named types
// may be chosen to satisfy several type slots, so the kept set is the union of
// the chosen permanents. Each affected player then sacrifices every permanent in
// the affected pool that was not kept. All affected players' keep choices are
// gathered first, in APNAP order, before any permanent is sacrificed, so every
// player chooses with the full board present; the unkept permanents are then
// sacrificed simultaneously.
//
// AffectedSelection narrows the pool subject to the effect for each player: a
// zero selection covers every permanent the player controls, while a nonland
// selection (ExcludedTypes: [Land]) leaves that player's lands untouched. When
// ControllerChoosesForAll is false each affected player chooses which of their
// own permanents to keep; when true the resolving controller chooses for every
// affected player.
type KeepOnePerType struct {
	// Players is the group of players affected by the effect (its opponents for
	// Liliana, all players for Cataclysm and Cataclysmic Gearhulk).
	Players PlayerGroupReference
	// Types is the list of permanent types, one kept permanent per type. It is
	// the six permanent card types for "each permanent type", or the explicit
	// listed types for the enumerated variants.
	Types []types.Card
	// AffectedSelection narrows the permanents subject to the effect for each
	// affected player. A zero selection covers every permanent they control.
	AffectedSelection Selection
	// ControllerChoosesForAll, when set, makes the resolving controller choose the
	// kept permanents for every affected player instead of each player choosing
	// their own.
	ControllerChoosesForAll bool
}

// KeepPermanents has each affected player choose Keep permanents they control
// within the affected pool and sacrifice the rest. It models the keep family:
// "Each player chooses three permanents they control, then
// sacrifices the rest." (Razia's Purification), "Each player chooses six lands
// they control, then sacrifices the rest." (Planetary Annihilation) and the
// up-to variant "that player chooses up to two creatures they control, then
// sacrifices the rest." (Archfiend of Depravity).
//
// Walking each affected player in APNAP order, the player chooses which of their
// own affected permanents to keep; later players know the earlier players'
// choices (CR 101.4b, exposed through ChoiceRequest.KeepDecisions). Without
// UpTo the player keeps exactly min(Keep, pool size), so a player with Keep or
// fewer affected permanents keeps all of them without being asked. With UpTo the
// player may keep any number from zero to Keep. Alternatively MaxTotalPower
// lets a player choose any number whose combined current power is at most that
// limit, including negative power. The choice doesn't target.
//
// All keep choices are gathered before any permanent leaves. Every unkept
// permanent in each pool is then sacrificed by its controller in one
// simultaneous batch, so indestructible permanents are still sacrificed and
// death or leave triggers see a single event. A permanent that can't be
// sacrificed stays in the pool and may be kept, but is never sacrificed. The
// sacrificed count is the instruction's resolved amount and the sacrificed
// permanents are its result objects.
type KeepPermanents struct {
	Player      PlayerReference      // single player; zero if PlayerGroup is set
	PlayerGroup PlayerGroupReference // opponents or all players; zero if Player is set
	// AffectedSelection narrows the permanents subject to the effect for each
	// affected player ("lands", "creatures"). A zero selection covers every
	// permanent they control.
	AffectedSelection Selection
	// Keep is the number of permanents each affected player keeps. A negative
	// computed value keeps none.
	Keep Quantity
	// UpTo lets each player keep fewer than Keep ("chooses up to two").
	UpTo bool
	// MaxTotalPower replaces Keep and UpTo with an any-number choice bounded by
	// the sum of current signed power. It must be nonnegative.
	MaxTotalPower opt.V[int]
}

// SacrificeFallbackKind identifies the per-player rider applied to players who
// can't satisfy a SacrificePermanents edict.
type SacrificeFallbackKind uint8

const (
	// SacrificeFallbackNone marks an edict with no who-can't rider.
	SacrificeFallbackNone SacrificeFallbackKind = iota
	// SacrificeFallbackDiscard makes each player who can't sacrifice discard
	// Amount cards ("Each player who can't discards a card.").
	SacrificeFallbackDiscard
	// SacrificeFallbackLoseLife makes each player who can't sacrifice lose
	// Amount life ("Each player who can't loses 2 life.").
	SacrificeFallbackLoseLife
)

// SacrificeFallback is the per-player rider applied to each player who can't
// satisfy a SacrificePermanents edict.
type SacrificeFallback struct {
	Kind   SacrificeFallbackKind
	Amount Quantity
}

// PunisherEachLoseLife makes each player in PlayerGroup lose Amount life unless
// that player chooses, as the effect resolves, to pay an offered alternative
// instead: sacrifice a permanent matching SacrificeSelection (when
// AllowSacrifice is set) or discard a card (when AllowDiscard is set). This is
// the "punisher" family ("Each opponent loses N life unless that player
// sacrifices a nonland permanent of their choice or discards a card." — Torment
// of Hailfire, Hag of Ceaseless Torment). Each affected player decides
// independently in APNAP order; a player who can perform no offered alternative
// simply loses the life.
type PunisherEachLoseLife struct {
	PlayerGroup        PlayerGroupReference
	Amount             Quantity
	AllowSacrifice     bool
	SacrificeSelection Selection
	AllowDiscard       bool
	// DiscardCount is the number of cards the discard alternative requires. Zero
	// means the common "discard a card" form (one card); it is only set above 1
	// for effects that demand more ("... unless they discard two cards." — Court
	// of Ambition's monarch escalation), so the ubiquitous one-card form stays
	// serialized identically.
	DiscardCount int
	// ControllerDrawEach, when set, draws one card for the effect's controller
	// for each affected player who takes the life loss rather than paying the
	// offered alternative ("For each opponent who doesn't, that player loses 2
	// life and you draw a card." — Braids, Arisen Nightmare). It couples the
	// controller's reward to the punisher's per-player outcome, so a player who
	// pays the alternative yields no draw while a player who takes the loss (by
	// choice or because they can't pay) yields one. Zero when the punisher grants
	// the controller no draw.
	ControllerDrawEach bool
}

// RepeatProcess repeatedly resolves Body. Bounded forms use Times ("Repeat the
// following process X times"). Open-ended forms set ContinueResult and leave
// Times zero: Body resolves once, then repeats while its latest published result
// under ContinueResult succeeded. The runtime clears that result before every
// iteration, so a declined, impossible, replaced, or gated-away action stops the
// process instead of reusing stale state.
type RepeatProcess struct {
	Times          Quantity
	Body           AbilityContent
	ContinueResult ResultKey
}

// Untap untaps one referenced permanent or permanents in a referenced group.
// ChooseUpTo has the resolving controller choose up to Amount distinct
// permanents from Group instead of untapping the whole group.
//
// Chooser names the player who makes the ChooseUpTo selection when it is not the
// resolving controller. The zero value (PlayerReferenceNone) leaves the choice
// with the ability's controller; a non-empty reference (an event player on an
// "each player's upkeep" trigger, where the upkeep player chooses which of their
// own permanents to untap) redirects the prompt to that player. It is only
// consulted for the ChooseUpTo form.
type Untap struct {
	Object ObjectReference
	Group  GroupReference

	ChooseUpTo bool
	ChooseOne  bool
	Amount     Quantity
	Chooser    PlayerReference
}

// SkipNextUntap marks the referenced permanent so it doesn't untap during its
// controller's next untap step (the "doesn't untap during its controller's next
// untap step" clause that follows a tap effect). The permanent stays tapped
// through one of its controller's untap steps and then untaps normally. A group
// form marks every permanent in Group instead (the mass "Lands you control don't
// untap during your next untap step." clause). Exactly one of Object or Group is
// set.
type SkipNextUntap struct {
	Object ObjectReference
	Group  GroupReference
}

// RemoveFromCombat removes the referenced creature from combat ("Remove target
// attacking creature you control from combat." — Reconnaissance). The permanent
// stops being an attacker or blocker: it deals and is dealt no further combat
// damage and its attack/block declarations are discarded. Object references the
// creature to remove.
type RemoveFromCombat struct {
	Object ObjectReference
}

// CounteredSpellDestination identifies the zone a countered spell's card is put
// into instead of its owner's graveyard, backing the CR 614-style replacement
// rider "If that spell is countered this way, put it [on top of its owner's
// library | into its owner's hand] instead of into that player's graveyard."
// (Memory Lapse, Lapse of Certainty, Remand). The zero value leaves a countered
// spell in its owner's graveyard. The exile destination is carried separately by
// CounterObject.ExileInstead, which predates this enum.
type CounteredSpellDestination uint8

const (
	// CounteredSpellGraveyard puts a countered spell into its owner's graveyard,
	// the default destination (CR 701.5g).
	CounteredSpellGraveyard CounteredSpellDestination = iota
	// CounteredSpellLibraryTop puts a countered spell on top of its owner's
	// library (Memory Lapse, Lapse of Certainty).
	CounteredSpellLibraryTop
	// CounteredSpellHand puts a countered spell into its owner's hand (Remand).
	CounteredSpellHand
)

// CounterObject counters a referenced spell or ability on the stack. When
// ExileInstead is set, a countered spell is exiled instead of being put into
// its owner's graveyard (CR 614-style replacement, e.g. Force of Negation).
// Destination redirects a countered spell to a non-graveyard zone other than
// exile; it is mutually exclusive with ExileInstead.
type CounterObject struct {
	Object       ObjectReference
	ExileInstead bool
	Destination  CounteredSpellDestination
}

// ExileTargetSpells exiles the spell chosen for a single stack-object target
// (ObjectReferenceTargetStackObject) or every spell chosen for a variable-count
// stack-object target group (ObjectReferenceAllTargetStackObjects) from the
// stack. It backs "Exile any number of target spells." (Mindbreak Trap).
//
// This is not a counter (CR 701.6): the spells' physical cards are moved from
// the stack to exile with the normal zone-change replacements (flashback/
// exile-on-resolution, commander), so spells that can't be countered are still
// exiled. A spell copy has no card and simply ceases to exist. All targeted
// stack objects are resolved before any is removed, so removing one spell can
// neither reorder the stack nor let a removed spell resolve. Illegal or
// already-gone targets are skipped, and zero targets resolves as a legal no-op.
type ExileTargetSpells struct {
	Object ObjectReference
}

// ChooseNewTargets changes or re-chooses the targets of a referenced spell or
// ability on the stack. The resolving controller makes the selection, bounded
// by that object's own targeting restrictions; Rule selects whether the effect
// "changes the target(s)" (CR 115.7a) or "chooses new targets" (CR 115.7d).
// The enclosing Instruction's Optional flag expresses a "you may" wrapper.
type ChooseNewTargets struct {
	Object ObjectReference
	Rule   RetargetRule
}

// RetargetRule distinguishes the CR 115.7 target-changing procedures.
type RetargetRule uint8

const (
	// RetargetChangeTargets is "change the target(s)" (CR 115.7a): each target
	// must be changed to another legal target. If the whole set can't be
	// changed that way, every target remains unchanged, even an illegal one.
	RetargetChangeTargets RetargetRule = iota
	// RetargetChooseNewTargets is "choose new targets" (CR 115.7d): any number
	// of targets may stay unchanged, even if illegal, while changed targets
	// must be legal and must not make an unchanged target illegal.
	RetargetChooseNewTargets
)

// Valid reports whether r is a recognized retarget rule.
func (r RetargetRule) Valid() bool {
	return r == RetargetChangeTargets || r == RetargetChooseNewTargets
}

// ChangeStackObjectController changes who controls a referenced spell or
// ability on the stack. It leaves the stack object's identity, source card, and
// ownership unchanged; those continue to determine copy behavior and the
// physical card's destination when it leaves the stack.
type ChangeStackObjectController struct {
	Object     ObjectReference
	Controller PlayerReference
}

// CopyStackObject copies a targeted activated or triggered ability on the stack
// ("Copy target triggered ability you control."). The copy is put on the stack
// (CR 707.10) and resolves independently; it is not a card. When
// MayChooseNewTargets is set, the resolving controller may re-choose the copy's
// targets, bounded by the copied ability's own targeting restrictions (CR
// 707.12). Object references the targeted ability to copy.
//
// Chooser, when set, is the player who creates and controls the copy and chooses
// its new targets, rather than the resolving controller. It models the copy-chain
// family, where "that player or that permanent's controller ... may copy this
// spell and may choose a new target for that copy" (Chain Lightning, Chain Stasis,
// String of Disappearances): the affected target's controller controls the copy
// so its own iterative copy offer chains off the copy's new target. The zero
// value leaves the resolving controller as the copier, preserving prior behavior.
type CopyStackObject struct {
	Object ObjectReference
	// Count is the number of copies created as one copy event. Zero preserves the
	// historical single-copy behavior; values greater than one let replacement
	// effects add to the batch once rather than once per copy.
	Count int
	// DynamicCount, when set, overrides Count with a rules-derived batch size
	// evaluated as the instruction resolves. Unlike Count's compatibility zero,
	// a dynamic result of zero creates no copies and no copy replacement applies.
	DynamicCount        Quantity
	MayChooseNewTargets bool
	// UseTriggerSpellLKI lets an EventStackObjectReference copy the triggering
	// cast spell after it leaves the stack (CR 608.2h). Other references must
	// not set it; an ordinary event reference still requires a live object.
	UseTriggerSpellLKI bool
	// SetColors is a copiable exception that replaces each spell copy's color
	// values while preserving every other copiable value. nil leaves colors
	// unchanged.
	SetColors []color.Color
	Chooser   opt.V[PlayerReference]
}

// The MoveTopOfLibrary primitive (see primitive_move_top_of_library.go) covers
// moving the top of a library to the graveyard (mill) or to exile.

// RevealUntil reveals cards from the top of a referenced player's library one at
// a time until a revealed card matches Until, then puts every card revealed this
// way (including the matching card) into Destination. It models the closed
// "reveals cards from the top of their library until they reveal a <type> card,
// then puts those cards into their <zone>" family. Exactly one of Player or
// PlayerGroup is set; the group form runs the reveal for every member in APNAP
// order. Destination is the zone the revealed cards move to (graveyard or hand);
// zone.Library instead puts every revealed card, the match included, on the
// bottom of that library in a random order. Other zones are not modeled and
// fail closed upstream. An empty Until matches the first card revealed.
type RevealUntil struct {
	Player      PlayerReference      // single player; zero if PlayerGroup is set
	PlayerGroup PlayerGroupReference // opponents or all players; zero if Player is set
	Until       Selection            // first revealed card matching this stops the reveal
	Destination zone.Type            // graveyard, hand, or library (random bottom)
	// MatchToDestinationRestRandomBottom moves only the matching card to
	// Destination and returns the other revealed cards to the library bottom in
	// random order.
	MatchToDestinationRestRandomBottom bool
	// MatchToDestinationRestChosenBottom instead returns the other revealed
	// cards in the affected player's chosen order. It does not draw the match.
	MatchToDestinationRestChosenBottom bool
}

// PutHandOnLibraryThenDraw has Player put any number of cards from their hand on
// one end of their library, then draw a number of cards equal to the number put
// plus DrawOffset. Bottom selects the library end the hand cards move to (bottom
// when true, top when false). It models "put any number of cards from your hand
// on the bottom of your library, then draw that many cards[ plus N]." The
// player-chosen count and the "that many" back-reference are not expressible
// through separate instructions, so the whole sequence resolves as one
// primitive.
type PutHandOnLibraryThenDraw struct {
	Player     PlayerReference
	Bottom     bool
	DrawOffset int
}

// DiscardThenDraw has Player discard a player-chosen number of cards, then draw a
// number of cards equal to the number discarded plus DrawOffset. Max bounds the
// number that may be discarded: a positive Max means "up to Max cards" while a
// zero Max means "any number of cards". It models "discard {up to N|any number
// of} cards, then draw that many cards[ plus K]." The player-chosen count and the
// "that many" back-reference are not expressible through separate instructions,
// so the whole sequence resolves as one primitive.
type DiscardThenDraw struct {
	Player     PlayerReference
	Max        int
	DrawOffset int
}

// DiscardUnlessType has Player discard Amount cards unless they instead discard
// a single card of one of ExemptTypes. It models the "discard N cards unless you
// discard a <type> card." rider of the Thirst for Knowledge family: the
// controller may discard one exempt-type card to satisfy the effect, or discard
// Amount cards otherwise. ExemptTypes lists the card types whose disjunction
// waives the full discard. The player-chosen branch is not expressible through
// separate instructions, so the whole choice resolves as one primitive.
type DiscardUnlessType struct {
	Player      PlayerReference
	Amount      int
	ExemptTypes []types.Card
}

// Scry looks at and reorders the top cards of a referenced player's library.
type Scry struct {
	Amount Quantity
	Player PlayerReference
}

// Surveil looks at the top cards of a referenced player's library, putting any into the
// graveyard.
type Surveil struct {
	Amount Quantity
	Player PlayerReference
}

// DigRemainder identifies where the unchosen cards of a Dig effect are placed.
type DigRemainder uint8

// Dig remainder destinations.
const (
	// DigRemainderGraveyard puts the unchosen cards into the player's graveyard.
	DigRemainderGraveyard DigRemainder = iota
	// DigRemainderLibraryBottom puts the unchosen cards on the bottom of the
	// player's library.
	DigRemainderLibraryBottom
)

// Dig looks at the top Look cards of a referenced player's library, lets that
// player put Take of those cards into their hand, and puts the remaining cards
// into the destination identified by Remainder. It models the impulse form that
// looks at the top N cards, puts some into your hand, and sends the rest to your
// graveyard or the bottom of your library.
type Dig struct {
	Player    PlayerReference
	Look      Quantity
	Take      Quantity
	Remainder DigRemainder
	// Filter, when present, restricts which of the looked-at cards the player may
	// put into their hand to those matching the Selection. It models the typed
	// optional dig "look at the top N cards. You may reveal a [filter] card from
	// among them and put it into your hand. Put the rest <remainder>." The zero
	// value imposes no filter, allowing any of the looked-at cards to be taken.
	Filter opt.V[Selection]
	// TakeUpTo makes Take an upper bound rather than an exact count: the player
	// puts from zero up to Take of the eligible cards into their hand, modeling
	// the optional "you may reveal" dig where taking nothing is allowed. The zero
	// value keeps Take an exact count.
	TakeUpTo bool
	// Reveal reports that each card put into the player's hand is revealed as it
	// is taken, modeling the "you may reveal ... and put it into your hand"
	// wording. The zero value puts the taken cards into hand without revealing
	// them.
	Reveal bool
	// Destination is the zone the taken cards move to. The zero value
	// (zone.None) puts them into the player's hand, the reveal-to-hand dig.
	// zone.Battlefield instead puts each taken card onto the battlefield under
	// the player's control, modeling "look at the top N cards of your library.
	// You may put a [filter] card from among them onto the battlefield. Put the
	// rest <remainder>." (Web of Life and Destiny, Elvish Rejuvenator).
	// zone.Library returns each taken card to the top of the player's library
	// without leaving the library zone, modeling "look at the top N cards of your
	// library. Put up to one of them on top of your library and the rest
	// <remainder>." (Thassa's Oracle). When more than one card is taken to the
	// library top, the first chosen card ends up on top. No other destination is
	// supported.
	Destination zone.Type
	// EntersTapped makes each card put onto the battlefield by a battlefield
	// Destination enter tapped, modeling the "... onto the battlefield tapped"
	// wording (Elvish Rejuvenator, Freestrider Lookout). It is meaningful only
	// when Destination is zone.Battlefield; the zero value enters untapped.
	EntersTapped bool
	// Slots, when non-empty, routes the looked-at cards into additional ordered
	// destinations after the primary Take: for each slot in printed order the
	// player chooses cards from the still-unrouted looked-at cards to send to
	// that slot's destination, and any cards left after every slot go to
	// Remainder. It models a single look that fans out into several
	// mutually-exclusive destinations, such as "Put one of them into your hand,
	// put one of them on the bottom of your library, and exile one of them."
	// (Expressive Iteration): the primary Take is the hand slot and Slots holds
	// the library-bottom and exile slots. The zero-length slice keeps the plain
	// two-way dig (Take to Destination, the rest to Remainder), so existing dig
	// callers are unaffected.
	Slots []DigSlot
}

// DigSlot is one ordered routing step of a Dig applied after the primary Take:
// the player chooses Count of the still-unrouted looked-at cards to move to
// Destination, taking as many as the remaining looked-at cards allow when the
// library is short ("as much as possible", CR 608.2). Destination is zone.Hand,
// zone.Library (placed on the bottom when Bottom is set, else the top),
// zone.Exile, or zone.Graveyard. When Destination is zone.Exile and Play is
// present, each card the slot moves to exile gains permission to be played or
// cast for Play's duration, modeling the impulse "you may play the exiled card
// this turn" rider. Slots carry no card names or Oracle text.
type DigSlot struct {
	Count       Quantity
	Destination zone.Type
	Bottom      bool
	Play        opt.V[ImpulsePlayGrant]
}

// ImpulsePlayGrant describes the play/cast permission an effect grants over the
// cards it moves to exile, so a DigSlot exile slot and ImpulseExile share one
// permission shape (CR 118.7 impulse draw). Duration bounds the permission
// (DurationThisTurn for "you may play ... this turn"); Cast grants casting a
// spell but not playing a land; SpendAnyMana is the spending permission the
// controller may use to cast the exiled spells (CR 609.4b); WithoutPayingManaCost casts an exiled spell for free while still
// allowing an exiled land to be played. The zero value grants ordinary "you may
// play" permission with normal timing, cost, and land-per-turn limits.
type ImpulsePlayGrant struct {
	Duration              EffectDuration
	Cast                  bool
	SpendAnyMana          ManaSpendPermission
	WithoutPayingManaCost bool
}

// PileSplit reveals the top Amount cards of the referenced player's library,
// has the separating player divide the revealed cards into two piles, has the
// choosing player pick one pile to keep, then moves the kept pile to Kept and
// the other pile to Other (both zones belonging to Player). It models the "Fact
// or Fiction" family: "Reveal the top N cards of your library. An opponent
// separates those cards into two piles. Put one pile into your hand and the
// other into your graveyard." SeparatorOpponent and ChooserOpponent select
// whether an opponent (rather than the controller) separates the piles and
// chooses which pile is kept; the unchosen actor role is the controller.
type PileSplit struct {
	Player            PlayerReference
	Amount            Quantity
	SeparatorOpponent bool
	ChooserOpponent   bool
	Kept              zone.Type
	Other             zone.Type
}

// RevealTopPartition reveals the top Amount cards of a referenced player's
// library, puts every revealed card matching Selection into that player's hand,
// and puts the rest into the Remainder destination (that player's graveyard or
// the bottom of their library). It models the closed "Reveal the top N cards of
// your library. Put all <type> cards revealed this way into your hand and the
// rest <remainder>." family (Borborygmos Enraged, Sift Through Sands, the Goblin
// Matron / tribal "reveal and gather" cards). Unlike Dig, every revealed card is
// turned face up publicly and the matching cards are taken without a choice, so
// the partition is fully deterministic. Remainder is DigRemainderGraveyard or
// DigRemainderLibraryBottom; the "in any order" and "in a random order" library-
// bottom riders share one placement.
type RevealTopPartition struct {
	Player    PlayerReference
	Amount    Quantity
	Selection Selection
	Remainder DigRemainder
}

// ImpulseExile exiles cards from the top of a player's library and lets the
// resolving controller play those cards for a bounded duration. Player is
// usually the resolving controller ("exile the top card of your library"), but
// may resolve to a target opponent so the controller plays the top card of an
// opponent's library ("exile the top card of target opponent's library ... You
// may play that card for as long as it remains exiled", Court of Locthwain).
type ImpulseExile struct {
	Player   PlayerReference
	Amount   Quantity
	Duration EffectDuration
	// SpendAnyMana is the spending permission the controller may use to cast the
	// exiled cards: ManaSpendAsAnyType for "mana of any type can be spent to cast
	// it." (Court of Locthwain), ManaSpendAsAnyColor for "you may spend mana as
	// though it were mana of any color to cast that spell." (Grenzo, Havoc
	// Raiser). It carries onto the play/cast-from-exile permission.
	SpendAnyMana ManaSpendPermission
	// Cast, when set, grants permission to *cast* the exiled cards ("you may cast
	// that card", Grenzo, Havoc Raiser) rather than to *play* them. A cast-only
	// grant lets the controller cast an exiled card as a spell but not play an
	// exiled land, so the handler emits a RuleEffectCastFromZone permission
	// instead of the play-permitting RuleEffectPlayFromZone. It is false for the
	// ordinary "you may play" impulse.
	Cast bool
	// WithoutPayingManaCost lets the controller cast an exiled spell without
	// paying its mana cost while still allowing an exiled land to be played.
	WithoutPayingManaCost bool
	// PublishLinked, when set, remembers each exiled card under this source-keyed
	// linked set so a later ability can act on "cards exiled with this ..." (Court
	// of Locthwain's monarch free-cast reads the accumulated pool). It is empty
	// when the exiled cards need not be tracked.
	PublishLinked LinkedKey
}

// ExileLibraryUntilNonlandCast exiles cards from the top of Player's library one
// at a time until a nonland card is exiled (or the library empties), then lets
// Player cast that nonland card without paying its mana cost. The other cards
// exiled this way stay in exile. It models the single-effect family "Exile cards
// from the top of your library until you exile a nonland card. You may cast that
// card without paying its mana cost." The whole sequence is one primitive
// because the dig depth is the first nonland card and the free cast targets that
// same card, neither of which is expressible across separate instructions.
type ExileLibraryUntilNonlandCast struct {
	Player PlayerReference
}

// IterativeLibraryStop selects the name-based predicate that terminates an
// IterativeLibraryProcess loop.
type IterativeLibraryStop uint8

const (
	// IterativeLibraryStopChosenName stops when a processed card matches a card
	// name the player chose at the start of the process (Demonic Consultation).
	// The matching card is put into the recipient's hand; every other card
	// processed before it stays exiled. Reaching an empty library without a
	// match leaves the whole library exiled.
	IterativeLibraryStopChosenName IterativeLibraryStop = iota
	// IterativeLibraryStopDuplicateName stops when a processed card shares its
	// name with another card already processed this way (Tainted Pact). The
	// duplicate stays exiled and the process ends.
	IterativeLibraryStopDuplicateName
	// IterativeLibraryStopDifferentNameNonland stops at the first processed card
	// that is a nonland whose front-face name differs from the DifferentNameFrom
	// spell's cast-face name (Tibalt's Trickery's "a nonland card with a
	// different name than that spell"). Lands and same-name nonlands are exiled
	// and the loop continues.
	IterativeLibraryStopDifferentNameNonland
	iterativeLibraryStopCount
)

// IterativeLibraryProcess exiles or reveals cards from the top of a player's
// library one at a time, remembering every card processed during this single
// resolution, until a name-based stop predicate fires. It is the generic
// iterative library processor shared by Tainted Pact and Demonic Consultation.
//
// The processed-name history is scoped to one execution of this primitive, so
// independent copies of the same spell never share history and no shuffle
// occurs. When the library empties before the stop predicate fires the process
// simply ends with every processed card left exiled.
//
//   - ChooseName: before processing, the player names a card. The chosen name
//     feeds the IterativeLibraryStopChosenName predicate.
//   - PreExile: cards exiled from the top before the loop begins, without being
//     revealed or offered to hand (Demonic Consultation's "top six cards").
//   - Reveal: each processed card is revealed as public information before it is
//     routed (Demonic Consultation). When false, cards are exiled directly
//     (Tainted Pact) without a reveal event.
//   - OptionalTake: after a non-duplicate card is processed, the player may put
//     it into hand to end the process (Tainted Pact's "you may put that card
//     into your hand"). When declined the process continues.
//   - AllowAbsentName: the naming step offers an extra "a card name not in this
//     library" option that maps to a sentinel the chosen-name predicate never
//     matches, so the player can deliberately name an absent card and exile the
//     entire remaining library (Demonic Consultation's defining line). It is
//     only meaningful with the chosen-name stop, where the actual named card is
//     irrelevant once matching fails, and it keeps the naming step reachable
//     even when the library is empty.
//   - Stop: which name-based predicate terminates the loop.
//   - DifferentNameFrom: the spell whose cast-face name the
//     different-name-nonland stop compares processed cards against (Tibalt's
//     Trickery's countered "that spell"). Consulted only by that stop.
//   - PublishLinked: records cards exiled by the different-name-nonland process
//     for later instructions. When the stop fires, the found card is first in the
//     linked group so a CardReferenceLinked consumer can act on it; all other
//     cards exiled by the process follow.
type IterativeLibraryProcess struct {
	Player            PlayerReference
	Stop              IterativeLibraryStop
	PreExile          Quantity
	ChooseName        bool
	Reveal            bool
	OptionalTake      bool
	AllowAbsentName   bool
	DifferentNameFrom ObjectReference
	PublishLinked     LinkedKey
}

// ExileTopEachLibraryCastFree exiles the top Amount cards of every player's
// library into their owners' exile as one simultaneous batch, then lets the
// resolving controller cast any number of those just-exiled cards without paying
// their mana costs, casting each under the controller's control regardless of
// which player's library it came from. Cards the controller declines to cast
// stay exiled. It models the attack-trigger family "exile the top card of each
// player's library, then you may cast any number of spells from among those
// cards without paying their mana costs." (Etali, Primal Storm). Amount is the
// per-library exile count, one for the printed card.
type ExileTopEachLibraryCastFree struct {
	Amount Quantity
}

// HideawayExile implements the Hideaway N enters-the-battlefield action (CR
// 702.75a): the resolving controller looks at the top Amount cards of their
// library, exiles one of them face down linked to the source permanent, and
// puts the rest on the bottom of their library in a random order. The exiled
// card is played later by the source permanent's Hideaway activated ability
// through PlayHideawayCard, which reads the same source-scoped link.
type HideawayExile struct {
	Amount Quantity
}

// PlayHideawayCard implements the "you may play the exiled card without paying
// its mana cost" half of the Hideaway mechanic (CR 702.75c). The resolving
// controller may play the card the source permanent exiled face down with its
// HideawayExile action, casting it as a spell or putting it onto the
// battlefield as a land without paying its mana cost. The enclosing
// instruction's Condition gates the play on the printed Hideaway condition and
// its Optional flag carries the "may".
type PlayHideawayCard struct{}

// Investigate creates Clue tokens for the recipient (controller by default).
type Investigate struct {
	Amount    Quantity
	Recipient opt.V[PlayerReference]
}

// Proliferate lets the resolving controller choose any number of permanents
// and/or players with counters and add one counter of each existing kind to
// every chosen recipient (CR 701.34a).
type Proliferate struct {
	Amount Quantity
}

// Explore resolves the explore keyword action for a referenced creature.
type Explore struct {
	Creature ObjectReference
}

// Manifest puts cards from a player's library onto the battlefield face down.
// Player identifies the manifesting player; the zero value (PlayerReferenceNone)
// manifests for the resolving ability's controller.
type Manifest struct {
	Dread bool
	// Cloak, when set, cloaks the card instead of manifesting it (CR 701.56):
	// the face-down 2/2 additionally has ward {2}. The turn-face-up rule is
	// unchanged from manifest (mana cost if the hidden card is a creature).
	Cloak  bool
	Player PlayerReference
	// PublishLinked, when set, remembers the manifested permanent as an
	// object-scoped linked object so a later instruction can reference it ("put
	// three +1/+1 counters on that creature", Weight Room). It is empty when no
	// later instruction references the manifested creature.
	PublishLinked LinkedKey
}

// Goad goads the referenced creature, or every creature in the referenced group.
type Goad struct {
	Object ObjectReference
	Group  GroupReference
	// RestOfGame goads each affected creature permanently rather than until the
	// goading player's next turn, backing "goaded for the rest of the game" (Life
	// of the Party). The goad persists until the creature leaves the battlefield
	// (CR 701.38, the card's ruling), so it is not cleared by the goading
	// player's turn-based expiry. It is false for the ordinary turn-limited goad
	// keyword action.
	RestOfGame bool
	// ConsumeLinked clears Group's linked-object set after resolving. It is valid
	// only with a LinkedObjectsGroup and makes immediate "those creatures" payoffs
	// one-shot, preventing stale objects from leaking into a later resolution.
	ConsumeLinked bool
}

// RemoveCounter removes counters from one referenced permanent or every permanent in a referenced group.
// A target Object whose slot holds an exiled card target ("target permanent or
// suspended card") removes the counters from that card in exile instead.
type RemoveCounter struct {
	Amount      Quantity
	Object      ObjectReference
	Group       GroupReference
	CounterKind counter.Kind
	// ChooseKind removes a counter of a kind the resolving controller chooses
	// from among the kinds present on the object, modeling the kind-unspecified
	// "remove a counter from <permanent>" wording (Ferropede). When false the
	// fixed CounterKind is removed. It is ignored for Group removals.
	ChooseKind bool
	// AllKinds removes every counter of every kind from the object, modeling the
	// kind-agnostic mass form "remove all counters from <permanent>" (Vampire
	// Hexmage). When set, Amount, CounterKind, and ChooseKind are ignored.
	AllKinds bool
	// AllOfKind removes every counter of the named CounterKind from the object,
	// or from each permanent in the group, modeling "remove all <kind> counters
	// from <permanent>" (Coalition Relic) and the mass "remove all fate counters
	// from all permanents" (Oblivion Stone). Other kinds are untouched. The
	// published result amount is the total number removed, so a follow-on "for
	// each counter removed this way" reads it, and a removal of none fails ("If
	// no counters were removed this way", Bounty of the Luxa). Amount must be
	// unset.
	AllOfKind bool
}

// Transform transforms the referenced permanent.
type Transform struct {
	Object ObjectReference
}

// TurnFaceDown turns the referenced battlefield permanent face down.
type TurnFaceDown struct {
	Object          ObjectReference
	Characteristics opt.V[FaceDownCharacteristics]
}

// PhaseOut phases out one referenced permanent or every permanent in a
// referenced group.
type PhaseOut struct {
	Object ObjectReference
	Group  GroupReference
}

// Regenerate sets up a regeneration shield on one referenced permanent
// ("Regenerate target creature.") or on every permanent in a referenced group
// ("Regenerate each creature you control."). Exactly one of Object or Group is
// set.
type Regenerate struct {
	Object ObjectReference
	Group  GroupReference
}

// BecomeCopy makes the source permanent become a copy of the referenced target
// permanent (CR 706), as for an activated/resolving copy ability ("This land
// becomes a copy of target land, except it has this ability.", Thespian's Stage;
// "... until end of turn.", Mirage Mirror). Object references the copied target.
// Card instead references a copied card in a non-battlefield zone, such as a
// permanent card in a graveyard ("... becomes a copy of target permanent card in
// your graveyard ...", Shifting Woodland); exactly one of Object or Card is set.
// UntilEndOfTurn limits the copy to end of turn; otherwise it lasts for as long
// as the source remains on the battlefield. RetainsThisAbility keeps the source's
// own become-a-copy ability so it can copy again, and AddKeywords applies any
// "except it has <keyword>" copiable riders.
type BecomeCopy struct {
	Object             ObjectReference
	Card               CardReference
	UntilEndOfTurn     bool
	RetainsThisAbility bool
	AddKeywords        []Keyword
}

// Attach attaches an Aura or Equipment to a permanent without paying an Equip
// cost, as for an enters-the-battlefield "attach it to target creature" trigger.
// Attachment references the moving attachment (typically the source permanent)
// and Target references the permanent it attaches to.
//
// At most one side may instead be chosen as the instruction resolves, without
// targeting (CR 608.2c). ChooseAttachmentFrom replaces Attachment: the resolving
// controller chooses one permanent from that group which could legally become
// attached to Target ("you may attach an Equipment you control to Yuffie").
// ChooseTargetFrom replaces Target: the controller chooses one permanent from
// that group which Attachment could legally become attached to ("attach it to
// another permanent it can enchant", where the group excludes the current host).
// Only legal attachments are offered (CR 301.5c, 303.4j, 701.3a). With no legal
// choice nothing happens and the attachment stays where it is (CR 701.3b).
// Optional lets the controller choose nothing ("you may"). Prompt overrides the
// choice prompt.
//
// PublishLinked records the attachment, when the attach succeeds, so a later
// instruction can refer to it; a PublishResult receipt exposes the same
// object.
type Attach struct {
	Attachment ObjectReference
	Target     ObjectReference

	ChooseAttachmentFrom GroupReference
	ChooseTargetFrom     GroupReference
	Optional             bool
	Prompt               string
	PublishLinked        LinkedKey
}

// SkipStep schedules a referenced player to skip a step.
type SkipStep struct {
	Player PlayerReference
	Step   Step
}

// CreateEmblem creates an emblem owned by the controller with the given abilities.
type CreateEmblem struct {
	EmblemAbilities []Ability
}

// TakeExtraTurn gives Player an extra turn directly after the current turn
// (CR 500.7: the most recently created extra turn is taken first). The grant
// has a game-owned identity, so the scoped parts bind to that turn and no other
// extra turn queued for the same player:
//
//   - RuleEffects apply only during that turn ("During that turn, damage can't
//     be prevented."). Their Duration must be unset; the grant supplies
//     DurationDuringExtraTurn.
//   - EndStepTriggers trigger only at the beginning of that turn's end step
//     ("At the beginning of that turn's end step, you lose the game."). Their
//     Timing must be unset. Set Text, since it cannot be singled out of the
//     creating text reliably.
//
// If that turn is skipped or never taken, or its end step is skipped, the
// scoped effects never apply and the triggers never trigger; both are removed
// when the turn ends or is dropped. Nothing is granted when Player has left
// the game.
type TakeExtraTurn struct {
	Player          PlayerReference
	RuleEffects     []RuleEffect
	EndStepTriggers []DelayedTriggerDef
}

// CreateDelayedTrigger schedules a delayed triggered ability.
type CreateDelayedTrigger struct {
	Trigger DelayedTriggerDef
}

// CreateReflexiveTrigger puts a reflexive triggered ability on the stack
// (CR 603.11). It backs "When you do, <effect>." following an optional enabling
// action in the same resolution. The enclosing instruction is gated on the
// enabling action's published result, so the primitive runs (queues the
// reflexive trigger) only when the enabling action was performed. The trigger is
// put on the stack the next time a player would receive priority, with its
// targets chosen then — after the enabling action has resolved. This differs
// from CreateDelayedTrigger, which waits for a future timing or game event.
type CreateReflexiveTrigger struct {
	Trigger ReflexiveTriggerDef
}

// ReflexiveTriggerDef is the card-definition-side data for a reflexive triggered
// ability. Its Content is put on the stack as an ordinary triggered ability with
// its own targets, chosen when the trigger is put on the stack.
type ReflexiveTriggerDef struct {
	Content AbilityContent
	// X, when set, is evaluated once against the creating spell or ability as
	// the reflexive trigger is created and becomes the reflexive ability's X
	// value ("that many", CR 107.3c). It backs "you may pay <cost> any number
	// of times. When you pay this cost one or more times, ... that many ..."
	// through DynamicAmountChosenNumber reading PayRepeatedly's published count.
	// The reflexive content reads it with DynamicAmountX for amounts and with
	// TargetSpec.MaxTargetsFromX / AbilityContent.MaxModesFromX for "up to that
	// many target ..." and "choose up to that many —". The value is fixed when
	// the trigger is created and does not change while it waits or is on the
	// stack. Unset leaves the reflexive ability without an X value.
	X opt.V[Quantity]
}

// CreateReplacement creates a replacement effect that applies to a future event.
// When Object references a permanent, the created replacement is bound to that
// resolved permanent (its AffectedObjectID), so it matches only events about
// that one object ("If it would leave the battlefield, exile it instead." on a
// just-reanimated creature). When Object is absent the replacement matches by
// its own filters alone.
type CreateReplacement struct {
	Replacement *ReplacementEffect
	Duration    EffectDuration
	Object      ObjectReference
}

// PreventDamage creates a damage-prevention shield for exactly one referenced
// player or permanent. When All is set the shield prevents every qualifying
// damage event (no fixed Amount); when CombatOnly is set it prevents only
// combat damage. By default the shield prevents damage dealt TO the referenced
// object; when BySource is set it prevents damage dealt BY that object instead.
// When Global is set the shield has no recipient or source object and prevents
// every qualifying damage event regardless of who would deal or receive it
// ("Prevent all combat damage that would be dealt this turn."); Global is
// mutually exclusive with Object, Player, and BySource.
//
// AnyTarget names a single shield recipient through an any-target target slot
// that may be chosen as either a player or a permanent ("Prevent the next N
// damage that would be dealt to any target this turn."). It resolves to whichever
// the controller chose: a player recipient sets the shield's player, a permanent
// recipient sets its permanent. AnyTarget is mutually exclusive with Object,
// Player, Global, and BySource.
//
// OneShot marks a shield that prevents one qualifying damage event and then
// expires, modeling the "The next time a source of your choice would deal
// damage ... this turn, prevent that damage." replacement (Circle of
// Protection, Rune of Protection). It is combined with All so the single event
// is prevented in full. The controller chooses the source as the shield is
// created (CR 609.7a) from the permanents on the battlefield, the spells on the
// stack, and the sources of abilities on the stack that match the shield's
// source filters; with no legal choice no shield is created. SourceColors, when
// non-empty, restricts the choice to a source of one of the listed colors ("a
// white source of your choice"); an empty slice matches a source of any color.
// SourceTypes likewise restricts it to a source of one of the listed card types
// ("an artifact source of your choice"). SourceColorFromEntryChoice restricts
// it to a source of the color the shield's source permanent chose as it
// entered ("a source of your choice of the chosen color"), fixed as the shield
// is created; if no such color was chosen, no shield is created. The filters
// are checked again when the chosen source would deal damage (CR 609.7b): a
// source that no longer matches is not prevented and the shield remains.
// SourceTypes and SourceColorFromEntryChoice are only valid with OneShot.
//
// A one-shot shield's recipient scope is its single referenced permanent or
// player, its AnyTarget recipient, every recipient when Global ("The next time
// a red source of your choice would deal damage this turn"), or, with
// AndControlledCreatures, the referenced player and the creatures that player
// controls as the damage would be dealt ("to you and/or creatures you
// control"). All damage the chosen source deals simultaneously to in-scope
// recipients is prevented as the one use; its damage to other recipients in
// the same event is dealt. AndControlledCreatures requires Player and is
// mutually exclusive with BySource.
//
// PreventHalfRoundedDown makes a one-shot shield prevent half of the chosen
// source's damage event to its recipient, rounded down, instead of all of it
// ("prevent half that damage, rounded down", Dark Sphere). When half rounds
// down to zero the shield prevents no damage, so it is not used up and applies
// to the source's next damage instead (CR 609.7b). It requires OneShot, a
// single recipient (Object, Player or AnyTarget, without
// AndControlledCreatures) and no Redirect.
//
// PreventedRiders are additional effects that use the total damage the shield
// prevented in the damage event ("You gain life equal to the
// damage prevented this way.", "If damage is prevented this way, Deflecting
// Palm deals that much damage to that source's controller."). They happen once,
// immediately after that damage event (CR 615.5), and not at all when nothing
// was prevented. RiderSourceColors, when non-empty, limits the riders to damage
// from a source of one of those colors as the damage is prevented ("If damage
// from a red source is prevented this way"). RidersReflexive makes the riders
// one reflexive triggered ability controlled by the shield's controller that
// triggers when damage is prevented this way and is put on the stack the next
// time a player would receive priority (CR 603.12, "When damage is prevented
// this way, ..."). "That source's controller" is the prevented source's
// controller when the rider happens, or when the reflexive trigger resolves,
// using last-known information once that source has left its zone.
// PreventedDamageRiderControllerDraws requires RidersReflexive and
// PreventedDamageRiderControllerExilesLibraryTop excludes it. These riders
// require OneShot and no Redirect. The exception is
// PreventedDamageRiderRecipientGetsPlusOneCounters, the sole unfiltered,
// immediate rider of a finite shield on Object. It places counters as a result
// of each damage event, even if some of the shield remains.
//
// Redirect makes the shield a replacement rather than prevention (CR 614.9).
// With OneShot and All it redirects the chosen source's in-scope damage.
// With a positive fixed Amount, Object and DamageRedirectToObject (no OneShot,
// All or damage filters) it redirects the next Amount damage to Object from
// any source. RedirectObject is the destination permanent, fixed as the
// shield is created. Redirected damage keeps its original source and combat
// status. Redirect excludes PreventHalfRoundedDown, PreventedRiders and BySource.
type PreventDamage struct {
	Amount    Quantity
	Object    ObjectReference
	Player    PlayerReference
	AnyTarget DamageRecipient

	// Divided uses the announced DamageDivision for the target spec named by
	// AnyTarget (a spec index, not a flat target index). Leave Amount unset.
	Divided                    bool
	SourceColors               []color.Color
	SourceTypes                []types.Card
	SourceColorFromEntryChoice bool
	All                        bool
	CombatOnly                 bool
	BySource                   bool
	Global                     bool
	AndControlledCreatures     bool
	OneShot                    bool
	PreventHalfRoundedDown     bool
	PreventedRiders            []PreventedDamageRider
	RiderSourceColors          []color.Color
	RidersReflexive            bool
	Redirect                   DamageRedirect
	RedirectObject             ObjectReference
}

// PreventedDamageRider is an additional effect of a prevention shield
// that uses the amount of damage the shield prevented ("that much", "that
// many", "equal to the damage prevented this way").
type PreventedDamageRider uint8

// PreventedDamageRider values name what the prevented amount does.
const (
	PreventedDamageRiderNone PreventedDamageRider = iota
	// PreventedDamageRiderControllerGainsLife has the shield's controller gain
	// that much life (Reverse Damage, Cho-Arrim Alchemist, Shadowbane).
	PreventedDamageRiderControllerGainsLife
	// PreventedDamageRiderControllerExilesLibraryTop exiles that many cards
	// from the top of the shield controller's library, or all of them when
	// the library is smaller (Bone Mask).
	PreventedDamageRiderControllerExilesLibraryTop
	// PreventedDamageRiderDamageSourceController has the shield's own source
	// deal that much damage to the prevented source's controller (Deflecting
	// Palm, Honorable Passage, New Way Forward).
	PreventedDamageRiderDamageSourceController
	// PreventedDamageRiderControllerDraws has the shield's controller draw that
	// many cards (New Way Forward).
	PreventedDamageRiderControllerDraws
	// PreventedDamageRiderRecipientGetsPlusOneCounters has the shield's
	// controller put a +1/+1 counter on the shielded permanent for each point
	// this shield prevents (Temper).
	PreventedDamageRiderRecipientGetsPlusOneCounters
)

// DamageRedirect is the outcome of a shield that replaces damage instead of
// preventing it.
type DamageRedirect uint8

// DamageRedirect values name where the replaced damage is dealt.
const (
	// DamageRedirectNone prevents the damage (an ordinary prevention shield).
	DamageRedirectNone DamageRedirect = iota
	// DamageRedirectToController deals the damage to the shield's controller
	// ("that source deals that damage to you instead", Jade Monolith).
	DamageRedirectToController
	// DamageRedirectToObject deals the damage to the permanent RedirectObject
	// named as the shield was created ("that damage is dealt to this creature
	// instead", "... to target creature you control instead").
	DamageRedirectToObject
	// DamageRedirectToDamageSourceController deals the damage to the chosen
	// source's controller ("that damage is dealt to that source's controller
	// instead", Reflect Damage).
	DamageRedirectToDamageSourceController
	// DamageRedirectAlsoToDamageSourceController leaves the damage dealt to its
	// recipient and, as part of the same replaced event, has the shield's own
	// source deal that much damage to the chosen source's controller ("instead
	// that source deals that much damage to you and Eye for an Eye deals that
	// much damage to that source's controller").
	DamageRedirectAlsoToDamageSourceController
)

// AddExtraPhases inserts additional phases into the current turn (CR 505.5,
// 506.2). It models "After this main phase, there is an additional combat
// phase[ followed by an additional main phase]." (Aggravated Assault, Aurelia
// the Warleader, World at War, Combat Celebrant) and "there is an additional
// beginning phase after this phase." (Sphinx of the Second Sun, Temple of
// Atropos, Cyclonus, Cybertronian Fighter). Combat queues an extra combat
// phase (or CombatCount phases); Main queues an extra main phase after the combat
// sequence; Beginning queues an extra beginning phase (untap, upkeep, and draw
// steps). The runtime prepends the newly created sequence to
// TurnState.ExtraPhases so it runs immediately after the current phase.
type AddExtraPhases struct {
	Combat      bool
	CombatCount int
	Main        bool
	Beginning   bool
}

// AddExtraUpkeepStep inserts one additional upkeep step into the current turn
// immediately after the current step (CR 505.5b). It models "that player gets an
// additional upkeep step after this step." (Paradox Haze). Each resolution queues
// one extra upkeep step by incrementing TurnState.ExtraUpkeepSteps, which the
// beginning phase drains after the current upkeep step and before the draw step;
// multiple sources therefore stack, each adding one more upkeep step. The added
// upkeep step is not the turn's first upkeep, so "first upkeep each turn" triggers
// (Paradox Haze itself) do not re-fire during it, while every other "at the
// beginning of upkeep" trigger and turn-based upkeep action recurs.
type AddExtraUpkeepStep struct{}

// RollDie rolls a single fair die with Sides faces and publishes the rolled
// value (1..Sides) as the instruction's resolved amount (CR 706). It backs
// "roll a d20" and similar dice mechanics; a later instruction consumes the
// result via a DynamicAmountPreviousEffectResult amount keyed to this
// instruction's PublishResult ("...equal to the result").
type RollDie struct {
	Sides int
}
