package main

import (
	"errors"
	"fmt"
	"slices"
	"strings"

	"github.com/natefinch/council4/internal/carddata"
)

// Only scheduling decisions survive a queue write. Identity metadata and
// support are rebuilt on every invocation. Group shared reasons once.
type workState struct {
	CorpusSHA256   string         `json:"corpus_sha256"`
	Batches        []batch        `json:"batches"`
	RetiredBatches []batch        `json:"retired_batches,omitempty"`
	Records        []record       `json:"records"`
	Blockers       []blockerGroup `json:"blockers"`
}

type blockerGroup struct {
	Issue     int      `json:"issue"`
	Reason    string   `json:"reason"`
	OracleIDs []string `json:"oracle_ids"`
}

func workOnly(q manifest) workState {
	out := workState{CorpusSHA256: q.CorpusSHA256, Batches: []batch{}, Records: []record{}, Blockers: []blockerGroup{}, RetiredBatches: q.RetiredBatches}
	active := make(map[string]bool)
	type key struct {
		issue  int
		reason string
	}
	groups := make(map[key]int)
	for _, r := range q.Records {
		if r.Status == "implemented-verified" || r.Status == "registered" {
			continue
		}
		if r.Batch != "" {
			active[r.Batch] = true
		}
		if r.Status == "blocked" && r.Batch == "" && len(r.Reassessments) == 0 {
			k := key{r.Blocker, r.Reason}
			i, ok := groups[k]
			if !ok {
				i = len(out.Blockers)
				groups[k] = i
				out.Blockers = append(out.Blockers, blockerGroup{Issue: k.issue, Reason: k.reason})
			}
			g := &out.Blockers[i]
			g.OracleIDs = append(g.OracleIDs, r.OracleID)
		} else if r.Batch != "" || len(r.Reassessments) > 0 {
			out.Records = append(out.Records, r)
		}
	}
	for _, b := range q.Batches {
		if active[b.ID] {
			out.Batches = append(out.Batches, b)
		}
	}
	return out
}

func expand(saved workState, corpus []carddata.ScryfallCard, index registrations) (manifest, error) {
	q := manifest{CorpusSHA256: saved.CorpusSHA256, Batches: saved.Batches, RetiredBatches: saved.RetiredBatches}
	pending := make(map[string]record)
	for _, r := range saved.Records {
		if _, dup := pending[r.OracleID]; dup || r.Evidence != "" || r.OracleID == "" || r.Revision == "" ||
			(r.Batch == "" && len(r.Reassessments) == 0) || !slices.Contains([]string{"claimed", "unclaimed", "blocked"}, r.Status) {
			return q, fmt.Errorf("invalid saved work for %q", r.OracleID)
		}
		pending[r.OracleID] = r
	}
	for _, b := range saved.Blockers {
		if b.Issue <= 0 || strings.TrimSpace(b.Reason) == "" || len(b.OracleIDs) == 0 {
			return q, fmt.Errorf("invalid blocker %d", b.Issue)
		}
		for _, id := range b.OracleIDs {
			if _, dup := pending[id]; dup {
				return q, fmt.Errorf("duplicate blocker for %s", id)
			}
			pending[id] = record{OracleID: id, Status: "blocked", Blocker: b.Issue, Reason: b.Reason}
		}
	}
	for _, c := range corpus {
		if carddata.DisownedCard(c) {
			continue
		}
		saved, ok := pending[c.OracleID]
		delete(pending, c.OracleID)
		if ok && saved.Revision != "" && (saved.Revision != c.ID || saved.Name != c.Name) {
			return q, fmt.Errorf("stale work for %s", c.OracleID)
		}
		r := record{OracleID: c.OracleID, Revision: c.ID, Name: c.Name}
		if excluded(c) {
			r.Status = "excluded"
		} else {
			var err error
			r.Status, r.Evidence, err = index.match(c.OracleID, c.Name)
			if err != nil {
				return q, err
			}
		}
		// A claim stays open even when a draft has just been registered.
		// Only the owning coordinator can settle it against the live code.
		if ok && (saved.Batch != "" || r.Status == "unclaimed" || r.Status == "excluded") {
			if saved.Revision == "" {
				saved.Revision, saved.Name = c.ID, c.Name
			}
			r = saved
		}
		q.Records = append(q.Records, r)
	}
	if len(pending) != 0 {
		return q, fmt.Errorf("%d work identities absent from the pinned corpus", len(pending))
	}
	slices.SortFunc(q.Records, compareRecords)
	return q, validate(q, corpus, index)
}

func excluded(c carddata.ScryfallCard) bool {
	_, skip := (carddata.CorpusPolicy{}).Exclusion(c)
	return skip || carddata.PieceKind(c) != ""
}

func validate(queue manifest, corpus []carddata.ScryfallCard, index registrations) error {
	byID := make(map[string]carddata.ScryfallCard, len(corpus))
	for _, c := range corpus {
		if carddata.DisownedCard(c) {
			continue
		}
		if _, dup := byID[c.OracleID]; dup || c.OracleID == "" || c.ID == "" || c.Name == "" {
			return fmt.Errorf("ambiguous corpus identity %q", c.OracleID)
		}
		byID[c.OracleID] = c
	}
	for id := range index.exact {
		if _, ok := byID[id]; !ok {
			return fmt.Errorf("authored identity %s absent from pinned corpus", id)
		}
	}
	batches := make(map[string]batch)
	members := make(map[string]string)
	for i, b := range append(slices.Clone(queue.Batches), queue.RetiredBatches...) {
		if _, dup := batches[b.ID]; dup {
			return fmt.Errorf("duplicate batch %s", b.ID)
		}
		if err := checkBatch(b, 1); err != nil {
			return err
		}
		batches[b.ID] = b
		for _, id := range b.OracleIDs {
			if _, ok := byID[id]; !ok {
				return fmt.Errorf("unknown batch member %s", id)
			}
			if i >= len(queue.Batches) {
				continue
			}
			if members[id] != "" {
				return fmt.Errorf("duplicate batch member %s", id)
			}
			members[id] = b.ID
		}
	}
	active, owner := "", ""
	for _, r := range queue.Records {
		c, ok := byID[r.OracleID]
		if !ok || r.Name != c.Name || r.Revision != c.ID {
			return fmt.Errorf("duplicate/stale/missing record %s", r.OracleID)
		}
		delete(byID, r.OracleID)
		if r.Batch != members[r.OracleID] || r.Batch != "" && r.Family != batches[r.Batch].Family {
			return fmt.Errorf("dangling batch membership %s", r.OracleID)
		}
		if r.Status != "claimed" && r.Owner != "" {
			return fmt.Errorf("dangling owner %s", r.OracleID)
		}
		for _, proof := range r.Reassessments {
			if !validPrerequisiteEvidence(proof.prerequisiteEvidence) || proof.Reason == "" {
				return fmt.Errorf("invalid reassessment %s", r.OracleID)
			}
		}
		if excluded(c) {
			if r.Batch != "" || r.Status != "excluded" && r.Status != "blocked" {
				return fmt.Errorf("not a deck card: %s", c.Name)
			}
			continue
		}
		status, evidence, err := index.match(c.OracleID, c.Name)
		if err != nil {
			return err
		}
		switch r.Status {
		case "claimed":
			if r.Batch == "" || strings.TrimSpace(r.Owner) == "" {
				return fmt.Errorf("untracked claim %s", r.OracleID)
			}
			if active != "" && (active != r.Batch || owner != r.Owner) {
				return errors.New("multiple active batches/writers")
			}
			active, owner = r.Batch, r.Owner
		case "blocked":
			if r.Blocker <= 0 || strings.TrimSpace(r.Reason) == "" || status != "unclaimed" {
				return fmt.Errorf("invalid blocker %s", r.OracleID)
			}
		default:
			if r.Status != status || r.Evidence != evidence {
				return fmt.Errorf("record for %s disagrees with registry", r.OracleID)
			}
		}
	}
	if len(byID) != 0 {
		return fmt.Errorf("%d missing identities", len(byID))
	}
	for _, r := range queue.Records {
		if active != "" && r.Batch == active && r.Status != "claimed" {
			return errors.New("partially claimed batch")
		}
	}
	return nil
}
