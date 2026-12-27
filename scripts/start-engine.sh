#!/usr/bin/env bash
set -euo pipefail

SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
ROOT_DIR="$(cd "$SCRIPT_DIR/.." && pwd)"
LOG_DIR="$ROOT_DIR/logs"
mkdir -p "$LOG_DIR" "$ROOT_DIR/data"

PID_FILE="$LOG_DIR/engine.pid"

if [[ -f "$PID_FILE" ]]; then
  OLD_PID="$(cat "$PID_FILE")"
  if [[ -n "$OLD_PID" ]] && kill -0 "$OLD_PID" 2>/dev/null; then
    if [[ $# -gt 0 ]]; then
      echo "检测到新启动参数 ($*)，正在重启旧 Go 引擎 (PID: $OLD_PID)..."
      kill "$OLD_PID" 2>/dev/null || true
      for _ in $(seq 1 20); do
        if ! kill -0 "$OLD_PID" 2>/dev/null; then
          break
        fi
        sleep 0.2
      done
      rm -f "$PID_FILE"
    else
      echo "Go 引擎已在运行 (PID: $OLD_PID)"
      exit 0
    fi
  else
    rm -f "$PID_FILE"
  fi
fi

if lsof -iTCP:8090 -sTCP:LISTEN -t >/dev/null 2>&1; then
  echo "[ERR] 端口 8090 已被占用，请先停止占用进程或修改 configs/world.yaml。"
  exit 1
fi

echo "正在编译 Go 世界模拟引擎..."
(cd "$ROOT_DIR/engine" && go build -o "$ROOT_DIR/engine/bin/simulator" ./cmd/simulator)

export AI_VILLAGE_GIT_COMMIT="$(git -C "$ROOT_DIR" rev-parse --short HEAD 2>/dev/null || echo unknown)"
echo "正在启动 Go 世界模拟引擎 (commit=$AI_VILLAGE_GIT_COMMIT)..."
nohup "$ROOT_DIR/engine/bin/simulator" --root "$ROOT_DIR" "$@" >"$LOG_DIR/engine.log" 2>&1 &
NEW_PID=$!
echo "$NEW_PID" >"$PID_FILE"

for _ in $(seq 1 30); do
  if HEALTH_JSON="$(curl --noproxy 127.0.0.1,localhost -sf "http://127.0.0.1:8090/health" 2>/dev/null)"; then
    echo "Go 世界引擎已就绪 (PID: $NEW_PID, http://127.0.0.1:8090)"
    echo "启动元数据: $HEALTH_JSON"
    exit 0
  fi
  sleep 0.2
done

echo "[ERR] Go 世界引擎启动超时，请查看 $LOG_DIR/engine.log"
exit 1
