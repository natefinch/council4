package main

import (
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"testing"
	"time"
)

func writeRun(t *testing.T, root, id, stateJSON, reportJSON string) {
	t.Helper()
	dir := filepath.Join(root, ".cardwork", "workflows", id)
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	if stateJSON != "" {
		if err := os.WriteFile(filepath.Join(dir, "state.json"), []byte(stateJSON), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	if reportJSON != "" {
		if err := os.WriteFile(filepath.Join(dir, "report.json"), []byte(reportJSON), 0o644); err != nil {
			t.Fatal(err)
		}
	}
}

func TestScanCollatesRunsAcrossWorktrees(t *testing.T) {
	first, second := t.TempDir(), t.TempDir()
	writeRun(t, first, "old", `{"runId":"old","policy":{"version":"1.2.0"},"args":{"mode":"produce","maxTasks":4},
		"stages":[{"label":"card/b/unit-0/implementation/0","startedAt":"2026-10-23T04:30:00Z","completedAt":"2026-10-23T04:40:00Z"}],
		"units":[{"index":0,"task":{"taskType":"card","id":"b"},"status":"landed",
			"landing":{"commit":"abc","pr":{"number":3317,"url":"https://example/pr/3317"}},
			"prepared":{"delivered":{"newlySupported":[{"oracleId":"x","name":"Card X"}]}}}],
		"outcome":"scope_finished","finishedAt":"2026-10-23T05:00:00Z"}`,
		`{"runtimeAic":113.9,"runtimeActiveMs":60000,"reconciliation":"matched","unallocatedNanoAiu":0,
		"groups":[{"taskType":"card","taskId":"b","phase":"implementation","model":"gpt-6-luna","observedAic":7.0,"activeMs":1000,"agents":1}]}`)
	writeRun(t, second, "new", `{"runId":"new","policy":{"version":"1.9.0"},"args":{"mode":"produce"},
		"stages":[{"label":"x","startedAt":"2026-10-24T00:53:00Z"},
			{"label":"engine/g/unit-0/review/0","unitIndex":0,"phase":"review","round":0,"verdict":"changes_needed","findings":["wrong controller"]}],
		"units":[{"index":0,"task":{"taskType":"engine","id":"g"},"status":"review_rejected",
			"verdict":{"verdict":"changes_needed","findings":["wrong controller"]}}]}`, "")
	writeRun(t, second, "empty", "", "")
	// The same run reachable from two worktrees is reported once.
	writeRun(t, second, "old", `{"runId":"old","stages":[],"units":[]}`, "")

	shared := t.TempDir()
	if err := os.MkdirAll(filepath.Join(shared, "gone"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(shared, "gone", "state.json"), []byte(`{"runId":"gone","stages":[{"label":"x","startedAt":"2026-10-20T00:00:00Z"}],"units":[],"outcome":"scope_finished"}`), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(filepath.Join(shared, "old"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(shared, "old", "state.json"), []byte(`{"runId":"old","stages":[],"units":[]}`), 0o644); err != nil {
		t.Fatal(err)
	}
	all := scan([]string{first, second, filepath.Join(t.TempDir(), "missing")}, shared, time.Now())
	if len(all) != 3 || all[2].ID != "gone" || all[2].Worktree != "(worktree removed)" || all[2].Status != "finished" {
		t.Fatalf("shared ledger of a removed worktree not shown, or shadowed a worktree copy: %+v", all)
	}
	runs := all[:2]
	if len(runs) != 2 {
		t.Fatalf("got %d runs, want 2: %+v", len(runs), runs)
	}
	if runs[0].ID != "new" || runs[1].ID != "old" {
		t.Fatalf("runs not newest first: %s, %s", runs[0].ID, runs[1].ID)
	}
	old := runs[1]
	if old.Worktree != first || old.Status != "finished" || old.Aic != 113.9 || old.PolicyVersion != "1.2.0" || old.Mode != "produce" {
		t.Fatalf("old run not loaded from its own worktree: %+v", old)
	}
	if got := old.Units[0].Prepared.Delivered.NewlySupported[0].Name; got != "Card X" || old.Units[0].Landing.PR.Number != 3317 {
		t.Fatalf("unit delivery details lost: %+v", old.Units[0])
	}
	if len(old.Costs) != 1 || old.Costs[0].Model != "gpt-6-luna" {
		t.Fatalf("costs lost: %+v", old.Costs)
	}
	if runs[0].Status != "running" {
		t.Fatalf("freshly updated run without an outcome should be running, got %s", runs[0].Status)
	}
	review := runs[0].Stages[1]
	if review.Verdict != "changes_needed" || len(review.Findings) != 1 || review.Findings[0] != "wrong controller" {
		t.Fatalf("stage review verdict lost: %+v", review)
	}
	if v := runs[0].Units[0].Verdict; v == nil || v.Verdict != "changes_needed" || len(v.Findings) != 1 {
		t.Fatalf("unit final verdict lost: %+v", runs[0].Units[0])
	}
}

func TestRoutingAndReconciledUnitCosts(t *testing.T) {
	root := t.TempDir()
	const state = `{"runId":"adaptive","args":{"mode":"produce"},
		"stages":[{"unitIndex":1,"phase":"review_fix","escalatedFrom":"luna","requestedModel":"terra","routeReason":"Behavioral failure"}],
		"units":[{"index":0,"task":{"id":"g","taskType":"engine"},"status":"blocked"},
			{"index":1,"task":{"id":"g","taskType":"engine","routing":{"complexity":"simple","initialModel":"luna","reason":"Runtime passed"}},"status":"landed"}]}`
	writeRun(t, root, "adaptive", state, `{"runtimeAic":18,"reconciliation":"matched","groups":[
		{"unitIndex":0,"taskId":"g","observedAic":6},{"unitIndex":1,"taskId":"select-1","observedAic":1},
		{"unitIndex":1,"taskId":"g","phase":"implementation","observedAic":2},
		{"unitIndex":1,"taskId":"g","phase":"review","observedAic":4},
		{"unitIndex":1,"taskId":"g","phase":"review_fix","observedAic":5}]}`)
	read := func() Run {
		t.Helper()
		r, err := load(filepath.Join(root, ".cardwork", "workflows", "adaptive"), time.Now())
		if err != nil {
			t.Fatal(err)
		}
		return r
	}
	r := read()
	if route := r.Units[1].Task.Routing; route == nil || route.InitialModel != "luna" || route.Complexity != "simple" ||
		route.Reason != "Runtime passed" || r.Stages[0].EscalatedFrom != "luna" || r.Stages[0].RouteReason != "Behavioral failure" {
		t.Fatal("lost routing or escalation evidence")
	}
	if r.Units[1].Aic == nil || *r.Units[1].Aic != 12 || r.AicPerLanded == nil || *r.AicPerLanded != 18 {
		t.Fatal("unit cost must include selection and repairs; run rate also charges the blocked attempt")
	}
	writeRun(t, root, "adaptive", state, `{"reconciliation":"incomplete","groups":[{"unitIndex":1,"observedAic":2}]}`)
	if r := read(); r.AicPerLanded != nil || r.Units[1].Aic != nil {
		t.Fatal("incomplete accounting must not be displayed as a final cost")
	}
}

func TestStatusNeverInventsCompletion(t *testing.T) {
	for _, tc := range []struct {
		name string
		s    state
		idle time.Duration
		want string
	}{
		{"finished", state{Outcome: "scope_finished"}, time.Hour, "finished"},
		{"partial", state{Outcome: "partial"}, time.Hour, "partial"},
		{"error", state{Outcome: "error", Error: &runError{Message: "boom"}}, 0, "error"},
		{"error without outcome", state{Error: &runError{Message: "boom"}}, time.Hour, "error"},
		{"paused", state{Outcome: "paused_or_cancelled", Error: &runError{Cancelled: true}}, time.Hour, "paused"},
		{"cancelled without outcome", state{Error: &runError{Cancelled: true}}, time.Hour, "paused"},
		{"live", state{}, time.Minute, "running"},
		{"stale", state{}, staleAfter + time.Minute, "unknown"},
	} {
		if got, _ := status(tc.s, tc.idle); got != tc.want {
			t.Errorf("%s: got %s, want %s", tc.name, got, tc.want)
		}
	}
}

func TestProductionMeasuresLinkedDeliveriesAcrossRuns(t *testing.T) {
	root := t.TempDir()
	writeRun(t, root, "before", `{"policy":{"version":"v1"},"args":{"mode":"produce"},
			  "stages":[{"phase":"landing","taskId":"fix","startedAt":"2026-12-01T00:00:00Z","completedAt":"2026-12-01T01:00:00Z","outcome":"published"},
			            {"phase":"landing","taskId":"solo","completedAt":"2026-12-03T00:00:00Z","outcome":"published"}],
			  "units":[{"task":{"id":"fix","taskType":"engine","issue":8,"waitingCards":[
			      {"oracleId":"a","revision":"pa","worktree":"draft"},{"oracleId":"b","revision":"pb","worktree":"draft"},
			      {"oracleId":"c","revision":"pc","worktree":"draft"}]},
			      "status":"landed","worktree":"engine","landing":{"commit":"fix-sha","pr":{"number":1}}},
			    {"task":{"id":"solo","taskType":"card","followup":{"oracleId":"a","issue":8,"revision":"fix-sha","engineWorktree":"engine"}},
			      "claim":{"cards":[{"oracleId":"a","revision":"pa"}]},"status":"landed","landing":{"pr":{"number":2}},
			      "prepared":{"delivered":{"newlySupported":[{"oracleId":"a"}]}}}]}`,
		`{"reconciliation":"matched","runtimeActiveMs":12000,"runtimeAic":36}`)
	writeRun(t, root, "after", `{"policy":{"version":"v2"},"args":{"mode":"produce"},
			  "stages":[{"phase":"landing","taskId":"pair","startedAt":"2026-12-11T00:00:00Z","completedAt":"2026-12-11T01:00:00Z","outcome":"published"}],
			  "units":[{"task":{"id":"pair","taskType":"card","followups":[
			       {"oracleId":"b","issue":8,"revision":"fix-sha","engineWorktree":"engine","worktree":"draft","cardRevision":"pb"},
			       {"oracleId":"c","issue":8,"revision":"fix-sha","engineWorktree":"engine","worktree":"draft","cardRevision":"pc"}]},
			      "claim":{"cards":[{"oracleId":"b","revision":"pb"},{"oracleId":"c","revision":"pc"}]},
			      "status":"landed","landing":{"pr":{"number":3}},
			      "prepared":{"delivered":{"newlySupported":[{"oracleId":"b","commander":true},{"oracleId":"a","commander":true},{"oracleId":"d","commander":true}],
			        "existingSupportVerified":[{"oracleId":"x"}]}}},
			    {"task":{"taskType":"card"},"status":"ci_failed","landing":{"pr":{"number":4}},
			      "prepared":{"delivered":{"newlySupported":[{"oracleId":"c","commander":true}]}}}]}`,
		`{"reconciliation":"matched","runtimeActiveMs":2000,"runtimeAic":8}`)
	writeRun(t, root, "paused", `{"policy":{"version":"v2"},"args":{"mode":"produce"},"outcome":"paused_or_cancelled"}`,
		`{"reconciliation":"incomplete","runtimeActiveMs":1000,"runtimeAic":4}`)
	now := time.Date(2027, 1, 1, 0, 0, 0, 0, time.UTC)
	runs := scan([]string{root}, "", now)
	got := measureProduction(runs, now)
	if len(got) != 2 || got[0].New != 2 || got[0].Commander != 2 || got[0].CardBatches != 1 || got[0].MultiCardBatches != 1 || got[0].Verified != 1 ||
		got[0].PRs != 2 || !got[0].Incomplete || got[0].ActiveMs != 3000 || got[0].AIC != 12 {
		t.Fatalf("attempts, failed spend or distinct deliveries: %+v", got)
	}
	if got[1].SameRun != 1 || got[1].Mature != [3]int{0, 0, 1} || got[1].UnknownLegality != 1 || got[1].MultiCardBatches != 0 || got[1].AIC != 36 {
		t.Fatalf("legacy and cross-run conversion: %+v", got[1])
	}
	for i := range runs {
		if runs[i].ID == "after" {
			runs[i].Units[0].Task.Followups[0].Worktree = "different draft"
		}
	}
	if m := measureProduction(runs, now.AddDate(0, 0, -10))[1]; m.Recent != [3]int{0, 1, 0} || m.Mature != [3]int{} {
		t.Fatalf("unrelated attempt counted or unfinished observation mixed in: %+v", m)
	}
}

func TestCatalogListsRegisteredWorkflowsWithPrompts(t *testing.T) {
	if _, err := exec.LookPath("node"); err != nil {
		t.Skip("node is required to read the workflow catalog")
	}
	out, err := catalog(".")
	if err != nil {
		t.Fatal(err)
	}
	var workflows []struct {
		Name     string
		Examples []struct{ Prompt string }
	}
	if err := json.Unmarshal(out, &workflows); err != nil {
		t.Fatal(err)
	}
	prompts := map[string]string{}
	for _, w := range workflows {
		for _, e := range w.Examples {
			prompts[w.Name] = e.Prompt
			break
		}
	}
	want := map[string]string{
		"council4-production":        "Run the `council4-production` workflow with `{\"mode\":\"produce\",\"maxTasks\":20}`",
		"council4-production-report": "Run the `council4-production-report` workflow with `{\"runId\":\"<run id>\"}`",
		"council4-engine-triage":     "Run the `council4-engine-triage` workflow with `{}`",
	}
	if len(prompts) != len(want) {
		t.Fatalf("workflows = %v, want %v", prompts, want)
	}
	for name, prompt := range want {
		if prompts[name] != prompt {
			t.Errorf("%s first prompt = %q, want %q", name, prompts[name], prompt)
		}
	}
}
