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
	elvenBowOracleID      = "43daed96-2216-4f17-82ce-3eccd5d69936"
	draugrsHelmOracleID   = "8762e9ec-e026-45aa-9c7b-d894d17c75a2"
	dwarvenHammerOracleID = "a6365f98-f652-492b-81de-5f8cd6fe0a1c"
)

var (
	elvenBowEntry      = game.ProgramReference{ID: elvenBowOracleID + "/entry/0", Version: "1"}
	draugrsHelmEntry   = game.ProgramReference{ID: draugrsHelmOracleID + "/entry/0", Version: "1"}
	dwarvenHammerEntry = game.ProgramReference{ID: dwarvenHammerOracleID + "/entry/0", Version: "1"}

	ElvenBow = cardset.Entry{
		OracleID: elvenBowOracleID, Name: "Elven Bow", New: newElvenBow,
		Verification: "mtg/rules/optional_payment_equipment_tokens_test.go: TestOptionalPaymentEquipmentTokenOwnText/Elven_Bow",
		Programs:     []cardprogram.Program{{Reference: elvenBowEntry, Resolve: resolveElvenBowEntry}},
	}
	DraugrsHelm = cardset.Entry{
		OracleID: draugrsHelmOracleID, Name: "Draugr's Helm", New: newDraugrsHelm,
		Verification: "mtg/rules/optional_payment_equipment_tokens_test.go: TestOptionalPaymentEquipmentTokenOwnText/Draugrs_Helm",
		Programs:     []cardprogram.Program{{Reference: draugrsHelmEntry, Resolve: resolveDraugrsHelmEntry}},
	}
	DwarvenHammer = cardset.Entry{
		OracleID: dwarvenHammerOracleID, Name: "Dwarven Hammer", New: newDwarvenHammer,
		Verification: "mtg/rules/optional_payment_equipment_tokens_test.go: TestOptionalPaymentEquipmentTokenOwnText/Dwarven_Hammer",
		Programs:     []cardprogram.Program{{Reference: dwarvenHammerEntry, Resolve: resolveDwarvenHammerEntry}},
	}
)

func newElvenBow() *game.CardDef {
	attached := game.AttachedObjectGroup(game.SourcePermanentReference())
	return &game.CardDef{
		ColorIdentity: color.NewIdentity(color.Green),
		CardFace: game.CardFace{
			Name:       "Elven Bow",
			ManaCost:   opt.Val(cost.Mana{cost.G}),
			Colors:     []color.Color{color.Green},
			Types:      []types.Card{types.Artifact},
			Subtypes:   []types.Sub{types.Equipment},
			OracleText: "When this Equipment enters, you may pay {2}. If you do, create a 1/1 green Elf Warrior creature token, then attach this Equipment to it.\nEquipped creature gets +1/+2 and has reach.\nEquip {3}",
			TriggeredAbilities: []game.TriggeredAbility{{
				Text: "When this Equipment enters, you may pay {2}. If you do, create a 1/1 green Elf Warrior creature token, then attach this Equipment to it.",
				Trigger: game.TriggerCondition{Pattern: game.TriggerPattern{
					Event:  game.EventPermanentEnteredBattlefield,
					Source: game.TriggerSourceSelf,
				}},
				Content: game.Mode{Text: "When this Equipment enters, you may pay {2}. If you do, create a 1/1 green Elf Warrior creature token, then attach this Equipment to it.", Program: elvenBowEntry}.Ability(),
			}},
			StaticAbilities: []game.StaticAbility{{
				Text: "Equipped creature gets +1/+2 and has reach.",
				ContinuousEffects: []game.ContinuousEffect{
					{Layer: game.LayerPowerToughnessModify, Group: attached, PowerDelta: 1, ToughnessDelta: 2},
					{Layer: game.LayerAbility, Group: attached, AddKeywords: []game.Keyword{game.Reach}},
				},
			}},
			ActivatedAbilities: []game.ActivatedAbility{game.EquipActivatedAbility(cost.Mana{cost.O(3)})},
		},
	}
}

func newDraugrsHelm() *game.CardDef {
	attached := game.AttachedObjectGroup(game.SourcePermanentReference())
	return &game.CardDef{
		ColorIdentity: color.NewIdentity(color.Black),
		CardFace: game.CardFace{
			Name:       "Draugr's Helm",
			ManaCost:   opt.Val(cost.Mana{cost.O(1), cost.B}),
			Colors:     []color.Color{color.Black},
			Types:      []types.Card{types.Artifact},
			Subtypes:   []types.Sub{types.Equipment},
			OracleText: "When this Equipment enters, you may pay {2}{B}. If you do, create a 2/2 black Zombie Berserker creature token, then attach this Equipment to it.\nEquipped creature gets +2/+2 and has menace. (It can't be blocked except by two or more creatures.)\nEquip {4}",
			TriggeredAbilities: []game.TriggeredAbility{{
				Text: "When this Equipment enters, you may pay {2}{B}. If you do, create a 2/2 black Zombie Berserker creature token, then attach this Equipment to it.",
				Trigger: game.TriggerCondition{Pattern: game.TriggerPattern{
					Event:  game.EventPermanentEnteredBattlefield,
					Source: game.TriggerSourceSelf,
				}},
				Content: game.Mode{Text: "When this Equipment enters, you may pay {2}{B}. If you do, create a 2/2 black Zombie Berserker creature token, then attach this Equipment to it.", Program: draugrsHelmEntry}.Ability(),
			}},
			StaticAbilities: []game.StaticAbility{{
				Text: "Equipped creature gets +2/+2 and has menace. (It can't be blocked except by two or more creatures.)",
				ContinuousEffects: []game.ContinuousEffect{
					{Layer: game.LayerPowerToughnessModify, Group: attached, PowerDelta: 2, ToughnessDelta: 2},
					{Layer: game.LayerAbility, Group: attached, AddKeywords: []game.Keyword{game.Menace}},
				},
			}},
			ActivatedAbilities: []game.ActivatedAbility{game.EquipActivatedAbility(cost.Mana{cost.O(4)})},
		},
	}
}

func newDwarvenHammer() *game.CardDef {
	attached := game.AttachedObjectGroup(game.SourcePermanentReference())
	return &game.CardDef{
		ColorIdentity: color.NewIdentity(color.Red),
		CardFace: game.CardFace{
			Name:       "Dwarven Hammer",
			ManaCost:   opt.Val(cost.Mana{cost.O(2), cost.R}),
			Colors:     []color.Color{color.Red},
			Types:      []types.Card{types.Artifact},
			Subtypes:   []types.Sub{types.Equipment},
			OracleText: "When this Equipment enters, you may pay {2}. If you do, create a 2/1 red Dwarf Berserker creature token, then attach this Equipment to it.\nEquipped creature gets +3/+0 and has trample.\nEquip {3}",
			TriggeredAbilities: []game.TriggeredAbility{{
				Text: "When this Equipment enters, you may pay {2}. If you do, create a 2/1 red Dwarf Berserker creature token, then attach this Equipment to it.",
				Trigger: game.TriggerCondition{Pattern: game.TriggerPattern{
					Event:  game.EventPermanentEnteredBattlefield,
					Source: game.TriggerSourceSelf,
				}},
				Content: game.Mode{Text: "When this Equipment enters, you may pay {2}. If you do, create a 2/1 red Dwarf Berserker creature token, then attach this Equipment to it.", Program: dwarvenHammerEntry}.Ability(),
			}},
			StaticAbilities: []game.StaticAbility{{
				Text: "Equipped creature gets +3/+0 and has trample.",
				ContinuousEffects: []game.ContinuousEffect{
					{Layer: game.LayerPowerToughnessModify, Group: attached, PowerDelta: 3},
					{Layer: game.LayerAbility, Group: attached, AddKeywords: []game.Keyword{game.Trample}},
				},
			}},
			ActivatedAbilities: []game.ActivatedAbility{game.EquipActivatedAbility(cost.Mana{cost.O(3)})},
		},
	}
}

func resolveElvenBowEntry(ctx cardprogram.Context) error {
	return createAndAttachEquipmentToken(
		ctx,
		cost.Mana{cost.O(2)},
		"Pay {2} to create an Elf Warrior token and attach Elven Bow?",
		"Elf Warrior Token",
		color.Green,
		[]types.Sub{types.Elf, types.Warrior},
		1, 1,
		game.LinkedKey(elvenBowOracleID+"/entry-token"),
	)
}

func resolveDraugrsHelmEntry(ctx cardprogram.Context) error {
	return createAndAttachEquipmentToken(
		ctx,
		cost.Mana{cost.O(2), cost.B},
		"Pay {2}{B} to create a Zombie Berserker token and attach Draugr's Helm?",
		"Zombie Berserker Token",
		color.Black,
		[]types.Sub{types.Zombie, types.Berserker},
		2, 2,
		game.LinkedKey(draugrsHelmOracleID+"/entry-token"),
	)
}

func resolveDwarvenHammerEntry(ctx cardprogram.Context) error {
	return createAndAttachEquipmentToken(
		ctx,
		cost.Mana{cost.O(2)},
		"Pay {2} to create a Dwarf Berserker token and attach Dwarven Hammer?",
		"Dwarf Berserker Token",
		color.Red,
		[]types.Sub{types.Dwarf, types.Berserker},
		2, 1,
		game.LinkedKey(dwarvenHammerOracleID+"/entry-token"),
	)
}

func createAndAttachEquipmentToken(
	ctx cardprogram.Context,
	payment cost.Mana,
	prompt string,
	tokenName string,
	tokenColor color.Color,
	subtypes []types.Sub,
	power, toughness int,
	linkedToken game.LinkedKey,
) error {
	paid, err := ctx.Execute(game.Pay{Payment: game.ResolutionPayment{
		Prompt:   prompt,
		ManaCost: opt.Val(payment),
	}})
	if err != nil || !paid.Succeeded {
		return err
	}

	token := &game.CardDef{
		ColorIdentity: color.NewIdentity(tokenColor),
		CardFace: game.CardFace{
			Name:      tokenName,
			Colors:    []color.Color{tokenColor},
			Types:     []types.Card{types.Creature},
			Subtypes:  subtypes,
			Power:     opt.Val(game.PT{Value: power}),
			Toughness: opt.Val(game.PT{Value: toughness}),
		},
	}
	created, err := ctx.Execute(game.CreateToken{
		Amount:        game.Fixed(1),
		Source:        game.TokenDef(token),
		Recipient:     opt.Val(game.ControllerReference()),
		PublishLinked: linkedToken,
	})
	if err != nil || !created.Succeeded {
		return err
	}

	_, err = ctx.Execute(game.Attach{
		Attachment: game.SourcePermanentReference(),
		Target:     game.LinkedObjectReference(string(linkedToken)),
	})
	return err
}
