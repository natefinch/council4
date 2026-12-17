package main

import (
	"slices"
	"time"
)

type waitingCard struct {
	OracleID string `json:"oracleId"`
	Revision string `json:"revision"`
	Worktree string `json:"worktree,omitempty"`
}

type followup struct {
	OracleID       string `json:"oracleId"`
	Name           string `json:"name,omitempty"`
	Issue          int    `json:"issue"`
	Revision       string `json:"revision"`
	EngineWorktree string `json:"engineWorktree"`
	Worktree       string `json:"worktree,omitempty"`
	CardRevision   string `json:"cardRevision,omitempty"`
}

type productionMetrics struct {
	Policy           string  `json:"policy"`
	Runs             int     `json:"runs"`
	AIC              float64 `json:"aic"`
	ActiveMs         float64 `json:"activeMs"`
	Incomplete       bool    `json:"incomplete"`
	PRs              int     `json:"prs"`
	New              int     `json:"newCards"`
	Commander        int     `json:"commander"`
	UnknownLegality  int     `json:"unknownLegality"`
	Verified         int     `json:"verified"`
	Repaired         int     `json:"repaired"`
	CardBatches      int     `json:"cardBatches"`
	MultiCardBatches int     `json:"multiCardBatches"`
	SameRun          int     `json:"sameRun"`
	Mature           [3]int  `json:"mature"`
	Recent           [3]int  `json:"recent"`
	UnknownFixes     int     `json:"unknownFixes"`
}

// Measure a fix in the policy that paid for it, even when a later run
// delivered the cards. Cost stays in its original run; repairs are not admissions.
func measureProduction(runs []Run, now time.Time) []productionMetrics {
	type engineKey struct {
		worktree, revision string
		issue              int
	}
	type fix struct {
		run         string
		metrics     *productionMetrics
		at          time.Time
		waiting     []waitingCard
		converted   map[string]bool
		missingTime bool
	}
	fixes := make(map[engineKey]*fix)
	policies := make(map[string]*productionMetrics)
	var order []string
	for _, r := range runs {
		if r.Mode != "produce" {
			continue
		}
		m := policies[r.PolicyVersion]
		if m == nil {
			m = &productionMetrics{Policy: r.PolicyVersion}
			policies[r.PolicyVersion] = m
			order = append(order, r.PolicyVersion)
		}
		m.Runs++
		m.AIC += r.Aic
		m.ActiveMs += r.ActiveMs
		if r.Reconciliation != "matched" || r.TelemetryError != "" {
			m.Incomplete = true
		}
		for _, u := range r.Units {
			if u.Task.TaskType != "engine" || u.Status != "landed" {
				continue
			}
			if u.Task.Defect != nil && u.Task.Defect.OracleID != "" {
				m.Repaired++
			}
			if len(u.Task.WaitingCards) == 0 {
				continue
			}
			at := landingTime(r, u)
			if u.Landing == nil || at.IsZero() || u.Worktree == "" || u.Landing.Commit == "" || u.Task.Issue == 0 {
				m.UnknownFixes++
				continue
			}
			key := engineKey{u.Worktree, u.Landing.Commit, u.Task.Issue}
			fixes[key] = &fix{run: r.ID, metrics: m, at: at, waiting: u.Task.WaitingCards, converted: make(map[string]bool)}
		}
	}
	// scan returns newest first. Charge a repeated identity or PR to its first delivery.
	seen := make(map[string]bool)
	verified := make(map[string]bool)
	prs := make(map[int]bool)
	for i := len(runs) - 1; i >= 0; i-- {
		r := runs[i]
		if r.Mode != "produce" {
			continue
		}
		m := policies[r.PolicyVersion]
		for _, u := range r.Units {
			if u.Landing != nil && u.Landing.PR != nil && u.Landing.PR.Number > 0 && !prs[u.Landing.PR.Number] {
				prs[u.Landing.PR.Number] = true
				m.PRs++
			}
			if u.Status != "landed" || u.Task.TaskType != "card" {
				continue
			}
			if u.Prepared == nil || u.Prepared.Delivered == nil {
				m.Incomplete = true
				continue
			}
			d := u.Prepared.Delivered
			before := m.New
			for _, c := range d.ExistingSupportVerified {
				if c.OracleID != "" && !verified[c.OracleID] {
					verified[c.OracleID] = true
					m.Verified++
				}
			}
			links := u.Task.Followups
			if len(links) == 0 && u.Task.Followup != nil {
				links = []followup{*u.Task.Followup}
			}
			for _, c := range d.NewlySupported {
				if c.OracleID == "" || seen[c.OracleID] {
					continue
				}
				seen[c.OracleID] = true
				m.New++
				if c.Commander == nil {
					m.UnknownLegality++
				} else if *c.Commander {
					m.Commander++
				}
				for _, link := range links {
					if link.OracleID != c.OracleID {
						continue
					}
					f := fixes[engineKey{link.EngineWorktree, link.Revision, link.Issue}]
					if f == nil || !matchesAttempt(u, link, f.waiting) {
						continue
					}
					if f.run == r.ID {
						f.metrics.SameRun++
					}
					at := landingTime(r, u)
					if at.Before(f.at) {
						f.missingTime = true
					} else if at.Before(f.at.AddDate(0, 0, 30)) {
						f.converted[c.OracleID] = true
					}
					break
				}
			}
			if m.New > before {
				m.CardBatches++
				if m.New-before > 1 {
					m.MultiCardBatches++
				}
			}
		}
	}
	for _, f := range fixes {
		if f.missingTime {
			f.metrics.UnknownFixes++
			continue
		}
		bucket := min(len(f.converted), 2)
		if now.Before(f.at.AddDate(0, 0, 30)) {
			f.metrics.Recent[bucket]++
		} else {
			f.metrics.Mature[bucket]++
		}
	}
	out := make([]productionMetrics, 0, len(order))
	for _, p := range order {
		out = append(out, *policies[p])
	}
	return out
}

func matchesAttempt(u unit, link followup, waiting []waitingCard) bool {
	if u.Claim == nil {
		return false
	}
	return slices.ContainsFunc(waiting, func(w waitingCard) bool {
		if w.OracleID != link.OracleID || w.Revision == "" || link.Worktree != "" && w.Worktree != link.Worktree ||
			link.CardRevision != "" && w.Revision != link.CardRevision {
			return false
		}
		return slices.ContainsFunc(u.Claim.Cards, func(c waitingCard) bool { return c.OracleID == w.OracleID && c.Revision == w.Revision })
	})
}

func landingTime(r Run, u unit) time.Time {
	for _, s := range r.Stages {
		if s.Phase == "landing" && s.TaskID == u.Task.ID && s.Outcome == "published" && (s.UnitIndex == nil || *s.UnitIndex == u.Index) {
			at, err := time.Parse(time.RFC3339Nano, s.CompletedAt)
			if err == nil {
				return at.UTC()
			}
		}
	}
	return time.Time{}
}
