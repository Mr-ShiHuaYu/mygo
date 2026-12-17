//go:build windows && (amd64 || arm64 || 386)

package windows

import (
	"slices"
	"strconv"
	"syscall"
	"unsafe"

	"github.com/egoist/mygo/internal/platform"
)

// The languages and regional formats of the user: the display languages
// of Settings > Time & language, and the regional formats, which may be
// another language's, as English Windows with the formats of China.

const muiLanguageName = 0x8 // MUI_LANGUAGE_NAME

// PreferredLanguages returns the user's display languages, in order
// (GetUserPreferredUILanguages), or the display language alone on a
// Windows that lists none.
func (a appController) PreferredLanguages() []string {
	if has(procGetUserPreferredUILanguages) {
		if langs := multiString(procGetUserPreferredUILanguages); len(langs) > 0 {
			return langs
		}
	}
	// Windows XP and later both have GetUserDefaultUILanguage. XP has no
	// LCIDToLocaleName, so build a BCP 47 tag from the LCID's ISO codes.
	if id, _, _ := procGetUserDefaultUILanguage.Call(); id != 0 {
		if has(procLCIDToLocaleName) {
			buf := make([]uint16, 85) // LOCALE_NAME_MAX_LENGTH
			if n, _, _ := procLCIDToLocaleName.Call(id, uintptr(unsafe.Pointer(&buf[0])), uintptr(len(buf)), 0); n > 0 {
				return []string{syscall.UTF16ToString(buf)}
			}
		}
		if tag := localeTagFromLCID(uint32(id)); tag != "" {
			return []string{tag}
		}
	}
	return nil
}

// The items of GetLocaleInfoW that name a language on Windows XP, where
// LOCALE_SNAME and LOCALE_NAME_USER_DEFAULT do not exist.
const (
	localeSISO639  = 0x59 // LOCALE_SISO639LANGNAME, "zh"
	localeSISO3166 = 0x5a // LOCALE_SISO3166CTRYNAME, "CN"
)

// localeTagFromLCID builds a BCP 47 tag, as "zh-CN", from a language ID
// using the two ISO codes Windows XP reads with GetLocaleInfoW.
func localeTagFromLCID(lcid uint32) string {
	lang := localeInfoW(lcid, localeSISO639)
	country := localeInfoW(lcid, localeSISO3166)
	switch {
	case lang != "" && country != "":
		return lang + "-" + country
	case lang != "":
		return lang
	}
	return ""
}

// localeInfoW reads one item of a language with GetLocaleInfoW.
func localeInfoW(lcid, item uint32) string {
	buf := make([]uint16, 128)
	n, _, _ := procGetLocaleInfoW.Call(uintptr(lcid), uintptr(item), uintptr(unsafe.Pointer(&buf[0])), uintptr(len(buf)))
	if n == 0 {
		return ""
	}
	return syscall.UTF16ToString(buf)
}

// multiString calls a function of the MUI that writes a list of language
// names, each ending in a NUL and the list in another, into a buffer it
// is first asked the size of.
func multiString(proc *syscall.LazyProc) []string {
	if !has(proc) {
		return nil
	}
	var count, size uint32
	if ok, _, _ := proc.Call(muiLanguageName, uintptr(unsafe.Pointer(&count)), 0, uintptr(unsafe.Pointer(&size))); ok == 0 || size == 0 {
		return nil
	}
	buf := make([]uint16, size)
	if ok, _, _ := proc.Call(muiLanguageName, uintptr(unsafe.Pointer(&count)), uintptr(unsafe.Pointer(&buf[0])), uintptr(unsafe.Pointer(&size))); ok == 0 {
		return nil
	}
	var out []string
	start := 0
	for i, c := range buf {
		if c == 0 {
			if i > start {
				out = append(out, syscall.UTF16ToString(buf[start:i]))
			}
			start = i + 1
		}
	}
	return out
}

// The items of GetLocaleInfoEx.
const (
	localeSName           = 0x5c
	localeSTimeFormat     = 0x1003
	localeIFirstDayOfWeek = 0x100c
)

// localeInfo returns an item of the user's regional formats, with the
// changes they made to them.
func localeInfo(item uint32) string {
	buf := make([]uint16, 128)
	if has(procGetLocaleInfoEx) {
		n, _, _ := procGetLocaleInfoEx.Call(0, uintptr(item), uintptr(unsafe.Pointer(&buf[0])), uintptr(len(buf))) // LOCALE_NAME_USER_DEFAULT
		if n > 0 {
			return syscall.UTF16ToString(buf[:n])
		}
	}
	// Windows XP has no GetLocaleInfoEx: read the item with GetLocaleInfoW
	// for the user's default language.
	if id, _, _ := procGetUserDefaultUILanguage.Call(); id != 0 {
		if s := localeInfoW(uint32(id), item); s != "" {
			return s
		}
	}
	return ""
}

// Region reads the user's regional formats: their locale, the first day of
// the week (0 for Monday to 6 for Sunday) and the time format.
func (a appController) Region() platform.Region {
	r := platform.Region{Locale: localeInfo(localeSName), FirstWeekday: -1}
	if d, err := strconv.Atoi(localeInfo(localeIFirstDayOfWeek)); err == nil && d >= 0 && d <= 6 {
		r.FirstWeekday = (d + 1) % 7
	}
	r.HourCycle = timeFormatCycle(localeInfo(localeSTimeFormat))
	return r
}

// timeFormatCycle returns the hour cycle of a Windows time format: 12 for
// h, 24 for H, 0 for none. Quoted text is not a field.
func timeFormatCycle(format string) int {
	quoted := false
	for _, c := range format {
		switch {
		case c == '\'':
			quoted = !quoted
		case quoted:
		case c == 'h':
			return 12
		case c == 'H':
			return 24
		}
	}
	return 0
}

// SavedLocale and SaveLocale leave the app's language to the core's file.
func (a appController) SavedLocale() (string, bool) { return "", false }
func (a appController) SaveLocale(string) bool      { return false }

// SetLanguages makes the app's languages the process's preferred display
// languages, which the system's own texts, as those of message boxes and
// file dialogs, are in where Windows has them, and the language of the
// WebView2 environment, which the first web view creates: one created
// already keeps its language, as WebView2 cannot change it.
func (a appController) SetLanguages(tags []string, _ bool) {
	if slices.Equal(tags, a.b.languages) {
		return
	}
	a.b.languages = slices.Clone(tags)
	a.b.dropMenuFonts()
	// SetProcessPreferredUILanguages is Vista and later; Windows XP has no
	// per-process display languages to set here.
	if !has(procSetProcessPreferredUILanguages) {
		return
	}
	var list []uint16
	for _, t := range tags {
		list = append(list, utf16z(t)...)
	}
	list = append(list, 0)
	var n uint32
	procSetProcessPreferredUILanguages.Call(muiLanguageName, uintptr(unsafe.Pointer(&list[0])), uintptr(unsafe.Pointer(&n)))
}
