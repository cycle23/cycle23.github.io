package main

import (
	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/inpututil"
)

func (g *game) Update() error {
	jump := jumpPressed()
	g.events = g.events[:0]

	if inpututil.IsKeyJustPressed(ebiten.KeyM) {
		g.sound.toggleMute()
	}

	if g.phase == phaseTitle || g.phase == phaseGameOver {
		if jump || inpututil.IsKeyJustPressed(ebiten.KeyEnter) {
			g.resetRound(true)
			g.sound.playMusic()
		}
		return nil
	}

	g.tickToggle = !g.tickToggle
	if !g.tickToggle {
		g.interpAlpha = 1.0
		if jump && g.phase == phasePlaying && g.pinkie.y == 0 {
			g.pinkie.vy = jumpVY
			g.events = append(g.events, "jump")
			g.sound.playEvents(g.events)
		}
		return nil
	}

	g.capturePrev()
	g.interpAlpha = 0.5
	g.animTick++

	if g.shakeTicks > 0 {
		g.shakeTicks--
	}

	switch g.phase {
	case phaseLevelClear:
		g.updateLevelClear()
	case phaseHit:
		g.updateHit()
	case phasePlaying:
		g.updatePlaying(jump)
	}

	g.sound.playEvents(g.events)
	if g.phase == phaseGameOver {
		g.sound.stopMusic()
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
		saveHighScore(g.highScore)
		g.phase = phaseGameOver
		return
	}

	g.score = 0
	g.resetRound(false)
}

func (g *game) updatePlaying(jump bool) {
	g.frames++
	g.groundOffset += 8 + float64(g.factor)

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
	g.events = append(g.events, "level_clear")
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
		g.events = append(g.events, "jump")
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
		g.events = append(g.events, "coin")
		if g.score > g.highScore {
			g.highScore = g.score
			saveHighScore(g.highScore)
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
	g.shakeTicks = 8
	g.events = append(g.events, "hit")
}
