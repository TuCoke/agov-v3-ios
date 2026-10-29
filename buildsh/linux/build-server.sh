#!/usr/bin/env bash
# 在 Linux 机器上直接打包服务端（不需要 Windows）。
#
# 用法:
#   ./build-server.sh                # 出 Linux amd64 版,产物在 dist-server/linux
#   ./build-server.sh --windows      # 出 Windows 版(交叉编译)
#   ./build-server.sh --install      # 打完直接装到 /opt/autogo-server 并重启服务
#
# 依赖: Go 1.25+（--install 还需要 systemd 与 root）
set -euo pipefail

SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
REPO="$(cd "$SCRIPT_DIR/../.." && pwd)"
V2="$REPO/v2"
TARGET_OS="linux"
DO_INSTALL=0

for arg in "$@"; do
  case "$arg" in
    --windows) TARGET_OS="windows" ;;
    --install) DO_INSTALL=1 ;;
    -h|--help) sed -n '2,10p' "$0"; exit 0 ;;
    *) echo "未知参数: $arg"; exit 1 ;;
  esac
done

if ! command -v go >/dev/null 2>&1; then
  echo "[失败] 找不到 go，请先装 Go 1.25+" >&2
  exit 1
fi
echo "go: $(go version)"
echo "仓库: $REPO"

OUT="$REPO/dist-server/$TARGET_OS"
mkdir -p "$OUT"

export CGO_ENABLED=0
export GOOS="$TARGET_OS"
export GOARCH=amd64

suffix=""
[ "$TARGET_OS" = "windows" ] && suffix=".exe"

# 服务端 + 四个运维小工具，一起出，免得线上缺一个只能干瞪眼
for pair in \
  "./server/cmd/server:autogov-server" \
  "./server/cmd/token:token" \
  "./server/cmd/dbinit:dbinit" \
  "./server/cmd/import:import-legacy" \
  "./server/cmd/tenant-import:tenant-import"; do
  pkg="${pair%%:*}"
  name="${pair##*:}"
  echo "=== 编译 $pkg ==="
  ( cd "$V2" && go build -trimpath -ldflags "-s -w -checklinkname=0" -o "$OUT/$name$suffix" "$pkg" )
  echo "  [OK] $name$suffix"
done

echo
echo "产物: $OUT"
ls -lh "$OUT"

if [ "$DO_INSTALL" = "1" ]; then
  if [ "$TARGET_OS" != "linux" ]; then
    echo "[失败] --install 只支持 linux 产物" >&2
    exit 1
  fi
  if [ "$(id -u)" != "0" ]; then
    echo "[失败] --install 需要 root" >&2
    exit 1
  fi
  echo
  echo "=== 安装到 /opt/autogo-server（保留 web/ 与数据目录） ==="
  BAK="/root/agov-install-$(date +%Y%m%d-%H%M%S)"
  mkdir -p "$BAK"
  cp -a /opt/autogo-server/autogov-server "$BAK/" 2>/dev/null || true
  for f in autogov-server token dbinit import-legacy tenant-import; do
    install -m755 "$OUT/$f" "/opt/autogo-server/$f"
  done
  systemctl restart autogo-server
  sleep 8
  echo "服务状态: $(systemctl is-active autogo-server)"
  curl -s -o /dev/null -w 'healthz=%{http_code}\n' http://127.0.0.1:9091/healthz || true
  echo "旧二进制备份在: $BAK"
fi
