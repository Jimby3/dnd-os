#!/usr/bin/env bash
# Start or check a disposable dnd-os test stack.
# Usage: FRONTEND_PORT=<port> PUBLIC_WS_PORT=<port> scripts/test-stack.sh <dndos-name> check|config|up|down [args...]
set -euo pipefail

project="${1:-}"
[ "$#" -ge 2 ] || { echo "usage: scripts/test-stack.sh <dndos-name> check|config|up|down [args...]" >&2; exit 2; }
shift
[[ "$project" =~ ^dndos-[a-z0-9-]+$ ]] || { echo "test-stack: project must match ^dndos-[a-z0-9-]+\$, got '$project'" >&2; exit 1; }
# A global flag here (-p, -f) would run something other than the checked config.
[[ "$1" != -* ]] || { echo "test-stack: the first compose argument must be a command, got '$1'" >&2; exit 1; }
case "$1" in
  check|config|up|down) ;;
  *) echo "test-stack: use check, config, up, or down" >&2; exit 1 ;;
esac

cd "$(dirname "$0")/.."
export COMPOSE_FILE="${COMPOSE_FILE:-$PWD/compose.yaml:$PWD/compose.test.yaml}"
export COMPOSE_ENV_FILES="$PWD/.env.example"
# Shell variables take precedence over the Compose environment file.
unset POSTGRES_USER POSTGRES_PASSWORD POSTGRES_DB PUBLIC_WS_URL GITHUB_FEEDBACK_TOKEN
compose=(docker compose -p "$project")

config="$("${compose[@]}" --profile '*' config --format json)"
problems="$(jq -r --arg p "$project-" --arg changelog "$PWD/db/changelog" '
  ([.volumes // {} | .[] | .name // empty | select(. == "dnd-os-pgdata" or . == "dnd-os-assets") | "live volume \(.)"]),
  ([.volumes // {} | to_entries[] | select(.value.external == true) | "external volume \(.key)"]),
  ([.volumes // {} | to_entries[] | select((.value.name // "") | startswith($p) | not) | "volume \(.key) is named \(.value.name // "") without prefix \($p)"]),
  ([.volumes // {} | to_entries[] | select((.value.driver // "local") != "local" or (.value.driver_opts // {} | length) > 0) | "custom volume driver or options on \(.key)"]),
  ([.services | to_entries[] | select((.value.volumes_from // [] | length) > 0) | "inherited mounts on \(.key)"]),
  ([.services[] | .volumes // [] | .[] | select(.type == "bind" and (.source != $changelog or .read_only != true)) | "unexpected bind mount \(.source)"]),
  ([.services[] | (.image // empty), .build.tags[]?
    | select(sub("^(docker[.]io|index[.]docker[.]io)/"; "") | sub("^library/"; "") | startswith("dnd-os-"))
    | "live image \(.)"]),
  ([.services[] | .ports // [] | .[] | select((.published | tonumber?) == (3110, 3111)) | "live port \(.published)"]),
  ([.services[] | .ports // [] | .[] | select(.published != null and (.published | test("^[0-9]+$") | not)) | "use one published port per mapping: \(.published)"]),
  ([.services | to_entries[] | select(.value.network_mode == "host") | "host network on \(.key)"]),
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
