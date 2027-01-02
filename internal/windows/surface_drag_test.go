//go:build windows && (amd64 || arm64 || 386)

package windows

import (
	"bytes"
	"encoding/binary"
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"syscall"
	"testing"
	"unicode/utf16"
	"unsafe"

	"github.com/egoist/mygo/internal/platform"
	"github.com/egoist/mygo/transfer"
)

func TestTransferDataUnicodeText(t *testing.T) {
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()
	dropOnce.Do(initDropTarget)

	const text = "中文 𠮷\n\n第二行\r\n\t😀\r末尾"
	const nativeText = "中文 𠮷\r\n\r\n第二行\r\n\t😀\r\n末尾"
	object := newTransferData(transfer.TextData(text), "", true, false)
	defer release(object)

	var want []byte
	for _, unit := range append(utf16.Encode([]rune(nativeText)), 0) {
		want = binary.LittleEndian.AppendUint16(want, unit)
	}
	if got, err := oleDataBytes(object, cfUnicodeText); err != nil || !bytes.Equal(got, want) {
		t.Fatalf("CF_UNICODETEXT = %x, %v, want %x", got, err, want)
	}
	format := uint16(registerClipboardFormat(string(transfer.Text)))
	if got, err := oleDataBytes(object, format); err != nil || string(got) != text {
		t.Fatalf("text/plain = %q, %v, want %q", got, err, text)
	}
}

func TestTransferDataStreamPosition(t *testing.T) {
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()
	dropOnce.Do(initDropTarget)

	format := uint16(registerClipboardFormat("application/vnd.mygo.stream-test"))
	for _, clipboard := range []bool{false, true} {
		for _, payload := range [][]byte{nil, {0, 1, 2, 0}, bytes.Repeat([]byte{1, 0}, 64<<10)} {
			checkTransferDataStream(t, format, clipboard, payload)
		}
	}
}

func checkTransferDataStream(t *testing.T, format uint16, clipboard bool, payload []byte) {
	t.Helper()
	data := transfer.New(transfer.NewItem(transfer.Bytes("application/vnd.mygo.stream-test", payload)))
	object := newTransferData(data, "", clipboard, false)
	defer release(object)
	f := nativeFormat(format)
	f.Tymed = tymedStream
	var medium stgMedium
	if hr := comCall(object, dataGetData, uintptr(unsafe.Pointer(&f)), uintptr(unsafe.Pointer(&medium))); failed(hr) {
		t.Fatal(hresultError("IDataObject::GetData", hr))
	}
	defer procReleaseStgMedium.Call(uintptr(unsafe.Pointer(&medium)))
	if medium.Tymed != tymedStream || medium.Handle == 0 {
		t.Fatalf("GetData returned an invalid stream: %+v", medium)
	}
	var position uint64
	if hr := streamSeek(medium.Handle, 0, streamSeekCur, &position); failed(hr) {
		t.Fatal(hresultError("IStream::Seek", hr))
	}
	if position != uint64(len(payload)) {
		t.Fatalf("clipboard=%t: GetData stream position %d, want payload length %d", clipboard, position, len(payload))
	}
	if got, err := readDragStream(medium.Handle); err != nil || !bytes.Equal(got, payload) {
		t.Fatalf("clipboard=%t: readDragStream returned %d bytes: %v; want %d", clipboard, len(got), err, len(payload))
	}
	if got, err := oleDataBytes(object, format); err != nil || !bytes.Equal(got, payload) {
		t.Fatalf("clipboard=%t: oleDataBytes returned %d bytes: %v; want %d", clipboard, len(got), err, len(payload))
	}
}

func TestTransferDataPrefersHGlobal(t *testing.T) {
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()
	dropOnce.Do(initDropTarget)

	for _, clipboard := range []bool{false, true} {
		data := transfer.New(transfer.NewItem(
			transfer.Bytes(transfer.HTML, []byte("<b>hi</b>")),
			transfer.Bytes(transfer.Text, []byte("hi")),
		))
		object := newTransferData(data, "", clipboard, false)
		defer release(object)

		var enum uintptr
		if hr := comCall(object, dataEnumFormatEtc, 1, uintptr(unsafe.Pointer(&enum))); hr != sOK {
			t.Fatalf("clipboard=%t: EnumFormatEtc: %#x", clipboard, hr)
		}
		wantEnum := uint32(tymedHGlobal | tymedStream)
		if clipboard {
			wantEnum = tymedHGlobal
		}
		for {
			var fe formatEtc
			if comCall(enum, 3, 1, uintptr(unsafe.Pointer(&fe)), 0) != sOK {
				break
			}
			if fe.Format == uint16(cfHTML) || fe.Format == cfUnicodeText {
				if fe.Tymed != wantEnum {
					release(enum)
					t.Fatalf("clipboard=%t: format %d enumerated tymed=%d, want %d", clipboard, fe.Format, fe.Tymed, wantEnum)
				}
			}
		}
		release(enum)

		for _, id := range []uint16{uint16(cfHTML), cfUnicodeText} {
			f := formatEtc{Format: id, Aspect: dvaspectContent, Index: -1, Tymed: tymedHGlobal | tymedStream}
			var m stgMedium
			if hr := comCall(object, dataGetData, uintptr(unsafe.Pointer(&f)), uintptr(unsafe.Pointer(&m))); hr != sOK {
				t.Fatalf("clipboard=%t: GetData(%d): %#x", clipboard, id, hr)
			}
			gotTymed := m.Tymed
			procReleaseStgMedium.Call(uintptr(unsafe.Pointer(&m)))
			if gotTymed != tymedHGlobal {
				t.Fatalf("clipboard=%t: GetData(%d, HGLOBAL|ISTREAM) returned tymed=%d, want %d", clipboard, id, gotTymed, tymedHGlobal)
			}
		}
	}
}

type failHDropObject struct {
	vtbl *[12]uintptr
}

type dragEventHandler struct {
	platform.WindowHandler
	over *platform.DataDragEvent
	drop *platform.DataDragEvent
}

func (h *dragEventHandler) SurfaceEvent(ev platform.SurfaceEvent) bool {
	switch ev.Kind {
	case platform.DataDragOver:
		h.over = ev.Drag
		if slices.Contains(ev.Drag.Offer.Formats, transfer.FileList) {
			ev.Drag.Formats = []transfer.Format{transfer.FileList}
			ev.Drag.Operation = transfer.Copy
			return true
		}
	case platform.DataDrop:
		h.drop = ev.Drag
		return true
	}
	return false
}

func TestOleOfferHoverFiles(t *testing.T) {
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()
	dropOnce.Do(initDropTarget)

	dir := t.TempDir()
	p1 := filepath.Join(dir, "my photo #1 %20.png")
	p2 := filepath.Join(dir, "note.txt")
	for _, p := range []string{p1, p2} {
		if err := os.WriteFile(p, []byte("x"), 0o600); err != nil {
			t.Fatal(err)
		}
	}

	paths := []string{p1, p2}
	obj := newTestDataObject(paths)
	defer release(obj)
	drag, _ := oleOffer(obj, dropEffectCopy, 0)
	if !drag.HasFiles || !slices.Equal(drag.Offer.Files, paths) {
		t.Fatalf("newTestDataObject oleOffer: HasFiles=%v Files=%#v; want true, %#v", drag.HasFiles, drag.Offer.Files, paths)
	}

	// In-process drag objects (dragDataObject) leave Offer.Files nil during
	// hover and never invoke a lazy FileList provider until drop.
	fileData, err := transfer.FileData(p1, p2)
	if err != nil {
		t.Fatal(err)
	}
	fileObj := newTransferData(fileData, "", false, false)
	defer release(fileObj)
	fileDrag, _ := oleOffer(fileObj, dropEffectCopy, 0)
	if !fileDrag.HasFiles || fileDrag.Offer.Files != nil {
		t.Fatalf("in-process FileData oleOffer: HasFiles=%v Files=%#v; want true, nil", fileDrag.HasFiles, fileDrag.Offer.Files)
	}

	fileBytes, err := fileData.Read(transfer.FileList)
	if err != nil {
		t.Fatal(err)
	}
	lazyCalls := 0
	lazyData := transfer.New(transfer.NewItem(transfer.Lazy(transfer.FileList, func() ([]byte, error) {
		lazyCalls++
		return fileBytes, nil
	})))
	lazyObj := newDragData(platform.DragRequest{Data: lazyData.Snapshot(), Operations: transfer.Copy})
	defer release(lazyObj)
	h := &dragEventHandler{}
	dt := &dropTarget{vtbl: &dropTargetVtbl, refs: 1, s: &surface{w: &window{h: h}}}
	defer dt.leave()
	dt.enter(lazyObj, dropEffectCopy, 0)
	effect := uint32(dropEffectCopy)
	dt.over(0, 0, 0, uintptr(unsafe.Pointer(&effect)))
	if lazyCalls != 0 {
		t.Fatalf("in-process DragEnter/DragOver invoked lazy FileList provider %d times; want 0", lazyCalls)
	}
	if h.over == nil || !h.over.HasFiles || h.over.Offer.Files != nil || effect != dropEffectCopy {
		t.Fatalf("in-process DragOver: HasFiles=%v Files=%#v effect=%d; want true, nil, %d", h.over != nil && h.over.HasFiles, h.over.Offer.Files, effect, dropEffectCopy)
	}
	dt.drop(lazyObj, 0, 0, 0, uintptr(unsafe.Pointer(&effect)))
	if lazyCalls != 1 {
		t.Fatalf("in-process Drop invoked lazy FileList provider %d times; want 1", lazyCalls)
	}
	if h.drop == nil || effect != dropEffectCopy {
		t.Fatalf("in-process Drop: drop=%+v effect=%d; want non-nil, %d", h.drop, effect, dropEffectCopy)
	}
	if gotFiles, err := h.drop.Data.Files(); err != nil || !slices.Equal(gotFiles, paths) {
		t.Fatalf("in-process Drop Files() = %#v, %v; want %#v", gotFiles, err, paths)
	}

	textObj := newTransferData(transfer.TextData("hello"), "", false, false)
	defer release(textObj)
	textDrag, _ := oleOffer(textObj, dropEffectCopy, 0)
	if textDrag.HasFiles || textDrag.Offer.Files != nil {
		t.Fatalf("TextData oleOffer: HasFiles=%v Files=%#v; want false, nil", textDrag.HasFiles, textDrag.Offer.Files)
	}

	// Simulated promised/unreadable CF_HDROP object: QueryGetData advertises
	// cfHDrop, while GetData returns eFail so Offer.Files remains nil.
	stub := syscall.NewCallback(func(this, a, b, c, d uintptr) uintptr { return eFail })
	vtbl := [12]uintptr{
		syscall.NewCallback(func(this, riid, out uintptr) uintptr { return eNoInterface }),
		syscall.NewCallback(func(this uintptr) uintptr { return 2 }),
		syscall.NewCallback(func(this uintptr) uintptr { return 1 }),
		syscall.NewCallback(func(this, fePtr, medPtr uintptr) uintptr { return eFail }), // GetData
		stub, // GetDataHere
		syscall.NewCallback(func(this, fePtr uintptr) uintptr { // QueryGetData
			fe := (*formatEtc)(native(fePtr))
			if fe.Format == cfHDrop && fe.Tymed&tymedHGlobal != 0 {
				return sOK
			}
			return eFail
		}),
		stub, stub,
		syscall.NewCallback(func(this, dir, out uintptr) uintptr { return eFail }), // EnumFormatEtc
		stub, stub, stub,
	}
	failObj := &failHDropObject{vtbl: &vtbl}
	failDrag, _ := oleOffer(uintptr(unsafe.Pointer(failObj)), dropEffectCopy, 0)
	runtime.KeepAlive(failObj)
	if !failDrag.HasFiles || failDrag.Offer.Files != nil {
		t.Fatalf("failing CF_HDROP oleOffer: HasFiles=%v Files=%#v; want true, nil", failDrag.HasFiles, failDrag.Offer.Files)
	}
}

func TestOleEffectAndMods(t *testing.T) {
	if got := oleEffect(dropEffectCopy, transfer.Move, true); got != dropEffectCopy {
		t.Fatalf("resolved Move with Copy-only source = %d; want Copy", got)
	}
	if got := oleEffect(dropEffectMove, transfer.Copy, true); got != dropEffectMove {
		t.Fatalf("resolved Copy with Move-only source = %d; want Move", got)
	}
	if got := oleEffect(dropEffectCopy, transfer.Move, false); got != dropEffectNone {
		t.Fatalf("external Move with Copy-only source = %d; want None", got)
	}
	if got := oleEffect(dropEffectCopy|dropEffectMove, transfer.Move, false); got != dropEffectMove {
		t.Fatalf("Move with Copy|Move source = %d; want Move", got)
	}
	if got := oleMods(4 | 8 | 32); got != platform.ModShift|platform.ModCtrl|platform.ModAlt {
		t.Fatalf("oleMods = %v; want Shift|Ctrl|Alt", got)
	}
}

func TestCopyDragImagePixelsUnpremultiplies(t *testing.T) {
	// 2x1 premultiplied BGRA:
	// pixel 0: fully transparent (stray RGB must become 0)
	// pixel 1: 50% alpha (b=64, g=32, r=128, a=128 -> 128, 64, 255, 128)
	// 2x2 test with opaque pixel and over-saturated clamp pixel.
	src := []byte{
		10, 20, 30, 0,
		64, 32, 128, 128,
		12, 34, 56, 255,
		200, 128, 64, 128,
	}
	dst := make([]byte, 2*2*4)
	copyDragImagePixels(dst, 2, 2, src, 2, 2, 1)
	want := []byte{
		0, 0, 0, 0,
		128, 64, 255, 128,
		12, 34, 56, 255,
		255, 255, 128, 128,
	}
	if !bytes.Equal(dst, want) {
		t.Fatalf("copyDragImagePixels = %v, want %v", dst, want)
	}
}

func TestDragDataObjectExtraMediums(t *testing.T) {
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()
	dropOnce.Do(initDropTarget)

	obj := newTransferData(transfer.TextData("hello"), "", false, false)
	defer release(obj)

	// TYMED_ISTREAM via SetData (owned=1) -> QueryGetData + GetData round-trip.
	streamFmt := uint16(registerClipboardFormat("application/vnd.mygo.extra-stream"))
	streamPayload := []byte("drag-context-stream")
	stm := memStream(streamPayload)
	if stm == 0 {
		t.Fatal("memStream returned 0")
	}
	feStream := formatEtc{Format: streamFmt, Aspect: dvaspectContent, Index: -1, Tymed: tymedStream}
	medStream := stgMedium{Tymed: tymedStream, Handle: stm}
	if hr := comCall(obj, dataSetData, uintptr(unsafe.Pointer(&feStream)), uintptr(unsafe.Pointer(&medStream)), 1); failed(hr) {
		release(stm)
		t.Fatal(hresultError("SetData(TYMED_ISTREAM)", hr))
	}
	if hr := comCall(obj, dataQueryGetData, uintptr(unsafe.Pointer(&feStream))); failed(hr) {
		t.Fatal(hresultError("QueryGetData(TYMED_ISTREAM)", hr))
	}
	var gotStream stgMedium
	if hr := comCall(obj, dataGetData, uintptr(unsafe.Pointer(&feStream)), uintptr(unsafe.Pointer(&gotStream))); failed(hr) {
		t.Fatal(hresultError("GetData(TYMED_ISTREAM)", hr))
	}
	defer procReleaseStgMedium.Call(uintptr(unsafe.Pointer(&gotStream)))
	if gotStream.Tymed != tymedStream || gotStream.Handle == 0 {
		t.Fatalf("GetData(TYMED_ISTREAM) returned %+v", gotStream)
	}
	if got, err := readDragStream(gotStream.Handle); err != nil || !bytes.Equal(got, streamPayload) {
		t.Fatalf("readDragStream = %q, %v; want %q", got, err, streamPayload)
	}
	// A second GetData gets an independent stream positioned at 0 even after
	// the first stream was read to EOF.
	var gotStream2 stgMedium
	if hr := comCall(obj, dataGetData, uintptr(unsafe.Pointer(&feStream)), uintptr(unsafe.Pointer(&gotStream2))); failed(hr) {
		t.Fatal(hresultError("GetData(TYMED_ISTREAM #2)", hr))
	}
	defer procReleaseStgMedium.Call(uintptr(unsafe.Pointer(&gotStream2)))
	buf := make([]byte, len(streamPayload)+8)
	var n uint32
	if hr := comCall(gotStream2.Handle, 3, uintptr(unsafe.Pointer(&buf[0])), uintptr(len(buf)), uintptr(unsafe.Pointer(&n))); failed(hr) {
		t.Fatal(hresultError("IStream::Read(#2)", hr))
	}
	if !bytes.Equal(buf[:n], streamPayload) {
		t.Fatalf("second GetData(TYMED_ISTREAM) read %q, want %q", buf[:n], streamPayload)
	}

	// TYMED_GDI via SetData (owned=0) -> QueryGetData + GetData returns a valid bitmap copy.
	bi := bitmapInfoHeader{Width: 2, Height: -2, Planes: 1, BitCount: 32}
	bi.Size = uint32(unsafe.Sizeof(bi))
	var bits uintptr
	bmp, _, _ := procCreateDIBSection.Call(0, uintptr(unsafe.Pointer(&bi)), 0, uintptr(unsafe.Pointer(&bits)), 0, 0)
	if bmp == 0 {
		t.Fatal("CreateDIBSection returned 0")
	}
	defer procDeleteObject.Call(bmp)
	gdiFmt := uint16(registerClipboardFormat("application/vnd.mygo.extra-gdi"))
	feGDI := formatEtc{Format: gdiFmt, Aspect: dvaspectContent, Index: -1, Tymed: tymedGDI}
	medGDI := stgMedium{Tymed: tymedGDI, Handle: bmp}
	if hr := comCall(obj, dataSetData, uintptr(unsafe.Pointer(&feGDI)), uintptr(unsafe.Pointer(&medGDI)), 0); failed(hr) {
		t.Fatal(hresultError("SetData(TYMED_GDI)", hr))
	}
	if hr := comCall(obj, dataQueryGetData, uintptr(unsafe.Pointer(&feGDI))); failed(hr) {
		t.Fatal(hresultError("QueryGetData(TYMED_GDI)", hr))
	}
	var gotGDI stgMedium
	if hr := comCall(obj, dataGetData, uintptr(unsafe.Pointer(&feGDI)), uintptr(unsafe.Pointer(&gotGDI))); failed(hr) {
		t.Fatal(hresultError("GetData(TYMED_GDI)", hr))
	}
	defer procReleaseStgMedium.Call(uintptr(unsafe.Pointer(&gotGDI)))
	if gotGDI.Tymed != tymedGDI || gotGDI.Handle == 0 {
		t.Fatalf("GetData(TYMED_GDI) returned %+v", gotGDI)
	}

	// EnumFormatEtc advertises the stored TYMED for extra formats.
	var enum uintptr
	if hr := comCall(obj, dataEnumFormatEtc, 1, uintptr(unsafe.Pointer(&enum))); hr != sOK {
		t.Fatal(hresultError("EnumFormatEtc", hr))
	}
	defer release(enum)
	gotTymed := map[uint16]uint32{}
	for {
		var fe formatEtc
		if comCall(enum, 3, 1, uintptr(unsafe.Pointer(&fe)), 0) != sOK {
			break
		}
		gotTymed[fe.Format] = fe.Tymed
	}
	if gotTymed[streamFmt] != tymedStream {
		t.Fatalf("EnumFormatEtc stream format tymed = %d, want %d", gotTymed[streamFmt], tymedStream)
	}
	if gotTymed[gdiFmt] != tymedGDI {
		t.Fatalf("EnumFormatEtc GDI format tymed = %d, want %d", gotTymed[gdiFmt], tymedGDI)
	}
}

func TestDragImageInitializesHelper(t *testing.T) {
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()
	dropOnce.Do(initDropTarget)

	helper := dragHelper(&iidIDragSourceHelper)
	if helper == 0 {
		t.Skip("CLSID_DragDropHelper unavailable")
	}
	release(helper)

	obj := newTransferData(transfer.TextData("tab"), "", false, false)
	defer release(obj)

	preview := bytes.Repeat([]byte{40, 80, 120, 255}, 16*8)
	s := &surface{w: &window{}}
	s.dragImage(platform.DragRequest{
		Preview: preview,
		Width:   16,
		Height:  8,
		HotX:    4,
		HotY:    4,
	}, obj)

	bitsFmt := uint16(registerClipboardFormat("DragImageBits"))
	fe := nativeFormat(bitsFmt)
	var med stgMedium
	if hr := comCall(obj, dataGetData, uintptr(unsafe.Pointer(&fe)), uintptr(unsafe.Pointer(&med))); failed(hr) {
		t.Fatalf("expected DragImageBits on IDataObject after dragImage: %v", hresultError("GetData(DragImageBits)", hr))
	}
	procReleaseStgMedium.Call(uintptr(unsafe.Pointer(&med)))
}
