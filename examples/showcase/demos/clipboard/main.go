// Clipboard demonstrates one data model for copying and dragging a note.
// Run: go run ./examples/clipboard
package clipboard

import (
	"encoding/json"
	"fmt"
	"html"
	"strings"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/transfer"
	"github.com/egoist/mygo/ui"
)

const noteFormat transfer.Format = "application/vnd.mygo.clipboard-note+json"

type note struct{ Title, Body string }
type demo struct {
	note                         note
	path, status                 string
	providers, releases, changes int
	win                          *mygo.Window
}

func (d *demo) data() transfer.Data {
	frozen := d.note // all alternatives describe this same frozen value
	return transfer.New(transfer.NewItem(
		transfer.Bytes(transfer.Text, []byte(frozen.Title+"\n"+frozen.Body)),
		transfer.Bytes(transfer.HTML, []byte("<h1>"+html.EscapeString(frozen.Title)+"</h1><p>"+html.EscapeString(frozen.Body)+"</p>")),
		transfer.Lazy(noteFormat, func() ([]byte, error) {
			d.providers++
			d.refresh()
			return json.Marshal(frozen)
		}),
	))
}

func (d *demo) receive(data transfer.Data) {
	if f, ok := data.Preferred(noteFormat, transfer.Text); ok {
		b, err := data.Read(f)
		if err != nil {
			d.status = err.Error()
			return
		}
		if f == noteFormat {
			if err := json.Unmarshal(b, &d.note); err != nil {
				d.status = err.Error()
				return
			}
		} else {
			d.note.Body = string(b)
		}
		d.status = "已收到 " + string(f)
	} else if files, err := data.Files(); err == nil {
		d.status = "Files: " + strings.Join(files, ", ")
	}
}

func (d *demo) view(c *ui.Context) {
	t := c.Theme()
	ui.Column(c).Fill().Padding(20).Gap(12).Children(func() {
		ui.Text(c, "剪贴板与拖拽数据").FontSize(24).Bold()
		ui.Text(c, "同一张便签可以按文本、HTML 或惰性 JSON 复制或拖出。粘贴到别的应用时，它会取自己需要的那一种。").Wrap().TextColor(t.TextMuted)
		ui.TextInput(c, &d.note.Title).Placeholder("标题")
		ui.TextArea(c, &d.note.Body).Height(90)
		ui.Row(c).Gap(8).Children(func() {
			if ui.Button(c, "复制便签").Clicked() {
				err := mygo.Clipboard.Write(d.data(), mygo.ClipboardOptions{OnRelease: func() { d.releases++; d.refresh() }})
				if err != nil {
					d.status = err.Error()
				} else {
					d.status = "Copied; JSON is produced only if requested"
				}
			}
			if ui.Button(c, "粘贴").Clicked() {
				preferred, _ := transfer.PreferredFormat(mygo.Clipboard.Formats(), noteFormat, transfer.Text, transfer.FileList, transfer.URIList)
				if preferred == "" {
					d.status = "剪贴板里没有受支持的格式"
				} else if data, err := mygo.Clipboard.Read(preferred); err != nil {
					d.status = err.Error()
				} else {
					d.receive(data)
				}
			}
			if ui.Button(c, "清空").Clicked() {
				if err := mygo.Clipboard.Flush(); err != nil {
					d.status = err.Error()
				} else {
					d.status = "Clipboard persisted; provider resources released"
				}
			}
		})
		ui.Box(c).Padding(16).Border(1, t.Border).Radius(8).DragDataFrom(d.data).Children(func() { ui.Text(c, "拖动这张便签").Bold() })
		zone := ui.Box(c).Padding(16).Border(1, t.Border).Radius(8)
		opts := transfer.DropOptions{Formats: []transfer.Format{noteFormat, transfer.Text, transfer.FileList, transfer.URIList}}
		if _, over := ui.DataDragOver(zone, opts); over {
			zone.Border(2, t.Accent)
		}
		zone.Children(func() { ui.Text(c, "把便签、文本或文件放到这里") })
		if drop, ok := ui.DropData(zone, opts); ok {
			d.receive(drop.Data)
		}
		ui.Row(c).Gap(8).Children(func() {
			ui.TextInput(c, &d.path).Grow(1).Placeholder("文件的绝对路径")
			if ui.Button(c, "复制文件").Clicked() {
				if err := mygo.Clipboard.WriteFiles(d.path); err != nil {
					d.status = err.Error()
				} else {
					d.status = "已复制系统文件列表"
				}
			}
		})
		ui.Text(c, fmt.Sprintf("JSON requests: %d · Clipboard releases: %d", d.providers, d.releases)).TextColor(t.TextMuted)
		ui.Text(c, fmt.Sprintf("Clipboard changes observed: %d", d.changes)).TextColor(t.TextMuted)
		ui.Text(c, d.status).Wrap()
	})
}
