# DOMINO (SOMNOmedics) interoperability

Summary: what DOMINO writes, which of it this app imports, and how DOMINO's scoring rules differ from the ones used
here. Read from the settings files, help and export labels of an installed copy, and from the public
[Snooz format notes](https://snooz-toolbox-documentation.readthedocs.io/beta-2.0.0/user_guide/tools/Preprocessing/DominoScreen_Converter.html).
No DOMINO code or file is copied into this repository. **Not yet checked against an export of this lab.**

## Text exports

In DOMINO: **File → Export Analyses Data**, as ASCII. One file per analysis channel, a header, a blank line, then rows.

```
Signal ID: FlowD\flow
Start Time: 21/10/2026 23:55:10
Unit: s
Signal Type: Impuls

23:56:10,246-23:56:22,246; 12;Hypopnea
```

- `Signal Type`: `Impuls` = events, `Discret` = stages (with `Rate: 30 s`), `Analog` = a value per sample.
- `Start Time` follows the date format of Windows, so with slashes the month may come first.
- Rows may start with a date and may end with the sleep stage. Times are clock times and carry no day of their own.

| File | `Signal ID` | Imported as | Left out |
| --- | --- | --- | --- |
| Sleep profile | `SchlafProfil\profil` | stages; N4 becomes N3 | Movement, Artefact (`UNS`) |
| Flow events | `FlowD\flow` | apneas by type, hypopneas (all kinds) | Flow limitation, RERA, body event |
| SpO2 events | `Spo2\SpO2_Analyse` | desaturations | body position desaturation, hypoxic burden |
| PLM events | `PLM\plm` | `P-Marker` (periodic) | `I-Marker` (isolated), LM Resp, LM Body Position |
| Arousals | `KorrelationMA\MAK`, `SchlafFFT\MA` | arousals of any cause seen in the EEG | those marked EMG or Autonomic (V.A.1 needs an EEG shift) |

An event name that is not known stops the import: leaving events out unseen would lower the index. Code:
`support/hypnogram/events.go`.

## Scoring rules: check the profile before comparing an AHI

DOMINO scores with a named parameter profile. Its default is **Adult**, not **Adult AASM**.

| Parameter | DOMINO Adult (default) | DOMINO Adult AASM | This app |
| --- | --- | --- | --- |
| Hypopnea needs | desaturation ≥4%; arousals ignored | desaturation ≥3%, or arousal, or pulse wave change | 1A: ≥3% or arousal; 1B: ≥4% |
| Closest rule | VIII.1.D.1B | VIII.1.D.1A | both reported |
| Apnea: flow left | ≤15% | ≤10% | ≤10% |
| Shortest event | 9 s | 10 s | 10 s |
| Longest event | 180 s | 120 s | no limit |
| Desaturation listed from | 4% | 3% | 3% |
| Delta band | 0.5-3.5 Hz | 0.5-3 Hz | 0.5-4 Hz |
| Spindle band | 12-14 Hz | 11-16 Hz | 11-16 Hz |

So a night scored with the Adult profile is comparable with this app's **AHI 4%**, not with its AHI, unless the scorer
added the missing hypopneas by hand. The parameters are defaults; a lab or a single recording can have its own. PLM
limits agree (0.5-10 s, period 5-90 s, at least 4), and so do the heart-rate limits (90 and 40 for 30 s, pause 3 s).

## Native recordings

`analysis/domino_to_edf.py` turns a DOMINO recording folder (`patient/date/number`, the one with the `.dt2` file) into
an EDF+ the app imports, so a night needs no EDF export from DOMINO:

```
analysis/.venv/bin/python analysis/domino_to_edf.py "RECORDING FOLDER" out.edf --code PATIENT_ID
```

- The layout was worked out from two recordings that also had a DOMINO EDF export, one night and one MSLT. Every sample
  of the channels written equals that export, except in the first half second. The clock can differ by half a second.
- `--code` gives the night and the MSLT of one patient the same ID, so they land in one profile. `--no-birthdate` leaves
  out a birthdate that was typed in wrongly; the age then counts as unknown.
- **Left out: RIP belts** (encoding not verified, so apneas are not split into obstructive and central), body position,
  light and activity. Only the two lab montages are accepted (EEG 32 PSG with PLM, and the MSLT one).
- DOMINO keeps a live copy and a memory-card copy of the same session as separate numbers. Import one, the longer.
- Lights off, lights on and typed markers become EDF annotations. Enter lights and nap times in the app from them.
- A scorer's folder can hold the automatic stages unchanged. Compare `scorer/<name>/SchlafProfil/profil.anl` with
  `scorer/auto/` before calling a sleep profile manual.

Tests: `analysis/.venv/bin/python analysis/test_domino_to_edf.py`.

## Not imported

- DOMINO's patient database, and the results inside a recording folder (`.anl`, `.erg`).
- `Analog` curves (mean SpO2, heart rate): they are computed here from the EDF.
- Questionnaire forms shipped with DOMINO: ESS is paper-only here (see `../thesis/instruments.md`).
