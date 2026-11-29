package conventions

import (
	"testing"
	"time"

	"github.com/studoo-app/watchoo/internal/model"
)

func TestTallyWorkflowRuns(t *testing.T) {
	t0 := time.Date(2026, 11, 20, 10, 0, 0, 0, time.UTC)
	runs := []WorkflowRun{
		{Status: "in_progress", CreatedAt: t0.Add(3 * time.Hour)},                      // other, not finished
		{Status: "completed", Conclusion: "skipped", CreatedAt: t0.Add(2 * time.Hour)}, // other, does not decide
		{Status: "completed", Conclusion: "timed_out", CreatedAt: t0.Add(time.Hour)},   // most recent finished: failed
		{Status: "completed", Conclusion: "success", CreatedAt: t0},
		{Status: "completed", Conclusion: "cancelled", CreatedAt: t0},
		{Status: "completed", Conclusion: "startup_failure", CreatedAt: t0},
	}
	got := TallyWorkflowRuns(134, runs)
	want := model.RepositoryActions{Status: model.ActionsRead, Total: 134, Sampled: 6, Success: 1, Failure: 2,
		Cancelled: 1, Other: 2, LastRunAt: t0.Add(3 * time.Hour), LastFailed: true}
	if got != want {
		t.Errorf("tally = %+v, want %+v", got, want)
	}
	// The most recent finished run succeeded: not failed. A total below the runs read is raised.
	got = TallyWorkflowRuns(1, []WorkflowRun{{Status: "completed", Conclusion: "success", CreatedAt: t0},
		{Status: "completed", Conclusion: "failure", CreatedAt: t0.Add(-time.Hour)}})
	if got.LastFailed || got.Total != 2 || got.Success != 1 || got.Failure != 1 {
		t.Errorf("succeeded last = %+v", got)
	}
	if got := TallyWorkflowRuns(0, nil); got.Total != 0 || got.Sampled != 0 || !got.LastRunAt.IsZero() || got.LastFailed {
		t.Errorf("no run = %+v", got)
	}
}

func TestCheckTL7(t *testing.T) {
	t0 := time.Date(2026, 11, 20, 10, 0, 0, 0, time.UTC)
	conform := FileCheck{ID: CriterionTL6, Status: CriterionConform}
	missing := FileCheck{ID: CriterionTL6, Status: CriterionNonconform, Codes: []string{FileNotFound}}
	read := TallyWorkflowRuns(134, []WorkflowRun{{Status: "completed", Conclusion: "failure", CreatedAt: t0}})
	read.CheckedAt = t0.Add(time.Hour)

	l := CheckTL7(read, true, conform, true)
	if l.Status != LeadReview || len(l.Codes) != 1 || l.Codes[0] != LeadLastFailed || l.Counts[CountRuns] != 134 ||
		l.Counts[CountFailure] != 1 || !l.Dates[DateLastRun].Equal(t0) || !l.Dates[DateChecked].Equal(t0.Add(time.Hour)) {
		t.Errorf("failed last = %+v", l)
	}
	ok := TallyWorkflowRuns(3, []WorkflowRun{{Status: "completed", Conclusion: "success", CreatedAt: t0}})
	if l := CheckTL7(ok, true, conform, true); l.Status != LeadNone || len(l.Codes) != 0 {
		t.Errorf("all good = %+v", l)
	}
	empty := TallyWorkflowRuns(0, nil)
	if l := CheckTL7(empty, true, conform, true); l.Status != LeadReview || l.Codes[0] != LeadNoRuns || l.Counts[CountRuns] != 0 {
		t.Errorf("workflows without runs = %+v", l)
	}
	if l := CheckTL7(empty, true, missing, true); l.Status != LeadNotApplicable || l.Reason != UnknownNoWorkflow {
		t.Errorf("no workflow, no run = %+v", l)
	}
	for _, tc := range []struct {
		a      model.RepositoryActions
		found  bool
		api    bool
		reason string
	}{
		{read, true, false, UnknownNoAPI},
		{model.RepositoryActions{}, false, true, UnknownNotRead},
		{model.RepositoryActions{Status: model.ActionsUnavailable}, true, true, UnknownActionsUnavailable},
	} {
		if l := CheckTL7(tc.a, tc.found, conform, tc.api); l.Status != CriterionUnknown || l.Reason != tc.reason {
			t.Errorf("%s: %+v", tc.reason, l)
		}
	}
}
