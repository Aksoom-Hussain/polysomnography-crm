# Data model

Summary: a `patients` row groups the recordings of one person; one `studies` row
per recording holds identity (encrypted), scoring
settings, the analysis JSON and thesis covariates; child tables hold edits,
questionnaires, MSLT naps, attachments and the audit trail.

## users

`id, name, email, password, role (admin | clinician | researcher), job_title,
department, suspended_at, timestamps`. Accounts are suspended, never deleted.
`SeesIdentity()` is true for admin and clinician.

## patients

| Column | Type | Notes |
| --- | --- | --- |
| code | string | Random pseudonym (`PT-...`), shown to researchers and in exports |
| name, hospital_code, birthdate, sex | encrypted string | From the EDF header of the first recording; later recordings fill blanks |

`actions.AssignPatient` files each imported study. `Patient.Matches` compares the
hospital codes when both sides have one, else the names; two different
birthdates never match. A profile left without recordings by a move is deleted.

## studies

| Column | Type | Notes |
| --- | --- | --- |
| subject_code | string | Random pseudonym, used in file paths and exports |
| patient_id | FK patients, nullable | Set on import; changed with `PUT /studies/{study}/patient` |
| patient_name, patient_code, birthdate, sex, recorded_on, original_filename | encrypted string | From the EDF header, AES-256 with `APP_KEY`; never sent to researchers |
| raw_path | string | Identified copy under `storage/edf/raw/` |
| deidentified_path, deidentified_sha256, deidentified_at | nullable | Set by the de-identify job |
| research_consent | bool | Researchers see a study only when consent and de-identified copy both exist |
| duration_seconds | float | Recording length |
| signals | JSON `[]edf.Signal` | Channel label, unit, sample rate, physical range |
| analysis_status | `queued`, `running`, `done`, `failed` | |
| analysis_error | text | Script error on failure |
| analysis | JSONB | Full `analyze.py` output, see analysis-pipeline.md |
| analyzed_at | timestamp | |
| lights_out_seconds, lights_on_seconds | float, nullable | Seconds from recording start; bound the scored period |
| study_type | string | `diagnostic`, `titration`, `split_night`, `hsat`, `mslt`, `mwt`; non-diagnostic types add analysis warnings |
| supplemental_o2 | bool | Reported with oximetry |
| biomarkers | JSON | Thesis blood results, entered by hand (below) |
| height_cm, weight_kg, neck_cm | float, nullable | Optional; BMI derived. Fill STOP-Bang B and N |
| overnight_study_id | FK studies, nullable | Set on an MSLT/MWT study; points at the overnight PSG it follows |
| imported_by | FK users | |

`biomarkers` keys: `collected_on`, `il6_pg_ml`, `il8_pg_ml`, `tnf_alpha_pg_ml`,
`fasting_glucose_mg_dl`, `total_cholesterol_mg_dl`, `triglycerides_mg_dl`,
`hdl_mg_dl`, `ldl_mg_dl`.

## scoring_edits

`study_id, user_id, kind (epoch | add | delete | reset | import | import_events), epoch, stage, event JSONB, staging JSONB, events JSONB, created_at`.
Append-only log of manual scoring. On each analysis run the edits are replayed
over the automatic result; `reset` clears earlier edits. `import` carries a whole manual hypnogram in `staging`
(`{format, stages}`, one stage per 30 s epoch) and replaces earlier epoch stages, not events.
`import_events` carries one group's complete event list in `events` (`{group, events}`, group respiratory, desaturation,
arousal or plm) and replaces the automatic events of that group and earlier edits to them.

## questionnaires

`study_id, entered_by, instrument (stop_bang | ess | fss), language (en | hi),
administered_on, items JSONB int array, total`. Unique per study and instrument;
saving again replaces. Item ranges: STOP-Bang 8 x 0-1, ESS 8 x 0-3, FSS 9 x 1-7.
Totals are computed server side. Item wording is never stored or shown (licence).

## mslt_naps

`study_id, entered_by, nap (1-5), lights_out, lights_on, sleep_latency_min
(null = no sleep, counted as 20), rem_latency_min (null = no REM), tst_min,
n1_min, n2_min, n3_min, rem_min`. Unique per study and nap. Entered on the
overnight study. `models.SummarizeMSLT` gives mean sleep latency, SOREMP count
and the thesis group (only with all 5 naps; MSL <= 8 min = sleepy OSA).

## study_attachments

`study_id, uploaded_by, kind (stop_bang | ess | fss | consent | other),
original_name, path, content_type, size`. PDF/JPEG/PNG/WebP up to 10 MB on the
private disk. Admin and clinician only, because scans carry the patient name.

## ai_summaries

Drafts by the local language model (workflows.md, section 11). `patient_id` or `group_by`
says what it is about; `scope` (`clinical` | `research`) which roles may read it;
`status` (`queued`, `running`, `done`, `failed`), `error`, `model`. `facts` JSONB is everything the
model was given (age, sex, flags, values; no name, code or date) and the source of every value shown.
`overview` holds only sentences the facts support, `removed` counts the rest, `key_measures` lists labels from `facts`.
The latest row is shown.

## audit_logs

`user_id, study_id, target_user_id, action, ip, created_at`. Append-only (enforced by the
database). `target_user_id` is the account an account change was made to. Written for login, logout, every study view, export, consent change,
de-identification, edit, record save, and profile, password, role and suspension change.
