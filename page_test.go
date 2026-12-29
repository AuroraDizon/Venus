package main

import (
	"testing"
	"unicode/utf16"
)

func u16(s string) []uint16 { return utf16.Encode([]rune(s)) }

func TestCleanPage(t *testing.T) {
	o := "\ufffc"
	for in, want := range map[string]string{
		"T\no begin the log.":   "To begin the log.",
		"A\nlong time went by.": "A long time went by.",
		"A\nfter the storm.":    "After the storm.",
		"She was born there.\n" + o + "\n2 Given the time, yes.":  "She was born there. Given the time, yes.",
		"It was missed.\n" + o + "\n6\nWhen Mara came, it rose.":  "It was missed.\nWhen Mara came, it rose.",
		"these aspects and all\n" + o + "\n" + o + "\nhis powers": "these aspects and all his powers",
		"Chapter 1\nThe Comet":                               "Chapter 1\nThe Comet",
		"It was low.2 Given the cold, see No.5 and 3.14 now": "It was low. Given the cold, see No.5 and 3.14 now",
		"In 12 days.\n30 men came.":                          "In 12 days.\n30 men came.",
	} {
		p := cleanPage(u16(in), 0, len(u16(in)))
		if p.text != want {
			t.Errorf("%q\n got %q\nwant %q", in, p.text, want)
		}
		raw, out := u16(in), u16(p.text)
		if len(out) != len(p.from) {
			t.Fatal("places are missing")
		}
		for i, at := range p.from {
			if at >= 0 && raw[at] != out[i] {
				t.Errorf("%q: letter %d is not from %d", in, i, at)
			}
		}
	}
}

func TestCarry(t *testing.T) {
	raw := u16("It was late. Mara put the lamp out and walked slowly over")
	p, rest := cleanPage(raw, 0, len(raw)).carry()
	if p.text != "It was late." || rest != "Mara put the lamp out and walked slowly over" {
		t.Errorf("%q %q", p.text, rest)
	}
	n := cleanPage(u16("the hill. Then she slept."), 0, 25).after(rest)
	if n.text != "Mara put the lamp out and walked slowly over the hill. Then she slept." || n.from[0] != -1 || n.from[len(rest)+1] != 0 {
		t.Errorf("%q", n.text)
	}
	if _, rest := cleanPage(u16("All done. The end."), 0, 18).carry(); rest != "" {
		t.Error(rest)
	}
	if n := commonLines(u16("Search\nMenu\nOne"), u16("Search\nMenu\nOther")); n != 12 {
		t.Error(n)
	}
}
