package main

import (
	"fmt"
	"image/color"
	"log"
	"math"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/ebitenutil"
	"github.com/hajimehoshi/ebiten/v2/inpututil"
	"github.com/hajimehoshi/ebiten/v2/vector"
)

const (
	worldW         = 1280
	worldH         = 720
	pinkieBaseX    = 160.0
	pinkieBaseY    = 460.0
	gravity        = 0.88
	jumpVY         = -22.0
	levelSeconds   = 30
	startingLives  = 3
	hitDist        = 100.0
	transitionTick = 54 // ~1.8s at 30 Hz
)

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
	groundOffset float64
	tickToggle   bool // Ebitengine ticks at 60 Hz; step game logic every other frame (30 Hz)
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
}

func intersects(ax, ay, bx, by float64) bool {
	return math.Abs(ax-bx) < hitDist && math.Abs(ay-by) < hitDist
}

func (g *game) jumpPressed() bool {
	return inpututil.IsKeyJustPressed(ebiten.KeySpace) ||
		inpututil.IsKeyJustPressed(ebiten.KeyArrowUp) ||
		inpututil.IsMouseButtonJustPressed(ebiten.MouseButtonLeft)
}

func (g *game) Update() error {
	jump := g.jumpPressed()

	if g.phase == phaseTitle || g.phase == phaseGameOver {
		if jump || inpututil.IsKeyJustPressed(ebiten.KeyEnter) {
			g.resetRound(true)
		}
		return nil
	}

	// Step simulation at 30 Hz to match original refactor-donkey physics.
	g.tickToggle = !g.tickToggle
	if !g.tickToggle {
		if jump && g.phase == phasePlaying && g.pinkie.y == 0 {
			g.pinkie.vy = jumpVY
		}
		return nil
	}

	switch g.phase {
	case phaseLevelClear:
		g.phaseTimer--
		if g.phaseTimer <= 0 {
			g.level++
			g.resetRound(false)
		}
		return nil

	case phaseHit:
		g.pinkie.y += g.pinkie.vy
		g.pinkie.vy += 0.5
		g.phaseTimer--
		if g.phaseTimer <= 0 {
			if g.lives <= 0 {
				if g.score > g.highScore {
					g.highScore = g.score
				}
				g.phase = phaseGameOver
			} else {
				g.score = 0
				g.resetRound(false)
			}
		}
		return nil
	}

	// phasePlaying
	g.frames++
	g.groundOffset = math.Mod(g.groundOffset+8+float64(g.factor), 80)

	if g.frames%30 == 0 {
		g.seconds++
		if g.seconds >= levelSeconds {
			g.pinkie.vy = jumpVY
			g.phase = phaseLevelClear
			g.phaseTimer = transitionTick
			return nil
		}
	}

	// Player
	g.pinkie.y += g.pinkie.vy
	g.pinkie.vy += gravity
	if g.pinkie.y >= 0 && g.pinkie.vy > 0 {
		g.pinkie.y = 0
		g.pinkie.vy = 0
	}
	if jump && g.pinkie.y == 0 {
		g.pinkie.vy = jumpVY
	}

	// Hater
	g.hater.vx = -12 - float64(g.factor*2)
	g.hater.x += g.hater.vx
	if g.hater.x < -300 {
		g.factor++
		g.hater = newHater(g.factor)
	}

	// Coin
	g.coin.x += g.coin.vx
	g.coin.y += g.coin.vy
	if g.coin.vy < 0 {
		g.coin.vy *= 2
	}

	px := pinkieBaseX + g.pinkie.x
	py := pinkieBaseY + g.pinkie.y

	if g.coin.vy == 0 && intersects(g.coin.x, g.coin.y, px, py) {
		g.coin.vx = 0
		g.coin.vy = -1
		g.points += g.factor + 1
		g.factor = g.points
		g.score = g.points
		if g.score > g.highScore {
			g.highScore = g.score
		}
	}

	if g.coin.x < -300 {
		g.factor = 0
		g.points = 0
		g.coin = newCoin(0)
	} else if g.coin.y < -1000 {
		g.coin = newCoin(g.points)
	}

	if intersects(g.hater.x, g.hater.y, px, py) {
		g.lives--
		g.pinkie.vy = -20
		g.phase = phaseHit
		g.phaseTimer = transitionTick
	}

	return nil
}

func (g *game) Draw(screen *ebiten.Image) {
	screen.Fill(color.RGBA{29, 37, 71, 255})

	// Ground
	vector.DrawFilledRect(screen, 0, float32(pinkieBaseY+72), worldW, worldH, color.RGBA{44, 140, 88, 255}, false)
	for x := -g.groundOffset; x < worldW+80; x += 80 {
		vector.DrawFilledRect(screen, float32(x), float32(pinkieBaseY+72), 40, 14, color.RGBA{33, 110, 69, 255}, false)
	}

	// Coin
	vector.DrawFilledCircle(screen, float32(g.coin.x), float32(g.coin.y), 28, color.RGBA{255, 209, 102, 255}, true)

	// Hater
	vector.DrawFilledRect(screen, float32(g.hater.x-42), float32(g.hater.y-36), 84, 72, color.RGBA{239, 71, 111, 255}, false)

	// Pinkie
	pCol := color.RGBA{255, 102, 179, 255}
	if g.phase == phaseHit {
		pCol = color.RGBA{255, 153, 170, 255}
	}
	vector.DrawFilledRect(screen, float32(pinkieBaseX+g.pinkie.x-36), float32(pinkieBaseY+g.pinkie.y-36), 72, 72, pCol, false)

	// HUD
	ebitenutil.DebugPrintAt(screen, fmt.Sprintf(
		"Score: %d  High: %d  Level: %d  Lives: %d  Factor: %d  Time: %ds",
		g.score, g.highScore, g.level, g.lives, g.factor, g.seconds,
	), 20, 16)

	switch g.phase {
	case phaseTitle:
		ebitenutil.DebugPrintAt(screen, "Refactor Donkey (Go + Ebitengine) — Press Space / Up / Click to Start", worldW/2-220, worldH/2)
	case phaseLevelClear:
		ebitenutil.DebugPrintAt(screen, fmt.Sprintf("Level %d Clear!", g.level), worldW/2-50, worldH/2)
	case phaseHit:
		ebitenutil.DebugPrintAt(screen, "Ouch!", worldW/2-20, worldH/2)
	case phaseGameOver:
		ebitenutil.DebugPrintAt(screen, fmt.Sprintf("Game Over (Score %d) — Press Space / Enter to Restart", g.score), worldW/2-180, worldH/2)
	}
}

func (g *game) Layout(int, int) (int, int) {
	return worldW, worldH
}

func main() {
	ebiten.SetWindowSize(worldW, worldH)
	ebiten.SetWindowTitle("Refactor Donkey (Go + Ebitengine)")

	g := &game{
		phase: phaseTitle,
		lives: startingLives,
		level: 1,
		hater: newHater(0),
		coin:  newCoin(0),
	}
	if err := ebiten.RunGame(g); err != nil {
		log.Fatal(err)
	}
}
