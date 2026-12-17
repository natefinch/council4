package carddata

import (
	"reflect"
	"slices"
	"testing"
)

func TestCommanderRosterUsesLegalIdentitiesAndLinkedPieces(t *testing.T) {
	card := func(id, name, layout, legality string, parts ...RelatedCard) ScryfallCard {
		return ScryfallCard{ID: id, OracleID: "oracle-" + id, Name: name, Layout: layout, Games: []string{"paper"}, Legalities: map[string]string{"commander": legality}, AllParts: parts}
	}
	meld := RelatedCard{ID: "result", Name: "Combined", Component: "meld_result"}
	corpus := []ScryfallCard{
		card("front", "First", "meld", "legal", meld, RelatedCard{ID: "dungeon"}, RelatedCard{ID: "old-print", Name: "Emblem", TypeLine: "Emblem"}),
		card("result", "Combined", "meld", "legal", meld),
		card("dungeon", "Dungeon", "normal", "not_legal", RelatedCard{ID: "token"}),
		card("token", "First", "token", "not_legal"),
		card("other", "First", "token", "not_legal"),
		card("emblem", "Emblem", "emblem", "not_legal"),
		card("banned", "Banned", "normal", "banned", RelatedCard{ID: "other"}),
		card("other-format", "Other", "normal", "not_legal"),
		card("reverse", "The Monarch", "token", "not_legal", RelatedCard{Name: "First", TypeLine: "Legendary Creature", ID: "older-front"}),
	}
	corpus[0].Games = []string{"mtgo"}
	corpus[0].TypeLine = "Legendary Creature"
	corpus[2].TypeLine = "Dungeon"
	corpus[3].TypeLine = "Token Creature"
	corpus[4].TypeLine = "Token Creature"
	corpus[0].AllParts = append(corpus[0].AllParts, RelatedCard{ID: "older-token", Name: "First", TypeLine: "Token Creature"})
	corpus[5].TypeLine = "Emblem"
	corpus[7].Legalities["legacy"] = "legal"
	corpus[8].TypeLine = "Card"
	got, err := BuildCommander(corpus)
	if err != nil {
		t.Fatal(err)
	}
	want := CommanderRoster{Cards: []Identity{{"oracle-front", "First", ""}}, Pieces: []Identity{
		{"oracle-result", "Combined", "meld_result"}, {"oracle-dungeon", "Dungeon", "dungeon"},
		{"oracle-emblem", "Emblem", "emblem"}, {"oracle-token", "First", "token"},
		{"oracle-reverse", "The Monarch", "marker"},
	}}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("roster: %+v", got)
	}
	corpus[0].ID = "reprinted"
	corpus[0].OracleText = "changed"
	slices.Reverse(corpus)
	if again, err := BuildCommander(corpus); err != nil || !reflect.DeepEqual(again, want) {
		t.Fatalf("printing changed membership: %+v, %v", again, err)
	}
	if _, err := BuildCommander(append(corpus, corpus[0])); err == nil {
		t.Fatal("duplicate identity accepted")
	}
}
