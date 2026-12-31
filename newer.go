package main

// Is there a newer Venus? It asks the public page on GitHub and sends nothing but that question. The page is
// opened in the browser; Venus doesn't replace itself. A release has the phone's version as its tag, and names this
// one in its title: "Venus 0.8.1 (PC 0.6.1)".

import (
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"os"
	"os/exec"
	"regexp"
	"strconv"
	"strings"
	"time"
)

const releases = "https://github.com/AuroraDizon/Venus/releases/"

var forPC = regexp.MustCompile(`\(PC (\d+(?:\.\d+)+)\)`)

type newer struct {
	Version string `json:"version"` // "" when this is the newest
}

// newerThan compares versions like 0.10.2.
func newerThan(a, b string) bool {
	x, y := strings.Split(a, "."), strings.Split(b, ".")
	for i := range max(len(x), len(y)) {
		var p, q int
		if i < len(x) {
			p, _ = strconv.Atoi(x[i])
		}
		if i < len(y) {
			q, _ = strconv.Atoi(y[i])
		}
		if p != q {
			return p > q
		}
	}
	return false
}

// newest reads GitHub's answer: the newest version for PCs, if that release has one.
func newest(b []byte) (string, error) {
	var r struct {
		Name   string
		Tag    string `json:"tag_name"`
		Assets []struct{ Name string }
	}
	if json.Unmarshal(b, &r) != nil || r.Tag == "" {
		return "", errors.New("GitHub’s answer couldn’t be read.")
	}
	v := strings.TrimPrefix(r.Tag, "v")
	if m := forPC.FindStringSubmatch(r.Name); m != nil {
		v = m[1]
	}
	for _, a := range r.Assets {
		if a.Name == "Venus.exe" {
			return v, nil
		}
	}
	return "", nil
}

func lookNewer() (newer, error) {
	at := "https://api.github.com/repos/AuroraDizon/Venus/releases/latest"
	if t := os.Getenv("SOLLESS_RELEASES"); t != "" { // for tests
		at = t
	}
	r, err := (&http.Client{Timeout: 15 * time.Second}).Get(at)
	if err != nil {
		return newer{}, errors.New("GitHub can’t be reached. Is this PC online?")
	}
	defer r.Body.Close()
	b, err := io.ReadAll(io.LimitReader(r.Body, 1<<20))
	if err != nil || r.StatusCode != 200 {
		return newer{}, errors.New("GitHub can’t say now. Try again later.")
	}
	v, err := newest(b)
	if err != nil || v == "" || !newerThan(v, appVersion) {
		return newer{}, err
	}
	return newer{v}, nil
}

func openReleases() {
	c := exec.Command("rundll32.exe", "url.dll,FileProtocolHandler", releases+"latest")
	if c.Start() == nil {
		go c.Wait()
	}
}
