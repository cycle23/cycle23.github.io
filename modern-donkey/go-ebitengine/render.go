package main

import (
	"fmt"
	"image/color"
	"math"
	"strconv"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/ebitenutil"
	"github.com/hajimehoshi/ebiten/v2/text/v2"
	"github.com/hajimehoshi/ebiten/v2/vector"
)

var (
	inkColor        = color.RGBA{29, 36, 33, 255}
	creamColor      = color.RGBA{246, 240, 220, 255}
	mossColor       = color.RGBA{58, 92, 58, 255}
	terracottaColor = color.RGBA{168, 59, 50, 255}
	roosterYellow   = color.RGBA{255, 230, 0, 255}
	slotCenters     = [5]float64{0.1492, 0.3258, 0.5021, 0.6792, 0.8558}
)

func (g *game) Draw(screen *ebiten.Image) {
	defer logPanicIfAny("Draw")
	defer func() {
		if g.paused && !g.exitConfirm {
			vector.DrawFilledRect(screen, 0, 0, worldW, worldH, color.RGBA{10, 14, 18, 188}, false)
			const bw, bh = float32(460), float32(204)
			bx, by := float32(worldW/2)-bw/2, float32(worldH/2)-bh/2
			vector.DrawFilledRect(screen, bx, by, bw, bh, color.RGBA{24, 30, 28, 250}, false)
			vector.StrokeRect(screen, bx, by, bw, bh, 3.5, roosterYellow, false)
			var titleF *text.GoTextFace
			if g.fonts != nil {
				titleF = g.fonts.subtitle
			}
			drawCenteredText(screen, titleF, "PAUSED", worldW/2, float64(by)+44, roosterYellow)
			rx, ry, rw, rh := float32(worldW/2-120), by+88, float32(240), float32(66)
			vector.DrawFilledRect(screen, rx, ry, rw, rh, color.RGBA{46, 98, 78, 245}, false)
			vector.StrokeRect(screen, rx, ry, rw, rh, 2.5, roosterYellow, false)
			drawCenteredText(screen, titleF, "RESUME", float64(rx+rw/2), float64(ry+rh/2), color.White)
			hint := "TAB / SPACE / ESC TO RESUME"
			if g.controls().isMobile() {
				hint = "TAP RESUME TO CONTINUE"
			}
			drawCenteredText(screen, g.labelFace(), hint, worldW/2, float64(by)+180, creamColor)
		}
		if (g.exportModalOpen || g.exportBusy) && !g.exitConfirm {
			g.drawExportModal(screen)
		}
		if g.pendingPackLevel > 0 && !g.exitConfirm {
			g.drawPackLoadingModal(screen)
		}
		g.controls().drawOverlayChrome(g, screen)
		if g.exitConfirm {
			vector.DrawFilledRect(screen, 0, 0, worldW, worldH, color.RGBA{10, 14, 12, 195}, false)
			const bw, bh = float32(520), float32(192)
			bx, by := float32(worldW/2)-bw/2, float32(worldH/2)-bh/2
			vector.DrawFilledRect(screen, bx, by, bw, bh, color.RGBA{24, 30, 28, 250}, false)
			vector.StrokeRect(screen, bx, by, bw, bh, 3.5, roosterYellow, false)
			var titleF *text.GoTextFace
			if g.fonts != nil {
				titleF = g.fonts.subtitle
			}
			drawCenteredText(screen, titleF, "EXIT GAME?", worldW/2, float64(by)+48, roosterYellow)
			yx, yy, yw, yh := float32(worldW/2-210), by+98, float32(188), float32(68)
			nx, ny, nw, nh := float32(worldW/2+22), by+98, float32(188), float32(68)
			vector.DrawFilledRect(screen, yx, yy, yw, yh, color.RGBA{168, 48, 52, 245}, false)
			vector.StrokeRect(screen, yx, yy, yw, yh, 2.5, roosterYellow, false)
			drawCenteredText(screen, titleF, "YES", float64(yx+yw/2), float64(yy+yh/2), color.White)
			vector.DrawFilledRect(screen, nx, ny, nw, nh, color.RGBA{46, 62, 82, 245}, false)
			vector.StrokeRect(screen, nx, ny, nw, nh, 2.5, creamColor, false)
			drawCenteredText(screen, titleF, "NO", float64(nx+nw/2), float64(ny+nh/2), color.White)
		}
	}()
	switch g.phase {
	case phaseComposer:
		g.drawLevel8(screen)
		return
	case phaseFinale:
		g.drawFinale(screen)
		return
	case phaseGoatPile:
		g.drawGoatPile(screen)
		return
	case phaseAchievements:
		g.drawAchievementsScreen(screen)
		return
	case phaseTrophy:
		g.drawTrophyRoom(screen)
		return
	case phaseDonkeyOutro:
		g.drawDonkeyOutro(screen)
		return
	}
	if g.phase == phaseIntro && g.level == 1 {
		if g.introBuf == nil {
			g.introBuf = ebiten.NewImage(worldW, worldH)
		}
		g.introBuf.Clear()
		g.drawBackground(g.introBuf, 0, 0)
		g.drawPowerMeter(g.introBuf)
		g.drawPinkie(g.introBuf, 0, 0)
		g.drawHud(g.introBuf)
		g.drawLevel1Intro(screen)
		return
	}
	if g.phase == phaseIntro && (g.level == 2 || g.level == 3) {
		if g.introBuf == nil {
			g.introBuf = ebiten.NewImage(worldW, worldH)
		}
		g.introBuf.Clear()
		g.drawBackground(g.introBuf, 0, 0)
		g.drawPinkie(g.introBuf, 0, 0)
		g.drawHud(g.introBuf)
		g.drawLevelMiniIntro(screen)
		return
	}
	if g.isZenMeditation() {
		if g.introBuf == nil {
			g.introBuf = ebiten.NewImage(worldW, worldH)
		}
		g.introBuf.Clear()
		ox, oy := g.shakeOffset()
		g.drawBackground(g.introBuf, ox, oy)
		g.drawLevelThemeBack(g.introBuf, ox, oy)
		g.drawCoin(g.introBuf, ox, oy)
		g.drawHater(g.introBuf, ox, oy)
		g.drawExtras(g.introBuf, ox, oy)
		g.drawLifeToken(g.introBuf, ox, oy)
		g.drawPowerOrbAndFx(g.introBuf, ox, oy)
		g.drawHud(g.introBuf)
		g.drawMeditationZoom(screen)
		return
	}
	ox, oy := g.shakeOffset()
	g.drawBackground(screen, ox, oy)
	g.drawLevelThemeBack(screen, ox, oy)
	// Trippy swirly light pattern in L7 classic mode, intensifying with goat-hit swirls.
	if g.isFinalLevel() && g.classicFlip && g.swirlIntensity > 0.02 {
		t := float64(g.frames) * stepSec
		inten := math.Min(1.5, g.swirlIntensity)
		rings := 4 + int(inten*4)
		cols := [3]color.RGBA{{0, 236, 236, 0}, {255, 92, 196, 0}, {255, 232, 72, 0}}
		for i := 0; i < rings; i++ {
			ang := t*(1.4+0.4*inten) + float64(i)*math.Pi/float64(rings)*2
			rx := float32(worldW/2) + float32(math.Cos(ang)*(180+120*inten))
			ry := float32(worldH/2) + float32(math.Sin(ang*1.3)*(110+70*inten))
			r := float32(90 + 140*inten + 40*math.Sin(t*3+float64(i)))
			c := cols[i%3]
			c.A = uint8(32 * inten)
			vector.StrokeCircle(screen, rx, ry, r, float32(6+6*inten), c, true)
		}
		// Full-screen shifting psychedelic color-palette wash scaled by swirl intensity.
		pal := [5]color.RGBA{{255, 64, 196, 0}, {0, 236, 236, 0}, {160, 255, 64, 0}, {160, 72, 255, 0}, {255, 224, 56, 0}}
		wash := pal[int(t*2.4+inten*2)%len(pal)]
		wash.A = uint8(math.Min(85, 24+34*inten))
		vector.DrawFilledRect(screen, 0, 0, worldW, worldH, wash, false)
	}
	g.drawCoin(screen, ox, oy)
	g.drawHater(screen, ox, oy)
	g.drawExtras(screen, ox, oy)
	g.drawLifeToken(screen, ox, oy)
	g.drawPowerOrbAndFx(screen, ox, oy)
	g.drawPinkie(screen, ox, oy)
	g.drawPowerAura(screen, ox, oy)
	g.drawLevelThemeFront(screen, ox, oy)
	g.drawHud(screen)
	g.drawOverlay(screen)
}

func (g *game) Layout(int, int) (int, int) {
	return worldW, worldH
}

func (g *game) shakeOffset() (float64, float64) {
	if g.shakeTicks <= 0 {
		return 0, 0
	}
	mag := float64(g.shakeTicks) * 0.7
	if g.shakeTicks%2 == 0 {
		return mag, -mag * 0.5
	}
	return -mag, mag * 0.5
}

func drawAt(screen, img *ebiten.Image, x, y float64) {
	op := &ebiten.DrawImageOptions{}
	op.Filter = ebiten.FilterLinear
	op.GeoM.Translate(x, y)
	screen.DrawImage(img, op)
}

func drawTiled(screen, img *ebiten.Image, offset, y, ox, oy float64) {
	tileW := float64(img.Bounds().Dx())
	shift := posMod(offset, tileW)
	for x := -shift; x < worldW+tileW; x += tileW {
		drawAt(screen, img, x+ox, y+oy)
	}
}

func drawCenteredText(screen *ebiten.Image, face *text.GoTextFace, msg string, cx, cy float64, clr color.Color) {
	if face == nil {
		ebitenutil.DebugPrintAt(screen, msg, int(cx)-len(msg)*3, int(cy))
		return
	}
	w, h := text.Measure(msg, face, 0)
	op := &text.DrawOptions{}
	op.GeoM.Translate(cx-w/2, cy-h/2)
	op.ColorScale.ScaleWithColor(clr)
	text.Draw(screen, msg, face, op)
}

func drawShadowedText(screen *ebiten.Image, face *text.GoTextFace, msg string, cx, cy float64, clr color.Color) {
	if face == nil {
		ebitenutil.DebugPrintAt(screen, msg, int(cx)-len(msg)*3, int(cy))
		return
	}
	if isMobileBrowser() {
		drawCenteredText(screen, face, msg, cx, cy, clr)
		return
	}
	_, _, _, a := clr.RGBA()
	shadowA := uint8((uint32(150) * a) / 65535)
	if shadowA > 4 {
		drawCenteredText(screen, face, msg, cx+1.3, cy+1.6, straightRGBA(10, 6, 4, shadowA))
	}
	drawCenteredText(screen, face, msg, cx, cy, clr)
}

func drawPillBadge(screen *ebiten.Image, face *text.GoTextFace, msg string, cx, cy float64, bg, fg color.Color) {
	var w, h float64
	if face != nil {
		w, h = text.Measure(msg, face, 0)
	} else {
		w, h = float64(len(msg)*7), 12
	}
	bw := float32(math.Max(36, w+22))
	bh := float32(h + 14)
	bx := float32(cx) - bw/2
	by := float32(cy) - bh/2
	// 3D cast drop shadow + dark beveled frame extrusion.
	vector.DrawFilledRect(screen, bx-1, by+3, bw+4, bh+2, straightRGBA(8, 6, 10, 110), false)
	vector.DrawFilledRect(screen, bx-2, by-2, bw+4, bh+4, inkColor, false)
	vector.DrawFilledRect(screen, bx, by, bw, bh, bg, false)
	// Subtle brushed grain + upper bevel specular + lower trough shade.
	ensureUITextures()
	drawGrainOverlay(screen, uiBrushedGrain, bx, by, bw, bh, 0.22)
	vector.DrawFilledRect(screen, bx, by, bw, bh*0.44, straightRGBA(255, 250, 234, 24), false)
	vector.DrawFilledRect(screen, bx, by+bh-3, bw, 3, straightRGBA(10, 8, 12, 52), false)
	vector.StrokeLine(screen, bx, by+0.8, bx+bw, by+0.8, 1.2, straightRGBA(255, 248, 224, 90), false)
	drawShadowedText(screen, face, msg, cx, cy, fg)
}

func (g *game) drawBackground(screen *ebiten.Image, ox, oy float64) {
	// Original art pack preserves the classic static clouds + original scrolling map.
	if g.assets != nil && g.assets.artLabel() == "Original" {
		screen.Fill(color.RGBA{200, 212, 209, 255})
		if g.assets.clouds != nil {
			drawAt(screen, g.assets.clouds, ox, oy)
		}
		if g.assets.groundMap != nil {
			drawTiled(screen, g.assets.groundMap, g.groundOffset, float64(worldH-g.assets.groundMap.Bounds().Dy()), ox, oy)
			return
		}
	}
	g.drawParallaxBackground(screen, ox, oy)
}

func (g *game) drawCoin(screen *ebiten.Image, ox, oy float64) {
	// Psychedelic vanish/reappear flourish (Level 7 Original finale).
	if g.coinWarpTicks > 0 {
		t := 1.0 - float64(g.coinWarpTicks)/22.0
		wx := float32(g.coinWarpX + ox)
		wy := float32(g.coinWarpY + oy)
		a := uint8(230 * (1.0 - t))
		vector.StrokeCircle(screen, wx, wy, float32(18+78*t), float32(6*(1-0.6*t)), color.RGBA{0, 236, 236, a}, true)
		vector.StrokeCircle(screen, wx, wy, float32(10+52*t), float32(4*(1-0.6*t)), color.RGBA{255, 92, 196, a}, true)
		palette := [3]color.RGBA{
			{0, 236, 236, a},
			{255, 92, 196, a},
			{255, 232, 72, a},
		}
		for i := 0; i < 10; i++ {
			ang := float64(i)*math.Pi/5 + t*1.8
			dist := 22 + 72*t
			sx := wx + float32(math.Cos(ang)*dist)
			sy := wy + float32(math.Sin(ang)*dist)
			vector.DrawFilledCircle(screen, sx, sy, float32(6*(1-0.6*t)), palette[i%3], true)
		}
	}

	// Subtle motion trail on L4-L7 so loops and figure-8s read clearly.
	if g.level >= 4 && !g.coinCaught && g.coinAlpha > 0.25 {
		for i, pt := range g.coinTrail {
			if pt[0] == 0 && pt[1] == 0 {
				continue
			}
			ta := uint8(float32(110-i*24) * g.coinAlpha)
			tr := float32(9 - i*2)
			clr := color.RGBA{255, 230, 80, ta}
			if ((g.level-1)%7)+1 == 7 && i%2 == 1 {
				clr = color.RGBA{0, 236, 236, ta}
			}
			vector.DrawFilledCircle(screen, float32(pt[0]+ox), float32(pt[1]+oy), tr, clr, true)
		}
	}

	if g.coinAlpha <= 0.02 {
		return
	}

	x := g.coin.x + ox
	y := g.coin.y + oy
	// Twinkling sparkles on Level 7 rooster (subtle hint pre-flip, wild ring in classic mode).
	if g.isFinalLevel() && g.coinAlpha > 0.02 {
		t := float64(g.frames) * stepSec
		if g.classicFlip {
			cols := [3]color.RGBA{straightRGBA(255, 240, 80, 230), straightRGBA(0, 236, 236, 230), straightRGBA(255, 110, 200, 230)}
			for i := 0; i < 8; i++ {
				a := t*4.2 + float64(i)*math.Pi/4
				d := 42 + 12*math.Sin(t*7+float64(i))
				vector.DrawFilledCircle(screen, float32(x+math.Cos(a)*d), float32(y+math.Sin(a)*d), 3.5, cols[i%3], true)
			}
		} else {
			cols := [3]color.RGBA{straightRGBA(255, 242, 120, 215), straightRGBA(92, 242, 248, 215), straightRGBA(255, 142, 218, 205)}
			for i := 0; i < 5; i++ {
				a := t*3.1 + float64(i)*2*math.Pi/5
				d := 36 + 8*math.Sin(t*5.5+float64(i)*1.7)
				sr := float32(4.5 + 2.5*math.Sin(t*8+float64(i)*2.1))
				drawDizzyStar(screen, float32(x+math.Cos(a)*d), float32(y+math.Sin(a)*d), sr, t*1.8+float64(i), cols[i%3])
			}
		}
	}
	if g.roosterFlashTicks > 0 {
		t := float64(g.roosterFlashTicks) / 24.0
		r := float32(42 + (1-t)*24)
		alpha := uint8(220 * t)
		vector.DrawFilledCircle(screen, float32(x), float32(y), r, color.RGBA{255, 240, 80, alpha}, true)
		vector.StrokeCircle(screen, float32(x), float32(y), r+4, 4, color.RGBA{255, 255, 255, alpha}, true)
	}
	if g.assets != nil && g.assets.coin != nil {
		op := &ebiten.DrawImageOptions{}
		op.Filter = ebiten.FilterLinear
		scale := 0.45 + 0.55*float64(g.coinAlpha)
		if g.roosterFlashTicks > 0 {
			scale = 1.0 + 0.25*(float64(g.roosterFlashTicks)/24.0)
		}
		op.GeoM.Translate(-36, -36)
		sc := g.controls().spriteScale()
		op.GeoM.Scale(scale*sc, scale*sc)
		op.GeoM.Translate(x, y)
		if g.coinAlpha < 1 {
			op.ColorScale.ScaleAlpha(g.coinAlpha)
		}
		screen.DrawImage(g.assets.coinFrame(g.frames), op)
		if g.coinAlpha >= 0.5 {
			drawPillBadge(screen, g.labelFace(), strconv.Itoa(g.roosterValue()), x, y+52, roosterYellow, inkColor)
		}
		return
	}
	vector.DrawFilledCircle(screen, float32(x), float32(y), 28, roosterYellow, true)
	drawCenteredText(screen, g.labelFace(), strconv.Itoa(g.roosterValue()), x, y, inkColor)
}

func (g *game) drawHater(screen *ebiten.Image, ox, oy float64) {
	x := g.hater.x + ox
	y := g.hater.y + oy
	sc := g.goatScale
	if sc <= 0 {
		sc = 1
	}
	inClassicGiant := g.isFinalLevel() && g.classicFlip
	if inClassicGiant {
		sc = math.Max(sc, 2.25)
		pulse := math.Abs(math.Sin(float64(g.frames) * 0.14))
		fillEllipse(screen, float32(x), float32(y-36*(sc-1)+10), float32(48*sc), float32(34*sc), straightRGBA(224, 52, 46, uint8(46+30*pulse)))
		vector.StrokeCircle(screen, float32(x), float32(y-36*(sc-1)), float32(42*sc), 3.0, straightRGBA(255, 198, 72, uint8(130+70*pulse)), true)
	}
	if g.assets != nil && g.assets.hater != nil {
		// Same goat asset animated for windup (squash & telegraph) and charge (stretch, lean, speed lines).
		sx, sy, rot := sc, sc, 0.0
		animFrames := g.frames
		if g.goatMode == goatWindup {
			sx *= 0.88
			sy *= 1.12
			rot = -0.10
			// Pulsing alert cue above goat + hoof scrape dust puffs.
			pulse := float32(math.Abs(math.Sin(float64(g.frames) * 0.45)))
			drawPillBadge(screen, g.labelFace(), "!", x, y-44*sc-float64(8*pulse), terracottaColor, roosterYellow)
			vector.DrawFilledCircle(screen, float32(x+28*sc), float32(y+32), 7+4*pulse, color.RGBA{236, 212, 168, 175}, true)
		} else if g.goatMode == goatCharge {
			sx *= 1.18
			sy *= 0.88
			rot = -0.16
			animFrames = g.frames * 2 // frantic fast trot during charge
			// Fiery speed lines trailing behind the charging goat.
			for i := 0; i < 3; i++ {
				ly := float32(y - 12 + float64(i)*16)
				vector.StrokeLine(screen, float32(x+44*sc), ly, float32(x+86*sc+float64(i*10)), ly, 3, color.RGBA{255, 110, 62, 185}, true)
			}
		}

		op := &ebiten.DrawImageOptions{}
		op.Filter = ebiten.FilterLinear
		// Pivot around hooves at bottom-center (48, 72) so growing/squashing stays planted on groundY.
		op.GeoM.Translate(-48, -72)
		sc := g.controls().spriteScale()
		op.GeoM.Scale(sx*sc, sy*sc)
		op.GeoM.Rotate(rot)
		op.GeoM.Translate(x, y+36)
		screen.DrawImage(g.assets.haterFrame(animFrames), op)
		if inClassicGiant {
			drawPillBadge(screen, g.labelFace(), "JUMP! DONK!", x, y+52, terracottaColor, roosterYellow)
		}
		return
	}
	vector.DrawFilledRect(screen, float32(x-42*sc), float32(y-36*sc), float32(84*sc), float32(72*sc), terracottaColor, false)
}

func (g *game) pickPinkieFrame() *ebiten.Image {
	if g.assets == nil {
		return nil
	}
	if g.phase == phaseHit {
		return g.assets.pinkieOops
	}
	if g.curLv() == 6 {
		if g.pinkie.y < -6 || g.theme.bigAirActive || g.theme.cliffFalling {
			return g.assets.skiJumpFrame(g.frames)
		}
		return g.assets.skiDashFrame(g.groundOffset)
	}
	if g.celebrateTicks > 0 {
		return g.assets.levelJumpFrame(g.level, g.frames*2)
	}
	return g.assets.levelDashFrame(g.level, g.groundOffset)
}

func (g *game) drawClockBadge(screen *ebiten.Image, cx, cy float64) {
	dur := g.levelDuration()
	rem := dur - g.seconds
	if rem < 0 {
		rem = 0
	}
	frac := float64(g.seconds) / float64(dur)
	if frac > 1 {
		frac = 1
	}
	r := float32(22)
	cxF, cyF := float32(cx), float32(cy)
	dialBg := creamColor
	if rem >= 1 && rem <= 5 {
		pulse := float32(math.Abs(math.Sin(float64(g.frames) * 0.24)))
		r = 22 + 7*pulse
		dialBg = color.RGBA{255, 224, 214, 255}
		haloAlpha := uint8(90 + 110*pulse)
		vector.DrawFilledCircle(screen, cxF, cyF, r+10, color.RGBA{232, 68, 48, haloAlpha}, true)
	}
	vector.DrawFilledCircle(screen, cxF, cyF, r+3, inkColor, true)
	vector.DrawFilledCircle(screen, cxF, cyF, r, dialBg, true)
	// Clock sweep hand
	ang := -math.Pi/2 + frac*2*math.Pi
	hx := cxF + float32(math.Cos(ang))*(r-4)
	hy := cyF + float32(math.Sin(ang))*(r-4)
	vector.StrokeLine(screen, cxF, cyF, hx, hy, 2.5, terracottaColor, true)
	// Remaining seconds inside dial
	numClr := inkColor
	if rem <= 5 {
		numClr = terracottaColor
	}
	drawCenteredText(screen, g.labelFace(), strconv.Itoa(rem), cx, cy, numClr)
}

func (g *game) drawPinkie(screen *ebiten.Image, ox, oy float64) {
	px, py := g.pinkiePos()
	x := px + ox
	y := py + oy
	if frame := g.pickPinkieFrame(); frame != nil {
		op := &ebiten.DrawImageOptions{}
		op.Filter = ebiten.FilterLinear
		// Pivot squash-and-stretch around Pinkie's feet.
		op.GeoM.Translate(-53, -96)
		sc := g.controls().spriteScale()
		op.GeoM.Scale(g.scaleX*sc, g.scaleY*sc)
		if g.curLv() == 6 && g.phase != phaseHit {
			op.GeoM.Rotate(g.theme.skiPitch)
		} else if g.pinkie.y < 0 && g.celebrateTicks == 0 && g.phase != phaseHit {
			tilt := math.Max(-0.22, math.Min(0.18, g.pinkie.vy*0.00028))
			op.GeoM.Rotate(tilt)
		}
		op.GeoM.Translate(x, y+48)
		screen.DrawImage(frame, op)
		g.drawClockBadge(screen, x, y-78)
		return
	}
	pCol := color.RGBA{255, 102, 179, 255}
	if g.phase == phaseHit {
		pCol = color.RGBA{255, 153, 170, 255}
	}
	vector.DrawFilledRect(screen, float32(x-36), float32(y-36), 72, 72, pCol, false)
	g.drawClockBadge(screen, x, y-56)
}

func (g *game) labelFace() *text.GoTextFace {
	if g.fonts == nil {
		return nil
	}
	return g.fonts.label
}

func (g *game) drawHud(screen *ebiten.Image) {
	type stat struct {
		label string
		value string
		clr   color.Color
	}
	stats := [5]stat{
		{"SCORE", strconv.Itoa(g.score), mossColor},
		{"HIGH", strconv.Itoa(g.highScore), inkColor},
		{"LEVEL", fmt.Sprintf("%d/10", g.level), inkColor},
		{"LIVES", strconv.Itoa(g.lives), terracottaColor},
		{"ROOSTER", fmt.Sprintf("+%d", g.roosterValue()), mossColor},
	}

	if g.assets != nil && g.assets.scoreboard != nil {
		b := g.assets.scoreboard.Bounds()
		boardW, boardH := float64(b.Dx()), float64(b.Dy())
		bx := (float64(worldW) - boardW) / 2
		by := 8.0
		drawAt(screen, g.assets.scoreboard, bx, by)

		var lblFace, valFace *text.GoTextFace
		if g.fonts != nil {
			lblFace = g.fonts.hudLabel
			valFace = g.fonts.hudValue
		}
		for i, st := range stats {
			cx := bx + slotCenters[i]*boardW
			drawCenteredText(screen, lblFace, st.label, cx, by+boardH*0.36, inkColor)
			drawCenteredText(screen, valFace, st.value, cx, by+boardH*0.61, st.clr)
		}
	} else {
		msg := fmt.Sprintf("Score: %d  High: %d  Level: %d/10  Lives: %d  Rooster: +%d",
			g.score, g.highScore, g.level, g.lives, g.roosterValue())
		drawPillBadge(screen, g.labelFace(), msg, worldW/2, 32, creamColor, inkColor)
	}

	var badgeFace *text.GoTextFace
	if g.fonts != nil {
		badgeFace = g.fonts.hudLabel
	}
	g.controls().drawHudChrome(g, screen, badgeFace)

	// Top-left sticker collection card by type (+ dedicated golden object row).
	if !g.classicFlip && (g.phase == phasePlaying || g.phase == phaseIntro || g.phase == phaseLevelClear) {
		g.drawCollectionHud(screen, badgeFace)
	}
	// Vertical Power Duration Meter (+ Logarithmic Speed Meter on L1-L6) on the left.
	if g.phase == phasePlaying || g.phase == phaseIntro || g.phase == phaseLevelClear || g.phase == phaseHit {
		g.drawPowerMeter(screen)
		if !g.isFinalLevel() {
			g.drawSpeedMeter(screen)
		}
	}

	// Non-blocking level theme banner for Levels 2-6 right after advancing.
	if g.phase == phasePlaying && g.levelBannerTicks > 0 && !g.isFinalLevel() {
		names := [7]string{
			"FARMYARD FOLK",
			"TWILIGHT SYNTH · GOLD COMBOS",
			"GOLD RUSH CANYON · +1 HEARTS",
			"ROARING RAGTIME · PIANO SPRINGS!",
			"MOUNTAIN FIDDLE · ZEN BELL!",
			"ALPINE POLKA · SKI RAMPS + APEX DOUBLE-JUMP!",
			"PSYCHEDELIC CLASSIC",
		}
		nm := names[(g.level-1)%7]
		alpha := 1.0
		if g.levelBannerTicks < 30 {
			alpha = float64(g.levelBannerTicks) / 30.0
		}
		bannerTxt := fmt.Sprintf("LEVEL %d / 10  ·  %s", g.level, nm)
		bw, bh := float32(520), float32(34)
		if lf := g.labelFace(); lf != nil {
			tw, _ := text.Measure(bannerTxt, lf, 0)
			if fit := float32(tw) + 44; fit > bw {
				bw = fit
			}
		}
		bx, by := float32(worldW/2)-bw/2, float32(142)-bh/2
		vector.DrawFilledRect(screen, bx-2, by-2, bw+4, bh+4, straightRGBA(232, 198, 108, uint8(230*alpha)), false)
		vector.DrawFilledRect(screen, bx, by, bw, bh, straightRGBA(26, 20, 18, uint8(226*alpha)), false)
		drawCenteredText(screen, g.labelFace(), bannerTxt, worldW/2, 142, straightRGBA(252, 240, 202, uint8(255*alpha)))
	}

	// Brief non-blocking banner when the Giant Bottom Goat donks Donkey out of the L7 orchestra.
	if g.phase == phasePlaying && g.donkBannerTicks > 0 {
		alpha := 1.0
		if g.donkBannerTicks < 24 {
			alpha = float64(g.donkBannerTicks) / 24.0
		}
		const dw, dh = float32(560), float32(36)
		dx, dy := float32(worldW/2)-dw/2, float32(146)-dh/2
		vector.DrawFilledRect(screen, dx-2.5, dy-2.5, dw+5, dh+5, straightRGBA(244, 198, 92, uint8(242*alpha)), false)
		vector.DrawFilledRect(screen, dx, dy, dw, dh, straightRGBA(72, 18, 22, uint8(242*alpha)), false)
		drawCenteredText(screen, g.labelFace(), "DONKED OUT OF ORCHESTRA! POWER LOST!", worldW/2, 146, straightRGBA(255, 240, 206, uint8(255*alpha)))
	}

	// Brief, non-blocking Level 7 Sparkle Rooster hint pill.
	if g.isFinalLevel() && g.phase == phasePlaying && g.l7HintTicks > 0 && !g.classicFlip {
		alpha := 1.0
		elapsed := 300 - g.l7HintTicks
		if elapsed < 18 {
			alpha = float64(elapsed) / 18.0
		} else if g.l7HintTicks < 36 {
			alpha = float64(g.l7HintTicks) / 36.0
		}
		t := float64(g.frames) * stepSec
		pulse := 0.5 + 0.5*math.Sin(t*6)
		const hw, hh = float32(656), float32(34)
		hx, hy := float32(worldW/2)-hw/2, float32(146)-hh/2
		bd := straightRGBA(uint8(100+145*pulse), uint8(218+24*(1-pulse)), uint8(240-110*pulse), uint8(240*alpha))
		bg := straightRGBA(30, 20, 44, uint8(232*alpha))
		fg := straightRGBA(252, 246, 224, uint8(255*alpha))
		vector.DrawFilledRect(screen, hx-2.5, hy-2.5, hw+5, hh+5, bd, false)
		vector.DrawFilledRect(screen, hx, hy, hw, hh, bg, false)
		starC1 := straightRGBA(255, 236, 98, uint8(240*alpha))
		starC2 := straightRGBA(92, 242, 248, uint8(240*alpha))
		drawDizzyStar(screen, hx+20, 146, float32(7+2*pulse), t*2.4, starC1)
		drawDizzyStar(screen, hx+hw-20, 146, float32(7+2*(1-pulse)), -t*2.4, starC2)
		drawCenteredText(screen, g.labelFace(), "HINT: CATCH THE SPARKLE ROOSTER FOR SOMETHING SPECIAL...", worldW/2, 146, fg)
	}

	// Exaggerated arcade countdown during the final 5 seconds of a level.
	if g.phase == phasePlaying {
		if rem := g.levelDuration() - g.seconds; rem >= 1 && rem <= 5 && g.fonts != nil && g.fonts.title != nil {
			sub := float64(g.frames%60) / 60.0
			urgency := float64(6 - rem) // 1 on "5" .. 5 on "1"
			peaks := [5]float64{5.0, 6.4, 8.2, 10.5, 14.5}
			peak := peaks[5-rem] // final "1" bursts out of the scene

			var scale float64
			if sub < 0.14 {
				// Fast elastic punch-in overshoot.
				p := sub / 0.14
				scale = peak * (0.45 + 0.65*math.Sin(p*math.Pi*0.62))
			} else {
				// Smoothly settle down across the rest of the second.
				p := (sub - 0.14) / 0.86
				scale = peak * (1.0 - 0.48*p)
			}

			sign := 1.0
			if rem%2 == 0 {
				sign = -1.0
			}
			rot := sign * (0.14 + 0.025*urgency) * (1.0 - sub) * math.Cos(sub*math.Pi*3.0)
			cx := float64(worldW) / 2
			cy := float64(worldH) * 0.36

			// Expanding shockwave ring and starburst dots for strong visual punch.
			ringR := float32(48 + 180*sub)
			ringA := uint8(210 * (1 - sub))
			ringClr := color.RGBA{255, 216, 64, ringA}
			if rem <= 2 {
				ringClr = color.RGBA{255, 72, 48, ringA}
			}
			vector.StrokeCircle(screen, float32(cx), float32(cy), ringR, float32(10*(1-0.65*sub)), ringClr, true)
			if sub < 0.55 {
				bp := sub / 0.55
				ba := uint8(230 * (1 - bp))
				bDist := 70 + 165*bp
				for i := 0; i < 8; i++ {
					ang := float64(i)*math.Pi/4 + sign*bp*0.35
					bx := float32(cx + math.Cos(ang)*bDist)
					by := float32(cy + math.Sin(ang)*bDist)
					bc := color.RGBA{255, 232, 82, ba}
					if i%2 == 1 {
						bc = color.RGBA{255, 92, 56, ba}
					}
					vector.DrawFilledCircle(screen, bx, by, float32(12*(1-0.55*bp)), bc, true)
				}
			}

			msg := strconv.Itoa(rem)
			w, h := text.Measure(msg, g.fonts.title, 0)
			alpha := uint8(255 - 160*sub)
			fillClr := color.RGBA{255, 224, 62, alpha}
			if rem <= 2 {
				fillClr = color.RGBA{255, 78, 48, alpha}
			}

			// Chunky dark-ink outline behind the giant digit so it pops over any sky/clouds.
			for i := 0; i < 8; i++ {
				ang := float64(i) * math.Pi / 4
				oop := &text.DrawOptions{}
				oop.GeoM.Translate(-w/2, -h/2)
				oop.GeoM.Scale(scale, scale)
				oop.GeoM.Rotate(rot)
				oop.GeoM.Translate(cx+math.Cos(ang)*8, cy+math.Sin(ang)*8)
				oop.ColorScale.ScaleWithColor(color.RGBA{inkColor.R, inkColor.G, inkColor.B, alpha})
				text.Draw(screen, msg, g.fonts.title, oop)
			}

			op := &text.DrawOptions{}
			op.GeoM.Translate(-w/2, -h/2)
			sc := g.controls().spriteScale()
			op.GeoM.Scale(scale*sc, scale*sc)
			op.GeoM.Rotate(rot)
			op.GeoM.Translate(cx, cy)
			op.ColorScale.ScaleWithColor(fillClr)
			text.Draw(screen, msg, g.fonts.title, op)
		}
	}
}

func (g *game) overlayMessage() (string, string) {
	switch g.phase {
	case phaseTitle:
		return g.controls().titlePrompt()
	case phaseIntro:
		return "YOU GOT 30s!", "Get them roosters — look out for goats!"
	case phaseLevelClear:
		return fmt.Sprintf("LEVEL %d CLEAR!", g.level), "Keep gettin' them roosters!"
	case phaseHit:
		return "Ouch!", ""
	case phaseGameOver:
		_, sub := g.controls().titlePrompt()
		if g.controls().isMobile() {
			sub = "Tap the Screen to Play Again"
		}
		return fmt.Sprintf("Game Over — Score %d", g.score), sub
	default:
		return "", ""
	}
}

func (g *game) drawBigDonkeyCutscene(screen *ebiten.Image) {
	if g.assets == nil || g.assets.pinkieJump == nil {
		return
	}
	frame := g.assets.levelJumpFrame(g.level, g.frames)
	if frame == nil {
		frame = g.assets.jumpFrame(g.frames)
	}
	if frame == nil {
		return
	}
	b := frame.Bounds()
	fw, fh := float64(b.Dx()), float64(b.Dy())
	t := float64(g.frames) * stepSec

	var progress float64
	if g.phase == phaseIntro {
		progress = 1 - float64(g.phaseTimer)/float64(introTicks)
	} else {
		progress = 1 - float64(g.phaseTimer)/float64(levelClearTicks)
	}
	pop := math.Min(1, progress*5)

	cx := float64(worldW) / 2
	cy := float64(worldH) * 0.43
	scale := 4.7 + 0.65*math.Abs(math.Sin(t*8))
	rot := 0.0

	if g.phase == phaseIntro {
		// Opening poke-out: surges toward camera with goofy rock.
		scale = (2.1 + 3.3*pop) + 0.32*math.Sin(t*12)
		rot = 0.14 * math.Sin(t*7)
	} else {
		// Unique celebration animation per level.
		switch g.level % 4 {
		case 1:
			// Zoom-bounce & wink rock
			scale = 4.7*pop + 0.75*math.Sin(t*11)
			rot = 0.20 * math.Sin(t*6)
		case 2:
			// Figure-8 victory wobble & ear stretch
			cx += 140 * math.Sin(t*4)
			cy += 42 * math.Sin(t*8)
			rot = 0.28 * math.Sin(t*9)
			scale = 4.9 * pop
		case 3:
			// Peekaboo slide-up from bottom of screen
			slide := math.Min(1, progress*2.8)
			cy = float64(worldH) - slide*(float64(worldH)*0.57)
			scale = 5.3
			rot = 0.10 * math.Sin(t*10)
		default:
			// Rapid happy bobble
			cy += 38 * math.Abs(math.Sin(t*10))
			scale = 5.1*pop + 0.42*math.Sin(t*16)
			rot = 0.16 * math.Sin(t*12)
		}
	}

	// Warm radial spotlight behind the giant donkey.
	vector.DrawFilledCircle(screen, float32(cx), float32(cy), 255, color.RGBA{255, 226, 110, 42}, true)
	vector.DrawFilledCircle(screen, float32(cx), float32(cy), 195, color.RGBA{255, 240, 175, 58}, true)

	// Celebratory starburst dots behind the donkey head.
	for i := 0; i < 14; i++ {
		ang := float64(i)*math.Pi/7 + t*2.2
		dist := 210 + 52*math.Sin(t*6+float64(i))
		sx := float32(cx + math.Cos(ang)*dist)
		sy := float32(cy + math.Sin(ang)*dist)
		clr := roosterYellow
		if i%2 == 1 {
			clr = creamColor
		}
		vector.DrawFilledCircle(screen, sx, sy, 11+float32(3.5*math.Sin(t*8+float64(i))), clr, true)
	}

	// Soft stage drop shadow behind the large donkey.
	sop := &ebiten.DrawImageOptions{}
	sop.Filter = ebiten.FilterLinear
	sop.ColorScale.Scale(0, 0, 0, 0.35)
	sop.GeoM.Translate(-fw/2, -fh/2)
	sop.GeoM.Scale(scale, scale)
	sop.GeoM.Rotate(rot)
	sop.GeoM.Translate(cx+10, cy+14)
	screen.DrawImage(frame, sop)

	op := &ebiten.DrawImageOptions{}
	op.Filter = ebiten.FilterLinear
	op.GeoM.Translate(-fw/2, -fh/2)
	op.GeoM.Scale(scale, scale)
	op.GeoM.Rotate(rot)
	op.GeoM.Translate(cx, cy)
	screen.DrawImage(frame, op)
}

func (g *game) drawCollectionHud(screen *ebiten.Image, face *text.GoTextFace) {
	numFace := face
	if g.fonts != nil && g.fonts.subtitle != nil {
		numFace = g.fonts.subtitle
	}
	items := [4]struct {
		kind  string
		count int
		clr   color.Color
	}{
		{"sign", g.roundSigns, creamColor},
		{"person", g.roundPeople, creamColor},
		{"object", g.roundObjects, creamColor},
		{"gold", g.roundGoldenCount, roosterYellow},
	}
	x0 := 34.0
	colStep := 112.0
	if g.controls().isMobile() {
		x0 = 160.0
		colStep = 104.0
	}
	count := 4
	if g.curLv() < 2 {
		count = 3 // Hide unattainable gold-star row on Level 1
	}
	for i := 0; i < count; i++ {
		it := items[i]
		col, row := i%2, i/2
		cx := x0 + float64(col)*colStep
		cy := 34.0 + float64(row)*56.0
		drawTallyIcon(screen, g, it.kind, cx, cy)
		drawCenteredText(screen, numFace, fmt.Sprintf("%d", it.count), cx+40, cy, it.clr)
	}
}

func (g *game) drawLevel1Intro(screen *ebiten.Image) {
	var face, subFace, titleFace *text.GoTextFace
	if g.fonts != nil {
		face = g.fonts.label
		subFace = g.fonts.subtitle
		titleFace = g.fonts.title
	}
	elapsed := l1IntroDurTicks - g.phaseTimer
	if elapsed < 0 {
		elapsed = 0
	} else if elapsed >= l1IntroDurTicks {
		elapsed = l1IntroDurTicks - 1
	}
	ivory := color.RGBA{250, 238, 204, 248}
	gold := color.RGBA{240, 206, 126, 245}

	if elapsed < l1IntroZoomTicks {
		step := elapsed / l1IntroStepTicks
		stepProg := float64(elapsed%l1IntroStepTicks) / float64(l1IntroStepTicks)
		var rx0, ry0, rx1, ry1 float32
		var focusX, focusY, peakZoom, cardY float64
		var cardTitle, cardBody string
		borderClr := gold
		switch step {
		case 0:
			rx0, ry0, rx1, ry1 = 82, 476, 244, 690
			focusX, focusY, peakZoom, cardY = 164, 582, 1.34, 248
			cardTitle = "1 / 4  ·  LEAP & DOUBLE-JUMP"
			cardBody = "SPACE TO JUMP  ·  DOUBLE-JUMP MID-AIR  ·  SURVIVE THE 30s CLOCK"
			if g.controls().isMobile() {
				cardBody = "TAP RIGHT TO JUMP  ·  DOUBLE-JUMP MID-AIR  ·  SURVIVE THE 30s CLOCK"
			}
		case 1:
			rx0, ry0, rx1, ry1 = 596, 286, 1064, 684
			focusX, focusY, peakZoom, cardY = 830, 485, 1.28, 176
			cardTitle = "2 / 4  ·  CATCH ROOSTERS · DODGE GOATS"
			cardBody = "BUILD ROOSTER STREAKS FOR BIG POINTS  ·  JUMP OVER GOATS"
			// Non-mutating animated preview Rooster & Goat inside the spotlight window.
			if g.assets != nil && g.assets.coin != nil {
				if cf := g.assets.coinFrame(g.frames); cf != nil {
					op := &ebiten.DrawImageOptions{}
					op.Filter = ebiten.FilterLinear
					op.GeoM.Translate(-36, -36)
					op.GeoM.Translate(735, 385)
					g.introBuf.DrawImage(cf, op)
					drawPillBadge(g.introBuf, face, "5", 735, 437, roosterYellow, inkColor)
				}
			}
			if g.assets != nil && g.assets.hater != nil {
				if hf := g.assets.haterFrame(g.frames); hf != nil {
					op := &ebiten.DrawImageOptions{}
					op.Filter = ebiten.FilterLinear
					op.GeoM.Translate(-48, -72)
					op.GeoM.Translate(935, 650)
					g.introBuf.DrawImage(hf, op)
					drawPillBadge(g.introBuf, face, "1", 935, 666, terracottaColor, color.White)
				}
			}
		case 2:
			rx0, ry0, rx1, ry1 = 360, 290, 920, 640
			focusX, focusY, peakZoom, cardY = 640, 465, 1.24, 176
			cardTitle = "3 / 4  ·  COLLECT SIGNS & PROPS"
			if g.controls().isMobile() {
				cardBody = "TAP GLOWING SIGNS & PROPS DIRECTLY TO COLLECT TROPHIES"
			} else {
				cardBody = "PRESS THE LETTER KEY ON FLIPPED SIGNS & PROPS FOR TROPHIES"
			}
			// Preview wooden sign & glowing prop inside spotlight window
			if g.assets != nil {
				drawTallyIcon(g.introBuf, g, "sign", 525, 490)
				drawTallyIcon(g.introBuf, g, "object", 755, 490)
			}
			if g.controls().isMobile() {
				t := float64(g.frames) * stepSec
				pr := float32(28 + 14*math.Abs(math.Sin(t*4)))
				vector.StrokeCircle(g.introBuf, 525, 490, pr, 3.0, roosterYellow, true)
				vector.StrokeCircle(g.introBuf, 755, 490, pr, 3.0, roosterYellow, true)
				drawPillBadge(g.introBuf, face, "TAP!", 525, 434, color.RGBA{46, 62, 42, 240}, roosterYellow)
				drawPillBadge(g.introBuf, face, "TAP!", 755, 434, color.RGBA{46, 62, 42, 240}, roosterYellow)
			} else {
				vector.DrawFilledCircle(g.introBuf, 525, 434, 20, inkColor, true)
				vector.DrawFilledCircle(g.introBuf, 525, 434, 17, color.White, true)
				drawCenteredText(g.introBuf, face, "K", 525, 434, inkColor)
				vector.DrawFilledCircle(g.introBuf, 755, 434, 20, inkColor, true)
				vector.DrawFilledCircle(g.introBuf, 755, 434, 17, color.White, true)
				drawCenteredText(g.introBuf, face, "R", 755, 434, inkColor)
			}
		default:
			rx0, ry0, rx1, ry1 = 4, 130, 290, 578
			focusX, focusY, peakZoom, cardY = 180, 350, 1.24, 340
			cardTitle = "4 / 4  ·  POWER ORBS & POWER METER"
			cardBody = "CATCH POWER ORBS TO BONK GOATS  ·  WATCH YOUR POWER METER!"
			if orbImg := powerOrbImage(g, powerShield); orbImg != nil {
				drawImageFit(g.introBuf, orbImg, 186, 336, 64, 1, false)
			} else {
				vector.DrawFilledCircle(g.introBuf, 186, 336, 28, powerDefs[powerShield].core, true)
				g.drawPowerSymbol(g.introBuf, powerShield, 186, 336, 22)
			}
			drawPillBadge(g.introBuf, face, "POWER ORB", 186, 382, color.RGBA{46, 62, 42, 240}, roosterYellow)
		}

		// 4-rectangle dark cutout mask dims everything outside the focused element.
		dim := straightRGBA(12, 10, 20, 178)
		if ry0 > 0 {
			vector.DrawFilledRect(g.introBuf, 0, 0, worldW, ry0, dim, false)
		}
		if ry1 < worldH {
			vector.DrawFilledRect(g.introBuf, 0, ry1, worldW, worldH-ry1, dim, false)
		}
		if rx0 > 0 {
			vector.DrawFilledRect(g.introBuf, 0, ry0, rx0, ry1-ry0, dim, false)
		}
		if rx1 < worldW {
			vector.DrawFilledRect(g.introBuf, rx1, ry0, worldW-rx1, ry1-ry0, dim, false)
		}
		pulse := float32(math.Sin(float64(elapsed)*0.18) * 3.0)
		vector.StrokeRect(g.introBuf, rx0-pulse, ry0-pulse, (rx1-rx0)+pulse*2, (ry1-ry0)+pulse*2, 4.0, borderClr, false)
		vector.StrokeRect(g.introBuf, rx0-pulse-4, ry0-pulse-4, (rx1-rx0)+pulse*2+8, (ry1-ry0)+pulse*2+8, 1.8, ivory, false)

		bell := math.Sin(stepProg * math.Pi)
		zoom := 1.0 + (peakZoom-1.0)*bell
		halfW := (worldW * 0.5) / zoom
		halfH := (worldH * 0.5) / zoom
		camX := math.Max(halfW, math.Min(worldW-halfW, focusX))
		camY := math.Max(halfH, math.Min(worldH-halfH, focusY))
		op := &ebiten.DrawImageOptions{}
		op.Filter = ebiten.FilterLinear
		op.GeoM.Translate(-camX, -camY)
		op.GeoM.Scale(zoom, zoom)
		op.GeoM.Translate(worldW*0.5, worldH*0.5)
		screen.DrawImage(g.introBuf, op)

		cw, ch := float32(680), float32(84)
		cx, cy := float32(worldW/2)-cw/2, float32(cardY)-ch/2
		vector.DrawFilledRect(screen, cx-3, cy-3, cw+6, ch+6, borderClr, false)
		vector.DrawFilledRect(screen, cx, cy, cw, ch, color.RGBA{26, 20, 16, 244}, false)
		drawCenteredText(screen, subFace, cardTitle, worldW/2, cardY-16, ivory)
		drawCenteredText(screen, face, cardBody, worldW/2, cardY+18, gold)
		drawRoundedPill(screen, face, "SPACE / TAP TO SKIP", worldW/2, 686, 224, 28, color.RGBA{26, 20, 16, 232}, gold, ivory)
		return
	}

	// Clean 3-2-1 countdown (ticks 320..439, 40 frames each) at 1.0x scale.
	screen.DrawImage(g.introBuf, nil)
	vector.DrawFilledRect(screen, 0, 0, worldW, worldH, straightRGBA(14, 12, 22, 138), false)
	num := 3 - (elapsed-l1IntroZoomTicks)/40
	if num < 1 {
		num = 1
	}
	sub := float64((elapsed-l1IntroZoomTicks)%40) / 40.0
	ringR := float32(58 + sub*48)
	ringA := uint8((1.0 - sub) * 215)
	vector.StrokeCircle(screen, worldW/2, 290, ringR, 4.0, straightRGBA(248, 232, 188, ringA), true)
	vector.DrawFilledCircle(screen, worldW/2, 290, 60, color.RGBA{38, 28, 22, 244}, true)
	vector.StrokeCircle(screen, worldW/2, 290, 60, 3.8, gold, true)
	numFace := titleFace
	if numFace == nil {
		if subFace != nil {
			numFace = subFace
		} else {
			numFace = face
		}
	}
	drawCenteredText(screen, numFace, fmt.Sprintf("%d", num), worldW/2, 290, ivory)
	drawRoundedPill(screen, face, "GET THEM ROOSTERS!", worldW/2, 380, 260, 32, color.RGBA{28, 22, 16, 240}, gold, ivory)
}

func (g *game) drawLevelMiniIntro(screen *ebiten.Image) {
	var face, subFace *text.GoTextFace
	if g.fonts != nil {
		face = g.fonts.label
		subFace = g.fonts.subtitle
	}
	screen.DrawImage(g.introBuf, nil)
	vector.DrawFilledRect(screen, 0, 0, worldW, worldH, straightRGBA(14, 12, 24, 168), false)
	t := float64(g.frames) * stepSec
	cx, cy := float32(worldW*0.5), float32(worldH*0.44)
	cw, ch := float32(720), float32(290)
	bx, by := cx-cw*0.5, cy-ch*0.5
	borderClr := color.RGBA{244, 212, 120, 245}
	if g.level == 3 {
		borderClr = color.RGBA{240, 82, 104, 245}
	}
	vector.DrawFilledRect(screen, bx-3, by-3, cw+6, ch+6, borderClr, false)
	vector.DrawFilledRect(screen, bx, by, cw, ch, color.RGBA{26, 20, 18, 244}, false)

	if g.level == 2 {
		drawCenteredText(screen, subFace, "NEW IN LEVEL 2  ·  GOLDEN COMBO TROPHIES!", float64(cx), float64(by+42), color.RGBA{255, 232, 92, 255})
		// Animated glowing golden prop + desktop 2-letter vs mobile 2x tap preview
		pulse := float32(0.8 + 0.2*math.Sin(t*5.5))
		vector.DrawFilledCircle(screen, cx, cy-4, 58*pulse, straightRGBA(255, 224, 48, 72), true)
		drawTallyIcon(screen, g, "gold", float64(cx), float64(cy-4))
		if g.controls().isMobile() {
			drawPillBadge(screen, face, "2x", float64(cx), float64(cy-64), color.RGBA{28, 22, 10, 244}, color.RGBA{255, 232, 72, 255})
			r1 := float32(34 + 22*posMod(t*1.8, 1.0))
			r2 := float32(34 + 22*posMod(t*1.8+0.45, 1.0))
			vector.StrokeCircle(screen, cx, cy-4, r1, 2.5, straightRGBA(255, 232, 72, 190), true)
			vector.StrokeCircle(screen, cx, cy-4, r2, 2.5, straightRGBA(112, 236, 128, 165), true)
			drawCenteredText(screen, face, "CATCH ROOSTERS TO UNLOCK GOLD PROPS  ·  TAP THEM TWICE QUICKLY!", float64(cx), float64(by+ch-58), color.RGBA{252, 242, 214, 255})
		} else {
			vector.DrawFilledRect(screen, cx-44, cy-82, 88, 34, color.RGBA{255, 224, 48, 220}, false)
			vector.DrawFilledRect(screen, cx-42, cy-80, 84, 30, color.RGBA{28, 22, 10, 245}, false)
			drawCenteredText(screen, subFace, "A  B", float64(cx), float64(cy-65), color.RGBA{255, 232, 72, 255})
			drawCenteredText(screen, face, "CATCH ROOSTERS TO UNLOCK GOLD PROPS  ·  TYPE BOTH LETTERS IN ORDER!", float64(cx), float64(by+ch-58), color.RGBA{252, 242, 214, 255})
		}
	} else {
		drawCenteredText(screen, subFace, "NEW IN LEVEL 3  ·  EXTRA-LIFE HEARTS!", float64(cx), float64(by+42), color.RGBA{255, 128, 146, 255})
		pulse := float32(1.0 + 0.08*math.Sin(t*6.0))
		drawHeart(screen, cx, cy-2, 34*pulse, inkColor)
		drawHeart(screen, cx, cy-2, 30*pulse, color.RGBA{232, 40, 72, 255})
		drawHeart(screen, cx-2, cy-4, 20*pulse, color.RGBA{255, 92, 118, 255})
		if g.controls().isMobile() {
			drawPillBadge(screen, face, "3x", float64(cx), float64(cy-66), color.RGBA{30, 16, 22, 244}, color.RGBA{255, 236, 120, 255})
			for k := 0; k < 3; k++ {
				rr := float32(34 + 24*posMod(t*2.0+float64(k)*0.33, 1.0))
				vector.StrokeCircle(screen, cx, cy-2, rr, 2.2, straightRGBA(255, 128, 146, 165), true)
			}
			drawCenteredText(screen, face, "TAP THE SHIMMERING HEART 3 TIMES WHILE OPEN FOR +1 LIFE!", float64(cx), float64(by+ch-58), color.RGBA{252, 242, 214, 255})
		} else {
			vector.DrawFilledRect(screen, cx-52, cy-84, 104, 34, color.RGBA{232, 40, 72, 235}, false)
			vector.DrawFilledRect(screen, cx-50, cy-82, 100, 30, color.RGBA{30, 16, 22, 245}, false)
			drawCenteredText(screen, subFace, "X  Y  Z", float64(cx), float64(cy-67), color.RGBA{255, 236, 120, 255})
			drawCenteredText(screen, face, "TYPE ALL 3 LETTERS BEFORE THE HEART FLIPS SHUT FOR +1 LIFE!", float64(cx), float64(by+ch-58), color.RGBA{252, 242, 214, 255})
		}
	}
	drawRoundedPill(screen, face, "SPACE / TAP TO START", float64(cx), float64(by+ch+34), 240, 30, color.RGBA{26, 20, 16, 236}, borderClr, color.RGBA{252, 242, 214, 255})
}

func (g *game) drawPackLoadingModal(screen *ebiten.Image) {
	vector.DrawFilledRect(screen, 0, 0, worldW, worldH, straightRGBA(14, 20, 18, 210), false)
	const (
		bw = float32(480)
		bh = float32(148)
	)
	bx := float32(worldW/2) - bw/2
	by := float32(worldH/2) - bh/2
	vector.DrawFilledRect(screen, bx-3, by-3, bw+6, bh+6, roosterYellow, false)
	vector.DrawFilledRect(screen, bx, by, bw, bh, color.RGBA{24, 30, 28, 250}, false)
	var titleF, hudF *text.GoTextFace
	if g.fonts != nil {
		titleF = g.fonts.subtitle
		hudF = g.fonts.hudLabel
	}
	drawCenteredText(screen, titleF, fmt.Sprintf("LOADING LEVEL %d...", g.pendingPackLevel), worldW/2, float64(by)+56, roosterYellow)
	drawCenteredText(screen, hudF, "STREAMING ASSETS — JUST A MOMENT", worldW/2, float64(by)+102, creamColor)
}

func (g *game) drawOverlay(screen *ebiten.Image) {
	if g.phase == phaseLevelTally {
		g.drawLevelTallyOverlay(screen)
		return
	}
	title, subtitle := g.overlayMessage()
	if title == "" {
		return
	}
	vector.DrawFilledRect(screen, 0, 0, worldW, worldH, color.RGBA{20, 26, 24, 175}, false)

	titleY := float64(worldH)/2 - 20
	if g.phase == phaseTitle && g.assets != nil && g.assets.logo != nil {
		b := g.assets.logo.Bounds()
		drawAt(screen, g.assets.logo, float64(worldW-b.Dx())/2, 148)
		titleY = 148 + float64(b.Dy()) + 52
	}
	if g.phase == phaseIntro || g.phase == phaseLevelClear {
		g.drawBigDonkeyCutscene(screen)
		titleY = float64(worldH) - 140
	}

	var titleFace, subFace *text.GoTextFace
	if g.fonts != nil {
		titleFace = g.fonts.title
		subFace = g.fonts.subtitle
	}
	if g.phase == phaseTitle {
		for _, off := range [][2]float64{{-3, -3}, {3, -3}, {-3, 3}, {3, 3}, {0, 5}} {
			drawCenteredText(screen, titleFace, title, worldW/2+off[0], titleY+off[1], inkColor)
		}
		drawCenteredText(screen, titleFace, title, worldW/2+2, titleY+3, color.RGBA{214, 96, 24, 255})
		drawCenteredText(screen, titleFace, title, worldW/2, titleY, roosterYellow)
	} else {
		drawCenteredText(screen, titleFace, title, worldW/2, titleY, creamColor)
	}
	if subtitle != "" {
		drawCenteredText(screen, subFace, subtitle, worldW/2, titleY+52, roosterYellow)
	}
	if g.phase == phaseTitle {
		ver := fmt.Sprintf("v%s", currentReleaseID())
		if g.controls().isMobile() {
			ver += " · MOBILE"
		}
		var vf *text.GoTextFace
		if g.fonts != nil {
			vf = g.fonts.hudLabel
		}
		if vf != nil {
			vw, _ := text.Measure(ver, vf, 0)
			drawCenteredText(screen, vf, ver, float64(worldW)-vw*0.5-18, float64(worldH)-18, straightRGBA(230, 224, 200, 175))
		}
	}
}
