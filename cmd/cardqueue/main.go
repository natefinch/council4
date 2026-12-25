// Command cardqueue maintains the bounded authored-card work queue, not card code.
package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"regexp"
	"slices"
	"strconv"
	"strings"

	"github.com/natefinch/council4/internal/carddata"
	"github.com/natefinch/council4/internal/preservation"
	"github.com/natefinch/council4/mtg/cards"
)

type record struct {
	OracleID      string                `json:"oracle_id"`
	Revision      string                `json:"revision"`
	Name          string                `json:"name"`
	Status        string                `json:"status,omitempty"`
	Family        string                `json:"family,omitempty"`
	Batch         string                `json:"batch,omitempty"`
	Owner         string                `json:"owner,omitempty"`
	Blocker       int                   `json:"blocker,omitempty"`
	Reason        string                `json:"reason,omitempty"`
	Evidence      string                `json:"evidence,omitempty"`
	Reassessments []blockerReassessment `json:"reassessments,omitempty"`
}

type batch struct {
	ID                   string                 `json:"id"`
	Family               string                 `json:"family"`
	OracleIDs            []string               `json:"oracle_ids"`
	Prerequisites        []int                  `json:"prerequisites"`
	Operations           []string               `json:"operations"`
	Review               string                 `json:"review,omitempty"`
	PrerequisiteEvidence []prerequisiteEvidence `json:"prerequisite_evidence,omitempty"`
}

type manifest struct {
	CorpusSHA256   string   `json:"corpus_sha256"`
	Batches        []batch  `json:"batches"`
	RetiredBatches []batch  `json:"retired_batches,omitempty"`
	Records        []record `json:"records"`
}

func main() {
	operation := flag.String("operation", "coverage", "coverage, view, check, next, families, candidates, admission-facts, settle, add-reviewed-batch, record-prerequisites, retire-batch, reassess, record-blockers, release-blockers, claim, claim-followup, verify, release, block, format")
	list := flag.String("list", "", "coverage: supported or outstanding Commander cards instead of counts")
	path := flag.String("manifest", "testdata/card-authoring/production.json", "saved queue")
	plan := flag.String("plan", ".cardwork/production-plan.json", "reviewed continuation/evidence input")
	corpus := flag.String("corpus", ".cardwork/corpus/oracle-cards.json", "pinned Oracle corpus")
	batchID := flag.String("batch", "", "explicit batch for mutation")
	owner := flag.String("owner", "", "sole writer session identity")
	blocker := flag.Int("blocker", 0, "precise open capability issue for block")
	reason := flag.String("reason", "", "observed missing behavior for block")
	issues := flag.String("issues", "", "release-blockers: comma-separated finished or disproved issues")
	exclude := flag.String("exclude", "", "candidates: comma-separated Oracle IDs already waiting elsewhere")
	deferText := flag.String("defer", "", "candidates: regexp of Oracle text to hold back until no other work is left")
	limit := flag.Int("limit", defaultCandidates, "candidates: ranked candidates to return")
	probes := flag.Bool("include-blocked", false, "candidates: include unbatched Commander blockers by affected identity count")
	oracleIDs := flag.String("oracle-ids", "", "admission-facts or view: comma-separated Oracle IDs to check")
	preview := flag.Bool("preview", false, "verify or settle without writing the queue")
	var decks []string
	flag.Func("deck", "admission-facts: optional decklist path (repeatable)", func(path string) error {
		decks = append(decks, path)
		return nil
	})
	flag.Parse()
	options := runOptions{exclude: *exclude, deferText: *deferText, limit: *limit, oracleIDs: *oracleIDs, probes: *probes, decks: decks, preview: *preview, issues: *issues}
	if err := run(*operation, *path, *plan, *corpus, *list, *batchID, *owner, *blocker, *reason, options); err != nil {
		_, _ = fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

type runOptions struct {
	preview   bool
	probes    bool
	exclude   string
	deferText string
	limit     int
	oracleIDs string
	issues    string
	decks     []string
}

func run(operation, path, planPath, corpusPath, list, batchID, owner string, blocker int, reason string, options runOptions) error {
	if options.preview && operation != "verify" && operation != "settle" {
		return errors.New("-preview requires verify or settle")
	}
	registry := cards.NewDefaultRegistry()
	inventory, err := indexRegistry(registry.Inventory())
	if err != nil {
		return err
	}
	if operation == "coverage" {
		return coverage(inventory, list)
	}
	if list != "" {
		return errors.New("-list requires -operation coverage")
	}
	corpusData, err := os.ReadFile(corpusPath)
	if err != nil {
		return err
	}
	var corpus []carddata.ScryfallCard
	if err := json.Unmarshal(corpusData, &corpus); err != nil {
		return err
	}
	hash := fmt.Sprintf("%x", sha256.Sum256(corpusData))
	pin, err := preservation.Read[preservation.Pin]("testdata/card-preservation/corpus.json")
	if err != nil {
		return err
	}
	if hash != pin.JSONSHA256 {
		return errors.New("Oracle input does not match corpus.json")
	}
	data, err := os.ReadFile(path)
	if err != nil {
		return err
	}
	originalData := data
	var saved workState
	decoder := json.NewDecoder(bytes.NewReader(data))
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(&saved); err != nil {
		return err
	}
	if _, err := decoder.Token(); !errors.Is(err, io.EOF) {
		return errors.New("unexpected data after saved work")
	}
	if saved.CorpusSHA256 != hash {
		return errors.New("corpus revision changed: reconcile explicitly, never reset claims")
	}
	queue, err := expand(saved, corpus, inventory)
	if err != nil {
		return err
	}
	switch operation {
	case "view":
		if options.oracleIDs != "" {
			members := make(map[string]record)
			for _, id := range strings.Split(options.oracleIDs, ",") {
				members[id] = record{}
			}
			for _, r := range queue.Records {
				if _, ok := members[r.OracleID]; ok && r.Status == "implemented-verified" {
					members[r.OracleID] = r
				}
			}
			if err := verifyDefinitions(members, registry, corpus); err != nil {
				return err
			}
		}
		return json.NewEncoder(os.Stdout).Encode(queue)
	case "check":
		expected, err := carddata.BuildCommander(corpus)
		if err != nil {
			return err
		}
		roster, err := preservation.Read[carddata.CommanderRoster]("testdata/commander.json")
		if err != nil {
			return err
		}
		if !slices.Equal(expected.Cards, roster.Cards) || !slices.Equal(expected.Pieces, roster.Pieces) {
			return errors.New("Commander roster does not match the pin; review set and legality changes before refreshing")
		}
		return printCounts(queue)
	case "families":
		return json.NewEncoder(os.Stdout).Encode(cardFamilies(queue, corpus))
	case "candidates":
		excluded := make(map[string]bool)
		for id := range strings.SplitSeq(options.exclude, ",") {
			if id = strings.TrimSpace(id); id != "" {
				excluded[id] = true
			}
		}
		var deferText *regexp.Regexp
		if options.deferText != "" {
			if deferText, err = regexp.Compile(options.deferText); err != nil {
				return fmt.Errorf("-defer: %w", err)
			}
		}
		view, err := candidates(queue, corpus, owner, excluded, options.limit, options.probes, deferText)
		if err != nil {
			return err
		}
		return json.NewEncoder(os.Stdout).Encode(view)
	case "admission-facts":
		var ids []string
		for id := range strings.SplitSeq(options.oracleIDs, ",") {
			if id = strings.TrimSpace(id); id != "" {
				ids = append(ids, id)
			}
		}
		facts, err := admissionReport(queue, corpus, registry, ids, options.decks)
		if err != nil {
			return err
		}
		return json.NewEncoder(os.Stdout).Encode(facts)
	case "next":
		return printNext(queue, owner)
	case "format":
		slices.SortFunc(queue.Records, compareRecords)
	case "add-reviewed-batch", "record-prerequisites", "retire-batch", "reassess", "record-blockers":
		plan, err := loadReviewedPlan(planPath)
		if err != nil {
			return err
		}
		if operation == "add-reviewed-batch" {
			if err := rejectPieceBatch(plan, corpus); err != nil {
				return err
			}
		}
		if err := continueQueue(&queue, operation, batchID, owner, plan); err != nil {
			return err
		}
	case "release-blockers":
		var issues []int
		for issue := range strings.SplitSeq(options.issues, ",") {
			number, err := strconv.Atoi(strings.TrimSpace(issue))
			if err != nil || number <= 0 {
				return fmt.Errorf("release-blockers needs -issues with issue numbers, got %q", issue)
			}
			issues = append(issues, number)
		}
		if releaseTriageBlockers(&queue, issues, corpus) == 0 {
			return nil
		}
	case "verify":
		if err := verifyBatch(&queue, batchID, owner, inventory, registry, corpus, nil); err != nil {
			return err
		}
	case "settle":
		plan, err := loadReviewedPlan(planPath)
		if err != nil {
			return err
		}
		if plan.CorpusSHA256 != queue.CorpusSHA256 || len(plan.Batches) != 0 || len(plan.Records) == 0 {
			return errors.New("settle needs the saved corpus hash and the batch members that stay blocked")
		}
		blocked := make(map[string]reviewedRecord)
		for _, r := range plan.Records {
			if _, dup := blocked[r.OracleID]; dup || r.Reassessment != nil {
				return fmt.Errorf("invalid settle record %s", r.OracleID)
			}
			blocked[r.OracleID] = r
		}
		if err := verifyBatch(&queue, batchID, owner, inventory, registry, corpus, blocked); err != nil {
			return err
		}
	case "claim", "claim-followup", "release", "block":
		if err := transition(&queue, operation, batchID, owner, blocker, reason, inventory); err != nil {
			return err
		}
	default:
		return fmt.Errorf("unknown operation %q", operation)
	}
	if err := validate(queue, corpus, inventory); err != nil {
		return err
	}
	if options.preview {
		return json.NewEncoder(os.Stdout).Encode(queue)
	}
	data, err = json.MarshalIndent(workOnly(queue), "", " ")
	if err != nil {
		return err
	}
	if err := saveManifest(path, append(data, '\n'), originalData); err != nil {
		return err
	}
	if operation == "verify" || operation == "settle" {
		return json.NewEncoder(os.Stdout).Encode(queue)
	}
	// A claim prints the claimed state so the coordinator need not load the
	// queue again to verify it.
	if operation == "claim" || operation == "claim-followup" {
		return printNext(queue, owner)
	}
	return nil
}

func printNext(queue manifest, owner string) error {
	next, err := nextView(queue, owner)
	if err != nil {
		return err
	}
	return json.NewEncoder(os.Stdout).Encode(next)
}

func nextView(queue manifest, owner string) (any, error) {
	next, err := nextBatch(queue, owner)
	if err != nil {
		return nil, err
	}
	if next == nil {
		return struct {
			Batch      *batch                `json:"batch"`
			Pending    []pendingPrerequisite `json:"pending_prerequisites,omitempty"`
			Candidates []record              `json:"unreviewed_candidates,omitempty"`
			Action     string                `json:"next_action"`
		}{nil, pendingPrerequisites(queue), unreviewedCandidates(queue), "Within authorized continuous production: review and add a bounded batch, work a canonical pending prerequisite, or reassess blocked cards. Otherwise stop at the assigned scope."}, nil
	}
	var selected []record
	for _, oracleID := range next.OracleIDs {
		for _, r := range queue.Records {
			if r.OracleID == oracleID {
				selected = append(selected, r)
			}
		}
	}
	return struct {
		Batch   *batch                `json:"batch"`
		Cards   []record              `json:"cards"`
		Pending []pendingPrerequisite `json:"pending_prerequisites,omitempty"`
	}{next, selected, pendingPrerequisites(queue)}, nil
}

func compareRecords(a, b record) int {
	if comparison := strings.Compare(a.Family, b.Family); comparison != 0 {
		return comparison
	}
	return strings.Compare(a.OracleID, b.OracleID)
}

func nextBatch(queue manifest, owner string) (*batch, error) {
	for _, r := range queue.Records {
		if r.Status == "claimed" && r.Owner != owner {
			return nil, fmt.Errorf("active writer %s on %s: coordinate, do not take over", r.Owner, r.Batch)
		}
	}
	for _, status := range []string{"claimed", "unclaimed"} {
		for _, b := range queue.Batches {
			if status == "unclaimed" && len(missingPrerequisites(b)) != 0 {
				continue
			}
			count := 0
			for _, r := range queue.Records {
				if r.Batch == b.ID && r.Status == status {
					count++
				}
			}
			if count == len(b.OracleIDs) {
				return &b, nil
			}
		}
	}
	return nil, nil
}

func transition(queue *manifest, operation, batchID, owner string, blocker int, reason string, inventory registrations) error {
	return settle(queue, operation, batchID, owner, blocker, reason, inventory, nil)
}

// settle applies a whole-batch transition. For verify, members listed in
// blocked are blocked on their own canonical gap instead of promoted, so a
// batch's finished cards land while the rest wait for their prerequisite.
func settle(queue *manifest, operation, batchID, owner string, blocker int, reason string, inventory registrations, blocked map[string]reviewedRecord) error {
	if batchID == "" || strings.TrimSpace(owner) == "" {
		return errors.New("mutations require explicit -batch and -owner")
	}
	claimable := *queue
	if operation == "claim-followup" {
		for _, r := range queue.Records {
			if r.Status == "claimed" && r.Batch != batchID {
				return errors.New("cannot interrupt another active batch for a card follow-up")
			}
		}
		// Prefer this batch only. nextBatch still checks ownership, all
		// prerequisites and the whole membership; the saved order is unchanged.
		claimable.Batches = slices.DeleteFunc(slices.Clone(queue.Batches), func(b batch) bool { return b.ID != batchID })
		operation = "claim"
	}
	if operation != "claim" && operation != "verify" && operation != "release" && operation != "block" {
		return errors.New("invalid transition")
	}
	if operation == "block" && (blocker <= 0 || strings.TrimSpace(reason) == "") {
		return errors.New("blocking needs one precise open issue and observed missing behavior")
	}
	if operation == "claim" {
		next, err := nextBatch(claimable, owner)
		if err != nil {
			return err
		}
		if next == nil || next.ID != batchID {
			return errors.New("claim must select the next saved executable batch")
		}
	}
	if len(blocked) != 0 && operation != "verify" {
		return errors.New("only verify can block individual members")
	}
	updated := slices.Clone(queue.Records)
	count, promoted := 0, 0
	for i := range updated {
		r := &updated[i]
		if r.Batch != batchID {
			continue
		}
		count++
		if operation != "claim" && (r.Status != "claimed" || r.Owner != owner) {
			return fmt.Errorf("%s is not claimed by %s", r.OracleID, owner)
		}
		switch operation {
		case "claim":
			if r.Status != "unclaimed" && (r.Status != "claimed" || r.Owner != owner) {
				return fmt.Errorf("%s is not available", r.OracleID)
			}
			r.Status, r.Owner = "claimed", owner
		case "verify":
			if gap, isBlocked := blocked[r.OracleID]; isBlocked {
				if inventory.exact[r.OracleID].Verification != "" || gap.Revision != r.Revision || gap.Name != r.Name ||
					gap.Blocker <= 0 || strings.TrimSpace(gap.Reason) == "" {
					return fmt.Errorf("%s needs an exact unregistered identity, canonical blocker and reason to stay blocked", r.OracleID)
				}
				r.Status, r.Owner, r.Blocker, r.Reason = "blocked", "", gap.Blocker, gap.Reason
				delete(blocked, r.OracleID)
				continue
			}
			promoted++
			if inventory.exact[r.OracleID].Verification == "" {
				return fmt.Errorf("%s has no exact loadable behavior evidence; run scenarios before promotion", r.OracleID)
			}
			r.Status, r.Owner, r.Evidence = "implemented-verified", "", inventory.exact[r.OracleID].Verification
		case "release":
			r.Status, r.Owner = "unclaimed", ""
		case "block":
			r.Status, r.Owner, r.Blocker, r.Reason = "blocked", "", blocker, reason
		}
	}
	index := slices.IndexFunc(queue.Batches, func(b batch) bool { return b.ID == batchID })
	if index < 0 || count < minBatchCards || count > maxBatchCards || count != len(queue.Batches[index].OracleIDs) {
		return fmt.Errorf("batch must contain its %d–%d saved member records", minBatchCards, maxBatchCards)
	}
	if len(blocked) != 0 {
		return errors.New("blocked identities are not members of the batch")
	}
	if operation == "verify" && promoted == 0 {
		return errors.New("verify needs at least one registered member; block or release the whole batch instead")
	}
	if operation == "verify" && promoted != count {
		// Blocked members leave the batch so a later reassessment can put them
		// in a new batch; the saved batch keeps only what it admitted.
		batches := slices.Clone(queue.Batches)
		index := slices.IndexFunc(batches, func(b batch) bool { return b.ID == batchID })
		b := batches[index]
		b.OracleIDs = slices.DeleteFunc(slices.Clone(b.OracleIDs), func(id string) bool {
			return slices.ContainsFunc(updated, func(r record) bool { return r.OracleID == id && r.Status == "blocked" })
		})
		batches[index] = b
		for i := range updated {
			if updated[i].Batch == batchID && updated[i].Status == "blocked" {
				updated[i].Batch = ""
			}
		}
		queue.Batches = batches
	}
	queue.Records = updated
	return nil
}

func printCounts(queue manifest) error {
	counts := make(map[string]int)
	for _, r := range queue.Records {
		counts[r.Status]++
	}
	return json.NewEncoder(os.Stdout).Encode(counts)
}
