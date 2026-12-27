package authored

import (
	"github.com/natefinch/council4/mtg/cards/cardset"
	"github.com/natefinch/council4/mtg/game"
	"github.com/natefinch/council4/mtg/game/cost"
	"github.com/natefinch/council4/mtg/game/mana"
	"github.com/natefinch/council4/mtg/game/types"
)

const (
	lotusBloomOracleID = "04cf02dc-f053-414e-87d8-1537f25bcbf4"
	lotusBloomText     = "Suspend 3—{0} (Rather than cast this card from your hand, pay {0} and exile it with three time counters on it. At the beginning of your upkeep, remove a time counter. When the last is removed, you may cast it without paying its mana cost.)\n{T}, Sacrifice this artifact: Add three mana of any one color."
	lotusBloomManaText = "{T}, Sacrifice this artifact: Add three mana of any one color."
)

var LotusBloom = cardset.Entry{
	OracleID: lotusBloomOracleID,
	Name:     "Lotus Bloom",
	New:      newLotusBloom,
	Verification: "mtg/rules/lotus_bloom_test.go: " +
		"TestLotusBloomSuspendsThenSacrificesForThreeChosenMana",
}

func newLotusBloom() *game.CardDef {
	manaAbility := game.TapManaChoiceCountAbility(
		lotusBloomManaText, 3, mana.W, mana.U, mana.B, mana.R, mana.G,
	)
	manaAbility.AdditionalCosts = append(manaAbility.AdditionalCosts, cost.Additional{
		Kind:   cost.AdditionalSacrificeSource,
		Text:   "Sacrifice this artifact",
		Amount: 1,
	})

	return &game.CardDef{CardFace: game.CardFace{
		Name:       "Lotus Bloom",
		Types:      []types.Card{types.Artifact},
		OracleText: lotusBloomText,
		ManaAbilities: []game.ManaAbility{
			manaAbility,
		},
		StaticAbilities: []game.StaticAbility{{
			KeywordAbilities: []game.KeywordAbility{
				game.SuspendKeyword{
					Cost:         cost.Mana{cost.O(0)},
					TimeCounters: 3,
				},
			},
		}},
	}}
}
