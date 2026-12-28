package main

import (
	"fmt"
	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/text/v2"
	"github.com/hajimehoshi/ebiten/v2/vector"
	"image/color"
	"math"
)

func drawLevel8EncoreMeter(screen *ebiten.Image, face *text.GoTextFace, s *level8State, t float64, dispFill float64, spotlight bool) {
	const (
		cx    = float32(40)
		x0    = float32(28)
		x1    = float32(52)
		inner = x1 - x0 // 24 px glass column
		yTop  = float32(166)
		yBot  = float32(532)
		tubeH = yBot - yTop // 366 px
	)
	fill := dispFill
	if fill < 0 {
		fill = 0
	} else if fill > 1 {
		fill = 1
	}
	flashFrac := float64(s.encoreMeterFlash) / 52.0
	fillH := float32(fill) * tubeH
	fillY := yBot - fillH

	if spotlight {
		haloA := uint8(90 + 70*math.Abs(math.Sin(t*7)))
		vector.DrawFilledRect(screen, x0-12, yTop-14, inner+24, tubeH+28, straightRGBA(240, 206, 108, haloA), false)
	}

	// 1. Subtle premultiplied ambient aura behind filled portion (zero glare)
	if fill > 0.02 || flashFrac > 0 {
		auraA := uint8(math.Min(64, 14+fill*28+flashFrac*32))
		auraClr := straightRGBA(232, 186, 86, auraA)
		if s.finaleTier >= 3 {
			auraClr = straightRGBA(112, 222, 202, auraA)
		}
		vector.DrawFilledRect(screen, x0-12, fillY-10, inner+24, fillH+20, auraClr, false)
	}

	// 2. 3D brushed-walnut & double-beveled antique gold housing with cast shadow & corner rivets
	ensureUITextures()
	vector.DrawFilledRect(screen, x0-4, yTop-2, inner+14, tubeH+14, straightRGBA(10, 6, 4, 118), false)
	vector.DrawFilledRect(screen, x0-7, yTop-6, inner+14, tubeH+12, straightRGBA(38, 24, 16, 246), false)
	if !s.mobile {
		drawGrainOverlay(screen, uiBrushedGrain, x0-7, yTop-6, inner+14, tubeH+12, 0.32)
	}
	vector.StrokeRect(screen, x0-7, yTop-6, inner+14, tubeH+12, 2.4, straightRGBA(222, 184, 98, 245), false)
	vector.StrokeRect(screen, x0-2, yTop-2, inner+4, tubeH+4, 1.4, straightRGBA(136, 102, 52, 225), false)
	for _, rv := range [4][2]float32{{x0 - 4, yTop + 4}, {x1 + 4, yTop + 4}, {x0 - 4, yBot - 4}, {x1 + 4, yBot - 4}} {
		drawFillCircleFast(screen, rv[0], rv[1], 2.0, straightRGBA(246, 218, 138, 235))
	}
	// Dark translucent cylindrical glass chamber interior
	vector.DrawFilledRect(screen, x0, yTop, inner, tubeH, straightRGBA(20, 16, 18, 232), false)
	for i := 1; i < 18; i++ {
		if s.mobile && i%3 != 0 {
			continue
		}
		ty := yBot - float32(i)*tubeH/18.0
		tw := float32(5)
		if i%3 == 0 {
			tw = 9
		}
		vector.StrokeLine(screen, x0+1, ty, x0+1+tw, ty, 1.1, straightRGBA(176, 148, 98, 86), false)
		vector.StrokeLine(screen, x1-1-tw, ty, x1-1, ty, 1.1, straightRGBA(176, 148, 98, 86), false)
	}

	// 3. Multi-stop animated liquid gradient fill (bottom-up, cleanly premultiplied)
	lerpU8 := func(a, b uint8, u float64) uint8 {
		return uint8(float64(a) + (float64(b)-float64(a))*u)
	}
	if fillH > 2 {
		pulseLift := s.lastPulseVel * 0.14
		bandH := float32(6)
		if s.mobile {
			bandH = 12
		}
		for by := yBot; by > fillY; by -= bandH {
			topY := by - bandH
			if topY < fillY {
				topY = fillY
			}
			u := float64(yBot-topY) / float64(tubeH)
			var c color.RGBA
			switch {
			case u < 0.333:
				k := u / 0.333
				c = color.RGBA{lerpU8(164, 218, k), lerpU8(86, 158, k), lerpU8(30, 52, k), 240}
			case u < 0.666:
				k := (u - 0.333) / 0.333
				c = color.RGBA{lerpU8(218, 242, k), lerpU8(158, 212, k), lerpU8(52, 118, k), 242}
			default:
				k := (u - 0.666) / 0.334
				sh := 0.5 + 0.5*math.Sin(t*4.5-u*8.0)
				c = color.RGBA{lerpU8(242, 154, k*sh), lerpU8(212, 236, k), lerpU8(118, 216, k), 244}
			}
			if pulseLift > 0.01 {
				c.R = uint8(math.Min(255, float64(c.R)+pulseLift*45))
				c.G = uint8(math.Min(255, float64(c.G)+pulseLift*40))
				c.B = uint8(math.Min(255, float64(c.B)+pulseLift*32))
			}
			vector.DrawFilledRect(screen, x0, topY, inner, by-topY, withAlpha(c, c.A), false)
		}

		// Upward sweeping translucent sheen band
		sweepU := math.Mod(t*0.55, 1.0)
		sweepY := yBot - float32(sweepU)*fillH
		if sweepY >= fillY+4 && sweepY <= yBot-4 {
			vector.DrawFilledRect(screen, x0, sweepY-6, inner, 12, straightRGBA(255, 248, 222, 42), false)
		}

		// Rising effervescent glowing pearls inside liquid
		for i := 0; i < 8; i++ {
			speed := 0.22 + float64(i%3)*0.11
			bu := math.Mod(t*speed+float64(i)*0.173, 1.0)
			py := yBot - float32(bu)*fillH
			if py < fillY+3 || py > yBot-3 {
				continue
			}
			px := x0 + 6 + float32(i%5)*4 + float32(math.Sin(t*3.2+float64(i)*1.7)*2.2)
			pr := float32(1.8 + float64(i%3)*0.8)
			drawFillCircleFast(screen, px, py, pr, straightRGBA(255, 250, 226, 155))
		}

		// Undulating wave meniscus crest at liquid surface
		waveAmp := 2.2 + flashFrac*5.0 + math.Min(3.5, math.Abs(s.encoreMeterVel)*2.6)
		var wp vector.Path
		wp.MoveTo(x0, fillY+5)
		for i := 0; i <= 8; i++ {
			u := float64(i) / 8.0
			wx := x0 + float32(u)*inner
			wy := fillY + float32(math.Sin(t*6.2+u*math.Pi*2.0)*waveAmp)
			if wy < yTop {
				wy = yTop
			}
			wp.LineTo(wx, wy)
		}
		wp.LineTo(x1, fillY+5)
		wp.Close()
		fillPath(screen, &wp, straightRGBA(255, 246, 206, 232))
		vector.StrokeLine(screen, x0, fillY, x1, fillY, 2.0, straightRGBA(255, 252, 236, 220), vecAA())
	}

	// Curved cylindrical glass edge shading & specular strip
	vector.DrawFilledRect(screen, x0, yTop+2, 4, tubeH-4, straightRGBA(8, 6, 12, 85), false)
	vector.DrawFilledRect(screen, x1-4, yTop+2, 4, tubeH-4, straightRGBA(8, 6, 12, 95), false)
	vector.DrawFilledRect(screen, x0+4, yTop+4, 3, tubeH-8, straightRGBA(255, 252, 240, 56), false)
	vector.DrawFilledRect(screen, x1-6, yTop+4, 1.5, tubeH-8, straightRGBA(255, 252, 240, 26), false)

	// 4. 3D cylindrical brass end-caps (specular upper band + dark lower bevel)
	for _, cyCap := range [2]float32{yTop - 9, yBot} {
		vector.DrawFilledRect(screen, x0-10, cyCap, inner+20, 9, straightRGBA(198, 158, 72, 248), false)
		vector.DrawFilledRect(screen, x0-10, cyCap, inner+20, 3, straightRGBA(255, 236, 174, 210), false)
		vector.DrawFilledRect(screen, x0-10, cyCap+6, inner+20, 3, straightRGBA(108, 78, 30, 240), false)
		vector.StrokeRect(screen, x0-10, cyCap, inner+20, 9, 1.2, straightRGBA(255, 232, 166, 185), false)
	}

	// 5. Crown finial medallion at top (y=148) with rotating starburst at Lv 3 MAX
	crownY := float32(148)
	if s.finaleTier >= 3 {
		for i := 0; i < 8; i++ {
			ang := t*2.1 + float64(i)*math.Pi/4.0
			rx := cx + float32(math.Cos(ang))*22
			ry := crownY + float32(math.Sin(ang))*22
			vector.StrokeLine(screen, cx, crownY, rx, ry, 2.0, straightRGBA(246, 224, 152, 165), vecAA())
		}
	}
	crownClr := straightRGBA(132, 102, 58, 240)
	if s.finaleTier >= 1 {
		crownClr = straightRGBA(236, 196, 104, 248)
	}
	if s.finaleTier >= 3 {
		crownClr = straightRGBA(146, 232, 218, 250)
	}
	drawFillCircleFast(screen, cx, crownY+1.5, 12.5, straightRGBA(16, 10, 6, 180))
	drawFillCircleFast(screen, cx, crownY, 12, straightRGBA(40, 28, 18, 245))
	vector.StrokeCircle(screen, cx, crownY, 12, 2.2, crownClr, vecAA())
	drawFillCircleFast(screen, cx, crownY, 5.5, crownClr)

	// 6. Three sculpted Tier Lock Rings (I, II, III) with 3D two-facet diamond jewels
	tierLabels := [3]string{"I", "II", "III"}
	for i := 0; i < 3; i++ {
		tier := i + 1
		ry := yBot - tubeH*float32(tier)/3.0
		unlocked := s.finaleTier >= tier
		bandClr := straightRGBA(154, 122, 68, 225)
		litClr := straightRGBA(88, 68, 48, 242)
		shadeClr := straightRGBA(48, 34, 22, 242)
		fg := color.Color(straightRGBA(206, 184, 144, 225))
		if unlocked {
			bandClr = straightRGBA(248, 220, 128, 248)
			litClr = straightRGBA(248, 194, 68, 250)
			shadeClr = straightRGBA(172, 114, 22, 250)
			fg = color.White
			if tier == 3 {
				litClr = straightRGBA(112, 218, 198, 250)
				shadeClr = straightRGBA(48, 138, 126, 250)
				bandClr = straightRGBA(192, 246, 236, 250)
			}
		}
		vector.StrokeLine(screen, x0-8, ry, x1+8, ry, 3.0, bandClr, false)
		nx, ny := float32(62), ry
		nr := float32(10.5)
		var fTop, fBot vector.Path
		fTop.MoveTo(nx, ny-nr)
		fTop.LineTo(nx+nr, ny)
		fTop.LineTo(nx-nr, ny)
		fTop.Close()
		fBot.MoveTo(nx-nr, ny)
		fBot.LineTo(nx+nr, ny)
		fBot.LineTo(nx, ny+nr)
		fBot.Close()
		drawFillCircleFast(screen, nx, ny+1.5, nr+1.5, straightRGBA(16, 10, 6, 140))
		fillPath(screen, &fTop, litClr)
		fillPath(screen, &fBot, shadeClr)
		vector.StrokeLine(screen, nx, ny-nr, nx+nr, ny, 1.5, bandClr, vecAA())
		vector.StrokeLine(screen, nx+nr, ny, nx, ny+nr, 1.5, bandClr, vecAA())
		vector.StrokeLine(screen, nx, ny+nr, nx-nr, ny, 1.5, bandClr, vecAA())
		vector.StrokeLine(screen, nx-nr, ny, nx, ny-nr, 1.5, bandClr, vecAA())
		drawShadowedText(screen, face, tierLabels[i], float64(nx), float64(ny), fg)

		if unlocked && s.finaleTier == tier && s.encoreMeterFlash > 0 {
			prog := float32(1.0 - flashFrac)
			ringR := 14.0 + prog*34.0
			vector.StrokeCircle(screen, cx, ry, ringR, 2.8, straightRGBA(248, 224, 146, uint8(flashFrac*165)), vecAA())
		}
	}

	// 7. Crisp top & bottom labels
	topText := "FINALE"
	topBd := color.RGBA{218, 178, 86, 235}
	topFg := color.RGBA{250, 236, 186, 255}
	if s.finaleTier >= 3 {
		topText = "MAX!"
		topBd = color.RGBA{162, 236, 222, 248}
		topFg = color.RGBA{255, 255, 255, 255}
	}
	drawRoundedPill(screen, face, topText, float64(cx), 116, 68, 24, color.RGBA{34, 24, 18, 242}, topBd, topFg)
	drawRoundedPill(screen, face, fmt.Sprintf("LV %d", s.finaleTier), float64(cx), 562, 68, 24, color.RGBA{34, 24, 18, 242}, topBd, topFg)
}

func drawLevel8DiscordMeter(screen *ebiten.Image, face *text.GoTextFace, s *level8State, t float64, dispDiscord float64, spotlight bool) {
	const (
		cx    = float32(118)
		x0    = float32(106)
		x1    = float32(130)
		inner = x1 - x0 // 24 px glass column
		yTop  = float32(166)
		yBot  = float32(532)
		tubeH = yBot - yTop // 366 px
	)
	d := dispDiscord
	if d < 0 {
		d = 0
	} else if d > 1 {
		d = 1
	}
	fillH := float32(d) * tubeH
	fillY := yBot - fillH

	if spotlight || d > 0.45 {
		haloA := uint8(58 + 64*math.Abs(math.Sin(t*7.5)))
		if spotlight {
			haloA = uint8(95 + 75*math.Abs(math.Sin(t*8)))
		}
		vector.DrawFilledRect(screen, x0-11, yTop-14, inner+22, tubeH+28, straightRGBA(236, 62, 62, haloA), false)
	}

	ensureUITextures()
	vector.DrawFilledRect(screen, x0-4, yTop-2, inner+14, tubeH+14, straightRGBA(10, 6, 4, 118), false)
	vector.DrawFilledRect(screen, x0-7, yTop-6, inner+14, tubeH+12, straightRGBA(38, 24, 18, 246), false)
	if !s.mobile {
		drawGrainOverlay(screen, uiBrushedGrain, x0-7, yTop-6, inner+14, tubeH+12, 0.32)
	}
	rimClr := straightRGBA(218, 178, 86, 240)
	if d > 0.05 || spotlight {
		rimClr = straightRGBA(234, 108, 102, 248)
	}
	vector.StrokeRect(screen, x0-7, yTop-6, inner+14, tubeH+12, 2.2, rimClr, false)
	vector.StrokeRect(screen, x0-2, yTop-2, inner+4, tubeH+4, 1.3, straightRGBA(136, 82, 74, 225), false)
	vector.DrawFilledRect(screen, x0, yTop, inner, tubeH, straightRGBA(20, 26, 24, 232), false)
	for i := 1; i < 12; i++ {
		if s.mobile && i%3 != 0 {
			continue
		}
		ty := yBot - float32(i)*tubeH/12.0
		tw := float32(4.5)
		if i%3 == 0 {
			tw = 8
		}
		vector.StrokeLine(screen, x0+1, ty, x0+1+tw, ty, 1.1, straightRGBA(198, 142, 134, 92), false)
		vector.StrokeLine(screen, x1-1-tw, ty, x1-1, ty, 1.1, straightRGBA(198, 142, 134, 92), false)
	}

	if fillH > 2 {
		bandH := float32(6)
		if s.mobile {
			bandH = 12
		}
		for by := yBot; by > fillY; by -= bandH {
			topY := by - bandH
			if topY < fillY {
				topY = fillY
			}
			u := float64(yBot-topY) / float64(tubeH)
			sh := 0.5 + 0.5*math.Sin(t*5.5-u*9.0)
			r := uint8(168 + 68*u + 16*sh)
			g := uint8(34 + 34*u + 12*sh)
			b := uint8(38 + 20*sh)
			if r > 255 {
				r = 255
			}
			vector.DrawFilledRect(screen, x0, topY, inner, by-topY, straightRGBA(r, g, b, 244), false)
		}
		vector.StrokeLine(screen, x0, fillY, x1, fillY, 2.2, straightRGBA(255, 198, 182, 232), vecAA())
	}

	vector.DrawFilledRect(screen, x0, yTop+2, 4, tubeH-4, straightRGBA(8, 6, 12, 85), false)
	vector.DrawFilledRect(screen, x1-4, yTop+2, 4, tubeH-4, straightRGBA(8, 6, 12, 95), false)
	vector.DrawFilledRect(screen, x0+4, yTop+4, 3, tubeH-8, straightRGBA(255, 248, 240, 48), false)

	for _, cyCap := range [2]float32{yTop - 9, yBot} {
		vector.DrawFilledRect(screen, x0-9, cyCap, inner+18, 9, straightRGBA(182, 134, 86, 248), false)
		vector.DrawFilledRect(screen, x0-9, cyCap, inner+18, 3, straightRGBA(252, 224, 178, 200), false)
		vector.DrawFilledRect(screen, x0-9, cyCap+6, inner+18, 3, straightRGBA(98, 56, 36, 240), false)
	}

	jewelY := float32(148)
	jewelClr := straightRGBA(96, 214, 146, 248)
	topBd := color.RGBA{128, 214, 158, 235}
	botTxt := "IN TUNE"
	botFg := color.RGBA{196, 246, 212, 255}
	if d > 0.05 || spotlight {
		jewelClr = straightRGBA(240, 74, 72, 250)
		topBd = color.RGBA{236, 108, 102, 248}
		botTxt = fmt.Sprintf("%d%%", int(math.Round(d*100)))
		botFg = color.RGBA{255, 214, 210, 255}
	}
	drawFillCircleFast(screen, cx, jewelY+1.5, 11.5, straightRGBA(16, 10, 6, 180))
	drawFillCircleFast(screen, cx, jewelY, 11, straightRGBA(38, 22, 20, 245))
	vector.StrokeCircle(screen, cx, jewelY, 11, 2.0, jewelClr, vecAA())
	drawFillCircleFast(screen, cx, jewelY, 5.0, jewelClr)

	drawRoundedPill(screen, face, "DISCORD", float64(cx), 116, 78, 24, color.RGBA{34, 22, 22, 242}, topBd, color.RGBA{255, 236, 232, 255})
	drawRoundedPill(screen, face, botTxt, float64(cx), 562, 78, 24, color.RGBA{34, 22, 22, 242}, topBd, botFg)
}
