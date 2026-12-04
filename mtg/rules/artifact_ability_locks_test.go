package rules

import (
	"testing"

	"github.com/natefinch/council4/mtg/cards"
	"github.com/natefinch/council4/mtg/game"
	"github.com/natefinch/council4/mtg/game/action"
	"github.com/natefinch/council4/mtg/game/cost"
	"github.com/natefinch/council4/mtg/game/mana"
	"github.com/natefinch/council4/mtg/game/types"
	"github.com/natefinch/council4/opt"
)

func artifactAbilityLockManaArtifact() *game.CardDef {
	return &game.CardDef{CardFace: game.CardFace{
		Name:          "Test Mana Artifact",
		Types:         []types.Card{types.Artifact},
		ManaAbilities: []game.ManaAbility{game.TapManaAbility(mana.U)},
	}}
}

func artifactAbilityLockActivatedArtifact() *game.CardDef {
	return &game.CardDef{CardFace: game.CardFace{
		Name:  "Test Activated Artifact",
		Types: []types.Card{types.Artifact},
		ActivatedAbilities: []game.ActivatedAbility{{
			Text:     "You gain 1 life.",
			ManaCost: opt.Val(cost.Mana{cost.O(1)}),
			Content: game.Mode{Sequence: []game.Instruction{{
				Primitive: game.GainLife{Amount: game.Fixed(1), Player: game.ControllerReference()},
			}}}.Ability(),
		}},
	}}
}

func castArtifactAbilityLockWithRegistry(t *testing.T, g *game.Game, e *Engine, registry *cards.Registry, registryID string, generic int, colored mana.Color) *game.Permanent {
	t.Helper()
	cardID := addCardToHand(g, game.Player1, lifetimeDefinition(t, registry, registryID))
	g.Players[game.Player1].ManaPool.Add(mana.C, generic)
	if colored != mana.C {
		g.Players[game.Player1].ManaPool.Add(colored, 1)
	}
	cast := action.CastSpell(cardID, nil, 0, nil)
	if !containsAction(e.legalActions(g, game.Player1), cast) {
		t.Fatalf("%s was not legally castable for its printed cost", registryID)
	}
	if !e.applyAction(g, game.Player1, cast) {
		t.Fatalf("%s could not be cast", registryID)
	}
	e.resolveTopOfStack(g, &TurnLog{})
	permanent := permanentByCardID(g, cardID)
	if permanent == nil {
		t.Fatalf("%s did not resolve as a permanent", registryID)
	}
	return permanent
}

func blueArtifactLockTestSpell() *game.CardDef {
	return &game.CardDef{CardFace: game.CardFace{
		Name:     "Test Blue Spell",
		ManaCost: opt.Val(cost.Mana{cost.U}),
		Types:    []types.Card{types.Instant},
	}}
}

// Source review: pinned-corpus SHA-256 6da9ced0e19bd384771ab8f14051cc45a8dc90302082b875fa6e039d2399a1b4;
// Collector Ouphe, Oracle ID 0c4bc9ea-a5fd-4f44-96a1-5448eee228c4, MH1 #158,
// printing revision 085107a2-c1ec-473c-81d8-23e5a7197776, {1}{G}, Creature — Ouphe 2/2;
// Oracle: “Activated abilities of artifacts can't be activated.” Full WotC rulings
// response retrieved 2026-12-04 from https://api.scryfall.com/cards/085107a2-c1ec-473c-81d8-23e5a7197776/rulings
// (4 rulings) retained at .cardwork/artifact-ability-locks-20261204/sources/collector-ouphe-rulings.json;
// it confirms mana abilities are included, only battlefield artifacts are affected, and
// cycling/off-battlefield activations remain possible. Read run-pinned official CR effective
// 2026-09-25 (SHA-256 8d860e451f20f38865b725b42d82feb714c725373dd8f3b32b8652b3eeb070ca)
// at https://media.wizards.com/2026/downloads/MagicCompRules%2020260925.txt and current official CR effective 2026-11-06 at https://media.wizards.com/2026/downloads/MagicCompRules%2020261106.txt
// (SHA-256 524f5195a1e5f54bb13c735edf399ac717a4458e2713f398d1a3e6877186b829); both official
// TXT copies are retained as MagicCompRules-20260925.txt and MagicCompRules-20261106.txt under
// .cardwork/artifact-ability-locks-20261204/sources/. Read §§113.3b, 113.6b/j, 602.1a,
// 602.2a-b, 604.1-2, 605.1a, 611.3a-b: activation is prohibited for battlefield artifact
// sources, including mana abilities, while the static source applies.
func TestCollectorOupheBlocksArtifactManaAbility(t *testing.T) {
	g, e, registry := lifetimeGame(t)
	artifact := addCombatPermanent(g, game.Player1, artifactAbilityLockManaArtifact())
	spellID := addCardToHand(g, game.Player1, blueArtifactLockTestSpell())
	castBlueSpell := action.CastSpell(spellID, nil, 0, nil)
	if !containsAction(e.legalActions(g, game.Player1), castBlueSpell) {
		t.Fatal("artifact mana ability did not make the blue spell castable before Collector Ouphe")
	}

	lock := castArtifactAbilityLockWithRegistry(t, g, e, registry, "0c4bc9ea-a5fd-4f44-96a1-5448eee228c4", 1, mana.G)
	if lock == nil {
		t.Fatal("Collector Ouphe did not enter the battlefield")
	}
	if containsAction(e.legalActions(g, game.Player1), castBlueSpell) {
		t.Fatal("Collector Ouphe still allowed its controller to activate the artifact's mana ability")
	}
	if e.applyAction(g, game.Player1, castBlueSpell) {
		t.Fatal("the blue spell was cast using an artifact mana ability prohibited by Collector Ouphe")
	}
	if artifact.Tapped {
		t.Fatal("the prohibited artifact mana ability tapped its source")
	}
}

// Source review: pinned-corpus SHA-256 6da9ced0e19bd384771ab8f14051cc45a8dc90302082b875fa6e039d2399a1b4;
// Stony Silence, Oracle ID 12c63a45-7eb2-4262-b571-3358182f5610, MM3 #25,
// printing revision 8e7faede-f794-4bda-9d64-21390ba19266, {1}{W}, Enchantment;
// Oracle: “Activated abilities of artifacts can't be activated.” Full WotC rulings
// response retrieved 2026-12-04 from https://api.scryfall.com/cards/8e7faede-f794-4bda-9d64-21390ba19266/rulings
// (3 rulings) retained at .cardwork/artifact-ability-locks-20261204/sources/stony-silence-rulings.json;
// it confirms mana abilities are included, the restriction is battlefield-only, and
// triggered abilities are unaffected. Read run-pinned official CR effective 2026-09-25
// (SHA-256 8d860e451f20f38865b725b42d82feb714c725373dd8f3b32b8652b3eeb070ca) and current
// official CR effective 2026-11-06 at https://media.wizards.com/2026/downloads/MagicCompRules%2020261106.txt
// (SHA-256 524f5195a1e5f54bb13c735edf399ac717a4458e2713f398d1a3e6877186b829); both official
// TXT copies are retained as MagicCompRules-20260925.txt and MagicCompRules-20261106.txt under
// .cardwork/artifact-ability-locks-20261204/sources/. Read §§113.3b, 113.6b/j, 602.1a,
// 602.2a-b, 604.1-2, 605.1a, 611.3a-b: the continuous restriction applies while Stony
// Silence is on the battlefield and prevents activating artifact abilities.
func TestStonySilenceBlocksArtifactActivatedAbility(t *testing.T) {
	g, e, registry := lifetimeGame(t)
	artifact := addCombatPermanent(g, game.Player1, artifactAbilityLockActivatedArtifact())
	g.Players[game.Player1].ManaPool.Add(mana.C, 1)
	activate := action.ActivateAbility(artifact.ObjectID, 0, nil, 0)
	if !containsAction(e.legalActions(g, game.Player1), activate) {
		t.Fatal("artifact life-gain ability was not otherwise activatable before Stony Silence")
	}

	lock := castArtifactAbilityLockWithRegistry(t, g, e, registry, "12c63a45-7eb2-4262-b571-3358182f5610", 1, mana.W)
	if lock == nil {
		t.Fatal("Stony Silence did not enter the battlefield")
	}
	g.Turn.PriorityPlayer = game.Player1
	if containsAction(e.legalActions(g, game.Player1), activate) {
		t.Fatal("Stony Silence still allowed its controller to activate an artifact ability")
	}
	life := g.Players[game.Player1].Life
	if e.applyAction(g, game.Player1, activate) {
		t.Fatal("artifact life-gain ability activated through Stony Silence")
	}
	if g.Players[game.Player1].Life != life {
		t.Fatal("prohibited artifact ability changed its controller's life")
	}
}

// Source review: pinned-corpus SHA-256 6da9ced0e19bd384771ab8f14051cc45a8dc90302082b875fa6e039d2399a1b4;
// Null Rod, Oracle ID 2f83ca86-e23d-40f7-8085-6928d8cfef9b, VMA #278,
// printing revision 73ac9f52-e6ff-4e6f-9733-fe24a5fb4b4e, {2}, Artifact;
// Oracle: “Activated abilities of artifacts can't be activated.” Full WotC rulings
// response retrieved 2026-12-04 from https://api.scryfall.com/cards/73ac9f52-e6ff-4e6f-9733-fe24a5fb4b4e/rulings
// (4 rulings) retained at .cardwork/artifact-ability-locks-20261204/sources/null-rod-rulings.json;
// it confirms all artifact activations including mana abilities are stopped, but triggered
// and static abilities are not, and only battlefield artifacts are covered. Read run-pinned
// official CR effective 2026-09-25 (SHA-256 8d860e451f20f38865b725b42d82feb714c725373dd8f3b32b8652b3eeb070ca) and current official CR effective 2026-11-06 (SHA-256 524f5195a1e5f54bb13c735edf399ac717a4458e2713f398d1a3e6877186b829); both retained under .cardwork/artifact-ability-locks-20261204/sources/. Read §§113.3b, 113.6b/j, 602.1a, 602.2a-b, 604.1-2, 605.1a, 611.3a-b: the continuous rule effect prohibits all activation of artifact abilities while Null Rod applies.
func TestNullRodBlocksOpponentArtifactActivatedAbility(t *testing.T) {
	g, e, registry := lifetimeGame(t)
	artifact := addCombatPermanent(g, game.Player2, artifactAbilityLockActivatedArtifact())
	g.Players[game.Player2].ManaPool.Add(mana.C, 1)
	activate := action.ActivateAbility(artifact.ObjectID, 0, nil, 0)
	g.Turn.PriorityPlayer = game.Player2
	if !containsAction(e.legalActions(g, game.Player2), activate) {
		t.Fatal("opponent artifact ability was not otherwise activatable before Null Rod")
	}

	g.Turn.PriorityPlayer = game.Player1
	lock := castArtifactAbilityLockWithRegistry(t, g, e, registry, "2f83ca86-e23d-40f7-8085-6928d8cfef9b", 2, mana.C)
	if lock == nil {
		t.Fatal("Null Rod did not enter the battlefield")
	}
	g.Turn.PriorityPlayer = game.Player2
	if containsAction(e.legalActions(g, game.Player2), activate) {
		t.Fatal("Null Rod still allowed an opponent to activate an artifact ability")
	}
	life := g.Players[game.Player2].Life
	if e.applyAction(g, game.Player2, activate) {
		t.Fatal("opponent artifact ability activated through Null Rod")
	}
	if g.Players[game.Player2].Life != life {
		t.Fatal("prohibited opponent artifact ability changed life")
	}
}
