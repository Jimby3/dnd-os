# dnd-os

Self-hosted D&D virtual tabletop.

Character sheet routes and import limits are in [backend/CHARACTERS.md](backend/CHARACTERS.md). Apply Liquibase migration `008_character_sheets.sql` before using them.

## Stack

- Go backend.
- SvelteKit and PixiJS frontend.
- Postgres database.
- Liquibase schema migrations.
- Docker Compose.

## Start services

Copy `.env.example` to `.env`, then run:

```sh
docker compose up -d --build
```

Set `GITHUB_FEEDBACK_TOKEN` in `.env` to a dedicated GitHub token with Issues
write access to `Jimby3/backlog`. The frontend uses it to create feedback
issues. The token stays on the server.

Open `https://dnd.jimmyohara.com`. The tunnel routes to the internal frontend
and backend ports. Postgres has no host port. Data is in `dnd-os-pgdata`.

The public app is at `https://dnd.jimmyohara.com`. The tunnel sends all paths
except `/ws` to the frontend. It sends `/ws` to the backend. The table
derives its socket URL from the page origin: `wss://<host>/ws` on HTTPS, and
`ws://<host>:3111/ws` on plain HTTP. Compose serves both local and tailnet HTTP origins. Set `PUBLIC_WS_PORT` to change the backend host port. Include every page origin in `WS_ORIGINS`. The login page is public. Login and campaign membership
control access to the table.

To check the public route, open the app from outside the LAN and tailnet. Log
in, open a campaign table, and confirm it shows “Connected”. Check that the
browser connects to `wss://dnd.jimmyohara.com/ws` and receives table updates.
An unauthenticated WebSocket request must return 401. An authenticated account
outside the campaign must receive 403.

The WebSocket room endpoint is `wss://dnd.jimmyohara.com/ws?campaign=<id>`.
It uses the login `session` cookie. Set `WS_ORIGINS` to the allowed frontend
origins. See [backend/PROTOCOL.md](backend/PROTOCOL.md) for message types.
The table route is `/campaigns/<id>/table`. Set `PUBLIC_WS_URL` only when the
browser must connect to a different WebSocket URL. The DM can use either
bundled sample map or enter a map URL, add preset tokens, and draw fog.
The DM uses the left tool rail for map, token, and fog controls. The view
buttons at the lower right zoom or fit the map. Fog undo removes the last
shape, and the fog list can remove one shape. Players can move visible tokens.
The DM can show or hide the grid, turn position snapping on or off, and change
grid spacing without replacing the map. Tokens, props, and spell effects use
square sizes in grid squares. The DM can resize a selected object in the rail.
The server keeps each object inside the map and sends its accepted position to
all viewers. Existing maps start with the grid and snapping on.
The DM uploads a map (up to 25 MiB) from the Map drawer or by dropping an image
on the table. The Align grid tool sets cell size and grid offset from a box
drawn over printed cells. The Scenes drawer saves and switches whole tables.
A scene keeps the map, tokens, fog, walls, drawings, combat, and exploration.
Migration 011 turns encounter presets into scenes.
The initiative tracker syncs turns and conditions with players in real time.

## Apply database migrations

Back up the database before the first migration. The migration command keeps
the existing named volume. Do not remove or reset that volume.

`docker compose up` runs the one-shot `liquibase` service before the backend
starts. It applies the versioned SQL from `db/changelog/`. The backend does not
start when a migration fails. To apply migrations without a restart, run:

```sh
docker compose run --rm --build liquibase update
```

## Verify the schema

Run the SQL check in a transaction that rolls back its rows:

```sh
docker compose exec -T db sh -c 'psql -v ON_ERROR_STOP=1 -U "$POSTGRES_USER" -d "$POSTGRES_DB"' < db/test_account_campaign.sql
```

## Run integration checks

Start the Compose services before these checks. The disposable database uses
the Compose network and does not use the named data volume.

```sh
docker run --rm -d --name dnd-os-task300-test \
  --network dnd-os_default --network-alias task300-test \
  -e POSTGRES_USER=dndos -e POSTGRES_PASSWORD=task300test -e POSTGRES_DB=dndos \
  postgres:17-alpine
until docker exec dnd-os-task300-test pg_isready -U dndos -d dndos; do sleep 1; done
```

Apply the migration twice. The second run must report no changes:

```sh
docker compose --profile tools run --rm --no-deps \
  -e LIQUIBASE_COMMAND_URL=jdbc:postgresql://task300-test:5432/dndos \
  -e LIQUIBASE_COMMAND_USERNAME=dndos \
  -e LIQUIBASE_COMMAND_PASSWORD=task300test liquibase update
```

Run the SQL check. It rolls back all test rows:

```sh
docker exec -i dnd-os-task300-test psql -v ON_ERROR_STOP=1 -U dndos -d dndos \
  < db/test_account_campaign.sql
```

Run the Go integration test in the Go container:

```sh
docker run --rm --network dnd-os_default \
  -e PGHOST=task300-test -e PGPORT=5432 -e PGUSER=dndos \
  -e PGPASSWORD=task300test -e PGDATABASE=dndos \
  -v "$PWD/backend:/src" -w /src golang:1.27-alpine go test ./...
```

The tests check account and campaign constraints, password hashing, sessions,
invite registration and login, single-use behavior, concurrent accepts, and
the login rate limit. Remove the disposable database after the checks:

```sh
docker rm -f dnd-os-task300-test
```

Run backend unit and WebSocket integration tests with the race detector:

```sh
docker run --rm -v "$PWD/backend:/src" -w /src golang:1.27 \
  go test -race ./...
```

The live WebSocket smoke test needs a campaign and login session. Set
`DNDOS_SMOKE_CAMPAIGN` and `DNDOS_SMOKE_SESSION`, then run
`go test -tags smoke -run '^TestLiveWebSocketSmoke$' .` from `backend/`.
Run it once, restart the backend, then set `DNDOS_SMOKE_MODE=verify` and
run it again to check snapshot recovery.

Check both service endpoints:

```sh
curl -f http://127.0.0.1:3111/healthz
curl -f http://127.0.0.1:3110/
```

## Tracking

- Issues: [`Jimby3/backlog`, label `project/dnd-os`](https://github.com/Jimby3/backlog/issues?q=label%3Aproject%2Fdnd-os).
- Parent issue: [#297](https://github.com/Jimby3/backlog/issues/297).

## Account setup

Account and campaign pages use the shared styles and components in
[frontend/docs/DESIGN.md](frontend/docs/DESIGN.md). Keep later UI work aligned
with that guide.

Apply migrations before the first login:

```sh
docker compose --profile tools run --rm liquibase update
```

Create the first owner and campaign. The command prompts for a password. It also accepts a password from standard input.

```sh
docker compose exec -it backend /backend create-owner \
  --email owner@example.com --name "Campaign Owner" --campaign "My Campaign"
```

Reset an account password. This removes all of that account's sessions.

```sh
docker compose exec -it backend /backend reset-password --email owner@example.com
```

Run the Go command in the integration checks section against its disposable database. Then run the frontend checks:

```sh
cd frontend && npm run check && npm run build
```

Run client state tests with `cd frontend && npm test`.

## Test stacks

Start every test stack with `scripts/test-stack.sh`. Never run `docker compose -p` directly.
Use `check`, `config`, `up`, or `down` after the project name. The script requires
a name that matches `dndos-<name>` and uses the settings from `.env.example`.
It refuses live volumes, live images, ports 3110 and 3111, and ports outside 127.0.0.1.
Each stack gets its own volumes `dndos-<name>-pgdata` and `dndos-<name>-assets`.

```sh
cd ~/code/dnd-os-task-<N>
export FRONTEND_PORT=3290 PUBLIC_WS_PORT=3490
export DNDOS_COMPOSE_PROJECT=dndos-t<N> DNDOS_BASE_URL=http://127.0.0.1:3290 DNDOS_API_BASE_URL=http://127.0.0.1:3490
export COMPOSE_FILE=$PWD/compose.yaml:$PWD/compose.test.yaml
scripts/test-stack.sh dndos-t<N> up -d --build --wait
(
  # Some specs pass COMPOSE_FILE as one filename.
  stack_config=$(mktemp) || exit
  trap 'rm -f -- "$stack_config"' EXIT
  scripts/test-stack.sh "$DNDOS_COMPOSE_PROJECT" config > "$stack_config" || exit
  export COMPOSE_FILE="$stack_config"
  export DNDOS_API_URL="$DNDOS_API_BASE_URL" DNDOS_WS_URL=ws://127.0.0.1:3490/ws
  cd frontend && npm run test:e2e
)
scripts/test-stack.sh dndos-t<N> down -v
```

Playwright requires `DNDOS_COMPOSE_PROJECT`, `DNDOS_BASE_URL`, and `DNDOS_API_BASE_URL`.
Both URLs must use `127.0.0.1` and a test port. The script check must pass.
The browser test creates throwaway DM and player accounts and a campaign.

## Backup and restore

A system timer, `dnd-os-backup.timer`, runs `scripts/backup.sh` daily at 04:45.
It writes `db.sql.gz` and `assets.tar.gz` to `/home/jimby/backups/dnd-os/<YYYYMMDD-HHMMSS>/`.
It deletes backups older than 14 days.
Run one backup now with `sudo systemctl start dnd-os-backup.service`.

Test a restore in a throwaway container first:

```bash
B=$(ls -d /home/jimby/backups/dnd-os/2* | tail -1)
docker network create dndos-restore
docker run -d --name dndos-restore --network dndos-restore -e POSTGRES_PASSWORD=throwaway -e POSTGRES_USER=dndos -e POSTGRES_DB=dndos postgres:17-alpine
sleep 5
gunzip -c $B/db.sql.gz | docker exec -i dndos-restore psql -v ON_ERROR_STOP=1 -U dndos -d dndos
docker exec dndos-restore psql -U dndos -d dndos -c 'select count(*) from accounts'
docker rm -f dndos-restore && docker network rm dndos-restore
```

Restore into production only after you stop the backend, and into an empty database:

```bash
docker compose stop backend frontend
gunzip -c $B/db.sql.gz | docker exec -i dnd-os-db-1 sh -c 'psql -v ON_ERROR_STOP=1 -U "$POSTGRES_USER" -d "$POSTGRES_DB"'
docker run --rm -v dnd-os-assets:/assets -v $B:/b:ro alpine tar -C /assets -xzf /b/assets.tar.gz
docker compose start backend frontend
```
