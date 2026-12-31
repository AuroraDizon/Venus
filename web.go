package main

// What ties it together: what happens on the desktop, and what Venus's window asks for. The window
// talks to a small web server only this computer can reach, only with the key handed to it.

import (
	"bytes"
	"context"
	"crypto/rand"
	"crypto/subtle"
	"embed"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"net/http"
	"path"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"time"
	"unicode/utf16"
)

//go:embed web
var webFS embed.FS

type App struct {
	port     int
	token    string
	profile  string
	voices   *models
	player   *player
	set      *keeper
	pinned   atomic.Bool // the small player stays, also when nothing is read
	draft    string      // what was in the window when it became small
	shelf    *shelf      // the texts kept in Venus
	docs     string      // where files are saved
	saved    string      // the last one
	saving   context.CancelFunc
	shortcut bool // Windows gave us the shortcut
	here     bool // and the one for reading from the pointer
	book     *book
	markNow  chan struct{}

	mu      sync.Mutex
	tickets map[string]time.Time
	windows map[chan []byte]bool

	barMu  sync.Mutex
	last   string // what the bar shows
	barDue chan struct{}
	marked chan struct{} // closes the button after a while
}

func newID(n int) string { b := make([]byte, n); rand.Read(b); return hex.EncodeToString(b) }

func newApp(dir, voiceDir, pallas, profile string) *App {
	a := &App{token: newID(24), profile: profile, voices: &models{dir: voiceDir, other: pallas, files: sayFiles}, set: openSettings(filepath.Join(dir, "settings.json")), shelf: openShelf(filepath.Join(dir, "saved")),
		tickets: map[string]time.Time{}, windows: map[chan []byte]bool{}, barDue: make(chan struct{}, 1), markNow: make(chan struct{}, 1), book: newBook()}
	a.player = newPlayer(&speaker{m: a.voices}, func() (string, float64) { s := a.set.get(); return s.Voice, s.Speed }, func(n now) {
		a.tell(n)
		a.markDue()
		select {
		case a.barDue <- struct{}{}:
		default:
		}
	})
	if !a.voices.ready() && a.voices.canBorrow() {
		go a.voices.fetch(a.tellState)
	}
	return a
}

// ---- the desktop

func (a *App) listen() {
	go a.drawBars()
	go a.drawMarks()
	for e := range events {
		switch e.kind {
		case evReady:
			s := a.set.get()
			ok, here := setHotkey(0, s.Hotkey), setHotkey(1, s.Here)
			a.mu.Lock()
			a.shortcut, a.here = ok, here
			a.mu.Unlock()
			watchMouse(s.Button)
			a.menu()
			a.tellState()
		case evHotkey:
			hideFloating(floatButton)
			a.readMarked(true, e.a, e.b)
		case evHere:
			a.hideButton()
			if !a.readHere(e.a, e.b) {
				balloon("Venus finds no text there", "Put the pointer on a word of the page, then press "+a.set.get().Here.Name+". Some books are shown as pictures, and those it can’t read.")
			}
		case evMarked:
			a.showButton(e.a, e.b)
		case evAway:
			a.hideButton()
		case evClick:
			if e.a == floatButton {
				a.hideButton()
				a.readMarked(false, 0, 0)
				continue
			}
			if a.set.get().Small { // the planet alone: back to the small player
				a.set.change(func(s *settings) { s.Small = false })
				a.redraw()
				continue
			}
			x, y := cursor()
			k := dpiAt(x, y)
			switch barPart(float64(e.b&0xffff)/k, float64(e.b>>16)/k) {
			case "open":
				a.pinned.Store(false)
				a.redraw()
				go a.openWindow()
			case "small":
				a.set.change(func(s *settings) { s.Small = true })
				a.redraw()
			case "back":
				a.player.skip(-1)
			case "next":
				a.player.skip(1)
			case "toggle":
				a.playPause()
			case "close":
				a.pinned.Store(false)
				a.player.end()
				a.redraw()
			case "speed":
				a.nextSpeed()
			case "save":
				if n, j := a.player.state(); j != nil && n.Active {
					if _, err := a.shelf.keep("", j.text); err != nil {
						balloon("Venus couldn’t save it", err.Error())
					}
					a.redraw()
					a.tellShelf()
				}
			}
		case evMoved:
			a.set.change(func(s *settings) { s.Bar = &[2]int{e.a, e.b} })
		case evScreen: // the screens changed: the old place may be gone
			a.set.change(func(s *settings) { s.Bar = nil })
			a.redraw()
		case evOpen:
			go a.openWindow()
		case evMenu:
			switch e.a {
			case menuOpen:
				go a.openWindow()
			case menuMini:
				a.mini("")
			case menuClip:
				if t := copied(); !a.start(t, 0, false) {
					balloon("Nothing to read", "Copy some text first, with Ctrl and C.")
				}
			case menuPause:
				a.player.toggle()
			case menuStop:
				a.player.end()
			case menuButton:
				a.set.change(func(s *settings) { s.Button = !s.Button })
				watchMouse(a.set.get().Button)
			case menuLogin:
				atLogin(!startsAtLogin())
			case menuQuit:
				deskQuit()
			}
			a.menu()
			a.tellState()
		}
	}
}

// playPause also begins again, when nothing is being read.
func (a *App) playPause() {
	n, j := a.player.state()
	a.mu.Lock()
	draft := a.draft
	a.mu.Unlock()
	switch {
	case n.Active:
		a.player.toggle()
	case draft != "":
		a.start(draft, 0, true)
	case j != nil:
		a.start(j.text, 0, j.inside)
	default:
		balloon("Nothing to read yet", "Highlight some text, then press "+a.set.get().Hotkey.Name+".")
	}
}

// mini makes the window small: the player floats above everything instead.
func (a *App) mini(draft string) {
	a.mu.Lock()
	a.draft = strings.TrimSpace(tidy(draft))
	a.mu.Unlock()
	a.pinned.Store(true)
	a.set.change(func(s *settings) { s.Small = false })
	a.redraw()
	minimizeWindows()
}

func (a *App) menu() {
	n, _ := a.player.state()
	menuState(n.Active, n.Paused, a.set.get().Button, startsAtLogin())
}

// nextSpeed goes through the speeds most people use.
func (a *App) nextSpeed() {
	l := []float64{1, 1.2, 1.5, 1.75, 2, 2.5, .8}
	a.set.change(func(s *settings) {
		for i, v := range l[:len(l)-1] {
			if s.Speed >= v-.001 && s.Speed < l[(i+1)%len(l)] || i == len(l)-2 && s.Speed >= v-.001 {
				s.Speed = l[i+1]
				return
			}
		}
		s.Speed = 1
	})
	a.player.again()
	a.redraw()
	a.tellState()
}

func (a *App) start(text string, from int, inside bool) bool {
	text = tidy(text)
	if len(text) > mostText {
		text = tidy(text[:mostText])
	}
	if !a.voices.ready() {
		if strings.TrimSpace(text) != "" {
			go a.openWindow()
			return true
		}
		return false
	}
	if !a.player.read(text, from, inside) {
		return false
	}
	n, j := a.player.state()
	a.tell(map[string]any{"k": "text", "job": j.id, "text": j.text, "inside": inside, "now": n})
	return true
}

// readMarked reads what is highlighted in the program in front. The shortcut also stops and goes
// on, when the same text is still highlighted or nothing is.
func (a *App) readMarked(toggles bool, x, y int) {
	t := tidy(grab())
	n, j := a.player.state()
	if n.Active && toggles && (strings.TrimSpace(t) == "" || t == j.text) {
		a.player.toggle()
		return
	}
	if strings.TrimSpace(t) == "" && toggles && a.readHere(x, y) { // nothing highlighted: from the pointer on
		return
	}
	if !a.start(t, 0, false) {
		balloon("Nothing is highlighted", "Highlight some text first. If this program doesn’t let Venus see it, copy it, then choose “Read what I copied” here.")
	}
}

// buttonPlace puts the button to the right above the pointer, which reaches down and to the right and would hide it.
func buttonPlace(x, y, w int, dpi, size float64, l, t, r, b int) (int, int) {
	at, up := x+int(12*dpi), y-w-int(12*dpi)
	if at+w > r {
		at = x - w - int(12*dpi)
	}
	if up < t {
		up = y + int(34*dpi*size)
	}
	return max(l, min(at, r-w)), max(t, min(up, b-w))
}

func (a *App) showButton(x, y int) {
	if !a.set.get().Button {
		return
	}
	dpi, size := dpiAt(x, y), pointerSize()
	p := drawButton(dpi*min(1.7, 1+(size-1)*.28), a.set.get().Paint) // larger for those who like a large pointer
	l, t, r, b := workArea(x, y)
	at, up := buttonPlace(x, y, p.w, dpi, size, l, t, r, b)
	showFloating(floatButton, at, up, p)
	c := make(chan struct{})
	a.mu.Lock()
	if a.marked != nil {
		close(a.marked)
	}
	a.marked = c
	a.mu.Unlock()
	go func() {
		select {
		case <-c:
		case <-time.After(8 * time.Second):
			hideFloating(floatButton)
		}
	}()
}

func (a *App) hideButton() {
	a.mu.Lock()
	if a.marked != nil {
		close(a.marked)
		a.marked = nil
	}
	a.mu.Unlock()
	hideFloating(floatButton)
}

func (a *App) redraw() {
	a.barMu.Lock()
	a.last = ""
	a.barMu.Unlock()
	select {
	case a.barDue <- struct{}{}:
	default:
	}
}

// drawBars keeps the small player up to date: while something from another program is read, and in mini mode.
func (a *App) drawBars() {
	shown, wasActive, wasSmall := false, false, false
	saved, savedJob := false, 0
	var base *paper
	baseKey := ""
	var units []uint16 // the text, counted as places are
	unitsJob := 0
	for range a.barDue {
		n, j := a.player.state()
		if n.Active != wasActive {
			wasActive = n.Active
			a.menu()
		}
		if n.Err != "" && !n.Active && !n.inside {
			balloon("Venus stopped", n.Err)
		}
		if pin := a.pinned.Load(); !pin && (!n.Active || n.inside) {
			if shown {
				hideFloating(floatBar)
				shown = false
			}
			continue
		}
		s := a.set.get()
		a.barMu.Lock()
		if a.last == "" || savedJob != n.Job {
			saved, savedJob = j != nil && a.shelf.has(j.text), n.Job
		}
		what := fmt.Sprint(saved, n.Active, n.Job, n.Paused, n.Waking, int(n.Part*180), s.Speed, s.Small, n.Word, n.Piece)
		same := what == a.last && shown
		again := a.last == ""
		a.last = what
		a.barMu.Unlock()
		if same {
			continue
		}
		x, y := cursor()
		if s.Bar != nil {
			x, y = s.Bar[0], s.Bar[1]
		}
		k := dpiAt(x, y)
		if key := fmt.Sprint(k, saved, n.Active, n.Paused, n.Waking, int(n.Part*180), s.Speed, s.Small, s.Paint); again || base == nil || key != baseKey {
			baseKey = key
			if s.Small {
				base = drawDot(k, n, s.Paint)
			} else {
				base = drawBar(k, n, s.Speed, saved, s.Paint)
			}
		}
		p := base
		if !s.Small {
			p = &paper{base.w, base.h, base.k, append([]byte{}, base.px...)}
			line, from, to := "Highlight text, then press "+s.Hotkey.Name, 0, 0
			if j != nil && n.Active {
				if unitsJob != j.id {
					units, unitsJob = utf16.Encode([]rune(j.text)), j.id
				}
				if a, b := n.Piece[0], n.Piece[1]; a >= 0 && b <= len(units) && a <= n.Word[0] && n.Word[1] <= b && n.Word[0] <= n.Word[1] {
					u := func(x, y int) string { return string(utf16.Decode(units[x:y])) }
					before, word := u(a, n.Word[0]), u(n.Word[0], n.Word[1])
					line, from, to = before+word+u(n.Word[1], b), len(before), len(before)+len(word)
				}
			}
			p.words(line, from, to, s.Paint)
		}
		if !shown || s.Small != wasSmall {
			l, t, r, b := workArea(x, y)
			if s.Bar == nil {
				x, y = (l+r-p.w)/2, b-p.h-int(14*k)
			}
			showFloating(floatBar, max(l, min(x, r-p.w)), max(t, min(y, b-p.h)), p)
		} else {
			showFloating(floatBar, stay, 0, p)
		}
		shown, wasSmall = true, s.Small
		time.Sleep(40 * time.Millisecond)
	}
}

// ---- the window

type state struct {
	K        string   `json:"k"`
	Voices   string   `json:"voices"` // "need", "getting" or "ready"
	Have     int64    `json:"have"`
	Total    int64    `json:"total"`
	Err      string   `json:"err,omitempty"`
	Set      settings `json:"set"`
	Shortcut bool     `json:"shortcut"`
	Here     bool     `json:"hereok"`
	Login    bool     `json:"login"`
	Version  string   `json:"version"`
}

func (a *App) state() state {
	getting, have, err := a.voices.state()
	v := "need"
	if getting {
		v = "getting"
	} else if a.voices.ready() {
		v = "ready"
	}
	a.mu.Lock()
	defer a.mu.Unlock()
	return state{"state", v, have, a.voices.total(), err, a.set.get(), a.shortcut, a.here, startsAtLogin(), appVersion}
}

func (a *App) tellState() { a.tell(a.state()) }

// tell sends a line to every window. A window that stopped listening misses it rather than hold things up.
func (a *App) tell(v any) {
	b, _ := json.Marshal(v)
	a.mu.Lock()
	defer a.mu.Unlock()
	for c := range a.windows {
		select {
		case c <- b:
		default:
		}
	}
}

// ping asks the Venus that's running to show itself.
func (s session) ping() bool {
	req, _ := http.NewRequest("POST", fmt.Sprintf("http://127.0.0.1:%d/ping", s.Port), nil)
	req.Header.Set("X-Venus", s.Token)
	cl := &http.Client{Timeout: 3 * time.Second, Transport: &http.Transport{}}
	r, err := cl.Do(req)
	if err != nil {
		return false
	}
	r.Body.Close()
	return r.StatusCode == 200
}

func (a *App) openWindow() {
	a.mu.Lock()
	open := len(a.windows) > 0
	a.mu.Unlock()
	if open && bringForward() {
		return
	}
	if err := openBrowser(a.ticket(), a.profile); err != nil {
		showError("Venus couldn't open its window. It needs Microsoft Edge (part of Windows) or Google Chrome.")
	}
}

// unseen says that nothing of Venus is on the screen, and that it wasn't asked to stay: not by its setting, and not
// by starting with Windows. The small player counts as seen.
func (a *App) unseen() bool {
	a.mu.Lock()
	open := len(a.windows) > 0
	a.mu.Unlock()
	n, _ := a.player.state()
	return !open && !n.Active && !a.pinned.Load() && !a.set.get().Stay && !startsAtLogin()
}

// stopWithWindow ends Venus a few seconds after its window is closed, so that it never stays behind unnoticed.
func (a *App) stopWithWindow(stop func()) {
	for came := false; !came; time.Sleep(time.Second) { // the first one may take a while
		a.mu.Lock()
		came = len(a.windows) > 0
		a.mu.Unlock()
	}
	for gone := 0; gone < 6; time.Sleep(time.Second) { // a reload is much quicker
		if gone++; !a.unseen() {
			gone = 0
		}
	}
	stop()
}

// ticket makes an address that lets one window in, once.
func (a *App) ticket() string {
	t := newID(20)
	a.mu.Lock()
	a.tickets[t] = time.Now()
	a.mu.Unlock()
	return a.origin() + "/enter?t=" + t
}

func (a *App) origin() string { return fmt.Sprintf("http://127.0.0.1:%d", a.port) }
func (a *App) cookie() string { return fmt.Sprintf("venus_%d", a.port) }

func same(x, y string) bool { return subtle.ConstantTimeCompare([]byte(x), []byte(y)) == 1 }

func (a *App) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	h := w.Header()
	h.Set("X-Content-Type-Options", "nosniff")
	h.Set("Referrer-Policy", "no-referrer")
	h.Set("X-Frame-Options", "DENY")
	h.Set("Cache-Control", "no-store")
	h.Set("Content-Security-Policy", "default-src 'self'; style-src 'self' 'unsafe-inline'; img-src 'self' data: blob:; connect-src 'self'; object-src 'none'; frame-ancestors 'none'; base-uri 'none'; form-action 'none'")
	// a web page somewhere else can't reach in under another name
	if r.Host != fmt.Sprintf("127.0.0.1:%d", a.port) {
		http.Error(w, "Venus only answers on this computer.", 403)
		return
	}
	switch p := r.URL.Path; {
	case p == "/ping":
		if !same(r.Header.Get("X-Venus"), a.token) {
			http.Error(w, "no", 403)
			return
		}
		go a.openWindow()
	case p == "/enter":
		t := r.URL.Query().Get("t")
		a.mu.Lock()
		at, ok := a.tickets[t]
		delete(a.tickets, t)
		a.mu.Unlock()
		if ok && time.Since(at) < 2*time.Minute {
			http.SetCookie(w, &http.Cookie{Name: a.cookie(), Value: a.token, Path: "/", HttpOnly: true, SameSite: http.SameSiteStrictMode})
		}
		http.Redirect(w, r, "/", http.StatusFound)
	case strings.HasPrefix(p, "/_"):
		c, err := r.Cookie(a.cookie())
		if err != nil || !same(c.Value, a.token) {
			http.Error(w, "Open Venus from its icon to get in.", 401)
			return
		}
		// other programs on this computer have pages too (same address, other port): only ours may ask
		if o := r.Header.Get("Origin"); o != a.origin() && !(o == "" && r.Header.Get("Sec-Fetch-Site") == "same-origin") {
			http.Error(w, "Not from Venus's window.", 403)
			return
		}
		a.serve(w, r, p)
	default:
		static(w, r)
	}
}

func fail(w http.ResponseWriter, err error) { http.Error(w, err.Error(), 500) }

func reply(w http.ResponseWriter, v any) {
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(v)
}

func static(w http.ResponseWriter, r *http.Request) {
	p := strings.TrimPrefix(path.Clean(r.URL.Path), "/")
	if p == "" {
		p = "index.html"
	}
	sub, _ := fs.Sub(webFS, "web")
	b, err := fs.ReadFile(sub, p)
	if err != nil {
		http.NotFound(w, r)
		return
	}
	types := map[string]string{".html": "text/html; charset=utf-8", ".js": "text/javascript; charset=utf-8", ".css": "text/css; charset=utf-8", ".woff2": "font/woff2", ".png": "image/png", ".webp": "image/webp", ".txt": "text/plain; charset=utf-8"}
	if t := types[path.Ext(p)]; t != "" {
		w.Header().Set("Content-Type", t)
	}
	http.ServeContent(w, r, "", time.Time{}, bytes.NewReader(b))
}

func (a *App) serve(w http.ResponseWriter, r *http.Request, p string) {
	post := r.Method == "POST"
	take := func(v any) bool {
		if err := json.NewDecoder(io.LimitReader(r.Body, 3*mostText)).Decode(v); err != nil {
			http.Error(w, "unreadable", 400)
			return false
		}
		return true
	}
	switch {
	case p == "/_live":
		a.live(w, r)
	case p == "/_voices" && !post:
		reply(w, sayVoices)
	case p == "/_voices" && post:
		if busy, _, _ := a.voices.state(); !busy {
			go a.voices.fetch(a.tellState)
		}
	case p == "/_read" && post:
		var v struct {
			Text string
			From int
		}
		if take(&v) && !a.start(v.Text, v.From, true) {
			http.Error(w, "There’s nothing to read yet.", 409)
		}
	case p == "/_change" && post: // a word was changed while it's read: go on from there
		var v struct {
			Text string
			From int
		}
		_, j := a.player.state()
		if take(&v) && !a.start(v.Text, v.From, j == nil || j.inside) {
			http.Error(w, "There’s nothing to read in that.", 409)
		}
	case p == "/_mini" && post:
		if r.URL.Query().Get("off") != "" { // the window was opened again
			if a.pinned.Swap(false) {
				a.redraw()
			}
			return
		}
		var v struct{ Text string }
		if take(&v) {
			a.mini(v.Text)
		}
	case p == "/_here" && post: // for the tests: as if the shortcut was pressed there
		x, _ := strconv.Atoi(r.URL.Query().Get("x"))
		y, _ := strconv.Atoi(r.URL.Query().Get("y"))
		if !a.readHere(x, y) {
			http.Error(w, "no text there", 404)
		}
	case p == "/_clip" && post:
		t := tidy(copied())
		if strings.TrimSpace(t) == "" {
			http.Error(w, "No text is copied yet.", 409)
			return
		}
		w.Header().Set("Content-Type", "text/plain; charset=utf-8")
		io.WriteString(w, t)
	case p == "/_shelf" && r.Method == "GET":
		if id := r.URL.Query().Get("id"); id == "" {
			reply(w, a.shelf.list())
		} else if k, ok := a.shelf.get(id); ok {
			reply(w, k)
		} else {
			http.Error(w, "That text isn’t there anymore.", 404)
		}
	case p == "/_shelf" && post:
		var v struct{ ID, Text string }
		if !take(&v) {
			return
		}
		k, err := a.shelf.keep(v.ID, tidy(v.Text))
		if err != nil {
			http.Error(w, "It couldn’t be saved. "+err.Error(), 500)
			return
		}
		k.Text = ""
		reply(w, k)
		a.redraw()
		a.tellShelf()
	case p == "/_shelf" && r.Method == "DELETE":
		if err := a.shelf.drop(r.URL.Query().Get("id")); err != nil {
			fail(w, err)
			return
		}
		a.redraw()
		a.tellShelf()
	case p == "/_save" && post:
		a.serveSave(w, r, take)
	case p == "/_sounds":
		reply(w, sounds(a.docs))
	case p == "/_sound":
		// only names from the list: never a path to somewhere else
		if n := r.URL.Query().Get("name"); slices.Contains(sounds(a.docs), n) {
			http.ServeFile(w, r, filepath.Join(a.docs, n))
		} else {
			http.Error(w, "That sound file isn’t there anymore.", 404)
		}
	case p == "/_show" && post:
		a.mu.Lock()
		at := a.saved
		a.mu.Unlock()
		if n := r.URL.Query().Get("name"); slices.Contains(sounds(a.docs), n) {
			at = filepath.Join(a.docs, n)
		}
		if at != "" {
			showInFolder(at)
		}
	case p == "/_do" && post:
		q := r.URL.Query()
		switch q.Get("what") {
		case "toggle":
			a.player.toggle()
		case "pause":
			a.player.pause(true)
		case "stop":
			a.player.end()
		case "back":
			a.player.skip(-1)
		case "next":
			a.player.skip(1)
		case "seek":
			n, _ := strconv.Atoi(q.Get("to"))
			a.player.seek(n)
		}
	case p == "/_newer" && post:
		n, err := lookNewer()
		if err != nil {
			http.Error(w, err.Error(), 502)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(n)
	case p == "/_getnewer" && post:
		openReleases()
	case p == "/_try":
		v := voiceOf(r.URL.Query().Get("voice"))
		a.player.pause(true)
		s, hz := a.player.voices.say("Hello, I’m "+v.Name+". Highlight something, and I’ll read it to you.", v.ID, 1, func() bool { return r.Context().Err() != nil })
		if hz == 0 {
			http.Error(w, "The voice couldn’t be started.", 500)
			return
		}
		w.Header().Set("Content-Type", "audio/wav")
		w.Write(wav(s, hz))
	case p == "/_set" && post:
		was := a.set.get()
		v := was
		if !take(&v) {
			return
		}
		v.Bar = was.Bar
		for i, k := range []struct {
			now, was hotkey
			ok       *bool
		}{{v.Hotkey, was.Hotkey, &a.shortcut}, {v.Here, was.Here, &a.here}} {
			if k.now == k.was {
				continue
			}
			same := v.Hotkey.Key == v.Here.Key && v.Hotkey.Mods == v.Here.Mods
			if !k.now.ok() || same || !setHotkey(i, k.now) {
				setHotkey(i, k.was)
				http.Error(w, "Another program already uses that shortcut. Try a different one.", 409)
				return
			}
			a.mu.Lock()
			*k.ok = true
			a.mu.Unlock()
		}
		if err := a.set.change(func(s *settings) { *s = v }); err != nil {
			http.Error(w, "Venus couldn’t save that. "+err.Error(), 500)
			return
		}
		if v.Button != was.Button {
			watchMouse(v.Button)
		}
		if v.Paint != was.Paint {
			a.redraw()
		}
		if v = a.set.get(); v.Voice != was.Voice || v.Speed != was.Speed {
			a.player.again()
			a.redraw()
		}
		a.menu()
		a.tellState()
	case p == "/_login" && post:
		if err := atLogin(r.URL.Query().Get("on") == "1"); err != nil {
			http.Error(w, "Windows didn’t allow that. "+err.Error(), 500)
			return
		}
		a.menu()
		a.tellState()
	default:
		http.NotFound(w, r)
	}
}

func (a *App) tellShelf() { a.tell(map[string]any{"k": "shelf", "list": a.shelf.list()}) }

type savingState struct {
	K    string  `json:"k"`
	Busy bool    `json:"busy"`
	Part float64 `json:"part"`
	Name string  `json:"name,omitempty"`
	Err  string  `json:"err,omitempty"`
}

func (a *App) serveSave(w http.ResponseWriter, r *http.Request, take func(any) bool) {
	if r.URL.Query().Get("stop") != "" {
		a.mu.Lock()
		if a.saving != nil {
			a.saving()
		}
		a.mu.Unlock()
		return
	}
	var v struct{ Text, Kind string }
	if !take(&v) {
		return
	}
	v.Text = tidy(v.Text)
	if strings.TrimSpace(v.Text) == "" {
		http.Error(w, "There’s nothing to save yet.", 409)
		return
	}
	done := func(at string, err error) {
		s := savingState{K: "saving"}
		if err == nil {
			s.Name = filepath.Base(at)
			a.mu.Lock()
			a.saved = at
			a.mu.Unlock()
		} else if !errors.Is(err, context.Canceled) {
			s.Err = "It couldn’t be saved. " + err.Error()
		}
		a.tell(s)
	}
	if v.Kind != "mp3" {
		b, err := document(v.Text, v.Kind)
		at := ""
		if err == nil {
			at, err = save(a.docs, v.Text, v.Kind, b)
		}
		done(at, err)
		return
	}
	ctx, stop := context.WithCancel(context.Background())
	a.mu.Lock()
	busy := a.saving != nil
	if !busy {
		a.saving = stop
	}
	a.mu.Unlock()
	if busy {
		stop()
		http.Error(w, "Another sound file is being made. It has to finish first.", 409)
		return
	}
	set := a.set.get()
	a.tell(savingState{K: "saving", Busy: true})
	go func() {
		at, err := saveSound(ctx, a.player.voices, a.docs, v.Text, set.Voice, set.Speed, func(p float64) { a.tell(savingState{K: "saving", Busy: true, Part: p}) })
		stop()
		a.mu.Lock()
		a.saving = nil
		a.mu.Unlock()
		done(at, err)
	}()
}

func (a *App) live(w http.ResponseWriter, r *http.Request) {
	f, ok := w.(http.Flusher)
	if !ok {
		return
	}
	w.Header().Set("Content-Type", "text/event-stream")
	c := make(chan []byte, 500)
	a.mu.Lock()
	a.windows[c] = true
	a.mu.Unlock()
	defer func() {
		a.mu.Lock()
		delete(a.windows, c)
		left := len(a.windows)
		a.mu.Unlock()
		// what was started in the window stops with it, for there's no small player to stop it
		if n, _ := a.player.state(); left == 0 && n.Active && n.inside && !a.pinned.Load() {
			time.AfterFunc(2*time.Second, func() {
				a.mu.Lock()
				none := len(a.windows) == 0
				a.mu.Unlock()
				if n, _ := a.player.state(); none && n.inside && !a.pinned.Load() {
					a.player.end()
				}
			})
		}
	}()
	tick := time.NewTicker(10 * time.Second)
	defer tick.Stop()
	first := []any{a.state()}
	if n, j := a.player.state(); j != nil && n.Active {
		first = append(first, map[string]any{"k": "text", "job": j.id, "text": j.text, "inside": j.inside, "now": n})
	}
	for _, v := range first {
		b, _ := json.Marshal(v)
		fmt.Fprintf(w, "data: %s\n\n", b)
	}
	f.Flush()
	for {
		var err error
		select {
		case <-r.Context().Done():
			return
		case b := <-c:
			_, err = fmt.Fprintf(w, "data: %s\n\n", b)
		case <-tick.C:
			_, err = io.WriteString(w, ": here\n\n")
		}
		if err != nil {
			return
		}
		f.Flush()
	}
}
