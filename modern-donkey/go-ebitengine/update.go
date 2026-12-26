package main

import (
	"math"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/inpututil"
)

func (g *game) Update() error {
	jumpPressed := isJumpJustPressed()
	g.jumpHeld = isJumpHeld()
	g.events = g.events[:0]

	stepDir := 1
	if ebiten.IsKeyPressed(ebiten.KeyShift) {
		stepDir = -1
	}
	if inpututil.IsKeyJustPressed(ebiten.KeyM) {
		g.sound.toggleMute()
	}
	if inpututil.IsKeyJustPressed(ebiten.KeyB) {
		g.sound.cycleMusic(stepDir)
	}
	if inpututil.IsKeyJustPressed(ebiten.KeyS) {
		g.sound.cycleSFX(stepDir)
	}
	if inpututil.IsKeyJustPressed(ebiten.KeyV) {
		g.sound.cycleVoice(stepDir)
	}
	if inpututil.IsKeyJustPressed(ebiten.KeyG) {
		g.assets.cycleArt(stepDir)
	}

	if g.shakeTicks > 0 {
		g.shakeTicks--
	}
	if g.roosterFlashTicks > 0 {
		g.roosterFlashTicks--
	}

	if g.phase == phaseTitle || g.phase == phaseGameOver {
		g.groundOffset += ambientSpeed * stepSec
		if jumpPressed || inpututil.IsKeyJustPressed(ebiten.KeyEnter) {
			g.resetRound(true)
			g.assets.setLevelTheme(g.level)
			g.sound.setMusicForLevel(g.level)
			g.phase = phaseIntro
			g.phaseTimer = introTicks
			g.events = append(g.events, "intro")
			g.sound.playEvents(g.events, g.level)
			g.sound.playMusic()
		}
		return nil
	}

	if g.phase == phaseIntro {
		g.frames++
		g.groundOffset += ambientSpeed * stepSec
		g.phaseTimer--
		if g.phaseTimer <= 0 || jumpPressed || inpututil.IsKeyJustPressed(ebiten.KeyEnter) {
			g.phase = phasePlaying
		}
		g.sound.tick()
		return nil
	}

	if jumpPressed && g.phase == phasePlaying {
		g.jumpBuffer = jumpBufferSec
	}

	switch g.phase {
	case phaseLevelClear:
		g.updateLevelClear()
	case phaseHit:
		g.updateHit()
	case phasePlaying:
		g.updatePlaying()
	}

	g.sound.playEvents(g.events, g.level)
	g.sound.tick()
	if g.phase == phaseGameOver {
		g.sound.stopMusic()
	}
	return nil
}

func isJumpJustPressed() bool {
	return inpututil.IsKeyJustPressed(ebiten.KeySpace) ||
		inpututil.IsKeyJustPressed(ebiten.KeyArrowUp) ||
		inpututil.IsMouseButtonJustPressed(ebiten.MouseButtonLeft)
}

func isJumpHeld() bool {
	return ebiten.IsKeyPressed(ebiten.KeySpace) ||
		ebiten.IsKeyPressed(ebiten.KeyArrowUp) ||
		ebiten.IsMouseButtonPressed(ebiten.MouseButtonLeft)
}

func (g *game) updateLevelClear() {
	g.frames++
	g.groundOffset += ambientSpeed * stepSec
	g.phaseTimer--
	if g.phaseTimer <= 0 {
		g.level++
		g.assets.setLevelTheme(g.level)
		g.sound.setMusicForLevel(g.level)
		g.resetRound(false)
	}
}

func (g *game) updateHit() {
	g.pinkie.y += g.pinkie.vy * stepSec
	g.pinkie.vy += hitGravity * stepSec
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

	g.resetRound(false)
}

func (g *game) updatePlaying() {
	g.frames++
	prevStride := int(g.groundOffset / dashStridePx)
	g.groundOffset += (groundBaseSpeed + float64(g.factor)*groundFactorSpeed) * stepSec
	if g.pinkie.y == 0 && int(g.groundOffset/dashStridePx) != prevStride {
		g.events = append(g.events, "hoof")
	}

	if g.advanceClock() {
		return
	}
	g.updatePinkie()
	g.updateHater()
	g.updateCoin()
	g.checkHaterCollision()
}

func (g *game) advanceClock() bool {
	if g.frames%60 != 0 {
		return false
	}
	g.seconds++
	if g.seconds < levelSeconds {
		return false
	}
	g.pinkie.vy = jumpVY
	g.phase = phaseLevelClear
	g.phaseTimer = levelClearTicks
	g.events = append(g.events, "level_clear")
	return true
}

func (g *game) updatePinkie() {
	wasAirborne := g.pinkie.y < 0

	if g.jumpBuffer > 0 {
		g.jumpBuffer = math.Max(0, g.jumpBuffer-stepSec)
	}

	g.pinkie.y += g.pinkie.vy * stepSec
	g.pinkie.vy += gravity * stepSec

	// Variable jump height: releasing jump early while ascending softens the arc.
	if !g.jumpHeld && g.pinkie.vy < 0 {
		g.pinkie.vy *= 1 - (1-jumpCutFactor)*6*stepSec
	}

	if g.pinkie.y >= 0 && g.pinkie.vy > 0 {
		g.pinkie.y = 0
		g.pinkie.vy = 0
		if wasAirborne {
			g.scaleX = 1.18
			g.scaleY = 0.84
		}
	}

	if g.jumpBuffer > 0 && g.pinkie.y == 0 {
		g.pinkie.vy = jumpVY
		g.jumpBuffer = 0
		g.scaleX = 0.86
		g.scaleY = 1.16
		g.events = append(g.events, "jump")
	}

	relax := 1 - math.Exp(-12*stepSec)
	g.scaleX += (1 - g.scaleX) * relax
	g.scaleY += (1 - g.scaleY) * relax
}

func (g *game) updateHater() {
	g.hater.vx = haterBaseVX + float64(g.factor)*haterFactorVX
	g.hater.x += g.hater.vx * stepSec
	if g.hater.x < -300 {
		g.factor++
		g.hater = newHater(g.factor)
	}
}

func (g *game) updateCoin() {
	g.coin.x += g.coin.vx * stepSec
	g.coin.y += g.coin.vy * stepSec
	if g.coin.vy < 0 {
		g.coin.vy *= 1 + 12*stepSec
	}

	px, py := g.pinkiePos()
	if g.coin.vy == 0 && intersectsAABB(g.coin.x, g.coin.y, roosterBox, px, py, donkeyBox) {
		g.coin.vx = 0
		g.coin.vy = roosterRiseVY
		g.roosterFlashTicks = 24
		earned := g.factor + 1
		g.points += earned
		g.factor = g.points
		g.score += earned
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
	if !intersectsAABB(g.hater.x, g.hater.y, goatBox, px, py, donkeyBox) {
		return
	}
	g.lives--
	g.pinkie.vy = hitVY
	g.phase = phaseHit
	g.phaseTimer = transitionTick
	g.shakeTicks = 16
	g.events = append(g.events, "hit")
}
