package main

import (
	"image/color"
	"math"
)

// Mood is the base tone of a palette.
type Mood string

const (
	MoodPaper Mood = "paper" // warm light background, muted mid inks
	MoodDark  Mood = "dark"  // deep desaturated background, soft lighter inks
	MoodDusk  Mood = "dusk"  // mid muted background, mix of darker and lighter inks
)

// Palette is a calm, near-monochromatic set: a background plus three
// tones of the same hue family, spaced by soft lightness steps.
type Palette struct {
	BG    color.RGBA
	Tones [3]color.RGBA
}

type PaletteOpts struct {
	Hue      float64 // -1: random
	Mood     Mood    // empty: random
	Sat      float64 // >0: fixed saturation, 0: random
	Contrast float64 // >0: fixed lightness contrast, 0: random
}

// moodForHour picks the mood for the time of day: paper by day, dusk
// around dawn and dusk, dark at night.
func moodForHour(hour int) Mood {
	switch {
	case hour >= 8 && hour < 20:
		return MoodPaper
	case hour >= 6 && hour < 8:
		return MoodDusk
	case hour >= 20 && hour < 22:
		return MoodDusk
	default:
		return MoodDark
	}
}

func hsl(h, s, l float64) color.RGBA {
	h = math.Mod(h, 360)
	c := (1 - math.Abs(2*l-1)) * s
	x := c * (1 - math.Abs(math.Mod(h/60, 2)-1))
	m := l - c/2
	var r, g, b float64
	switch {
	case h < 60:
		r, g, b = c, x, 0
	case h < 120:
		r, g, b = x, c, 0
	case h < 180:
		r, g, b = 0, c, x
	case h < 240:
		r, g, b = 0, x, c
	case h < 300:
		r, g, b = x, 0, c
	default:
		r, g, b = c, 0, x
	}
	return color.RGBA{
		R: uint8((r + m) * 255),
		G: uint8((g + m) * 255),
		B: uint8((b + m) * 255),
		A: 255,
	}
}

func clamp(v, lo, hi float64) float64 {
	if v < lo {
		return lo
	}
	if v > hi {
		return hi
	}
	return v
}

// MakePalette builds a muted palette: one hue, a mood, and three tone
// levels. Saturation is capped so nothing reads as neon, and the
// lightness distance from the background stays in a soft band.
func MakePalette(r *sm64, o PaletteOpts) Palette {
	hue := o.Hue
	if hue < 0 {
		hue = r.Float() * 360
	}
	mood := r.Pick([]Mood{MoodPaper, MoodDark, MoodDusk})
	if o.Mood != "" {
		mood = o.Mood
	}
	sat := r.Range(0.16, 0.45)
	if o.Sat > 0 {
		sat = o.Sat
	}
	sat = clamp(sat, 0.05, 0.55)
	con := r.Range(0.85, 1.15)
	if o.Contrast > 0 {
		con = o.Contrast
	}
	con = clamp(con, 0.6, 1.4)

	var bgL float64
	var off [3]float64 // tone lightness = bgL + off[i]*con
	var bgSat float64
	switch mood {
	case MoodPaper:
		bgL = r.Range(0.90, 0.96)
		off = [3]float64{-0.20, -0.34, -0.48}
		bgSat = sat * 0.3
	case MoodDark:
		bgL = r.Range(0.08, 0.13)
		off = [3]float64{0.18, 0.30, 0.42}
		bgSat = sat * 0.9
	default: // dusk
		bgL = r.Range(0.56, 0.66)
		off = [3]float64{0.16, -0.14, -0.30}
		bgSat = sat * 0.5
	}

	bg := hsl(hue+r.Range(-4, 4), bgSat, bgL)
	tones := [3]color.RGBA{}
	for i := range tones {
		l := clamp(bgL+off[i]*con, 0.06, 0.94)
		tones[i] = hsl(hue+r.Range(-9, 9), clamp(sat*r.Range(0.85, 1.15), 0.05, 0.55), l)
	}
	return Palette{BG: bg, Tones: tones}
}
