package conventions

// Exécutions GitHub Actions (TL7, phase 8.8) : la synchro lit en mode API la première page de
// GET /actions/runs (TallyWorkflowRuns la réduit à des compteurs), le rapport en tire une piste (CheckTL7).
// Rien n'est attribué à une personne ; ni acteur, ni branche, ni commit, ni nom de workflow.

import (
	"time"

	"github.com/studoo-app/watchoo/internal/model"
)

// CriterionTL7 est la piste des exécutions GitHub Actions.
const CriterionTL7 = "TL7"

// Codes de TL7 (clés --json, catalogue i18n).
const (
	LeadNoRuns     = "no_runs"     // TL6 conforme, mais aucune exécution enregistrée
	LeadLastFailed = "last_failed" // la plus récente exécution terminée a échoué
)

// Raisons propres à TL7 (clés --json).
const (
	UnknownActionsUnavailable = "actions_unavailable" // 404 ou 403 : Actions désactivé ou non visible pour le compte
	UnknownNotRead            = "not_read"            // exécutions jamais lues (aucune synchro en mode API depuis)
	UnknownNoWorkflow         = "no_workflow"         // ni workflow (TL6) ni exécution (état LeadNotApplicable)
)

// Compteurs et dates de TL7 (clés --json).
const (
	CountRuns      = "runs"      // nombre d'exécutions enregistrées par la forge
	CountSampled   = "sampled"   // exécutions lues (au plus 100, les plus récentes)
	CountSuccess   = "success"   // parmi elles : réussies
	CountFailure   = "failure"   // échouées (failure, timed_out, startup_failure)
	CountCancelled = "cancelled" // annulées
	CountOther     = "other"     // ignorées, neutres, action requise, en cours
	DateLastRun    = "last_run"  // création de la plus récente exécution
	DateChecked    = "checked"   // date de la lecture
)

// WorkflowRun est une exécution lue par la synchro (état, conclusion, création).
type WorkflowRun struct {
	Status     string
	Conclusion string
	CreatedAt  time.Time
}

// runFailed indique une conclusion d'échec.
func runFailed(conclusion string) bool {
	return conclusion == "failure" || conclusion == "timed_out" || conclusion == "startup_failure"
}

// TallyWorkflowRuns réduit les exécutions lues (la plus récente d'abord) à des compteurs : total est le
// nombre donné par la forge, au moins len(runs). LastFailed : la plus récente exécution terminée, hors
// exécutions ignorées ou neutres, a échoué. Fonction pure ; RepoID et CheckedAt sont laissés à l'appelant.
func TallyWorkflowRuns(total int, runs []WorkflowRun) model.RepositoryActions {
	a := model.RepositoryActions{Status: model.ActionsRead, Total: max(total, len(runs)), Sampled: len(runs)}
	decided := false
	for _, r := range runs {
		if r.CreatedAt.After(a.LastRunAt) {
			a.LastRunAt = r.CreatedAt.UTC()
		}
		switch {
		case r.Status != "completed":
			a.Other++
			continue
		case r.Conclusion == "success":
			a.Success++
		case runFailed(r.Conclusion):
			a.Failure++
		case r.Conclusion == "cancelled":
			a.Cancelled++
		default:
			a.Other++
			continue // ignorée, neutre… : ne décide pas de la dernière issue
		}
		if !decided {
			a.LastFailed, decided = runFailed(r.Conclusion), true
		}
	}
	return a
}

// CheckTL7 renvoie la piste TL7 d'un dépôt : a sont les exécutions lues (found faux si jamais lues), tl6 le
// critère TL6 de la tête, api vrai si le dépôt est lu par l'API. Sans API : inconnue (no_api) ; jamais lue :
// inconnue (not_read) ; Actions indisponible : inconnue (actions_unavailable). Aucune exécution ni workflow :
// sans objet (no_workflow). À relire : no_runs (TL6 conforme sans exécution), last_failed.
func CheckTL7(a model.RepositoryActions, found bool, tl6 FileCheck, api bool) LeadCheck {
	switch {
	case !api:
		return unknownLead(CriterionTL7, UnknownNoAPI)
	case !found:
		return unknownLead(CriterionTL7, UnknownNotRead)
	case a.Status == model.ActionsUnavailable:
		return unknownLead(CriterionTL7, UnknownActionsUnavailable)
	}
	l := newLead(CriterionTL7)
	l.counts[CountRuns], l.counts[CountSampled] = a.Total, a.Sampled
	l.counts[CountSuccess], l.counts[CountFailure] = a.Success, a.Failure
	l.counts[CountCancelled], l.counts[CountOther] = a.Cancelled, a.Other
	if a.Total == 0 && tl6.Status != CriterionConform {
		lc := l.done()
		lc.Status, lc.Reason = LeadNotApplicable, UnknownNoWorkflow
		lc.Dates = map[string]time.Time{DateChecked: a.CheckedAt}
		return lc
	}
	if a.Total == 0 {
		l.add(LeadNoRuns)
	}
	if a.LastFailed {
		l.add(LeadLastFailed)
	}
	lc := l.done()
	lc.Dates = map[string]time.Time{DateChecked: a.CheckedAt}
	if !a.LastRunAt.IsZero() {
		lc.Dates[DateLastRun] = a.LastRunAt
	}
	return lc
}
