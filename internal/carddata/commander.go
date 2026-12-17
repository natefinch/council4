package carddata

import (
	"cmp"
	"fmt"
	"slices"
	"strings"
)

// CommanderRoster is an input to coverage, never a record of support.
// Printing IDs, rules text and set metadata do not belong in this list.
type CommanderRoster struct {
	Cards  []Identity `json:"cards"`
	Pieces []Identity `json:"pieces"`
}

type Identity struct {
	OracleID string `json:"oracle_id"`
	Name     string `json:"name"`
	Kind     string `json:"kind,omitempty"`
}

// PieceKind distinguishes non-deck objects even when the legality for a
// meld result is inherited from its parts or a token uses the flip layout.
func PieceKind(card ScryfallCard) string {
	switch {
	case card.Layout == "meld":
		for _, part := range card.AllParts {
			if part.Component == "meld_result" && (part.ID == card.ID && card.ID != "" || part.Name == card.Name) {
				return "meld_result"
			}
		}
	case card.Layout == "emblem" || strings.HasPrefix(card.TypeLine, "Emblem"):
		return "emblem"
	case card.Layout == "dungeon" || strings.HasPrefix(card.TypeLine, "Dungeon"):
		return "dungeon"
	case strings.HasPrefix(card.TypeLine, "Card") && card.Layout != "front_card":
		return "marker"
	case card.Layout == "token" || card.Layout == "double_faced_token" || strings.HasPrefix(card.TypeLine, "Token"):
		return "token"
	}
	return ""
}

// Commander uses paper-format legality rather than the platforms of the
// representative printing, which may be MTGO-only even for a paper card.
func Commander(card ScryfallCard) bool {
	if card.Legalities["commander"] != "legal" || DisownedCard(card) || PieceKind(card) != "" {
		return false
	}
	_, excluded := (CorpusPolicy{}).Exclusion(card)
	return !excluded
}

// BuildCommander follows both directions of all_parts. An Oracle dump has
// one printing per identity, but links can point at other printings. Only
// fall back to an unambiguous name/type pair; never conflate token variants.
func BuildCommander(corpus []ScryfallCard) (CommanderRoster, error) {
	var roster CommanderRoster
	type key struct{ name, typ string }
	printings := make(map[string]int)
	identities := make(map[string]bool)
	names := make(map[key]int)
	kinds := make(map[int]string)
	var work []int
	for i, card := range corpus {
		if DisownedCard(card) {
			continue
		}
		if card.OracleID == "" || card.ID == "" || card.Name == "" || identities[card.OracleID] {
			return roster, fmt.Errorf("missing or duplicate identity for %q (%s)", card.Name, card.OracleID)
		}
		identities[card.OracleID] = true
		if _, exists := printings[card.ID]; exists {
			return roster, fmt.Errorf("duplicate printing %s", card.ID)
		}
		printings[card.ID] = i
		k := key{card.Name, card.TypeLine}
		if _, exists := names[k]; exists {
			names[k] = -1
		} else {
			names[k] = i
		}
		if Commander(card) {
			roster.Cards = append(roster.Cards, Identity{OracleID: card.OracleID, Name: card.Name})
			work = append(work, i)
		} else if kind := PieceKind(card); kind != "" && slices.Contains(card.Games, "paper") {
			kinds[i] = kind
		}
	}
	edges := make(map[int][]int)
	for i, card := range corpus {
		if DisownedCard(card) {
			continue
		}
		for _, part := range card.AllParts {
			j, ok := printings[part.ID]
			if !ok {
				j, ok = names[key{part.Name, part.TypeLine}]
			}
			if !ok || j < 0 || i == j {
				continue
			}
			if kinds[j] != "" {
				edges[i] = append(edges[i], j)
			}
			if kinds[i] != "" {
				edges[j] = append(edges[j], i)
			}
		}
	}
	// A dungeon or another auxiliary object can itself create a token.
	for len(work) > 0 {
		i := work[0]
		work = work[1:]
		for _, j := range edges[i] {
			if kind := kinds[j]; kind != "" {
				delete(kinds, j)
				card := corpus[j]
				roster.Pieces = append(roster.Pieces, Identity{OracleID: card.OracleID, Name: card.Name, Kind: kind})
				work = append(work, j)
			}
		}
	}
	order := func(a, b Identity) int {
		return cmp.Or(strings.Compare(a.Name, b.Name), strings.Compare(a.OracleID, b.OracleID))
	}
	slices.SortFunc(roster.Cards, order)
	slices.SortFunc(roster.Pieces, order)
	return roster, nil
}
