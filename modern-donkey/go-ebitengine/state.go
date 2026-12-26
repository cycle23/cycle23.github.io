package main

import "math"

type phase int

const (
	phaseTitle phase = iota
	phasePlaying
	phaseLevelClear
	phaseHit
	phaseGameOver
)

type entity struct {
	x, y   float64
	vx, vy float64
}

type game struct {
	phase        phase
	pinkie       entity
	hater        entity
	coin         entity
	factor       int
	points       int
	lives        int
	level        int
	frames       int
	seconds      int
	score        int
	highScore    int
	phaseTimer   int
	groundOffset     float64
	prevPinkie       entity
	prevHater        entity
	prevCoin         entity
	prevGroundOffset float64
	interpAlpha      float64
	animTick         int
	shakeTicks       int
	tickToggle       bool // Ebitengine ticks at 60 Hz; step simulation every other frame (30 Hz)
	events       []string
	assets       *gameAssets
	sound        *gameAudio
	fonts        *gameFonts
}

func newGame() *game {
	g := &game{
		phase:       phaseTitle,
		lives:       startingLives,
		level:       1,
		hater:       newHater(0),
		coin:        newCoin(0),
		interpAlpha: 1,
	}
	g.capturePrev()
	return g
}

func newHater(factor int) entity {
	return entity{x: 1600, y: 440, vx: -12 - float64(factor*2)}
}

func newCoin(points int) entity {
	vx := -8.0
	if points > 0 {
		vx = -8.0 * float64(points+1) / 2.0
	}
	return entity{x: 1600, y: 180, vx: vx}
}

func (g *game) resetRound(resetRun bool) {
	if resetRun {
		g.lives = startingLives
		g.level = 1
		g.score = 0
	}
	g.pinkie = entity{}
	g.hater = newHater(0)
	g.coin = newCoin(0)
	g.factor = 0
	g.points = 0
	g.frames = 0
	g.seconds = 0
	g.phase = phasePlaying
	g.capturePrev()
	g.interpAlpha = 1
}

func (g *game) capturePrev() {
	g.prevPinkie = g.pinkie
	g.prevHater = g.hater
	g.prevCoin = g.coin
	g.prevGroundOffset = g.groundOffset
}

func (g *game) pinkiePos() (float64, float64) {
	return pinkieBaseX + g.pinkie.x, pinkieBaseY + g.pinkie.y
}

func intersects(ax, ay, bx, by float64) bool {
	return math.Abs(ax-bx) < hitDist && math.Abs(ay-by) < hitDist
}
