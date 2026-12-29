# Architecture

Summary: Laravel for Go web app (Postgres, queue worker) with an Inertia React
frontend and a Python analysis script called as a subprocess.

## Stack

- Backend: Go, `go.laravel.com` v0.3.0. Entry `main.go`, wiring in `bootstrap/app.go`.
- Database: PostgreSQL (`polysomnography`). Migrations in `database/migrations/`, registered in `migrations.go`.
- Frontend: Inertia v3, React, TypeScript, Tailwind, built by Vite. Pages in `resources/js/pages/`, shared panels in `resources/js/components/`, types in `resources/js/types.ts`.
- Analysis: `analysis/analyze.py` in its own venv `analysis/.venv` (YASA 0.8.1, MNE, SciPy). Tests: `analysis/test_analyze.py`. `analysis/group_tests.py` runs the comparison statistics.
- AI summaries: Ollama on `127.0.0.1:11434` (`OLLAMA_URL`, `OLLAMA_MODEL`), called by the `WriteSummary` job through `support/ollama`. Optional; `start.cmd` starts it with cloud models off.
- Run everything locally with `laravel dev` (Go server, queue worker, Vite). App on http://localhost:8000.
- Or run it with Docker (`compose.yaml`), on http://localhost:8080: see [docker.md](docker.md).

## Folders

| Path | Role |
| --- | --- |
| `routes/web.go` | All web routes (session auth) |
| `handlers/<resource>/` | One package per resource or sub-resource, CRUD verbs only |
| `actions/` | Domain operations shared by handlers, jobs and commands (import, de-identify, analyse, audit, study links, scoring history) |
| `models/` | Models plus their `auth.Ability` policies |
| `jobs/` | `AnalyzeStudy`, `DeidentifyStudy`, `WriteSummary` queued jobs |
| `commands/` | `studies:import`, `studies:analyze` |
| `support/edf/` | EDF/EDF+ header and signal reader, de-identifier, windowed min/max reader for the viewer |
| `storage/edf/` | Raw and de-identified recordings (git-ignored, mode 0600) |
| `storage/app/private/` | Questionnaire and consent scans |
| `tests/feature/` | HTTP feature tests (`tests.New(t)`) |
| `docs/` | This knowledge base |

## Interface

- Every signed-in page uses `layouts/AppLayout.tsx` (navigation, toast) and starts with `PageHeader` from `components/ui.tsx`, which also holds badges, yes/no cells, empty states and the identity strip. Icons are in `components/Icon.tsx`.
- Colours and the shared classes `btn`, `btn-primary`, `input`, `card`, `link`, `data-table` and `entry` are in `resources/css/app.css`. One primary button per form or header. Violet is kept for manual scoring, amber for patient identity and warnings.
- `entry` marks data entry inside the report; it never prints.
- Dark mode redefines the colour tokens in `app.css`; there are no `dark:` classes. Use `bg-surface` (not `bg-white`), `bg-canvas`, `text-brand-ink` for blue text and `var(--event-*)` for event colours. `slate-50` is always the faintest step and `slate-900` the text. Print is always light.
- `components/theme.ts` holds the choice (light, dark or the device's), kept per browser in `localStorage`; the inline script in `views/app.html` applies it before the first paint. Canvases redraw through `useThemeShown`.
- The study page has three tabs: Results, Signals and scoring, Settings and release. The signal viewer stays mounted when hidden and takes `active`, so its keys cannot stage an epoch nobody sees.

## Request flow

1. Route in `routes/web.go` calls a handler, e.g. `studyreports.Show`.
2. Handler loads the study with `model.FromRoute`, checks the policy, and hides studies the user may not see with 404.
3. Identity fields are only decrypted and sent when `user.SeesIdentity()` (admin, clinician).
4. Every read of patient data, export or edit is written to `audit_logs` via `actions.Audit`.
5. Handler returns an Inertia page or `web.Back()` with a flash.

## Analysis flow

1. Import (`laravel studies:import file.edf`) copies the EDF under a random subject code and encrypts header identity.
2. A clinician starts analysis (`POST /studies/{study}/analysis`) or runs `laravel studies:analyze`.
3. `jobs.AnalyzeStudy` calls `actions.AnalyzeStudy`, which runs `analyze.py` with the study's lights out/on, study type, O2 flag and manual scoring edits on stdin.
4. The script prints one JSON document; it is stored in `studies.analysis` with `analysis_status = done` or `failed` plus the error.
5. Manual epoch and event edits are stored in `scoring_edits` and re-applied on each re-run; `restage=false` keeps the stored automatic hypnogram.
