package main

import (
	"cmp"
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"os"
	"regexp"
	"slices"
	"strings"

	"github.com/natefinch/council4/internal/carddata"
	"github.com/natefinch/council4/mtg/cards"
	"github.com/natefinch/council4/mtg/deck"
	"github.com/natefinch/council4/mtg/game"
)

// The candidates view is a read-only, deterministic ranking of new card work
// for the production selector. It never decides eligibility or mutates the
// queue: the queue's statuses, batches and claims stay authoritative, and a
// similar paragraph is only a search hint, never behavior.
//
// Rank by eligible Commander family size before bounding the examples.
// A deck's contents never affect selection, including ties.

const (
	maxCandidateMembers = 4
	defaultCandidates   = 12
	maxSecondary        = 5
)

type candidateMember struct {
	Key       string `json:"key"`
	OracleID  string `json:"oracle_id"`
	Revision  string `json:"revision"`
	Name      string `json:"name"`
	Layout    string `json:"layout"`
	Commander bool   `json:"commander"`
	Status    string `json:"status,omitempty"`
	Blocker   int    `json:"blocker,omitempty"`
	Reason    string `json:"reason,omitempty"`
}

type candidate struct {
	Key       string            `json:"key"`
	Slot      string            `json:"slot"`
	Why       string            `json:"why"`
	Paragraph string            `json:"new_paragraph,omitempty"`
	Size      int               `json:"size"`
	Members   []candidateMember `json:"members"`
	// FamilyIDs lists every eligible member, including those not offered, so
	// the coordinator can set aside a whole family.
	FamilyIDs []string `json:"family_ids,omitempty"`
}

type candidateView struct {
	Next       any               `json:"next"`
	Candidates []candidate       `json:"candidates"`
	Secondary  []candidate       `json:"secondary,omitempty"`
	Historical []candidateMember `json:"historical_blocked,omitempty"`
	// Deferred cards are held back until no other work is left.
	Deferred []string `json:"deferred,omitempty"`
}

// readDeck parses a diagnostic input, never a production priority.
func readDeck(path string) (list *deck.Decklist, digest string, err error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, "", err
	}
	digest = fmt.Sprintf("%x", sha256.Sum256(data))
	if !strings.HasSuffix(path, ".json") {
		list, err = deck.Parse(strings.NewReader(string(data)))
		return list, digest, err
	}
	var moxfield struct {
		Boards map[string]struct {
			Cards map[string]struct {
				Quantity int `json:"quantity"`
				Card     struct {
					Name string `json:"name"`
				} `json:"card"`
			} `json:"cards"`
		} `json:"boards"`
	}
	if err := json.Unmarshal(data, &moxfield); err != nil {
		return nil, "", err
	}
	list = &deck.Decklist{}
	for _, board := range []string{"commanders", "mainboard"} {
		for _, entry := range moxfield.Boards[board].Cards {
			if entry.Quantity < 1 || strings.TrimSpace(entry.Card.Name) == "" {
				return nil, "", fmt.Errorf("invalid %s entry %q (quantity %d)", board, entry.Card.Name, entry.Quantity)
			}
			e := deck.Entry{Quantity: entry.Quantity, Name: entry.Card.Name}
			if board == "commanders" {
				list.Commander = append(list.Commander, e)
			} else {
				list.Cards = append(list.Cards, e)
			}
		}
	}
	sortEntries := func(entries []deck.Entry) {
		slices.SortFunc(entries, func(a, b deck.Entry) int { return strings.Compare(a.Name, b.Name) })
	}
	sortEntries(list.Commander)
	sortEntries(list.Cards)
	return list, digest, nil
}

type deckFacts struct {
	Path      string   `json:"path"`
	Digest    string   `json:"digest"`
	Loadable  bool     `json:"loadable"`
	Problems  []string `json:"problems,omitempty"`
	OracleIDs []string `json:"oracle_ids"`
}

type admissionFacts struct {
	Commander map[string]bool `json:"commander"`
	Decks     []deckFacts     `json:"decks"`
}

// admissionReport loads each requested Decklist through the live registry with
// deck.Load and reports Commander legality for the given identities. It is a
// load check, not gameplay validation.
func admissionReport(queue manifest, corpus []carddata.ScryfallCard, registry *cards.Registry, ids, paths []string) (admissionFacts, error) {
	facts := admissionFacts{Commander: make(map[string]bool), Decks: []deckFacts{}}
	for _, card := range corpus {
		if slices.Contains(ids, card.OracleID) {
			if _, seen := facts.Commander[card.OracleID]; !seen {
				facts.Commander[card.OracleID] = carddata.Commander(card)
			}
		}
	}
	byName := make(map[string][]string)
	for _, r := range queue.Records {
		if r.Status == "excluded" {
			continue
		}
		front, _, _ := strings.Cut(r.Name, " // ")
		byName[r.Name] = append(byName[r.Name], r.OracleID)
		if front != r.Name {
			byName[front] = append(byName[front], r.OracleID)
		}
	}
	for _, path := range paths {
		list, digest, err := readDeck(path)
		if err != nil {
			return facts, fmt.Errorf("deck source %s: %w", path, err)
		}
		d := deckFacts{Path: path, Digest: digest, OracleIDs: []string{}}
		result := deck.Load([game.NumPlayers]deck.PlayerInput{{Name: path, Decklist: list}}, game.Player1, registry)
		for _, u := range result.Unresolved {
			d.Problems = append(d.Problems, "unresolved "+u.Name)
		}
		for _, l := range result.Legality {
			if l.Player == game.Player1 {
				d.Problems = append(d.Problems, l.Reason)
			}
		}
		d.Loadable = len(d.Problems) == 0
		for _, entry := range append(slices.Clone(list.Commander), list.Cards...) {
			if ids := byName[entry.Name]; len(ids) == 1 {
				d.OracleIDs = append(d.OracleIDs, ids[0])
			}
		}
		slices.Sort(d.OracleIDs)
		d.OracleIDs = slices.Compact(d.OracleIDs)
		facts.Decks = append(facts.Decks, d)
	}
	return facts, nil
}

func candidates(queue manifest, corpus []carddata.ScryfallCard, owner string, exclude map[string]bool, limit int, probes bool, deferText *regexp.Regexp) (candidateView, error) {
	if limit <= 0 {
		limit = defaultCandidates
	}
	next, err := nextView(queue, owner)
	if err != nil {
		return candidateView{}, err
	}
	view := candidateView{Next: next, Candidates: []candidate{}}
	byOracle := make(map[string]carddata.ScryfallCard, len(corpus))
	for _, card := range corpus {
		if _, ok := byOracle[card.OracleID]; !ok {
			byOracle[card.OracleID] = card
		}
	}
	commander := func(id string) bool { return carddata.Commander(byOracle[id]) }
	deferred := func(id string) bool {
		if deferText == nil {
			return false
		}
		card := byOracle[id]
		return deferText.MatchString(card.OracleText) || slices.ContainsFunc(card.CardFaces, func(f carddata.ScryfallCardFace) bool {
			return deferText.MatchString(f.OracleText)
		})
	}
	eligible := func(r record) bool {
		return r.Status == "unclaimed" && !deferred(r.OracleID) && r.Batch == "" && !exclude[r.OracleID] && carddata.PieceKind(byOracle[r.OracleID]) == ""
	}
	member := func(r record) candidateMember {
		return candidateMember{OracleID: r.OracleID, Revision: r.Revision, Name: r.Name,
			Layout: byOracle[r.OracleID].Layout, Commander: commander(r.OracleID),
			Status: r.Status, Blocker: r.Blocker}
	}

	byID := make(map[string]record, len(queue.Records))
	blocked := make(map[int]int)
	for _, r := range queue.Records {
		byID[r.OracleID] = r
		if (r.Status == "unclaimed" || r.Status == "blocked") && deferred(r.OracleID) {
			view.Deferred = append(view.Deferred, r.OracleID)
		}
		if probes && r.Status == "blocked" && r.Batch == "" && !exclude[r.OracleID] &&
			commander(r.OracleID) {
			m := member(r)
			m.Reason = truncate(r.Reason, 160)
			view.Historical = append(view.Historical, m)
			blocked[r.Blocker]++
		}
	}
	// Triage associations prioritize investigation, not speculative Engine work.
	slices.SortFunc(view.Historical, func(a, b candidateMember) int {
		return cmp.Or(cmp.Compare(blocked[b.Blocker], blocked[a.Blocker]), cmp.Compare(a.Blocker, b.Blocker),
			strings.Compare(a.OracleID, b.OracleID))
	})

	used := make(map[string]bool)
	var families, secondary []candidate
	byIdentity := func(a, b candidateMember) int { return strings.Compare(a.OracleID, b.OracleID) }
	familiar := make(map[string][]candidateMember)
	ids := func(members []candidateMember) []string {
		out := make([]string, len(members))
		for i, m := range members {
			out[i] = m.OracleID
		}
		return out
	}

	// Families: queue cards adding the same single new paragraph. Commander-
	// legal members form the candidate; other formats are its secondary view.
	for _, f := range cardFamilies(queue, corpus) {
		var primary, other []candidateMember
		for _, c := range f.Cards {
			r, ok := byID[c.OracleID]
			if !ok || !eligible(r) {
				continue
			}
			m := member(r)
			if f.Key == "" {
				if m.Commander {
					familiar[c.Rarest] = append(familiar[c.Rarest], m)
				}
				continue
			}
			if m.Commander {
				primary = append(primary, m)
			} else {
				other = append(other, m)
			}
		}
		slices.SortFunc(primary, byIdentity)
		slices.SortFunc(other, byIdentity)
		why := "shares one new rules paragraph"
		if len(primary) >= 2 {
			families = append(families, candidate{Slot: "family", Why: why, Paragraph: f.Key, Size: len(primary),
				Members: primary[:min(len(primary), maxCandidateMembers)], FamilyIDs: ids(primary)})
		}
		if len(other) > 0 && (len(primary) > 0 || len(other) >= 2) {
			secondary = append(secondary, candidate{Slot: "secondary", Why: why + " (other paper formats)", Paragraph: f.Key, Size: len(other),
				Members: other[:min(len(other), maxCandidateMembers)], FamilyIDs: ids(other)})
		}
	}
	byReach := func(a, b candidate) int {
		return cmp.Or(cmp.Compare(b.Size, a.Size), strings.Compare(a.Paragraph, b.Paragraph))
	}
	slices.SortFunc(families, byReach)
	slices.SortFunc(secondary, byReach)
	view.Secondary = secondary[:min(len(secondary), maxSecondary)]
	// Cards whose every paragraph is already on a supported card come first:
	// they are the likely siblings of a card or Engine change that just landed.
	// That is a search hint, not proof the combination works.
	var ready []candidate
	for paragraph, members := range familiar {
		slices.SortFunc(members, byIdentity)
		ready = append(ready, candidate{Slot: "familiar", Why: "no new paragraph; check the combination", Paragraph: paragraph,
			Size: len(members), Members: members[:min(len(members), maxCandidateMembers)], FamilyIDs: ids(members)})
	}
	slices.SortFunc(ready, byReach)
	families = append(ready[:min(len(ready), limit/2)], families...)
	// Offer a few fallbacks, not a quota of singleton work.
	for _, c := range families[:min(len(families), limit-limit/4)] {
		view.Candidates = append(view.Candidates, c)
		for _, m := range c.Members {
			used[m.OracleID] = true
		}
	}

	// Rotate the remaining singletons through less-covered layouts.
	verified := make(map[string]int)
	byLayout := make(map[string][]candidateMember)
	for _, r := range queue.Records {
		layout := byOracle[r.OracleID].Layout
		if r.Status == "implemented-verified" && commander(r.OracleID) {
			verified[layout]++
		}
		if !used[r.OracleID] && eligible(r) && commander(r.OracleID) {
			byLayout[layout] = append(byLayout[layout], member(r))
		}
	}
	layouts := make([]string, 0, len(byLayout))
	for layout := range byLayout {
		layouts = append(layouts, layout)
	}
	slices.SortFunc(layouts, func(a, b string) int { return cmp.Or(cmp.Compare(verified[a], verified[b]), strings.Compare(a, b)) })
	for round := 0; len(view.Candidates) < limit; round++ {
		added := false
		for _, layout := range layouts {
			members := byLayout[layout]
			if round == 0 {
				slices.SortFunc(members, byIdentity)
			}
			if round < len(members) && len(view.Candidates) < limit {
				view.Candidates = append(view.Candidates, candidate{Slot: "tail", Size: 1, Why: fmt.Sprintf("layout %s has %d verified queue cards", layout, verified[layout]), Members: []candidateMember{members[round]}})
				added = true
			}
		}
		if !added {
			break
		}
	}

	// When no ranked group or Commander singleton remains, still offer
	// exact identities for eligible other-format cards with no family.
	if len(view.Candidates) == 0 && len(view.Secondary) == 0 {
		var remaining []candidateMember
		for _, r := range queue.Records {
			if eligible(r) {
				remaining = append(remaining, member(r))
			}
		}
		slices.SortFunc(remaining, byIdentity)
		for _, m := range remaining[:min(len(remaining), limit, maxSecondary)] {
			view.Secondary = append(view.Secondary, candidate{Slot: "secondary", Size: 1,
				Why: "ungrouped card in other formats", Members: []candidateMember{m}})
		}
	}

	if len(view.Candidates) == 0 && len(view.Secondary) == 0 && len(view.Deferred) > 0 {
		return candidates(queue, corpus, owner, exclude, limit, probes, nil)
	}

	// Short local keys the selector returns instead of copied identities.
	n := 0
	for i := range view.Candidates {
		view.Candidates[i].Key = fmt.Sprintf("c%d", i+1)
		for j := range view.Candidates[i].Members {
			n++
			view.Candidates[i].Members[j].Key = fmt.Sprintf("m%d", n)
		}
	}
	for i := range view.Secondary {
		view.Secondary[i].Key = fmt.Sprintf("s%d", i+1)
		for j := range view.Secondary[i].Members {
			n++
			view.Secondary[i].Members[j].Key = fmt.Sprintf("m%d", n)
		}
	}
	for i := range view.Historical {
		view.Historical[i].Key = fmt.Sprintf("h%d", i+1)
	}
	return view, nil
}

func truncate(text string, limit int) string {
	if len(text) <= limit {
		return text
	}
	return text[:limit] + "…"
}
