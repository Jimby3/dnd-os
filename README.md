![dnd-os](docs/banner.svg)

dnd-os lets a Dungeon Master run a D&D session in the browser, on their own server.

![A Dungeon Master drags a fighter to the door of an inn, reveals the hall under the fog of war, and moves the fighter inside.](docs/media/demo.gif)

## What it does

- Syncs the map, tokens, fog, drawings, and initiative to every player over WebSockets.
- Hides what players must not see. The server removes fogged tokens, walls, and dark props before it sends a view.
- Loads maps from images or Universal VTT files (`.dd2vtt`, `.uvtt`), with their walls.
- Rolls 3D dice. Every player sees the same throw and the same result.
- Keeps character sheets, quests, chat, saved scenes, and a session schedule for each campaign.

## Quick start

You need Docker with Compose, `bash`, and `jq`. This starts an isolated local stack with a default database password.

```sh
git clone https://github.com/Jimby3/dnd-os.git && cd dnd-os
FRONTEND_PORT=3210 PUBLIC_WS_PORT=3211 scripts/test-stack.sh dndos-local up -d --build --wait
docker exec -it dndos-local-backend-1 /backend create-owner \
  --email owner@example.com --name "Owner" --campaign "My Campaign"
```

The last command asks for a password. Open `http://127.0.0.1:3210` and log in with it.

Stop the stack and delete its data:

```sh
FRONTEND_PORT=3210 PUBLIC_WS_PORT=3211 scripts/test-stack.sh dndos-local down -v
```

## Test

```sh
docker run --rm -v "$PWD/backend":/src -w /src golang:1.27 go test ./...
(cd frontend && npm ci && npm test)
```

## Architecture

```mermaid
flowchart LR
  B[Browser: SvelteKit and PixiJS] -->|pages and API| F[SvelteKit server]
  B <-->|WebSocket| G[Go backend]
  F --> G
  G --> P[(Postgres)]
  G --> A[(Asset volume)]
  L[Liquibase] -->|migrations| P
```

The Go backend holds one room for each campaign. It checks each change, gives it a revision number, and sends it to the connected clients. The DM gets the full state. Each player gets a view that the server filters by fog, walls, and token vision. The message types are in [backend/PROTOCOL.md](backend/PROTOCOL.md). Server operations are in [docs/OPERATIONS.md](docs/OPERATIONS.md).

## Status

In use at `dnd.jimmyohara.com`. Map and icon credits are in [ATTRIBUTION.md](frontend/static/ATTRIBUTION.md).
