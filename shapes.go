package main

import (
	"fmt"
	"image"
	"image/color"
	"math"
	"sort"
	"strings"
)

// A Shape is a filled polygon or disc in logical tile units. A tile is
// the rectangle [0, W) x [0, H); patterns are periodic over it.

type Shape interface {
	BBox() (x0, y0, x1, y1 float64)
}

type poly struct {
	pts [][2]float64
	col color.RGBA
}

func (s poly) BBox() (x0, y0, x1, y1 float64) {
	x0, y0, x1, y1 = s.pts[0][0], s.pts[0][1], s.pts[0][0], s.pts[0][1]
	for _, p := range s.pts[1:] {
		if p[0] < x0 {
			x0 = p[0]
		}
		if p[0] > x1 {
			x1 = p[0]
		}
		if p[1] < y0 {
			y0 = p[1]
		}
		if p[1] > y1 {
			y1 = p[1]
		}
	}
	return
}

type disc struct {
	cx, cy, r float64
	col       color.RGBA
}

func (s disc) BBox() (float64, float64, float64, float64) {
	return s.cx - s.r, s.cy - s.r, s.cx + s.r, s.cy + s.r
}

// ellipse is a disc stretched vertically. It is the affine image of a
// disc under snap.
type ellipse struct {
	cx, cy, rx, ry float64
	col            color.RGBA
}

func (s ellipse) BBox() (float64, float64, float64, float64) {
	return s.cx - s.rx, s.cy - s.ry, s.cx + s.rx, s.cy + s.ry
}

// snap rescales the tile vertically so its height is an exact number of
// pixels at the given raster scale. Patterns with an irrational period
// (honeycomb, losange) would otherwise rasterize a tile whose pixel
// height is not a multiple of the period, leaving a sub-pixel offset at
// every seam when the raster is tiled. The affine map y -> y*f keeps
// shapes touching; f differs from 1 by at most half a pixel over the
// tile height, so the geometry distortion is imperceptible.
func snap(sh []Shape, h float64, scale int) ([]Shape, float64) {
	ph := math.Round(h * float64(scale))
	f := ph / (h * float64(scale))
	if math.Abs(f-1) < 1e-9 {
		return sh, h
	}
	out := make([]Shape, len(sh))
	for i, s := range sh {
		switch v := s.(type) {
		case poly:
			pts := make([][2]float64, len(v.pts))
			for j, p := range v.pts {
				pts[j] = [2]float64{p[0], p[1] * f}
			}
			out[i] = poly{pts, v.col}
		case disc:
			out[i] = ellipse{v.cx, v.cy * f, v.r, v.r * f, v.col}
		default:
			panic("unknown shape type")
		}
	}
	return out, h * f
}

// wrapped returns the shapes plus copies shifted by ±w in x and ±h in y,
// keeping only copies whose bbox intersects the tile. This makes a shape
// crossing an edge or corner continue on the opposite edge.
func wrapped(sh []Shape, w, h float64) []Shape {
	out := make([]Shape, 0, len(sh)*3)
	for _, s := range sh {
		x0, y0, x1, y1 := s.BBox()
		for dx := -1; dx <= 1; dx++ {
			for dy := -1; dy <= 1; dy++ {
				ox, oy := float64(dx)*w, float64(dy)*h
				if x0+ox >= w || x1+ox <= 0 || y0+oy >= h || y1+oy <= 0 {
					continue
				}
				out = append(out, shift(s, ox, oy))
			}
		}
	}
	return out
}

func shift(s Shape, dx, dy float64) Shape {
	switch v := s.(type) {
	case poly:
		pts := make([][2]float64, len(v.pts))
		for i, p := range v.pts {
			pts[i] = [2]float64{p[0] + dx, p[1] + dy}
		}
		return poly{pts, v.col}
	case disc:
		return disc{v.cx + dx, v.cy + dy, v.r, v.col}
	case ellipse:
		return ellipse{v.cx + dx, v.cy + dy, v.rx, v.ry, v.col}
	}
	panic("unknown shape type")
}

// svgTile renders the (wrapped) shapes as one SVG tile. If pxScale is
// greater than zero the SVG declares explicit pixel dimensions;
// hyprpaper rasterizes an SVG at its declared size, and a bare
// viewBox would rasterize at the 8-unit logical size.
func svgTile(sh []Shape, bg color.RGBA, w, h, pxScale float64) string {
	var b strings.Builder
	if pxScale > 0 {
		fmt.Fprintf(&b, `<svg xmlns="http://www.w3.org/2000/svg" width="%d" height="%d" viewBox="0 0 %.4f %.4f">`,
			int(w*pxScale+0.5), int(h*pxScale+0.5), w, h)
	} else {
		fmt.Fprintf(&b, `<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 %.4f %.4f">`, w, h)
	}
	fmt.Fprintf(&b, `<rect width="%.4f" height="%.4f" fill="%s"/>`, w, h, svgColor(bg))
	writeShapes(&b, sh)
	b.WriteString("</svg>")
	return b.String()
}

// svgTiled renders a 2x2 tiling, for eyeballing the seams.
func svgTiled(sh []Shape, bg color.RGBA, w, h float64) string {
	var b strings.Builder
	fmt.Fprintf(&b, `<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 %.4f %.4f">`, 2*w, 2*h)
	fmt.Fprintf(&b, `<rect width="%.4f" height="%.4f" fill="%s"/>`, 2*w, 2*h, svgColor(bg))
	for _, t := range [][2]float64{{0, 0}, {w, 0}, {0, h}, {w, h}} {
		fmt.Fprintf(&b, `<g transform="translate(%.4f %.4f)">`, t[0], t[1])
		writeShapes(&b, sh)
		b.WriteString("</g>")
	}
	b.WriteString("</svg>")
	return b.String()
}

func writeShapes(b *strings.Builder, sh []Shape) {
	for _, s := range sh {
		switch v := s.(type) {
		case poly:
			var pts strings.Builder
			for i, p := range v.pts {
				if i > 0 {
					pts.WriteString(" ")
				}
				fmt.Fprintf(&pts, "%.4f,%.4f", p[0], p[1])
			}
			fmt.Fprintf(b, `<polygon points="%s" fill="%s"/>`, pts.String(), svgColor(v.col))
		case disc:
			fmt.Fprintf(b, `<circle cx="%.4f" cy="%.4f" r="%.4f" fill="%s"/>`,
				v.cx, v.cy, v.r, svgColor(v.col))
		case ellipse:
			fmt.Fprintf(b, `<ellipse cx="%.4f" cy="%.4f" rx="%.4f" ry="%.4f" fill="%s"/>`,
				v.cx, v.cy, v.rx, v.ry, svgColor(v.col))
		}
	}
}

func svgColor(c color.RGBA) string {
	return fmt.Sprintf("rgb(%d,%d,%d)", int(c.R), int(c.G), int(c.B))
}

// rasterize renders the (wrapped) shapes into an RGBA image of
// round(w*scale) x round(h*scale), over a background fill. Pixels sample
// the pattern at their top-left logical coordinate plus a tiny offset,
// so a boundary passing exactly through a sample point resolves to the
// region below it, independent of draw order or tile position. That keeps
// renders at different scales consistent and the raster pixel-periodic
// under tiling.
func rasterize(sh []Shape, bg color.RGBA, w, h float64, scale int) *image.RGBA {
	pw, ph := int(math.Round(w*float64(scale))), int(math.Round(h*float64(scale)))
	if pw < 1 {
		pw = 1
	}
	if ph < 1 {
		ph = 1
	}
	img := image.NewRGBA(image.Rect(0, 0, pw, ph))
	p := img.Pix
	for i := 0; i < len(p); i += 4 {
		p[i], p[i+1], p[i+2], p[i+3] = bg.R, bg.G, bg.B, 255
	}
	fsc := float64(scale)
	eps := 1e-9 // sample offset, kept off the pixel grid; see above
	xs := make([]float64, 0, 8)
	for _, s := range sh {
		x0, y0, x1, y1 := s.BBox()
		px0 := int(math.Floor(x0 * fsc))
		px1 := int(math.Ceil(x1 * fsc))
		py0 := int(math.Floor(y0 * fsc))
		py1 := int(math.Ceil(y1 * fsc))
		if px0 < 0 {
			px0 = 0
		}
		if py0 < 0 {
			py0 = 0
		}
		if px1 > pw {
			px1 = pw
		}
		if py1 > ph {
			py1 = ph
		}
		if px0 >= px1 || py0 >= py1 {
			continue
		}
		switch v := s.(type) {
		case disc:
			for py := py0; py < py1; py++ {
				ly := float64(py)/fsc + eps
				for px := px0; px < px1; px++ {
					lx := float64(px)/fsc + eps
					dx, dy := lx-v.cx, ly-v.cy
					if dx*dx+dy*dy <= v.r*v.r {
						put(img, px, py, v.col)
					}
				}
			}
		case ellipse:
			if v.ry <= 0 {
				continue
			}
			for py := py0; py < py1; py++ {
				ly := float64(py)/fsc + eps
				dyy := (ly - v.cy) / v.ry
				if dyy*dyy >= 1 {
					continue
				}
				for px := px0; px < px1; px++ {
					dxx := (float64(px)/fsc + eps - v.cx) / v.rx
					if dxx*dxx+dyy*dyy <= 1 {
						put(img, px, py, v.col)
					}
				}
			}
		case poly:
			pts := v.pts
			m := len(pts)
			for py := py0; py < py1; py++ {
				ly := float64(py)/fsc + eps
				xs = xs[:0]
				for i := 0; i < m; i++ {
					a, b2 := pts[i], pts[(i+1)%m]
					if (a[1] <= ly && ly < b2[1]) || (b2[1] <= ly && ly < a[1]) {
						xs = append(xs, a[0]+(ly-a[1])/(b2[1]-a[1])*(b2[0]-a[0]))
					}
				}
				sort.Float64s(xs)
				// Pixel px samples the logical point px/scale. It is
				// filled when that point lies in [xs[i], xs[i+1]],
				// which is an exact, scale-independent rule. A
				// degenerate interval (both scanline crossings at one
				// vertex) spans no area and fills no pixel.
				for i := 0; i+1 < len(xs); i += 2 {
					if xs[i+1]-xs[i] < 100*eps {
						continue
					}
					lo := int(math.Ceil(xs[i] * fsc))
					hi := int(math.Floor(xs[i+1] * fsc))
					if lo < px0 {
						lo = px0
					}
					if hi >= px1 {
						hi = px1 - 1
					}
					for px := lo; px <= hi; px++ {
						put(img, px, py, v.col)
					}
				}
			}
		}
	}
	return img
}

func put(img *image.RGBA, px, py int, c color.RGBA) {
	o := (py*img.Bounds().Dx() + px) * 4
	img.Pix[o], img.Pix[o+1], img.Pix[o+2] = c.R, c.G, c.B
}

// downsample averages each n×n pixel block, dividing both dimensions by
// n. It is the smoothing half of supersampling: rendering at n× scale
// and downsampling gives edges coverage in steps of 1/n², which makes
// edge quality independent of the edge's angle.
func downsample(src *image.RGBA, n int) *image.RGBA {
	b := src.Bounds()
	w, h := b.Dx()/n, b.Dy()/n
	dst := image.NewRGBA(image.Rect(0, 0, w, h))
	sum := [4]int{}
	for y := 0; y < h; y++ {
		for x := 0; x < w; x++ {
			sum = [4]int{}
			for dy := 0; dy < n; dy++ {
				row := (n*y + dy) * b.Dx()
				for dx := 0; dx < n; dx++ {
					o := (row + n*x + dx) * 4
					for i := 0; i < 4; i++ {
						sum[i] += int(src.Pix[o+i])
					}
				}
			}
			o := (y*w + x) * 4
			for i := 0; i < 4; i++ {
				dst.Pix[o+i] = uint8(sum[i] / (n * n))
			}
		}
	}
	return dst
}
