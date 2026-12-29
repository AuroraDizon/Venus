package main

// The voices: 366 MB, fetched once from Hugging Face, checked, and kept on this PC. If Pallas is
// here too, its copy is used, for they are the same files.

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"sync"
	"time"
)

type modelFile struct {
	set, name, from string
	size            int64
	sum             string
}

type models struct {
	dir   string
	other string // where Pallas keeps the same files
	files []modelFile

	mu      sync.Mutex
	busy    bool
	have    int64
	lastErr string
}

func (m *models) at(set, name string) string { return filepath.Join(m.dir, set, name) }

func (m *models) total() (n int64) {
	for _, f := range m.files {
		n += f.size
	}
	return
}

// ready: a file only gets its real name after it was checked, so its size is enough here.
func (m *models) ready() bool {
	for _, f := range m.files {
		if s, err := os.Stat(m.at(f.set, f.name)); err != nil || s.Size() != f.size {
			return false
		}
	}
	return true
}

func (m *models) state() (busy bool, have int64, err string) {
	m.mu.Lock()
	defer m.mu.Unlock()
	return m.busy, m.have, m.lastErr
}

// fetch gets what is missing. A download that was cut off goes on where it stopped.
func (m *models) fetch(tell func()) error {
	m.mu.Lock()
	if m.busy {
		m.mu.Unlock()
		return errors.New("already downloading")
	}
	m.busy, m.lastErr, m.have = true, "", 0
	m.mu.Unlock()
	tell()
	var err error
	var before int64
	for _, f := range m.files {
		for try := 0; try < 4; try++ {
			if err = m.one(f, before, tell); err == nil {
				break
			}
			time.Sleep(time.Duration(try+1) * time.Second)
		}
		if err != nil {
			break
		}
		before += f.size
	}
	m.mu.Lock()
	m.busy = false
	if err != nil {
		m.lastErr = err.Error()
	}
	m.mu.Unlock()
	tell()
	return err
}

func (m *models) one(f modelFile, before int64, tell func()) error {
	at := m.at(f.set, f.name)
	if s, err := os.Stat(at); err == nil && s.Size() == f.size {
		return nil
	}
	if err := os.MkdirAll(filepath.Dir(at), 0o755); err != nil {
		return err
	}
	if m.borrow(f, at) {
		return nil
	}
	part := at + ".part"
	out, err := os.OpenFile(part, os.O_CREATE|os.O_RDWR, 0o644)
	if err != nil {
		return err
	}
	defer out.Close()
	h := sha256.New()
	have, err := io.Copy(h, out)
	if err != nil {
		return err
	}
	if have > f.size {
		out.Truncate(0)
		out.Seek(0, 0)
		h.Reset()
		have = 0
	}
	if have < f.size {
		ctx, stop := context.WithCancel(context.Background())
		defer stop()
		stall := time.AfterFunc(45*time.Second, stop) // no bytes for this long: try again
		defer stall.Stop()
		req, _ := http.NewRequestWithContext(ctx, "GET", f.from+f.name, nil)
		if have > 0 {
			req.Header.Set("Range", fmt.Sprintf("bytes=%d-", have))
		}
		r, err := http.DefaultClient.Do(req)
		if err != nil {
			return errors.New("The download couldn't be reached. Is this PC online?")
		}
		defer r.Body.Close()
		if have > 0 && r.StatusCode == 200 {
			out.Truncate(0)
			out.Seek(0, 0)
			h.Reset()
			have = 0
		} else if r.StatusCode != 200 && r.StatusCode != 206 {
			return fmt.Errorf("The download site answered %s.", r.Status)
		}
		buf := make([]byte, 1<<18)
		last := time.Now()
		for {
			n, err := r.Body.Read(buf)
			if n > 0 {
				stall.Reset(45 * time.Second)
				if _, e := out.Write(buf[:n]); e != nil {
					return fmt.Errorf("Couldn't save the download. %w", e)
				}
				h.Write(buf[:n])
				have += int64(n)
				m.mu.Lock()
				m.have = before + have
				m.mu.Unlock()
				if time.Since(last) > 200*time.Millisecond {
					last = time.Now()
					tell()
				}
			}
			if err == io.EOF {
				break
			}
			if err != nil {
				return errors.New("The download was interrupted.")
			}
		}
	}
	if have != f.size || hex.EncodeToString(h.Sum(nil)) != f.sum {
		out.Close()
		os.Remove(part)
		return errors.New("The download arrived damaged.")
	}
	out.Close()
	return os.Rename(part, at)
}

// borrow takes a file Pallas already fetched. A hard link takes no room, and stays if Pallas goes.
func (m *models) borrow(f modelFile, at string) bool {
	from := filepath.Join(m.other, f.set, f.name)
	if m.other == "" {
		return false
	}
	in, err := os.Open(from)
	if err != nil {
		return false
	}
	defer in.Close()
	h := sha256.New()
	if n, err := io.Copy(h, in); err != nil || n != f.size || hex.EncodeToString(h.Sum(nil)) != f.sum {
		return false
	}
	if os.Link(from, at) == nil {
		return true
	}
	if _, err := in.Seek(0, 0); err != nil {
		return false
	}
	out, err := os.Create(at + ".part")
	if err != nil {
		return false
	}
	_, err = io.Copy(out, in)
	if e := out.Close(); err != nil || e != nil {
		os.Remove(at + ".part")
		return false
	}
	return os.Rename(at+".part", at) == nil
}

// canBorrow: everything is here already, so nobody needs to be asked about a download.
func (m *models) canBorrow() bool {
	if m.other == "" {
		return false
	}
	return (&models{dir: m.other, files: m.files}).ready()
}
