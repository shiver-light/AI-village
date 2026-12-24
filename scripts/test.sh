#!/usr/bin/env bash
set -euo pipefail

SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
ROOT_DIR="$(cd "$SCRIPT_DIR/.." && pwd)"

echo "=== 运行 Go 引擎测试 ==="
(cd "$ROOT_DIR/engine" && go test -v ./... && go test -race ./... && go vet ./...)

echo "=== 运行 24 小时无界面模拟验证 ==="
(cd "$ROOT_DIR/engine" && go run ./cmd/simulator --root "$ROOT_DIR" --headless --days 1 --stats)

GODOT_BIN=""
if command -v godot >/dev/null 2>&1; then
  GODOT_BIN="$(command -v godot)"
elif [[ -x "/Applications/Godot.app/Contents/MacOS/Godot" ]]; then
  GODOT_BIN="/Applications/Godot.app/Contents/MacOS/Godot"
fi

if [[ -n "$GODOT_BIN" ]]; then
  echo "=== 运行 Godot 工程无头导入检查 ==="
  "$GODOT_BIN" --headless --path "$ROOT_DIR/renderer" --quit --import || true
fi

echo "=== 全部测试完成 ==="
