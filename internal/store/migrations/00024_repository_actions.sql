-- Executions GitHub Actions d'un depot (phase 8.8, TL7 des conventions, voir
-- documentation/fr/13-conventions.md) : lues par la synchro en mode API (GET /actions/runs, une page de
-- 100), conventions activees, et reduites a des compteurs. Une ligne par depot, remplacee a chaque lecture.
--
-- status : 'ok' (lu) ou 'unavailable' (404 ou 403 : Actions desactive ou non visible pour le compte ;
-- compteurs a zero). total : total_count de GitHub ; sampled : executions lues (au plus 100), reparties en
-- success, failure (avec timed_out et startup_failure), cancelled et other (ignorees, neutres, en cours...).
-- last_run_at : creation de l'execution la plus recente (NULL sans execution) ; last_failed : 1 si la plus
-- recente execution terminee n'a pas reussi. Jamais l'acteur, la branche, le commit, l'evenement, le nom
-- du workflow ni l'URL. Supprimer le depot supprime sa ligne.

-- +goose Up
CREATE TABLE repository_actions (
    repo_id     INTEGER PRIMARY KEY REFERENCES repositories (id) ON DELETE CASCADE,
    status      TEXT    NOT NULL CHECK (status IN ('ok', 'unavailable')),
    total       INTEGER NOT NULL DEFAULT 0 CHECK (total >= 0),
    sampled     INTEGER NOT NULL DEFAULT 0 CHECK (sampled >= 0 AND sampled <= 100),
    success     INTEGER NOT NULL DEFAULT 0 CHECK (success >= 0),
    failure     INTEGER NOT NULL DEFAULT 0 CHECK (failure >= 0),
    cancelled   INTEGER NOT NULL DEFAULT 0 CHECK (cancelled >= 0),
    other       INTEGER NOT NULL DEFAULT 0 CHECK (other >= 0),
    last_run_at TEXT
        CHECK (last_run_at IS NULL OR last_run_at GLOB '[0-9][0-9][0-9][0-9]-[0-9][0-9]-[0-9][0-9]T[0-9][0-9]:[0-9][0-9]:[0-9][0-9]Z'),
    last_failed INTEGER NOT NULL DEFAULT 0 CHECK (last_failed IN (0, 1)),
    checked_at  TEXT    NOT NULL
        CHECK (checked_at GLOB '[0-9][0-9][0-9][0-9]-[0-9][0-9]-[0-9][0-9]T[0-9][0-9]:[0-9][0-9]:[0-9][0-9]Z'),
    CHECK (success + failure + cancelled + other = sampled),
    CHECK (sampled <= total OR status = 'unavailable')
);

-- +goose Down
DROP TABLE repository_actions;
