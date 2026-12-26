package main

import (
	"math"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/inpututil"
)

func (g *game) Update() error {
	jump := jumpPressed()

	if g.phase == phaseTitle || g.phase == phaseGameOver {
		if jump || inpututil.IsKeyJustPressed(ebiten.KeyEnter) {
			g.resetRound(true)
		}
		return nil
	}

	g.tickToggle = !g.tickToggle
	if !g.tickToggle {
		if jump && g.phase == phasePlaying && g.pinkie.y == 0 {
			g.pinkie.vy = jumpVY
		}
		return nil
	}

	switch g.phase {
	case phaseLevelClear:
		g.updateLevelClear()
	case phaseHit:
		g.updateHit()
	case phasePlaying:
		g.updatePlaying(jump)
	}
	return nil
}

func jumpPressed() bool {
	return inpututil.IsKeyJustPressed(ebiten.KeySpace) ||
		inpututil.IsKeyJustPressed(ebiten.KeyArrowUp) ||
		inpututil.IsMouseButtonJustPressed(ebiten.MouseButtonLeft)
}

func (g *game) updateLevelClear() {
	g.phaseTimer--
	if g.phaseTimer <= 0 {
		g.level++
		g.resetRound(false)
	}
}

func (g *game) updateHit() {
	g.pinkie.y += g.pinkie.vy
	g.pinkie.vy += 0.5
	g.phaseTimer--
	if g.phaseTimer > 0 {
		return
	}

	if g.lives <= 0 {
		if g.score > g.highScore {
			g.highScore = g.score
		}
		g.phase = phaseGameOver
		return
	}

	g.score = 0
	g.resetRound(false)
}

func (g *game) updatePlaying(jump bool) {
	g.frames++
	g.groundOffset = math.Mod(g.groundOffset+8+float64(g.factor), 80)

	if g.advanceClock() {
		return
	}
	g.updatePinkie(jump)
	g.updateHater()
	g.updateCoin()
	g.checkHaterCollision()
}

func (g *game) advanceClock() bool {
	if g.frames%30 != 0 {
		return false
	}
	g.seconds++
	if g.seconds < levelSeconds {
		return false
	}
	g.pinkie.vy = jumpVY
	g.phase = phaseLevelClear
	g.phaseTimer = transitionTick
	return true
}

func (g *game) updatePinkie(jump bool) {
	g.pinkie.y += g.pinkie.vy
	g.pinkie.vy += gravity
	if g.pinkie.y >= 0 && g.pinkie.vy > 0 {
		g.pinkie.y = 0
		g.pinkie.vy = 0
	}
	if jump && g.pinkie.y == 0 {
		g.pinkie.vy = jumpVY
	}
}

func (g *game) updateHater() {
	g.hater.vx = -12 - float64(g.factor*2)
	g.hater.x += g.hater.vx
	if g.hater.x < -300 {
		g.factor++
		g.hater = newHater(g.factor)
	}
}

func (g *game) updateCoin() {
	g.coin.x += g.coin.vx
	g.coin.y += g.coin.vy
	if g.coin.vy < 0 {
		g.coin.vy *= 2
	}

	px, py := g.pinkiePos()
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
}

func (g *game) checkHaterCollision() {
	px, py := g.pinkiePos()
	if !intersects(g.hater.x, g.hater.y, px, py) {
		return
	}
	g.lives--
	g.pinkie.vy = -20
	g.phase = phaseHit
	g.phaseTimer = transitionTick
}
