package sfsymbols

import "github.com/egoist/mygo/ui"

// fallbackIcons are built-in vector drawings of the names in fewNames, for
// systems without SF Symbols: the gallery shows real icons instead of a
// grid of empty placeholders, while "no.such.symbol" keeps the dashed box.
var fallbackIcons = map[string]*ui.SVG{
	"gearshape": svg(`<path d="M12 2.5l1.4 2.2 2.6-.5.6 2.6 2.4 1.1-1 2.4 1 2.4-2.4 1.1-.6 2.6-2.6-.5L12 21.5l-1.4-2.2-2.6.5-.6-2.6-2.4-1.1 1-2.4-1-2.4 2.4-1.1.6-2.6 2.6.5z"/><circle cx="12" cy="12" r="3"/>`),
	"magnifyingglass": svg(`<circle cx="10.5" cy="10.5" r="6.5"/><path d="M15.5 15.5L21 21"/>`),
	"xmark":           svg(`<path d="M5 5l14 14M19 5L5 19"/>`),
	"checkmark":       svg(`<path d="M4 12.5l5 5L20 6.5"/>`),
	"plus":            svg(`<path d="M12 4v16M4 12h16"/>`),
	"minus":           svg(`<path d="M4 12h16"/>`),
	"trash":           svg(`<path d="M4 7h16M9 7V4.5h6V7M6.5 7l1 13h9l1-13M10 11v6M14 11v6"/>`),
	"pencil":          svg(`<path d="M4 20l4.5-1L19 8.5 15.5 5 5 15.5z"/><path d="M13.5 7l3.5 3.5"/>`),
	"terminal":        svg(`<rect x="3" y="4" width="18" height="16" rx="2"/><path d="M7 9l3 3-3 3M12.5 15h4.5"/>`),
	"globe":           svg(`<circle cx="12" cy="12" r="9"/><path d="M3 12h18M12 3c2.5 2.5 3.5 5.5 3.5 9S14.5 18.5 12 21c-2.5-2.5-3.5-5.5-3.5-9S9.5 5.5 12 3z"/>`),
	"cpu":             svg(`<rect x="6" y="6" width="12" height="12" rx="1.5"/><rect x="9.5" y="9.5" width="5" height="5"/><path d="M9 2v4M15 2v4M9 18v4M15 18v4M2 9h4M2 15h4M18 9h4M18 15h4"/>`),
	"keyboard":        svg(`<rect x="2.5" y="5.5" width="19" height="13" rx="2"/><path d="M6 9h1M10 9h1M14 9h1M18 9h1M6 12h1M10 12h1M14 12h1M18 12h1M8 15.5h8"/>`),
	"sidebar.leading": svg(`<rect x="3" y="4" width="18" height="16" rx="2"/><path d="M9 4v16M5.5 8.5h1M5.5 12h1M5.5 15.5h1"/>`),
	"sidebar.trailing": svg(`<rect x="3" y="4" width="18" height="16" rx="2"/><path d="M15 4v16M17.5 8.5h1M17.5 12h1M17.5 15.5h1"/>`),
	"rectangle.split.2x1": svg(`<rect x="3" y="5" width="18" height="14" rx="2"/><path d="M12 5v14"/>`),
	"rectangle.on.rectangle": svg(`<rect x="7" y="3" width="14" height="12" rx="2"/><path d="M17 15v4a2 2 0 01-2 2H5a2 2 0 01-2-2V9a2 2 0 012-2h2"/>`),
	"arrow.triangle.branch": svg(`<path d="M6 20V12a4 4 0 0 1 4-4h8"/><path d="M14 4l4 4-4 4"/><path d="M6 9l-3 3 3 3"/>`),
	"doc.text":        svg(`<path d="M6 3h8l4 4v14H6z"/><path d="M14 3v4h4M9 12h6M9 16h6"/>`),
	"note.text":       svg(`<path d="M4 4h16v11l-5 5H4z"/><path d="M15 20v-5h5M8 9h8M8 13h5"/>`),
	"sparkles":        svg(`<path d="M11 3l1.8 5.2L18 10l-5.2 1.8L11 17l-1.8-5.2L4 10l5.2-1.8z"/><path d="M18 15l.8 2.2L21 18l-2.2.8L18 21l-.8-2.2L15 18l2.2-.8z"/>`),
	"server.rack":     svg(`<rect x="3" y="4" width="18" height="7" rx="1.5"/><rect x="3" y="13" width="18" height="7" rx="1.5"/><circle cx="7" cy="7.5" r="1"/><circle cx="7" cy="16.5" r="1"/><path d="M11 7.5h7M11 16.5h7"/>`),
	"display":         svg(`<rect x="3" y="4" width="18" height="13" rx="2"/><path d="M9 21h6M12 17v4"/>`),
	"laptopcomputer":  svg(`<rect x="5" y="4" width="14" height="11" rx="1.5"/><path d="M2 18h20l-2-3H4z"/>`),
	"no.such.symbol":  svg(`<rect x="3" y="3" width="18" height="18" rx="3" stroke-dasharray="3 3"/>`),
}

func svg(body string) *ui.SVG {
	return ui.MustParseSVG([]byte(`<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.8" stroke-linecap="round" stroke-linejoin="round">` + body + `</svg>`))
}

// fallbackFor returns the built-in drawing of name, or the dashed box.
func fallbackFor(name string) *ui.SVG {
	if s, ok := fallbackIcons[name]; ok {
		return s
	}
	return fallbackIcons["no.such.symbol"]
}
