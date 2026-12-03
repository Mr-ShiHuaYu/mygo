#!/usr/bin/env bash
# 把当前 docker/xp 环境打包成可长期保存的备份。
#
# 产出（默认写到 docker/xp/dist/）：
#   xp-disk.tar.gz    XP 系统盘（storage/），已装好系统 + dockurr 标记文件
#   xp-config.tar.gz  compose / Dockerfile / oem / 批处理 / 文档
#   xp-iso.tar.gz     XP SP3 安装光盘（可选，可用 --no-iso 跳过）
#   SHA256SUMS        校验和
#
# 用法：
#   ./export.sh                 # 全量
#   ./export.sh --no-iso        # 不带 ISO（盘已装好系统时不需要）
#   ./export.sh --out /path     # 指定输出目录
set -euo pipefail

HERE="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
XP_DIR="$(cd "$HERE/.." && pwd)"
OUT="$XP_DIR/dist"
WITH_ISO=1

while [ $# -gt 0 ]; do
  case "$1" in
    --no-iso) WITH_ISO=0; shift ;;
    --out)    OUT="$2"; shift 2 ;;
    -h|--help) sed -n '2,16p' "$0"; exit 0 ;;
    *) echo "未知参数: $1" >&2; exit 2 ;;
  esac
done

mkdir -p "$OUT"
cd "$XP_DIR"

echo "==> 打包 XP 系统盘（稀疏文件，耗时较长）"
# --sparse 让 tar 只记录实际占用块，否则 8G 全量零填充会写出 8G。
tar --sparse --numeric-owner -cf - storage | pigz -9 -p "$(nproc)" > "$OUT/xp-disk.tar.gz"
echo "    $(du -h "$OUT/xp-disk.tar.gz" | cut -f1)"

echo "==> 打包配置与脚本"
tar --numeric-owner -czf "$OUT/xp-config.tar.gz" \
  docker-compose.yml Dockerfile.guest \
  oem testrunner probe backup \
  shared/runall.bat shared/run.bat shared/stop.bat shared/probe.bat shared/t.bat \
  2>/dev/null || true
echo "    $(du -h "$OUT/xp-config.tar.gz" | cut -f1)"

if [ "$WITH_ISO" = 1 ] && [ -f iso/xp-sp3.iso ]; then
  echo "==> 打包安装光盘"
  tar --numeric-owner -cf - iso | pigz -6 -p "$(nproc)" > "$OUT/xp-iso.tar.gz"
  echo "    $(du -h "$OUT/xp-iso.tar.gz" | cut -f1)"
fi

echo "==> 生成校验和"
( cd "$OUT" && sha256sum ./*.tar.gz > SHA256SUMS && cat SHA256SUMS )

echo
echo "完成，备份位于: $OUT"
