#!/usr/bin/env bash
set -euo pipefail

SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
ROOT_DIR="$(cd "$SCRIPT_DIR/.." && pwd)"
LOG_DIR="$ROOT_DIR/logs"

stop_pid_file() {
  local name="$1"
  local file="$2"
  if [[ -f "$file" ]]; then
    local pid
    pid="$(cat "$file")"
    if [[ -n "$pid" ]] && kill -0 "$pid" 2>/dev/null; then
      echo "正在优雅停止 $name (PID: $pid)..."
      kill -TERM "$pid" 2>/dev/null || true
      for _ in $(seq 1 25); do
        if ! kill -0 "$pid" 2>/dev/null; then
          break
        fi
        sleep 0.2
      done
      if kill -0 "$pid" 2>/dev/null; then
        kill -KILL "$pid" 2>/dev/null || true
      fi
    fi
    rm -f "$file"
  fi
}

stop_pid_file "Godot 渲染器" "$LOG_DIR/renderer.pid"
stop_pid_file "Go 世界引擎" "$LOG_DIR/engine.pid"
echo "已停止 Between Mountains 进程。"
