//go:build windows && (amd64 || arm64 || 386)

package windows

import (
	"encoding/binary"
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
	"sync"
	"syscall"
	"unicode"
	"unicode/utf16"
	"unsafe"

	"github.com/egoist/mygo/internal/platform"
)

type dialogs struct{ b *Backend }

var (
	clsidFileOpenDialog = guid("dc1c5a9c-e88a-4dde-a5a1-60f82a20aef7")
	iidIFileOpenDialog  = guid("d57c7288-d4ad-4768-be02-9d969532d960")
	clsidFileSaveDialog = guid("c0b4e2f3-ba21-4773-8dba-335ec946eb8b")
	iidIFileSaveDialog  = guid("84bccd23-5fde-4cdb-aea4-af64b83d78ab")
	iidIShellItem       = guid("43826d1e-e718-42ee-bc55-a1e261c37bfe")

	iidIFileDialogEvents = guid("973510db-7d7f-452b-8975-74a85828d354")
	iidIOleWindow        = guid("00000114-0000-0000-c000-000000000046")
	clsidShellLibrary    = guid("d9b3211d-e57f-4426-aaef-30a806add397")
	iidIShellLibrary     = guid("11a66efa-382e-451a-9234-1e0e12ef3085")
)

// IFileDialog (IModalWindow) and IFileOpenDialog vtable indices.
const (
	fdShow                = 3
	fdSetFileTypes        = 4
	fdAdvise              = 7
	fdUnadvise            = 8
	fdSetOptions          = 9
	fdGetOptions          = 10
	fdSetFolder           = 12
	fdSetFileName         = 15
	fdSetTitle            = 17
	fdSetOkButtonLabel    = 18
	fdSetFileNameLabel    = 19
	fdGetResult           = 20
	fdSetDefaultExtension = 22
	fodGetResults         = 27

	siGetDisplayName = 5
	siaGetCount      = 7
	siaGetItemAt     = 8

	oleWindowGetWindow     = 3 // IOleWindow::GetWindow
	slLoadLibraryFromItem  = 3 // IShellLibrary::LoadLibraryFromItem
	slGetDefaultSaveFolder = 9 // IShellLibrary::GetDefaultSaveFolder
	stgmRead               = 0
	dsftDetect             = 1

	fosOverwritePrompt  = 0x2
	fosPickFolders      = 0x20
	fosForceFileSystem  = 0x40
	fosAllowMultiselect = 0x200
	fosPathMustExist    = 0x800
	fosFileMustExist    = 0x1000
	fosForceShowHidden  = 0x10000000

	sigdnFileSysPath = 0x80058000
)

func ownerOf(pw platform.Window) uintptr {
	if w, ok := pw.(*window); ok && w != nil && !w.closed {
		return w.hwnd
	}
	return 0
}

func (d dialogs) ShowOpenDialog(parent platform.Window, o *platform.OpenDialogOptions, cb func([]string, error)) {
	dlg := createFileDialog(&clsidFileOpenDialog, &iidIFileOpenDialog)
	if dlg == 0 {
		// Windows XP and earlier have no IFileDialog: use the classic
		// common dialogs (comdlg32 / shell32) instead of giving up.
		if o.OpenDirectories {
			if dir, ok := legacyFolderDialog(ownerOf(parent), o); ok {
				cb([]string{dir}, nil)
			} else {
				cb(nil, nil)
			}
			return
		}
		if paths, ok := legacyOpenDialog(ownerOf(parent), o); ok {
			cb(paths, nil)
		} else {
			cb(nil, nil)
		}
		return
	}
	defer release(dlg)
	setupFileDialog(dlg, openDialogOptions(dialogOptions(dlg), o), o.Title, o.ButtonLabel, "", o.DefaultPath, o.Filters)
	unadvise := func() {}
	if o.OpenDirectories {
		unadvise = d.checkFolders(dlg)
	}
	hr := comCall(dlg, fdShow, ownerOf(parent))
	unadvise()
	if failed(hr) {
		cb(nil, nil) // canceled
		return
	}
	cb(fileSystemPaths(chosenPaths(dlg)), nil)
}

// chosenPaths returns the paths of the items chosen in an open dialog, ""
// for those that have none, as This PC; a library, as Documents, has the
// path of the folder it saves to. It works once the dialog closed and
// during OnFileOk.
func chosenPaths(dlg uintptr) []string {
	var items uintptr
	if failed(comCall(dlg, fodGetResults, uintptr(unsafe.Pointer(&items)))) || items == 0 {
		return nil
	}
	defer release(items)
	var n uint32
	comCall(items, siaGetCount, uintptr(unsafe.Pointer(&n)))
	var paths []string
	for i := uint32(0); i < n; i++ {
		var item uintptr
		if comCall(items, siaGetItemAt, uintptr(i), uintptr(unsafe.Pointer(&item))) == sOK {
			p := itemPath(item)
			if p == "" {
				p = libraryFolder(item)
			}
			paths = append(paths, p)
			release(item)
		}
	}
	return paths
}

// libraryFolder returns the path of the folder a library saves to, "" when
// item is not a library or that folder has no path.
func libraryFolder(item uintptr) string {
	lib, err := coCreate(clsidShellLibrary, iidIShellLibrary)
	if err != nil {
		return ""
	}
	defer release(lib)
	if failed(comCall(lib, slLoadLibraryFromItem, item, stgmRead)) {
		return ""
	}
	var folder uintptr
	if failed(comCall(lib, slGetDefaultSaveFolder, dsftDetect, uintptr(unsafe.Pointer(&iidIShellItem)), uintptr(unsafe.Pointer(&folder)))) || folder == 0 {
		return ""
	}
	defer release(folder)
	return itemPath(folder)
}

// refused reports whether a folder picker refuses the chosen paths
// (chosenPaths): those of items that are not folders of the file system,
// "", which it would close on without FOS_FORCEFILESYSTEM.
func refused(paths []string) bool { return slices.Contains(paths, "") }

// A folderCheck is the IFileDialogEvents of a folder picker. The picker
// leaves out FOS_FORCEFILESYSTEM (openDialogOptions), with which Windows
// refuses items that are not folders of the file system, as This PC, and
// stays open: the check refuses them instead, in OnFileOk, and says why
// in a message the picker owns. Its callbacks are created once, as for
// drop targets, and it stays in folderChecks until its last release.
// Main thread only.
type folderCheck struct {
	vtbl *[10]uintptr
	refs int32
	b    *Backend
	dlg  uintptr // the IFileOpenDialog, which holds the check while advised
}

var (
	folderCheckOnce sync.Once
	folderCheckVtbl [10]uintptr
	folderChecks    = map[uintptr]*folderCheck{}
)

func initFolderCheck() {
	// One callback per argument count: on 386 COM calls these through
	// stdcall, where the callback must pop exactly the arguments pushed.
	// Each method below includes its this pointer: OnFolderChange,
	// OnSelectionChange and OnTypeChange take this and the dialog (two
	// arguments); OnFolderChanging takes this, the dialog and the folder
	// (three). Sharing one callback of the wrong arity leaves words on
	// the stack and crashes the process as the folder picker opens.
	ok2 := syscall.NewCallback(func(this, a uintptr) uintptr { return sOK })
	ok3 := syscall.NewCallback(func(this, a, b uintptr) uintptr { return sOK })
	notImpl4 := syscall.NewCallback(func(this, a, b, c uintptr) uintptr { return eNotImpl })
	folderCheckVtbl = [10]uintptr{
		syscall.NewCallback(func(this, riid, out uintptr) uintptr {
			if iid := *(*GUID)(native(riid)); iid != iidIUnknown && iid != iidIFileDialogEvents {
				*(*uintptr)(native(out)) = 0
				return eNoInterface
			}
			*(*uintptr)(native(out)) = this
			folderChecks[this].refs++
			return sOK
		}),
		syscall.NewCallback(func(this uintptr) uintptr {
			c := folderChecks[this]
			c.refs++
			return uintptr(c.refs)
		}),
		syscall.NewCallback(func(this uintptr) uintptr {
			c := folderChecks[this]
			if c.refs--; c.refs == 0 {
				delete(folderChecks, this)
			}
			return uintptr(c.refs)
		}),
		// OnFileOk(dialog)
		syscall.NewCallback(func(this, dlg uintptr) uintptr { return folderChecks[this].fileOk(dlg) }),
		ok3,      // OnFolderChanging(dialog, folder)
		ok2,      // OnFolderChange(dialog)
		ok2,      // OnSelectionChange(dialog)
		notImpl4, // OnShareViolation(dialog, item, response): the default response
		ok2,      // OnTypeChange(dialog)
		notImpl4, // OnOverwrite(dialog, item, response): the default response
	}
}

// checkFolders makes the folder picker dlg refuse items that are not
// folders of the file system (folderCheck), and returns the function that
// stops it, to call once Show returned.
func (d dialogs) checkFolders(dlg uintptr) (unadvise func()) {
	folderCheckOnce.Do(initFolderCheck)
	c := &folderCheck{vtbl: &folderCheckVtbl, refs: 1, b: d.b, dlg: dlg}
	p := uintptr(unsafe.Pointer(c))
	folderChecks[p] = c
	defer release(p) // the dialog holds its own reference while advised
	var cookie uint32
	if failed(comCall(dlg, fdAdvise, p, uintptr(unsafe.Pointer(&cookie)))) {
		return func() {}
	}
	return func() { comCall(dlg, fdUnadvise, uintptr(cookie)) }
}

// fileOk answers OnFileOk: S_FALSE, which keeps the dialog open, when an
// item chosen is not a folder of the file system, after saying so in a
// message the dialog owns.
func (c *folderCheck) fileOk(dlg uintptr) uintptr {
	if !refused(chosenPaths(c.dlg)) {
		return sOK
	}
	var owner uintptr
	if w := queryInterface(dlg, &iidIOleWindow); w != 0 {
		comCall(w, oleWindowGetWindow, uintptr(unsafe.Pointer(&owner)))
		release(w)
	}
	tx := platform.CurrentTexts()
	c.b.messageBox(owner, &platform.MessageBoxOptions{Type: "warning", Message: tx.NotAFolder, Buttons: []string{tx.OK}})
	return sFalse
}

// openDialogOptions returns the options of an open dialog for o, from the
// dialog's own (current). A folder picker leaves out FOS_FORCEFILESYSTEM,
// also when it is a default: with it, leaving a folder without
// subfolders on a WSL share (\\wsl.localhost\...) freezes the dialog,
// and the app's window with it, for 25 s or more (#2024). Without it the
// dialog would close on an item that is not a folder of the file system,
// such as This PC: a folderCheck refuses those instead, and
// fileSystemPaths drops any left.
func openDialogOptions(current uint32, o *platform.OpenDialogOptions) uint32 {
	opts := current | fosPathMustExist
	if o.OpenDirectories {
		opts = opts&^fosForceFileSystem | fosPickFolders
	} else {
		opts |= fosForceFileSystem | fosFileMustExist
	}
	if o.Multiple {
		opts |= fosAllowMultiselect
	}
	if o.ShowHiddenFiles {
		opts |= fosForceShowHidden
	}
	return opts
}

// fileSystemPaths keeps the chosen items' paths, leaving out the items
// with none ("" from chosenPaths), and is nil when none remain, as when
// the dialog is canceled.
func fileSystemPaths(paths []string) []string {
	var out []string
	for _, p := range paths {
		if p != "" {
			out = append(out, p)
		}
	}
	return out
}

func (d dialogs) ShowSaveDialog(parent platform.Window, o *platform.SaveDialogOptions, cb func(string, error)) {
	dlg := createFileDialog(&clsidFileSaveDialog, &iidIFileSaveDialog)
	if dlg == 0 {
		// Windows XP and earlier: classic comdlg32 save dialog.
		if path, ok := legacySaveDialog(ownerOf(parent), o); ok {
			cb(path, nil)
		} else {
			cb("", nil)
		}
		return
	}
	defer release(dlg)
	opts := uint32(fosForceFileSystem | fosOverwritePrompt | fosPathMustExist)
	if o.ShowHiddenFiles {
		opts |= fosForceShowHidden
	}
	if ext := setupFileDialog(dlg, dialogOptions(dlg)|opts, o.Title, o.ButtonLabel, o.NameFieldLabel, o.DefaultPath, o.Filters); ext != "" {
		comCall(dlg, fdSetDefaultExtension, uintptr(unsafe.Pointer(u16(ext))))
	}
	if failed(comCall(dlg, fdShow, ownerOf(parent))) {
		cb("", nil)
		return
	}
	var item uintptr
	if failed(comCall(dlg, fdGetResult, uintptr(unsafe.Pointer(&item)))) || item == 0 {
		cb("", nil)
		return
	}
	defer release(item)
	cb(itemPath(item), nil)
}

func createFileDialog(clsid, iid *GUID) uintptr {
	var dlg uintptr
	hr, _, _ := procCoCreateInstance.Call(uintptr(unsafe.Pointer(clsid)), 0, clsctxInprocServer, uintptr(unsafe.Pointer(iid)), uintptr(unsafe.Pointer(&dlg)))
	if failed(hr) {
		return 0
	}
	return dlg
}

// dialogOptions returns the options a dialog has, its defaults until set.
func dialogOptions(dlg uintptr) uint32 {
	var opts uint32
	comCall(dlg, fdGetOptions, uintptr(unsafe.Pointer(&opts)))
	return opts
}

// setupFileDialog sets a dialog's options (all of them: start from
// dialogOptions), its labels, folder and filters. It returns the default
// extension for the initial filter, without a leading dot.
func setupFileDialog(dlg uintptr, opts uint32, title, button, nameLabel, defaultPath string, filters []platform.FileFilter) string {
	comCall(dlg, fdSetOptions, uintptr(opts))
	if title != "" {
		comCall(dlg, fdSetTitle, uintptr(unsafe.Pointer(u16(title))))
	}
	if button != "" {
		comCall(dlg, fdSetOkButtonLabel, uintptr(unsafe.Pointer(u16(strings.ReplaceAll(button, "_", "")))))
	}
	if nameLabel != "" {
		comCall(dlg, fdSetFileNameLabel, uintptr(unsafe.Pointer(u16(nameLabel))))
	}
	if defaultPath != "" {
		dir, name := defaultPath, ""
		if st, err := os.Stat(defaultPath); err != nil || !st.IsDir() {
			dir, name = filepath.Dir(defaultPath), filepath.Base(defaultPath)
		}
		var folder uintptr
		if has(procSHCreateItemFromParsingName) {
			if r, _, _ := procSHCreateItemFromParsingName.Call(uintptr(unsafe.Pointer(u16(dir))), 0, uintptr(unsafe.Pointer(&iidIShellItem)), uintptr(unsafe.Pointer(&folder))); !failed(r) && folder != 0 {
				comCall(dlg, fdSetFolder, folder)
				release(folder)
			}
		}
		if name != "" {
			comCall(dlg, fdSetFileName, uintptr(unsafe.Pointer(u16(name))))
		}
	}
	specs, ext := fileDialogFilters(filters)
	if len(specs) > 0 {
		comCall(dlg, fdSetFileTypes, uintptr(len(specs)), uintptr(unsafe.Pointer(&specs[0])))
	}
	return ext
}

// COMDLG_FILTERSPEC {pszName, pszSpec} pairs; the strings stay alive in
// specs until SetFileTypes returns.
type filterSpec struct{ Name, Spec *uint16 }

func fileDialogFilters(filters []platform.FileFilter) (specs []filterSpec, defaultExt string) {
	var types *mimeTypes
	for _, f := range filters {
		var patterns []string
		for _, e := range f.Extensions {
			switch e {
			case "*", "*.*":
				patterns = append(patterns, "*.*")
			default:
				if ext := strings.TrimPrefix(strings.TrimPrefix(e, "*."), "."); ext != "" {
					patterns = append(patterns, "*."+ext)
				}
			}
		}
		if len(f.MIMETypes) > 0 && types == nil {
			types = readMIMETypes()
		}
		for _, m := range f.MIMETypes {
			for _, e := range types.extensions(m) {
				if p := "*" + e; !slices.Contains(patterns, p) {
					patterns = append(patterns, p)
				}
			}
		}
		if len(patterns) == 0 {
			continue
		}
		if len(specs) == 0 && !slices.Contains(patterns, "*.*") {
			for _, p := range patterns {
				if ext := strings.TrimPrefix(p, "*."); ext != "" && !strings.ContainsAny(ext, "*?") {
					defaultExt = ext
					break
				}
			}
		}
		specs = append(specs, filterSpec{u16(f.Name), u16(strings.Join(patterns, ";"))})
	}
	return specs, defaultExt
}

func itemPath(item uintptr) string {
	var p uintptr
	if failed(comCall(item, siGetDisplayName, sigdnFileSysPath, uintptr(unsafe.Pointer(&p)))) {
		return ""
	}
	return takeWstr(p)
}

func (d dialogs) ShowMessageBox(parent platform.Window, o *platform.MessageBoxOptions, cb func(platform.MessageBoxResult, error)) {
	res, err := d.b.showMessageBox(ownerOf(parent), o)
	cb(res, err)
}

var (
	taskDialogOnce   sync.Once
	taskDialogProc   uintptr
	taskDialogLoader = func() uintptr {
		taskDialogOnce.Do(func() { taskDialogProc = commonControl("TaskDialogIndirect") })
		return taskDialogProc
	}
	messageBoxW = func(owner uintptr, text, title string, style uintptr) int {
		r, _, _ := procMessageBoxW.Call(owner, uintptr(unsafe.Pointer(u16(text))), uintptr(unsafe.Pointer(u16(title))), style)
		return int(r)
	}
)

// Task dialog constants (commctrl.h).
const (
	tdfAllowDialogCancellation  = 0x0008
	tdfVerificationFlagChecked  = 0x0100
	tdfPositionRelativeToWindow = 0x1000
	tdfSizeToContent            = 0x01000000
	tdWarningIcon               = 0xFFFF
	tdErrorIcon                 = 0xFFFE
	tdInformationIcon           = 0xFFFD
	firstButtonID               = 100
)

// messageBox shows a task dialog, or a plain message box where task
// dialogs are unavailable, and blocks until it is answered.
func (b *Backend) messageBox(owner uintptr, o *platform.MessageBoxOptions) platform.MessageBoxResult {
	res, _ := b.showMessageBox(owner, o)
	return res
}

func (b *Backend) showMessageBox(owner uintptr, o *platform.MessageBoxOptions) (platform.MessageBoxResult, error) {
	buttons := o.Buttons
	if len(buttons) == 0 {
		buttons = []string{platform.CurrentTexts().OK}
	}
	title := o.Title
	if title == "" {
		title = b.name
	}
	proc := taskDialogLoader()
	if proc == 0 {
		return legacyMessageBox(owner, title, o, buttons)
	}
	message, detail := o.Message, o.Detail
	// Keep every string alive until TaskDialogIndirect returns.
	strs := []*uint16{u16(title), u16(message), u16(detail)}
	var icon uintptr
	switch o.Type {
	case "warning":
		icon = tdWarningIcon
	case "error":
		icon = tdErrorIcon
	case "info", "question":
		icon = tdInformationIcon
	}

	// TASKDIALOG_BUTTON and TASKDIALOGCONFIG are packed (pshpack1.h), so
	// they are laid out by hand. Pointers are as wide as the process, not
	// always 8 bytes: the 386 build runs this code too, where the struct
	// is 96 bytes and each button 8 bytes (on 64-bit, 160 and 12).
	le := binary.LittleEndian
	ptrSize := int(unsafe.Sizeof(uintptr(0)))
	btnSize := 4 + ptrSize
	btns := make([]byte, btnSize*len(buttons))
	for i, label := range taskDialogButtonLabels(buttons) {
		s := u16(label)
		strs = append(strs, s)
		le.PutUint32(btns[btnSize*i:], uint32(firstButtonID+i))
		b := btns[btnSize*i+4:]
		if ptrSize == 8 {
			le.PutUint64(b, uint64(uintptr(unsafe.Pointer(s))))
		} else {
			le.PutUint32(b, uint32(uintptr(unsafe.Pointer(s))))
		}
	}
	var verification *uint16
	if o.CheckboxLabel != "" {
		verification = u16(o.CheckboxLabel)
	}
	flags := uint32(tdfAllowDialogCancellation | tdfSizeToContent)
	if owner != 0 {
		flags |= tdfPositionRelativeToWindow
	}
	if o.CheckboxChecked {
		flags |= tdfVerificationFlagChecked
	}
	const intFields, ptrFields = 8, 16 // TASKDIALOGCONFIG's UINTs and pointers
	cfgSize := intFields*4 + ptrFields*ptrSize
	cfg := make([]byte, cfgSize)
	off := 0
	put32 := func(v uint32) { le.PutUint32(cfg[off:], v); off += 4 }
	putPtr := func(v uintptr) {
		if ptrSize == 8 {
			le.PutUint64(cfg[off:], uint64(v))
			off += 8
		} else {
			le.PutUint32(cfg[off:], uint32(v))
			off += 4
		}
	}
	put32(uint32(cfgSize))                   // cbSize
	putPtr(owner)                            // hwndParent
	putPtr(instance())                       // hInstance
	put32(flags)                             // dwFlags
	put32(0)                                 // dwCommonButtons
	putPtr(uintptr(unsafe.Pointer(strs[0]))) // pszWindowTitle
	putPtr(icon)                             // pszMainIcon
	putPtr(uintptr(unsafe.Pointer(strs[1]))) // pszMainInstruction
	if detail != "" {                        // pszContent
		putPtr(uintptr(unsafe.Pointer(strs[2])))
	} else {
		putPtr(0)
	}
	put32(uint32(len(buttons)))                // cButtons
	putPtr(uintptr(unsafe.Pointer(&btns[0])))  // pButtons
	put32(uint32(firstButtonID + o.DefaultID)) // nDefaultButton
	put32(0)                                   // cRadioButtons
	putPtr(0)                                  // pRadioButtons
	put32(0)                                   // nDefaultRadioButton
	if verification != nil {                   // pszVerificationText
		putPtr(uintptr(unsafe.Pointer(verification)))
	} else {
		putPtr(0)
	}
	putPtr(0) // pszExpandedInformation
	putPtr(0) // pszExpandedControlText
	putPtr(0) // pszCollapsedControlText
	putPtr(0) // pszFooterIcon
	putPtr(0) // pszFooter
	putPtr(0) // pfCallback
	putPtr(0) // lpCallbackData
	put32(0)  // cxWidth
	if off != cfgSize {
		panic("mygo: TASKDIALOGCONFIG layout mismatch")
	}

	var pressed, radio int32
	var checked int32
	r := taskDialogIndirect(proc, uintptr(unsafe.Pointer(&cfg[0])), uintptr(unsafe.Pointer(&pressed)), uintptr(unsafe.Pointer(&radio)), uintptr(unsafe.Pointer(&checked)))
	runtime.KeepAlive(strs)
	runtime.KeepAlive(btns)
	runtime.KeepAlive(verification)
	res := platform.MessageBoxResult{Response: o.CancelID, CheckboxChecked: checked != 0}
	if !failed(r) && pressed >= firstButtonID && int(pressed-firstButtonID) < len(buttons) {
		res.Response = int(pressed - firstButtonID)
	}
	return res, nil
}

// taskDialogButtonLabels gives Windows dialog buttons unique mnemonic keys.
// Existing mnemonic ampersands and doubled literal ampersands stay as they
// are; a duplicate existing mnemonic is reassigned as if none was given.
func taskDialogButtonLabels(labels []string) []string {
	out := slices.Clone(labels)
	used := make(map[rune]bool)
	indices := make([]int, len(out))
	for i := range indices {
		indices[i] = -1
	}
	for i, label := range out {
		for _, at := range mnemonicPositions(label) {
			key := mnemonicKey([]rune(label)[at+1])
			if !used[key] {
				indices[i] = at
				used[key] = true
				break
			}
		}
	}
	for i, label := range out {
		runes := normalizedMnemonics(label, indices[i])
		if indices[i] >= 0 {
			out[i] = string(runes)
			continue
		}
		out[i] = string(runes)
		for j, r := range runes {
			if r == '&' && j+1 < len(runes) && runes[j+1] == '&' {
				continue
			}
			key := mnemonicKey(r)
			if (unicode.IsLetter(r) || unicode.IsDigit(r)) && !used[key] {
				used[key] = true
				out[i] = string(slices.Concat(runes[:j], []rune{'&'}, runes[j:]))
				break
			}
		}
		if _, ok := mnemonicKeyOf(out[i]); !ok {
			for _, key := range "1234567890" {
				if !used[key] {
					used[key] = true
					out[i] += " (&" + string(key) + ")"
					break
				}
			}
		}
	}
	return out
}

func mnemonicPositions(s string) []int {
	runes := []rune(s)
	var positions []int
	for i := 0; i+1 < len(runes); i++ {
		if runes[i] != '&' {
			continue
		}
		next := runes[i+1]
		if next == '&' {
			i++
			continue
		}
		if unicode.IsLetter(next) || unicode.IsDigit(next) {
			positions = append(positions, i)
		}
	}
	return positions
}

func normalizedMnemonics(s string, keep int) []rune {
	src := []rune(s)
	out := make([]rune, 0, len(src))
	for i := 0; i < len(src); i++ {
		if src[i] == '&' {
			if i+1 < len(src) {
				if src[i+1] == '&' {
					out = append(out, '&', '&')
					i++
					continue
				}
				if unicode.IsLetter(src[i+1]) || unicode.IsDigit(src[i+1]) {
					if i == keep {
						out = append(out, '&')
					}
					out = append(out, src[i+1])
					i++
					continue
				}
			}
			// Escape stray ampersands (e.g. "Save & Quit" or trailing "&") so
			// Windows renders them literally instead of treating them as mnemonics.
			out = append(out, '&', '&')
			continue
		}
		out = append(out, src[i])
	}
	return out
}

func mnemonicKeyOf(s string) (rune, bool) {
	positions := mnemonicPositions(s)
	if len(positions) == 0 {
		return 0, false
	}
	runes := []rune(s)
	return mnemonicKey(runes[positions[0]+1]), true
}

func mnemonicKey(r rune) rune {
	key := r
	for next := unicode.SimpleFold(r); next != r; next = unicode.SimpleFold(next) {
		key = min(key, next)
	}
	return key
}

// taskDialogIndirect calls TaskDialogIndirect. The dialog runs a modal loop
// that dispatches messages to Go, which can grow and move the goroutine's
// stack, so the config and the results it writes at the end must live on
// the heap (go:uintptrescapes).
//
//go:uintptrescapes
func taskDialogIndirect(proc, cfg, pressed, radio, checked uintptr) uintptr {
	r, _, _ := syscall.SyscallN(proc, cfg, pressed, radio, checked)
	return r
}

var (
	comdlg32                   = systemDLL("comdlg32.dll")
	legacyGetOpenFileNameW     = comdlg32.NewProc("GetOpenFileNameW")
	legacyGetSaveFileNameW     = comdlg32.NewProc("GetSaveFileNameW")
	legacySHBrowseForFolderW   = shell32.NewProc("SHBrowseForFolderW")
	legacySHGetPathFromIDListW = shell32.NewProc("SHGetPathFromIDListW")
)

// Windows common dialog flags (commdlg.h).
const (
	ofnReadOnly         = 0x00000001
	ofnOverwritePrompt  = 0x00000002
	ofnNoChangeDir      = 0x00000008
	ofnHideReadOnly     = 0x00000004
	ofnAllowMultiSelect = 0x00000200
	ofnPathMustExist    = 0x00000800
	ofnFileMustExist    = 0x00001000
	ofnExplorer         = 0x00080000

	bifReturnOnlyFSDirs = 0x00000001
	bifEditBox          = 0x00000010
	bifNewDialogStyle   = 0x00000040
	bffmInitialized     = 1
	bffmSetSelectionW   = 0x0400 + 103
)

// openFileNameW is OPENFILENAMEW (commdlg.h). Its size and pointer width
// follow the process: 88 bytes on 386, 152 bytes on 64-bit. The layout below
// lets Go's alignment produce both.
type openFileNameW struct {
	lStructSize       uint32
	hwndOwner         uintptr
	hInstance         uintptr
	lpstrFilter       *uint16
	lpstrCustomFilter *uint16
	nMaxCustFilter    uint32
	nFilterIndex      uint32
	lpstrFile         *uint16
	nMaxFile          uint32
	lpstrFileTitle    *uint16
	nMaxFileTitle     uint32
	lpstrInitialDir   *uint16
	lpstrTitle        *uint16
	flags             uint32
	nFileOffset       uint16
	nFileExtension    uint16
	lpstrDefExt       *uint16
	lCustData         uintptr
	lpfnHook          uintptr
	lpTemplateName    *uint16
	pvReserved        uintptr
	dwReserved        uint32
	flagsEx           uint32
}

// openFileNameSize returns the cbSize of the OPENFILENAMEW Windows expects.
// The structure grew with pvReserved, dwReserved and flagsEx in Vista;
// Windows XP's OPENFILENAMEW ends after lpTemplateName, 12 bytes shorter on
// 32-bit and 16 on 64-bit.
func openFileNameSize() uint32 {
	size := uint32(unsafe.Sizeof(openFileNameW{}))
	if windowsXP() {
		size -= uint32(unsafe.Sizeof(uintptr(0))) + 8
	}
	return size
}

// browseInfoW is BROWSEINFOW (shlobj.h).
type browseInfoW struct {
	hwndOwner      uintptr
	pidlRoot       uintptr
	pszDisplayName *uint16
	lpszTitle      *uint16
	ulFlags        uint32
	lpfn           uintptr
	lParam         uintptr
	iImage         int32
}

// legacyFilterSpec builds the double-NUL terminated filter string of the
// classic common dialogs and returns the default extension of the first
// filter.
func legacyFilterSpec(filters []platform.FileFilter) (spec []uint16, defExt string) {
	add := func(name string, patterns []string) {
		spec = append(spec, utf16.Encode([]rune(name))...)
		spec = append(spec, 0)
		spec = append(spec, utf16.Encode([]rune(strings.Join(patterns, ";")))...)
		spec = append(spec, 0)
	}
	for _, f := range filters {
		var patterns []string
		for _, e := range f.Extensions {
			if e == "*" {
				patterns = append(patterns, "*.*")
			} else {
				patterns = append(patterns, "*."+strings.TrimPrefix(e, "."))
			}
		}
		if defExt == "" {
			for _, e := range f.Extensions {
				if e != "*" {
					defExt = strings.TrimPrefix(e, ".")
					break
				}
			}
		}
		if len(patterns) > 0 {
			add(f.Name, patterns)
		}
	}
	if len(spec) == 0 {
		add("所有文件", []string{"*.*"})
	}
	spec = append(spec, 0)
	return spec, defExt
}

// legacyOpenDialog shows GetOpenFileNameW, the open dialog of Windows XP
// and earlier. It returns nil, false when canceled.
func legacyOpenDialog(owner uintptr, o *platform.OpenDialogOptions) ([]string, bool) {
	spec, _ := legacyFilterSpec(o.Filters)
	buf := make([]uint16, 32768)
	var initialDir []uint16
	if o.DefaultPath != "" {
		if st, err := os.Stat(o.DefaultPath); err == nil && st.IsDir() {
			initialDir = utf16z(o.DefaultPath)
		} else {
			if dir := filepath.Dir(o.DefaultPath); dir != "." && dir != "" {
				initialDir = utf16z(dir)
			}
			if name := filepath.Base(o.DefaultPath); name != "." && name != string(filepath.Separator) && name != "" {
				copy(buf, utf16.Encode([]rune(name)))
			}
		}
	}
	title := utf16z(o.Title)
	ofn := openFileNameW{
		lStructSize: openFileNameSize(),
		hwndOwner:   owner,
		hInstance:   instance(),
		lpstrFilter: &spec[0],
		lpstrFile:   &buf[0],
		nMaxFile:    uint32(len(buf)),
		flags: ofnPathMustExist | ofnFileMustExist | ofnNoChangeDir |
			ofnHideReadOnly | ofnExplorer,
	}
	if o.Multiple {
		ofn.flags |= ofnAllowMultiSelect
	}
	if title[0] != 0 {
		ofn.lpstrTitle = &title[0]
	}
	if len(initialDir) > 0 {
		ofn.lpstrInitialDir = &initialDir[0]
	}
	r, _, _ := legacyGetOpenFileNameW.Call(uintptr(unsafe.Pointer(&ofn)))
	runtime.KeepAlive(spec)
	runtime.KeepAlive(buf)
	runtime.KeepAlive(initialDir)
	runtime.KeepAlive(title)
	runtime.KeepAlive(&ofn)
	if r == 0 {
		return nil, false
	}
	return parseLegacyOpenPaths(buf), true
}

// parseLegacyOpenPaths reads the OPENFILENAME buffer: one full path for a
// single selection, or the directory followed by file names for several.
func parseLegacyOpenPaths(buf []uint16) []string {
	var parts []string
	for i := 0; i < len(buf); {
		start := i
		for i < len(buf) && buf[i] != 0 {
			i++
		}
		if i == start {
			break
		}
		parts = append(parts, syscall.UTF16ToString(buf[start:i]))
		i++
	}
	if len(parts) == 0 {
		return nil
	}
	if len(parts) == 1 {
		return parts
	}
	dir := parts[0]
	out := make([]string, 0, len(parts)-1)
	for _, name := range parts[1:] {
		out = append(out, filepath.Join(dir, name))
	}
	return out
}

// legacySaveDialog shows GetSaveFileNameW, the save dialog of Windows XP
// and earlier. It returns "", false when canceled.
func legacySaveDialog(owner uintptr, o *platform.SaveDialogOptions) (string, bool) {
	spec, defExt := legacyFilterSpec(o.Filters)
	buf := make([]uint16, 32768)
	var initialDir []uint16
	if o.DefaultPath != "" {
		if st, err := os.Stat(o.DefaultPath); err == nil && st.IsDir() {
			initialDir = utf16z(o.DefaultPath)
		} else {
			if dir := filepath.Dir(o.DefaultPath); dir != "." && dir != "" {
				initialDir = utf16z(dir)
			}
			if name := filepath.Base(o.DefaultPath); name != "." && name != string(filepath.Separator) && name != "" {
				copy(buf, utf16.Encode([]rune(name)))
			}
		}
	}
	title := utf16z(o.Title)
	var defExtW []uint16
	if defExt != "" {
		defExtW = utf16z(defExt)
	}
	ofn := openFileNameW{
		lStructSize: openFileNameSize(),
		hwndOwner:   owner,
		hInstance:   instance(),
		lpstrFilter: &spec[0],
		lpstrFile:   &buf[0],
		nMaxFile:    uint32(len(buf)),
		flags: ofnPathMustExist | ofnOverwritePrompt | ofnNoChangeDir |
			ofnHideReadOnly | ofnExplorer,
	}
	if title[0] != 0 {
		ofn.lpstrTitle = &title[0]
	}
	if len(initialDir) > 0 {
		ofn.lpstrInitialDir = &initialDir[0]
	}
	if len(defExtW) > 0 {
		ofn.lpstrDefExt = &defExtW[0]
	}
	r, _, _ := legacyGetSaveFileNameW.Call(uintptr(unsafe.Pointer(&ofn)))
	runtime.KeepAlive(spec)
	runtime.KeepAlive(buf)
	runtime.KeepAlive(initialDir)
	runtime.KeepAlive(title)
	runtime.KeepAlive(defExtW)
	runtime.KeepAlive(&ofn)
	if r == 0 {
		return "", false
	}
	return syscall.UTF16ToString(buf), true
}

var (
	browseCallbackOnce sync.Once
	browseCallbackProc uintptr
)

// legacyFolderDialog shows SHBrowseForFolderW, the folder picker of Windows
// XP and earlier. It returns "", false when canceled.
func legacyFolderDialog(owner uintptr, o *platform.OpenDialogOptions) (string, bool) {
	browseCallbackOnce.Do(func() {
		browseCallbackProc = syscall.NewCallback(func(hwnd, msg, lparam, lpdata uintptr) uintptr {
			if msg == bffmInitialized && lpdata != 0 {
				procSendMessageW.Call(hwnd, uintptr(bffmSetSelectionW), 1, lpdata)
			}
			return 0
		})
	})
	display := make([]uint16, 260)
	title := utf16z(o.Title)
	info := browseInfoW{
		hwndOwner:      owner,
		pszDisplayName: &display[0],
		ulFlags:        bifReturnOnlyFSDirs | bifEditBox | bifNewDialogStyle,
		lpfn:           browseCallbackProc,
	}
	if title[0] != 0 {
		info.lpszTitle = &title[0]
	}
	var initialDir []uint16
	if o.DefaultPath != "" {
		dir := o.DefaultPath
		if st, err := os.Stat(dir); err != nil || !st.IsDir() {
			dir = filepath.Dir(dir)
		}
		if dir != "" && dir != "." {
			initialDir = utf16z(dir)
			info.lParam = uintptr(unsafe.Pointer(&initialDir[0]))
		}
	}
	pidl, _, _ := legacySHBrowseForFolderW.Call(uintptr(unsafe.Pointer(&info)))
	runtime.KeepAlive(display)
	runtime.KeepAlive(title)
	runtime.KeepAlive(initialDir)
	runtime.KeepAlive(&info)
	if pidl == 0 {
		return "", false
	}
	defer procCoTaskMemFree.Call(pidl)
	if r, _, _ := legacySHGetPathFromIDListW.Call(pidl, uintptr(unsafe.Pointer(&display[0]))); r == 0 {
		return "", false
	}
	return syscall.UTF16ToString(display), true
}

func legacyMessageBox(owner uintptr, title string, o *platform.MessageBoxOptions, buttons []string) (platform.MessageBoxResult, error) {
	if !legacyMessageBoxSupported(o, buttons) {
		return platform.MessageBoxResult{Response: o.CancelID}, platform.ErrUnsupported
	}
	const (
		mbOK                       = 0x0
		mbIconError, mbIconWarning = 0x10, 0x30
		mbIconInformation          = 0x40
	)
	style := uintptr(mbOK)
	switch o.Type {
	case "error":
		style |= mbIconError
	case "warning":
		style |= mbIconWarning
	case "info", "question":
		style |= mbIconInformation
	}
	text := o.Message
	if o.Detail != "" {
		text += "\n\n" + o.Detail
	}
	messageBoxW(owner, text, title, style)
	return platform.MessageBoxResult{Response: 0}, nil
}

func legacyMessageBoxSupported(o *platform.MessageBoxOptions, buttons []string) bool {
	return len(buttons) == 1 &&
		buttons[0] == platform.CurrentTexts().OK &&
		o.DefaultID == 0 &&
		o.CancelID == 0 &&
		o.CheckboxLabel == "" &&
		!o.CheckboxChecked &&
		len(o.DestructiveIDs) == 0
}
