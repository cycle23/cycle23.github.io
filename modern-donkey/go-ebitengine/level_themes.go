package main

import (
	"image/color"
	"math"
	"math/rand"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/text/v2"
	"github.com/hajimehoshi/ebiten/v2/vector"
)

type l4Springboard struct {
	x          float64
	triggered  bool
	bounceAnim int
}

type l5ZenBell struct {
	active bool
	x, y   float64
	baseY  float64
	age    float64
}

type l5Updraft struct {
	x, w float64
	age  float64
}

type l6Cliff struct {
	x            float64
	rampW        float64
	rampH        float64
	gapW         float64
	hasRamp      bool
	rodeRamp     bool
	launched     bool
	bonusAwarded bool
}

type themePopup struct {
	text          string
	x, y, vy      float64
	life, maxLife int
	clr           color.RGBA
}

type snowParticle struct {
	x, y, vx, vy  float64
	life, maxLife int
	size          float32
}

type levelThemeState struct {
	// Level 4: Roaring Ragtime
	springboards   []l4Springboard
	springSpawned  [4]bool
	spotlightTicks int

	// Level 5: Mountain Fiddle
	bell          l5ZenBell
	bellSpawned   [2]bool
	meditateTicks int
	meditateTotal int
	zenFocusTicks int
	updrafts      []l5Updraft
	upSpawned     [3]bool

	// Level 6: Alpine Polka
	cliffs          []l6Cliff
	cliffSpawned    [4]bool
	cliffFalling    bool
	skiPitch        float64
	bigAirActive    bool
	noJumpCut       bool
	apexBoostActive bool
	apexSurgeTicks  int
	apexLungeX      float64
	apexBurstX      float64
	apexBurstY      float64
	apexBurstTicks  int
	snowTrail       []snowParticle

	popups []themePopup
}

func (g *game) resetLevelThemes() {
	g.theme = levelThemeState{}
	if g.sound != nil {
		g.sound.setMeditationDuck(false)
	}
}

func (g *game) clearThemeHazardsNearSpawn() {
	g.theme.cliffFalling = false
	g.theme.skiPitch = 0
	g.theme.bigAirActive = false
	g.theme.noJumpCut = false
	g.theme.apexBoostActive = false
	g.theme.apexSurgeTicks = 0
	g.theme.apexLungeX = 0
	g.theme.apexBurstTicks = 0
	kept := g.theme.cliffs[:0]
	for _, cl := range g.theme.cliffs {
		if cl.x+cl.rampW+cl.gapW < pinkieBaseX-120 || cl.x > pinkieBaseX+340 {
			kept = append(kept, cl)
		}
	}
	g.theme.cliffs = kept
}

func (g *game) isL6ApexWindow() bool {
	return g.curLv() == 6 &&
		g.phase == phasePlaying &&
		!g.theme.apexBoostActive &&
		(g.jumpsUsed == 1 || g.jumpsUsed == 2) &&
		!g.theme.cliffFalling &&
		g.pinkie.y <= -135 &&
		math.Abs(g.pinkie.vy) <= 235
}

func (g *game) l6ForwardSurgeMult() float64 {
	if g.curLv() != 6 || g.theme.cliffFalling {
		return 1.0
	}
	if g.theme.apexSurgeTicks > 0 {
		frac := float64(g.theme.apexSurgeTicks) / 46.0
		return 1.0 + 0.58*frac*frac + 0.16*frac
	}
	if g.theme.apexBoostActive {
		return 1.16
	}
	return 1.0
}

func (g *game) launchL6SkiRamp(cl *l6Cliff, px, py, gStart float64) {
	cl.launched = true
	g.pinkie.vy = -726
	g.jumpsUsed = 1
	g.scaleX = 0.84
	g.scaleY = 1.22
	g.theme.noJumpCut = true
	g.theme.bigAirActive = true
	g.theme.apexBoostActive = false
	g.theme.apexSurgeTicks = 0
	// Ski-jump launch powers Donkey up immediately with Yodel Freeze!
	g.pw.kind = powerFreeze
	g.pw.ticks = g.powerDuration()
	g.pw.gotFlash = 40
	g.triggerCelebrate(40)
	g.events = append(g.events, "l6_ski_launch", "power_up_yodel")
	for k := 0; k < 10; k++ {
		g.theme.snowTrail = append(g.theme.snowTrail, snowParticle{
			x: px - 18, y: py + 36,
			vx: -140 - rand.Float64()*140, vy: -30 - rand.Float64()*110,
			life: 28, maxLife: 28, size: float32(2.8 + rand.Float64()*2.4),
		})
	}
	g.extraRoosters = append(g.extraRoosters, extraRooster{
		e:     entity{x: gStart + cl.gapW*0.58, y: 225, vx: roosterBaseVX * 0.4},
		baseY: 225, amp: 14, freq: 2.0, phase: 0,
	})
	g.addThemePopup("SKI JUMP! YODEL POWER!", px, py-118, color.RGBA{186, 238, 255, 255})
	debugLog("THEME", "L6 ski jump launch -> yodel power (vy=%.0f gap=%.0f)", g.pinkie.vy, cl.gapW)
}

func (g *game) addThemePopup(txt string, x, y float64, clr color.RGBA) {
	g.theme.popups = append(g.theme.popups, themePopup{
		text: txt, x: x, y: y, vy: -46, life: 68, maxLife: 68, clr: clr,
	})
}

func (g *game) isRagtimeSpotlight() bool {
	return g.curLv() == 4 && g.theme.spotlightTicks > 0
}

func (g *game) isZenMeditation() bool {
	return g.phase == phasePlaying && g.theme.meditateTicks > 0
}

func (g *game) themeGoatSpeedMult() float64 {
	if g.curLv() == 5 && g.theme.zenFocusTicks > 0 {
		return 0.72
	}
	return 1.0
}

func (g *game) updateThemePopupsAndSnow() {
	kept := g.theme.popups[:0]
	for i := range g.theme.popups {
		p := &g.theme.popups[i]
		p.y += p.vy * stepSec
		p.vy *= 0.96
		p.life--
		if p.life > 0 {
			kept = append(kept, *p)
		}
	}
	g.theme.popups = kept

	keptS := g.theme.snowTrail[:0]
	for i := range g.theme.snowTrail {
		sp := &g.theme.snowTrail[i]
		sp.x += sp.vx * stepSec
		sp.y += sp.vy * stepSec
		sp.vy += 120 * stepSec
		sp.life--
		if sp.life > 0 {
			keptS = append(keptS, *sp)
		}
	}
	g.theme.snowTrail = keptS
}

// updateMeditationFrame freezes world time while Donkey levitates in serene meditation.
func (g *game) updateMeditationFrame() {
	g.frames++
	g.theme.meditateTicks--
	g.updateThemePopupsAndSnow()
	if g.theme.meditateTicks <= 0 {
		g.theme.meditateTicks = 0
		if g.sound != nil {
			g.sound.setMeditationDuck(false)
		}
		g.theme.zenFocusTicks = 300
		px, _ := g.pinkiePos()
		if g.hater.x < px+300 {
			g.hater.x = px + 380
		}
		g.addThemePopup("ZEN FOCUS! SLOW GOATS", px+40, 480, color.RGBA{132, 238, 206, 255})
		debugLog("THEME", "L5 meditation ended -> Zen Focus 5s (goatX=%.0f)", g.hater.x)
	}
}

func (g *game) updateLevelThemes(jumpPressed bool) {
	g.updateThemePopupsAndSnow()
	if g.theme.spotlightTicks > 0 {
		g.theme.spotlightTicks--
	}
	if g.theme.zenFocusTicks > 0 {
		g.theme.zenFocusTicks--
	}

	scrollSpd := (groundBaseSpeed*g.levelSpeedScale() + effectiveSpeedFactor(g.factor)*groundFactorSpeed) * g.l6ForwardSurgeMult() * stepSec
	px, py := g.pinkiePos()
	lv := g.curLv()

	switch lv {
	case 4: // Roaring Ragtime: Piano-Key Springboards + 2x Golden Spotlight
		times := [4]int{5, 12, 19, 24}
		for i, sec := range times {
			if !g.theme.springSpawned[i] && g.seconds >= sec {
				g.theme.springSpawned[i] = true
				g.theme.springboards = append(g.theme.springboards, l4Springboard{x: worldW + 90})
			}
		}
		kept := g.theme.springboards[:0]
		for i := range g.theme.springboards {
			sb := &g.theme.springboards[i]
			sb.x -= scrollSpd
			if sb.bounceAnim > 0 {
				sb.bounceAnim--
			}
			if !sb.triggered && math.Abs(sb.x-px) < 62 && g.pinkie.y >= -24 && g.pinkie.vy >= 0 {
				sb.triggered = true
				sb.bounceAnim = 22
				g.pinkie.vy = -760
				g.theme.noJumpCut = true
				g.jumpsUsed = 1
				g.scaleX = 0.80
				g.scaleY = 1.28
				g.theme.spotlightTicks = 240
				g.addScore(25)
				// Spawn a bonus high rooster right along the springboard arc!
				g.extraRoosters = append(g.extraRoosters, extraRooster{
					e:     entity{x: px + 290, y: 225, vx: roosterBaseVX * 0.9},
					baseY: 225, amp: 20, freq: 2.0, phase: rand.Float64() * 6,
				})
				g.events = append(g.events, "l4_rag_spring")
				g.triggerCelebrate(40)
				g.addThemePopup("JAZZ BOUNCE! 2x SPOTLIGHT", px+10, py-82, roosterYellow)
				debugLog("THEME", "L4 ragtime springboard bounce + 2x spotlight 4s")
			}
			if sb.x > -180 {
				kept = append(kept, *sb)
			}
		}
		g.theme.springboards = kept

	case 5: // Mountain Fiddle: Floating Zen Bell + Thermal Updrafts
		bellTimes := [2]int{7, 19}
		for i, sec := range bellTimes {
			if !g.theme.bellSpawned[i] && g.seconds >= sec && !g.theme.bell.active {
				g.theme.bellSpawned[i] = true
				by := 320.0 + rand.Float64()*65.0
				g.theme.bell = l5ZenBell{active: true, x: worldW + 70, y: by, baseY: by}
			}
		}
		if g.theme.bell.active {
			b := &g.theme.bell
			b.age += stepSec
			b.x -= 200 * stepSec
			b.y = b.baseY + 26*math.Sin(b.age*2.6)
			if intersectsAABB(b.x, b.y, hitbox{w: 62, h: 62}, px, py, donkeyBox) {
				b.active = false
				g.theme.meditateTicks = 200
				g.theme.meditateTotal = 200
				g.addScore(75)
				if g.sound != nil {
					g.sound.setMeditationDuck(true)
				}
				g.events = append(g.events, "l5_zen_bowl")
				debugLog("THEME", "L5 Zen Bell caught -> meditation freeze 200 ticks")
				return
			}
			if b.x < -120 {
				b.active = false
			}
		}
		upTimes := [3]int{3, 13, 23}
		for i, sec := range upTimes {
			if !g.theme.upSpawned[i] && g.seconds >= sec {
				g.theme.upSpawned[i] = true
				g.theme.updrafts = append(g.theme.updrafts, l5Updraft{x: worldW + 90, w: 96})
			}
		}
		keptU := g.theme.updrafts[:0]
		for i := range g.theme.updrafts {
			u := &g.theme.updrafts[i]
			u.age += stepSec
			u.x -= scrollSpd * 0.92
			if g.pinkie.y < -4 && math.Abs(u.x-px) < u.w*0.58 {
				g.pinkie.vy -= 360 * stepSec
				if g.pinkie.vy < -520 {
					g.pinkie.vy = -520
				}
			}
			if u.x > -160 {
				keptU = append(keptU, *u)
			}
		}
		g.theme.updrafts = keptU

	case 6: // Alpine Polka: Wooden Ski-Jump Ramps + Deep Snowy Alpine Cliffs
		if g.theme.apexSurgeTicks > 0 {
			g.theme.apexSurgeTicks--
		}
		if g.theme.apexBurstTicks > 0 {
			g.theme.apexBurstTicks--
			g.theme.apexBurstX -= scrollSpd
		}
		targetLunge := 0.0
		if g.theme.apexSurgeTicks > 30 {
			targetLunge = 54.0
		} else if g.theme.apexSurgeTicks > 0 {
			targetLunge = 18.0 + 36.0*(float64(g.theme.apexSurgeTicks)/30.0)
		} else if g.theme.apexBoostActive && g.pinkie.y < -4 {
			targetLunge = 18.0
		}
		if targetLunge > g.theme.apexLungeX {
			g.theme.apexLungeX += (targetLunge - g.theme.apexLungeX) * 0.34
		} else {
			g.theme.apexLungeX += (targetLunge - g.theme.apexLungeX) * 0.14
			if math.Abs(g.theme.apexLungeX) < 0.5 && targetLunge == 0 {
				g.theme.apexLungeX = 0
			}
		}
		if g.theme.apexSurgeTicks > 0 && g.frames%1 == 0 {
			g.theme.snowTrail = append(g.theme.snowTrail, snowParticle{
				x: px - 26, y: py - 10 + rand.Float64()*48,
				vx: -380 - rand.Float64()*240, vy: (rand.Float64() - 0.5) * 44,
				life: 18, maxLife: 18, size: float32(2.4 + rand.Float64()*2.2),
			})
		}
		cliffTimes := [4]int{4, 11, 18, 25}
		for i, sec := range cliffTimes {
			if !g.theme.cliffSpawned[i] && g.seconds >= sec {
				g.theme.cliffSpawned[i] = true
				if i == 2 {
					g.theme.cliffs = append(g.theme.cliffs, l6Cliff{
						x: worldW + 140, rampW: 0, rampH: 0, gapW: 235, hasRamp: false,
					})
				} else {
					g.theme.cliffs = append(g.theme.cliffs, l6Cliff{
						x: worldW + 140, rampW: 156, rampH: 62, gapW: 255, hasRamp: true,
					})
				}
			}
		}
		onRamp := false
		inGap := false
		targetPitch := 0.0
		keptC := g.theme.cliffs[:0]
		for i := range g.theme.cliffs {
			cl := &g.theme.cliffs[i]
			cl.x -= scrollSpd
			rStart := cl.x
			rEnd := cl.x + cl.rampW
			gStart := rEnd
			gEnd := rEnd + cl.gapW

			// Ramp ride & Olympic Ski-Jump launch (only when cliff has a ramp).
			if cl.hasRamp && !g.theme.cliffFalling && !cl.launched && px >= rStart && px <= rEnd {
				u := (px - rStart) / cl.rampW
				surfY := -cl.rampH * u * u
				if g.pinkie.y >= surfY-26 {
					cl.rodeRamp = true
					onRamp = true
					g.pinkie.y = surfY
					g.pinkie.vy = 0
					g.jumpsUsed = 0
					targetPitch = -0.38 * u
					// Powder snow spray off ski tails
					if g.frames%2 == 0 {
						g.theme.snowTrail = append(g.theme.snowTrail, snowParticle{
							x: px - 24, y: groundY + surfY - 2,
							vx: -120 - rand.Float64()*80, vy: -40 - rand.Float64()*60,
							life: 22, maxLife: 22, size: float32(2.6 + rand.Float64()*2.0),
						})
					}
					if u >= 0.72 || (jumpPressed && u >= 0.25) {
						g.launchL6SkiRamp(cl, px, py, gStart)
					}
				}
			}
			// Lip-exit safety launch in case high scroll speed stepped past rEnd in one tick.
			if cl.hasRamp && cl.rodeRamp && !cl.launched && !g.theme.cliffFalling && px > rEnd && px <= rEnd+40 && g.pinkie.y >= -cl.rampH-32 {
				g.launchL6SkiRamp(cl, px, py, gStart)
			}
			// Open cliff chasm fall hazard
			if !g.theme.cliffFalling && px >= gStart+24 && px <= gEnd-24 && g.pinkie.y >= -4 {
				inGap = true
				g.theme.cliffFalling = true
				g.theme.bigAirActive = false
				g.theme.apexBoostActive = false
				g.theme.apexSurgeTicks = 0
				g.theme.apexLungeX = 0
				g.theme.apexBurstTicks = 0
				g.theme.noJumpCut = false
				g.pinkie.vy = 180
				g.events = append(g.events, "l6_cliff_fall")
				g.addThemePopup("WHOA! CLIFF!", px, py-56, color.RGBA{255, 168, 128, 255})
				debugLog("THEME", "L6 cliff fall triggered at x=%.0f", px)
			}
			// Reward BIG AIR landing safely past the chasm!
			if g.theme.bigAirActive && cl.launched && !cl.bonusAwarded && px > gEnd && g.pinkie.y >= -2 {
				cl.bonusAwarded = true
				g.theme.bigAirActive = false
				g.addScore(50)
				g.addThemePopup("BIG AIR! +50", px, py-76, roosterYellow)
				debugLog("THEME", "L6 BIG AIR +50 awarded")
			}
			// Ground goats auto-hop cleanly across the cliff chasm.
			if g.hater.x >= gStart-45 && g.hater.x <= gEnd-20 && g.hater.y >= 635 && g.goatMode != goatHop {
				g.goatMode = goatHop
				g.hater.vy = -520
			}
			if gEnd > -140 {
				keptC = append(keptC, *cl)
			}
		}
		g.theme.cliffs = keptC

		// During ski-jump big air, knock down & yodel-cube any goat swept by Donkey even if power is 0!
		if g.theme.bigAirActive && !g.theme.cliffFalling {
			if math.Abs(g.hater.x-px) < 115 && math.Abs(g.hater.y-py) < 135 {
				g.defeatGoatWithKind(-1, powerFreeze)
				g.shakeTicks = 6
				g.addThemePopup("SKI SMASH! YODEL CUBE!", px+20, py-122, color.RGBA{186, 240, 255, 255})
			}
			for i := len(g.extraGoats) - 1; i >= 0; i-- {
				eg := g.extraGoats[i]
				if math.Abs(eg.x-px) < 115 && math.Abs(eg.y-py) < 135 {
					g.defeatGoatWithKind(i, powerFreeze)
					g.shakeTicks = 6
					g.addThemePopup("SKI SMASH! YODEL CUBE!", px+20, py-122, color.RGBA{186, 240, 255, 255})
				}
			}
		}

		if g.theme.cliffFalling {
			g.pinkie.y += g.pinkie.vy * stepSec
			g.pinkie.vy += 1100 * stepSec
			targetPitch = 0.55
			if g.pinkie.y >= 145 {
				g.theme.cliffFalling = false
				g.takeHit()
				debugLog("THEME", "L6 cliff fall completed -> takeHit (lives=%d)", g.lives)
			}
		} else if !onRamp && !inGap {
			if g.pinkie.y >= -2 && g.pinkie.vy >= 0 {
				g.theme.bigAirActive = false
			}
			if g.pinkie.y < -4 {
				targetPitch = math.Max(-0.34, math.Min(0.28, g.pinkie.vy*0.00042))
				if g.theme.apexBoostActive && g.frames%2 == 0 {
					g.theme.snowTrail = append(g.theme.snowTrail, snowParticle{
						x: px - 30, y: py + 24,
						vx: -140 - rand.Float64()*80, vy: 12 + rand.Float64()*40,
						life: 24, maxLife: 24, size: float32(2.6 + rand.Float64()*2.0),
					})
				}
			} else if g.frames%5 == 0 {
				// Crisp gliding snow puff behind skis on solid ground
				g.theme.snowTrail = append(g.theme.snowTrail, snowParticle{
					x: px - 22, y: groundY - 2,
					vx: -95 - rand.Float64()*55, vy: -22 - rand.Float64()*28,
					life: 16, maxLife: 16, size: float32(2.2 + rand.Float64()*1.5),
				})
			}
		}
		g.theme.skiPitch += (targetPitch - g.theme.skiPitch) * 0.25
	}
}

func (g *game) drawLevelThemeBack(screen *ebiten.Image, ox, oy float64) {
	t := float64(g.frames) * stepSec
	switch g.curLv() {
	case 4:
		// Golden stage spotlight cone while Ragtime Spotlight is active
		if g.theme.spotlightTicks > 0 {
			px, py := g.pinkiePos()
			a := 1.0
			if g.theme.spotlightTicks < 45 {
				a = float64(g.theme.spotlightTicks) / 45.0
			}
			sway := math.Sin(t*2.6) * 24.0
			var cone vector.Path
			cone.MoveTo(float32(px+sway-36+ox), 0)
			cone.LineTo(float32(px+sway+36+ox), 0)
			cone.LineTo(float32(px+138+ox), worldH)
			cone.LineTo(float32(px-138+ox), worldH)
			cone.Close()
			fillPath(screen, &cone, straightRGBA(255, 224, 118, uint8(56*a)))
			fillEllipse(screen, float32(px+ox), float32(groundY+oy), 124, 22, straightRGBA(255, 232, 134, uint8(78*a)))
			for k := 0; k < 5; k++ {
				ang := t*2.4 + float64(k)*2*math.Pi/5
				drawDizzyStar(screen, float32(px+math.Cos(ang)*62+ox), float32(py-20+math.Sin(ang)*52+oy), 7, t*2.0+float64(k), straightRGBA(255, 240, 142, uint8(220*a)))
			}
		}
		// Ragtime Piano-Key Springboards
		for _, sb := range g.theme.springboards {
			sx, gy := float32(sb.x+ox), float32(groundY+oy)
			lift := float32(0)
			if sb.bounceAnim > 0 {
				lift = float32(math.Sin(float64(sb.bounceAnim)*0.45) * 24)
			}
			// Coiled golden brass springs underneath keyboard
			for _, off := range []float32{-34, 0, 34} {
				vector.StrokeLine(screen, sx+off, gy, sx+off-6, gy-10-lift*0.5, 3.0, straightRGBA(218, 178, 72, 245), true)
				vector.StrokeLine(screen, sx+off-6, gy-10-lift*0.5, sx+off, gy-18-lift, 3.0, straightRGBA(248, 214, 108, 245), true)
			}
			// Mahogany base & piano keyboard deck
			vector.DrawFilledRect(screen, sx-54, gy-32-lift, 108, 16, straightRGBA(72, 30, 18, 255), false)
			vector.DrawFilledRect(screen, sx-50, gy-30-lift, 100, 12, straightRGBA(252, 246, 228, 255), false)
			for i := 0; i < 9; i++ {
				if i%3 != 2 {
					vector.DrawFilledRect(screen, sx-46+float32(i)*10.5, gy-30-lift, 5.5, 7.5, straightRGBA(24, 18, 16, 255), false)
				}
			}
			drawPillBadge(screen, g.labelFace(), "BOUNCE!", float64(sx), float64(gy-52-lift), color.RGBA{46, 28, 18, 232}, roosterYellow)
		}

	case 5:
		// Gentle pine-leaf mountain thermal updraft columns
		for _, u := range g.theme.updrafts {
			ux := float32(u.x + ox)
			hw := float32(u.w * 0.5)
			vector.DrawFilledRect(screen, ux-hw, 210, float32(u.w), float32(groundY-210), straightRGBA(158, 236, 212, 24), false)
			for k := 0; k < 6; k++ {
				ly := float32(groundY - posMod(t*135+float64(k)*76, groundY-210))
				lx := ux + float32(math.Sin(t*4.0+float64(k)*1.3))*hw*0.65
				vector.StrokeLine(screen, lx, ly+18, lx+4, ly, 2.2, straightRGBA(178, 244, 218, 130), true)
			}
		}
		// Subtle serene jade focus aura while Zen Focus slow-mo goats is active
		if g.theme.zenFocusTicks > 0 {
			a := 1.0
			if g.theme.zenFocusTicks < 45 {
				a = float64(g.theme.zenFocusTicks) / 45.0
			}
			vector.StrokeCircle(screen, float32(pinkieBaseX+ox), float32(groundY-50+oy), 64, 2.2, straightRGBA(132, 238, 206, uint8(135*a)), true)
		}

	case 6:
		// Deep Snowy Alpine Cliff Chasm & Wooden Ski-Jump Ramp (flush with Layer 8 path top edge)
		for _, cl := range g.theme.cliffs {
			rx := float32(cl.x + ox)
			rw := float32(cl.rampW)
			rh := float32(cl.rampH)
			gw := float32(cl.gapW)
			gy := float32(groundY + oy)
			pathTop := float32(layer8PathY - 6 + oy)
			gStart := rx + rw
			gEnd := gStart + gw

			// 1. Deep high-contrast dark abyssal pit cut flush with the path strip top edge
			vector.DrawFilledRect(screen, gStart, pathTop, gw, worldH-pathTop+16, straightRGBA(12, 23, 44, 255), false)
			vector.DrawFilledRect(screen, gStart+8, pathTop+18, gw-16, worldH-pathTop, straightRGBA(8, 16, 34, 255), false)
			vector.DrawFilledRect(screen, gStart+18, pathTop+44, gw-36, worldH-pathTop, straightRGBA(5, 11, 24, 255), false)

			// Subtle vertical rock striations fading into the abyss for depth cue
			for k := 1; k <= 5; k++ {
				sx := gStart + gw*float32(k)/6.0
				vector.StrokeLine(screen, sx, pathTop+20, sx+float32((k%2)*4-2), worldH+6, 1.5, straightRGBA(36, 58, 92, 64), false)
			}

			// 2. Jagged vertical fractured rock/ice cliff walls flush against BOTH cut ends
			var lw, rwP vector.Path
			lw.MoveTo(gStart-4, pathTop)
			lw.LineTo(gStart+14, pathTop)
			lw.LineTo(gStart+19, pathTop+16)
			lw.LineTo(gStart+11, pathTop+34)
			lw.LineTo(gStart+22, pathTop+56)
			lw.LineTo(gStart+14, pathTop+76)
			lw.LineTo(gStart+20, worldH+8)
			lw.LineTo(gStart-4, worldH+8)
			lw.Close()
			fillPath(screen, &lw, straightRGBA(64, 78, 102, 255))
			// Lighter icy bevel highlight along left cliff face
			vector.StrokeLine(screen, gStart+14, pathTop, gStart+19, pathTop+16, 2.0, straightRGBA(156, 184, 214, 150), false)
			vector.StrokeLine(screen, gStart+19, pathTop+16, gStart+11, pathTop+34, 2.0, straightRGBA(126, 156, 190, 120), false)

			rwP.MoveTo(gEnd+4, pathTop)
			rwP.LineTo(gEnd-14, pathTop)
			rwP.LineTo(gEnd-20, pathTop+18)
			rwP.LineTo(gEnd-12, pathTop+38)
			rwP.LineTo(gEnd-23, pathTop+60)
			rwP.LineTo(gEnd-15, worldH+8)
			rwP.LineTo(gEnd+4, worldH+8)
			rwP.Close()
			fillPath(screen, &rwP, straightRGBA(54, 68, 92, 255))
			vector.StrokeLine(screen, gEnd-14, pathTop, gEnd-20, pathTop+18, 2.0, straightRGBA(138, 168, 198, 130), false)
			vector.StrokeLine(screen, gEnd-20, pathTop+18, gEnd-12, pathTop+38, 2.0, straightRGBA(108, 138, 170, 105), false)

			// Low misty valley glow near bottom of chasm
			vector.DrawFilledRect(screen, gStart+6, gy+22, gw-12, 28, straightRGBA(182, 216, 242, 48), false)

			// 3. Cast under-lip shadow & crisp overhanging snow-crust lips on both cut edges
			vector.DrawFilledRect(screen, gStart-2, pathTop+11, 20, 8, straightRGBA(12, 22, 42, 160), false)
			vector.DrawFilledRect(screen, gEnd-18, pathTop+11, 20, 8, straightRGBA(12, 22, 42, 160), false)

			var rightLip vector.Path
			rightLip.MoveTo(gEnd-10, pathTop+11)
			rightLip.LineTo(gEnd-3, pathTop-2)
			rightLip.LineTo(gEnd+24, pathTop-2)
			rightLip.LineTo(gEnd+30, pathTop+10)
			rightLip.LineTo(gEnd+12, pathTop+12)
			rightLip.Close()
			fillPath(screen, &rightLip, straightRGBA(246, 251, 255, 255))
			vector.StrokeLine(screen, gEnd-3, pathTop-2, gEnd+24, pathTop-2, 2.0, straightRGBA(255, 255, 255, 255), false)

			// Hanging icicles on right & left lips
			for _, off := range []float32{-4, 4, 10} {
				var ic vector.Path
				ic.MoveTo(gEnd+off-3, pathTop+10)
				ic.LineTo(gEnd+off+3, pathTop+10)
				ic.LineTo(gEnd+off, pathTop+24+float32((int(off)+12)%7))
				ic.Close()
				fillPath(screen, &ic, straightRGBA(206, 236, 255, 225))
			}
			for _, off := range []float32{-8, 0, 7} {
				var ic vector.Path
				ic.MoveTo(gStart+off-3, pathTop+10)
				ic.LineTo(gStart+off+3, pathTop+10)
				ic.LineTo(gStart+off, pathTop+23+float32((int(off)+12)%6))
				ic.Close()
				fillPath(screen, &ic, straightRGBA(206, 236, 255, 225))
			}

			if cl.hasRamp {
				// 4. Curved snow-topped wooden ski-jump trestle ramp meeting the cut edge flush
				var ramp, snowCap vector.Path
				ramp.MoveTo(rx, gy+4)
				snowCap.MoveTo(rx, gy-2)
				for i := 0; i <= 10; i++ {
					u := float32(i) / 10.0
					pxR := rx + u*rw
					pyR := gy - rh*u*u
					ramp.LineTo(pxR, pyR)
					snowCap.LineTo(pxR, pyR-6)
				}
				ramp.LineTo(rx+rw, gy+4)
				ramp.Close()
				for i := 10; i >= 0; i-- {
					u := float32(i) / 10.0
					snowCap.LineTo(rx+u*rw, gy-rh*u*u+4)
				}
				snowCap.Close()
				fillPath(screen, &ramp, straightRGBA(104, 66, 38, 255))
				for k := 1; k <= 4; k++ {
					u := float32(k) / 5.0
					bx := rx + u*rw
					vector.StrokeLine(screen, bx, gy, bx, gy-rh*u*u+4, 3.0, straightRGBA(68, 42, 22, 255), false)
				}
				fillPath(screen, &snowCap, straightRGBA(244, 250, 255, 255))
				// Red/white striped alpine slalom pole on ramp lip
				vector.StrokeLine(screen, gStart-4, gy-rh-4, gStart-4, gy-rh-48, 3.2, straightRGBA(244, 248, 252, 255), true)
				vector.StrokeLine(screen, gStart-4, gy-rh-16, gStart-4, gy-rh-30, 3.2, straightRGBA(224, 46, 46, 255), true)
				vector.DrawFilledRect(screen, gStart-4, gy-rh-48, 18, 11, straightRGBA(228, 48, 48, 255), false)
				drawPillBadge(screen, g.labelFace(), "SKI JUMP!", float64(rx+rw*0.52), float64(gy-20), color.RGBA{26, 48, 78, 236}, color.RGBA{222, 246, 255, 255})
			} else {
				// Pure manual/apex-jump snowy Alpine cliff edge (flush snow lip & hazard pole)
				var leftLip vector.Path
				leftLip.MoveTo(gStart-30, pathTop+10)
				leftLip.LineTo(gStart-24, pathTop-2)
				leftLip.LineTo(gStart+3, pathTop-2)
				leftLip.LineTo(gStart+10, pathTop+11)
				leftLip.LineTo(gStart-10, pathTop+12)
				leftLip.Close()
				fillPath(screen, &leftLip, straightRGBA(246, 251, 255, 255))
				vector.StrokeLine(screen, gStart-24, pathTop-2, gStart+3, pathTop-2, 2.0, straightRGBA(255, 255, 255, 255), false)
				vector.StrokeLine(screen, gStart-14, pathTop-2, gStart-14, pathTop-46, 3.2, straightRGBA(244, 248, 252, 255), true)
				vector.StrokeLine(screen, gStart-14, pathTop-16, gStart-14, pathTop-30, 3.2, straightRGBA(224, 46, 46, 255), true)
				vector.DrawFilledRect(screen, gStart-14, pathTop-46, 18, 11, straightRGBA(238, 162, 46, 255), false)
				drawPillBadge(screen, g.labelFace(), "ALPINE GAP!", float64(gStart+gw*0.5), float64(pathTop-20), color.RGBA{26, 48, 78, 236}, color.RGBA{255, 224, 152, 255})
			}
		}
	}
}

func (g *game) drawLevelThemeFront(screen *ebiten.Image, ox, oy float64) {
	t := float64(g.frames) * stepSec
	// Floating Zen Bell in Level 5
	if g.curLv() == 5 && g.theme.bell.active {
		b := g.theme.bell
		bx, by := float32(b.x+ox), float32(b.y+oy)
		pulse := float32(0.85 + 0.15*math.Sin(t*5.5))
		vector.DrawFilledCircle(screen, bx, by, 34*pulse, straightRGBA(252, 224, 128, 62), true)
		vector.StrokeCircle(screen, bx, by, 32*pulse, 2.2, straightRGBA(146, 240, 212, 215), true)
		// Golden Tibetan singing bowl / bell silhouette
		var bp vector.Path
		bp.MoveTo(bx-18, by+10)
		bp.LineTo(bx-14, by-10)
		bp.LineTo(bx-6, by-18)
		bp.LineTo(bx+6, by-18)
		bp.LineTo(bx+14, by-10)
		bp.LineTo(bx+18, by+10)
		bp.Close()
		fillPath(screen, &bp, straightRGBA(242, 198, 78, 255))
		vector.StrokeLine(screen, bx-16, by+10, bx+16, by+10, 3.0, straightRGBA(146, 98, 28, 255), true)
		vector.DrawFilledCircle(screen, bx, by+12, 4.5, straightRGBA(120, 74, 20, 255), true)
		vector.DrawFilledCircle(screen, bx, by-20, 3.5, straightRGBA(255, 240, 178, 255), true)
		drawPillBadge(screen, g.labelFace(), "ZEN BELL", float64(bx), float64(by-40), color.RGBA{26, 52, 46, 236}, color.RGBA{252, 236, 152, 255})
	}
	// Snow spray particles (Level 6 Ski Donkey)
	for _, sp := range g.theme.snowTrail {
		a := float64(sp.life) / float64(sp.maxLife)
		vector.DrawFilledCircle(screen, float32(sp.x+ox), float32(sp.y+oy), sp.size*float32(0.5+0.5*a), straightRGBA(244, 250, 255, uint8(225*a)), true)
	}
	// Level 6 ONLY: live Apex Super Double-Jump indicator, sonic shock rings & slipstream woosh FX
	if g.curLv() == 6 && g.theme.apexBurstTicks > 0 {
		prog := 1.0 - float64(g.theme.apexBurstTicks)/26.0
		bx, by := float32(g.theme.apexBurstX+ox), float32(g.theme.apexBurstY+oy)
		fade := float64(g.theme.apexBurstTicks) / 26.0
		// Twin expanding sonic shock ovals centered on launch point
		for k := 0; k < 2; k++ {
			kp := prog - float64(k)*0.18
			if kp <= 0 {
				continue
			}
			rx := float32(20 + kp*56)
			ry := float32(34 + kp*96)
			a := uint8(math.Max(0, math.Min(230, (1.0-kp)*fade*235)))
			col := straightRGBA(146, 240, 255, a)
			if k == 1 {
				col = straightRGBA(244, 252, 255, a)
			}
			for seg := 0; seg < 24; seg++ {
				a0 := float64(seg) * 2 * math.Pi / 24.0
				a1 := float64(seg+1) * 2 * math.Pi / 24.0
				x0 := bx + float32(math.Cos(a0))*rx
				y0 := by + float32(math.Sin(a0))*ry
				x1 := bx + float32(math.Cos(a1))*rx
				y1 := by + float32(math.Sin(a1))*ry
				vector.StrokeLine(screen, x0, y0, x1, y1, float32(4.2-kp*2.2), col, true)
			}
		}
	}
	if g.curLv() == 6 && (g.theme.apexSurgeTicks > 0 || g.theme.apexBoostActive) {
		px, py := g.pinkiePos()
		cx, cy := float32(px+ox), float32(py+oy)
		intensity := 0.55
		if g.theme.apexSurgeTicks > 0 {
			intensity = 0.7 + 0.85*(float64(g.theme.apexSurgeTicks)/46.0)
		}
		// 5 swept aerodynamic slipstream woosh ribbons trailing behind Donkey
		yOffs := [5]float32{-34, -14, 6, 24, 38}
		for i, yOff := range yOffs {
			lenPx := float32(float64(110+(i%3)*46) * intensity)
			wob := float32(math.Sin(t*22+float64(i)*1.3) * 5.0 * intensity)
			sx := cx - 18 - float32(i%2)*14
			sy := cy + yOff
			aOuter := uint8(math.Min(210, 120*intensity))
			aInner := uint8(math.Min(245, 165*intensity))
			vector.StrokeLine(screen, sx, sy, sx-lenPx*0.52, sy+wob, float32(4.0*intensity), straightRGBA(122, 234, 255, aOuter), true)
			vector.StrokeLine(screen, sx-lenPx*0.38, sy+wob*0.6, sx-lenPx, sy-wob*0.4, float32(2.4*intensity), straightRGBA(240, 252, 255, aInner), true)
		}
		// Crisp nose-cone wind-bow arc ahead of Donkey during active forward surge
		if g.theme.apexSurgeTicks > 0 {
			bowX := cx + 44
			bowA := uint8(math.Min(230, 175*(float64(g.theme.apexSurgeTicks)/46.0)))
			bowCol := straightRGBA(224, 250, 255, bowA)
			var prevX, prevY float32
			for seg := -6; seg <= 6; seg++ {
				u := float64(seg) / 6.0
				pxB := bowX - float32(u*u*32)
				pyB := cy + float32(u*44)
				if seg > -6 {
					vector.StrokeLine(screen, prevX, prevY, pxB, pyB, 3.6, bowCol, true)
				}
				prevX, prevY = pxB, pyB
			}
		}
		// Glide wing chevrons beneath skis
		vector.StrokeLine(screen, cx-58, cy+38, cx, cy+50, 3.5, straightRGBA(126, 232, 255, 165), true)
		vector.StrokeLine(screen, cx, cy+50, cx+58, cy+38, 3.5, straightRGBA(126, 232, 255, 165), true)
	}
	if g.isL6ApexWindow() {
		px, py := g.pinkiePos()
		cx, cy := float32(px+ox), float32(py+oy)
		pulse := float32(0.5 + 0.5*math.Sin(t*14))
		vector.StrokeCircle(screen, cx, cy+6, 54+8*pulse, 3.0, straightRGBA(124, 236, 255, uint8(155+90*pulse)), true)
		vector.StrokeCircle(screen, cx, cy+6, 62+10*pulse, 1.8, straightRGBA(236, 252, 255, uint8(110+80*pulse)), true)
		for _, side := range []float32{-62, 62} {
			for k := 0; k < 2; k++ {
				vy := cy + 8 - float32(k*16) - pulse*8
				vx := cx + side
				col := straightRGBA(156, 242, 255, uint8(235-k*55))
				vector.StrokeLine(screen, vx-9, vy+6, vx, vy-4, 3.2, col, true)
				vector.StrokeLine(screen, vx, vy-4, vx+9, vy+6, 3.2, col, true)
			}
		}
		prompt := "APEX BOOST! [SPACE]"
		if g.controls().isMobile() {
			prompt = "APEX BOOST! TAP JUMP"
		}
		drawPillBadge(screen, g.labelFace(), prompt, float64(cx), float64(cy-116), color.RGBA{18, 48, 76, 242}, color.RGBA{196, 248, 255, 255})
	}
	// Floating themed popups
	for _, p := range g.theme.popups {
		a := math.Min(1.0, float64(p.life)/22.0)
		drawPillBadge(screen, g.labelFace(), p.text, p.x+ox, p.y+oy, straightRGBA(28, 22, 18, uint8(232*a)), withAlpha(p.clr, uint8(255*a)))
	}
}

// drawMeditationZoom renders the serene Level 5 time-freeze meditation zoom-in overlay.
func (g *game) drawMeditationZoom(screen *ebiten.Image) {
	if g.introBuf == nil {
		return
	}
	tot := g.theme.meditateTotal
	if tot <= 0 {
		tot = 200
	}
	elapsed := tot - g.theme.meditateTicks
	prog := float64(elapsed) / float64(tot)
	bell := math.Sin(prog * math.Pi)
	zoom := 1.0 + 0.48*bell

	px, py := g.pinkiePos()
	halfW := (worldW * 0.5) / zoom
	halfH := (worldH * 0.5) / zoom
	camX := math.Max(halfW, math.Min(worldW-halfW, px+140))
	camY := math.Max(halfH, math.Min(worldH-halfH, py-110))
	op := &ebiten.DrawImageOptions{}
	op.Filter = ebiten.FilterLinear
	op.GeoM.Translate(-camX, -camY)
	op.GeoM.Scale(zoom, zoom)
	op.GeoM.Translate(worldW*0.5, worldH*0.5)
	screen.DrawImage(g.introBuf, op)

	// Serene twilight indigo-gold wash
	vector.DrawFilledRect(screen, 0, 0, worldW, worldH, straightRGBA(18, 22, 54, uint8(138*bell+32)), false)

	// Centered rotating golden lotus mandala
	cx, cy := float32(worldW*0.5), float32(worldH*0.48)
	t := float64(g.frames) * stepSec
	floatY := float32(math.Sin(t*3.2) * 14.0)
	for ring := 0; ring < 2; ring++ {
		nPetals := 8 + ring*4
		rad := float32(138 + ring*54)
		rotDir := 1.0
		if ring == 1 {
			rotDir = -0.7
		}
		for i := 0; i < nPetals; i++ {
			ang := t*0.55*rotDir + float64(i)*2*math.Pi/float64(nPetals)
			pxM := cx + float32(math.Cos(ang))*rad
			pyM := cy + float32(math.Sin(ang))*rad
			clr := straightRGBA(246, 210, 112, uint8(66-ring*18))
			if i%2 == 1 {
				clr = straightRGBA(136, 232, 208, uint8(58-ring*14))
			}
			vector.DrawFilledCircle(screen, pxM, pyM, float32(28-ring*6), clr, true)
		}
	}
	vector.DrawFilledCircle(screen, cx, cy+floatY, 134, straightRGBA(252, 224, 134, 48), true)
	vector.StrokeCircle(screen, cx, cy+floatY, 140, 2.4, straightRGBA(252, 226, 138, 175), true)

	// Animated 3-frame meditating Donkey sprite (lazy-load from level5 pack if not yet cached)
	if g.assets != nil {
		if mf := g.assets.meditateFrame(g.frames); mf != nil {
			b := mf.Bounds()
			sop := &ebiten.DrawImageOptions{}
			sop.Filter = ebiten.FilterLinear
			sop.GeoM.Translate(-float64(b.Dx())/2, -float64(b.Dy())/2)
			sop.GeoM.Scale(2.15, 2.15)
			sop.GeoM.Translate(float64(cx), float64(cy+floatY))
			screen.DrawImage(mf, sop)
		}
	}

	var subFace *text.GoTextFace
	if g.fonts != nil {
		subFace = g.fonts.subtitle
	}
	drawRoundedPill(screen, subFace, "DONKEY MEDITATION  ·  TIME FROZEN", worldW*0.5, 118, 588, 44, color.RGBA{24, 22, 42, 240}, color.RGBA{246, 212, 118, 245}, color.RGBA{252, 244, 218, 255})
}
