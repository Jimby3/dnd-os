# dnd-os

Self-hosted D&D virtual tabletop.

## Planned stack

- Go WebSocket server.
- SvelteKit and PixiJS frontend.
- Postgres.
- Docker Compose.

## Status

Compose skeleton, stubs only. Run:

```
cp .env.example .env
docker compose up -d --build
```

Frontend: `127.0.0.1:3110`. Backend (`/healthz`): `127.0.0.1:3111`. Postgres has no host port. Data is in volume `dnd-os-pgdata`.

## Tracking

- Issues: [`Jimby3/backlog`, label `project/dnd-os`](https://github.com/Jimby3/backlog/issues?q=label%3Aproject%2Fdnd-os).
- Parent issue: [#297](https://github.com/Jimby3/backlog/issues/297).
