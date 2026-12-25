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
- `--edits -`: manual epoch stages, event adds/deletes and, without re-staging, the stored automatic hypnogram, as JSON on stdin.

## Channel choice

First match wins from the lists at the top of the script: central EEG
(`C4:M1`, `C3:M2`, ...), frontal (`F4:M1`, `F3:M2`), occipital, EOG left/right,
chin EMG, pulse, thermal flow, nasal pressure, effort (RIP sum, thorax,
abdomen), legs, SpO2. A missing channel skips that section with a warning
instead of failing the run.

## Steps

1. Staging: YASA on one central EEG plus EOG and EMG, 30 s epochs. Flagged as automatic; clinicians correct epochs in the viewer.
2. Manual epoch edits replace automatic stages.
3. Sleep statistics in the lights window: TST, sleep efficiency, sleep latency, REM latency from sleep onset, WASO, stage minutes and percent.
4. Arousals: EEG fast-frequency shift (occipital/central) with chin EMG in REM.
5. Microstructure (YASA `spindles_detect`, `sw_detect`) on N2 and N3 with arousal samples blanked:
   - Spindles 11-16 Hz on central lead; split slow (<13 Hz) and fast (>=13 Hz).
   - Slow waves on frontal lead, with SO-spindle coupling (phase 0 deg = up-state, vector length, ndPAC) on sigma 12-16 Hz.
   - Per stage: count, minutes, density per minute, mean duration, frequency, amplitude, slope, peak-to-peak.
6. Band power: relative per stage; absolute delta (0.5-4 Hz) and sigma (12-16 Hz) in uV^2 for N2, N3, REM; SWA dissipation = first vs last NREM period delta (needs >= 10 clean epochs each).
7. Oximetry: desaturations (3% and 4%), ODI, lowest and mean SpO2, time below 90%.
8. Respiratory: apneas (obstructive, central, mixed), hypopneas by rule 1A (3% or arousal) and 1B (4%), AHI, AHI 4%, RDI, by stage and position where available.
9. Cardiac: pulse summary, tachycardia/bradycardia events.
10. Leg movements and PLMS series, PLM index, PLM arousal index.
11. Manual event edits are applied, events sorted, NaN removed, JSON printed.

## Output keys (top level of `studies.analysis`)

`engine`, `manual`, `epoch_seconds`, `patient`, `study`, `lights`, `channels`,
`hypnogram`, `auto_hypnogram`, `confidence`, `scoring` (edited epochs, added and
deleted events), `stats`, `rules`, `staging`, `warnings`,
`microstructure` (`spindles`, `slow_waves`, `coupling`, `excluded_nrem_minutes`),
`bandpower`, `spectral` (`absolute_uv2`, `swa_dissipation`), `spo2`,
`respiratory`, `pulse`, `plm`, `arousals`, `events` (list of `{type, start, duration, ...}`).

## Known limits

- One central lead for staging; AASM manual staging uses frontal, central and occipital.
- Arousal detection is automatic, so arousal-based hypopneas may be under-counted.
- YASA REM latency and WASO conventions differ from AASM; the script recomputes them from sleep onset and the lights window.
- Spindle and slow-wave figures for studies analysed before the N2/N3 change exist only as combined values until re-run.

Tests: `analysis/.venv/bin/python analysis/test_analyze.py`.
