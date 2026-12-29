package main

import (
	"archive/zip"
	"bytes"
	"encoding/xml"
	"io"
	"os"
	"strings"
	"testing"
)

const sample = "Mara’s log\n\nThe comet & its <tail>, seen\nfrom the hill. 🪐 Ω Ж\n\n" + "It was late."

func TestDocuments(t *testing.T) {
	b, err := document(sample, "docx")
	if err != nil {
		t.Fatal(err)
	}
	z, err := zip.NewReader(bytes.NewReader(b), int64(len(b)))
	if err != nil {
		t.Fatal(err)
	}
	for _, f := range z.File {
		r, _ := f.Open()
		d := xml.NewDecoder(r)
		text := ""
		for {
			x, err := d.Token()
			if err == io.EOF {
				break
			}
			if err != nil {
				t.Fatal(f.Name, err)
			}
			if c, ok := x.(xml.CharData); ok {
				text += string(c)
			}
		}
		if f.Name == "word/document.xml" && !strings.Contains(text, "The comet & its <tail>, seenfrom the hill. 🪐") {
			t.Error(text)
		}
	}
	if b, err := document(strings.Repeat(sample+"\n\n", 80), "pdf"); err != nil || !bytes.HasPrefix(b, []byte("%PDF")) {
		t.Error("pdf", err)
	}
	if _, err := document(sample, "exe"); err == nil {
		t.Error("made an unknown kind")
	}
	d := t.TempDir()
	one, _ := save(d, "What? A: “b/c”. \nmore", "txt", []byte("1"))
	two, err := save(d, "What? A: “b/c”. \nmore", "txt", []byte("2"))
	if err != nil || one == two {
		t.Error("a file was written over", one, two, err)
	}
	if b, _ := os.ReadFile(one); string(b) != "1" {
		t.Error("the first one changed")
	}
	if p, err := save(d, "CON", "txt", []byte("3")); err != nil || !strings.Contains(p, "Text CON") {
		t.Error(p, err)
	}
}
