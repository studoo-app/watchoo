package github

// Appels d'API sur les pull requests, les releases et les tags (V2 ; voir les règles communes en tête
// de repos.go). Les titres de PR, noms de release et logins ne sont jamais journalisés.

import (
	"context"
	"errors"
	"time"

	gogithub "github.com/google/go-github/v93/github"

	"github.com/studoo-app/watchoo/internal/i18n"
	"github.com/studoo-app/watchoo/internal/provider"
)

// Plafonds de pages des listes de la V2 (voir maxBranchPages).
const (
	maxPullPages    = provider.MaxPullRequests/PerPage + 1
	maxReleasePages = provider.MaxReleases/PerPage + 1
	maxTagPages     = provider.MaxTags/PerPage + 1
	maxReviewPages  = provider.MaxPullRequestReviews/PerPage + 1
)

// stopUpdatedBefore : raison d'arrêt de la liste des pull requests à la première PR modifiée avant
// PullRequestsOptions.UpdatedSince.
const stopUpdatedBefore = "PR plus ancienne"

// PullRequests implémente provider.Provider : GET /repos/{owner}/{name}/pulls?state=all&sort=updated
// &direction=desc&per_page=100&page=n (PullRequestsService.List), après provider.ValidateRepo.
//
//   - les PR sont parcourues dans l'ordre de l'API (modification la plus récente d'abord) ; si
//     opts.UpdatedSince n'est pas zéro, la liste s'arrête à la première PR dont updated_at (à la
//     seconde) est strictement antérieure à UpdatedSince tronqué à la seconde : elle et les suivantes
//     sont exclues, aucune page suivante n'est demandée ;
//   - limite effective : opts.Limit si 0 < Limit < provider.MaxPullRequests, sinon
//     provider.MaxPullRequests ;
//   - erreur enveloppant provider.ErrEmptyRepository (409) → liste vide non nil (GitHub répond
//     d'ailleurs 200 [] pour un dépôt vide).
//
// Conversion (toPullRequest) : Number = number ; Title = title ; State = state (« open » ou
// « closed ») ; MergedAt = merged_at ; Merged = merged, ou merged_at non nul (la liste de l'API ne
// donne pas le champ merged) ; Draft = draft ; Author = user.{login, id, avatar_url} ; URL = html_url ;
// BaseBranch = base.ref ; HeadBranch = head.ref ; Body = body (lu en mémoire par la synchro, jamais
// journalisé) ; MergeCommitSHA = merge_commit_sha, gardé seulement pour une PR fusionnée et un SHA
// complet (GitHub le remplit aussi pour une PR ouverte : commit de fusion d'essai) ; FromFork (phase
// 8.5) : base.repo absent → Unknown, head.repo null (fork supprimé) ou d'un autre id que base.repo →
// True, sinon False ; dates en UTC. Une PR sans numéro positif, d'état inconnu ou sans updated_at →
// p.unexpected.
func (p *Provider) PullRequests(ctx context.Context, owner, name string, opts provider.PullRequestsOptions) ([]provider.PullRequest, error) {
	if err := provider.ValidateRepo(owner, name); err != nil {
		return nil, err
	}
	op := i18n.T("provider.github.op.pulls", owner, name)
	limit := opts.Limit
	if limit <= 0 || limit > provider.MaxPullRequests {
		limit = provider.MaxPullRequests
	}
	since := opts.UpdatedSince.UTC().Truncate(time.Second)
	lo := &gogithub.PullRequestListOptions{
		State:       "all",
		Sort:        "updated",
		Direction:   "desc",
		ListOptions: gogithub.ListOptions{PerPage: PerPage, Page: 1},
	}

	pulls := make([]provider.PullRequest, 0)
	pages, stop := 0, stopLastPage
pagination:
	for {
		list, resp, err := p.client.PullRequests.List(ctx, owner, name, lo)
		pages++
		if err != nil {
			err = p.convertError(ctx, op, resp, err)
			if errors.Is(err, provider.ErrEmptyRepository) {
				p.logList(ctx, "pull requests listées", owner, name, pages, 0, stopEmpty)
				return make([]provider.PullRequest, 0), nil
			}
			return nil, err
		}
		for _, pr := range list {
			c, ok := toPullRequest(pr)
			if !ok {
				return nil, p.unexpected(op, resp)
			}
			if !opts.UpdatedSince.IsZero() && c.UpdatedAt.Before(since) {
				stop = stopUpdatedBefore
				break pagination
			}
			pulls = append(pulls, c)
			if len(pulls) >= limit {
				stop = stopLimit
				if limit == provider.MaxPullRequests {
					stop = stopCap
				}
				break pagination
			}
		}
		next, reason := nextPage(resp, lo.Page, pages, len(list), maxPullPages)
		if next == 0 {
			stop = reason
			break
		}
		lo.Page = next
	}
	p.logList(ctx, "pull requests listées", owner, name, pages, len(pulls), stop)
	return pulls, nil
}

// toPullRequest convertit une pull request de go-github ; false si elle est inexploitable.
func toPullRequest(pr *gogithub.PullRequest) (provider.PullRequest, bool) {
	if pr == nil || pr.GetNumber() <= 0 || pr.GetUpdatedAt().IsZero() {
		return provider.PullRequest{}, false
	}
	state := pr.GetState()
	if state != provider.PullRequestOpen && state != provider.PullRequestClosed {
		return provider.PullRequest{}, false
	}
	mergedAt := utc(pr.GetMergedAt())
	merged := pr.GetMerged() || !mergedAt.IsZero()
	mergeSHA := ""
	if sha := pr.GetMergeCommitSHA(); merged && provider.ValidateSHA(sha) == nil {
		mergeSHA = sha
	}
	return provider.PullRequest{
		Number:         pr.GetNumber(),
		Title:          pr.GetTitle(),
		State:          state,
		Merged:         merged,
		Draft:          pr.GetDraft(),
		Author:         toAccount(pr.GetUser()),
		URL:            pr.GetHTMLURL(),
		BaseBranch:     pr.GetBase().GetRef(),
		HeadBranch:     pr.GetHead().GetRef(),
		Body:           pr.GetBody(),
		MergeCommitSHA: mergeSHA,
		FromFork:       fromFork(pr),
		CreatedAt:      utc(pr.GetCreatedAt()),
		UpdatedAt:      utc(pr.GetUpdatedAt()),
		ClosedAt:       utc(pr.GetClosedAt()),
		MergedAt:       mergedAt,
	}, true
}

// fromFork dit si la PR vient d'un fork : Unknown sans dépôt de base identifié ; True si le dépôt de
// tête est null (fork supprimé) ou d'un autre identifiant ; Unknown si son identifiant manque.
func fromFork(pr *gogithub.PullRequest) provider.OptionalBool {
	baseID := pr.GetBase().GetRepo().GetID()
	if baseID <= 0 {
		return provider.Unknown
	}
	head := pr.GetHead().GetRepo()
	switch {
	case head == nil:
		return provider.True
	case head.GetID() <= 0:
		return provider.Unknown
	}
	return provider.KnownBool(head.GetID() != baseID)
}

// PullRequestReviews implémente provider.Provider : GET /repos/{owner}/{name}/pulls/{number}/reviews
// ?per_page=100&page=n (PullRequestsService.ListReviews), après provider.ValidateRepo et
// provider.ValidateNumber, toutes les pages, au plus provider.MaxPullRequestReviews, dans l'ordre de
// l'API (chronologique). Le cache ETag du transport s'applique (une réponse 304 ne consomme pas de
// quota).
//
// Conversion : ID = id ; Reviewer = user.{login, id, avatar_url} (user null, compte supprimé : valeur
// zéro) ; State = state ; SubmittedAt = submitted_at (absent pour PENDING : zéro). Le corps (body) n'est
// jamais lu. Une relecture sans identifiant positif ou sans état → p.unexpected.
func (p *Provider) PullRequestReviews(ctx context.Context, owner, name string, number int) ([]provider.PullRequestReview, error) {
	if err := provider.ValidateRepo(owner, name); err != nil {
		return nil, err
	}
	if err := provider.ValidateNumber(number); err != nil {
		return nil, err
	}
	op := i18n.T("provider.github.op.reviews", number, owner, name)
	lo := &gogithub.ListOptions{PerPage: PerPage, Page: 1}
	reviews := make([]provider.PullRequestReview, 0)
	pages, stop := 0, stopLastPage
pagination:
	for {
		list, resp, err := p.client.PullRequests.ListReviews(ctx, owner, name, number, lo)
		pages++
		if err != nil {
			return nil, p.convertError(ctx, op, resp, err)
		}
		for _, r := range list {
			if r == nil || r.GetID() <= 0 || r.GetState() == "" {
				return nil, p.unexpected(op, resp)
			}
			reviews = append(reviews, provider.PullRequestReview{
				ID:          r.GetID(),
				Reviewer:    toAccount(r.GetUser()),
				State:       r.GetState(),
				SubmittedAt: utc(r.GetSubmittedAt()),
			})
			if len(reviews) >= provider.MaxPullRequestReviews {
				stop = stopCap
				break pagination
			}
		}
		next, reason := nextPage(resp, lo.Page, pages, len(list), maxReviewPages)
		if next == 0 {
			stop = reason
			break
		}
		lo.Page = next
	}
	p.logList(ctx, "relectures listées", owner, name, pages, len(reviews), stop)
	return reviews, nil
}

// toAccount convertit le compte d'un auteur (nil : compte inconnu, valeur zéro).
func toAccount(u *gogithub.User) provider.Account {
	return provider.Account{Login: u.GetLogin(), ID: u.GetID(), AvatarURL: u.GetAvatarURL()}
}

// Releases implémente provider.Provider : GET /repos/{owner}/{name}/releases?per_page=100&page=n
// (RepositoriesService.ListReleases), toutes les pages, au plus provider.MaxReleases, dans l'ordre de
// l'API (la plus récente d'abord). 409 (dépôt vide) → liste vide non nil.
//
// Conversion : ID = id ; TagName = tag_name ; Name = name ; Draft = draft ; Prerelease = prerelease ;
// Author = author.{login, id, avatar_url} ; URL = html_url ; CreatedAt = created_at ; PublishedAt =
// published_at (null pour un brouillon : zéro). Une release sans identifiant positif ou sans tag →
// p.unexpected.
func (p *Provider) Releases(ctx context.Context, owner, name string) ([]provider.Release, error) {
	if err := provider.ValidateRepo(owner, name); err != nil {
		return nil, err
	}
	op := i18n.T("provider.github.op.releases", owner, name)
	lo := &gogithub.ListOptions{PerPage: PerPage, Page: 1}
	releases := make([]provider.Release, 0)
	pages, stop := 0, stopLastPage
pagination:
	for {
		list, resp, err := p.client.Repositories.ListReleases(ctx, owner, name, lo)
		pages++
		if err != nil {
			err = p.convertError(ctx, op, resp, err)
			if errors.Is(err, provider.ErrEmptyRepository) {
				p.logList(ctx, "releases listées", owner, name, pages, 0, stopEmpty)
				return make([]provider.Release, 0), nil
			}
			return nil, err
		}
		for _, r := range list {
			if r == nil || r.GetID() <= 0 || r.GetTagName() == "" {
				return nil, p.unexpected(op, resp)
			}
			releases = append(releases, provider.Release{
				ID:          r.GetID(),
				TagName:     r.GetTagName(),
				Name:        r.GetName(),
				Draft:       r.GetDraft(),
				Prerelease:  r.GetPrerelease(),
				Author:      toAccount(r.GetAuthor()),
				URL:         r.GetHTMLURL(),
				CreatedAt:   utc(r.GetCreatedAt()),
				PublishedAt: utc(r.GetPublishedAt()),
			})
			if len(releases) >= provider.MaxReleases {
				stop = stopCap
				break pagination
			}
		}
		next, reason := nextPage(resp, lo.Page, pages, len(list), maxReleasePages)
		if next == 0 {
			stop = reason
			break
		}
		lo.Page = next
	}
	p.logList(ctx, "releases listées", owner, name, pages, len(releases), stop)
	return releases, nil
}

// Tags implémente provider.Provider : GET /repos/{owner}/{name}/tags?per_page=100&page=n
// (RepositoriesService.ListTags), toutes les pages, au plus provider.MaxTags, dans l'ordre de l'API.
// 409 (dépôt vide) → liste vide non nil.
//
// Conversion : Name = name ; SHA = commit.sha. Un tag sans nom ou dont le SHA n'est pas un SHA complet
// (provider.ValidateSHA) → p.unexpected.
func (p *Provider) Tags(ctx context.Context, owner, name string) ([]provider.Tag, error) {
	if err := provider.ValidateRepo(owner, name); err != nil {
		return nil, err
	}
	op := i18n.T("provider.github.op.tags", owner, name)
	lo := &gogithub.ListOptions{PerPage: PerPage, Page: 1}
	tags := make([]provider.Tag, 0)
	pages, stop := 0, stopLastPage
pagination:
	for {
		list, resp, err := p.client.Repositories.ListTags(ctx, owner, name, lo)
		pages++
		if err != nil {
			err = p.convertError(ctx, op, resp, err)
			if errors.Is(err, provider.ErrEmptyRepository) {
				p.logList(ctx, "tags listés", owner, name, pages, 0, stopEmpty)
				return make([]provider.Tag, 0), nil
			}
			return nil, err
		}
		for _, t := range list {
			sha := t.GetCommit().GetSHA()
			if t.GetName() == "" || provider.ValidateSHA(sha) != nil {
				return nil, p.unexpected(op, resp)
			}
			tags = append(tags, provider.Tag{Name: t.GetName(), SHA: sha})
			if len(tags) >= provider.MaxTags {
				stop = stopCap
				break pagination
			}
		}
		next, reason := nextPage(resp, lo.Page, pages, len(list), maxTagPages)
		if next == 0 {
			stop = reason
			break
		}
		lo.Page = next
	}
	p.logList(ctx, "tags listés", owner, name, pages, len(tags), stop)
	return tags, nil
}

// WorkflowRuns implémente provider.Provider : GET /repos/{owner}/{name}/actions/runs?per_page=100
// (ActionsService.ListRepositoryWorkflowRuns), après provider.ValidateRepo, une seule page (les
// provider.MaxWorkflowRuns plus récentes). Le cache ETag du transport s'applique (une réponse 304 ne
// consomme pas de quota).
//
// Conversion : Total = total_count ; pour chaque exécution, Status = status, Conclusion = conclusion,
// CreatedAt = created_at. L'acteur, la branche, le commit, l'événement, le nom du workflow et l'URL ne
// sont jamais lus. Un total négatif → p.unexpected.
func (p *Provider) WorkflowRuns(ctx context.Context, owner, name string) (provider.WorkflowRuns, error) {
	if err := provider.ValidateRepo(owner, name); err != nil {
		return provider.WorkflowRuns{}, err
	}
	op := i18n.T("provider.github.op.workflow_runs", owner, name)
	opts := &gogithub.ListWorkflowRunsOptions{ListOptions: gogithub.ListOptions{PerPage: provider.MaxWorkflowRuns, Page: 1}}
	list, resp, err := p.client.Actions.ListRepositoryWorkflowRuns(ctx, owner, name, opts)
	if err != nil {
		return provider.WorkflowRuns{}, p.convertError(ctx, op, resp, err)
	}
	if list == nil || list.GetTotalCount() < 0 {
		return provider.WorkflowRuns{}, p.unexpected(op, resp)
	}
	out := provider.WorkflowRuns{Total: list.GetTotalCount(), Runs: make([]provider.WorkflowRun, 0, len(list.WorkflowRuns))}
	for _, r := range list.WorkflowRuns {
		if r == nil || len(out.Runs) >= provider.MaxWorkflowRuns {
			continue
		}
		out.Runs = append(out.Runs, provider.WorkflowRun{Status: r.GetStatus(), Conclusion: r.GetConclusion(),
			CreatedAt: utc(r.GetCreatedAt())})
	}
	p.logList(ctx, "exécutions GitHub Actions listées", owner, name, 1, len(out.Runs), stopLastPage)
	return out, nil
}
