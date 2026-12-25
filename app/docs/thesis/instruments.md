# Questionnaires (COAs) used in the thesis

The thesis uses three instruments, all on paper, in English and Hindi. The protocol's ethics certificate (p.5) calls
them copyrighted, while protocol §6.9 calls them "freely available for non-commercial research". The licence papers
below decide which is true for each.

**Rule for the CRM**: store **scores entered from completed paper forms**. Do not put any of these questionnaires on
screen for patients to fill in (an eCOA) unless the licence column allows it.

| Instrument | Used for | Licence status | Electronic use |
|---|---|---|---|
| STOP-Bang | Screening and characterizing OSA | Developer granted permission by email on 8 Jun 2026 for academic, non-commercial use | Paper was requested. Ask before going electronic |
| ESS | Subjective sleepiness | **Licensed** via Mapi Research Trust, Special Terms No 138461, accepted 7 Jun 2026 | **Not allowed** until screenshots are approved through ePROVIDE |
| FSS | Fatigue | Permission requested from the developer on 8 Jun 2026. **No reply in the packet, so treat as pending** | Not allowed |

## STOP-Bang

8 yes/no items, 1 point per yes, **total 0–8**.

| Letter | Item (abridged) | Scores 1 if |
|---|---|---|
| S | Snoring | Loud snoring, heard through closed doors or bed partner complains |
| T | Tired | Often tired, fatigued or sleepy in the daytime |
| O | Observed | Someone has seen breathing stop, or choking or gasping, in sleep |
| P | Pressure | Has, or is treated for, high blood pressure |
| B | BMI | >35 kg/m² |
| A | Age | >50 years |
| N | Neck | Collar ≥16 in / 40 cm, measured at the Adam's apple |
| G | Gender | Male |

The protocol gives no risk bands. The developer's published bands are **0–2 low, 3–4 intermediate, 5–8 high**. If the
CRM shows a band, cite the developer's paper, not this protocol. B, A and G can be filled in automatically from
recorded BMI, age and sex. S, T, O and P come from the patient.

## Epworth Sleepiness Scale (ESS)

- 8 everyday situations. Each is rated for the chance of dozing: 0 never, 1 slight, 2 moderate, 3 high.
- **Total 0–24.** The thesis uses **>10 = excessive daytime sleepiness** (p.38).
- Covers "your usual way of life in recent times".
- Copyright notice to show wherever ESS appears: *ESS © MW Johns 1990-1997. Used under License.*
- The item text is not reproduced here. Use the licensed forms (English/India, version 17 Jan 2020; Hindi/India).
  The Hindi version came from another vendor; Mapi did not linguistically validate it.

Licence terms that matter to the CRM:

| Term | Value |
|---|---|
| User category | Student |
| Purpose | Observational study. COA used as a primary end point |
| Sites / patients | 1 site, 60 patients per year |
| Languages | English and Hindi, India |
| Mode | **Paper**. No IT vendor |
| Term | 07/2026 to 05/2028, or until the stated purpose is complete |
| eCOA | Any electronic version needs screenshots of every page submitted to Mapi Research Trust through ePROVIDE, and approved, before use. ICON LS holds exclusive translation rights for commercial work |
| Ownership | Translations and any eCOA belong to the copyright holder |

## Fatigue Severity Scale (FSS)

- 9 statements about fatigue over the **past week**, each rated 1 (strongly disagree) to 7 (strongly agree). Every
  item must be answered.
- **Total 9–63**, the plain sum, as on the form in the packet. **≥36 = may have fatigue and needs evaluation.** Some
  papers use the mean score (≥4) instead. The thesis form uses the sum, so the CRM stores the sum.
- Item text is not reproduced while permission is pending.

## In the CRM

**Scores** (`questionnaires`, one row per study and instrument): instrument, form language (`en` or `hi`), date
completed, the item scores in form order, the total, and who entered them. Clinicians and admins copy the scores
from the completed paper form on the study's report page; entering an instrument again replaces its row. The server
checks the item count and range (STOP-Bang 8 × 0–1, ESS 8 × 0–3, FSS 9 × 1–7), refuses a missing item, and
calculates the total. The screen shows item numbers only (STOP-Bang letters), never item wording, so it is data
entry from paper, not an eCOA. The report prints the total with its cut-off (ESS >10, FSS ≥36, STOP-Bang developer
bands) and the ESS copyright notice. Researchers can read the scores.

**Scans** (`study_attachments`, kind `stop_bang`, `ess`, `fss`, `consent` or `other`; PDF, JPEG, PNG or WebP up to
10 MB). Scans carry the patient's name, so only admins and clinicians may upload or open them, every view is
audited, and researchers never see them.

STOP-Bang B (BMI >35), A (age >50), N (neck ≥40 cm) and G (male) are pre-filled when the study has the facts, marked
"from study", and stay editable. B and N come from the optional body measurements on the report page
(`studies.height_cm`, `studies.weight_kg`, `studies.neck_cm`); A and G from the EDF header's birthdate and sex.
The report also flags BMI >30, which excludes a patient from the thesis.
