# MyGo Windows XP (32-bit) 兼容版

本机改造基于 `github.com/egoist/mygo` 上游 main，目标是让 **native UI** 应用能运行在 **Windows XP SP3 32 位**上。

## 工具链

需要 `go-legacy-winxp` 定制工具链（go1.27.4，XP-aware），来自：
`https://github.com/Mr-ShiHuaYu/go-legacy-winxp`

它提供：PE 5.1 目标、Vista+ 系统 API 动态化、`GetTickCount64` 等导出 shim。
本改造只处理 **mygo 自己调用的** XP 缺失 API（工具链覆盖不到的部分）。

## 构建

```bash
export GOROOT_XP=/path/to/go-legacy-winxp
./build-xp.sh ./examples/counter-native counter-native-xp.exe
```

386 构建自动完成以下切换，**无需任何 build tag**：
- 禁用 WebView2、D3D11、DirectComposition
- native UI 走 CPU renderer，帧用 GDI `SetDIBitsToDevice` 呈现
- 文本走内置的中文引擎（见下）

脚本会检查产物为 PE 5.1 且无 Vista+ 静态导入。

## 改造清单

| 阶段 | 内容 |
|---|---|
| 架构解禁 | 157 个文件的 `windows && (amd64 \|\| arm64)` 构建约束扩展到 386；补 `abi_386.go`（COM 调用约定）、UIA thunk、MediaFoundation 浮点调用 |
| 渲染 | 386 不注册 D3D11 GPU renderer，走 CPU renderer + GDI；DWM `DwmFlush` 用定时等待替代；DWM 视觉 API 统一 no-op 降级 |
| 文本 | 新增 `internal/text/gdi_windows.go`：用 go-text 加载 XP 系统字体（SimSun/SimHei/Arial），HarfBuzz shaping，项目自带 `vec` 光栅化器生成字形位图。**支持中文**。排除 386 的 DirectWrite 相关文件 |
| API 兜底 | DWM 圆角/暗色/亚克力/cloak、SHCreateItemFromParsingName、Power Request、SystemParametersInfoForDpi 等 XP 缺失 API 逐个降级 |

## 已知限制（XP 版）

- **仅 native UI**：网页窗口（WebView2）在 XP 上不可用，386 构建已将其编译掉。
- **视觉功能降级**：亚克力/vibrancy、圆角、暗色模式、透明窗口等 DWM 特效不可用，以普通样式呈现。
- **UIA 无障碍**：XP 无 UI Automation，相关 provider 跳过。
- **系统通知、跳转列表**：XP 支持有限，部分功能降级。
- **DPI**：XP 无 per-monitor DPI，固定 96 DPI。
- **文本细节**：使用系统 TTF/OTF 字体 + 软件光栅化，ClearType 子像素抗锯齿、emoji 彩色字形、复杂 OpenType 特性不支持。
- **中文断行**：当前按字形宽度简单换行，未实现完整的中文标点避头尾规则。

## 验证状态

- ✅ `windows/386`、`windows/amd64`、`linux/amd64` 三架构编译通过
- ✅ native UI 示例编译为 PE 5.1，无 Vista+ 静态导入
- ✅ go-text 中文 shaping + 字形光栅化算法在含 CJK 字体环境下验证通过
- ⚠️ **未在真实 XP SP3 上运行验证**（沙箱无 XP 环境），需在 XP 虚拟机中做最终确认

## 待确认的运行期风险

1. 定制 Go 的 `syscall.LazyProc` 对 dwmapi.dll 等缺失函数的调用已被 wrappers 拦截，但需实机确认所有路径。
2. `internal/text/gdi_windows.go` 依赖 `%WINDIR%\Fonts\simsun.ttc` 等字体存在；精简版 XP 需确认字体齐全。
3. CPU renderer 在 32 位下的大窗口内存占用（`VirtualAlloc` 路径）需实机压测。
