#!/usr/bin/env bash
# Cross-compile release binaries for every supported platform into dist/.
# Pure `go build` (CGO disabled) so it needs no toolchain beyond Go itself.
# Usage: scripts/build-release.sh [version]   (defaults to `git describe`)
set -euo pipefail

cd "$(dirname "$0")/.."

NAME="$(basename "$(go list -m)")"
VERSION="${1:-$(git describe --tags --always --dirty 2>/dev/null || echo dev)}"
OUT="dist"

rm -rf "$OUT"
mkdir -p "$OUT"

PLATFORMS=("linux/amd64" "linux/arm64" "darwin/amd64" "darwin/arm64" "windows/amd64")

for platform in "${PLATFORMS[@]}"; do
  os="${platform%/*}"
  arch="${platform#*/}"
  ext=""
  [ "$os" = "windows" ] && ext=".exe"
  bin="${OUT}/${NAME}_${VERSION}_${os}_${arch}${ext}"
  echo "building ${bin}"
  CGO_ENABLED=0 GOOS="$os" GOARCH="$arch" \
    go build -trimpath -ldflags "-s -w -X main.version=${VERSION}" -o "$bin" .
done

( cd "$OUT" && shasum -a 256 ./* > SHA256SUMS )
echo "done -> ${OUT}/"
ls -1 "$OUT"
