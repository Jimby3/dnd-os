# CLAUDE.md

dnd-os is a self-hosted D&D virtual tabletop.

## Stack (planned)

Go WebSocket server, SvelteKit and PixiJS frontend, Postgres, Docker Compose.

## Status

Compose skeleton, stubs only. Run:

```
cp .env.example .env
docker compose up -d --build
```

Frontend: `127.0.0.1:3110`. Backend (`/healthz`): `127.0.0.1:3111`. Postgres has no host port. Data is in volume `dnd-os-pgdata`.

## Tracking

Issues are in `Jimby3/backlog` with label `project/dnd-os`. Parent issue is 297.

## Home index

See `/home/jimby/CLAUDE.md`.
