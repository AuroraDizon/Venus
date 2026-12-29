package main

// The Go side of desk.c.

// #cgo CFLAGS: -O2
// #cgo LDFLAGS: -luser32 -lgdi32 -lshell32 -lwinmm -ladvapi32
// #include <stdlib.h>
// #include "desk.h"
import "C"

import (
	"math"
	"runtime"
	"unsafe"

	"golang.org/x/sys/windows"
)

type event struct{ kind, a, b int }

var events = make(chan event, 200)

//export deskEvent
func deskEvent(kind, a, b C.int) {
	select {
	case events <- event{int(kind), int(a), int(b)}:
	default:
	}
}

// deskRun handles Windows' messages until Venus should stop. It needs a thread for itself.
func deskRun()  { runtime.LockOSThread(); C.desk_run() }
func deskQuit() { C.desk_quit() }

func setHotkey(which int, k hotkey) bool {
	return C.desk_hotkey(C.int(which), C.int(k.Mods), C.int(k.Key)) != 0
}
func watchMouse(on bool)     { C.desk_watch(num(on)) }
func hideFloating(which int) { C.desk_hide(C.int(which)) }

const stay = math.MinInt32 // leave the floating window where it is

func showFloating(which, x, y int, p *paper) {
	C.desk_show(C.int(which), C.int(x), C.int(y), C.int(p.w), C.int(p.h), unsafe.Pointer(&p.px[0]))
}

func pointerSize() float64 { return float64(C.desk_pointer()) / 32 }

func dpiAt(x, y int) float64 { return float64(C.desk_dpi(C.int(x), C.int(y))) / 96 }

func workArea(x, y int) (l, t, r, b int) {
	var v [4]C.int
	C.desk_work(C.int(x), C.int(y), &v[0])
	return int(v[0]), int(v[1]), int(v[2]), int(v[3])
}

func cursor() (int, int) {
	var x, y C.int
	C.desk_cursor(&x, &y)
	return int(x), int(y)
}

func menuState(active, paused, button, login bool) {
	C.desk_menu_state(num(active), num(paused), num(button), num(login))
}

func balloon(title, text string) {
	t, x := wide(title), wide(text)
	C.desk_balloon(t, x)
	runtime.KeepAlive(t)
	runtime.KeepAlive(x)
}

func wide(s string) *C.wchar_t {
	p, err := windows.UTF16PtrFromString(s)
	if err != nil {
		p, _ = windows.UTF16PtrFromString("")
	}
	return (*C.wchar_t)(unsafe.Pointer(p))
}

func num(b bool) C.int {
	if b {
		return 1
	}
	return 0
}

func taken(p *C.wchar_t) string {
	if p == nil {
		return ""
	}
	defer C.free(unsafe.Pointer(p))
	return windows.UTF16PtrToString((*uint16)(unsafe.Pointer(p)))
}

func grab() string   { return taken(C.desk_grab()) }
func copied() string { return taken(C.desk_clip()) }

// ---- the sound

type output struct{ p *C.venus_out }

func openOutput(hz int) *output {
	if p := C.out_open(C.int(hz)); p != nil {
		return &output{p}
	}
	return nil
}

func (o *output) play(a []int16) bool {
	return C.out_write(o.p, (*C.short)(unsafe.Pointer(&a[0])), C.int(len(a))) != 0
}
func (o *output) place() int    { return int(C.out_place(o.p)) }
func (o *output) pause(on bool) { C.out_pause(o.p, num(on)) }
func (o *output) close()        { C.out_close(o.p) }

const (
	evReady  = C.EV_READY
	evHotkey = C.EV_HOTKEY
	evHere   = C.EV_HERE
	evMarked = C.EV_MARKED
	evAway   = C.EV_AWAY
	evClick  = C.EV_CLICK
	evMoved  = C.EV_MOVED
	evOpen   = C.EV_OPEN
	evMenu   = C.EV_MENU
	evScreen = C.EV_SCREEN

	floatButton = C.BUTTON
	floatBar    = C.BAR
	floatMark   = C.MARK

	menuOpen   = C.M_OPEN
	menuClip   = C.M_CLIP
	menuPause  = C.M_PAUSE
	menuStop   = C.M_STOP
	menuButton = C.M_BUTTON
	menuLogin  = C.M_LOGIN
	menuQuit   = C.M_QUIT
	menuMini   = C.M_MINI
)
