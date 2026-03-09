Building a game with golang, ebitengine, that is aimed to cross compile and work on linux, mac, windows, html5/web, potentially mobile (ios, ipados, android) as well.

## Stack

- Ebitengine v2.9+: Base game loop, input, audio, cross-platform builds
- Tetra3D v0.17: 3D rendering, camera, mesh construction, collision detection
- go-perlin: Procedural heightmap generation
- Blender + tetra3d.py add-on: Asset pipeline (future — characters, trees, tools)

## Project Structure

```
goheim/
  main.go       -- Ebitengine game loop, constants (gridSize, maxHeight, seaLevel),
                   scene/camera wiring, debug overlay
  terrain.go    -- GenerateHeightmap(): Perlin noise + edge falloff + valley redistribution
                   + gaussian mountain + river carving
                   heightColor(): per-vertex biome color with smooth lerp blending
                   carveRiver(): Perlin-meandering river from mountain to coast
                   BuildTerrainScene(): chunked mesh construction (multiple models)
  camera.go     -- CameraController: free-fly with WASD + mouse look, Q/E/Space/Ctrl vertical
  spec1.md      -- Original terrain PoC spec
```

Single `main` package — flat structure appropriate for current PoC stage.

## Build & Run

```sh
go build && ./goheim
```

Cross-compile: `GOOS=windows go build`, `GOOS=darwin go build`

## Current State

- 200x200 procedural island heightmap (Perlin 6 octaves, freq 0.02)
- ~90% land coverage: gentle edge falloff only at outer 12% of radius (edgeStart=0.88)
- maxHeight=40, seaLevel=0.08 — valley-dominant terrain
- Valley redistribution: pow(h, 2.2) curve ensures ~60% of land is low-lying valleys
- Gaussian mountain peak placed at random angle, 20% radius from center (sigma=8% of map)
- River carved from mountain to coast with Perlin-noise meandering, gradually widening
- Per-vertex biome coloring with smooth lerp blending: water → sand → green → brown → white
- Biome thresholds tuned for valley-heavy distribution (green zone 55%, sand 5%)
- Terrain split into chunked meshes (4 chunks) to stay within Tetra3D's 16-bit index limit
- Free-fly camera (moveSpeed 0.25) with WASD + mouse look, Q/E/Space/Ctrl vertical, scroll wheel
- Shadeless rendering (no lighting), camera far=500
- Debug overlay: FPS, camera pos/fwd, pitch/yaw, scene nodes, far/FOV
- Random seed printed to console for reproducibility

## Tetra3D Usage Notes

- Triangle winding must be CCW from the visible side (e.g. from above for terrain)
- `mesh.SetActiveColorChannel(0)` is required for vertex colors to render — default is -1 (disabled)
- Camera looks down -Z, so forward vector = `LocalRotation().Forward().Invert()`
- Rotation: `NewMatrix4Rotate(0,1,0, yaw).Rotated(1,0,0, pitch)` — yaw first, then pitch
- `Material.Shadeless = true` for unlit vertex color rendering

## Known Pitfalls

- **Tetra3D 16-bit vertex index limit**: A single Mesh cannot exceed 65535 vertices. At 6 verts/cell, that's ~10922 cells max per mesh. Exceeding this causes `index out of range [65535]` panic at render time. **Solution**: Split terrain into multiple Mesh/Model objects (chunked by rows). Each chunk must also keep MeshParts under 21845 triangles.
- **Island falloff too aggressive**: Using `1-dist*1.2` with a squared falloff produces near-flat terrain because most heights get crushed to zero. Current approach: only apply falloff beyond edgeStart=0.88 radius for ~90% land.
- **Low Perlin octaves produce flat terrain**: 3 octaves at high frequency (0.05) lack detail. Use 6 octaves at lower frequency (0.02) for dramatic features.
- **Valley redistribution vs contrast curve**: `pow(h, 1.4)` separates valleys from peaks but doesn't control land ratio. `pow(h, 2.2)` compresses most heights low, creating 60% valley coverage. Mountain features added separately via gaussian.

## Roadmap

1. ~~**Improve terrain**~~ — done: 6-octave Perlin, smootherstep falloff, contrast curve
2. ~~**Smooth color transitions**~~ — done: per-vertex heightColor() with lerp blending
3. ~~**Terrain chunking**~~ — done: split into multiple meshes for 16-bit index limit
4. ~~**Lighting**~~ — done: directional sun + ambient fill, water stays shadeless
5. ~~**Water plane**~~ — done: large flat quad at seaLevel extending 500u past grid edges
6. ~~**Landscape v2**~~ — done: 90% land, 60% valleys, gaussian mountain, meandering river, seaLevel=0.08
7. **Trees / objects** — scatter placeholders on lowlands
