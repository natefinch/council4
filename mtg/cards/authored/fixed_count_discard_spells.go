package authored

import (
	"github.com/natefinch/council4/mtg/cardprogram"
	"github.com/natefinch/council4/mtg/cards/cardset"
	"github.com/natefinch/council4/mtg/game"
	"github.com/natefinch/council4/mtg/game/color"
	"github.com/natefinch/council4/mtg/game/cost"
	"github.com/natefinch/council4/mtg/game/counter"
	"github.com/natefinch/council4/mtg/game/types"
	"github.com/natefinch/council4/mtg/game/zone"
	"github.com/natefinch/council4/opt"
)

const (
	miresMaliceOracleID                             = "1e7b18a3-43eb-4491-bb19-99f261a94719"
	consignOblivionOracleID                         = "8fe7436b-2467-486e-8a2d-7cbf21a65da9"
	mindRakeOracleID                                = "1d8e0d40-ab2c-46e2-80c2-69dfdd47aefc"
	mindstabOracleID                                = "338c06ec-47b5-47e7-9fe1-39ff381b36a5"
	miresMaliceOracleText                           = "Target opponent discards two cards.\nAwaken 3—{5}{B} (If you cast this spell for {5}{B}, also put three +1/+1 counters on target land you control and it becomes a 0/0 Elemental creature with haste. It's still a land.)"
	consignOracleText                               = "Return target nonland permanent to its owner's hand."
	oblivionOracleText                              = "Aftermath (Cast this spell only from your graveyard. Then exile it.)\nTarget opponent discards two cards."
	mindRakeOracleText                              = "Target player discards two cards.\nOverload {1}{B} (You may cast this spell for its overload cost. If you do, change \"target\" in its text to \"each.\")"
	mindstabOracleText                              = "Target player discards three cards.\nSuspend 4—{B} (Rather than cast this card from your hand, you may pay {B} and exile it with four time counters on it. At the beginning of your upkeep, remove a time counter. When the last is removed, you may cast it without paying its mana cost.)"
	miresMaliceAwakenCost     cost.AlternativeIndex = 1
	miresMaliceSpellProgramID                       = miresMaliceOracleID + "/spell/0"
)

var miresMaliceSpellProgram = game.ProgramReference{
	ID:      miresMaliceSpellProgramID,
	Version: "1",
}

var MiresMalice = cardset.Entry{
	OracleID: miresMaliceOracleID,
	Name:     "Mire's Malice",
	New:      newMiresMalice,
	Programs: []cardprogram.Program{{
		Reference: miresMaliceSpellProgram,
		Resolve:   resolveMiresMalice,
	}},
	Verification: "mtg/rules/fixed_count_discard_spells_test.go: " +
		"TestFixedCountDiscardSpells/Mires_Malice",
}

func newMiresMalice() *game.CardDef {
	return &game.CardDef{
		ColorIdentity: color.NewIdentity(color.Black),
		CardFace: game.CardFace{
			Name:       "Mire's Malice",
			ManaCost:   opt.Val(cost.Mana{cost.O(3), cost.B}),
			Types:      []types.Card{types.Sorcery},
			Colors:     []color.Color{color.Black},
			OracleText: miresMaliceOracleText,
			AlternativeCosts: []cost.Alternative{{
				Label:    "Awaken",
				ManaCost: opt.Val(cost.Mana{cost.O(5), cost.B}),
			}},
			SpellAbility: opt.Val(game.Mode{
				Text:    miresMaliceOracleText,
				Program: miresMaliceSpellProgram,
				Targets: []game.TargetSpec{
					{
						MinTargets: 1,
						MaxTargets: 1,
						Constraint: "target opponent",
						Allow:      game.TargetAllowPlayer,
						Selection:  opt.Val(game.Selection{Player: game.PlayerOpponent}),
					},
					{
						MinTargets:      1,
						MaxTargets:      1,
						Constraint:      "target land you control",
						Allow:           game.TargetAllowPermanent,
						AlternativeCost: miresMaliceAwakenCost,
						Selection: opt.Val(game.Selection{
							RequiredTypes: []types.Card{types.Land},
							Controller:    game.ControllerYou,
						}),
					},
				},
			}.Ability()),
		},
	}
}

func resolveMiresMalice(ctx cardprogram.Context) error {
	if _, err := ctx.Execute(game.Discard{
		Amount: game.Fixed(2),
		Player: game.TargetPlayerReference(0),
	}); err != nil {
		return err
	}
	if ctx.View().Source().AlternativeCost != miresMaliceAwakenCost {
		return nil
	}
	if _, err := ctx.Execute(game.AddCounter{
		Object:      game.TargetPermanentReference(1),
		Amount:      game.Fixed(3),
		CounterKind: counter.PlusOnePlusOne,
	}); err != nil {
		return err
	}
	_, err := ctx.Execute(game.ApplyContinuous{
		Object: opt.Val(game.TargetPermanentReference(1)),
		ContinuousEffects: []game.ContinuousEffect{
			{
				Layer:          game.LayerType,
				AddTypes:       []types.Card{types.Creature},
				RemoveSubtypes: types.SubtypesForType(types.Creature),
				AddSubtypes:    []types.Sub{types.Elemental},
			},
			{Layer: game.LayerAbility, AddKeywords: []game.Keyword{game.Haste}},
			{
				Layer:        game.LayerPowerToughnessSet,
				SetPower:     opt.Val(game.PT{Value: 0}),
				SetToughness: opt.Val(game.PT{Value: 0}),
			},
		},
		Duration: game.DurationPermanent,
	})
	return err
}

var ConsignOblivion = cardset.Entry{
	OracleID: consignOblivionOracleID,
	Name:     "Consign",
	New:      newConsignOblivion,
	Verification: "mtg/rules/fixed_count_discard_spells_test.go: " +
		"TestFixedCountDiscardSpells/Consign_Oblivion",
}

func newConsignOblivion() *game.CardDef {
	return &game.CardDef{
		ColorIdentity: color.NewIdentity(color.Blue, color.Black),
		Layout:        game.LayoutSplit,
		CardFace: game.CardFace{
			Name:       "Consign",
			ManaCost:   opt.Val(cost.Mana{cost.O(1), cost.U}),
			Types:      []types.Card{types.Instant},
			Colors:     []color.Color{color.Blue},
			OracleText: consignOracleText,
			SpellAbility: opt.Val(game.Mode{
				Text: consignOracleText,
				Targets: []game.TargetSpec{{
					MinTargets: 1,
					MaxTargets: 1,
					Constraint: "target nonland permanent",
					Allow:      game.TargetAllowPermanent,
					Selection: opt.Val(game.Selection{
						ExcludedTypes: []types.Card{types.Land},
					}),
				}},
				Sequence: []game.Instruction{{
					Primitive: game.MovePermanent{
						Object:      game.TargetPermanentReference(0),
						Destination: zone.Hand,
					},
				}},
			}.Ability()),
		},
		Alternate: opt.Val(game.CardFace{
			Name:       "Oblivion",
			ManaCost:   opt.Val(cost.Mana{cost.O(4), cost.B}),
			Types:      []types.Card{types.Sorcery},
			Colors:     []color.Color{color.Black},
			OracleText: oblivionOracleText,
			StaticAbilities: []game.StaticAbility{
				game.AftermathStaticBody,
			},
			SpellAbility: opt.Val(game.Mode{
				Text: "Target opponent discards two cards.",
				Targets: []game.TargetSpec{{
					MinTargets: 1,
					MaxTargets: 1,
					Constraint: "target opponent",
					Allow:      game.TargetAllowPlayer,
					Selection:  opt.Val(game.Selection{Player: game.PlayerOpponent}),
				}},
				Sequence: []game.Instruction{{
					Primitive: game.Discard{
						Amount: game.Fixed(2),
						Player: game.TargetPlayerReference(0),
					},
				}},
			}.Ability()),
		}),
	}
}

var MindRake = cardset.Entry{
	OracleID: mindRakeOracleID,
	Name:     "Mind Rake",
	New:      newMindRake,
	Verification: "mtg/rules/fixed_count_discard_spells_test.go: " +
		"TestFixedCountDiscardSpells/Mind_Rake",
}

func newMindRake() *game.CardDef {
	return &game.CardDef{
		ColorIdentity: color.NewIdentity(color.Black),
		CardFace: game.CardFace{
			Name:       "Mind Rake",
			ManaCost:   opt.Val(cost.Mana{cost.O(2), cost.B}),
			Types:      []types.Card{types.Sorcery},
			Colors:     []color.Color{color.Black},
			OracleText: mindRakeOracleText,
			SpellAbility: opt.Val(game.Mode{
				Text: "Target player discards two cards.",
				Targets: []game.TargetSpec{{
					MinTargets: 1,
					MaxTargets: 1,
					Constraint: "target player",
					Allow:      game.TargetAllowPlayer,
				}},
				Sequence: []game.Instruction{{
					Primitive: game.Discard{
						Amount: game.Fixed(2),
						Player: game.TargetPlayerReference(0),
					},
				}},
			}.Ability()),
			Overload: opt.Val(game.OverloadAbility{
				Cost: cost.Mana{cost.O(1), cost.B},
				SpellAbility: game.Mode{
					Text: "Each player discards two cards.",
					Sequence: []game.Instruction{{
						Primitive: game.Discard{
							Amount:      game.Fixed(2),
							PlayerGroup: game.AllPlayersReference(),
						},
					}},
				}.Ability(),
			}),
		},
	}
}

var Mindstab = cardset.Entry{
	OracleID: mindstabOracleID,
	Name:     "Mindstab",
	New:      newMindstab,
	Verification: "mtg/rules/fixed_count_discard_spells_test.go: " +
		"TestFixedCountDiscardSpells/Mindstab_Suspend",
}

func newMindstab() *game.CardDef {
	return &game.CardDef{
		ColorIdentity: color.NewIdentity(color.Black),
		CardFace: game.CardFace{
			Name:       "Mindstab",
			ManaCost:   opt.Val(cost.Mana{cost.O(5), cost.B}),
			Types:      []types.Card{types.Sorcery},
			Colors:     []color.Color{color.Black},
			OracleText: mindstabOracleText,
			StaticAbilities: []game.StaticAbility{{
				KeywordAbilities: []game.KeywordAbility{game.SuspendKeyword{
					Cost:         cost.Mana{cost.B},
					TimeCounters: 4,
				}},
			}},
			SpellAbility: opt.Val(game.Mode{
				Text: "Target player discards three cards.",
				Targets: []game.TargetSpec{{
					MinTargets: 1,
					MaxTargets: 1,
					Constraint: "target player",
					Allow:      game.TargetAllowPlayer,
				}},
				Sequence: []game.Instruction{{
					Primitive: game.Discard{
						Amount: game.Fixed(3),
						Player: game.TargetPlayerReference(0),
					},
				}},
			}.Ability()),
		},
	}
}
