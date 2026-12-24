package authored

import (
	"github.com/natefinch/council4/mtg/cards/cardset"
	"github.com/natefinch/council4/mtg/game"
	"github.com/natefinch/council4/mtg/game/color"
	"github.com/natefinch/council4/mtg/game/cost"
	"github.com/natefinch/council4/mtg/game/types"
	"github.com/natefinch/council4/opt"
)

const (
	korDirgeOracleID = "44ae1c25-8622-4a58-92e0-12d76f084718"
	korChantOracleID = "5b3f6817-5d7a-4d83-ad1d-df75b4e1970b"

	korDamageRedirectionText = "All damage that would be dealt this turn to target creature you control by a source of your choice is dealt to another target creature instead."
)

var KorDirge = cardset.Entry{
	OracleID: korDirgeOracleID,
	Name:     "Kor Dirge",
	New:      newKorDirge,
	Verification: "mtg/rules/kor_damage_redirection_test.go: TestKorDirgeRedirectsChosenSourceDamage/Kor_Dirge; " +
		"printing e55cf5e9-b343-4307-a379-925d94a8a003; CR 2026-09-25 601.2c, 608.2b, 609.7a-b, 611.2a, 614.9, 514.2",
}

var KorChant = cardset.Entry{
	OracleID: korChantOracleID,
	Name:     "Kor Chant",
	New:      newKorChant,
	Verification: "mtg/rules/kor_damage_redirection_test.go: TestKorChantRedirectsChosenSourceDamage/Kor_Chant; " +
		"printing 27e20ee1-ab61-463b-b516-0a883d9c7c39; CR 2026-09-25 601.2c, 608.2b, 609.7a-b, 611.2a, 614.9, 514.2",
}

func newKorDirge() *game.CardDef {
	return newKorDamageRedirectionCard("Kor Dirge", color.Black, cost.Mana{cost.O(2), cost.B})
}

func newKorChant() *game.CardDef {
	return newKorDamageRedirectionCard("Kor Chant", color.White, cost.Mana{cost.O(2), cost.W})
}

func newKorDamageRedirectionCard(name string, cardColor color.Color, manaCost cost.Mana) *game.CardDef {
	creature := game.Selection{RequiredTypes: []types.Card{types.Creature}}
	creatureYouControl := game.Selection{
		RequiredTypes: []types.Card{types.Creature},
		Controller:    game.ControllerYou,
	}

	return &game.CardDef{
		ColorIdentity: color.NewIdentity(cardColor),
		CardFace: game.CardFace{
			Name:       name,
			ManaCost:   opt.Val(manaCost),
			Types:      []types.Card{types.Instant},
			Colors:     []color.Color{cardColor},
			OracleText: korDamageRedirectionText,
			SpellAbility: opt.Val(game.Mode{
				Targets: []game.TargetSpec{
					{
						MinTargets: 1,
						MaxTargets: 1,
						Constraint: "target creature you control",
						Allow:      game.TargetAllowPermanent,
						Selection:  opt.Val(creatureYouControl),
						Chooser:    game.TargetChooserController,
					},
					{
						MinTargets:               1,
						MaxTargets:               1,
						Constraint:               "another target creature",
						Allow:                    game.TargetAllowPermanent,
						Selection:                opt.Val(creature),
						Chooser:                  game.TargetChooserController,
						DistinctFromPriorTargets: true,
					},
				},
				Sequence: []game.Instruction{{
					Primitive: game.PreventDamage{
						Object:         game.TargetPermanentReference(0),
						All:            true,
						OneShot:        true,
						Redirect:       game.DamageRedirectToObject,
						RedirectObject: game.TargetPermanentReference(1),
					},
				}},
			}.Ability()),
		},
	}
}
