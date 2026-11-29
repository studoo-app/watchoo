package githubtest

// GitHub Actions runs (phase 8.8, TL7 of the conventions):
//
//   - GET …/actions/runs?per_page: {"total_count", "workflow_runs": [...]}, the runs of SetWorkflowRuns
//     (most recent first), at most per_page (default 30, at most 100), first page only. Each run also
//     carries personal and repository data (actor, branch, commit message, workflow name, URL) that the
//     client must never keep. DisableActions → 404, like a repository whose Actions are disabled.

import (
	"net/http"
	"net/url"
	"strconv"
	"time"
)

// WorkflowRun is a simulated GitHub Actions run.
type WorkflowRun struct {
	ID         int64     // identifier (> 0)
	Status     string    // queued, in_progress, completed…
	Conclusion string    // success, failure, cancelled…; empty = null (not finished)
	CreatedAt  time.Time // creation
	Actor      string    // actor's login (never kept by the client)
	Branch     string    // head branch (never kept by the client)
	Message    string    // head commit message (never kept by the client)
}

// workflowRunJSON is the JSON form of a run.
type workflowRunJSON struct {
	ID          int64          `json:"id"`
	Name        string         `json:"name"`
	HeadBranch  string         `json:"head_branch"`
	Status      string         `json:"status"`
	Conclusion  *string        `json:"conclusion"`
	CreatedAt   string         `json:"created_at"`
	HTMLURL     string         `json:"html_url"`
	Actor       map[string]any `json:"actor"`
	HeadCommit  map[string]any `json:"head_commit"`
	DisplayName string         `json:"display_title"`
}

// SetWorkflowRuns replaces the GitHub Actions runs of the repository repoID: total is the served
// total_count (at least len(runs)), runs the most recent first. Dates converted to UTC and truncated to
// the second. Identifier <= 0, total < len(runs) or unknown repository: t.Fatalf.
func (s *Server) SetWorkflowRuns(repoID int64, total int, runs ...WorkflowRun) {
	s.tb.Helper()
	s.mu.Lock()
	defer s.mu.Unlock()
	repo := s.repoLocked("SetWorkflowRuns", repoID)
	if total < len(runs) {
		s.fatalf("SetWorkflowRuns: total %d below %d runs", total, len(runs))
	}
	out := make([]WorkflowRun, 0, len(runs))
	for _, r := range runs {
		if r.ID <= 0 {
			s.fatalf("SetWorkflowRuns: invalid run %d", r.ID)
		}
		r.CreatedAt = utcSecond(r.CreatedAt)
		out = append(out, r)
	}
	repo.runs, repo.runTotal, repo.noActions = out, total, false
}

// DisableActions makes GET …/actions/runs of the repository repoID answer 404 (Actions disabled).
func (s *Server) DisableActions(repoID int64) {
	s.tb.Helper()
	s.mu.Lock()
	defer s.mu.Unlock()
	s.repoLocked("DisableActions", repoID).noActions = true
}

// workflowRunsReply serves GET …/actions/runs.
func (s *Server) workflowRunsReply(repo *repoState, q url.Values, now time.Time) reply {
	if repo.noActions {
		return s.notFound(now)
	}
	per := 30
	if v, err := strconv.Atoi(q.Get("per_page")); err == nil && v > 0 {
		per = min(v, 100)
	}
	items := make([]workflowRunJSON, 0, min(per, len(repo.runs)))
	for _, r := range repo.runs[:min(per, len(repo.runs))] {
		var concl *string
		if r.Conclusion != "" {
			c := r.Conclusion
			concl = &c
		}
		items = append(items, workflowRunJSON{
			ID: r.ID, Name: "CI secret workflow", HeadBranch: r.Branch, Status: r.Status, Conclusion: concl,
			CreatedAt: r.CreatedAt.Format(time.RFC3339), HTMLURL: "https://github.com/" + repo.Owner + "/" + repo.Name + "/actions/runs/" + strconv.FormatInt(r.ID, 10),
			Actor:       map[string]any{"login": r.Actor, "id": 1},
			HeadCommit:  map[string]any{"message": r.Message},
			DisplayName: r.Message,
		})
	}
	return s.jsonReply(now, http.StatusOK, map[string]any{"total_count": repo.runTotal, "workflow_runs": items})
}
