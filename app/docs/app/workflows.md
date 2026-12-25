# Workflows

Summary: the end-to-end paths a recording takes through the CRM, from import
to thesis export.

## 1. Import

`laravel studies:import /path/file.edf` copies the file to `storage/edf/raw/`
under a random subject code, encrypts header identity, stores channel list and
duration. Analysis is queued.

## 2. Scoring settings and analysis

Clinician opens the study, sets lights out/on, study type and supplemental O2
(`PUT /studies/{study}`), then runs analysis. Changing settings re-queues it.

## 3. Review and manual scoring

The study page shows the signal viewer (30 s epochs, per-channel auto-scaled
min/max), hypnogram and events. Clinicians change epoch stages and add or delete
events; each change is a `scoring_edits` row and re-runs analysis without
re-staging. Scoring history lists who changed what.

## 4. Report

`/studies/{study}/report` is the printable report: sleep architecture,
respiratory, oximetry, arousal, PLM, microstructure tables, plus the panels:

- Body measurements: height, weight, neck (optional), BMI with thesis BMI > 30 exclusion flag.
- Questionnaires: STOP-Bang, ESS, FSS item scores from paper forms. STOP-Bang B, A, N, G prefill from BMI, age, neck, sex ("from study").
- Blood results: IL-6, IL-8, TNF-alpha, glucose, lipids.
- Attachments: scanned forms (images print as extra pages).
- MSLT naps: 1-5 naps, mean sleep latency, SOREMPs, group; warns on prior-night TST < 360 min and on MSL <= 8 with >= 2 SOREMPs.

## 5. MSLT/MWT recordings

A separate MSLT recording is imported as its own study with type `mslt`, then
linked to the patient's overnight PSG (`PUT /studies/{study}/overnight-study`;
same patient code, or name if no code). Naps are entered on the overnight study.
Nap studies never become thesis rows.

## 6. Research release

1. Clinician records research consent.
2. Admin de-identifies: header identity replaced, start date set to `01.01.85`, name tokens masked in annotations, SHA-256 stored.
3. Researchers can then see the study, its analysis and records, and download the de-identified EDF.
Withdrawing consent hides it again.

## 7. Thesis export

`/exports/thesis` CSV, one row per consented, analysed, non-nap study, sorted by
subject code. Columns: group, MSLT summary, age, sex, measurements, BMI,
questionnaire totals, macro-architecture, AHI/ODI/SpO2/PLM, per-stage N2/N3
spindle and slow-wave metrics, power, coupling, SWA dissipation, blood results,
staging method and edited epoch count. Blank cell = value missing. No names,
codes, birthdates or dates. Each exported study is audited.
