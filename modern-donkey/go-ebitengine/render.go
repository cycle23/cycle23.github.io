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
	defer func() {
		if g.exitConfirm {
			vector.DrawFilledRect(screen, 0, 0, worldW, worldH, color.RGBA{10, 14, 12, 195}, false)
			const bw, bh = float32(460), float32(150)
			bx, by := float32(worldW/2)-bw/2, float32(worldH/2)-bh/2
			vector.DrawFilledRect(screen, bx, by, bw, bh, color.RGBA{24, 30, 28, 250}, false)
			vector.StrokeRect(screen, bx, by, bw, bh, 3, roosterYellow, false)
			var titleF, lblF *text.GoTextFace
			if g.fonts != nil {
				titleF, lblF = g.fonts.subtitle, g.fonts.label
			}
			drawCenteredText(screen, titleF, "EXIT GAME?", worldW/2, float64(by)+52, roosterYellow)
			drawCenteredText(screen, lblF, "Y: YES, EXIT   -   N / ESC: CANCEL", worldW/2, float64(by)+104, creamColor)
		}
	}()
	switch g.phase {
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
	ox, oy := g.shakeOffset()
	g.drawBackground(screen, ox, oy)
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
	shift := math.Mod(math.Mod(offset, tileW)+tileW, tileW)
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

func drawPillBadge(screen *ebiten.Image, face *text.GoTextFace, msg string, cx, cy float64, bg, fg color.Color) {
	var w, h float64
	if face != nil {
		w, h = text.Measure(msg, face, 0)
	} else {
		w, h = float64(len(msg)*7), 12
	}
	bw := float32(math.Max(30, w+16))
	bh := float32(h + 10)
	bx := float32(cx) - bw/2
	by := float32(cy) - bh/2
	// Dark sticker outline matching the scoreboard & rooster badge style.
	vector.DrawFilledRect(screen, bx-2, by-2, bw+4, bh+4, inkColor, false)
	vector.DrawFilledRect(screen, bx, by, bw, bh, bg, false)
	drawCenteredText(screen, face, msg, cx, cy, fg)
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
	// Extra multi-color sparkles when in L7 classic mode (the rooster that switches it back).
	if g.isFinalLevel() && g.classicFlip && g.coinAlpha > 0.02 {
		t := float64(g.frames) * stepSec
		cols := [3]color.RGBA{{255, 240, 80, 230}, {0, 236, 236, 230}, {255, 110, 200, 230}}
		for i := 0; i < 8; i++ {
			a := t*4.2 + float64(i)*math.Pi/4
			d := 42 + 12*math.Sin(t*7+float64(i))
			vector.DrawFilledCircle(screen, float32(x+math.Cos(a)*d), float32(y+math.Sin(a)*d), 3.5, cols[i%3], true)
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
		op.GeoM.Scale(scale, scale)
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
	if g.isFinalLevel() && g.classicFlip {
		return
	}
	x := g.hater.x + ox
	y := g.hater.y + oy
	sc := g.goatScale
	if sc <= 0 {
		sc = 1
	}
	if g.isFinalLevel() && g.classicFlip {
		sc = math.Max(sc, 2.25)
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
		op.GeoM.Scale(sx, sy)
		op.GeoM.Rotate(rot)
		op.GeoM.Translate(x, y+36)
		screen.DrawImage(g.assets.haterFrame(animFrames), op)
		drawPillBadge(screen, g.labelFace(), strconv.Itoa(g.factor), x, y+52, terracottaColor, color.White)
		return
	}
	vector.DrawFilledRect(screen, float32(x-42*sc), float32(y-36*sc), float32(84*sc), float32(72*sc), terracottaColor, false)
	drawCenteredText(screen, g.labelFace(), strconv.Itoa(g.factor), x, y, color.White)
}

func (g *game) pickPinkieFrame() *ebiten.Image {
	if g.assets == nil {
		return nil
	}
	if g.phase == phaseHit {
		return g.assets.pinkieOops
	}
	if g.pinkie.y < 0 {
		return g.assets.jumpFrame(g.frames)
	}
	return g.assets.dashFrame(g.groundOffset)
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
		op.GeoM.Scale(g.scaleX, g.scaleY)
		op.GeoM.Translate(x, y+48)
		screen.DrawImage(frame, op)
		g.drawClockBadge(screen, x, y-70)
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
		{"LEVEL", strconv.Itoa(g.level), inkColor},
		{"LIVES", strconv.Itoa(g.lives), terracottaColor},
		{"FACTOR", strconv.Itoa(g.factor), terracottaColor},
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
		msg := fmt.Sprintf("Score: %d  High: %d  Level: %d  Lives: %d  Factor: %d",
			g.score, g.highScore, g.level, g.lives, g.factor)
		drawPillBadge(screen, g.labelFace(), msg, worldW/2, 32, creamColor, inkColor)
	}

	volPct := int(math.Round(g.sound.masterVolume() * 100))
	audioText := fmt.Sprintf("VOL %d%% [-/=/0]", volPct)
	audioBg := creamColor
	var audioFg color.Color = inkColor
	if g.sound.isMuted() || volPct == 0 {
		audioText = "MUTED [0]"
		audioBg = terracottaColor
		audioFg = color.White
	}
	var badgeFace *text.GoTextFace
	if g.fonts != nil {
		badgeFace = g.fonts.hudLabel
	}
	drawPillBadge(screen, badgeFace, audioText, worldW-108, 30, audioBg, audioFg)
	drawPillBadge(screen, badgeFace, "[1] SKIP LVL", 94, worldH-24, creamColor, inkColor)

	// Top-left sticker collection card by type (+ dedicated golden object row).
	if !g.classicFlip && (g.phase == phasePlaying || g.phase == phaseIntro || g.phase == phaseLevelClear) {
		g.drawCollectionHud(screen, badgeFace)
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
			op.GeoM.Scale(scale, scale)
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
		if g.mobileMode {
			return "Refactor Donkey (Go + Ebitengine)", "Tap the Screen to Start (Tap Stickers / Donkey)"
		}
		return "Refactor Donkey (Go + Ebitengine)", "Press Space / ArrowUp or Click to Play"
	case phaseIntro:
		return "YOU GOT 30s!", "Get them roosters — look out for goats!"
	case phaseLevelClear:
		return fmt.Sprintf("LEVEL %d CLEAR!", g.level), "Keep gettin' them roosters!"
	case phaseHit:
		return "Ouch!", ""
	case phaseGameOver:
		if g.mobileMode {
			return fmt.Sprintf("Game Over — Score %d", g.score), "Tap the Screen to Play Again"
		}
		return fmt.Sprintf("Game Over — Score %d", g.score), "Press Space / ArrowUp or Click to Play"
	default:
		return "", ""
	}
}

func (g *game) drawBigDonkeyCutscene(screen *ebiten.Image) {
	if g.assets == nil || g.assets.pinkieJump == nil {
		return
	}
	frame := g.assets.jumpFrame(g.frames)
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
	const x0, y0, w, h float32 = 12, 10, 178, 92
	vector.DrawFilledRect(screen, x0-2, y0-2, w+4, h+4, inkColor, false)
	vector.DrawFilledRect(screen, x0, y0, w, h, color.RGBA{26, 32, 30, 215}, false)

	rows := [3]struct {
		label string
		count int
		clr   color.Color
	}{
		{"SIGNS", g.roundSigns, creamColor},
		{"NATURE", g.roundPeople, creamColor},
		{"OBJECTS", g.roundObjects, creamColor},
	}
	for i, r := range rows {
		ry := float64(y0) + 14 + float64(i)*19
		msg := fmt.Sprintf("%-7s %2d (+%d)", r.label, r.count, collectionPoints(r.count))
		drawCenteredText(screen, face, msg, float64(x0+w/2), ry, r.clr)
	}
	// Dedicated golden 2-letter object row (unlocked by hitting roosters).
	gy := float64(y0) + 74
	goldStr := "GOLD: HIT ROOSTER"
	goldClr := color.Color(color.RGBA{235, 200, 80, 220})
	if g.roundGoldenUnlocked > 0 {
		goldStr = fmt.Sprintf("★ GOLD: %d/%d (+%d)", g.roundGoldenCount, g.roundGoldenUnlocked, g.roundGoldenCount*5)
		if g.roundGoldenCount > 0 {
			goldClr = color.RGBA{255, 238, 88, 255}
			vector.DrawFilledRect(screen, x0+4, y0+63, w-8, 22, color.RGBA{92, 72, 14, 190}, false)
		}
	}
	drawCenteredText(screen, face, goldStr, float64(x0+w/2), gy, goldClr)
}

func drawTallyIcon(screen *ebiten.Image, g *game, kind string, cx, cy float64) {
	cxF, cyF := float32(cx), float32(cy)
	// Cartoony sticker medallion backing.
	medBg := creamColor
	ringClr := inkColor
	switch kind {
	case "sign":
		medBg = color.RGBA{242, 224, 186, 255}
	case "person":
		medBg = color.RGBA{204, 232, 246, 255}
	case "object":
		medBg = color.RGBA{222, 238, 198, 255}
	case "gold":
		medBg = color.RGBA{255, 234, 96, 255}
		ringClr = color.RGBA{186, 128, 16, 255}
	case "rooster":
		medBg = color.RGBA{255, 224, 198, 255}
	}
	vector.DrawFilledCircle(screen, cxF, cyF, 24, ringClr, true)
	vector.DrawFilledCircle(screen, cxF, cyF, 21, medBg, true)

	switch kind {
	case "sign":
		// Wooden post + slightly tilted cream placard with corner nails.
		vector.DrawFilledRect(screen, cxF-3, cyF+2, 6, 14, color.RGBA{116, 76, 44, 255}, false)
		vector.DrawFilledRect(screen, cxF-14, cyF-12, 28, 17, inkColor, false)
		vector.DrawFilledRect(screen, cxF-12, cyF-10, 24, 13, color.RGBA{176, 126, 76, 255}, false)
		vector.DrawFilledRect(screen, cxF-9, cyF-7, 18, 7, creamColor, false)
		vector.DrawFilledCircle(screen, cxF-10, cyF-8, 1.4, inkColor, true)
		vector.DrawFilledCircle(screen, cxF+10, cyF-8, 1.4, inkColor, true)
		vector.StrokeLine(screen, cxF-6, cyF-3.5, cxF+6, cyF-3.5, 1.8, inkColor, true)
	case "person":
		// Cartoony smiling villager bust with brimmed hat.
		vector.DrawFilledCircle(screen, cxF, cyF+12, 11, color.RGBA{86, 142, 196, 255}, true)
		vector.StrokeCircle(screen, cxF, cyF+12, 11, 2, inkColor, true)
		vector.DrawFilledCircle(screen, cxF, cyF-1, 8.5, color.RGBA{252, 214, 176, 255}, true)
		vector.StrokeCircle(screen, cxF, cyF-1, 8.5, 2, inkColor, true)
		// Hat
		vector.DrawFilledRect(screen, cxF-11, cyF-9, 22, 4, color.RGBA{138, 78, 46, 255}, false)
		vector.DrawFilledRect(screen, cxF-7, cyF-14, 14, 6, color.RGBA{164, 98, 56, 255}, false)
		// Eyes + rosy cheeks + smile
		vector.DrawFilledCircle(screen, cxF-3, cyF-1.5, 1.4, inkColor, true)
		vector.DrawFilledCircle(screen, cxF+3, cyF-1.5, 1.4, inkColor, true)
		vector.DrawFilledCircle(screen, cxF-5, cyF+1.5, 1.8, color.RGBA{238, 134, 126, 190}, true)
		vector.DrawFilledCircle(screen, cxF+5, cyF+1.5, 1.8, color.RGBA{238, 134, 126, 190}, true)
		vector.StrokeLine(screen, cxF-2.5, cyF+3.5, cxF+2.5, cyF+3.5, 1.6, inkColor, true)
	case "object":
		// Cartoony wooden crate with diagonal cross brace.
		vector.DrawFilledRect(screen, cxF-13, cyF-12, 26, 24, inkColor, false)
		vector.DrawFilledRect(screen, cxF-11, cyF-10, 22, 20, color.RGBA{196, 142, 74, 255}, false)
		vector.DrawFilledRect(screen, cxF-8, cyF-7, 16, 14, color.RGBA{228, 182, 114, 255}, false)
		vector.StrokeLine(screen, cxF-8, cyF-7, cxF+8, cyF+7, 2.2, color.RGBA{148, 96, 46, 255}, true)
		vector.StrokeLine(screen, cxF+8, cyF-7, cxF-8, cyF+7, 2.2, color.RGBA{148, 96, 46, 255}, true)
	case "gold":
		// Glowing 5-point golden star.
		pulse := float32(0.82 + 0.18*math.Sin(float64(g.frames)*0.2))
		vector.DrawFilledCircle(screen, cxF, cyF, 26*pulse, color.RGBA{255, 228, 64, 90}, true)
		var path vector.Path
		for i := 0; i < 10; i++ {
			r := float32(14.5)
			if i%2 == 1 {
				r = 6.5
			}
			ang := -math.Pi/2 + float64(i)*math.Pi/5
			px := cxF + float32(math.Cos(ang))*r
			py := cyF + float32(math.Sin(ang))*r
			if i == 0 {
				path.MoveTo(px, py)
			} else {
				path.LineTo(px, py)
			}
		}
		path.Close()
		vs, is := path.AppendVerticesAndIndicesForFilling(nil, nil)
		for i := range vs {
			vs[i].ColorR = 1.0
			vs[i].ColorG = 0.84
			vs[i].ColorB = 0.12
			vs[i].ColorA = 1.0
		}
		op := &ebiten.DrawTrianglesOptions{AntiAlias: true}
		screen.DrawTriangles(vs, is, whitePixel, op)
		vector.StrokeLine(screen, cxF-3, cyF-6, cxF-1, cyF-10, 1.5, color.White, true)
	case "rooster":
		if g.assets != nil && g.assets.coin != nil {
			frame := g.assets.coinFrame(g.frames)
			if frame != nil {
				b := frame.Bounds()
				op := &ebiten.DrawImageOptions{}
				op.Filter = ebiten.FilterLinear
				sc := 34.0 / math.Max(float64(b.Dx()), float64(b.Dy()))
				op.GeoM.Translate(-float64(b.Dx())/2, -float64(b.Dy())/2)
				op.GeoM.Scale(sc, sc)
				op.GeoM.Translate(cx, cy)
				screen.DrawImage(frame, op)
				return
			}
		}
		vector.DrawFilledCircle(screen, cxF, cyF, 12, roosterYellow, true)
		vector.StrokeCircle(screen, cxF, cyF, 12, 2, inkColor, true)
	}
}

var whitePixel = func() *ebiten.Image {
	img := ebiten.NewImage(1, 1)
	img.Fill(color.White)
	return img
}()

// drawFlipTile renders a single mechanical split-flap tile with hinge line, rivets, and optional flip squish.
func drawFlipTile(screen *ebiten.Image, face *text.GoTextFace, ch string, cx, cy, w, h float64, topBg, botBg, fg color.Color, flipping bool) {
	x0 := float32(cx - w/2)
	y0 := float32(cy - h/2)
	wF, hF := float32(w), float32(h)
	halfH := hF / 2

	// Outer bezel + drop shadow
	vector.DrawFilledRect(screen, x0-2, y0-1, wF+4, hF+5, color.RGBA{12, 16, 14, 210}, false)
	vector.DrawFilledRect(screen, x0-2, y0-2, wF+4, hF+4, inkColor, false)

	// Top & bottom flaps (slightly different shade gives 3D split-flap depth)
	vector.DrawFilledRect(screen, x0, y0, wF, halfH-0.5, topBg, false)
	vector.DrawFilledRect(screen, x0, y0+halfH+0.5, wF, halfH-0.5, botBg, false)

	// Animated mid-flip horizontal shutter highlight while clacking
	if flipping {
		vector.DrawFilledRect(screen, x0+1, y0+halfH-4, wF-2, 8, color.RGBA{255, 255, 255, 70}, false)
	}

	// Digit text
	drawCenteredText(screen, face, ch, cx, cy-1, fg)

	// Split-flap center seam & tiny side hinge rivets
	vector.DrawFilledRect(screen, x0, y0+halfH-1, wF, 2, color.RGBA{16, 20, 18, 220}, false)
	vector.DrawFilledCircle(screen, x0+2.5, y0+halfH, 1.5, color.RGBA{176, 180, 174, 200}, true)
	vector.DrawFilledCircle(screen, x0+wF-2.5, y0+halfH, 1.5, color.RGBA{176, 180, 174, 200}, true)
}

func drawFlipBoardNumber(screen *ebiten.Image, face *text.GoTextFace, val, digits int, plusPrefix bool, cx, cy, tileW, tileH float64, topBg, botBg, fg color.Color, tallyTicks, startTick int) {
	// Roll through animated values for 22 ticks per row before clacking onto final val.
	shown := val
	flipping := false
	local := tallyTicks - startTick
	if local < 0 {
		shown = 0
	} else if local < 22 {
		flipping = local%4 < 2
		if val > 0 {
			// Cycle upward with rapid spin before landing on val.
			progress := float64(local) / 22.0
			shown = int(math.Round(float64(val)*progress)) + (local % 3)
			if shown > val && local > 15 {
				shown = val
			}
		} else {
			shown = 0
		}
	}

	s := fmt.Sprintf("%0*d", digits, shown)
	if len(s) > digits {
		s = s[len(s)-digits:]
	}
	if plusPrefix {
		s = "+" + s
	}

	gap := 4.0
	totalW := float64(len(s))*tileW + float64(len(s)-1)*gap
	startX := cx - totalW/2 + tileW/2
	for i := 0; i < len(s); i++ {
		tx := startX + float64(i)*(tileW+gap)
		drawFlipTile(screen, face, s[i:i+1], tx, cy, tileW, tileH, topBg, botBg, fg, flipping && i == len(s)-1)
	}
}

// pileShape returns the bottom-row width r, the number of rows, and the per-item shrink for a pile
// of n items stacked as a pyramid (bottom row widest): 1 -> single, 2 -> pair, 3 -> 2+1 triangle,
// 4 -> 3+1, 5 -> 3+2, 6 -> 3+2+1, 7 -> 4+3, ...
func pileShape(n int) (r, rows int, sc float64) {
	if n <= 1 {
		return 1, 1, 1
	}
	r = 1
	for r*(r+1)/2 < n {
		r++
	}
	if n == 2 {
		r = 2
	}
	rows, left := 0, n
	for w := r; left > 0 && w > 0; w-- {
		left -= w
		rows++
	}
	return r, rows, 1.0 / (1.0 + 0.20*float64(r-1))
}

// pileOffset positions item j (0 = first caught, bottom-left) of an n-item pyramid pile relative to
// the slot centre, returning its offset and shrink. Upper rows sit in the gaps of the row below.
func pileOffset(n, j int) (dx, dy, sc float64) {
	r, rows, sc := pileShape(n)
	if n <= 1 {
		return 0, 0, 1
	}
	stepX, stepY := 22*sc, 15*sc
	w, row, idx := r, 0, j
	for idx >= w && w > 1 {
		idx -= w
		w--
		row++
	}
	// Last row may be partially filled: centre whatever is in it.
	inRow := w
	used := 0
	for k, ww := 0, r; k < row; k, ww = k+1, ww-1 {
		used += ww
	}
	if rem := n - used; rem < inRow {
		inRow = rem
	}
	dx = (float64(idx) - float64(inRow-1)/2) * stepX
	// Centre the whole pyramid vertically on the slot.
	dy = (float64(rows-1)/2 - float64(row)) * stepY
	return dx, dy, sc
}

// tallyStickerKey identifies a captured sticker so repeats of the same one can pile up.
// Roosters caught in the same streak (run) share a key, so each run becomes one bundle.
func (g *game) tallyStickerKey(row, idx int) string {
	var props []sceneProp
	switch row {
	case 0:
		props = g.roundSignProps
	case 1:
		props = g.roundPeopleProps
	case 2:
		props = g.roundObjectProps
	case 3:
		props = g.roundGoldenProps
	case 4:
		if idx < len(g.roundRoosterRunOf) {
			return fmt.Sprintf("run:%d", g.roundRoosterRunOf[idx])
		}
		return ""
	default:
		return ""
	}
	if idx >= len(props) {
		return ""
	}
	if props[idx].kind == propSign {
		return "sign:" + props[idx].text
	}
	return props[idx].spriteName
}

// drawTallySign draws a sign's actual board (same font, colours, and tilt as in-game) so its words
// stay legible in the tally. Boards are cached per text since they are rebuilt every frame otherwise.
func (g *game) drawTallySign(screen *ebiten.Image, p sceneProp, cx, cy, sc float64) {
	board := g.signBoardImage(p)
	b := board.Bounds()
	op := &ebiten.DrawImageOptions{}
	op.Filter = ebiten.FilterLinear
	op.GeoM.Translate(-float64(b.Dx())/2, -float64(b.Dy())/2)
	op.GeoM.Scale(sc, sc)
	op.GeoM.Rotate(p.angle * 0.6)
	op.GeoM.Translate(cx, cy)
	screen.DrawImage(board, op)
}

// signBoardImage returns (and caches) a sign's board image in its own font and colours.
func (g *game) signBoardImage(p sceneProp) *ebiten.Image {
	if g.signBoardCache == nil {
		g.signBoardCache = map[string]*ebiten.Image{}
	}
	board := g.signBoardCache[p.text]
	if board == nil {
		face := g.signFace(p.fontIdx)
		var w, h float64
		if face != nil {
			w, h = text.Measure(p.text, face, 0)
		} else {
			w, h = float64(len(p.text)*8), 14
		}
		bw, bh := int(w+18), int(h+12)
		st := signStyles[p.styleIdx%len(signStyles)]
		board = ebiten.NewImage(bw+4, bh+4)
		vector.DrawFilledRect(board, 0, 0, float32(bw+4), float32(bh+4), inkColor, false)
		vector.DrawFilledRect(board, 2, 2, float32(bw), float32(bh), st.frame, false)
		vector.DrawFilledRect(board, 5, 5, float32(bw-6), float32(bh-6), st.inner, false)
		drawCenteredText(board, face, p.text, float64(bw+4)/2, float64(bh+4)/2, st.fg)
		g.signBoardCache[p.text] = board
	}
	return board
}

// drawMiniSticker draws a collected sticker in the tally tray. popT in [0,1] blends from the tray
// miniature (0) up to the sticker's original in-game size (1) for the pop-out entrance.
func (g *game) drawMiniSticker(screen *ebiten.Image, row int, idx int, cx, cy, fitScale, popT float64) {
	e := popT * popT * (3 - 2*popT) // smoothstep
	blend := func(mini, native float64) float64 { return mini + (native-mini)*e }
	popScale := blend(fitScale, 4.2) // non-sprite fallbacks (signs, circles) grow ~4x
	lv := 0
	var layers *levelLayerSet
	if g.assets != nil {
		lv = g.assets.levelIdx % len(levelPalettes)
		layers = g.assets.levelLayers(lv)
	}
	switch row {
	case 0: // Readable sign board with its actual words
		if idx < len(g.roundSignProps) {
			g.drawTallySign(screen, g.roundSignProps[idx], cx, cy, blend(fitScale, 1.5))
		}
	case 1, 2: // Actual person / object sprite
		var props []sceneProp
		if row == 1 {
			props = g.roundPeopleProps
		} else {
			props = g.roundObjectProps
		}
		if idx < len(props) {
			name := props[idx].spriteName
			var img *ebiten.Image
			if layers != nil && layers.props != nil {
				img = layers.props[name]
			}
			if img == nil && g.assets != nil && g.assets.props != nil {
				img = g.assets.props[name]
			}
			if img != nil {
				b := img.Bounds()
				sc := blend((34.0/math.Max(float64(b.Dx()), float64(b.Dy())))*fitScale, props[idx].scale)
				op := &ebiten.DrawImageOptions{}
				op.Filter = ebiten.FilterLinear
				op.GeoM.Translate(-float64(b.Dx())/2, -float64(b.Dy())/2)
				op.GeoM.Scale(sc, sc)
				op.GeoM.Translate(cx, cy)
				screen.DrawImage(img, op)
				return
			}
		}
		vector.DrawFilledCircle(screen, float32(cx), float32(cy), float32(10*popScale), creamColor, true)
	case 3: // Golden 2-letter object sprite with yellow glow
		vector.DrawFilledCircle(screen, float32(cx), float32(cy), float32(18*popScale), color.RGBA{255, 224, 48, 120}, true)
		if idx < len(g.roundGoldenProps) {
			name := g.roundGoldenProps[idx].spriteName
			var img *ebiten.Image
			if layers != nil && layers.props != nil {
				img = layers.props[name]
			}
			if img == nil && g.assets != nil && g.assets.props != nil {
				img = g.assets.props[name]
			}
			if img != nil {
				b := img.Bounds()
				sc := blend((36.0/math.Max(float64(b.Dx()), float64(b.Dy())))*fitScale, g.roundGoldenProps[idx].scale)
				op := &ebiten.DrawImageOptions{}
				op.Filter = ebiten.FilterLinear
				op.GeoM.Translate(-float64(b.Dx())/2, -float64(b.Dy())/2)
				op.GeoM.Scale(sc, sc)
				op.GeoM.Translate(cx, cy)
				screen.DrawImage(img, op)
				return
			}
		}
		drawTallyIcon(screen, g, "gold", cx, cy)
	case 4: // Rooster sprite miniature
		if g.assets != nil && g.assets.coin != nil {
			frame := g.assets.coinFrame(g.frames + idx*5)
			if frame != nil {
				b := frame.Bounds()
				sc := blend((32.0/math.Max(float64(b.Dx()), float64(b.Dy())))*fitScale, 1.0)
				op := &ebiten.DrawImageOptions{}
				op.Filter = ebiten.FilterLinear
				op.GeoM.Translate(-float64(b.Dx())/2, -float64(b.Dy())/2)
				op.GeoM.Scale(sc, sc)
				op.GeoM.Translate(cx, cy)
				screen.DrawImage(frame, op)
				return
			}
		}
		vector.DrawFilledCircle(screen, float32(cx), float32(cy), float32(10*popScale), roosterYellow, true)
	}
}

func (g *game) drawLevelTallyOverlay(screen *ebiten.Image) {
	vector.DrawFilledRect(screen, 0, 0, worldW, worldH, color.RGBA{18, 24, 22, 212}, false)
	const cx = float64(worldW) / 2
	const cardW, cardH float32 = 860, 520
	const x0 = float32(cx) - cardW/2
	const y0 float32 = 88

	// Outer cartoony arcade frame with chunky ink border & gold trim.
	vector.DrawFilledRect(screen, x0-8, y0-8, cardW+16, cardH+16, inkColor, false)
	vector.DrawFilledRect(screen, x0-4, y0-4, cardW+8, cardH+8, roosterYellow, false)
	vector.DrawFilledRect(screen, x0, y0, cardW, cardH, color.RGBA{34, 44, 40, 248}, false)

	// Decorative header ribbon.
	vector.DrawFilledRect(screen, x0+16, y0+14, cardW-32, 60, terracottaColor, false)
	vector.StrokeRect(screen, x0+16, y0+14, cardW-32, 60, 3, inkColor, false)

	var titleFace, subFace, lblFace, valFace *text.GoTextFace
	if g.fonts != nil {
		titleFace = g.fonts.title
		subFace = g.fonts.subtitle
		lblFace = g.fonts.label
		valFace = g.fonts.hudValue
	}
	if valFace == nil {
		valFace = subFace
	}

	drawCenteredText(screen, titleFace, fmt.Sprintf("LEVEL %d TALLY", g.level), cx, float64(y0)+44, creamColor)
	g.drawTallyBonuses(screen, x0+16, x0+cardW-16, y0+44)

	// Column mini-headers
	drawCenteredText(screen, lblFace, "ITEM", float64(x0)+165, float64(y0)+94, color.RGBA{214, 206, 182, 220})
	drawCenteredText(screen, lblFace, "COLLECTED", float64(x0)+415, float64(y0)+94, color.RGBA{214, 206, 182, 220})
	drawCenteredText(screen, lblFace, "QTY", float64(x0)+625, float64(y0)+94, color.RGBA{214, 206, 182, 220})
	drawCenteredText(screen, lblFace, "POINTS", float64(x0)+765, float64(y0)+94, color.RGBA{214, 206, 182, 220})
	if g.goatBonusApplied && g.roundGoatPts > 0 {
		// Casino-bell goat bonus sticker popping out beside POINTS.
		pop := math.Max(0, float64(g.tallyRowTicks-28))
		sc := 1.0
		if pop < 10 {
			sc = 1.45 - 0.045*pop
		}
		msg := fmt.Sprintf("+%d!", g.roundGoatPts)
		bx, by := float64(x0)+822, float64(y0)+94
		hw, hh, bev := float32(34*sc), float32(13*sc), float32(5*sc)
		drawBevelRect := func(pad float32, clr color.Color) {
			w, h, b := hw-pad, hh-pad, bev-pad*0.4
			if b < 1 {
				b = 1
			}
			cx, cy := float32(bx), float32(by)
			var p vector.Path
			p.MoveTo(cx-w+b, cy-h)
			p.LineTo(cx+w-b, cy-h)
			p.LineTo(cx+w, cy-h+b)
			p.LineTo(cx+w, cy+h-b)
			p.LineTo(cx+w-b, cy+h)
			p.LineTo(cx-w+b, cy+h)
			p.LineTo(cx-w, cy+h-b)
			p.LineTo(cx-w, cy-h+b)
			p.Close()
			vs, is := p.AppendVerticesAndIndicesForFilling(nil, nil)
			r, g, bl, a := clr.RGBA()
			for i := range vs {
				vs[i].ColorR = float32(r) / 65535
				vs[i].ColorG = float32(g) / 65535
				vs[i].ColorB = float32(bl) / 65535
				vs[i].ColorA = float32(a) / 65535
			}
			screen.DrawTriangles(vs, is, whitePixel, nil)
		}
		drawBevelRect(0, inkColor)
		drawBevelRect(2*float32(sc), roosterYellow)
		drawCenteredText(screen, lblFace, msg, bx, by, inkColor)
	}

	signPts := collectionPoints(g.roundSigns)
	peoplePts := collectionPoints(g.roundPeople)
	objPts := collectionPoints(g.roundObjects)
	goldQty := g.roundGoldenCount
	goldPts := goldQty * 5
	roundTotal := g.roundRoosterPts + signPts + peoplePts + objPts + goldPts

	maxSigns, maxNature, maxObjects := g.seenCategoryCounts()

	type tallyRow struct {
		icon   string
		label  string
		seen   int // -1 = no "of N" (roosters)
		qty    int
		pts    int
		gold   bool
		clr    color.Color
	}
	rows := []tallyRow{
		{"sign", "SIGNS", maxSigns, g.roundSigns, signPts, false, creamColor},
		{"person", "NATURE", maxNature, g.roundPeople, peoplePts, false, creamColor},
		{"object", "OBJECTS", maxObjects, g.roundObjects, objPts, false, creamColor},
		{"gold", "GOLD 2-KEY", g.roundGoldenUnlocked, goldQty, goldPts, true, roosterYellow},
		{"rooster", "ROOSTERS", g.roundRoosterSeen, g.roundRoosterCount, g.roundRoosterPts, false, color.RGBA{168, 232, 168, 255}},
	}

	darkTop := color.RGBA{46, 52, 50, 255}
	darkBot := color.RGBA{30, 34, 32, 255}
	goldTop := color.RGBA{128, 92, 18, 255}
	goldBot := color.RGBA{88, 62, 10, 255}

	runningTotal := 0
	// The newest sticker pops out at original size and is drawn after all rows so it overlaps neighbours.
	var popDraw func()
	for i, r := range rows {
		ry := float64(y0) + 134 + float64(i)*60
		rowActive := g.tallyRow == i
		rowDone := g.tallyRow > i || g.tallyRow >= 5
		revealed := 0
		if rowDone {
			revealed = r.qty
		} else if rowActive {
			revealed = g.tallyStep
		}

		shownPts := 0
		if i < 3 {
			shownPts = collectionPoints(revealed)
		} else if i == 3 {
			shownPts = revealed * 5
		} else if r.qty > 0 {
			shownPts = int(math.Round(float64(r.pts) * float64(revealed) / float64(r.qty)))
		}
		runningTotal += shownPts

		rowBg := color.RGBA{44, 56, 52, 220}
		borderClr := inkColor
		borderW := float32(2)
		if r.gold {
			rowBg = color.RGBA{92, 70, 14, 210}
		}
		if rowActive {
			rowBg = color.RGBA{62, 78, 70, 240}
			if r.gold {
				rowBg = color.RGBA{120, 92, 18, 240}
			}
			borderClr = roosterYellow
			borderW = 3
		}
		vector.DrawFilledRect(screen, x0+20, float32(ry)-25, cardW-40, 50, rowBg, false)
		vector.StrokeRect(screen, x0+20, float32(ry)-25, cardW-40, 50, borderW, borderClr, false)

		sub := ""
		if r.seen >= 0 {
			if r.gold && r.seen == 0 {
				sub = "HIT ROOSTER TO UNLOCK"
			} else {
				sub = fmt.Sprintf("CAUGHT %d OF %d", revealed, r.seen)
			}
		}
		drawTallyIcon(screen, g, r.icon, float64(x0)+56, ry)
		drawCenteredText(screen, subFace, r.label, float64(x0)+166, ry-7, r.clr)
		drawCenteredText(screen, lblFace, sub, float64(x0)+166, ry+14, color.RGBA{204, 198, 178, 200})

		// Collected sticker parade tray. Repeats of the same sticker stack into a pile in one slot;
		// slots shrink proportionally once more than 7 distinct piles are needed.
		const trayX0 = float64(x0) + 272
		const trayW = 280.0
		vector.DrawFilledRect(screen, float32(trayX0), float32(ry)-20, float32(trayW), 40, color.RGBA{22, 28, 26, 170}, false)
		slotOf := make([]int, revealed)
		pileIdx := make([]int, revealed)
		pileCount := []int{}
		keySlot := map[string]int{}
		for k := 0; k < revealed; k++ {
			key := g.tallyStickerKey(i, k)
			s, ok := keySlot[key]
			if !ok || key == "" {
				s = len(pileCount)
				pileCount = append(pileCount, 0)
				if key != "" {
					keySlot[key] = s
				}
			}
			slotOf[k] = s
			pileIdx[k] = pileCount[s]
			pileCount[s]++
		}
		nSlots := len(pileCount)
		if i > 0 && nSlots > 8 {
			// Collapse large L7 badge/sticker counts into one neat icon + xN multiplier.
			drawCenteredText(screen, lblFace, fmt.Sprintf("x%d", revealed), trayX0+84, ry, creamColor)
			revealed = 1
		}
		fitScale := 1.0
		var slotXs []float64
		if i == 0 {
			// Signs: readable boards on two staggered lines that may spill out of the tray.
			stepX := 46.0
			if nSlots > 6 {
				stepX = (trayW + 22.0) / float64(nSlots)
			}
			fitScale = math.Min(0.80, math.Max(0.50, (2*stepX-6)/110.0))
			for s := 0; s < nSlots; s++ {
				slotXs = append(slotXs, trayX0+22+float64(s)*stepX)
			}
		} else {
			// Pictures: each pile is a pyramid whose width grows with its count; slots are laid
			// out by width and everything shrinks together if the row would overflow the tray.
			widths := make([]float64, nSlots)
			total := 0.0
			for s, c := range pileCount {
				r, _, sc := pileShape(c)
				widths[s] = 22*sc*float64(r-1) + 34*sc + 4
				total += widths[s]
			}
			if total > trayW-12 {
				fitScale = math.Max(0.18, (trayW-12)/total)
			}
			x := trayX0 + 6
			for s := range pileCount {
				w := widths[s] * fitScale
				slotXs = append(slotXs, x+w/2)
				x += w
			}
			// Clamp slot positions inside the tray so large counts never spill out.
			for s := range slotXs {
				if slotXs[s] > trayX0+trayW-14 {
					slotXs[s] = trayX0 + trayW - 14
				}
			}
		}
		for k := 0; k < revealed; k++ {
			s := slotOf[k]
			sx, sy, itemScale := slotXs[s], ry, fitScale
			if i == 0 {
				// Repeated signs: offset up-right so each board's words stay partly visible.
				sx += float64(pileIdx[k]) * 5 * fitScale
				sy -= float64(pileIdx[k]) * 7 * fitScale
				if s%2 == 0 {
					sy -= 11
				} else {
					sy += 11
				}
			} else {
				dx, dy, sc := pileOffset(pileCount[s], pileIdx[k])
				sx += dx * fitScale
				sy += dy * fitScale
				itemScale = fitScale * sc
			}
			if rowActive && k == revealed-1 {
				local := g.tallyRowTicks - revealed*9
				if local < 6 {
					popT := 1.0 - float64(local)/6.0
					row, kk, px, py, fs := i, k, sx, sy, itemScale
					popDraw = func() {
						// Soft drop shadow under the enlarged pop-out.
						vector.DrawFilledCircle(screen, float32(px+6), float32(py+10), float32(18+46*popT), color.RGBA{0, 0, 0, uint8(90 * popT)}, true)
						g.drawMiniSticker(screen, row, kk, px, py, fs, popT)
					}
					continue
				}
			}
			g.drawMiniSticker(screen, i, k, sx, sy, itemScale, 0)
		}

		topC, botC := darkTop, darkBot
		numFg := color.Color(creamColor)
		if r.gold {
			topC, botC = goldTop, goldBot
			numFg = roosterYellow
		}
		drawFlipBoardNumber(screen, valFace, revealed, 2, false, float64(x0)+625, ry, 28, 36, topC, botC, numFg, g.tallyRowTicks, -100)
		drawFlipBoardNumber(screen, valFace, shownPts, 3, true, float64(x0)+765, ry, 26, 36, topC, botC, numFg, g.tallyRowTicks, -100)
	}
	if popDraw != nil {
		popDraw()
	}

	// Bottom golden flip-board summary bar: ROUND + TOTAL
	barY := float64(y0) + 436
	vector.DrawFilledRect(screen, x0+20, float32(barY)-26, cardW-40, 52, color.RGBA{24, 30, 28, 240}, false)
	vector.StrokeRect(screen, x0+20, float32(barY)-26, cardW-40, 52, 2.5, roosterYellow, false)

	shownRound := runningTotal
	if g.tallyRow >= 5 {
		shownRound = roundTotal
	}
	basePriorScore := g.score - roundTotal
	shownTotal := basePriorScore + shownRound

	drawCenteredText(screen, lblFace, "ROUND", float64(x0)+130, barY, roosterYellow)
	drawFlipBoardNumber(screen, valFace, shownRound, 3, true, float64(x0)+265, barY, 26, 36, goldTop, goldBot, roosterYellow, g.tallyTicks, -100)

	drawCenteredText(screen, lblFace, "TOTAL", float64(x0)+495, barY, creamColor)
	drawFlipBoardNumber(screen, valFace, shownTotal, 4, false, float64(x0)+665, barY, 28, 36, darkTop, darkBot, color.RGBA{168, 244, 152, 255}, g.tallyTicks, -100)

	prompt := "Press Space or Click to Skip"
	if g.tallyRow >= 5 {
		prompt = "Press Space or Click to Continue"
	}
	drawCenteredText(screen, lblFace, prompt, cx, float64(y0)+490, creamColor)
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
	drawCenteredText(screen, titleFace, title, worldW/2, titleY, creamColor)
	if subtitle != "" {
		drawCenteredText(screen, subFace, subtitle, worldW/2, titleY+52, roosterYellow)
	}
}
