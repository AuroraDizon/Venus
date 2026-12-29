package main

// Texts kept in Venus: only the ones somebody pressed Save for, each a file of its own.

import (
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"sync"
	"time"
)

type kept struct {
	ID    string `json:"id"`
	Title string `json:"title"`
	When  int64  `json:"when"` // milliseconds, as pages count
	Words int    `json:"words"`
	Text  string `json:"text,omitempty"`
}

type shelf struct {
	dir string
	mu  sync.Mutex
	all []kept // the newest first, with their texts
}

var goodID = regexp.MustCompile(`^[0-9a-f]{16}$`)

func openShelf(dir string) *shelf {
	s := &shelf{dir: dir}
	l, _ := os.ReadDir(dir)
	for _, e := range l {
		id, ok := strings.CutSuffix(e.Name(), ".json")
		b, err := os.ReadFile(filepath.Join(dir, e.Name()))
		var k kept
		if ok && err == nil && goodID.MatchString(id) && json.Unmarshal(b, &k) == nil && k.Text != "" {
			k.ID = id
			s.all = append(s.all, k)
		}
	}
	s.sort()
	return s
}

func (s *shelf) sort() {
	slices.SortFunc(s.all, func(a, b kept) int { return int(max(-1, min(1, b.When-a.When))) })
}

func (s *shelf) list() []kept {
	s.mu.Lock()
	defer s.mu.Unlock()
	out := []kept{}
	for _, k := range s.all {
		k.Text = ""
		out = append(out, k)
	}
	return out
}

func (s *shelf) get(id string) (kept, bool) {
	s.mu.Lock()
	defer s.mu.Unlock()
	i := slices.IndexFunc(s.all, func(k kept) bool { return k.ID == id })
	if i < 0 {
		return kept{}, false
	}
	return s.all[i], true
}

func (s *shelf) has(text string) bool {
	text = strings.TrimSpace(text)
	s.mu.Lock()
	defer s.mu.Unlock()
	return slices.ContainsFunc(s.all, func(k kept) bool { return k.Text == text })
}

// keep saves a text; with the id of one that's there, it takes its place. The same text isn't kept twice.
func (s *shelf) keep(id, text string) (kept, error) {
	text = strings.TrimSpace(text)
	if text == "" {
		return kept{}, errors.New("There’s nothing to save yet.")
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if i := slices.IndexFunc(s.all, func(k kept) bool { return k.Text == text }); i >= 0 {
		return s.all[i], nil
	}
	at := slices.IndexFunc(s.all, func(k kept) bool { return k.ID == id })
	if at < 0 {
		id = newID(8)
	}
	k := kept{id, beginning(text), time.Now().UnixMilli(), len(strings.Fields(text)), text}
	b, _ := json.Marshal(k)
	if err := writeWhole(filepath.Join(s.dir, id+".json"), b); err != nil {
		return kept{}, err
	}
	if at < 0 {
		s.all = append(s.all, k)
	} else {
		s.all[at] = k
	}
	s.sort()
	return k, nil
}

func (s *shelf) drop(id string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	i := slices.IndexFunc(s.all, func(k kept) bool { return k.ID == id })
	if i < 0 {
		return nil
	}
	if err := os.Remove(filepath.Join(s.dir, id+".json")); err != nil && !os.IsNotExist(err) {
		return err
	}
	s.all = slices.Delete(s.all, i, i+1)
	return nil
}
