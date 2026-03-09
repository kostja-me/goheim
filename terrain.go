package main

import (
	"fmt"
	"math"
	"math/rand"

	perlin "github.com/aquilax/go-perlin"
	"github.com/solarlune/tetra3d"
)

// GenerateHeightmap creates a size x size heightmap using Perlin noise.
// Produces ~90% land with 60% valleys, a mountain, and a river.
// Returns normalized [0,1] height values.
func GenerateHeightmap(size int, seed int64) [][]float64 {
	rng := rand.New(rand.NewSource(seed))
	p := perlin.NewPerlin(2, 2, 6, seed)
	freq := 0.02

	heights := make([][]float64, size)
	for i := range heights {
		heights[i] = make([]float64, size)
	}

	center := float64(size) / 2.0

	// Generate raw noise
	minVal := math.MaxFloat64
	maxVal := -math.MaxFloat64
	for z := 0; z < size; z++ {
		for x := 0; x < size; x++ {
			n := p.Noise2D(float64(x)*freq, float64(z)*freq)
			heights[z][x] = n
			if n < minVal {
				minVal = n
			}
			if n > maxVal {
				maxVal = n
			}
		}
	}

	// Normalize to [0,1]
	rang := maxVal - minVal
	if rang == 0 {
		rang = 1
	}
	for z := 0; z < size; z++ {
		for x := 0; x < size; x++ {
			heights[z][x] = (heights[z][x] - minVal) / rang
		}
	}

	// Gentle edge falloff: only the outer ~10% of radius becomes water.
	// This ensures ~90% of the map is land.
	const edgeStart = 0.88 // land fills to 88% of radius from center
	for z := 0; z < size; z++ {
		for x := 0; x < size; x++ {
			dx := (float64(x) - center) / center
			dz := (float64(z) - center) / center
			dist := math.Sqrt(dx*dx + dz*dz)

			if dist > edgeStart {
				t := (dist - edgeStart) / (1.0 - edgeStart)
				if t > 1 {
					t = 1
				}
				falloff := 1.0 - t*t*t*(t*(t*6-15)+10) // smootherstep to zero
				heights[z][x] *= falloff
			}
		}
	}

	// Valley redistribution: pow curve makes most land low (valleys),
	// with only high-noise areas becoming hills.
	// pow(h, 2.2) means ~60% of land will sit below 0.15 normalized height.
	for z := 0; z < size; z++ {
		for x := 0; x < size; x++ {
			heights[z][x] = math.Pow(heights[z][x], 2.2)
		}
	}

	// Add a mountain: gaussian peak at a random offset from center
	mtAngle := rng.Float64() * 2 * math.Pi
	mtRadius := float64(size) * 0.2 // 20% from center
	mtX := center + math.Cos(mtAngle)*mtRadius
	mtZ := center + math.Sin(mtAngle)*mtRadius
	mtSigma := float64(size) * 0.08 // mountain spread
	mtHeight := 0.85                 // peak height (will be highest point)

	for z := 0; z < size; z++ {
		for x := 0; x < size; x++ {
			dx := float64(x) - mtX
			dz := float64(z) - mtZ
			d2 := dx*dx + dz*dz
			bump := mtHeight * math.Exp(-d2/(2*mtSigma*mtSigma))
			heights[z][x] += bump
		}
	}

	// Carve a river from the mountain peak to the nearest coast
	carveRiver(heights, size, int(mtX), int(mtZ), rng)

	// Final normalization to [0,1]
	minVal = math.MaxFloat64
	maxVal = -math.MaxFloat64
	for z := 0; z < size; z++ {
		for x := 0; x < size; x++ {
			if heights[z][x] < minVal {
				minVal = heights[z][x]
			}
			if heights[z][x] > maxVal {
				maxVal = heights[z][x]
			}
		}
	}
	rang = maxVal - minVal
	if rang == 0 {
		rang = 1
	}
	for z := 0; z < size; z++ {
		for x := 0; x < size; x++ {
			heights[z][x] = (heights[z][x] - minVal) / rang
		}
	}

	return heights
}

// carveRiver traces a path from the mountain peak toward the nearest edge,
// lowering terrain to create a river valley.
func carveRiver(heights [][]float64, size, startX, startZ int, rng *rand.Rand) {
	center := float64(size) / 2.0
	// River flows from mountain toward nearest edge
	dirX := float64(startX) - center
	dirZ := float64(startZ) - center
	length := math.Sqrt(dirX*dirX + dirZ*dirZ)
	if length < 1 {
		dirX, dirZ = 1, 0
		length = 1
	}
	dirX /= length
	dirZ /= length

	// Use a second Perlin for river meandering
	p2 := perlin.NewPerlin(2, 2, 3, rng.Int63())
	riverWidth := 2.5

	cx, cz := float64(startX), float64(startZ)
	for step := 0; step < size*2; step++ {
		ix, iz := int(math.Round(cx)), int(math.Round(cz))
		if ix < 0 || ix >= size || iz < 0 || iz >= size {
			break
		}

		// Carve river bed: lower heights in a radius around the path
		w := int(riverWidth) + 1
		for dz := -w; dz <= w; dz++ {
			for dx := -w; dx <= w; dx++ {
				nx, nz := ix+dx, iz+dz
				if nx < 0 || nx >= size || nz < 0 || nz >= size {
					continue
				}
				dist := math.Sqrt(float64(dx*dx + dz*dz))
				if dist <= riverWidth {
					// Smoothly lower terrain toward river center
					t := 1.0 - dist/riverWidth
					depth := 0.03 * t * t // river depth
					heights[nz][nx] -= depth
					if heights[nz][nx] < 0 {
						heights[nz][nx] = 0
					}
				}
			}
		}

		// Advance along river direction with Perlin meandering
		meander := p2.Noise2D(cx*0.03, cz*0.03) * 1.5
		cx += dirX*0.8 + (-dirZ)*meander*0.3
		cz += dirZ*0.8 + dirX*meander*0.3

		// Gradually widen the river as it flows downhill
		riverWidth += 0.005
	}
}

// heightColor returns a smoothly blended biome color based on normalized height [0,1].
func heightColor(h, seaLevel float64) tetra3d.Color {
	colorWater := tetra3d.NewColor(0.2, 0.4, 0.8, 1)
	colorSand := tetra3d.NewColor(0.76, 0.70, 0.50, 1)
	colorGreen := tetra3d.NewColor(0.3, 0.7, 0.2, 1)
	colorBrown := tetra3d.NewColor(0.6, 0.4, 0.2, 1)
	colorWhite := tetra3d.NewColor(0.95, 0.95, 0.97, 1)

	if h < seaLevel {
		return colorWater
	}

	// Remap land heights to [0,1] above sea level
	t := (h - seaLevel) / (1.0 - seaLevel)
	if t > 1 {
		t = 1
	}

	// Biome thresholds with blend zones
	// Most land is valleys (low t values), so green zone is wide
	const (
		sandEnd   = 0.05 // sand → green transition
		greenEnd  = 0.55 // green → brown transition (valleys are green)
		brownEnd  = 0.80 // brown → white transition
		blendZone = 0.10 // blend width around each threshold
	)

	lerp := func(a, b tetra3d.Color, f float64) tetra3d.Color {
		return a.Lerp(b, float32(f))
	}

	switch {
	case t < sandEnd-blendZone/2:
		return colorSand
	case t < sandEnd+blendZone/2:
		f := (t - (sandEnd - blendZone/2)) / blendZone
		return lerp(colorSand, colorGreen, f)
	case t < greenEnd-blendZone/2:
		return colorGreen
	case t < greenEnd+blendZone/2:
		f := (t - (greenEnd - blendZone/2)) / blendZone
		return lerp(colorGreen, colorBrown, f)
	case t < brownEnd-blendZone/2:
		return colorBrown
	case t < brownEnd+blendZone/2:
		f := (t - (brownEnd - blendZone/2)) / blendZone
		return lerp(colorBrown, colorWhite, f)
	default:
		return colorWhite
	}
}

// BuildTerrainScene constructs a Tetra3D scene with a terrain mesh from heightmap data.
func BuildTerrainScene(heights [][]float64, size int, cellScale, maxHeight, seaLevel float32) *tetra3d.Scene {
	scene := tetra3d.NewScene("terrain")
	scene.World.ClearColor = tetra3d.NewColor(0.5, 0.7, 1.0, 1)

	matLand := tetra3d.NewMaterial("land")
	matWater := tetra3d.NewMaterial("water")
	matWater.Shadeless = true

	cells := size - 1
	waterY := seaLevel * maxHeight
	sl := float64(seaLevel)

	// Tetra3D uses 16-bit vertex indices, so each mesh can hold at most 65535 verts.
	// 6 verts per cell → max ~10922 cells per chunk. Use rows of cells as chunks.
	const maxVertsPerMesh = 65535
	maxCellsPerChunk := maxVertsPerMesh / 6
	rowsPerChunk := maxCellsPerChunk / cells
	if rowsPerChunk < 1 {
		rowsPerChunk = 1
	}

	totalVerts := 0
	totalTris := 0
	chunkIdx := 0

	for zStart := 0; zStart < cells; zStart += rowsPerChunk {
		zEnd := zStart + rowsPerChunk
		if zEnd > cells {
			zEnd = cells
		}
		chunkRows := zEnd - zStart
		chunkCells := chunkRows * cells
		chunkVerts := chunkCells * 6

		verts := make([]tetra3d.VertexInfo, 0, chunkVerts)
		landIndices := make([]int, 0, chunkVerts)
		waterIndices := make([]int, 0)
		vertIdx := 0

		for z := zStart; z < zEnd; z++ {
			for x := 0; x < cells; x++ {
				h00 := heights[z][x]
				h10 := heights[z][x+1]
				h01 := heights[z+1][x]
				h11 := heights[z+1][x+1]

				c00 := heightColor(h00, sl)
				c10 := heightColor(h10, sl)
				c01 := heightColor(h01, sl)
				c11 := heightColor(h11, sl)

				y00 := max(float32(h00)*maxHeight, waterY)
				y10 := max(float32(h10)*maxHeight, waterY)
				y01 := max(float32(h01)*maxHeight, waterY)
				y11 := max(float32(h11)*maxHeight, waterY)

				isWater := h00 < sl && h10 < sl && h01 < sl && h11 < sl

				x0 := float32(x) * cellScale
				x1 := float32(x+1) * cellScale
				z0 := float32(z) * cellScale
				z1 := float32(z+1) * cellScale

				verts = append(verts,
					tetra3d.VertexInfo{X: x0, Y: y00, Z: z0, Colors: []tetra3d.Color{c00}},
					tetra3d.VertexInfo{X: x0, Y: y01, Z: z1, Colors: []tetra3d.Color{c01}},
					tetra3d.VertexInfo{X: x1, Y: y10, Z: z0, Colors: []tetra3d.Color{c10}},
				)
				tri1 := []int{vertIdx, vertIdx + 1, vertIdx + 2}
				vertIdx += 3

				verts = append(verts,
					tetra3d.VertexInfo{X: x1, Y: y10, Z: z0, Colors: []tetra3d.Color{c10}},
					tetra3d.VertexInfo{X: x0, Y: y01, Z: z1, Colors: []tetra3d.Color{c01}},
					tetra3d.VertexInfo{X: x1, Y: y11, Z: z1, Colors: []tetra3d.Color{c11}},
				)
				tri2 := []int{vertIdx, vertIdx + 1, vertIdx + 2}
				vertIdx += 3

				if isWater {
					waterIndices = append(waterIndices, tri1...)
					waterIndices = append(waterIndices, tri2...)
				} else {
					landIndices = append(landIndices, tri1...)
					landIndices = append(landIndices, tri2...)
				}
			}
		}

		meshName := fmt.Sprintf("terrain_%d", chunkIdx)
		mesh := tetra3d.NewMesh(meshName)
		mesh.AddVertices(verts...)

		// Split into MeshParts of ≤21000 tris each
		const maxTrisPerPart = 21000
		maxIdx := maxTrisPerPart * 3
		for i := 0; i < len(landIndices); i += maxIdx {
			end := i + maxIdx
			if end > len(landIndices) {
				end = len(landIndices)
			}
			mp := mesh.AddMeshPart(matLand)
			mp.AddTriangles(landIndices[i:end]...)
		}
		for i := 0; i < len(waterIndices); i += maxIdx {
			end := i + maxIdx
			if end > len(waterIndices) {
				end = len(waterIndices)
			}
			mp := mesh.AddMeshPart(matWater)
			mp.AddTriangles(waterIndices[i:end]...)
		}

		mesh.AutoNormal()
		mesh.UpdateBounds()
		mesh.SetActiveColorChannel(0)

		model := tetra3d.NewModel(meshName, mesh)
		model.FrustumCulling = false
		scene.Root.AddChildren(model)

		totalVerts += len(verts)
		totalTris += (len(landIndices) + len(waterIndices)) / 3
		chunkIdx++
	}

	fmt.Printf("Terrain: %d verts, %d tris, %d chunks\n", totalVerts, totalTris, chunkIdx)

	// Water plane extending beyond terrain edges
	{
		waterColor := tetra3d.NewColor(0.2, 0.4, 0.8, 1)
		extent := float32(500) // well past camera far
		center := float32(size) * cellScale / 2
		lo := center - extent
		hi := center + extent

		waterMesh := tetra3d.NewMesh("water_plane")
		waterMesh.AddVertices(
			tetra3d.VertexInfo{X: lo, Y: waterY, Z: lo, Colors: []tetra3d.Color{waterColor}},
			tetra3d.VertexInfo{X: lo, Y: waterY, Z: hi, Colors: []tetra3d.Color{waterColor}},
			tetra3d.VertexInfo{X: hi, Y: waterY, Z: lo, Colors: []tetra3d.Color{waterColor}},
			tetra3d.VertexInfo{X: hi, Y: waterY, Z: hi, Colors: []tetra3d.Color{waterColor}},
		)
		mp := waterMesh.AddMeshPart(matWater)
		mp.AddTriangles(0, 1, 2, 2, 1, 3)
		waterMesh.AutoNormal()
		waterMesh.UpdateBounds()
		waterMesh.SetActiveColorChannel(0)

		waterModel := tetra3d.NewModel("water_plane", waterMesh)
		waterModel.FrustumCulling = false
		scene.Root.AddChildren(waterModel)
	}

	// Add directional sun light
	sun := tetra3d.NewDirectionalLight("sun", 1, 1, 1, sunEnergy)
	sunRot := tetra3d.NewMatrix4Rotate(0, 1, 0, sunYaw).Rotated(1, 0, 0, sunPitch)
	sun.SetLocalRotation(sunRot)
	scene.Root.AddChildren(sun)

	// Set ambient light
	scene.World.AmbientLight.SetEnergy(ambientEnergy)

	return scene
}
