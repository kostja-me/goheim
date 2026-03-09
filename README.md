# Goheim

A procedural island terrain generator and explorer, built with Go. Mostly vibecoded PoC.

![Terrain screenshot](screenshots/landscape.png)

## Features

- 200x200 procedural island with Perlin noise heightmap
- ~90% land coverage with valleys, hills, a mountain peak, and a river
- Per-vertex biome coloring: water, sand, grass, rock, snow
- Directional sun lighting + ambient fill
- Chunked mesh rendering (Tetra3D 16-bit index workaround)

## Controls

| Key | Action |
|---|---|
| **W/A/S/D** | Move forward/left/back/right |
| **Mouse** | Look around |
| **Q / Space** | Move up |
| **E / Ctrl** | Move down |
| **Shift** | Move faster (3x) |
| **Scroll wheel** | Altitude up/down |

## Stack

- [Ebitengine](https://ebitengine.org/) v2.9 — game loop, input, cross-platform builds
- [Tetra3D](https://github.com/SolarLune/Tetra3d) v0.17 — 3D rendering, camera, mesh construction
- [go-perlin](https://github.com/aquilax/go-perlin) — procedural noise

## Build & Run

```sh
go build && ./goheim
```

Cross-compile: `GOOS=windows go build`, `GOOS=darwin go build`
