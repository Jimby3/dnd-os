#!/usr/bin/env bash
# Daily dnd-os backup: pg_dump plus assets archive, 14-day retention.
set -euo pipefail

DEST="${DND_BACKUP_DIR:-/home/jimby/backups/dnd-os}"
KEEP_DAYS=14
DB=dnd-os-db-1
ASSETS_VOLUME=dnd-os-assets
STAMP="$(date +%Y%m%d-%H%M%S)"
TMP="$DEST/.tmp-$STAMP"
FINAL="$DEST/$STAMP"

mkdir -p "$DEST"
trap 'rm -rf "$TMP"' EXIT
mkdir "$TMP"

docker exec "$DB" sh -c 'pg_dump -U "$POSTGRES_USER" -d "$POSTGRES_DB"' | gzip > "$TMP/db.sql.gz"
gzip -t "$TMP/db.sql.gz"
[ "$(stat -c %s "$TMP/db.sql.gz")" -gt 200 ]

docker run --rm -v "$ASSETS_VOLUME":/assets:ro alpine tar -C /assets -czf - . > "$TMP/assets.tar.gz"
tar -tzf "$TMP/assets.tar.gz" > /dev/null

mv "$TMP" "$FINAL"
find "$DEST" -maxdepth 1 -type d -name '20??????-??????' -mtime +"$KEEP_DAYS" -exec rm -rf {} +
echo "backup ok: $FINAL"
