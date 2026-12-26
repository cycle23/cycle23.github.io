package main

import (
	"fmt"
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
	if inpututil.IsKeyJustPressed(ebiten.KeyComma) {
		g.sound.adjustVolume(-0.10)
	}
	if inpututil.IsKeyJustPressed(ebiten.KeyPeriod) {
		g.sound.adjustVolume(0.10)
	}
	if inpututil.IsKeyJustPressed(ebiten.KeyG) {
		g.assets.cycleArt(stepDir)
	}
	if inpututil.IsKeyJustPressed(ebiten.KeyN) && (g.phase == phasePlaying || g.phase == phaseIntro) {
		g.level++
		g.assets.setLevelTheme(g.level)
		g.sound.setMusicForLevel(g.level)
		g.resetRound(false)
		return nil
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
	if rem := levelSeconds - g.seconds; rem >= 1 && rem <= 5 {
		g.events = append(g.events, fmt.Sprintf("countdown_%d", rem))
	}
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

func (g *game) respawnCoin(points int) {
	g.coin = newCoin(points)
	g.coinBaseX = g.coin.x
	g.coinBaseY = 385
	g.coinAge = 0
	g.coinAlpha = 1
	g.coinCaught = false
	g.coinWarpTicks = 0
	g.coinTrail = [4][2]float64{}
}

func (g *game) updateCoin() {
	if g.coinWarpTicks > 0 {
		g.coinWarpTicks--
	}

	if g.coin.x < -300 {
		g.factor = 0
		g.points = 0
		g.respawnCoin(0)
		return
	}

	if g.coinCaught || g.coin.vy < 0 {
		g.coin.x += g.coin.vx * stepSec
		g.coin.y += g.coin.vy * stepSec
		if g.coin.vy < 0 {
			g.coin.vy *= 1 + 12*stepSec
		}
	} else if g.coin.vx != 0 {
		prevAlpha := g.coinAlpha
		g.coinAge += stepSec
		t := g.coinAge
		lv := ((g.level - 1) % 7) + 1

		speedMul := 1.0
		dx, dy := 0.0, 0.0
		alpha := float32(1.0)

		switch lv {
		case 1: // Folk: gentle bob & subtle speed drift
			speedMul = 1.0 + 0.18*math.Sin(2.0*t)
			dy = 42.0 * math.Sin(2.2*t)
		case 2: // Synth: deeper swoop & surge
			speedMul = 1.0 + 0.30*math.Sin(2.6*t)
			dy = 68.0 * math.Sin(2.9*t)
		case 3: // GoldRush: canyon dive & hop
			speedMul = 1.0 + 0.38*math.Sin(3.1*t)
			dy = 64.0*math.Sin(3.3*t) + 22.0*math.Sin(6.6*t)
		case 4: // Ragtime: jazz loop-de-loop
			speedMul = 1.0 + 0.25*math.Sin(2.5*t)
			dx = 68.0 * math.Cos(3.8*t)
			dy = 68.0 * math.Sin(3.8*t)
		case 5: // FiddleHyb: fast figure-8 reel
			speedMul = 1.0 + 0.35*math.Sin(3.6*t)
			dx = 82.0 * math.Cos(3.4*t)
			dy = 78.0 * math.Sin(6.8*t)
		case 6: // Polka: energetic double-loop Alpine bounce
			speedMul = 1.0 + 0.42*math.Sin(4.2*t)
			dx = 86.0 * math.Cos(4.6*t)
			dy = 76.0*math.Sin(4.6*t) + 22.0*math.Sin(9.2*t)
		default: // L7 Original: psychedelic loop + periodic vanish/reappear flourish
			speedMul = 1.0 + 0.32*math.Sin(3.4*t)
			dx = 64.0 * math.Cos(4.0*t)
			dy = 72.0 * math.Sin(4.0*t)
			const warpPeriod = 1.80
			ph := math.Mod(t, warpPeriod)
			switch {
			case ph < 1.10:
				alpha = 1.0
			case ph < 1.25:
				alpha = float32(1.0 - (ph-1.10)/0.15)
				if prevAlpha >= 0.95 {
					g.coinWarpTicks = 22
					g.coinWarpX = g.coin.x
					g.coinWarpY = g.coin.y
				}
			case ph < 1.65:
				alpha = 0.0
			default:
				alpha = float32((ph - 1.65) / 0.15)
				if prevAlpha <= 0.05 {
					// Shift vertical anchor on reappear so the flourish pops in a fresh lane.
					cycle := int(t / warpPeriod)
					if cycle%2 == 0 {
						g.coinBaseY = 360
					} else {
						g.coinBaseY = 425
					}
					g.coinWarpTicks = 22
					g.coinWarpX = g.coinBaseX + dx
					g.coinWarpY = math.Max(305, math.Min(515, g.coinBaseY+dy))
				}
			}
		}

		g.coinAlpha = alpha
		g.coinBaseX += g.coin.vx * speedMul * stepSec
		g.coin.x = g.coinBaseX + dx
		y := g.coinBaseY + dy
		if y < 305 {
			y = 305
		} else if y > 515 {
			y = 515
		}
		g.coin.y = y

		if g.frames%3 == 0 {
			for i := len(g.coinTrail) - 1; i > 0; i-- {
				g.coinTrail[i] = g.coinTrail[i-1]
			}
			g.coinTrail[0] = [2]float64{g.coin.x, g.coin.y}
		}
	}

	px, py := g.pinkiePos()
	if !g.coinCaught && g.coin.vy == 0 && g.coinAlpha >= 0.35 && intersectsAABB(g.coin.x, g.coin.y, roosterBox, px, py, donkeyBox) {
		g.coinCaught = true
		g.coinAlpha = 1.0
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

	if g.coin.x < -300 && g.coinBaseX < -220 {
		g.factor = 0
		g.points = 0
		g.respawnCoin(0)
	} else if g.coin.y < -1000 {
		g.respawnCoin(g.points)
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
