package authored

import (
	"github.com/natefinch/council4/mtg/cards/cardset"
	"github.com/natefinch/council4/mtg/game"
	"github.com/natefinch/council4/mtg/game/color"
	"github.com/natefinch/council4/mtg/game/cost"
	"github.com/natefinch/council4/mtg/game/mana"
	"github.com/natefinch/council4/mtg/game/types"
	"github.com/natefinch/council4/mtg/game/zone"
	"github.com/natefinch/council4/opt"
)

const (
	giantDustwaspOracleID      = "5f4e45c1-2bd2-4741-bb97-b6a324c574ba"
	shadeOfTrokairOracleID     = "61834b70-1b3e-49e6-aaf4-ee7d72155e51"
	shivanMeteorOracleID       = "6cf5edd6-1ca2-46a5-83b4-7ddff590ef96"
	gargadonOracleID           = "73f808f0-3d56-46c9-967b-d452bb3611af"
	ancestralVisionOracleID    = "9728dec9-d482-4c7a-8cdc-44d010dc878d"
	searchForTomorrowOracleID  = "9cdc9f99-c6fa-40cd-90b0-e47d43a8cc3c"
	visceridDeepwalkerOracleID = "9dea848b-d758-46d0-829d-b096061fd460"
	keldonHalberdierOracleID   = "a1472a2d-e6f7-4d65-8bb2-4ecfae2d2764"
	corpulentCorpseOracleID    = "b3a84b75-a6a2-4521-a9f1-92596796c703"
	errantEphemeronOracleID    = "c77b89ec-4514-4e62-a508-2012f38a3e15"
	moxTantaliteOracleID       = "cc319819-68f9-4c1e-8d60-25a5e3e50669"
	infiltratorIlKorOracleID   = "dd491ac7-3c6c-4a47-94af-071d1edc5eb2"
	ithHighArcanistOracleID    = "eb933723-b879-44c8-bbc8-d8c84ce5ab12"
	riftSowerOracleID          = "f9deeea1-bf80-4832-aac3-373fc1f4b41d"
	durkwoodBalothOracleID     = "1732cd31-1393-426f-a2fe-9b6b3f27136b"
	riftBoltOracleID           = "2b8afa9f-4236-4c02-a8d5-3c145caecfd6"
	heroesRememberedOracleID   = "2f30ffd2-9910-4fbd-96f9-d66f1da506e9"
	duskriderPeregrineOracleID = "2fdde5f7-a235-43a4-88a5-2faaf5900bd6"
	solTalismanOracleID        = "867f0cdf-cf75-40f0-bf1e-ccb92e55e9a3"
	petrifiedPlatingOracleID   = "8ace3c6b-b2b3-4cd1-9828-dcb9ba5b71ae"

	ancestralVisionOracleText     = "Suspend 4—{U} (Rather than cast this card from your hand, pay {U} and exile it with four time counters on it. At the beginning of your upkeep, remove a time counter. When the last is removed, you may cast it without paying its mana cost.)\nTarget player draws three cards."
	searchForTomorrowOracleText   = "Search your library for a basic land card, put it onto the battlefield, then shuffle.\nSuspend 2—{G} (Rather than cast this card from your hand, you may pay {G} and exile it with two time counters on it. At the beginning of your upkeep, remove a time counter. When the last is removed, you may cast it without paying its mana cost.)"
	visceridDeepwalkerAbilityText = "{U}: This creature gets +1/+0 until end of turn."
	visceridDeepwalkerOracleText  = "{U}: This creature gets +1/+0 until end of turn.\nSuspend 4—{U} (Rather than cast this card from your hand, you may pay {U} and exile it with four time counters on it. At the beginning of your upkeep, remove a time counter. When the last is removed, you may cast it without paying its mana cost. It has haste.)"
	keldonHalberdierOracleText    = "First strike\nSuspend 4—{R} (Rather than cast this card from your hand, you may pay {R} and exile it with four time counters on it. At the beginning of your upkeep, remove a time counter. When the last is removed, you may cast it without paying its mana cost. It has haste.)"
	corpulentCorpseOracleText     = "Fear (This creature can't be blocked except by artifact creatures and/or black creatures.)\nSuspend 5—{B} (Rather than cast this card from your hand, you may pay {B} and exile it with five time counters on it. At the beginning of your upkeep, remove a time counter. When the last is removed, you may cast it without paying its mana cost. It has haste.)"
	errantEphemeronOracleText     = "Flying\nSuspend 4—{1}{U} (Rather than cast this card from your hand, you may pay {1}{U} and exile it with four time counters on it. At the beginning of your upkeep, remove a time counter. When the last is removed, you may cast it without paying its mana cost. It has haste.)"
	moxTantaliteManaText          = "{T}: Add one mana of any color."
	moxTantaliteOracleText        = "Suspend 3—{0} (Rather than cast this card from your hand, pay {0} and exile it with three time counters on it. At the beginning of your upkeep, remove a time counter. When the last is removed, you may cast it without paying its mana cost.)\n{T}: Add one mana of any color."
	infiltratorIlKorOracleText    = "Shadow (This creature can block or be blocked by only creatures with shadow.)\nSuspend 2—{1}{U} (Rather than cast this card from your hand, you may pay {1}{U} and exile it with two time counters on it. At the beginning of your upkeep, remove a time counter. When the last is removed, you may cast it without paying its mana cost. It has haste.)"
	ithHighArcanistAbilityText    = "{T}: Untap target attacking creature. Prevent all combat damage that would be dealt to and dealt by that creature this turn."
	ithHighArcanistOracleText     = "Vigilance\n" + ithHighArcanistAbilityText + "\nSuspend 4—{W}{U}"
	riftSowerManaText             = "{T}: Add one mana of any color."
	riftSowerOracleText           = riftSowerManaText + "\nSuspend 2—{G} (Rather than cast this card from your hand, you may pay {G} and exile it with two time counters on it. At the beginning of your upkeep, remove a time counter. When the last is removed, you may cast it without paying its mana cost. It has haste.)"
	durkwoodBalothOracleText      = "Suspend 5—{G} (Rather than cast this card from your hand, you may pay {G} and exile it with five time counters on it. At the beginning of your upkeep, remove a time counter. When the last is removed, you may cast it without paying its mana cost. It has haste.)"
	riftBoltOracleText            = "Rift Bolt deals 3 damage to any target.\nSuspend 1—{R} (Rather than cast this card from your hand, you may pay {R} and exile it with a time counter on it. At the beginning of your upkeep, remove a time counter. When the last is removed, you may cast it without paying its mana cost.)"
	heroesRememberedOracleText    = "You gain 20 life.\nSuspend 10—{W} (Rather than cast this card from your hand, you may pay {W} and exile it with ten time counters on it. At the beginning of your upkeep, remove a time counter. When the last is removed, you may cast it without paying its mana cost.)"
	duskriderPeregrineOracleText  = "Flying, protection from black\nSuspend 3—{1}{W} (Rather than cast this card from your hand, you may pay {1}{W} and exile it with three time counters on it. At the beginning of your upkeep, remove a time counter. When the last is removed, you may cast it without paying its mana cost. It has haste.)"
	giantDustwaspOracleText       = "Flying\nSuspend 4—{1}{G} (Rather than cast this card from your hand, you may pay {1}{G} and exile it with four time counters on it. At the beginning of your upkeep, remove a time counter. When the last is removed, you may cast it without paying its mana cost. It has haste.)"
	shadeOfTrokairAbilityText     = "{W}: This creature gets +1/+1 until end of turn."
	shadeOfTrokairOracleText      = "{W}: This creature gets +1/+1 until end of turn.\nSuspend 3—{W} (Rather than cast this card from your hand, you may pay {W} and exile it with three time counters on it. At the beginning of your upkeep, remove a time counter. When the last is removed, you may cast it without paying its mana cost. It has haste.)"
	shivanMeteorSpellText         = "Shivan Meteor deals 13 damage to target creature."
	shivanMeteorOracleText        = "Shivan Meteor deals 13 damage to target creature.\nSuspend 2—{1}{R}{R} (Rather than cast this card from your hand, you may pay {1}{R}{R} and exile it with two time counters on it. At the beginning of your upkeep, remove a time counter. When the last is removed, you may cast it without paying its mana cost.)"
	gargadonOracleText            = "Trample\nSuspend 4—{1}{R} (Rather than cast this card from your hand, you may pay {1}{R} and exile it with four time counters on it. At the beginning of your upkeep, remove a time counter. When the last is removed, you may cast it without paying its mana cost. It has haste.)"
	solTalismanOracleText         = "Suspend 3—{1} (Rather than cast this card from your hand, pay {1} and exile it with three time counters on it. At the beginning of your upkeep, remove a time counter. When the last is removed, you may cast it without paying its mana cost.)\n{T}: Add {C}{C}."
	petrifiedPlatingOracleText    = "Enchant creature\nEnchanted creature gets +2/+2.\nSuspend 2—{G} (Rather than cast this card from your hand, you may pay {G} and exile it with two time counters on it. At the beginning of your upkeep, remove a time counter. When the last is removed, you may cast it without paying its mana cost.)"
	riftBoltSpellText             = "Rift Bolt deals 3 damage to any target."
	heroesRememberedSpellText     = "You gain 20 life."
)

var (
	GiantDustwasp = cardset.Entry{
		OracleID:     giantDustwaspOracleID,
		Name:         "Giant Dustwasp",
		New:          newGiantDustwasp,
		Verification: "mtg/rules/suspend_family_test.go: TestGiantDustwaspSuspendsAndFliesIntoCombat",
	}
	ShadeOfTrokair = cardset.Entry{
		OracleID:     shadeOfTrokairOracleID,
		Name:         "Shade of Trokair",
		New:          newShadeOfTrokair,
		Verification: "mtg/rules/suspend_family_test.go: TestShadeOfTrokairSuspendAndSelfPump",
	}
	ShivanMeteor = cardset.Entry{
		OracleID:     shivanMeteorOracleID,
		Name:         "Shivan Meteor",
		New:          newShivanMeteor,
		Verification: "mtg/rules/suspend_family_test.go: TestShivanMeteorSuspendTargetsCreatureAndDealsThirteen",
	}
	Gargadon = cardset.Entry{
		OracleID:     gargadonOracleID,
		Name:         "Gargadon",
		New:          newGargadon,
		Verification: "mtg/rules/suspend_family_test.go: TestGargadonSuspendsAndTramplesThroughBlocker",
	}
	AncestralVision = cardset.Entry{
		OracleID:     ancestralVisionOracleID,
		Name:         "Ancestral Vision",
		New:          newAncestralVision,
		Verification: "mtg/rules/suspend_family_test.go: TestAncestralVisionSuspendTargetsPlayerAndDrawsThree",
	}
	SearchForTomorrow = cardset.Entry{
		OracleID:     searchForTomorrowOracleID,
		Name:         "Search for Tomorrow",
		New:          newSearchForTomorrow,
		Verification: "mtg/rules/suspend_family_test.go: TestSearchForTomorrowSuspendFindsBasicLand",
	}
	VisceridDeepwalker = cardset.Entry{
		OracleID:     visceridDeepwalkerOracleID,
		Name:         "Viscerid Deepwalker",
		New:          newVisceridDeepwalker,
		Verification: "mtg/rules/suspend_family_test.go: TestVisceridDeepwalkerSuspendPump",
	}
	KeldonHalberdier = cardset.Entry{
		OracleID:     keldonHalberdierOracleID,
		Name:         "Keldon Halberdier",
		New:          newKeldonHalberdier,
		Verification: "mtg/rules/suspend_family_test.go: TestKeldonHalberdierSuspendFirstStrike",
	}
	CorpulentCorpse = cardset.Entry{
		OracleID:     corpulentCorpseOracleID,
		Name:         "Corpulent Corpse",
		New:          newCorpulentCorpse,
		Verification: "mtg/rules/suspend_family_test.go: TestCorpulentCorpseSuspendFear",
	}
	ErrantEphemeron = cardset.Entry{
		OracleID:     errantEphemeronOracleID,
		Name:         "Errant Ephemeron",
		New:          newErrantEphemeron,
		Verification: "mtg/rules/suspend_family_test.go: TestErrantEphemeronSuspendFlying",
	}
	MoxTantalite = cardset.Entry{
		OracleID:     moxTantaliteOracleID,
		Name:         "Mox Tantalite",
		New:          newMoxTantalite,
		Verification: "mtg/rules/suspend_family_test.go: TestMoxTantaliteZeroCostSuspendAndAnyColorMana",
	}
	InfiltratorIlKor = cardset.Entry{
		OracleID:     infiltratorIlKorOracleID,
		Name:         "Infiltrator il-Kor",
		New:          newInfiltratorIlKor,
		Verification: "mtg/rules/suspend_family_test.go: TestInfiltratorIlKorSuspendShadow",
	}
	IthHighArcanist = cardset.Entry{
		OracleID:     ithHighArcanistOracleID,
		Name:         "Ith, High Arcanist",
		New:          newIthHighArcanist,
		Verification: "mtg/rules/suspend_family_test.go: TestIthHighArcanistVigilanceUntapsAndPreventsCombatDamage",
	}
	RiftSower = cardset.Entry{
		OracleID:     riftSowerOracleID,
		Name:         "Rift Sower",
		New:          newRiftSower,
		Verification: "mtg/rules/suspend_family_test.go: TestRiftSowerSuspendAnyColorMana",
	}
	DurkwoodBaloth = cardset.Entry{
		OracleID:     durkwoodBalothOracleID,
		Name:         "Durkwood Baloth",
		New:          newDurkwoodBaloth,
		Verification: "mtg/rules/suspend_family_test.go: TestDurkwoodBalothSuspendsAndAttacksAsFiveFive",
	}
	RiftBolt = cardset.Entry{
		OracleID:     riftBoltOracleID,
		Name:         "Rift Bolt",
		New:          newRiftBolt,
		Verification: "mtg/rules/suspend_family_test.go: TestRiftBoltSuspendTargetsPlayerAndDealsThree",
	}
	HeroesRemembered = cardset.Entry{
		OracleID:     heroesRememberedOracleID,
		Name:         "Heroes Remembered",
		New:          newHeroesRemembered,
		Verification: "mtg/rules/suspend_family_test.go: TestHeroesRememberedSuspendGainsTwenty",
	}
	DuskriderPeregrine = cardset.Entry{
		OracleID:     duskriderPeregrineOracleID,
		Name:         "Duskrider Peregrine",
		New:          newDuskriderPeregrine,
		Verification: "mtg/rules/suspend_family_test.go: TestDuskriderPeregrineSuspendFlyingProtectionAndHaste",
	}
	SolTalisman = cardset.Entry{
		OracleID:     solTalismanOracleID,
		Name:         "Sol Talisman",
		New:          newSolTalisman,
		Verification: "mtg/rules/suspend_family_test.go: TestSolTalismanSuspendsAndMakesTwoColorlessMana",
	}
	PetrifiedPlating = cardset.Entry{
		OracleID:     petrifiedPlatingOracleID,
		Name:         "Petrified Plating",
		New:          newPetrifiedPlating,
		Verification: "mtg/rules/suspend_family_test.go: TestPetrifiedPlatingSuspendsAndAttachesForTwoPlusTwo",
	}
)

func suspendFamilyAbility(manaCost cost.Mana, counters int) game.StaticAbility {
	return game.StaticAbility{KeywordAbilities: []game.KeywordAbility{
		game.SuspendKeyword{Cost: manaCost, TimeCounters: counters},
	}}
}

func newAncestralVision() *game.CardDef {
	return &game.CardDef{CardFace: game.CardFace{
		Name:       "Ancestral Vision",
		Types:      []types.Card{types.Sorcery},
		Colors:     []color.Color{color.Blue},
		OracleText: ancestralVisionOracleText,
		SpellAbility: opt.Val(game.Mode{
			Targets: []game.TargetSpec{{
				MinTargets: 1,
				MaxTargets: 1,
				Constraint: "target player",
				Allow:      game.TargetAllowPlayer,
			}},
			Sequence: []game.Instruction{{
				Primitive: game.Draw{Amount: game.Fixed(3), Player: game.TargetPlayerReference(0)},
			}},
		}.Ability()),
		StaticAbilities: []game.StaticAbility{
			suspendFamilyAbility(cost.Mana{cost.U}, 4),
		},
	}}
}

func newSearchForTomorrow() *game.CardDef {
	return &game.CardDef{CardFace: game.CardFace{
		Name:       "Search for Tomorrow",
		ManaCost:   opt.Val(cost.Mana{cost.O(2), cost.G}),
		Types:      []types.Card{types.Sorcery},
		Colors:     []color.Color{color.Green},
		OracleText: searchForTomorrowOracleText,
		SpellAbility: opt.Val(game.Mode{Sequence: []game.Instruction{{
			Primitive: game.Search{
				Player: game.ControllerReference(),
				Spec: game.SearchSpec{
					SourceZone:  zone.Library,
					Destination: zone.Battlefield,
					Filter: game.Selection{
						RequiredTypes: []types.Card{types.Land},
						Supertypes:    []types.Super{types.Basic},
					},
				},
				Amount: game.Fixed(1),
			},
		}}}.Ability()),
		StaticAbilities: []game.StaticAbility{
			suspendFamilyAbility(cost.Mana{cost.G}, 2),
		},
	}}
}

func newVisceridDeepwalker() *game.CardDef {
	return &game.CardDef{CardFace: game.CardFace{
		Name:       "Viscerid Deepwalker",
		ManaCost:   opt.Val(cost.Mana{cost.O(4), cost.U}),
		Types:      []types.Card{types.Creature},
		Subtypes:   []types.Sub{types.Homarid, types.Warrior},
		Colors:     []color.Color{color.Blue},
		Power:      opt.Val(game.PT{Value: 2}),
		Toughness:  opt.Val(game.PT{Value: 3}),
		OracleText: visceridDeepwalkerOracleText,
		ActivatedAbilities: []game.ActivatedAbility{{
			Text:           visceridDeepwalkerAbilityText,
			ManaCost:       opt.Val(cost.Mana{cost.U}),
			ZoneOfFunction: zone.Battlefield,
			Content: game.Mode{Sequence: []game.Instruction{{
				Primitive: game.ModifyPT{
					Object:     game.SourcePermanentReference(),
					PowerDelta: game.Fixed(1),
					Duration:   game.DurationUntilEndOfTurn,
				},
			}}}.Ability(),
		}},
		StaticAbilities: []game.StaticAbility{
			suspendFamilyAbility(cost.Mana{cost.U}, 4),
		},
	}}
}

func newKeldonHalberdier() *game.CardDef {
	return &game.CardDef{CardFace: game.CardFace{
		Name:       "Keldon Halberdier",
		ManaCost:   opt.Val(cost.Mana{cost.O(4), cost.R}),
		Types:      []types.Card{types.Creature},
		Subtypes:   []types.Sub{types.Human, types.Warrior},
		Colors:     []color.Color{color.Red},
		Power:      opt.Val(game.PT{Value: 4}),
		Toughness:  opt.Val(game.PT{Value: 1}),
		OracleText: keldonHalberdierOracleText,
		StaticAbilities: []game.StaticAbility{
			game.FirstStrikeStaticBody,
			suspendFamilyAbility(cost.Mana{cost.R}, 4),
		},
	}}
}

func newCorpulentCorpse() *game.CardDef {
	return &game.CardDef{CardFace: game.CardFace{
		Name:       "Corpulent Corpse",
		ManaCost:   opt.Val(cost.Mana{cost.O(5), cost.B}),
		Types:      []types.Card{types.Creature},
		Subtypes:   []types.Sub{types.Zombie},
		Colors:     []color.Color{color.Black},
		Power:      opt.Val(game.PT{Value: 3}),
		Toughness:  opt.Val(game.PT{Value: 3}),
		OracleText: corpulentCorpseOracleText,
		StaticAbilities: []game.StaticAbility{
			game.FearStaticBody,
			suspendFamilyAbility(cost.Mana{cost.B}, 5),
		},
	}}
}

func newErrantEphemeron() *game.CardDef {
	return &game.CardDef{CardFace: game.CardFace{
		Name:       "Errant Ephemeron",
		ManaCost:   opt.Val(cost.Mana{cost.O(6), cost.U}),
		Types:      []types.Card{types.Creature},
		Subtypes:   []types.Sub{types.Illusion},
		Colors:     []color.Color{color.Blue},
		Power:      opt.Val(game.PT{Value: 4}),
		Toughness:  opt.Val(game.PT{Value: 4}),
		OracleText: errantEphemeronOracleText,
		StaticAbilities: []game.StaticAbility{
			game.FlyingStaticBody,
			suspendFamilyAbility(cost.Mana{cost.O(1), cost.U}, 4),
		},
	}}
}

func newMoxTantalite() *game.CardDef {
	manaAbility := game.TapManaChoiceAbility(mana.W, mana.U, mana.B, mana.R, mana.G)
	manaAbility.Text = moxTantaliteManaText
	return &game.CardDef{CardFace: game.CardFace{
		Name:          "Mox Tantalite",
		Types:         []types.Card{types.Artifact},
		OracleText:    moxTantaliteOracleText,
		ManaAbilities: []game.ManaAbility{manaAbility},
		StaticAbilities: []game.StaticAbility{
			suspendFamilyAbility(cost.Mana{cost.O(0)}, 3),
		},
	}}
}

func newInfiltratorIlKor() *game.CardDef {
	return &game.CardDef{CardFace: game.CardFace{
		Name:       "Infiltrator il-Kor",
		ManaCost:   opt.Val(cost.Mana{cost.O(4), cost.U}),
		Types:      []types.Card{types.Creature},
		Subtypes:   []types.Sub{types.Kor, types.Rogue},
		Colors:     []color.Color{color.Blue},
		Power:      opt.Val(game.PT{Value: 3}),
		Toughness:  opt.Val(game.PT{Value: 1}),
		OracleText: infiltratorIlKorOracleText,
		StaticAbilities: []game.StaticAbility{
			game.ShadowStaticBody,
			suspendFamilyAbility(cost.Mana{cost.O(1), cost.U}, 2),
		},
	}}
}

func newIthHighArcanist() *game.CardDef {
	return &game.CardDef{CardFace: game.CardFace{
		Name:       "Ith, High Arcanist",
		ManaCost:   opt.Val(cost.Mana{cost.O(5), cost.W, cost.U}),
		Supertypes: []types.Super{types.Legendary},
		Types:      []types.Card{types.Creature},
		Subtypes:   []types.Sub{types.Human, types.Wizard},
		Colors:     []color.Color{color.White, color.Blue},
		Power:      opt.Val(game.PT{Value: 3}),
		Toughness:  opt.Val(game.PT{Value: 5}),
		OracleText: ithHighArcanistOracleText,
		ActivatedAbilities: []game.ActivatedAbility{{
			Text:            ithHighArcanistAbilityText,
			AdditionalCosts: []cost.Additional{cost.T},
			ZoneOfFunction:  zone.Battlefield,
			Content: game.Mode{
				Targets: []game.TargetSpec{{
					MinTargets: 1,
					MaxTargets: 1,
					Constraint: "target attacking creature",
					Allow:      game.TargetAllowPermanent,
					Selection: opt.Val(game.Selection{
						RequiredTypes: []types.Card{types.Creature},
						CombatState:   game.CombatStateAttacking,
					}),
				}},
				Sequence: []game.Instruction{
					{Primitive: game.Untap{Object: game.TargetPermanentReference(0)}},
					{Primitive: game.PreventDamage{Object: game.TargetPermanentReference(0), All: true, CombatOnly: true}},
					{Primitive: game.PreventDamage{Object: game.TargetPermanentReference(0), All: true, CombatOnly: true, BySource: true}},
				},
			}.Ability(),
		}},
		StaticAbilities: []game.StaticAbility{
			game.VigilanceStaticBody,
			suspendFamilyAbility(cost.Mana{cost.W, cost.U}, 4),
		},
	}}
}

func newRiftSower() *game.CardDef {
	manaAbility := game.TapManaChoiceAbility(mana.W, mana.U, mana.B, mana.R, mana.G)
	manaAbility.Text = riftSowerManaText
	return &game.CardDef{CardFace: game.CardFace{
		Name:          "Rift Sower",
		ManaCost:      opt.Val(cost.Mana{cost.O(2), cost.G}),
		Types:         []types.Card{types.Creature},
		Subtypes:      []types.Sub{types.Elf, types.Druid},
		Colors:        []color.Color{color.Green},
		Power:         opt.Val(game.PT{Value: 1}),
		Toughness:     opt.Val(game.PT{Value: 3}),
		OracleText:    riftSowerOracleText,
		ManaAbilities: []game.ManaAbility{manaAbility},
		StaticAbilities: []game.StaticAbility{
			suspendFamilyAbility(cost.Mana{cost.G}, 2),
		},
	}}
}

func newDurkwoodBaloth() *game.CardDef {
	return &game.CardDef{CardFace: game.CardFace{
		Name:       "Durkwood Baloth",
		ManaCost:   opt.Val(cost.Mana{cost.O(4), cost.G, cost.G}),
		Types:      []types.Card{types.Creature},
		Subtypes:   []types.Sub{types.Beast},
		Colors:     []color.Color{color.Green},
		Power:      opt.Val(game.PT{Value: 5}),
		Toughness:  opt.Val(game.PT{Value: 5}),
		OracleText: durkwoodBalothOracleText,
		StaticAbilities: []game.StaticAbility{
			suspendFamilyAbility(cost.Mana{cost.G}, 5),
		},
	}}
}

func newRiftBolt() *game.CardDef {
	return &game.CardDef{CardFace: game.CardFace{
		Name:       "Rift Bolt",
		ManaCost:   opt.Val(cost.Mana{cost.O(2), cost.R}),
		Types:      []types.Card{types.Sorcery},
		Colors:     []color.Color{color.Red},
		OracleText: riftBoltOracleText,
		SpellAbility: opt.Val(game.Mode{
			Text: riftBoltSpellText,
			Targets: []game.TargetSpec{{
				MinTargets: 1,
				MaxTargets: 1,
				Constraint: "any target",
				Allow:      game.TargetAllowPermanent | game.TargetAllowPlayer,
				Selection: opt.Val(game.Selection{
					RequiredTypesAny: []types.Card{types.Creature, types.Planeswalker, types.Battle},
				}),
			}},
			Sequence: []game.Instruction{{
				Primitive: game.Damage{
					Amount:    game.Fixed(3),
					Recipient: game.AnyTargetDamageRecipient(0),
				},
			}},
		}.Ability()),
		StaticAbilities: []game.StaticAbility{
			suspendFamilyAbility(cost.Mana{cost.R}, 1),
		},
	}}
}

func newHeroesRemembered() *game.CardDef {
	return &game.CardDef{CardFace: game.CardFace{
		Name:       "Heroes Remembered",
		ManaCost:   opt.Val(cost.Mana{cost.O(6), cost.W, cost.W, cost.W}),
		Types:      []types.Card{types.Sorcery},
		Colors:     []color.Color{color.White},
		OracleText: heroesRememberedOracleText,
		SpellAbility: opt.Val(game.Mode{
			Text: heroesRememberedSpellText,
			Sequence: []game.Instruction{{
				Primitive: game.GainLife{
					Amount: game.Fixed(20),
					Player: game.ControllerReference(),
				},
			}},
		}.Ability()),
		StaticAbilities: []game.StaticAbility{
			suspendFamilyAbility(cost.Mana{cost.W}, 10),
		},
	}}
}

func newDuskriderPeregrine() *game.CardDef {
	return &game.CardDef{CardFace: game.CardFace{
		Name:       "Duskrider Peregrine",
		ManaCost:   opt.Val(cost.Mana{cost.O(5), cost.W}),
		Types:      []types.Card{types.Creature},
		Subtypes:   []types.Sub{types.Bird},
		Colors:     []color.Color{color.White},
		Power:      opt.Val(game.PT{Value: 3}),
		Toughness:  opt.Val(game.PT{Value: 3}),
		OracleText: duskriderPeregrineOracleText,
		StaticAbilities: []game.StaticAbility{
			game.FlyingStaticBody,
			game.ProtectionFromColorsStaticAbility(color.Black),
			suspendFamilyAbility(cost.Mana{cost.O(1), cost.W}, 3),
		},
	}}
}

func newGiantDustwasp() *game.CardDef {
	return &game.CardDef{CardFace: game.CardFace{
		Name:       "Giant Dustwasp",
		ManaCost:   opt.Val(cost.Mana{cost.O(3), cost.G, cost.G}),
		Types:      []types.Card{types.Creature},
		Subtypes:   []types.Sub{types.Insect},
		Colors:     []color.Color{color.Green},
		Power:      opt.Val(game.PT{Value: 3}),
		Toughness:  opt.Val(game.PT{Value: 3}),
		OracleText: giantDustwaspOracleText,
		StaticAbilities: []game.StaticAbility{
			game.FlyingStaticBody,
			suspendFamilyAbility(cost.Mana{cost.O(1), cost.G}, 4),
		},
	}}
}

func newShadeOfTrokair() *game.CardDef {
	return &game.CardDef{CardFace: game.CardFace{
		Name:       "Shade of Trokair",
		ManaCost:   opt.Val(cost.Mana{cost.O(3), cost.W}),
		Types:      []types.Card{types.Creature},
		Subtypes:   []types.Sub{types.Shade},
		Colors:     []color.Color{color.White},
		Power:      opt.Val(game.PT{Value: 1}),
		Toughness:  opt.Val(game.PT{Value: 2}),
		OracleText: shadeOfTrokairOracleText,
		ActivatedAbilities: []game.ActivatedAbility{{
			Text:           shadeOfTrokairAbilityText,
			ManaCost:       opt.Val(cost.Mana{cost.W}),
			ZoneOfFunction: zone.Battlefield,
			Content: game.Mode{Sequence: []game.Instruction{{
				Primitive: game.ModifyPT{
					Object:         game.SourcePermanentReference(),
					PowerDelta:     game.Fixed(1),
					ToughnessDelta: game.Fixed(1),
					Duration:       game.DurationUntilEndOfTurn,
				},
			}}}.Ability(),
		}},
		StaticAbilities: []game.StaticAbility{
			suspendFamilyAbility(cost.Mana{cost.W}, 3),
		},
	}}
}

func newShivanMeteor() *game.CardDef {
	return &game.CardDef{CardFace: game.CardFace{
		Name:       "Shivan Meteor",
		ManaCost:   opt.Val(cost.Mana{cost.O(3), cost.R, cost.R}),
		Types:      []types.Card{types.Sorcery},
		Colors:     []color.Color{color.Red},
		OracleText: shivanMeteorOracleText,
		SpellAbility: opt.Val(game.Mode{
			Text: shivanMeteorSpellText,
			Targets: []game.TargetSpec{{
				MinTargets: 1,
				MaxTargets: 1,
				Constraint: "target creature",
				Allow:      game.TargetAllowPermanent,
				Selection: opt.Val(game.Selection{
					RequiredTypes: []types.Card{types.Creature},
				}),
			}},
			Sequence: []game.Instruction{{
				Primitive: game.Damage{
					Amount:    game.Fixed(13),
					Recipient: game.ObjectDamageRecipient(game.TargetPermanentReference(0)),
				},
			}},
		}.Ability()),
		StaticAbilities: []game.StaticAbility{
			suspendFamilyAbility(cost.Mana{cost.O(1), cost.R, cost.R}, 2),
		},
	}}
}

func newGargadon() *game.CardDef {
	return &game.CardDef{CardFace: game.CardFace{
		Name:       "Gargadon",
		ManaCost:   opt.Val(cost.Mana{cost.O(5), cost.R, cost.R}),
		Types:      []types.Card{types.Creature},
		Subtypes:   []types.Sub{types.Beast},
		Colors:     []color.Color{color.Red},
		Power:      opt.Val(game.PT{Value: 7}),
		Toughness:  opt.Val(game.PT{Value: 5}),
		OracleText: gargadonOracleText,
		StaticAbilities: []game.StaticAbility{
			game.TrampleStaticBody,
			suspendFamilyAbility(cost.Mana{cost.O(1), cost.R}, 4),
		},
	}}
}

func newSolTalisman() *game.CardDef {
	return &game.CardDef{CardFace: game.CardFace{
		Name:       "Sol Talisman",
		Types:      []types.Card{types.Artifact},
		OracleText: solTalismanOracleText,
		StaticAbilities: []game.StaticAbility{
			suspendFamilyAbility(cost.Mana{cost.O(1)}, 3),
		},
		ManaAbilities: []game.ManaAbility{{
			Text:            "{T}: Add {C}{C}.",
			AdditionalCosts: cost.Tap,
			Content: game.Mode{Sequence: []game.Instruction{{
				Primitive: game.AddMana{Amount: game.Fixed(2), ManaColor: mana.C},
			}}}.Ability(),
		}},
	}}
}

func newPetrifiedPlating() *game.CardDef {
	attached := game.AttachedObjectGroup(game.SourcePermanentReference())
	return &game.CardDef{ColorIdentity: color.NewIdentity(color.Green), CardFace: game.CardFace{
		Name:       "Petrified Plating",
		ManaCost:   opt.Val(cost.Mana{cost.O(2), cost.G}),
		Types:      []types.Card{types.Enchantment},
		Subtypes:   []types.Sub{types.Aura},
		Colors:     []color.Color{color.Green},
		OracleText: petrifiedPlatingOracleText,
		StaticAbilities: []game.StaticAbility{
			{
				Text: "Enchant creature",
				KeywordAbilities: []game.KeywordAbility{game.EnchantKeyword{
					Target: game.TargetSpec{
						MinTargets: 1,
						MaxTargets: 1,
						Constraint: "target creature",
						Allow:      game.TargetAllowPermanent,
						Selection:  opt.Val(game.Selection{RequiredTypes: []types.Card{types.Creature}}),
					},
				}},
			},
			{
				Text: "Enchanted creature gets +2/+2.",
				ContinuousEffects: []game.ContinuousEffect{{
					Layer:          game.LayerPowerToughnessModify,
					Group:          attached,
					PowerDelta:     2,
					ToughnessDelta: 2,
				}},
			},
			suspendFamilyAbility(cost.Mana{cost.G}, 2),
		},
	}}
}
