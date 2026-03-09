package main

import (
	"fmt"
	"image/color"
	"log"
	"time"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/ebitenutil"
	"github.com/solarlune/tetra3d"
)

const (
	screenWidth  = 1280
	screenHeight = 720
	gridSize     = 200
	cellScale    = 1.0
	maxHeight    = 40.0
	seaLevel     = 0.08
)

var (
	sunYaw        float32 = -0.8  // radians (~-45°)
	sunPitch      float32 = -0.6  // radians (~-34° downward)
	sunEnergy     float32 = 0.8
	ambientEnergy float32 = 0.25
)

// Game implements ebiten.Game.
type Game struct {
	scene  *tetra3d.Scene
	camera *tetra3d.Camera
	camCtl *CameraController
	sun    *tetra3d.DirectionalLight
}

func (g *Game) Update() error {
	g.camCtl.Update()
	return nil
}

func (g *Game) Draw(screen *ebiten.Image) {
	g.camera.Clear()
	g.camera.RenderScene(g.scene)

	screen.DrawImage(g.camera.ColorTexture(), nil)

	// Debug overlay
	pos := g.camera.LocalPosition()
	rot := g.camera.LocalRotation()
	fwd := rot.Forward().Invert()

	// Count scene nodes
	nodes := g.scene.Root.SearchTree().INodes()

	sunFwd := g.sun.WorldRotation().Forward()
	debugStr := fmt.Sprintf(
		"FPS: %0.1f\nCam Pos: (%.1f, %.1f, %.1f)\nCam Fwd: (%.2f, %.2f, %.2f)\nPitch: %.2f  Yaw: %.2f\nScene nodes: %d\nFar: %.0f  FOV: %.0f\nSun Dir: (%.2f, %.2f, %.2f)",
		ebiten.ActualFPS(),
		pos.X, pos.Y, pos.Z,
		fwd.X, fwd.Y, fwd.Z,
		g.camCtl.pitch, g.camCtl.yaw,
		len(nodes),
		g.camera.Far(), g.camera.FieldOfView(),
		sunFwd.X, sunFwd.Y, sunFwd.Z,
	)
	ebitenutil.DebugPrintAt(screen, debugStr, 10, 10)
	_ = color.White // suppress unused import
}

func (g *Game) Layout(outsideWidth, outsideHeight int) (int, int) {
	return screenWidth, screenHeight
}

func main() {
	seed := time.Now().UnixNano()
	// Allow deterministic seeds via a simple override:
	// To test with a fixed seed, change the line above.
	fmt.Printf("Seed: %d\n", seed)

	heights := GenerateHeightmap(gridSize, seed)
	scene := BuildTerrainScene(heights, gridSize, cellScale, maxHeight, seaLevel)

	cam := tetra3d.NewCamera(screenWidth, screenHeight)
	cam.SetFieldOfView(60)
	cam.SetFar(500)

	// Position camera above the center of the terrain
	centerX := float32(gridSize) * cellScale / 2
	centerZ := float32(gridSize) * cellScale / 2
	cam.SetLocalPosition(centerX, maxHeight*2, centerZ)

	scene.Root.AddChildren(cam)

	camCtl := NewCameraController(cam)

	sun := scene.Root.Get("sun").(*tetra3d.DirectionalLight)

	game := &Game{
		scene:  scene,
		camera: cam,
		camCtl: camCtl,
		sun:    sun,
	}

	ebiten.SetWindowSize(screenWidth, screenHeight)
	ebiten.SetWindowTitle("Goheim - Island Terrain")
	ebiten.SetWindowResizingMode(ebiten.WindowResizingModeEnabled)

	if err := ebiten.RunGame(game); err != nil {
		log.Fatal(err)
	}
}
