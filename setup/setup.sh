#!/usr/bin/env bash
# Ensure Go 1.22+ and bee-happy/server deps; then build.
# Usage: ./setup/setup.sh   OR   bash setup/setup.sh
set -euo pipefail

SKIP_INSTALL="${SKIP_INSTALL:-0}"
SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
BEE_HAPPY_ROOT="$(dirname "$SCRIPT_DIR")"
SERVER_DIR="$BEE_HAPPY_ROOT/server"

echo "Bee-happy root: $BEE_HAPPY_ROOT"
echo "Server dir:    $SERVER_DIR"

if [[ ! -d "$SERVER_DIR" ]]; then
  echo "error: expected $SERVER_DIR" >&2
  exit 1
fi

have_go() {
  command -v go >/dev/null 2>&1
}

go_ok() {
  have_go || return 1
  # go version -> "go version go1.22.0 linux/amd64"
  local v
  v="$(go version | awk '{print $3}' | sed 's/^go//')"
  local major minor
  major="$(echo "$v" | cut -d. -f1)"
  minor="$(echo "$v" | cut -d. -f2)"
  [[ "${major:-0}" -gt 1 ]] && return 0
  [[ "${major:-0}" -eq 1 && "${minor:-0}" -ge 22 ]] && return 0
  return 1
}

install_go_hint() {
  cat <<'EOF'
Go 1.22+ not found. Install one of:
  - https://go.dev/dl/  (official tarball / installer)
  - macOS:   brew install go
  - Debian/Ubuntu: sudo apt-get install -y golang-go   (check version >= 1.22)
  - Fedora:  sudo dnf install golang

Then re-run this script.
EOF
}

if ! go_ok; then
  echo "warning: need Go 1.22+ on PATH" >&2
  if [[ "$SKIP_INSTALL" == "1" ]]; then
    install_go_hint
    exit 1
  fi
  if command -v brew >/dev/null 2>&1; then
    echo "Trying: brew install go"
    brew install go
  elif command -v apt-get >/dev/null 2>&1; then
    echo "Trying: sudo apt-get install -y golang-go (verify version >= 1.22 afterward)"
    sudo apt-get update -y
    sudo apt-get install -y golang-go || true
  else
    install_go_hint
    exit 1
  fi
fi

if ! go_ok; then
  echo "error: Go 1.22+ still not available" >&2
  install_go_hint
  exit 1
fi

echo "Using: $(go version)"

cd "$SERVER_DIR"
echo ""
echo "go mod tidy ..."
go mod tidy

echo ""
echo "go mod download ..."
go mod download

echo ""
echo "go build ..."
OUT="bee-delivery"
[[ "$(go env GOOS)" == windows ]] && OUT="bee-delivery.exe"
go build -o "$OUT" .

echo ""
echo "Done. Run:"
echo "  cd \"$SERVER_DIR\""
echo "  ./$OUT"
echo "  # or: go run ."
