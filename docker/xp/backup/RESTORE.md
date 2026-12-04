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

**最少只需 `xp-disk.tar.gz` 一个文件**（823 MB）。另外两个都可以不下：

| 文件 | 要不要下 | 原因 |
| --- | --- | --- |
| `xp-disk.tar.gz` | **必须** | 装好的 XP 系统盘，没它就得重装 Windows |
| `xp-config.tar.gz` | 可不下 | 内容就是仓库里的 `docker/xp/`，`git clone` 后就有了；不打算 clone 才下 |
| `xp-iso.tar.gz` | 可不下 | 只在重装 XP 时用；系统已经装好了 |

### 方式一：有 git（推荐）

```bash
git clone https://github.com/Mr-ShiHuaYu/mygo.git
cd mygo/docker/xp
mkdir -p dist
cp ~/Downloads/xp-disk.tar.gz dist/
./backup/restore.sh
```

### 方式二：只有备份包，不 clone 仓库

```bash
mkdir -p ~/mygo-xp && cd ~/mygo-xp
tar -xzf ~/Downloads/xp-config.tar.gz      # 得到 docker-compose.yml / oem / backup/ ...
mkdir -p dist
mv ~/Downloads/xp-disk.tar.gz dist/
./backup/restore.sh
```

脚本会：校验和 → 解压（`--sparse`）→ 缺镜像就拉（直连失败自动走腾讯云加速器）
→ `docker compose build` → 启动 → 等 5900 端口。

**必须在 Linux 或 WSL2 里解压**：Windows 资源管理器/WinRAR 解 tar 会丢掉稀疏
属性，8 GiB 表观的镜像会变成实打实 8 GiB。放进 NTFS 挂载点也一样。

访问：

- VNC：`localhost:5900`，密码 `admin`
- Web 控制台：`http://localhost:8006`

进桌面后跑全量测试：

```
开始 → 运行 → Z:\runall.bat
```

`shared/repo/`（约 1 GB 测试二进制）**不在备份里**，跑测试前要先重新投放：

```bash
GOROOT=/path/to/go-legacy-winxp ./docker/xp/testrunner/build-all-tests.sh /tmp/mygo-xp-tests
GOROOT=/path/to/go-legacy-winxp ./docker/xp/testrunner/stage-repo.sh /tmp/mygo-xp-tests
```

`GOROOT` 指向定制过的 Go 工具链（见 [`docs/windows-xp-386.md`](../../docs/windows-xp-386.md)）。
只想开个 XP 桌面看看，可以跳过这一步。

结果写在 `Z:\test-results\summary.txt`，宿主侧对应
`docker/xp/shared/test-results/summary.txt`。

## 当前这份备份

2026-12-04 生成，位于 `docker/xp/dist/`：

| 文件 | 大小 |
| --- | --- |
| `xp-disk.tar.gz` | 823 MB |
| `xp-iso.tar.gz` | 548 MB |
| `xp-config.tar.gz` | 9.6 MB |

校验和以同目录的 `SHA256SUMS` 为准（改脚本后这里不会再过期），
自检：`sha256sum -c --ignore-missing SHA256SUMS`。

这份备份验证过两件事：

1. **逐字节一致**：`xp-disk.tar.gz` 解压后 `data.img` 的 SHA-256 与源文件相同
   （`c02ef8e6164fac767ea83460b7d5d40b290d3f77d5c14838668a99bad331f785`），
   且稀疏属性保留——表观 8 GiB，磁盘实际占用 1.7 GiB。
2. **能真的开机**：用这份系统盘 `docker compose build && up -d` 冷启动，
   QEMU TCG 下约 3 分钟进桌面：

   ![恢复后的 XP 桌面](restored-desktop.jpg)

拉取 `dockurr/windows:6.04` 时若遇到 Docker Hub 的 TLS 超时，可先走镜像加速器：

```bash
docker pull mirror.ccs.tencentyun.com/dockurr/windows:6.04
docker tag  mirror.ccs.tencentyun.com/dockurr/windows:6.04 dockurr/windows:6.04
```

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
