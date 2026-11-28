package web

// Contributeurs « /contributors » (documentation/fr/06-interface-web.md, page 3). PROPRIÉTAIRE : agent
// contributors+settings (ce fichier, templates/contributors.html, contributors_test.go).
//
// La page montre le classement global des auteurs (store.ContributorRanking), complété par leurs
// commits par dépôt (store.ContributorRepoBreakdown, regroupé ici par contributeur). Les chiffres
// viennent tous du store ; ce fichier ne fait que les rassembler pour l'affichage.
//
// La page complète porte aussi le graphique d'activité par contributeur (buildContributorChart,
// charts.go : commits par semaine des plus actifs sur activity.ContributorWeeks semaines), hors du
// fragment : à la fin d'une synchro, static/app.js relit la page et en extrait les données.
//
// Vie privée : le nom affiché est Contributor.DisplayName (nom, sinon login GitHub) ; aucun e-mail
// n'est lu ni affiché. L'avatar (template « avatar ») n'est chargé que depuis
// avatars.githubusercontent.com, sans Referer et en différé ; sinon, l'initiale du nom.

import (
	"cmp"
	"net/http"
	"slices"
	"strings"

	"github.com/studoo-app/watchoo/internal/activity"
	"github.com/studoo-app/watchoo/internal/diagnostic"
	"github.com/studoo-app/watchoo/internal/model"
	"github.com/studoo-app/watchoo/internal/store"
)

// contributorsSearchID est l'identifiant du champ de recherche : une requête HTMX qu'il déclenche met
// à jour l'adresse du navigateur (HX-Push-Url).
const contributorsSearchID = "contributors-q"

// contributorsView est le Content de la page des contributeurs et de son fragment.
type contributorsView struct {
	Rows         []contributorRow // lignes affichées : celles qui passent la recherche Query
	Total        int              // nombre de contributeurs du classement, avant la recherche
	Query        string           // texte cherché dans le nom affiché et le login (?q=) ; vide = tous
	TotalCommits int              // somme des commits du classement (part de chacun)
	Repos        int              // nombre de dépôts distincts où au moins un auteur est connu
	// Chart : graphique d'activité par contributeur (page complète seulement, pas le fragment).
	Chart contributorChart
	// Diagnostic : le diagnostic est activé ; chaque ligne porte alors son score IA (1.6.0).
	Diagnostic bool
}

// contributorRow est une ligne du classement : statistiques globales et détail par dépôt.
type contributorRow struct {
	store.ContributorStats
	Rank  int                          // rang (1 = le plus de commits)
	Repos []store.ContributorRepoStats // ses commits par dépôt, du plus grand nombre au plus petit
	// Accounts : comptes rattachés à ce contributeur principal (1.9.0), comptés avec lui ; vide si aucun.
	Accounts []store.AttachedAccount
	// Diag : score IA et pistes par niveau (1.6.0, diagnostic activé ; zéro sans piste).
	Diag diagnostic.Summary
}

// ShowLogin indique s'il faut afficher le login GitHub à côté du nom (il existe et n'est pas déjà le
// nom affiché).
func (c contributorRow) ShowLogin() bool {
	return c.ProviderLogin != "" && c.ProviderLogin != c.DisplayName()
}

// buildContributorRows rassemble le classement et le détail par dépôt : une ligne par contributeur du
// classement, dans l'ordre du classement, avec ses dépôts triés par commits décroissants, puis
// dernier commit le plus récent, puis nom affiché. Les lignes du détail dont le contributeur n'est
// pas dans le classement sont ignorées. Fonction pure.
func buildContributorRows(ranking []store.ContributorStats, breakdown []store.ContributorRepoStats) []contributorRow {
	byContributor := make(map[int64][]store.ContributorRepoStats, len(ranking))
	for _, b := range breakdown {
		byContributor[b.ContributorID] = append(byContributor[b.ContributorID], b)
	}
	rows := make([]contributorRow, 0, len(ranking))
	for i, st := range ranking {
		repos := byContributor[st.ID]
		slices.SortStableFunc(repos, func(a, b store.ContributorRepoStats) int {
			if c := cmp.Compare(b.Commits, a.Commits); c != 0 {
				return c
			}
			if c := b.LastCommitAt.Compare(a.LastCommitAt); c != 0 {
				return c
			}
			return cmp.Compare(a.RepoDisplayName(), b.RepoDisplayName())
		})
		rows = append(rows, contributorRow{ContributorStats: st, Rank: i + 1, Repos: repos})
	}
	return rows
}

// Matches indique si la ligne passe la recherche q : q, sans tenir compte de la casse, est contenu
// dans le nom affiché, le nom des commits ou le login GitHub du contributeur ou de l'un de ses comptes
// rattachés (1.9.0). Une recherche vide laisse tout passer.
func (c contributorRow) Matches(q string) bool {
	if q == "" {
		return true
	}
	q = strings.ToLower(q)
	if contributorMatches(c.Contributor, q) {
		return true
	}
	for _, a := range c.Accounts {
		if contributorMatches(a.Contributor, q) {
			return true
		}
	}
	return false
}

// contributorMatches indique si q (en minuscules) est contenu dans le nom affiché, le nom des commits
// ou le login de c.
func contributorMatches(c model.Contributor, q string) bool {
	for _, s := range []string{c.DisplayName(), c.Name, c.ProviderLogin} {
		if s != "" && strings.Contains(strings.ToLower(s), q) {
			return true
		}
	}
	return false
}

// filterContributorRows renvoie les lignes de rows qui passent la recherche q, dans le même ordre
// (rangs du classement global conservés). Fonction pure.
func filterContributorRows(rows []contributorRow, q string) []contributorRow {
	if q == "" {
		return rows
	}
	out := make([]contributorRow, 0, len(rows))
	for _, row := range rows {
		if row.Matches(q) {
			out = append(out, row)
		}
	}
	return out
}

// SearchPath renvoie l'adresse de « /contributors » avec la recherche (barre d'adresse, favori).
func (v contributorsView) SearchPath() string {
	u, err := withQuery("/contributors", "q", v.Query)
	if err != nil {
		return "/contributors"
	}
	return u
}

// FragmentPath renvoie l'adresse du fragment « contributors-table » avec la recherche (rafraîchissement
// de fin de synchro).
func (v contributorsView) FragmentPath() string {
	const base = "/fragments/contributors"
	u, err := withQuery(base, "q", v.Query)
	if err != nil {
		return base
	}
	return u
}

// contributorsData lit la base et construit le Content de la page ; withChart ajoute le graphique.
// Les compteurs, la part de chacun, le score IA et le graphique portent sur tout le classement ; la
// recherche ?q= ne fait que restreindre les lignes affichées.
func (s *server) contributorsData(r *http.Request, withChart bool) (contributorsView, error) {
	ctx := r.Context()
	ranking, err := s.store.ContributorRanking(ctx, store.ContributorFilter{})
	if err != nil {
		return contributorsView{}, err
	}
	breakdown, err := s.store.ContributorRepoBreakdown(ctx)
	if err != nil {
		return contributorsView{}, err
	}
	v := contributorsView{Rows: buildContributorRows(ranking, breakdown)}
	accounts, err := s.store.AttachedAccounts(ctx)
	if err != nil {
		return contributorsView{}, err
	}
	for i := range v.Rows {
		v.Rows[i].Accounts = accounts[v.Rows[i].ID]
	}
	repos := make(map[int64]bool)
	for _, row := range v.Rows {
		v.TotalCommits += row.Commits
		for _, b := range row.Repos {
			repos[b.RepoID] = true
		}
	}
	v.Repos = len(repos)
	if err := s.contributorScores(r, &v); err != nil {
		return contributorsView{}, err
	}
	v.Total = len(v.Rows)
	v.Query = queryValue(r, "q")
	v.Rows = filterContributorRows(v.Rows, v.Query)
	if withChart {
		now := s.now()
		times, err := s.store.AuthorCommitTimes(ctx, 0, activity.WeeksStart(now, activity.ContributorWeeks, s.loc))
		if err != nil {
			return contributorsView{}, err
		}
		v.Chart = buildContributorChart(s.tr(r), ranking, times, now, activity.ContributorWeeks, contributorChartTop, s.loc)
	}
	return v, nil
}

// contributorScores renseigne le score IA de chaque ligne (1.6.0) si le diagnostic est activé : pistes
// de tous les dépôts, regroupées par contributeur auteur (diagnostic.SummarizeByContributor).
func (s *server) contributorScores(r *http.Request, v *contributorsView) error {
	if v.Diagnostic = s.cfg.Diagnostic.Enabled; !v.Diagnostic {
		return nil
	}
	rep, err := diagnostic.Build(r.Context(), s.store, store.DiagnosticFilter{}, s.rhythmOptions())
	if err != nil {
		return err
	}
	logins := make(map[string]int64, len(v.Rows))
	for _, row := range v.Rows {
		if row.ProviderLogin != "" {
			logins[strings.ToLower(row.ProviderLogin)] = row.ID
		}
		for _, a := range row.Accounts { // comptes rattachés (1.9.0)
			if a.ProviderLogin != "" {
				logins[strings.ToLower(a.ProviderLogin)] = row.ID
			}
		}
	}
	scores := diagnostic.SummarizeByContributor(rep.Leads, logins)
	for i := range v.Rows {
		v.Rows[i].Diag = scores[v.Rows[i].ID]
	}
	return nil
}

// handleContributors sert GET /contributors (page complète, Nav navContributors, titre
// « Contributeurs »).
func (s *server) handleContributors(w http.ResponseWriter, r *http.Request) {
	v, err := s.contributorsData(r, true)
	if err != nil {
		s.serverError(w, r, err)
		return
	}
	s.render(w, r, http.StatusOK, pageContributors, s.page(r, s.t(r, "web.nav.contributors"), navContributors, v))
}

// handleContributorsTable sert GET /fragments/contributors (fragment « contributors-table »,
// rechargé après chaque synchro).
func (s *server) handleContributorsTable(w http.ResponseWriter, r *http.Request) {
	v, err := s.contributorsData(r, false)
	if err != nil {
		s.serverError(w, r, err)
		return
	}
	if isHTMX(r) && r.Header.Get("HX-Trigger") == contributorsSearchID {
		w.Header().Set("HX-Push-Url", v.SearchPath())
	}
	s.renderFragment(w, r, http.StatusOK, pageContributors, "contributors-table",
		s.page(r, s.t(r, "web.nav.contributors"), navContributors, v))
}
