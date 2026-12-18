package rules

import (
	"testing"

	"github.com/natefinch/council4/mtg/game"
	"github.com/natefinch/council4/mtg/game/types"
	"github.com/natefinch/council4/opt"
)

// Source review: Sandskin, Oracle 13628636-7fc1-426e-abac-07fc35caf81b,
// printing 80b59844-c9d4-4bc1-86e6-4cc596d9165d. Scryfall card endpoint https://api.scryfall.com/cards/80b59844-c9d4-4bc1-86e6-4cc596d9165d and rulings
// URL https://api.scryfall.com/cards/80b59844-c9d4-4bc1-86e6-4cc596d9165d/rulings
// were retrieved 2026-12-18. Oracle: "Enchant creature. Prevent all
// combat damage that would be dealt to and dealt by enchanted creature." Rulings
// response: empty. CR source: WotC Comprehensive Rules TXT, effective Nov 6,
// 2026, https://media.wizards.com/2026/downloads/MagicCompRules%2020261106.txt.
// Read 303.4a-b,m and 702.5a (Aura target/attachment and meaning of enchanted),
// 120.2a, 510.1-2, 120.4b, and 615.1, 615.1a, 615.4, 615.6 (combat damage and
// continuous prevention before damage is dealt). The Aura's current attachment
// matches either the source or recipient of the combat damage.
// Source review: Ghostly Possession, Oracle 8104a51d-f07b-45d6-aaa7-c6386d6de8bf,
// printing c11eb854-4c03-4abd-aaf1-9718608a34b3. Scryfall card endpoint https://api.scryfall.com/cards/c11eb854-4c03-4abd-aaf1-9718608a34b3 and rulings
// URL https://api.scryfall.com/cards/c11eb854-4c03-4abd-aaf1-9718608a34b3/rulings
// were retrieved 2026-12-18. Oracle: "Enchant creature. Enchanted
// creature has flying. Prevent all combat damage that would be dealt to and dealt
// by enchanted creature." Rulings response: empty. Same WotC CR edition/URL;
// read 303.4a-b,m, 702.5a, 613.1f and 702.9a-c (target/attachment, layer-6
// ability addition, and flying), plus 120.2a, 510.1-2, 120.4b, 615.1, 615.1a,
// 615.4, 615.6 (combat damage and prevention).
// Source review: Gaseous Form, Oracle 896af9a9-12a2-4dd6-957c-e52150b5f3a2,
// printing c5464250-a6a9-4399-a67f-2488073794e9. Scryfall card endpoint https://api.scryfall.com/cards/c5464250-a6a9-4399-a67f-2488073794e9 and rulings
// URL https://api.scryfall.com/cards/c5464250-a6a9-4399-a67f-2488073794e9/rulings
// were retrieved 2026-12-18. Oracle: "Enchant creature. Prevent all
// combat damage that would be dealt to and dealt by enchanted creature." Rulings
// response (2016-06-08): "The enchanted creature can still attack and block."
// Same WotC CR edition/URL; read 303.4a-b,m, 702.5a, 120.2a, 510.1-2, 120.4b,
// and 615.1, 615.1a, 615.4, 615.6. The ruling confirms the Aura changes damage,
// not attack/block legality.
func TestAuraAttachedCreatureCombatDamagePrevention(t *testing.T) {
	g := game.NewGame([game.NumPlayers]game.PlayerConfig{})
	engine := NewEngine(nil)
	first := addCombatCreaturePermanentWithPower(g, game.Player1, 4)
	second := addCombatCreaturePermanentWithPower(g, game.Player1, 2)
	blocker := addCombatCreaturePermanentWithPower(g, game.Player2, 3)
	aura := addCombatPermanent(g, game.Player1, &game.CardDef{CardFace: game.CardFace{
		Name:     "Combat Prevention Aura",
		Types:    []types.Card{types.Enchantment},
		Subtypes: []types.Sub{types.Aura},
		StaticAbilities: []game.StaticAbility{{
			KeywordAbilities: []game.KeywordAbility{game.EnchantKeyword{Target: game.TargetSpec{
				Allow:     game.TargetAllowPermanent,
				Selection: opt.Val(game.Selection{RequiredTypes: []types.Card{types.Creature}}),
			}}},
		}},
		ReplacementAbilities: []game.ReplacementAbility{
			game.CombatDamagePreventionToOrByAttachedReplacement("Prevent all combat damage that would be dealt to and dealt by enchanted creature."),
		},
	}})
	registerPermanentReplacementEffects(g, aura)
	if !attachPermanent(g, aura, first) {
		t.Fatal("could not attach Aura to the first creature")
	}

	g.Turn.Phase = game.PhaseCombat
	g.Turn.Step = game.StepCombatDamage
	g.Combat = &game.CombatState{Attackers: []game.AttackDeclaration{
		{Attacker: first.ObjectID, Target: game.AttackTarget{Player: game.Player2}},
		{Attacker: second.ObjectID, Target: game.AttackTarget{Player: game.Player2}},
	}}
	life := g.Players[game.Player2].Life
	engine.resolveCombatDamage(g, &TurnLog{})
	if lost := life - g.Players[game.Player2].Life; lost != 2 {
		t.Fatalf("combat damage to defending player = %d, want 2 from only the unenchanted attacker", lost)
	}

	if !attachPermanent(g, aura, second) {
		t.Fatal("could not move Aura to the second creature")
	}

	g.Combat = blockedCombat(second, blocker)
	g.Combat.Attackers = append(g.Combat.Attackers, game.AttackDeclaration{
		Attacker: first.ObjectID, Target: game.AttackTarget{Player: game.Player2},
	})
	life = g.Players[game.Player2].Life
	engine.resolveCombatDamage(g, &TurnLog{})
	if lost := life - g.Players[game.Player2].Life; lost != 4 {
		t.Fatalf("combat damage to defending player after reattachment = %d, want 4 from the former host", lost)
	}
	if got := markedDamage(t, g, second); got != 0 {
		t.Errorf("combat damage dealt to enchanted creature = %d, want 0", got)
	}
	if got := markedDamage(t, g, blocker); got != 0 {
		t.Errorf("combat damage dealt by enchanted creature to its blocker = %d, want 0", got)
	}
	if dealt := dealPlayerDamage(g, second.CardInstanceID, second.ObjectID, game.Player1, game.Player2, 1, false); dealt != 1 {
		t.Errorf("noncombat damage dealt by enchanted creature = %d, want 1", dealt)
	}
	if dealt := dealPermanentDamage(g, blocker.CardInstanceID, blocker.ObjectID, game.Player2, second, 1, false); dealt != 1 {
		t.Errorf("noncombat damage dealt to enchanted creature = %d, want 1", dealt)
	}
}
