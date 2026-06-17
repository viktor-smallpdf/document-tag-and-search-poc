# AGENTS.md

## What this service is

This is a proof-of-concept (POC) for **document tagging and search**.

The service takes a PDF document and generates descriptive tags for it
(e.g. `invoice`, `letter`, `business contract`, `energy`). Tags are produced
by connecting to an [Ollama](https://ollama.com/) server via its HTTP API and
running a small, edge-suitable model (up to ~4B parameters) to classify the
document's content.

The tags are intended to power downstream search and filtering of documents.

## Tech stack

- **Language:** Go
- **Build / task runner:** Make — common workflows (build, test, run, lint)
  are exposed as `make` targets.
- **Local orchestration:** Docker Compose — external dependencies are defined
  in `docker-compose.yml`.

### External dependencies

- An [Ollama](https://ollama.com/) server, reached over its HTTP API, hosting
  a small (≤ 4B parameter) model.
- **PostgreSQL** with the **pgvector** extension, used for storing documents,
  their tags, and vector embeddings to support search.

Both are defined as services in `docker-compose.yml`.

### Make targets

- `make deps-up` — start the external dependencies and pull the edge model.
  The edge model is configured via the `EDGE_MODEL` variable (default
  `qwen3.5:4b`); override it with `make deps-up EDGE_MODEL=<model>`.
- `make deps-down` — stop the external dependencies.
- `make deps-logs` — follow the dependency logs.

## Working in this repo

- Use the provided `make` targets rather than ad-hoc commands where one exists.
- **Keep changes small and focused.** This is a POC, so favor clarity over
  premature optimization.
- **Every change must be reviewed by a developer before it is committed.**

## Keeping this file up to date

**This file must be kept in sync with the project.** Whenever you make a change
that affects what the service does, how it is built, or how it is run, update
`AGENTS.md` in the same change so it always reflects the current state of the
project.
