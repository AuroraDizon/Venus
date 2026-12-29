package main

// Saving the text as Word, PDF, plain text or sound, in Documents\Venus.

import (
	"archive/zip"
	"bytes"
	"encoding/xml"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"time"

	"github.com/go-pdf/fpdf"
	"golang.org/x/sys/windows"
)

var badName = regexp.MustCompile(`[<>:"/\\|?*\x00-\x1f]+`)
var reserved = regexp.MustCompile(`(?i)^(con|prn|aux|nul|com\d|lpt\d)(\.|$)`)
var gap = regexp.MustCompile(`\n[ \t]*\n\s*`)

func documents() string {
	d, err := windows.KnownFolderPath(windows.FOLDERID_Documents, 0)
	if err != nil {
		h, _ := os.UserHomeDir()
		d = filepath.Join(h, "Documents")
	}
	return filepath.Join(d, "Venus")
}

func paragraphs(text string) []string { return gap.Split(strings.TrimSpace(text), -1) }

// beginning gives the first line, or some words of it.
func beginning(text string) string {
	l, _, _ := strings.Cut(strings.TrimSpace(text), "\n")
	if w := strings.Fields(l); len(w) > 8 {
		return strings.TrimRight(strings.Join(w[:8], " "), ",;:.")
	}
	return strings.TrimSpace(l)
}

// document makes the file, apart from sound, which takes its time (sound.go).
func document(text, kind string) ([]byte, error) {
	switch kind {
	case "txt":
		return []byte(strings.ReplaceAll(strings.TrimSpace(text)+"\n", "\n", "\r\n")), nil
	case "docx":
		return asWord(text)
	case "pdf":
		return asPDF(text)
	}
	return nil, errors.New("Venus doesn’t know that kind of file.")
}

// save writes one file into the folder, beside an older one rather than over it. Its name is how the text begins.
func save(folder, text, kind string, b []byte) (string, error) {
	title := beginning(text)
	name := strings.Trim(badName.ReplaceAllString(title, " "), " .")
	if r := []rune(name); len(r) > 80 {
		name = strings.TrimSpace(string(r[:80]))
	}
	if name == "" || reserved.MatchString(name) {
		name = strings.TrimSpace("Text " + name)
	}
	if err := os.MkdirAll(folder, 0o755); err != nil {
		return "", err
	}
	for i := 1; ; i++ {
		at := filepath.Join(folder, name+"."+kind)
		if i > 1 {
			at = filepath.Join(folder, fmt.Sprintf("%s (%d).%s", name, i, kind))
		}
		f, err := os.OpenFile(at, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0o644)
		if os.IsExist(err) {
			if old, e := os.ReadFile(at); e == nil && bytes.Equal(old, b) {
				return at, nil
			}
			continue
		}
		if err != nil {
			return "", err
		}
		_, err = f.Write(b)
		if e := f.Close(); err == nil {
			err = e
		}
		return at, err
	}
}

func esc(s string) string {
	var b bytes.Buffer
	xml.EscapeText(&b, []byte(s)) // also replaces what XML can't hold
	return b.String()
}

func asWord(text string) ([]byte, error) {
	run := func(s string) string {
		return `<w:r><w:t xml:space="preserve">` + esc(s) + `</w:t></w:r>`
	}
	var d strings.Builder
	for _, p := range paragraphs(text) {
		d.WriteString(`<w:p>`)
		for k, s := range strings.Split(p, "\n") {
			if k > 0 {
				d.WriteString(`<w:r><w:br/></w:r>`)
			}
			d.WriteString(run(s))
		}
		d.WriteString(`</w:p>`)
	}
	const head = `<?xml version="1.0" encoding="UTF-8" standalone="yes"?>` + "\n"
	const w = ` xmlns:w="http://schemas.openxmlformats.org/wordprocessingml/2006/main"`
	files := [][2]string{
		{"[Content_Types].xml", head + `<Types xmlns="http://schemas.openxmlformats.org/package/2006/content-types"><Default Extension="rels" ContentType="application/vnd.openxmlformats-package.relationships+xml"/><Default Extension="xml" ContentType="application/xml"/><Override PartName="/word/document.xml" ContentType="application/vnd.openxmlformats-officedocument.wordprocessingml.document.main+xml"/><Override PartName="/word/styles.xml" ContentType="application/vnd.openxmlformats-officedocument.wordprocessingml.styles+xml"/></Types>`},
		{"_rels/.rels", head + `<Relationships xmlns="http://schemas.openxmlformats.org/package/2006/relationships"><Relationship Id="rId1" Type="http://schemas.openxmlformats.org/officeDocument/2006/relationships/officeDocument" Target="word/document.xml"/></Relationships>`},
		{"word/_rels/document.xml.rels", head + `<Relationships xmlns="http://schemas.openxmlformats.org/package/2006/relationships"><Relationship Id="rId1" Type="http://schemas.openxmlformats.org/officeDocument/2006/relationships/styles" Target="styles.xml"/></Relationships>`},
		{"word/styles.xml", head + `<w:styles` + w + `><w:docDefaults><w:rPrDefault><w:rPr><w:rFonts w:ascii="Georgia" w:hAnsi="Georgia" w:cs="Georgia" w:eastAsia="Georgia"/><w:sz w:val="23"/><w:szCs w:val="23"/><w:lang w:val="en-US"/></w:rPr></w:rPrDefault><w:pPrDefault><w:pPr><w:spacing w:after="180" w:line="324" w:lineRule="auto"/></w:pPr></w:pPrDefault></w:docDefaults><w:style w:type="paragraph" w:default="1" w:styleId="Normal"><w:name w:val="Normal"/></w:style></w:styles>`},
		{"word/document.xml", head + `<w:document` + w + `><w:body>` + d.String() + `<w:sectPr><w:pgSz w:w="12240" w:h="15840"/><w:pgMar w:top="1440" w:right="1440" w:bottom="1440" w:left="1440" w:header="720" w:footer="720" w:gutter="0"/></w:sectPr></w:body></w:document>`},
	}
	var b bytes.Buffer
	z := zip.NewWriter(&b)
	for _, f := range files {
		o, err := z.Create(f[0])
		if err != nil {
			return nil, err
		}
		o.Write([]byte(f[1]))
	}
	err := z.Close()
	return b.Bytes(), err
}

func asPDF(text string) (out []byte, err error) {
	defer func() { // the library gives up loudly on a damaged font
		if r := recover(); r != nil {
			out, err = nil, fmt.Errorf("the PDF couldn't be made (%v)", r)
		}
	}()
	p := fpdf.New("P", "pt", "Letter", "")
	p.SetCreationDate(time.Unix(0, 0)) // the same text gives the same file
	p.SetModificationDate(time.Unix(0, 0))
	p.SetCatalogSort(true)
	p.SetTitle(beginning(text), true)
	p.SetCreator("Venus "+appVersion, true)
	regular := letters
	if !covered(text) { // letters Literata doesn't have: Windows' own font has many more
		if f, e := os.ReadFile(filepath.Join(os.Getenv("SystemRoot"), "Fonts", "segoeui.ttf")); e == nil {
			regular = f
		}
	}
	p.AddUTF8FontFromBytes("text", "", regular)
	p.SetMargins(76, 72, 76)
	p.SetAutoPageBreak(true, 76)
	p.SetFooterFunc(func() {
		p.SetY(-48)
		p.SetFont("text", "", 9)
		p.SetTextColor(130, 130, 130)
		p.CellFormat(0, 12, fmt.Sprint(p.PageNo()), "", 0, "C", false, 0, "")
	})
	flat := func(s string) string {
		return strings.Map(func(r rune) rune {
			if r > 0xffff || r < ' ' && r != '\n' {
				return -1 // the library can't write these
			}
			return r
		}, strings.ReplaceAll(s, "\t", "    "))
	}
	p.AddPage()
	p.SetTextColor(20, 24, 30)
	p.SetFont("text", "", 11.5)
	for _, q := range paragraphs(text) {
		p.MultiCell(0, 18.5, flat(q), "", "L", false)
		p.Ln(9)
	}
	var b bytes.Buffer
	err = p.Output(&b)
	return b.Bytes(), err
}

// covered tells whether Literata, as it is kept here, has all the letters.
func covered(text string) bool {
	for _, r := range text {
		if r >= 0x250 && (r < 0x370 || r >= 0x530) && (r < 0x2000 || r >= 0x2200) && r <= 0xffff {
			return false
		}
	}
	return true
}
