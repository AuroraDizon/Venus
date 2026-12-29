package main

import (
	"strings"
	"testing"
	"unicode/utf16"
)

func said(s string) (out []string) {
	for _, p := range split(tidy(s)) {
		out = append(out, p.say)
	}
	return
}

func TestSplit(t *testing.T) {
	for in, want := range map[string]string{
		"Hello there. How are you?":                                            "Hello there.|How are you?",
		"Dr. Wren met Mr. Theo at 3.5 km. Then they left.":                     "Dr. Wren met Mr. Theo at 3.5 km.|Then they left.",
		"J. R. Mara wrote it, e.g. here. Good.":                                "J. R. Mara wrote it, e.g. here.|Good.",
		"“Stop!” she said. “Now.” Then quiet.":                                 "\"Stop!\" she said.|\"Now.\"|Then quiet.",
		"A line that was broken in the middle by the PDF it is\nfrom goes on.": "A line that was broken in the middle by the PDF it is from goes on.",
		"The exam-\nple is whole.":                                             "The example is whole.",
		"Heading\nThe text begins.":                                            "Heading|The text begins.",
		"One\n\nTwo":                                                           "One|Two",
		"See https://www.example.com/a?b=c for more.":                          "See link to example.com for more.",
		"Known since 1610.[12] Next.":                                          "Known since 1610.[12] Next.",
		"***\n\n🙂🙂":                                                            "",
		"- one\n- two":                                                         "one|two",
	} {
		if in == "Known since 1610.[12] Next." {
			want = "Known since 1610. Next."
		}
		if got := strings.Join(said(in), "|"); got != want {
			t.Errorf("%q\n got %q\nwant %q", in, got, want)
		}
	}
}

func TestPlaces(t *testing.T) {
	s := tidy("🙂 Hello wide 🪐 world. " + strings.Repeat("And on it goes, with many words in it, ", 40) + "to the end.\r\n\r\nDone!")
	u := utf16.Encode([]rune(s))
	end := 0
	for _, p := range split(s) {
		if p.from < end || p.to <= p.from || p.to > len(u) {
			t.Fatal("pieces overlap", p.from, p.to, end)
		}
		if p.to-p.from > longPiece+5 {
			t.Error("too long", p.to-p.from)
		}
		end = p.to
		last := p.from
		for i := 0.; i <= 1; i += .01 {
			a, b := p.wordAt(i)
			w := string(utf16.Decode(u[a:b]))
			if a < last || a < p.from || b > p.to || strings.TrimSpace(w) != w || w == "" {
				t.Fatalf("word %q at %d", w, a)
			}
			last = a
		}
	}
	if end != len(u) {
		t.Error("the end is missing", end, len(u))
	}
}

func TestNothing(t *testing.T) {
	for _, s := range []string{"", " \n\n ", "...", "\x00"} {
		if p := split(tidy(s)); len(p) != 0 {
			t.Errorf("%q gives %v", s, p)
		}
	}
	split(tidy(strings.Repeat("x", 5000))) // one endless word
}
