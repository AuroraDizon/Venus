package main

// Reading from a place on a page, on to its end, and turning to the next one. book.c asks Windows for the text.

// #cgo LDFLAGS: -lole32 -loleaut32 -luuid
// #include <stdlib.h>
// #include "book.h"
import "C"

import (
	"runtime"
	"slices"
	"strings"
	"sync"
	"time"
	"unsafe"

	"golang.org/x/sys/windows"
)

type book struct {
	do   chan func()
	mu   sync.Mutex
	page page
	raw  []uint16
	job  int // the reading it belongs to
	rest string
}

func newBook() *book {
	b := &book{do: make(chan func(), 8)}
	go func() { // Windows wants all of this from one thread
		runtime.LockOSThread()
		for f := range b.do {
			f()
		}
	}()
	return b
}

func (b *book) run(f func()) {
	done := make(chan struct{})
	b.do <- func() { defer close(done); f() }
	<-done
}

func bookText() (raw []uint16, end int) {
	var p *C.wchar_t
	var cut C.int
	if C.book_text(&p, &cut) == 0 {
		return nil, 0
	}
	defer C.free(unsafe.Pointer(p))
	raw = windows.StringToUTF16(windows.UTF16PtrToString((*uint16)(unsafe.Pointer(p))))
	raw = raw[:len(raw)-1]
	if end = int(cut); end < 0 || end > len(raw) {
		end = len(raw)
	}
	return
}

// readHere begins at the word under a point of the screen.
func (a *App) readHere(x, y int) bool {
	if !a.voices.ready() {
		go a.openWindow()
		return true
	}
	b := a.book
	var p page
	var raw []uint16
	at, rest := 0, ""
	b.run(func() {
		if C.book_open(C.int(x), C.int(y)) == 0 {
			return
		}
		var end int
		raw, end = bookText()
		place := int(C.book_place(C.int(x), C.int(y)))
		if place < 0 || place >= end {
			raw = nil
			return
		}
		lo := place // from the beginning of its paragraph, so that the sentence is whole
		for lo > 0 && raw[lo-1] != '\n' {
			lo--
		}
		if s := lo - 2; s >= 0 && raw[s] >= 'A' && raw[s] <= 'Z' && (s == 0 || raw[s-1] == '\n') { // its big first letter
			lo = s
		}
		p = cleanPage(raw, lo, end)
		if C.book_can_turn() != 0 {
			p, rest = p.carry()
		}
		at = slices.IndexFunc(p.from, func(i int) bool { return i >= place })
	})
	if raw == nil || strings.TrimSpace(p.text) == "" || at < 0 {
		return false
	}
	return a.readPage(p, raw, rest, at)
}

func (a *App) readPage(p page, raw []uint16, rest string, at int) bool {
	if !a.player.readOn(p.text, at, func() { a.nextPage() }) {
		return false
	}
	n, j := a.player.state()
	a.book.mu.Lock()
	a.book.page, a.book.raw, a.book.rest, a.book.job = p, raw, rest, j.id
	a.book.mu.Unlock()
	a.tell(map[string]any{"k": "text", "job": j.id, "text": j.text, "inside": false, "now": n})
	a.markDue()
	return true
}

// nextPage is called when a page is read to its end.
func (a *App) nextPage() {
	b := a.book
	b.mu.Lock()
	old, rest, job := b.raw, b.rest, b.job
	b.mu.Unlock()
	mine := func() bool { n, _ := a.player.state(); return n.Active && n.Job == job }
	var raw []uint16
	var end int
	differs := func() bool { raw, end = bookText(); return raw != nil && !slices.Equal(raw, old) }
	found := false
	b.run(func() {
		if found = differs(); !found && C.book_can_turn() != 0 && mine() && C.book_turn() != 0 { // or it was turned by hand already
			for t := 0; t < 80 && !found && mine(); t++ {
				time.Sleep(100 * time.Millisecond)
				found = differs()
			}
		}
		for t := 0; found && t < 20; t++ { // until it stays the same for a moment
			was := raw
			time.Sleep(150 * time.Millisecond)
			if raw, end = bookText(); slices.Equal(raw, was) && end > commonLines(old, raw) {
				break
			}
		}
	})
	if !mine() {
		return
	}
	if !found || raw == nil {
		if rest != "" { // the last page: say what was kept for the next one
			b.mu.Lock()
			b.rest = ""
			b.mu.Unlock()
			if a.player.readOn(rest, 0, nil) {
				return
			}
		}
		a.player.end()
		return
	}
	p := cleanPage(raw, min(commonLines(old, raw), end), end).after(rest)
	rest = ""
	b.run(func() {
		if C.book_can_turn() != 0 {
			p, rest = p.carry()
		}
	})
	if !a.readPage(p, raw, rest, 0) { // a page with only a picture: go on
		b.mu.Lock()
		b.raw, b.rest = raw, rest
		b.mu.Unlock()
		a.nextPage()
	}
}

func (a *App) markDue() {
	select {
	case a.markNow <- struct{}{}:
	default:
	}
}

// drawMarks lays a color over the word on the page itself.
func (a *App) drawMarks() {
	shown := false
	hide := func() {
		if shown {
			hideFloating(floatMark)
			shown = false
		}
	}
	tick := time.NewTicker(350 * time.Millisecond) // the page may have been moved
	for {
		select {
		case <-a.markNow:
		case <-tick.C:
			if !shown {
				continue
			}
		}
		n, _ := a.player.state()
		b := a.book
		b.mu.Lock()
		p, job := b.page, b.job
		b.mu.Unlock()
		if !n.Active || n.Job != job || job == 0 || n.Waking || n.Word[0] >= n.Word[1] || n.Word[1] > len(p.from) || p.from[n.Word[0]] < 0 {
			hide()
			continue
		}
		from, to := p.from[n.Word[0]], p.from[n.Word[1]-1]+1
		var r [4]C.int
		ok := false
		if to > from && to-from < 200 {
			b.run(func() { ok = C.book_rect(C.int(from), C.int(to-from), &r[0]) != 0 })
		}
		if !ok || int(r[2]) > 3000 || int(r[3]) > 400 {
			hide()
			continue
		}
		grow := max(2, int(r[3])/6)
		showFloating(floatMark, int(r[0])-grow, int(r[1])-grow, drawMark(int(r[2])+2*grow, int(r[3])+2*grow, a.set.get().Paint[5]))
		shown = true
	}
}
