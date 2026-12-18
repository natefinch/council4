// Command productiondash serves a local, auto-refreshing page summarizing every
// run of this repository's Dynamic Workflows found in its worktrees, with full
// detail for council4-production runs.
//
// Runs write their ledgers to .cardwork/workflows/<run-id>/ in whichever
// worktree started them, so the dashboard discovers all worktrees with
// `git worktree list` on every scan. It also lists the workflows the
// repository's extension registers, with copyable prompts, using Node to read
// .github/extensions/council4-production/catalog.mjs.
//
//	go run ./cmd/productiondash            # http://localhost:8765
//	go run ./cmd/productiondash -addr :9000 -repo /path/to/any/council4/worktree
package main

import (
	_ "embed"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io/fs"
	"log"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"sort"
	"strings"
	"time"
)

//go:embed index.html
var page []byte

// staleAfter is how long a run without a recorded outcome may go without a
// ledger update before the dashboard stops presenting it as running. Long CI
// waits save no stages, so this is deliberately generous.
const staleAfter = 45 * time.Minute

func main() {
	addr := flag.String("addr", "localhost:8765", "listen address")
	repo := flag.String("repo", ".", "any checkout of the council4 repository")
	flag.Parse()
	http.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/" {
			http.NotFound(w, r)
			return
		}
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		w.Write(page)
	})
	http.HandleFunc("/api/runs", func(w http.ResponseWriter, r *http.Request) {
		roots, err := worktrees(*repo)
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		w.Header().Set("Cache-Control", "no-store")
		now := time.Now()
		runs := scan(roots, sharedRuns(*repo), now)
		json.NewEncoder(w).Encode(struct {
			Runs       []Run               `json:"runs"`
			History    []Entry             `json:"history"`
			Throughput []productionMetrics `json:"throughput"`
		}{runs, history(roots, sharedRecords(*repo), runs, now), measureProduction(runs, now)})
	})
	http.HandleFunc("/api/workflows", func(w http.ResponseWriter, r *http.Request) {
		out, err := catalog(*repo)
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		w.Header().Set("Cache-Control", "no-store")
		w.Write(out)
	})
	log.Printf("council4 production dashboard on http://%s", *addr)
	log.Fatal(http.ListenAndServe(*addr, nil))
}

// sharedRuns is where runs mirror their ledgers so they outlive the session
// worktree that ran them.
func sharedRuns(repo string) string {
	out, err := exec.Command("git", "-C", repo, "rev-parse", "--path-format=absolute", "--git-common-dir").Output()
	if err != nil {
		return ""
	}
	return filepath.Join(strings.TrimSpace(string(out)), "council4-production", "runs")
}

// catalog describes the workflows the repository's extension registers, with
// example prompts, by running its catalog module with Node.
func catalog(repo string) ([]byte, error) {
	top, err := exec.Command("git", "-C", repo, "rev-parse", "--show-toplevel").Output()
	if err != nil {
		return nil, fmt.Errorf("finding the checkout containing %s: %w", repo, err)
	}
	script := filepath.Join(strings.TrimSpace(string(top)), ".github", "extensions", "council4-production", "catalog.mjs")
	out, err := exec.Command("node", script).Output()
	if err != nil {
		var exit *exec.ExitError
		if errors.As(err, &exit) {
			return nil, fmt.Errorf("describing workflows with %s: %w: %s", script, err, exit.Stderr)
		}
		return nil, fmt.Errorf("describing workflows with %s: %w", script, err)
	}
	if !json.Valid(out) {
		return nil, fmt.Errorf("describing workflows with %s: output is not JSON", script)
	}
	return out, nil
}

// sharedRecords is where workflows other than production mirror their run
// records (see record.mjs).
func sharedRecords(repo string) string {
	runs := sharedRuns(repo)
	if runs == "" {
		return ""
	}
	return filepath.Join(filepath.Dir(runs), "workflow-runs")
}

// worktrees lists the repository's top-level worktrees, excluding the
// per-unit worktrees that production runs create under .cardwork.
func worktrees(repo string) ([]string, error) {
	out, err := exec.Command("git", "-C", repo, "worktree", "list", "--porcelain").Output()
	if err != nil {
		return nil, fmt.Errorf("listing worktrees from %s: %w", repo, err)
	}
	var roots []string
	for _, line := range strings.Split(string(out), "\n") {
		path, ok := strings.CutPrefix(line, "worktree ")
		if ok && !strings.Contains(filepath.ToSlash(path), "/.cardwork/") {
			roots = append(roots, path)
		}
	}
	return roots, nil
}

type task struct {
	TaskType     string        `json:"taskType"`
	ID           string        `json:"id"`
	Title        string        `json:"title"`
	Instructions string        `json:"instructions"`
	Issue        int           `json:"issue,omitempty"`
	WaitingCards []waitingCard `json:"waitingCards,omitempty"`
	Defect       *card         `json:"defect,omitempty"`
	Followup     *followup     `json:"followup,omitempty"`
	Followups    []followup    `json:"followups,omitempty"`
	Routing      *routing      `json:"routing,omitempty"`
	ResumedFrom  *struct {
		RunID string `json:"runId"`
		Index int    `json:"index"`
	} `json:"resumedFrom,omitempty"`
}

type routing struct {
	Complexity   string `json:"complexity"`
	Reason       string `json:"reason"`
	InitialModel string `json:"initialModel"`
}

type gap struct {
	ID          string `json:"id"`
	Description string `json:"description"`
}

type card struct {
	OracleID  string `json:"oracleId"`
	Name      string `json:"name"`
	Commander *bool  `json:"commander,omitempty"`
}

type pullRequest struct {
	Number int    `json:"number"`
	URL    string `json:"url"`
}

type result struct {
	Status       string        `json:"status"`
	Summary      string        `json:"summary"`
	Evidence     []string      `json:"evidence"`
	Gaps         []gap         `json:"gaps"`
	BlockedCards []waitingCard `json:"blockedCards,omitempty"`
}

type landing struct {
	Commit  string       `json:"commit"`
	CIFixes int          `json:"ciFixes"`
	PR      *pullRequest `json:"pr"`
}

type delivered struct {
	NewlySupported          []card `json:"newlySupported"`
	ExistingSupportVerified []card `json:"existingSupportVerified"`
}

type review struct {
	Verdict  string   `json:"verdict"`
	Findings []string `json:"findings"`
}

type unit struct {
	Index            int      `json:"index"`
	Aic              *float64 `json:"aic,omitempty"`
	Worktree         string   `json:"worktree,omitempty"`
	FollowupOutcomes []struct {
		OracleID string `json:"oracleId"`
		Outcome  string `json:"outcome"`
		Gap      int    `json:"gap,omitempty"`
	} `json:"followupOutcomes,omitempty"`
	Claim *struct {
		Cards []waitingCard `json:"cards"`
	} `json:"claim,omitempty"`
	Task     task     `json:"task"`
	Status   string   `json:"status"`
	Reason   string   `json:"reason,omitempty"`
	Result   *result  `json:"result,omitempty"`
	Verdict  *review  `json:"verdict,omitempty"`
	Landing  *landing `json:"landing,omitempty"`
	Prepared *struct {
		Delivered *delivered `json:"delivered,omitempty"`
	} `json:"prepared,omitempty"`
}

// preexisting is a defect a reviewer found that predates the unit's change; it
// is filed as an issue and does not block approval.
type preexisting struct {
	Issue       int    `json:"issue"`
	Description string `json:"description"`
	Evidence    string `json:"evidence"`
}

type stage struct {
	Label           string        `json:"label"`
	TaskType        string        `json:"taskType"`
	TaskID          string        `json:"taskId"`
	UnitIndex       *int          `json:"unitIndex"`
	Phase           string        `json:"phase"`
	Round           *int          `json:"round"`
	RequestedModel  string        `json:"requestedModel"`
	EscalatedFrom   string        `json:"escalatedFrom,omitempty"`
	RouteReason     string        `json:"routeReason,omitempty"`
	ReasoningEffort string        `json:"reasoningEffort"`
	StartedAt       string        `json:"startedAt"`
	CompletedAt     string        `json:"completedAt"`
	Outcome         string        `json:"outcome"`
	Agent           *bool         `json:"agent"`
	Verdict         string        `json:"verdict,omitempty"`
	Findings        []string      `json:"findings,omitempty"`
	Preexisting     []preexisting `json:"preexisting,omitempty"`
	FollowUps       []preexisting `json:"followUps,omitempty"`
}

type current struct {
	Index int  `json:"index"`
	Task  task `json:"task"`
}

type runError struct {
	Message   string `json:"message"`
	At        string `json:"at"`
	Cancelled bool   `json:"cancelled"`
}

type state struct {
	RunID  string `json:"runId"`
	Policy struct {
		Version string `json:"version"`
	} `json:"policy"`
	Args       map[string]any `json:"args"`
	Stages     []stage        `json:"stages"`
	Units      []unit         `json:"units"`
	Current    *current       `json:"currentUnit"`
	Error      *runError      `json:"error"`
	Outcome    string         `json:"outcome"`
	FinishedAt string         `json:"finishedAt"`
}

type costGroup struct {
	UnitIndex   *int    `json:"unitIndex"`
	TaskType    string  `json:"taskType"`
	TaskID      string  `json:"taskId"`
	Phase       string  `json:"phase"`
	Model       string  `json:"model"`
	ActiveMs    float64 `json:"activeMs"`
	Calls       int     `json:"calls"`
	Agents      int     `json:"agents"`
	ObservedAic float64 `json:"observedAic"`
}

type attentionUnit struct {
	Index        int      `json:"index"`
	TaskID       string   `json:"taskId"`
	Title        string   `json:"title"`
	Issue        int      `json:"issue"`
	Status       string   `json:"status"`
	Reason       string   `json:"reason"`
	Findings     []string `json:"findings"`
	WaitingCards []string `json:"waitingCards"`
	PR           string   `json:"pr"`
	Retained     bool     `json:"retained"`
	Resumable    bool     `json:"resumable"`
	Aic          *float64 `json:"aic"`
}

type report struct {
	RuntimeActiveMs    float64         `json:"runtimeActiveMs"`
	RuntimeAic         float64         `json:"runtimeAic"`
	UnallocatedNanoAiu float64         `json:"unallocatedNanoAiu"`
	Reconciliation     string          `json:"reconciliation"`
	Groups             []costGroup     `json:"groups"`
	TelemetryError     string          `json:"telemetryError"`
	Attention          []attentionUnit `json:"attention"`
}

// Run is one workflow run as presented by the dashboard.
type Run struct {
	ID             string          `json:"id"`
	Worktree       string          `json:"worktree"`
	Mode           string          `json:"mode"`
	Args           map[string]any  `json:"args"`
	PolicyVersion  string          `json:"policyVersion"`
	Status         string          `json:"status"`
	StatusDetail   string          `json:"statusDetail"`
	StartedAt      string          `json:"startedAt"`
	UpdatedAt      time.Time       `json:"updatedAt"`
	FinishedAt     string          `json:"finishedAt,omitempty"`
	Aic            float64         `json:"aic"`
	AicPerLanded   *float64        `json:"aicPerLanded,omitempty"`
	ActiveMs       float64         `json:"activeMs"`
	Reconciliation string          `json:"reconciliation"`
	UnallocatedAic float64         `json:"unallocatedAic"`
	TelemetryError string          `json:"telemetryError,omitempty"`
	Units          []unit          `json:"units"`
	Attention      []attentionUnit `json:"attention"`
	CurrentUnit    *current        `json:"currentUnit"`
	Costs          []costGroup     `json:"costs"`
	Stages         []stage         `json:"stages"`
	Error          *runError       `json:"error"`
}

// scan collects runs from each worktree's ledger directory, then from the
// shared mirror for runs whose worktree is gone. The first copy found wins.
func scan(roots []string, shared string, now time.Time) []Run {
	seen := make(map[string]bool)
	runs := []Run{}
	type source struct{ dir, worktree string }
	var sources []source
	for _, root := range roots {
		sources = append(sources, source{filepath.Join(root, ".cardwork", "workflows"), root})
	}
	if shared != "" {
		sources = append(sources, source{shared, "(worktree removed)"})
	}
	for _, src := range sources {
		dirs, err := os.ReadDir(src.dir)
		if err != nil {
			continue
		}
		for _, dir := range dirs {
			if !dir.IsDir() || seen[dir.Name()] {
				continue
			}
			run, err := load(filepath.Join(src.dir, dir.Name()), now)
			if err != nil {
				if !errors.Is(err, fs.ErrNotExist) {
					log.Printf("skipping %s: %v", dir.Name(), err)
				}
				continue
			}
			run.Worktree = src.worktree
			seen[dir.Name()] = true
			runs = append(runs, run)
		}
	}
	sort.Slice(runs, func(i, j int) bool { return runs[i].StartedAt > runs[j].StartedAt })
	return runs
}

func load(dir string, now time.Time) (Run, error) {
	var s state
	updated, err := readJSON(filepath.Join(dir, "state.json"), &s)
	if err != nil {
		return Run{}, err
	}
	var r report
	reported, err := readJSON(filepath.Join(dir, "report.json"), &r)
	if err != nil && !errors.Is(err, fs.ErrNotExist) {
		return Run{}, err
	}
	if reported.After(updated) {
		updated = reported
	}
	run := Run{
		ID: s.RunID, Args: s.Args, PolicyVersion: s.Policy.Version, UpdatedAt: updated,
		FinishedAt: s.FinishedAt, Aic: r.RuntimeAic, ActiveMs: r.RuntimeActiveMs,
		Reconciliation: r.Reconciliation, UnallocatedAic: r.UnallocatedNanoAiu / 1e9,
		TelemetryError: r.TelemetryError, Units: s.Units, CurrentUnit: s.Current,
		Costs: r.Groups, Stages: s.Stages, Error: s.Error, Attention: r.Attention,
	}
	if run.ID == "" {
		run.ID = filepath.Base(dir)
	}
	run.Mode, _ = s.Args["mode"].(string)
	run.attributeCosts()
	for _, st := range s.Stages {
		if st.StartedAt != "" && (run.StartedAt == "" || st.StartedAt < run.StartedAt) {
			run.StartedAt = st.StartedAt
		}
	}
	if run.StartedAt == "" {
		run.StartedAt = updated.UTC().Format(time.RFC3339Nano)
	}
	run.Status, run.StatusDetail = status(s, now.Sub(updated))
	return run, nil
}

// Stage costs belong to a unit, not a task ID (retries can share an ID).
// The run-wide rate also charges failed units and unattributed coordination.
func (r *Run) attributeCosts() {
	if r.Reconciliation != "matched" || r.TelemetryError != "" {
		return
	}
	landed := 0
	for _, u := range r.Units {
		if u.Status == "landed" {
			landed++
		}
	}
	if landed > 0 {
		r.AicPerLanded = new(r.Aic / float64(landed))
	}
	byUnit := make(map[int]float64)
	for _, g := range r.Costs {
		if g.UnitIndex == nil {
			if g.ObservedAic != 0 {
				return // Older ledgers cannot assign all charges to units.
			}
			continue
		}
		byUnit[*g.UnitIndex] += g.ObservedAic
	}
	for i := range r.Units {
		if cost, ok := byUnit[r.Units[i].Index]; ok {
			r.Units[i].Aic = &cost
		}
	}
}

// status reports the workflow's recorded outcome. Runs written before outcomes
// were recorded, or whose process died, have none; those are only presented as
// running while their ledger is still being updated.
func status(s state, idle time.Duration) (string, string) {
	paused := "Paused or cancelled; resume the same run ID to continue."
	switch {
	case s.Outcome == "scope_finished":
		return "finished", "All requested units settled."
	case s.Outcome == "partial":
		return "partial", "Some units did not land."
	case s.Outcome == "paused_or_cancelled", s.Error != nil && s.Error.Cancelled:
		return "paused", paused
	case s.Error != nil:
		return "error", s.Error.Message
	case idle < staleAfter:
		// Relative times are rendered by the page; keeping this text stable lets
		// the page skip re-rendering runs whose ledgers did not change.
		return "running", "The workflow is still updating its ledger."
	default:
		return "unknown", "No final status recorded (older run, or its workflow process stopped). Check the Workflows view."
	}
}

func readJSON(path string, v any) (time.Time, error) {
	info, err := os.Stat(path)
	if err != nil {
		return time.Time{}, err
	}
	data, err := os.ReadFile(path)
	if err != nil {
		return time.Time{}, err
	}
	if err := json.Unmarshal(data, v); err != nil {
		return time.Time{}, fmt.Errorf("%s: %w", path, err)
	}
	return info.ModTime(), nil
}
