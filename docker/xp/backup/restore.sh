#!/usr/bin/env bash
# 从备份恢复 mygo 的 Windows XP / 386 测试环境，并启动。
#
# 用法：
#   ./restore.sh                # 用 docker/xp/dist 里的备份
#   ./restore.sh /path/to/backup
#
# 只需要 xp-disk.tar.gz；xp-config.tar.gz 和 xp-iso.tar.gz 都可选：
# 前者在 git 仓库里本来就有，后者只在重装系统时才用得上。
#
# 前置条件：docker + compose 插件；约 12 GB 空闲磁盘；能拉 dockurr/windows:6.04。
# 建议在 Linux 或 WSL2 里执行——Windows 原生工具解 tar 会丢掉稀疏属性，
# 8 GiB 的镜像会变成实打实的 8 GiB。
set -euo pipefail

HERE="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
XP_DIR="$(cd "$HERE/.." && pwd)"
SRC="${1:-${XP_BACKUP_DIR:-$XP_DIR/dist}}"

die() { echo "错误: $*" >&2; exit 1; }
say() { echo "==> $*"; }

[ -d "$SRC" ] || die "备份目录不存在: $SRC"
[ -f "$SRC/xp-disk.tar.gz" ] || die "缺少 $SRC/xp-disk.tar.gz（系统盘，必需）"

command -v docker >/dev/null || die "未安装 docker"
docker info >/dev/null 2>&1 || die "docker 守护进程不可用（检查权限或先启动 dockerd）"
[ -e /dev/net/tun ] || echo "警告: 未找到 /dev/net/tun，容器可能无法联网"

avail=$(df -Pk "$XP_DIR" | awk 'NR==2{print $4}')
if [ -n "$avail" ] && [ "$avail" -lt $((12 * 1024 * 1024)) ]; then
  die "磁盘不足：需要约 12 GB，当前可用 $((avail / 1024 / 1024)) GB"
fi

if [ -f "$SRC/SHA256SUMS" ]; then
  if command -v sha256sum >/dev/null 2>&1; then
    say "校验备份完整性"
    # --ignore-missing：没下的包（比如 iso）不算错。
    ( cd "$SRC" && sha256sum -c --ignore-missing SHA256SUMS ) || die "校验失败，备份可能损坏"
  else
    echo "    未找到 sha256sum，跳过校验（macOS 可 brew install coreutils）"
  fi
fi

if [ ! -f "$XP_DIR/docker-compose.yml" ]; then
  [ -f "$SRC/xp-config.tar.gz" ] || die "既没有 docker-compose.yml，也没有 xp-config.tar.gz"
  say "解压配置与脚本"
  tar -xzf "$SRC/xp-config.tar.gz" -C "$XP_DIR"
else
  say "已存在 docker-compose.yml，跳过配置解压"
fi

say "解压 XP 系统盘（8 GiB 稀疏镜像，约 10 秒）"
if [ -d "$XP_DIR/storage" ] && [ -n "$(ls -A "$XP_DIR/storage" 2>/dev/null)" ]; then
  echo "    storage/ 非空，跳过（要重装请先把旧目录 mv 走）"
else
  tar --sparse -xzf "$SRC/xp-disk.tar.gz" -C "$XP_DIR"
fi

if [ -f "$SRC/xp-iso.tar.gz" ]; then
  say "解压安装光盘"
  tar -xzf "$SRC/xp-iso.tar.gz" -C "$XP_DIR"
fi

if ! docker image inspect dockurr/windows:6.04 >/dev/null 2>&1; then
  say "拉取基础镜像（约 490 MB）"
  if ! docker pull dockurr/windows:6.04; then
    echo "    直连失败，改用镜像加速器"
    docker pull mirror.ccs.tencentyun.com/dockurr/windows:6.04 ||
      die "拉取失败。请自备 dockurr/windows:6.04 并 docker tag 成该名字"
    docker tag mirror.ccs.tencentyun.com/dockurr/windows:6.04 dockurr/windows:6.04
  fi
fi

cd "$XP_DIR"
say "构建 guest 镜像"
XP_KVM="${XP_KVM:-N}" docker compose build

say "启动 XP"
XP_KVM="${XP_KVM:-N}" docker compose up -d

say "等待 VNC (5900) 就绪"
for i in $(seq 1 120); do
  if (echo > /dev/tcp/127.0.0.1/5900) 2>/dev/null; then
    echo "    已就绪: localhost:5900"
    break
  fi
  sleep 5
  [ "$i" = 120 ] && echo "    超时，查看日志: docker logs -f mygo-xp-smoke"
done

cat <<'EOF'

恢复完成。

  VNC 画面    localhost:5900      （任意 VNC 客户端，密码 admin）
  Web 控制台  http://localhost:8006

进 guest 后跑测试：
  开始 → 运行 → Z:\runall.bat
  结果看 Z:\test-results\summary.txt（宿主上是 docker/xp/shared/test-results/）
  注意：shared/repo 不在备份里，跑之前先按 testrunner/README 重新投放测试二进制。

停止： docker compose down
EOF
