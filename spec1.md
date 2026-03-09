We are building a game proof of concept.
The repo is absolutely empty so the whole scaffolding needs to be done.
Written in go lang.

refer to @CLAUDE.md for general details.

## Terrain Generator

- 100x100 grid heightmap island generator
- Uses Perlin/simplex noise seeded procedurally
- **Island shape**: heights fall off toward edges so the island is surrounded by ocean
- Hills, valleys, and low areas — no rivers for now (rivers deferred to later iteration)
- **Seed**: random seed by default, printed to console for reproducibility. Easy to swap in code.
- **Cell scale**: reasonable default (tuned later when we see the result)

## Visual Style

- **Flat-shaded colors** based on height:
  - Blue for water (below sea level)
  - Green for lowlands
  - Brown for hills
  - White/grey for peaks
- No textures — simple colored polygons

## Camera

- **Free-fly spectator camera** (noclip style)
- WASD: forward/back/strafe
- Mouse: look around
- Q/E or scroll: move up/down
- Starts at high altitude looking down at the island

## Scope

For now just the terrain generation and camera. Later iterations will add:
- Rivers carved into heightmap
- Forestation and vegetation
- Other biome features
