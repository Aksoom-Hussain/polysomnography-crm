# AASM v3 → CRM mapping

How the manual's report parameters land in this app, and where `analysis/analyze.py` falls short of the rules. The
`report.psg[].crm` paths in [aasm-v3.json](aasm-v3.json) point into `studies.analysis` (JSONB, see `models.Study`).

## Where data lives

| AASM concept | CRM location |
|---|---|
| Recorded signals and their sample rates (Ch III.A.3) | `studies.signals` (`[]edf.Signal` from the EDF header) |
| Hypnogram, 30 s epochs (IV.1.D) | `analysis.hypnogram`, `analysis.epoch_seconds` |
| Sleep scoring data (II.1.B) | `analysis.stats` (YASA `sleep_statistics`, in minutes) |
| Respiratory indices (II.1.F) | `analysis.respiratory` |
| Oximetry (II.1.F.17–21) | `analysis.spo2` |
| HR (II.1.D.1–2) | `analysis.pulse` (oximeter pulse, not ECG) |
| PLMS (II.1.E) | `analysis.plm` |
| Scored events | `analysis.events[]` with `{type, start (s), duration (s), stage?}` |
| Visual or automatic staging (III.D.1) | Implied by `analysis.engine`. There is no manual-scoring flag yet |

## How `analyze.py` uses this knowledge base

`analysis/analyze.py` reads its thresholds from [aasm-v3.json](aasm-v3.json) (apnea, hypopnea 1A/1B, arousal,
LM/PLMS, CSB, cardiac rate rules, oximeter averaging, age bands). Change a threshold there, not in the code.
`analysis/test_analyze.py` checks each rule on synthetic signals (`.venv/bin/python test_analyze.py`).

Every output carries `rules` (the rule ID behind each section), `manual`, and `warnings`: channels that were flat
or missing, rules that could not be applied, and study conditions that change interpretation. Each part after
staging runs on its own, so a broken channel drops that part with a warning instead of failing the analysis.

Inputs from the CRM (`actions.analysisArgs`): `--age` (from the encrypted birthdate and recording date),
`--lights-out` / `--lights-on` (seconds from recording start, entered as clock times on the study page),
`--study-type`, `--supplemental-o2`.

## Sleep statistics (II.1.B)

`analyze.py` computes these itself instead of using YASA's `sleep_statistics`, which differs from the manual:

| Field | Definition used |
|---|---|
| `TRT` | Lights out to lights on (whole recording when lights are not set; `lights.source` says which) |
| `TIB` | Whole recording, kept for reference |
| `SOL` | Lights out to the first sleep epoch |
| `Lat_REM` | **Sleep onset** to the first R epoch (II.1.B.6) |
| `WASO` | `TRT − SOL − TST`, including wake after the final awakening (II.1.B.7, N2) |
| `SE` | `TST / TRT × 100` |

Epochs outside lights out–on are excluded from every count and index.

## Status of the gaps

Numbers match the original gap list. ✅ done, ◐ partly, ✗ open.

### Respiratory (VIII.1)

1. ✅ Arousals are scored (V.A.1) and hypopnea rule 1A uses "≥3% desaturation **or** arousal" (arousal starting
   within the event or ≤5 s after it).
2. ✅ Both indices: `ahi` (1A, R) and `ahi_4` (1B, O). Each hypopnea event lists the rules it meets.
3. ✅ Apneas come from the thermal channel (`Flow Th`) when present, hypopneas from nasal pressure. A warning says
   when apneas fall back to nasal pressure (A.2).
4. ✅ Obstructive / central / mixed from the effort belt, tested across the whole event (central: effort absent
   ≥90% of it; mixed: absent ≥3 s at the start, then present). Without a usable belt apneas are `apnea`
   (unclassified) with a warning.
5. ✅ No maximum event duration.
6. ✅ An event counts if it starts **or** ends in sleep (C.N3). Events entirely in wake are counted in
   `events_in_wake` for the narrative.
7. ◐ Baseline is a trailing 2 min 75th percentile of the flow envelope (pre-event, B.N1). The 3-largest-breaths
   fallback and the ≥2% resaturation end rule are still not used.
8. ✅ Severity is graded only for adults, and its source (ICSD-3, not the manual) is named. Under 18 a warning says
   pediatric rules (VIII.2) are not implemented and severity is left out.
9. ◐ CSB (G.1) is detected from central apneas. Still missing: hypopnea obstructive/central (O), RERA/RDI (O),
   periodic breathing and snoring (children), hypoventilation (no PCO₂ channel).

### Oximetry

10. ✅ No 10 s minimum. SpO₂ is smoothed over the oximeter averaging window (III, ≤3 s) and dips shorter than 2 s
    are dropped; both values are in the output (`smoothing_s`, `min_desaturation_s`). On sample `PSG-3d85ede1b3`
    ODI3 ranges from 16 to 30/h across reasonable choices of these two settings, so tune them against manual
    scoring before relying on ODI or desaturation-only hypopneas.
11. ✅ `spo2.threshold` is stored with `t90_minutes`.
12. ✅ Unchanged: ODI over TST.

### Staging (IV.1)

13. ✅ Epochs and events (respiratory, desaturation, arousal, PLM) can be edited by admins and clinicians. Edits are
    kept append-only in `scoring_edits` with the user and time, folded into one edit set and applied on re-score
    over the stored `auto_hypnogram`, so YASA is not re-run. `rules.staging` reads "with manual edits" and the
    report names the reviewers (III.A.5, III.D.1). Detection still runs on the edited stages, so changing an epoch
    can move events in or out of sleep. Manual hypopneas count as 1A, and also 1B when the entered drop is ≥4%.
    Deleting a desaturation does not unqualify a hypopnea, which uses the raw SpO₂ drop.
14. ✗ Pediatric and infant stages are not produced.

### Arousals (V)

15. ◐ ArI, cause labels (respiratory / plm / spontaneous, V.A.N4) and PLMS-arousal are produced. The detector is a
    heuristic (alpha + beta power share above twice its trailing 60 s median for ≥3 s, after ≥10 s of sleep, with a
    chin EMG rise in R). It ignores theta shifts and cannot see <15 s of sleep inside a W epoch (N3). Validate
    against manual scoring.

### Movements (VII.B)

16. ✅ LM ends at the start of ≥0.5 s within 2 µV of rest.
17. ◐ Rest is still the night-wide 20th percentile of the envelope, but a warning fires when it exceeds 10 µV.
18. ✅ Onsets in the two legs <5 s apart merge into one LM timed from the first.
19. ✅ LMs within ±0.5 s of a scored respiratory event are excluded (`excluded_respiratory`).
20. ✅ An LM counts if any part of it falls in sleep.

### Cardiac (VI)

21. ◐ D.1–D.3 from the oximeter pulse (whole-recording extremes use a 5 s median to drop probe-off spikes),
    tachycardia (>90 for >30 s, adults) and bradycardia (<40 for >30 s, ≥6 y). Pulse outside 30–200 bpm is
    treated as artifact. QRS-based rules (asystole, wide/narrow complex tachycardia, AF) need ECG analysis.

### Signal quality

Channels flat or stuck at a rail for >80% of 5 min windows are skipped and the next candidate is used. On sample
`PSG-3d85ede1b3` all three RIP belts sit at the 1000 rail for ~97% of the night, so apnea type is unknown there.

## Fields the CRM still needs

Done: lights out/on, study type, supplemental O₂ flag, age at study (all passed to the analysis), hypopnea rule
stored with every AHI, scorer identity and history for manual edits.

Still missing:

- Gestational age at birth (PMA) for infant rules.
- RWA leads, if RWA is reported (VII.D.N5).
- Clinician summary statements (II.1.G) stored with the study (the report has blank lines for them).
