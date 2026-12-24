#!/usr/bin/env bash
set -euo pipefail

SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"

"$SCRIPT_DIR/check-env.sh"
"$SCRIPT_DIR/start-engine.sh" "$@"
"$SCRIPT_DIR/start-renderer.sh"

echo "=== 山间 (Between Mountains) 已启动 ==="
echo "使用 ./scripts/stop.sh 优雅停止当前工程进程。"
