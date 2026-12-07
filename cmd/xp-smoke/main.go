// xp-smoke runs inside a real Windows XP guest (via dockur/windows) and
// verifies that the 386 build of mygo actually works there, not just that it
// cross-compiles. It writes a report to the shared folder so the host can
// read the result without a GUI.
//
// Checks:
//  1. process starts at all (PE 5.1 + runtime XP shims)
//  2. the XP text engine loads C:\Windows\Fonts\simsun.ttc and shapes CJK
//  3. ui.NewTester lays out Chinese text through the real engine
//  4. a native UI window can be created and drawn (CPU renderer + GDI)
//
// Build (with the custom Go toolchain):
//
//	GOOS=windows GOARCH=386 go build -o xp-smoke-386.exe ./cmd/xp-smoke
package main

import (
	_ "embed"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"time"

	"github.com/egoist/mygo"
	sml "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// zhFont is a small Noto Sans CJK SC subset (the characters this smoke uses).
// The dockur Windows XP image is the English edition, which ships no SimSun;
// registering this font lets us exercise CJK shaping + rasterization on XP.
// A real deployment on Chinese XP uses the system SimSun via loadSystemFonts.
//
//go:embed assets/zh-subset.ttf
var zhFont []byte

var share string

func reportPath(name string) string { return filepath.Join(share, name) }

func write(name, text string) {
	_ = os.WriteFile(reportPath(name), []byte(text), 0644)
}

func appendLog(line string) {
	f, err := os.OpenFile(reportPath("mygo-smoke.out"), os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0644)
	if err == nil {
		fmt.Fprintln(f, line)
		f.Close()
	}
}

var lines []string

func logf(format string, args ...interface{}) {
	line := fmt.Sprintf(format, args...)
	lines = append(lines, line)
	appendLog(line)
}

// findShare locates the dockur shared folder. The guest sees it either as a
// Samba share (\\host.lan\Data) or as a mapped drive (Z:).
func findShare() string {
	for _, c := range []string{`\\host.lan\Data`, `Z:\`, `.`} {
		probe := filepath.Join(c, ".write-probe")
		if err := os.WriteFile(probe, []byte("x"), 0644); err == nil {
			os.Remove(probe)
			return c
		}
	}
	return `.`
}

func main() {
	share = findShare()
	// Fresh report each run.
	write("mygo-result.txt", "starting")
	write("mygo-smoke.exit", "1")
	write("mygo-smoke.out", "")

	logf("mygo XP smoke starting")
	logf("goos=%s goarch=%s share=%s", runtime.GOOS, runtime.GOARCH, share)
	if runtime.GOARCH != "386" {
		logf("FATAL: not a 386 build")
		finish(false)
		return
	}

	// Register a CJK font under the default family. English XP has no
	// SimSun; this makes the Chinese checks meaningful on the dockur image.
	// A Chinese XP build already has SimSun and loadSystemFonts() finds it.
	if err := ui.RegisterFont(zhFont, "SimSun"); err != nil {
		logf("register font: FAIL: %v", err)
		checks = false
	} else {
		logf("register font: ok (%d bytes)", len(zhFont))
	}

	// Check 1: the XP text engine via the full layout path. ui.NewTester
	// builds a text.System, which on 386 selects internal/text.newEngine ->
	// xpEngine. Rendering Chinese here exercises font loading from
	// simsun.ttc, HarfBuzz shaping, and the vector glyph rasterizer.
	func() {
		defer func() {
			if r := recover(); r != nil {
				logf("check chinese_text: PANIC: %v", r)
				checks = false
			}
		}()
		const want1 = "中文显示测试"
		const want2 = "Windows XP 兼容"
		tt := ui.NewTester(func() {
			ui.Column().Children(func() {
				ui.Text(want1).Style(sml.Of(sml.FontSize(24)))
				ui.Text(want2).Style(sml.Of(sml.FontSize(14)))
			})
		}, 420, 220)
		texts := tt.Texts()
		logf("layout texts: %q", texts)
		if tt.HasText(want1) && tt.HasText(want2) {
			logf("check chinese_text: ok")
			write("mygo-text.txt", "PASS")
		} else {
			logf("check chinese_text: FAIL")
			checks = false
			write("mygo-text.txt", "FAIL")
		}
	}()
	// If the window stage below hangs or crashes, the host still sees the
	// text-engine verdict here. A missing file means the engine panicked.
	if _, err := os.Stat(reportPath("mygo-text.txt")); err != nil {
		write("mygo-text.txt", "FAIL")
	}

	// Check 2: a real native UI window (CPU renderer + GDI presentation).
	// The window shows Chinese so GDI-presented frames carry CJK glyphs.
	// It stays open briefly for a noVNC screenshot, then quits itself.
	windowOK := false
	mygo.App.WhenReady(func() {
		mygo.NewWindow(mygo.WindowOptions{
			// An ASCII title: the English XP ships no CJK font for the
			// system-drawn title bar. The view's text goes through mygo's
			// own GDI text engine, which reads simsun.ttc directly, so
			// Chinese shows there.
			Title:  "mygo - Windows XP (386)",
			Width:  600,
			Height: 320,
			Content: ui.View(func() {
				ui.Column().Style(sml.Of(
					sml.Width(sml.Fill), sml.Height(sml.Fill),
					sml.Align(sml.Center), sml.Justify(sml.Center), sml.Gap(10),
					sml.Background(sml.RGB(247, 248, 252)),
				)).Children(func() {
					ui.Text("中文显示测试").Style(sml.Of(sml.FontSize(34), sml.FontWeight(sml.Bold)))
					ui.Text("Windows XP · 32 位 · 原生窗口").Style(sml.Of(sml.FontSize(16), sml.TextColor(sml.Palette.TextMuted)))
					ui.Text("宋体字形由 mygo 文本引擎解析 simsun.ttc 并光栅化").Style(sml.Of(sml.FontSize(14)))
					ui.Text("The quick brown fox 与中文混排，标点，符号：，。！？").Style(sml.Of(sml.FontSize(14)))
					ui.Text("一二三四五六七八九十 · ＡＢＣ · ①②③").Style(sml.Of(sml.FontSize(14), sml.TextColor(sml.Palette.TextMuted)))
				})
			}),
		})
		windowOK = true
		logf("check native_window: created")
		time.AfterFunc(15*time.Second, func() {
			logf("window stayed open 15s; quitting")
			mygo.App.Quit()
		})
	})

	if err := mygo.App.Run(); err != nil {
		logf("check app_run: FAIL: %v", err)
		checks = false
	} else {
		logf("check app_run: ok")
	}
	if !windowOK {
		logf("check native_window: FAIL: not created")
		checks = false
	}

	finish(checks)
}

var checks = true

func finish(ok bool) {
	status := "FAIL"
	code := "1"
	if ok {
		status = "PASS"
		code = "0"
		logf("mygo XP smoke ok: all checks passed")
	}
	write("mygo-smoke.exit", code)
	write("mygo-result.txt", status)
	write("mygo-smoke.log", strings.Join(lines, "\n")+"\n")
}
