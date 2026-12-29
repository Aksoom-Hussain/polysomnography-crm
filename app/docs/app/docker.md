# Docker

Summary: run the whole app with Docker alone: containers, settings, update, backup, restore, moving existing data in,
command line, AI summaries.

Files: `compose.yaml`, `docker-start.cmd` / `docker-start.ps1` and `.env.docker.example` in the project folder,
`app/Dockerfile`, `app/.dockerignore`, `app/analysis/constraints.txt`. Run every command below in the project folder, on
Windows in PowerShell.

## Containers

| Service | Does | Data |
| --- | --- | --- |
| `app` | Web server, at `127.0.0.1:8080` only | volume `psg-manager_storage` (recordings, scans) |
| `queue` | Scores recordings, one at a time | same volume |
| `migrate` | Updates the tables at each start, then exits | |
| `db` | PostgreSQL 17, not reachable from outside Docker | volume `psg-manager_database` |
| `ollama-link` | Optional: connects `queue` to Ollama on this computer | |

All but `db` and `ollama-link` use one image, `psg-manager`, which holds no settings and no patient data and does not
run as root. It is separate from the `start.cmd` installation: other database, other storage, other port, so both can
run side by side, but they do not share patients.

The Python packages are pinned in `analysis/constraints.txt` to the versions the analysis was checked with. A full night
and a nap gave the same results in Docker as on Windows. One value differed, the waking heart rate from the ECG, because
rounding noise in a disconnected ECG can be counted as heartbeats.

## Start

Windows: run `docker-start.cmd`. It opens Docker Desktop, writes `.env` with a new key and database password, builds,
starts and creates the three first accounts. Run it again after every `git pull`; it keeps settings and data.

macOS and Linux (not tried yet):

```sh
cp .env.docker.example .env      # fill in APP_KEY and POSTGRES_PASSWORD, the file says how
docker compose up -d --build --wait app queue
docker compose exec app ./psg-manager db:seed --force    # first time only: creates the accounts
```

| To | Run |
| --- | --- |
| Stop | `docker compose stop` (waits up to 10 minutes for a running analysis) |
| See what runs | `docker compose ps` |
| Read the messages | `docker compose logs -f app queue` |
| Remove the containers, keep the data | `docker compose down` |

`docker compose down -v` also deletes the volumes: **every patient and recording is lost.**

The containers start again with Docker Desktop, unless you stopped them.

## Settings (`.env` in the project folder)

| Name | Meaning |
| --- | --- |
| `APP_KEY` | Encrypts patient identity. Never change it once there are patients. |
| `POSTGRES_PASSWORD` | Set when the database is first created. Changing it here later does not change the database. |
| `PSG_PORT` | Port on this computer, 8080 |
| `OLLAMA_MODEL`, `COMPOSE_PROFILES=ai` | AI summaries, see below |

This is not `app/.env`, which belongs to `start.cmd`. The port is bound to this computer. Do not open it to a network
without a reverse proxy that adds HTTPS: sign-ins and patient data would travel unprotected.

## Back up

```powershell
mkdir backup
docker compose exec -T db pg_dump -U psg -Fc -f /tmp/psg.dump polysomnography
docker compose cp db:/tmp/psg.dump backup/psg.dump
docker compose exec -T db rm /tmp/psg.dump
docker compose cp app:/srv/psg/storage backup/storage
copy .env backup\.env
```

Do this while no analysis is running. Move `backup` to an encrypted disk: the recordings in it are not encrypted, and its
`.env` opens the names in the database. Don't write the dump with `>`; PowerShell damages it.

## Restore

On a computer without a PSG Manager database in Docker, with `backup` in the project folder:

```powershell
copy backup\.env .env
docker compose up -d --wait db
docker compose cp backup/psg.dump db:/tmp/psg.dump
docker compose exec -T db pg_restore -U psg -d polysomnography --clean --if-exists --no-owner /tmp/psg.dump
docker compose exec -T db rm /tmp/psg.dump
.\docker-start.cmd
docker compose cp backup/storage/. app:/srv/psg/storage
docker compose exec -T -u root app sh -c "chown -R psg:psg storage && chmod -R go-rwx storage"
```

To go back to a backup on the same computer, run `docker compose stop app queue` first and leave out the first line.
This replaces everything entered since the backup.

## Move the `start.cmd` data into Docker

Start once with `start.cmd` on the current version, so the tables are up to date, and wait until no analysis runs. Then:

1. Copy `.env.docker.example` to `.env`. Set `APP_KEY` to **the same value as in `app/.env`**, or the names can't be
   read, and `POSTGRES_PASSWORD` to a new password. Don't run `docker-start.cmd` before this: it would make another key.
2. Run:

```powershell
docker exec polysomnography-postgres pg_dump -U postgres -Fc -f /tmp/psg.dump polysomnography
docker cp polysomnography-postgres:/tmp/psg.dump psg.dump
docker exec polysomnography-postgres rm /tmp/psg.dump
docker compose up -d --wait db
docker compose cp psg.dump db:/tmp/psg.dump
docker compose exec -T db pg_restore -U psg -d polysomnography --clean --if-exists --no-owner /tmp/psg.dump
docker compose exec -T db rm /tmp/psg.dump
.\docker-start.cmd
docker compose cp app/storage/edf app:/srv/psg/storage/
docker compose cp app/storage/app app:/srv/psg/storage/
docker compose exec -T -u root app sh -c "chown -R psg:psg storage && chmod -R go-rwx storage"
del psg.dump
```

3. Open a patient and a signal page at http://localhost:8080. The accounts and passwords are the old ones.

This copies; the old installation stays as it was. From then on enter data in one of the two only.

## Command line

```powershell
docker compose cp night.edf app:/tmp/night.edf
docker compose exec app ./psg-manager studies:import /tmp/night.edf
docker compose exec -u root app rm /tmp/night.edf

# A native DOMINO recording folder to EDF (see domino.md)
docker compose cp "RECORDING FOLDER" app:/tmp/rec
docker compose exec app python analysis/domino_to_edf.py /tmp/rec /tmp/out.edf --code PATIENT_ID
docker compose cp app:/tmp/out.edf out.edf
docker compose exec -u root app rm -rf /tmp/rec /tmp/out.edf
```

An import from the command line does not start the analysis; click **Run sleep analysis** on the study. In Git Bash, put
`MSYS_NO_PATHCONV=1` before commands with `/tmp` paths.

## AI summaries

Install Ollama and a model on this computer, set `OLLAMA_MODEL` in `.env`, remove the `#` before `COMPOSE_PROFILES=ai`
and run `docker-start.cmd`. The app accepts a language model on its own loopback address only, so `ollama-link` listens
there, inside the `queue` container, and passes requests to Ollama on this computer. On Linux, Ollama must also listen
on the Docker network address, not only on 127.0.0.1.
