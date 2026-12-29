package main

// Making a page's text fit to be read: what Windows gives has a sign for each picture, footnote numbers, big first
// letters on a line of their own, and the buttons around the book. Every letter remembers where it came from.

import (
	"strings"
	"unicode"
	"unicode/utf16"
)

type page struct {
	text string
	from []int // for each UTF-16 unit of the text, its place in what Windows gave, or -1
}

// joined tells whether a big first A, I or O belongs to the word after it ("A" + "fter"), or is one itself.
func joined(first, rest string) bool {
	if first != "A" && first != "I" && first != "O" {
		return true
	}
	w := strings.ToLower(first + strings.TrimRightFunc(strings.SplitN(rest, " ", 2)[0], func(r rune) bool { return !unicode.IsLetter(r) }))
	return strings.Contains(" after all although as at an and any about above among another around across again against almost already also always am are it in if is its into imagine inside indeed instead of on once one only or our out over other outside often ", " "+w+" ")
}

// noteAt gives the length of a footnote's number that is stuck to the end of a word or sentence ("Emperor.2").
func noteAt(raw []uint16, lo, i, hi int) int {
	d := i
	for d < hi && d-i < 4 && raw[d] >= '0' && raw[d] <= '9' {
		d++
	}
	if d == i || d-i > 3 || d < hi && raw[d] != ' ' && raw[d] != 0xa0 {
		return 0
	}
	k := i - 1
	for k >= lo && (isEnd(rune(raw[k])) || isCloser(rune(raw[k])) || raw[k] == ',' || raw[k] == ';') {
		k--
	}
	if k == i-1 || k < lo || !unicode.IsLetter(rune(raw[k])) {
		return 0
	}
	w := k
	for w >= lo && unicode.IsLetter(rune(raw[w])) {
		w--
	}
	if shortened[strings.ToLower(string(utf16.Decode(raw[w+1:k+1])))] { // "No.5"
		return 0
	}
	return d - i
}

// cleanPage takes the part of raw from a place up to another.
func cleanPage(raw []uint16, lo, hi int) page {
	var out []uint16
	var from []int
	put := func(u uint16, at int) { out = append(out, u); from = append(from, at) }
	last := func() rune {
		for i := len(out) - 1; i >= 0; i-- {
			if out[i] != ' ' && out[i] != '\n' {
				return rune(out[i])
			}
		}
		return 0
	}
	picture, note, big := false, false, false
	for a := lo; a < hi; {
		b := a
		for b < hi && raw[b] != '\n' && raw[b] != '\r' {
			b++
		}
		s, e := a, b
		for s < e && (raw[s] == 0xfffc || raw[s] == ' ' || raw[s] == 0xa0 || raw[s] == '\t') {
			picture = picture || raw[s] == 0xfffc
			s++
		}
		for e > s && (raw[e-1] == 0xfffc || raw[e-1] == ' ' || raw[e-1] == 0xa0) {
			picture = picture || raw[e-1] == 0xfffc
			e--
		}
		next := b + 1
		if s == e {
			a = next
			continue
		}
		if picture && last() != 0 { // the number of a footnote is a link of its own
			d := s
			for d < e && raw[d] >= '0' && raw[d] <= '9' {
				d++
			}
			if n := d - s; n > 0 && n <= 3 && (d == e || raw[d] == ' ' || raw[d] == 0xa0) && (isEnd(last()) || isCloser(last()) || strings.ContainsRune(",;:", last()) || unicode.IsLetter(last())) {
				for s = d; s < e && raw[s] == ' '; s++ {
				}
				note, picture = s < e, false
				if s == e {
					a = next
					continue
				}
			}
		}
		line := string(utf16.Decode(raw[s:e]))
		first := []rune(line)[0]
		if len(out) > 0 {
			switch end := last(); {
			case big && unicode.IsLower(first) && joined(string(end), line):
			case big && unicode.IsLower(first), note, unicode.IsLower(first) && !isEnd(end) && end != ':':
				put(' ', -1)
			default:
				put('\n', -1)
			}
		}
		for i := s; i < e; i++ {
			u := raw[i]
			if n := noteAt(raw, s, i, e); n > 0 {
				i += n - 1
				continue
			}
			if u == 0xfffc || u == '\t' {
				u = ' '
			}
			put(u, i)
		}
		big = e-s == 1 && unicode.IsUpper(first)
		picture, note = false, false
		a = next
	}
	return page{string(utf16.Decode(out)), from}
}

// carry takes off a last sentence that goes on over the page.
func (p page) carry() (page, string) {
	l := split(p.text)
	if len(l) == 0 {
		return p, ""
	}
	u := utf16.Encode([]rune(p.text))
	x := l[len(l)-1]
	i := x.to - 1
	for i > x.from && isCloser(rune(u[i])) {
		i--
	}
	if isEnd(rune(u[i])) || rune(u[i]) == ':' || len(l) < 2 || x.to-x.from < 25 {
		return p, ""
	}
	return page{strings.TrimRightFunc(string(utf16.Decode(u[:x.from])), unicode.IsSpace), p.from[:x.from]}, string(utf16.Decode(u[x.from:x.to]))
}

// after puts what was carried over in front.
func (p page) after(rest string) page {
	if rest == "" {
		return p
	}
	if strings.HasSuffix(rest, "-") {
		rest = strings.TrimSuffix(rest, "-")
	} else {
		rest += " "
	}
	n := len(utf16.Encode([]rune(rest)))
	from := make([]int, n, n+len(p.from))
	for i := range from {
		from[i] = -1
	}
	return page{rest + p.text, append(from, p.from...)}
}

// commonLines tells how much of the beginning two pages have in common, in whole lines: the buttons above the book.
func commonLines(a, b []uint16) int {
	n := 0
	for i := 0; i < len(a) && i < len(b) && a[i] == b[i]; i++ {
		if a[i] == '\n' {
			n = i + 1
		}
	}
	return n
}
