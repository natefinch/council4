package authored

import (
	"github.com/natefinch/council4/mtg/cardprogram"
	"github.com/natefinch/council4/mtg/cards/cardset"
	"github.com/natefinch/council4/mtg/game"
	"github.com/natefinch/council4/mtg/game/color"
	"github.com/natefinch/council4/mtg/game/cost"
	"github.com/natefinch/council4/mtg/game/types"
	"github.com/natefinch/council4/opt"
)

const artifactEnchantmentShuffleRemovalText = "Choose target artifact or enchantment. Its owner shuffles it into their library."

var (
	deglamerSpellProgram = game.ProgramReference{
		ID: "049d2e18-8fa9-44d9-8618-f675592cb624/spell/0", Version: "1",
	}
	unravelTheAetherSpellProgram = game.ProgramReference{
		ID: "128e0bd1-ed1d-4f53-8dae-83ee95f6fa2a/spell/0", Version: "1",
	}

	Deglamer = cardset.Entry{
		OracleID: "049d2e18-8fa9-44d9-8618-f675592cb624",
		Name:     "Deglamer",
		New:      newDeglamer,
		Programs: []cardprogram.Program{{
			Reference: deglamerSpellProgram,
			Resolve:   resolveArtifactEnchantmentShuffleRemoval,
		}},
		Verification: "mtg/rules/artifact_enchantment_shuffle_removal_test.go: " +
			"TestArtifactEnchantmentShuffleRemoval/Deglamer; " +
			"printing 985b43aa-58f0-42fc-9ef0-a7925727d58f; " +
			"CR 2026-11-06 108.3, 115.1a/2, 304.1, 400.7, 601.2a-i, 608.2b, 701.24a,c",
	}
	UnravelTheAether = cardset.Entry{
		OracleID: "128e0bd1-ed1d-4f53-8dae-83ee95f6fa2a",
		Name:     "Unravel the Aether",
		New:      newUnravelTheAether,
		Programs: []cardprogram.Program{{
			Reference: unravelTheAetherSpellProgram,
			Resolve:   resolveArtifactEnchantmentShuffleRemoval,
		}},
		Verification: "mtg/rules/artifact_enchantment_shuffle_removal_test.go: " +
			"TestArtifactEnchantmentShuffleRemoval/Unravel_the_Aether; " +
			"printing 5584c26f-62ac-4d0b-9142-5159f2a05734; " +
			"CR 2026-11-06 108.3, 115.1a/2, 304.1, 400.7, 601.2a-i, 608.2b, 701.24a,c",
	}
)

func newDeglamer() *game.CardDef {
	return newArtifactEnchantmentShuffleRemovalCard("Deglamer", deglamerSpellProgram)
}

func newUnravelTheAether() *game.CardDef {
	return newArtifactEnchantmentShuffleRemovalCard("Unravel the Aether", unravelTheAetherSpellProgram)
}

func newArtifactEnchantmentShuffleRemovalCard(name string, program game.ProgramReference) *game.CardDef {
	return &game.CardDef{
		ColorIdentity: color.NewIdentity(color.Green),
		CardFace: game.CardFace{
			Name:       name,
			OracleText: artifactEnchantmentShuffleRemovalText,
			ManaCost:   opt.Val(cost.Mana{cost.O(1), cost.G}),
			Types:      []types.Card{types.Instant},
			Colors:     []color.Color{color.Green},
			SpellAbility: opt.Val(game.Mode{
				Text: artifactEnchantmentShuffleRemovalText,
				Targets: []game.TargetSpec{{
					MinTargets: 1,
					MaxTargets: 1,
					Allow:      game.TargetAllowPermanent,
					Selection: opt.Val(game.Selection{
						RequiredTypesAny: []types.Card{types.Artifact, types.Enchantment},
					}),
				}},
				Program: program,
			}.Ability()),
		},
	}
}

func resolveArtifactEnchantmentShuffleRemoval(ctx cardprogram.Context) error {
	_, err := ctx.Execute(game.ShufflePermanentIntoLibrary{
		Object: game.TargetPermanentReference(0),
	})
	return err
}
