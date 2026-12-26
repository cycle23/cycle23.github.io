package main

const (
	worldW  = 1280
	worldH  = 720
	stepSec = 1.0 / 60.0

	pinkieBaseX = 160.0
	pinkieBaseY = 460.0
	groundY     = pinkieBaseY + 72

	// Real-world units (px/s and px/s^2) matching the exact original ~275px jump arc.
	gravity       = 792.0  // 0.88 * 30^2
	hitGravity    = 450.0  // 0.5 * 30^2
	jumpVY        = -660.0 // -22 * 30
	hitVY         = -600.0 // -20 * 30
	jumpCutFactor = 0.55
	jumpBufferSec = 0.12

	haterBaseVX       = -360.0 // -12 * 30
	haterFactorVX     = -60.0  // -2 * 30
	roosterBaseVX     = -240.0 // -8 * 30
	roosterRiseVY     = -30.0  // -1 * 30
	groundBaseSpeed   = 240.0  // 8 * 30
	groundFactorSpeed = 30.0   // 1 * 30
	ambientSpeed      = 120.0  // 4 * 30

	levelSeconds   = 30
	startingLives  = 3
	transitionTick = 108 // 1.8s at 60 Hz
)

type hitbox struct{ w, h float64 }

var (
	donkeyBox  = hitbox{w: 72, h: 68}
	goatBox    = hitbox{w: 68, h: 54}
	roosterBox = hitbox{w: 56, h: 56}
)
