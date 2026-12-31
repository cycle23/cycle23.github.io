package main

import (
	"fmt"
	"image/color"
	"math"
	"math/rand"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/inpututil"
)

func (g *game) requestEnterLevel(target int, mode string) {
	req := requiredPacksForLevel(target)
	if !allPacksReady(req) {
		g.pendingPackLevel = target
		g.pendingPackMode = mode
		prioritizePack(firstMissingPack(req))
		return
	}
	g.finishEnterLevel(target, mode)
}

func (g *game) finishEnterLevel(target int, mode string) {
	if target >= 8 {
		if mode == "skip" {
			g.commitRoundToRun()
		}
		g.enterComposerLevel(target)
		return
	}
	g.level = target
	g.classicFlip = false
	g.l7FloatBlend = 0
	g.goatScale = 1
	g.syncClassicMode()
	g.assets.setLevelTheme(g.level)
	g.sound.setMusicForLevel(g.level)
	g.resetRound(false)
	if g.level == 2 || g.level == 3 {
		g.phase = phaseIntro
		g.phaseTimer = miniTutDurTicks
	}
	g.levelBannerTicks = 150
	debugLog("LEVEL", "%s -> level %d (phase=%v)", mode, g.level, g.phase)
	if mode == "skip" {
		if g.sound != nil {
			g.sound.playEvents([]string{"level_announce"}, g.level)
		}
	} else {
		g.events = append(g.events, "level_announce")
	}
}

func (g *game) canTabPause() bool {
	if g.paused {
		return true
	}
	if g.exportModalOpen || g.exportBusy || g.pendingPackLevel > 0 {
		return false
	}
	switch g.phase {
	case phasePlaying, phaseIntro, phaseLevelClear, phaseHit, phaseLevelTally, phaseComposer:
		return true
	default:
		return false
	}
}

func (g *game) setPaused(on bool) {
	if g.paused == on {
		return
	}
	g.paused = on
	if on {
		g.pausedL8Player = false
		if g.l8Player != nil && g.l8Player.IsPlaying() {
			g.l8Player.Pause()
			g.pausedL8Player = true
		}
		if g.sound != nil {
			g.sound.pausePlayback()
		}
		return
	}
	if g.pausedL8Player && g.l8Player != nil {
		g.l8Player.Play()
	}
	g.pausedL8Player = false
	if g.sound != nil {
		g.sound.resumePlayback()
	}
	if g.l8 != nil {
		g.l8.touchGuiding = false
		g.l8.hasTouchGuideID = false
		g.l8.touchDriftY = 0
	}
}

func (g *game) Update() error {
	defer logPanicIfAny("Update")
	jumpPressed := isJumpJustPressed()
	g.jumpHeld = isJumpHeld()
	g.events = g.events[:0]

	// Check global exit modal / single-tap top-left [X] first so taps never leak to gameplay.
	if inpututil.IsKeyJustPressed(ebiten.KeyF4) || inpututil.IsKeyJustPressed(ebiten.KeyF10) {
		g.exitConfirm = !g.exitConfirm
		return nil
	}
	if g.exitConfirm {
		if inpututil.IsKeyJustPressed(ebiten.KeyY) || exitConfirmButtonHit() == "yes" {
			return exitGame()
		}
		if inpututil.IsKeyJustPressed(ebiten.KeyN) || inpututil.IsKeyJustPressed(ebiten.KeyEscape) || exitConfirmButtonHit() == "no" {
			g.exitConfirm = false
		}
		return nil
	}
	if g.controls().isMobile() && isTopLeftExitTapped() {
		g.exitConfirm = true
		return nil
	}
	if (g.controls().isMobile() && isTopLeftPauseTapped()) ||
		inpututil.IsKeyJustPressed(ebiten.KeyPause) ||
		inpututil.IsKeyJustPressed(ebiten.KeyF9) ||
		(g.canTabPause() && inpututil.IsKeyJustPressed(ebiten.KeyTab)) {
		g.setPaused(!g.paused)
		return nil
	}
	if g.paused {
		if isPauseResumeButtonHit() || inpututil.IsKeyJustPressed(ebiten.KeySpace) || inpututil.IsKeyJustPressed(ebiten.KeyEnter) || inpututil.IsKeyJustPressed(ebiten.KeyEscape) {
			g.setPaused(false)
		}
		return nil
	}

	// Numeric control keys: 0=mute, -=volume down, ==volume up, 1=skip to next level.
	if inpututil.IsKeyJustPressed(ebiten.Key0) {
		g.sound.toggleMute()
		g.syncL8PlayerVolume()
	}
	if inpututil.IsKeyJustPressed(ebiten.KeyMinus) {
		g.sound.adjustVolume(-0.10)
		g.syncL8PlayerVolume()
	}
	if inpututil.IsKeyJustPressed(ebiten.KeyEqual) {
		g.sound.adjustVolume(0.10)
		g.syncL8PlayerVolume()
	}
	if g.controls().isMobile() {
		switch mobileVolumeButtonHit() {
		case "down":
			g.sound.adjustVolume(-0.10)
			g.syncL8PlayerVolume()
			return nil
		case "mute":
			g.sound.toggleMute()
			g.syncL8PlayerVolume()
			return nil
		case "up":
			g.sound.adjustVolume(0.10)
			g.syncL8PlayerVolume()
			return nil
		}
	}
	if g.pendingPackLevel > 0 {
		req := requiredPacksForLevel(g.pendingPackLevel)
		if !allPacksReady(req) {
			prioritizePack(firstMissingPack(req))
			return nil
		}
		target := g.pendingPackLevel
		mode := g.pendingPackMode
		g.pendingPackLevel = 0
		g.pendingPackMode = ""
		g.finishEnterLevel(target, mode)
		return nil
	}
	if (inpututil.IsKeyJustPressed(ebiten.Key1) || (g.controls().isMobile() && isSkipLevelButtonHit())) && (g.phase == phasePlaying || g.phase == phaseIntro) {
		if g.isFinalLevel() {
			g.requestEnterLevel(8, "skip")
			return nil
		}
		g.requestEnterLevel(g.level+1, "skip")
		return nil
	}

	// During active play, delegate target/jump input to the active controlScheme (desktop vs. mobile).
	if g.phase == phasePlaying {
		g.controls().handlePlayingInput(g, &jumpPressed)
	}

	if g.phase != phaseTitle && g.titleMusicActive {
		g.stopTitleMusic()
	}
	if g.isFinalLevel() && g.classicFlip {
		if g.sound != nil && g.sound.quartet != nil {
			g.sound.quartet.tick()
		}
		g.pw.kind = powerWarp
		xr := 0.0
		for _, eg := range g.extraGoats {
			if eg.x > xr {
				xr = eg.x
			}
		}
		if xr < 2200 {
			g.spawnGoatMelodyPhrase()
		}
	}
	if g.shakeTicks > 0 {
		g.shakeTicks--
	}
	if g.roosterFlashTicks > 0 {
		g.roosterFlashTicks--
	}
	if g.levelBannerTicks > 0 {
		g.levelBannerTicks--
	}
	if g.celebrateTicks > 0 {
		g.celebrateTicks--
	}

	if g.phase == phaseComposer {
		g.updateLevel8()
		return nil
	}

	if g.phase == phaseFinale || g.phase == phaseGoatPile || g.phase == phaseAchievements || g.phase == phaseTrophy || g.phase == phaseDonkeyOutro {
		if inpututil.IsKeyJustPressed(ebiten.KeyEscape) {
			g.sound.stopAllVO()
			g.sound.stopMusic()
			g.stopL8Audio()
			if g.phase == phaseDonkeyOutro {
				g.phase = phaseTitle
			} else {
				g.enterDonkeyOutro()
			}
			return nil
		}
		advance := isAnyTapOrStartPressed(jumpPressed)
		switch g.phase {
		case phaseFinale:
			g.updateFinale(advance)
		case phaseGoatPile:
			g.updateGoatPile(advance)
		case phaseAchievements:
			g.updateAchievements(advance)
		case phaseTrophy:
			g.updateTrophyRoom(advance)
		case phaseDonkeyOutro:
			g.updateDonkeyOutro(advance)
		}
		if g.isFinalLevel() && g.phase == phasePlaying {
			for _, ev := range g.events {
				if ev != "hoof" {
					g.l7Events = append(g.l7Events, l7Event{tick: g.frames, ev: ev})
				}
			}
		}
		g.sound.playEvents(g.events, g.level)
		g.sound.tick()
		return nil
	}

	if g.phase == phaseTitle || g.phase == phaseGameOver {
		g.groundOffset += ambientSpeed * stepSec
		if isAnyTapOrStartPressed(jumpPressed) {
			g.stopTitleMusic()
			g.resetRound(true)
			g.syncClassicMode()
			g.assets.setLevelTheme(g.level)
			g.sound.setMusicForLevel(g.level)
			g.phase = phaseIntro
			g.phaseTimer = l1IntroDurTicks
			g.events = append(g.events, "level_announce")
			if g.isFinalLevel() && g.phase == phasePlaying {
				for _, ev := range g.events {
					if ev != "hoof" {
						g.l7Events = append(g.l7Events, l7Event{tick: g.frames, ev: ev})
					}
				}
			}
			g.sound.playEvents(g.events, g.level)
			g.sound.playMusic()
			return nil
		}
		if g.phase == phaseTitle {
			g.updateTitleMusic()
		}
		return nil
	}

	if g.phase == phaseIntro {
		g.frames++
		g.groundOffset += ambientSpeed * stepSec
		g.phaseTimer--
		if g.level == 1 {
			elapsed := l1IntroDurTicks - g.phaseTimer - 1
			switch elapsed {
			case 320, 360:
				g.events = append(g.events, "l8_beep_low")
			case 400:
				g.events = append(g.events, "l8_beep_hi")
			}
			if len(g.events) > 0 && g.sound != nil {
				g.sound.playEvents(g.events, g.level)
			}
			if g.phaseTimer <= 0 || (elapsed >= 18 && isAnyTapOrStartPressed(jumpPressed)) {
				g.phase = phasePlaying
			}
			g.sound.tick()
			return nil
		}
		if g.level == 2 || g.level == 3 {
			elapsed := miniTutDurTicks - g.phaseTimer - 1
			if g.phaseTimer <= 0 || (elapsed >= 18 && isAnyTapOrStartPressed(jumpPressed)) {
				g.phase = phasePlaying
			}
			g.sound.tick()
			return nil
		}
		if g.phaseTimer <= 0 || isAnyTapOrStartPressed(jumpPressed) {
			g.phase = phasePlaying
		}
		g.sound.tick()
		return nil
	}

	if jumpPressed && g.phase == phasePlaying {
		if g.pinkie.y < 0 && g.isL6ApexWindow() {
			prevVY := g.pinkie.vy
			g.pinkie.vy = -520
			g.jumpsUsed = 3
			g.jumpBuffer = 0
			g.theme.noJumpCut = true
			g.theme.apexBoostActive = true
			g.theme.apexSurgeTicks = 46
			px, py := g.pinkiePos()
			g.theme.apexBurstX = px
			g.theme.apexBurstY = py
			g.theme.apexBurstTicks = 26
			g.scaleX = 1.24
			g.scaleY = 0.84
			g.theme.skiPitch = -0.24
			g.events = append(g.events, "double_jump", "l6_apex_whoosh")
			for k := 0; k < 18; k++ {
				g.theme.snowTrail = append(g.theme.snowTrail, snowParticle{
					x: px - 12, y: py - 24 + rand.Float64()*58,
					vx: -340 - rand.Float64()*280, vy: (rand.Float64() - 0.5) * 95,
					life: 24, maxLife: 24, size: float32(2.8 + rand.Float64()*2.6),
				})
			}
			g.addThemePopup("APEX SUPER JUMP! >>", px, py-82, color.RGBA{176, 244, 255, 255})
			debugLog("THEME", "L6 apex super jump surge at y=%.0f vy=%.0f", g.pinkie.y, prevVY)
		} else if g.pinkie.y < 0 && g.jumpsUsed == 2 && g.isFinalLevel() && g.l7FloatBlend > 0.35 {
			// Level 7 classic float mode grants a gentle 3rd midair float-hop.
			g.pinkie.vy = jumpVY * (0.58 + 0.14*g.l7FloatBlend)
			g.jumpsUsed = 3
			g.jumpBuffer = 0
			g.scaleX = 0.86
			g.scaleY = 1.18
			g.events = append(g.events, "double_jump")
		} else if g.pinkie.y < 0 && g.jumpsUsed == 1 {
			// Midair double jump: extra bounce for high-flying roosters.
			g.pinkie.vy = jumpVY * 0.88
			g.jumpsUsed = 2
			g.jumpBuffer = 0
			g.scaleX = 0.84
			g.scaleY = 1.20
			g.events = append(g.events, "double_jump")
		} else {
			g.jumpBuffer = jumpBufferSec
		}
	}

	switch g.phase {
	case phaseLevelClear:
		g.updateLevelClear()
	case phaseLevelTally:
		g.updateLevelTally(isAnyTapOrStartPressed(jumpPressed))
	case phaseHit:
		g.updateHit()
	case phasePlaying:
		g.updatePlaying()
	}

	if g.isFinalLevel() && g.phase == phasePlaying {
		for _, ev := range g.events {
			if ev != "hoof" {
				g.l7Events = append(g.l7Events, l7Event{tick: g.frames, ev: ev})
			}
		}
	}
	g.sound.playEvents(g.events, g.level)
	g.sound.tick()
	if g.phase == phaseGameOver {
		g.sound.stopMusic()
	}
	return nil
}

func (g *game) applyRoundStickerScore() int {
	bonus := collectionPoints(g.roundSigns) + collectionPoints(g.roundPeople) + collectionPoints(g.roundObjects) + g.roundGoldenCount*5
	if !g.roundBonusApplied {
		g.roundBonusApplied = true
		g.addScore(bonus)
	}
	return bonus
}

func (g *game) updateLevelClear() {
	g.frames++
	g.groundOffset += ambientSpeed * stepSec
	g.phaseTimer--
	if g.phaseTimer <= 0 {
		g.applyRoundStickerScore()
		g.commitRoundToRun()
		g.phase = phaseLevelTally
		g.tallyTicks = 0
		g.tallyRow = 0
		g.tallyRowTicks = 0
		g.tallyStep = 0
	}
}

func (g *game) applyGoatBonus() {
	if g.goatBonusApplied || g.roundGoatPts <= 0 {
		return
	}
	g.goatBonusApplied = true
	g.addScore(g.roundGoatPts)
	g.events = append(g.events, "casino_bell")
}

func (g *game) tallyRowCount(row int) int {
	switch row {
	case 0:
		return g.roundSigns
	case 1:
		return g.roundPeople
	case 2:
		return g.roundObjects
	case 3:
		return g.roundGoldenCount
	case 4:
		return g.roundRoosterCount
	default:
		return 0
	}
}

func (g *game) updateLevelTally(advancePressed bool) {
	g.frames++
	g.tallyTicks++
	g.tallyRowTicks++
	g.groundOffset += ambientSpeed * stepSec

	if advancePressed && g.tallyTicks >= 12 {
		if g.tallyRow < 5 {
			// First press skips straight to the finished tally summary.
			g.tallyRow = 5
			g.tallyRowTicks = 0
			g.tallyStep = 0
			g.events = append(g.events, "tally_done")
			return
		}
		if g.roundGoatPts > 0 && !g.goatBonusApplied {
			g.applyGoatBonus()
		}
		if g.isFinalLevel() {
			g.requestEnterLevel(8, "next")
			return
		}
		g.requestEnterLevel(g.level+1, "next")
		return
	}

	if g.tallyRow >= 5 {
		if g.roundGoatPts > 0 && !g.goatBonusApplied && g.tallyRowTicks >= 28 {
			g.applyGoatBonus()
		}
		return
	}

	rowCount := g.tallyRowCount(g.tallyRow)
	const stepInterval = 9
	const rowHold = 16
	if g.tallyStep < rowCount && g.tallyRowTicks >= (g.tallyStep+1)*stepInterval {
		g.tallyStep++
		if g.tallyRow == 3 {
			g.events = append(g.events, "ping_gold")
		} else {
			// Each popped sticker climbs one step up the pentatonic scale.
			g.events = append(g.events, fmt.Sprintf("tally_pop_%d", (g.tallyStep-1)%10))
		}
	}
	if g.tallyStep >= rowCount && g.tallyRowTicks >= rowCount*stepInterval+rowHold {
		g.tallyRow++
		g.tallyRowTicks = 0
		g.tallyStep = 0
		if g.tallyRow >= 5 {
			g.events = append(g.events, "tally_done")
		} else {
			g.events = append(g.events, "tally_row")
		}
	}
}

func (g *game) syncClassicMode() {
	if g.assets != nil {
		if g.classicFlip {
			g.assets.packIdx = 1 // Original 2015 3-layer look
		} else {
			g.assets.packIdx = 2 // Smooth 10-layer look
		}
		g.assets.applyPack()
	}
	if g.sound != nil {
		g.sound.setClassicMode(g.classicFlip)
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
		g.syncHighScore()
		g.enterFinale(false)
		return
	}

	g.respawnAfterHit()
}

func (g *game) updatePlaying() {
	if g.theme.meditateTicks > 0 {
		g.updateMeditationFrame()
		return
	}
	g.frames++
	prevStride := int(g.groundOffset / dashStridePx)
	g.groundOffset += (groundBaseSpeed*g.levelSpeedScale() + effectiveSpeedFactor(g.factor)*groundFactorSpeed) * g.l6ForwardSurgeMult() * stepSec
	if g.pinkie.y == 0 && int(g.groundOffset/dashStridePx) != prevStride {
		g.events = append(g.events, "hoof")
	}

	if g.advanceClock() {
		return
	}
	g.updateStickers()
	g.updatePinkie()
	g.updateLevelThemes(g.jumpBuffer > 0 || isJumpJustPressed())
	if g.theme.meditateTicks > 0 {
		return
	}
	g.updateHater()
	g.updateCoin()
	g.updateExtras()
	g.updateLifeToken()
	g.updatePowers()
	if g.swirlIntensity > 0 {
		g.swirlIntensity = math.Max(0, g.swirlIntensity-0.0025)
	}
	if g.isFinalLevel() {
		if g.classicFlip {
			g.l7FloatBlend = math.Min(1.0, g.l7FloatBlend+0.035) // ~0.45s into floaty classic air
		} else if g.l7FloatBlend > 0 {
			g.l7FloatBlend = math.Max(0.0, g.l7FloatBlend-0.0028) // ~6s smooth bleed-back to normal gravity
		}
	} else {
		g.l7FloatBlend = 0
	}
	if g.classicMinTicks > 0 {
		g.classicMinTicks--
	}
	if g.l7HintTicks > 0 {
		g.l7HintTicks--
	}
	if g.donkBannerTicks > 0 {
		g.donkBannerTicks--
	}
	if g.classicFlip {
		g.l7HintTicks = 0
	}
	if g.frames%60 == 30 || (g.isFinalLevel() && g.classicFlip && g.frames%20 == 10) {
		g.rollExtraSpawns()
	}
	g.checkHaterCollision()
	g.checkExtraGoatCollision()
}

func (g *game) advanceClock() bool {
	if g.frames%60 != 0 {
		return false
	}
	g.seconds++
	dur := g.levelDuration()
	if rem := dur - g.seconds; rem >= 1 && rem <= 5 {
		g.events = append(g.events, fmt.Sprintf("countdown_%d", rem))
	}
	if g.seconds < dur {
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

	grav := gravity
	if g.theme.apexBoostActive && g.pinkie.vy > 0 {
		grav = gravity * 0.56
	}
	if g.isFinalLevel() && g.l7FloatBlend > 0.01 {
		grav *= (1.0 - 0.50*g.l7FloatBlend)
	}
	g.pinkie.y += g.pinkie.vy * stepSec
	g.pinkie.vy += grav * stepSec
	if g.isFinalLevel() && g.l7FloatBlend > 0.01 && g.pinkie.y < 0 {
		if g.jumpHeld {
			g.pinkie.vy -= grav * 0.38 * g.l7FloatBlend * stepSec
		}
		maxFall := 230.0 + 420.0*(1.0-g.l7FloatBlend)
		if g.pinkie.vy > maxFall {
			g.pinkie.vy = maxFall
		}
	}
	if g.pinkie.y < -455 {
		g.pinkie.y = -455
		if g.pinkie.vy < 0 {
			g.pinkie.vy = 0
		}
	}

	if g.pinkie.vy >= 0 {
		g.theme.noJumpCut = false
	}
	// Variable jump height: releasing jump early while ascending softens the arc
	// (bypassed on ramp launches, springboards, and L6 apex super double-jumps).
	if !g.jumpHeld && g.pinkie.vy < 0 && !g.theme.noJumpCut {
		g.pinkie.vy *= 1 - (1-jumpCutFactor)*6*stepSec
	}

	if g.theme.cliffFalling {
		return
	}
	if g.pinkie.y >= 0 && g.pinkie.vy > 0 {
		g.pinkie.y = 0
		g.pinkie.vy = 0
		g.jumpsUsed = 0
		g.theme.noJumpCut = false
		g.theme.apexBoostActive = false
		g.theme.apexSurgeTicks = 0
		if wasAirborne {
			g.scaleX = 1.18
			g.scaleY = 0.84
		}
	}

	if g.jumpBuffer > 0 && g.pinkie.y == 0 {
		g.pinkie.vy = jumpVY
		g.jumpsUsed = 1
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
	baseVX := (haterBaseVX*g.levelSpeedScale() + effectiveSpeedFactor(g.factor)*haterFactorVX) * g.themeGoatSpeedMult()
	lv := ((g.level - 1) % 7) + 1

	// In Level 7 classic goat orchestra, the Giant 2.25x Bottom Goat marches steadily on the ground.
	if g.isFinalLevel() && g.classicFlip {
		g.goatMode = goatNormal
		g.goatTimer = 0
		g.goatTriggered = false
		g.hater.vx = baseVX * 0.82
		g.hater.y = 637
		g.hater.vy = 0
		g.hater.x += g.hater.vx * stepSec
		if g.hater.x < -300 {
			g.hater = newHater(g.factor)
			g.hater.x = 1480 + rand.Float64()*480
		}
		return
	}

	// Trigger a level-appropriate challenge once per pass while the goat is comfortably in view [680..980],
	// unless extra goats are close enough that a brake/charge/hop could make the gap unjumpable.
	if !g.goatTriggered && g.goatMode == goatNormal && g.hater.x <= 960 && g.hater.x >= 680 && g.goatsNear(g.hater.x, g.safeGoatGap()*1.2, -1) == 0 {
		g.goatTriggered = true
		g.goatPassCount++
		switch {
		case lv == 1:
			if g.goatPassCount%3 == 0 {
				g.goatMode = goatBrake
				g.goatTimer = 38
			}
		case lv == 2:
			if g.goatPassCount%2 == 0 {
				g.goatMode = goatWindup
				g.goatTimer = 26
				g.events = append(g.events, "goat_windup")
			} else {
				g.goatMode = goatBrake
				g.goatTimer = 40
			}
		case lv == 3:
			if g.goatPassCount%3 == 1 {
				g.goatMode = goatBrake
				g.goatTimer = 36
			} else {
				g.goatMode = goatWindup
				g.goatTimer = 24
				g.events = append(g.events, "goat_windup")
			}
		case lv == 4 || lv == 5:
			switch g.goatPassCount % 3 {
			case 0:
				g.goatMode = goatHop
				g.hater.vy = -440
				g.events = append(g.events, "goat_hop")
			case 1:
				g.goatMode = goatWindup
				g.goatTimer = 22
				g.events = append(g.events, "goat_windup")
			default:
				g.goatMode = goatBrake
				g.goatTimer = 34
			}
		default: // L6 & L7: aggressive charge + hop mix
			if g.goatPassCount%2 == 0 {
				g.goatMode = goatWindup
				g.goatTimer = 20
				g.events = append(g.events, "goat_windup")
			} else {
				g.goatMode = goatHop
				g.hater.vy = -460
				g.events = append(g.events, "goat_hop")
			}
		}
	}

	switch g.goatMode {
	case goatBrake:
		g.goatTimer--
		// Smoothly brake to a near-stop, hold briefly, then accelerate back.
		if g.goatTimer > 16 {
			g.hater.vx = baseVX * 0.12
		} else {
			g.hater.vx = baseVX * 0.55
		}
		if g.goatTimer <= 0 {
			g.goatMode = goatNormal
		}
	case goatWindup:
		g.goatTimer--
		g.hater.vx = baseVX * 0.10 // plants hooves before launching
		if g.goatTimer <= 0 {
			g.goatMode = goatCharge
			g.goatTimer = 42
			g.events = append(g.events, "goat_charge")
			// On L6-L7, sometimes add a surprise hop during charge!
			if lv >= 6 && g.goatPassCount%4 == 0 {
				g.hater.vy = -420
				g.events = append(g.events, "goat_hop")
			}
		}
	case goatCharge:
		g.goatTimer--
		g.hater.vx = baseVX * 1.95
		if g.goatTimer <= 0 {
			g.goatMode = goatNormal
		}
	case goatHop:
		g.hater.vx = baseVX * 1.15
	default:
		g.hater.vx = baseVX
	}

	// Vertical hop physics for goatHop or charging hop.
	if g.hater.y < 637 || g.hater.vy < 0 {
		g.hater.y += g.hater.vy * stepSec
		g.hater.vy += 1100.0 * stepSec
		if g.hater.y >= 637 {
			g.hater.y = 637
			g.hater.vy = 0
			if g.goatMode == goatHop {
				g.goatMode = goatNormal
			}
		}
	}

	g.hater.x += g.hater.vx * stepSec
	if g.hater.x < -300 {
		g.factor++
		g.hater = newHater(g.factor)
		// Random pause before the next goat (it starts further offscreen), kept fair vs. extra goats.
		g.hater.x = g.fairGoatX(1600+g.goatSpeed()*g.respawnDelaySec(), -1)
		g.goatMode = goatNormal
		g.goatTimer = 0
		g.goatTriggered = false
	}
}

func (g *game) respawnCoin(points int) {
	g.coin = newCoin(points)
	delay := g.respawnDelaySec()
	if g.isFinalLevel() && !g.classicFlip {
		delay *= 0.67 // ~50% more frequent trigger rooster to enter classic mode
	}
	// Random pause before the next rooster appears (starts further offscreen).
	g.coin.x += math.Abs(g.coin.vx) * g.levelSpeedScale() * delay
	g.coinBaseX = g.coin.x
	g.coinBaseY = 360
	g.coinAge = 0
	g.coinAlpha = 1
	g.coinCaught = false
	g.coinWarpTicks = 0
	g.coinTrail = [4][2]float64{}
	g.coinEntered = false
	g.rollCoinVariant()
}

// rollCoinVariant randomizes per-pass flight parameters so each rooster pass flies a different path.
func (g *game) rollCoinVariant() {
	g.coinVariant = [6]float64{
		rand.Float64() * 2 * math.Pi, // [0] phase offset
		0.80 + rand.Float64()*0.45,   // [1] frequency multiplier
		0.75 + rand.Float64()*0.55,   // [2] amplitude multiplier
		rand.Float64() * 1.8,         // [3] warp phase offset (s)
		float64(rand.Intn(4)),        // [4] L7 shape: loop / figure-8 / zigzag / spiral
		250 + rand.Float64()*200,     // [5] starting vertical lane
	}
	if g.isFinalLevel() {
		g.coinBaseY = g.coinVariant[5]
	}
}

// inCatchZone reports whether x is near the donkey, where the rooster must stay visible and catchable.
func inCatchZone(x float64) bool {
	return x > pinkieBaseX-140 && x < pinkieBaseX+360
}

// recordRoosterRun tags a catch with its run so the tally can bundle consecutive catches.
// Call before incrementing the streak.
func (g *game) recordRoosterRun() {
	run := 0
	if n := len(g.roundRoosterRunOf); n > 0 {
		run = g.roundRoosterRunOf[n-1]
		if g.streak == 0 {
			run++
		}
	}
	g.roundRoosterRunOf = append(g.roundRoosterRunOf, run)
}

// roosterValue is the prize for the next rooster: 5 for the first, +5 per consecutive catch.
// Doubled during Level 4's Golden Ragtime Spotlight!
func (g *game) roosterValue() int {
	v := (g.streak + 1) * roosterScoreMult
	if g.isRagtimeSpotlight() {
		v *= 2
	}
	return v
}

func (g *game) updateCoin() {
	if g.coinWarpTicks > 0 {
		g.coinWarpTicks--
	}
	// Count each rooster pass once, the first time it flies onto the screen.
	if !g.coinEntered && g.coin.x < worldW-30 {
		g.coinEntered = true
		g.roundRoosterSeen++
	}

	if g.coin.x < -300 {
		g.factor = 0
		g.points = 0
		g.streak = 0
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
			dy = 58.0 * math.Sin(2.2*t)
		case 2: // Synth: deeper swoop & surge
			speedMul = 1.0 + 0.30*math.Sin(2.6*t)
			dy = 92.0 * math.Sin(2.9*t)
		case 3: // GoldRush: canyon dive & hop
			speedMul = 1.0 + 0.38*math.Sin(3.1*t)
			dy = 86.0*math.Sin(3.3*t) + 28.0*math.Sin(6.6*t)
		case 4: // Ragtime: jazz loop-de-loop
			speedMul = 1.0 + 0.25*math.Sin(2.5*t)
			dx = 98.0 * math.Cos(3.8*t)
			dy = 100.0 * math.Sin(3.8*t)
		case 5: // FiddleHyb: fast figure-8 reel
			speedMul = 1.0 + 0.35*math.Sin(3.6*t)
			dx = 86.0 * math.Cos(3.4*t)
			dy = 115.0 * math.Sin(6.8*t)
		case 6: // Polka: energetic double-loop Alpine bounce
			speedMul = 1.0 + 0.42*math.Sin(4.2*t)
			dx = 88.0 * math.Cos(4.6*t)
			dy = 106.0*math.Sin(4.6*t) + 28.0*math.Sin(9.2*t)
		default: // L7 Original: randomized psychedelic path + periodic vanish/reappear flourish
			v := g.coinVariant
			ph0, fm, am := v[0], v[1], v[2]
			w := 4.0 * fm
			speedMul = 1.0 + 0.32*math.Sin(3.4*fm*t+ph0)
			switch int(v[4]) {
			case 0: // loop-de-loop
				dx = 68.0 * am * math.Cos(w*t+ph0)
				dy = 108.0 * am * math.Sin(w*t+ph0)
			case 1: // figure-8
				dx = 80.0 * am * math.Cos(w*0.85*t+ph0)
				dy = 112.0 * am * math.Sin(w*1.7*t+ph0)
			case 2: // sharp zigzag swoops
				dy = 118.0 * am * (2.0 / math.Pi) * math.Asin(math.Sin(w*0.9*t+ph0))
				dx = 30.0 * am * math.Sin(w*1.8*t+ph0)
			default: // breathing spiral
				r := 0.55 + 0.45*math.Sin(1.3*t+ph0)
				dx = 84.0 * am * r * math.Cos(w*1.1*t+ph0)
				dy = 118.0 * am * r * math.Sin(w*1.1*t+ph0)
			}
			const warpPeriod = 1.80
			ph := math.Mod(t+v[3], warpPeriod)
			if inCatchZone(g.coinBaseX + dx) {
				// Never vanish in the catch zone: hold full visibility (ramping back in if mid-warp).
				if prevAlpha <= 0.05 {
					g.coinWarpTicks = 22
					g.coinWarpX = g.coinBaseX + dx
					g.coinWarpY = math.Max(195, math.Min(520, g.coinBaseY+dy))
				}
				ph = -1
				alpha = float32(math.Min(1.0, float64(prevAlpha)+0.25))
			}
			switch {
			case ph < 0:
				// catch-zone override above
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
					// Reappear in a random fresh lane so the flourish is not predictable.
					g.coinBaseY = 260 + rand.Float64()*180
					g.coinWarpTicks = 22
					g.coinWarpX = g.coinBaseX + dx
					g.coinWarpY = math.Max(195, math.Min(520, g.coinBaseY+dy))
				}
			}
		}

		g.coinAlpha = alpha
		g.coinBaseX += g.coin.vx * g.levelSpeedScale() * speedMul * stepSec
		g.coin.x = g.coinBaseX + dx
		y := g.coinBaseY + dy
		if y < 195 {
			y = 195
		} else if y > 520 {
			y = 520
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
		g.triggerCelebrate(38)
		streak := g.factor + 1
		g.points += streak
		g.factor = g.points
		// Prize depends only on consecutive catches (not on how many goats have passed).
		earned := g.roosterValue()
		g.recordRoosterRun()
		g.streak++
		g.addScore(earned)
		g.roundRoosterPts += earned
		g.roundRoosterCount++
		g.enableNextGoldenSticker()
		g.events = append(g.events, "coin")
		if g.isFinalLevel() {
			g.triggerCelebrate(54)
			if !g.classicFlip {
				g.classicFlip = true
				g.classicMinTicks = 180 + rand.Intn(301) // 3s-8s minimum in classic mode
				if g.pw.ticks < 180 {
					g.pw.ticks = 180 // at least 3s of already-activated swirl power
				}
				// Spawn orbs immediately on flip so one is ready right away.
				g.spawnPowerOrb()
				// Fairness guard: ensure the Giant 2.25x Bottom Goat starts safely ahead offscreen.
				if g.hater.x < 1150 {
					g.hater.x = 1380
				}
				g.hater.y = 637
				g.hater.vy = 0
				g.goatMode = goatNormal
				g.goatTimer = 0
				g.goatTriggered = false
				g.events = append(g.events, "rooster_tinkle_in")
				g.syncClassicMode()
			} else if g.classicMinTicks <= 0 {
				// Returning from classic 2015 mode to modern psychedelic L7 grows the goat and fades swirls!
				g.classicFlip = false
				g.goatScale = math.Min(1.85, g.goatScale+0.16)
				g.swirlIntensity = 0
				g.events = append(g.events, "swirl_fadeout")
				g.events = append(g.events, "rooster_tinkle_out")
				g.syncClassicMode()
			}
		}
	}

	if g.coin.x < -300 && g.coinBaseX < -220 {
		g.factor = 0
		g.points = 0
		g.streak = 0
		g.respawnCoin(0)
	} else if g.coin.y < -1000 {
		g.respawnCoin(g.points)
	}
}

func (g *game) donkOutOfClassic() {
	g.classicFlip = false
	g.classicMinTicks = 0
	g.swirlIntensity = 0
	g.pw.ticks = 0
	g.pw.gotFlash = 0
	g.pw.orb.active = false
	g.pw.extraOrbs = nil
	g.extraGoats = g.extraGoats[:0]
	g.goatScale = math.Min(1.85, g.goatScale+0.16)
	g.hater = newHater(g.factor)
	g.hater.x = g.fairGoatX(1600+g.goatSpeed()*g.respawnDelaySec(), -1)
	g.goatMode = goatNormal
	g.goatTimer = 0
	g.goatTriggered = false
	g.pinkie.vy = -420
	g.shakeTicks = 18
	g.donkBannerTicks = 110
	g.events = append(g.events, "classic_bong", "swirl_fadeout", "rooster_tinkle_out")
	debugLog("L7", "donkOutOfClassic scale=%.2f haterX=%.0f", g.goatScale, g.hater.x)
	g.syncClassicMode()
}

func (g *game) checkHaterCollision() {
	px, py := g.pinkiePos()
	sc := g.goatScale
	if sc <= 0 {
		sc = 1
	}
	if g.isFinalLevel() && g.classicFlip {
		sc = math.Max(sc, 2.25)
		hb := hitbox{w: goatBox.w * sc * 0.82, h: goatBox.h * sc * 0.82}
		hy := g.hater.y - 36*(sc-1)
		if intersectsAABB(g.hater.x, hy, hb, px, py, donkeyBox) {
			g.donkOutOfClassic()
		}
		return
	}
	hb := hitbox{w: goatBox.w * sc, h: goatBox.h * sc}
	// Goat scales upward from its hooves at y+36, so its center rises slightly when larger.
	hy := g.hater.y - 36*(sc-1)
	if !intersectsAABB(g.hater.x, hy, hb, px, py, donkeyBox) {
		return
	}
	if g.curLv() == 6 && g.theme.bigAirActive {
		g.defeatGoatWithKind(-1, powerFreeze)
		return
	}
	if g.powerActive() {
		g.defeatGoat(-1)
		return
	}
	g.takeHit()
}

func (g *game) takeHit() {
	g.lives--
	g.pinkie.vy = hitVY
	g.phase = phaseHit
	g.phaseTimer = transitionTick
	g.shakeTicks = 16
	g.events = append(g.events, "hit")
	debugLog("HIT", "lv=%d lives=%d factor=%d score=%d", g.level, g.lives, g.factor, g.score)
}
