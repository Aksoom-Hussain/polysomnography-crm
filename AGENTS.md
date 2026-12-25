# Guide for agents

Read this first. It applies to every agent (Claude, Codex, Cursor and others)
working in this repository. App-level conventions are in `app/AGENTS.md`;
read that before changing code.

## Orient

1. Read `README.md` for what the product is.
2. Read `app/docs/app/README.md` and open the one topic file you need:
   architecture, data model, routes and access, analysis pipeline, workflows, glossary.
3. For scoring rules read `app/docs/aasm/` and cite rule IDs (e.g. `VIII.1.D.1A`).
   Thresholds come from `app/docs/aasm/aasm-v3.json`; never hard-code them elsewhere.
4. For thesis endpoints, eligibility, grouping and questionnaires read `app/docs/thesis/`.

## Where to make a change

| Change | Go to |
| --- | --- |
| New page or panel | `app/resources/js/pages/`, `app/resources/js/components/`, types in `types.ts` |
| New route | `app/routes/web.go` plus a handler package in `app/handlers/<resource>/` (CRUD verbs only) |
| New column or table | new forward-only migration in `app/database/migrations/`, register it in `migrations.go`, update the model |
| Permission rule | policy next to the model in `app/models/` |
| Scoring or metric | `app/analysis/analyze.py` and its test in `test_analyze.py` |
| Shared domain logic | `app/actions/` |
| Thesis export column or compared measure | `app/actions/dataset.go` (`Columns`) and `app/docs/thesis/README.md` |
| Comparison grouping | `app/actions/comparison.go` (`Groupings`) |

## How to work

- Use the framework docs for the installed `go.laravel.com` version (skill `writing-laravel-go-apps`); do not guess APIs from PHP Laravel.
- Match sibling files. Keep handlers lean, comments rare.
- Every change ships with a check: a feature test in `app/tests/feature/` or a test in `test_analyze.py`.
- After a change run, from `app/`: `go test ./...`, `go vet ./...`, `npm run types:check`, `npm run check`, and the Python tests if analysis changed.
- Update the matching file in `app/docs/` when behaviour, columns, routes or endpoints change.
- Run the app with `laravel dev` from `app/` (http://localhost:8000).

## Rules that must not break

- **Patient privacy**: identity (name, code, birthdate, sex, recording date, file name) stays encrypted and only reaches admin/clinician. Researchers get 404 for studies that are not consented and de-identified. Raw recordings are never downloadable. Log reads and changes with `actions.Audit`.
- **Never commit** `*.edf` recordings, uploaded scans, `.env`, or the AASM manual PDF.
- **Licences**: ESS and FSS are paper-only. Store item scores entered from paper; never show question wording on screen.
- **Analysis results**: changing `analyze.py` changes stored numbers only after a re-run; say so when reporting.
- **Git**: commit only when asked, under the configured user, with plain messages and no AI attribution.
