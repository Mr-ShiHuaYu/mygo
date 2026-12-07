//go:build windows

package audio

import (
	"errors"
	"fmt"
	"sync"
	"syscall"
	"time"
	"unsafe"
)

// waveOut is the output Windows had before WASAPI: winmm.dll's queue of
// buffers, played by the mixer without COM. Windows XP and earlier have only
// this, so the WASAPI device falls back to it where that one cannot open.
//
// The device keeps a ring of buffers, all queued at once; the driver returns
// each as it drains, which is what write waits for.

var (
	winmm              = syscall.NewLazyDLL("winmm.dll")
	procWaveOutOpen    = winmm.NewProc("waveOutOpen")
	procWaveOutPrepare = winmm.NewProc("waveOutPrepareHeader")
	procWaveOutWrite   = winmm.NewProc("waveOutWrite")
	procWaveOutReset   = winmm.NewProc("waveOutReset")
	procWaveOutClose   = winmm.NewProc("waveOutClose")
	procWaveOutUnprep  = winmm.NewProc("waveOutUnprepareHeader")
)

const (
	waveMapper          = 0xFFFFFFFF      // WAVE_MAPPER, the default output
	waveFormatPCM       = 1               // WAVE_FORMAT_PCM
	waveHeaderDone      = 0x00000001      // WHDR_DONE
	waveOutBuffers      = 4               // buffers in the ring
	waveOutBufferFrames = sampleRate / 20 // 50 ms: two frames of the pace
	// waveErrNoDevice is MMSYSERR_NODRIVER: no waveOut device to open.
	waveErrNoDevice = 6
)

// waveFormat echoes WAVEFORMATEX, which waveOutOpen takes by pointer. It is
// 18 bytes, and a Go struct of the same fields would be padded to 20, so the
// fields go into a fixed array and are written at their offsets.
type waveFormat [18]byte

// newWaveFormat builds the WAVEFORMATEX for sampleRate, channels and bits.
func newWaveFormat(sampleRate, channels, bits int) waveFormat {
	var f waveFormat
	blockAlign := channels * bits / 8
	le16 := func(o int, v uint16) { f[o] = byte(v); f[o+1] = byte(v >> 8) }
	le32 := func(o int, v uint32) {
		f[o] = byte(v)
		f[o+1] = byte(v >> 8)
		f[o+2] = byte(v >> 16)
		f[o+3] = byte(v >> 24)
	}
	le16(0, waveFormatPCM)                 // wFormatTag
	le16(2, uint16(channels))              // nChannels
	le32(4, uint32(sampleRate))            // nSamplesPerSec
	le32(8, uint32(sampleRate*blockAlign)) // nAvgBytesPerSec
	le16(12, uint16(blockAlign))           // nBlockAlign
	le16(14, uint16(bits))                 // wBitsPerSample
	le16(16, 0)                            // cbSize, nothing after it
	return f
}

// waveHeader echoes WAVEHDR, which the driver fills in as it plays.
type waveHeader struct {
	data          uintptr
	bufferLength  uint32
	bytesRecorded uint32
	user          uintptr
	flags         uint32
	loops         uint32
	next          uintptr
	reserved      uintptr
}

// waveOutDevice plays through winmm's waveOut.
type waveOutDevice struct {
	handle uintptr
	// data holds each buffer's bytes, which the driver reads until it
	// reports the header done; headers says which are free.
	data    [][]byte
	headers []waveHeader
	mu      sync.Mutex
}

// openWaveOut opens the default waveform output at the package's rate and
// channel count, as 16-bit PCM: what a driver of that age takes without
// asking.
func openWaveOut(ahead time.Duration) (device, int, error) {
	if err := winmm.Load(); err != nil {
		return nil, 0, errUnsupported
	}
	d := &waveOutDevice{}
	f := newWaveFormat(sampleRate, channels, 16)
	r, _, _ := procWaveOutOpen.Call(uintptr(unsafe.Pointer(&d.handle)), waveMapper,
		uintptr(unsafe.Pointer(&f)), 0, 0, 0)
	if r != 0 {
		if r == waveErrNoDevice {
			return nil, 0, errUnsupported
		}
		return nil, 0, fmt.Errorf("audio: waveOutOpen failed (MMSYSERR %d)", r)
	}
	// The ring: every buffer prepared, so that the driver has work while the
	// mixer fills the next. A buffer is done until it is queued.
	for i := 0; i < waveOutBuffers; i++ {
		d.data = append(d.data, make([]byte, waveOutBufferFrames*channels*2))
		d.headers = append(d.headers, waveHeader{})
	}
	for i := range d.headers {
		h := &d.headers[i]
		h.data = uintptr(unsafe.Pointer(&d.data[i][0]))
		h.bufferLength = uint32(len(d.data[i]))
		if r, _, _ := procWaveOutPrepare.Call(d.handle, uintptr(unsafe.Pointer(h)), unsafe.Sizeof(*h)); r != 0 {
			d.close()
			return nil, 0, fmt.Errorf("audio: waveOutPrepareHeader failed (MMSYSERR %d)", r)
		}
		// Prepare leaves the flags alone; mark every buffer free at the
		// start, since none has been queued yet.
		h.flags |= waveHeaderDone
	}
	return d, waveOutBufferFrames, nil
}

// write queues samples, waiting for a buffer to drain where none is free.
// The samples are stereo float32, which the driver takes as 16-bit PCM.
//
// It returns once the samples are queued, not once they are heard: the ring
// is what keeps the driver fed, and free blocks when it is full, which is
// the wait the output's loop expects of a device.
func (d *waveOutDevice) write(samples []float32) error {
	d.mu.Lock()
	defer d.mu.Unlock()
	for len(samples) > 0 {
		h := d.free()
		if h < 0 {
			return errors.New("audio: no waveOut buffer freed")
		}
		// Fill the free buffer with as much of samples as it holds.
		buf := d.data[h]
		n := len(buf) / (channels * 2)
		if n > len(samples)/channels {
			n = len(samples) / channels
		}
		for i := 0; i < n*channels; i++ {
			// A float32 outside [-1,1] would wrap the int16, so clamp.
			v := samples[i]
			if v > 1 {
				v = 1
			} else if v < -1 {
				v = -1
			}
			s := int16(v * 32767)
			buf[i*2] = byte(s)
			buf[i*2+1] = byte(s >> 8)
		}
		samples = samples[n*channels:]
		hh := &d.headers[h]
		hh.bufferLength = uint32(n * channels * 2)
		hh.flags &^= waveHeaderDone
		if r, _, _ := procWaveOutWrite.Call(d.handle, uintptr(unsafe.Pointer(hh)), unsafe.Sizeof(*hh)); r != 0 {
			return fmt.Errorf("audio: waveOutWrite failed (MMSYSERR %d)", r)
		}
	}
	return nil
}

// free waits for a buffer of the ring to come back, and returns its index.
func (d *waveOutDevice) free() int {
	deadline := time.Now().Add(time.Second)
	for {
		for i := range d.headers {
			if d.headers[i].flags&waveHeaderDone != 0 {
				return i
			}
		}
		if time.Now().After(deadline) {
			return -1
		}
		// The driver sets WHDR_DONE from its own thread: sleep rather than
		// spin, because a 50 ms buffer is longer than any poll gap.
		time.Sleep(time.Millisecond)
	}
}

func (d *waveOutDevice) close() {
	if d.handle != 0 {
		procWaveOutReset.Call(d.handle)
		for i := range d.headers {
			procWaveOutUnprep.Call(d.handle, uintptr(unsafe.Pointer(&d.headers[i])), unsafe.Sizeof(d.headers[i]))
		}
		procWaveOutClose.Call(d.handle)
		d.handle = 0
	}
}
