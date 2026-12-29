# Workflows

Summary: the end-to-end paths a recording takes through the CRM, from import
to thesis export.

## 1. Import

Upload EDF files on `/patients` (admin, clinician), or run
`laravel studies:import /path/file.edf`. Each file is copied to `storage/edf/raw/`
under a random subject code, its header identity is encrypted, and channel list
and duration are stored. An upload also queues the analysis; after the command,
run `laravel studies:analyze`.

The study is filed under the patient its header names (`actions.AssignPatient`),
which creates the profile on first sight. A recording that starts between 06:00
and 18:00, within 24 hours of the same patient's overnight study, becomes that
study's MSLT; change the type in the scoring settings if that is wrong. A
recording the patient already has (same start and duration) is refused. If the
header named the wrong person, move the recording from the patient profile.

## 2. Scoring settings and analysis

Clinician opens the study, sets lights out/on, study type and supplemental O2
under Settings and release
(`PUT /studies/{study}`), then runs analysis. Changing settings re-queues it.

## 3. Review and manual scoring

The study page's Signals and scoring tab shows the signal viewer (30 s epochs, AASM display
filters, one shared EEG/EOG height, 1 s grid), hypnogram and events. Clinicians change epoch stages and add or delete
events; each change is a `scoring_edits` row and re-runs analysis without
re-staging. Scoring history lists who changed what.

A night staged by hand in other software is imported on the same tab: a DOMINO
sleep profile (text, placed by clock time), EDF+ stage annotations, or a list or
CSV with one stage per 30 s epoch for the whole recording. Everything is computed
on the imported stages, and the results show how well the automatic staging agrees. DOMINO's flow, SpO2,
PLM and arousal event lists go in the same way and replace the automatic events
of their kind; see [domino.md](domino.md) for the files and the rule differences.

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
linked to the patient's overnight PSG (done on import when the times fit, else
`PUT /studies/{study}/overnight-study`; same patient profile only). Naps are entered on the overnight study.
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

## 8. Comparing patients

`/comparison` puts each patient in once, by their first `diagnostic` night with
research consent and an analysis (researchers: de-identified ones only). Repeat
nights are left out because they are not independent, and titration and split
nights because they measure treatment. Patients are grouped by MSLT sleepiness,
AHI severity, sex or BMI (30, the thesis limit); a missing value goes to "Not
recorded". For every measure the page gives n, mean and SD, median and quartiles
per group, a dot plot, and the patients side by side. The protocol's
tests load after the page: Shapiro-Wilk, then Welch's t-test or Mann-Whitney U
(Welch's ANOVA or Kruskal-Wallis for more than two groups), for groups of at least
3 patients, and Pearson or Spearman correlation of every measure with the mean
sleep latency and ESS. "Not recorded" and measures that define the groups are not
tested. Each p comes with a Benjamini-Hochberg adjusted p. Admin and
clinician also see who is left out and why. Slow wave-spindle phase is an angle,
so it is in the CSV only.

## 9. Dashboard

`/dashboard` is the page after sign-in (`actions.BuildDashboard`). It shows
counts and pseudonyms only, never identity. "Thesis groups" and "OSA severity"
use the comparison cohort (section 8), against 15 patients per group; they do not
check eligibility. "Data collected" counts patients by what is recorded on their
first diagnostic night, consented or not. "Needs attention" lists failed or
missing analyses, unlinked daytime tests, missing consent and pending
de-identification.

## 10. Accounts

An administrator adds people on `/users` with a role and a temporary password,
which they change on `/profile`. When someone leaves, suspend the account: open
sessions end and the audit trail keeps their name.

## 11. AI summaries

The patient profile and `/comparison` have an "AI summary" panel. "Write summary" queues
`WriteSummary`, which asks the local model (default `medgemma2`) for a short text.

- The application does the reasoning: flags (severity, MSLT group, BMI and sleep-time limits), missing records, and
  for comparisons the six measures that differ most (gap between group means over the pooled SD, used for order
  only; measures that define the groups are left out). `actions/summary_facts.go`.
- The model only words them, and for a patient picks which measures to look at first.
- Every sentence is checked (`actions/summary_check.go`) and fails closed: each word must be a linking word or come
  from the flags it is about, a night's flags count only for that night, and "higher" or "lower" must match the medians.
  Unsupported sentences are removed. After three tries with nothing left, the summary fails.
- Values on the panel come from the stored facts, not from the text. No statistical test is run.
- A comparison needs two groups with two patients each.

The text is a draft for the clinician. It is not part of the report or the thesis export.
