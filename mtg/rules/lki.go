package rules

import (
	"maps"
	"slices"

	"github.com/natefinch/council4/mtg/game"
	"github.com/natefinch/council4/mtg/game/color"
	"github.com/natefinch/council4/mtg/game/counter"
	"github.com/natefinch/council4/mtg/game/id"
	"github.com/natefinch/council4/mtg/game/types"
	"github.com/natefinch/council4/mtg/game/zone"
	"github.com/natefinch/council4/opt"
)

func optionalInt(value int, ok bool) opt.V[int] {
	if !ok {
		return opt.V[int]{}
	}
	return opt.Val(value)
}

func snapshotPermanent(g *game.Game, permanent *game.Permanent, zoneType zone.Type) game.ObjectSnapshot {
	values := effectivePermanentValues(g, permanent)
	basePowerValues := permanentValuesBeforeLayer(g, permanent, game.LayerPowerToughnessModify)
	copiableDef, _ := permanentCopyDef(g, permanent)
	snapshot := game.ObjectSnapshot{
		ObjectID:     permanent.ObjectID,
		CardID:       permanent.CardInstanceID,
		TokenName:    permanentTokenName(permanent),
		TokenDef:     permanent.TokenDef,
		CopiableDef:  copiableDef,
		Face:         permanent.Face,
		FaceDown:     permanent.FaceDown,
		FaceDownFace: permanent.FaceDownFace,
		FaceDownKind: permanent.FaceDownKind,
		MergedCards:  append([]game.MergedCard(nil), permanent.MergedCards...),
		Name:         values.name,
		Owner:        permanent.Owner,
		Controller:   values.controller,
		FromZone:     zoneType,
		Tapped:       permanent.Tapped,
		Prepared:     permanent.Prepared,
		Attacking:    combatStateMatches(g, permanent, game.CombatStateAttacking),
		Blocking:     combatStateMatches(g, permanent, game.CombatStateBlocking),
		Colors:       append([]color.Color(nil), values.colors...),
		Supertypes:   append([]types.Super(nil), values.supertypes...),
		Types:        append([]types.Card(nil), values.types...),
		Subtypes:     append([]types.Sub(nil), values.subtypes...),
		Power:        optionalInt(values.power, values.powerOK),
		BasePower:    optionalInt(basePowerValues.power, basePowerValues.powerOK),
		Toughness:    optionalInt(values.toughness, values.toughnessOK),
		Keywords:     effectiveKeywords(values),
		EntryChoices: cloneChoiceResults(permanent.EntryChoices),
		MarkedDamage: permanent.MarkedDamage,
		Attachments:  append([]id.ID(nil), permanent.Attachments...),
		SaddleContributorIDs: append(
			[]id.ID(nil),
			permanent.SaddleContributorIDs...,
		),
		SneakPaid:        permanent.SneakPaid,
		SneakPaidTurn:    permanent.SneakPaidTurn,
		AttachedTo:       permanent.AttachedTo,
		AttachedToPlayer: permanent.AttachedToPlayer,
		ZoneOrderIndex:   -1,
	}
	if permanent.Blitzed {
		for i, body := range values.abilities {
			if body == game.BlitzDeathTriggeredBody {
				snapshot.BlitzDeathTrigger = opt.Val(values.triggerOrigins[i])
				break
			}
		}
	}
	if slices.ContainsFunc(permanent.Stickers, func(p game.PlacedSticker) bool { return p.Sticker.Kind == game.StickerAbility }) {
		snapshot.StickeredAbilities = append([]game.Ability{}, values.abilities...)
		snapshot.StickeredOrigins = maps.Clone(values.triggerOrigins)
	}
	if !permanent.Token {
		if card, ok := g.GetCardInstance(permanent.CardInstanceID); ok {
			snapshot.ZoneCards = append(snapshot.ZoneCards, game.ZoneCardSnapshot{
				CardID:      card.ID,
				ZoneVersion: card.ZoneVersion + 1,
			})
		}
	}
	for _, component := range permanent.MergedCards {
		if component.CardInstanceID == 0 {
			continue
		}
		if card, ok := g.GetCardInstance(component.CardInstanceID); ok {
			snapshot.ZoneCards = append(snapshot.ZoneCards, game.ZoneCardSnapshot{
				CardID:      card.ID,
				ZoneVersion: card.ZoneVersion + 1,
			})
		}
	}
	snapshot.Counters = cloneCounters(permanent.Counters)
	effects := activeRuleEffects(g)
	for i := range effects {
		effect := &effects[i]
		if effect.SourceObjectID == permanent.ObjectID {
			snapshot.RuleEffectKinds = append(snapshot.RuleEffectKinds, effect.Kind)
		}
	}
	return snapshot
}

func cloneChoiceResults(choices map[game.ChoiceKey]game.ResolutionChoiceResult) map[game.ChoiceKey]game.ResolutionChoiceResult {
	if choices == nil {
		return nil
	}
	cloned := make(map[game.ChoiceKey]game.ResolutionChoiceResult, len(choices))
	maps.Copy(cloned, choices)
	return cloned
}

func effectiveKeywords(values permanentEffectiveValues) []game.Keyword {
	var keywords []game.Keyword
	values.keywords.each(func(keyword game.Keyword) {
		keywords = append(keywords, keyword)
	})
	return keywords
}

func cloneCounters(counters counter.Set) counter.Set {
	var cloned counter.Set
	for kind, amount := range counters.All() {
		cloned.Add(kind, amount)
	}
	return cloned
}

func rememberLastKnown(g *game.Game, snapshot *game.ObjectSnapshot) {
	if snapshot.ObjectID == 0 {
		return
	}
	if g.LastKnownInformation == nil {
		g.LastKnownInformation = make(map[id.ID]game.ObjectSnapshot)
	}
	g.LastKnownInformation[snapshot.ObjectID] = *snapshot
}

// snapshotStackSpell builds a minimal ObjectSnapshot for a resolving StackSpell
// so that protection checks can consult the correct face after the object has
// been removed from the stack (CR 702.16c).
func snapshotStackSpell(g *game.Game, obj *game.StackObject) game.ObjectSnapshot {
	snapshot := game.ObjectSnapshot{
		ObjectID:   obj.ID,
		CardID:     obj.SourceID,
		Face:       obj.Face,
		Owner:      obj.Controller,
		Controller: obj.Controller,
	}
	if def, ok := stackSpellCharacteristicsDef(g, obj); ok {
		snapshot.Name = def.Name
		var keywords keywordSet
		for index := range def.AbilityCount() {
			addBodyKeywords(&keywords, def.BodyAt(index))
		}
		keywords.each(func(keyword game.Keyword) {
			snapshot.Keywords = append(snapshot.Keywords, keyword)
		})
		snapshot.Colors = def.Colors
		snapshot.Types = append([]types.Card(nil), def.Types...)
		snapshot.Subtypes = append([]types.Sub(nil), def.Subtypes...)
		power, powerOK := ptValue(g, nil, obj.Controller, ptPtr(def.Power), nil)
		toughness, toughnessOK := ptValue(g, nil, obj.Controller, ptPtr(def.Toughness), nil)
		if !obj.Copy {
			snapshot.Counters = cloneCounters(g.CardCounters[obj.SourceID])
		}
		powerDelta, toughnessDelta := snapshot.Counters.PowerToughnessDelta()
		snapshot.Power = optionalInt(power+powerDelta, powerOK)
		snapshot.Toughness = optionalInt(toughness+toughnessDelta, toughnessOK)
	}
	return snapshot
}

func lastKnownObject(g *game.Game, objectID id.ID) (game.ObjectSnapshot, bool) {
	if objectID == 0 {
		return game.ObjectSnapshot{}, false
	}
	snapshot, ok := g.LastKnownInformation[objectID]
	return snapshot, ok
}

// abilitySourceLastKnownPermanent returns the source permanent of an activated
// or triggered ability on the stack: the live permanent while it remains the
// same battlefield object, otherwise a read-only stand-in built from its
// last-known information (CR 113.7a, 608.2h). The stand-in preserves the source
// object's identity so source-relative checks ("another Human", "this
// creature") keep naming the original object after it leaves; a card that
// re-enters is a new object (CR 400.7) and does not match. It returns nil for
// spells and for sources that never left the battlefield as a permanent.
func abilitySourceLastKnownPermanent(g *game.Game, obj *game.StackObject) *game.Permanent {
	if obj == nil || obj.SourceID == 0 ||
		obj.Kind != game.StackActivatedAbility && obj.Kind != game.StackTriggeredAbility {
		return nil
	}
	if permanent, ok := permanentByObjectID(g, obj.SourceID); ok {
		return permanent
	}
	snapshot, ok := lastKnownObject(g, obj.SourceID)
	if !ok || snapshot.FromZone != zone.Battlefield {
		return nil
	}
	return &game.Permanent{
		ObjectID:         snapshot.ObjectID,
		CardInstanceID:   snapshot.CardID,
		Owner:            snapshot.Owner,
		Controller:       snapshot.Controller,
		Face:             snapshot.Face,
		FaceDown:         snapshot.FaceDown,
		FaceDownFace:     snapshot.FaceDownFace,
		FaceDownKind:     snapshot.FaceDownKind,
		MergedCards:      append([]game.MergedCard(nil), snapshot.MergedCards...),
		Token:            snapshot.TokenDef != nil || snapshot.CardID == 0,
		TokenDef:         snapshot.TokenDef,
		Counters:         cloneCounters(snapshot.Counters),
		EntryChoices:     cloneChoiceResults(snapshot.EntryChoices),
		Attachments:      append([]id.ID(nil), snapshot.Attachments...),
		AttachedTo:       snapshot.AttachedTo,
		AttachedToPlayer: snapshot.AttachedToPlayer,
		SneakPaid:        snapshot.SneakPaid,
		SneakPaidTurn:    snapshot.SneakPaidTurn,
	}
}

func linkedObjectSourceKey(g *game.Game, obj *game.StackObject, linkID string) game.LinkedObjectKey {
	if obj != nil {
		if address, exists := obj.LocalLinkedProducts[game.LinkedKey(linkID)]; exists {
			return address
		}
	}
	sourceID, sourceObjectID := damageSourceIDs(g, obj)
	if sourceID == 0 {
		sourceID = sourceObjectID
	}
	return game.LinkedObjectKey{SourceID: sourceID, LinkID: linkID}
}

// linkedObjectByObjectKey keys a linked object by the source permanent's object
// identity rather than its card identity. It backs imprint links (Chrome Mox),
// which must follow the specific object: a permanent keeps its card-instance ID
// across zone changes but gets a fresh object ID each time it enters, so a
// re-entered object resolves to a different key and finds no prior imprint. All
// game IDs come from one monotonic generator, so an object ID never collides
// with a card-instance-scoped key in the shared LinkedObjects map.
func linkedObjectByObjectKey(g *game.Game, obj *game.StackObject, linkID string) game.LinkedObjectKey {
	if obj != nil {
		if address, exists := obj.LocalLinkedProducts[game.LinkedKey(linkID)]; exists {
			return address
		}
	}
	_, sourceObjectID := damageSourceIDs(g, obj)
	return game.LinkedObjectKey{SourceID: sourceObjectID, LinkID: linkID}
}

func rememberLinkedObject(g *game.Game, key game.LinkedObjectKey, ref game.LinkedObjectRef) {
	if key.SourceID == 0 || key.LinkID == "" || (ref.ObjectID == 0 && ref.CardID == 0) {
		return
	}
	if g.LinkedObjects == nil {
		g.LinkedObjects = make(map[game.LinkedObjectKey][]game.LinkedObjectRef)
	}
	g.LinkedObjects[key] = append(g.LinkedObjects[key], ref)
}

func linkedObjects(g *game.Game, key game.LinkedObjectKey) []game.LinkedObjectRef {
	if key.SourceID == 0 || key.LinkID == "" {
		return nil
	}
	return append([]game.LinkedObjectRef(nil), g.LinkedObjects[key]...)
}

func clearLinkedObjects(g *game.Game, key game.LinkedObjectKey) {
	if key.SourceID == 0 || key.LinkID == "" {
		return
	}
	delete(g.LinkedObjects, key)
}
