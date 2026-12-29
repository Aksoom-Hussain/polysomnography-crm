# Routes and access

Summary: every route, the handler package behind it, and which roles may use
it. Researchers get 404 (not 403) for studies they may not see.

| Method | Path | Handler | Who |
| --- | --- | --- | --- |
| GET/POST | /login | sessions.Create / Store | guests |
| POST | /logout | sessions.Destroy | any user |
| GET | /dashboard | dashboards.Show | any user; counts and codes only, over the studies the role may see; to-do list for admin/clinician, latest activity for admin |
| GET, PUT | /profile | profiles.Show / Update | any user, own name, job title and department |
| PUT | /profile/password | passwords.Update | any user; needs the current password, signs out other devices |
| GET | /patients | patients.Index | all; researchers see patients with a research-ready study, by code only |
| GET | /patients/{patient} | patients.Show | same; researchers get only the research-ready recordings, else 404 |
| POST | /patients/{patient}/summary | patientsummaries.Store | viewers of the patient; queues `WriteSummary` |
| POST | /comparison/summary | comparisonsummaries.Store | all, over their own cohort; queues `WriteSummary` |
| GET | /comparison?group_by= | comparisons.Index | all; same cohort rule as the thesis export. The group tests load in a second request (`tests`) |
| GET | /studies | studies.Index | all; researchers see only consented, de-identified studies |
| POST | /studies | studies.Store | admin, clinician; EDF upload (up to 8 GB a request), files each under its patient and queues analysis |
| GET | /exports/thesis | thesisexports.Show | all; researchers only research-ready rows |
| GET | /studies/{study} | studies.Show | viewers of the study |
| PUT | /studies/{study} | studies.Update | admin, clinician (lights, study type, O2) |
| GET | /studies/{study}/signal | studysignals.Show | viewers; windowed min/max per channel for the viewer, `filter=true` applies the AASM display filter (`docs/aasm/aasm.go`) |
| GET | /studies/{study}/export | studyexports.Show | viewers; de-identified EDF only |
| POST | /studies/{study}/analysis | studyanalyses.Store | admin, clinician; queues `AnalyzeStudy` |
| POST | /studies/{study}/scoring-edits | scoringedits.Store | admin, clinician |
| POST | /studies/{study}/staging | studystagings.Store | admin, clinician; needs an analysis. Reads up to 5 files: a manual hypnogram and DOMINO event lists (`support/hypnogram`). Keeps the stages and events, not the files |
| GET | /studies/{study}/report | studyreports.Show | viewers; identity, attachments, STOP-Bang prefill and links only for admin/clinician |
| PUT | /studies/{study}/biomarkers | studybiomarkers.Update | admin, clinician |
| PUT | /studies/{study}/measurements | studymeasurements.Update | admin, clinician |
| PUT | /studies/{study}/patient | studypatients.Update | admin, clinician; move to another patient, or null for a new profile |
| PUT | /studies/{study}/overnight-study | overnightlinks.Update | admin, clinician; MSLT/MWT studies only, same patient |
| POST | /studies/{study}/questionnaires | questionnaires.Store | admin, clinician |
| POST, DELETE | /studies/{study}/mslt-naps[/{nap}] | msltnaps.Store / Destroy | admin, clinician |
| POST, GET, DELETE | /studies/{study}/attachments[/{attachment}] | studyattachments.Store / Show / Destroy | admin, clinician |
| POST | /studies/{study}/deidentification | deidentifications.Store | admin |
| POST, DELETE | /studies/{study}/consent | consents.Store / Destroy | admin, clinician |
| GET, POST | /users | users.Index / Store | admin |
| GET, PUT | /users/{user}/edit, /users/{user} | users.Edit / Update | admin; own role is locked |
| PUT | /users/{user}/password | userpasswords.Update | admin, not for their own account |
| POST, DELETE | /users/{user}/suspension | suspensions.Store / Destroy | admin, not for their own account |
| GET | /audit | auditlogs.Index | admin |
| GET | /api/version | routes/api.go | public |

## Policies (`models/study.go`)

- `ViewStudy`: admin/clinician always; researcher only if `IsResearchReady()` (consent and de-identified copy), else 404.
- `ViewPatient`: admin/clinician always; researcher only with at least one research-ready study, else 404.
- `ImportStudies`: admin/clinician.
- `EditStudy`, `AnalyzeStudy`, `RecordConsent`: admin/clinician.
- `DeidentifyStudy`: admin.
- `ExportStudy`: needs a de-identified copy; researcher also needs research-ready.
- `FileFor(user)`: admin/clinician read the raw file, researchers the de-identified one.

## Accounts and roles

- The three roles are fixed in `models/user.go`; an administrator assigns them on `/users`. `models.Permissions` builds the "What each role can do" table by asking the policies, so add a row there when you add a policy.
- `ManageUsers`, `ViewAuditLog`: admin.
- `ChangeAccess(target)` (role, password reset, suspension): admin, never on their own account, so an administrator always remains.
- `models.ActiveUsers` hides suspended accounts from sign-in and from open sessions. The user is loaded on each request, so a role change or suspension applies at once.

## Privacy rules that shape handlers

- Identity is decrypted only for `SeesIdentity()` users and never put in researcher props.
- Raw recordings are never downloadable.
- The language model must run on this computer (`support/ollama` refuses other addresses and cloud models) and gets no identity, code or date. Researchers have their own summaries, hidden as soon as the data behind them changes.
- Age and sex reach researchers only as values in the thesis export, the comparison and the profile results (no birthdate, no dates).
- ESS and FSS are paper-only under their licences: the UI takes item scores by number, never shows question text.
