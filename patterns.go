package main

import (
	"image/color"
	"math"
)

// tileW is the logical tile width in units. Patterns are periodic over
// the tile [0, tileW) x [0, H); H is per pattern (most are tileW too).
const tileW = 8

var Patterns = []string{
	"chevron", "triangles", "losange", "hexagons", "cubes",
	"herringbone", "scallops", "gingham", "crosshatch",
}

// Tile is one generated wallpaper tile: wrapped shapes over a palette,
// with its logical size. The pattern is periodic over the tile, so it
// repeats seamlessly under any tiling.
type Tile struct {
	Shapes []Shape
	Pal    Palette
	W, H   float64
}

// BuildOpts produces the tile for a pattern and seed, with palette
// overrides.
func BuildOpts(pat string, seed uint64, opts PaletteOpts) Tile {
	r := newSM64(seed)
	pal := MakePalette(r, opts)
	sh, w, h := shapesFor(pat, r, pal)
	return Tile{wrapped(sh, w, h), pal, w, h}
}

// Build produces the tile for a pattern and seed with a random palette.
func Build(pat string, seed uint64) Tile {
	return BuildOpts(pat, seed, PaletteOpts{})
}

// shapesFor builds the raw (unwrapped) shapes for a pattern, plus the
// tile's logical size.
func shapesFor(pat string, r *sm64, pal Palette) ([]Shape, float64, float64) {
	w, h := float64(tileW), float64(tileW)
	var sh []Shape
	switch pat {
	case "chevron":
		sh = bChevron(r, pal)
	case "triangles":
		sh, _, h = bTriangles(r, pal)
	case "losange":
		sh, _, h = bLosange(r, pal)
	case "hexagons":
		sh, _, h = bHexagons(r, pal)
	case "cubes":
		sh, _, h = bCubes(r, pal)
	case "herringbone":
		sh = bHerringbone(r, pal)
	case "scallops":
		sh = bScallops(r, pal)
	case "gingham":
		sh = bGingham(r, pal)
	case "crosshatch":
		sh = bCrosshatch(r, pal)
	}
	return sh, w, h
}

func pickInk(r *sm64, pal Palette) color.RGBA {
	return pal.Tones[r.Int(3)]
}

func pickTwo(r *sm64, pal Palette) (color.RGBA, color.RGBA) {
	i := r.Int(3)
	j := (i + 1 + r.Int(2)) % 3
	return pal.Tones[i], pal.Tones[j]
}

func rect(x0, y0, x1, y1 float64) [][2]float64 {
	return [][2]float64{{x0, y0}, {x1, y0}, {x1, y1}, {x0, y1}}
}

// bChevron: zigzag bands. The band boundaries are triangle waves, so
// adjacent bands interlock exactly. Horizontal period 2 strips, vertical
// period m rows, both of which divide the tile.
func bChevron(r *sm64, pal Palette) []Shape {
	m := r.Pick([]int{2, 3})
	kx := r.Pick([]int{4, 8})
	t := r.Pick([]int{2, 4})
	ky := m * t
	c := float64(tileW) / float64(kx)
	h := float64(tileW) / float64(ky)
	a := h / 2

	var cols []color.RGBA
	if m == 2 {
		cols = []color.RGBA{pal.BG, pickInk(r, pal)}
	} else {
		a1, a2 := pickTwo(r, pal)
		cols = []color.RGBA{pal.BG, a1, a2}
	}

	var sh []Shape
	// One extra row above the tile: its lower part is the continuation
	// of the zigzag across the top edge.
	for i := -1; i < ky; i++ {
		col := cols[mod(i, m)]
		for j := 0; j < kx; j++ {
			x0 := float64(j) * c
			ib := float64(i) * h
			ib2 := float64(i+1) * h
			sh = append(sh, poly{
				pts: [][2]float64{
					{x0, ib + a}, {x0 + c/2, ib}, {x0 + c, ib + a},
					{x0 + c, ib2 + a}, {x0 + c/2, ib2}, {x0, ib2 + a},
				},
				col: col,
			})
		}
	}
	return sh
}

// bTriangles: equilateral triangle grid. Lattice points at
// (i*a + (j&1)*a/2, j*h) with h = sqrt(3)/2*a; each cell holds an
// up-pointing triangle, which are filled. Period: 1 column, 2 rows, so
// the tile is 8 wide by 2*m rows tall.
func bTriangles(r *sm64, pal Palette) ([]Shape, float64, float64) {
	k := r.Pick([]int{4, 6, 8})
	m := triRows(k, r) // row pairs
	a := float64(tileW) / float64(k)
	h := math.Sqrt(3) / 2 * a
	ink := pickInk(r, pal)
	var sh []Shape
	for j := 0; j < 2*m; j++ {
		off := 0.0
		if mod(j, 2) != 0 {
			off = a / 2
		}
		y := float64(j) * h
		for i := -1; i < k; i++ {
			x := float64(i)*a + off
			sh = append(sh, poly{
				pts: [][2]float64{{x, y}, {x + a, y}, {x + a/2, y + h}},
				col: ink,
			})
		}
	}
	return sh, float64(tileW), 2 * float64(m) * h
}

// triRows picks the number of row pairs so the tile aspect stays close
// to square.
func triRows(k int, r *sm64) int {
	switch k {
	case 4:
		return 2
	case 6:
		return r.Pick([]int{2, 3})
	default:
		return r.Pick([]int{3, 4})
	}
}

// bLosange: a lozenge tiling — a square grid squeezed into congruent
// rhombi, tiled edge to edge: at every vertex the two wide angles of
// neighboring lozenges meet with no gap. The acute angle theta is one
// random value per tile, chosen so cos(theta) = p/q is rational, which
// makes the row offset close up exactly: after R rows the offset is a
// whole number of tile widths. R = q, doubled when p+q is odd so the
// parity coloring survives the vertical wrap. The tile is 2m lozenges
// wide and R rows tall, square only for special (p, q, m) — like the
// hexagons' tile, it may be rectangular.
func bLosange(r *sm64, pal Palette) ([]Shape, float64, float64) {
	p, q, m := losangeGrid(r)
	s := float64(tileW) / (2 * float64(m))
	sinT := math.Sqrt(float64(q*q-p*p)) / float64(q)
	cosT := float64(p) / float64(q)
	h := s * sinT // row height
	R := q
	if (p+q)%2 == 1 {
		R = 2 * q
	}
	W := float64(tileW)
	H := float64(R) * h
	ring := r.Bool(0.5)
	ink := pickInk(r, pal)
	// Row j: lozenge i has corners at (i*s + j*s*cosT, j*h) plus
	// (s, 0) and (s*cosT, h). One column of margin on each side;
	// wrapped() supplies the rest of the neighborhood.
	var sh []Shape
	for j := 0; j < R; j++ {
		off := float64(j) * s * cosT
		y := float64(j) * h
		for i := -1; i <= 2*m; i++ {
			x := float64(i)*s + off
			pts := [][2]float64{
				{x, y}, {x + s, y},
				{x + s + s*cosT, y + h}, {x + s*cosT, y + h},
			}
			if mod(i+j, 2) == 0 {
				sh = append(sh, poly{pts, ink})
			} else if ring {
				sh = append(sh, poly{pts, ink})
				cx, cy := x+s/2+s*cosT/2, y+h/2
				var inner [][2]float64
				for _, pt := range pts {
					inner = append(inner, [2]float64{cx + 0.62*(pt[0]-cx), cy + 0.62*(pt[1]-cy)})
				}
				sh = append(sh, poly{inner, pal.BG})
			}
		}
	}
	return sh, W, H
}

// losangeGrid picks the squeezed-square lozenge tiling: cos(theta) =
// p/q (theta the acute angle) and 2m lozenges per row.
func losangeGrid(r *sm64) (p, q, m int) {
	switch r.Int(4) {
	case 0: // theta = 60 degrees
		p, q = 1, 2
		m = r.Pick([]int{2, 3, 4})
	case 1: // theta = 70.5 degrees
		p, q = 1, 3
		m = r.Pick([]int{2, 3})
	case 2: // theta = 78.5 degrees
		p, q = 1, 5
		m = r.Pick([]int{2, 3, 4})
	default: // theta = 53.1 degrees
		p, q = 3, 5
		m = r.Pick([]int{2, 3, 4})
	}
	return
}

type hexCell struct {
	x, y float64
	i, j int
}

// hexGrid picks a pointy-top honeycomb that is exactly periodic over an
// 8 x (3*ky*rad) tile: kx hexagon columns, 2*ky rows. A square tile is
// impossible (the period ratio involves sqrt(3)), so the tile is
// slightly rectangular.
func hexGrid(r *sm64) (kx, ky int) {
	kx = r.Pick([]int{4, 6, 8})
	switch kx {
	case 4:
		ky = 2
	case 6:
		ky = r.Pick([]int{2, 3, 4})
	default:
		ky = r.Pick([]int{3, 4})
	}
	return
}

// hexGeom returns the hexagon width d, circumradius, and tile height for
// a honeycomb with kx columns and 2*ky rows over a tileW-wide tile.
func hexGeom(kx, ky int) (d, rad, h float64) {
	d = float64(tileW) / float64(kx)
	rad = d / math.Sqrt(3)
	h = 3 * float64(ky) * rad
	return
}

// hexCenters lists all pointy-top hexagon centers (circumradius rad)
// whose hexagon intersects the tile, with column/row indices.
func hexCenters(w, h, d, rad float64) []hexCell {
	dy := 1.5 * rad
	var out []hexCell
	for j := int(math.Ceil(-rad / dy)); ; j++ {
		y := float64(j) * dy
		if y > h+rad {
			break
		}
		off := 0.0
		if mod(j, 2) != 0 {
			off = d / 2
		}
		for i := int(math.Ceil((-d/2 - off) / d)); ; i++ {
			x := float64(i)*d + off
			if x > w+d/2 {
				break
			}
			out = append(out, hexCell{x, y, i, j})
		}
	}
	return out
}

func pointyHex(cx, cy, rad float64) [][2]float64 {
	s3 := math.Sqrt(3) / 2
	return [][2]float64{
		{cx, cy - rad}, {cx + s3*rad, cy - rad/2}, {cx + s3*rad, cy + rad/2},
		{cx, cy + rad}, {cx - s3*rad, cy + rad/2}, {cx - s3*rad, cy - rad/2},
	}
}

// bHexagons: honeycomb. Variants: filled cells with a gap, hex rings, or
// two-tone by column/row parity.
func bHexagons(r *sm64, pal Palette) ([]Shape, float64, float64) {
	kx, ky := hexGrid(r)
	d, rad, h := hexGeom(kx, ky)
	variant := r.Int(3)
	gap := r.Range(0.07, 0.13)
	ink, ink2 := pickTwo(r, pal)
	var sh []Shape
	for _, hc := range hexCenters(float64(tileW), h, d, rad) {
		switch variant {
		case 0: // filled with gap
			sh = append(sh, poly{pointyHex(hc.x, hc.y, rad*(1-gap)), ink})
		case 1: // ring
			e := rad * (1 - gap/2)
			sh = append(sh, poly{pointyHex(hc.x, hc.y, e), ink})
			sh = append(sh, poly{pointyHex(hc.x, hc.y, e*0.55), pal.BG})
		default: // two-tone
			col := ink
			if mod(hc.i+hc.j, 2) == 1 {
				col = ink2
			}
			sh = append(sh, poly{pointyHex(hc.x, hc.y, rad*(1-gap)), col})
		}
	}
	return sh, float64(tileW), h
}

// bCubes: isometric cubes — each hexagon split into three rhombus faces
// shaded light / mid / dark. Vertices are computed from the shared
// lattice (k * d/2 in x, m * rad/2 in y) so adjacent faces meet at
// bit-identical coordinates, with no hairline gaps.
func bCubes(r *sm64, pal Palette) ([]Shape, float64, float64) {
	kx, ky := hexGrid(r)
	d, rad, h := hexGeom(kx, ky)
	half := d / 2
	halfR := rad / 2

	tones := [3]color.RGBA{pal.Tones[0], pal.Tones[1], pal.Tones[2]}
	lum := func(c color.RGBA) int { return int(c.R) + int(c.G) + int(c.B) }
	for i := 0; i < 2; i++ {
		for j := i + 1; j < 3; j++ {
			if lum(tones[j]) > lum(tones[i]) {
				tones[i], tones[j] = tones[j], tones[i]
			}
		}
	}
	top, side, shadow := tones[0], tones[1], tones[2]

	var sh []Shape
	for _, hc := range hexCenters(float64(tileW), h, d, rad) {
		kc := 2*hc.i + mod(hc.j, 2) // lattice index of the center x
		mc := 3 * hc.j              // lattice index of the center y
		pt := func(k2, m int) [2]float64 {
			return [2]float64{float64(k2) * half, float64(m) * halfR}
		}
		c := pt(kc, mc)
		v0 := pt(kc, mc-2)
		v1 := pt(kc+1, mc-1)
		v2 := pt(kc+1, mc+1)
		v3 := pt(kc, mc+2)
		v4 := pt(kc-1, mc+1)
		v5 := pt(kc-1, mc-1)
		sh = append(sh,
			poly{pts4(c, v5, v0, v1), top},
			poly{pts4(c, v5, v4, v3), side},
			poly{pts4(c, v1, v2, v3), shadow},
		)
	}
	return sh, float64(tileW), h
}

func pts4(a, b, c2, d [2]float64) [][2]float64 {
	return [][2]float64{a, b, c2, d}
}

// bHerringbone: 2:1 brick herringbone. A unit square (i, j) is
// horizontal when (i-j) mod 4 is 0 or 1, vertical when 2 or 3; bricks
// start at 0 (horizontal, covering two squares) and 3 (vertical,
// covering two squares). Period: 4 unit squares.
type brick struct {
	x0, y0, x1, y1 float64
	is, js         int
}

func herringboneBricks(K int) []brick {
	u := float64(tileW) / float64(K)
	var out []brick
	for j := 0; j < K; j++ {
		for i := 0; i < K; i++ {
			switch mod(i-j, 4) {
			case 0: // horizontal brick, two units long
				out = append(out, brick{float64(i) * u, float64(j) * u, float64(i + 2) * u, float64(j + 1) * u, i, j})
			case 3: // vertical brick, two units long
				out = append(out, brick{float64(i) * u, float64(j) * u, float64(i + 1) * u, float64(j + 2) * u, i, j})
			}
		}
	}
	return out
}

func bHerringbone(r *sm64, pal Palette) []Shape {
	K := r.Pick([]int{8, 12})
	ink := pickInk(r, pal)
	var sh []Shape
	for _, br := range herringboneBricks(K) {
		// Select half the bricks, balanced across horizontal and
		// vertical orientations, so the herringbone steps read clearly.
		if (br.is+br.js)%4 < 2 {
			sh = append(sh, poly{rect(br.x0, br.y0, br.x1, br.y1), ink})
		}
	}
	return sh
}

// bScallops: rows of semicircles, flat edge up, bulge down; alternate
// rows offset by half a diameter. The rows are packed (2k of them) so
// the bulges nearly touch the next row, reading as fish-scale.
// Period: 2 rows, k circles.
func bScallops(r *sm64, pal Palette) []Shape {
	k := r.Pick([]int{4, 8})
	rows := 2 * k
	d := float64(tileW) / float64(k)
	rad := d / 2
	h := float64(tileW) / float64(rows)
	bulge := rad * 0.95
	ink := pickInk(r, pal)
	var sh []Shape
	// One extra row above the tile for the top-edge continuation.
	for j := -1; j < rows; j++ {
		y := float64(j) * h
		off := float64(mod(j, 2)) * d / 2
		for i := 0; i < k; i++ {
			x := float64(i)*d + off
			sh = append(sh, poly{semicircle(x, y, bulge, 24), ink})
		}
	}
	return sh
}

// semicircle is a lower-half disc (flat edge on top, bulge down),
// sampled as a polygon.
func semicircle(cx, cy, rad float64, npts int) [][2]float64 {
	pts := make([][2]float64, 0, npts+2)
	pts = append(pts, [2]float64{cx - rad, cy})
	for i := 1; i < npts; i++ {
		a := math.Pi * float64(i) / float64(npts)
		pts = append(pts, [2]float64{cx - rad*math.Cos(a), cy + rad*math.Sin(a)})
	}
	pts = append(pts, [2]float64{cx + rad, cy})
	return pts
}

// bGingham: woven check grid. Four tone levels: both stripes, either
// stripe, neither. Period: 2 cells.
func bGingham(r *sm64, pal Palette) []Shape {
	k := r.Pick([]int{6, 8, 12, 16})
	cell := float64(tileW) / float64(k)
	dark := pickInk(r, pal)
	mid := blend(dark, pal.BG, 0.5)
	var sh []Shape
	for iy := 0; iy < k; iy++ {
		for ix := 0; ix < k; ix++ {
			var col color.RGBA
			switch {
			case ix%2 == 0 && iy%2 == 0:
				col = dark
			case ix%2 == 0 || iy%2 == 0:
				col = mid
			default:
				continue
			}
			x, y := float64(ix)*cell, float64(iy)*cell
			sh = append(sh, poly{rect(x, y, x+cell, y+cell), col})
		}
	}
	return sh
}

func blend(a, b color.RGBA, t float64) color.RGBA {
	mix := func(x, y uint8) uint8 {
		return uint8(float64(x)*(1-t) + float64(y)*t)
	}
	return color.RGBA{mix(a.R, b.R), mix(a.G, b.G), mix(a.B, b.B), 255}
}

// bCrosshatch: thin diagonal lines in both directions. Each band is a
// parallelogram of width w over a period that divides the tile.
func bCrosshatch(r *sm64, pal Palette) []Shape {
	n := float64(tileW)
	k := r.Pick([]int{4, 6, 8, 10})
	p := n / float64(k)
	w := p * r.Pick([]float64{0.07, 0.10, 0.14})
	ink := pickInk(r, pal)
	var sh []Shape
	// lines x+y = c, c in [0, 2n)
	for m := 0; m < 2*k; m++ {
		c := float64(m) * p
		sh = append(sh, poly{
			pts: [][2]float64{
				{0, c - w/2}, {n, c - w/2 - n},
				{n, c + w/2 - n}, {0, c + w/2},
			},
			col: ink,
		})
	}
	// lines x-y = c, c in [-n, n)
	for m := -k; m < k; m++ {
		c := float64(m) * p
		sh = append(sh, poly{
			pts: [][2]float64{
				{0, -c + w/2}, {0, -c - w/2},
				{n, n - c - w/2}, {n, n - c + w/2},
			},
			col: ink,
		})
	}
	return sh
}
