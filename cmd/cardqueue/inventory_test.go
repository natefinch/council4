package main

import (
	"testing"

	"github.com/natefinch/council4/mtg/cards"
	"github.com/natefinch/council4/mtg/cards/cardset"
	"github.com/natefinch/council4/mtg/game"
)

func TestRegistryMatchesWholeCardsOnly(t *testing.T) {
	index, err := indexRegistry([]cards.Support{
		{Name: "Recall", Faces: []string{"Recall"}, Loadable: true},
		{Name: "Front", Faces: []string{"Front", "Back"}, Loadable: true},
		{Name: "Full // Other", Faces: []string{"Full // Other", "Other"}, Loadable: true},
		{Name: "Hare", Faces: []string{"Hare", "Adventure"}, OracleID: "id", Loadable: true, BehaviorVerified: true, Verification: "TestAdventure"},
	})
	if err != nil {
		t.Fatal(err)
	}
	for name, want := range map[string]string{"Recall": "registered", "Scholar // Recall": "unclaimed", "Front // Back": "registered",
		"Full // Other": "registered", "Hare": "unclaimed", "Hare // Adventure": "implemented-verified"} {
		id := name
		if name == "Hare // Adventure" {
			id = "id"
		}
		if got, _, err := index.match(id, name); err != nil || got != want {
			t.Errorf("%s: %q, %v", name, got, err)
		}
	}
	if _, _, err := index.match("id", "Hare // Wrong"); err == nil {
		t.Fatal("accepted different second face")
	}
	if _, err := indexRegistry([]cards.Support{{Name: "invalid"}}); err == nil {
		t.Fatal("unloadable registration counted")
	}
}

func TestVerifyChecksPinnedTextAndDropsFinishedWork(t *testing.T) {
	q, corpus, index := queueFixture(t)
	if err := transition(&q, "claim", "first", "writer", 0, "", index); err != nil {
		t.Fatal(err)
	}
	entries := []cardset.Entry{{Name: "existing", New: func() *game.CardDef { return &game.CardDef{CardFace: game.CardFace{Name: "existing"}} }}}
	for _, name := range []string{"a", "b"} {
		entries = append(entries, cardset.Entry{Name: name, OracleID: name, Verification: "Test" + name, New: func() *game.CardDef {
			return &game.CardDef{CardFace: game.CardFace{Name: name, OracleText: "Draw a card."}}
		}})
	}
	registry, err := cards.NewProgramRegistry(entries)
	if err != nil {
		t.Fatal(err)
	}
	index, err = indexRegistry(registry.Inventory())
	if err != nil {
		t.Fatal(err)
	}
	q, err = expand(workOnly(q), corpus, index)
	if err != nil {
		t.Fatal(err)
	}
	gaps := func() map[string]reviewedRecord {
		return map[string]reviewedRecord{"c": {OracleID: "c", Revision: "printing-c", Name: "c", Blocker: 12, Reason: "missing choice"}}
	}
	corpus[0].OracleText = "Draw a card."
	before := snapshot(t, q)
	if err := verifyBatch(&q, "first", "writer", index, registry, corpus, gaps()); err == nil || snapshot(t, q) != before {
		t.Fatal("mismatched text settled claim")
	}
	corpus[1].OracleText = "Draw a card."
	if err := verifyBatch(&q, "first", "writer", index, registry, corpus, gaps()); err != nil {
		t.Fatal(err)
	}
	saved := workOnly(q)
	if len(saved.Batches) != 1 || saved.Batches[0].ID != "second" || len(saved.Blockers) != 1 || len(saved.Records) != 3 {
		t.Fatalf("saved completed support or lost pending work: %+v", saved)
	}
	if _, err := expand(saved, corpus, index); err != nil {
		t.Fatal(err)
	}
}
