# MD thesis protocol: knowledge base

The research study this CRM supports. Source: the thesis protocol packet submitted to the AIIMS Institute Ethics
Committee on 8 June 2026 (44 scanned pages, plus questionnaires and licence papers). The scanned original is not
stored in the repo because it holds contact details. These notes leave out personal data on purpose.

| | |
|---|---|
| Title | *Study of Sleep Spindles and Slow Wave Characteristics in OSA Phenotypes Based on Excessive Daytime Sleepiness* |
| Degree | MD (Physiology), AIIMS New Delhi. Batch Jan 2026, submission May 2028 |
| Sites | Physiology (lead); co-guides from ENT and Pulmonary, Critical Care & Sleep Medicine |
| Design | Cross-sectional, observational. No drugs, no intervention |
| Sample | 30 adults with OSA: 15 Sleepy, 15 Non-Sleepy |
| Status | Not started. Waiting for ethics clearance (certificate of not starting, p.4) |
| Planned term | 07/2026 to 05/2028 (ESS licence) |

Files:

| File | Covers |
|---|---|
| [thesis-protocol.json](thesis-protocol.json) | Machine-readable: eligibility, phenotype rule, visit schedule, endpoints mapped to `studies.analysis`, instrument scoring, biomarkers, statistics |
| [instruments.md](instruments.md) | STOP-Bang, ESS, FSS: structure, scoring, and the licence for each |

Scoring rules come from the AASM manual KB in [../aasm/](../aasm/README.md).

## Aim, hypothesis, objectives

- **Hypothesis**: sleep spindle and slow-wave features differ between OSA patients with excessive daytime sleepiness
  (EDS) and those without.
- **Aim**: describe sleep macroarchitecture, spindles and slow waves in OSA phenotypes defined by EDS.
- **Objectives** (Sleepy versus Non-Sleepy OSA):
  1. **Macroarchitecture**: TST, sleep efficiency, stage percentages, arousal index.
  2. **Microarchitecture**: spindle density, duration and peak frequency; slow-wave slope, frequency and density;
     delta power in N2 and in N3.
  3. **Blood biomarkers**: lipid profile, fasting blood glucose, IL-6, IL-8, TNF-α.

Rationale given: 19–60% of OSA patients report EDS. The EDS phenotype carries more hypoxic burden, more insulin
resistance, higher CV risk and more neurocognitive impairment, and benefits more from CPAP. Spindles and slow waves
are known to be reduced in OSA, but no one has compared them across EDS-defined phenotypes, in an Indian cohort or
elsewhere.

## Phenotype (group allocation)

| Group | Rule | n |
|---|---|---|
| 1. Sleepy OSA | MSLT mean sleep latency **≤8 min** | 15 |
| 2. Non-Sleepy OSA | MSL **>8 min** | 15 |

MSL is the mean of 5 nap latencies. A nap with no sleep counts as 20 min (AASM II.2.D.N1).

**Conflict in the source.** The protocol form (§5, §6.1, §6.4, §6.10), the flowchart (p.38) and the MSL paragraph
(p.40) all allocate on MSL alone. The study-design text on p.38 says "MSL ≤8 min **and/or** ESS >10" against "MSL
>8 min **and/or** ESS ≤10", and "and/or" can put one patient in both groups. The CRM uses **MSL only** and records
ESS as a covariate until the protocol is corrected.

## Eligibility

**Inclusion**: age 18–65; male or female; meets ICSD-3-TR criteria for OSA; **AHI ≥15/h** on overnight Level I PSG.

**Exclusion**:

1. AHI <15/h.
2. Obesity (BMI >30 kg/m²), anxiety, or depression.
3. History of sedative medication: benzodiazepines, opioids, antidepressants, antipsychotics.
4. Neurodegenerative disorder (e.g. Alzheimer's, Parkinson's).
5. Recreational drugs or alcohol.
6. Shift work.
7. Other sleep disorders: RLS, PLMS, narcolepsy, insomnia.

Recruited from the ENT and Pulmonary/Sleep Medicine OPDs at AIIMS New Delhi.

Open points the CRM has to settle with the investigator:

- **Which AHI decides the ≥15 cut-off.** The protocol does not say whether hypopneas are scored with rule 1A
  (≥3% desaturation or arousal, R) or 1B (≥4%, O). The analysis outputs both (`respiratory.ahi`,
  `respiratory.ahi_4`). Name one in the protocol. AASM VIII.1.D.N1 requires the report to state it.
- **"PLMS" exclusion**: no PLMI threshold is given. `plm.plmi` is available.
- **Narcolepsy exclusion against the MSLT**: a Sleepy OSA patient with MSL ≤8 and ≥2 SOREMPs looks like a
  narcolepsy MSLT. The protocol does not say whether that patient is kept or excluded.
- With BMI >30 excluded, the STOP-Bang BMI item (>35) is always "no" in enrolled patients.

## Visit schedule (one stay, about 19–20 h)

| When | What |
|---|---|
| Before | History and STOP-Bang screening. Written informed consent (English or Hindi PIS/PICF). Sleep diary and actigraphy for ≥1 week |
| Day 1, 20:00 | Arrive at the AIIMS sleep lab. Overnight **Level I PSG**, about 7–8 h |
| Day 2, 07:00 | Lights on. Fasting venous blood, about 5 mL. ESS and FSS |
| Day 2, 09:00–17:00 | **MSLT**: 5 naps at 09:00, 11:00, 13:00, 15:00 and 17:00, each up to 20 min, in a dark, quiet room |

Requirements before the MSLT (from the protocol, citing AASM / Krahn 2021):

- ≥6 h of documented sleep on the PSG night (the CRM can check `stats.TST` ≥ 360 min);
- ≥1 week of actigraphy plus sleep diary;
- no caffeine after 07:00;
- wake time held steady between 07:00 and 08:00;
- first nap 2 h after lights on.

## Recording

**PSG**: SOMNOscreen plus (SOMNOmedics), scored in DOMINO, exported as EDF at **512 Hz**.

| Signal | Setup |
|---|---|
| EEG (6 ch) | F3, C3, O1 referenced to M2; F4, C4, O2 referenced to M1 (AASM recommended montage plus backups) |
| EOG | Right 1 cm above and lateral to the outer canthus; left 1 cm below and lateral (AASM recommended) |
| Chin EMG | ChinZ, Chin1, Chin2 (AASM IV.1.C) |
| ECG | Lead II |
| Leg EMG | Anterior tibialis |
| Respiratory | Chest and abdominal belts, nasal pressure cannula, thermistor |
| Other | Pulse oximeter, snore sensor, infrared video |

512 Hz meets the AASM desirable rate of ≥500 Hz (III.A.3).

**MSLT montage**: EEG F3-A2, C3-A2, O1-A2 (A2 is the right mastoid, M2), plus EOG, chin EMG and ECG. These are the
AASM backup derivations. The channel picker in `analyze.py` must accept the `-A2` labels.

**Sleep onset** (MSLT): the first 30 s epoch of any sleep stage. No sleep means latency = 20 min.

**MSLT in the CRM** (`mslt_naps`, on the overnight study's report page): one row per nap 1–5, copied from the scored
MSLT report: lights out and on, sleep latency (or "no sleep"), REM latency from sleep onset (blank if no REM), and
optionally TST and minutes in N1, N2, N3 and R (AASM II.2.C). Sleep latency is required unless the patient did not
sleep; REM latency is limited to 0–15 min because the nap ends 15 min after sleep onset, so any REM is a SOREMP.
The server gives the mean sleep latency over the naps entered (no sleep = 20 min), the SOREMP count, and the group
(MSL ≤8 min = Sleepy OSA) once all five naps are in. The report warns when PSG TST is under 360 min and when MSL
≤8 min comes with ≥2 SOREMPs (the unresolved narcolepsy question above). Researchers can read the naps.

**MSLT recording**: an imported MSLT (or MWT) EDF is a study of its own with study type `mslt`. On its page, link it
to the overnight PSG it follows (`studies.overnight_study_id`). The choice is limited to overnight studies of the same
patient profile, which import fills from the EDF patient code, or the name when either header lacks a code. Both pages then link to
each other. Naps are still entered on the overnight study's report, and MSLT/MWT studies are never rows of the
thesis export. Changing the study type away from MSLT/MWT removes the link.

## Microarchitecture analysis (objective 2)

The protocol specifies YASA (Vallat & Walker, eLife 2021), run offline on the DOMINO EDF exports, with **manual sleep
staging as the hypnogram input** for stage-split results.

| Endpoint | Stage | YASA source | In `studies.analysis` today |
|---|---|---|---|
| Spindle density (/min) | N2, N3 | `spindles_detect` count / stage minutes | `microstructure.spindles.stages.{N2,N3}.density` |
| Spindle duration (s) | N2, N3 | `spindles_detect().summary()["Duration"]`, mean | `microstructure.spindles.stages.{N2,N3}.duration_s` |
| Spindle peak frequency (Hz) | N2, N3 | `summary()["Frequency"]`, mean | `microstructure.spindles.stages.{N2,N3}.frequency_hz` |
| Slow-wave density (/min) | N2, N3 | `sw_detect` count / stage minutes | `microstructure.slow_waves.stages.{N2,N3}.density` |
| Slow-wave slope (µV/s) | N2, N3 | `sw_detect().summary()["Slope"]`, mean | `microstructure.slow_waves.stages.{N2,N3}.slope_uv_s` |
| Slow-wave frequency (Hz) | N2, N3 | `summary()["Frequency"]`, mean | `microstructure.slow_waves.stages.{N2,N3}.frequency_hz` |
| Delta power | N2, N3 separately | `yasa.bandpower` (Delta 0.5–4 Hz) | `bandpower.N2.Delta`, `bandpower.N3.Delta`, **relative** power, one central channel |

Detection runs on the effective hypnogram (automatic staging with clinicians' epoch edits) between lights out and
lights on, **with every scored arousal left out**: arousal time is removed from stage minutes too, and the amount is
stored as `microstructure.excluded_nrem_minutes`. Spindles use `spindles_detect` at 11–16 Hz, 0.5–2 s, and are also
split into slow (<13 Hz) and fast (≥13 Hz) at `microstructure.spindles.subtypes.{slow,fast}.{N2,N3}`. Slow waves use
`sw_detect` defaults (0.3–1.5 Hz, 75–350 µV peak to peak).

Further measures:

- **SO–spindle coupling** (`microstructure.coupling.stages.{N2,N3}`, central lead, sigma 12–16 Hz): circular mean
  phase of the slow wave at the sigma peak (0° = up-state, ±180° = down-state), its vector length (phase
  consistency, 0–1), and mean ndPAC.
- **Absolute power** (`spectral.absolute_uv2.{N2,N3,REM}`): delta 0.5–4 Hz and sigma 12–16 Hz in µV² (area under
  the Welch PSD), central lead, arousals left out. Relative power stays in `bandpower`.
- **SWA dissipation** (`spectral.swa_dissipation`, frontal lead): mean delta power of clean N2/N3 epochs in the
  first NREM period (sleep onset to first REM) against the last (after the last REM), as a ratio and % drop. Blank
  without REM or with fewer than 10 clean epochs in either period. NREM cycles are split at REM only, not by the
  Feinberg & Floyd rules. The
headline value uses the central lead for spindles and the frontal lead for slow waves; the same numbers for every
other EEG lead found (frontal, central, occipital) are under `microstructure.<event>.channels.<label>`. Spindle
amplitude, slow-wave peak-to-peak and negative-peak amplitude, and spindle oscillation count are stored too.

Gaps to close before the thesis analysis:

1. **Manual hypnogram as input.** Closed: import the DOMINO sleep profile on the study's Signals and scoring tab, or edit
   epochs there. Everything is then computed on the manual stages and `rules.staging` says "manual, imported". Still
   to do for every thesis night; `staging` in the export shows which are done. Scored events are imported the same way.
   **Decide which DOMINO profile scores the thesis nights**: its default Adult profile counts hypopneas by a 4%
   desaturation only, which is AHI 4% here, not the AHI ([domino.md](../app/domino.md)).
2. **Channel choice for each metric.** Six EEG channels are exported, so fix in the protocol which one (or the mean
   of which ones) each metric uses. AASM practice: slow waves frontal (F4-M1), spindles central (C4-M1).
3. **Delta power: absolute or relative**, and which channel. Not specified. Relative is stored today.

## Blood biomarkers (objective 3)

One fasting venous sample of about 5 mL, the morning after the PSG:

- IL-6, IL-8 and TNF-α by ELISA with commercial kits;
- fasting blood glucose;
- lipid profile.

Leftover samples are discarded under the Biomedical Waste Management Rules 2016; nothing is stored.

Results are typed in on the study's report page (`studies.biomarkers`): collection date, IL-6, IL-8 and TNF-α in
pg/mL, fasting glucose, total cholesterol, triglycerides, HDL, LDL and VLDL in mg/dL. They print with the report and
researchers can read them (no identifiers).

## Statistics

- Continuous data: mean ± SD if normal, median (IQR) if not. Categorical data: n (%).
- The comparison page (`/comparison`) runs these tests, with Welch's form of the unpaired t-test and a
  Benjamini-Hochberg adjusted p next to the plain one; the protocol names neither, so agree both with the statistician.
- Normality: Shapiro-Wilk.
- Between groups: unpaired t-test, or Mann-Whitney U.
- Correlation of EEG spectral parameters with sleepiness measures (MSL, ESS): Pearson r, or Spearman ρ.
- Two-tailed, p <0.05.

A CRM export for this study is one row per subject: group, MSL, SOREMPs, ESS, FSS, STOP-Bang, every macro and micro
endpoint by stage, and the biomarkers, keyed by subject code only.

**Thesis export** (`GET /exports/thesis`, "Thesis export (CSV)" on the studies list): one row per overnight study with
an analysis, ordered by subject code (MSLT and MWT recordings are left out). Researchers get only the de-identified ones, as on their study
list. Columns, in order: subject code; `patient` (the patient's pseudonym, the same on every night of one person);
`group` (blank until all five naps are in), `mslt_naps`, `mslt_msl_min`,
`soremp_count`; age in whole years at the study, sex; height, weight, BMI, neck; STOP-Bang, ESS and FSS totals; TST, SE,
sleep and REM latency, WASO, stage percentages, arousal index, AHI, AHI 4%, ODI 3%, SpO₂ nadir, sleep below 90%, hypoxic burden, PLMI; for N2 then
N3, spindle density, duration and frequency, 1/f exponent, slow-wave density, slope and frequency, and relative delta power; the
spindle and slow-wave channels; the blood results with their collection date; the staging rule, the
event groups imported from other software (`imported_events`), the staging's
kappa against the automatic staging, minutes of lost signal, the number of manually edited epochs, the analysis engine and time. A blank cell is a value the study doesn't have; nothing is
required at entry. No name, patient ID, birthdate or recording date is exported. Each export writes an audit entry
per study.

## Ethics and data handling commitments

These are promises made to the ethics committee and to participants. The CRM must keep them:

- Conduct follows ICMR and GCP guidelines. Work starts only after ethics clearance.
- Participants are identified **only by a coded number**. Records are kept in locked files and on
  password-protected systems that only the investigators can open. Nothing is shared with third parties.
  Publication is aggregate and de-identified only. The CRM's researcher role (de-identified copies,
  `subject_code`) supports this.
- Authorized AIIMS staff and the ethics committee may review records for this study (consent form wording).
- Participants get their PSG report free, and PSG, MSLT and blood results are disclosed to them.
- Participation is voluntary, with the right to withdraw at any time without penalty. Consent is kept
  on paper, not in the CRM, which has no function to remove a participant yet: a withdrawal must be handled by hand.
- All investigations are free to the participant, paid from department funds.
- Free treatment for research-related injury, and compensation per ICMR guidelines.
