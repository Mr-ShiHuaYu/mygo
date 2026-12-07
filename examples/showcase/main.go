// Showcase is every native UI example in one window: their names at the
// left, the chosen one running at the right, and below it its source, folded
// away until asked for and copyable.
//
// The examples are copies of those in examples/, made importable by copy.py,
// so that this window can draw them without changing them.
//
//	go run ./examples/showcase
package main

import (
	"embed"
	"log"

	"github.com/egoist/mygo"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	// MyGo's own strings in Chinese, which SetLanguages asks for.
	_ "github.com/egoist/mygo/locales/zh-Hans"

	"github.com/egoist/mygo/examples/showcase/demos/blackhole"
	"github.com/egoist/mygo/examples/showcase/demos/chart-streaming"
	"github.com/egoist/mygo/examples/showcase/demos/chat-glow"
	"github.com/egoist/mygo/examples/showcase/demos/clipboard"
	"github.com/egoist/mygo/examples/showcase/demos/code-editor"
	"github.com/egoist/mygo/examples/showcase/demos/confetti"
	"github.com/egoist/mygo/examples/showcase/demos/counter-native"
	"github.com/egoist/mygo/examples/showcase/demos/drag-drop"
	"github.com/egoist/mygo/examples/showcase/demos/effort-slider"
	"github.com/egoist/mygo/examples/showcase/demos/farm"
	"github.com/egoist/mygo/examples/showcase/demos/flyout"
	"github.com/egoist/mygo/examples/showcase/demos/gallery"
	"github.com/egoist/mygo/examples/showcase/demos/loading"
	"github.com/egoist/mygo/examples/showcase/demos/markdown-chat"
	"github.com/egoist/mygo/examples/showcase/demos/mayoi"
	"github.com/egoist/mygo/examples/showcase/demos/menubar-flyout"
	"github.com/egoist/mygo/examples/showcase/demos/native-module"
	"github.com/egoist/mygo/examples/showcase/demos/permissionflow"
	"github.com/egoist/mygo/examples/showcase/demos/piano"
	"github.com/egoist/mygo/examples/showcase/demos/sf-symbols"
	"github.com/egoist/mygo/examples/showcase/demos/text-buffer"
	"github.com/egoist/mygo/examples/showcase/demos/text-input"
	"github.com/egoist/mygo/examples/showcase/demos/timeline"
	"github.com/egoist/mygo/examples/showcase/demos/vibrancy"
	"github.com/egoist/mygo/examples/showcase/demos/wind"
)

// sources holds the examples' source, to show and copy.
//
//go:embed docs
var sources embed.FS

// demo is one example: its name, a line about it, and how to draw it.
type demo struct {
	name string
	// title is the Chinese name the list shows, and desc what it does.
	title string
	desc  string
	// show returns the example's view, which the window calls on the frames
	// it draws.
	show func(win *mygo.Window) func()
	// ownChrome tells that the example brings its own sidebar, as the
	// gallery does, so that the window does not stack another beside it.
	ownChrome bool
}

// demos is every example the window shows, in the order they are listed.
var demos = []demo{
	{name: "blackhole", title: "黑洞", desc: "黑洞：用着色器绘制，可拖动视角", show: blackhole.Show},
	{name: "chart-streaming", title: "流式波形", desc: "流式波形图，每条曲线一万五千个采样", show: chartstreaming.Show},
	{name: "chat-glow", title: "发光聊天", desc: "聊天界面，消息按发送者颜色发光", show: chatglow.Show},
	{name: "clipboard", title: "剪贴板", desc: "便签，自带剪贴板与拖拽表示", show: clipboard.Show},
	{name: "code-editor", title: "代码编辑器", desc: "代码编辑器，带文件列表与语法高亮", show: codeeditor.Show},
	{name: "confetti", title: "彩带", desc: "跟随指针爆开的彩带", show: confetti.Show},
	{name: "drag-drop", title: "拖放", desc: "卡片在面板之间拖放，跨过窗口边界", show: dragdrop.Show},
	{name: "counter-native", title: "计数器", desc: "原生界面计数器，纯 Go 绘制，无需网页", show: counternative.Show},
	{name: "effort-slider", title: "力度滑块", desc: "带力度刻度的滑块", show: effortslider.Show},
	{name: "farm", title: "农场", desc: "一片生长中的庄稼，由 Go 绘制", show: farm.Show},
	{name: "flyout", title: "浮层面板", desc: "从锚点飞出的浮层面板", show: flyout.Show},
	{name: "gallery", title: "UI 组件巡览", desc: "控件、文本、列表、图表、富文本、动效，共十三页", show: gallery.Show, ownChrome: true},
	{name: "loading", title: "加载状态", desc: "各种加载占位样式", show: loading.Show},
	{name: "markdown-chat", title: "Markdown 聊天", desc: "聊天界面，边接收边渲染 Markdown", show: markdownchat.Show},
	{name: "mayoi", title: "Mayoi 角色", desc: "由 Go 绘制的角色，会呼吸", show: mayoi.Show},
	{name: "menubar-flyout", title: "菜单栏面板", desc: "菜单栏面板，像计时器那样", show: menubarflyout.Show},
	{name: "native-module", title: "原生模块", desc: "原生模块：语言分析、纹理、地图", show: nativemodule.Show},
	{name: "permissionflow", title: "权限流程", desc: "权限申请提示与后续流程", show: permissionflow.Show},
	{name: "piano", title: "钢琴", desc: "可弹奏的钢琴，琴键由 Go 绘制", show: piano.Show},
	{name: "sf-symbols", title: "系统符号", desc: "SF Symbols 图标集，按名称检索", show: sfsymbols.Show},
	{name: "text-buffer", title: "文本缓冲区", desc: "十万行的索引式文本缓冲区", show: textbuffer.Show},
	{name: "text-input", title: "文本输入", desc: "各种文本输入框", show: textinput.Show},
	{name: "timeline", title: "时间轴", desc: "沿时间轴排列的事件", show: timeline.Show},
	{name: "vibrancy", title: "半透明材质", desc: "内容背后的半透明材质", show: vibrancy.Show},
	{name: "wind", title: "风场", desc: "粒子随风流动，可调风向", show: wind.Show},
}

var (
	page    = s.Of(s.Direction(s.Horizontal), s.Width(s.Fill), s.Height(s.Fill), s.Align(s.Stretch))
	sidebar = s.Of(s.Width(220), s.NoShrink(true), s.Height(s.Fill))
	header  = s.Of(s.Padding(14), s.Gap(2), s.NoShrink(true))
	title   = s.Of(s.FontSize(15), s.FontWeight(s.Bold))
	muted   = s.Of(s.FontSize(11), s.TextColor(s.Palette.TextMuted))
	grow    = s.Of(s.Grow(1), s.MinHeight(0))
	listGap = s.Of(s.Padding(8), s.Gap(1))
	item    = s.Of(s.Width(s.Fill), s.Height(40))
	body    = s.Of(s.Grow(1), s.MinHeight(0), s.Overflow(s.Clip), s.Padding(12))
	toolbar = s.Of(s.Direction(s.Horizontal), s.Padding(12, 16), s.Gap(8), s.Align(s.Center), s.NoShrink(true))
	heading = s.Of(s.Grow(1), s.Gap(2))
	source  = s.Of(s.Height(340), s.NoShrink(true))
	code    = s.Of(s.Font("monospace"), s.FontSize(13))
)

// showcase is what the window remembers: which example is shown, which one
// is on the clipboard, and whether the source shows under it.
type showcase struct {
	cur    *ui.Signal[int]
	copied *ui.Signal[int]
	open   *ui.Signal[bool]
	// back puts the window's sidebar back after a page that hid it.
	back *ui.Signal[bool]
	// win is the window the examples draw in, which one that opens a flyout
	// needs: a flyout is owned by the window it comes from.
	win *mygo.Window
}

// view draws the whole window: the examples at the left, the chosen one and
// its source at the right.
func (s *showcase) view() {
	ui.Row().Style(page).Children(func() {
		// The gallery brings a sidebar of its own: another beside it would
		// read as two menus, so it is let alone, and the way back to it is
		// the way out of the page.
		ui.Show(func() bool {
			i := s.cur.Get()
			own := i >= 0 && i < len(demos) && demos[i].ownChrome
			return !own || s.back.Get()
		}, func() {
			s.list()
			ui.Divider()
		})
		ui.Column().Style(grow).Children(s.page)
	})
}

// chosen is the example shown, or the first one where none is.
// list draws the examples at the left.
func (s *showcase) list() {
	ui.Column().Style(sidebar).Children(func() {
		ui.Column().Style(header).Children(func() {
			ui.Text("MyGo 示例集").Style(title)
			ui.Textf("共 %d 个原生界面示例", len(demos)).Style(muted)
		})
		ui.Divider()
		ui.ScrollView().Style(grow).Children(func() {
			ui.Column().Style(listGap).Children(func() {
				for i := range demos {
					d := &demos[i]
					ui.Button(d.title).Style(item).
						Selected(func() bool { return s.cur.Get() == i }).
						OnClick(func() { s.cur.Set(i) })
				}
			})
		})
	})
}

// page draws the chosen example and, folded away until asked for, its source.
//
// The example is chosen by index, and the signal behind it is read inside
// the element that shows it: a signal read outside a binding reads once.
func (s *showcase) page() {
	ui.Column().Style(grow).Children(func() {
		// Made anew only when another example is chosen: the example keeps the
		// state it builds, and a fresh one starts with a fresh state.
		ui.DynamicOn(func() int { return s.cur.Get() }, func(i int) {
			if i < 0 || i >= len(demos) {
				return
			}
			s.head(&demos[i], i)
			ui.Divider()
			// The example draws in what is left, replaced whole when another
			// is chosen.
			ui.Box().Style(body).Children(demos[i].show(s.win))
			ui.Show(s.open, func() {
				ui.Divider()
				ui.Box().Style(source).Children(func() {
					ui.ScrollView().Style(grow).Children(func() {
						ui.Text(s.source(demos[i].name)).Style(code)
					})
				})
			})
		})
	})
}

// head draws the chosen example's name, what it does, and its buttons.
func (s *showcase) head(d *demo, i int) {
	ui.Row().Style(toolbar).Children(func() {
		// A page that hides the window's sidebar brings the way back itself.
		if d.ownChrome {
			ui.Button("← 示例列表").OnClick(func() { s.back.Set(true) })
		}
		ui.Column().Style(heading).Children(func() {
			ui.Text(d.name).Style(title)
			ui.Text(d.desc).Style(muted)
		})
		ui.Button(func() string {
			if s.copied.Get() == i {
				return "已复制"
			}
			return "复制代码"
		}).OnClick(func() {
			ui.Current().Clipboard().SetText(s.source(d.name))
			s.copied.Set(i)
		})
		ui.Button(func() string {
			if s.open.Get() {
				return "收起代码"
			}
			return "展开代码"
		}).OnClick(func() { s.open.Set(!s.open.Get()) })
	})
}

// source returns the example's source, as gen.py copied it.
func (s *showcase) source(name string) string {
	b, err := sources.ReadFile("docs/" + name + ".txt")
	if err != nil {
		return "// source not found for " + name
	}
	return string(b)
}

func main() {
	mygo.App.SetLanguages("zh-CN")
	mygo.App.WhenReady(func() {
		s := &showcase{
			cur:    ui.NewSignal(startOn()),
			copied: ui.NewSignal(-1),
			open:   ui.NewSignal(false),
			back:   ui.NewSignal(false),
		}
		s.win = mygo.NewWindow(mygo.WindowOptions{
			Title:   "MyGo 示例集",
			Width:   1100,
			Height:  720,
			Content: ui.View(s.view),
		})
	})
	if err := mygo.App.Run(); err != nil {
		log.Fatal(err)
	}
}

// startOn is the example shown first: one drawn without a GPU, since those
// that draw with shaders have nothing to show on a machine without one, as
// Windows XP is.
func startOn() int {
	for i := range demos {
		if demos[i].name == "counter-native" {
			return i
		}
	}
	return 0
}
