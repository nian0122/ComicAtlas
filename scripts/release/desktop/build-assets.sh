#!/usr/bin/env bash
set -euo pipefail

# Builds the frontend, embeds it into the desktop Go backend, and compiles the
# desktop binary. Run from anywhere; paths are resolved relative to this file.

SCRIPT_DIR="$(cd -- "$(dirname -- "${BASH_SOURCE[0]}")" && pwd)"
ROOT="$(cd -- "$SCRIPT_DIR/../../.." && pwd)"

WEB_DIR="$ROOT/web"
GO_DIR="$ROOT/go"
WEBSERVE_DIR="$GO_DIR/internal/platform/webserve"

SKIP_BUILD=0
for arg in "$@"; do
  case "$arg" in
    --skip-build)
      SKIP_BUILD=1
      ;;
    -h|--help)
      echo "Usage: $(basename "$0") [--skip-build]"
      exit 0
      ;;
    *)
      echo "error: unknown argument: $arg" >&2
      exit 2
      ;;
  esac
done

if [[ "$SKIP_BUILD" -eq 1 ]]; then
  if [[ ! -f "$WEB_DIR/dist/index.html" ]]; then
    echo "error: --skip-build requires $WEB_DIR/dist/index.html to exist" >&2
    exit 1
  fi
  echo "Skipping frontend build; using existing web/dist"
else
  if ! command -v corepack >/dev/null 2>&1; then
    echo "error: corepack not found; Node 24 with corepack is required" >&2
    exit 1
  fi
  # `corepack enable` may require elevated permissions on Windows. Install the
  # shims into a temporary directory and prepend it to PATH so both this script
  # and the nested `pnpm` calls in package.json resolve pnpm 9.15.0 (the
  # version pinned in web/package.json) without touching the global install.
  SHIM_DIR="$(mktemp -d)"
  trap 'rm -rf "$SHIM_DIR"' EXIT
  corepack enable --install-directory "$SHIM_DIR"
  export PATH="$SHIM_DIR:$PATH"
  (
    cd "$WEB_DIR"
    pnpm install --frozen-lockfile
    pnpm build
  )
  if [[ ! -f "$WEB_DIR/dist/index.html" ]]; then
    echo "error: frontend build did not produce $WEB_DIR/dist/index.html" >&2
    exit 1
  fi
fi

echo "Copying web/dist into $WEBSERVE_DIR/dist"
rm -rf "$WEBSERVE_DIR/dist"
mkdir -p "$WEBSERVE_DIR/dist"
cp -R "$WEB_DIR/dist/." "$WEBSERVE_DIR/dist/"

echo "Generating $WEBSERVE_DIR/embed_gen.go"
cp "$SCRIPT_DIR/embed_gen.go.tmpl" "$WEBSERVE_DIR/embed_gen.go"

echo "Building desktop backend"
(
  cd "$GO_DIR"
  go build -tags desktop ./cmd/comicatlas
)

echo "Desktop assets and binary are ready."
