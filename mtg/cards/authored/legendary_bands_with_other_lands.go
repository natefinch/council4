package authored

import (
	"github.com/natefinch/council4/mtg/cards/cardset"
	"github.com/natefinch/council4/mtg/game"
	"github.com/natefinch/council4/mtg/game/color"
	"github.com/natefinch/council4/mtg/game/types"
	"github.com/natefinch/council4/mtg/game/zone"
)

const legendaryBandsWithOtherLandsText = "Any legendary creatures can attack in a band as long as at least one has \"bands with other legendary creatures.\" Bands are blocked as a group. If at least two legendary creatures you control, one of which has \"bands with other legendary creatures,\" are blocking or being blocked by the same creature, you divide that creature's combat damage, not its controller, among any of the creatures it's being blocked by or is blocking.)"

var CathedralOfSerra = cardset.Entry{
	OracleID: "4b9922b9-c5b5-467e-8a5b-1e45e862194d",
	Name:     "Cathedral of Serra",
	New:      newCathedralOfSerra,
	Verification: "mtg/rules/legendary_bands_with_other_lands_test.go: TestCathedralOfSerraGrantsBandsWithOther/Cathedral_of_Serra; " +
		"printing e65356e6-0ead-49fd-b069-be1ea9b1c105; CR 2026-11-06 305.1-2, 604.1-2, 611.3, 613.1f, 508.1e, 702.22a-c,h,k, 510.1c-d",
}

var MountainStronghold = cardset.Entry{
	OracleID: "af147bb6-aa46-4fc9-af96-de3740c19fd5",
	Name:     "Mountain Stronghold",
	New:      newMountainStronghold,
	Verification: "mtg/rules/legendary_bands_with_other_lands_test.go: TestMountainStrongholdGrantsBandsWithOther/Mountain_Stronghold; " +
		"printing 314fd1d7-4bd8-4d95-b7c2-1aa6660ab88a; CR 2026-11-06 305.1-2, 604.1-2, 611.3, 613.1f, 508.1e, 702.22a-c,h,k, 510.1c-d",
}

var AdventurersGuildhouse = cardset.Entry{
	OracleID: "bf29b215-d4f5-4641-97ef-b65d4c463e72",
	Name:     "Adventurers' Guildhouse",
	New:      newAdventurersGuildhouse,
	Verification: "mtg/rules/legendary_bands_with_other_lands_test.go: TestAdventurersGuildhouseGrantsBandsWithOther/Adventurers'_Guildhouse; " +
		"printing 32865e68-5842-4f17-b2ea-4ffa743b511f; CR 2026-11-06 305.1-2, 604.1-2, 611.3, 613.1f, 508.1e, 702.22a-c,h,k, 510.1c-d",
}

var UnholyCitadel = cardset.Entry{
	OracleID: "d410027b-1c22-461e-939d-06a2c851352e",
	Name:     "Unholy Citadel",
	New:      newUnholyCitadel,
	Verification: "mtg/rules/legendary_bands_with_other_lands_test.go: TestUnholyCitadelGrantsBandsWithOther/Unholy_Citadel; " +
		"printing 9de534ff-fb48-4692-bd0f-dd237ca28502; CR 2026-11-06 305.1-2, 604.1-2, 611.3, 613.1f, 508.1e, 702.22a-c,h,k, 510.1c-d",
}

var SeafarersQuay = cardset.Entry{
	OracleID: "f71f01bc-caae-426b-a25a-bfbfeb9feb67",
	Name:     "Seafarer's Quay",
	New:      newSeafarersQuay,
	Verification: "mtg/rules/legendary_bands_with_other_lands_test.go: TestSeafarersQuayGrantsBandsWithOther/Seafarer's_Quay; " +
		"printing 66641d88-b3f0-4bcd-8d2d-29aa2de69e30; CR 2026-11-06 305.1-2, 604.1-2, 611.3, 613.1f, 508.1e, 702.22a-c,h,k, 510.1c-d",
}

func newCathedralOfSerra() *game.CardDef {
	return newLegendaryBandsWithOtherLand("Cathedral of Serra", color.White)
}

func newMountainStronghold() *game.CardDef {
	return newLegendaryBandsWithOtherLand("Mountain Stronghold", color.Red)
}

func newAdventurersGuildhouse() *game.CardDef {
	return newLegendaryBandsWithOtherLand("Adventurers' Guildhouse", color.Green)
}

func newUnholyCitadel() *game.CardDef {
	return newLegendaryBandsWithOtherLand("Unholy Citadel", color.Black)
}

func newSeafarersQuay() *game.CardDef {
	return newLegendaryBandsWithOtherLand("Seafarer's Quay", color.Blue)
}

func newLegendaryBandsWithOtherLand(name string, grantColor color.Color) *game.CardDef {
	legendaryCreatures := game.Selection{
		RequiredTypes: []types.Card{types.Creature},
		Supertypes:    []types.Super{types.Legendary},
	}
	bandsWithOther := game.BandsWithOtherStaticAbility(legendaryCreatures, "legendary creatures")
	return &game.CardDef{CardFace: game.CardFace{
		Name:       name,
		Types:      []types.Card{types.Land},
		OracleText: grantText(grantColor) + legendaryBandsWithOtherLandsText,
		StaticAbilities: []game.StaticAbility{{
			Text:           grantText(grantColor) + legendaryBandsWithOtherLandsText,
			ZoneOfFunction: zone.Battlefield,
			ContinuousEffects: []game.ContinuousEffect{{
				Layer: game.LayerAbility,
				Group: game.ObjectControlledGroup(game.SourcePermanentReference(), game.Selection{
					RequiredTypes: []types.Card{types.Creature},
					Supertypes:    []types.Super{types.Legendary},
					ColorsAny:     []color.Color{grantColor},
				}),
				AddAbilities: []game.Ability{&bandsWithOther},
			}},
		}},
	}}
}

func grantText(c color.Color) string {
	return map[color.Color]string{
		color.White: "White legendary creatures you control have \"bands with other legendary creatures.\" (",
		color.Red:   "Red legendary creatures you control have \"bands with other legendary creatures.\" (",
		color.Green: "Green legendary creatures you control have \"bands with other legendary creatures.\" (",
		color.Black: "Black legendary creatures you control have \"bands with other legendary creatures.\" (",
		color.Blue:  "Blue legendary creatures you control have \"bands with other legendary creatures.\" (",
	}[c]
}
