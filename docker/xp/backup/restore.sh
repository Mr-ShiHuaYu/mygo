#!/usr/bin/env bash
# 从备份恢复 mygo 的 Windows XP / 386 测试环境，并启动。
#
# 用法：
#   ./restore.sh                # 用 docker/xp/dist 里的备份
#   ./restore.sh /path/to/backup
#
# 前置条件：docker + compose 插件可用；能联网拉取 dockurr/windows:6.04；
#          /dev/net/tun 存在（QEMU 用户态网络需要）。
set -euo pipefail

HERE="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
XP_DIR="$(cd "$HERE/.." && pwd)"
SRC="${1:-${XP_BACKUP_DIR:-$XP_DIR/dist}}"

die() { echo "错误: $*" >&2; exit 1; }

[ -d "$SRC" ] || die "备份目录不存在: $SRC"
[ -f "$SRC/xp-disk.tar.gz" ] || die "缺少 $SRC/xp-disk.tar.gz"

command -v docker >/dev/null || die "未安装 docker"
docker info >/dev/null 2>&1 || die "docker 守护进程不可用（检查权限或先启动 dockerd）"
[ -e /dev/net/tun ] || echo "警告: 未找到 /dev/net/tun，容器可能无法联网"

if [ -f "$SRC/SHA256SUMS" ]; then
  echo "==> 校验备份完整性"
  ( cd "$SRC" && sha256sum -c --quiet SHA256SUMS ) || die "校验失败，备份可能损坏"
fi

echo "==> 解压配置与脚本"
tar -xzf "$SRC/xp-config.tar.gz" -C "$XP_DIR"

echo "==> 解压 XP 系统盘（8G 稀疏镜像，需要几分钟）"
if [ -d "$XP_DIR/storage" ] && [ -n "$(ls -A "$XP_DIR/storage" 2>/dev/null)" ]; then
  echo "    storage/ 非空，跳过（如需重装请先 mv 走旧目录）"
else
  tar --sparse -xzf "$SRC/xp-disk.tar.gz" -C "$XP_DIR"
fi

if [ -f "$SRC/xp-iso.tar.gz" ]; then
  echo "==> 解压安装光盘"
  tar -xzf "$SRC/xp-iso.tar.gz" -C "$XP_DIR"
fi

cd "$XP_DIR"
echo "==> 构建 guest 镜像"
XP_KVM="${XP_KVM:-N}" docker compose build

echo "==> 启动 XP"
XP_KVM="${XP_KVM:-N}" docker compose up -d

echo "==> 等待 VNC (5900) 就绪"
for i in $(seq 1 120); do
  if (echo > /dev/tcp/127.0.0.1/5900) 2>/dev/null; then
    echo "    VNC 已就绪: localhost:5900"
    break
  fi
  sleep 5
  [ "$i" = 120 ] && echo "    超时，查看日志: docker logs -f mygo-xp-smoke"
done

cat <<'EOF'

恢复完成。

  VNC 画面   localhost:5900      （任意 VNC 客户端，密码 admin）
  Web 控制台  http://localhost:8006

进 guest 后跑测试：
  开始菜单 -> 运行 -> Z:\runall.bat
  结果看 Z:\test-results\summary.txt（宿主上是 docker/xp/shared/test-results/）

停止： docker compose down
EOF
