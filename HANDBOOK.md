# MyGo 命令手册

`cmd/mygo` 的速查：有哪些命令、每个参数管什么、从建项目到出安装包怎么走。

分两部分：**第一部分是原生 UI（native）**，**第二部分是 Web 前端**，放最后。原生 UI 是 MyGo 自己用 GPU 画界面，只有 Go，没有 HTML/JS/webview；Web 前端是在系统 webview 里跑 HTML/CSS/JS，前端通过生成的 `mygo.ts` 调 Go。同一个应用可以两种窗口混用，但两条路线的脚手架、依赖、构建参数完全不同。

权威说明在 `docs/cli.md`（英文）和 `docs-zh/cli.md`（中文）；本手册是汇总，参数细节以 `mygo <命令> -h` 为准。

---

## 0. 命令从哪来

| 场景 | 用法 |
|---|---|
| 项目内（native 模板） | `go tool mygo dev` / `go tool mygo build`，版本由 `go.mod` 里的 tool 固定，不需要 Bun |
| 项目内（web 模板） | `bun run dev`、`bun run build`，即 package.json 里调用 `mygo-cli` npm 包 |
| 全局安装 | `go install github.com/egoist/mygo/cmd/mygo@v1.0.0-beta.11`，然后把 `mygo` 放进 `PATH` |
| 本仓库开发中（含 XP 工具链） | 见下 |

本仓库改过工具链，编出来的 exe 才是 PE 5.1（XP 能加载），所以在本仓库里一律这样跑：

```sh
export GOROOT=/e/go/gvm/go GOTOOLCHAIN=local PATH="/e/go/gvm/go/bin:$PATH"
go run ./cmd/mygo <命令> <参数>          # 现用现编
go build -ldflags="-s -w" -o mygo.exe ./cmd/mygo   # 或先编一个常驻的
```

核对自己在跑哪一版：`mygo version`（当前 `1.0.0-beta.11`）。

## 1. 命令总览

| 命令 | 作用 | 常用度 |
|---|---|---|
| `init` | 创建项目，`-template native` 或 `web` | ★★★ |
| `dev` | 开发模式跑应用，热重载 | ★★★ |
| `build` | 出生产包（exe / .app / .dmg / deb / rpm / apk…） | ★★★ |
| `generate` | 生成 Go 服务对应的 TypeScript 客户端、i18n 函数 | ★★ |
| `vet` | `go vet` + 检查原生 UI 的模型错误 | ★★ |
| `doctor` | 检查环境（Go、签名工具、系统库）齐不齐 | ★★ |
| `i18n check` | 检查语言包（catalogs）有没有漏项 | ★ |
| `keygen` | 生成更新签名密钥对 | ★ |
| `native` | 原生模块：`build` / `new` / `add` / `check` / `call`（实验性） | ★ |
| `devices` | 列出模拟器/真机，给 `dev -device` 用 | ★ |
| `publish` | `-platform ios\|android`，推到 App Store Connect / Google Play | ★ |
| `migrate-ui` | 把 1.0 之前的原生 UI 代码改写为 1.0 写法（`-write` 才落盘） | ★ |
| `skills` / `install-skills` | 列出/安装给智能体看的开发指南 | — |

---

# 第一部分 · 原生 UI（native）

Go 写界面，`ui` 包，MyGo 自己画。没有 webview，窗口秒开、内存小；**Windows XP 只能走这条路线**（XP 上的 WebView2 不存在）。

## 2.1 创建项目

```sh
go run ./cmd/mygo init -template native my-app
cd my-app
```

| 参数 | 含义 |
|---|---|
| `-template` | `native`（原生 UI，本部分）或 `web`（第二部分，默认） |
| `-name` | 应用显示名（默认取目录名） |
| `-module` | Go module 路径（默认取目录名） |
| `-mygo` | 用本地 MyGo 源码，自动写 `replace` 指令（改框架时用这个） |

生成的东西：

```
my-app/
  main.go            窗口与视图
  mygo.json          应用配置（名字、标识、版本、图标、打包格式）
  resources/icon.png 图标（1024×1024 PNG，必备）
  go.mod             里面有一行 tool github.com/egoist/mygo/cmd/mygo
```

## 2.2 开发

```sh
go tool mygo dev          # 或 go run ./cmd/mygo dev
```

改 Go 存盘即重启，窗口状态会保留。

| 参数 | 含义 |
|---|---|
| `-skip-dev-command` | 不跑 `mygo.json` 的 `devCommand`（native 项目一般用不到） |
| `-sign` | macOS 开发版签名身份，`-` 为自签（默认自动挑 Apple Development） |
| `-lang` | 用指定语言跑，如 `de`；伪语言 `en-XA`、`ar-XB` 用来查漏翻 |
| `-platform ios\|android` | 在手机/模拟器上开发 |
| `-device` | 配合 `-platform`，指定设备（`mygo devices` 列出） |
| `-background` | 启动后不抢焦点，每次重建后再启动一次 |
| `-web` / `-port` / `-open` | 浏览器里开发（见第二部分） |

## 2.3 配置 `mygo.json`

所有字段都可选，没有这个文件也能构建。常用的：

| 字段 | 作用 |
|---|---|
| `name` | 显示名 |
| `slug` | 文件名用的 ASCII 名（默认由 `name` 转写，中文会变拼音），决定 dmg/exe/deb/tar.gz 的文件名 |
| `identifier` | 反向域名，如 `com.example.app` |
| `version` | 版本号，构建产物名和“设置-应用”里都读它 |
| `publisher` / `copyright` / `license` | 厂商、版权、SPDX 许可证（rpm/PKGBUILD 会记） |
| `icon` | 方形 PNG，默认 `resources/icon.png`；`icon-dev.png` 给开发版用 |
| `out` | 输出目录，默认 `dist` |
| `main` | 主包路径，默认 `.` |
| `resources` / `resourcesExclude` | 额外随包文件 / 排除规则（如 `**/*.psd`） |
| `macos.*` | `signingIdentity`、`notarize`、`formats`（`dmg`、`pkg`）、`infoPlist`… |
| `windows.*` | `displayName`（中文显示名）、`installDirName`、`certificate`、`signCommand`、`installerInclude`（自定义 NSIS） |
| `linux.*` | `comment`、`categories`、`formats`（`deb`/`rpm`/`pkgbuild`）、`webview`（native 应用设 `false`，依赖里就不带 WebKitGTK）、`command` |
| `urlSchemes` / `fileAssociations` | 深链接 `myapp://`、文件关联 |
| `i18n` / `updates` | 语言包目录 / 更新源与公钥 |

## 2.4 构建

```sh
go tool mygo build -platform windows/amd64,windows/386,linux/arm64 examples/showcase
```

`-platform` 默认是当前系统（`GOOS/GOARCH`），可以逗号分隔一次出多个平台。**MyGo 不用 cgo，任何平台都能在 Windows/XP 机器上交叉编出来**（只有 macOS 的签名和 dmg 必须在 Mac 上做）。

| 参数 | 含义 |
|---|---|
| `-platform` | 目标列表：`windows/amd64`、`windows/386`、`linux/amd64`、`linux/arm64`、`darwin/arm64`、`darwin/amd64`、`darwin/universal`（双架构合一）、`ios`、`android`，`web`（见 2.8） |
| `-o` | 输出目录，覆盖 `mygo.json` 的 `out`（默认 `dist`） |
| `-version` | 临时指定版本号，覆盖 `mygo.json`（发布 tag 用，前导 `v` 会去掉） |
| `-debug` | 保留开发特性（网页检查器、Android APK 可调试） |
| `-skip-build-command` | 不跑 `buildCommand`（不让它编前端） |
| `-skip-installer` | 不生成 Windows 安装包（`<slug>-setup-<版本>-<arch>.exe`），也省掉 NSIS 下载 |
| `-skip-dmg` | macOS 不出 dmg，只要 `.app` |
| `-skip-notarize` | 配了 `macos.notarize` 也不做公证 |
| `-sign` | macOS 签名身份，`-` 为自签 |
| `-max-size` | 单个可执行文件的体积上限（MB），超了就构建失败，当预算用 |
| `-upload` | 顺带把安装包/更新包传到 `updates.github` 的 draft release 或 `updates.s3` |

构建流程：`generate`（生成 TS 客户端与 i18n）→ 跑 `buildCommand` → 编 Go（前端产物用 embed 塞进去，运行时在 `mygo://localhost/` 服务）→ 按平台打包 → 写校验和。

### 产物

```
dist/
  windows-amd64/   Showcase.exe                        # 名字取 name
  windows-386/     Showcase.exe                        # + <slug>-setup-<版本>-<arch>.exe
  darwin-arm64/    Showcase.app  showcase-1.0.0-arm64.dmg
  linux-arm64/     showcase  showcase-1.0.0-linux-arm64.tar.gz  install.sh
                   showcase_1.0.0_arm64.deb  showcase-1.0.0-1.aarch64.rpm  PKGBUILD
                   showcase.desktop  icon.png
  windows-386/.mygo-files  ...                         # 本次产物清单，用于清理
```

每个目录是自洽的一份安装源：资源文件按 `resources/` 原样拷到 exe 旁边，或 `Contents/Resources`。`resources/windows-amd64/`、`resources/linux-arm64/` 这种按平台命名的子目录只跟对应平台走；`darwin/universal` 会合并 `darwin-arm64` 和 `darwin-amd64`。

### 各平台要点

- **Windows**：只出 exe 也能用；要安装包就得让 NSIS 可用（`-skip-installer` 可跳过）。想让 SmartScreen 不报警，配 `windows.certificate`（.pfx，密码走环境变量 `MYGO_WINDOWS_CERTIFICATE_PASSWORD`）或 `windows.signCommand`（云签名、硬件 key 用这个）。
- **macOS**：`.app` + `.dmg`；要对外分发需配 `macos.signingIdentity`（Developer ID），要免“已损坏”提示再加 `macos.notarize`。不在 Mac 上时可以用 `macos.signCommand`（比如 `rcodesign`）代替 codesign。`macos.formats` 加 `pkg` 会多出安装包。
- **Linux**：可执行文件 + `tar.gz`（含 `install.sh`，装到 `~/.local` 并能自更新）+ `linux.formats` 指定的 deb/rpm/PKGBUILD，默认三个都出。
- **mobile**：`-platform ios` / `ios/simulator` / `android/arm64`，产物是 `.ipa` / `.apk` / `.aab`，之后 `mygo publish -platform ios|android` 上传。

## 2.5 Windows XP（本仓库特有）

XP 上只能跑 **386 + 原生 UI**，而且必须用 XP 工具链编译（普通 Go 产的 PE 是 6.x，XP 直接拒绝加载）。

```sh
# 在 mygo 仓库根目录
export GOROOT=/e/go/gvm/go GOTOOLCHAIN=local PATH="/e/go/gvm/go/bin:$PATH"
go run ./cmd/mygo build -platform windows/386 -skip-installer examples/showcase
```

要点：

- **PE 头必须是 OS/Subsystem 5.1**。脚本核对：`python check-xp-pe.py dist/windows-386/Showcase.exe`，同时会检查有没有静态导入 Vista+ 的 API（`CreateWaitableTimerExW`、`AddVectoredContinueHandler` 之类）。
- **386 构建会自动关掉 WebView2 / D3D11 / DirectWrite**，走软件渲染，不需要额外的 build tag。用 `./build-xp.sh <包> <输出.exe>` 可以一步编出裸 exe（不经 mygo 打包）。
- **图标要带位图条目**。`.ico` 里如果全是 PNG 压缩条目（Vista 才支持），XP 的 shell 会画成通用空白图标。`mygo build` 现在会把 16–64 像素编成传统 BMP 条目、128/256 保留 PNG，两边系统都能显示。自己手工做 ico 时也要注意这点。
- **资源管理器图标缓存**：换图标后旧缓存可能还在，用新文件名或新目录验证，别在同一路径下反复覆盖。
- 已知限制与运行期风险见 `XP-COMPAT.md`。

## 2.6 其他命令（native 侧）

```sh
mygo vet                  # go vet + 原生 UI 模型检查，-json 出机器可读报告
mygo generate             # 只为绑定过的 Go 服务生成 TS 客户端与 i18n 函数
mygo i18n check           # 检查 locales/*.json 有没有缺键
mygo keygen               # 生成更新签名密钥（私钥进 MYGO_UPDATER_PRIVATE_KEY）
mygo doctor               # 环境自检：Go、actool、NSIS、cgo 依赖……
mygo native new -lang swift,rust my-mod  # 原生模块脚手架（实验性）
mygo native build         # 编原生模块
mygo migrate-ui -write    # 旧写法迁移到 1.0
```

## 2.7 原生 UI 出网页版（容易和第二部分混淆）

```sh
mygo build -platform web     # 产物在 dist/web/：index.html + wasm_exec.js + .wasm
```

这是**原生 UI 应用编成 WebAssembly**，前端是同一套 Go 代码，不是第二部分说的 TypeScript 前端。产物是纯静态站点，丢哪都能跑。

---

# 第二部分 · Web 前端

> 不常看的部分。前端是 HTML/CSS/JS（默认 Vite + TypeScript），跑在系统 webview 里（macOS WKWebView / Linux WebKitGTK / Windows WebView2），通过 `mygo generate` 生成的 `mygo.ts` 调 Go 服务。

## 3.1 和 native 的差别

| | native | web |
|---|---|---|
| 界面 | Go + `ui` 包，MyGo 自己画 | HTML/CSS/JS，系统 webview 渲染 |
| 依赖 | 只要 Go | Go + Bun/Node + npm 包（`mygo-cli`、`mygo-runtime`） |
| 启动/内存 | 秒开，占用小 | 依赖 webview 初始化，占用大 |
| XP | 支持 | **不支持**（XP 没有 WebView2） |
| 构建入口 | `go tool mygo build` | `mygo build`（内部调 `buildCommand` 编前端） |

## 3.2 创建

```sh
mygo init my-web-app          # -template web 是默认值
cd my-web-app
bun install
```

结构：Go 模块 + `frontend/`（Vite 项目）+ `mygo.json`，`package.json` 的脚本是 `dev` / `build` / `generate`，都指向 `mygo-cli`。

## 3.3 开发

```sh
bun run dev            # = mygo dev
mygo dev -web          # 直接在浏览器里开发，不开桌面窗口
```

`mygo dev` 会先跑 `devCommand`（起 Vite dev server），等 `devUrl` 能访问了再启动应用窗口——所以你改前端是 Vite 的热更新，改 Go 才重启进程。

| 参数 | 含义 |
|---|---|
| `-web` | 浏览器开发模式（不开桌面窗口） |
| `-port` | 配合 `-web`，监听端口，默认 5174，被占用就往后找 |
| `-open` | 配合 `-web`，自动开浏览器（默认 true） |
| `-skip-dev-command` | 不跑 `devCommand`，自己起 dev server 时用 |
| `-lang` | 指定语言 |

相关 `mygo.json` 字段：

| 字段 | 作用 |
|---|---|
| `devUrl` | 开发时窗口加载的地址，如 `http://localhost:5173` |
| `devCommand` | 开发时跑的命令，如 `bun run --cwd frontend dev` |
| `buildCommand` | 构建前编前端的命令，如 `bun run --cwd frontend build` |
| `frontendDist` | 前端产物目录，`mygo build` 把它 embed 进 exe，运行时从 `mygo://localhost/` 提供 |
| `bindings` | 生成的 TS 客户端路径，默认 `frontend/src/mygo.ts` |

## 3.4 生成 TypeScript 客户端

```sh
mygo generate            # 或 mygo gen
mygo generate -o src/api.ts
```

把 `mygo.Bind(...)` 绑定的 Go 服务、结构体、方法生成带类型的 TS 客户端，注释一并带过来。改了 Go 的绑定就要重跑（`mygo dev` / `mygo build` 会自动跑）。

## 3.5 构建

```sh
mygo build -platform windows/amd64,linux/amd64,darwin/universal
```

流程和 native 一样，只是多一步：先跑 `buildCommand` 编前端 → `frontendDist` 被 embed 进二进制 → 之后前端就是二进制的一部分，不用另外拷文件。`-skip-build-command` 可以跳过前端编译（前端产物已经是最新时用）。

产物与参数见 2.4 那张表，两边完全一致（`-platform`、`-o`、`-version`、`-skip-installer`、`-upload` 等）。
