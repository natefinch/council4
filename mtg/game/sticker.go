package game

import (
	"fmt"
	"math/rand/v2"
	"slices"
	"strings"

	"github.com/natefinch/council4/mtg/game/id"
)

type StickerKind uint8

const (
	StickerName StickerKind = iota + 1
	StickerArt
	StickerAbility
	StickerPowerToughness
)

// StickerID identifies a slot on a sheet, not the text printed on it (CR 123.3a).
// Each player has their own copy even if they selected the same sheet.
type StickerID struct {
	Sheet string
	Slot  int
}

// StickerInfo is the public, read-only description of one sticker.
type StickerInfo struct {
	ID         StickerID
	Kind       StickerKind
	Text       string
	TicketCost int
	Power      int
	Toughness  int
}

// Sticker is one printed sticker. Abilities contains the immutable rules
// bodies of an ability sticker, in printed order.
type Sticker struct {
	Kind       StickerKind
	Text       string
	TicketCost int
	Power      int
	Toughness  int
	Abilities  []Ability
}

// StickerSheet is one numbered Unfinity insert, in printed slot order.
type StickerSheet struct {
	ID       string
	Stickers []Sticker
}

// StickerSetup supplies a player's inventory before play. In Constructed,
// three of at least ten unique sheets are selected using the setup RNG. For
// Limited, supply the up-to-three sheets already chosen from opened product.
// A zero setup opts out. The caller supplies the printed sheet data.
type StickerSetup struct {
	Sheets  []StickerSheet
	Limited bool
}

func (setup StickerSetup) selectSheets(rng *rand.Rand) []StickerSheet {
	if len(setup.Sheets) == 0 {
		return nil
	}
	if setup.Limited && len(setup.Sheets) > 3 || !setup.Limited && len(setup.Sheets) < 10 {
		panic("sticker setup requires at most three Limited sheets or at least ten Constructed sheets")
	}
	seen := make(map[string]bool, len(setup.Sheets))
	sheets := slices.Clone(setup.Sheets)
	for i := range sheets {
		sheet := &sheets[i]
		if sheet.ID == "" || seen[sheet.ID] || len(sheet.Stickers) == 0 {
			panic("sticker setup requires uniquely identified nonempty sheets")
		}
		seen[sheet.ID] = true
		sheet.Stickers = slices.Clone(sheet.Stickers)
		for j := range sheet.Stickers {
			sticker := &sheet.Stickers[j]
			if sticker.Kind < StickerName || sticker.Kind > StickerPowerToughness || sticker.TicketCost < 0 ||
				(sticker.Kind == StickerAbility) != (len(sticker.Abilities) != 0) ||
				sticker.Kind == StickerName && strings.TrimSpace(sticker.Text) == "" {
				panic(fmt.Sprintf("invalid sticker on sheet %s", sheet.ID))
			}
			for _, ability := range sticker.Abilities {
				if ability == nil {
					panic(fmt.Sprintf("missing sticker ability on sheet %s", sheet.ID))
				}
			}
			sticker.Abilities = slices.Clone(sticker.Abilities)
		}
	}
	if !setup.Limited {
		rng.Shuffle(len(sheets), func(i, j int) { sheets[i], sheets[j] = sheets[j], sheets[i] })
		sheets = sheets[:3:3]
	}
	return sheets
}

func (s Sticker) Info(id StickerID) StickerInfo {
	return StickerInfo{ID: id, Kind: s.Kind, Text: s.Text, TicketCost: s.TicketCost, Power: s.Power, Toughness: s.Toughness}
}

// PlacedSticker travels with the object across public zones, never in a copy
// of that object (CR 123.1, 123.5). WordPosition counts preceding name words.
type PlacedSticker struct {
	ID           StickerID
	Sticker      Sticker
	WordPosition int
	PlacementID  id.ID // Stable ability provenance even when the timestamp changes.
	Timestamp    Timestamp
}
