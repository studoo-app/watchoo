package sync

// Exécutions GitHub Actions (TL7 des conventions, phase 8.8) : après l'écriture de la synchro, une requête
// GET /actions/runs (une page de 100, cache ETag du transport) réduite en mémoire à des compteurs
// (conventions.TallyWorkflowRuns). Ni l'acteur, ni la branche, ni le commit, ni le nom du workflow ne sont
// gardés ou journalisés.

import (
	"context"
	"errors"

	"github.com/studoo-app/watchoo/internal/conventions"
	"github.com/studoo-app/watchoo/internal/model"
	"github.com/studoo-app/watchoo/internal/provider"
)

// updateWorkflowRuns lit les exécutions GitHub Actions du dépôt, seulement si les conventions sont
// activées et en mode API, et pas quand le quota restant passe sous QuotaReservePercent (lues à une synchro
// suivante). 404 ou 403 (Actions désactivé ou non visible) : enregistré comme indisponible. Un quota épuisé
// arrête aussi les dépôts suivants (h). Toute autre erreur, de la forge comme de la base, n'est journalisée
// qu'en Debug : la synchro du dépôt réussit toujours, la lecture précédente reste.
func (e *Engine) updateWorkflowRuns(ctx context.Context, s *repoSync, h *halt, src Source, repo model.Repository) {
	if !e.cfg.Conventions.Enabled || src.Kind != SourceAPI || ctx.Err() != nil {
		return
	}
	if _, _, halted := h.get(); halted {
		return
	}
	if rl, ok := s.prov.LastRateLimit(); ok && QuotaLow(rl, e.now()) {
		e.logger.Debug("exécutions GitHub Actions non demandées : quota bas", "repo", s.full)
		return
	}
	a := model.RepositoryActions{Status: model.ActionsUnavailable}
	runs, err := s.prov.WorkflowRuns(ctx, s.owner, s.name)
	switch {
	case err == nil:
		list := make([]conventions.WorkflowRun, 0, len(runs.Runs))
		for _, r := range runs.Runs {
			list = append(list, conventions.WorkflowRun{Status: r.Status, Conclusion: r.Conclusion, CreatedAt: r.CreatedAt})
		}
		a = conventions.TallyWorkflowRuns(runs.Total, list)
	case ctx.Err() != nil, errors.Is(err, provider.ErrUnsupported):
		return
	case errors.Is(err, provider.ErrNotFound), errors.Is(err, provider.ErrForbidden):
		// Actions désactivé ou non visible pour le compte : compteurs à zéro.
	default:
		if rle, ok := errors.AsType[*provider.RateLimitError](err); ok {
			h.set(rateLimitResume(rle, e.now()), DeferQuotaExhausted)
			e.logger.Info("exécutions GitHub Actions non lues : quota épuisé", "repo", s.full)
			return
		}
		e.logger.Debug("exécutions GitHub Actions non lues", "repo", s.full, "erreur", errorMessage(err))
		return
	}
	a.RepoID, a.CheckedAt = repo.ID, e.now().UTC()
	if err := e.store.SaveRepositoryActions(ctx, a); err != nil {
		e.logger.Debug("exécutions GitHub Actions non enregistrées", "repo", s.full, "erreur", errorMessage(err))
		return
	}
	e.logger.Debug("exécutions GitHub Actions lues", "repo", s.full, "etat", a.Status, "total", a.Total)
}
