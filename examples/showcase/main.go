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
	"github.com/egoist/mygo/ui"

	"github.com/egoist/mygo/examples/showcase/demos/blackhole"
	"github.com/egoist/mygo/examples/showcase/demos/chart-streaming"
	"github.com/egoist/mygo/examples/showcase/demos/chat-glow"
	"github.com/egoist/mygo/examples/showcase/demos/clipboard"
	"github.com/egoist/mygo/examples/showcase/demos/code-editor"
	"github.com/egoist/mygo/examples/showcase/demos/confetti"
	"github.com/egoist/mygo/examples/showcase/demos/counter-native"
	"github.com/egoist/mygo/examples/showcase/demos/effort-slider"
	"github.com/egoist/mygo/examples/showcase/demos/farm"
	"github.com/egoist/mygo/examples/showcase/demos/flyout"
	"github.com/egoist/mygo/examples/showcase/demos/loading"
	"github.com/egoist/mygo/examples/showcase/demos/markdown-chat"
	"github.com/egoist/mygo/examples/showcase/demos/mayoi"
	"github.com/egoist/mygo/examples/showcase/demos/menubar-flyout"
	"github.com/egoist/mygo/examples/showcase/demos/native-module"
	"github.com/egoist/mygo/examples/showcase/demos/permissionflow"
	"github.com/egoist/mygo/examples/showcase/demos/piano"
	"github.com/egoist/mygo/examples/showcase/demos/text-input"
	"github.com/egoist/mygo/examples/showcase/demos/timeline"
	"github.com/egoist/mygo/examples/showcase/demos/vibrancy"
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
	show  func(w *mygo.Window, c *ui.Context)
}

// demos is every example the window shows, in the order they are listed.
var demos = []demo{
	{name: "blackhole", title: "黑洞", desc: "黑洞：用着色器绘制，可拖动视角", show: blackhole.Show},
	{name: "chart-streaming", title: "流式波形", desc: "流式波形图，每条曲线一万五千个采样", show: chartstreaming.Show},
	{name: "chat-glow", title: "发光聊天", desc: "聊天界面，消息按发送者颜色发光", show: chatglow.Show},
	{name: "clipboard", title: "剪贴板", desc: "便签，自带剪贴板与拖拽表示", show: clipboard.Show},
	{name: "code-editor", title: "代码编辑器", desc: "代码编辑器，带文件列表与语法高亮", show: codeeditor.Show},
	{name: "confetti", title: "彩带", desc: "跟随指针爆开的彩带", show: confetti.Show},
	{name: "counter-native", title: "计数器", desc: "原生界面计数器，纯 Go 绘制，无需网页", show: counternative.Show},
	{name: "effort-slider", title: "力度滑块", desc: "带力度刻度的滑块", show: effortslider.Show},
	{name: "farm", title: "农场", desc: "一片生长中的庄稼，由 Go 绘制", show: farm.Show},
	{name: "flyout", title: "浮层面板", desc: "从锚点飞出的浮层面板", show: flyout.Show},
	{name: "loading", title: "加载状态", desc: "各种加载占位样式", show: loading.Show},
	{name: "markdown-chat", title: "Markdown 聊天", desc: "聊天界面，边接收边渲染 Markdown", show: markdownchat.Show},
	{name: "mayoi", title: "Mayoi 角色", desc: "由 Go 绘制的角色，会呼吸", show: mayoi.Show},
	{name: "menubar-flyout", title: "菜单栏面板", desc: "菜单栏面板，像计时器那样", show: menubarflyout.Show},
	{name: "native-module", title: "原生模块", desc: "原生模块：语言分析、纹理、地图", show: nativemodule.Show},
	{name: "permissionflow", title: "权限流程", desc: "权限申请提示与后续流程", show: permissionflow.Show},
	{name: "piano", title: "钢琴", desc: "可弹奏的钢琴，琴键由 Go 绘制", show: piano.Show},
	{name: "text-input", title: "文本输入", desc: "各种文本输入框", show: textinput.Show},
	{name: "timeline", title: "时间轴", desc: "沿时间轴排列的事件", show: timeline.Show},
	{name: "vibrancy", title: "半透明材质", desc: "内容背后的半透明材质", show: vibrancy.Show},
}

// showcase is the window's state.
type showcase struct {
	cur int
	// open is whether the source under the example is shown.
	open bool
	// copied is the example whose source the last copy took, -1 for none.
	copied int
	// win is the window the examples draw in, which an example that opens a
	// flyout of its own anchors it to.
	win *mygo.Window
}

func (s *showcase) view(c *ui.Context) {
	ui.Row(c).Fill().AlignItems(ui.Stretch).Children(func() {
		s.list(c)
		ui.Divider(c).Vertical()
		ui.Column(c).Grow(1).MinWidth(0).Children(func() { s.page(c) })
	})
}

// list draws the examples at the left.
func (s *showcase) list(c *ui.Context) {
	t := c.Theme()
	ui.Column(c).Width(220).MinWidth(220).MaxWidth(220).Fill().Shrink(0).Children(func() {
		ui.Column(c).Padding(14).Gap(2).Shrink(0).Children(func() {
			ui.Text(c, "MyGo 示例集").FontSize(15).Bold()
			ui.Textf(c, "共 %d 个原生界面示例", len(demos)).FontSize(11).TextColor(t.TextMuted)
		})
		ui.Divider(c)
		ui.Scroll(c).Grow(1).Children(func() {
			ui.Column(c).Padding(8).Gap(1).Children(func() {
				for i := range demos {
					d := &demos[i]
					if ui.Button(c.Key(i), d.title).FillWidth().Height(40).
						TextAlign(ui.Start).Selected(i == s.cur).Clicked() {
						if i != s.cur {
							s.cur, s.copied = i, -1
						}
					}
				}
			})
		})
	})
}

// page draws the chosen example and its source.
func (s *showcase) page(c *ui.Context) {
	t := c.Theme()
	d := &demos[s.cur]
	ui.Column(c).Grow(1).Children(func() {
		ui.Row(c).Padding(12, 16).Gap(8).AlignItems(ui.Center).Shrink(0).Children(func() {
			ui.Column(c).Grow(1).Gap(2).Children(func() {
				ui.Text(c, d.name).FontSize(17).Bold()
				ui.Text(c, d.desc).FontSize(11).TextColor(t.TextMuted)
			})
			label := "复制代码"
			if s.copied == s.cur {
				label = "已复制"
			}
			if ui.Button(c.Key("copy"), label).Clicked() {
				c.WriteClipboard(s.source(d.name))
				s.copied = s.cur
			}
			toggle := "展开代码"
			if s.open {
				toggle = "收起代码"
			}
			if ui.Button(c.Key("fold"), toggle).Clicked() {
				s.open = !s.open
			}
		})
		ui.Divider(c)
		ui.Box(c).Grow(1).Clip().Padding(12).Children(func() {
			d.show(s.win, c)
		})
		if s.open {
			ui.Divider(c)
			ui.Box(c).Height(340).Shrink(0).Children(func() {
				ui.ScrollBoth(c).Fill().Padding(12).Children(func() {
					// Selectable with the mouse and the keyboard, which takes
					// no typing, so that a part of the listing goes to the
					// clipboard as any text does; the Copy button above still
					// takes the whole of it.
					ui.Text(c, s.source(d.name)).Font("monospace").FontSize(13).
						PreserveSpaces().Selectable()
				})
			})
		}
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
	s := &showcase{copied: -1}
	// Start on an example drawn without a GPU: those that draw with shaders
	// have nothing to show on a machine without one, as Windows XP is.
	for i := range demos {
		if demos[i].name == "counter-native" {
			s.cur = i
			break
		}
	}
	mygo.App.SetLanguages("zh-CN")
	mygo.App.WhenReady(func() {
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
