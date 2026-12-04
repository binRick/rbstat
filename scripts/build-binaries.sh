#!/usr/bin/env bash
# Build release binaries for one OS; macOS builds must run on a Mac with Xcode.
# Usage: scripts/build-binaries.sh [VERSION] [darwin|linux]
set -euo pipefail
ROOT="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
VER="${1:-$(sed -n 's/^const version = "\([^"]*\)"/\1/p' "$ROOT/cli.go")}"
TARGET_OS="${2:-$(go env GOOS)}"
cd "$ROOT"
mkdir -p dist
case "$TARGET_OS" in
  darwin)
    [ "$(uname -s)" = Darwin ] || { echo 'macOS builds require a Mac' >&2; exit 1; }
    for arch in arm64 amd64; do
      output="dist/rbstat-${VER}-darwin-${arch}"
      MACOSX_DEPLOYMENT_TARGET=12.0 CGO_ENABLED=1 GOOS=darwin GOARCH="$arch" \
        go build -trimpath -ldflags='-s -w' -o "$output" .
      codesign --force --sign - "$output"
    done
    ;;
  linux)
    for arch in amd64 arm64 386 arm ppc64le s390x riscv64; do
      CGO_ENABLED=0 GOOS=linux GOARCH="$arch" \
        go build -trimpath -ldflags='-s -w' -o "dist/rbstat-${VER}-linux-${arch}" .
    done
    ;;
  *) echo "unsupported release OS: $TARGET_OS" >&2; exit 1 ;;
esac
