package main

import (
	"fmt"
	"image/color"
	"os"
	"strings"
)

// boardHTML writes a single page with every pattern, a few seeds each,
// shown as a single tile and a 2x2 tiling, for eyeballing patterns and
// colors. Tiles are drawn at a fixed height, width following the tile's
// own aspect ratio.
func boardHTML(out string, seeds []uint64, opts PaletteOpts) error {
	const hgt = 170.0 // px height for every tile on the board
	var b strings.Builder
	b.WriteString(`<!doctype html>
<html>
<head>
<meta charset="utf-8">
<title>tilegen board</title>
<style>
  body { background: #17181a; color: #d8d8d8; font: 13px/1.5 system-ui, sans-serif; margin: 24px; }
  h1 { font-size: 18px; font-weight: 600; }
  section { margin-bottom: 28px; }
  section h2 { font-size: 15px; font-weight: 600; margin-bottom: 10px; }
  .row { display: flex; gap: 18px; flex-wrap: wrap; }
  .tile { display: flex; flex-direction: column; gap: 6px; }
  .tile .pair { display: flex; gap: 8px; align-items: flex-start; }
  .tile svg { display: block; height: ` + fmt.Sprintf("%.0f", hgt) + `px; }
  .swatches { display: flex; gap: 3px; }
  .swatches span { width: 22px; height: 12px; display: block; }
  .seed { color: #777; font-size: 11px; }
</style>
</head>
<body>
<h1>tilegen board</h1>
`)
	for _, pat := range Patterns {
		fmt.Fprintf(&b, `<section><h2>%s</h2><div class="row">`, pat)
		for _, seed := range seeds {
			r := newSM64(seed)
			pal := MakePalette(r, opts)
			sh, w, h := shapesFor(pat, r, pal)
			sh = wrapped(sh, w, h)
			wpx := hgt * w / h
			fmt.Fprintf(&b, `<div class="tile">
<div class="pair">
  <div style="width:%.1fpx">%s</div>
  <div style="width:%.1fpx">%s</div>
</div>
<div class="swatches">`, wpx, svgTile(sh, pal.BG, w, h, 0), wpx, svgTiled(sh, pal.BG, w, h))
			b.WriteString(swatch(pal.BG))
			for _, t := range pal.Tones {
				b.WriteString(swatch(t))
			}
			b.WriteString("</div>")
			fmt.Fprintf(&b, `<div class="seed">seed %d</div></div>`, seed)
		}
		b.WriteString("</div></section>\n")
	}
	b.WriteString("</body>\n</html>\n")
	return os.WriteFile(out, []byte(b.String()), 0o644)
}

func swatch(c color.RGBA) string {
	return fmt.Sprintf(`<span style="background: rgb(%d,%d,%d)"></span>`, int(c.R), int(c.G), int(c.B))
}
