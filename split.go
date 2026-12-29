package main

// Cutting a text into pieces to be said one after another, and finding where each word is. Places
// are counted the way web pages count (UTF-16), so that the window can light up the words.

import (
	"net/url"
	"regexp"
	"strings"
	"unicode"
	"unicode/utf16"
)

type word struct {
	from, to int     // in the text
	weight   float64 // how long it takes to say, against the others
}

type piece struct {
	from, to int
	say      string
	words    []word
	rest     float64 // seconds of quiet after it
}

const (
	mostText  = 2_000_000 // letters
	longPiece = 260
)

var shortened = map[string]bool{"mr": true, "mrs": true, "ms": true, "dr": true, "prof": true, "st": true, "sr": true, "jr": true, "vs": true, "etc": true, "e.g": true, "i.e": true, "no": true, "vol": true, "fig": true, "pp": true, "ed": true, "gen": true, "col": true, "lt": true, "sgt": true, "capt": true, "rev": true, "approx": true, "dept": true, "inc": true, "ltd": true, "co": true, "cf": true, "al": true}

func isEnd(r rune) bool    { return strings.ContainsRune(".!?…。！？", r) }
func isCloser(r rune) bool { return strings.ContainsRune("\"'”’)]»", r) }

// tidy makes line ends alike and leaves out what only confuses.
func tidy(s string) string {
	s = strings.ToValidUTF8(s, "")
	s = strings.NewReplacer("\r\n", "\n", "\r", "\n", "\u00a0", " ", "\u00ad", "", "\u200b", "", "\ufeff", "", "\ufffc", " ", "\x00", "", "\u2028", "\n", "\u2029", "\n", "\v", "\n", "\f", "\n").Replace(s)
	return strings.TrimRightFunc(s, unicode.IsSpace)
}

// lineEnds tells for the line break at i whether speech should stop there. Text out of a PDF has a
// break at the end of every line, in the middle of sentences.
func lineEnds(r []rune, i int) bool {
	j := i + 1
	for j < len(r) && (r[j] == ' ' || r[j] == '\t') {
		j++
	}
	if j >= len(r) || r[j] == '\n' {
		return true // an empty line
	}
	b := i
	for b > 0 && r[b-1] != '\n' {
		b--
	}
	line := strings.TrimSpace(string(r[b:i]))
	if line == "" {
		return true
	}
	last := []rune(line)[len([]rune(line))-1]
	if strings.ContainsRune("•◦▪–—*·", r[j]) || r[j] == '-' && j+1 < len(r) && r[j+1] == ' ' || isEnd(last) || last == ':' {
		return true
	}
	if unicode.IsDigit(r[j]) {
		k := j
		for k < len(r) && unicode.IsDigit(r[k]) {
			k++
		}
		if k < len(r) && (r[k] == '.' || r[k] == ')') {
			return true // a numbered list
		}
	}
	return len([]rune(line)) < 45 && !unicode.IsLower(r[j]) // a heading, an address, a poem
}

func next(r []rune, i int) int {
	for i < len(r) && unicode.IsSpace(r[i]) {
		i++
	}
	return i
}

func split(text string) []piece {
	r := []rune(text)
	pos := make([]int, len(r)+1) // where each letter is, in UTF-16
	for i, c := range r {
		pos[i+1] = pos[i] + max(1, utf16.RuneLen(c))
	}
	var out []piece
	add := func(a, b int, rest float64) {
		for a < b && unicode.IsSpace(r[a]) {
			a++
		}
		for b > a && unicode.IsSpace(r[b-1]) {
			b--
		}
		for a < b {
			e := b
			if b-a > longPiece {
				e = breakAt(r, a, a+longPiece)
			}
			p := piece{from: pos[a], to: pos[e]}
			if p.say = speakable(string(r[a:e])); p.say != "" {
				p.words = wordsOf(r, pos, a, e)
				if e == b {
					p.rest = rest
				}
				out = append(out, p)
			} else if len(out) > 0 {
				out[len(out)-1].rest = max(out[len(out)-1].rest, rest)
			}
			for a = e; a < b && unicode.IsSpace(r[a]); a++ {
			}
		}
	}
	a := 0
	for i := 0; i < len(r); i++ {
		switch {
		case r[i] == '\n':
			if lineEnds(r, i) {
				add(a, i, .32)
				a = i + 1
			}
		case isEnd(r[i]):
			j := i + 1
			for j < len(r) && (isEnd(r[j]) || isCloser(r[j])) {
				j++
			}
			wide := r[i] > 0x3000
			if !wide && (j >= len(r) || !unicode.IsSpace(r[j])) {
				i = j - 1
				continue
			}
			if n := next(r, j); !wide && j > i+1 && n < len(r) && unicode.IsLower(r[n]) && !strings.Contains(string(r[j:n]), "\n\n") {
				i = j - 1 // “Stop!” she said
				continue
			}
			if r[i] == '.' && j == i+1 && !wide {
				k := i
				for k > a && !unicode.IsSpace(r[k-1]) && r[k-1] != '(' && r[k-1] != '"' && r[k-1] != '“' {
					k--
				}
				w := strings.ToLower(string(r[k:i]))
				n := next(r, j)
				initial := i-k == 1 && unicode.IsUpper(r[k]) && w != "i"
				if n < len(r) && (shortened[w] || initial || unicode.IsLower(r[n])) && !strings.Contains(string(r[j:n]), "\n\n") {
					continue
				}
			}
			add(a, j, .1)
			a = j
			i = j - 1
		}
	}
	add(a, len(r), .1)
	return out
}

// breakAt finds a good place to cut something long, not after most.
func breakAt(r []rune, a, most int) int {
	for _, marks := range []string{";:—–", ",)", ""} {
		for i := most; i > a+60; i-- {
			if unicode.IsSpace(r[i]) && (marks == "" || strings.ContainsRune(marks, r[i-1])) {
				return i
			}
		}
	}
	return most
}

func wordsOf(r []rune, pos []int, a, b int) []word {
	var out []word
	for i := a; i < b; {
		for i < b && unicode.IsSpace(r[i]) {
			i++
		}
		from, w, said := i, 0., false
		for i < b && !unicode.IsSpace(r[i]) {
			switch c := r[i]; {
			case unicode.IsDigit(c):
				w, said = w+3.5, true
			case unicode.IsLetter(c):
				w, said = w+1, true
				if c > 0x2e80 {
					w += 2
				}
			case strings.ContainsRune(",;:—–", c):
				w += 3
			case isEnd(c):
				w += 2
			}
			i++
		}
		if i > from && said {
			out = append(out, word{pos[from], pos[i], w + 1.6})
		}
	}
	return out
}

var (
	links  = regexp.MustCompile(`(?i)\bhttps?://[^\s<>"')\]]+`)
	broken = regexp.MustCompile(`(\p{L})-\n\s*(\p{Ll})`)
	notes  = regexp.MustCompile(`\[(\d{1,3}(?:[,–-]\s?\d{1,3})*|citation needed|edit)\]`)
	plain  = strings.NewReplacer("“", "\"", "”", "\"", "„", "\"", "«", "\"", "»", "\"", "’", "'", "‘", "'", "…", "...", "—", ", ", " – ", ", ", "–", "-", "&", " and ", "•", " ", "◦", " ", "▪", " ", "·", " ",
		"*", " ", "_", " ", "#", " ", "`", " ", "|", ", ", "~", " ", "→", ", ", "=", " equals ", "×", " times ", "°", " degrees ", "ﬁ", "fi", "ﬂ", "fl")
)

// speakable is what is said for a piece of text; empty when there's nothing to say.
func speakable(s string) string {
	s = broken.ReplaceAllString(s, "$1$2")
	s = notes.ReplaceAllString(s, "")
	s = links.ReplaceAllStringFunc(s, func(l string) string {
		if u, err := url.Parse(l); err == nil && u.Host != "" {
			return "link to " + strings.TrimPrefix(u.Hostname(), "www.")
		}
		return "link"
	})
	s = plain.Replace(s)
	s = strings.Map(func(r rune) rune {
		if r == '\ufe0f' || r == '\u200d' || unicode.Is(unicode.So, r) || unicode.Is(unicode.Co, r) || unicode.Is(unicode.Cc, r) && !unicode.IsSpace(r) {
			return -1
		}
		return r
	}, s)
	s = strings.Join(strings.Fields(s), " ")
	if strings.IndexFunc(s, func(r rune) bool { return unicode.IsLetter(r) || unicode.IsDigit(r) }) < 0 {
		return ""
	}
	return strings.TrimLeft(s, ",.;:-) ")
}

// wordAt guesses which word is being said, part (0 to 1) of the way through the voice.
func (p *piece) wordAt(part float64) (from, to int) {
	var all float64
	for _, w := range p.words {
		all += w.weight
	}
	left := part * all
	for _, w := range p.words {
		if left -= w.weight; left < 0 {
			return w.from, w.to
		}
	}
	if n := len(p.words); n > 0 {
		return p.words[n-1].from, p.words[n-1].to
	}
	return p.from, p.from
}

// voiced finds where the voice begins and ends in the sound of a piece.
func voiced(a []float32) (from, to int) {
	const quiet = .012
	for from < len(a) && a[from] < quiet && a[from] > -quiet {
		from++
	}
	for to = len(a); to > from && a[to-1] < quiet && a[to-1] > -quiet; to-- {
	}
	return
}
