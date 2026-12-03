# Windows XP / 386 测试环境：备份与恢复

这套环境用来在真实 Windows XP SP3（32 位）里跑 mygo 的全部测试，验证
[`docs/windows-xp-386.md`](../../docs/windows-xp-386.md) 里的移植改动。
它跑在 QEMU 全模拟（TCG，无 KVM）上，因此**不需要宿主支持虚拟化**，笔记本、
CI 容器都能跑，代价是启动慢（约 3–8 分钟到桌面）。

## 里面有什么

| 组件 | 位置 | 说明 |
| --- | --- | --- |
| XP 系统盘 | `storage/data.img` | 8 GiB 稀疏镜像，已装好 XP SP3 + 中文语言支持 + 测试工具 |
| 安装标记 | `storage/windows.*` | dockurr 用它们判断"装过了，直接启动"，**不能丢** |
| 安装光盘 | `iso/xp-sp3.iso` | 仅在需要重装时用到 |
| 启动注入 | `oem/install.bat` | 开机自动挂 Samba 共享、跑 smoke、写结果 |
| 测试执行器 | `testrunner/` | 遍历 `Z:\repo` 下所有 `*.test.exe` 并汇总 |
| 共享目录 | `shared/` | 宿主 ↔ guest 的 SMB 交换区（`Z:`） |
| 编排 | `docker-compose.yml` + `Dockerfile.guest` | 基于 `dockurr/windows:6.04`，把启动超时从 30s 放宽到 1800s |

`shared/repo/` 里那 ~1 GB 的测试二进制**不进备份**，它由源码交叉编译得到，
恢复后用 [`testrunner/stage-repo.sh`](../testrunner/stage-repo.sh) 重新投放。

## 备份

```bash
cd docker/xp
./backup/export.sh              # 全量（含 ISO）
./backup/export.sh --no-iso     # 系统盘已装好时足够
```

产出在 `docker/xp/dist/`：

```
xp-disk.tar.gz     XP 系统盘（核心，丢了就得重装系统）
xp-config.tar.gz   compose / Dockerfile / oem / 批处理 / 本文档
xp-iso.tar.gz      安装光盘（可选）
SHA256SUMS         校验和
```

`xp-disk.tar.gz` 用 `tar --sparse` + `pigz` 生成：镜像表观 8 GiB，实际占用
约 1.9 GiB，压缩后通常在 300–600 MB。**不要**用不带 `--sparse` 的 tar，
否则会写出 8 GiB 的零填充。

## 恢复

在新机器上：

```bash
git clone https://github.com/Mr-ShiHuaYu/mygo.git
cd mygo/docker/xp
# 把备份的三个 tar.gz + SHA256SUMS 放进 dist/
./backup/restore.sh
```

脚本会校验和校验 → 解压 → `docker compose build` → 启动 → 等 5900 端口。

访问：

- VNC：`localhost:5900`，密码 `admin`
- Web 控制台：`http://localhost:8006`

进桌面后跑全量测试：

```
开始 → 运行 → Z:\runall.bat
```

结果写在 `Z:\test-results\summary.txt`，宿主侧对应
`docker/xp/shared/test-results/summary.txt`。

## 长期保存

备份包是本仓库之外的大文件（数百 MB），不适合进 git。建议：

1. 三个 `*.tar.gz` + `SHA256SUMS` 放在移动硬盘或对象存储/网盘；
2. `docker/xp/backup/` 下的脚本随仓库走，**恢复逻辑永远和代码同版本**；
3. 定期用 `sha256sum -c SHA256SUMS` 验一次，防静默损坏。

只要 `xp-config.tar.gz` 和源码在，即使 `data.img` 丢了也能重建环境，只是要
重走一遍 XP 安装（约 30–60 分钟，取决于机器）。

## 排错

**卡在 "Booting from Hard Disk"，或反复进安装程序**
`storage/windows.flag` 缺失/内容不对。它标记"系统已安装"，从备份恢复时
务必整目录还原，不要只拷 `data.img`。

**启动超时被杀**
`Dockerfile.guest` 把 dockurr 的 30s 启动检测放宽到 1800s。TCG 下首次启动
很慢，若仍超时，调大 `docker-compose.yml` 里的 `QEMU_TIMEOUT`。

**guest 里看不到 `Z:` 盘**
Samba 共享依赖容器网络。确认 `/dev/net/tun` 存在、容器带 `NET_ADMIN`，
然后在 guest 里 `net use Z: \\host.lan\Data`。

**测试二进制缺失**
`shared/repo/` 不在备份里。回到宿主执行 `testrunner/stage-repo.sh`
重新交叉编译并投放。

**磁盘占用暴涨**
`data.img` 是稀疏文件，`docker cp`/`rsync`/普通 `tar` 都可能把它撑成 8 GiB。
拷贝一律加 `--sparse`（rsync 用 `-S`）。
