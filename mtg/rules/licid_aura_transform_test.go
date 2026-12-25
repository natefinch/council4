package rules

import (
	"slices"
	"testing"

	"github.com/natefinch/council4/mtg/cards"
	"github.com/natefinch/council4/mtg/game"
	"github.com/natefinch/council4/mtg/game/action"
	"github.com/natefinch/council4/mtg/game/color"
	"github.com/natefinch/council4/mtg/game/mana"
	"github.com/natefinch/council4/mtg/game/types"
	"github.com/natefinch/council4/opt"
)

const (
	glidingLicidTestOracleID    = "a07b8619-224d-46d0-a17a-38d04aba574e"
	dominatingLicidTestOracleID = "ae2804c6-fb38-4845-ae21-7f41a766cbba"
	calmingLicidTestOracleID    = "93d20859-249f-47ae-8f6d-095228e7b6e9"
	convulsingLicidTestOracleID = "893c88cb-72ba-4f54-809c-bfac4d6efb74"
)

func TestLicidAuraTransforms(t *testing.T) {
	t.Run("Tempting Licid", func(t *testing.T) {
		// Source review: pinned Oracle corpus SHA-256
		// 6da9ced0e19bd384771ab8f14051cc45a8dc90302082b875fa6e039d2399a1b4;
		// Tempting Licid Oracle ID 3b2206ed-55e9-4735-b969-59d9e089bb10,
		// printing da7f3e0b-0600-4451-b621-e40c902a16cb, text "{G}, {T}: This
		// creature loses this ability and becomes an Aura enchantment with
		// enchant creature. Attach it to target creature. You may pay {G} to
		// end this effect. All creatures able to block enchanted creature do
		// so." Its Scryfall rulings URL
		// https://api.scryfall.com/cards/da7f3e0b-0600-4451-b621-e40c902a16cb/rulings
		// was retrieved 2026-12-25 and returned two WotC rulings dated
		// 2013-04-15: paying to end the effect is a special action and can't be
		// responded to; if the controller pays while an enchantment-only spell
		// targets the transformed Licid, it stops being an enchantment and the
		// spell has no legal target.
		// Wizards Comprehensive Rules effective 2026-09-25,
		// https://media.wizards.com/2026/downloads/MagicCompRules%2020260925.pdf
		// (verified local PDF .cardwork/MagicCompRules-20260925.pdf, SHA-256
		// 674241213075cd581dd3255567ebeec7b40ffae3a27c6a3bd99218af6b2b6659):
		// read 113.7a, 113.10b, 116.2c, 303.4b/c/e/j, 602.2a-b, 611.2a/c,
		// 613.1d/f, 701.3a-b, 702.5a, and 509.1c. These require the activated
		// ability to resolve independently of its lost source ability; the
		// layer-4 Aura and layer-6 Enchant restriction to exist before the
		// legal attachment; an indefinite resolving effect with an optional
		// special-action end cost; and every able blocker to satisfy the
		// blocking requirement.
		g, engine, licid, host := prepareLicidAuraScenario(
			t, "3b2206ed-55e9-4735-b969-59d9e089bb10", "Tempting Licid", mana.G, 2,
		)
		first := addCombatPermanent(g, game.Player2, creatureFixture("First able blocker", color.White))
		second := addCombatPermanent(g, game.Player2, creatureFixture("Second able blocker", color.Blue))
		g.Turn.Phase, g.Turn.Step = game.PhaseCombat, game.StepDeclareBlockers
		g.Combat = &game.CombatState{Attackers: []game.AttackDeclaration{{
			Attacker: host.ObjectID,
			Target:   game.AttackTarget{Player: game.Player2},
		}}}

		if blocksLegal(g, blockPairs([2]*game.Permanent{first, host})) {
			t.Fatal("one able blocker was legal while another able blocker stayed back")
		}
		if !blocksLegal(g, blockPairs(
			[2]*game.Permanent{first, host},
			[2]*game.Permanent{second, host},
		)) {
			t.Fatal("the declaration assigning every able creature to block was illegal")
		}
		if !isAuraPermanent(g, licid) || licid.AttachedTo.Val != host.ObjectID {
			t.Fatal("Tempting Licid stopped being an attached Aura during the blocking scenario")
		}
		endLicidAuraEffect(t, g, engine, licid, mana.G)
	})

	t.Run("Corrupting Licid", func(t *testing.T) {
		// Source review: pinned Oracle corpus SHA-256
		// 6da9ced0e19bd384771ab8f14051cc45a8dc90302082b875fa6e039d2399a1b4;
		// Corrupting Licid Oracle ID 503ddd47-4b0c-4a2a-b77a-fb321044b438,
		// printing c12c6548-20e6-4697-ba26-e711590f9e28, text "{B}, {T}: This
		// creature loses this ability and becomes an Aura enchantment with
		// enchant creature. Attach it to target creature. You may pay {B} to
		// end this effect. Enchanted creature has fear. (It can't be blocked
		// except by artifact creatures and/or black creatures.)" Its Scryfall
		// rulings URL
		// https://api.scryfall.com/cards/c12c6548-20e6-4697-ba26-e711590f9e28/rulings
		// was retrieved 2026-12-25 and returned two WotC rulings dated
		// 2013-04-15: paying to end the effect is a special action and can't be
		// responded to; if the controller pays while an enchantment-only spell
		// targets the transformed Licid, it stops being an enchantment and the
		// spell has no legal target.
		// Wizards Comprehensive Rules effective 2026-09-25,
		// https://media.wizards.com/2026/downloads/MagicCompRules%2020260925.pdf
		// (verified local PDF .cardwork/MagicCompRules-20260925.pdf, SHA-256
		// 674241213075cd581dd3255567ebeec7b40ffae3a27c6a3bd99218af6b2b6659):
		// read 113.7a, 113.10b, 116.2c, 303.4b/c/e/j, 602.2a-b, 611.2a/c,
		// 613.1d/f, 701.3a-b, 702.5a, and 702.36a-b. These require the
		// activation to finish resolving after its ability is removed, the
		// legal Aura attachment and optional end action, and Fear to make the
		// enchanted creature unblockable except by artifact and/or black
		// creatures.
		g, engine, licid, host := prepareLicidAuraScenario(
			t, "503ddd47-4b0c-4a2a-b77a-fb321044b438", "Corrupting Licid", mana.B, 2,
		)
		plain := addCombatPermanent(g, game.Player2, creatureFixture("Nonartifact nonblack blocker", color.Green))
		black := addCombatPermanent(g, game.Player2, creatureFixture("Black blocker", color.Black))
		g.Turn.Phase, g.Turn.Step = game.PhaseCombat, game.StepDeclareBlockers
		g.Combat = &game.CombatState{Attackers: []game.AttackDeclaration{{
			Attacker: host.ObjectID,
			Target:   game.AttackTarget{Player: game.Player2},
		}}}

		if !hasKeyword(g, host, game.Fear) {
			t.Fatal("Corrupting Licid did not grant fear to the enchanted creature")
		}
		if blocksLegal(g, blockPairs([2]*game.Permanent{plain, host})) {
			t.Fatal("a nonartifact, nonblack creature legally blocked the creature with fear")
		}
		if !blocksLegal(g, blockPairs([2]*game.Permanent{black, host})) {
			t.Fatal("a black creature could not block the creature with fear")
		}
		endLicidAuraEffect(t, g, engine, licid, mana.B)
	})

	t.Run("Nurturing Licid", func(t *testing.T) {
		// Source review: pinned Oracle corpus SHA-256
		// 6da9ced0e19bd384771ab8f14051cc45a8dc90302082b875fa6e039d2399a1b4;
		// Nurturing Licid Oracle ID 537a7af1-2b7e-4828-b645-7e34e86058d5,
		// printing 0bf53069-44ac-49c5-83bf-9c3c1274e407, text "{G}, {T}: This
		// creature loses this ability and becomes an Aura enchantment with
		// enchant creature. Attach it to target creature. You may pay {G} to
		// end this effect. {G}: Regenerate enchanted creature." Its Scryfall
		// rulings URL
		// https://api.scryfall.com/cards/0bf53069-44ac-49c5-83bf-9c3c1274e407/rulings
		// was retrieved 2026-12-25 and returned two WotC rulings dated
		// 2013-04-15: paying to end the effect is a special action and can't be
		// responded to; if the controller pays while an enchantment-only spell
		// targets the transformed Licid, it stops being an enchantment and the
		// spell has no legal target.
		// Wizards Comprehensive Rules effective 2026-09-25,
		// https://media.wizards.com/2026/downloads/MagicCompRules%2020260925.pdf
		// (verified local PDF .cardwork/MagicCompRules-20260925.pdf, SHA-256
		// 674241213075cd581dd3255567ebeec7b40ffae3a27c6a3bd99218af6b2b6659):
		// read 113.7a, 113.10b, 116.2c, 303.4b/c/e/j, 602.2a-b, 611.2a/c,
		// 613.1d/f, 701.3a-b, 701.19a/c, and 702.5a. These require the aura's
		// controller to retain and activate its own ability, the enchanted
		// creature to receive a one-turn regeneration replacement shield on
		// resolution, and the Licid's transformation effect to remain
		// independently endable.
		g, engine, licid, host := prepareLicidAuraScenario(
			t, "537a7af1-2b7e-4828-b645-7e34e86058d5", "Nurturing Licid", mana.G, 1,
		)
		regenerateIndex := licidActivatedAbilityByText(g, licid, "{G}: Regenerate enchanted creature.")
		if regenerateIndex < 0 {
			t.Fatal("Nurturing Licid did not retain its regeneration ability as an Aura")
		}
		regenerate := action.ActivateAbility(licid.ObjectID, regenerateIndex, nil, 0)
		if containsAction(engine.legalActions(g, game.Player1), regenerate) {
			t.Fatal("Nurturing Licid's regeneration ability was offered without {G}")
		}
		g.Players[game.Player1].ManaPool.Add(mana.G, 1)
		if !containsAction(engine.legalActions(g, game.Player1), regenerate) ||
			!engine.applyAction(g, game.Player1, regenerate) {
			t.Fatal("Nurturing Licid could not pay {G} to regenerate the enchanted creature")
		}
		if !g.Players[game.Player1].ManaPool.IsEmpty() || g.Stack.Size() != 1 {
			t.Fatal("Nurturing Licid did not pay {G} and put its activation on the stack")
		}
		engine.resolveTopOfStack(g, nil)
		if host.RegenerationShields != 1 || licid.RegenerationShields != 0 {
			t.Fatalf("regeneration shields on enchanted creature = %d, on Licid = %d; want 1 and 0",
				host.RegenerationShields, licid.RegenerationShields)
		}
		endLicidAuraEffect(t, g, engine, licid, mana.G)
	})

	t.Run("Enraging Licid", func(t *testing.T) {
		// Source review: pinned Oracle corpus SHA-256
		// 6da9ced0e19bd384771ab8f14051cc45a8dc90302082b875fa6e039d2399a1b4;
		// Enraging Licid Oracle ID 5ec9f317-887a-4e08-a165-e7cf15eb071d,
		// printing fb7bff44-36e1-4855-aa2d-5c7bd6bf6f10, text "{R}, {T}: This
		// creature loses this ability and becomes an Aura enchantment with
		// enchant creature. Attach it to target creature. You may pay {R} to
		// end this effect. Enchanted creature has haste." Its Scryfall rulings
		// URL
		// https://api.scryfall.com/cards/fb7bff44-36e1-4855-aa2d-5c7bd6bf6f10/rulings
		// was retrieved 2026-12-25 and returned two WotC rulings dated
		// 2013-04-15: paying to end the effect is a special action and can't be
		// responded to; if the controller pays while an enchantment-only spell
		// targets the transformed Licid, it stops being an enchantment and the
		// spell has no legal target.
		// Wizards Comprehensive Rules effective 2026-09-25,
		// https://media.wizards.com/2026/downloads/MagicCompRules%2020260925.pdf
		// (verified local PDF .cardwork/MagicCompRules-20260925.pdf, SHA-256
		// 674241213075cd581dd3255567ebeec7b40ffae3a27c6a3bd99218af6b2b6659):
		// read 113.7a, 113.10b, 116.2c, 303.4b/c/e/j, 602.2a-b, 611.2a/c,
		// 613.1d/f, 701.3a-b, 702.5a, and 702.10a-c. These require an
		// independently resolving transformation, attachment under the
		// Enchant restriction, and Haste to let the enchanted creature attack
		// even though it has not been controlled since its controller's turn
		// began.
		g, engine, licid, host := prepareLicidAuraScenario(
			t, "5ec9f317-887a-4e08-a165-e7cf15eb071d", "Enraging Licid", mana.R, 1,
		)
		host.SummoningSick = true
		if !hasKeyword(g, host, game.Haste) {
			t.Fatal("Enraging Licid did not grant haste to the enchanted creature")
		}

		g.Turn.Phase, g.Turn.Step = game.PhaseCombat, game.StepDeclareAttackers
		g.Combat = &game.CombatState{}
		attack := action.DeclareAttackersAction{Attackers: []game.AttackDeclaration{{
			Attacker: host.ObjectID,
			Target:   game.AttackTarget{Player: game.Player2},
		}}}
		if !(combatEngine{engine}).attackersLegal(g, game.Player1, attack) {
			t.Fatal("the newly controlled enchanted creature could not attack with Enraging Licid's haste")
		}
		endLicidAuraEffect(t, g, engine, licid, mana.R)
	})

	t.Run("Gliding Licid", func(t *testing.T) {
		// Source review: pinned Oracle corpus SHA-256
		// 6da9ced0e19bd384771ab8f14051cc45a8dc90302082b875fa6e039d2399a1b4;
		// Gliding Licid Oracle ID a07b8619-224d-46d0-a17a-38d04aba574e,
		// printing 0148f3ca-4dba-4408-86d0-1190c387ee69, Oracle text
		// "{U}, {T}: This creature loses this ability and becomes an Aura
		// enchantment with enchant creature. Attach it to target creature. You
		// may pay {U} to end this effect. Enchanted creature has flying."
		// Scryfall rulings
		// https://api.scryfall.com/cards/0148f3ca-4dba-4408-86d0-1190c387ee69/rulings
		// retrieved 2026-12-25 returned two WotC rulings dated 2013-04-15:
		// paying to end the effect is a special action that can't be responded
		// to; paying it can make an enchantment-only spell's target illegal.
		// Official Wizards Comprehensive Rules effective 2026-09-25,
		// https://media.wizards.com/2026/downloads/MagicCompRules%2020260925.txt
		// (verified local .cardwork/MagicCompRules-2026-09-25.txt, SHA-256
		// 8d860e451f20f38865b725b42d82feb714c725373dd8f3b32b8652b3eeb070ca):
		// read 113.7a, 115.1c, 116.2c, 302.6, 602.2a-b, 611.2a, 613.1d/f,
		// 701.3a-b, 702.5a, and 702.9a-b. These require the {U}, {T} target
		// activation to finish after resolution, the indefinite type/ability
		// effect and special-action end cost, legal Aura attachment, and flying
		// on the enchanted creature.
		g, engine, licid, host := prepareLicidAuraScenario(
			t, glidingLicidTestOracleID, "Gliding Licid", mana.U, 2,
		)
		if !isAuraPermanent(g, licid) || !hasKeyword(g, host, game.Flying) {
			t.Fatal("Gliding Licid did not grant flying to its attached creature")
		}
		endLicidAuraEffect(t, g, engine, licid, mana.U)
		if hasKeyword(g, host, game.Flying) {
			t.Fatal("ending Gliding Licid's effect did not remove flying")
		}
	})

	t.Run("Dominating Licid", func(t *testing.T) {
		// Source review: pinned Oracle corpus SHA-256
		// 6da9ced0e19bd384771ab8f14051cc45a8dc90302082b875fa6e039d2399a1b4;
		// Dominating Licid Oracle ID ae2804c6-fb38-4845-ae21-7f41a766cbba,
		// printing e3e03323-43e8-4ddc-a874-211a97fd7648, Oracle text
		// "{1}{U}{U}, {T}: This creature loses this ability and becomes an
		// Aura enchantment with enchant creature. Attach it to target creature.
		// You may pay {U} to end this effect. You control enchanted creature."
		// Scryfall rulings
		// https://api.scryfall.com/cards/e3e03323-43e8-4ddc-a874-211a97fd7648/rulings
		// retrieved 2026-12-25 returned WotC rulings dated 2013-04-15 for the
		// unrespondable end action and resulting enchantment-target illegality,
		// plus a 2004-10-04 ruling that the transformed Licid stops being all
		// other permanent types. Official Wizards Comprehensive Rules effective
		// 2026-09-25,
		// https://media.wizards.com/2026/downloads/MagicCompRules%2020260925.txt
		// (verified local .cardwork/MagicCompRules-2026-09-25.txt, SHA-256
		// 8d860e451f20f38865b725b42d82feb714c725373dd8f3b32b8652b3eeb070ca):
		// read 109.5, 113.7a, 115.1c, 116.2c, 302.6, 303.4e, 602.2a-b,
		// 611.2a, 613.1b/d/f, 701.3a-b, and 702.5a. These require the static
		// "you" to follow the Aura controller, while a layer-2 effect changes
		// the enchanted creature's control independently of the layer-4 Aura
		// transformation, and the {U} end action restores its former controller.
		g, engine, licid, host := prepareLicidAuraScenario(
			t, dominatingLicidTestOracleID, "Dominating Licid", mana.U, 1,
			licidAuraScenarioSetup{
				coloredPips:       2,
				activationGeneric: 1,
				hostController:    game.Player2,
			},
		)
		if effectiveController(g, host) != game.Player1 ||
			effectiveController(g, licid) != game.Player1 {
			t.Fatal("Dominating Licid did not control the enchanted creature while retaining control of its Aura")
		}
		endLicidAuraEffect(t, g, engine, licid, mana.U)
		if effectiveController(g, host) != game.Player2 {
			t.Fatal("ending Dominating Licid's effect did not restore the creature's prior controller")
		}
	})

	t.Run("Calming Licid", func(t *testing.T) {
		// Source review: pinned Oracle corpus SHA-256
		// 6da9ced0e19bd384771ab8f14051cc45a8dc90302082b875fa6e039d2399a1b4;
		// Calming Licid Oracle ID 93d20859-249f-47ae-8f6d-095228e7b6e9,
		// printing 155fc239-c2eb-41cc-9a0a-2414da3c3d7b, Oracle text
		// "{W}, {T}: This creature loses this ability and becomes an Aura
		// enchantment with enchant creature. Attach it to target creature. You
		// may pay {W} to end this effect. Enchanted creature can't attack."
		// Scryfall rulings
		// https://api.scryfall.com/cards/155fc239-c2eb-41cc-9a0a-2414da3c3d7b/rulings
		// retrieved 2026-12-25 returned two WotC rulings dated 2013-04-15:
		// paying to end the effect is a special action that can't be responded
		// to; paying it can make an enchantment-only spell's target illegal.
		// Official Wizards Comprehensive Rules effective 2026-09-25,
		// https://media.wizards.com/2026/downloads/MagicCompRules%2020260925.txt
		// (verified local .cardwork/MagicCompRules-2026-09-25.txt, SHA-256
		// 8d860e451f20f38865b725b42d82feb714c725373dd8f3b32b8652b3eeb070ca):
		// read 113.7a, 115.1c, 116.2c, 302.6, 602.2a-b, 611.2a, 613.1d/f,
		// 508.1c, 701.3a-b, and 702.5a. These require a persistent, attached
		// restriction that makes declaring the enchanted creature as an
		// attacker illegal until the {W} special action ends the effect.
		g, engine, licid, host := prepareLicidAuraScenario(
			t, calmingLicidTestOracleID, "Calming Licid", mana.W, 2,
		)
		g.Turn.Phase, g.Turn.Step = game.PhaseCombat, game.StepDeclareAttackers
		g.Combat = &game.CombatState{}
		attack := action.DeclareAttackersAction{Attackers: []game.AttackDeclaration{{
			Attacker: host.ObjectID,
			Target:   game.AttackTarget{Player: game.Player2},
		}}}
		if (combatEngine{engine}).attackersLegal(g, game.Player1, attack) {
			t.Fatal("Calming Licid allowed its enchanted creature to attack")
		}
		endLicidAuraEffect(t, g, engine, licid, mana.W)
		g.Turn.Phase, g.Turn.Step = game.PhaseCombat, game.StepDeclareAttackers
		g.Combat = &game.CombatState{}
		if !(combatEngine{engine}).attackersLegal(g, game.Player1, attack) {
			t.Fatal("ending Calming Licid's effect still prevented the creature from attacking")
		}
	})

	t.Run("Convulsing Licid", func(t *testing.T) {
		// Source review: pinned Oracle corpus SHA-256
		// 6da9ced0e19bd384771ab8f14051cc45a8dc90302082b875fa6e039d2399a1b4;
		// Convulsing Licid Oracle ID 893c88cb-72ba-4f54-809c-bfac4d6efb74,
		// printing d5e50a1d-b9f5-4a03-a1c2-ca45ace53a52, Oracle text
		// "{R}, {T}: This creature loses this ability and becomes an Aura
		// enchantment with enchant creature. Attach it to target creature. You
		// may pay {R} to end this effect. Enchanted creature can't block."
		// Scryfall rulings
		// https://api.scryfall.com/cards/d5e50a1d-b9f5-4a03-a1c2-ca45ace53a52/rulings
		// retrieved 2026-12-25 returned two WotC rulings dated 2013-04-15:
		// paying to end the effect is a special action that can't be responded
		// to; paying it can make an enchantment-only spell's target illegal.
		// Official Wizards Comprehensive Rules effective 2026-09-25,
		// https://media.wizards.com/2026/downloads/MagicCompRules%2020260925.txt
		// (verified local .cardwork/MagicCompRules-2026-09-25.txt, SHA-256
		// 8d860e451f20f38865b725b42d82feb714c725373dd8f3b32b8652b3eeb070ca):
		// read 113.7a, 115.1c, 116.2c, 302.6, 602.2a-b, 611.2a, 613.1d/f,
		// 509.1b, 701.3a-b, and 702.5a. These require a persistent, attached
		// restriction that makes declaring the enchanted creature as a blocker
		// illegal until the {R} special action ends the effect.
		g, engine, licid, host := prepareLicidAuraScenario(
			t, convulsingLicidTestOracleID, "Convulsing Licid", mana.R, 2,
			licidAuraScenarioSetup{hostController: game.Player2},
		)
		attacker := addCombatPermanent(g, game.Player1, creatureFixture("Unblocked attacker", color.Green))
		g.Turn.Phase, g.Turn.Step = game.PhaseCombat, game.StepDeclareBlockers
		g.Combat = &game.CombatState{Attackers: []game.AttackDeclaration{{
			Attacker: attacker.ObjectID,
			Target:   game.AttackTarget{Player: game.Player2},
		}}}
		block := blockPairs([2]*game.Permanent{host, attacker})
		if blocksLegal(g, block) {
			t.Fatal("Convulsing Licid allowed its enchanted creature to block")
		}
		endLicidAuraEffect(t, g, engine, licid, mana.R)
		g.Turn.Phase, g.Turn.Step = game.PhaseCombat, game.StepDeclareBlockers
		g.Combat = &game.CombatState{Attackers: []game.AttackDeclaration{{
			Attacker: attacker.ObjectID,
			Target:   game.AttackTarget{Player: game.Player2},
		}}}
		if !blocksLegal(g, block) {
			t.Fatal("ending Convulsing Licid's effect still prevented the creature from blocking")
		}
	})
}

func prepareLicidAuraScenario(
	t *testing.T,
	oracleID string,
	name string,
	coloredMana mana.Color,
	genericCost int,
	options ...licidAuraScenarioSetup,
) (*game.Game, *Engine, *game.Permanent, *game.Permanent) {
	t.Helper()
	setup := licidAuraScenarioSetup{
		coloredPips:    1,
		hostController: game.Player1,
	}
	if len(options) > 1 {
		t.Fatal("prepareLicidAuraScenario accepts at most one setup option")
	}
	if len(options) == 1 {
		if options[0].coloredPips > 0 {
			setup.coloredPips = options[0].coloredPips
		}
		setup.activationGeneric = options[0].activationGeneric
		if options[0].hostController != 0 {
			setup.hostController = options[0].hostController
		}
	}
	def, err := cards.NewDefaultRegistry().LookupOracleID(oracleID)
	if err != nil {
		t.Fatalf("look up registered %s: %v", name, err)
	}
	if def.Name != name {
		t.Fatalf("Oracle ID %s returned %q, want %q", oracleID, def.Name, name)
	}

	g, engine := grantedStaticGame(game.Player1)
	host := addCombatPermanent(g, setup.hostController, creatureFixture("Licid target creature", color.White))
	cardID := addCardToHand(g, game.Player1, def)
	g.Players[game.Player1].ManaPool.Add(mana.C, genericCost)
	for range setup.coloredPips {
		g.Players[game.Player1].ManaPool.Add(coloredMana, 1)
	}
	setMainPhasePriority(g, game.Player1)
	cast := action.CastSpell(cardID, nil, 0, nil)
	if !containsAction(engine.legalActions(g, game.Player1), cast) || !engine.applyAction(g, game.Player1, cast) {
		t.Fatalf("could not cast %s for its printed mana cost", name)
	}
	if !g.Players[game.Player1].ManaPool.IsEmpty() || g.Stack.Size() != 1 {
		t.Fatalf("%s did not pay its printed cost and create its spell", name)
	}
	engine.resolveTopOfStack(g, nil)
	licid := permanentByCardID(g, cardID)
	if licid == nil || !permanentHasType(g, licid, types.Creature) {
		t.Fatalf("%s did not resolve as a creature", name)
	}

	addCardToLibrary(g, game.Player1, &game.CardDef{CardFace: game.CardFace{Name: "Player 1 draw"}})
	addCardToLibrary(g, game.Player2, &game.CardDef{CardFace: game.CardFace{Name: "Player 2 draw"}})
	g.Turn.ActivePlayer, g.Turn.PriorityPlayer = game.Player2, game.Player2
	engine.runBeginningPhase(g, [game.NumPlayers]PlayerAgent{}, &TurnLog{})
	g.Turn.ActivePlayer, g.Turn.PriorityPlayer = game.Player1, game.Player1
	engine.runBeginningPhase(g, [game.NumPlayers]PlayerAgent{}, &TurnLog{})
	setMainPhasePriority(g, game.Player1)

	g.Players[game.Player1].ManaPool.Add(mana.C, setup.activationGeneric)
	for range setup.coloredPips {
		g.Players[game.Player1].ManaPool.Add(coloredMana, 1)
	}
	activationIndex := findLicidActivation(g, licid)
	if activationIndex < 0 {
		t.Fatalf("%s did not have its Licid transformation ability on the battlefield", name)
	}
	activation := action.ActivateAbility(
		licid.ObjectID,
		activationIndex,
		[]game.Target{game.PermanentTarget(host.ObjectID)},
		0,
	)
	if !containsAction(engine.legalActions(g, game.Player1), activation) ||
		!engine.applyAction(g, game.Player1, activation) {
		t.Fatalf("%s could not pay its activation cost and target a creature", name)
	}
	if !licid.Tapped || !g.Players[game.Player1].ManaPool.IsEmpty() ||
		g.Stack.Size() != 1 || isAuraPermanent(g, licid) {
		t.Fatalf("%s did not pay its colored activation cost, tap, and put its activation on the stack", name)
	}
	engine.resolveTopOfStack(g, nil)
	requireAttachedTo(t, licid, host)
	enchant, hasEnchant := enchantTargetSpecForPermanent(g, licid)
	if !isAuraPermanent(g, licid) || permanentHasType(g, licid, types.Creature) ||
		!hasEnchant || enchant.Constraint != "creature" {
		t.Fatalf("%s did not become an attached Aura with enchant creature", name)
	}
	return g, engine, licid, host
}

type licidAuraScenarioSetup struct {
	coloredPips       int
	activationGeneric int
	hostController    game.PlayerID
}

func creatureFixture(name string, creatureColor color.Color) *game.CardDef {
	return &game.CardDef{CardFace: game.CardFace{
		Name:      name,
		Types:     []types.Card{types.Creature},
		Colors:    []color.Color{creatureColor},
		Power:     opt.Val(game.PT{Value: 2}),
		Toughness: opt.Val(game.PT{Value: 2}),
	}}
}

func licidActivatedAbilityByText(g *game.Game, permanent *game.Permanent, text string) int {
	return slices.IndexFunc(permanentEffectiveAbilitiesView(g, permanent), func(body game.Ability) bool {
		ability, ok := body.(*game.ActivatedAbility)
		return ok && ability.Text == text
	})
}

func endLicidAuraEffect(t *testing.T, g *game.Game, engine *Engine, licid *game.Permanent, coloredMana mana.Color) {
	t.Helper()
	setMainPhasePriority(g, game.Player1)
	g.Players[game.Player1].ManaPool.Add(mana.C, 1)
	if actions := effectEndActions(engine, g, game.Player1); len(actions) != 0 {
		t.Fatal("the Licid's colored end cost was payable with only colorless mana")
	}
	g.Players[game.Player1].ManaPool.Add(coloredMana, 1)
	actions := effectEndActions(engine, g, game.Player1)
	if len(actions) != 1 {
		t.Fatalf("with the printed colored end cost available, got %d end-effect actions, want 1", len(actions))
	}
	if !engine.applyAction(g, game.Player1, actions[0]) {
		t.Fatal("the controller could not pay the printed colored end cost")
	}
	engine.applyStateBasedActions(g)
	if g.Players[game.Player1].ManaPool.Amount(coloredMana) != 0 ||
		g.Players[game.Player1].ManaPool.Amount(mana.C) != 1 {
		t.Fatal("ending the Licid effect did not pay exactly its colored mana cost")
	}
	if isAuraPermanent(g, licid) ||
		!permanentHasType(g, licid, types.Creature) ||
		findLicidActivation(g, licid) < 0 {
		t.Fatalf("paying the end cost left aura=%v creature=%v activation=%d",
			isAuraPermanent(g, licid), permanentHasType(g, licid, types.Creature),
			findLicidActivation(g, licid))
	}
}
