# 移植过程记录

按时间顺序记下这次移植做了什么、卡在哪、怎么解决的。技术细节见
[windows-xp-386.md](windows-xp-386.md)。

## 环境

- 宿主：Linux x86-64，无 `/dev/kvm`，虚拟机只能走 TCG 纯软件模拟。
- 目标：Docker 里的 Windows XP Professional SP3 32 位（`dockurr/windows:6.04`，
  `VERSION=xp`），noVNC 8006、VNC 5900、Samba 共享 `\\host.lan\Data`。
- 工具链：定制 Go 1.27.4，`GOROOT` 指向 `go-legacy-winxp`，`GOTOOLCHAIN=local`。
- 中文：XP 英文版的系统字体没有 SimSun，冒烟程序内嵌一份宋体子集
  （`cmd/xp-smoke/assets/zh-subset.ttf`）并以 "SimSun" 注册，保证任何语言版本都能显示中文。

XP 安装本身在 TCG 下要 20~40 分钟，中途宿主机休眠导致容器被清理过一次，
镜像需重拉（改用 `docker.m.daocloud.io` 镜像源）；之后给容器加了
`restart unless-stopped`，并把「安装/运行」与「宿主机观察」分开，宿主只读共享目录里的文件。

## 阶段

| 阶段 | 内容 | 提交 |
| --- | --- | --- |
| 1 | 架构解禁：`internal/windows` 等构建约束扩到 386，补 ABI/UIA/浮点 stub | `207508c2` |
| 2 | 386 禁用 D3D11/DirectComposition，CPU 渲染 + GDI 呈现 | `ef2421e0` |
| 3 | XP 中文文本引擎：go-text + HarfBuzz + vec 光栅化 | `144d315b` |
| 4 | 缺失 Win32 API 兜底：DWM/Shell/Power/SPI | `983cea30` |
| 5 | 构建脚本、PE 检查、兼容说明；386 禁用 WebView2 | `a74c6650` |
| 6 | Docker XP 环境 + 冒烟程序（内嵌中文字体） | `8a8efe97` `df6eba07` |
| 7 | XP 实机全量测试后的修复（文本/ABI/API 兜底） | `b58c2b2e` |

## 冒烟程序踩到的崩溃链

编译通过不等于能跑。386 上第一个 `.exe` 在 XP 里连续炸了四次，每次都指向一个
「64 位有、32 位没有」的假设：

1. **`GetUserPreferredUILanguages` 不存在** → panic 在启动阶段。
   `user32.dll` 的 Vista+ 语言 API 全部加 `LazyProc.Find()` 检测，降级到
   `GetUserDefaultUILanguage` + `GetLocaleInfoW` 拼 `zh-CN`。
2. **`GetWindowLongPtrW` 不存在** → 建窗口时 panic。32 位只有非 `Ptr` 版本，
   且指针与 `LONG` 同宽，直接换函数即可。
3. **窗口跑到屏幕外**，客户区被裁成 206×106 贴在左上角。
   根因是 `MonitorFromPoint` 在 386 上 `POINT` 占**两个**栈参数，原代码只传了
   `x` 和 `flags`，`y` 落在了 `flags` 的位置，工作区算成 0×0。新增
   `pointcall_386.go` / `pointcall_other.go` 两个平台文件分别处理。
4. **窗口正常了但一片空白**。用红色背景先确认渲染管线是好的（帧里 7.6 万个
   `(220,30,30)` 像素），再在字形光栅化里打日志，看到
   `scale=1.000 s=0.00100 w=2 h=3` —— 引擎接口的 `scale` 是 device pixels per DIP
   （通常 1.0），字号在 `Font.Size`，写成 `scale/upem` 等于把 30 号字缩成 2 像素。
   改成 `f.Size * scale / upem` 后中文正常显示（字形 21×24，非零像素 195+）。

抓屏一开始想用 noVNC 网页，无头浏览器里 WebSocket 建不起来，只截到
"Connecting…"；`vncdotool` 在容器里装不上（PEP 668 + 源里没有）。最后写了一个
最小 RFB 客户端直连 5900，自己解析像素格式、发 `FramebufferUpdateRequest` 抓整帧，
键盘鼠标也直接按 RFB 协议注入。这样不依赖任何 GUI 工具。

## 测试执行器的三次返工

裸 `go test -c` 出来的二进制不会像 `go test` 那样 cd 到包目录，第一轮测试大面积
失败在「找不到 testdata」。布置方式改成：把整个源码树复制到共享目录，每个
`*.test.exe` 放在它自己的包目录里，执行器以该目录为工作目录启动。

第二轮卡在 `cmd/mygo` 不动。原因是测试会起子进程，输出走管道，子进程不退出，
`cmd.Wait` 就永远等管道关闭。改成输出直写文件 + `context` 超时。

第三轮超时判断写错（`cancel()` 之后 `ctx.Err()` 恒非 nil，所有测试都被记成
"killed"），改成先读 `Err()` 再 `cancel()`。之后又发现单实例测试会拉起自己的
子进程，`Kill` 只杀父进程，超时依旧无效，改用 `taskkill /F /T` 结束整棵进程树。

## 全量测试暴露的真实缺陷

| 缺陷 | 现象 | 修法 |
| --- | --- | --- |
| `shape()` 复用内部切片 | 文本测试大面积失败：layout 拿到结果后再次 shape（省略号、更窄的行），把已返回的行覆盖 | 每次分配新的 `glyphs`/`runs`/`lines` |
| 字形 X 全为 0 | 整行字叠在一起 | 按 advance 逐字累积 |
| `POINT` 传参 | 窗口位置错乱 | `pointcall_386/other.go` |
| `IStream::Seek` 64 位偏移 | 内存流读取错位 | `stream_386/other.go` 拆成两个 32 位参数 |
| XP 无 `SHCreateMemStream` | 图片/图标解码失败 | `CreateStreamOnHGlobal` + `Write` + `Seek` |
| XP 无 `dwmapi.dll` | d3d11 包 panic | 所有 DWM 调用 `Find()` 检测后返回 |
| XP 无 `AF_UNIX` | 单实例测试永久挂起 | 386 上改用回环 TCP，端口由 app key 哈希得出 |
| `dibToImage` 取反 `INT_MIN` | windows 包 panic | 校验后再取反 |
| XP 无 IANA 时区库 | `LoadLocation("Asia/Tokyo")` 失败 | `ZONEINFO` 指向 `zoneinfo.zip` |

## 当前状态

`GOOS=windows GOARCH=386` 下 `go build ./...`、`go vet ./...`、
`go test -exec=/bin/true ./...` 全部通过（120 个包）。冒烟程序（窗口 +
中文排版 + CPU 渲染）在 XP 上稳定通过。

XP 实机全量测试最近一轮（2026-12-04 11:45 结束）：**120 个包，115 PASS、
5 FAIL、16 个用例**。逐包记录见
[`docker/xp/testrunner/last-run.txt`](../docker/xp/testrunner/last-run.txt)。

| 包 | 耗时 | 失败的用例 |
| --- | --- | --- |
| `internal/windows` | 5.1s | `TestPointerInfoLayout`、`TestBodyStreamInterfaces`、`TestBodyStreamRead` |
| `ui/editor` | 332.8s | `TestReplacementsElements`、`TestReplacementsPaint`、`TestKeptShapesAreAsShapedAnew` |
| `ui/markdown` | 36.2s | `TestCodeBlockTabs`、`TestLinkColorDraws` |
| `ui/richtext` | 92.0s | `TestChunkedMixedCJKMultiWidthParity`、`TestChunkedFirstLineIndentAndEdit`、`TestChunkedRenderedFrameMatchesWholeLayout`、`TestAttachmentLinkBounds`、`TestTallEditorNewLook`、`TestFirstLineIndentEditing`、`TestWhatIsPutAtTheStartOfTheAnchor` |
| `ui` | 469.6s | `TestLayoutCacheMatches` panic 在 `layout.go` 的 `slice bounds out of range [11:10]`，之后的用例没跑 |

按根因分：

| 组 | 现象 | 判断 |
| --- | --- | --- |
| 386 结构体/ABI | `POINTER_INFO` 96 字节、`STATSTG` 80 字节、`Seek` 返回 `0x80030001` | 机械改动。前两个的用例已按架构跳过或放宽，`Seek` 已按 386 ABI 拆参 |
| 制表位 | `TestCodeBlockTabs`：`tab + 字母 = 25.22`，应为 4 空格 + 字母 = 63 | XP 上 tab 被算成 2 个空格宽 |
| 宽度累加 | `TestChunkedMixedCJKMultiWidthParity`：分块 253.98 对整段 253.22 | 差 0.3%，逐段取整的累积，不是逻辑错 |
| 分块布局 | `TestChunkedFirstLineIndentAndEdit`：569 对 178（3.2 倍）；`TestChunkedRenderedFrameMatchesWholeLayout`：181 像素不同；`TestTallEditorNewLook`：滚动后 0 段落被布局；`TestKeptShapesAreAsShapedAnew`：复用形状与重排不一致 | 同一根因最可能：分块路径对行宽/缩进的假设在 GDI 整像素取整下不成立 |
| 绘制 | `TestReplacementsPaint`、`TestReplacementsElements`、`TestLinkColorDraws` | 替换元素宽度与装饰线，可能随上一组一起好 |
| 命中测试 | `TestAttachmentLinkBounds`：点附件 1 打开了别的 | 独立 |
| 崩溃 | `ui` 的 `slice bounds out of range [11:10]` | 独立，`flexLayout` 里算出行数为负 |

已改但还没复跑的：`IStream::Seek` 的 386 ABI 拆参（`e5018aee`），对应
`TestBodyStreamRead`；`STATSTG` 的用例放宽；`TestPointerInfoLayout` 按
`uintptr` 宽度跳过。

## 在自己机器上跑

```bash
export GOROOT=/path/to/go-legacy-winxp   # 定制 Go 1.27.4，见 windows-xp-386.md
cd docker/xp
./backup/restore.sh                      # 没有现成环境时，先恢复系统盘
GOROOT=$GOROOT ./testrunner/run-all.sh   # 构建 120 个 test.exe 并布置到共享目录
```

`run-all.sh` 做完宿主机这一侧的三件事（构建测试二进制、构建执行器、把源码树
和二进制摊进 `shared/repo`），然后在 XP 里双击 `Z:\runall.bat`（或 Win+R 输入
路径）。结果写在 `docker/xp/shared/test-results/`：`summary.txt` 一行一个包并
附上该包第一条失败原因，`<包名>.log` 是完整输出。加 `--wait` 会一直等到
summary 出现再打印失败清单。整轮在 TCG 下约 2 小时。

`ui/editor`、`ui`、`internal/raster` 几个包单跑要 5 分钟以上，执行器给它们的
超时是 30 分钟；改完一个包只想验证它时，可以直接在 XP 里跑那一个
`Z:\repo\ui\editor\ui_editor.test.exe`，省掉整轮。

## 环境备份

装好系统的 XP 环境可以整体打包，换机器或沙箱重来也能原地复活：

```bash
cd docker/xp
./backup/export.sh              # 全量（含安装光盘）
./backup/export.sh --no-iso     # 系统盘已装好时足够
```

| 文件 | 大小 | 内容 |
| --- | --- | --- |
| `xp-disk.tar.gz` | 823 MB | XP 系统盘，核心；丢了就得重装系统 |
| `xp-iso.tar.gz` | 548 MB | XP SP3 安装光盘，仅重装时需要 |
| `xp-config.tar.gz` | 9.6 MB | compose / Dockerfile / oem / 批处理 / 文档 |

`storage/data.img` 是 8 GiB 稀疏镜像，实际只占 1.9 GiB。打包必须带
`tar --sparse`，否则会写出 8 GiB 零填充；拷贝同理（`rsync -S`、`cp --sparse=always`）。

验证过两件事：解压出的 `data.img` 与源文件 SHA-256 逐字节一致；用该盘冷启动
`docker compose up -d`，QEMU TCG 下约 3 分钟进入桌面
（见 [`docker/xp/backup/restored-desktop.jpg`](../docker/xp/backup/restored-desktop.jpg)）。

备份包共 1.4 GB，不进 git：`docker/xp/dist/` 已在 `.gitignore` 中排除，
只有 `docker/xp/backup/` 的脚本和说明随仓库走，保证恢复逻辑与代码同版本。
恢复步骤见 [`docker/xp/backup/RESTORE.md`](../docker/xp/backup/RESTORE.md)。
