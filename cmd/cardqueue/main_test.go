package main

import (
	"encoding/json"
	"slices"
	"testing"

	"github.com/natefinch/council4/internal/carddata"
	"github.com/natefinch/council4/mtg/cards"
)

func queueFixture(t *testing.T) (manifest, []carddata.ScryfallCard, registrations) {
	t.Helper()
	q := manifest{Batches: []batch{
		{ID: "first", Family: "destruction", OracleIDs: []string{"a", "b", "c"}, Prerequisites: []int{3273}, Operations: []string{"Context.Destroy"}},
		{ID: "second", Family: "search", OracleIDs: []string{"d", "e", "f"}, Prerequisites: []int{3274}, Operations: []string{"Context.Search"}},
	}}
	for i := range q.Batches {
		q.Batches[i].PrerequisiteEvidence = []prerequisiteEvidence{{
			Issue: q.Batches[i].Prerequisites[0], RuntimeRevision: "reviewed-runtime",
			Evidence: "complete Engine path and executed behavioral scenario",
		}}
	}
	var corpus []carddata.ScryfallCard
	inventory, err := indexRegistry([]cards.Support{{Name: "existing", Loadable: true}})
	if err != nil {
		t.Fatal(err)
	}
	for _, oracleID := range []string{"a", "b", "c", "d", "e", "f", "existing"} {
		card := carddata.ScryfallCard{
			ID: "printing-" + oracleID, OracleID: oracleID, Name: oracleID,
			Layout: "normal", Games: []string{"paper"}, Legalities: map[string]string{"legacy": "legal"},
		}
		corpus = append(corpus, card)
		for _, b := range q.Batches {
			if slices.Contains(b.OracleIDs, oracleID) {
				q.Records = append(q.Records, record{OracleID: oracleID, Name: oracleID, Revision: card.ID, Family: b.Family, Batch: b.ID, Status: "unclaimed"})
			}
		}
	}
	corpus = append(corpus, carddata.ScryfallCard{ID: "printing-excluded", OracleID: "excluded", Name: "excluded", Layout: "normal", Digital: true})
	q, err = expand(workOnly(q), corpus, inventory)
	if err != nil {
		t.Fatal(err)
	}
	return q, corpus, inventory
}

func TestFollowupCanClaimOneWaitingCardBeforeOtherReadyWork(t *testing.T) {
	q, _, inv := queueFixture(t)
	q.Batches[1].OracleIDs = []string{"d"}
	for i := range q.Records {
		if q.Records[i].OracleID == "e" || q.Records[i].OracleID == "f" {
			q.Records[i].Batch = ""
		}
	}
	if err := transition(&q, "claim-followup", "second", "writer", 0, "", inv); err != nil {
		t.Fatal(err)
	}
	if next, err := nextBatch(q, "writer"); err != nil || next.ID != "second" {
		t.Fatalf("follow-up claim not resumed: %v, %v", next, err)
	}
	if err := transition(&q, "claim-followup", "first", "writer", 0, "", inv); err == nil {
		t.Fatal("follow-up displaced an active claim")
	}
	if err := transition(&q, "release", "second", "writer", 0, "", inv); err != nil {
		t.Fatal(err)
	}
	q.Batches[1].PrerequisiteEvidence = nil
	if err := transition(&q, "claim-followup", "second", "writer", 0, "", inv); err == nil {
		t.Fatal("follow-up bypassed missing prerequisite evidence")
	}
}

func TestQueueAccountingAndClaims(t *testing.T) {
	q, corpus, inventory := queueFixture(t)
	if err := validate(q, corpus, inventory); err != nil {
		t.Fatal(err)
	}
	if len(q.Records) != 8 || !slices.ContainsFunc(q.Records, func(r record) bool { return r.Name == "existing" && r.Status == "registered" && r.Evidence == "" }) {
		t.Fatal("remaining/excluded/legacy accounting lost a record or invented exact support")
	}
	if err := transition(&q, "claim", "first", "writer", 0, "", inventory); err != nil {
		t.Fatal(err)
	}
	if err := validate(q, corpus, inventory); err != nil {
		t.Fatal(err)
	}
	if _, err := nextBatch(q, "other-writer"); err == nil {
		t.Fatal("another writer took over an active claim")
	}
	if next, err := nextBatch(q, "writer"); err != nil || next.ID != "first" {
		t.Fatal("saved claim was not resumed")
	}
	if err := transition(&q, "claim", "second", "writer", 0, "", inventory); err == nil {
		t.Fatal("same writer opened a concurrent batch")
	}
	for _, oracleID := range q.Batches[0].OracleIDs {
		inventory.exact[oracleID] = cards.Support{
			Name: oracleID,
			Key:  oracleID + "/front", OracleID: oracleID, Loadable: true, BehaviorVerified: true, Verification: "actual named scenario",
		}
	}
	if err := transition(&q, "verify", "first", "writer", 0, "", inventory); err != nil {
		t.Fatal(err)
	}
	if err := validate(q, corpus, inventory); err != nil {
		t.Fatal(err)
	}
	if next, err := nextBatch(q, ""); err != nil || next.ID != "second" {
		t.Fatal("completed batch did not advance saved queue")
	}
	if err := transition(&q, "claim", "second", "writer", 0, "", inventory); err != nil {
		t.Fatal(err)
	}
	if err := transition(&q, "verify", "second", "writer", 0, "", inventory); err == nil {
		t.Fatal("claimed drafts counted as verified production")
	}
	if err := transition(&q, "block", "second", "writer", 170, "observed missing payment", inventory); err != nil {
		t.Fatal(err)
	}
	if err := validate(q, corpus, inventory); err != nil {
		t.Fatal(err)
	}
	if next, err := nextBatch(q, ""); err != nil || next != nil {
		t.Fatal("blocked queue did not stop")
	}
}

func TestQueueRejectsUnaccountedWork(t *testing.T) {
	for _, scenario := range []string{"duplicate", "missing", "revision", "status", "owner", "batch", "baseline", "policy", "dangling batch", "partial claim"} {
		t.Run(scenario, func(t *testing.T) {
			q, corpus, inventory := queueFixture(t)
			first := slices.IndexFunc(q.Records, func(r record) bool { return r.Batch == "first" })
			switch scenario {
			case "duplicate":
				q.Records = append(q.Records, q.Records[0])
			case "missing":
				q.Records = q.Records[1:]
			case "revision":
				q.Records[0].Revision = "stale"
			case "status":
				q.Records[0].Status = "generated"
			case "owner":
				q.Records[0].Owner = "dangling"
			case "batch":
				q.Records[0].Batch = "unknown"
			case "baseline":
				delete(inventory.legacy, "existing")
			case "policy":
				excluded := slices.IndexFunc(q.Records, func(r record) bool { return r.Status == "excluded" })
				q.Records[excluded].Status = "unclaimed"
			case "dangling batch":
				q.Batches[0].OracleIDs[0] = "missing"
			case "partial claim":
				q.Records[first].Status, q.Records[first].Owner = "claimed", "writer"
			default:
				t.Fatal("unknown rejection scenario")
			}
			if err := validate(q, corpus, inventory); err == nil {
				t.Fatal("invalid manifest accepted")
			}
		})
	}
}

func TestQueueRebuildsSupportWithoutSavingAdmissions(t *testing.T) {
	_, corpus, inventory := queueFixture(t)
	saved := workState{Blockers: []blockerGroup{{Issue: 12, Reason: "missing", OracleIDs: []string{"b", "c"}}}}
	inventory.exact["a"] = cards.Support{OracleID: "a", Name: "a", Loadable: true, BehaviorVerified: true, Verification: "TestA"}
	q, err := expand(saved, corpus, inventory)
	if err != nil {
		t.Fatal(err)
	}
	if q.Records[0].Status != "implemented-verified" || q.Records[0].Evidence != "TestA" {
		t.Fatal(q.Records[0])
	}
	data, err := json.Marshal(workOnly(q))
	if err != nil {
		t.Fatal(err)
	}
	var decoded workState
	if err := json.Unmarshal(data, &decoded); err != nil {
		t.Fatal(err)
	}
	if len(decoded.Records) != 0 || len(decoded.Blockers) != 1 || !slices.Equal(decoded.Blockers[0].OracleIDs, []string{"b", "c"}) {
		t.Fatal(string(data))
	}
	delete(inventory.exact, "a")
	q, err = expand(decoded, corpus, inventory)
	if err != nil || q.Records[0].Status != "unclaimed" {
		t.Fatalf("removed definition not returned to work: %v %v", q, err)
	}
}

func TestSettledBlockedMembersLeaveTheBatchAndCanBeReassessed(t *testing.T) {
	q, corpus, inventory := queueFixture(t)
	if err := transition(&q, "claim", "first", "writer", 0, "", inventory); err != nil {
		t.Fatal(err)
	}
	for _, oracleID := range []string{"a", "b"} {
		inventory.exact[oracleID] = cards.Support{
			Name: oracleID,
			Key:  oracleID + "/front", OracleID: oracleID, Loadable: true, BehaviorVerified: true, Verification: "actual named scenario",
		}
	}
	c := q.Records[slices.IndexFunc(q.Records, func(r record) bool { return r.OracleID == "c" })]
	blocked := map[string]reviewedRecord{"c": {OracleID: "c", Revision: c.Revision, Name: c.Name, Blocker: 3762, Reason: "observed missing damage target"}}
	if err := settle(&q, "verify", "first", "writer", 0, "", inventory, blocked); err != nil {
		t.Fatal(err)
	}
	if err := validate(q, corpus, inventory); err != nil {
		t.Fatal(err)
	}
	pending := pendingPrerequisites(q)
	if !slices.ContainsFunc(pending, func(p pendingPrerequisite) bool { return p.Batch == "" && slices.Equal(p.OracleIDs, []string{"c"}) }) {
		t.Fatalf("blocked member is not an unbatched pending prerequisite: %+v", pending)
	}
	evidence := &prerequisiteEvidence{Issue: 3762, RuntimeRevision: "landed", Evidence: "acceptance scenario passed"}
	if err := reassessRecords(&q, []reviewedRecord{{OracleID: "c", Revision: c.Revision, Name: c.Name, Reassessment: evidence}}); err != nil {
		t.Fatal(err)
	}
	if err := validate(q, corpus, inventory); err != nil {
		t.Fatal(err)
	}
}
