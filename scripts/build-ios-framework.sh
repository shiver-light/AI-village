#!/usr/bin/env bash
set -euo pipefail

ROOT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
DEVELOPER_DIR="${DEVELOPER_DIR:-/Applications/Xcode.app/Contents/Developer}"
export DEVELOPER_DIR

GOPATH_BIN="$(go env GOPATH)/bin"
export PATH="$GOPATH_BIN:$PATH"

"$ROOT_DIR/scripts/check-ios.sh"

OUT_DIR="$ROOT_DIR/ios/Frameworks"
OUT_XCF="$OUT_DIR/SimulationCore.xcframework"
mkdir -p "$OUT_DIR"
rm -rf "$OUT_XCF"

echo "=== Building SimulationCore.xcframework ==="
cd "$ROOT_DIR/engine"
gomobile bind \
  -v \
  -target=ios,iossimulator \
  -iosversion=16.0 \
  -o "$OUT_XCF" \
  ./mobile

echo "=== XCFramework Built ==="
ls -lh "$OUT_XCF"
du -sh "$OUT_XCF"
