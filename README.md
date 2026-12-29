# Polysomnography CRM (PSG Manager)

Study manager for overnight polysomnography (PSG) and daytime MSLT/MWT
recordings, built for an MD thesis comparing sleepy and non-sleepy obstructive
sleep apnea (OSA) by MSLT. It imports EDF/EDF+ files, scores them against the
AASM Scoring Manual v3, lets clinicians review and correct the scoring, collects
the thesis covariates, and exports one de-identified row per subject.

## What it does

- **Import and privacy**: EDF files stored under random subject codes; patient identity encrypted at rest; de-identified copies for researchers; append-only audit log.
- **Patient profiles**: every recording is filed under the patient its EDF header names; a daytime recording after an overnight study is linked as its MSLT.
- **Automatic scoring**: sleep staging (YASA), respiratory events (AHI, AHI 4%), oximetry (ODI, nadir, hypoxic burden), arousals, cardiac events and ECG pauses, periodic limb movements.
- **Sleep microstructure**: N2/N3 spindles (slow and fast) and slow waves, slow-wave–spindle coupling, absolute and relative power, slow-wave decline across the night, with arousal time left out.
- **Review**: signal viewer with AASM display filters, hypnogram, epoch and event editing with full history; import of manual staging (DOMINO sleep profile, EDF+, CSV) with its agreement (Cohen's kappa) against the automatic staging, and of DOMINO's scored events.
- **Report**: printable PSG report with body measurements, STOP-Bang/ESS/FSS scores, blood results, scanned forms and MSLT naps.
- **Comparison**: all analysed patients side by side, grouped by sleepiness, OSA severity, sex or BMI, one baseline night each, with the protocol's statistical tests and correlations.
- **AI summaries** (optional): a language model on the same computer (Ollama; set `OLLAMA_MODEL` in `app/.env` to an installed model) words the results of a patient or a comparison; each sentence is checked against the data.
- **Thesis export**: CSV of every endpoint per subject, no identifying data.

## Roles

| Role | Can |
| --- | --- |
| admin | everything, plus users, de-identification and audit log |
| clinician | see identity, score, enter records |
| researcher | read de-identified studies and the thesis export |

The illustrated **[user manual](app/README.md)** explains every screen, step by step.

## Run with Docker

Only [Docker Desktop](https://www.docker.com/products/docker-desktop/) is needed. On Windows, double-click
`docker-start.cmd`. The first start builds the app and takes several minutes; then it opens http://localhost:8080.

- Sign in as `admin@example.com` with the password `password`, and change the password of all three accounts below.
- **Back up the new file `.env`** in the project folder. It holds the key to the patients' names.
- After `git pull`, run `docker-start.cmd` again: it updates the app and keeps the data. Stop it with `docker compose stop`.
- It starts empty and separate from an installation run with `start.cmd`.

macOS and Linux, backup, restore, moving existing data in, and AI summaries: [Docker guide](app/docs/app/docker.md).

## Quick start without Docker

```sh
cd app
cp .env.example .env            # set DB credentials and APP_KEY
createdb -h 127.0.0.1 -U postgres polysomnography
laravel migrate --seed
python3 -m venv analysis/.venv && analysis/.venv/bin/pip install -r analysis/requirements.txt
npm install
laravel studies:import /path/to/recording.edf
laravel dev                     # http://localhost:8000
```

On Windows, once `app/.env` and the `polysomnography-postgres` Docker container exist, run `start.cmd`
(or double-click it). It starts the database, installs missing packages, migrates and runs the app.
If the app is already running it is replaced, so run it again to pick up new code.
Use `start.cmd -Port 8010` for another port.

Seeded logins (password `password`): `admin@example.com`, `clinician@example.com`, `researcher@example.com`.

## Repository layout

| Path | Contents |
| --- | --- |
| `app/` | The application (Go backend, React frontend, Python analysis) |
| `compose.yaml`, `docker-start.cmd`, `app/Dockerfile` | Docker setup |
| `app/README.md` | User manual for administrators, clinicians and researchers |
| `app/docs/app/` | How the application works: architecture, data model, routes, analysis, workflows |
| `app/docs/aasm/` | AASM Scoring Manual v3 knowledge base and `aasm-v3.json` rule parameters |
| `app/docs/thesis/` | Thesis protocol, endpoints, questionnaire scoring and licences |
| `AGENTS.md` | Guide for coding agents working in this repository |

Recordings (`*.edf`) and the AASM manual PDF are git-ignored and must never be committed.

## Tests

```sh
cd app
go test ./...
analysis/.venv/bin/python analysis/test_analyze.py
analysis/.venv/bin/python analysis/test_group_tests.py
analysis/.venv/bin/python analysis/test_domino_to_edf.py
npm run types:check && npm run check
```
