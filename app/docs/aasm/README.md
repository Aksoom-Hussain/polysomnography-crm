# AASM Scoring Manual v3: knowledge base

Reference for every scoring rule, threshold and report field this CRM uses. Source:

> Troester MM, Quan SF, Berry RB, et al; for the American Academy of Sleep Medicine. *The AASM Manual for the
> Scoring of Sleep and Associated Events: Rules, Terminology and Technical Specifications.* Version 3.
> Darien, IL: American Academy of Sleep Medicine; 2023.

The PDF (`../../../AMERIC~1.PDF`, 98 pages, scanned with no text layer) is the authority. These notes condense and
restate it for engineering use. When a note and the PDF disagree, the PDF wins. Fix the note.

Page references are **PDF page numbers** (what a viewer shows). The page number printed on the page is PDF page − 1.

The research protocol this CRM serves, including its endpoints and questionnaires, is in
[../thesis/](../thesis/README.md).

## Files

| File | Covers | PDF pages |
|---|---|---|
| [aasm-v3.json](aasm-v3.json) | Machine-readable thresholds, bands, sampling/filter specs and every report parameter, with its CRM field | all |
| [01-reporting.md](01-reporting.md) | Ch II: what a PSG, MSLT and MWT report must contain, and the formulas | 8–13 |
| [02-technical.md](02-technical.md) | Ch III: impedance, sampling, filters, display, calibration | 14–18 |
| [03-staging.md](03-staging.md) | Ch IV: sleep staging for adults, children and infants | 19–48 |
| [04-arousal-cardiac-movement.md](04-arousal-cardiac-movement.md) | Ch V–VII: arousals, cardiac events, PLMS, RWA, bruxism | 49–59 |
| [05-respiratory.md](05-respiratory.md) | Ch VIII: apnea, hypopnea, RERA, hypoventilation, CSB (adult and pediatric) | 60–72 |
| [06-hsat.md](06-hsat.md) | Ch IX: home sleep apnea tests (flow/effort and PAT) | 73–81 |
| [07-glossary.md](07-glossary.md) | Ch XII: definitions | 94–97 |
| [08-crm-mapping.md](08-crm-mapping.md) | How the manual maps onto `models.Study`, `analysis/analyze.py` output, and the gaps | n/a |

Ch X (update process, PDF p.82) and Ch XI (evidence level for each rule, PDF p.83–93) are not condensed here. Read
the PDF for the evidence grade of a specific rule.

## Rule status

Every rule in the manual carries one of three labels. The CRM must keep track of which one a computed value follows.

| Label | Meaning | Accreditation |
|---|---|---|
| **RECOMMENDED** | Default for routine in-lab PSG or HSAT scoring | Required unless an ACCEPTABLE rule replaces it |
| **ACCEPTABLE** | Alternative to a recommended rule, at the clinician's discretion | Allowed. The report must say it was used |
| **OPTIONAL** | Rare events, events of unknown significance, or no consensus | Allowed alongside the others. Report it if used |

In `aasm-v3.json`, `status` is `R`, `A` or `O`.

## Numbering

Rules are cited as `chapter.part.section.rule[.letter]`, for example `VIII.1.D.1A` for the adult 3%/arousal
hypopnea rule. Notes are `N1`, `N2` and so on, and belong to the section they follow. Use these IDs in code comments,
report footnotes and audit logs so any number can be traced back to a page.

## Values most often needed

| Item | Value | Rule |
|---|---|---|
| Epoch | 30 s, staged from the start of the recording | IV.1.D.2 |
| Stages (≥2 mo post-term) | W, N1, N2, N3, R (N if NREM cannot be split) | IV.1.D.1, IV.2.C |
| Stages (0–2 mo) | W, N, R, T | IV.3.C.1 |
| N3 | ≥20% of the epoch is 0.5–2 Hz waves >75 µV peak-to-peak, frontal | IV.1.H.2 |
| Arousal | Abrupt EEG frequency shift ≥3 s after ≥10 s of stable sleep. In R it also needs a chin EMG rise ≥1 s | V.A.1 |
| Apnea (adult) | Peak flow drop ≥90% for ≥10 s on the oronasal thermal sensor | VIII.1.C.1 |
| Hypopnea (adult, R) | Nasal pressure drop ≥30% for ≥10 s, plus ≥3% desaturation **or** an arousal | VIII.1.D.1A |
| Hypopnea (adult, O) | The same, plus ≥4% desaturation | VIII.1.D.1B |
| AHI | (apneas + hypopneas) × 60 / TST in minutes | II.1.F.10 |
| REI (HSAT) | events × 60 / monitoring time in minutes | IX.1.B.7 |
| PLMS | ≥4 LMs of 0.5–10 s each, onsets 5–90 s apart | VII.B.1–2 |
| Sinus tachycardia (adult) | HR >90 sustained for >30 s | VI.B.1 |
| Sinus bradycardia (≥6 y) | HR <40 sustained for >30 s | VI.B.2 |
| Asystole (≥6 y) | Pause >3 s | VI.B.3 |
| Hypoventilation (adult) | PCO₂ >55 mmHg for ≥10 min, or a rise of ≥10 mmHg to >50 mmHg for ≥10 min | VIII.1.F.1 |
| Hypoventilation (child) | PCO₂ >50 mmHg for >25% of TST | VIII.2.G.1 |

## Not in the manual

The manual defines how to **score** events and what to **report**. It does **not** define:

- Severity bands (AHI 5/15/30 for adults). Those come from clinical guidelines and ICSD-3.
- Pediatric abnormality cutoffs.
- Treatment criteria or payer rules. Note VIII.1.D.N1 leaves the choice of 3% or 4% hypopnea criteria to the
  practitioner and the payer.

Code that applies any of these must cite its own source, not this manual.
