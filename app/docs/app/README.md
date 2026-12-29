# PSG Manager: application context

Retrieval index for the application itself. Each file covers one topic and
starts with a one-line summary so it can be chunked and searched on its own.
Domain rules live next door: `../aasm/` (AASM Scoring Manual v3) and
`../thesis/` (Sleepy vs Non-sleepy OSA thesis protocol).

| File | Covers |
| --- | --- |
| [architecture.md](architecture.md) | Stack, folders, processes, how a request and an analysis flow |
| [data-model.md](data-model.md) | Tables, columns, JSON shapes, encryption |
| [routes-and-access.md](routes-and-access.md) | Every route, its handler, and who may call it |
| [analysis-pipeline.md](analysis-pipeline.md) | `analyze.py`: staging, events, microstructure, output JSON |
| [domino.md](domino.md) | DOMINO text exports, what is imported, how its scoring rules differ |
| [docker.md](docker.md) | Running, updating, backing up and restoring the app with Docker |
| [workflows.md](workflows.md) | Clinical and research workflows end to end |
| [glossary.md](glossary.md) | Terms used across code and UI |
