package main

import (
	"encoding/json"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"sync"
)

const minSpeed, maxSpeed = .5, 3.

var (
	color6 = regexp.MustCompile(`^#[0-9a-f]{6}$`)
	paint  = [6]string{"#191026", "#bb9cf0", "#1f0099", "#ebe4f6", "#9a47ff", "#ffe14d"}
)

type hotkey struct {
	Mods int    `json:"mods"` // Windows' own numbers: Alt 1, Ctrl 2, Shift 4, Windows 8
	Key  int    `json:"key"`
	Name string `json:"name"`
}

type settings struct {
	Voice  string    `json:"voice"`
	Speed  float64   `json:"speed"`
	Button bool      `json:"button"` // show the button when text is highlighted
	Hotkey hotkey    `json:"hotkey"`
	Here   hotkey    `json:"here"`  // reads from the pointer on
	Size   float64   `json:"size"`  // of the letters
	Look   string    `json:"look"`  // what the window keeps about its colors
	Paint  [6]string `json:"paint"` // for what floats: back, line, light, letters, clouds, the word being said
	Small  bool      `json:"small"` // the small player is only the planet
	Stay   bool      `json:"stay"`  // by the clock when the window is closed; otherwise Venus stops with it
	Bar    *[2]int   `json:"bar,omitempty"`
}

type keeper struct {
	at string
	mu sync.Mutex
	v  settings
}

func openSettings(at string) *keeper {
	k := &keeper{at: at, v: settings{Voice: sayVoices[0].ID, Speed: 1, Button: true, Hotkey: hotkey{2 | 1, 'R', "Ctrl + Alt + R"}, Here: hotkey{2 | 1, 'E', "Ctrl + Alt + E"}, Size: 19}}
	if b, err := os.ReadFile(at); err == nil {
		v := k.v
		if json.Unmarshal(b, &v) == nil {
			k.v = v
		}
	}
	k.v.right()
	return k
}

func (v *settings) right() {
	if len(v.Look) > 16<<10 {
		v.Look = ""
	}
	for i, c := range v.Paint {
		if !color6.MatchString(c) && !(i == 4 && c == "none") {
			v.Paint[i] = paint[i]
		}
	}
	v.Voice = voiceOf(v.Voice).ID
	v.Speed = max(minSpeed, min(maxSpeed, v.Speed))
	v.Size = max(14, min(40, v.Size))
}

// ok: a shortcut needs Ctrl, Alt or the Windows key, or typing a letter would set it off.
func (k hotkey) ok() bool {
	fkey := k.Key >= 0x70 && k.Key <= 0x87
	return k.Key > 7 && k.Key < 255 && k.Mods >= 0 && k.Mods < 16 && (fkey || k.Mods&(1|2|8) != 0) && len(k.Name) < 60 && strings.TrimSpace(k.Name) != ""
}

func (k *keeper) get() settings { k.mu.Lock(); defer k.mu.Unlock(); return k.v }

func (k *keeper) change(f func(*settings)) error {
	k.mu.Lock()
	defer k.mu.Unlock()
	f(&k.v)
	k.v.right()
	b, _ := json.MarshalIndent(k.v, "", "  ")
	return writeWhole(k.at, b)
}

// writeWhole never leaves half a file.
func writeWhole(at string, b []byte) error {
	if err := os.MkdirAll(filepath.Dir(at), 0o700); err != nil {
		return err
	}
	f, err := os.CreateTemp(filepath.Dir(at), "new-*") // a name of its own: two may start at once
	if err != nil {
		return err
	}
	_, err = f.Write(b)
	if e := f.Close(); err == nil {
		err = e
	}
	if err == nil {
		err = os.Rename(f.Name(), at)
	}
	if err != nil {
		os.Remove(f.Name())
	}
	return err
}
