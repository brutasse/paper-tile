package main

import (
	"bytes"
	"image"
	"image/color"
	"image/png"
	"math"
	"strings"
	"testing"
)

var red = color.RGBA{255, 0, 0, 255}
var black = color.RGBA{0, 0, 0, 255}

// TestSeamless checks scale consistency: rendering the same tile at 2x
// resolution must equal the 1x render at the matching even pixels.
func TestSeamless(t *testing.T) {
	for _, pat := range Patterns {
		for _, seed := range []uint64{1, 42, 987654} {
			tile := Build(pat, seed)
			r1 := rasterize(tile.Shapes, tile.Pal.BG, tile.W, tile.H, 2)
			r2 := rasterize(tile.Shapes, tile.Pal.BG, tile.W, tile.H, 4)
			w1, h1 := r1.Bounds().Dx(), r1.Bounds().Dy()
			w2, h2 := r2.Bounds().Dx(), r2.Bounds().Dy()
			for y := 0; y < h1 && 2*y < h2; y++ {
				for x := 0; x < w1 && 2*x < w2; x++ {
					i1 := (y*w1 + x) * 4
					i2 := ((2*y)*w2 + 2*x) * 4
					if !bytes.Equal(r1.Pix[i1:i1+4], r2.Pix[i2:i2+4]) {
						t.Fatalf("%s seed=%d: pixel (%d,%d) differs: 1x=%v 2x=%v",
							pat, seed, x, y, r1.Pix[i1:i1+4], r2.Pix[i2:i2+4])
					}
				}
			}
		}
	}
}

// TestEdgeConsistency checks that every shape crossing a tile edge has
// its translated continuation present in the (wrapped) tile, with
// matching geometry and color. That is the exact condition for the tile
// to be seamless under tiling, and it catches patterns whose period does
// not divide the tile (e.g. a honeycomb on a square tile).
func TestEdgeConsistency(t *testing.T) {
	const eps = 1e-9
	for _, pat := range Patterns {
		for _, seed := range []uint64{1, 42, 987654} {
			r := newSM64(seed)
			pal := MakePalette(r, PaletteOpts{})
			sh, w, h := shapesFor(pat, r, pal)
			wsh := wrapped(sh, w, h)
			for _, s := range sh {
				x0, y0, x1, y1 := s.BBox()
				if x0 >= w || x1 <= 0 || y0 >= h || y1 <= 0 {
					continue // not visible in the tile
				}
				if x1 > w+eps {
					requireContinuation(t, pat, seed, wsh, shift(s, -w, 0), eps, "right")
				}
				if x0 < -eps {
					requireContinuation(t, pat, seed, wsh, shift(s, w, 0), eps, "left")
				}
				if y1 > h+eps {
					requireContinuation(t, pat, seed, wsh, shift(s, 0, -h), eps, "bottom")
				}
				if y0 < -eps {
					requireContinuation(t, pat, seed, wsh, shift(s, 0, h), eps, "top")
				}
			}
		}
	}
}

func requireContinuation(t *testing.T, pat string, seed uint64, sh []Shape, want Shape, eps float64, edge string) {
	t.Helper()
	for _, s := range sh {
		if shapeClose(s, want, eps) {
			return
		}
	}
	t.Fatalf("%s seed=%d: %s-edge shape has no matching continuation in the tile", pat, seed, edge)
}

func shapeClose(a, b Shape, eps float64) bool {
	switch av := a.(type) {
	case poly:
		bv, ok := b.(poly)
		if !ok || av.col != bv.col || len(av.pts) != len(bv.pts) {
			return false
		}
		for i := range av.pts {
			if math.Abs(av.pts[i][0]-bv.pts[i][0]) > eps || math.Abs(av.pts[i][1]-bv.pts[i][1]) > eps {
				return false
			}
		}
		return true
	case disc:
		bv, ok := b.(disc)
		if !ok || av.col != bv.col {
			return false
		}
		return math.Abs(av.cx-bv.cx) <= eps && math.Abs(av.cy-bv.cy) <= eps && math.Abs(av.r-bv.r) <= eps
	case ellipse:
		bv, ok := b.(ellipse)
		if !ok || av.col != bv.col {
			return false
		}
		return math.Abs(av.cx-bv.cx) <= eps && math.Abs(av.cy-bv.cy) <= eps &&
			math.Abs(av.rx-bv.rx) <= eps && math.Abs(av.ry-bv.ry) <= eps
	}
	return false
}

// wrap2 is wrapped() over a 2h-tall window: copies are shifted by one
// period (±w, ±h) but kept when they intersect [0, w) x [0, 2h).
func wrap2(sh []Shape, w, h float64) []Shape {
	var out []Shape
	for _, s := range sh {
		x0, y0, x1, y1 := s.BBox()
		for dx := -1; dx <= 1; dx++ {
			for dy := -1; dy <= 1; dy++ {
				ox, oy := float64(dx)*w, float64(dy)*h
				if x0+ox >= w || x1+ox <= 0 || y0+oy >= 2*h || y1+oy <= 0 {
					continue
				}
				out = append(out, shift(s, ox, oy))
			}
		}
	}
	return out
}

// TestTileSeam checks the property hyprpaper's tile mode relies on:
// after snapping, the rasterized tile repeats pixel-exactly, so a
// pattern rendered over two tile heights must equal its own top half.
func TestTileSeam(t *testing.T) {
	for _, pat := range Patterns {
		for _, seed := range []uint64{1, 42, 987654} {
			for _, scale := range []int{48, 64, 96} {
				r := newSM64(seed)
				pal := MakePalette(r, PaletteOpts{})
				sh, w, h := shapesFor(pat, r, pal)
				sh, h = snap(sh, h, scale)
				period := h * float64(scale)
				if math.Abs(period-math.Round(period)) > 1e-9 {
					t.Fatalf("%s seed=%d scale=%d: tile height %v is not an integer pixel count after snap", pat, seed, scale, period)
				}
				img := rasterize(wrap2(sh, w, h), pal.BG, w, 2*h, scale)
				pw, ph := img.Bounds().Dx(), img.Bounds().Dy()/2
				for y := 0; y < ph; y++ {
					top := (y + ph) * pw
					for x := 0; x < pw; x++ {
						i, j := y*pw+x, top+x
						if !bytes.Equal(img.Pix[i*4:i*4+4], img.Pix[j*4:j*4+4]) {
							t.Fatalf("%s seed=%d scale=%d: seam mismatch at (%d,%d): %v != %v",
								pat, seed, scale, x, y, img.Pix[i*4:i*4+4], img.Pix[j*4:j*4+4])
						}
					}
				}
			}
		}
	}
}

// TestSmooth checks the wallpaper path (rasterize at scale·aa, downsample
// by aa): the smoothed tile must still repeat pixel-exactly, and must
// actually smooth — a boundary with irrational slope produces blend
// colors, while every color stays inside the palette's hull.
func TestSmooth(t *testing.T) {
	const aa = 4
	for _, pat := range Patterns {
		for _, seed := range []uint64{1, 42} {
			for _, scale := range []int{48, 96} {
				r := newSM64(seed)
				pal := MakePalette(r, PaletteOpts{})
				sh, w, h := shapesFor(pat, r, pal)
				sh, h = snap(sh, h, scale)
				big := rasterize(wrap2(sh, w, h), pal.BG, w, 2*h, scale*aa)
				img := downsample(big, aa)
				pw, ph := img.Bounds().Dx(), img.Bounds().Dy()/2
				for y := 0; y < ph; y++ {
					top := (y + ph) * pw
					for x := 0; x < pw; x++ {
						i, j := y*pw+x, top+x
						if !bytes.Equal(img.Pix[i*4:i*4+4], img.Pix[j*4:j*4+4]) {
							t.Fatalf("%s seed=%d scale=%d: smoothed seam mismatch at (%d,%d)",
								pat, seed, scale, x, y)
						}
					}
				}
			}
		}
	}

	// Hexagon edges have slope sqrt(3): smoothing must blend them.
	r := newSM64(1)
	pal := MakePalette(r, PaletteOpts{})
	sh, w, h := shapesFor("hexagons", r, pal)
	sh, h = snap(sh, h, 48)
	big := rasterize(wrapped(sh, w, h), pal.BG, w, h, 48*aa)
	img := downsample(big, aa)

	var lo, hi [3]uint8
	lo = [3]uint8{255, 255, 255}
	all := append([]color.RGBA{pal.BG}, pal.Tones[:]...)
	for _, c := range all {
		ch := [3]uint8{c.R, c.G, c.B}
		for i := 0; i < 3; i++ {
			if ch[i] < lo[i] {
				lo[i] = ch[i]
			}
			if ch[i] > hi[i] {
				hi[i] = ch[i]
			}
		}
	}
	seen := map[color.RGBA]bool{}
	for i := 0; i < len(img.Pix); i += 4 {
		c := color.RGBA{img.Pix[i], img.Pix[i+1], img.Pix[i+2], img.Pix[i+3]}
		seen[c] = true
		ch := [3]uint8{c.R, c.G, c.B}
		for i := 0; i < 3; i++ {
			if ch[i] < lo[i] || ch[i] > hi[i] {
				t.Fatalf("color %v outside palette hull [%v, %v]", c, lo, hi)
			}
		}
	}
	if len(seen) < 3 {
		t.Fatalf("smoothing produced %d colors; expected blends beyond the palette", len(seen))
	}
	if !seen[pal.BG] {
		t.Fatal("background color missing from smoothed tile")
	}
}

// TestDownsample checks the averaging: a 4x4 block half red, half black
// must average to the 50% blend.
func TestDownsample(t *testing.T) {
	src := image.NewRGBA(image.Rect(0, 0, 4, 4))
	for y := 0; y < 4; y++ {
		for x := 0; x < 4; x++ {
			c := black
			if x < 2 {
				c = red
			}
			src.SetRGBA(x, y, c)
		}
	}
	dst := downsample(src, 4)
	if dst.Bounds().Dx() != 1 || dst.Bounds().Dy() != 1 {
		t.Fatalf("downsampled size = %v, want 1x1", dst.Bounds())
	}
	if got := dst.RGBAAt(0, 0); got != (color.RGBA{127, 0, 0, 255}) {
		t.Fatalf("downsampled color = %v, want 50%% red blend", got)
	}
}

// TestRasterWrap checks that a shape crossing an edge appears on the
// opposite edge.
func TestRasterWrap(t *testing.T) {
	n := tileW
	scale := 8
	// Disc centered exactly on the right edge (x = n), radius 1, at
	// logical y = 4 (pixel row 4*scale).
	sh := wrapped([]Shape{disc{float64(n), 4, 1, red}}, float64(n), float64(n))
	img := rasterize(sh, black, float64(n), float64(n), scale)
	// Wrap continues on the left edge.
	if got := img.At(0, 4*scale); got != red {
		t.Fatalf("right-edge disc did not wrap to left edge, got %v", got)
	}
	// And the original part is on the right edge.
	if got := img.At(n*scale-1, 4*scale); got != red {
		t.Fatalf("right-edge disc missing on right edge, got %v", got)
	}
	// Far interior is uncolored.
	if got := img.At(n/2*scale, 4*scale); got != black {
		t.Fatalf("center should be uncolored, got %v", got)
	}
	// Disc centered on the top edge (y = 0): must wrap to the bottom.
	sh = wrapped([]Shape{disc{4, 0, 0.5, red}}, float64(n), float64(n))
	img = rasterize(sh, black, float64(n), float64(n), scale)
	if got := img.At(4*scale, n*scale-1); got != red {
		t.Fatalf("top-edge disc did not wrap to bottom edge, got %v", got)
	}
}

// TestHerringboneCovers checks that the herringbone bricks tile the unit
// grid exactly: all bricks filled must cover every pixel.
func TestHerringboneCovers(t *testing.T) {
	var sh []Shape
	for _, br := range herringboneBricks(8) {
		sh = append(sh, poly{rect(br.x0, br.y0, br.x1, br.y1), red})
	}
	sh = wrapped(sh, float64(tileW), float64(tileW))
	img := rasterize(sh, black, float64(tileW), float64(tileW), 4)
	w, h := img.Bounds().Dx(), img.Bounds().Dy()
	for y := 0; y < h; y++ {
		for x := 0; x < w; x++ {
			if img.At(x, y) != red {
				t.Fatalf("uncovered pixel at (%d,%d)", x, y)
			}
		}
	}
}

func TestDeterministic(t *testing.T) {
	a, pa := Build("chevron", 5), Build("chevron", 5)
	if !shapesEqual(a.Shapes, pa.Shapes) {
		t.Fatal("same seed produced different shapes")
	}
	if a.Pal != pa.Pal {
		t.Fatal("same seed produced different palettes")
	}
}

func shapesEqual(a, b []Shape) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		switch av := a[i].(type) {
		case poly:
			bv, ok := b[i].(poly)
			if !ok || av.col != bv.col || !ptsEqual(av.pts, bv.pts) {
				return false
			}
		case disc:
			bv, ok := b[i].(disc)
			if !ok || av != bv {
				return false
			}
		}
	}
	return true
}

func ptsEqual(a, b [][2]float64) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		if a[i] != b[i] {
			return false
		}
	}
	return true
}

// TestPatternsUseInk checks no pattern degenerates to a flat tile.
func TestPatternsUseInk(t *testing.T) {
	for _, pat := range Patterns {
		tile := Build(pat, 7)
		img := rasterize(tile.Shapes, tile.Pal.BG, tile.W, tile.H, 4)
		seen := map[color.RGBA]bool{}
		for i := 0; i < len(img.Pix); i += 4 {
			seen[color.RGBA{img.Pix[i], img.Pix[i+1], img.Pix[i+2], img.Pix[i+3]}] = true
		}
		if len(seen) < 2 {
			t.Fatalf("%s seed=7: tile uses a single color", pat)
		}
	}
}

func TestPNG(t *testing.T) {
	tile := Build("hexagons", 5)
	img := rasterize(tile.Shapes, tile.Pal.BG, tile.W, tile.H, 32)
	var buf bytes.Buffer
	if err := png.Encode(&buf, img); err != nil {
		t.Fatal(err)
	}
	dec, err := png.Decode(bytes.NewReader(buf.Bytes()))
	if err != nil {
		t.Fatal(err)
	}
	if dec.Bounds() != img.Bounds() {
		t.Fatalf("size mismatch: %v vs %v", dec.Bounds(), img.Bounds())
	}
	for i := 0; i < len(img.Pix); i += 4 {
		if img.Pix[i+3] != 255 {
			t.Fatal("tile has translucent pixels")
		}
	}
}

func TestMoodForHour(t *testing.T) {
	for hour, want := range map[int]Mood{
		0: MoodDark, 5: MoodDark,
		6: MoodDusk, 7: MoodDusk,
		8: MoodPaper, 12: MoodPaper, 19: MoodPaper,
		20: MoodDusk, 21: MoodDusk,
		22: MoodDark, 23: MoodDark,
	} {
		if got := moodForHour(hour); got != want {
			t.Errorf("moodForHour(%d) = %q, want %q", hour, got, want)
		}
	}
}

func TestSVG(t *testing.T) {
	for _, pat := range Patterns {
		tile := Build(pat, 3)
		s := svgTile(tile.Shapes, tile.Pal.BG, tile.W, tile.H, 64)
		for _, want := range []string{`<svg`, `width="512"`, `viewBox="0 0 8`, `<rect`} {
			if !strings.Contains(s, want) {
				t.Fatalf("%s: SVG missing %q", pat, want)
			}
		}
	}
}

func TestPalette(t *testing.T) {
	mean := func(c color.RGBA) int { return int(c.R) + int(c.G) + int(c.B) }
	for i := 0; i < 200; i++ {
		for _, mood := range []Mood{MoodPaper, MoodDark, MoodDusk} {
			r := newSM64(uint64(i) * 7919 + 1)
			p := MakePalette(r, PaletteOpts{Mood: mood})
			switch mood {
			case MoodPaper:
				if mean(p.BG) < 612 { // 0.8 of full scale
					t.Fatalf("paper bg too dark: mean %d", mean(p.BG))
				}
			case MoodDark:
				if mean(p.BG) > 229 { // 0.3 of full scale
					t.Fatalf("dark bg too light: mean %d", mean(p.BG))
				}
			case MoodDusk:
				if mean(p.BG) < 267 || mean(p.BG) > 573 { // 0.35-0.75 of full scale
					t.Fatalf("dusk bg out of band: mean %d", mean(p.BG))
				}
			}
			for _, tone := range p.Tones {
				d := mean(tone) - mean(p.BG)
				if d < 0 {
					d = -d
				}
				// soft but readable contrast (the subtlest tone is
				// intentionally low-contrast)
				if d < 60 || d > 530 {
					t.Fatalf("mood %s: tone contrast out of band: %d", mood, d)
				}
			}
		}
	}
}
