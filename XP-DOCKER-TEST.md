# Windows XP 实机验证（Docker）

在真实 Windows XP SP3 (32-bit) guest 里运行 mygo 的 386 smoke 程序，验证
静态检查（PE 5.1、导入表）无法覆盖的部分：**中文文本引擎能否加载 XP 自带
字体并正确排版**、**native UI 窗口能否创建并用 GDI 显示**。

## 网络前提（本沙箱）

当前网络对 GitHub / archive.org / Docker Hub 直连不通，只有国内镜像可达。
因此本目录的配置做了两处适配：

- Docker 镜像：`docker.m.daocloud.io/dockurr/windows:6.04`（已打本地 tag
  `dockurr/windows:6.04`），compose 里强制 `platform: linux/amd64`。
- XP ISO：主源 `dl.bobpony.com`（可达），archive.org 作为备用。ISO 下载
  支持 `curl -C -` 断点续传，末尾用 size + sha256 双重校验。

无 `/dev/kvm`，走 TCG 模拟，首次安装 XP 约 30-90 分钟。

## 组成

| 文件 | 作用 |
|---|---|
| `cmd/xp-smoke/` | smoke 程序：用 `ui.NewTester` 验证中文布局，创建真实窗口显示中文后自动退出，把结果写到共享目录 |
| `docker/xp/oem/install.bat` | 首次安装 XP 后自动运行 smoke |
| `docker/xp/shared/run.bat` | 已装系统的缓存盘重启后复测 |
| `docker/xp/oem/mygo-smoke-386.exe` | 编译好的 386 smoke 程序（PE 5.1） |
| `test-xp-docker.sh` | 宿主编排：拉 ISO、起容器、等待结果、打印日志 |

## 结果协议

guest 把结果写到 `docker/xp/shared/`：

- `mygo-text.txt`：文本引擎结论（PASS/FAIL）——最关键，单列以便窗口阶段失败时仍可判断
- `mygo-smoke.out`：完整日志（goos/goarch、布局文本、各检查项）
- `mygo-smoke.exit`：退出码
- `mygo-result.txt`：最终 PASS/FAIL
- `mygo-guest.log`：install.bat 汇总

宿主脚本等待 `mygo-result.txt` 变成 `PASS` 或 `FAIL`。

## 用法

```bash
# 首次：脚本自动下载 ISO（~590MB，约 30 分钟）、起容器、装 XP、跑 smoke
XP_KVM=N ./test-xp-docker.sh

# 用已有 ISO 或指定其它源
XP_ISO_URL=https://... ./test-xp-docker.sh

# 装过一次后（缓存盘）复测，快很多
XP_STORAGE=/path/to/cache XP_KVM=N ./test-xp-docker.sh

# 保留容器看 noVNC 桌面（http://127.0.0.1:8006/）
XP_KEEP=1 XP_KVM=N ./test-xp-docker.sh
```

运行期间可通过 `http://127.0.0.1:8006/`（noVNC）观察 XP 桌面和窗口。

## 重新编译 smoke

```bash
GOROOT=/path/to/go-legacy-winxp \
GOOS=windows GOARCH=386 CGO_ENABLED=0 \
GOROOT=$GOROOT GOTOOLCHAIN=local $GOROOT/bin/go \
  build -o docker/xp/oem/mygo-smoke-386.exe ./cmd/xp-smoke
cp docker/xp/oem/mygo-smoke-386.exe docker/xp/shared/
python3 check-xp-pe.py docker/xp/oem/mygo-smoke-386.exe
```
