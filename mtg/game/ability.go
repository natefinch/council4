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

// Keyword represents an evergreen or commonly-used keyword ability (CR 702).
type Keyword int

// Keyword values enumerate supported keyword abilities.
const (
	KeywordNone Keyword = iota
	Devoid
	Changeling
	Deathtouch
	Defender
	DoubleStrike
	FirstStrike
	Flash
	Flying
	Haste
	Hexproof
	Indestructible
	Lifelink
	Menace
	Protection
	Reach
	Shroud
	Trample
	Vigilance
	Ward
	SplitSecond
	Equip
	Enchant
	Cycling
	Flashback
	Kicker
	Madness
	Morph
	Disguise
	Convoke
	Delve
	Suspend
	Storm
	Cascade
	Prowess
	Mutate
	Companion
	Ninjutsu
	Escape
	Foretell
	Craft
	Discover
	Eternalize
	Affinity
	Improvise
	Emerge
	Undying
	Persist
	Wither
	Infect
	Toxic
	Annihilator
	Exalted
	ReadAhead
	Horsemanship
	CumulativeUpkeep
	Riot
	Embalm
	Fear
	Shadow
	Intimidate
	Skulk
	Evolve
	Unleash
	Fabricate
	Flanking
	Outlast
	Scavenge
	Dethrone
	Rampage
	LivingWeapon
	Soulshift
	Landwalk
	Dredge
	Unearth
	Training
	Saddle
	Rebound
	Retrace
	// Banding (CR 702.22) is a static combat keyword, modeled as a recognized,
	// grantable simple keyword. The combat engine forms attacking bands with it
	// (CR 702.22c-i) and applies its damage-assignment control (CR 702.22j-k).
	// The parameterized "bands with other" form is BandsWithOther. Appended at
	// the end of the enum so existing keyword ordinals are unchanged.
	Banding
	// Crew (CR 702.122) is the Vehicles activated keyword. It is modeled as a
	// grantable keyword identity carried by CrewKeyword inside the activated
	// ability built by CrewActivatedAbility. Appended at the end of the enum so
	// existing keyword ordinals are unchanged.
	Crew
	// Fuse (CR 702.102) is printed on both halves of a fuse split card: "You may
	// cast one or both halves of this card from your hand." It is modeled as a
	// recognized simple keyword carried on each split face so fuse split cards
	// are representable and the rules layer can detect the fuse permission via
	// HasKeyword(Fuse). Appended at the end of the enum so existing keyword
	// ordinals are unchanged.
	Fuse
	// JumpStart (CR 702.134) is printed on instants and sorceries: "Jump-start
	// (You may cast this card from your graveyard by discarding a card in
	// addition to paying its other costs. Then exile this card.)" It is modeled
	// as a recognized simple keyword carried on the card so HasKeyword(JumpStart)
	// reports true; the rules layer reads it on a card in its owner's graveyard
	// to offer the graveyard cast with a discard additional cost and exile the
	// card on resolution. Appended at the end of the enum so existing keyword
	// ordinals are unchanged.
	JumpStart
	// PartnerWith (CR 702.124j) is the "Partner with <name>" keyword. It is
	// carried as a simple keyword by both of its abilities, PartnerWithStaticBody
	// (the "partner commander" deck-construction permission) and
	// PartnerWithTriggeredAbility (the pair-fetch enters trigger), so
	// HasKeyword(PartnerWith) reports true. Appended at the end of the enum so
	// existing keyword ordinals are unchanged.
	PartnerWith
	// ChooseABackground (CR 702.124f) is the "Choose a Background" keyword: "You
	// can have a Background as a second commander." It is a deck-construction
	// permission the deterministic playtester does not simulate, so the keyword
	// is inert; it is modeled as a recognized simple keyword carried on the card
	// so HasKeyword(ChooseABackground) reports true and choose-a-background cards
	// are representable. Appended at the end of the enum so existing keyword
	// ordinals are unchanged.
	ChooseABackground
	// Reconfigure (CR 702.151) is the Equipment-creature attach keyword:
	// "Reconfigure <cost>" is a sorcery-speed activated ability that attaches the
	// source to target creature you control (and may unattach it). It is modeled
	// as a recognized keyword identity carried by ReconfigureKeyword inside the
	// activated ability built by ReconfigureActivatedAbility; the rules layer
	// treats it like Equip for attachment activation and resolution. The
	// "or unattach" mode and the "while attached, this isn't a creature"
	// type-change are not yet simulated. Appended at the end of the enum so
	// existing keyword ordinals are unchanged.
	Reconfigure
	// Partner (CR 702.124a) is the "Partner" keyword and its "Partner—<quality>"
	// restricted variants (CR 702.124f). It grants the "partner commander"
	// deck-construction permission; the restricted variants only narrow which
	// other partner cards a card may pair with. Both the permission and the
	// pairing restrictions are deck-construction mechanics the deterministic
	// playtester does not simulate, so the keyword is inert; it is modeled as a
	// recognized simple keyword carried on the card so HasKeyword(Partner)
	// reports true and partner cards are representable. Appended at the end of the
	// enum so existing keyword ordinals are unchanged.
	Partner
	// Hideaway N (CR 702.75) is the land keyword printed on the "Hideaway lands":
	// "When this permanent enters, look at the top N cards of your library, exile
	// one face down, then put the rest on the bottom in a random order." A later
	// activated ability lets the controller play that exiled card without paying
	// its mana cost when a condition is met. It is modeled as a parameterized
	// keyword carried by HideawayKeyword inside the enters-the-battlefield
	// triggered ability built by HideawayTriggeredAbility, so HasKeyword(Hideaway)
	// reports true and the rules layer runs the look/exile body. Appended at the
	// end of the enum so existing keyword ordinals are unchanged.
	Hideaway
	// Plot (CR 718) is printed on some instants and sorceries: "Plot <cost> (You
	// may pay <cost> and exile this card from your hand. Cast it as a sorcery on a
	// later turn without paying its mana cost. Plot only as a sorcery.)" It is
	// modeled by PlotKeyword, which carries the plot mana cost. The rules layer
	// reads it on a card in its owner's hand to offer the sorcery-speed plot
	// activation (pay the cost, exile the card plotted) and later permits casting
	// the plotted card from exile without paying its mana cost, at sorcery speed,
	// on a turn after it was plotted. Appended at the end of the enum so existing
	// keyword ordinals are unchanged.
	Plot
	// LivingMetal (CR 702.176) is printed on the Universes-Beyond Transformers
	// Vehicles: "Living metal (During your turn, this Vehicle is also a
	// creature.)" It is a static ability that adds the creature card type to its
	// own permanent while its controller is the active player, modeled by
	// LivingMetalStaticBody. The keyword itself is carried so
	// HasKeyword(LivingMetal) reports true. Appended at the end of the enum so
	// existing keyword ordinals are unchanged.
	LivingMetal
	// Gift (CR 702.171, Murders at Karlov Manor) is a keyword action printed on
	// some instants and sorceries: "Gift a <thing> (You may promise an opponent a
	// gift as you cast this spell. If you do, they <receive the gift> before its
	// other effects.)" As the spell is cast its controller may promise the gift
	// to an opponent; if promised, that opponent receives the gift before the
	// spell's other effects and the spell's "if the gift was promised" clauses
	// apply. It is modeled by GiftKeyword, which carries the delivery content; the
	// rules layer offers the promise at cast time, records it on the resolving
	// spell, and resolves the delivery to the promised opponent. Appended at the
	// end of the enum so existing keyword ordinals are unchanged.
	Gift
	// Myriad (CR 702.116) is a creature keyword: "Whenever this creature attacks,
	// for each opponent other than the defending player, you may create a token
	// that's a copy of this creature that's tapped and attacking that player or a
	// planeswalker they control. Exile the tokens at end of combat." It is modeled
	// by MyriadTriggeredBody, an attack-triggered ability whose content creates,
	// per other opponent, an optional tapped-and-attacking token copy of the
	// source and schedules the created tokens to be exiled at end of combat. The
	// keyword is carried so HasKeyword(Myriad) reports true and so it can be
	// granted ("Equipped creature has myriad."). Appended at the end of the enum
	// so existing keyword ordinals are unchanged.
	Myriad
	// Mobilize (CR 702.169) is a creature keyword: "Mobilize N (Whenever this
	// creature attacks, create N tapped and attacking 1/1 red Warrior creature
	// tokens. Sacrifice them at the beginning of the next end step.)" It is
	// modeled by MobilizeTriggeredBody, an attack-triggered ability whose content
	// creates N tapped-and-attacking 1/1 red Warrior tokens under the source's
	// controller attacking the same player or planeswalker as the source,
	// publishes them under a linked key, and schedules a next-end-step delayed
	// trigger that sacrifices exactly that captured set. N is fixed or a
	// rules-derived count (MobilizeAmount). The keyword is carried so
	// HasKeyword(Mobilize) reports true. Appended at the end of the enum so
	// existing keyword ordinals are unchanged.
	Mobilize
	// Transmute (CR 702.49) is printed on some cards: "Transmute <cost>
	// (<cost>, Discard this card: Search your library for a card with the same
	// mana value as this card, reveal it, put it into your hand, then shuffle.
	// Transmute only as a sorcery.)" It is modeled by TransmuteKeyword, which
	// carries the transmute mana cost, inside the activated ability built by
	// TransmuteActivatedAbility. The rules layer reads it on a card in its
	// owner's hand to offer the sorcery-speed activation: pay the mana cost and
	// discard the card, then search the library for a card whose mana value
	// equals the discarded card's mana value. Appended at the end of the enum so
	// existing keyword ordinals are unchanged.
	Transmute
	// Echo (CR 702.29) is printed on some permanents: "Echo <cost> (At the
	// beginning of your upkeep, if this came under your control since the
	// beginning of your last upkeep, sacrifice it unless you pay its echo
	// cost.)" It is modeled by EchoKeyword, which carries the fixed mana echo
	// cost, inside the beginning-of-upkeep triggered ability built by
	// EchoTriggeredAbility. The intervening "if" fires only the first upkeep
	// after the permanent came under its controller's control, so
	// HasKeyword(Echo) reports true and the rules layer runs the pay-or-sacrifice
	// body. Appended at the end of the enum so existing keyword ordinals are
	// unchanged.
	Echo
	// Splice (CR 702.47) is the "Splice onto Arcane" keyword printed on some
	// Arcane instants: "Splice onto Arcane <cost> (As you cast an Arcane spell,
	// you may reveal this card from your hand and pay its splice cost. If you do,
	// add this card's effects to that spell.)" It is modeled by SpliceKeyword,
	// which carries the splice mana cost. As an Arcane spell is cast, the rules
	// layer offers each spliceable card in hand, pays its splice cost as an
	// additional cost, keeps the card in hand (only revealed), and appends its
	// spell effects and targets to the host spell so they resolve together and
	// copies of the host copy the combined text. Appended at the end of the enum
	// so existing keyword ordinals are unchanged.
	Splice
	// Bargain (CR 702.166, Wilds of Eldraine) is a Kicker variant printed on some
	// instants, sorceries, and creatures: "Bargain (You may sacrifice an artifact,
	// enchantment, or token as you cast this spell.)" It is a static ability that
	// grants the optional additional cost of sacrificing an artifact, enchantment,
	// or token as the spell is cast; a spell whose controller pays that cost has
	// been "bargained," enabling the card's linked "if this spell was bargained"
	// abilities. It carries no parameters (the additional cost and the payoffs are
	// fixed and linked), so it is modeled as a recognized simple keyword: the
	// rules layer reads HasKeyword(Bargain) to offer the bargained cast and apply
	// the fixed sacrifice cost, and the "if bargained" clauses lower to the
	// SpellWasBargained condition and bargained target gates. Appended at the end
	// of the enum so existing keyword ordinals are unchanged.
	Bargain
	// Bestow (CR 702.103) is printed on some enchantment creatures: "Bestow
	// <cost> (If you cast this card for its bestow cost, it's an Aura spell with
	// enchant creature. It becomes a creature again if it's not attached.)" It is
	// modeled by BestowKeyword, which carries the fixed bestow mana cost and the
	// enchant-creature target spec, inside a static ability so HasKeyword(Bestow)
	// reports true while the card stays an ordinary enchantment creature (it is
	// not an Aura card). As the spell is cast for its bestow cost the rules layer
	// records the bestowed cast, requires the enchant target, and on resolution
	// puts the permanent onto the battlefield attached to that creature and
	// marks it bestowed; a bestowed permanent that becomes unattached stops being
	// bestowed and becomes a creature again. Appended at the end of the enum so
	// existing keyword ordinals are unchanged.
	Bestow
	// Offspring (CR 702.171, Bloomburrow) is printed on some creatures:
	// "Offspring <cost> (You may pay an additional <cost> as you cast this spell.
	// If you do, when this creature enters, create a 1/1 token copy of it.)" It is
	// modeled by OffspringKeyword, which carries the fixed additional mana cost,
	// inside a static ability so HasKeyword(Offspring) reports true. As the spell
	// is cast the rules layer offers paying the offspring cost; a spell whose
	// controller paid it is recorded as offspring-paid, which the resulting
	// permanent's enter event preserves and the keyword's canonical enter trigger
	// reads through its "if it was offspring" intervening-if to create a 1/1 token
	// copy of the permanent. The paid state is an as-cast choice like Bargain, so
	// a copy of an offspring-paid spell was not itself offspring (CR 707.10) and a
	// created token copy does not recursively make another token. Appended at the
	// end of the enum so existing keyword ordinals are unchanged.
	Offspring
	// HexproofFrom parameterizes "hexproof from [quality]" (CR 702.11e). Unlike
	// full Hexproof, it is a source-color-qualified targeting restriction carried
	// by HexproofFromKeyword: the permanent or player can't be the target of
	// spells or abilities an opponent controls whose source has one of the named
	// colors. Appended at the end of the enum so existing keyword ordinals are
	// unchanged.
	HexproofFrom
	// Ravenous (CR 702.156) is an enters-the-battlefield keyword whose
	// replacement and triggered components are built by the Ravenous templates.
	// The keyword identity is carried by the draw trigger so HasKeyword works
	// without card-name logic. Appended at the end of the enum so existing
	// keyword ordinals are unchanged.
	Ravenous
	// UmbraArmor (formerly totem armor, CR 702.89) replaces destruction of the
	// permanent enchanted by the Aura carrying it by removing that permanent's
	// marked damage and destroying the Aura. The rules layer applies the
	// attachment-sensitive replacement.
	UmbraArmor
	// Buyback offers an additional cost and replaces the paid spell's
	// graveyard move only as it resolves (CR 702.27).
	Buyback
	// BandsWithOther is the parameterized "bands with other [quality]" form of
	// banding (CR 702.22a), carried by BandsWithOtherKeyword. Losing banding also
	// loses every "bands with other" ability (CR 702.22b). Appended at the end of
	// the enum so existing keyword ordinals are unchanged.
	BandsWithOther
	// Enlist (CR 702.154) is an optional cost to attack: as the creature
	// attacks, its controller may tap another untapped, nonattacking creature
	// they control that could attack this turn, and when they do the attacker
	// gets +X/+0 until end of turn, where X is the tapped creature's power. Each
	// instance is paid and triggers independently (CR 702.154d). Appended at the
	// end of the enum so existing keyword ordinals are unchanged.
	Enlist
	// Aftermath (CR 702.127a) is printed on one half of some split cards. It
	// represents three static abilities: that half may be cast from its owner's
	// graveyard, it can't be cast from any other zone, and if it was cast from
	// a graveyard it is exiled instead of going anywhere else whenever it would
	// leave the stack. It is carried on the Aftermath face as a simple keyword;
	// the rules layer reads it per face. Appended at the end of the enum so
	// existing keyword ordinals are unchanged.
	Aftermath
	// Sneak (CR 702.190a) names a sneak ability granted to graveyard cards by
	// RuleEffectGrantGraveyardCardKeyword ("Creature cards in your graveyard
	// have sneak {3}{B}.", Ninja Teen); its cost is the grant's
	// GraveyardCastCost.ManaCost. A printed sneak ability remains a
	// cost.Alternative with AlternativeMechanicSneak. Appended at the end of the
	// enum so existing keyword ordinals are unchanged.
	Sneak
	// Conspire is the optional creature-tap additional cost and self-cast
	// copy trigger (CR 702.78). Keep existing keyword ordinals unchanged.
	Conspire
	// Phasing modifies the untap step (CR 702.26a).
	Phasing
	// Replicate is a repeatable additional casting cost and a cast trigger (CR 702.56).
	Replicate
	// Assist lets another player pay part of the spell's generic cost (CR 702.132).
	Assist
	// Squad links a repeatable additional casting cost to an enter trigger (CR 702.157).
	Squad
	// KeywordCount is one greater than the largest real keyword value. It sizes
	// compact keyword sets; it is not itself a keyword.
	KeywordCount
)

// Reusable StaticAbilityBody templates for non-parameterized keyword abilities.
// Use these in CardFace.StaticAbilities slices or initializer-function appends.
// Treat these values as immutable.
var (
	// AscendStaticBody is the reusable StaticAbility for the permanent form of
	// ascend (CR 702.131b): "Any time you control ten or more permanents and you
	// don't have the city's blessing, you get the city's blessing for the rest of
	// the game." It carries a single RuleEffectAscend rule effect with no payload;
	// while the source is on the battlefield the runtime continuously grants its
	// controller the city's blessing once that player controls ten or more
	// permanents. Treat this value as immutable.
	AscendStaticBody = StaticAbility{Text: "Ascend", RuleEffects: []RuleEffect{{Kind: RuleEffectAscend}}}

	// DevoidStaticBody is the reusable StaticAbilityBody for devoid.
	DevoidStaticBody = simpleKeywordStaticBody("Devoid", Devoid)

	// ChangelingStaticBody is the reusable StaticAbilityBody for changeling.
	ChangelingStaticBody = simpleKeywordStaticBody("Changeling", Changeling)

	// DeathtouchStaticBody is the reusable StaticAbilityBody for deathtouch.
	DeathtouchStaticBody = simpleKeywordStaticBody("Deathtouch", Deathtouch)

	// DefenderStaticBody is the reusable StaticAbilityBody for defender.
	DefenderStaticBody = simpleKeywordStaticBody("Defender", Defender)

	// DoubleStrikeStaticBody is the reusable StaticAbilityBody for double strike.
	DoubleStrikeStaticBody = simpleKeywordStaticBody("Double strike", DoubleStrike)

	// FirstStrikeStaticBody is the reusable StaticAbilityBody for first strike.
	FirstStrikeStaticBody = simpleKeywordStaticBody("First strike", FirstStrike)

	// FlashStaticBody is the reusable StaticAbilityBody for flash.
	FlashStaticBody = simpleKeywordStaticBody("Flash", Flash)

	// FlyingStaticBody is the reusable StaticAbilityBody for flying.
	FlyingStaticBody = simpleKeywordStaticBody("Flying", Flying)

	// HasteStaticBody is the reusable StaticAbilityBody for haste.
	HasteStaticBody = simpleKeywordStaticBody("Haste", Haste)

	// HexproofStaticBody is the reusable StaticAbilityBody for hexproof.
	HexproofStaticBody = simpleKeywordStaticBody("Hexproof", Hexproof)

	// IndestructibleStaticBody is the reusable StaticAbilityBody for indestructible.
	IndestructibleStaticBody = simpleKeywordStaticBody("Indestructible", Indestructible)

	// UmbraArmorStaticBody is the reusable StaticAbilityBody for umbra armor.
	UmbraArmorStaticBody = simpleKeywordStaticBody("Umbra armor", UmbraArmor)

	// LifelinkStaticBody is the reusable StaticAbilityBody for lifelink.
	LifelinkStaticBody = simpleKeywordStaticBody("Lifelink", Lifelink)

	// MenaceStaticBody is the reusable StaticAbilityBody for menace.
	MenaceStaticBody = simpleKeywordStaticBody("Menace", Menace)

	// PhasingStaticBody declares a permanent's automatic phasing ability.
	PhasingStaticBody = simpleKeywordStaticBody("Phasing", Phasing)

	// ReachStaticBody is the reusable StaticAbilityBody for reach.
	ReachStaticBody = simpleKeywordStaticBody("Reach", Reach)

	// ShroudStaticBody is the reusable StaticAbilityBody for shroud.
	ShroudStaticBody = simpleKeywordStaticBody("Shroud", Shroud)

	// TrampleStaticBody is the reusable StaticAbilityBody for trample.
	TrampleStaticBody = simpleKeywordStaticBody("Trample", Trample)

	// VigilanceStaticBody is the reusable StaticAbilityBody for vigilance.
	VigilanceStaticBody = simpleKeywordStaticBody("Vigilance", Vigilance)

	// SplitSecondStaticBody is the reusable StaticAbilityBody for split second.
	SplitSecondStaticBody = simpleKeywordStaticBody("Split second", SplitSecond)

	// ConvokeStaticBody is the reusable StaticAbilityBody for convoke.
	ConvokeStaticBody = simpleKeywordStaticBody("Convoke", Convoke)

	// DelveStaticBody is the reusable StaticAbilityBody for delve.
	DelveStaticBody = simpleKeywordStaticBody("Delve", Delve)

	// StormStaticBody is the reusable StaticAbilityBody for storm.
	StormStaticBody = simpleKeywordStaticBody("Storm", Storm)

	// ConspireStaticBody declares a printed instance of Conspire.
	ConspireStaticBody = simpleKeywordStaticBody("Conspire", Conspire)

	// AssistStaticBody declares the spell's shared mana payment procedure.
	AssistStaticBody = simpleKeywordStaticBody("Assist", Assist)

	// CascadeStaticBody is the reusable StaticAbilityBody for cascade.
	CascadeStaticBody = simpleKeywordStaticBody("Cascade", Cascade)

	// BargainStaticBody is the reusable StaticAbilityBody for bargain (CR
	// 702.166): a static ability granting the optional additional cost to
	// sacrifice an artifact, enchantment, or token as the spell is cast.
	BargainStaticBody = simpleKeywordStaticBody("Bargain", Bargain)

	// ProwessStaticBody is the reusable StaticAbilityBody for prowess.
	ProwessStaticBody = simpleKeywordStaticBody("Prowess", Prowess)

	// ImproviseStaticBody is the reusable StaticAbilityBody for improvise.
	ImproviseStaticBody = simpleKeywordStaticBody("Improvise", Improvise)

	// UndyingStaticBody is the reusable StaticAbilityBody for undying.
	UndyingStaticBody = simpleKeywordStaticBody("Undying", Undying)

	// PersistStaticBody is the reusable StaticAbilityBody for persist.
	PersistStaticBody = simpleKeywordStaticBody("Persist", Persist)

	// WitherStaticBody is the reusable StaticAbilityBody for wither.
	WitherStaticBody = simpleKeywordStaticBody("Wither", Wither)

	// InfectStaticBody is the reusable StaticAbilityBody for infect.
	InfectStaticBody = simpleKeywordStaticBody("Infect", Infect)

	// ExaltedStaticBody is the reusable StaticAbilityBody for exalted.
	ExaltedStaticBody = simpleKeywordStaticBody("Exalted", Exalted)

	// EnlistStaticBody is the reusable StaticAbilityBody for enlist (CR
	// 702.154). The rules layer offers its optional attack cost and creates
	// its linked reflexive trigger.
	EnlistStaticBody = simpleKeywordStaticBody("Enlist", Enlist)

	// ReadAheadStaticBody is the reusable StaticAbilityBody for read ahead.
	ReadAheadStaticBody = simpleKeywordStaticBody("Read ahead", ReadAhead)

	// HorsemanshipStaticBody is the reusable StaticAbilityBody for horsemanship,
	// an evasion ability: a creature with horsemanship can't be blocked except by
	// creatures with horsemanship (CR 702.31, Portal Three Kingdoms).
	HorsemanshipStaticBody = simpleKeywordStaticBody("Horsemanship", Horsemanship)

	// ShadowStaticBody is the reusable StaticAbilityBody for shadow, an evasion
	// ability: a creature with shadow can block or be blocked by only creatures
	// with shadow (CR 702.28).
	ShadowStaticBody = simpleKeywordStaticBody("Shadow", Shadow)

	// RiotStaticBody is the reusable StaticAbilityBody for riot. Riot is an
	// enters-the-battlefield keyword (CR 702.137): as a permanent with riot
	// enters, its controller chooses for it to enter with a +1/+1 counter or to
	// gain haste. The runtime reads the riot keyword on an entering permanent and
	// applies that modal choice; the keyword itself carries no continuous effect.
	RiotStaticBody = simpleKeywordStaticBody("Riot", Riot)

	// FearStaticBody is the reusable StaticAbilityBody for fear, an evasion
	// ability: a creature with fear can't be blocked except by artifact creatures
	// and/or black creatures (CR 702.36c).
	FearStaticBody = simpleKeywordStaticBody("Fear", Fear)

	// SkulkStaticBody is the reusable StaticAbilityBody for skulk, an evasion
	// ability: a creature with skulk can't be blocked by creatures with greater
	// power than it (CR 702.72b).
	SkulkStaticBody = simpleKeywordStaticBody("Skulk", Skulk)

	// IntimidateStaticBody is the reusable StaticAbilityBody for intimidate, an
	// evasion ability: a creature with intimidate can't be blocked except by
	// artifact creatures and/or creatures that share a color with it (CR 702.13b).
	IntimidateStaticBody = simpleKeywordStaticBody("Intimidate", Intimidate)

	// EvolveStaticBody is the reusable StaticAbilityBody for evolve (CR 702.100):
	// "Whenever a creature you control enters, if that creature has greater power
	// or toughness than this creature, put a +1/+1 counter on this creature." The
	// triggered ability is realized at runtime from the evolve keyword; the
	// keyword itself carries no continuous effect.
	EvolveStaticBody = simpleKeywordStaticBody("Evolve", Evolve)

	// UnleashStaticBody is the reusable StaticAbilityBody for unleash (CR
	// 702.86): "You may have this creature enter with a +1/+1 counter on it. It
	// can't block as long as it has a +1/+1 counter on it." The runtime reads the
	// unleash keyword on an entering permanent to offer the optional +1/+1
	// counter, and prohibits blocking while such a permanent has a +1/+1 counter;
	// the keyword itself carries no continuous effect.
	UnleashStaticBody = simpleKeywordStaticBody("Unleash", Unleash)

	// ReboundStaticBody is the reusable StaticAbilityBody for rebound (CR
	// 702.88): "If this spell was cast from your hand, instead of putting it into
	// your graveyard as it resolves, exile it and, at the beginning of your next
	// upkeep, you may cast this card from exile without paying its mana cost."
	// The runtime reads the rebound keyword on a resolving spell; the keyword
	// itself carries no continuous effect.
	ReboundStaticBody = simpleKeywordStaticBody("Rebound", Rebound)

	// RetraceStaticBody is the reusable StaticAbilityBody for retrace (CR
	// 702.81): "You may cast this card from your graveyard by discarding a land
	// card in addition to paying its other costs." The runtime reads the retrace
	// keyword on a card in its owner's graveyard to offer that cast;
	// the keyword itself carries no continuous effect.
	RetraceStaticBody = simpleKeywordStaticBody("Retrace", Retrace)

	// BandingStaticBody is the reusable StaticAbilityBody for banding (CR
	// 702.22). It carries the Banding keyword so HasKeyword(Banding) reports
	// true, which the combat engine reads to transfer combat damage division to
	// the banding creature's controller (CR 702.22j-k) and to form attacking
	// bands (CR 702.22c-i).
	BandingStaticBody = simpleKeywordStaticBody("Banding", Banding)

	// CompanionStaticBody is the reusable StaticAbilityBody for companion (CR
	// 702.139): "Companion — <deckbuilding condition>." Companion is a static
	// ability that functions from outside the game: it lets a player begin with
	// the card in their sideboard as a designated companion and, once per game,
	// pay {3} to put it into their hand. Both halves are deck-construction and
	// sideboard mechanics the deterministic playtester does not simulate, so the
	// keyword carries no continuous in-game effect; it is modeled as a simple
	// keyword purely so companion cards are representable.
	CompanionStaticBody = simpleKeywordStaticBody("Companion", Companion)

	// PartnerWithStaticBody is the reusable StaticAbilityBody for the
	// deck-construction half of the "Partner with <name>" keyword (CR 702.124j):
	// the "partner commander" permission for the named pair. It carries no
	// continuous in-game effect. The keyword's other half, the enters trigger that
	// lets a target player tutor the named partner into hand, is built by
	// PartnerWithTriggeredAbility; a card with the keyword needs both.
	PartnerWithStaticBody = simpleKeywordStaticBody("Partner with", PartnerWith)

	// ChooseABackgroundStaticBody is the reusable StaticAbilityBody for the
	// "Choose a Background" keyword (CR 702.124f): "You can have a Background as a
	// second commander." The permission is a deck-construction mechanic the
	// deterministic playtester does not simulate, so the keyword carries no
	// continuous in-game effect; it is modeled as a simple keyword purely so
	// choose-a-background cards are representable.
	ChooseABackgroundStaticBody = simpleKeywordStaticBody("Choose a Background", ChooseABackground)

	// PartnerStaticBody is the reusable StaticAbilityBody for the "Partner"
	// keyword (CR 702.124a) and its "Partner—<quality>" restricted variants (CR
	// 702.124f, e.g. "Partner—Survivors", "Partner—Character select"). Partner
	// grants the two cards the "partner commander" deck-construction permission;
	// the restricted variants only narrow which other partner cards a card may
	// pair with. Both the permission and the pairing restrictions are
	// deck-construction mechanics the deterministic playtester does not simulate,
	// so the keyword carries no continuous in-game effect; it is modeled as a
	// simple keyword purely so partner cards are representable.
	PartnerStaticBody = simpleKeywordStaticBody("Partner", Partner)

	// FuseStaticBody is the reusable StaticAbility for fuse (CR 702.102). It
	// carries the Fuse keyword so HasKeyword(Fuse) reports true on each half of a
	// fuse split card. The fused-casting permission itself is granted by the
	// rules layer when it detects this keyword on a split card's faces.
	FuseStaticBody = simpleKeywordStaticBody("Fuse", Fuse)

	// JumpStartStaticBody is the reusable StaticAbility for jump-start (CR
	// 702.134): "Jump-start (You may cast this card from your graveyard by
	// discarding a card in addition to paying its other costs. Then exile this
	// card.)" It carries the JumpStart keyword so HasKeyword(JumpStart) reports
	// true on the card. The graveyard cast permission, the discard additional
	// cost, and the exile-on-resolution are supplied by the rules layer when it
	// detects this keyword on a card in its owner's graveyard.
	JumpStartStaticBody = simpleKeywordStaticBody("Jump-start", JumpStart)

	// AftermathStaticBody is the reusable StaticAbility for aftermath (CR
	// 702.127a), carried on the Aftermath half of a split card: "Aftermath
	// (Cast this spell only from your graveyard. Then exile it.)" The rules
	// layer supplies the graveyard cast permission, the other-zone cast
	// restriction, and the leave-the-stack exile when it detects this keyword
	// on the half being cast.
	AftermathStaticBody = simpleKeywordStaticBody("Aftermath", Aftermath)

	// LivingMetalStaticBody is the reusable StaticAbility for living metal (CR
	// 702.176): "During your turn, this Vehicle is also a creature." It adds the
	// creature card type to its own permanent at the type layer while the
	// controller is the active player, and carries the LivingMetal keyword so
	// HasKeyword(LivingMetal) reports true.
	LivingMetalStaticBody = StaticAbility{
		Text:             "Living metal",
		KeywordAbilities: []KeywordAbility{SimpleKeyword{Kind: LivingMetal}},
		Condition:        opt.Val(Condition{SourceControllerTurn: true}),
		ContinuousEffects: []ContinuousEffect{
			{
				Layer:          LayerType,
				AffectedSource: true,
				AddTypes:       []types.Card{types.Creature},
			},
		},
	}
)

func simpleKeywordStaticBody(text string, keyword Keyword) StaticAbility {
	return StaticAbility{Text: text, KeywordAbilities: []KeywordAbility{SimpleKeyword{Kind: keyword}}}
}

// Reusable TriggeredAbility templates for keywords that expand to a canonical
// triggered ability. Treat these values as immutable.
var (
	// UndyingTriggeredBody is the canonical triggered ability for undying
	// (CR 702.92): "When this creature dies, if it had no +1/+1 counters on it,
	// return it to the battlefield under its owner's control with a +1/+1 counter
	// on it." The ability carries the Undying keyword so HasKeyword(Undying)
	// reports true.
	UndyingTriggeredBody = diesReturnWithCounterTriggeredBody("Undying", Undying, counter.PlusOnePlusOne)

	// PersistTriggeredBody is the canonical triggered ability for persist
	// (CR 702.78): "When this creature dies, if it had no -1/-1 counters on it,
	// return it to the battlefield under its owner's control with a -1/-1 counter
	// on it." The ability carries the Persist keyword so HasKeyword(Persist)
	// reports true.
	PersistTriggeredBody = diesReturnWithCounterTriggeredBody("Persist", Persist, counter.MinusOneMinusOne)

	// DethroneTriggeredBody is the canonical triggered ability for dethrone
	// (CR 702.103): "Whenever this creature attacks the player with the most life
	// or tied for most life, put a +1/+1 counter on this creature." The ability
	// carries the Dethrone keyword so HasKeyword(Dethrone) reports true.
	DethroneTriggeredBody = dethroneTriggeredBody()

	// FlankingTriggeredBody is the canonical triggered ability for flanking
	// (CR 702.25): "Whenever a creature without flanking blocks this creature,
	// the blocking creature gets -1/-1 until end of turn." The ability carries
	// the Flanking keyword so HasKeyword(Flanking) reports true, which lets
	// another flanker's "without flanking" blocker filter exclude this creature.
	// Each printed instance is its own triggered ability, so multiple instances
	// stack to -N/-N (CR 702.25c).
	FlankingTriggeredBody = flankingTriggeredBody()

	// TrainingTriggeredBody is the canonical triggered ability for training
	// (CR 702.150): "Whenever this creature attacks with another creature with
	// greater power, put a +1/+1 counter on this creature." The ability carries
	// the Training keyword so HasKeyword(Training) reports true.
	TrainingTriggeredBody = trainingTriggeredBody()

	// StartEnginesTriggeredBody is the canonical triggered ability for the
	// "Start your engines!" keyword (CR 702.179): "When this permanent enters,
	// you get your speed. (If you have no speed, it starts at 1. ...)" Every
	// printed instance is on a permanent, so it is modeled as an enters-the-
	// battlefield trigger that runs the StartEngines primitive for the
	// controller, which sets their speed to 1 if they have none. The recurring
	// once-per-turn increase on opponent life loss is a built-in rule keyed off
	// the player's speed, so the ability itself only seeds the starting speed.
	StartEnginesTriggeredBody = startEnginesTriggeredBody()

	// MyriadTriggeredBody is the canonical triggered ability for myriad
	// (CR 702.116): "Whenever this creature attacks, for each opponent other than
	// the defending player, you may create a token that's a copy of this creature
	// that's tapped and attacking that player or a planeswalker they control.
	// Exile the tokens at end of combat." The attack trigger creates, per other
	// opponent, an optional tapped-and-attacking token copy of the source
	// (AttackEachOtherOpponent), publishes the created tokens under a linked key,
	// and schedules an end-of-combat delayed trigger that exiles that captured
	// set. The ability carries the Myriad keyword so HasKeyword(Myriad) reports
	// true and so it can be granted ("Equipped creature has myriad.").
	MyriadTriggeredBody = myriadTriggeredBody()
)

func myriadTriggeredBody() TriggeredAbility {
	return TriggeredAbility{
		Text:             "Myriad",
		KeywordAbilities: []KeywordAbility{SimpleKeyword{Kind: Myriad}},
		Trigger: TriggerCondition{
			Type: TriggerWhenever,
			Pattern: TriggerPattern{
				Event:  EventAttackerDeclared,
				Source: TriggerSourceSelf,
			},
		},
		Content: Mode{Sequence: []Instruction{
			{
				Primitive: CreateToken{
					Amount: Fixed(1),
					Source: TokenCopyOf(TokenCopySpec{
						Source: TokenCopySourceObject,
						Object: SourcePermanentReference(),
					}),
					EntryTapped:             true,
					AttackEachOtherOpponent: true,
					PublishLinked:           LinkedKey("myriad-tokens"),
				},
			},
			{
				Primitive: CreateDelayedTrigger{
					Trigger: DelayedTriggerDef{
						Text:                "Exile the tokens at end of combat.",
						Timing:              DelayedAtEndOfCombat,
						CapturedObjectGroup: opt.Val(LinkedObjectReference("myriad-tokens")),
						Content: Mode{
							Sequence: []Instruction{
								{
									Primitive: MovePermanent{
										Group:       CapturedObjectsGroup(),
										Destination: zone.Exile,
									},
								},
							},
						}.Ability(),
					},
				},
			},
		}}.Ability(),
	}
}

func startEnginesTriggeredBody() TriggeredAbility {
	return TriggeredAbility{
		Text: "Start your engines!",
		Trigger: TriggerCondition{
			Type: TriggerWhen,
			Pattern: TriggerPattern{
				Event:  EventPermanentEnteredBattlefield,
				Source: TriggerSourceSelf,
			},
		},
		Content: Mode{Sequence: []Instruction{{
			Primitive: StartEngines{
				Player: ControllerReference(),
			},
		}}}.Ability(),
	}
}

func trainingTriggeredBody() TriggeredAbility {
	return TriggeredAbility{
		Text:             "Training",
		KeywordAbilities: []KeywordAbility{SimpleKeyword{Kind: Training}},
		Trigger: TriggerCondition{
			Type: TriggerWhenever,
			Pattern: TriggerPattern{
				Event:                           EventAttackerDeclared,
				Source:                          TriggerSourceSelf,
				AttacksWithGreaterPowerCreature: true,
			},
		},
		Content: Mode{Sequence: []Instruction{{
			Primitive: AddCounter{
				Amount:      Fixed(1),
				Object:      SourcePermanentReference(),
				CounterKind: counter.PlusOnePlusOne,
			},
		}}}.Ability(),
	}
}

func dethroneTriggeredBody() TriggeredAbility {
	return TriggeredAbility{
		Text:             "Dethrone",
		KeywordAbilities: []KeywordAbility{SimpleKeyword{Kind: Dethrone}},
		Trigger: TriggerCondition{
			Type: TriggerWhenever,
			Pattern: TriggerPattern{
				Event:  EventAttackerDeclared,
				Source: TriggerSourceSelf,
				AttackComparison: opt.Val(AttackPlayerComparison{
					Comparison: PlayerComparison{Measure: PlayerLife},
					Subject:    AttackedPlayerComparison,
				}),
			},
		},
		Content: Mode{Sequence: []Instruction{{
			Primitive: AddCounter{
				Amount:      Fixed(1),
				Object:      SourcePermanentReference(),
				CounterKind: counter.PlusOnePlusOne,
			},
		}}}.Ability(),
	}
}

func flankingTriggeredBody() TriggeredAbility {
	return TriggeredAbility{
		Text:             "Flanking",
		KeywordAbilities: []KeywordAbility{SimpleKeyword{Kind: Flanking}},
		Trigger: TriggerCondition{
			Type: TriggerWhenever,
			Pattern: TriggerPattern{
				Event:        EventAttackerBecameBlocked,
				BlockedScope: BlockedTriggerEachBlocker,
				Source:       TriggerSourceSelf,
				RelatedSubjectSelection: Selection{
					RequiredTypes:   []types.Card{types.Creature},
					ExcludedKeyword: Flanking,
				},
			},
		},
		Content: Mode{Sequence: []Instruction{{
			Primitive: ModifyPT{
				Object:         EventRelatedPermanentReference(),
				PowerDelta:     Fixed(-1),
				ToughnessDelta: Fixed(-1),
				Duration:       DurationUntilEndOfTurn,
			},
		}}}.Ability(),
	}
}

// diesReturnWithCounterTriggeredBody builds the canonical undying/persist
// triggered ability: a self dies-trigger gated on the dying creature having had
// no counters of the given kind, returning it to the battlefield under its
// owner's control with one such counter (CR 702.78, CR 702.92). The triggered
// ability carries the keyword itself so HasKeyword reports the printed keyword.
func diesReturnWithCounterTriggeredBody(text string, keyword Keyword, kind counter.Kind) TriggeredAbility {
	return TriggeredAbility{
		Text:             text,
		KeywordAbilities: []KeywordAbility{SimpleKeyword{Kind: keyword}},
		Trigger: TriggerCondition{
			Type: TriggerWhen,
			Pattern: TriggerPattern{
				Event:            EventPermanentDied,
				Source:           TriggerSourceSelf,
				SubjectSelection: Selection{RequiredTypes: []types.Card{types.Creature}},
			},
			InterveningIfEventPermanentHadNoCounterKind: opt.Val(kind),
		},
		Content: Mode{Sequence: []Instruction{{
			Primitive: PutOnBattlefield{
				Source:        CardBattlefieldSource(CardReference{Kind: CardReferenceEvent}),
				EntryCounters: []CounterPlacement{{Kind: kind, Amount: 1}},
			},
		}}}.Ability(),
	}
}

// KeywordStaticBody returns the reusable StaticAbility granting the given
// non-parameterized keyword ability. It reports ok=false for parameterized or
// unsupported keywords (ward, protection, equip, and similar) that cannot be
// expressed as a bare keyword grant. Use it to attach keywords granted to a
// created copy token ("That token gains haste").
func KeywordStaticBody(keyword Keyword) (StaticAbility, bool) {
	switch keyword {
	case Deathtouch:
		return DeathtouchStaticBody, true
	case Defender:
		return DefenderStaticBody, true
	case DoubleStrike:
		return DoubleStrikeStaticBody, true
	case FirstStrike:
		return FirstStrikeStaticBody, true
	case Flash:
		return FlashStaticBody, true
	case Flying:
		return FlyingStaticBody, true
	case Haste:
		return HasteStaticBody, true
	case Hexproof:
		return HexproofStaticBody, true
	case Indestructible:
		return IndestructibleStaticBody, true
	case UmbraArmor:
		return UmbraArmorStaticBody, true
	case Lifelink:
		return LifelinkStaticBody, true
	case Menace:
		return MenaceStaticBody, true
	case Phasing:
		return PhasingStaticBody, true
	case Reach:
		return ReachStaticBody, true
	case Shroud:
		return ShroudStaticBody, true
	case Trample:
		return TrampleStaticBody, true
	case Vigilance:
		return VigilanceStaticBody, true
	case Fear:
		return FearStaticBody, true
	case Skulk:
		return SkulkStaticBody, true
	case Intimidate:
		return IntimidateStaticBody, true
	default:
		return StaticAbility{}, false
	}
}

// TriggerType classifies what kind of event triggers a triggered ability.
type TriggerType int

// Trigger type values identify supported trigger wordings.
const (
	TriggerWhen     TriggerType = iota // "When [event]" — fires once
	TriggerWhenever                    // "Whenever [event]" — fires each time
	TriggerAt                          // "At the beginning of [step]"
	TriggerState                       // State trigger checked whenever a player would get priority
)

// TriggerCondition describes when a triggered ability fires.
type TriggerCondition struct {
	// Type is whether this is a When, Whenever, or At trigger.
	Type TriggerType

	// Pattern is the structured event pattern this ability listens for.
	Pattern TriggerPattern

	// InterveningIf is the "if" condition that must be true both when the
	// event occurs and when the trigger resolves (CR 603.4). Empty if none.
	InterveningIf string

	// InterveningCondition is the structured form of InterveningIf. The rules
	// layer evaluates it with the trigger controller and triggering event bound.
	InterveningCondition opt.V[Condition]

	// InterveningIfEventPermanentHadCounters is true for intervening-if clauses
	// such as "if it had counters on it" on zone-change triggers. mtg/rules
	// checks the event permanent's current object or last-known information.
	InterveningIfEventPermanentHadCounters bool

	// InterveningIfEventPermanentHadNoCounterKind identifies a counter kind that
	// must be absent from the event permanent's current object or last-known
	// information.
	InterveningIfEventPermanentHadNoCounterKind opt.V[counter.Kind]

	// InterveningIfEventPermanentHadCounterKind identifies a counter kind that
	// must be present (at least one) on the event permanent's current object or
	// last-known information, e.g. "if it had a +1/+1 counter on it" on a dies
	// trigger. It is the affirmative counterpart of
	// InterveningIfEventPermanentHadNoCounterKind.
	InterveningIfEventPermanentHadCounterKind opt.V[counter.Kind]

	// InterveningIfEventPermanentWasKicked is true for "if it was kicked" on
	// enter triggers. The entering permanent event preserves the spell's kicker
	// choice for both trigger-time and resolution-time checks.
	InterveningIfEventPermanentWasKicked bool

	// InterveningIfEventPermanentWasBargained is true for "if it was bargained"
	// on enter triggers (CR 702.166c, the Bargain creatures). The entering
	// permanent event preserves whether the spell that became the permanent was
	// bargained for both trigger-time and resolution-time checks.
	InterveningIfEventPermanentWasBargained bool

	// InterveningIfEventPermanentWasOffspring is true for the Offspring keyword's
	// canonical enter trigger (CR 702.171b): "when this creature enters, if the
	// offspring cost was paid, ...". The entering permanent event preserves
	// whether the spell that became the permanent was cast with its offspring
	// cost paid for both trigger-time and resolution-time checks.
	InterveningIfEventPermanentWasOffspring bool

	// InterveningIfEventPermanentWasCast is true for "if it was cast" on enter
	// triggers.
	InterveningIfEventPermanentWasCast bool
	// InterveningIfEventPermanentWasEvoked is true for the evoke sacrifice
	// trigger's intervening "if its evoke cost was paid" condition (CR 702.74).
	// The entering permanent event preserves whether the spell was cast for its
	// Evoke alternative cost for both trigger-time and resolution-time checks.
	InterveningIfEventPermanentWasEvoked bool
	// InterveningIfEventPermanentWasDashed is true for the Dash trigger's
	// intervening "if its dash cost was paid" condition (CR 702.109). The
	// entering permanent event preserves whether the spell was cast for its Dash
	// alternative cost for both trigger-time and resolution-time checks.
	InterveningIfEventPermanentWasDashed bool
	// InterveningIfEventPermanentWasSneaked is true for "when ~ enters, if its
	// sneak cost was paid" (CR 702.190b). The entering permanent event preserves
	// whether the spell's sneak cost was paid for both trigger-time and
	// resolution-time checks.
	InterveningIfEventPermanentWasSneaked bool
	// InterveningIfEventPermanentWasCastByController is true for "if you cast
	// it" and additionally requires the trigger controller to be the caster.
	InterveningIfEventPermanentWasCastByController bool

	// InterveningIfEventPermanentWasCastFromControllerHand is true for "if you
	// cast it from your hand" on enter triggers. It requires the entering
	// permanent to have resulted from a cast the trigger controller made from
	// their hand, so mtg/rules additionally checks the caster and the cast
	// source zone. The entering permanent event preserves the cast's caster and
	// source zone for both trigger-time and resolution-time checks (CR 603.4).
	InterveningIfEventPermanentWasCastFromControllerHand bool

	// InterveningIfEventPermanentEnteredOrCastFromGraveyard is true for the
	// enter-trigger intervening "if" that gates on the entering object(s) having
	// come from any graveyard, either by entering directly from a graveyard or by
	// being cast from a graveyard ("if they entered or were cast from a
	// graveyard").
	InterveningIfEventPermanentEnteredOrCastFromGraveyard bool

	// InterveningIfEventPermanentEnteredOrCastFromControllerGraveyard is the
	// controller-scoped variant gating on the entering object(s) having come from
	// the trigger controller's own graveyard ("if it entered from your graveyard
	// or you cast it from your graveyard"). It additionally requires the entering
	// card's owner to be the trigger controller, and the cast branch requires the
	// controller to be the caster.
	InterveningIfEventPermanentEnteredOrCastFromControllerGraveyard bool

	// InterveningIfEventPermanentWasNotPutByThisAbilitySource is true for the
	// enter-trigger intervening "if it wasn't put onto the battlefield with this
	// ability" (Kodama of the East Tree). It fires only when the entering
	// permanent was NOT put onto the battlefield by this same ability's source
	// object, so an ability instance never re-triggers on the permanent it puts
	// while a second copy or a separate Kodama — a different source object — still
	// sees that permanent and chains per the rules. mtg/rules compares the
	// entering event's recorded put-by-ability source against the trigger's own
	// source object identity.
	InterveningIfEventPermanentWasNotPutByThisAbilitySource bool

	// InterveningIfEventPermanentEvolvesSource is evolve's intervening "if that
	// creature's power is greater than this creature's power and/or that
	// creature's toughness is greater than this creature's toughness" (CR
	// 702.100a). Both objects must be creatures (CR 702.100c); the entered
	// creature uses its last known information once it has left the battlefield.
	InterveningIfEventPermanentEvolvesSource bool

	// InterveningIfCapturedCardNotCast is a scheduled delayed trigger's "if you
	// haven't cast the card" (DelayedTriggerDef.InterveningIfCapturedCardNotCast).
	// mtg/rules sets it only when scheduling a delayed trigger with a captured
	// card and checks it against that card incarnation and the trigger's
	// controller (CR 603.4).
	InterveningIfCapturedCardNotCast bool

	// State describes a state trigger. State triggers latch while true and only
	// trigger again after becoming false, then true again (CR 603.8).
	State opt.V[StateTriggerCondition]
}

// StateTriggerCondition describes a simple state trigger condition. Empty
// fields mean no state condition is active.
type StateTriggerCondition struct {
	MatchControllerLifeLessOrEqual bool
	ControllerLifeLessOrEqual      int

	// Condition is a general board-state predicate that must hold for the state
	// trigger to fire, such as "you control no Islands" (CR 603.8). It is
	// evaluated with the trigger controller and source permanent bound. It is
	// absent when the trigger uses one of the dedicated fields above instead.
	Condition opt.V[Condition]
}

// TriggerControllerFilter constrains a trigger by the controller recorded on an event.
type TriggerControllerFilter int

// Trigger controller filters match events by controller.
const (
	TriggerControllerAny TriggerControllerFilter = iota
	TriggerControllerYou
	TriggerControllerOpponent
)

// TriggerSourceFilter constrains a trigger by the source of the event.
type TriggerSourceFilter int

// Trigger source filters match events by source.
const (
	TriggerSourceAny TriggerSourceFilter = iota
	TriggerSourceSelf
	TriggerSourceAttachedPermanent
)

// TriggerSubjectObject identifies which permanent on an event is the trigger
// subject for source/controller matching. Event-specific object fields that are
// not the subject, such as EventBlockerDeclared.PermanentID for the blocker,
// continue to feed general permanent filters.
type TriggerSubjectObject int

// Trigger subject object values identify event permanent roles.
const (
	TriggerSubjectDefault TriggerSubjectObject = iota
	TriggerSubjectPermanent
	TriggerSubjectBlockedAttacker
	TriggerSubjectDamageSource
)

// TriggerPlayerFilter constrains a trigger by the affected player recorded on an event.
type TriggerPlayerFilter int

// Trigger player filters match events by affected player.
const (
	TriggerPlayerAny TriggerPlayerFilter = iota
	TriggerPlayerYou
	TriggerPlayerOpponent
	// TriggerPlayerMonarch matches an event whose affected player is the current
	// monarch ("At the beginning of the monarch's end step, ...", Archivist of
	// Gondor).
	TriggerPlayerMonarch
	// TriggerPlayerInitiative matches an event whose affected player is the
	// current initiative holder.
	TriggerPlayerInitiative
)

// AttackRecipientKind identifies what an attacker was declared against.
type AttackRecipientKind uint8

// Attack recipient values are flags so exact player-or-permanent unions remain
// representable without interpreting Oracle wording at runtime.
const (
	AttackRecipientAny    AttackRecipientKind = 0
	AttackRecipientPlayer AttackRecipientKind = 1 << (iota - 1)
	AttackRecipientPlaneswalker
	AttackRecipientBattle
)

// BlockerTriggerScope distinguishes the two CR 509.3 trigger conditions of an
// EventBlockerDeclared pattern whose subject is the blocking creature.
type BlockerTriggerScope uint8

// Blocker trigger scopes. A card definition must choose one explicitly for
// every blocker-subject EventBlockerDeclared pattern.
const (
	// BlockerTriggerUnspecified is the zero value; such a pattern matches each
	// blocked attacker.
	BlockerTriggerUnspecified BlockerTriggerScope = iota
	// BlockerTriggerOnce is "Whenever [a creature] blocks": it triggers once
	// when the creature becomes a blocking creature, even if it blocks several
	// attackers (CR 509.3a).
	BlockerTriggerOnce
	// BlockerTriggerEachBlockedCreature is "Whenever [a creature] blocks a
	// creature": it triggers once for each attacking creature the creature
	// blocks (CR 509.3b).
	BlockerTriggerEachBlockedCreature
)

// BlockedTriggerScope distinguishes the two CR 509.3 trigger conditions of an
// EventAttackerBecameBlocked pattern whose subject is the blocked attacker.
type BlockedTriggerScope uint8

// Blocked trigger scopes. A card definition must choose one explicitly for
// every attacker-subject EventAttackerBecameBlocked pattern.
const (
	// BlockedTriggerUnspecified is the zero value; such a pattern matches once
	// per attacker, like BlockedTriggerOnce.
	BlockedTriggerUnspecified BlockedTriggerScope = iota
	// BlockedTriggerOnce is "Whenever [a creature] becomes blocked": it
	// triggers once when the creature becomes a blocked creature, even if
	// several creatures block it (CR 509.3c).
	BlockedTriggerOnce
	// BlockedTriggerEachBlocker is "Whenever [a creature] becomes blocked by a
	// creature": it triggers once for each creature that blocks it
	// (CR 509.3d).
	BlockedTriggerEachBlocker
)

// TriggerPattern matches a Event for triggered-ability detection.
// Zero-valued filters are wildcards except Event, which must be set.
type TriggerPattern struct {
	Event EventKind

	Controller TriggerControllerFilter
	// CauseController constrains the controller of the spell or ability that
	// caused the event, independently from Controller's event-subject relation.
	CauseController TriggerControllerFilter
	Source          TriggerSourceFilter
	ExcludeSelf     bool
	Player          TriggerPlayerFilter

	Subject TriggerSubjectObject

	RequirePermanentTypes []types.Card
	ExcludePermanentTypes []types.Card
	RequireNonToken       bool

	// SubjectSelection is the Selection-based form of the event subject
	// permanent filters (RequirePermanentTypes/ExcludePermanentTypes and
	// RequireNonToken). It is wildcard by default; the rules matcher adapts the
	// legacy fields when it is empty, and the two forms must not both be set.
	SubjectSelection Selection

	// SubjectSelectionOrSelf widens a SubjectSelection-filtered event subject to
	// also match the ability's own source, expressing "this permanent or another
	// <Selection> you control" zone-change triggers (CR 603.2). When set, the
	// trigger fires if the event subject matches SubjectSelection or is the
	// source itself. It is only valid with a non-empty SubjectSelection,
	// Source == TriggerSourceAny, and ExcludeSelf == false.
	SubjectSelectionOrSelf bool

	// RelatedSubjectSelection matches a secondary combat permanent, such as the
	// attacker a creature blocks or the blocker that caused an attacker to
	// become blocked.
	RelatedSubjectSelection Selection

	// RequireCardTypes and ExcludeCardTypes filter spell-cast events by the
	// spell's types as chosen/cast on the stack (CR 601.2, CR 603.2).
	RequireCardTypes []types.Card
	ExcludeCardTypes []types.Card

	// CardSelection is the Selection-based form of the cast-spell card filters
	// (RequireCardTypes/ExcludeCardTypes). It is wildcard by default; the rules
	// matcher adapts the legacy fields when it is empty, and the two forms must
	// not both be set.
	CardSelection Selection

	// MatchSpellCopy widens an EventSpellCast pattern to also fire on
	// EventSpellCopied events ("Whenever you cast or copy ...", magecraft). It is
	// only valid with Event == EventSpellCast and never affects cast counts.
	MatchSpellCopy bool

	// SelfWasCast restricts an EventSpellCast pattern to the casting of the
	// ability's own source spell ("When you cast this spell", CR 601.3i). The
	// trigger fires once as the source spell is put on the stack, detected from
	// the cast spell's own card definition rather than from a battlefield
	// permanent. It is only valid with Event == EventSpellCast.
	SelfWasCast bool

	MatchFromZone bool
	FromZone      zone.Type
	MatchToZone   bool
	ToZone        zone.Type
	ExcludeToZone bool

	// ExcludeFromZone matches a zone change only when its origin is NOT FromZone,
	// expressing "put into <zone> from anywhere other than the battlefield".
	ExcludeFromZone bool

	// FromZones matches a zone change whose origin is any one of an exact set of
	// allowed source zones, expressing an origin union such as "put into exile
	// from your library and/or your graveyard" (Laelia, the Blade Reforged). When
	// non-empty, the trigger fires only when event.FromZone is one of these zones;
	// it composes with a single required destination (MatchToZone/ToZone) and with
	// one-or-more batch coalescing (OneOrMore). It is the multi-origin analog of
	// the single MatchFromZone/FromZone filter and must not be combined with
	// MatchFromZone or ExcludeFromZone. The owner scope of the origin zones ("your"
	// vs "an opponent's") is expressed through the pattern's Player filter, so this
	// field only names the zones. It is empty for every single-origin pattern,
	// leaving their output byte-for-byte unchanged. It is only valid with
	// Event == EventZoneChanged.
	FromZones []zone.Type

	MatchFaceDown bool
	FaceDown      bool

	MatchStackObjectKind bool
	StackObjectKind      StackObjectKind

	DamageRecipient            DamageRecipientKind
	DamageRecipientCombatState CombatStateFilter
	DamageRecipientTypes       []types.Card

	// DamageRecipientSelection is the Selection-based form of
	// DamageRecipientTypes. The two forms must not both be set.
	DamageRecipientSelection Selection
	// DamageRecipientIsSource restricts damage to the ability's source.
	DamageRecipientIsSource bool
	// DamageSourceSelection restricts the permanent that dealt damage.
	DamageSourceSelection Selection

	// DamageSourceSelectionOrSelf widens a combat-damage source filter to also
	// match the ability's own source, expressing "this creature or another
	// <Selection> you control deals combat damage" and "this creature or
	// equipped creature deals combat damage". When set, the trigger fires if the
	// damage source matches DamageSourceSelection (or, for an attached-permanent
	// source filter, the attached permanent) or is the source itself. It is only
	// valid on an EventDamageDealt pattern with either Source == TriggerSourceAny
	// and a non-empty DamageSourceSelection, or Source == TriggerSourceAttachedPermanent.
	DamageSourceSelectionOrSelf bool
	// DamageSourceWasEnchanted requires EventDamageDealt's source to have had one
	// or more Aura permanents attached when the event occurred.
	DamageSourceWasEnchanted bool

	// DamageSourceCaptured restricts an EventDamageDealt pattern to combat damage
	// dealt by a specific permanent captured when the trigger was created, rather
	// than by a static filter. It is only meaningful on an event-based delayed
	// trigger whose DelayedTriggerDef carries a DamageSourceObject reference; the
	// delayed-trigger matcher resolves that reference at schedule time and
	// enforces the captured object identity. It must not be combined with a
	// Source filter, Subject, or DamageSourceSelection.
	DamageSourceCaptured bool

	// AttackRecipient restricts attacker-declared events by what was attacked.
	AttackRecipient AttackRecipientKind
	// AttackRecipientSelection restricts attacked planeswalkers and battles.
	AttackRecipientSelection Selection

	// AttackAlone restricts an EventAttackerDeclared trigger to a creature that
	// attacks alone, i.e. the only attacking creature in the combat ("attacks
	// alone", CR 508). It is only valid with Event == EventAttackerDeclared.
	AttackAlone bool
	// AttackerCaptured restricts an EventAttackerDeclared pattern to the specific
	// attacker captured when the trigger was created, rather than by a static
	// source filter. It is the attack analog of DamageSourceCaptured: it is only
	// meaningful on an event-based delayed trigger whose DelayedTriggerDef carries
	// a CapturedAttackerObject reference; the delayed-trigger matcher resolves
	// that reference at schedule time and enforces the captured attacker identity
	// ("... target creature ... Whenever that creature attacks the monarch this
	// turn, ..."). It must not be combined with a Source filter or Subject.
	AttackerCaptured bool
	// DyingObjectCaptured restricts an EventPermanentDied pattern to the specific
	// permanent captured when the trigger was created, rather than by a static
	// source filter. It is the death analog of DamageSourceCaptured and
	// AttackerCaptured: it is only meaningful on an event-based delayed trigger
	// whose DelayedTriggerDef carries a CapturedDyingObject reference; the
	// delayed-trigger matcher resolves that reference at schedule time and
	// enforces the captured dying permanent's identity ("... target creature an
	// opponent controls ... When the creature an opponent controls dies this
	// turn, ..."). It must not be combined with a Source filter, Subject, or any
	// dying-subject characteristic or controller filter: the captured object
	// still matches after it changes characteristics (CR 603.7c), so a creature
	// that stopped being a creature still "dies" (CR 700.4).
	DyingObjectCaptured bool
	// AttackerCountAtLeast restricts a controller-scoped EventAttackerDeclared
	// trigger to combats where at least this many creatures are attacking
	// ("attack with two or more creatures"). Zero imposes no minimum; a positive
	// value is only valid with Event == EventAttackerDeclared and OneOrMore.
	AttackerCountAtLeast int

	// RequireCombatDamage restricts damage triggers to combat damage events.
	RequireCombatDamage bool
	// RequireNonCombatDamage restricts damage triggers to noncombat damage events.
	RequireNonCombatDamage bool

	SpellTargetsSource bool
	SpellTargetAllow   TargetAllow
	// SpellTargetPattern restricts a spell-cast trigger to spells whose targets
	// match this permanent/card Selection ("a spell that targets a creature you
	// don't control"). It is matched through the canonical Selection matcher.
	SpellTargetPattern opt.V[Selection]
	RequireKickerPaid  bool
	RequireHistoric    bool
	// RequireClashWon restricts an EventClashed trigger to clashes the
	// clashing player won ("whenever you clash and win", CR 701.30d).
	RequireClashWon bool
	// ExcludeManaAbility is required for EventAbilityActivated patterns until
	// payment-time mana activations join the authoritative event stream.
	ExcludeManaAbility bool
	// PlayerEventOrdinalThisTurn restricts a player event to its occurrence
	// number during the current turn. Zero does not restrict the event.
	PlayerEventOrdinalThisTurn int

	// ExcludeFirstDrawInDrawStep skips an EventCardDrawn that is the drawing
	// player's first draw during their own draw step ("except the first one they
	// draw in each of their draw steps", Orcish Bowmasters, Xyris). It is only
	// valid with Event == EventCardDrawn.
	ExcludeFirstDrawInDrawStep bool

	// OneOrMore coalesces matching events that happened as one batch into one
	// trigger. The first matching event is retained as TriggerEvent. Without a
	// per-player or per-target scope below, one simultaneous cohort is one
	// occurrence even when several players acted in it.
	OneOrMore bool
	// OneOrMorePerPlayer coalesces a one-or-more batch separately for each
	// player who performed the action (the event's Player). When an effect makes
	// several players discard at once ("Each player discards a card."), the
	// discards share one cohort, yet "Whenever a player discards one or more
	// cards" (Tinybones, Pocket Nuisance) triggers once per discarding player
	// because each player's discard is its own occurrence (CR 603.2c). It is
	// only valid with OneOrMore and Event == EventCardDiscarded.
	OneOrMorePerPlayer bool
	// OneOrMorePerAttackTarget coalesces attack events separately for each
	// attacked player, planeswalker, or battle.
	OneOrMorePerAttackTarget bool
	// OneOrMorePerDamagedPlayer coalesces combat-damage events separately for
	// each damaged player, so a "one or more <sources> deal combat damage to a
	// player" batch fires once per distinct player who took damage. Without it a
	// one-or-more combat-damage batch would coalesce every simultaneous
	// combat-damage event into a single trigger regardless of damaged player
	// (Quartzwood Crasher).
	OneOrMorePerDamagedPlayer bool

	// MatchCounterKind restricts EventCountersAdded triggers to a specific
	// counter type. When false, any counter kind satisfies the pattern.
	MatchCounterKind bool
	CounterKind      counter.Kind

	// CounterThreshold, when positive, restricts an EventCountersAdded trigger to
	// the placement that brings the subject's running total of CounterKind
	// counters up to CounterThreshold ("the twelfth hour counter is put on this
	// artifact", Midnight Clock). The trigger fires once as the total crosses or
	// reaches CounterThreshold (previous total below it, new total at or above
	// it), so re-adding after removal can fire it again but further placements
	// while already at or above it do not (CR 122, the threshold wording). Zero
	// imposes no threshold.
	CounterThreshold int

	// Step filters EventBeginningOfStep triggers such as "At the beginning of
	// your upkeep" (CR 603.6c).
	Step Step
	// StepPlayerSourceAttachedSelection matches a step whose active player
	// controls the permanent the ability source is attached to.
	StepPlayerSourceAttachedSelection Selection

	// StepPlayerIsSourceEnchantedPlayer matches an EventBeginningOfStep whose
	// active (step) player is the player the ability's source Aura is attached to
	// ("At the beginning of enchanted player's ... upkeep", Paradox Haze). It is
	// the player-attached counterpart of StepPlayerSourceAttachedSelection, which
	// matches a permanent-attached Aura's controller; this one reads the source's
	// AttachedToPlayer directly and so tracks control changes of the Aura and the
	// current enchanted player. It is only valid with Event == EventBeginningOfStep.
	StepPlayerIsSourceEnchantedPlayer bool

	// FirstUpkeepStepEachTurn restricts an upkeep EventBeginningOfStep trigger to
	// the turn's first upkeep step ("first upkeep each turn", Paradox Haze). It is
	// evaluated against TurnState.UpkeepStepsThisTurn, matching only while that
	// count is 1, so an additional upkeep step (which increments the count) does
	// not re-fire the trigger. It is only valid with Event == EventBeginningOfStep
	// and Step == StepUpkeep.
	FirstUpkeepStepEachTurn bool

	// RequireTappedForMana restricts an EventPermanentTapped trigger to taps that
	// paid a mana ability's cost ("is tapped for mana"), CR 106.11a / 605.
	RequireTappedForMana bool

	// RequireProducedManaColor restricts a RequireTappedForMana trigger to taps
	// whose produced mana included this type ("tap a permanent for {C}" requires
	// colorless). It is empty for the unrestricted "for mana" wording, which
	// matches a tap producing any type. It is checked against the triggering
	// event's ProducedManaColors.
	RequireProducedManaColor mana.Color

	// RequireProducedManaColorFromEntryChoice restricts a RequireTappedForMana
	// trigger to taps whose produced mana included the source permanent's
	// entry-time chosen color ("a land's ability causes you to add ... mana of
	// the chosen color" — Caged Sun). The color is resolved at match time from
	// the source's EntryColorChoiceKey choice and checked against the triggering
	// event's ProducedManaColors.
	RequireProducedManaColorFromEntryChoice bool

	// RequireManaProducedByLand restricts an EventManaProduced trigger to mana
	// added by a land's ability ("Whenever a land's ability causes you to add
	// ... mana" — Caged Sun). It is checked against the event's ManaSourceIsLand
	// flag, which is captured as last-known information so a sacrifice-for-mana
	// land still matches after it has left the battlefield. It is only meaningful
	// on an EventManaProduced pattern.
	RequireManaProducedByLand bool

	// UnionEvent joins a second event kind to Event under the pattern's shared
	// subject and player filters, expressing "Whenever you create or sacrifice a
	// token" (CR 603.2). When set, the trigger fires if the event kind equals
	// Event or UnionEvent. It is EventUnknown for single-event patterns.
	UnionEvent EventKind

	// AttackComparison filters EventAttackerDeclared using live player totals.
	AttackComparison opt.V[AttackPlayerComparison]

	// AttackedPlayerIsSourceEnchantedPlayer restricts an EventAttackerDeclared
	// trigger to attacks against the player the ability's source Aura is attached
	// to ("Whenever enchanted player is attacked", Curse of Opulence). A player
	// "is attacked" only by an attack declared against the player themselves, so
	// attacks against that player's planeswalkers or battles do not qualify
	// (CR 508.1). The triggering attacker is any creature, so the pattern keeps
	// the default (any) Source filter; combined with OneOrMore it fires once per
	// combat regardless of how many creatures attack the enchanted player. It is
	// only valid with Event == EventAttackerDeclared.
	AttackedPlayerIsSourceEnchantedPlayer bool

	// AttacksWithGreaterPowerCreature restricts an EventAttackerDeclared trigger
	// to combats where another creature with power greater than the ability's
	// source is also attacking ("attacks with another creature with greater
	// power", training CR 702.150). It is only valid with
	// Event == EventAttackerDeclared and Source == TriggerSourceSelf.
	AttacksWithGreaterPowerCreature bool

	// AttacksDifferentPlayerThanAnother restricts an EventAttackerDeclared trigger
	// to combats where the ability's source and at least one other attacking
	// creature attack different players ("this creature and another creature
	// attack different players", Canal Courier). The source must be attacking; the
	// comparison is against every other attacker's defending player. It is only
	// valid with Event == EventAttackerDeclared and Source == TriggerSourceSelf.
	AttacksDifferentPlayerThanAnother bool

	// AttackWhileSaddled restricts an EventAttackerDeclared trigger to combats
	// where the ability's source is saddled ("attacks while saddled", saddle
	// CR 702.166). It is only valid with Event == EventAttackerDeclared.
	AttackWhileSaddled bool

	// BlockerScope chooses how often an EventBlockerDeclared trigger (Event or
	// UnionEvent) whose subject is the blocker fires: once per blocking
	// creature ("blocks", CR 509.3a) or once per blocked attacker ("blocks a
	// creature", CR 509.3b). It must be unspecified for a blocked-attacker
	// subject ("becomes blocked by a creature", CR 509.3d).
	BlockerScope BlockerTriggerScope

	// BlockedScope chooses how often an EventAttackerBecameBlocked trigger
	// (Event or UnionEvent) whose subject is the blocked attacker fires: once
	// per attacker ("becomes blocked", CR 509.3c) or once per blocking
	// creature ("becomes blocked by a creature", CR 509.3d).
	BlockedScope BlockedTriggerScope

	// AttacksAlongsideSelection restricts an EventAttackerDeclared trigger to
	// combats where the ability's source is attacking and at least
	// AttacksAlongsideCount other attacking creatures match this Selection
	// ("Whenever this creature and at least one Human attack", Goldbug). The
	// count excludes the source itself. It is only valid with
	// Event == EventAttackerDeclared and Source == TriggerSourceSelf, and only
	// when AttacksAlongsideCount is positive.
	AttacksAlongsideSelection Selection
	// AttacksAlongsideCount is the minimum number of other attacking creatures
	// matching AttacksAlongsideSelection. Zero disables the restriction.
	AttacksAlongsideCount int

	// CastDuringTurn restricts a player event by the active player. It supports
	// controller-relative timing and the triggering player's own turn.
	CastDuringTurn TriggerTurnRelation

	// ClassBecameLevel restricts an EventClassLevelGained trigger to the level
	// the Class became ("When this Class becomes level N"). Zero imposes no
	// restriction; a positive value is only valid with
	// Event == EventClassLevelGained and Source == TriggerSourceSelf.
	ClassBecameLevel int

	// DyingDamagedBySource restricts an EventPermanentDied trigger to a permanent
	// that was dealt damage by the ability's own source earlier this turn
	// ("Whenever a creature dealt damage by this creature this turn dies",
	// CR 603.2). The rules layer scans the current turn's damage events for one
	// whose source is this ability's source and whose damaged permanent is the
	// dying permanent. It is only valid with Event == EventPermanentDied.
	DyingDamagedBySource bool

	// PlaysLinkedExileCard matches an EventCardPlayedFromExile whose played card
	// belongs to this source's linked-exile pool named by this key ("Whenever a
	// player plays a card exiled with this", Prowl, Stoic Strategist). The pool is
	// keyed by the trigger source's card identity and this link key, matching how
	// the source's ExilePermanentForPlay published the exiled cards. It is empty
	// for every other pattern; a non-empty value is only valid with
	// Event == EventCardPlayedFromExile.
	PlaysLinkedExileCard LinkedKey

	// SpellSharesWithLinkedExiledCard restricts an EventSpellCast pattern to
	// spells that share a characteristic with a card still in exile in the
	// source permanent's CR 607 linked producer channel ("Whenever a player casts
	// a spell that shares a color or mana value with the exiled card", Thought
	// Prison). It is part of the trigger event (CR 603.2), so no ability
	// triggers when there is no such card. It is zero for every other pattern.
	SpellSharesWithLinkedExiledCard LinkedExiledCardComparison
}

// LinkedExiledCardComparison compares a cast spell, as it was cast on the
// stack, with each face-up card still in exile in the trigger source's linked
// producer channel, read with that card's current characteristics in exile
// (a split card's halves combined, CR 709.4). The spell matches when any enabled comparison holds for any such card.
type LinkedExiledCardComparison struct {
	// Producer names the declared linked producer channel on this card.
	Producer LinkedProducerKey
	// SharesColor matches a spell that has at least one color the exiled card has.
	SharesColor bool
	// SameManaValue matches a spell whose mana value equals the exiled card's.
	SameManaValue bool
}

// Empty reports whether the comparison imposes no restriction.
func (c LinkedExiledCardComparison) Empty() bool {
	return c == LinkedExiledCardComparison{}
}

// TriggerTurnRelation restricts a trigger by whose turn the triggering event
// occurred on, relative to the ability's controller.
type TriggerTurnRelation int

const (
	// TriggerTurnAny imposes no turn restriction.
	TriggerTurnAny TriggerTurnRelation = iota
	// TriggerTurnYours restricts to the controller's own turn ("during your
	// turn").
	TriggerTurnYours
	// TriggerTurnNotYours restricts to a turn that is not the controller's
	// ("during an opponent's turn").
	TriggerTurnNotYours
	// TriggerTurnEventPlayer restricts to the triggering player's own turn
	// ("a player ... during their turn").
	TriggerTurnEventPlayer
)

// TimingRestriction constrains when an activated ability can be used.
type TimingRestriction int

const (
	// NoTimingRestriction means the ability can be activated at instant speed.
	NoTimingRestriction TimingRestriction = iota

	// SorceryOnly means "activate only as a sorcery" (CR 113.6e).
	SorceryOnly

	// OncePerTurn means "activate only once each turn.".
	OncePerTurn

	// SorceryOncePerTurn combines both restrictions.
	SorceryOncePerTurn

	// DuringCombat means "activate only during combat.".
	DuringCombat

	// DuringUpkeep means "activate only during your upkeep.".
	DuringUpkeep

	// DuringYourTurn means "activate only during your turn." (CR 113.6).
	// The ability may be activated at any time the player has priority during
	// any phase or step of their own turn.
	DuringYourTurn

	// DuringYourTurnBeforeAttackers means "activate only during your turn, before
	// attackers are declared." (the Portal precombat cycle, e.g. Stern Marshal).
	// The ability may be activated only while its controller is the active player
	// and the turn has not yet reached the declare-attackers step: during the
	// beginning phase, the precombat main phase, or the beginning-of-combat step.
	DuringYourTurnBeforeAttackers
)

// EffectResultAmountKind identifies which numeric result an effect records for
// later linked "that much" or X instructions.
type EffectResultAmountKind int

// Effect result amount values select stored numeric results.
const (
	EffectResultAmountDefault EffectResultAmountKind = iota
	EffectResultAmountExcessDamage
)

// CounterSourceKind identifies where an effect reads counters from.
type CounterSourceKind int

// Counter source values identify where counter-moving effects read counters.
const (
	CounterSourceNone CounterSourceKind = iota

	// CounterSourceTarget reads counters from another chosen target.
	CounterSourceTarget

	// CounterSourceEventPermanent reads counters from the event permanent that
	// caused a triggered ability to trigger. If that permanent has left the
	// battlefield, mtg/rules reads its last-known information.
	CounterSourceEventPermanent

	// CounterSourceSelf reads counters from the source permanent of the effect
	// itself ("Move a +1/+1 counter from this creature onto target creature.").
	CounterSourceSelf
)

// CounterSourceSpec describes the source object for counter-moving effects.
type CounterSourceSpec struct {
	Kind   CounterSourceKind
	Object ObjectReference
}

// TokenCopySource identifies what object/card supplies copiable values for a
// token-copy effect.
type TokenCopySource int

// Token copy source values identify what supplies copiable values.
const (
	TokenCopySourceNone TokenCopySource = iota
	TokenCopySourceObject
	TokenCopySourceSourceCard
	// TokenCopySourceEachInGroup copies each member of Group in turn, creating
	// one token per matched permanent ("For each token you control, create a
	// token that's a copy of that permanent." — Second Harvest). It is the only
	// source that reads Group; the others read Object or the source card.
	TokenCopySourceEachInGroup
	// TokenCopySourceChosenFromTriggerBatch copies one permanent chosen by the
	// controller from the set of permanents that triggered the resolving ability
	// ("create a token that's a copy of one of them." on a "Whenever one or more
	// ... enter" trigger, Twilight Diviner). The candidate set is the resolving
	// ability's triggering event batch filtered by its own trigger pattern; it
	// reads neither Object nor Group.
	TokenCopySourceChosenFromTriggerBatch
	// TokenCopySourceChosenControlledCreatureToken implements populate: the
	// controller chooses a creature token they control to copy.
	TokenCopySourceChosenControlledCreatureToken
	// TokenCopySourceChosenFromGroup copies one permanent the resolving
	// controller chooses from Group.
	TokenCopySourceChosenFromGroup
	// TokenCopySourceLinkedExiledCard copies the card currently in exile under
	// LinkID for the resolving source permanent's object-scoped linked group.
	TokenCopySourceLinkedExiledCard
)

// TokenCopySpec describes a token that starts as a copy of another object/card,
// then applies explicit copy-modifying exceptions such as Eternalize's color,
// type, power/toughness, and mana-cost overrides.
type TokenCopySpec struct {
	Source TokenCopySource
	Object ObjectReference
	LinkID LinkedKey

	SetName       string
	SetColors     []color.Color
	SetTypes      []types.Card
	SetSubtypes   []types.Sub
	SetPower      opt.V[PT]
	SetToughness  opt.V[PT]
	NoManaCost    bool
	NoPrintedText bool

	// HalvePowerToughnessRoundUp sets each created copy's power and toughness to
	// half the copied object's last-known actual power and toughness, each
	// rounded up ("except their power is half that creature's power and their
	// toughness is half that creature's toughness. Round up each time." — Saw in
	// Half). It is meaningful only when Source is TokenCopySourceObject; the copy
	// build reads the referenced object's live or last-known-information power and
	// toughness (CR 608.2h) and fixes the copy to the halved values, in place of
	// an explicit SetPower/SetToughness.
	HalvePowerToughnessRoundUp bool

	// SetNotLegendary drops the Legendary supertype from the copy ("except the
	// token isn't legendary"), so a copy of a legendary permanent does not force
	// the legend rule on its original.
	SetNotLegendary bool
	// AddColors, AddTypes, and AddSubtypes grant additional colors, card types,
	// and subtypes on top of the copied characteristics, modeling the
	// characteristic-overriding copy exception "except it's a <N/N> <color>
	// <subtype> <type> in addition to its other [colors and] types" (Saheeli's
	// Artistry, Urza, Prince of Kroog, Ratadrabik of Urborg). They append to the
	// copied values rather than replacing them, in contrast to the Set* fields.
	AddColors   []color.Color
	AddTypes    []types.Card
	AddSubtypes []types.Sub
	// AddKeywords adds keyword abilities as part of the copying process ("except
	// it has haste", Kiki-Jiki, Mirror-Breaker). Per CR 707.9a they become part
	// of the token's copiable values, so a later copy of the token has them too.
	// A separate sentence such as "It gains haste" or "That token gains haste"
	// is not a copy exception: model it as an ApplyContinuous layer-6 effect on
	// the PublishLinked tokens (LinkedObjectsGroup) so it stays non-copiable
	// (CR 707.2) and applies to every token actually created.
	AddKeywords []Keyword
	// Group is copied member-by-member when Source is
	// TokenCopySourceEachInGroup, or supplies the candidates for
	// TokenCopySourceChosenFromGroup. It is nil for every other source. It is
	// held by pointer so the embedded GroupReference does not inflate the heavily
	// value-passed TokenCopySpec past the by-value size budget.
	Group *GroupReference
}

// EternalizeActivatedBody builds the ActivatedAbilityBody for the Eternalize
// keyword. Use this in CardFace.ActivatedAbilities with categorized fields.
func EternalizeActivatedBody(manaCost cost.Mana, creatureSubtypes ...types.Sub) ActivatedAbility {
	tokenSubtypes := make([]types.Sub, 0, len(creatureSubtypes)+1)
	tokenSubtypes = append(tokenSubtypes, types.Zombie)
	tokenSubtypes = append(tokenSubtypes, creatureSubtypes...)
	return ActivatedAbility{
		Text:           "Eternalize " + manaCost.String(),
		ManaCost:       opt.Val(append(cost.Mana(nil), manaCost...)),
		ZoneOfFunction: zone.Graveyard,
		Timing:         SorceryOnly,
		AdditionalCosts: []cost.Additional{{
			Kind: cost.AdditionalExileSource,
			Text: "Exile this card from your graveyard",
		}},
		Content: Mode{Sequence: []Instruction{{
			Primitive: CreateToken{
				Amount: Fixed(1),
				Source: TokenCopyOf(TokenCopySpec{
					Source:       TokenCopySourceSourceCard,
					SetColors:    []color.Color{color.Black},
					SetSubtypes:  tokenSubtypes,
					SetPower:     opt.Val(PT{Value: 4}),
					SetToughness: opt.Val(PT{Value: 4}),
					NoManaCost:   true,
				}),
			},
		}}}.Ability(),

		KeywordAbilities: []KeywordAbility{SimpleKeyword{Kind: Eternalize}},
	}
}

// EncoreActivatedBody builds the graveyard-activated ability for the Encore
// keyword (CR 702.141a): "Encore <cost> (<cost>, Exile this card from your
// graveyard: For each opponent, create a token copy that attacks that opponent
// this turn if able. They gain haste. Sacrifice them at the beginning of the
// next end step. Activate only as a sorcery.)" Each token copy is bound to its
// own opponent's attack requirement. The granted haste is a separate layer-6
// effect on the created cohort, so it is not part of the tokens' copiable
// values (CR 707.2), and one delayed trigger sacrifices the whole cohort at the
// beginning of the next end step (CR 603.7).
func EncoreActivatedBody(manaCost cost.Mana) ActivatedAbility {
	const tokens LinkedKey = "encore-tokens"
	return ActivatedAbility{
		Text:           "Encore " + manaCost.String(),
		ManaCost:       opt.Val(append(cost.Mana(nil), manaCost...)),
		ZoneOfFunction: zone.Graveyard,
		Timing:         SorceryOnly,
		AdditionalCosts: []cost.Additional{{
			Kind: cost.AdditionalExileSource,
			Text: "Exile this card from your graveyard",
		}},
		Content: Mode{Sequence: []Instruction{
			{
				Primitive: CreateToken{
					Amount:                         Fixed(1),
					Source:                         TokenCopyOf(TokenCopySpec{Source: TokenCopySourceSourceCard}),
					MustAttackEachOpponentThisTurn: true,
					PublishLinked:                  tokens,
				},
				LocalProducts: LocalProducts{Links: []LinkedKey{tokens}},
			},
			{
				Primitive: ApplyContinuous{ContinuousEffects: []ContinuousEffect{{
					Group:       LinkedObjectsGroup(tokens),
					Layer:       LayerAbility,
					AddKeywords: []Keyword{Haste},
				}}},
			},
			{
				Primitive: CreateDelayedTrigger{Trigger: DelayedTriggerDef{
					Text:                "Sacrifice them at the beginning of the next end step.",
					Timing:              DelayedAtBeginningOfNextEndStep,
					CapturedObjectGroup: opt.Val(LinkedObjectReference(string(tokens))),
					Content: Mode{Sequence: []Instruction{{
						Primitive: Sacrifice{Group: CapturedObjectsGroup()},
					}}}.Ability(),
				}},
			},
		}}.Ability(),
	}
}

// EmbalmActivatedBody builds the ActivatedAbilityBody for the Embalm keyword.
// Like Eternalize, it exiles the card from its owner's graveyard at sorcery
// speed to create a token copy, except the token is white, gains the Zombie
// creature type, and has no mana cost. Unlike Eternalize it keeps the card's
// printed power and toughness. Use this in CardFace.ActivatedAbilities with
// categorized fields.
func EmbalmActivatedBody(manaCost cost.Mana, creatureSubtypes ...types.Sub) ActivatedAbility {
	tokenSubtypes := make([]types.Sub, 0, len(creatureSubtypes)+1)
	tokenSubtypes = append(tokenSubtypes, types.Zombie)
	tokenSubtypes = append(tokenSubtypes, creatureSubtypes...)
	return ActivatedAbility{
		Text:           "Embalm " + manaCost.String(),
		ManaCost:       opt.Val(append(cost.Mana(nil), manaCost...)),
		ZoneOfFunction: zone.Graveyard,
		Timing:         SorceryOnly,
		AdditionalCosts: []cost.Additional{{
			Kind: cost.AdditionalExileSource,
			Text: "Exile this card from your graveyard",
		}},
		Content: Mode{Sequence: []Instruction{{
			Primitive: CreateToken{
				Amount: Fixed(1),
				Source: TokenCopyOf(TokenCopySpec{
					Source:      TokenCopySourceSourceCard,
					SetColors:   []color.Color{color.White},
					SetSubtypes: tokenSubtypes,
					NoManaCost:  true,
				}),
			},
		}}}.Ability(),

		KeywordAbilities: []KeywordAbility{SimpleKeyword{Kind: Embalm}},
	}
}

// ScavengeActivatedAbility builds the canonical graveyard-activated ability for
// the Scavenge keyword (CR 702.94): exile this card from your graveyard at
// sorcery speed to put a number of +1/+1 counters equal to this card's power on
// target creature.
func ScavengeActivatedAbility(manaCost cost.Mana) ActivatedAbility {
	return ActivatedAbility{
		Text:           "Scavenge " + manaCost.String(),
		ManaCost:       opt.Val(append(cost.Mana(nil), manaCost...)),
		ZoneOfFunction: zone.Graveyard,
		Timing:         SorceryOnly,
		AdditionalCosts: []cost.Additional{{
			Kind: cost.AdditionalExileSource,
			Text: "Exile this card from your graveyard",
		}},
		Content: Mode{
			Targets: []TargetSpec{{
				MinTargets: 1,
				MaxTargets: 1,
				Constraint: "target creature",
				Allow:      TargetAllowPermanent,
				Selection:  opt.Val(Selection{RequiredTypesAny: []types.Card{types.Creature}}),
			}},
			Sequence: []Instruction{{
				Primitive: AddCounter{
					Amount: Dynamic(DynamicAmount{
						Kind: DynamicAmountSourceCardPower,
					}),
					Object:      TargetPermanentReference(0),
					CounterKind: counter.PlusOnePlusOne,
				},
			}},
		}.Ability(),
		KeywordAbilities: []KeywordAbility{ScavengeKeyword{Cost: append(cost.Mana(nil), manaCost...)}},
	}
}

// UnearthActivatedAbility builds the canonical graveyard-activated ability for
// the Unearth keyword (CR 702.83): while this card is in its owner's graveyard,
// "{cost}: Return this card from your graveyard to the battlefield. It gains
// haste. Exile it at the beginning of the next end step or if it would leave the
// battlefield. Unearth only as a sorcery." The ability returns the source card
// to the battlefield under its controller, grants it haste while it remains
// there, schedules a delayed end-step trigger that exiles it, and binds a
// leave-the-battlefield exile replacement (CR 614.1a) to that returned object.
// Both exile clauses follow only the permanent this resolution returned
// (CR 400.7) and are gated on the return actually happening: if the card
// already left the graveyard the ability does nothing, creating neither the
// delayed trigger nor the replacement (Scrapwork Cohort ruling), and the
// replacement does not follow the card to a later incarnation.
func UnearthActivatedAbility(manaCost cost.Mana) ActivatedAbility {
	returned := LinkedKey("unearth-returned")
	const returnResult ResultKey = "unearth-returned"
	returnedGate := opt.Val(InstructionResultGate{Key: returnResult, Succeeded: TriTrue})
	return ActivatedAbility{
		Text:           "Unearth " + manaCost.String(),
		ManaCost:       opt.Val(append(cost.Mana(nil), manaCost...)),
		ZoneOfFunction: zone.Graveyard,
		Timing:         SorceryOnly,
		Content: Mode{Sequence: []Instruction{
			{
				Primitive: PutOnBattlefield{
					Source:    CardBattlefieldSource(CardReference{Kind: CardReferenceSource}),
					Recipient: opt.Val(ControllerReference()),
					ContinuousEffects: []ContinuousEffect{{
						Layer:          LayerAbility,
						AffectedSource: true,
						AddKeywords:    []Keyword{Haste},
					}},
					PublishLinked: returned,
				},
				LocalProducts: LocalProducts{Links: []LinkedKey{returned}},
				PublishResult: returnResult,
			},
			{
				ResultGate: returnedGate,
				Primitive: CreateDelayedTrigger{Trigger: DelayedTriggerDef{
					Text:   "Exile it at the beginning of the next end step.",
					Timing: DelayedAtBeginningOfNextEndStep,
					Content: Mode{Sequence: []Instruction{{
						Primitive: MovePermanent{Object: CapturedObjectReference(), Destination: zone.Exile},
					}}}.Ability(),
					CapturedObject: opt.Val(LinkedObjectReference(string(returned))),
				}},
			},
			{
				ResultGate: returnedGate,
				Primitive: CreateReplacement{
					Replacement: &ReplacementEffect{
						Description:   "Unearth: exile it instead of putting it anywhere else",
						Duration:      DurationPermanent,
						MatchEvent:    EventZoneChanged,
						MatchFromZone: true,
						FromZone:      zone.Battlefield,
						ReplaceToZone: zone.Exile,
					},
					Duration: DurationPermanent,
					Object:   LinkedObjectReference(string(returned)),
				},
			},
		}}.Ability(),
		KeywordAbilities: []KeywordAbility{UnearthKeyword{Cost: append(cost.Mana(nil), manaCost...)}},
	}
}

// SearchSpec describes a deterministic library-search slice. The rules
// implementation supports library -> hand and library -> battlefield templates
// with common type, supertype, and subtype filters.
type SearchSpec struct {
	SourceZone  zone.Type
	Destination zone.Type
	// DestinationPosition is required when Destination is an ordered zone. The
	// runtime currently supports only putting one found card on top of its
	// owner's library after shuffling.
	DestinationPosition SearchPosition
	// FailToFindPolicy controls whether the searching player may choose no card
	// when matching cards exist. Qualified hidden-zone searches may fail to find;
	// an unrestricted exact-count face-up exile search must find the required
	// number (or all available), as must an unrestricted singular search.
	FailToFindPolicy SearchFailToFindPolicy

	// Filter is the canonical predicate every matched library card must satisfy.
	// It carries the search's card-type, permanent-card, supertype, subtype,
	// color, mana-value, power, and toughness riders as a single game.Selection,
	// matched against a card in its library zone. An empty Filter matches every
	// library card (a plain "search your library for a card" tutor). The
	// dedicated MaxManaValueFromX and Name fields below carry the riders no
	// fixed Selection field can express.
	Filter Selection

	// MaxManaValueFromX, when true, restricts matches to cards whose mana value
	// is less than or equal to the spell's chosen {X}, modeling the "with mana
	// value X or less" rider on an X-cost library-search tutor (Green Sun's
	// Zenith, Chord of Calling, Wargate). The bound is resolved from the
	// resolving stack object's X as the search runs, so it is mutually exclusive
	// with a fixed Filter.ManaValue bound.
	MaxManaValueFromX bool

	// MaxManaValueFromSacrificedCost, when present, restricts matches to cards
	// whose mana value is less than or equal to the mana value of the creature
	// sacrificed to pay the resolving spell's additional cost, plus the fixed
	// addend it holds, modeling the "with mana value X or less, where X is N plus
	// the sacrificed creature's mana value" rider (Eldritch Evolution). The bound
	// is resolved from the sacrificed creature's last-known mana value as the
	// search runs, so it is mutually exclusive with a fixed Filter.ManaValue
	// bound and with MaxManaValueFromX.
	MaxManaValueFromSacrificedCost opt.V[int]

	Reveal       bool
	EntersTapped bool

	// RevealOnly, when true, makes the search find and reveal matching
	// cards but leave them in the library with no destination move. Authored
	// programs receive local revealed handles; legacy PublishLinked searches let
	// a following ConditionalDestinationPlace route the single found card.
	// It backs the search half of "Search your library for a Plains
	// card and reveal it. ... you may put that card onto the battlefield ..."
	// (Scholar of New Horizons), where the placement and the closing shuffle are
	// separate instructions. RevealOnly requires Destination zone.None, Reveal
	// true, a single searching player, and no split destination, tapped entry, or
	// controller rider.
	RevealOnly bool

	// SplitDestination, when present, makes the search distribute the found
	// cards across two distinct single-card destination slots instead of sending
	// every found card to Destination. The primary slot is (Destination,
	// EntersTapped); SplitDestination is the secondary slot. At most two cards
	// may be found. When two are found, the searching player assigns one card to
	// each slot; when only one is found, the searching player chooses which slot
	// it fills (CR 701.19; Cultivate, Kodama's Reach). It is meaningful only when
	// both slots are a Hand or Battlefield destination.
	SplitDestination opt.V[SearchDestination]

	// SharedSubtype, when true, requires every card found by a multi-card search
	// to share at least one subtype with each other found card, modeling the
	// "that share a land type" correlation rider on Myriad Landscape's "up to two
	// basic land cards" search. The search-choice machinery enforces the
	// correlation while the cards are chosen, preventing an illegal pair rather
	// than finding two cards and silently dropping one (CR 701.19). Finding zero
	// or one card satisfies it vacuously. It is meaningful only when more than
	// one card may be found and the matched cards carry subtypes.
	SharedSubtype bool

	// DifferentNames, when true, requires every card found by a multi-card search
	// to have a name distinct from each other found card, modeling the "with
	// different names" correlation rider ("up to three Aura cards with different
	// names", Three Dreams; "up to two creature cards with different names",
	// Shared Summons). The search-choice machinery enforces it while the cards are
	// chosen, only offering cards whose name is not already chosen, so a
	// duplicate-name set can never be assembled rather than being found and
	// silently dropped (CR 701.19). Finding zero or one card satisfies it
	// vacuously. It is meaningful only when more than one card may be found.
	DifferentNames bool

	// Name, when non-empty, restricts matches to cards whose name equals it,
	// modeling a "card named <Name>" library search (Daru Cavalier, Trustworthy
	// Scout, Embermage Goblin). It composes with the other filters but in
	// practice stands alone on a plain "card named X" tutor.
	Name string
	// NameFromChoice restricts matches to the name captured by a prior resolution
	// choice in the same instruction sequence.
	NameFromChoice ChoiceKey

	// SlotFilters, when non-empty, makes the search find one card matching each
	// per-slot filter in source order instead of applying the single Filter to
	// every found card, modeling a heterogeneous multi-slot search ("a Forest
	// card and a Plains card", Krosan Verge). Each found card enters the single
	// shared Destination (with EntersTapped); the searching player makes one
	// optional dependent choice per slot, finding at most one card per slot and
	// never assigning a card to two slots. It is meaningful only when Filter is
	// empty, the destination is a single non-split Hand or Battlefield slot, and
	// Amount equals len(SlotFilters); it is mutually exclusive with
	// SplitDestination, SharedSubtype, RevealOnly, MaxManaValueFromX, and Name.
	SlotFilters []Selection

	// AlsoGraveyard, when true, extends the library search to also consider the
	// searching player's graveyard, modeling the "search your library and/or
	// graveyard for a card named X, reveal it, and put it into your hand. If you
	// search your library this way, shuffle." planeswalker-companion tutor
	// (Ashiok's Forerunner, Niambi, Faithful Healer). The searching player finds
	// a single matching card in either zone, reveals it, and puts it into their
	// hand; the library is shuffled afterward because the library is always among
	// the searched zones. It is meaningful only with SourceZone Library,
	// Destination Hand, Reveal true, a single searching player, and no split
	// destination, slot filters, RevealOnly, MaxManaValueFromX, shared subtype,
	// or tapped entry; the search may fail to find a card (CR 701.19e).
	//
	// When ConditionalShuffle is also true the search instead models the general
	// "Search your library and/or graveyard for <filter> and put it onto the
	// battlefield" form (Finale of Devastation): the searching player chooses
	// which of their library and graveyard to search, the found card enters a
	// non-Hand destination, the library is not shuffled by the search itself, and
	// the instruction publishes SearchedLibrary so a following gated
	// ShuffleLibrary shuffles exactly when the library was searched.
	AlsoGraveyard bool

	// ConditionalShuffle, when true (only meaningful together with AlsoGraveyard),
	// switches the multi-zone search to the choose-your-zones, publish-searched
	// form. The searching player picks a non-empty subset of {library, graveyard}
	// to search; a hidden library may fail to find (CR 701.19e) while a
	// graveyard-only search must find a legal card when one exists (a public zone
	// has no fail-to-find permission). The search never shuffles the library
	// itself — it records whether the library was searched as the instruction's
	// SearchedLibrary result so a following ShuffleLibrary gated on that result
	// performs the "If you search your library this way, shuffle." step. It is
	// meaningful only with SourceZone Library, a single searching player, a Hand
	// or Battlefield destination, and no Reveal, split destination, slot filters,
	// RevealOnly, shared subtype, or Name; it composes with MaxManaValueFromX.
	ConditionalShuffle bool

	// ExileFaceDown, when true, sends the single found card to the searching
	// player's exile zone face down instead of a face-up destination, then
	// shuffles the library, publishing the exiled card under PublishLinked so a
	// following instruction can reference it (cast it, move it to hand). It backs
	// the search half of "Search your library for a card, exile it face down,
	// then shuffle" (Beseech the Mirror). The exiled card stays hidden until a
	// later instruction reveals it. It is meaningful only with SourceZone
	// Library, Destination Exile, exactly one found card, a single searching
	// player, a published link, and no reveal, split destination, slot filters,
	// tapped entry, RevealOnly, AlsoGraveyard, or ordered destination position.
	ExileFaceDown bool

	// AnyNumber, when true, makes the search find "any number of" matching cards:
	// the resolving player chooses none up to every card in the searched zone
	// that matches Filter, modeling "Search your library for any number of God
	// cards, put them onto the battlefield, then shuffle." (The World Tree). The
	// count is unbounded rather than a fixed or dynamic Quantity, so the primitive
	// carries no meaningful Amount; the search-choice machinery instead offers a
	// minimum of zero and a maximum of every candidate. Because zero is always a
	// legal choice, an AnyNumber search may always decline to find a card even in
	// a hidden library, so it never forces a find. It is meaningful only with
	// SourceZone Library, a single searching player, and a Hand, Battlefield, or
	// Graveyard destination; it is mutually exclusive with the fixed/dynamic
	// count riders (split destination, shared subtype, slot filters, top-of-
	// library placement) that presuppose a bounded count.
	AnyNumber bool
}

// SupportsFaceUpExile reports whether the spec uses the bounded, non-revealing
// library search whose finds all move together to face-up exile. Face-down
// linked searches and split or separately qualified slots use other routes.
func (s SearchSpec) SupportsFaceUpExile() bool {
	return s.SourceZone == zone.Library && s.Destination == zone.Exile &&
		s.DestinationPosition == SearchPositionUnspecified && !s.EntersTapped &&
		!s.Reveal && !s.RevealOnly && !s.ExileFaceDown && !s.AlsoGraveyard && !s.ConditionalShuffle &&
		!s.SplitDestination.Exists && !s.SharedSubtype && !s.DifferentNames &&
		len(s.SlotFilters) == 0 && !s.AnyNumber
}

// IsUnrestricted reports whether every library card matches the search filter.
func (s SearchSpec) IsUnrestricted() bool {
	return s.Filter.Empty() &&
		!s.MaxManaValueFromX &&
		!s.MaxManaValueFromSacrificedCost.Exists &&
		!s.SharedSubtype &&
		!s.DifferentNames &&
		!s.AlsoGraveyard &&
		len(s.SlotFilters) == 0 &&
		s.Name == "" &&
		s.NameFromChoice == ""
}

// SearchDestination is one single-card destination slot of a split-destination
// library search, naming the zone a found card enters and whether it enters the
// battlefield tapped.
type SearchDestination struct {
	Zone         zone.Type
	Position     SearchPosition
	EntersTapped bool
}

// SearchPosition identifies an ordered position within a search destination.
type SearchPosition uint8

// Supported ordered search destination positions.
const (
	SearchPositionUnspecified SearchPosition = iota
	SearchPositionTop
)

// SearchFailToFindPolicy controls whether a library search may return no card.
type SearchFailToFindPolicy uint8

// Supported library-search fail-to-find policies.
const (
	// SearchFailToFindDefault derives the rule from the typed search shape:
	// qualified searches may fail, while unrestricted singular and face-up
	// exile searches must find the required quantity, limited by availability.
	SearchFailToFindDefault SearchFailToFindPolicy = iota
	SearchMayFailToFind
	SearchMustFindIfAvailable
)

// EffectCondition describes a simple condition that must be true when an
// effect resolves. It is data only; mtg/rules owns evaluation.
type EffectCondition struct {
	// Text preserves the printed condition for logs, diagnostics, and review.
	Text string

	// Object identifies the object whose current characteristics are tested.
	Object ObjectReference

	PermanentType opt.V[types.Card]

	// Negate inverts the permanent-type match, e.g. "it isn't a creature".
	Negate bool

	// Condition is an additional shared condition evaluated with the resolving
	// stack object bound.
	Condition opt.V[Condition]
}

// TargetSpec describes the targeting requirements of an ability.
type TargetSpec struct {
	// MinTargets is the minimum number of targets (0 for "up to").
	MinTargets int

	// MaxTargets is the maximum number of targets.
	MaxTargets int

	// DamageDivision is a fixed amount of damage or damage prevention to
	// divide among this spell target spec's chosen targets during casting
	// (CR 601.2d). Each chosen target gets at least one. Zero means there is
	// no division to announce. MaxTargets must not exceed DamageDivision.
	DamageDivision int

	// MaxTargetsFromTriggerEventX replaces MaxTargets with the triggering
	// event's X value when the triggered ability is put on the stack.
	MaxTargetsFromTriggerEventX bool

	// MaxTargetsFromX limits an "up to that many target ..." spec of a
	// triggered ability to the ability's X value as it is put on the stack
	// (CR 601.2c via 603.3d), such as a reflexive trigger carrying
	// ReflexiveTriggerDef.X. MaxTargets is the declared ceiling used when no X
	// is known; the effective maximum is min(MaxTargets, X). MinTargets must be
	// zero. The same limit is reapplied when targets are rechecked on
	// resolution or changed, using the stack object's XValue.
	MaxTargetsFromX bool

	// Constraint describes what can be targeted (e.g., "creature",
	// "creature or planeswalker", "player").
	Constraint string

	// Allow describes the broad categories this target may choose from.
	// Constraint remains for display and as a legacy fallback.
	Allow TargetAllow

	// Predicate carries the stack-object and spell-only qualifiers for
	// stack-object targets (kinds, controller, mana value, spell card
	// types/colors/supertypes, source types). Permanent, card, and player
	// characteristic predicates live on Selection. A combined "spell or
	// permanent" target sets both: Predicate gates its stack-object alternative
	// and Selection gates its permanent alternative.
	Predicate TargetPredicate

	// Selection is the canonical permanent/card/player characteristic predicate
	// for this target. It is the sole characteristic matcher; the runtime
	// permanent, card, and player legality tests read it directly.
	Selection opt.V[Selection]

	// MoreLifeThanControllerAtAnnouncement requires the chosen player to have
	// strictly more life than the activator when they first announce the
	// ability's target, before costs are paid. It is not an ongoing target
	// predicate and is not checked when rechecking a stack object's targets.
	// Use a player-only target chosen by the controller, with Selection to
	// require an opponent.
	MoreLifeThanControllerAtAnnouncement bool

	// TargetZone restricts card targets to one zone. It is meaningful only when
	// Allow includes TargetAllowCard.
	TargetZone zone.Type

	// SuspendedCard restricts the card alternative of this target to suspended
	// cards: cards in exile that have suspend and at least one time counter
	// (CR 702.62b), as in "target permanent or suspended card". It requires
	// Allow to include TargetAllowCard and TargetZone to be exile. The card
	// alternative is matched solely by the suspended predicate; when the spec
	// also allows permanents, Selection constrains only the permanent
	// alternative ("target permanent with a time counter on it or suspended
	// card").
	SuspendedCard bool

	// Chooser identifies who chooses this target slot during announcement. The
	// default controller chooser preserves normal targeting. For non-controller
	// choosers, structured "you" predicates are evaluated relative to the
	// choosing player.
	Chooser TargetChooser

	// DistinctFromPriorTargets requires every object chosen for this spec to
	// differ from every object already chosen for the preceding target specs of
	// the same spell or ability ("... fights another target creature"). It is
	// meaningful only for specs after the first; the default false preserves the
	// ordinary rule that distinct target specs may otherwise overlap.
	DistinctFromPriorTargets bool

	// CountEqualsX requires the number of targets chosen for this spec to equal
	// the spell's chosen X ("Exile X target creatures"). The spec carries a 0..N
	// range so announcement enumerates every count, and casting is legal only at
	// the combination whose size matches X, binding the variable cost to the
	// number of targets. The default false leaves the count governed solely by
	// MinTargets/MaxTargets.
	CountEqualsX bool

	// CountEqualsKickerPlusOne requires the number of targets chosen for this
	// spec to equal one plus the number of times the spell was kicked ("Choose
	// any target, then choose another target for each time this spell was
	// kicked.", Comet Storm; CR 702.32). The spec carries a 1..N range so
	// announcement enumerates every count, and casting is legal only at the
	// combination whose size equals 1 + the paid Multikicker count. The default
	// false leaves the count governed solely by MinTargets/MaxTargets.
	CountEqualsKickerPlusOne bool

	// ManaValueAtMostX requires every object chosen for this spec to have mana
	// value less than or equal to the spell's chosen X ("target creature with
	// mana value X or less", Dominate). The Selection matcher is X-blind, so the
	// bound is checked separately against the object's X at announcement and
	// resolution (CR 601.2c, 608.2b). The default false imposes no bound.
	ManaValueAtMostX bool

	// ManaValueEqualsX requires every object chosen for this spec to have mana
	// value exactly equal to the spell's or ability's chosen X ("target nontoken
	// artifact you control with mana value X", The Mycosynth Gardens, or
	// "target spell with mana value X", Spell Blast). It applies to permanents
	// and stack spells, using the target spell's own announced X. The bound is
	// enforced against the source's X at announcement and re-checked at
	// resolution (CR 608.2b). The default false imposes no bound.
	ManaValueEqualsX bool

	// PowerAtMostX requires a battlefield permanent with current power less
	// than or equal to the spell's or ability's announced X, as in Killing
	// Glare. This is checked alongside Selection at announcement, on new
	// targets, and again using current power at resolution (CR 608.2b).
	PowerAtMostX bool

	// SameGraveyard requires every card chosen for this spec to lie in one and
	// the same graveyard ("Exile up to three target cards from a single
	// graveyard"). A card in a graveyard is always in its owner's graveyard
	// (CR 404.2), so the constraint is satisfied exactly when every chosen card
	// target shares one owner. It is meaningful only for card targets and the
	// default false leaves the targets independently chosen.
	SameGraveyard bool

	// ShareCreatureSubtype requires exactly two graveyard card targets to
	// have at least one creature subtype in common. Use Selection to require
	// creature cards and restrict whose graveyard may be targeted. At
	// resolution, a departed target is illegal, but its subtype as it left
	// still determines whether the other target satisfies the relation.
	ShareCreatureSubtype bool

	// GraveyardOfPreviousTargetPlayer requires these card targets to come from
	// the graveyard of the player chosen for the immediately preceding spec.
	// Use a zone.Graveyard card spec after a required single-player spec on the
	// same cast branch; both specs are chosen by the controller. The chosen
	// player's identity, not their continued legality as a target, determines
	// which graveyard is checked.
	GraveyardOfPreviousTargetPlayer bool

	// Gate names the cast branch under which this target spec is active
	// (CR 601.2c). The default TargetGateAlways keeps the spec required on every
	// cast; a gift- or kicker-gated spec is announced, required, and counted only
	// when its branch is chosen, so a promised-only or kicked-only target is
	// ignored on the branch that does not have it.
	Gate TargetGate

	// AlternativeCost, if nonzero, restricts this spell target to the indexed
	// alternative cost declared on this face (CR 601.2c).
	AlternativeCost cost.AlternativeIndex

	// ControlledBy restricts a permanent target to permanents controlled by this
	// exact seat. It is the per-player slot of "For each player, <verb> up to
	// one target <permanent> that player controls": PlayerSlotTargetSpecs
	// declares one slot per seat, so each instance of "target" is bound to its
	// own player when announced (CR 115.1d, 601.2c) and becomes illegal at
	// resolution if that permanent's controller changed (CR 608.2b). The seat is
	// absolute rather than controller-relative, so a later change of the
	// ability's controller does not reassign the slots. Unset imposes no
	// specific-player restriction.
	ControlledBy opt.V[PlayerID]

	// ControlledByActivePlayer requires a permanent-only target to be controlled
	// by the player whose turn it is, independently of who chooses the target or
	// controls the spell or ability. The Engine checks current control when
	// targets are chosen and again on resolution. This is not a cast restriction.
	ControlledByActivePlayer bool
}

// PlayerSlotTargetSpecs returns the announced target slots of "For each
// player, <verb> up to one target <selection> that player controls": one
// "up to one" permanent target per seat, each restricted to the permanents
// that seat's player controls. Selection is evaluated relative to the
// ability's controller, so an opponent-only wording ("For each opponent, ...")
// keeps Selection.Controller at ControllerOpponent and the controller's own
// slot simply has no legal candidate. The slots are independent, so the
// Engine announces them one player at a time instead of enumerating every
// combination.
func PlayerSlotTargetSpecs(selection Selection) []TargetSpec {
	specs := make([]TargetSpec, NumPlayers)
	for seat := range PlayerID(NumPlayers) {
		specs[seat] = TargetSpec{
			MinTargets:   0,
			MaxTargets:   1,
			Allow:        TargetAllowPermanent,
			Selection:    opt.Val(cloneSelection(selection)),
			ControlledBy: opt.Val(seat),
		}
	}
	return specs
}

// TargetChooser identifies who chooses a target slot during announcement.
type TargetChooser int

// Target chooser values identify who chooses a target slot.
const (
	TargetChooserController TargetChooser = iota
	// TargetChooserOpponent means the ability controller chooses an opponent,
	// then that opponent chooses this target slot.
	TargetChooserOpponent
)

// Mode represents one mode of a modal spell or ability ("Choose one —",
// "Choose two —", etc.; CR 700.2).
type Mode struct {
	// Text is the oracle text of this mode.
	Text string

	// Targets are the targeting requirements of this mode.
	Targets []TargetSpec

	// Sequence is the typed instruction sequence this mode produces.
	Sequence []Instruction

	// Program binds an authored Go body instead of Sequence. Targets and modal
	// costs remain declarative and are announced/revalidated by the Engine.
	Program ProgramReference

	// Cost is the additional mana cost paid to choose this mode when casting a
	// Spree spell (CR 702.171). It is set only on Spree spell modes; choosing a
	// mode adds its Cost to the spell's total cost. An empty value means the mode
	// has no additional cost.
	Cost opt.V[cost.Mana]
}

// Ability creates ordinary non-modal ability content from this mode.
func (m Mode) Ability() AbilityContent {
	return AbilityContent{
		Modes:               []Mode{m},
		MinModes:            1,
		MaxModes:            1,
		AllowDuplicateModes: false,
	}
}
