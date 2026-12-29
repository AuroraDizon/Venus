package main

import "testing"

func TestButtonPlace(t *testing.T) {
	for _, size := range []float64{1, 3.5} {
		for _, p := range [][2]int{{500, 500}, {1910, 500}, {500, 5}, {1915, 3}, {3, 1035}, {1915, 1035}} {
			const w = 60
			x, y := buttonPlace(p[0], p[1], w, 1, size, 0, 0, 1920, 1040)
			if x < 0 || y < 0 || x+w > 1920 || y+w > 1040 {
				t.Error("off the screen", size, p, x, y)
			}
			// the pointer covers a part to the right and down from its tip
			if x+w > p[0] && y+w > p[1] && x < p[0]+int(18*size) && y < p[1]+int(26*size) {
				t.Error("under the pointer", size, p, x, y)
			}
		}
	}
}

func TestBarParts(t *testing.T) {
	for _, p := range barParts {
		if g := barPart(p.x, barRow); g != p.name {
			t.Error(p.name, g)
		}
	}
	if barPart(40, 20) != "open" || barPart(200, 25) != "" {
		t.Error("the planet or the words do the wrong thing")
	}
}
