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
	ox, oy := g.shakeOffset()
	g.drawBackground(screen, ox, oy)
	g.drawCoin(screen, ox, oy)
	g.drawHater(screen, ox, oy)
	g.drawPinkie(screen, ox, oy)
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
			drawPillBadge(screen, g.labelFace(), strconv.Itoa(g.points), x, y+52, roosterYellow, inkColor)
		}
		return
	}
	vector.DrawFilledCircle(screen, float32(x), float32(y), 28, roosterYellow, true)
	drawCenteredText(screen, g.labelFace(), strconv.Itoa(g.points), x, y, inkColor)
}

func (g *game) drawHater(screen *ebiten.Image, ox, oy float64) {
	x := g.hater.x + ox
	y := g.hater.y + oy
	sc := g.goatScale
	if sc <= 0 {
		sc = 1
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
	audioText := fmt.Sprintf("VOL %d%% [,/./M]", volPct)
	audioBg := creamColor
	var audioFg color.Color = inkColor
	if g.sound.isMuted() || volPct == 0 {
		audioText = "MUTED [M]"
		audioBg = terracottaColor
		audioFg = color.White
	}
	var badgeFace *text.GoTextFace
	if g.fonts != nil {
		badgeFace = g.fonts.hudLabel
	}
	drawPillBadge(screen, badgeFace, audioText, worldW-104, 30, audioBg, audioFg)
	drawPillBadge(screen, badgeFace, "[N] SKIP LVL", 94, worldH-24, creamColor, inkColor)

	// Exaggerated arcade countdown during the final 5 seconds of a level.
	if g.phase == phasePlaying {
		if rem := g.levelDuration() - g.seconds; rem >= 1 && rem <= 5 && g.fonts != nil && g.fonts.title != nil {
			sub := float64(g.frames%60) / 60.0
			urgency := float64(6 - rem) // 1 on "5" .. 5 on "1"
			peak := 4.8 + 0.4*urgency   // 5.2x on "5" .. 6.8x on "1"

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
		return "Refactor Donkey (Go + Ebitengine)", "Press Space / ArrowUp or Click to Play"
	case phaseIntro:
		return "YOU GOT 30s!", "Get them roosters — look out for goats!"
	case phaseLevelClear:
		return fmt.Sprintf("LEVEL %d CLEAR!", g.level), "Keep gettin' them roosters!"
	case phaseHit:
		return "Ouch!", ""
	case phaseGameOver:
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

func (g *game) drawOverlay(screen *ebiten.Image) {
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
