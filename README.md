# paper-tile

Procedural seamless-tile generator for [hyprpaper](https://github.com/hyprwm/hyprpaper)'s
`fit_mode = tile`. A new random tessellation on every Hyprland session
boot. Single static Go binary, stdlib only; muted near-monochromatic
palette, one clean pattern per tile.

## Build

```sh
go build -o tilegen .
```

## Install

Tags publish a linux/amd64 binary to the
[releases page](https://github.com/brutasse/paper-tile/releases):

```sh
ver=$(curl -s https://api.github.com/repos/brutasse/paper-tile/releases/latest \
       | grep -o '"tag_name": *"v[^"]*"' | cut -d'"' -f4)
curl -L -o ~/.local/bin/tilegen \
  "https://github.com/brutasse/paper-tile/releases/download/$ver/tilegen_${ver#v}_linux_amd64"
chmod 755 ~/.local/bin/tilegen
```

## Usage

```sh
./tilegen                          # time-of-day mood + random pattern/palette -> ~/.local/share/paper/tile.png
./tilegen --pattern chevron        # pick a pattern (--list to see them)
./tilegen --seed 42                # reproduce a favorite
./tilegen --size 512               # target tile width in px (0 = auto)
./tilegen --mood dusk --hue 210    # steer the palette
./tilegen --svg --out x            # write SVG instead of PNG
./tilegen --board samples/board.html --seed 1000   # vetting board in a browser
```

Optional palette knobs: `--hue` (0-360), `--sat` (0.05-0.55),
`--contrast` (0.6-1.4). With no `--mood` the mood follows the time of
day: paper by day, dusk at the edges, dark at night. PNG tiles render
at 4x scale and average back down, so edge quality is independent of
slope.

## Patterns

Nine strict periodic tessellations, one per tile:

| pattern      | look                                          |
| ------------ | --------------------------------------------- |
| `chevron`    | zigzag bands, 2-3 tone rows                    |
| `triangles`  | equilateral triangle grid                      |
| `losange`    | squeezed-square lozenge tiling, edge to edge, one random angle per tile |
| `hexagons`   | honeycomb: gap fill, rings, or two-tone        |
| `cubes`      | isometric cubes, three shaded faces            |
| `herringbone`| interlocking 2:1 bricks                        |
| `scallops`   | fish-scale semicircles                         |
| `gingham`    | woven check grid                               |
| `crosshatch` | thin diagonal lines, both directions           |

`hexagons`, `cubes`, and often `losange` emit a rectangular tile: the
pixel height is snapped to an exact multiple of the lattice period so
the raster repeats without sub-pixel drift, and hyprpaper's tile mode
keeps the aspect ratio.

## Why it tiles

Every pattern is periodic over the tile by construction (its lattice
period divides the tile dimensions), and shapes crossing an edge are
drawn at their ±tile offsets so they continue on the opposite edge.
`go test` asserts the rendered tile is pixel-exact periodic at
multiple scales.

## Boot hook

Wired into `~/.config/hypr/hyprland.lua` (`hl.on("hyprland.start")`):

```lua
hl.exec_cmd("tilegen --out $HOME/.local/share/paper/tile.png && hyprpaper")
```

The `&&` starts hyprpaper only after the tile is written, so its
config always loads the fresh file. PNG only: hyprpaper cannot load
SVG wallpapers (upstream hyprtoolkit bug); `--svg` is for the vetting
board, which renders in a browser.

`~/.config/hypr/hyprpaper.conf` points every monitor at the tile
(absolute path: hyprpaper does not expand environment variables):

```
splash = false
wallpaper {
    monitor =
	path = /home/USER/.local/share/paper/tile.png
	fit_mode = tile
}
```

A `wallpaper` block without `monitor` is the fallback target, so it
applies to every monitor, including hotplugged ones.

## Tests

```sh
go test ./...
```

`samples/` holds one generated tile per pattern plus a vetting board.
