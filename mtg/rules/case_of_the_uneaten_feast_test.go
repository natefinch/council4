package rules

import (
	"testing"

	"github.com/natefinch/council4/mtg/cards/authored"
	"github.com/natefinch/council4/mtg/game"
	"github.com/natefinch/council4/mtg/game/action"
	"github.com/natefinch/council4/mtg/game/cost"
	"github.com/natefinch/council4/mtg/game/types"
	"github.com/natefinch/council4/mtg/game/zone"
	"github.com/natefinch/council4/opt"
)

// Source review: pinned Oracle corpus
// 6da9ced0e19bd384771ab8f14051cc45a8dc90302082b875fa6e039d2399a1b4,
// Oracle 0d8730b5-f7ba-48b0-928d-d8b7685347d3, printing
// ac63941b-3f78-4bd3-8b05-ca12aaaa006c. Exact text:
// "Whenever a creature you control enters, you gain 1 life.
// To solve — You've gained 5 or more life this turn. (If unsolved, solve at
// the beginning of your end step.)
// Solved — Sacrifice this Case: Creature cards in your graveyard gain
// \"You may cast this card from your graveyard\" until end of turn."
// Read all nine WotC rulings dated 2024-02-02 from
// https://api.scryfall.com/cards/ac63941b-3f78-4bd3-8b05-ca12aaaa006c/rulings.
// They define To Solve as an end-step trigger checking its condition both when
// it triggers and resolves; a Solved activated ability can be activated only
// while the Case is solved; solved status persists until the permanent leaves
// and isn't copiable; and solving doesn't remove other abilities.
// Rules review: official rules page https://magic.wizards.com/en/rules links
// https://media.wizards.com/2026/downloads/MagicCompRules%2020261106.txt,
// effective November 6, 2026. Read CR 119.3, 513.1, 601.2a-b, 602.2,
// 602.5, 603.2b, 603.4, 611.2a-c, 702.169a/d, and 720.3a-c.
// These require the end-step threshold trigger and both intervening-if checks,
// an activation gate before paying the sacrifice cost, the ability's resolution
// after its source is sacrificed, and temporary casting permission for
// creature cards in the graveyard.
func TestCaseOfTheUneatenFeast(t *testing.T) {
	t.Run("solves_and_casts_creature_from_graveyard", func(t *testing.T) {
		s := newScenario(t)
		casePermanent := s.permanent(game.Player1, authored.CaseOfTheUneatenFeast.New()).permanent()

		initialLife := s.g.Players[game.Player1].Life
		gainLife(s.g, game.Player1, 4)
		entryCreature := s.hand(game.Player1, caseOfTheUneatenFeastTestCreature("Uneaten Feast entry creature"))
		setMainPhasePriority(s.g, game.Player1)
		if !s.eng.applyAction(s.g, game.Player1, action.CastSpell(entryCreature, nil, 0, nil)) {
			t.Fatal("could not cast the creature that should trigger the Case")
		}
		s.resolveTop()
		if !s.eng.putTriggeredAbilitiesOnStack(s.g) || s.g.Stack.Size() != 1 {
			t.Fatal("the Case did not trigger for its controller's creature entering")
		}
		s.resolveTop()
		if got := s.g.Players[game.Player1].Life; got != initialLife+5 {
			t.Fatalf("life total after gaining four life and resolving the Case's entry trigger = %d, want %d", got, initialLife+5)
		}

		activate := action.ActivateAbility(casePermanent.ObjectID, 0, nil, 0)
		if casePermanent.Solved || actionsContain(s.legalActions(game.Player1), activate) {
			t.Fatal("the Case offered its Solved ability before its To Solve trigger resolved")
		}
		if !queueCaseEndStep(s, game.Player1) || casePermanent.Solved {
			t.Fatal("the Case did not put its qualifying To Solve trigger on the stack while remaining unsolved")
		}
		s.resolveTop()
		if !casePermanent.Solved {
			t.Fatal("the To Solve trigger did not mark the Case solved")
		}

		s.eng.runCleanupStep(s.g, [game.NumPlayers]PlayerAgent{}, &TurnLog{})
		s.g.Turn.TurnNumber++
		setMainPhasePriority(s.g, game.Player1)

		toCast := s.graveyard(game.Player1, caseOfTheUneatenFeastTestCreature("Uneaten Feast graveyard creature"))
		remaining := s.graveyard(game.Player1, caseOfTheUneatenFeastTestCreature("Uneaten Feast remaining creature"))
		noncreature := s.graveyard(game.Player1, &game.CardDef{CardFace: game.CardFace{
			Name:  "Uneaten Feast graveyard sorcery",
			Types: []types.Card{types.Sorcery},
		}})
		if !actionsContain(s.legalActions(game.Player1), activate) ||
			!s.eng.applyAction(s.g, game.Player1, activate) {
			t.Fatal("the solved Case did not offer and accept its sacrifice activation")
		}
		if _, live := permanentByObjectID(s.g, casePermanent.ObjectID); live ||
			!s.g.Players[game.Player1].Graveyard.Contains(casePermanent.CardInstanceID) {
			t.Fatal("activating the Solved ability did not sacrifice the Case")
		}
		s.resolveTop()

		if !canCastSpellsFromZoneByRuleEffect(s.g, game.Player1, toCast, zone.Graveyard, game.FaceFront, false) ||
			!canCastSpellsFromZoneByRuleEffect(s.g, game.Player1, remaining, zone.Graveyard, game.FaceFront, false) {
			t.Fatal("the resolved ability did not grant temporary permission to creature cards in the graveyard")
		}
		if canCastSpellsFromZoneByRuleEffect(s.g, game.Player1, noncreature, zone.Graveyard, game.FaceFront, false) {
			t.Fatal("the Case granted graveyard casting permission to a noncreature card")
		}

		cast := action.CastSpellFromZone(toCast, zone.Graveyard, nil, 0, nil)
		if !actionsContain(s.legalActions(game.Player1), cast) || !s.eng.applyAction(s.g, game.Player1, cast) {
			t.Fatal("could not cast the permitted creature from the graveyard")
		}
		s.resolveTop()
		found := false
		for _, permanent := range s.g.Battlefield {
			if permanent.CardInstanceID == toCast {
				found = true
				break
			}
		}
		if !found || !s.g.Players[game.Player1].Graveyard.Contains(remaining) {
			t.Fatal("the creature cast from the graveyard did not resolve onto the battlefield")
		}

		s.eng.runCleanupStep(s.g, [game.NumPlayers]PlayerAgent{}, &TurnLog{})
		if canCastSpellsFromZoneByRuleEffect(s.g, game.Player1, remaining, zone.Graveyard, game.FaceFront, false) {
			t.Fatal("the Case's graveyard casting permission lasted beyond end of turn")
		}
	})
}

func caseOfTheUneatenFeastTestCreature(name string) *game.CardDef {
	return &game.CardDef{CardFace: game.CardFace{
		Name:         name,
		ManaCost:     opt.Val(cost.Mana{}),
		Types:        []types.Card{types.Creature},
		Power:        opt.Val(game.PT{Value: 1}),
		Toughness:    opt.Val(game.PT{Value: 1}),
		SpellAbility: opt.Val(game.AbilityContent{}),
	}}
}
