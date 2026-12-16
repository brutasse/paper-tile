package main

import (
		"flag"
		"fmt"
		"image/png"
		"log"
		"math"
		"math/rand/v2"
		"os"
		"path/filepath"
		"strings"
		"time"
)

func main() {
	log.SetFlags(0)
	log.SetPrefix("tilegen: ")

	var (
		out     string
		size    int
		seed    uint64
		pattern string
		list    bool
		svg     bool
		board   string
		hue     float64
		mood    string
		sat     float64
		con     float64
	)
	flag.StringVar(&out, "out", "~/.local/share/paper/tile.png", "output file (.png or .svg)")
	flag.IntVar(&size, "size", 0, "target tile width in pixels (0 = auto)")
	flag.Uint64Var(&seed, "seed", 0, "seed (0 = random)")
	flag.StringVar(&pattern, "pattern", "", "pattern name, empty = random (see -list)")
	flag.BoolVar(&list, "list", false, "list patterns and exit")
	flag.BoolVar(&svg, "svg", false, "write SVG instead of PNG")
	flag.StringVar(&board, "board", "", "write a vetting board HTML file and exit")
	flag.Float64Var(&hue, "hue", -1, "base hue 0-360 (-1 = random)")
	flag.StringVar(&mood, "mood", "", "mood: paper | dark | dusk | random (empty = time of day)")
	flag.Float64Var(&sat, "sat", 0, "saturation 0.05-0.55 (0 = random)")
	flag.Float64Var(&con, "contrast", 0, "lightness contrast 0.6-1.4 (0 = random)")
	flag.Parse()

	if list {
		for _, p := range Patterns {
			fmt.Println(p)
		}
		return
	}

	if pattern != "" {
		found := false
		for _, p := range Patterns {
			if p == pattern {
				found = true
			}
		}
		if !found {
			log.Fatalf("unknown pattern %q (see -list)", pattern)
		}
	}
	if mood != "" && mood != "paper" && mood != "dark" && mood != "dusk" && mood != "random" {
		log.Fatalf("unknown mood %q (paper | dark | dusk | random)", mood)
	}
	if seed == 0 {
		seed = rand.Uint64()
	}

	opts := PaletteOpts{Hue: hue, Mood: Mood(mood), Sat: sat, Contrast: con}

	if board != "" {
		seeds := make([]uint64, 3)
		if seed != 0 {
			for i := range seeds {
				seeds[i] = seed + uint64(i)*7919
			}
		} else {
			for i := range seeds {
				seeds[i] = rand.Uint64()
			}
		}
		if err := boardHTML(expandHome(board), seeds, opts); err != nil {
			log.Fatal(err)
		}
		fmt.Printf("tilegen: board -> %s\n", board)
		return
	}

	// No explicit mood: follow the time of day.
	if mood == "" {
		mood = string(moodForHour(time.Now().Hour()))
	}
	if mood == "random" {
		mood = ""
	}
	opts.Mood = Mood(mood)

	r := newSM64(seed)
	pal := MakePalette(r, opts)
	if pattern == "" {
		pattern = Patterns[r.Int(len(Patterns))]
	}
	scale := r.Pick([]int{48, 64, 96})
	if size > 0 {
		scale = int(math.Round(float64(size) / float64(tileW)))
		if scale < 1 {
			scale = 1
		}
	}
	sh, w, h := shapesFor(pattern, r, pal)
	sh, h = snap(sh, h, scale)
	tile := Tile{wrapped(sh, w, h), pal, w, h}

	out = expandHome(out)
	if err := os.MkdirAll(filepath.Dir(out), 0o755); err != nil {
		log.Fatal(err)
	}

	if svg {
		if !strings.HasSuffix(out, ".svg") {
			out += ".svg"
		}
		if err := os.WriteFile(out, []byte(svgTile(tile.Shapes, tile.Pal.BG, tile.W, tile.H, float64(scale))), 0o644); err != nil {
			log.Fatal(err)
		}
	} else {
		// 4x supersample, averaged back down. Cap the supersampled
		// buffer: at large --size, drop the factor until it fits.
		aa := 4
		for aa > 1 && float64(scale*aa)*float64(tileW)*h*float64(scale*aa) > 64e6 {
			aa /= 2
		}
		if aa > 1 {
			scale *= aa
		}
		img := rasterize(tile.Shapes, tile.Pal.BG, tile.W, tile.H, scale)
		if aa > 1 {
			img = downsample(img, aa)
		}
		f, err := os.Create(out)
		if err != nil {
			log.Fatal(err)
		}
		defer f.Close()
		if err := png.Encode(f, img); err != nil {
			log.Fatal(err)
		}
	}
	fmt.Printf("tilegen: pattern=%s seed=%d -> %s\n", pattern, seed, out)
}

func expandHome(p string) string {
	if strings.HasPrefix(p, "~/") {
		home, err := os.UserHomeDir()
		if err != nil {
			return p
		}
		return home + p[1:]
	}
	return p
}
