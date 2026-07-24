#!/usr/bin/env bash

set -Eeuo pipefail

readonly PROJECT_DIR="$(cd -- "$(dirname -- "${BASH_SOURCE[0]}")" && pwd)"
readonly SERVICES_DIR="$PROJECT_DIR/services"
readonly UI_DIR="$PROJECT_DIR/ui"
readonly ENV_FILE="$PROJECT_DIR/.env"
readonly SHUTDOWN_GRACE_SECONDS=5

readonly API_HOST="127.0.0.1"
readonly API_PORT="9092"
readonly MCP_HOST="127.0.0.1"
readonly MCP_PORT="9099"
readonly UI_HOST="127.0.0.1"
readonly UI_PORT="8080"

RUNTIME_DIR=""

declare -a SERVICE_NAMES=()
declare -a SERVICE_PIDS=()

die() {
  printf 'Error: %s\n' "$*" >&2
  exit 1
}

require_command() {
  local command_name="$1"

  command -v "$command_name" >/dev/null 2>&1 ||
    die "Required command not found: $command_name"
}

start_service() {
  local name="$1"
  shift

  printf 'Starting %-4s: ' "$name"
  printf '%q ' "$@"
  printf '\n'

  # Start the service in a new session/process group.
  # Killing -PID later terminates the service and all its descendants.
  setsid "$@" &

  SERVICE_NAMES+=("$name")
  SERVICE_PIDS+=("$!")
}

cleanup() {
  local exit_code=$?
  local pid
  local index
  local killer_pid
  local groups_alive=0

  # Prevent recursive EXIT handling and interruption during cleanup.
  trap - EXIT
  trap '' INT TERM HUP

  set +e

  if ((${#SERVICE_PIDS[@]} > 0)); then
    printf '\nStopping services...\n'

    for index in "${!SERVICE_PIDS[@]}"; do
      pid="${SERVICE_PIDS[$index]}"

      if kill -0 -- "-$pid" 2>/dev/null; then
        printf '  stopping %s (process group %s)\n' \
          "${SERVICE_NAMES[$index]}" "$pid"

        kill -TERM -- "-$pid" 2>/dev/null
      fi
    done

    # Force-stop process groups that ignore SIGTERM.
    (
      sleep "$SHUTDOWN_GRACE_SECONDS"

      for pid in "${SERVICE_PIDS[@]}"; do
        kill -KILL -- "-$pid" 2>/dev/null
      done
    ) &
    killer_pid=$!

    # Reap direct child processes.
    for pid in "${SERVICE_PIDS[@]}"; do
      wait "$pid" 2>/dev/null
    done

    # After the parent processes are reaped, check whether any descendants
    # are still running in their original process groups.
    for pid in "${SERVICE_PIDS[@]}"; do
      if kill -0 -- "-$pid" 2>/dev/null; then
        groups_alive=1
        break
      fi
    done

    if ((groups_alive)); then
      wait "$killer_pid" 2>/dev/null
    else
      kill "$killer_pid" 2>/dev/null
      wait "$killer_pid" 2>/dev/null
    fi
  fi

  if [[ -n "$RUNTIME_DIR" ]]; then
    rm -rf -- "$RUNTIME_DIR"
  fi

  exit "$exit_code"
}

main() {
  local status

  require_command go
  require_command pnpm
  require_command setsid

  [[ -r "$ENV_FILE" ]] ||
    die "Missing or unreadable $ENV_FILE. Copy .env.example to .env and fill in its values."

  [[ -d "$UI_DIR/node_modules" ]] ||
    die "UI dependencies are missing. Run: pnpm --dir \"$UI_DIR\" install --frozen-lockfile"

  # Make relative application paths resolve from the project root.
  cd "$PROJECT_DIR"

  set -a
  # shellcheck disable=SC1090
  source "$ENV_FILE"
  set +a

  # Fixed local development endpoints.
  export TD_HTTP_LISTEN_HOST="$API_HOST"
  export TD_HTTP_LISTEN_PORT="$API_PORT"
  export TD_MCP_SERVER_URL="http://$MCP_HOST:$MCP_PORT"

  export MCP_HTTP_LISTEN_HOST="$MCP_HOST"
  export MCP_HTTP_LISTEN_PORT="$MCP_PORT"

  RUNTIME_DIR="$(mktemp -d "${TMPDIR:-/tmp}/social-job-scanner.XXXXXX")"

  trap cleanup EXIT
  trap 'exit 130' INT
  trap 'exit 143' TERM
  trap 'exit 129' HUP

  printf 'Building local services...\n'

  go -C "$SERVICES_DIR" build \
    -buildvcs=false \
    -o "$RUNTIME_DIR/social-scanner" \
    ./socials/cmd

  go -C "$SERVICES_DIR" build \
    -buildvcs=false \
    -o "$RUNTIME_DIR/mcp-service" \
    ./mcp_service/cmd

  printf '\n'

  start_service \
    "MCP" \
    "$RUNTIME_DIR/mcp-service" serve

  start_service \
    "API" \
    "$RUNTIME_DIR/social-scanner" serve

  # Run vite directly (not via `pnpm run dev`) so a shutdown signal doesn't make
  # pnpm's lifecycle wrapper print a spurious "[ELIFECYCLE] Command failed." on
  # every teardown.
  start_service \
    "UI" \
    pnpm --dir "$UI_DIR" exec vite

  printf '\nServices are running:\n'
  printf '  UI:  http://%s:%s\n' "$UI_HOST" "$UI_PORT"
  printf '  API: http://%s:%s\n' "$API_HOST" "$API_PORT"
  printf '  MCP: http://%s:%s\n' "$MCP_HOST" "$MCP_PORT"
  printf '\nPress Ctrl+C to stop all services.\n\n'

  # Stop the entire environment when any service exits.
  if wait -n "${SERVICE_PIDS[@]}"; then
    status=0
  else
    status=$?
  fi

  printf '\nA service exited with status %d. Stopping the others.\n' \
    "$status" >&2

  return "$status"
}

main "$@"