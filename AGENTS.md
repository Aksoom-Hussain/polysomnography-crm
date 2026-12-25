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

## Commit and push

When a feature or fix is finished, commit and push it without asking. Do this in every chat that changes files.

1. **Branch**: never commit to or push `main`. If you are on `main`, create a branch named after the feature from an up-to-date `origin/main` (`git fetch`, then `git switch --no-track -c <feature> origin/main`). Otherwise stay on the current feature branch.
2. **Other chats**: they may share this folder. While it holds changes you did not make, do not switch branch, stash, reset or discard anything.
3. **Check**: run the checks under "How to work". If one fails, fix it first; if you cannot, do not commit, and say what failed.
4. **Stage by path**, only files you changed for this feature; never `git add -A` or `git commit -a`. If another chat also changed one of them, ask before committing that file.
5. **Read `git diff --cached`** before committing. Stop if it holds patient details, recordings, scans, passwords or `.env` values.
6. **Commit** one feature or fix at a time, with a message that says what changed.
7. **Push** with `git push -u origin HEAD`. Never force-push. If the push is rejected, stop and report it.
8. **Report** the branch, the commit and the check results.

Open or merge a pull request only when asked.

## Rules that must not break

- **Patient privacy**: identity (name, code, birthdate, sex, recording date, file name) stays encrypted and only reaches admin/clinician. Researchers get 404 for studies that are not consented and de-identified. Raw recordings are never downloadable. Log reads and changes with `actions.Audit`.
- **Never commit** `*.edf` recordings, uploaded scans, `.env`, or the AASM manual PDF.
- **Licences**: ESS and FSS are paper-only. Store item scores entered from paper; never show question wording on screen.
- **Analysis results**: changing `analyze.py` changes stored numbers only after a re-run; say so when reporting.
- **Git**: commit and push finished work as described in "Commit and push", under the configured user, with plain messages and no AI attribution.
