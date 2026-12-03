#!/usr/bin/env bash
# Start or check a disposable dnd-os test stack. It can never use the live volumes, images, or ports.
# Usage: FRONTEND_PORT=<port> PUBLIC_WS_PORT=<port> scripts/test-stack.sh <dndos-name> check|<docker compose args...>
set -euo pipefail

project="${1:-}"
[ "$#" -ge 2 ] || { echo "usage: scripts/test-stack.sh <dndos-name> check|<docker compose args...>" >&2; exit 2; }
shift
[[ "$project" =~ ^dndos-[a-z0-9-]+$ ]] || { echo "test-stack: project must match ^dndos-[a-z0-9-]+\$, got '$project'" >&2; exit 1; }
# A global flag here (-p, -f) would run something other than the checked config.
[[ "$1" != -* ]] || { echo "test-stack: the first compose argument must be a command, got '$1'" >&2; exit 1; }

cd "$(dirname "$0")/.."
export COMPOSE_FILE="${COMPOSE_FILE:-$PWD/compose.yaml:$PWD/compose.test.yaml}"
export COMPOSE_ENV_FILES="$PWD/.env.example"
compose=(docker compose -p "$project")

config="$("${compose[@]}" config --format json)"
problems="$(jq -r --arg p "$project-" '
  ([.volumes // {} | .[] | .name // empty | select(. == "dnd-os-pgdata" or . == "dnd-os-assets") | "live volume \(.)"]),
  ([.volumes // {} | to_entries[] | select(.value.external == true) | "external volume \(.key)"]),
  ([.volumes // {} | to_entries[] | select((.value.name // "") | startswith($p) | not) | "volume \(.key) is named \(.value.name // "") without prefix \($p)"]),
  ([.services[] | .image // empty | select(startswith("dnd-os-")) | "live image \(.)"]),
  ([.services[] | .ports // [] | .[] | select(.published == "3110" or .published == "3111") | "live port \(.published)"]),
  ([.services[] | .ports // [] | .[] | select(.host_ip != "127.0.0.1") | "port \(.published) bound to \(.host_ip // "all addresses")"])
  | .[]' <<<"$config")"
if [ -n "$problems" ]; then
  echo "test-stack: refusing project $project:" >&2
  echo "$problems" | sed 's/^/  /' >&2
  exit 1
fi
echo "test-stack: $project config is isolated from the live stack" >&2

[ "$1" = check ] && exit 0
exec "${compose[@]}" "$@"
