#!/usr/bin/env bash
set -euo pipefail

SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
ROOT_DIR="$(cd "$SCRIPT_DIR/.." && pwd)"

echo "=== Between Mountains · 环境检查 ==="

if command -v go >/dev/null 2>&1; then
  echo "[OK] Go: $(go version)"
else
  echo "[ERR] 未找到 Go，请运行: brew install go"
  exit 1
fi

GODOT_BIN=""
if command -v godot >/dev/null 2>&1; then
  GODOT_BIN="$(command -v godot)"
elif [[ -x "/Applications/Godot.app/Contents/MacOS/Godot" ]]; then
  GODOT_BIN="/Applications/Godot.app/Contents/MacOS/Godot"
fi

if [[ -n "$GODOT_BIN" ]]; then
  echo "[OK] Godot: $("$GODOT_BIN" --version 2>/dev/null || echo "$GODOT_BIN")"
else
  echo "[ERR] 未找到 Godot 4.x，请安装至 /Applications/Godot.app 或加入 PATH"
  exit 1
fi

if command -v git >/dev/null 2>&1; then
  echo "[OK] Git: $(git --version)"
fi

if command -v sqlite3 >/dev/null 2>&1; then
  echo "[OK] SQLite: $(sqlite3 --version)"
fi

for f in world.yaml characters.yaml behaviors.yaml llm.yaml map.json; do
  if [[ ! -f "$ROOT_DIR/configs/$f" ]]; then
    echo "[ERR] 缺少配置文件: $ROOT_DIR/configs/$f"
    exit 1
  fi
done
echo "[OK] 配置文件完整"
