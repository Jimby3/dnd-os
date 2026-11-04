# CLAUDE.md

dnd-os is a self-hosted D&D virtual tabletop.

## Stack

Go WebSocket server, SvelteKit and PixiJS frontend, Postgres, Docker Compose.

## Status

Compose runs the SvelteKit frontend, Go backend, and Postgres. The backend has
login, campaign membership, and authoritative WebSocket rooms. Room snapshots
use the `room_state` table. Apply schema changes with Liquibase before use.
The client table canvas is available at `/campaigns/<id>/table` on
`https://dnd.jimmyohara.com`. Run:

```
cp .env.example .env
docker compose up -d --build
```

The Cloudflare tunnel routes the public host to the frontend and backend. Postgres has no host port. Data is in volume `dnd-os-pgdata`.

## Tracking

Issues are in `Jimby3/backlog` with label `project/dnd-os`. Parent issue is 297.

## Frontend design

Read `frontend/docs/DESIGN.md` before changing account, campaign, or table UI.
Global tokens live in `frontend/src/app.css`, and shared components live in
`frontend/src/lib/ui/`.

The table uses an ink surface, a DM tool rail, and local zoom controls. Fog
changes sync through `fog.add`, `fog.remove`, and `fog.clear` messages.

Dice are physics dice. The roller's client runs a seeded Rapier simulation
(`frontend/src/lib/dice/`) and reports the faces. The server validates and
stores them (`backend/room/dice.go`). Other clients replay the stored throw.
See `backend/PROTOCOL.md`.

## Home index

See `/home/jimby/CLAUDE.md`.
