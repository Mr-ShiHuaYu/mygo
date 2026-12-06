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

XP 实机测试（2026-12-06 整轮 120 包，VMware 虚拟机）：

| 包 | 结果 | 说明 |
| --- | --- | --- |
| `internal/text` | 1 FAIL | `TestTruncateMiddleSpans`：分块中途截断差 1 个字符 |
| `internal/windows` | **PASS** | `RegDeleteTreeW`（Vista 才有）、`Seek` 的 386 传参、结构体布局 |
| `internal/tsgen` | **PASS** | 16 个用例全过，交叉编译路径问题已修 |
| `ui/markdown` | 1 FAIL | `TestLinkColorDraws`：1 像素落在相邻像素 |
| `ui/richtext` | 4 FAIL | 分块与整段还差一点：`quote_list` 差 1px，`code_block` 差一个词；另有右对齐光标 |
| `ui/editor` | 1 FAIL | `TestKeptShapesAreAsShapedAnew` |
| `ui` | 4 FAIL | 右对齐光标、拖拽标签 RTL、色彩对比、粗体宽度（平台字体边界） |
| `cmd/mygo` | 4 FAIL | 216 PASS / 48 SKIP，剩下的是产物内容与进程行为差异 |

整轮 114 PASS / 7 FAIL，零 OOM。曾整包 OOM 的七个包在「引擎只解码一次
系统字体」之后全部跑完；bidi 四组、`internal/tsgen` 的 16 个、`cmd/mygo`
的 14 个失败也都在这一轮解决或归入平台边界。

这一轮修掉的事，记在下面的「引擎只解码一次系统字体」「双向文本」
「交叉编译把宿主机的路径写进了二进制」「cmd/mygo：XP 上做不了的事」
「试过但撤回：借粗体」里。

### 行内对象按 span 的宽度占位

`ui/richtext` 给每个块尾追加一个 `ObjectReplacement`（宽度 `look.width+1`）。
XP 引擎把整段交给 HarfBuzz，连占位符一起整形，量到的是字体里 U+FFFC 的
`.notdef` 宽度，于是块的行宽多出整整一个 `ObjectWidth`，附件/公式的插入点
也偏了（`caret after the object at 21.78, box {W:40}`）。

`shape` 现在按 span 切开：对象位置发一个 `Advance=ObjectWidth` 的 `Object`
字形，两边文本单独整形。richtext 的失败从 13 降到 10。

### 步进取整像素

HarfBuzz 的步进是 1/64 像素。这很准，但准的是「这一段单独整形」的结果：
它只在 run 内做 kern，一个块的第一个字丢了与前一个字的字偶，步进差 8/64。
整段布局没有这个损失，于是同一个断点前一边刚好放得下、另一边差 0.001 像素
放不下——断行差一个词，行宽差一整块。

GDI 本来就按整像素给步进（`GetTextExtentPoint32` 返回整数），这里也对齐：

```go
return float32(math.Round(float64(g.Advance)/64)) + letterSpacing
```

| 包 | 改前 | 改后 |
| --- | --- | --- |
| `ui/richtext` | 10 FAIL | 3 FAIL |
| `ui/editor` | 3 FAIL | 1 FAIL |
| `ui` | 12 FAIL | 7–11 FAIL（跑得快的轮次里 7 个） |

### 字体放手

`EndFrame` 在引擎的 Font 数超过 512 时让它们全部走，`TestContentTransitionAcrossFontFlush`
等的就是这个。XP 引擎没实现 `fontForgetter`，那一帧永远不来，用例跑到 1000 帧
自尽。补上 `fontCount`/`forgetFonts`/`releaseFonts`：按 (face, size) 计数，
释放时清空缓存，系统字体文件本身留着。

### 双向文本：引擎自己分段

`ui` 包四个 bidi 用例失败，报「glyph of 'ש' has RTL false」。看 `shape()` 才明白：
它把调用方给的一个 `rtl` 标志原样写进每个字形，从不逐字判定方向。XP 没有
DirectWrite，这活儿原本是它干的，移植时没补上。

`golang.org/x/text/unicode/bidi` 其实早就在依赖里，`ui/richtext/chunk.go`
用它判方向。于是 `bidiRuns` 按 Unicode 双向算法把段落切段：

- 先 `hasRTLRunes` 筛一遍，没有 RTL 字符直接返回 nil，常见情形零开销。
- `bidi.Paragraph.Order()` 给出每段的 rune 区间与方向。注意 `Run.Pos()` 的
  end 是**最后一个 rune 的下标**，要 +1 才是半开区间；这里踩过一次。
- `shape` 在 style 分片内再按方向 run 切分，每段用自己的方向交给 HarfBuzz。

HarfBuzz 对 RTL 输入本就返回视觉顺序（cluster 降序），与 `shapedRun.glyphs`
的契约一致，不用手动反转。

四个用例转绿，`ui` 从 9 个失败降到 4 个。

### 交叉编译把宿主机的路径写进了二进制

`internal/tsgen` 的生成器靠 `runtime.FuncForPC` 找服务方法的源码，读注释和
参数名。在 XP 上生成结果全是 `arg0`、`arg1`，注释也空。

探针一跑就清楚了：`FuncForPC` 返回 `E:/go/hua-mygo/mygo/...` —— 编译机的路径，
guest 里没有 E: 盘。`learnPC` 只检查 `filepath.IsAbs`，宿主机路径当然也是绝对
路径，于是被当成有效目录记下，`resolvePackages` 也就不再问 `go list`。

三处一起改：

1. `dirReadable` 要求目录里**真的有 .go 文件**才采纳，宿主机路径自然落选。
2. 被编译器合并的方法报 `<autogenerated>`，其 `Dir` 是 `.`，而测试的工作目录
   恰好有 `.go` 文件——必须排除非绝对路径，否则 `.` 会被当成包目录（这一版
   改完还错了一轮，就是它）。
3. 服务类型多是 `*T`，`PkgPath()` 返回空。新增 `pkgOfPC` 从运行时函数名取包
   路径，回退时按这个包找方法（`funcDeclIn`），避免跨包撞名。

guest 里 `go` 在 PATH 上、模块缓存完整，所以 `go list` 兜底能走通。

### cmd/mygo：XP 上做不了的事

这个包测 CLI 造安装包，XP 三样都缺：`CreateSymbolicLinkW`（Vista+）、
NSIS、够长的 `MAX_PATH`。加三个跳过：`skipWithoutSymlinks`、
`skipWithoutMakensis`、`TestReadDir` 专属的跳过（它专测超长路径）。

另有 8 处用 `os.Args[0]` 启动自己，Go 1.19 起拒绝执行相对路径（`ErrDot`），
改成 `os.Executable()`。

14 个失败降到 4 个。

### 试过但撤回：借粗体

`TestTextRanges` 说「粗体 105 宽，常规也是 105」——`simsun.ttc` 只有一个常规
字面，XP 上没有宋体粗体。试了两版：

1. `pickFamily` 在族内无粗体时跨族借 Arial 粗体。
2. 加载时把 Arial 粗体塞进无粗体的族。

两版都让 `TestTextRanges` 通过，但**打乱了 9 个其它用例**：Morph 动画要求同一
文字跨帧宽度一致，借来的字形宽一截；像素级断言也跟着偏。XR 的字体集就是没有
宋体粗体，硬借会污染排版一致性，于是撤回，记进文档作为平台边界。

### 引擎只解码一次系统字体

`ui`、`ui/richtext`、`ui/editor`、`ui/markdown`、`plugins/loading`、
`plugins/render`、`website/docs-demo` 七个包整包 `fatal error: out of
memory`，但每个用例单独跑都过。判别办法是分组：`TestAccess*` 29 个一起跑
通过，另一批 24 个一起跑也通过，**两组合起来 OOM**——所以不是某个用例的
缺陷，是跨用例累积。再用 `GOGC=20` 跑同一组，53 个全过，说明堆增长压过了
386 的 2 GB 地址空间，而不是真泄漏（`CloseEngine` 一调，堆就回落到基线）。

根因：`newEngine` 每次都给 `text.System New` 造的引擎重读、重解码一遍系统
字体。实测（`cmd/memprobe`）：

| 项 | 改前 | 改后 |
| --- | --- | --- |
| 8 个 System 合计堆 | 955.6 MB | 153.4 MB |
| 每多一个 System | ~120 MB | ~2.1 MB |

字体文件本身 21.6 MB（`simsun.ttc` 10.5 + `simhei.ttf` 10.0），go-text 解码
成内存表后约 120 MB。测试套件会造上百个 System，2 GB 放不下。

修法分两层：

1. **解码结果按进程共享**。`*font.Font` 的方法全部只读，go-text 的注释写明
   "safe for concurrent use"；而 `*font.Face` 缓存 extents、rune→glyph 映射
   和 ppem，**不能**共享。所以 `gdi_windows.go` 用 `sync.Once` 把每个字体
   文件解码成共享的 `*font.Font`，每个引擎只 `font.NewFace` 出自己的薄封装。
   120 MB 从此只有一份。
2. **空闲池按地址空间折价**。`ui/tester_text.go` 的空闲池原来能攒到 256 个
   System（`testerTextsRoom`），按 120 MB 算远超 2 GB。加
   `testerTextsBudget`（512 MB）/ `testerTextsCost`（128 MB），与按
   GOMAXPROCS 的上限取小。

效果：`ui` 从「第 36 个用例 OOM」变成整包 5318 个用例跑完、90.2 s、0 OOM、
9 个失败（全是本文记的 bidi 与光标坐标）。七个包一起从 OOM 变成跑完。
整轮 13 分钟降到 8 分钟——引擎创建不再重解码字体，每个用例都快了一截
（`TestAccess*` 单项从 0.20 s 降到 0.00 s）。

## 在自己机器上跑

两个脚本，一个管整轮，一个管单个包。前提都是定制 Go 1.27.4
（见 [windows-xp-386.md](windows-xp-386.md)）。

```bash
export GOROOT=/path/to/go-legacy-winxp
cd docker/xp
./backup/restore.sh                      # 没有现成 XP 时先恢复系统盘，约 3 分钟到桌面
GOROOT=$GOROOT ./testrunner/run-all.sh   # 构建 120 个 test.exe 并布置到共享目录
```

`run-all.sh` 做完宿主机这一侧的三件事（构建测试二进制、构建执行器、把源码树
和二进制摊进 `shared/repo`），然后在 XP 里双击 `Z:\runall.bat`（或 Win+R 输入
路径）。结果写在 `docker/xp/shared/test-results/`：`summary.txt` 一行一个包并
附上该包第一条失败原因，`<包名>.log` 是完整输出。加 `--wait` 会一直等到
summary 出现再打印失败清单。整轮在 TCG 下约 2 小时，120 个二进制构建本身约
2 分半、987 MB。

改一个包时用单包通道，不必等整轮：

```bash
./xp-run.sh ui/richtext                  # 跑完整个包
./xp-run.sh ui TestInlineFade            # 只跑一个用例
```

它把二进制送进 XP 跑一遍，等 `shared/test-results/<包>.log` 写出来再打印失败
行，靠 `vnc.py` 打字驱动 guest。三个细节写在脚本里，都是踩过的：

- 共享目录先用 `pushd` 映射成一个盘符，后面全部用那个盘符。cmd 不能 `cd`
  到 UNC 路径，而且**重定向到 UNC 会静默失败**——上一版因此整个包跑完却没写
  日志，白等十分钟。
- 命令走 `cmd /c`：Run 的 ShellExecute 对网络路径上的脚本弹安全警告，而那个
  警告框不吃回车。
- 批处理必须是 CRLF，cmd 逐行读。

`ui/editor`、`ui`、`internal/raster` 几个包单跑要 5 分钟以上，执行器给它们的
超时是 30 分钟；只想验证某一个二进制时，也可以直接在 XP 里跑
`Z:\repo\ui\editor\ui_editor.test.exe`。

## 还剩什么

四类，按根因排。

### 1. 分块布局与整段布局的最后一处差异

`ui/richtext` 的 `TestChunkedParagraphMatchesWholeLayout` 和 `ui/editor` 的
`TestKeptShapesAreAsShapedAnew`。步进取整后已经从「差一整行」缩到
`quote_list` 差 1px、`code_block` 差一个词。剩下的仍是块边界：分块整形时
块首那个字拿不到与前一字的 kern，HarfBuzz 只在 run 内做字偶。要么让引擎
在块首多带一个字符的上下文整形再丢掉，要么在布局层对块首字形补一次补偿。

### 2. 光标与滚动

`TestRichTextCaretShowsAtTheRight`（右对齐行的光标位置）、
`TestTallEditorNewLook`（长文档的滚动虚拟化）。与前一类无关，是坐标换算。

### 3. `ui` 包余下的用例

- bidi 三组：XP 这套 Uniscribe/HarfBuzz 组合没有双向文本能力，属于平台边界，
  要在 `docs` 里写明并在 386 上按能力跳过，而不是硬修。
- `TestInlineFade`：过渡帧数 78，期望 100–140，TCG 下帧率不稳，需要改成
  按时间而非按帧断言，或放宽下界。
- `TestLayoutCacheMatches`：`99.99999` 对 `100.00001`，纯浮点噪声；与按钮
  固有宽度（`TestButtonLabelsAtIntrinsicWidth`）可能同源——两者都踩在取整后的
  边界上，值得一起看。
- 选择框分片、拖选到边（`TestDragSelectScrollsAtEdge`）。

### 4. 最终验收

同一批二进制在 XP 实机上整轮跑完，120 个包全绿，截一张桌面图入库，
`docs/windows-xp-386-log.md` 的表格改成全 PASS。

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

### 右到左的行范围与光标位置

上一轮补上双向文本后，`שלום` 能排了，但光标全挤在一处。官方用例只报
「caret blinks at column 177, not at the right (20 to 220)」，看不出为什么。

探针把行结构打出来就清楚了：

```
line 3..4 RTL=true X=136.0 W=64.0 glyphs=4
  clusters=[3 2 1 0]
CaretAt index=0: x=152.00      ← 该在 200（右边缘）
```

四字的段落报成 `3..4`：整行只剩最后一个 rune，光标自然只有一处。

根因是把一行的 run 读成「第一个字形到最后一个字形」。左到右的 run 里
cluster 递增，右到左的递减，两端字形握的是相反的两端。`runRange` 改取
cluster 的最小与最大，两种方向都对；行本身取各 run 的并集，不再假定
视觉顺序与 rune 顺序一致。

配套两处，都是同一个假设的余波：

1. `paragraph` 把段落末尾收给最后一行，但右到左的行按视觉顺序给，最后
   一行是最先那行，补起来会把整段都算给它。这一段只对左到右做。
2. `breakLines` 带缩进时分段整形，靠「上一行结束处」推进。右到左要用
   该行的起点，否则切一次就到段落末尾，只剩一行 —— 缩进的右到左段落
   （`TestIndent`）由此崩掉，是修第一处时暴露的。

实测：`ui/richtext` 187 过 3 挂（光标两个已过），`ui` 1791 过 4 挂
（`TestRightAlignedCaretShows` 已过，换上的是浮点噪声的
`TestLayoutCacheMatches`），`internal/text` 103 过 2 挂，均为原有。
