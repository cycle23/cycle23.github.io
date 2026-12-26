package main

import "math"

type phase int

const (
	phaseTitle phase = iota
	phaseIntro
	phasePlaying
	phaseLevelClear
	phaseHit
	phaseGameOver
)

type goatBehavior int

const (
	goatNormal goatBehavior = iota
	goatBrake
	goatWindup
	goatCharge
	goatHop
)

const (
	introTicks      = 210 // ~3.5s opening donkey intro (matches full VO line)
	levelClearTicks = 230 // ~3.8s level-clear celebration (matches full VO line)
	finalLevelSecs  = 90  // Final Level 7 lasts 90s
)

type entity struct {
	x, y   float64
	vx, vy float64
}

type game struct {
	phase        phase
	pinkie       entity
	scaleX       float64
	scaleY       float64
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
	groundOffset      float64
	shakeTicks        int
	roosterFlashTicks int
	coinBaseX         float64
	coinBaseY         float64
	coinAge           float64
	coinAlpha         float32
	coinCaught        bool
	coinWarpTicks     int
	coinWarpX         float64
	coinWarpY         float64
	coinTrail         [4][2]float64
	goatMode          goatBehavior
	goatTimer         int
	goatTriggered     bool
	goatPassCount     int
	goatScale         float64
	classicFlip       bool
	jumpsUsed         int
	jumpBuffer        float64
	jumpHeld     bool
	events       []string
	assets       *gameAssets
	sound        *gameAudio
	fonts        *gameFonts
}

func newGame() *game {
	return &game{
		phase:     phaseTitle,
		scaleX:    1,
		scaleY:    1,
		lives:     startingLives,
		level:     1,
		hater:     newHater(0),
		coin:      newCoin(0),
		coinBaseX: 1600,
		coinBaseY: 385,
		coinAlpha: 1,
		goatScale: 1,
	}
}

func newHater(factor int) entity {
	return entity{x: 1600, y: 637, vx: haterBaseVX + float64(factor)*haterFactorVX}
}

func newCoin(points int) entity {
	vx := roosterBaseVX
	if points > 0 {
		vx = roosterBaseVX * float64(points+1) / 2.0
	}
	return entity{x: 1600, y: 355, vx: vx}
}

func (g *game) resetRound(resetRun bool) {
	if resetRun {
		g.lives = startingLives
		g.level = 1
		g.score = 0
		g.classicFlip = false
		g.goatScale = 1
	}
	if !g.isFinalLevel() {
		g.classicFlip = false
		g.goatScale = 1
	}
	if g.goatScale <= 0 {
		g.goatScale = 1
	}
	g.pinkie = entity{}
	g.scaleX = 1
	g.scaleY = 1
	g.hater = newHater(0)
	g.goatMode = goatNormal
	g.goatTimer = 0
	g.goatTriggered = false
	g.coin = newCoin(0)
	g.coinBaseX = g.coin.x
	g.coinBaseY = 360
	g.coinAge = 0
	g.coinAlpha = 1
	g.coinCaught = false
	g.coinWarpTicks = 0
	g.coinTrail = [4][2]float64{}
	g.factor = 0
	g.points = 0
	g.frames = 0
	g.seconds = 0
	g.jumpsUsed = 0
	g.jumpBuffer = 0
	g.phase = phasePlaying
}

func (g *game) isFinalLevel() bool {
	return g.level >= 1 && ((g.level-1)%7) == 6
}

func (g *game) levelDuration() int {
	if g.isFinalLevel() {
		return finalLevelSecs
	}
	return levelSeconds
}

func (g *game) levelSpeedScale() float64 {
	if g.level <= 1 {
		return 1.0
	}
	return math.Pow(1.10, float64(g.level-1))
}

func (g *game) pinkiePos() (float64, float64) {
	return pinkieBaseX + g.pinkie.x, pinkieBaseY + g.pinkie.y
}

func intersectsAABB(ax, ay float64, a hitbox, bx, by float64, b hitbox) bool {
	return math.Abs(ax-bx) < (a.w+b.w)/2 && math.Abs(ay-by) < (a.h+b.h)/2
}
