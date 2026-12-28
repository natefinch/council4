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

const (
	angerOfTheGodsOracleID  = "3a7fe095-8278-4b1d-bec4-19b35bdcdd1b"
	yamabushisStormOracleID = "3dfeb0c5-85d6-48fb-b924-d7b77f4b89d6"
	crushTheWeakOracleID    = "4aa119f7-d411-4188-956e-547f7d14e789"

	angerOfTheGodsText     = "Anger of the Gods deals 3 damage to each creature. If a creature dealt damage this way would die this turn, exile it instead."
	yamabushisStormText    = "Yamabushi's Storm deals 1 damage to each creature. If a creature dealt damage this way would die this turn, exile it instead."
	crushTheWeakEffectText = "Crush the Weak deals 2 damage to each creature. If a creature dealt damage this way would die this turn, exile it instead."
	crushTheWeakOracleText = crushTheWeakEffectText + "\nForetell {R} (During your turn, you may pay {2} and exile this card from your hand face down. Cast it on a later turn for its foretell cost.)"
)

var (
	AngerOfTheGodsProgram  = game.ProgramReference{ID: angerOfTheGodsOracleID + "/spell/0", Version: "1"}
	YamabushisStormProgram = game.ProgramReference{ID: yamabushisStormOracleID + "/spell/0", Version: "1"}
	CrushTheWeakProgram    = game.ProgramReference{ID: crushTheWeakOracleID + "/spell/0", Version: "1"}

	AngerOfTheGods = cardset.Entry{
		OracleID: angerOfTheGodsOracleID,
		Name:     "Anger of the Gods",
		New:      newAngerOfTheGods,
		Programs: []cardprogram.Program{{Reference: AngerOfTheGodsProgram, Resolve: resolveAngerOfTheGods}},
		Verification: "mtg/rules/group_damage_death_exile_cards_test.go: " +
			"TestGroupDamageDeathExileRegisteredCards/Anger_of_the_Gods",
	}
	YamabushisStorm = cardset.Entry{
		OracleID: yamabushisStormOracleID,
		Name:     "Yamabushi's Storm",
		New:      newYamabushisStorm,
		Programs: []cardprogram.Program{{Reference: YamabushisStormProgram, Resolve: resolveYamabushisStorm}},
		Verification: "mtg/rules/group_damage_death_exile_cards_test.go: " +
			"TestGroupDamageDeathExileRegisteredCards/Yamabushi's_Storm",
	}
	CrushTheWeak = cardset.Entry{
		OracleID: crushTheWeakOracleID,
		Name:     "Crush the Weak",
		New:      newCrushTheWeak,
		Programs: []cardprogram.Program{{Reference: CrushTheWeakProgram, Resolve: resolveCrushTheWeak}},
		Verification: "mtg/rules/group_damage_death_exile_cards_test.go: " +
			"TestGroupDamageDeathExileRegisteredCards/Crush_the_Weak",
	}
)

func newAngerOfTheGods() *game.CardDef {
	return newGroupDamageDeathExileCard(
		"Anger of the Gods",
		angerOfTheGodsText,
		angerOfTheGodsText,
		cost.Mana{cost.O(1), cost.R, cost.R},
		AngerOfTheGodsProgram,
		false,
	)
}

func newYamabushisStorm() *game.CardDef {
	return newGroupDamageDeathExileCard(
		"Yamabushi's Storm",
		yamabushisStormText,
		yamabushisStormText,
		cost.Mana{cost.O(1), cost.R},
		YamabushisStormProgram,
		false,
	)
}

func newCrushTheWeak() *game.CardDef {
	return newGroupDamageDeathExileCard(
		"Crush the Weak",
		crushTheWeakOracleText,
		crushTheWeakEffectText,
		cost.Mana{cost.O(2), cost.R},
		CrushTheWeakProgram,
		true,
	)
}

func newGroupDamageDeathExileCard(
	name, oracleText, spellText string,
	manaCost cost.Mana,
	program game.ProgramReference,
	foretell bool,
) *game.CardDef {
	face := game.CardFace{
		Name:       name,
		ManaCost:   opt.Val(manaCost),
		Types:      []types.Card{types.Sorcery},
		Colors:     []color.Color{color.Red},
		OracleText: oracleText,
		SpellAbility: opt.Val(game.Mode{
			Text:    spellText,
			Program: program,
		}.Ability()),
	}
	if foretell {
		face.StaticAbilities = []game.StaticAbility{{
			KeywordAbilities: []game.KeywordAbility{
				game.ForetellKeyword{Cost: cost.Mana{cost.R}},
			},
		}}
	}
	return &game.CardDef{
		ColorIdentity: color.NewIdentity(color.Red),
		CardFace:      face,
	}
}

func resolveAngerOfTheGods(ctx cardprogram.Context) error {
	return resolveGroupDamageDeathExile(ctx, 3)
}

func resolveYamabushisStorm(ctx cardprogram.Context) error {
	return resolveGroupDamageDeathExile(ctx, 1)
}

func resolveCrushTheWeak(ctx cardprogram.Context) error {
	return resolveGroupDamageDeathExile(ctx, 2)
}

func resolveGroupDamageDeathExile(ctx cardprogram.Context, amount int) error {
	_, err := ctx.Execute(game.Damage{
		Amount: game.Fixed(amount),
		Recipient: game.GroupDamageRecipient(game.BattlefieldGroup(game.Selection{
			RequiredTypes: []types.Card{types.Creature},
		})),
		ExileDamagedCreaturesThisTurn: true,
	})
	return err
}
