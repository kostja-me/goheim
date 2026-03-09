package main

import (
	"math"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/solarlune/tetra3d"
)

// CameraController handles free-fly camera movement and mouse look.
type CameraController struct {
	Camera *tetra3d.Camera

	yaw   float32
	pitch float32

	moveSpeed float32
	lookSpeed float32

	prevMouseX, prevMouseY int
	locked                 bool
}

// NewCameraController creates a CameraController with sensible defaults.
// Starts with a downward pitch so the terrain is visible immediately.
func NewCameraController(cam *tetra3d.Camera) *CameraController {
	cc := &CameraController{
		Camera:    cam,
		moveSpeed: 0.25,
		lookSpeed: 3.0,
		pitch:     -0.6, // ~34 degrees downward
		locked:    true,
	}
	// Apply initial rotation so camera looks down at the terrain
	rot := tetra3d.NewMatrix4Rotate(0, 1, 0, cc.yaw).Rotated(1, 0, 0, cc.pitch)
	cam.SetLocalRotation(rot)
	return cc
}

// Update processes input and moves/rotates the camera.
func (cc *CameraController) Update() {
	// Mouse look
	mx, my := ebiten.CursorPosition()

	if cc.locked {
		ebiten.SetCursorMode(ebiten.CursorModeCaptured)

		w, h := cc.Camera.Size()
		dx := float32(mx-cc.prevMouseX) / float32(w)
		dy := float32(my-cc.prevMouseY) / float32(h)

		cc.yaw -= dx * cc.lookSpeed
		cc.pitch -= dy * cc.lookSpeed

		// Clamp pitch
		maxPitch := float32(math.Pi/2 - 0.05)
		if cc.pitch > maxPitch {
			cc.pitch = maxPitch
		}
		if cc.pitch < -maxPitch {
			cc.pitch = -maxPitch
		}

		// Apply rotation: yaw around Y, then pitch around X
		rot := tetra3d.NewMatrix4Rotate(0, 1, 0, cc.yaw).Rotated(1, 0, 0, cc.pitch)
		cc.Camera.SetLocalRotation(rot)
	}

	cc.prevMouseX = mx
	cc.prevMouseY = my

	// Toggle mouse lock with right click
	if ebiten.IsMouseButtonPressed(ebiten.MouseButtonRight) {
		// handled via just-pressed below
	}

	// WASD movement relative to camera orientation
	forward := cc.Camera.LocalRotation().Forward().Invert()
	right := cc.Camera.LocalRotation().Right()

	speed := cc.moveSpeed
	if ebiten.IsKeyPressed(ebiten.KeyShift) {
		speed *= 3
	}

	pos := cc.Camera.LocalPosition()

	if ebiten.IsKeyPressed(ebiten.KeyW) {
		pos = pos.Add(forward.Scale(speed))
	}
	if ebiten.IsKeyPressed(ebiten.KeyS) {
		pos = pos.Add(forward.Scale(-speed))
	}
	if ebiten.IsKeyPressed(ebiten.KeyA) {
		pos = pos.Add(right.Scale(-speed))
	}
	if ebiten.IsKeyPressed(ebiten.KeyD) {
		pos = pos.Add(right.Scale(speed))
	}

	// Vertical movement
	if ebiten.IsKeyPressed(ebiten.KeyQ) || ebiten.IsKeyPressed(ebiten.KeySpace) {
		pos.Y += speed
	}
	if ebiten.IsKeyPressed(ebiten.KeyE) || ebiten.IsKeyPressed(ebiten.KeyControl) {
		pos.Y -= speed
	}

	// Scroll wheel vertical
	_, scrollY := ebiten.Wheel()
	if scrollY != 0 {
		pos.Y += float32(scrollY) * speed * 2
	}

	cc.Camera.SetLocalPositionVec(pos)
}
