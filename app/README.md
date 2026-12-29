# PSG Manager: user manual

PSG Manager keeps overnight sleep studies (PSG) and daytime MSLT/MWT recordings in one place. It files each recording
under its patient, scores it against the AASM Scoring Manual v3, lets you correct the scoring, collects the
questionnaires, naps and blood results, and compares patients for research.

![Dashboard with patient counts, work still to do and data collected](docs/images/dashboard.png)

> All pictures here show demonstration data. The patients and their results are invented; the signals come from a public
> sample recording ([credits](#credits)).

**Contents**

1. [Start the app](#1-start-the-app)
2. [Who can do what](#2-who-can-do-what)
3. [From recording to result, step by step](#3-from-recording-to-result-step-by-step)
4. [Files you can import and export](#4-files-you-can-import-and-export)
5. [Reviewing signals and scoring](#5-reviewing-signals-and-scoring)
6. [What the results mean](#6-what-the-results-mean)
7. [Records you enter](#7-records-you-enter)
8. [Comparing patients](#8-comparing-patients)
9. [Privacy and release to researchers](#9-privacy-and-release-to-researchers)
10. [Backups](#10-backups)
11. [When something goes wrong](#11-when-something-goes-wrong)
12. [Limits to keep in mind](#12-limits-to-keep-in-mind)
13. [For developers](#13-for-developers)

---

## 1. Start the app

There are two ways to run the app. Each has its own patients, so choose one and stay with it.

| | With Docker | Without |
| --- | --- | --- |
| Start | `docker-start.cmd` | `start.cmd` |
| Address | <http://localhost:8080> | <http://localhost:8000> |
| Needs | Docker Desktop | Docker Desktop, Go, Node.js, Python |
| Best for | Using the app, a new computer | Changing the code |

### With Docker

1. Install [Docker Desktop](https://www.docker.com/products/docker-desktop/).
2. Double-click `docker-start.cmd` in the project folder. The first start takes several minutes. It creates the accounts
   below and opens the app.
3. Copy the new file `.env` from the project folder to a safe place ([Backups](#10-backups)).

The app keeps running when you close the window, and starts again with Docker Desktop. To stop it, open PowerShell in the
project folder and run `docker compose stop`. After an update of the project, run `docker-start.cmd` again; your data stays.
**Never run `docker compose down -v`: it deletes all patients.**

Already using `start.cmd`? The [Docker guide](docs/app/docker.md#move-the-startcmd-data-into-docker) shows how to move
your patients.

### Without Docker for the app

On Windows, double-click `start.cmd` in the project folder. It opens Docker if needed, starts the database, installs
what is missing, updates the tables and opens <http://localhost:8000>. Keep its window open while you work; press
**Ctrl+C** in it to stop. If port 8000 is taken, run `start.cmd -Port 8010`.

`start.cmd` needs Docker Desktop, Go, Node.js and Python, an `app/.env` file, and the database container
`polysomnography-postgres`. First-time setup, also for macOS and Linux, is in the [project README](../README.md#quick-start-without-docker).

### First accounts

A new installation has three accounts, all with the password `password`:

| Account | Role |
| --- | --- |
| `admin@example.com` | Administrator |
| `clinician@example.com` | Clinician |
| `researcher@example.com` | Researcher |

> **Before you add a real patient,** sign in to each account, click your name at the bottom left and change the password.
> Suspend the accounts nobody uses.

You are signed out after 15 minutes without activity.

## 2. Who can do what

| | Administrator | Clinician | Researcher |
| --- | :---: | :---: | :---: |
| See patient names and dates | yes | yes | no, codes only |
| See recordings | all | all | de-identified only |
| Import, analyse and score recordings | yes | yes | no |
| Enter measurements, questionnaires, naps, blood results | yes | yes | no |
| Compare patients, export the thesis table | yes | yes | yes, over the recordings they can see |
| De-identify a recording | yes | no | no |
| Manage users, read the audit log | yes | no | no |

An administrator adds people under **Users and roles** with a temporary password. When someone leaves, suspend the
account: they are signed out at once, and the audit log keeps their name.

## 3. From recording to result, step by step

1. **Import.** Open **Patients**, choose the EDF files and click **Import**. Each file goes to the patient named in its
   header, and the profile is created if it is new. A recording that starts between 06:00 and 18:00, within 24 hours of the
   same patient's overnight study, is linked to it as the MSLT.
2. **Wait for the analysis.** It starts by itself. The status changes from queued to **Analysed**, often within a few
   minutes.
3. **Set lights out and lights on.** Open the study, then **Settings and release**. Without them the whole recording
   counts as time in bed, which makes sleep latency, efficiency and WASO wrong. Set the study type and supplemental O₂ here
   too. Saving scores the night again.
4. **Read the warnings.** The yellow box **Check before reporting** lists missing channels, lost signal and other
   problems.
5. **Check the scoring.** Correct it under **Signals and scoring**, or import the staging you did by hand
   ([section 5](#5-reviewing-signals-and-scoring)).
6. **Enter the records.** Click **Open report** and fill in naps, measurements, questionnaires and blood results
   ([section 7](#7-records-you-enter)).
7. **Print.** Click **Print or save PDF**. The entry boxes are left out, and there is room for the interpretation and
   signature.
8. **Compare or export.** Open **Compare**, or click **Thesis export (CSV)** under **Studies**.

![Patients page with the import box and the list of profiles](docs/images/patients.png)

**Wrong patient?** If a file's header named the wrong person, open the patient's profile and move the recording to the
right one, or to a new profile.

## 4. Files you can import and export

| Import | Where | Notes |
| --- | --- | --- |
| EDF, EDF+ recording | **Patients** | Up to 8 GB in one go. The same recording of a patient is refused a second time. |
| DOMINO sleep profile (`.txt`) | **Signals and scoring** | Placed by clock time; German stage names are understood. Not yet tried on a real DOMINO export, so check the first one against DOMINO. |
| DOMINO flow, SpO₂, PLM or arousal events (`.txt`) | **Signals and scoring** | In DOMINO: **File → Export Analyses Data**, ASCII. Each list replaces the automatic events of its kind. Check which scoring profile DOMINO used: its default counts hypopneas by a 4% desaturation only, so compare it with **AHI (4%)**. Also not yet tried on a real export. |
| EDF+ with "Sleep stage" annotations | **Signals and scoring** | |
| Stage list or CSV | **Signals and scoring** | One stage per 30 s epoch, covering the whole recording. Use W, N1, N2, N3, R. |
| Scanned form (PDF, JPEG, PNG, WebP) | Report | Up to 10 MB each |

| Export | Where | Contains |
| --- | --- | --- |
| Report | **Print or save PDF** | One study, with identity for clinicians |
| Thesis table (CSV) | **Thesis export (CSV)** under **Studies**, or **Export all nights (CSV)** under **Compare** | One row per analysed overnight study, by code. No names, birthdates or recording dates, but it does hold the date the blood was taken. |
| De-identified EDF | Study page | The recording without identity. The original can't be downloaded. |

## 5. Reviewing signals and scoring

![Signals of a deep-sleep epoch with hypnogram, channels, filters and stage buttons](docs/images/signals.png)

- Click anywhere on the **hypnogram** to open that moment.
- **AASM filters** shows each channel through the filter the manual recommends. The cut-offs are written under the channel
  name. This changes only the picture, not the analysis.
- **EEG/EOG height** sets one scale for all EEG and EOG channels, so you can compare heights. The dashed lines on EEG are
  75 µV apart, the size a slow wave must reach for N3.
- The label next to the epoch number says where the stage came from: **auto**, **imported** or **edited**.

| Key or mouse | Does |
| --- | --- |
| **←** **→** | Previous or next window |
| **W** or **0** | Stage the epoch Wake |
| **1** **2** **3** | Stage it N1, N2, N3 |
| **R** or **5** | Stage it REM |
| Drag across the traces | Add an event, such as a hypopnea or an arousal |
| Click an event | Delete it |

The stage keys work in the 30 s window and move on to the next epoch. Nothing is stored until you click **Save and
recalculate**. Every change is kept in **Scoring history** with its author, and **Reset to automatic score** undoes them
all.

**Scoring done in other software.** Open **Import manual scoring from other software** at the bottom of the tab and
choose up to five files of the night together. A sleep profile replaces every stage on this night; a DOMINO list of flow,
SpO₂, PLM or arousal events replaces all events of that kind, including your earlier changes to them. Only the
stages and events are kept, not the files. All results are then calculated on your scoring, and the tables **Automatic
against manual staging** and **Automatic against imported events** show how well the automatic scoring agrees with it:

- **Agreement**: the share of epochs with the same stage.
- **Cohen's κ**: agreement beyond chance. 1 is perfect and 0 is no better than chance.
- **Found** and **Confirmed**, per stage or kind of event: how many of yours the automatic scoring found, and how many of
  its own you agree with. Events match when they overlap in time.

## 6. What the results mean

![Results tab with warnings, key figures and tables](docs/images/results.png)

All indices use the time between lights out and lights on, and are per hour of sleep.

| Result | Meaning |
| --- | --- |
| **TST, SE, WASO** | Total sleep time, sleep efficiency, and time awake after falling asleep |
| **AHI (3% or arousal)** | Apneas and hypopneas per hour; a hypopnea needs a 3% desaturation or an arousal (rule 1A). Severity for adults: mild from 5, moderate from 15, severe from 30. |
| **AHI (4%)** | The same with the stricter 4% desaturation (rule 1B) |
| **ODI** | Oxygen desaturations per hour |
| **Hypoxic burden** | How deep and how long oxygen falls with breathing events, in %·min per hour |
| **Arousal index, PLMS index** | Arousals, and periodic leg movements in sleep, per hour |
| **ECG** | Heart rate by stage, and gaps between beats over 3 s. Check each gap on the trace. |
| **Spindles** | Number per minute, length, frequency and height in N2 and N3; slow is below 13 Hz, fast is 13 Hz and above |
| **Slow waves** | Number per minute, slope, frequency and height |
| **SO–spindle coupling** | Where in the slow wave the spindles fall, and how consistently |
| **Absolute and relative power** | Strength of the EEG bands by stage |
| **SWA decline** | How much slow-wave activity falls from the first to the last NREM period |
| **1/f exponent** | Steepness of the EEG background; higher in deeper sleep |
| **Signal lost** | Minutes in which the EEG was completely flat, for example when a wireless headbox lost its connection |

Dashes mean the value could not be calculated, usually because a channel is missing.

## 7. Records you enter

Open the overnight study and click **Open report**. Everything is optional; a missing value stays blank in the export.

![Report page with MSLT naps, body measurements and questionnaires](docs/images/records.png)

- **MSLT naps.** Enter them on the overnight study, not on the MSLT recording. Copy the latencies from the scored MSLT
  report, and tick **No sleep** if the patient stayed awake (counted as 20 minutes). The group appears once all five naps
  are in: a mean latency of 8 minutes or less is **Sleepy OSA**, above that **Non-sleepy OSA**.
- **Body measurements.** Height and weight give the BMI. A BMI above 30 is marked as excluded from the thesis.
- **Questionnaires.** Use the paper forms for STOP-Bang, Epworth (ESS) and Fatigue (FSS), then type in the item scores.
  The app adds them up. ESS and FSS questions are not shown because their licences allow paper only.
- **Blood results.** IL-6, IL-8, TNF-α, fasting glucose and lipids.
- **Scanned forms.** Only administrators and clinicians can open them.

## 8. Comparing patients

![Compare page with a dot plot, test result and table of measures by group](docs/images/comparison.png)

Group patients by sleepiness (MSLT), OSA severity, sex or BMI, then choose a measure. The page shows one dot per patient,
a table of every measure by group, how each measure relates to sleepiness, and the patients side by side.

**Who is included.** Each patient counts once, by their first diagnostic night that is analysed.
Administrators and clinicians also see who is left out and why.

**Which test is used**

| | Normally distributed | Not normal |
| --- | --- | --- |
| Two groups | Welch's t-test | Mann-Whitney U |
| More than two | Welch's ANOVA | Kruskal-Wallis |
| Relation to MSLT latency or ESS | Pearson r | Spearman ρ |

- The Shapiro-Wilk test decides which column applies. A group needs at least 3 patients and a correlation at least 5.
- **p** is the plain result. **Adjusted p** allows for testing many measures at once (Benjamini-Hochberg).
- A measure that defines the groups is not tested, for example AHI between severity groups.
- Look at the measures your protocol names first and treat the others as exploratory.

**AI summary (optional).** If Ollama and a model are installed on this computer, **Write summary** drafts a short text on a
patient or a comparison. Nothing is sent to the internet. Treat it as a draft: it is not part of the report or the export.

## 9. Privacy and release to researchers

- Names, hospital IDs, birthdates, sex and recording dates are encrypted in the database.
- Every sign-in, view, export and change is written to an audit log that can't be edited.
- The original recordings can't be downloaded from the app. They and the scanned forms are stored
  **unencrypted** in `app/storage` (with Docker, in its storage volume), with the patient's name still in them, so protect the computer with a password and disk encryption.

The app does not record consent: import only patients who have already given it in writing. Every analysed patient is
included in the comparison and the thesis export.

To share a study with researchers, an administrator opens its **Settings and release** tab and clicks **De-identify**.
This makes a copy with the identity removed from the file header, the date replaced and the patient's name masked in the
annotations. Free-text notes can still hold other personal details, so read them first.

Researchers then see the study by code only. The app has no button to take a released study back or to remove a patient
who withdraws.

## 10. Backups

The app does not back itself up. With Docker, follow [Back up](docs/app/docker.md#back-up) in the Docker guide; the key is
then in `.env` in the project folder, not in `app/.env`. Without it, keep all three together, somewhere encrypted:

| What | Why |
| --- | --- |
| `app/.env` | Holds `APP_KEY`. **Without this key, patient identity can't be read again, even with a full database backup.** |
| The database | Results, scoring, records and accounts |
| `app/storage` | Recordings and scanned forms |

To save the database to `psg.dump`, run this in PowerShell with the app started by `start.cmd`:

```powershell
docker exec polysomnography-postgres pg_dump -U postgres -Fc polysomnography -f /tmp/psg.dump
docker cp polysomnography-postgres:/tmp/psg.dump psg.dump
docker exec polysomnography-postgres rm /tmp/psg.dump
```

## 11. When something goes wrong

| You see | Do this |
| --- | --- |
| The page doesn't open | Run `start.cmd` again and leave its window open. |
| "Port 8000 is used by another program" | Close that program, or run `start.cmd -Port 8010`. |
| Docker: "The app did not start" | Run `docker compose logs` in the project folder and read the last lines. |
| Docker: "port is already allocated" | Set another `PSG_PORT` in `.env`, then run `docker-start.cmd`. |
| Docker: ".env is missing" | Put `.env` back from your backup. A new one can't read the patients' names. |
| My patients are gone | You opened the other installation. `start.cmd` is at port 8000, Docker at 8080. |
| Status stays on queued | The app isn't running fully. Run `start.cmd` or `docker-start.cmd` again. |
| **Analysis failed** | Read the message on the study page, then click **Re-run analysis**. |
| AHI says "no airflow" | The recording has no airflow channel, or the app doesn't know its name. |
| Sleep efficiency looks far too low | Set lights out and lights on. |
| New measures are missing on an old study | Click **Re-run analysis**; stored results don't change by themselves. |
| A patient is missing from **Compare** | Open the "left out" list there. The usual reason is that the night is not analysed yet, or is not a diagnostic one. |
| Group says "Not recorded" | Enter all five naps on the overnight study's report. |
| Staging import is refused | The message gives the reason, usually another night's file or a list of the wrong length. |
| Forgotten password | An administrator sets a new one under **Users and roles**. |

## 12. Limits to keep in mind

- **Automatic scoring is a first draft.** Review it before reporting. Against one human scoring of four public nights of
  healthy adults, the staging agreed on 86 to 88% of epochs (κ 0.78 to 0.80). It has not been tested this way on OSA
  patients, so import a few nights you scored by hand and read the agreement.
- Breathing events in patients under 18 are scored with adult rules and get no severity.
- Heart rhythm is not classified: the app does not look for atrial fibrillation or extra beats.
- Results are not split by body position.
- The app does not check whether a patient is eligible for the thesis.

## 13. For developers

| Read | For |
| --- | --- |
| [Project README](../README.md) | Setup, tests and repository layout |
| [docs/app](docs/app/README.md) | Architecture, data model, routes, analysis and workflows |
| [docs/aasm](docs/aasm/README.md) | The scoring rules and thresholds used |
| [docs/thesis](docs/thesis/README.md) | Thesis protocol, endpoints and statistics |
| [glossary](docs/app/glossary.md) | Terms used in the app |

Recordings can also be imported from the command line, in `app/`: `laravel studies:import /path/to/recording.edf`, then
`laravel studies:analyze`.

## Credits

- Sleep staging, spindle and slow-wave detection: [YASA](https://doi.org/10.7554/eLife.70092) (Vallat and Walker, 2021).
- Hypoxic burden: Azarbarzin et al., *European Heart Journal*, 2019.
- The signals, hypnogram and results in the study pictures come from the sample night AS_CNT_08_Night1 of
  [CCS Sleep Studio](https://github.com/CCS-NIMHANS/CCS_SleepStudio/tree/main/SamplePSGData), Centre for Consciousness
  Studies, NIMHANS, under [CC BY 4.0](https://creativecommons.org/licenses/by/4.0/). Its header was changed to an invented
  patient.
