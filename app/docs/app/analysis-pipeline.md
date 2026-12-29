# Analysis pipeline

Summary: `analysis/analyze.py` reads one EDF, stages it with YASA, scores
respiratory, oximetry, arousal, cardiac and leg-movement events against the
AASM KB (`docs/aasm/aasm-v3.json`), computes spindle and slow-wave
microstructure, and prints one JSON document stored in `studies.analysis`.

## Inputs

`analyze.py EDF [--age Y] [--lights-out S] [--lights-on S] [--study-type T] [--supplemental-o2] [--edits FILE|-]`

- EDF path: the identified raw copy.
- Lights out/on in seconds from recording start; scoring is limited to that window.
- Age picks adult or pediatric rules; study type adds warnings.
- `--edits -`: an imported manual hypnogram, imported event lists by group (`lists`), manual epoch stages, event adds/deletes and, without re-staging, the stored automatic hypnogram, as JSON on stdin.

## Channel choice

First match wins from the lists at the top of the script: central EEG
(`C4:M1`, `C3:M2`, ...), frontal (`F4:M1`, `F3:M2`), occipital, EOG left/right,
chin EMG, pulse, thermal flow, nasal pressure, effort (RIP sum, thorax,
abdomen), legs, SpO2, ECG. A derivation the file lacks (such as `C4-A1`) is made
from its two electrodes when both were recorded. A missing channel skips that section with a warning
instead of failing the run.

## Steps

1. Staging: YASA on one central EEG plus EOG and EMG, 30 s epochs. Flagged as automatic; clinicians correct epochs in the viewer.
2. An imported hypnogram replaces the automatic one (epochs it does not stage become `UNS`), then manual epoch edits apply. With an import, `agreement` compares automatic with manual stages between lights out and on: percent, Cohen's kappa, sensitivity and precision per stage.
   An imported event list replaces the automatic events of its group (respiratory, desaturation, arousal, plm); events wholly in wake are not counted. Imported hypopneas all count in the AHI, and in AHI 4% when the SpO2 fall measured here is at least 4%. `event_agreement` gives per group the index of both scorings and the share of overlapping events. Manual event edits apply on top.
3. Sleep statistics in the lights window: TST, sleep efficiency, sleep latency, REM latency from sleep onset, WASO, stage minutes and percent.
4. Arousals: EEG fast-frequency shift (occipital/central) with chin EMG in REM.
5. Microstructure (YASA `spindles_detect`, `sw_detect`) on N2 and N3 with arousal samples blanked:
   - Spindles 11-16 Hz on central lead; split slow (<13 Hz) and fast (>=13 Hz).
   - Slow waves on frontal lead, with SO-spindle coupling (phase 0 deg = up-state, vector length, ndPAC) on sigma 12-16 Hz.
   - Per stage: count, minutes, density per minute, mean duration, frequency, amplitude, slope, peak-to-peak.
6. Band power: relative per stage; absolute delta (0.5-4 Hz) and sigma (12-16 Hz) in uV^2 for N2, N3, REM; SWA dissipation = first vs last NREM period delta (needs >= 10 clean epochs each).
   Aperiodic (1/f) exponent per stage by IRASA, 1-30 Hz on the staging EEG at 128 Hz; higher is steeper.
7. Oximetry: desaturations (3% and 4%), ODI, lowest and mean SpO2, time below 90%.
8. Respiratory: apneas (obstructive, central, mixed), hypopneas by rule 1A (3% or arousal) and 1B (4%), AHI, AHI 4%, RDI, by stage and position where available. Hypoxic burden (Azarbarzin 2019): area under the event's own 100 s baseline SpO2, per hour of sleep, in %·min/h.
9. Cardiac: pulse summary, tachycardia/bradycardia events. From the ECG: heart rate per stage and pauses over 3 s (VI.B.3, `asystole`), leaving out stretches where the signal itself was lost. Rhythm is not classified.
10. Leg movements and PLMS series, PLM index, PLM arousal index.
   Recording checks: `signal_loss` counts completely flat stretches of at least 1 s on the staging EEG between lights out and on, and an implausible EEG amplitude (wrong scaling in the export) gives a warning.
11. Manual event edits are applied, events sorted, NaN removed, JSON printed.

## Output keys (top level of `studies.analysis`)

`engine`, `manual`, `epoch_seconds`, `patient`, `study`, `lights`, `channels`,
`hypnogram`, `auto_hypnogram`, `confidence`, `scoring` (edited epochs, added and
deleted events, `imported`), `agreement`, `event_agreement`, `signal_loss`, `stats`, `rules`, `staging`, `warnings`,
`microstructure` (`spindles`, `slow_waves`, `coupling`, `excluded_nrem_minutes`),
`bandpower`, `spectral` (`absolute_uv2`, `swa_dissipation`), `spo2`,
`aperiodic`, `respiratory` (with `hypoxic_burden`), `pulse`, `ecg`, `plm`, `arousals`, `events` (list of `{type, start, duration, ...}`).

## Group tests

`analysis/group_tests.py` runs the thesis protocol's statistics for the comparison page (`actions.RunGroupTests`). It
gets only numbers per group on stdin, never codes. Tests: `analysis/test_group_tests.py`.

## Known limits

- In four public recordings of healthy adults (AS_CNT sample nights, CC BY 4.0) automatic staging agreed with the
  human scorer on 86-88% of epochs, kappa 0.78-0.80. That says nothing about OSA patients: import a few manually
  scored nights and read `agreement`.
- ECG pauses and hypoxic burden are automatic; check pauses on the trace.

- One central lead for staging; AASM manual staging uses frontal, central and occipital.
- Arousal detection is automatic, so arousal-based hypopneas may be under-counted.
- YASA REM latency and WASO conventions differ from AASM; the script recomputes them from sleep onset and the lights window.
- Spindle and slow-wave figures for studies analysed before the N2/N3 change exist only as combined values until re-run.

Tests: `analysis/.venv/bin/python analysis/test_analyze.py`.
