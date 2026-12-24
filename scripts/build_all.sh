#!/usr/bin/env bash
set -euo pipefail

# Can be run from anywhere — always resolves the repository root automatically.
ROOT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
DIST_DIR="${ROOT_DIR}/dist"
SERVER_DIR="${ROOT_DIR}/server"

SKIP_WORKSPACE=0
for arg in "$@"; do
  case "$arg" in
    --skip-workspace) SKIP_WORKSPACE=1 ;;
    -h|--help)
      echo "Usage: $0 [--skip-workspace]"
      echo "Rebuilds accordbible-agentic-workspace.zip and compiles accordbible-agent-server for Linux (amd64/arm64), Windows (amd64/arm64), and macOS (arm64/amd64 + universal) into dist/."
      echo ""
      echo "Options:"
      echo "  --skip-workspace  Skip rebuilding accordbible-agentic-workspace.zip"
      exit 0
      ;;
    *)
      echo "Unknown option: $arg" >&2
      exit 1
      ;;
  esac
done

mkdir -p "${DIST_DIR}"

if [[ "${SKIP_WORKSPACE}" -eq 0 ]]; then
  echo "==> Rebuilding workspace archive (accordbible-agentic-workspace.zip)..."
  (
    cd "${ROOT_DIR}"
    python3 scripts/adapt_and_pack_workspace.py --pack-only
  )
fi

cd "${SERVER_DIR}"

build_target() {
  local goos="$1"
  local goarch="$2"
  local ext="${3:-}"
  local out="${DIST_DIR}/accordbible-agent-server-${goos}-${goarch}${ext}"
  echo "==> Building ${goos}/${goarch} -> ${out}"
  CGO_ENABLED=0 GOOS="${goos}" GOARCH="${goarch}" \
    go build -trimpath -ldflags="-w -s" -o "${out}" ./cmd/accordbible-agent-server
}

build_target linux amd64
build_target linux arm64
build_target windows amd64 ".exe"
build_target windows arm64 ".exe"
build_target darwin arm64
build_target darwin amd64

if command -v lipo >/dev/null 2>&1; then
  echo "==> Creating macOS universal binary -> ${DIST_DIR}/accordbible-agent-server-darwin-universal"
  lipo -create \
    -output "${DIST_DIR}/accordbible-agent-server-darwin-universal" \
    "${DIST_DIR}/accordbible-agent-server-darwin-arm64" \
    "${DIST_DIR}/accordbible-agent-server-darwin-amd64"
fi

echo ""
echo "==> Build complete:"
ls -lh "${DIST_DIR}"
