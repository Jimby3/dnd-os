# CLAUDE.md

dnd-os is a self-hosted D&D virtual tabletop.

## Stack

Go WebSocket server, SvelteKit and PixiJS frontend, Postgres, Docker Compose.

## Status

Compose runs the SvelteKit frontend, Go backend, and Postgres. The backend has
login, campaign membership, and authoritative WebSocket rooms. Room snapshots
use the `room_state` table. Apply schema changes with Liquibase before use.
The client table canvas is available at `/campaigns/<id>/table`. Public host
configuration remains planned. Run:

```
cp .env.example .env
docker compose up -d --build
```

Frontend: `http://home-server.tail7ea870.ts.net:3110`. Backend (`/healthz`): `http://100.112.103.70:3111/healthz`. Both ports bind to the home-server Tailscale IP. Postgres has no host port. Data is in volume `dnd-os-pgdata`.

## Tracking

Issues are in `Jimby3/backlog` with label `project/dnd-os`. Parent issue is 297.

## Home index

See `/home/jimby/CLAUDE.md`.
