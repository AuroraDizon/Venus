// Venus for Windows: highlight text in any program, and it is read aloud. The voices run on this
// computer; nothing that is read goes anywhere.
package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"net"
	"net/http"
	"os"
	"path/filepath"
	"time"
)

const appVersion = "0.8.2"

const firstPort = 47991

var silent bool

type session struct {
	Port  int    `json:"port"`
	Token string `json:"token"`
}

func main() {
	dir := flag.String("data", "", "folder to keep settings in")
	speech := flag.String("speech", "", "folder of the voices")
	hidden := flag.Bool("hidden", false, "start in the tray, without a window")
	noWindow := flag.Bool("no-window", false, "don't open a window; write its address to address.txt (for testing)")
	flag.BoolVar(&silent, "silent", false, "make no sound (for testing)")
	docs := flag.String("documents", documents(), "folder to save in")
	say := flag.String("say", "", "read this into the sound file -out, and stop")
	out := flag.String("out", "venus.wav", "with -say")
	voice := flag.String("voice", "", "with -say")
	speed := flag.Float64("speed", 1, "with -say")
	flag.Parse()
	cache, err := os.UserCacheDir()
	if err != nil {
		stopWith("Venus couldn't find where Windows keeps settings. " + err.Error())
	}
	pallas := filepath.Join(cache, "Pallas", "speech")
	cache = filepath.Join(cache, "Venus")
	if err := loadParts(cache); err != nil {
		stopWith("Venus couldn't start its voices. " + err.Error())
	}
	if *speech == "" {
		*speech = filepath.Join(cache, "speech")
	}
	if *say != "" {
		sayTo(*out, *say, *voice, *speed, *speech)
		return
	}
	own := *dir == ""
	if own {
		c, err := os.UserConfigDir()
		if err != nil {
			stopWith("Venus couldn't find where Windows keeps settings. " + err.Error())
		}
		*dir = filepath.Join(c, "Venus")
	} else {
		cache = *dir
	}
	if err := os.MkdirAll(*dir, 0o700); err != nil {
		stopWith("Venus couldn't make the folder for its settings. " + err.Error())
	}
	profile := filepath.Join(cache, "window")

	// already running? Bring it forward, or give it a window again. Another copy, such as an older
	// version, makes room for this one.
	sesFile := filepath.Join(*dir, "session.json")
	if b, err := os.ReadFile(sesFile); err == nil {
		var s session
		if json.Unmarshal(b, &s) == nil && s.Port > 0 && !replaced(s.Port) && s.ping() {
			return
		}
	}

	a := newApp(*dir, *speech, pallas, profile)
	a.docs = *docs
	var ln net.Listener
	for p := firstPort; p < firstPort+20; p++ {
		if ln, err = net.Listen("tcp", fmt.Sprintf("127.0.0.1:%d", p)); err == nil {
			a.port = p
			break
		}
	}
	if ln == nil {
		stopWith("Venus couldn't start. " + err.Error())
	}
	b, _ := json.Marshal(session{a.port, a.token})
	os.WriteFile(sesFile, b, 0o600)
	go http.Serve(ln, a)
	if *noWindow {
		os.WriteFile(filepath.Join(*dir, "address.txt"), []byte(a.ticket()), 0o600)
	} else if !*hidden {
		go a.openWindow()
	}
	nameWindows()
	if own {
		followLogin()
	}
	if !*hidden {
		go a.player.voices.warm(a.set.get().Voice)
	}
	go a.listen()
	if !*hidden && !*noWindow {
		go a.stopWithWindow(deskQuit)
	}
	go func() {
		for range time.Tick(time.Minute) {
			if n, _ := a.player.state(); !n.Active {
				a.player.voices.rest(20 * time.Minute)
			}
		}
	}()
	deskRun() // until Quit is chosen, or the window is closed
	a.player.end()
	os.Remove(sesFile)
	closeWindows()
}

func sayTo(at, text, voice string, speed float64, dir string) {
	s := &speaker{m: &models{dir: dir, files: sayFiles}}
	var all []float32
	hz := 0
	begun := time.Now()
	for _, p := range split(tidy(text)) {
		a, h := s.say(p.say, voice, speed, func() bool { return false })
		if h == 0 {
			fmt.Println("no voice")
			os.Exit(1)
		}
		if hz == 0 {
			fmt.Printf("first sound after %.2f s\n", time.Since(begun).Seconds())
		}
		hz = h
		all = append(all, a...)
	}
	if hz == 0 {
		return
	}
	fmt.Printf("%.1f s of sound in %.2f s\n", float64(len(all))/float64(hz), time.Since(begun).Seconds())
	if err := os.WriteFile(at, wav(all, hz), 0o644); err != nil {
		fmt.Println(err)
		os.Exit(1)
	}
}

func stopWith(msg string) {
	if f := flag.Lookup("say"); f != nil && f.Value.String() != "" {
		fmt.Println(msg)
	} else {
		showError(msg)
	}
	os.Exit(1)
}
