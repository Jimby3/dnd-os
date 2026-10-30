# dnd-os

Self-hosted D&D virtual tabletop.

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

Frontend: `127.0.0.1:3110`. Backend health check: `127.0.0.1:3111/healthz`.
Postgres has no host port. Data is in the named volume `dnd-os-pgdata`.

## Apply database migrations

Back up the database before the first migration. The migration command keeps
the existing named volume. Do not remove or reset that volume.

```sh
docker compose --profile tools run --rm liquibase update
```

The command applies versioned SQL from `db/changelog/`. A new changelog
changes the schema only when this command runs. Service startup does not apply
migrations.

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

The test checks account creation, email uniqueness, campaign ownership, both
foreign keys, duplicate memberships, and invalid membership roles. Remove the
disposable database after the checks:

```sh
docker rm -f dnd-os-task300-test
```

Check both service endpoints:

```sh
curl -f http://127.0.0.1:3111/healthz
curl -f http://127.0.0.1:3110/
```

## Tracking

- Issues: [`Jimby3/backlog`, label `project/dnd-os`](https://github.com/Jimby3/backlog/issues?q=label%3Aproject%2Fdnd-os).
- Parent issue: [#297](https://github.com/Jimby3/backlog/issues/297).
