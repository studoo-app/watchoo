# 6. Web interface

[← Contents](README.md)

Five pages served by `watchoo serve`, refreshed by HTMX without a full page reload. The templates
(`html/template`) and the static assets are embedded in the binary (`embed`): no JavaScript build.
The styling relies on [DaisyUI](https://daisyui.com/): `card`, `badge`, `table`, `stat` components,
light/dark themes (see [Architecture](03-architecture.md#css-daisyui)).

`watchoo serve` displays **a single workspace**: the one in the directory where it is launched (or the
one given by `-C`). The workspace name (e.g. "licence-projet") is displayed in the title of every page.
To run several workspaces at the same time, launch one `serve` per workspace, each on its own port
(`web.addr`).

## Interface language

The pages' language comes from the **workspace's `lang` setting** (`config.yaml`): `en` by
default, `fr` for French. The **EN / FR selector** of the header (1.6.0) changes it for the current
browser only: the choice is kept in a cookie (`watchoo_lang`, suffixed by the port like the CSRF cookie,
`HttpOnly`, one year), takes precedence over `lang` and `WATCHOO_LANG`, and never writes to
`config.yaml`. Without a choice, or with an unknown value, the workspace's language applies. Everything displayed — titles, tables, labels, buttons,
error messages, relative dates ("2 h ago", in French « il y a 2 h ») — exists in both languages, served
by the `internal/i18n` package, with no dependency (see
[Architecture](03-architecture.md#languages-and-translations)). `lang` is a shared setting: it is
shared with the other supervisors like `timezone`. Entered data (display labels, commit
messages, logins) is not translated. The setting is changed in `config.yaml` (or by importing a
shared configuration); it is read again at each request, so a change applies without restarting
`watchoo serve`. Its environment variable is `WATCHOO_LANG`, the same one as the CLI's: setting it
forces the language everywhere, except in a browser that picked a language with the selector.

## Pages

| Page | Address | HTMX fragments |
| --- | --- | --- |
| Dashboard | `/` (`?sort=`, `?state=`, `?q=`, `?warnings=`, `?prs=`) | `/fragments/dashboard/repos`, `/fragments/dashboard/feed` |
| Repository detail | `/repos/{id}` (`?page=`, `?branch=`, `?author=`) | `/repos/{id}/commits` |
| Contributors | `/contributors` (`?q=`) | `/fragments/contributors` |
| Contributor page (0.5.0) | `/contributors/{id}` (`?page=`) | `/contributors/{id}/commits` |
| Settings (1.8.0: four pages) | `/settings/repos`, `/settings/contributors` (`?q=`), `/settings/sync`, `/settings/share`; `/settings` redirects | `/fragments/quota` (on `/settings/sync`) |
| Diagnosis (7.4, diagnosis enabled) | `/diagnostic` (`?repo=`), `/diagnostic/lead` (`?repo=`, `?key=`) | — |
| Conventions (1.8.0, conventions enabled; three pages since 1.10.0) | `/conventions`, `/conventions/contributors`, `/conventions/milestone` (`?milestone=`) | — |

### Routes

Complete list of the routes (part of the public surface since 1.0.0, see
[Skills](11-skills.md#versions-and-changelogmd)). Every `GET` route also accepts `HEAD`; no `GET`
changes anything; every `POST` goes through the CSRF check.

| Method | Address | Role |
| --- | --- | --- |
| `GET` | `/` | Dashboard |
| `GET` | `/fragments/dashboard/repos`, `/fragments/dashboard/feed` | Dashboard fragments (cards, feed) |
| `GET` | `/repos/{id}` | Repository detail |
| `GET` | `/repos/{id}/commits` | Commit history fragment of a repository |
| `POST` | `/repos/{id}/thresholds` | Activity thresholds of a repository |
| `POST` | `/repos/{id}/sync` | Sync a single repository |
| `GET` | `/contributors` | Contributors |
| `GET` | `/fragments/contributors` | Contributor table fragment |
| `GET` | `/contributors/{id}` | Contributor page |
| `GET` | `/contributors/{id}/commits` | Commit fragment of a contributor |
| `GET` | `/settings` | Redirect (`302`) to the settings page of the topic (1.8.0, see [Settings](#5-settings)) |
| `GET` | `/settings/repos`, `/settings/contributors`, `/settings/sync`, `/settings/share` | Settings pages (1.8.0): repositories, contributors, synchronization, sharing |
| `POST` | `/settings/contributors/{id}` | Name given to a contributor (1.8.0; empty: removed) |
| `POST` | `/settings/contributors/{id}/attach`, `/settings/contributors/{id}/detach` | Attach an account to a principal contributor, or detach it (1.9.0) |
| `POST` | `/settings/repos` | Add a repository |
| `POST` | `/settings/repos/{id}` | Edit a repository (label, branches) |
| `GET`, `POST` | `/settings/repos/{id}/remove` | Remove a repository: confirmation page, then removal |
| `POST` | `/settings/interval` | Sync interval (lifetime of the process) |
| `GET` | `/fragments/quota` | GitHub quota fragment |
| `GET` | `/settings/export` | Configuration export (JSON) |
| `POST` | `/settings/import`, `/settings/import/apply` | Configuration import: preview, then apply |
| `POST` | `/sync` | Sync all the repositories |
| `GET` | `/fragments/sync` | Sync status (navigation bar) |
| `GET` | `/diagnostic` | Reflection leads of the diagnosis (7.4; content only if the diagnosis is enabled) |
| `GET` | `/diagnostic/lead` | Review sheet of a lead (404 if the diagnosis is disabled or the lead unknown) |
| `POST` | `/diagnostic/review` | Saves the review of a lead |
| `POST` | `/diagnostic/backfill` | Starts the history backfill in the background (one at a time) |
| `GET` | `/conventions` | Conventions by repository (1.8.0; content only if the conventions are enabled; since 1.10.0, `?milestone=` redirects with a 301 to `/conventions/milestone`) |
| `GET` | `/conventions/contributors` | Conventions by contributor (1.10.0; content only if the conventions are enabled) |
| `GET` | `/conventions/milestone` | Milestone review (1.10.0; `?milestone=`, first configured milestone by default; content only if the conventions are enabled; 400 for a milestone that is not configured) |
| `POST` | `/lang` | Language of the browser (`lang`: `en` or `fr`; back to the local path `return`, without query, else `/`; 400 if unknown) |
| `GET` | `/static/*`, `/favicon.ico`, `/apple-touch-icon.png`, `/manifest.webmanifest` | Embedded static files |

`{id}` is a number of 1 to 18 digits (otherwise 404).

All pages share the same navigation bar (DaisyUI `navbar`): logo, workspace name, links, sync status
and the light/dark theme selector (the choice is kept in `localStorage`, key `watchoo-theme`; by
default, the system's, `prefers-color-scheme`). Below 1024 px wide, the links then the sync status each
move to their own line. Since 1.7.1, the bar stays stuck at the top of the screen while scrolling (its
height, which varies, is measured by `static/app.js` to stick the outlines right below it and stop the
anchors under it). When the conventions are enabled, hovering the **Conventions** link (or focusing it with
the keyboard) opens a sub-menu with its three pages, "By repository", "By contributor" and "Milestone
review", the page shown being highlighted; a click on the link itself still opens "By repository". The links
wrap onto a second line when they lack room, instead of scrolling sideways, so as not to cut the sub-menu. Dates are relative ("2 h ago"), with the local time (display
timezone) as tooltip. Page not found (404) and errors (500…): pages in the workspace's language, with no internal detail
(the detail is in the `serve` log).

### Lines added and removed (0.5.0)

Everywhere a commit is listed (dashboard feed, history of a repository, commits of a contributor), it
shows **its** lines: "+12 −3", "+0 −0" for a commit genuinely without any line (merge without changes,
empty commit), "—" if they are still unknown (`commits.stats_known = 0`: local Git clone unavailable).
Shared `commit-lines` template.

The **totals** are given per contributor (ranking, contributor page, their repositories), per
repository (dashboard card, header and contributors of the repository page) and for the workspace (the
"Lines" counter of the dashboard), computed by the store (`model.LineTotals`, aggregated
queries): they sum the known commits and add "(including N commits not counted)" when part of the commits does not have them yet; "—" if none has them. Shared `line-totals`
template.

### AI signatures (1.2.0)

Everywhere a commit is listed (dashboard feed, history of a repository, commits of a contributor), a badge
"AI: Claude" names each tool declared on it; **nothing** without a signature (shared `commit-ai` template).
Up to 1.6.0 (contributors ranking) and 1.6.1 (a contributor's page), a "signed / analyzed" total ("1 / 2")
was also shown; it is replaced by the [AI score](#3-contributors). No percentage, no ranking on the
signatures, no address displayed. Rules: [AI signatures](02-features.md#ai-signatures).

### 1. Dashboard
- One **card per repository**: display label (`label`, e.g. "Alice Martin") or `owner/repo` (repeated
  under the label), first line of the last commit, author, age, number of commits and their lines
  added / removed (0.5.0, see [Lines added and removed](#lines-added-and-removed-050)), number of
  tracked branches, and the number of open pull requests if there are any (V2).
- **Status badge** (see [rules](02-features.md#functional-rules)): Active in green
  (`badge-success`), Slacking in orange (`badge-warning`), Dead in red (`badge-error`); Never
  synced, Error, Archived, Tracking stopped or Empty in gray (`badge-neutral`). Labels identical to the
  CLI ("Slacking · 9 d", "Dead · 40 d"). The left border of the card takes
  the color.
- **Sync badges** (1.3.0), next to the status badge, from the repository's last sync
  (`sync_runs`, so they survive a restart): an orange outlined badge with the number of **warnings**
  (local Git clone unavailable, line statistics or languages not computed, pull requests, releases or
  tags not read, AI signatures not analyzed), with their short labels in the tooltip and, under the
  last commit, the consequence of the first one ("Line statistics read through the API (limited)").
  The badge leads to the repository's page. A repository whose last sync failed (gray Error state)
  shows, in the same place, the first line of the error message in red.
- **Sorting** (1.7.0), chosen in a list above the cards:
  - **Needs attention** (default): Dead first, then Slacking, then Active, the oldest last commit first
    within each group; then the repositories in error (so that they get seen), then the other gray
    states; ties broken by display label.
  - **Name**: display label from A to Z, case-insensitive, numbers compared as numbers ("GR2" before
    "GR10").
  - **Last commit**: the most recent first; repositories without a commit last.
  - **Commits**: the most commits first.
  - **Lines added**: the most lines added first (repositories without known statistics last).
  - Ties are always broken by display label. No sorting by AI score: the score never ranks the
    repositories (see [Supervision and diagnosis](12-supervision-diagnostic.md)).
- **Filters** (1.7.0), next to the sorting, combined with each other:
  - **State**: Active, Slacking, Dead or Other (all the gray states); all by default.
  - **Search**: text contained in the display label or in `owner/repo`, case-insensitive (e.g. "java",
    "GR6").
  - **With warnings**: only the repositories whose last sync left warnings or failed.
  - **Open PRs**: only the repositories with at least one open pull request.
  - A line gives "3 of 18 repositories shown" and a **Clear filters** link when a filter is active;
    "No repository matches these filters." when none is left.
  - The choices are in the page address (`/?sort=name&state=flemme&q=java`, values `attention`, `name`,
    `recent`, `commits`, `lines`; `active`, `flemme`, `dead`, `other`; `warnings=1`, `prs=1`): the view
    can be bookmarked, survives the refresh at the end of a sync and the back button. An unknown value
    is ignored. Changing a choice redraws the cards (HTMX fragment) and updates the address; without
    JavaScript, a button submits the form.
- **Counters** per state (DaisyUI `stat`), with the workspace thresholds repeated under Slacking and
  Dead, and a **"Lines"** counter (0.5.0): lines added / removed of all the commits of the
  workspace. The counters always cover the whole workspace, whatever the filters; clicking the
  Active, Slacking, Dead or Other counter filters on that state (1.7.0), clicking it again removes
  the filter.
- **Feed of the 20 latest commits**, across all repositories (author initial, message, repository,
  date, `+/-` lines of the commit; short SHA linked to the commit on GitHub).
- **Workspace activity chart over 90 days**: commits per day, across all repositories (see
  [Activity charts](#activity-charts)), with its summary (total, busiest day). Absent as long as no
  repository is tracked.
- Button **"Sync now"**. With no repository: an empty state points to the
  settings.

### 2. Repository detail
- Header: state, applied thresholds (each marked "this repository's" or "the
  workspace's", an "Edit" link to the thresholds form), last
  commit, last sync and its result, number of commits and their lines added / removed (0.5.0),
  default branch, tracked branches and patterns, stars and issues.
- **Last sync alert** (1.3.0), under the header, when the repository's last sync has warnings: one
  orange alert (`alert-warning`) with the date of the sync, the full message of each warning (as
  recorded, in the language active at sync time) and, for the local Git clone, the advice "Fix
  the cause shown above (SSH access or Git credentials of this machine), then sync again". A red alert (`alert-error`) gives in
  the same place the message of a failed sync.
- **Activity thresholds of this repository** (collapsible block under the header, outside the HTMX
  fragments: an input in progress is not cleared by the post-sync refresh): two fields, "Slacking
  after (days)" and "Dead after (days)", in days without a commit, pre-filled with
  the repository's own thresholds; empty (or `0`) = workspace threshold, recalled in the text and in
  the placeholders of the fields. `POST /repos/{id}/thresholds` (CSRF): same rules as
  `repo add --flemme / --dead` (1 to 3,650 days, Dead strictly greater than Slacking when both are
  given), saved by the engine (`Engine.SetThresholds`), then a `303` redirect to
  `/repos/{id}?msg=thresholds#repo-thresholds` (block open, confirmation message, state recomputed).
  Rejected input: `400`, page displayed again with the message and the input; unknown repository:
  `404`.
- Commit history **paginated** (50 per page, previous / next links, HTMX), each commit with its
  `+/-` lines. A page number out of bounds is brought back to the first or the last page.
- Filters by **branch** (tracked branches first) and by **author** (GitHub login, otherwise Git name;
  never an email), applied by HTMX on change and kept from one page to the next; the address of the
  page (`?branch=`, `?author=`, `?page=`) is put in the address bar and reloads as is. **Choice**: an
  author filter that contains "@" (an email) is ignored, with a message, so that no address ends up in
  a URL or the browser history.
- **Activity chart over 90 days** (Chart.js): commits per calendar day of the display timezone,
  computed in Go (`activity.DailyCounts`), passed as JSON in a
  `<script type="application/json" id="activity-data">` and drawn by `static/app.js` (no data inside
  JavaScript code; theme colors, redrawn on theme change, no animation if the system asks for less
  motion). HTMX removes every `<script>` from a fragment (`allowScriptTags: false`): the chart is
  therefore outside the fragments; at the end of a sync, `app.js` re-reads the page (same origin),
  extracts the data with `DOMParser` (which executes nothing) and redraws.
- List of the repository's contributors (avatar or initial, name linked to the contributor page,
  secondary link to their GitHub profile, last commit, their lines added / removed in this
  repository, their share of the commits of the repository as a percentage, 1.1.0).
- **Per-contributor activity over 12 weeks** (V2): the chart of the contributors page (stacked bars of
  commits per week, the 8 most active contributors of the period, the others grouped, collapsible
  "Chart data" table), restricted to the commits of the repository: all the
  tracked branches, a commit present on several branches counted once (`store.AuthorCommitTimes` with
  the repository). Always displayed: without a commit from a known author over the period, the summary
  says so ("No commit by a known author since …") and so
  does the table; the chart fills in at the end of a sync, without reloading the page. See
  [Activity charts](#activity-charts).
- **Languages** (1.1.0, `repo-languages` fragment): languages of the default branch, from the largest to
  the smallest, each with a progress bar and its share of the bytes (one decimal). Computed from the local
  Git clone, hence the same with or without `gh`; a note recalls that the figures can differ slightly from
  those of GitHub. Without data: the card says that they appear after the next sync. See
  [Architecture](03-architecture.md#languages-of-a-repository-110).
- **Pull requests, releases and tags** (V2, `repo-pulls` fragment): two cards side by side (one below
  the other on a narrow screen).
  - **Pull requests**: all the open PRs (drafts marked), then the 10 last merged; for each, number and
    title (first line, linked to the PR on GitHub), author (login), branches (`head → base`) and relative date (opening for an open PR, merge otherwise). Counters at the top
    (open, merged, closed without merge).
  - **Releases and tags**: the 10 latest releases (tag, title, `pre-release` or `draft`
    badge, publication date, linked to the release on GitHub), then the 15
    latest tags (name, short SHA linked to the commit on GitHub if it is in the database, date of that
    commit).
  - Without data: "No pull request in the database for this repository." / "No release and no tag
    in the database for this repository." (a repository that has none, or not yet synced).
  - **Repository never read by the API** (V2: tracked by [local Git
    clones](03-architecture.md#local-git-repositories-v2), without `gh`, unknown `provider_id`): the
    "Pull requests" card says that they are not available and reminds `gh auth login`, without
    counters; the "Releases and tags" card shows the tags (read by `git`) and
    specifies that the releases are not; in the header, "On GitHub" replaces the stars
    and the issues with "not available". A repository already read by the API
    keeps its latest values.
- **Diagnosis** (1.6.0, `repo-diagnostic` fragment, only when the diagnosis is enabled): reminder "a lead is
  never a verdict"; the [score of the repository](12-supervision-diagnostic.md#6-levels-score-and-output)
  next to the number of leads per level (declared, probable, to review); the table of the triggered signals
  (identifier, description, number of leads that carry it, points); the 10 latest leads (date, author,
  item linked to its review sheet, level, signals, review status) and a link to all the leads of the
  repository (`/diagnostic?repo=`). Without lead: "No reflection lead." No commit message.
- **Conventions** (1.7.0, `repo-conventions` fragment, only when the [conventions](13-conventions.md) are
  enabled, a section separate from the diagnosis): reminder "rates, not a grade"; **Conforming commits**
  `n/m` and percentage, all the tracked branches (CC1); the informative view of the default branch alone;
  the commits excluded and counted apart, by reason (merges, bots, GitHub initial commit, excluded
  accounts: CC4); the commits written before the start date, not evaluated; the effective start date and
  its origin (workspace or own to the repository); the table of the issues by code (code, label, severity
  "blocking" or "warning", number of commits: CC2); the 10 latest non-conforming commits (date, author,
  short SHA, codes). A note gives the scope: local clone (all the tracked branches, each commit once) or,
  without a readable clone, commits attached to the tracked branches in the database, with the mention
  "may include rewritten commits"; and the number of commits with an unknown parent count (merges
  recognized by their message). Repository never synced: "Unknown" (not 0%); no commit evaluated: a
  dedicated text (not "0/0"). Computed when read, nothing is stored. **No commit message**, no ranking.
  Since 1.8.0 (phase 8.2), the section adds: the **wording** warnings (CC5: past tense, "-ing" form, first
  person), the commits with a valid footer and those that cite an issue (CC6) and the **language of the
  subjects** (CC7: French, English, unknown; "mixed" badge; commits not in the language set by
  `conventions.commit.language`), all for information; the **branch names** (BR1: `n/m` conforming, number
  "to review", table of the non-conforming branches and branches to review with their codes and the
  pull requests whose head branch they are, 20 at most; a note gives the source: remote branches of the
  local clone, or the tracked branches of the database only, a partial list); the **pull request titles**
  (PR1 and PR2: open and merged counted apart, the pull requests not evaluated by reason, and a table of
  the non-conforming or default titles giving the **number**, author, head branch and codes, **never the
  title**; "Unknown" when the workspace syncs from the clones only or the repository was never seen by the
  API); the **tags** (SV1: one badge per tag, "conforming", "conforming, warning" or "not conforming",
  with its codes), the configured **milestones** (SV2: "present", "nonconforming name" with the tag, or
  "absent"; presence only) and the **releases** for information (SV6: milestone without release, release
  without tag, inconsistent pre-release flag; "unknown" without API data); the **commits between tags**
  (CC1 per interval between final tags, most recent first, and since the last final tag; "Unknown"
  without a local clone or without a conforming final tag). Every badge carries a text next to its icon.
  Since 1.9.0 (phase 8.3), the section ends with the **files** (`repo-conventions-files`): the revision
  measured by the sync on the default branch (short SHA, date of the computation), then one grid per
  family, **CHANGELOG** (CL1 to CL8), **README** (RD1 to RD4), **documentation** (DOC1 to DOC5, DOC8) and
  **tooling** (TL1 to TL3, TL6 since phase 8.8), each "k/n criteria conform, u unknown" with, per criterion, a badge and its
  text, the reason of an unknown criterion and the codes with their label (blocking or warning, number of
  elements; sections found for RD2, words for RD4). Read from the cache of the sync: "unknown: not
  computed yet, run watchoo sync", "to recompute" when the settings, the rules or the revision changed,
  "no local clone". Below, folded (`details`), the **paths to look at**, recomputed from the local clone for
  this page only and never stored: documents not referenced by the INDEX (DOC3), dead links `source →
  target` (DOC4), badly named paths (DOC5), archives and office documents (DOC8); without a readable
  clone, "Path lists unavailable". Never a cell of the INDEX nor a file content.
  Since 1.10.0 (phase 8.4), each milestone also gets a badge for its **due date** (SV2: "on time", "late",
  "undetermined") with the first observation of its tag, or "set between X and Y"; and the section adds
  **History of the tags and of the default branch, versions** (`repo-conventions-history`), observed by the
  syncs while the conventions are enabled and attributed to nobody: the **rewrites of the default branch**
  (BR4: count, date of the last one, each event with its date and old and new short SHAs; otherwise "no
  rewrite of the default branch observed"), the **tag history** (SV3: "n without rewrite observed since
  <date>, r rewritten, d deleted, p deleted then set again on the same commit", the latter not conform,
  one badge per tag, those that changed first; never "never rewritten"), the
  **pre-releases** (SV4: warnings only), the **precedence** of the final versions (SV7; increment skipped as
  information), the **version bumps** (SV5: counts, then each pair that is not consistent with the expected
  bump or the reason) and the **CHANGELOG freshness** (CL10: `feat` and `fix` since the last commit that
  touched the CHANGELOG, grayed out when the CHANGELOG of the last milestone is up to date). SV5 and CL10
  are read from the local clone ("unknown (no local clone)" without one); without a clone, SV4 judges when
  a pre-release was set by the first observation of the tags and SV7 only keeps the skipped increment
  (information).
  Since 1.11.0 (phase 8.5), the table of pull requests lists those whose title, **description** or
  **merge** needs a look, with two badges: the description (PR5: "complete", "missing: …" with the expected
  sections and "Closes #n", or "unknown") and, for a merged pull request, the merge (PR6: "squash",
  "squash, nonconforming message", "merge commit", "rebase", "merge unknown"); pull requests from a fork
  are set aside ("from a fork"). A **Merges** block (`repo-conventions-merges`) gives the commits that
  reached the default branch outside a pull request (PR3: "n of m (by pull request p, undetermined u)",
  then each commit as short SHA, **author of the commit** (link to their page) and reason, never "pushed
  by"; clone only, or pull request list not read in full yet: a note), the pull request descriptions
  (conforming out of those read), the merges squashed with a conforming message by method, the head
  branches merged more than once (BR2) and the allowed merge methods (BR5: badge "squash only" or "not only
  squash", "unknown" with its reason without push access). Neither a description, a title nor a commit
  message is ever shown.
  Since 1.12.0 (phase 8.6, API mode), the table of pull requests also lists the pull requests **merged
  without review**, with a third badge, the review of a merged pull request (PR4: "reviewed", "merged
  without review", "reviews not read yet"), and the **Merges** block gives, in `repo-conventions-reviews`,
  "Merged pull requests reviewed by another account: r/k (u not read yet)." then "Merged without review
  (n):" with the number and the author (link to their page) of each one, at most 20. Counters only: no
  reviewer, no review body, no title.
  Since 1.13.0 (phase 8.7), the section ends with a **folded block of leads** (`repo-conventions-leads`,
  title "Leads: k to look at"), with a note that recalls that they invite to reread and do not judge: they
  count in no grid, no rate and no milestone review. Each lead (CL11, CL12, RD5, DOC6, DOC7, DOC9, DOC10,
  TL4, TL5, TL7 since phase 8.8, see [Project conventions](13-conventions.md#55-changelog-cl)) has a neutral badge ("nothing to
  look at", "not applicable", "unknown" with its reason) or an information badge ("to look at"), never a
  conform or not conform badge, then its codes with the number of items, its counters and, for DOC9 and
  TL5, its dates. DOC9, DOC10 and TL5 and the list of **broken images** (DOC7, `source → target`) are
  recomputed from the local clone for this page only, never stored. Neither a header value, an INDEX cell
  nor a commit subject is shown. `/conventions` shows no lead.
  **Layout (1.7.1)**: below the rate of conforming commits and the exclusions, each family is a
  **collapsible block** whose title carries the key figure, readable with the block closed ("Branch names —
  10/44 branches conforming · 3 to review", PR titles, merges "n outside PR / m", tags, commits between
  tags, history, files "CHANGELOG 8/8 · README 2/4 …", leads); only the **Issues and non-conforming
  commits** block is open (issues by code and latest non-conforming commits side by side on a wide
  screen). The pull requests table has only four columns left: the description, merge and review badges
  join the codes, each one named. An **All the repositories** link leads to `/conventions`. A sync reloads
  the section and closes the blocks. An **outline of the families** (Commits, Branches, Pull requests,
  Merges, Tags, Between tags, History, Files, Leads) stays stuck below the navigation bar while the section
  is on screen; a link opens its block and scrolls to it.
- Button **"Sync this repository"** (absent if tracking is stopped).
- Fragments: `/repos/{id}/commits` (history); `/repos/{id}` with the `HX-Target` header
  `repo-overview`, `repo-contributors`, `repo-languages`, `repo-pulls`, `repo-diagnostic` or
  `repo-conventions` (1.7.0) returns the header, the contributors, the languages, the pull requests and
  releases, the diagnosis or the conventions alone. All of them reload at the end of a sync.

### 3. Contributors
- Global ranking (commits, share of the total, lines added / removed; "—" if none of their commits has
  known statistics yet, see `commits.stats_known`), with three counters (contributors, commits,
  repositories). The name of each contributor leads to their page (0.5.0). Since 1.8.0, it is the displayed
  name: the label given in [the settings](#52-contributors-settingscontributors) if there is one, the
  pseudonym of the commits then in small text below. Since 1.9.0, one row per person: the accounts
  attached to a principal ([contributor groups](04-data-model.md#contributor-groups-190)) are counted
  with it, and "+n accounts" follows its login.
- **Search** (`?q=`): a field above the table keeps only the contributors whose displayed name, commit name
  or GitHub login, or that of one of their attached accounts, contains the text (case ignored). The table reloads while typing and the address follows
  (bookmark); a line "N of M contributors shown" offers to clear the search. The counters, the shares,
  the ranks and the chart still cover the whole ranking.
- **AI score** (1.6.0, in place of the "AI signatures" column): the [AI score of the
  contributor](12-supervision-diagnostic.md#6-levels-score-and-output): the icon of its tier
  (`static/score-not-ia.svg` at 0, `score-ia.svg` from 1 to 29, `score-ia-max.svg` from 30, copied from
  `assets/icon/` by `make logo`). At 0, the icon alone; otherwise the score is laid over the center of the
  icon (same grid cell, theme color); the alternative text gives the score and the tier; the number of leads per level (declared, probable,
  to review) is in the tooltip; "—" if the diagnosis is disabled. No sorting on this column. Note
  under the table: how the score is computed, and that a lead is never a verdict.
- Number of commits per repository (links to the detail page).
- Last activity.
- **Per-contributor activity chart over 12 weeks**: stacked bars of commits per week (Monday to
  Sunday), one series per contributor among the **8 most active of the period** (ties broken by the
  global ranking), the others grouped under "Other contributors" (gray);
  legend, per-week tooltip (detail and total) and a collapsible "Chart data"
  table (view without chart). Absent as long as no author is known. See
  [Activity charts](#activity-charts).
- GitHub avatar. **Choice**: the image is loaded from `avatars.githubusercontent.com`, the only allowed
  external host (CSP `img-src`): it is a request to a third party, made by the browser, which reveals
  to GitHub that an avatar is displayed, but without a `Referer` header (`referrerpolicy="no-referrer"`),
  with lazy loading (`loading="lazy"`) and with no Watchoo cookie. An avatar URL from another host is
  never displayed; without an avatar, the initial of the name is shown. No email is displayed.

### 4. Contributor page (0.5.0)

`GET /contributors/{id}` (internal identifier of the contributor, 1 to 18 digits; unknown: `404`; an
account attached to a principal (1.9.0): `302` to the page of its principal, the query kept).
Breadcrumb "Contributors › name". Nothing is GitHub-specific in the handler
nor the templates: the profile link is the address stored in the database (see
[Links to profiles](#links-to-profiles-050)).

- **Header** (`contributor-overview` fragment): avatar (same rule as the contributors page), displayed
  name (since 1.8.0, the label given in the settings if there is one, then the name known from the commits
  in small text, and a "Rename" link to [`/settings/contributors`](#52-contributors-settingscontributors)), login with the "GitHub" link to their profile if known, number of attached Git identities
  ("2 known Git identities": the **number** of email addresses, **never
  the addresses**). Totals: commits, lines added / removed ("—" if unknown, like the ranking; the
  lines are read from the local Git clone of each repository, for all the commits, which a note
  recalls: "—" remains only if the clone is unavailable), repositories, **AI score** (the same as in the [contributors list](#3-contributors), shared `ai-score`
  template: icon of the tier, score in the center, leads per level below; "—" if the diagnosis is disabled;
  it replaces the "AI signatures" card), first and last commit (relative dates). **Choice**: no Active / Slacking / Dead state for a person: these states are
  repository rules (per-repository thresholds); the page gives the age of the last commit, and the
  state of each of their repositories in the list below.
  **Conventions** (1.7.0, only when they are enabled; absent otherwise): below the totals, the line
  "Conforming commits 18/25 (72%)" (CC3: their commits, across all the repositories and tracked branches,
  CC4 exclusions apart; "no commit evaluated" otherwise), followed by the issue codes received and their
  count, and a note (number of excluded commits; "a rate, not a grade"). It is computed only for the full
  page and the `contributor-overview` fragment, never for the paginated history. Since 1.8.0: the line
  "Conforming pull request titles" (open and merged apart, pull requests whose author is this person's
  forge account, matched by account; "no pull request evaluated" otherwise) and the CC3 **trend**: two
  rates, before and since the last final tag of each repository, without an arrow ("unknown" without a
  local clone or a final tag). Since 1.11.0 (`contributor-conventions-outside-pr`): the commits of the
  default branch they wrote that arrived outside a pull request ("n of m", then each one as repository, short
  SHA and reason, at most 20; "unknown" without a readable local clone). Since 1.12.0
  (`contributor-conventions-reviews`): their merged pull requests reviewed by another account and the
  reviews received on their pull requests ("r/k; …: n"; the reviews received alone, without "0/0", while no merged pull request has its reviews read; "none read" without any pull request read); the reviews they gave are
  not counted, since no reviewer is kept.
- **Activity over 90 days**: commits per day of the contributor, across all repositories (`daily`
  chart, like the dashboard and the repository page).
- **Per-repository activity over 12 weeks**: the stacked `contributors-chart` chart (same template,
  same palette), one series per repository among the 8 where they have the most commits over the
  period, the others grouped under "Other repositories", with the collapsible
  "Chart data" table (repository name linked to its page).
- **Languages** (1.2.0, `contributor-languages` fragment): lines added in each language by their commits,
  across all repositories, from the language with the most to the least: name, lines, percentage and bar
  (`<progress>`, like the card of a repository); beyond 8, the rest is grouped under "Other languages".
  "No known language" if none of their commits is analyzed yet; a note points out the commits not analyzed
  yet and recalls that these are added lines. Rules:
  [Architecture](03-architecture.md#languages-of-a-contributor-120).
- **Their repositories** (`contributor-repos` fragment): for each repository where they are the author
  of at least one commit, name linked to the repository page, status badge of the repository (rules
  and thresholds of the repository), their commits, their `+/-` lines ("—" if unknown), their main
  language in that repository (1.2.0, "—" if unknown), their last commit in that repository; sorted by decreasing number of commits, then most recent last commit.
- **Their commits** (`contributor-commits` fragment): paginated history (50 per page, like that of a
  repository; previous / next HTMX links, `?page=` pushed into the address), each commit with the
  first line of the message (cleaned), the repository (link), the date, the `+/-` lines ("—" if they
  are unknown) and the short SHA linked to the commit on the forge. Same list as the history of a
  repository (shared `commit-item` template). Diagnosis enabled: a commit that carries a [reflection
  lead](12-supervision-diagnostic.md#6-levels-score-and-output) has a "Lead: declared" badge ("probable",
  "to review": color of the level, small AI score icon) that leads to its review sheet
  (`/diagnostic/lead`); nothing on the other commits, nothing if the diagnosis is disabled.
- **Their pull requests** (`contributor-pulls` fragment, V2): the 20 most recently updated, across all
  repositories (number, title linked to the PR, repository, state: open, draft, merged, closed).
  Matching by the **forge account**: `pull_requests.author_provider_id` =
  `contributors.provider_user_id` (the author of a PR is not a contributor in the database). A
  contributor without a known account (local Git clones, unattached email) does not have this card:
  the page says so in one line. The **releases** are not matched: only the login of their author is
  kept, and a login can change owner.
- Contributor without any author commit (they are only a committer): the page displays, totals at
  zero, empty charts and "No commit…" messages.
- Fragments reloaded at the end of a sync (`sync-finished`): `contributor-overview`, `contributor-languages`,
  `contributor-repos` and `contributor-pulls` (`GET /contributors/{id}` with the `HX-Target` header),
  `contributor-commits` (`GET /contributors/{id}/commits`, which serves the full page outside HTMX);
  the two charts re-read the page, as elsewhere.
- **Links to this page**: name of each row of the contributors ranking and of the data table of the
  per-contributor charts (contributors page, repository page), contributors of the repository page,
  author of each commit of the histories (repository, contributor) and of the dashboard feed, author
  of the last commit of the dashboard cards. A commit without a known author has no link.
- Personal data: name, login, avatar and commit messages, like the rest of the interface; **no email
  address** is read for this page (only their number); the access log writes only the route pattern
  (`/contributors/{id}`), never the identifier, a name nor a message.

### 5. Settings

Since 1.8.0, the settings are split into **four pages**, one per topic, instead of a single page. They
share a settings menu: a vertical DaisyUI `menu` on the left from 1024 px wide, a row of tabs above
the content below; the current page is marked (`aria-current="page"`). The "Settings" link of the
navigation bar leads to `/settings/repos`.

| Page | Address | Content |
| --- | --- | --- |
| Repositories | `/settings/repos` | Tracked repositories: list, addition, edition, removal |
| Contributors | `/settings/contributors` (`?q=`) | Names given to the contributors |
| Synchronization | `/settings/sync` | Interval, "Sync now", GitHub API quota |
| Sharing | `/settings/share` | Export and import of the configuration |

`GET /settings` stays valid (bookmarks, old links): it redirects (`302`) to the page of the topic, the
query kept: `msg=imported` (and the other codes of the import) to `/settings/share`, the codes of the
interval to `/settings/sync`, every other request to `/settings/repos`. The `POST` routes do not
change (same addresses, same fields, same responses); only their redirects lead to the page of their
topic, and an error displays that page again.

#### 5.1 Repositories (`/settings/repos`)

- List of tracked repositories (state, branches, commits, last sync).
- Add a repository (`owner/repo` or URL, label, branches: same checks as `watchoo repo add`, access
  verified against GitHub, or through `git ls-remote` without `gh` (V2), no sync started). An empty
  branches field means "not specified": a new repository tracks all branches, an already tracked
  repository keeps its patterns. Responses: redirect to `/settings/repos?msg=<code>&repo=<id>` (the message
  is built by the server from a fixed list of codes: nothing from the request is echoed back as is),
  `400` with the form refilled on invalid input, `422` if the repository is unreachable, `502` with a
  generic message if GitHub answers badly. Rejected input that contains "@" (a URL with credentials)
  is not displayed again.
- Edit the display label and the branches (empty field: all branches).
- Remove a repository: confirmation page (`GET`, changes nothing), then stopping tracking with history
  kept (like `repo remove --keep-history`, the local Git clone kept too), or deletion with the history
  and the local Git clone (V2) if it exists. **Choice**: deletion is refused (`409`) during a sync, so
  that the engine does not write to a repository being deleted; stopping tracking remains possible. A
  stopped repository can resume tracking.
- Bulk import from a CSV file: not in the web interface; use `watchoo repo import`, or the
  configuration import (`/settings/share`).

#### 5.2 Contributors (`/settings/contributors`)

The commits only give a pseudonym (GitHub login, Git name), which often says nothing about the person.
This page gives a contributor a **name of their choice** (`contributors.label`, see
[Data model](04-data-model.md#contributors--identified-people)), displayed everywhere instead of the
pseudonym: web, CLI, TUI and `display_name` key of `--json`.

- List of the contributors who are the author of at least one commit in the database (the same ones as
  the [Contributors](#3-contributors) page), sorted by displayed name: avatar (same rule as the
  contributors page), displayed name, name known from the commits, login with the "GitHub" link if known,
  number of attached Git identities (never the addresses), number of commits, and a **name field**
  ("Name for …") with a **"Save"** button on each row. Each row has the anchor `#contributor-{id}`.
- Search field `?q=` (plain `GET` form): keeps the rows whose label, name or login contains the text,
  ignoring case; empty list: "No contributor matches." No pagination.
- `POST /settings/contributors/{id}` (CSRF, `label` field): the value is trimmed of its surrounding
  spaces; 1 to 100 characters without control characters, or empty to remove the label (back to the
  pseudonym). Responses: redirect (`303`) to `/settings/contributors?msg=<code>&contributor=<id>#contributor-<id>`
  (`label_saved` or `label_removed`, message built by the server, which names the contributor by their
  new displayed name), `400` with the page displayed again and the row's field refilled (too long,
  control characters), `404` for an unknown contributor. Possible during a sync: the sync never writes
  the label.
- A note under the title: the label is visible only in this workspace, is never exported by the
  configuration sharing, and the login and the name of the commits stay visible next to it.
- The contributor page has a **"Rename"** link next to the name, to
  `/settings/contributors#contributor-{id}`.
- **Accounts of a person** (1.9.0, [contributor groups](04-data-model.md#contributor-groups-190)): the
  same page groups the identities of one person under a **principal**.
  - Each row of a contributor who has no attached account and is not attached has an **"Attach to…"**
    form: a list of the possible principals (every other contributor that is not attached), sorted by
    displayed name, and a button. `POST /settings/contributors/{id}/attach` (CSRF, `primary` field).
  - A principal's row lists its attached accounts (avatar, login, Git name, number of commits), each with
    a **"Detach"** button: `POST /settings/contributors/{id}/detach` (CSRF). The list shows the accounts
    under their principal; the search finds a group through any of its accounts.
  - Refused (`400`, the page displayed again with the error on the row): attaching to oneself, to an
    attached account, or attaching a principal that has accounts ("detach its accounts first");
    detaching an account that is not attached. Unknown contributor: `404`. Responses: redirect (`303`)
    to `/settings/contributors?msg=<code>&contributor=<id>#contributor-<id>` (`attached` or `detached`,
    on the principal's row). Possible during a sync (one SQLite transaction).
  - A note: the grouping changes every count per contributor (ranking, AI score, diagnosis histories,
    conventions); detaching restores them exactly. Nothing is exported.
- The contributor page of a principal shows an **"Accounts"** card: its attached accounts (login with
  the "GitHub" link if known, Git name, number of commits, never an address) and a link to this settings
  page.

#### 5.3 Synchronization (`/settings/sync`)

- Sync interval: value in effect, next sync and value from `config.yaml`, re-read from disk on every
  display (if an import changed it since startup, the page says it will apply at the next launch). It
  can be changed **for the lifetime of the process only** (a Go duration like `45m` or `1h30m`, a whole
  number of minutes, or 0; 0 or at least 15 min): this setting never rewrites `config.yaml`; for a
  lasting change, edit `sync.interval` in the file (or import a shared configuration, [Sharing](#54-sharing-settingsshare)).
- Button **"Sync now"** (`POST /sync`).
- State of the GitHub **API quota** (remaining, limit, reset in local time, "quota low"
  below 10%), read with a free request (`GET /rate_limit`) in a fragment loaded after the page and
  reloaded at the end of a sync; "quota unknown" if `gh` is down or the read fails.
  Without `gh` installed and signed in (V2), "not applicable": the repositories are
  tracked by local Git clones, without a quota, and the fragment says so (with what is then not read
  and the reminder of `gh auth login`).

#### 5.4 Sharing (`/settings/share`)

**Share the configuration**: same JSON file and same rules as `watchoo config export` and
`watchoo config import`, see [Configuration sharing](05-cli.md#configuration-sharing-watchoo-config).

- **"Export"** link: `GET /settings/export`, no side effect, returns the document as an
  attachment (`Content-Type: application/json`, `Content-Disposition: attachment`, safe file name
  derived from the workspace name: `watchoo-config-<name>.json`, ASCII letters, digits, `-` and `_`
  only; `Cache-Control: no-store`);
- **"Import a file"** form: `POST /settings/import` (`multipart/form-data`, `file` field, CSRF,
  1 MiB at most) **validates and displays the preview without applying anything**: repositories to
  add, to update (before → after: display label, branches, own thresholds), to resume, unchanged;
  settings changed; warnings (`WATCHOO_*` variable masking a setting, `config.yaml` comments lost).
  The preview does not check repository access. Invalid file: `400` with the validation message; too
  large: `413`;
- **"Apply these changes"** button: `POST /settings/import/apply` (CSRF) sends the file content back
  in a hidden field (`document`, `multipart/form-data` form); the server **revalidates it entirely**
  (the preview is never taken for granted: a document modified in the meantime is treated as a new
  one), applies it like the CLI (settings, then repositories with access verification), then
  redirects to `/settings/share?msg=imported` with a summary built by the server (numbers of repositories
  added, updated, unreachable; settings written). A document that has become invalid: `400`, nothing
  is modified;
- **choice**: the rewritten settings are taken into account by the running `watchoo serve` only **at
  its next launch** (the summary says so): the configuration of the process is never changed on the
  fly, the interval included (it remains editable for the lifetime of the process, [Synchronization](#53-synchronization-settingssync)). The added
  repositories, on the other hand, are visible and synced right away. The import remains possible
  during a sync, like adding a repository;
- export, preview and apply re-read `config.yaml` from disk on every request (without touching the
  configuration of the process): an export made after an import reflects the new file, and
  re-importing the same file displays "Nothing to apply: this workspace already has this configuration.";
- **one apply at a time** per process: a second, simultaneous one receives `409` and changes nothing;
- the summary gives the number of unreachable or failed repositories (red banner); their names are
  written to the log of the `serve` (`WARN`, `owner/repo` and the error, never an email), and
  `watchoo config import file --dry-run` lists them. A file with several hundred repositories can
  exceed the request timeout (30 s): unprocessed repositories are counted as errors and the import is
  safely run again (or done through the CLI).

#### Common rules

- The settings forms are plain `POST`s (a `303` redirect, or the page displayed again with the error),
  because HTMX does not replace the content on a 4xx response. The repository list is not reloaded at
  the end of a sync (only the quota is).

## Links to profiles (0.5.0)

Everywhere the interface shows a contributor (ranking and chart data table of the contributors page,
contributors and chart table of the repository page, author of the commits of the histories, of the
feed and of the dashboard cards, contributor page), their name leads to **their page** (main link);
if their forge account is known, a **secondary link** "GitHub" opens their profile in a new tab
(`target="_blank"`, `rel="noopener noreferrer"`, like the links to the commits and the repositories),
with the accessible label "GitHub profile of <login>".

- The address comes from the provider (`html_url` of the account, stored in `contributors.profile_url`,
  see [Data model](04-data-model.md#contributors--identified-people)); `internal/web` builds no forge
  address. Only an `https://` address is displayed (`profileURL` template function), otherwise no
  link.
- No link for a contributor known only by their name and their Git email (local Git clones). A
  contributor registered before 0.5.0 (known login, empty address) gets their link as early as the
  next sync (the one that `watchoo serve` launches in the background is enough): the provider builds
  the address from the login (0.6.1, see
  [Data model](04-data-model.md#contributors--identified-people)).

## Activity charts

Two chart shapes (Chart.js 4, embedded, loaded only on the pages that have one): commits per day over
90 days (`activity.DailyCounts`) for the dashboard and the repository detail; commits per week and per
contributor over 12 weeks (`activity.CountContributorWeeks`, series built by `buildContributorChart`
in `internal/web/charts.go`, shared `contributors-chart` template from `partials.html`) for the
contributors page (all the repositories) and the repository detail (its only commits). The contributor
page (0.5.0) reuses both shapes: per day for its commits (`store.ContributorCommitTimes`), and stacked
per week with **one series per repository** (`buildRepoChart`; same counts by
`activity.CountRepoWeeks`).

- **Computed in Go**, by tested pure functions: days and weeks (Monday to Sunday) in the workspace's
  **display timezone** ([Dates](04-data-model.md#dates)); dates read by `store.CommitTimes` (all
  repositories or a single one) and `store.AuthorCommitTimes` (author and date); no email. The names of
  the legend are cleaned (`textclean`) and truncated to 40 characters.
- **Transmission**: JSON in a `<script type="application/json">` (escaped by `html/template`), read by
  `static/app.js` with `JSON.parse` and validated; no data inside JavaScript code (strict CSP). Each
  `<canvas>` declares its shape (`data-chart`: `daily` or `weekly-stacked`), its data (`data-source`),
  its summary (`data-summary`), its optional table (`data-table`) and the page to re-read
  (`data-refresh-url`).
- **Refresh**: the charts are outside the fragments (HTMX removes their `<script>`s); at the end of a
  sync (`sync-finished`), `app.js` re-reads the page (same origin), extracts the data, the summary and
  the table from it with `DOMParser` (which executes nothing; the table is copied with `importNode`,
  never with `innerHTML`) and redraws.
  A chart card is rendered only if the workspace has data when the page loads (at least one tracked
  repository for the dashboard, one known author for the contributors): on a still empty workspace, it
  only appears on the page reload that follows the first sync (known limitation). The two
  charts of the repository detail are always rendered (empty, with their summary, until the first
  commit); they re-read the same page, only once.
- **Colors**: plain bars in the primary color of the theme; contributor series in a categorical palette
  of 8 hues in a fixed order, with a light variant and a dark variant (checked for the common color
  blindnesses and for the contrast against the background of each theme; in the light theme, three
  hues are below 3:1, hence the legend and the data table); "Other contributors" in gray; never a generated color. Axes and grid take the text color of the theme.
  Redrawn on theme change; no animation if the system asks for less motion.
- **Accessibility**: each `<canvas>` has `role="img"` and an `aria-label` that summarizes the series; a
  textual summary is displayed next to the title.

## New-version banner (0.6.0)

`watchoo serve` checks at startup, then every 30 min, whether a newer version of Watchoo has been
released (see [CLI](05-cli.md#self-update-watchoo-update)). When it is one, **all the pages** (except
the public error pages, shown before authentication) display under the navigation bar a discreet
banner (DaisyUI `alert-info alert-soft` alert, `role="status"`): "New version of Watchoo available:
v0.5.0 → v0.6.0.", a "Release notes" link to the page of the release (new tab) and what to do: `watchoo update`
then restart `watchoo serve`; in the Docker image, change the tag of the image. No banner when the
check is disabled (`WATCHOO_NO_UPDATE_CHECK`, set in the Docker image), fails, or the version is up to
date. The banner makes no request: the known version is kept in memory by the process
(`selfupdate.Monitor`).

### 6. Diagnosis (phase 7.4)

For the trainer who supervises the workspace only; "Diagnosis" navigation entry only when the diagnosis is
enabled (`diagnostic.enabled`). Details: [Supervision and diagnosis](12-supervision-diagnostic.md#94-phase-74-human-review-on-the-web).

- **List** (`/diagnostic`): reminder "a lead is never a verdict", leads from newest to oldest (date,
  repository, author, item, level, signals, review status), filter by repository, number of reviewed leads,
  insufficient histories, D4 context, "Measure the history" button (backfill started in the background, one
  at a time; the result shows on reload). No commit message.
- **Levels**: "declared" badge (blue), "probable" (red, phase 7.5), "to review" (orange).
- **Review**: once the lead is reviewed, its level stays shown in grey text, without a badge, and the
  "Review" column carries a colored badge with the decision: "assisted" (purple), "not assisted" (green),
  "undetermined" (grey). Without a review: "not reviewed". Same display in the leads of a repository page.
- **Review sheet** (`/diagnostic/lead`): level; signals (D, R and, since phase 7.5, F) with their description, raw value, personal median
  and z-score; the author's throughput chart over 90 days (lines added per day, day of the lead
  highlighted); for a commit, the neighbouring measured commits (± 3), the **lines behind** each signal (file,
  line number, 20 per signal at most; phase 7.8) and the diff, read from the local clone when shown (never
  stored; diff cut beyond 200 KB; "unavailable" without a clone); D4 context; link to the
  forge; review form (decision, cause if not assisted, confidence, note of at most 2,000 characters). A
  refused input is shown again with the error (400); a saved review returns to the sheet (303) with "Review
  saved" and the reviewer (web interface account, otherwise workspace name).

### 7. Conventions (1.8.0, phase 8.2)

For the trainer only; "Conventions" navigation entry only when the conventions are enabled
(`conventions.enabled`). Disabled: the page explains how to enable them (`conventions.enabled`,
`conventions.since`, restart) and shows no data. Details: [Project conventions](13-conventions.md#72-interfaces).

**Layout (1.7.1)**: the page reads without horizontal scrolling. Each repository is a **card** (two per row
on a wide screen): the rate of conforming commits on top, with a bar, then an "indicator: value" list
(branches, PR titles, tags, milestones, files, outside PR and merge methods, reviews, history, language)
and a **Details** link to the Conventions section of the repository. The contributors table has only five
columns left: the trend is written below the commit rate, the branches below the PR titles. The
**milestone review** is a card per repository: the criteria to look at (not conforming, then unknown, with
their reason) as a list, the conforming criteria grouped on one line ("Conforming: ✓ BR1 ✓ SV1…", label on
hover and for screen readers), then the interval, the due date, the history of the tag, PR3 and PR4. The
long explanatory notes are folded under "About these figures". Since 1.10.0, the three views are **three
distinct pages** linked by tabs ("By repository" `/conventions`, "By contributor" `/conventions/contributors`,
"Milestone review" `/conventions/milestone`), in place of the outline stuck below the navigation bar; each
page computes only what it shows, and the "Conventions" navigation entry stays active on all three. An
address from before (`/conventions?milestone=vX.Y.Z`) is redirected to the review of that milestone.
These pages are computed when read and can take a few seconds: a click on a link that leads to them (the
"Conventions" entry of the navigation, the tabs, "All the repositories" on a repository page) or the
submission of the milestone selector covers the current page with a **loading veil** (the owl of the icon, whose eyes blink and look aside, "Loading…"
and a sentence that explains the wait; `role="status"`), shown after 150 ms so that a fast answer does not
flicker, and removed on a back navigation. Links and forms carry `data-loading`; `static/app.js` positions
the veil through the CSSOM (allowed by the CSP).

- **By repository**: in the order of the workspace, never sorted by conformity: conforming commits (CC1),
  conforming branches (BR1) and the number to review, conforming pull request titles (open and merged
  apart, default titles; "unknown" without API data), conforming tags (SV1), a badge per configured
  milestone (SV2) and the language of the subjects (CC7); since 1.9.0, a **Files** column, one badge per
  family ("CHANGELOG 6/8 · 1 unknown"), or "unknown" with its reason (phase 8.3); since 1.10.0, the badge of
  a milestone with a due date is followed by its due-date badge (on time, late, undetermined), and a
  **History and versions** column gives the rewrites of the default branch, the tags rewritten or deleted,
  the under-versioned bumps, the pre-release and precedence warnings and the `feat`/`fix` commits since the
  CHANGELOG (phase 8.4); since 1.11.0, an **Outside PR, merge methods** column: commits outside a pull
  request out of those of the first parent of the default branch (PR3) and the badge of the allowed merge
  methods (BR5); since 1.12.0, a **Merged PRs reviewed** column: "r/k reviewed · u not read yet" (PR4);
  since phase 8.8, a **GitHub Actions** line: the number of workflows (TL6, "no workflow" if none), then the
  number of runs recorded by GitHub and the date of the last one (TL7), with a "last run failed" badge, or
  "runs unknown" with the reason (local Git mode, Actions disabled, not read yet).
- **By contributor**: by name, never sorted by conformity: conforming commits (CC3), the trend (before /
  since the last final tag), conforming pull request titles and branches (head branches of their pull
  requests only), and since 1.11.0 the commits they wrote that arrived outside a pull request (PR3); since
  1.12.0, **Reviews received**: "r/k reviewed · n received" (PR4 of their merged pull requests and reviews
  received on their pull requests; "n received" alone without a merged pull request read, "—" without any pull request read; the reviews given are not counted). Tags, milestones and branches without a pull request are never attributed to a person.
- **Milestone review** (`?milestone=vX.Y.Z`, first configured milestone by default; a milestone that is not
  in `conventions.tags.milestones`: 400): a repository × criterion table (CC1 on the interval of the
  milestone, BR1, SV1, SV2; since 1.9.0 CL9, CL8, RD1, RD2 installation section, RD3, DOC1 and DOC3, read on
  the tree of the milestone tag; tag absent: "unknown" with the reason of SV1; since 1.10.0 SV3 after SV2,
  and SV2 judges the due date; since 1.11.0 PR3 after BR1, with "PR3: n outside a pull request of m commits (u undetermined)"
  under the result; since 1.12.0 PR4 after PR3, with "PR4: r/m merged pull requests reviewed (u not read
  yet) (#n, …)" under the result), each cell "conforming", "not conforming" or "unknown" with its reason, then
  "k/n criteria conforming, u unknown", the due date and the history of the tag (1.10.0) and the interval
  read; no global grade. Without a start date:
  "Not evaluable: missing start date". No milestone configured: a dedicated text.
- The workspace syncs from the clones only: a note says that pull requests and releases are unknown.
- No commit message, no pull request title or description; computed when read, nothing is stored, except the file
  criteria, computed by the sync and kept in a cache (codes, states and counters only).

## Navigation

```mermaid
flowchart LR
    DASH["Dashboard"] --> REPO["Repository detail"]
    DASH --> CONTRIB["Contributors"]
    DASH --> SET["Settings: repositories"]
    SET --> SETC["Settings: contributors"]
    SET --> SETS["Settings: synchronization"]
    SET --> SETP["Settings: sharing"]
    PERSON --> SETC
    REPO --> CONTRIB
    CONTRIB --> REPO
    CONTRIB --> PERSON["Contributor page"]
    REPO --> PERSON
    DASH --> PERSON
    PERSON --> REPO
    DASH --> DIAG["Diagnosis (if enabled)"]
    DIAG --> LEAD["Review sheet"]
    DASH --> CONV["Conventions (if enabled)"]
    CONV --> REPO
    CONV --> PERSON
```

The footer of every page carries a **Documentation** link (1.6.1) to the contents of the online documentation
in the page's language: `documentation/en/README.md` in English, `documentation/fr/README.md` in French
(the language chosen with the EN / FR selector, else the workspace's), followed by a **GitHub** link, with the
GitHub icon (inline SVG), to Watchoo's repository. Both open in a new tab, without a `Referer` header.
Since 1.8.0, the footer ends with the credit "Created by Studoo Labs" (plain text, no link).

## Logo and icons

The logo is a pixelated owl ("watch-hoo"), drawn like the text versions: a solid head with pointed
ears, two square magenta eyes with green pupils and a beak cut out of the shape. The name "WATCHOO" is
in geometric letters (no font required), the two "OO" in green, like the pupils. The files are in
[`assets/logo/`](../../assets/logo/); the three `watchoo-logo-final*.svg` are the reference, all the
others are derived from them:

| File | Usage |
| --- | --- |
| `watchoo-logo-final.svg` | Owl alone, for light background (reference) |
| `watchoo-logo-final-nom.svg` | Owl and name, for light background (README, header of the pages in light theme) (reference) |
| `watchoo-logo-final-light-nom.svg` | Name alone, for light background (reference) |
| `watchoo-logo-final-dark.svg` | Owl alone, for dark background |
| `watchoo-logo-final-nom-dark.svg` | Owl and name, for dark background (README, header of the pages in dark theme) |
| `watchoo-logo-final-light-nom-dark.svg` | Name alone, for dark background |
| `watchoo-icone.svg` | Owl on a rounded white square: SVG favicon, web manifest, source of the PNG and ICO icons |
| `watchoo-icone-anime.svg` | The same icon with moving eyes (blinks, glance aside; SMIL animation, no script nor style sheet): loading veil of the web interface |
| `favicon.ico` | Favicon: 16, 32 and 48 px |
| `apple-touch-icon.png` | Home screen shortcut on iOS (180 px, opaque white background) |
| `icon-192.png`, `icon-512.png` | Web manifest |

Colors: head and letters `#000000` (variants for dark background: `#f8fafc`), eyes `#d500f9`, pupils
and "OO" `#00e676` (outline of the pupils `#19a53e`); background of the icons `#ffffff`. The header of
the pages displays the version that follows the effective DaisyUI theme (`dark:` Tailwind variant
defined in `input.css`, on the `data-theme` attribute or `prefers-color-scheme`). The files used by
the interface are copied into `internal/web/static/` (`make logo`) and embedded with `embed`; a test
checks that the copies are identical. A minimal web manifest (`/manifest.webmanifest`) references the
icons.

### Text versions (CLI and TUI)

The same owl exists in several text versions, chosen according to the situation and the terminal:

| File | Size | Usage |
| --- | --- | --- |
| `ascii-mini.txt` | 8 × 3, Unicode blocks | [Header card](05-cli.md#header-card) of the CLI, header of the configuration files (`config.yaml`), header of the TUI |
| `ascii-mini-pur.txt` | 8 × 3, pure ASCII | Header card of the CLI if the terminal does not handle Unicode |
| `ascii-mini-nom.txt` | 44 × 4, Unicode blocks | Header of the TUI, with the name |
| `ascii-blocs.txt` | 16 × 8, Unicode blocks | Welcome screen of the TUI |
| `ascii-blocs-nom.txt` | 53 × 8, Unicode blocks | Same, with the name |
| `ascii.txt` | 16 × 8, pure ASCII | Welcome screen of the TUI if the terminal does not handle Unicode |
| `ascii-nom.txt` | 53 × 8, pure ASCII | Same, with the name |

The mini version, in pure ASCII:

```
|\    /|
| o##o |
\##\/##/
```

The versions with the name fit in 80 columns; if the terminal is narrower than the version with the
name, the version without the name is displayed.

The owl takes the text color of the terminal and its eyes that of the background: it adapts on its own
to light and dark terminals. In the header card of the CLI, the pupils are colored green (ANSI
sequences); in the TUI, with lipgloss; without color (`NO_COLOR`, redirected output), the drawing stays
readable in monochrome.

These files are embedded in the binary by the `internal/logo` package. As `go:embed` cannot climb out
of the package, `internal/logo/art/` keeps a copy of them: after a change to `assets/logo/*.txt`,
`make logo` redoes the copy, and a test checks that it is identical, byte for byte.

## Background synchronization

`watchoo serve` also runs the periodic sync (`--interval`, **30 min** by default, **15 min** minimum,
can be disabled with `--interval 0`). Manual sync remains possible at any time (dashboard and
settings for all repositories, detail page for a single one). During a sync, HTMX displays its progress. The pages
reflect the state of the database; HTMX refreshes the relevant fragments.

How it works (`wsync.Coordinator`, a single one per process, which reuses the engine):

- **a single sync at a time** in the process: a manual request during a sync is refused with the
  message "Sync already running: wait for it to finish."; an automatic sync that falls during a
  sync is skipped. A manual sync does not shift the next automatic sync. The lock in the database
  (`sync_runs`) and the quota guard remain those of the engine: a `tui` or a `watchoo sync` launched at
  the same time does not sync the same repository twice;
- **at startup**, a sync is launched right away only if the last completed sync (`sync_runs`) dates
  back more than one interval; otherwise, the first one takes place one interval after it;
- **progress**: the sync status (navbar) is a fragment that refreshes every 2 s during a sync
  (finished repositories / total, repository in progress), and every 30 s otherwise, to see an
  automatic sync start (or one launched from another tab). **Choice**: this 30 s polling continues once
  the sync is over; it costs only an in-memory read of the state of the coordinator (no GitHub call, no
  database query) and a fragment of a few hundred bytes. When it notices the end of a sync, its
  response carries the `HX-Trigger: sync-finished` header, and the fragments of the pages (cards, feed,
  history…) as well as the charts reload. Outside a sync, it gives the summary of the last one:
  repositories in error, postponed, and the number of **warnings** (pull requests, releases or tags
  not read, local Git clone unavailable…). Since 1.3.0, this badge opens a menu (`<details>`) that lists
  the repositories concerned, each linked to its page with the short label of its warning (or their
  number); the polling pauses while the menu is open. A sync launched from the
  interface and already finished when the response is rendered (immediate failure of the engine,
  repository synced quickly) carries this header as early as the response to the `POST`. The sync
  buttons ("Sync now", "Sync this repository")
  and the one that deletes a repository are never disabled at render time: most are outside the
  reloaded fragments and would remain unusable after the end of the sync; it is the `POST` that refuses
  ("Sync already running: wait for it to finish.", deletion refused during a sync);
- the token is asked again from `gh` at each sync by the engine; it is never sent to the browser;
- **shutdown** (Ctrl+C, SIGTERM): the server stops accepting requests and finishes those in progress
  (10 s at most), the running sync is canceled (its `sync_runs` are closed as "sync canceled") and awaited (10 s at most), then the database is closed.

## Security

- Listening on **`127.0.0.1:8080` by default** (`web.addr`, `--addr` option).
- Tracked repositories are mainly **private**: the interface displays their content (commit messages,
  authors); it displays **no email**.
- When listening anywhere else than on the loopback (`127.0.0.0/8`, `::1`, `localhost`; an empty host
  or `0.0.0.0` listens on all interfaces), **authentication is mandatory**: Watchoo refuses to start
  without basic authentication configured, unless one states explicitly that an authenticating reverse
  proxy is in place.
  - **Basic authentication**: username `web.auth.username` in the config, password **only** in the
    `WATCHOO_WEB_PASSWORD` environment variable (12 characters at least; never in a settings file,
    never logged). Constant-time comparison (SHA-256 checksums, `crypto/subtle`). It applies to all
    addresses, static files included, and can also be enabled when listening locally. Without HTTPS,
    the password travels in clear over the network: prefer an HTTPS reverse proxy.
  - **Reverse proxy**: `web.trusted_proxy: true` allows starting without basic authentication, with a
    warning at startup. The check of the `Host` header **remains active**: a proxy does not protect
    against a rebound page that reaches Watchoo directly (even with Watchoo on `127.0.0.1` and the
    proxy on the same machine). `web.allowed_hosts` lists the public names that the proxy passes in
    `Host` (e.g. `["watchoo.example.org"]`, without port); outside the loopback, it is **mandatory**
    with `web.trusted_proxy` without basic authentication (refusal to start otherwise). On the
    loopback, without this setting, only local names pass (the case of a proxy that passes
    `Host: 127.0.0.1:8080`, like nginx by default; Caddy passes the public name, to be listed).
- **DNS rebinding**: a request whose `Host` header is neither `localhost`, `127.0.0.1`, `[::1]` (or the
  listened host) followed by the listened port, nor a name from `web.allowed_hosts` (with any port) is
  refused (`421`), with a page that shows nothing of the workspace. The check applies when listening
  locally, behind a reverse proxy declared without basic authentication, and as soon as
  `web.allowed_hosts` is set. It is lifted only outside the loopback with basic authentication and
  without `web.allowed_hosts`: the browser does not send the credentials on behalf of another site.
- **CSRF**: no action in `GET`; every request that modifies something is a `POST`, checked twice:
  origin (`http.CrossOriginProtection`: `Sec-Fetch-Site`, otherwise `Origin` compared to `Host`) and
  random token (`HttpOnly`, `SameSite=Strict` cookie, named with the port, sent back in the
  `csrf_token` field or the `X-CSRF-Token` header that HTMX adds thanks to `hx-headers`). Failure:
  `403`, nothing is modified. The cookie is only set with an HTML page or fragment, never with a static
  file (`/static/…`, icons, manifest).
- **Methods**: `HEAD` is accepted everywhere `GET` is (same response, without a body); another method
  on a known route gives `405`.
- **Headers**: strict `Content-Security-Policy` (`default-src 'self'`; `img-src 'self' https://avatars.githubusercontent.com data:`;
  `script-src 'self'` and `style-src 'self'`, without `unsafe-inline` nor `unsafe-eval`;
  `frame-ancestors 'none'`…), `X-Content-Type-Options: nosniff`, `Referrer-Policy: no-referrer`,
  `X-Frame-Options: DENY`; pages and fragments in `Cache-Control: no-store`. Verified: HTMX 2 and
  Chart.js 4 work under this policy, HTMX being configured by the `<meta name="htmx-config">` tag (no
  injected `<style>`, no `eval` hence no `hx-on` nor event filters, no `<script>` executed in a
  fragment, no history kept in `localStorage`). No inline script nor style in the templates.
- **Escaping**: `html/template` everywhere; no `template.HTML` built from data; the texts coming from
  the database also go through `textclean` (control characters).
- **Access log** (`slog`, info level): method, route pattern (`/repos/{id}`), code, duration; never
  the query string, an IP address, a header nor personal data.
- **Log**: a quota read interrupted (page left, `serve` stopped: canceled context) is logged at
  `debug`; the other quota read failures, as a warning.
- **Limits**: server timeouts (`ReadHeaderTimeout` 5 s…), request body capped at 64 KiB (1 MiB plus
  64 KiB for `POST /settings/import` and `POST /settings/import/apply`, which carry a file; beyond
  that: `413`, nothing is applied), repository and contributor IDs validated by the route (1 to 18
  digits).
- The GitHub token is never displayed nor sent back to the browser.
