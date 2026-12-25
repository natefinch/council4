package game

import (
	"slices"

	"github.com/natefinch/council4/mtg/game/color"
	"github.com/natefinch/council4/mtg/game/cost"
	"github.com/natefinch/council4/mtg/game/id"
	"github.com/natefinch/council4/mtg/game/types"
	"github.com/natefinch/council4/mtg/game/zone"
	"github.com/natefinch/council4/opt"
)

// CardLayout identifies a card layout that affects how printed card faces are
// represented.
type CardLayout string

// Card layout values model the printed layout metadata from card databases.
const (
	LayoutNormal           CardLayout = ""
	LayoutTransform        CardLayout = "transform"
	LayoutModalDFC         CardLayout = "modal_dfc"
	LayoutMeld             CardLayout = "meld"
	LayoutDoubleFacedToken CardLayout = "double_faced_token"
	LayoutReversibleCard   CardLayout = "reversible_card"
	LayoutAdventure        CardLayout = "adventure"
	LayoutSplit            CardLayout = "split"
	LayoutPrepare          CardLayout = "prepare"
)

// FaceIndex identifies one printed face of a card. The zero value is the front
// face so existing single-face cards and actions keep their historical meaning.
type FaceIndex int

// Face index values identify the front, back, and alternate faces of a card.
const (
	FaceFront FaceIndex = iota
	FaceBack
	FaceAlternate
	// FaceFused is not a printed face. It is the cast choice and stack view of a
	// fused split spell (CR 702.102a-b, 709.4d): both halves of a split card
	// with fuse cast together from hand with their characteristics combined.
	// FaceIndexes never lists it; CanFuse reports whether a card offers it.
	FaceFused
	// FacePrototype is not a printed face. It is the cast choice and the stack
	// and battlefield view of a card cast prototyped (CR 702.160a, 719.3): the
	// front face with its prototype mana cost, colors, power and toughness.
	// FaceIndexes never lists it; CanCastPrototyped reports whether a card
	// offers it. The card's physical face is still its front face.
	FacePrototype
)

// PT represents a creature's power or toughness. It can be a numeric
// value or a star (*) indicating a characteristic-defining ability (CR 208.2).
type PT struct {
	// Value is the numeric power or toughness. Ignored if IsStar is true.
	Value int

	// IsStar is true if this is a * value determined by a CDA.
	IsStar bool
}

// CardDef is the immutable definition of a Magic card — the "printed" card
// data from the card database. Multiple CardInstances in a game may reference
// the same CardDef.
type CardDef struct {
	// CardFace is the printed front-face characteristics.
	CardFace

	// Layout records the card layout when it changes face behavior.
	// Empty means a normal single-faced card.
	Layout CardLayout

	// ColorIdentity is the card's color identity for Commander deck
	// construction (CR 903.4). Includes colors from mana cost, color
	// indicator, and mana symbols in rules text.
	ColorIdentity color.Identity

	// Back holds the printed back-face characteristics for double-faced cards.
	// The CardDef root fields are the printed front-face characteristics.
	Back opt.V[CardFace]

	// Alternate holds an alternate spell on the front side, used for split cards,
	// adventures, prepared spells, etc.
	Alternate opt.V[CardFace]
}

// CardFace is one printed face of a card. It mirrors the printed
// characteristics from CardDef that can differ between faces.
type CardFace struct {
	Name     string
	ManaCost opt.V[cost.Mana]

	// AdditionalCosts are non-mana costs paid in addition to this face's
	// ManaCost when it is cast as a spell.
	AdditionalCosts []cost.Additional

	// AlternativeCosts replace this face's ManaCost when one is selected.
	AlternativeCosts []cost.Alternative

	// MiracleCost declares the linked draw-time reveal and cast ability
	// (CR 702.94). It is not an alternative available at ordinary priority.
	MiracleCost opt.V[cost.Mana] `json:",omitzero"`

	// AdditionalCostChoices are printed "pay A or pay B" choices among
	// alternative additional costs to cast this face as a spell (Redirect
	// Lightning: "pay 5 life or pay {2}"). The caster pays exactly one option of
	// each choice in addition to this face's ManaCost and mandatory
	// AdditionalCosts; a chosen option's mana is additional to, not a
	// replacement of, the printed cost.
	AdditionalCostChoices []cost.AdditionalChoice

	// FlashSurcharge is the optional extra generic mana that lets this spell
	// be cast as though it had flash (CR 601.3c). Zero means no permission.
	FlashSurcharge int `json:",omitempty"`

	// Overload replaces this face's normal spell targets and instructions when
	// the spell is cast for its overload cost.
	Overload opt.V[OverloadAbility]

	// Prototype is the face's prototype profile (CR 702.160a, 719.1). It is a
	// copiable value (CR 719.2a); its characteristics apply only to a spell
	// cast prototyped and to the permanent that spell becomes.
	Prototype opt.V[PrototypeProfile]

	Colors           []color.Color
	Supertypes       []types.Super
	Types            []types.Card
	Subtypes         []types.Sub
	Power            opt.V[PT]
	Toughness        opt.V[PT]
	DynamicPower     opt.V[DynamicValue]
	DynamicToughness opt.V[DynamicValue]
	Loyalty          opt.V[int]
	Defense          opt.V[int]
	EntersPrepared   bool
	CanBeCommander   bool

	// SpellAbility is the resolving content of this face when cast as a spell.
	// Its rules text is OracleText.
	SpellAbility         opt.V[AbilityContent]
	ActivatedAbilities   []ActivatedAbility
	ManaAbilities        []ManaAbility
	LoyaltyAbilities     []LoyaltyAbility
	TriggeredAbilities   []TriggeredAbility
	ChapterAbilities     []ChapterAbility
	ReplacementAbilities []ReplacementAbility
	StaticAbilities      []StaticAbility

	ImplementationID string
	OracleText       string
}

// OverloadAbility is the alternate cost and resolving content produced by
// replacing a spell's target wording with the corresponding qualifying group.
type OverloadAbility struct {
	Cost         cost.Mana
	SpellAbility AbilityContent
}

// IsLegendary reports whether this card has the types.Legendary supertype.
func (c *CardDef) IsLegendary() bool {
	return c.HasSupertype(types.Legendary)
}

// HasSupertype reports whether this card has the given supertype.
func (c *CardDef) HasSupertype(supertype types.Super) bool {
	return c.CardFace.HasSupertype(supertype)
}

// HasType reports whether this card has the given card type.
func (c *CardDef) HasType(t types.Card) bool {
	return c.CardFace.HasType(t)
}

// HasSubtype reports whether this card has the given subtype.
func (c *CardDef) HasSubtype(sub types.Sub) bool {
	return c.CardFace.HasSubtype(sub)
}

// HasAnySubtype reports whether this card has any of the given subtypes.
func (c *CardDef) HasAnySubtype(subtypes ...types.Sub) bool {
	return c.CardFace.HasAnySubtype(subtypes...)
}

// HasKeyword reports whether any of this card's abilities grants the
// given keyword.
func (c *CardDef) HasKeyword(kw Keyword) bool {
	return c.CardFace.HasKeyword(kw)
}

// ManaValue returns the card's mana value from its printed mana cost (CR 202.3).
// Cards with no mana cost, such as lands and source-card-derived no-cost tokens,
// have mana value 0.
func (c *CardDef) ManaValue() int {
	return c.CardFace.ManaValue()
}

// IsPermanent reports whether this card becomes a permanent when it resolves
// (i.e., it has at least one permanent card type).
func (c *CardDef) IsPermanent() bool {
	return c.CardFace.IsPermanent()
}

// DefaultFace returns the card characteristics used outside the stack and
// battlefield. For double-faced cards, that is the front face.
func (c *CardDef) DefaultFace() CardFace {
	return c.clone()
}

// Face returns the requested printed face. For single-faced cards, FaceFront
// maps to the root card characteristics.
func (c *CardDef) Face(index FaceIndex) (CardFace, bool) {
	switch index {
	case FaceFront:
		return c.clone(), true
	case FaceBack:
		return c.Back.Val, c.Back.Exists
	case FaceAlternate:
		return c.Alternate.Val, c.Alternate.Exists
	case FaceFused:
		face, ok := c.fusedFace()
		if !ok {
			return CardFace{}, false
		}
		return face.clone(), true
	case FacePrototype:
		face, ok := c.prototypeFace()
		if !ok {
			return CardFace{}, false
		}
		return face.clone(), true
	default:
		return CardFace{}, false
	}
}

// FaceView returns a read-only pointer to one printed face without cloning it.
// Card definitions are immutable, so rules queries can safely retain this
// pointer. Callers that need an owned value must use Face. FaceFused and
// FacePrototype have no printed storage, so their views are freshly derived
// faces on every call.
func (c *CardDef) FaceView(index FaceIndex) (*CardFace, bool) {
	switch index {
	case FaceFront:
		return &c.CardFace, true
	case FaceBack:
		return &c.Back.Val, c.Back.Exists
	case FaceAlternate:
		return &c.Alternate.Val, c.Alternate.Exists
	case FaceFused:
		face, ok := c.fusedFace()
		if !ok {
			return nil, false
		}
		return &face, true
	case FacePrototype:
		face, ok := c.prototypeFace()
		if !ok {
			return nil, false
		}
		return &face, true
	default:
		return nil, false
	}
}

// FaceDef returns a CardDef-shaped copy of one face's characteristics. It is a
// bridge for rules helpers that still operate on CardDef values.
func (c *CardDef) FaceDef(index FaceIndex) (*CardDef, bool) {
	face, ok := c.Face(index)
	if !ok {
		return nil, false
	}
	return face.ToCardDef(c), true
}

// FaceDefView returns a CardDef-shaped read-only view of one face's
// characteristics. Unlike FaceDef, it shares the immutable face's slices and
// nested ability data instead of deep-cloning them. Rules queries that only read
// printed characteristics should use this view; callers that need to mutate the
// result must use FaceDef.
func (c *CardDef) FaceDefView(index FaceIndex) (*CardDef, bool) {
	if index == FaceFront {
		return c, true
	}
	face, ok := c.FaceView(index)
	if !ok {
		return nil, false
	}
	return &CardDef{CardFace: *face, ColorIdentity: c.ColorIdentity}, true
}

// AlternateFace returns the alternate face for adventure, split, and prepare layouts.
func (c *CardDef) AlternateFace() (CardFace, bool) {
	return c.Alternate.Val, c.Alternate.Exists
}

// FaceIndexes returns the printed faces available on this card.
func (c *CardDef) FaceIndexes() []FaceIndex {
	faces := []FaceIndex{FaceFront}
	if c.Back.Exists {
		faces = append(faces, FaceBack)
	}
	if c.Alternate.Exists {
		faces = append(faces, FaceAlternate)
	}
	return faces
}

// CanChooseCastFace reports whether this face can be chosen while casting the
// card as a spell. Modal DFCs may choose any non-land printed face they expose;
// adventure and split cards may choose their alternate spell face. Prepare
// cards cast copies of their spell face from prepared battlefield permanents.
// Other layouts cast only their front face.
func (c *CardDef) CanChooseCastFace(index FaceIndex) bool {
	if index == FaceFused {
		return c.CanFuse()
	}
	if index == FacePrototype {
		return c.CanCastPrototyped() && !c.HasType(types.Land)
	}
	face, ok := c.FaceView(index)
	if !ok || face.HasType(types.Land) {
		return false
	}
	if index == FaceAlternate {
		if !c.Alternate.Exists {
			return false
		}
		switch c.Layout {
		case LayoutAdventure, LayoutSplit:
			return true
		default:
			return false
		}
	}
	if c.IsModalDoubleFaced() {
		return true
	}
	return index == FaceFront
}

// FaceHasAftermath reports whether the spell cast as this face has Aftermath
// (CR 702.127a): an Aftermath half itself, or a fused split spell including
// one.
func (c *CardDef) FaceHasAftermath(index FaceIndex) bool {
	if c.Layout != LayoutSplit {
		return false
	}
	if index == FaceFused {
		return c.FaceHasAftermath(FaceFront) || c.FaceHasAftermath(FaceAlternate)
	}
	face, ok := c.FaceView(index)
	return ok && face.HasKeyword(Aftermath)
}

// CanCastFaceFromZone reports whether this face can be chosen while casting
// the card from sourceZone. An Aftermath half can't be cast from any zone
// other than a graveyard (CR 702.127a), whatever permission is used.
func (c *CardDef) CanCastFaceFromZone(index FaceIndex, sourceZone zone.Type) bool {
	if !c.CanChooseCastFace(index) {
		return false
	}
	return sourceZone == zone.Graveyard || !c.FaceHasAftermath(index)
}

// LegalCastFacesFromZone is LegalCastFaces for a cast from sourceZone,
// omitting faces that zone forbids (an Aftermath half outside a graveyard).
func (c *CardDef) LegalCastFacesFromZone(sourceZone zone.Type) []FaceIndex {
	return slices.DeleteFunc(c.LegalCastFaces(), func(face FaceIndex) bool {
		return !c.CanCastFaceFromZone(face, sourceZone)
	})
}

// CanChooseLandFace reports whether this face can be played as a land.
func (c *CardDef) CanChooseLandFace(index FaceIndex) bool {
	face, ok := c.FaceView(index)
	if !ok || !face.HasType(types.Land) {
		return false
	}
	if !c.Back.Exists {
		return index == FaceFront
	}
	if c.IsModalDoubleFaced() {
		return true
	}
	return index == FaceFront
}

// LegalCastFaces returns all faces that may be chosen while casting this card.
// A prototype card also offers FacePrototype, which may be chosen from any
// zone the card can be cast from. FaceFused is zone-restricted and is not
// listed here.
func (c *CardDef) LegalCastFaces() []FaceIndex {
	var faces []FaceIndex
	for _, face := range c.FaceIndexes() {
		if c.CanChooseCastFace(face) {
			faces = append(faces, face)
		}
	}
	if c.CanChooseCastFace(FacePrototype) {
		faces = append(faces, FacePrototype)
	}
	return faces
}

// IsModalDoubleFaced reports whether this card is a modal double-faced card.
func (c *CardDef) IsModalDoubleFaced() bool {
	return c.Layout == LayoutModalDFC
}

// IsTransformingDoubleFaced reports whether this card can use transform-style
// face switching. Meld and reversible cards are intentionally excluded.
func (c *CardDef) IsTransformingDoubleFaced() bool {
	return c.Layout == LayoutTransform || c.Layout == LayoutDoubleFacedToken
}

// HasSupertype reports whether this face has the given supertype.
func (f *CardFace) HasSupertype(supertype types.Super) bool {
	return slices.Contains(f.Supertypes, supertype)
}

// HasType reports whether this face has the given card type.
func (f *CardFace) HasType(t types.Card) bool {
	return slices.Contains(f.Types, t)
}

// HasSubtype reports whether this face has the given subtype.
func (f *CardFace) HasSubtype(sub types.Sub) bool {
	return slices.Contains(f.Subtypes, sub)
}

// HasAnySubtype reports whether this face has any of the given subtypes.
func (f *CardFace) HasAnySubtype(subtypes ...types.Sub) bool {
	return slices.ContainsFunc(subtypes, f.HasSubtype)
}

// HasKeyword reports whether any ability on this face grants the given keyword.
func (f *CardFace) HasKeyword(kw Keyword) bool {
	if f.SpellAbility.Exists && BodyHasKeyword(&f.SpellAbility.Val, kw) {
		return true
	}
	for i := range f.ActivatedAbilities {
		if BodyHasKeyword(&f.ActivatedAbilities[i], kw) {
			return true
		}
	}
	for i := range f.ManaAbilities {
		if BodyHasKeyword(&f.ManaAbilities[i], kw) {
			return true
		}
	}
	for i := range f.LoyaltyAbilities {
		if BodyHasKeyword(&f.LoyaltyAbilities[i], kw) {
			return true
		}
	}
	for i := range f.TriggeredAbilities {
		if BodyHasKeyword(&f.TriggeredAbilities[i], kw) {
			return true
		}
	}
	for i := range f.StaticAbilities {
		if BodyHasKeyword(&f.StaticAbilities[i], kw) {
			return true
		}
	}
	return false
}

// BeginsGameOnBattlefield reports whether this face has the pregame static
// permission "If this card is in your opening hand, you may begin the game with
// it on the battlefield." (CR 103.6a, the Leyline cycle). A card with this
// permission may be put onto the battlefield from its owner's opening hand
// during the pregame opening-hand action window, before the first turn.
func (f *CardFace) BeginsGameOnBattlefield() bool {
	for i := range f.StaticAbilities {
		if f.StaticAbilities[i].BeginsGameOnBattlefield {
			return true
		}
	}
	return false
}

// AbilityCount returns the number of abilities on this face in the canonical
// index order (Spell, Activated, Mana, Loyalty, Triggered, Chapter,
// Replacement, Static).
func (f *CardFace) AbilityCount() int {
	n := 0
	if f.SpellAbility.Exists {
		n++
	}
	return n + len(f.ActivatedAbilities) + len(f.ManaAbilities) + len(f.LoyaltyAbilities) + len(f.TriggeredAbilities) + len(f.ChapterAbilities) + len(f.ReplacementAbilities) + len(f.StaticAbilities)
}

// ActivatedAbilityIndex returns the canonical index of an activated ability.
func (f *CardFace) ActivatedAbilityIndex(index int) int {
	if f.SpellAbility.Exists {
		return index + 1
	}
	return index
}

// ManaAbilityIndex returns the canonical index of a mana ability.
func (f *CardFace) ManaAbilityIndex(index int) int {
	return f.ActivatedAbilityIndex(len(f.ActivatedAbilities)) + index
}

// LoyaltyAbilityIndex returns the canonical index of a loyalty ability.
func (f *CardFace) LoyaltyAbilityIndex(index int) int {
	return f.ManaAbilityIndex(len(f.ManaAbilities)) + index
}

// TriggeredAbilityIndex returns the canonical index of a triggered ability.
func (f *CardFace) TriggeredAbilityIndex(index int) int {
	return f.LoyaltyAbilityIndex(len(f.LoyaltyAbilities)) + index
}

// BodyAt returns the ability body at the given canonical index. The canonical
// order is: Spell (if present), Activated, Mana, Loyalty, Triggered, Chapter,
// Replacement, Static. Returns nil for out-of-range indexes.
//
// The returned Ability wraps a POINTER to the addressed slice element (not a
// copy), so it allocates nothing. The pointer aliases into this face's ability
// slices and must be treated as read-only; see the isAbility receivers in
// ability_body.go for the rationale.
func (f *CardFace) BodyAt(index int) Ability {
	if index < 0 {
		return nil
	}
	i := index
	if f.SpellAbility.Exists {
		if i == 0 {
			return &f.SpellAbility.Val
		}
		i--
	}
	if i < len(f.ActivatedAbilities) {
		return &f.ActivatedAbilities[i]
	}
	i -= len(f.ActivatedAbilities)
	if i < len(f.ManaAbilities) {
		return &f.ManaAbilities[i]
	}
	i -= len(f.ManaAbilities)
	if i < len(f.LoyaltyAbilities) {
		return &f.LoyaltyAbilities[i]
	}
	i -= len(f.LoyaltyAbilities)
	if i < len(f.TriggeredAbilities) {
		return &f.TriggeredAbilities[i]
	}
	i -= len(f.TriggeredAbilities)
	if i < len(f.ChapterAbilities) {
		return &f.ChapterAbilities[i]
	}
	i -= len(f.ChapterAbilities)
	if i < len(f.ReplacementAbilities) {
		return &f.ReplacementAbilities[i]
	}
	i -= len(f.ReplacementAbilities)
	if i < len(f.StaticAbilities) {
		return &f.StaticAbilities[i]
	}
	return nil
}

// KickerKeyword returns the first kicker keyword on any ability of this face.
func (f *CardFace) KickerKeyword() (KickerKeyword, bool) {
	for i := range f.ActivatedAbilities {
		if kicker, ok := ActivatedBodyKicker(&f.ActivatedAbilities[i]); ok {
			return kicker, true
		}
	}
	for i := range f.StaticAbilities {
		if ka, ok := BodyKeywordAbility(&f.StaticAbilities[i], Kicker); ok {
			if kicker, ok := ka.(KickerKeyword); ok {
				return kicker, true
			}
		}
	}
	return KickerKeyword{}, false
}

// BuybackKeyword returns the sole supported Buyback cost on this face.
// Buyback-specific numeric announcements are not represented by this slice.
func (f *CardFace) BuybackKeyword() (BuybackKeyword, bool) {
	var found BuybackKeyword
	count := 0
	for i := range f.StaticAbilities {
		for _, ka := range f.StaticAbilities[i].KeywordAbilities {
			if ka != nil && ka.keyword() == Buyback {
				if f.StaticAbilities[i].ZoneOfFunction != zone.None && f.StaticAbilities[i].ZoneOfFunction != zone.Stack {
					return BuybackKeyword{}, false
				}
				buyback, ok := ka.(BuybackKeyword)
				if !ok {
					return BuybackKeyword{}, false
				}
				found = buyback
				count++
			}
		}
	}
	if count != 1 || len(found.Cost) == 0 && len(found.AdditionalCosts) == 0 {
		return BuybackKeyword{}, false
	}
	for _, symbol := range found.Cost {
		if symbol.Kind == cost.VariableSymbol {
			return BuybackKeyword{}, false
		}
	}
	for _, additional := range found.AdditionalCosts {
		if additional.AmountFromX {
			return BuybackKeyword{}, false
		}
	}
	return found, true
}

// OffspringKeyword returns the first Offspring keyword on any static ability of
// this face (CR 702.171).
func (f *CardFace) OffspringKeyword() (OffspringKeyword, bool) {
	for i := range f.StaticAbilities {
		if ka, ok := BodyKeywordAbility(&f.StaticAbilities[i], Offspring); ok {
			if offspring, ok := ka.(OffspringKeyword); ok {
				return offspring, true
			}
		}
	}
	return OffspringKeyword{}, false
}

// GiftKeyword returns the first Gift keyword on any static ability of this face.
func (f *CardFace) GiftKeyword() (GiftKeyword, bool) {
	for i := range f.StaticAbilities {
		if ka, ok := BodyKeywordAbility(&f.StaticAbilities[i], Gift); ok {
			if gift, ok := ka.(GiftKeyword); ok {
				return gift, true
			}
		}
	}
	return GiftKeyword{}, false
}

// MutateCost returns the first Mutate cost on this face.
func (f *CardFace) MutateCost() (cost.Mana, bool) {
	for i := range f.StaticAbilities {
		if mutateCost, ok := StaticBodyMutateCost(&f.StaticAbilities[i]); ok {
			return mutateCost, true
		}
	}
	return nil, false
}

// WardKeywords returns all WardKeyword variants on this face.
func (f *CardFace) WardKeywords() []WardKeyword {
	var wards []WardKeyword
	for i := range f.StaticAbilities {
		if ka, ok := BodyKeywordAbility(&f.StaticAbilities[i], Ward); ok {
			if ward, ok := ka.(WardKeyword); ok {
				wards = append(wards, ward)
			}
		}
	}
	return wards
}

// MadnessCost returns the Madness cost if this face has a madness alternative cost.
func (f *CardFace) MadnessCost() (cost.Mana, bool) {
	for i := range f.StaticAbilities {
		if ka, ok := BodyKeywordAbility(&f.StaticAbilities[i], Madness); ok {
			if madness, ok := ka.(MadnessKeyword); ok {
				return madness.Cost, true
			}
		}
	}
	return nil, false
}

// FlashbackCost returns the Flashback alternative cost on this face.
func (f *CardFace) FlashbackCost() (cost.Mana, bool) {
	for i := range f.StaticAbilities {
		if ka, ok := BodyKeywordAbility(&f.StaticAbilities[i], Flashback); ok {
			if flashback, ok := ka.(FlashbackKeyword); ok {
				return flashback.Cost, true
			}
		}
	}
	return nil, false
}

// SpliceCost returns the "Splice onto Arcane" mana cost on this face (CR 702.47),
// or (nil, false) when the face has no Splice keyword. It is the additional mana
// cost paid to splice this card's effects onto an Arcane spell being cast.
func (f *CardFace) SpliceCost() (cost.Mana, bool) {
	for i := range f.StaticAbilities {
		if ka, ok := BodyKeywordAbility(&f.StaticAbilities[i], Splice); ok {
			if splice, ok := ka.(SpliceKeyword); ok {
				return splice.Cost, true
			}
		}
	}
	return nil, false
}

// PlotCost returns the Plot mana cost on this face (CR 718), or (nil, false) when
// the face has no Plot keyword.
func (f *CardFace) PlotCost() (cost.Mana, bool) {
	for i := range f.StaticAbilities {
		if ka, ok := BodyKeywordAbility(&f.StaticAbilities[i], Plot); ok {
			if plot, ok := ka.(PlotKeyword); ok {
				return plot.Cost, true
			}
		}
	}
	return nil, false
}

// ForetellCost returns the Foretell mana cost on this face (CR 702.144), or
// (nil, false) when the face has no Foretell keyword. It is the cost paid to cast
// the card from exile after it has been foretold, not the fixed {2} paid to
// foretell it.
func (f *CardFace) ForetellCost() (cost.Mana, bool) {
	for i := range f.StaticAbilities {
		if ka, ok := BodyKeywordAbility(&f.StaticAbilities[i], Foretell); ok {
			if foretell, ok := ka.(ForetellKeyword); ok {
				return foretell.Cost, true
			}
		}
	}
	return nil, false
}

// DredgeCount returns the Dredge mill count on this face, or (0, false) when the
// face has no Dredge keyword. Dredge functions while the card is in its owner's
// graveyard (CR 702.52).
func (f *CardFace) DredgeCount() (int, bool) {
	for i := range f.StaticAbilities {
		if count, ok := StaticBodyDredgeCount(&f.StaticAbilities[i]); ok {
			return count, true
		}
	}
	return 0, false
}

// ClearAbilities removes every categorized ability from this face.
func (f *CardFace) ClearAbilities() {
	f.SpellAbility = opt.V[AbilityContent]{}
	f.MiracleCost = opt.V[cost.Mana]{}
	f.ActivatedAbilities = nil
	f.ManaAbilities = nil
	f.LoyaltyAbilities = nil
	f.TriggeredAbilities = nil
	f.ChapterAbilities = nil
	f.ReplacementAbilities = nil
	f.StaticAbilities = nil
}

// ManaValue returns this face's mana value from its printed mana cost (CR 202.3).
// Faces with no mana cost have mana value 0.
func (f *CardFace) ManaValue() int {
	if !f.ManaCost.Exists {
		return 0
	}
	return f.ManaCost.Val.ManaValue()
}

// IsPermanent reports whether this face becomes a permanent when it resolves.
func (f *CardFace) IsPermanent() bool {
	for _, t := range f.Types {
		if t.IsPermanent() {
			return true
		}
	}
	return false
}

// ToCardDef converts a face into a CardDef-shaped value for existing rules
// helpers. ColorIdentity stays on the physical card and is copied from parent.
func (f *CardFace) ToCardDef(parent *CardDef) *CardDef {
	return &CardDef{
		CardFace:      f.clone(),
		ColorIdentity: parent.ColorIdentity,
	}
}

func (f *CardFace) clone() CardFace {
	return CardFace{
		Name:                  f.Name,
		ManaCost:              f.ManaCost,
		AdditionalCosts:       append([]cost.Additional(nil), f.AdditionalCosts...),
		AlternativeCosts:      cloneAlternativeCosts(f.AlternativeCosts),
		MiracleCost:           f.MiracleCost,
		AdditionalCostChoices: cloneAdditionalCostChoices(f.AdditionalCostChoices),
		FlashSurcharge:        f.FlashSurcharge,
		Colors:                append([]color.Color(nil), f.Colors...),
		Supertypes:            append([]types.Super(nil), f.Supertypes...),
		Types:                 append([]types.Card(nil), f.Types...),
		Subtypes:              append([]types.Sub(nil), f.Subtypes...),
		Power:                 f.Power,
		Toughness:             f.Toughness,
		DynamicPower:          f.DynamicPower,
		DynamicToughness:      f.DynamicToughness,
		Loyalty:               f.Loyalty,
		Defense:               f.Defense,
		EntersPrepared:        f.EntersPrepared,
		CanBeCommander:        f.CanBeCommander,
		SpellAbility:          cloneOptionalAbilityContent(f.SpellAbility),
		Overload:              cloneOverload(f.Overload),
		Prototype:             clonePrototype(f.Prototype),
		ActivatedAbilities:    append([]ActivatedAbility(nil), f.ActivatedAbilities...),
		ManaAbilities:         append([]ManaAbility(nil), f.ManaAbilities...),
		LoyaltyAbilities:      append([]LoyaltyAbility(nil), f.LoyaltyAbilities...),
		TriggeredAbilities:    cloneTriggeredAbilities(f.TriggeredAbilities),
		ChapterAbilities:      append([]ChapterAbility(nil), f.ChapterAbilities...),
		ReplacementAbilities:  append([]ReplacementAbility(nil), f.ReplacementAbilities...),
		StaticAbilities:       append([]StaticAbility(nil), f.StaticAbilities...),
		ImplementationID:      f.ImplementationID,
		OracleText:            f.OracleText,
	}
}

func clonePrototype(profile opt.V[PrototypeProfile]) opt.V[PrototypeProfile] {
	if !profile.Exists {
		return opt.V[PrototypeProfile]{}
	}
	cloned := profile.Val
	cloned.ManaCost = slices.Clone(profile.Val.ManaCost)
	return opt.Val(cloned)
}

func cloneOverload(overload opt.V[OverloadAbility]) opt.V[OverloadAbility] {
	if !overload.Exists {
		return opt.V[OverloadAbility]{}
	}
	return opt.Val(OverloadAbility{
		Cost:         slices.Clone(overload.Val.Cost),
		SpellAbility: cloneAbilityContent(overload.Val.SpellAbility),
	})
}

func cloneOptionalAbilityContent(content opt.V[AbilityContent]) opt.V[AbilityContent] {
	if !content.Exists {
		return opt.V[AbilityContent]{}
	}
	return opt.Val(cloneAbilityContent(content.Val))
}

func cloneAbilityContent(content AbilityContent) AbilityContent {
	cloned := content
	cloned.LinkedProducers = slices.Clone(content.LinkedProducers)
	cloned.SharedTargets = cloneTargetSpecs(content.SharedTargets)
	cloned.Modes = make([]Mode, len(content.Modes))
	for i := range content.Modes {
		cloned.Modes[i] = content.Modes[i]
		cloned.Modes[i].Targets = cloneTargetSpecs(content.Modes[i].Targets)
		cloned.Modes[i].Sequence = make([]Instruction, len(content.Modes[i].Sequence))
		for j := range content.Modes[i].Sequence {
			cloned.Modes[i].Sequence[j] = content.Modes[i].Sequence[j]
			cloned.Modes[i].Sequence[j].LocalProducts.Results = cloneSlice(content.Modes[i].Sequence[j].LocalProducts.Results)
			cloned.Modes[i].Sequence[j].LocalProducts.Links = cloneSlice(content.Modes[i].Sequence[j].LocalProducts.Links)
			cloned.Modes[i].Sequence[j].Primitive = clonePrimitive(content.Modes[i].Sequence[j].Primitive)
		}
	}
	return cloned
}

func cloneTriggeredAbilities(abilities []TriggeredAbility) []TriggeredAbility {
	cloned := make([]TriggeredAbility, len(abilities))
	for i := range abilities {
		cloned[i] = abilities[i]
		cloned[i].KeywordAbilities = cloneKeywordAbilities(abilities[i].KeywordAbilities)
		cloned[i].Content = cloneAbilityContent(abilities[i].Content)
	}
	return cloned
}

func cloneKeywordAbilities(abilities []KeywordAbility) []KeywordAbility {
	cloned := make([]KeywordAbility, len(abilities))
	for i, ability := range abilities {
		if ability != nil {
			cloned[i] = ability.cloneKeywordAbility()
		}
	}
	return cloned
}

func cloneTargetSpecs(specs []TargetSpec) []TargetSpec {
	cloned := make([]TargetSpec, len(specs))
	for i := range specs {
		cloned[i] = specs[i]
		cloned[i].Predicate = cloneTargetPredicate(specs[i].Predicate)
		if specs[i].Selection.Exists {
			cloned[i].Selection.Val = cloneSelection(specs[i].Selection.Val)
		}
	}
	return cloned
}

func cloneTargetPredicate(predicate TargetPredicate) TargetPredicate {
	cloned := predicate
	cloned.SpellCardTypes = slices.Clone(predicate.SpellCardTypes)
	cloned.SpellCardTypesAny = slices.Clone(predicate.SpellCardTypesAny)
	cloned.ExcludedSpellCardTypes = slices.Clone(predicate.ExcludedSpellCardTypes)
	cloned.StackObjectKinds = slices.Clone(predicate.StackObjectKinds)
	cloned.SpellSupertypes = slices.Clone(predicate.SpellSupertypes)
	cloned.SpellColors = slices.Clone(predicate.SpellColors)
	cloned.SpellExcludedColors = slices.Clone(predicate.SpellExcludedColors)
	cloned.StackObjectSourceTypes = slices.Clone(predicate.StackObjectSourceTypes)
	cloned.SpellTargets = slices.Clone(predicate.SpellTargets)
	for i := range cloned.SpellTargets {
		cloned.SpellTargets[i].RequiredTypes = slices.Clone(predicate.SpellTargets[i].RequiredTypes)
	}
	return cloned
}

func cloneSelection(selection Selection) Selection {
	cloned := selection
	cloned.AnyOf = make([]Selection, len(selection.AnyOf))
	for i := range selection.AnyOf {
		cloned.AnyOf[i] = cloneSelection(selection.AnyOf[i])
	}
	cloned.RequiredTypes = slices.Clone(selection.RequiredTypes)
	cloned.RequiredTypesAny = slices.Clone(selection.RequiredTypesAny)
	cloned.ExcludedTypes = slices.Clone(selection.ExcludedTypes)
	cloned.Supertypes = slices.Clone(selection.Supertypes)
	cloned.SubtypesAny = slices.Clone(selection.SubtypesAny)
	cloned.ColorsAny = slices.Clone(selection.ColorsAny)
	cloned.ExcludedColors = slices.Clone(selection.ExcludedColors)
	return cloned
}

func clonePrimitive(primitive Primitive) Primitive {
	switch value := primitive.(type) {
	case Destroy:
		value.Group = cloneGroupReference(value.Group)
		return value
	case Tap:
		value.Group = cloneGroupReference(value.Group)
		return value
	case Untap:
		value.Group = cloneGroupReference(value.Group)
		return value
	case MovePermanent:
		value.Group = cloneGroupReference(value.Group)
		return value
	case GroupSourceDamage:
		value.Group = cloneGroupReference(value.Group)
		return value
	case Pay:
		value.Payment = cloneResolutionPayment(value.Payment)
		return value
	case PayRepeatedly:
		value.Payment = cloneResolutionPayment(value.Payment)
		if value.MaxCount.Exists && value.MaxCount.Val != nil {
			dynamic := cloneDynamicAmount(value.MaxCount.Val)
			value.MaxCount.Val = &dynamic
		}
		return value
	case PutOnBattlefield:
		value.Sources = slices.Clone(value.Sources)
		value.Selection = cloneSelection(value.Selection)
		value.ContinuousEffects = slices.Clone(value.ContinuousEffects)
		for i := range value.ContinuousEffects {
			fixupContinuousEffect(&value.ContinuousEffects[i])
		}
		value.EntryCounters = slices.Clone(value.EntryCounters)
		return value
	case CreateToken:
		if spec, ok := value.Source.TokenCopy(); ok {
			spec.SetColors = slices.Clone(spec.SetColors)
			spec.SetTypes = slices.Clone(spec.SetTypes)
			spec.SetSubtypes = slices.Clone(spec.SetSubtypes)
			spec.AddColors = slices.Clone(spec.AddColors)
			spec.AddTypes = slices.Clone(spec.AddTypes)
			spec.AddSubtypes = slices.Clone(spec.AddSubtypes)
			spec.AddKeywords = slices.Clone(spec.AddKeywords)
			if spec.Group != nil {
				group := cloneGroupReference(*spec.Group)
				spec.Group = &group
			}
			value.Source = TokenCopyOf(spec)
		}
		return value
	case RepeatProcess:
		value.Body = cloneAbilityContent(value.Body)
		return value
	case CopyStackObject:
		value.SetColors = slices.Clone(value.SetColors)
		if value.DynamicCount.IsDynamic() {
			dynamic := value.DynamicCount.DynamicAmount().Val
			value.DynamicCount = Dynamic(cloneDynamicAmount(&dynamic))
		}
		return value
	case SacrificePermanents:
		value.Selection = cloneSelection(value.Selection)
		return value
	case KeepPermanents:
		value.AffectedSelection = cloneSelection(value.AffectedSelection)
		if value.Keep.IsDynamic() {
			dynamic := value.Keep.DynamicAmount().Val
			value.Keep = Dynamic(cloneDynamicAmount(&dynamic))
		}
		return value
	case ApplyContinuous:
		value.ChooseFrom = cloneGroupReference(value.ChooseFrom)
		value.EndCost = cloneOptionalManaCost(value.EndCost)
		return value
	case TapChosenGroup:
		value.ChooseFrom = cloneGroupReference(value.ChooseFrom)
		return value
	case Attach:
		value.ChooseAttachmentFrom = cloneGroupReference(value.ChooseAttachmentFrom)
		value.ChooseTargetFrom = cloneGroupReference(value.ChooseTargetFrom)
		return value
	default:
		return primitive
	}
}

func cloneResolutionPayment(payment ResolutionPayment) ResolutionPayment {
	cloned := payment
	if payment.ManaCost.Exists {
		cloned.ManaCost.Val = append(cost.Mana(nil), payment.ManaCost.Val...)
	}
	cloned.AdditionalCosts = append([]cost.Additional(nil), payment.AdditionalCosts...)
	if payment.DynamicGenericManaCost.Exists && payment.DynamicGenericManaCost.Val != nil {
		dynamic := cloneDynamicAmount(payment.DynamicGenericManaCost.Val)
		cloned.DynamicGenericManaCost.Val = &dynamic
	}
	if payment.ManaCostMultiplier.Exists && payment.ManaCostMultiplier.Val != nil {
		dynamic := cloneDynamicAmount(payment.ManaCostMultiplier.Val)
		cloned.ManaCostMultiplier.Val = &dynamic
	}
	return cloned
}

func cloneDynamicAmount(dynamic *DynamicAmount) DynamicAmount {
	cloned := *dynamic
	cloned.Group = cloneGroupReference(dynamic.Group)
	if dynamic.Selection != nil {
		selection := cloneSelection(*dynamic.Selection)
		cloned.Selection = &selection
	}
	if dynamic.Player != nil {
		player := *dynamic.Player
		cloned.Player = &player
	}
	if len(dynamic.Operands) != 0 {
		operands := make([]DynamicAmount, len(dynamic.Operands))
		for i := range dynamic.Operands {
			operands[i] = cloneDynamicAmount(&dynamic.Operands[i])
		}
		cloned.Operands = operands
	}
	return cloned
}

func cloneGroupReference(group GroupReference) GroupReference {
	group.selection = cloneSelection(group.selection)
	return group
}

// cloneAdditionalCostChoices deep-copies the printed additional-cost choices so
// a cloned face never shares option, mana, or cost slices with its source.
func cloneAdditionalCostChoices(choices []cost.AdditionalChoice) []cost.AdditionalChoice {
	if len(choices) == 0 {
		return nil
	}
	cloned := make([]cost.AdditionalChoice, len(choices))
	for i := range choices {
		options := make([]cost.AdditionalChoiceOption, len(choices[i].Options))
		for j := range choices[i].Options {
			options[j] = choices[i].Options[j]
			options[j].Mana = append(cost.Mana(nil), choices[i].Options[j].Mana...)
			options[j].Costs = append([]cost.Additional(nil), choices[i].Options[j].Costs...)
		}
		cloned[i] = cost.AdditionalChoice{Options: options}
	}
	return cloned
}

func cloneAlternativeCosts(costs []cost.Alternative) []cost.Alternative {
	cloned := make([]cost.Alternative, len(costs))
	for i := range costs {
		cloned[i] = costs[i]
		if costs[i].ManaCost.Exists {
			cloned[i].ManaCost.Val = append(cost.Mana(nil), costs[i].ManaCost.Val...)
		}
		cloned[i].AdditionalCosts = append([]cost.Additional(nil), costs[i].AdditionalCosts...)
		cloned[i].Conditions = slices.Clone(costs[i].Conditions)
	}
	return cloned
}

// CardInstance represents a specific card in a game — one of the 100 cards
// in a player's deck, or a card created during play. Each CardInstance has a
// unique ID and references an immutable CardDef.
type CardInstance struct {
	// ID is the unique identifier for this card instance in the game.
	ID id.ID

	// Def is the static card definition this instance is based on.
	Def *CardDef

	// Owner is the player who owns this card (the player whose deck it
	// started in). Owner never changes during a game (CR 108.3).
	Owner PlayerID

	// ZoneVersion increments whenever this card changes zones. Event-card
	// references use it to avoid following a card to a new object.
	ZoneVersion uint64
}
