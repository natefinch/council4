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
	rakishRevelersEntersText  = "When this creature enters, create a 1/1 green and white Citizen creature token."
	rakishRevelersAbilityText = `{2}, Exile this card from your hand: Target land gains "{T}: Add {R}, {G}, or {W}" until this card is cast from exile. You may cast this card for as long as it remains exiled.`
)

var RakishRevelers = cardset.Entry{
	OracleID: "7db1402e-a434-45d2-9d21-9e0faeeaff10",
	Name:     "Rakish Revelers",
	New:      newRakishRevelers,
	Verification: "mtg/rules/rakish_revelers_test.go: " +
		"TestRakishRevelersLandManaAbilityEndsWhenCastFromExile/cast_from_exile_uses_granted_mana_then_ends_grant; " +
		"TestRakishRevelersLandManaAbilityEndsWhenCastFromExile/leaving_exile_without_cast_retains_grant; " +
		"printing 9c74197a-367c-40a4-9eb5-6943490bba09; pinned Oracle corpus " +
		"6da9ced0e19bd384771ab8f14051cc45a8dc90302082b875fa6e039d2399a1b4",
}

func newRakishRevelers() *game.CardDef {
	landMana := game.TapManaChoiceAbility(mana.R, mana.G, mana.W)
	landMana.Text = "{T}: Add {R}, {G}, or {W}"
	citizen := &game.CardDef{CardFace: game.CardFace{
		Name:      "Citizen",
		Colors:    []color.Color{color.Green, color.White},
		Types:     []types.Card{types.Creature},
		Subtypes:  []types.Sub{types.Sub("Citizen")},
		Power:     opt.Val(game.PT{Value: 1}),
		Toughness: opt.Val(game.PT{Value: 1}),
	}}

	return &game.CardDef{
		ColorIdentity: color.NewIdentity(color.Red, color.Green, color.White),
		CardFace: game.CardFace{
			Name:       "Rakish Revelers",
			ManaCost:   opt.Val(cost.Mana{cost.O(2), cost.R, cost.G, cost.W}),
			Colors:     []color.Color{color.Red, color.Green, color.White},
			Types:      []types.Card{types.Creature},
			Subtypes:   []types.Sub{types.Elf, types.Druid, types.Rogue},
			Power:      opt.Val(game.PT{Value: 5}),
			Toughness:  opt.Val(game.PT{Value: 3}),
			OracleText: rakishRevelersEntersText + "\n" + rakishRevelersAbilityText,
			TriggeredAbilities: []game.TriggeredAbility{{
				Text: rakishRevelersEntersText,
				Trigger: game.TriggerCondition{
					Type: game.TriggerWhen,
					Pattern: game.TriggerPattern{
						Event:  game.EventPermanentEnteredBattlefield,
						Source: game.TriggerSourceSelf,
					},
				},
				Content: game.AbilityContent{
					Modes: []game.Mode{{Sequence: []game.Instruction{{
						Primitive: game.CreateToken{
							Amount: game.Fixed(1),
							Source: game.TokenDef(citizen),
						},
					}}}},
					MinModes: 1,
					MaxModes: 1,
				},
			}},
			ActivatedAbilities: []game.ActivatedAbility{{
				Text:            rakishRevelersAbilityText,
				ManaCost:        opt.Val(cost.Mana{cost.O(2)}),
				ZoneOfFunction:  zone.Hand,
				AdditionalCosts: []cost.Additional{{Kind: cost.AdditionalExileSource, Text: "Exile this card from your hand", Source: zone.Hand, Amount: 1}},
				Content: game.AbilityContent{
					Modes: []game.Mode{{
						Targets: []game.TargetSpec{{
							MinTargets: 1,
							MaxTargets: 1,
							Constraint: "target land",
							Allow:      game.TargetAllowPermanent,
							Selection: opt.Val(game.Selection{
								RequiredTypes: []types.Card{types.Land},
							}),
						}},
						Sequence: []game.Instruction{
							{Primitive: game.ApplyContinuous{
								Object: opt.Val(game.TargetPermanentReference(0)),
								ContinuousEffects: []game.ContinuousEffect{{
									Layer:        game.LayerAbility,
									AddAbilities: []game.Ability{&landMana},
								}},
								Duration: game.DurationUntilSourceCastFromExile,
							}},
							{Primitive: game.GrantCastPermission{
								Card:     game.CardReference{Kind: game.CardReferenceSource},
								FromZone: zone.Exile,
								Face:     game.FaceFront,
								Duration: game.DurationPermanent,
							}},
						},
					}},
					MinModes: 1,
					MaxModes: 1,
				},
			}},
		},
	}
}
