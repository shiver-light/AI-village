#!/usr/bin/env bash
set -euo pipefail

DEVELOPER_DIR="${DEVELOPER_DIR:-/Applications/Xcode.app/Contents/Developer}"
export DEVELOPER_DIR

echo "=== Between Mountains iOS Toolchain Check ==="
echo "macOS: $(sw_vers -productName) $(sw_vers -productVersion) ($(sw_vers -buildVersion)) $(uname -m)"
echo "Go: $(go version)"

if ! command -v xcodebuild >/dev/null 2>&1 || ! xcodebuild -version >/dev/null 2>&1; then
  echo "ERROR: xcodebuild unavailable (DEVELOPER_DIR=$DEVELOPER_DIR)" >&2
  exit 1
fi
xcodebuild -version

echo "--- Available iOS SDKs ---"
xcodebuild -showsdks | grep -E "iphoneos|iphonesimulator" || true

GOPATH_BIN="$(go env GOPATH)/bin"
export PATH="$GOPATH_BIN:$PATH"

if ! command -v gomobile >/dev/null 2>&1; then
  echo "ERROR: gomobile not found in PATH or $GOPATH_BIN" >&2
  echo "Install with: go install golang.org/x/mobile/cmd/gomobile@latest" >&2
  exit 1
fi
if ! command -v gobind >/dev/null 2>&1; then
  echo "ERROR: gobind not found in PATH or $GOPATH_BIN" >&2
  exit 1
fi

echo "gomobile: $(command -v gomobile)"
echo "gobind:   $(command -v gobind)"

echo "--- Available Simulators ---"
xcrun simctl list devices available | grep -E "iPhone|Booted" | head -n 15 || true
