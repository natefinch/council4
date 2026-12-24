package main

import (
	"encoding/json"
	"os"
	"path/filepath"
	"reflect"
	"slices"
	"testing"

	"github.com/natefinch/council4/internal/carddata"
	"github.com/natefinch/council4/mtg/cards"
)

func TestCandidatesPreferCommanderFamiliesRegardlessOfDecks(t *testing.T) {
	legal := map[string]string{"commander": "legal"}
	card := func(id, name, layout, text string, legalities map[string]string) carddata.ScryfallCard {
		return carddata.ScryfallCard{OracleID: id, Name: name, Layout: layout, TypeLine: "Creature — Ooze", OracleText: text, Legalities: legalities}
	}
	corpus := []carddata.ScryfallCard{
		card("s", "Supported", "normal", "Flying", legal),
		card("a", "Backup One", "normal", "Backup 1", legal),
		card("b", "Backup Two", "normal", "Backup 2", legal),
		card("v", "Vintage Backup", "normal", "Backup 3", map[string]string{"commander": "banned"}),
		card("d", "Deck Singleton", "normal", "Fuse\nWard", legal),
		card("x", "Front // Back", "transform", "Fuse\nWard", legal),
		card("w", "Waiting Backup", "normal", "Backup 4", legal),
		card("k", "Blocked Deck Card", "normal", "Banding", legal),
		card("c", "Claimed Backup", "normal", "Backup 5", legal),
	}
	queue := manifest{Records: []record{
		{OracleID: "s", Name: "Supported", Status: "implemented-verified"},
		{OracleID: "a", Name: "Backup One", Revision: "ra", Status: "unclaimed"},
		{OracleID: "b", Name: "Backup Two", Revision: "rb", Status: "unclaimed"},
		{OracleID: "v", Name: "Vintage Backup", Revision: "rv", Status: "unclaimed"},
		{OracleID: "d", Name: "Deck Singleton", Revision: "rd", Status: "unclaimed"},
		{OracleID: "x", Name: "Front // Back", Revision: "rx", Status: "unclaimed"},
		{OracleID: "w", Name: "Waiting Backup", Revision: "rw", Status: "unclaimed"},
		{OracleID: "k", Name: "Blocked Deck Card", Revision: "rk", Status: "blocked", Blocker: 1446, Reason: "banding"},
		{OracleID: "c", Name: "Claimed Backup", Revision: "rc", Status: "claimed", Owner: "run", Batch: "active"},
	}, Batches: []batch{{ID: "active", Family: "backup", OracleIDs: []string{"c"}, Operations: []string{"backup"}}}}
	view, err := candidates(queue, corpus, "run", map[string]bool{"w": true}, 0, false)
	if err != nil {
		t.Fatal(err)
	}
	slices.Reverse(queue.Records)
	again, err := candidates(queue, corpus, "run", map[string]bool{"w": true}, 0, false)
	if err != nil || !reflect.DeepEqual(view.Candidates, again.Candidates) || !reflect.DeepEqual(view.Secondary, again.Secondary) {
		t.Fatalf("input order affected production: %v, %+v", err, again)
	}
	slices.Reverse(queue.Records)
	if view.Candidates[0].Size != 2 || view.Candidates[0].Members[0].OracleID != "a" {
		t.Fatalf("family includes ineligible cards or ranked by deck frequency: %+v", view.Candidates[0])
	}
	offered := make(map[string]candidate)
	for _, c := range view.Candidates {
		for _, m := range c.Members {
			if _, dup := offered[m.OracleID]; dup {
				t.Fatalf("%s offered twice", m.OracleID)
			}
			offered[m.OracleID] = c
		}
	}
	for id, slot := range map[string]string{"a": "family", "b": "family", "d": "tail", "x": "tail"} {
		if offered[id].Slot != slot {
			t.Errorf("%s slot = %q, want %s (view %+v)", id, offered[id].Slot, slot, view.Candidates)
		}
	}
	// Excluded, claimed, blocked and other-format cards are not primary picks.
	for _, id := range []string{"w", "c", "k", "v", "s"} {
		if _, ok := offered[id]; ok {
			t.Errorf("%s was offered as new work", id)
		}
	}
	if view.Candidates[0].Key != "c1" || view.Candidates[0].Members[0].Key != "m1" {
		t.Errorf("keys = %+v", view.Candidates[0])
	}
	if len(view.Secondary) != 1 || view.Secondary[0].Members[0].OracleID != "v" {
		t.Errorf("secondary = %+v", view.Secondary)
	}
	if len(view.Historical) != 0 {
		t.Fatal("historical probes should be opt-in")
	}
	queue.Records[1].Status, queue.Records[1].Blocker = "blocked", 3000
	queue.Records[2].Status, queue.Records[2].Blocker = "blocked", 3000
	queue.Records[3].Status, queue.Records[3].Blocker = "blocked", 1446
	view, err = candidates(queue, corpus, "run", map[string]bool{"w": true}, 0, true)
	if err != nil {
		t.Fatal(err)
	}
	if len(view.Historical) != 3 || view.Historical[0].Blocker != 3000 || view.Historical[2].OracleID != "k" {
		t.Errorf("historical = %+v", view.Historical)
	}
	if next, _ := json.Marshal(view.Next); !json.Valid(next) || string(next) == "null" {
		t.Errorf("next = %s", next)
	}
}

func TestCandidatesTailOffersTheLeastVerifiedLayoutFirst(t *testing.T) {
	legal := map[string]string{"commander": "legal"}
	corpus := []carddata.ScryfallCard{
		{OracleID: "n", Name: "Normal", Layout: "normal", OracleText: "Fuse\nWard", Legalities: legal},
		{OracleID: "f", Name: "Flip", Layout: "flip", OracleText: "Fuse\nBanding", Legalities: legal},
		{OracleID: "v", Name: "Verified", Layout: "normal", Legalities: legal},
	}
	queue := manifest{Records: []record{
		{OracleID: "v", Name: "Verified", Status: "implemented-verified"},
		{OracleID: "n", Name: "Normal", Revision: "rn", Status: "unclaimed"},
		{OracleID: "f", Name: "Flip", Revision: "rf", Status: "unclaimed"},
	}}
	view, err := candidates(queue, corpus, "run", nil, 0, false)
	if err != nil {
		t.Fatal(err)
	}
	if len(view.Candidates) != 2 || view.Candidates[0].Slot != "tail" || view.Candidates[0].Members[0].OracleID != "f" {
		t.Fatalf("tail = %+v", view.Candidates)
	}
}

func TestCandidatesOfferOtherFormatSingletonWhenNoFamiliesRemain(t *testing.T) {
	corpus := []carddata.ScryfallCard{
		{OracleID: "a", Name: "Other", Layout: "normal", OracleText: "Flying", Legalities: map[string]string{"commander": "banned"}},
		{OracleID: "b", Name: "Excluded", Layout: "normal", OracleText: "Flying"},
	}
	queue := manifest{Records: []record{
		{OracleID: "a", Name: "Other", Revision: "ra", Status: "unclaimed"},
		{OracleID: "b", Name: "Excluded", Status: "excluded"},
	}}
	view, err := candidates(queue, corpus, "run", nil, 0, false)
	if err != nil {
		t.Fatal(err)
	}
	if len(view.Candidates) != 0 || len(view.Secondary) != 1 || len(view.Secondary[0].Members) != 1 ||
		view.Secondary[0].Members[0].OracleID != "a" || view.Secondary[0].Members[0].Key == "" {
		t.Fatalf("want only the eligible keyed singleton, got %+v", view)
	}
}

func TestAdmissionFactsLoadTrackedDecksThroughTheRegistry(t *testing.T) {
	loadable := filepath.Join("..", "council4", "testdata", "perf", "deck1.txt")
	broken := filepath.Join(t.TempDir(), "broken.txt")
	if err := os.WriteFile(broken, []byte("// Commander\n1 Halana and Alena, Partners\n// Deck\n1 Not A Real Card Name\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	queue := manifest{Records: []record{{OracleID: "h", Name: "Halana and Alena, Partners", Status: "registered"}}}
	corpus := []carddata.ScryfallCard{{OracleID: "h", Legalities: map[string]string{"commander": "legal"}}, {OracleID: "v", Legalities: map[string]string{"commander": "banned"}}}
	facts, err := admissionReport(queue, corpus, cards.NewDefaultRegistry(), []string{"h", "v"}, []string{loadable, broken})
	if err != nil {
		t.Fatal(err)
	}
	if !facts.Commander["h"] || facts.Commander["v"] || len(facts.Decks) != 2 {
		t.Fatalf("facts = %+v", facts)
	}
	if !facts.Decks[0].Loadable || !slices.Contains(facts.Decks[0].OracleIDs, "h") {
		t.Errorf("perf deck = %+v", facts.Decks[0])
	}
	if facts.Decks[1].Loadable || !slices.Contains(facts.Decks[1].Problems, "unresolved Not A Real Card Name") {
		t.Errorf("broken deck = %+v", facts.Decks[1])
	}
}
