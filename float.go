package main

// The button and the small player that float above other programs, drawn point by point.

import (
	"bytes"
	_ "embed"
	"fmt"
	"image"
	"image/color"
	_ "image/png"
	"math"
	"os"
	"path/filepath"
	"strings"
	"sync"

	"golang.org/x/image/draw"
	"golang.org/x/image/font"
	"golang.org/x/image/font/opentype"
	"golang.org/x/image/math/fixed"
)

//go:embed natural.png
var iconPNG []byte

//go:embed web/fonts/literata.ttf
var letters []byte

type paper struct {
	w, h int
	k    float64 // points for each unit of the drawing
	px   []byte  // blue, green, red, alpha; already multiplied, as Windows wants it
}

type ink struct{ r, g, b, a float64 }

func tint(s string, a float64) ink {
	var r, g, b int
	fmt.Sscanf(s, "#%02x%02x%02x", &r, &g, &b)
	return ink{float64(r) / 255, float64(g) / 255, float64(b) / 255, a}
}

func newPaper(w, h, k float64) *paper {
	p := &paper{w: int(math.Ceil(w * k)), h: int(math.Ceil(h * k)), k: k}
	p.px = make([]byte, p.w*p.h*4)
	return p
}

func (p *paper) over(x, y int, c ink, cover float64) {
	a := c.a * cover
	if a <= 0 || x < 0 || y < 0 || x >= p.w || y >= p.h {
		return
	}
	q := p.px[(y*p.w+x)*4:]
	for i, v := range [4]float64{c.b, c.g, c.r, 1} {
		q[i] = byte(math.Min(255, v*a*255+float64(q[i])*(1-a)+.5))
	}
}

// shape fills everything with a distance below 0, with a smooth edge. soft makes a shadow.
func (p *paper) shape(c ink, soft float64, d func(x, y float64) float64) {
	for y := 0; y < p.h; y++ {
		for x := 0; x < p.w; x++ {
			v := d((float64(x)+.5)/p.k, (float64(y)+.5)/p.k)
			if soft > 0 {
				p.over(x, y, c, math.Pow(math.Max(0, math.Min(1, .5-v/soft)), 2))
			} else {
				p.over(x, y, c, math.Max(0, math.Min(1, .5-v*p.k)))
			}
		}
	}
}

func disc(cx, cy, r float64) func(x, y float64) float64 {
	return func(x, y float64) float64 { return math.Hypot(x-cx, y-cy) - r }
}

func ring(cx, cy, r, w float64) func(x, y float64) float64 {
	return func(x, y float64) float64 { return math.Abs(math.Hypot(x-cx, y-cy)-r) - w/2 }
}

// arc is a ring from the top round to part (0 to 1) of the way.
func arc(cx, cy, r, w, part float64) func(x, y float64) float64 {
	return func(x, y float64) float64 {
		a := math.Atan2(x-cx, cy-y)
		if a < 0 {
			a += 2 * math.Pi
		}
		if a <= part*2*math.Pi {
			return math.Abs(math.Hypot(x-cx, y-cy)-r) - w/2
		}
		e := part * 2 * math.Pi
		return math.Min(math.Hypot(x-cx-r*math.Sin(e), y-cy+r*math.Cos(e)), math.Hypot(x-cx, y-cy+r)) - w/2
	}
}

func box(l, t, r, b, round float64) func(x, y float64) float64 {
	return func(x, y float64) float64 {
		dx, dy := math.Abs(x-(l+r)/2)-(r-l)/2+round, math.Abs(y-(t+b)/2)-(b-t)/2+round
		return math.Hypot(math.Max(dx, 0), math.Max(dy, 0)) + math.Min(math.Max(dx, dy), 0) - round
	}
}

// corners is a shape with straight sides, its corners given clockwise.
func corners(v ...float64) func(x, y float64) float64 {
	return func(x, y float64) float64 {
		d := math.Inf(-1)
		for i := 0; i < len(v); i += 2 {
			j := (i + 2) % len(v)
			ex, ey := v[j]-v[i], v[j+1]-v[i+1]
			d = math.Max(d, ((x-v[i])*ey-(y-v[i+1])*ex)/math.Hypot(ex, ey))
		}
		return d - .6
	}
}

func either(a, b func(x, y float64) float64) func(x, y float64) float64 {
	return func(x, y float64) float64 { return math.Min(a(x, y), b(x, y)) }
}

func line(x1, y1, x2, y2, w float64) func(x, y float64) float64 {
	return func(x, y float64) float64 {
		dx, dy := x2-x1, y2-y1
		t := math.Max(0, math.Min(1, ((x-x1)*dx+(y-y1)*dy)/(dx*dx+dy*dy)))
		return math.Hypot(x-x1-t*dx, y-y1-t*dy) - w/2
	}
}

var planet = func() image.Image {
	m, _, err := image.Decode(bytes.NewReader(iconPNG))
	if err != nil {
		panic(err)
	}
	return m
}()

var typeface = func() *opentype.Font {
	f, err := opentype.Parse(letters)
	if err != nil {
		panic(err)
	}
	return f
}()

func (p *paper) planet(cx, cy, r float64, gas string) {
	to := tint(gas, 1)
	n := int(math.Round(2 * r * p.k))
	m := image.NewRGBA(image.Rect(0, 0, n, n))
	draw.CatmullRom.Scale(m, m.Bounds(), planet, planet.Bounds(), draw.Src, nil)
	x0, y0 := int(math.Round((cx-r)*p.k)), int(math.Round((cy-r)*p.k))
	for y := 0; y < n; y++ {
		for x := 0; x < n; x++ {
			c := color.NRGBAModel.Convert(m.At(x, y)).(color.NRGBA)
			i := ink{float64(c.R) / 255, float64(c.G) / 255, float64(c.B) / 255, float64(c.A) / 255}
			if gas != "none" {
				g := .3*i.r + .55*i.g + .15*i.b
				f := func(v, w float64) float64 { return math.Min(1, .82*(v*g*1.2+g*g*g*.4)+.18*w) }
				i.r, i.g, i.b = f(to.r, i.r), f(to.g, i.g), f(to.b, i.b)
			}
			p.over(x0+x, y0+y, i, 1)
		}
	}
}

func (p *paper) text(s string, cx, base, size float64, c ink) {
	f, err := opentype.NewFace(typeface, &opentype.FaceOptions{Size: size * p.k, DPI: 72, Hinting: font.HintingNone})
	if err != nil {
		return
	}
	defer f.Close()
	m := image.NewAlpha(image.Rect(0, 0, p.w, p.h))
	d := font.Drawer{Dst: m, Src: image.Opaque, Face: f}
	d.Dot = fixed.Point26_6{X: fixed.Int26_6(cx*p.k*64) - d.MeasureString(s)/2, Y: fixed.Int26_6(base * p.k * 64)}
	d.DrawString(s)
	for y := 0; y < p.h; y++ {
		for x := 0; x < p.w; x++ {
			if a := m.AlphaAt(x, y).A; a > 0 {
				p.over(x, y, c, float64(a)/255)
			}
		}
	}
}

func shine(c ink) float64 { return .3*c.r + .59*c.g + .11*c.b }

// onto is what can be seen on a color.
func onto(c ink) ink {
	if shine(c) > .5 {
		return tint("#241503", 1)
	}
	return tint("#ffffff", 1)
}

const buttonSize = 46.

// drawButton: Venus itself, with a small sign that says it reads.
func drawButton(k float64, colors [6]string) *paper {
	p := newPaper(buttonSize, buttonSize, k)
	dark, line, cream := tint(colors[0], .97), tint(colors[1], 1), tint(colors[2], 1)
	c := buttonSize / 2
	p.shape(tint("#000000", .55), 7, disc(c, c+1.5, 19))
	p.shape(dark, 0, disc(c, c, 18.5))
	p.planet(c, c, 16.5, colors[4])
	p.shape(ink{line.r, line.g, line.b, .85}, 0, ring(c, c, 18, 1.2))
	p.shape(cream, 0, disc(c+12, c+12, 8.5))
	p.shape(onto(cream), 0, corners(c+9.6, c+8.2, c+16.2, c+12, c+9.6, c+15.8))
	return p
}

const barWide, barHigh, dotSize = 420., 108., 72.

const barRow = 64. // how far down its buttons are

// where the bar's buttons are: their middle, from the left
var barParts = []struct {
	x    float64
	name string
}{{106, "back"}, {146, "toggle"}, {186, "next"}, {232, "speed"}, {276, "save"}, {314, "open"}, {350, "small"}, {386, "close"}}

// barPart tells what was clicked. The planet opens the window; the words above the buttons do nothing.
func barPart(x, y float64) string {
	if x < 82 {
		return "open"
	}
	best, d := "", 21.
	if y > 44 {
		for _, p := range barParts {
			if v := math.Abs(p.x - x); v < d {
				best, d = p.name, v
			}
		}
	}
	return best
}

func speedName(v float64) string {
	return strings.TrimSuffix(strings.TrimRight(fmt.Sprintf("%.2f", v), "0"), ".") + "×"
}

// drawMark is a color that is laid over a word of a page; the word stays readable under it.
func drawMark(w, h int, c string) *paper {
	p := &paper{w, h, 1, make([]byte, w*h*4)}
	p.shape(tint(c, .42), 0, box(0, 0, float64(w), float64(h), math.Min(5, float64(h)/5)))
	return p
}

// signs draws what the big button does now, around a point.
func (p *paper) signs(n now, c ink, x, y, k float64) {
	switch {
	case n.Active && n.Waking && !n.Paused:
		for i := -1.; i <= 1; i++ {
			p.shape(c, 0, disc(x+i*7*k, y, 2.1*k))
		}
	case !n.Active || n.Paused:
		p.shape(c, 0, corners(x-4*k, y-7.5*k, x+7*k, y, x-4*k, y+7.5*k))
	default:
		p.shape(c, 0, either(box(x-6.2*k, y-7*k, x-2*k, y+7*k, 1), box(x+2*k, y-7*k, x+6.2*k, y+7*k, 1)))
	}
}

func inks(colors [6]string) (dark, rose, cream, pale, mark ink) {
	dark, rose, cream, pale = tint(colors[0], .97), tint(colors[1], 1), tint(colors[2], 1), tint(colors[3], 1)
	mark = cream
	if math.Abs(shine(cream)-shine(dark)) < .22 {
		mark = rose
	}
	return
}

// drawDot is the player at its smallest: the planet, and how far the reading is.
func drawDot(k float64, n now, colors [6]string) *paper {
	p := newPaper(dotSize, dotSize, k)
	dark, rose, cream, _, mark := inks(colors)
	c := dotSize / 2
	p.shape(tint("#000000", .5), 9, disc(c, c+2, 31))
	p.shape(dark, 0, disc(c, c, 30))
	p.planet(c, c, 23.5, colors[4])
	p.shape(ink{rose.r, rose.g, rose.b, .3}, 0, ring(c, c, 27.5, 2.2))
	if n.Active && n.Part > 0 {
		p.shape(mark, 0, arc(c, c, 27.5, 2.8, math.Min(1, n.Part)))
	}
	if n.Active {
		p.shape(cream, 0, disc(c+19, c+19, 10))
		p.signs(n, onto(cream), c+19, c+19, .62)
	}
	return p
}

// drawBar is the small player, without the words, which change more often than the rest.
func drawBar(k float64, n now, speed float64, saved bool, colors [6]string) *paper {
	p := newPaper(barWide, barHigh, k)
	dark, rose, cream, pale, mark := inks(colors)
	m := barRow
	p.shape(tint("#000000", .5), 14, box(8, 11, barWide-8, barHigh-9, 24))
	p.shape(dark, 0, box(8, 8, barWide-8, barHigh-12, 24))
	p.shape(ink{rose.r, rose.g, rose.b, .3}, 0, func(x, y float64) float64 { return math.Abs(box(8.5, 8.5, barWide-8.5, barHigh-12.5, 23.5)(x, y)) - .5 })
	mid := (barHigh - 4) / 2
	p.planet(48, mid, 26, colors[4])
	p.shape(ink{rose.r, rose.g, rose.b, .28}, 0, ring(48, mid, 30, 2.2))
	if n.Active && n.Part > 0 {
		p.shape(mark, 0, arc(48, mid, 30, 2.8, math.Min(1, n.Part)))
	}
	skips := pale
	if !n.Active {
		skips.a = .35
	}
	p.shape(skips, 0, either(corners(112, m-7, 112, m+7, 102, m), box(98.6, m-7, 101, m+7, .8)))
	p.shape(cream, 0, disc(146, m, 17))
	p.signs(n, onto(cream), 146, m, 1)
	p.shape(skips, 0, either(corners(180, m-7, 190, m, 180, m+7), box(191, m-7, 193.4, m+7, .8)))
	p.text(speedName(speed), 232, m+6.5, 19, pale)
	// a bookmark, filled once the text is saved
	flag := either(either(line(270.5, m-8, 281.5, m-8, 1.9), either(line(270.5, m-8, 270.5, m+8, 1.9), line(281.5, m-8, 281.5, m+8, 1.9))), either(line(270.5, m+8, 276, m+3.2, 1.9), line(281.5, m+8, 276, m+3.2, 1.9)))
	if saved {
		p.shape(mark, 0, either(flag, either(box(270.5, m-8, 281.5, m+3.4, .5), either(corners(271, m+2, 275.6, m+2, 271, m+6.6), corners(276.4, m+2, 281, m+2, 281, m+6.6)))))
	} else {
		if !n.Active {
			flag = disc(-99, -99, 1)
		}
		p.shape(pale, 0, flag)
	}
	quiet := ink{pale.r, pale.g, pale.b, .8}
	// larger: two corners pulled apart
	p.shape(quiet, 0, either(either(line(310, m+4, 318, m-4, 1.8), either(line(313, m-6, 320, m-6, 1.8), line(320, m-6, 320, m+1, 1.8))), either(line(308, m-1, 308, m+6, 1.8), line(308, m+6, 315, m+6, 1.8))))
	p.shape(quiet, 0, line(344.5, m+5, 355.5, m+5, 1.9))
	p.shape(quiet, 0, either(line(380.5, m-5.5, 391.5, m+5.5, 1.9), line(391.5, m-5.5, 380.5, m+5.5, 1.9)))
	return p
}

// lettered finds a font that has the letters: Literata, or Windows' own.
var windowsFont = sync.OnceValue(func() *opentype.Font {
	b, err := os.ReadFile(filepath.Join(os.Getenv("SystemRoot"), "Fonts", "segoeui.ttf"))
	if err != nil {
		return typeface
	}
	f, err := opentype.Parse(b)
	if err != nil {
		return typeface
	}
	return f
})

// words writes one line above the buttons: the part of the sentence with the word being said in it.
func (p *paper) words(s string, from, to int, colors [6]string) {
	dark, _, _, pale, _ := inks(colors)
	mark := tint(colors[5], 1)
	if math.Abs(shine(mark)-shine(dark)) < .3 { // it has to be readable as a letter color too
		mark = pale
	}
	f := typeface
	if !covered(s) {
		f = windowsFont()
	}
	face, err := opentype.NewFace(f, &opentype.FaceOptions{Size: 14.5 * p.k, DPI: 72, Hinting: font.HintingNone})
	if err != nil {
		return
	}
	defer face.Close()
	const left, wide = 92., 304.
	type bit struct {
		s   string
		lit bool
	}
	most := fixed.Int26_6(wide * p.k * 64)
	space := font.MeasureString(face, " ")
	var row []bit
	var used fixed.Int26_6
	done := false
	for i := 0; i < len(s); { // whole words, a line at a time, until the one with the lit word
		for i < len(s) && (s[i] == ' ' || s[i] == '\n' || s[i] == '\t' || s[i] == '\r') {
			i++
		}
		j := i
		for j < len(s) && s[j] != ' ' && s[j] != '\n' && s[j] != '\t' && s[j] != '\r' {
			j++
		}
		if j == i {
			break
		}
		w := font.MeasureString(face, s[i:j])
		if len(row) > 0 && used+space+w > most {
			if done || from >= to {
				break
			}
			row, used = nil, 0
		}
		lit := from < to && i < to && j > from
		done = done || lit
		row = append(row, bit{s[i:j], lit})
		used += space + w
		i = j
	}
	x := fixed.Int26_6(left * p.k * 64)
	for _, b := range row {
		c := ink{pale.r, pale.g, pale.b, .82}
		if b.lit {
			c = mark
		}
		m := image.NewAlpha(image.Rect(0, 0, p.w, int(42*p.k)))
		d := font.Drawer{Dst: m, Src: image.Opaque, Face: face, Dot: fixed.Point26_6{X: x, Y: fixed.Int26_6(33 * p.k * 64)}}
		x += font.MeasureString(face, b.s) + space
		d.DrawString(b.s)
		for yy := int(16 * p.k); yy < m.Rect.Max.Y; yy++ {
			for xx := max(0, (d.Dot.X-font.MeasureString(face, b.s)).Floor()-2); xx < min(int((left+wide)*p.k), d.Dot.X.Ceil()+2); xx++ {
				if a := m.AlphaAt(xx, yy).A; a > 0 {
					p.over(xx, yy, c, float64(a)/255)
				}
			}
		}
	}
}
