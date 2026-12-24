#!/usr/bin/env bash
set -euo pipefail

SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
ROOT_DIR="$(cd "$SCRIPT_DIR/.." && pwd)"
LOG_DIR="$ROOT_DIR/logs"
mkdir -p "$LOG_DIR"

PID_FILE="$LOG_DIR/renderer.pid"

if [[ -f "$PID_FILE" ]]; then
  OLD_PID="$(cat "$PID_FILE")"
  if [[ -n "$OLD_PID" ]] && kill -0 "$OLD_PID" 2>/dev/null; then
    echo "Godot 渲染器已在运行 (PID: $OLD_PID)"
    exit 0
  fi
  rm -f "$PID_FILE"
fi

GODOT_BIN=""
if command -v godot >/dev/null 2>&1; then
  GODOT_BIN="$(command -v godot)"
elif [[ -x "/Applications/Godot.app/Contents/MacOS/Godot" ]]; then
  GODOT_BIN="/Applications/Godot.app/Contents/MacOS/Godot"
else
  echo "[ERR] 未找到 Godot 4.x"
  exit 1
fi

echo "正在启动 Godot 2.5D 渲染器..."
nohup "$GODOT_BIN" --path "$ROOT_DIR/renderer" >"$LOG_DIR/renderer.log" 2>&1 &
NEW_PID=$!
echo "$NEW_PID" >"$PID_FILE"
echo "Godot 渲染器已启动 (PID: $NEW_PID)"
