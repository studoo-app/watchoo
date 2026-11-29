package sync_test

// Conventions, phase 8.8 (TL7): GitHub Actions runs read after the sync write, only with the conventions
// on and in API mode, one request per repository and per sync, reduced to counters; Actions disabled is
// recorded as unavailable; a failure never fails the repository.

import (
	"fmt"
	"testing"
	"time"

	"github.com/studoo-app/watchoo/internal/model"
	"github.com/studoo-app/watchoo/internal/provider"
	"github.com/studoo-app/watchoo/internal/provider/providertest"
)

// actionsOf returns the runs read for the repository repoID; false if never read.
func (e *env) actionsOf(repoID int64) (model.RepositoryActions, bool) {
	e.t.Helper()
	all, err := e.st.RepositoryActions(e.t.Context(), repoID)
	if err != nil {
		e.t.Fatalf("RepositoryActions: %v", err)
	}
	a, ok := all[repoID]
	return a, ok
}

func TestWorkflowRunsRead(t *testing.T) {
	e := newEnv(t, withConventions())
	repo := e.addRepo(1, "projet")
	e.fake.AppendCommits(1, "main", 1, epoch, time.Hour)
	e.fake.SetWorkflowRuns(1, 134,
		provider.WorkflowRun{Status: "completed", Conclusion: "failure", CreatedAt: epoch.Add(3 * time.Hour)},
		provider.WorkflowRun{Status: "completed", Conclusion: "success", CreatedAt: epoch.Add(2 * time.Hour)},
		provider.WorkflowRun{Status: "queued", CreatedAt: epoch.Add(time.Hour)},
	)
	if r := e.syncOK(repo.ID); len(r.Warnings) != 0 {
		t.Errorf("warnings: %q", r.Warnings)
	}
	if n := e.fake.Calls(providertest.MethodWorkflowRuns); n != 1 {
		t.Errorf("%d workflow run requests, want 1", n)
	}
	a, ok := e.actionsOf(repo.ID)
	if !ok || a.Status != model.ActionsRead || a.Total != 134 || a.Sampled != 3 || a.Success != 1 || a.Failure != 1 ||
		a.Other != 1 || !a.LastFailed || !a.LastRunAt.Equal(epoch.Add(3*time.Hour)) || a.CheckedAt.IsZero() {
		t.Errorf("runs = %+v (read %v)", a, ok)
	}
	// Each sync reads again (the ETag cache of the client makes an unchanged page free).
	e.fake.SetWorkflowRuns(1, 135, provider.WorkflowRun{Status: "completed", Conclusion: "success", CreatedAt: epoch.Add(4 * time.Hour)})
	e.syncOK(repo.ID)
	if a, _ := e.actionsOf(repo.ID); a.Total != 135 || a.LastFailed {
		t.Errorf("second read = %+v", a)
	}

	// Actions disabled (404): unavailable, counters at zero.
	e.fake.SetError(providertest.MethodWorkflowRuns, fmt.Errorf("disabled: %w", provider.ErrNotFound))
	e.syncOK(repo.ID)
	if a, _ := e.actionsOf(repo.ID); a.Status != model.ActionsUnavailable || a.Total != 0 {
		t.Errorf("Actions disabled = %+v", a)
	}
	// Any other error: the previous read stays, the sync succeeds.
	e.fake.SetError(providertest.MethodWorkflowRuns, fmt.Errorf("boom: %w", provider.ErrUnavailable))
	if r := e.syncOK(repo.ID); len(r.Warnings) != 0 {
		t.Errorf("warnings: %q", r.Warnings)
	}
	if a, _ := e.actionsOf(repo.ID); a.Status != model.ActionsUnavailable {
		t.Errorf("after an error = %+v", a)
	}
}

// Conventions off, or a source without Actions (local clone): no request, nothing written.
func TestWorkflowRunsSkipped(t *testing.T) {
	off := newEnv(t)
	repo := off.addRepo(1, "projet")
	off.fake.AppendCommits(1, "main", 1, epoch, time.Hour)
	off.syncOK(repo.ID)
	if n := off.fake.Calls(providertest.MethodWorkflowRuns); n != 0 {
		t.Errorf("conventions off: %d requests", n)
	}
	if _, ok := off.actionsOf(repo.ID); ok {
		t.Error("conventions off: runs written")
	}

	e := newEnv(t, withConventions())
	repo = e.addRepo(1, "projet")
	e.fake.AppendCommits(1, "main", 1, epoch, time.Hour)
	e.fake.SetError(providertest.MethodWorkflowRuns, fmt.Errorf("no Actions: %w", provider.ErrUnsupported))
	e.syncOK(repo.ID)
	if _, ok := e.actionsOf(repo.ID); ok {
		t.Error("unsupported source: runs written")
	}
}
