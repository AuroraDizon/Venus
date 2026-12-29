package main

// The reading as an MP3, made with Windows' own encoder (Media Foundation), as in Europa.

import (
	"cmp"
	"context"
	"errors"
	"math"
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
	"sync/atomic"
	"syscall"
	"unsafe"

	"golang.org/x/sys/windows"
)

var (
	mfplat      = windows.NewLazySystemDLL("mfplat.dll")
	mfreadwrite = windows.NewLazySystemDLL("mfreadwrite.dll")

	pMFStartup   = mfplat.NewProc("MFStartup")
	pMFMediaType = mfplat.NewProc("MFCreateMediaType")
	pMFSample    = mfplat.NewProc("MFCreateSample")
	pMFBuffer    = mfplat.NewProc("MFCreateMemoryBuffer")
	pSinkWriter  = mfreadwrite.NewProc("MFCreateSinkWriterFromURL")

	mfMajorType = guid{0x48eba18e, 0xf8c9, 0x4687, [8]byte{0xbf, 0x11, 0x0a, 0x74, 0xc9, 0xf9, 0x6a, 0x8f}}
	mfSubtype   = guid{0xf7e34c9a, 0x42e8, 0x4714, [8]byte{0xb7, 0x4b, 0xcb, 0x29, 0xd7, 0x2c, 0x35, 0xe5}}
	mfChannels  = guid{0x37e48bf5, 0x645e, 0x4c5b, [8]byte{0x89, 0xde, 0xad, 0xa9, 0xe2, 0x9b, 0x69, 0x6a}}
	mfRate      = guid{0x5faeeae7, 0x0290, 0x4c31, [8]byte{0x9e, 0x8a, 0xc5, 0x34, 0xf6, 0x8d, 0x9d, 0xba}}
	mfBits      = guid{0xf2deb57f, 0x40fa, 0x4764, [8]byte{0xaa, 0x33, 0xed, 0x4f, 0x2d, 0x1f, 0xf6, 0x69}}
	mfAlign     = guid{0x322de230, 0x9eeb, 0x43bd, [8]byte{0xab, 0x7a, 0xff, 0x41, 0x22, 0x51, 0x54, 0x1d}}
	mfPerSecond = guid{0x1aab75c8, 0xcfef, 0x451c, [8]byte{0xab, 0x95, 0xac, 0x03, 0x4b, 0x8e, 0x17, 0x31}}
	mfAudio     = guid{0x73647561, 0x0000, 0x0010, [8]byte{0x80, 0x00, 0x00, 0xaa, 0x00, 0x38, 0x9b, 0x71}}
	mfPCM       = guid{1, 0x0000, 0x0010, [8]byte{0x80, 0x00, 0x00, 0xaa, 0x00, 0x38, 0x9b, 0x71}}
	mfMP3       = guid{0x55, 0x0000, 0x0010, [8]byte{0x80, 0x00, 0x00, 0xaa, 0x00, 0x38, 0x9b, 0x71}}
)

var (
	heldAt atomic.Uint32
	held   [512]atomic.Pointer[byte]
)

// ptr gives the address of something to Windows. It's also written down for a while, so that Go neither
// moves nor clears it away during the call.
func ptr[T any](p *T) uintptr {
	held[heldAt.Add(1)%512].Store((*byte)(unsafe.Pointer(p)))
	return uintptr(unsafe.Pointer(p))
}

func mfBegin() error {
	pCoInitializeEx.Call(0, 0)
	if pMFStartup.Find() != nil {
		return errors.New("This Windows has no media features installed.")
	}
	if r, _, _ := pMFStartup.Call(0x20070, 1); int32(r) < 0 {
		return errors.New("Windows' media features didn't start.")
	}
	return nil
}

func pcmType(sub *guid, rate, ch, bits int) *com {
	var t *com
	pMFMediaType.Call(ptr(&t))
	t.call(24, ptr(&mfMajorType), ptr(&mfAudio)) // SetGUID
	t.call(24, ptr(&mfSubtype), ptr(sub))
	if rate != 0 {
		t.call(21, ptr(&mfChannels), uintptr(ch)) // SetUINT32
		t.call(21, ptr(&mfRate), uintptr(rate))
	}
	if bits != 0 {
		t.call(21, ptr(&mfBits), uintptr(bits))
		t.call(21, ptr(&mfAlign), uintptr(ch*bits/8))
		t.call(21, ptr(&mfPerSecond), uintptr(rate*ch*bits/8))
	}
	return t
}

type com struct{ vtbl *[64]uintptr }

//
//go:uintptrescapes
func (c *com) call(n int, args ...uintptr) bool { return c.result(n, args...) >= 0 }

//
//go:uintptrescapes
func (c *com) result(n int, args ...uintptr) int32 {
	r, _, _ := syscall.SyscallN(c.vtbl[n], append([]uintptr{uintptr(unsafe.Pointer(c))}, args...)...)
	return int32(r)
}
func (c *com) release() { c.call(2) }

const mp3Rate = 48000

var badMP3 = errors.New("Windows couldn’t make the sound file.")

type mp3 struct {
	sink   *com
	stream uint32
	at     int64
}

func newMP3(p string) (*mp3, error) {
	if err := mfBegin(); err != nil {
		return nil, err
	}
	w, err := windows.UTF16PtrFromString(p)
	if err != nil {
		return nil, err
	}
	var sink *com
	if r, _, _ := pSinkWriter.Call(ptr(w), 0, 0, ptr(&sink)); int32(r) < 0 || sink == nil {
		return nil, badMP3
	}
	made := pcmType(&mfMP3, mp3Rate, 1, 0)
	made.call(21, ptr(&mfPerSecond), 128000/8)
	plain := pcmType(&mfPCM, mp3Rate, 1, 16)
	var stream uint32
	ok := sink.call(3, ptr(made), ptr(&stream)) && sink.call(4, uintptr(stream), ptr(plain), 0) && sink.call(5)
	made.release()
	plain.release()
	if !ok {
		sink.release()
		return nil, badMP3
	}
	return &mp3{sink, stream, 0}, nil
}

func (m *mp3) write(a []int16) error {
	for len(a) > 0 {
		n := min(len(a), mp3Rate)
		if !m.some(a[:n]) {
			return badMP3
		}
		a = a[n:]
	}
	return nil
}

func (m *mp3) some(a []int16) bool {
	var buf, sample *com
	var to *int16
	size := len(a) * 2
	pMFBuffer.Call(uintptr(size), ptr(&buf))
	if buf == nil {
		return false
	}
	defer buf.release()
	pMFSample.Call(ptr(&sample))
	if sample == nil {
		return false
	}
	defer sample.release()
	if !buf.call(3, ptr(&to), 0, 0) {
		return false
	}
	copy(unsafe.Slice(to, len(a)), a)
	buf.call(4)
	buf.call(6, uintptr(size))
	sample.call(42, ptr(buf))
	start, end := m.at*1e7/mp3Rate, (m.at+int64(len(a)))*1e7/mp3Rate
	m.at += int64(len(a))
	sample.call(36, uintptr(start))
	sample.call(38, uintptr(end-start))
	return m.sink.call(6, uintptr(m.stream), ptr(sample))
}

// saveSound reads a text into an MP3, sentence by sentence. tell hears how far it is.
func saveSound(ctx context.Context, s *speaker, folder, text, voice string, speed float64, tell func(float64)) (string, error) {
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()
	l := split(text)
	if len(l) == 0 {
		return "", errors.New("There’s nothing to read in that.")
	}
	dir, err := os.MkdirTemp("", "venus-mp3-")
	if err != nil {
		return "", err
	}
	defer os.RemoveAll(dir)
	p := filepath.Join(dir, "sound.mp3")
	m, err := newMP3(p)
	if err != nil {
		return "", err
	}
	open := true
	defer func() {
		if open {
			m.sink.release()
		}
	}()
	for i, x := range l {
		a, hz := s.say(x.say, voice, speed, func() bool { return ctx.Err() != nil })
		if ctx.Err() != nil {
			return "", ctx.Err()
		}
		if hz == 0 {
			return "", errors.New("The voice couldn’t be started.")
		}
		if len(a) > 0 {
			if err := m.write(resample(trimmed(a, hz, x.rest/speed), hz)); err != nil {
				return "", err
			}
		}
		tell(float64(i+1) / float64(len(l)))
	}
	ok := m.sink.call(11) // Finalize
	m.sink.release()
	open = false
	if !ok {
		return "", badMP3
	}
	b, err := os.ReadFile(p)
	if err != nil {
		return "", err
	}
	return save(folder, strings.TrimSpace(text), "mp3", b)
}

// trimmed keeps the voice, and a rest after it, without the silences Kokoro leaves.
func trimmed(a []float32, hz int, rest float64) []float32 {
	from, to := voiced(a)
	b := append([]float32{}, a[max(0, from-hz*4/100):min(len(a), to+hz*6/100)]...)
	return append(b, make([]float32, int(rest*float64(hz)))...)
}

func resample(a []float32, hz int) []int16 {
	out := make([]int16, len(a)*mp3Rate/hz)
	at := func(i int) float64 { return float64(a[max(0, min(len(a)-1, i))]) }
	for i := range out {
		x := float64(i) * float64(hz) / mp3Rate
		k := int(x)
		f := x - float64(k)
		p0, p1, p2, p3 := at(k-1), at(k), at(k+1), at(k+2) // a smooth curve through four points
		v := p1 + .5*f*(p2-p0+f*(2*p0-5*p1+4*p2-p3+f*(3*(p1-p2)+p3-p0)))
		out[i] = int16(math.Max(-1, math.Min(1, v)) * 32767)
	}
	return out
}

// sounds lists the sound files Venus has saved, the newest first.
func sounds(folder string) []string {
	l, _ := os.ReadDir(folder)
	at := map[string]int64{}
	out := []string{}
	for _, e := range l {
		if i, err := e.Info(); err == nil && i.Mode().IsRegular() && strings.EqualFold(filepath.Ext(e.Name()), ".mp3") {
			out = append(out, e.Name())
			at[e.Name()] = i.ModTime().UnixNano()
		}
	}
	slices.SortFunc(out, func(a, b string) int { return cmp.Compare(at[b], at[a]) })
	return out
}
