# Ch III: Technical and digital specifications

PDF p.14–18. All items are RECOMMENDED unless marked otherwise. Use these to validate an imported EDF header
(`support/edf`): sample rates and filters are stored for each signal.

## A. Digital specifications

| Spec | Value |
|---|---|
| Max electrode impedance | 5 kΩ for EEG, EOG and chin EMG. Limb EMG ≤10 kΩ is acceptable, ≤5 kΩ preferred. No ECG limit; keep noise low |
| Amplitude resolution | ≥12 bits per sample. Body position is exempt |
| Raw data | Must be viewable in detail, with manual scoring and editing of automatic scores |

### Sampling rates

| Signal | Desirable | Minimal |
|---|---|---|
| EEG | ≥500 Hz | 200 Hz |
| EOG | ≥500 Hz | 200 Hz |
| EMG (chin, limbs) | ≥500 Hz | 200 Hz |
| ECG | ≥500 Hz | 200 Hz |
| Airflow (thermal) | ≥100 Hz | 25 Hz |
| Oximetry, transcutaneous PCO₂ | 25 Hz | 10 Hz |
| Nasal pressure, end-tidal PCO₂, PAP device flow | ≥100 Hz | 25 Hz |
| Esophageal pressure | ≥100 Hz | 25 Hz |
| Body position | ≥1 Hz | ≥1 Hz |
| Snoring sound | ≥500 Hz | 200 Hz |
| Rib cage and abdominal movement | ≥100 Hz | 25 Hz |

Notes that affect validation:

- The specs aim at visual scoring in 30 s epochs (N2).
- For detailed EEG analysis, sample at least 3× the highest frequency of interest (N4).
- Pulse oximeter averaging must be **≤3 s**. Longer averaging hides brief desaturations (N8).
- Raw snore sound needs 500 Hz. A preprocessed loudness channel may be sampled much lower (N11).

### Filters

| Signal | Low-frequency filter | High-frequency filter |
|---|---|---|
| EEG | 0.3 Hz | 35 Hz |
| EOG | 0.3 Hz | 35 Hz |
| EMG | 10 Hz | 100 Hz |
| ECG | 0.3 Hz | 100 Hz |
| Oronasal thermal flow, thoracoabdominal belts | 0.1 Hz | 15 Hz |
| Nasal pressure | DC or ≤0.03 Hz | 100 Hz |
| PAP device flow | DC | DC |
| Snoring | 10 Hz | 100 Hz |

- N13: 35 Hz is the historical EEG/EOG/EMG high-frequency filter. Using 70 Hz with no 60 Hz notch makes mains
  artifact visible, which is an early sign that the recording system is losing electrical integrity.
- N14: at home, a belt high-frequency filter as low as 2 Hz is reasonable.
- N15 (Nyquist): any channel sampled at ≤120 Hz must have its high-frequency filter at no more than half the
  sample rate.

## B. Recording features (R)

1. An on-screen −50 µV DC calibration signal on every channel, showing polarity, amplitude and time constant.
2. A separate 50/60 Hz notch control for each channel.
3. Every signal can reach the minimum sample rate and resolution above.
4. Impedance can be measured for each electrode against a reference.
5. Data can be replayed exactly as the **recording** technologist saw it: derivations, sensitivity, filters, timebase.
6. Data can be replayed exactly as the **scoring** technologist saw it.
7. Filters reproduce analog-style frequency response curves; they do not just remove everything inside the band.

## C. Display and manipulation

| # | Requirement | Status |
|---|---|---|
| 1 | Screen ≥15 inches, ≥1600 × 1050 px | R |
| 2 | Histogram of stage, respiratory events, leg movements, SpO₂, body position and arousals; clicking jumps to that page | R |
| 3 | Timebase from the whole night down to a 5 s window | R |
| 4 | Video synced with PSG within 1 s, at least 1 frame/s (more for behavioral disorders) | R |
| 5 | Automatic page turning and scrolling | R |
| 6 | Toggle a channel off | R |
| 7 | Invert a channel | R |
| 8 | Reorder channels by drag | R |
| 9 | Several saved display profiles | R |
| 10 | FFT or spectral analysis over a chosen interval, skipping artifact | O |

## D. Digital analysis (R)

1. Show whether staging was **visual or computed by the system**. The CRM must store this with every hypnogram.
2. Toggle highlighting of the EEG patterns behind staging (spindles, K complexes, alpha).
3. Toggle highlighting of respiratory events (apneas, hypopneas, desaturations).
4. Toggle highlighting of movement analysis (PLMs).

## E. Calibrations (at the start, and repeated at the end)

Impedance check of EEG, EOG and EMG. Then: ≥30 s eyes open lying quietly; ≥30 s eyes closed; look up/down ×5 and
left/right ×5; blink ×5; grit teeth or chew 5 s; simulated snore or hum 5 s; normal breathing to confirm flow and
effort are in phase; 10 s breath hold; mark IN and OUT on the trace; 10 s nose-only breathing; 10 s mouth-only
breathing; a deep breath with slow exhale; dorsiflex each foot ×5. If arm EMG is recorded, flex or extend the fingers
of each hand. Adjust the ECG so the R wave points up.

Every item is R except blink and the arm EMG items, which are O. Acceptance criteria (notes, PDF p.18):

- Chin EMG visible at rest (≥1–2 mm), and at least double the baseline when chewing.
- Snore channel near flat during quiet breathing.
- Flow and effort channels in phase, and all respond to the breath hold.
- Limb EMG has a low background and a clear deflection on movement.
- Oximeter heart rate agrees with the ECG.
