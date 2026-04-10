#!/usr/bin/env bash
set -euo pipefail

SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
REPO_ROOT="$(cd "${SCRIPT_DIR}/.." && pwd)"

ACTION="${1:-restart}"
PROXY_URL="${2:-${MULTICA_PROXY_URL:-http://127.0.0.1:7890}}"

MULTICA_BIN="${REPO_ROOT}/server/bin/multica"

if [ ! -x "${MULTICA_BIN}" ]; then
  echo "Missing executable: ${MULTICA_BIN}"
  echo "Run 'make build' first."
  exit 1
fi

export HTTP_PROXY="${PROXY_URL}"
export HTTPS_PROXY="${PROXY_URL}"
export NO_PROXY="${NO_PROXY:+${NO_PROXY},}localhost,127.0.0.1"

run_multica() {
  (
    cd "${REPO_ROOT}"
    "${MULTICA_BIN}" "$@"
  )
}

echo "Using proxy: ${PROXY_URL}"

case "${ACTION}" in
  start)
    run_multica daemon start
    ;;
  stop)
    run_multica daemon stop
    ;;
  restart)
    if ! run_multica daemon stop; then
      echo "Daemon was not running or stop returned non-zero; continuing."
    fi
    run_multica daemon start
    ;;
  status)
    run_multica daemon status
    ;;
  status-json)
    run_multica daemon status --output json
    ;;
  *)
    echo "Usage: $(basename "$0") [start|stop|restart|status|status-json] [proxy_url]"
    echo "Example: $(basename "$0") restart http://127.0.0.1:7890"
    exit 1
    ;;
esac
