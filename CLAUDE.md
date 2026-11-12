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

## Worktrees

Several Claude sessions work here at once. Never edit in `services/dnd-os/`. It is the deploy checkout and stays on `main`.

1. Before any change, run `git worktree add ~/code/dnd-os-task-<N> -b task/<N>-<slug> main`.
2. Work only inside that worktree.
3. Merge to `main` from the worktree. Then run `git worktree remove ~/code/dnd-os-task-<N>`.

Compose project and host ports are shared. Do not run `docker compose up` from a worktree against the live stack. For browser tests, start a separate stack with `-p <name>`, other host ports, and other volume names.

## Frontend design

Read `frontend/docs/DESIGN.md` before changing account, campaign, or table UI.
Global tokens live in `frontend/src/app.css`, and shared components live in
`frontend/src/lib/ui/`.

UI rules. These override what the current code does:

- Load the `frontend-design` skill and the Svelte skills. Run `svelte-autofixer` on each changed component.
- Run `npm run lint` and `npm run check` in `frontend/` before each commit. Run `npm run format` to fix formatting. Never write minified CSS or one-line components.
- `npm run lint` fails when a component adds a raw color, a raw z-index, or a pixel offset. Known debt is in `frontend/style-baseline.json`. When you remove debt, run `node scripts/style-check.mjs --update`. Never raise a baseline count.
- Use tokens from `app.css` only. Do not write raw colors, z-index numbers, or pixel offsets in a component. Add a token if one is missing.
- Table panels go in a named table region (see DESIGN.md "Table layout"). Do not position a panel with `position: absolute` and pixel offsets.
- The global `button` rule in `app.css` leaks into every button. Use `lib/ui/` components, or reset the rule in the component.
- Before you merge a UI change, screenshot it in a headless browser at 1400x860 and 390x800. Look at each shot. Check for overlap, clipping, wrapping, and centering.
- The current table panels (rail, chat, initiative, draw, dice, zoom) break these rules. Do not copy them. Backlog task 385 moves them to regions.

The table uses an ink surface, a DM tool rail, and local zoom controls. Fog
changes sync through `fog.add`, `fog.remove`, and `fog.clear` messages.

Dice are physics dice. The roller's client runs a seeded Rapier simulation
(`frontend/src/lib/dice/`) and reports the faces. The server validates and
stores them (`backend/room/dice.go`). Other clients replay the stored throw.
See `backend/PROTOCOL.md`.

## Home index

See `/home/jimby/CLAUDE.md`.
