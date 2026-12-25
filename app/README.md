# PSG Manager

Polysomnography (EDF/EDF+) study manager built on Laravel for Go.

## Run

```sh
createdb -h 127.0.0.1 -U postgres polysomnography
laravel migrate --seed
laravel studies:import /path/to/recording.edf
laravel dev
```

Seeded local accounts (password `password`): `admin@example.com`, `clinician@example.com`, `researcher@example.com`.

## Roles

| Role | Sees | Can |
| --- | --- | --- |
| admin | all studies, identity | de-identify, record consent, manage users, read audit log |
| clinician | all studies, identity | record or withdraw research consent |
| researcher | only consented, de-identified studies | view and download the de-identified copy |

## Privacy model

- Patient name, ID, birthdate, sex, recording date and original file name are encrypted at rest (`APP_KEY`, AES-256).
- Recordings are stored under random subject codes in `storage/edf` (mode 0600, git-ignored); no path carries identity.
- Researchers read only the de-identified file: patient/recording header fields replaced, start date set to the EDF+ anonymous date `01.01.85`, patient name tokens masked in annotations. Signal samples are untouched. Each copy has a SHA-256.
- Raw recordings are never downloadable; only the de-identified copy is exported.
- Studies a researcher may not see answer 404, not 403.
- Every login, logout, view, export, consent change and de-identification is written to `audit_logs`, which the database makes append-only.
- 15-minute encrypted sessions, no remember-me, login throttling, Inertia history encryption, no third-party font or asset requests.
