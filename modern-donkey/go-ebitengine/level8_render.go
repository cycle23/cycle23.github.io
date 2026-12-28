package main

import (
	"fmt"
	"image/color"
	"math"
	"strings"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/text/v2"
	"github.com/hajimehoshi/ebiten/v2/vector"
	"modern-donkey/chamber"
)

func (g *game) pickLevel8DonkeyFrame() *ebiten.Image {
	if g.assets == nil || g.l8 == nil {
		return nil
	}
	s := g.l8
	if s.goatBumpTicks > 0 || s.ending == l8EndCollapse {
		return g.assets.pinkieOops
	}
	if s.celebrateTicks > 0 || s.ending == l8EndWin {
		return g.assets.jumpFrame(g.frames * 2) // rapid look-at-camera tongue waggle on cool hits/win!
	}
	return g.assets.dashFrame(s.scrollX)
}

func drawSwirlyEye(screen *ebiten.Image, cx, cy, r float32, spin float64) {
	vector.DrawFilledCircle(screen, cx, cy, r+1.5, color.RGBA{26, 22, 20, 255}, true)
	vector.DrawFilledCircle(screen, cx, cy, r, color.RGBA{252, 250, 245, 255}, true)
	var p vector.Path
	const segs = 28
	const turns = 2.4
	for i := 0; i <= segs; i++ {
		frac := float64(i) / float64(segs)
		rad := 0.6 + frac*float64(r*0.82-0.6)
		ang := spin + frac*turns*2*math.Pi
		px := cx + float32(math.Cos(ang)*rad)
		py := cy + float32(math.Sin(ang)*rad)
		if i == 0 {
			p.MoveTo(px, py)
		} else {
			p.LineTo(px, py)
		}
	}
	sop := &vector.StrokeOptions{Width: 1.8, LineCap: vector.LineCapRound, LineJoin: vector.LineJoinRound}
	vs, is := p.AppendVerticesAndIndicesForStroke(nil, nil, sop)
	rC, gC, bC, aC := float32(24)/255, float32(20)/255, float32(26)/255, float32(1)
	for i := range vs {
		vs[i].ColorR = rC
		vs[i].ColorG = gC
		vs[i].ColorB = bC
		vs[i].ColorA = aC
	}
	screen.DrawTriangles(vs, is, whitePixel, &ebiten.DrawTrianglesOptions{AntiAlias: true})
}

func drawDizzyStar(screen *ebiten.Image, cx, cy, r float32, rot float64, clr color.RGBA) {
	var p vector.Path
	inner := r * 0.34
	for i := 0; i < 8; i++ {
		rad := r
		if i%2 == 1 {
			rad = inner
		}
		ang := rot + float64(i)*math.Pi/4
		px := cx + float32(math.Cos(ang))*rad
		py := cy + float32(math.Sin(ang))*rad
		if i == 0 {
			p.MoveTo(px, py)
		} else {
			p.LineTo(px, py)
		}
	}
	p.Close()
	fillPath(screen, &p, clr)
}

func (g *game) drawLevel8(screen *ebiten.Image) {
	s := g.l8
	if s == nil {
		return
	}
	if s.preIntroTicks <= 0 && s.introTicks <= 0 {
		g.drawLevel8Scene(screen)
		return
	}
	if g.l8IntroBuf == nil {
		g.l8IntroBuf = ebiten.NewImage(worldW, worldH)
	}
	g.l8IntroBuf.Clear()
	g.drawLevel8Scene(g.l8IntroBuf)

	var face, subFace, titleFace *text.GoTextFace
	if g.fonts != nil {
		face = g.fonts.label
		subFace = g.fonts.subtitle
		titleFace = g.fonts.title
	}
	ivory := color.RGBA{250, 238, 204, 248}
	gold := color.RGBA{240, 206, 126, 245}
	crimson := color.RGBA{234, 92, 92, 248}

	if s.preIntroTicks > 0 {
		screen.DrawImage(g.l8IntroBuf, nil)
		vector.DrawFilledRect(screen, 0, 0, worldW, worldH, straightRGBA(14, 10, 22, 162), false)
		topTxt := "LEVEL 8 / 8  ·  MUSIC SHEET WORLD"
		subTxt := "LEVEL 8'S GOING TO REALLY CHANGE THE TUNE — GET READY!"
		bodyFace := subFace
		var w1, w2 float64
		if titleFace != nil {
			w1, _ = text.Measure(topTxt, titleFace, 0)
		} else {
			w1 = float64(len(topTxt) * 16)
		}
		if bodyFace != nil {
			w2, _ = text.Measure(subTxt, bodyFace, 0)
			if w2 > worldW-108 && face != nil {
				bodyFace = face
				w2, _ = text.Measure(subTxt, bodyFace, 0)
			}
		} else {
			w2 = float64(len(subTxt) * 12)
		}
		cw := float32(math.Max(760, math.Min(worldW-56, math.Max(w1, w2)+80)))
		ch := float32(132)
		cx, cy := float32(worldW/2)-cw/2, float32(worldH/2)-ch/2-20
		vector.DrawFilledRect(screen, cx-4, cy-4, cw+8, ch+8, gold, false)
		vector.DrawFilledRect(screen, cx, cy, cw, ch, color.RGBA{26, 20, 16, 246}, false)
		drawCenteredText(screen, titleFace, topTxt, worldW/2, float64(cy)+44, ivory)
		drawCenteredText(screen, bodyFace, subTxt, worldW/2, float64(cy)+94, gold)
		return
	}

	elapsed := l8IntroDurTicks - s.introTicks

	if elapsed < l8IntroZoomTicks {
		step := elapsed / l8IntroStepTicks
		stepProg := float64(elapsed%l8IntroStepTicks) / float64(l8IntroStepTicks)
		var rx0, ry0, rx1, ry1 float32
		var focusX, focusY, peakZoom, cardY float64
		var cardTitle, cardBody string
		borderClr := gold
		switch step {
		case 0:
			rx0, ry0, rx1, ry1 = 138, 456, 304, 624
			focusX, focusY, peakZoom, cardY = 220, 540, 1.28, 260
			cardTitle = "1 / 4  ·  SOAR WITH DONKEY"
			cardBody = "HOLD SPACE TO FLY UP & DOWN"
			if g.controls().isMobile() {
				cardBody = "HOLD LEFT SIDE TO FLY UP & DOWN"
			}
		case 1:
			rx0, ry0, rx1, ry1 = 230, 136, 1190, 504
			focusX, focusY, peakZoom, cardY = 700, 320, 1.18, 556
			cardTitle = "2 / 4  ·  PLAY THE LIVING SCORE"
			cardBody = "HIT CHORUS TO SING  ·  SIGNS & FORKS RESHAPE THE MUSIC"
		case 2:
			rx0, ry0, rx1, ry1 = 76, 96, 160, 584
			focusX, focusY, peakZoom, cardY = 118, 340, 1.32, 260
			borderClr = crimson
			cardTitle = "3 / 4  ·  WATCH THE DISCORD METER!"
			cardBody = "GOATS FILL DISCORD & SWIRL EYES  ·  CATCH RETUNE TO HEAL"
		default:
			rx0, ry0, rx1, ry1 = 4, 96, 76, 584
			focusX, focusY, peakZoom, cardY = 40, 340, 1.32, 260
			borderClr = gold
			cardTitle = "4 / 4  ·  FILL THE FINALE METER!"
			cardBody = "CATCH ZIPPY FINALE ROOSTERS FOR A BIGGER FINALE (LV 1-3)"
			vector.StrokeRect(g.l8IntroBuf, 360, 608, 560, 92, 3.0, gold, false)
		}

		// 4-rectangle dark cutout mask dims everything outside the focused element.
		dim := straightRGBA(12, 10, 20, 178)
		if ry0 > 0 {
			vector.DrawFilledRect(g.l8IntroBuf, 0, 0, worldW, ry0, dim, false)
		}
		if ry1 < worldH {
			vector.DrawFilledRect(g.l8IntroBuf, 0, ry1, worldW, worldH-ry1, dim, false)
		}
		if rx0 > 0 {
			vector.DrawFilledRect(g.l8IntroBuf, 0, ry0, rx0, ry1-ry0, dim, false)
		}
		if rx1 < worldW {
			vector.DrawFilledRect(g.l8IntroBuf, rx1, ry0, worldW-rx1, ry1-ry0, dim, false)
		}
		pulse := float32(math.Sin(float64(elapsed)*0.18) * 3.0)
		vector.StrokeRect(g.l8IntroBuf, rx0-pulse, ry0-pulse, (rx1-rx0)+pulse*2, (ry1-ry0)+pulse*2, 4.0, borderClr, false)
		vector.StrokeRect(g.l8IntroBuf, rx0-pulse-4, ry0-pulse-4, (rx1-rx0)+pulse*2+8, (ry1-ry0)+pulse*2+8, 1.8, ivory, false)

		// Smooth camera zoom in and back out, clamped to eliminate black edge gaps.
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
		screen.DrawImage(g.l8IntroBuf, op)

		// Crisp un-zoomed 2-line Callout Card sized dynamically to measured text.
		var tw1, tw2 float64
		if subFace != nil {
			tw1, _ = text.Measure(cardTitle, subFace, 0)
		} else {
			tw1 = float64(len(cardTitle) * 12)
		}
		if face != nil {
			tw2, _ = text.Measure(cardBody, face, 0)
		} else {
			tw2 = float64(len(cardBody) * 9)
		}
		cw := float32(math.Max(620, math.Min(worldW-64, math.Max(tw1, tw2)+68)))
		ch := float32(88)
		cx, cy := float32(worldW/2)-cw/2, float32(cardY)-ch/2
		vector.DrawFilledRect(screen, cx-3, cy-3, cw+6, ch+6, borderClr, false)
		vector.DrawFilledRect(screen, cx, cy, cw, ch, color.RGBA{26, 20, 16, 244}, false)
		drawCenteredText(screen, subFace, cardTitle, worldW/2, cardY-17, ivory)
		drawCenteredText(screen, face, cardBody, worldW/2, cardY+19, gold)
		return
	}

	// Clean 3-2-1 countdown (ticks 360..503, 48 frames each) at 1.0x scale.
	screen.DrawImage(g.l8IntroBuf, nil)
	vector.DrawFilledRect(screen, 0, 0, worldW, worldH, straightRGBA(14, 12, 22, 138), false)
	num := 3 - (elapsed-l8IntroZoomTicks)/48
	if num < 1 {
		num = 1
	}
	sub := float64((elapsed-l8IntroZoomTicks)%48) / 48.0
	ringR := float32(58 + sub*48)
	ringA := uint8((1.0 - sub) * 215)
	vector.StrokeCircle(screen, worldW/2, 290, ringR, 4.0, color.RGBA{248, 232, 188, ringA}, true)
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
	drawRoundedPill(screen, face, "LISTEN FIRST, THEN JOIN IN...", worldW/2, 380, 290, 32, color.RGBA{28, 22, 16, 240}, gold, ivory)
}

func (g *game) drawLevel8Scene(screen *ebiten.Image) {
	s := g.l8
	if s == nil {
		return
	}
	var face, subFace *text.GoTextFace
	if g.fonts != nil {
		face = g.fonts.label
		subFace = g.fonts.subtitle
	}
	var ox, oy float64
	if g.shakeTicks > 0 {
		amp := float64(g.shakeTicks) * 0.7
		ox = math.Sin(float64(g.frames)*1.9) * amp
		oy = math.Cos(float64(g.frames)*2.3) * amp
	}
	t := float64(g.frames) * stepSec

	// 1. Open-sky watercolor sky plane
	if g.assets != nil && g.assets.l8Sky != nil {
		drawAt(screen, g.assets.l8Sky, ox, oy)
	} else {
		screen.Fill(color.RGBA{248, 240, 222, 255})
	}

	// 1b. Velvety twilight dusk wash when Sky Spectacles or post-rock mods are active
	twilight := 0.0
	if s.auroraTicks > 0 {
		twilight = math.Max(twilight, math.Min(1.0, float64(s.auroraTicks)/90.0))
	}
	if s.meteorTicks > 0 {
		twilight = math.Max(twilight, math.Min(1.0, float64(s.meteorTicks)/90.0)*0.95)
	}
	if len(s.fireworks) > 0 || len(s.fwSparks) > 0 {
		twilight = math.Max(twilight, 0.72)
	}
	if len(s.skyLanterns) > 0 {
		twilight = math.Max(twilight, 0.65)
	}
	switch s.modKind {
	case l8ModEcho, l8ModShimmer, l8ModTremolo, l8ModHorizon:
		twilight = math.Max(twilight, 0.78)
	}
	if twilight > 0.02 {
		const bands = 10
		bandH := float32(worldH) / float32(bands)
		for i := 0; i < bands; i++ {
			u := float64(i) / float64(bands-1)
			r := uint8(10 + u*16)
			gr := uint8(18 + u*18)
			b := uint8(58 + u*18)
			a := uint8(twilight * (146.0 - u*58.0))
			vector.DrawFilledRect(screen, 0, float32(i)*bandH, worldW, bandH+1, straightRGBA(r, gr, b, a), false)
		}
	}

	// 2. High-sky atmosphere (Aurora, Meteors & Modifier washes behind far cathedrals)
	drawLevel8HighSky(screen, s, t)
	switch s.modKind {
	case l8ModEcho:
		vector.DrawFilledRect(screen, 0, 0, worldW, worldH, straightRGBA(24, 36, 72, 34), false)
		for i := 0; i < 4; i++ {
			my := float32(130 + i*108)
			mx := float32(posMod(-s.scrollX*0.35+float64(i)*340, worldW+400) - 200)
			vector.DrawFilledRect(screen, mx, my, 360, 22, straightRGBA(146, 178, 228, 20), false)
		}
	case l8ModKeyShift:
		for i := 0; i < 4; i++ {
			sx := float32(float64(160+i*310) + math.Sin(t*0.6+float64(i))*35)
			var p vector.Path
			p.MoveTo(sx, 0)
			p.LineTo(sx+110, 0)
			p.LineTo(sx-70, worldH)
			p.LineTo(sx-180, worldH)
			p.Close()
			clr := straightRGBA(198, 108, 148, 22)
			if i%2 == 1 {
				clr = straightRGBA(138, 108, 206, 20)
			}
			fillPath(screen, &p, clr)
		}
	case l8ModHarpRiver:
		for i := 0; i < 16; i++ {
			mx := posMod(float64(i)*97-s.scrollX*0.55, worldW)
			my := 120 + posMod(float64(i)*53+math.Sin(t*1.6+float64(i))*22, 410)
			vector.DrawFilledCircle(screen, float32(mx), float32(my), float32(2.5+float64(i%3)), straightRGBA(92, 206, 182, 72), true)
		}
	case l8ModShimmer:
		vector.DrawFilledRect(screen, 0, 0, worldW, worldH, straightRGBA(18, 34, 62, 28), false)
		for i := 0; i < 18; i++ {
			mx := float32(posMod(float64(i)*83+120-s.scrollX*0.22, worldW))
			my := float32(108 + posMod(float64(i)*61, 340))
			tw := float32(0.55 + 0.45*math.Sin(t*3.8+float64(i)*1.3))
			vector.DrawFilledCircle(screen, mx, my, 1.8+tw*2.0, straightRGBA(196, 238, 250, uint8(68+tw*84)), true)
			if i%3 == 0 {
				mx2 := float32(posMod(float64(i+1)*83+120-s.scrollX*0.22, worldW))
				my2 := float32(108 + posMod(float64(i+1)*61, 340))
				if math.Abs(float64(mx2-mx)) < 260 {
					vector.StrokeLine(screen, mx, my, mx2, my2, 1.0, straightRGBA(146, 214, 238, 36), true)
				}
			}
		}
	case l8ModTremolo:
		vector.DrawFilledRect(screen, 0, 0, worldW, worldH, straightRGBA(34, 26, 62, 26), false)
		for i := 0; i < 7; i++ {
			ly := float32(124 + i*62)
			lx := float32(posMod(float64(i)*240-s.scrollX*0.85, worldW+240) - 120)
			vector.StrokeLine(screen, lx, ly, lx+140, ly, 1.6, straightRGBA(182, 160, 232, 42), true)
		}
	case l8ModHorizon:
		vector.DrawFilledRect(screen, 0, 0, worldW, worldH, straightRGBA(24, 18, 46, 30), false)
		vector.DrawFilledRect(screen, 0, 390, worldW, 180, straightRGBA(218, 154, 92, 26), false)
		for i := 0; i < 4; i++ {
			bx := float32(float64(190+i*290) + math.Sin(t*0.5+float64(i))*26)
			vector.DrawFilledRect(screen, bx, 120, 72, 440, straightRGBA(232, 184, 126, 18), false)
		}
	}

	// 2b. True Multi-Plane Parallax Stack:
	// l8Far (0.18x) -> Far Fireworks/Motes/Lanterns -> l8Mid (0.42x) -> Mid Growing Plants & Lanterns -> l8Ground (1.0x)
	if g.assets != nil && g.assets.l8Far != nil {
		drawTiledScaledAlpha(screen, g.assets.l8Far, s.scrollX*0.18-ox*0.3, 104+oy*0.3, 1.42, 0, 0, 1.0)
	}
	drawLevel8FarSpectacles(screen, s)
	if g.assets != nil && g.assets.l8Mid != nil {
		drawTiled(screen, g.assets.l8Mid, s.scrollX*0.42-ox*0.6, 388+oy*0.6, 0, 0)
	}
	drawLevel8MidSpectacles(screen, s, t)
	if g.assets != nil && g.assets.l8Ground != nil {
		drawTiled(screen, g.assets.l8Ground, s.scrollX-ox, 562+oy, 0, 0)
	}
	if s.discord > 0.04 || s.goatCurse != l8CurseNone {
		a := uint8(math.Min(1, s.discord+0.25) * 68)
		vector.DrawFilledRect(screen, 0, 0, worldW, worldH, straightRGBA(64, 18, 34, a), false)
	}
	if s.ending == l8EndWin {
		dur := s.winDurTicks
		if dur <= 0 {
			dur = l8WinDurTicks
		}
		prog := float64(s.endingTicks) / float64(dur)
		vector.DrawFilledRect(screen, 0, 0, worldW, worldH, straightRGBA(244, 232, 206, uint8(math.Min(1, prog)*42)), false)
		// Tier 1+: soft diagonal champagne-rose light shafts
		if s.finaleTier >= 1 {
			for i := 0; i < 4; i++ {
				sx := float32(float64(140+i*300) + math.Sin(t*0.9+float64(i))*42)
				var p vector.Path
				p.MoveTo(sx, 0)
				p.LineTo(sx+110, 0)
				p.LineTo(sx-70, worldH)
				p.LineTo(sx-180, worldH)
				p.Close()
				clr := straightRGBA(236, 198, 128, 22)
				if i%2 == 1 {
					clr = straightRGBA(224, 162, 150, 20)
				}
				fillPath(screen, &p, clr)
			}
		}
		// Tier 2+: radial ivory-gold concert spotlight rays fanning out from Donkey
		dkx := float32(l8PlayheadX)
		dky := float32(l8DonkeyBaseY + s.donkeyY)
		if s.finaleTier >= 2 {
			rays := 8 + (s.finaleTier-2)*4
			for i := 0; i < rays; i++ {
				ang := t*0.35 + float64(i)*2*math.Pi/float64(rays)
				rx := dkx + float32(math.Cos(ang)*520)
				ry := dky + float32(math.Sin(ang)*520)
				vector.StrokeLine(screen, dkx, dky, rx, ry, 4.5, straightRGBA(246, 224, 164, 26), true)
			}
		}
		glowR := float32(120 + 60*math.Sin(math.Min(1, prog)*math.Pi*0.5))
		vector.DrawFilledCircle(screen, dkx, dky, glowR, straightRGBA(244, 226, 178, 38), true)
		if s.finaleTier >= 3 {
			pulse := float32(math.Sin(t*5.0) * 8.0)
			vector.StrokeCircle(screen, dkx, dky, glowR+22+pulse, 3.2, straightRGBA(248, 218, 134, 110), true)
			vector.StrokeCircle(screen, dkx, dky, glowR+48-pulse, 2.0, straightRGBA(246, 232, 192, 92), true)
		}
		resTick, crestTxt, bonusTxt := 118, "GRAND FINALE — SYMPHONY COMPLETE!", "+500 FINALE BONUS"
		switch s.finaleTier {
		case 1:
			resTick, crestTxt, bonusTxt = 172, "DRAMATIC FINALE COMPLETE! (LV 1)", "+750 FINALE BONUS"
		case 2:
			resTick, crestTxt, bonusTxt = 220, "SYMPHONIC OVATION! (LV 2)", "+1000 FINALE BONUS"
		case 3:
			resTick, crestTxt, bonusTxt = 272, "GRAND APOTHEOSIS! (LV 3 MAX)", "+1500 FINALE BONUS"
		}
		if s.endingTicks >= resTick && subFace != nil {
			drawRoundedPill(screen, subFace, crestTxt, worldW/2, 188, 600, 48, color.RGBA{42, 32, 22, 240}, color.RGBA{236, 208, 140, 245}, color.RGBA{252, 242, 212, 255})
			drawRoundedPill(screen, face, bonusTxt, worldW/2, 236, 240, 30, color.RGBA{52, 86, 62, 238}, color.RGBA{218, 206, 152, 235}, color.White)
		}
	} else if s.ending == l8EndCollapse {
		prog := float64(s.endingTicks) / float64(l8ColDurTicks)
		vector.DrawFilledRect(screen, 0, 0, worldW, worldH, straightRGBA(28, 10, 18, uint8(math.Min(1, prog)*205)), false)
	}

	// 3. Five flowing staff filaments (smooth ripples on Echo, emerald shimmer on Harp River, trembling crimson on Discord)
	amp := 3.5 + s.lastPulseVel*6.0 + s.discord*10.0
	freq := 0.006
	lineClr := straightRGBA(138, 108, 66, 62)
	if twilight > 0.3 {
		lineClr = straightRGBA(224, 202, 156, 54)
	}
	if s.modKind == l8ModEcho {
		amp = 8.5 + s.lastPulseVel*5.0
		freq = 0.0045
		lineClr = straightRGBA(168, 198, 240, 74)
	} else if s.modKind == l8ModHarpRiver {
		lineClr = straightRGBA(92, 198, 178, 74)
	} else if s.modKind == l8ModKeyShift {
		lineClr = straightRGBA(204, 138, 182, 72)
	} else if s.modKind == l8ModShimmer {
		amp = 6.5 + s.lastPulseVel*4.5
		lineClr = straightRGBA(154, 224, 244, 78)
	} else if s.modKind == l8ModTremolo {
		amp = 5.0 + s.lastPulseVel*8.5
		freq = 0.009
		lineClr = straightRGBA(186, 162, 242, 78)
	} else if s.modKind == l8ModHorizon {
		amp = 9.5 + s.lastPulseVel*4.0
		freq = 0.0038
		lineClr = straightRGBA(226, 178, 128, 74)
	}
	if s.discord > 0.25 || s.goatCurse != l8CurseNone {
		freq = 0.015
		lineClr = straightRGBA(196, 62, 78, uint8(74+s.discord*68))
	}
	for line := 0; line < 5; line++ {
		baseY := 148.0 + float64(line)*86.0
		segs := 24
		for i := 0; i < segs; i++ {
			x0 := float64(i) * worldW / float64(segs)
			x1 := float64(i+1) * worldW / float64(segs)
			y0 := baseY + math.Sin(x0*freq-s.scrollX*0.004+float64(line)*0.6)*amp
			y1 := baseY + math.Sin(x1*freq-s.scrollX*0.004+float64(line)*0.6)*amp
			vector.StrokeLine(screen, float32(x0), float32(y0), float32(x1), float32(y1), 1.4, lineClr, true)
		}
	}

	// 4. Measure barlines (double bronze bars for movement transitions!)
	for _, bl := range s.barLines {
		if bl.x < -30 || bl.x > worldW+30 {
			continue
		}
		bx := float32(bl.x)
		if bl.isDouble {
			vector.StrokeLine(screen, bx, 148, bx, 492, 2.4, straightRGBA(196, 156, 86, 175), true)
			vector.StrokeLine(screen, bx+6, 148, bx+6, 492, 3.4, straightRGBA(222, 188, 118, 200), true)
			if bl.label != "" && face != nil {
				drawRoundedPill(screen, face, bl.label, bl.x+68, 128, 156, 22, color.RGBA{44, 32, 22, 232}, color.RGBA{218, 184, 112, 235}, color.RGBA{250, 238, 204, 255})
			}
		} else {
			vector.StrokeLine(screen, bx, 148, bx, 492, 1.3, straightRGBA(158, 132, 92, 68), true)
		}
	}

	// 4b. Living calligraphic score notes BEHIND interactive targets (warping live under orbs & curses!)
	for i := range s.songNotes {
		nt := &s.songNotes[i]
		if !nt.visual || nt.x < -90 || nt.x > worldW+110 {
			continue
		}
		alpha := nt.visAlpha * 0.78
		if nt.played {
			fade := (nt.x + 40) / (l8PlayheadX + 40)
			if fade < 0 {
				fade = 0
			} else if fade > 1 {
				fade = 1
			}
			alpha *= fade
		}
		y := nt.visY
		clr := l8Slots[nt.slot].clr
		if nt.isPlayerMel {
			clr = color.RGBA{56, 168, 156, 255}
		}
		tilt := 0.0
		stretch := 1.0
		echoTrails := 0
		if s.modKind == l8ModEcho {
			y += math.Sin(nt.x*0.012-t*2.4) * 9.0
			echoTrails = 2
		}
		if s.jumpStrain > 0.35 {
			y += math.Sin(t*14.0+nt.x*0.03) * 10.0 * (s.jumpStrain - 0.35)
		}
		if s.discord > 0.05 && s.goatCurse == l8CurseNone {
			y += s.discord*22.0 + math.Sin(t*28.0+nt.x)*3.5
			tilt = 0.20 + s.discord*0.28
		}
		switch s.goatCurse {
		case l8CurseDetune:
			y += math.Sin(t*4.8+float64(nt.slot)*2.1)*18.0 + s.discord*14.0
			tilt = 0.30
			clr = color.RGBA{176, 54, 78, 255}
		case l8CurseDrag:
			stretch = 1.95
			y += 18.0
			tilt = 0.14
			clr = color.RGBA{116, 44, 72, 255}
		case l8CurseShatter:
			stretch = math.Max(0.62, math.Min(1.95, 1.0/math.Max(0.35, s.timeWarpMult)))
			y += math.Sin(t*8.0+nt.x*0.02) * 12.0
			tilt = -0.24
			clr = color.RGBA{154, 48, 92, 255}
		}
		rad := float32(9.5)
		if nt.isChoirMel || nt.isPlayerMel {
			rad = 11.2
			clr = color.RGBA{128, 148, 206, 255}
			if nt.isPlayerMel {
				clr = color.RGBA{56, 168, 156, 255}
			}
			if s.choirSurgeTicks > 0 {
				alpha = math.Min(1.0, alpha*1.28)
			}
		}
		drawScoreNote(screen, l8NoteStyle{
			x: nt.x, y: y, tailW: float64(nt.durTicks) * 1.15,
			r: rad, clr: clr, alpha: alpha,
			isHollow:    nt.durTicks >= 76,
			isFlagged:   nt.durTicks <= 46 && !nt.isThorn,
			isPlayerMel: nt.isPlayerMel || nt.isChoirMel,
			isThorn:     nt.isThorn,
			tilt:        tilt, stretch: stretch, echoTrails: echoTrails,
			flash: nt.flash, t: t,
		})
	}

	// 4c. Soft premultiplied conductor beam at Donkey's playhead (zero white glare)
	pnoPulse := s.slotPulse[l8SlotPerc]
	beamAlpha := uint8(16 + s.lastPulseVel*18 + pnoPulse*14)
	vector.DrawFilledRect(screen, float32(l8PlayheadX-14), float32(l8SkyY0), 28, float32(l8SkyY1-l8SkyY0), straightRGBA(244, 228, 188, beamAlpha), false)
	vector.StrokeLine(screen, float32(l8PlayheadX), float32(l8SkyY0), float32(l8PlayheadX), float32(l8SkyY1), 1.8, straightRGBA(232, 208, 152, uint8(74+s.lastPulseVel*46+pnoPulse*26)), true)

	// 5. Gilded Songbird Flock / Dual High+Low Chorus Fork ribbons, connectors & sprites
	type forkKey struct{ flockID, track int }
	lastByTrack := map[forkKey]struct{ x, y float64 }{}
	forkLeadHigh := map[int]struct{ x, y float64 }{}
	forkLeadLow := map[int]struct{ x, y float64 }{}
	forkLastHigh := map[int]struct{ x, y float64 }{}
	forkLastLow := map[int]struct{ x, y float64 }{}
	forkRejoin := map[int]struct{ x, y float64 }{}
	for i := range s.birds {
		b := &s.birds[i]
		if b.caught || b.dismissed {
			continue
		}
		by := b.y + math.Sin(b.phase)*5
		if b.forkID > 0 {
			switch b.track {
			case 1:
				if _, ok := forkLeadHigh[b.forkID]; !ok {
					forkLeadHigh[b.forkID] = struct{ x, y float64 }{b.x, by}
				}
				forkLastHigh[b.forkID] = struct{ x, y float64 }{b.x, by}
			case 2:
				if _, ok := forkLeadLow[b.forkID]; !ok {
					forkLeadLow[b.forkID] = struct{ x, y float64 }{b.x, by}
				}
				forkLastLow[b.forkID] = struct{ x, y float64 }{b.x, by}
			case 0:
				forkRejoin[b.forkID] = struct{ x, y float64 }{b.x, by}
			}
		}
		fk := forkKey{b.flockID, b.track}
		if prev, ok := lastByTrack[fk]; ok {
			ribClr := straightRGBA(116, 224, 208, 138)
			if b.isLow {
				ribClr = straightRGBA(244, 168, 102, 138)
			}
			vector.StrokeLine(screen, float32(prev.x), float32(prev.y), float32(b.x), float32(by), 2.6, ribClr, true)
		}
		lastByTrack[fk] = struct{ x, y float64 }{b.x, by}
	}
	// Draw subtle dashed split "OR" divider & converging rejoin guide curves for active Dual Forks.
	for fkID, rj := range forkRejoin {
		if lh, ok := forkLastHigh[fkID]; ok {
			steps := 6
			for k := 0; k < steps; k += 2 {
				u0 := float64(k) / float64(steps)
				u1 := math.Min(1.0, float64(k+1)/float64(steps))
				x0, y0 := lh.x+(rj.x-lh.x)*u0, lh.y+(rj.y-lh.y)*u0
				x1, y1 := lh.x+(rj.x-lh.x)*u1, lh.y+(rj.y-lh.y)*u1
				vector.StrokeLine(screen, float32(x0), float32(y0), float32(x1), float32(y1), 2.0, straightRGBA(116, 224, 208, 128), true)
			}
		}
		if ll, ok := forkLastLow[fkID]; ok {
			steps := 6
			for k := 0; k < steps; k += 2 {
				u0 := float64(k) / float64(steps)
				u1 := math.Min(1.0, float64(k+1)/float64(steps))
				x0, y0 := ll.x+(rj.x-ll.x)*u0, ll.y+(rj.y-ll.y)*u0
				x1, y1 := ll.x+(rj.x-ll.x)*u1, ll.y+(rj.y-ll.y)*u1
				vector.StrokeLine(screen, float32(x0), float32(y0), float32(x1), float32(y1), 2.0, straightRGBA(244, 168, 102, 128), true)
			}
		}
	}
	for fkID, hi := range forkLeadHigh {
		lo, ok := forkLeadLow[fkID]
		if !ok {
			continue
		}
		yMin, yMax := hi.y, lo.y
		if yMin > yMax {
			yMin, yMax = yMax, yMin
		}
		mx := (hi.x + lo.x) * 0.5
		for ly := yMin + 36; ly < yMax-36; ly += 16 {
			yEnd := math.Min(ly+8, yMax-36)
			vector.StrokeLine(screen, float32(mx), float32(ly), float32(mx), float32(yEnd), 2.0, straightRGBA(236, 212, 146, 155), true)
		}
		drawRoundedPill(screen, face, "OR", mx, (yMin+yMax)*0.5, 40, 20, color.RGBA{46, 34, 22, 226}, color.RGBA{232, 206, 148, 228}, roosterYellow)
	}
	leadHighDrawn, leadLowDrawn, leadStdDrawn := false, false, false
	for i := range s.birds {
		b := &s.birds[i]
		if b.caught || b.dismissed {
			continue
		}
		by := b.y + math.Sin(b.phase)*5
		var img *ebiten.Image
		if b.spriteName != "" {
			img = g.propImage(b.spriteName)
		}
		if img == nil && g.assets != nil {
			img = g.assets.l8Bird
		}
		glow := straightRGBA(128, 224, 212, 66)
		if b.isLow {
			glow = straightRGBA(246, 178, 114, 70)
		} else if b.forkID > 0 && b.track == 0 {
			glow = straightRGBA(248, 222, 134, 76)
			vector.StrokeCircle(screen, float32(b.x), float32(by), 31, 2.0, straightRGBA(248, 222, 134, 165), true)
		}
		drawPresetSprite(screen, g.assets, img, b.x, by, 54, glow, 0)
		if b.forkID > 0 && b.track == 1 && !leadHighDrawn {
			leadHighDrawn = true
			drawRoundedPill(screen, face, "HIGH CHORUS", b.x, by-42, 126, 20, color.RGBA{24, 48, 56, 232}, color.RGBA{124, 224, 210, 240}, color.RGBA{222, 250, 248, 255})
		} else if b.isLow && !leadLowDrawn {
			leadLowDrawn = true
			drawRoundedPill(screen, face, "LOW CHORUS", b.x, by+42, 122, 20, color.RGBA{58, 34, 26, 232}, color.RGBA{244, 172, 108, 240}, color.RGBA{255, 236, 214, 255})
		} else if b.forkID == 0 && !b.isLow && !leadStdDrawn {
			leadStdDrawn = true
			drawRoundedPill(screen, face, "CHORUS MELODY", b.x, by-42, 134, 20, color.RGBA{32, 42, 64, 228}, color.RGBA{156, 184, 236, 235}, color.White)
		}
	}

	// 5a. Vertical dotted "OR" connectors for mutually exclusive High-vs-Low choices
	type choicePt struct{ x, y float64 }
	choicePts := map[int][]choicePt{}
	for i := range s.relics {
		r := &s.relics[i]
		if !r.caught && r.choiceID > 0 {
			choicePts[r.choiceID] = append(choicePts[r.choiceID], choicePt{r.x, r.y + math.Sin(r.phase)*18})
		}
	}
	for i := range s.signs {
		sg := &s.signs[i]
		if !sg.caught && sg.choiceID > 0 {
			choicePts[sg.choiceID] = append(choicePts[sg.choiceID], choicePt{sg.x, sg.y + math.Sin(sg.phase)*16})
		}
	}
	for i := range s.orbs {
		o := &s.orbs[i]
		if !o.caught && o.choiceID > 0 {
			choicePts[o.choiceID] = append(choicePts[o.choiceID], choicePt{o.x, o.y + math.Sin(o.phase)*22})
		}
	}
	for _, pts := range choicePts {
		if len(pts) < 2 {
			continue
		}
		p0, p1 := pts[0], pts[1]
		yMin, yMax := p0.y, p1.y
		if yMin > yMax {
			yMin, yMax = yMax, yMin
		}
		mx := (p0.x + p1.x) * 0.5
		for ly := yMin + 44; ly < yMax-44; ly += 16 {
			yEnd := ly + 8
			if yEnd > yMax-44 {
				yEnd = yMax - 44
			}
			vector.StrokeLine(screen, float32(mx), float32(ly), float32(mx), float32(yEnd), 2.2, straightRGBA(236, 212, 146, 175), true)
		}
		drawRoundedPill(screen, face, "OR", mx, (yMin+yMax)*0.5, 44, 22, color.RGBA{46, 34, 22, 232}, color.RGBA{232, 206, 148, 235}, roosterYellow)
	}

	// 5b. Floating Solo Relics (OBJECTS trophies that dynamically switch the Solo Voice!)
	for i := range s.relics {
		rel := &s.relics[i]
		ry := rel.y + math.Sin(rel.phase)*18
		img := g.propImage(rel.spriteName)
		glow := l8Slots[rel.slot].clr
		glow.A = 105
		drawPresetSprite(screen, g.assets, img, rel.x, ry, 62, glow, 0)
		lbl := "SOLO: BASS"
		switch rel.slot {
		case l8SlotCello:
			lbl = "SOLO: CELLO"
		case l8SlotViolin:
			lbl = "SOLO: VIOLIN"
		case l8SlotPerc:
			lbl = "SOLO: PIZZICATO"
		}
		drawRoundedPill(screen, face, lbl, rel.x, ry-46, 114, 20, color.RGBA{36, 28, 24, 228}, color.RGBA{232, 206, 148, 235}, color.White)
	}

	// 5c. Floating Wooden Musical Expression Signs (SIGNS trophies!)
	for i := range s.signs {
		sg := &s.signs[i]
		sy := sg.y + math.Sin(sg.phase)*16
		vector.DrawFilledCircle(screen, float32(sg.x), float32(sy), 44, straightRGBA(242, 224, 182, 46), true)
		if g.fonts != nil {
			g.drawTallySign(screen, sg.prop, sg.x, sy, 0.92)
		} else {
			drawRoundedPill(screen, face, sg.prop.text, sg.x, sy, 140, 28, color.RGBA{64, 42, 28, 235}, color.RGBA{232, 206, 148, 235}, color.White)
		}
	}

	// 6. Golden Resonance Lanterns ("SWELL")
	for _, l := range s.lanterns {
		ly := l.y + math.Sin(l.phase)*20
		var img *ebiten.Image
		if l.spriteName != "" {
			img = g.propImage(l.spriteName)
		}
		if img == nil && g.assets != nil {
			img = g.assets.l8Lantern
		}
		drawPresetSprite(screen, g.assets, img, l.x, ly, 60, straightRGBA(242, 210, 142, 56), 0)
		drawRoundedPill(screen, face, "RETUNE", l.x, ly-44, 82, 20, color.RGBA{46, 34, 22, 235}, color.RGBA{232, 206, 148, 235}, color.RGBA{250, 238, 204, 255})
	}

	// 7. Golden Movement Roosters
	for _, r := range s.roosters {
		ry := r.y + math.Sin(r.phase)*28
		vector.DrawFilledCircle(screen, float32(r.x), float32(ry), 34, straightRGBA(244, 216, 142, 48), true)
		if g.assets != nil && g.assets.coin != nil {
			if cf := g.assets.coinFrame(g.frames); cf != nil {
				op := &ebiten.DrawImageOptions{}
				op.Filter = ebiten.FilterLinear
				op.GeoM.Translate(-float64(roosterFrmW)/2, -float64(cf.Bounds().Dy())/2)
				op.GeoM.Translate(r.x, ry)
				screen.DrawImage(cf, op)
			}
		} else {
			vector.DrawFilledCircle(screen, float32(r.x), float32(ry), 22, roosterYellow, true)
		}
		drawRoundedPill(screen, face, "NEXT PART ->", r.x, ry-46, 118, 22, color.RGBA{46, 32, 20, 238}, color.RGBA{232, 202, 128, 235}, color.RGBA{250, 236, 198, 255})
	}

	// 8. Luminous Modifier Orbs (premultiplied soft halo + crisp 3D rim)
	for _, o := range s.orbs {
		oy := o.y + math.Sin(o.phase)*22
		base := color.RGBA{92, 206, 184, 255}
		lbl := "PIZZICATO RUSH"
		if o.kind == l8ModEcho {
			base = color.RGBA{132, 174, 236, 255}
			lbl = "VELVET ECHO"
		} else if o.kind == l8ModKeyShift {
			base = color.RGBA{218, 128, 172, 255}
			lbl = "KEY SHIFT +5"
		} else if o.kind == l8ModShimmer {
			base = color.RGBA{128, 218, 242, 255}
			lbl = "STARLIGHT SHIMMER"
		} else if o.kind == l8ModTremolo {
			base = color.RGBA{168, 142, 240, 255}
			lbl = "SKY TREMOLO"
		} else if o.kind == l8ModHorizon {
			base = color.RGBA{232, 168, 108, 255}
			lbl = "HORIZON BLOOM"
		}
		oc := withAlpha(base, 64)
		bd := withAlpha(base, 235)
		vector.DrawFilledCircle(screen, float32(o.x), float32(oy), 36, oc, true)
		vector.StrokeCircle(screen, float32(o.x), float32(oy), 31, 1.8, withAlpha(base, 145), true)
		if g.assets != nil && g.assets.l8Orb != nil {
			drawScaledSprite(screen, g.assets.l8Orb, o.x, oy, 56)
		} else {
			vector.DrawFilledCircle(screen, float32(o.x), float32(oy), 19, bd, true)
		}
		pw := float32(126)
		if len(lbl) > 13 {
			pw = float32(len(lbl)*8 + 30)
		}
		drawRoundedPill(screen, face, lbl, o.x, oy-42, pw, 22, color.RGBA{26, 28, 40, 236}, base, color.White)
	}

	// 8a. Sculpted 3D Interactive Sky Spectacle Props (visual background fireworks/aurora/starfall/lanterns)
	for _, st := range s.skyTriggers {
		sy := st.y + math.Sin(st.phase)*18
		cx, cy := float32(st.x), float32(sy)
		pulse := float32(1.0 + 0.08*math.Sin(t*4.5+st.phase))
		switch st.kind {
		case l8SkyFirework:
			// 3D crimson-lacquered rocket cylinder + brass bands + conical cap + glowing fuse
			clr := color.RGBA{238, 186, 104, 235}
			vector.DrawFilledCircle(screen, cx, cy, 24*pulse, straightRGBA(198, 72, 68, 42), true)
			fillEllipse(screen, cx, cy+16, 12, 4, straightRGBA(12, 8, 6, 80))
			// Barrel left lit half / right shaded half
			vector.DrawFilledRect(screen, cx-7, cy-8, 7, 22, straightRGBA(212, 64, 68, 245), false)
			vector.DrawFilledRect(screen, cx, cy-8, 7, 22, straightRGBA(142, 32, 36, 245), false)
			// Gold bands
			vector.DrawFilledRect(screen, cx-7.5, cy-4, 15, 2.5, straightRGBA(246, 212, 118, 245), false)
			vector.DrawFilledRect(screen, cx-7.5, cy+7, 15, 2.5, straightRGBA(246, 212, 118, 245), false)
			// Conical brass nosecap
			var capPath vector.Path
			capPath.MoveTo(cx, cy-21)
			capPath.LineTo(cx+9, cy-8)
			capPath.LineTo(cx-9, cy-8)
			capPath.Close()
			fillPath(screen, &capPath, straightRGBA(236, 194, 98, 248))
			var capShade vector.Path
			capShade.MoveTo(cx, cy-21)
			capShade.LineTo(cx+9, cy-8)
			capShade.LineTo(cx, cy-8)
			capShade.Close()
			fillPath(screen, &capShade, straightRGBA(168, 122, 46, 210))
			// Fuse ember
			vector.StrokeLine(screen, cx, cy+14, cx+3, cy+19, 1.5, straightRGBA(186, 156, 112, 235), true)
			vector.DrawFilledCircle(screen, cx+3, cy+19, 2.8*pulse, straightRGBA(255, 228, 134, 240), true)
			drawRoundedPill(screen, face, "FIREWORKS", st.x, sy-34, 98, 20, color.RGBA{46, 24, 28, 232}, clr, color.RGBA{255, 242, 206, 255})
		case l8SkyAurora:
			// 3D 4-facet beveled crystal prism (distinct lit & shaded triangular facets)
			clr := color.RGBA{96, 218, 192, 235}
			vector.DrawFilledCircle(screen, cx, cy, 24*pulse, straightRGBA(88, 188, 198, 42), true)
			r := float32(17) * pulse
			var f1, f2, f3, f4 vector.Path
			f1.MoveTo(cx, cy-r)
			f1.LineTo(cx, cy)
			f1.LineTo(cx-r*0.76, cy)
			f1.Close()
			f2.MoveTo(cx, cy-r)
			f2.LineTo(cx+r*0.76, cy)
			f2.LineTo(cx, cy)
			f2.Close()
			f3.MoveTo(cx, cy+r)
			f3.LineTo(cx, cy)
			f3.LineTo(cx-r*0.76, cy)
			f3.Close()
			f4.MoveTo(cx, cy+r)
			f4.LineTo(cx+r*0.76, cy)
			f4.LineTo(cx, cy)
			f4.Close()
			fillPath(screen, &f1, straightRGBA(164, 242, 226, 242))
			fillPath(screen, &f2, straightRGBA(72, 188, 178, 242))
			fillPath(screen, &f3, straightRGBA(126, 118, 222, 242))
			fillPath(screen, &f4, straightRGBA(72, 66, 152, 242))
			vector.StrokeLine(screen, cx, cy-r, cx, cy+r, 1.4, straightRGBA(248, 252, 255, 190), true)
			drawRoundedPill(screen, face, "AURORA", st.x, sy-34, 86, 20, color.RGBA{22, 34, 48, 232}, clr, color.RGBA{228, 252, 246, 255})
		case l8SkyMeteor:
			// 3D tilted brushed-brass astrolabe ring + faceted star core
			clr := color.RGBA{148, 214, 242, 235}
			vector.DrawFilledCircle(screen, cx, cy, 24*pulse, straightRGBA(92, 168, 224, 42), true)
			// Rear shaded arc
			vector.StrokeCircle(screen, cx, cy, 16*pulse, 2.8, straightRGBA(92, 118, 148, 210), true)
			// Faceted core star
			var star vector.Path
			for i := 0; i < 8; i++ {
				rad := float32(10.5) * pulse
				if i%2 == 1 {
					rad = 4.5 * pulse
				}
				ang := t*1.6 + float64(i)*math.Pi/4.0
				px := cx + float32(math.Cos(ang))*rad
				py := cy + float32(math.Sin(ang))*rad
				if i == 0 {
					star.MoveTo(px, py)
				} else {
					star.LineTo(px, py)
				}
			}
			star.Close()
			fillPath(screen, &star, straightRGBA(236, 248, 255, 248))
			// Bright tilted front elliptical brass ring
			for i := 0; i < 12; i++ {
				a0 := float64(i) * math.Pi / 12.0
				a1 := float64(i+1) * math.Pi / 12.0
				x0 := cx + float32(math.Cos(a0)*20*float64(pulse))
				y0 := cy + float32(math.Sin(a0)*8*float64(pulse))
				x1 := cx + float32(math.Cos(a1)*20*float64(pulse))
				y1 := cy + float32(math.Sin(a1)*8*float64(pulse))
				vector.StrokeLine(screen, x0, y0, x1, y1, 2.4, straightRGBA(236, 206, 134, 240), true)
			}
			drawRoundedPill(screen, face, "STARFALL", st.x, sy-34, 90, 20, color.RGBA{22, 32, 48, 232}, clr, color.RGBA{232, 248, 255, 255})
		case l8SkyLanterns:
			// 3D festival paper lantern (carved wooden collars, curved ribbed amber barrel, warm candle core)
			clr := color.RGBA{242, 192, 114, 235}
			vector.DrawFilledCircle(screen, cx, cy, 24*pulse, straightRGBA(228, 152, 58, 42), true)
			fillEllipse(screen, cx, cy, 12.5, 13.5, straightRGBA(218, 138, 52, 245))
			fillEllipse(screen, cx-2.5, cy-1, 8.5, 12, straightRGBA(248, 196, 108, 240))
			fillEllipse(screen, cx-3, cy+1, 4.5, 6.5, straightRGBA(255, 242, 186, 210))
			vector.StrokeLine(screen, cx-5, cy-11, cx-5, cy+11, 1.0, straightRGBA(136, 76, 28, 145), true)
			vector.StrokeLine(screen, cx+4, cy-11, cx+4, cy+11, 1.0, straightRGBA(112, 60, 22, 165), true)
			vector.DrawFilledRect(screen, cx-8, cy-14.5, 16, 4, straightRGBA(66, 42, 22, 250), false)
			vector.DrawFilledRect(screen, cx-6, cy+10.5, 12, 3.5, straightRGBA(52, 32, 16, 250), false)
			drawRoundedPill(screen, face, "LANTERNS", st.x, sy-34, 92, 20, color.RGBA{46, 30, 18, 232}, clr, color.RGBA{255, 242, 212, 255})
		default:
			// 3D botanical emerald-gold sprouting bud & twin leaves (Wild Bloom on midground hills)
			clr := color.RGBA{128, 226, 168, 235}
			vector.DrawFilledCircle(screen, cx, cy, 24*pulse, straightRGBA(62, 178, 118, 44), true)
			vector.StrokeLine(screen, cx, cy+15, cx, cy-4, 2.8, straightRGBA(62, 148, 86, 245), true)
			// Twin sculpted leaves
			var lLeft, lRight vector.Path
			lLeft.MoveTo(cx, cy+6)
			lLeft.LineTo(cx-15*pulse, cy-2)
			lLeft.LineTo(cx-2, cy-4)
			lLeft.Close()
			lRight.MoveTo(cx, cy+4)
			lRight.LineTo(cx+15*pulse, cy-4)
			lRight.LineTo(cx+2, cy-6)
			lRight.Close()
			fillPath(screen, &lLeft, straightRGBA(72, 182, 108, 245))
			fillPath(screen, &lRight, straightRGBA(52, 148, 88, 245))
			// Blooming flower bud crown
			for p := 0; p < 5; p++ {
				ang := -math.Pi/2 + float64(p)*2*math.Pi/5.0
				px := cx + float32(math.Cos(ang))*7*pulse
				py := (cy - 10) + float32(math.Sin(ang))*7*pulse
				vector.DrawFilledCircle(screen, px, py, 4.5, straightRGBA(244, 178, 192, 245), true)
			}
			vector.DrawFilledCircle(screen, cx, cy-10, 3.8, straightRGBA(252, 218, 104, 250), true)
			drawRoundedPill(screen, face, "WILD BLOOM", st.x, sy-34, 104, 20, color.RGBA{22, 42, 30, 232}, clr, color.RGBA{226, 252, 236, 255})
		}
	}

	// 8b. Zippy Golden Finale Bonus Roosters (unlock Finale Send-Off Intensity Lv 1..3)
	for _, e := range s.encores {
		ey := e.y
		if ey <= 0 {
			ey = e.baseY + math.Sin(e.phase)*68
		}
		bursting := e.burstTicks > 0
		if e.trailLen >= 2 {
			for k := 0; k < e.trailLen-1; k++ {
				frac := 1.0 - float64(k)/float64(e.trailLen)
				w := float32(2.0 + frac*9.0)
				tc := straightRGBA(240, 206, 118, uint8(frac*110))
				if bursting {
					tc = straightRGBA(255, 238, 182, uint8(frac*155))
					w *= 1.25
				} else if e.tierNum >= 3 {
					tc = straightRGBA(138, 224, 214, uint8(frac*125))
				}
				vector.StrokeLine(screen, float32(e.trailX[k]), float32(e.trailY[k]), float32(e.trailX[k+1]), float32(e.trailY[k+1]), w, tc, true)
				vector.DrawFilledCircle(screen, float32(e.trailX[k+1]), float32(e.trailY[k+1]), float32(1.2+frac*4.8), tc, true)
			}
		}
		pulse := float32(1.0 + 0.10*math.Sin(t*(7.5+float64(e.tierNum)*2.2)))
		if bursting {
			pulse *= 1.12
		}
		glowClr := straightRGBA(242, 206, 118, 56)
		rimClr := straightRGBA(246, 218, 132, 235)
		if e.tierNum == 2 {
			glowClr = straightRGBA(246, 214, 128, 66)
			rimClr = straightRGBA(252, 224, 128, 245)
		} else if e.tierNum >= 3 {
			glowClr = straightRGBA(132, 224, 212, 74)
			rimClr = straightRGBA(158, 236, 224, 248)
		}
		cx, cy := float32(e.x), float32(ey)
		vector.DrawFilledCircle(screen, cx, cy, 34*pulse, glowClr, true)
		vector.StrokeCircle(screen, cx, cy, 30*pulse, 2.2, rimClr, true)
		if e.tierNum >= 2 {
			orbits := e.tierNum
			for i := 0; i < orbits; i++ {
				oa := t*(4.8+float64(e.tierNum)*0.8) + float64(i)*2.0*math.Pi/float64(orbits)
				sx := cx + float32(math.Cos(oa))*34*pulse
				sy := cy + float32(math.Sin(oa))*34*pulse
				vector.DrawFilledCircle(screen, sx, sy, 3.2, straightRGBA(255, 248, 218, 240), true)
			}
		}
		// Animated flapping Golden Rooster tilted slightly into its vertical dive/climb
		flapSpeed := 2
		if bursting {
			flapSpeed = 3
		}
		tilt := math.Max(-0.32, math.Min(0.32, math.Cos(e.phase)*0.24))
		if g.assets != nil && g.assets.coin != nil {
			if cf := g.assets.coinFrame(g.frames * flapSpeed); cf != nil {
				b := cf.Bounds()
				op := &ebiten.DrawImageOptions{}
				op.Filter = ebiten.FilterLinear
				op.GeoM.Translate(-float64(b.Dx())/2, -float64(b.Dy())/2)
				op.GeoM.Scale(1.08, 1.08)
				op.GeoM.Rotate(tilt)
				op.GeoM.Translate(e.x, ey)
				screen.DrawImage(cf, op)
			}
		} else {
			vector.DrawFilledCircle(screen, cx, cy, 18, roosterYellow, true)
		}
		roman := "ROOSTER I"
		if e.tierNum == 2 {
			roman = "ROOSTER II"
		} else if e.tierNum >= 3 {
			roman = "ROOSTER III"
		}
		drawRoundedPill(screen, face, roman, e.x, ey-44, 108, 20, color.RGBA{56, 38, 18, 240}, rimClr, color.RGBA{255, 244, 208, 255})
	}

	// 9. Aggressive Full-Y Charging Multi-Goats (Windup telegraph aim line + frantic Charge speed lines!)
	for i := range s.goats {
		gt := &s.goats[i]
		if !gt.active {
			continue
		}
		sc := gt.scale
		if sc <= 0 {
			sc = 1.32
		}
		gx, gy := gt.x+ox, gt.y+oy
		sx, sy, rot := sc, sc, 0.0
		animFrames := g.frames
		gc := straightRGBA(186, 48, 52, 72)
		goatLbl := "DISCORD GOAT"

		if gt.vaulted {
			goatLbl = "DODGED!"
			gc = straightRGBA(128, 214, 192, 68)
			rot = gt.rot
		} else if s.ending == l8EndCollapse {
			goatLbl = "DISCORD!"
		} else if gt.phase == l8GoatWindup {
			sx *= 0.88
			sy *= 1.12
			rot = -0.10
			goatLbl = "LOCKED!"
			for lx := gx - 42; lx > l8PlayheadX-10; lx -= 28 {
				xEnd := lx - 14
				if xEnd < l8PlayheadX-10 {
					xEnd = l8PlayheadX - 10
				}
				vector.StrokeLine(screen, float32(lx), float32(gy), float32(xEnd), float32(gy), 2.6, straightRGBA(222, 62, 68, 175), true)
			}
			pulse := float32(math.Abs(math.Sin(float64(g.frames) * 0.45)))
			vector.DrawFilledCircle(screen, float32(gx+32*sc), float32(gy+28), 7+5*pulse, straightRGBA(226, 202, 168, 135), true)
			drawRoundedPill(screen, face, "!", gx, gy-float64(82*sc), 34, 24, color.RGBA{186, 44, 48, 240}, color.RGBA{255, 255, 255, 255}, color.White)
		} else if gt.phase == l8GoatCharge {
			sx *= 1.18
			sy *= 0.88
			rot = -0.16
			animFrames = g.frames * 2
			goatLbl = "CHARGING!"
			for j := 0; j < 3; j++ {
				ly := float32(gy - 14 + float64(j)*15)
				vector.StrokeLine(screen, float32(gx+44*sc), ly, float32(gx+96*sc+float64(j*12)), ly, 3.0, straightRGBA(238, 92, 78, 185), true)
			}
		}

		pulse := float32(1.0 + 0.12*math.Sin(float64(g.frames)*0.26))
		vector.DrawFilledCircle(screen, float32(gx), float32(gy), float32(42*sc)*pulse, gc, true)
		ringClr := straightRGBA(232, 186, 168, 180)
		if gt.recoilTicks > 0 {
			ringClr = straightRGBA(255, 255, 255, 220)
			if (gt.recoilTicks/2)%2 == 0 {
				ringClr = straightRGBA(228, 62, 68, 235)
			}
		}
		vector.StrokeCircle(screen, float32(gx), float32(gy), float32(46*sc)*pulse, 2.6, ringClr, true)
		if g.assets != nil && g.assets.hater != nil {
			if gf := g.assets.haterFrame(animFrames); gf != nil {
				b := gf.Bounds()
				op := &ebiten.DrawImageOptions{}
				op.Filter = ebiten.FilterLinear
				op.GeoM.Translate(-float64(b.Dx())/2, -float64(b.Dy())/2)
				op.GeoM.Scale(sx, sy)
				op.GeoM.Rotate(rot)
				op.GeoM.Translate(gx, gy)
				screen.DrawImage(gf, op)
			}
		}
		drawRoundedPill(screen, face, goatLbl, gx, gy-float64(54*sc), 132, 22, color.RGBA{46, 22, 26, 236}, color.RGBA{228, 132, 128, 235}, color.White)
	}

	// 10. Soaring Donkey dust trail + Animated Donkey
	for _, td := range s.donkeyTrail {
		if td.alpha > 0.02 {
			vector.DrawFilledCircle(screen, float32(td.x+ox), float32(td.y+oy), float32(3.5+td.alpha*4.5), withAlpha(td.clr, uint8(td.alpha*135)), true)
		}
	}
	dx, dy := l8PlayheadX+ox, l8DonkeyBaseY+s.donkeyY+oy
	if s.celebrateTicks > 0 {
		vector.DrawFilledCircle(screen, float32(dx), float32(dy-6), 58, straightRGBA(246, 218, 128, 48), true)
	}
	// Active 12x (3-phrase) Chorus Magnet halo & tractor arcs pulling Roosters & Visual Sky Triggers
	if s.chorusMagnetTicks > 0 {
		pulse := 0.78 + 0.22*math.Sin(t*6.4)
		if s.chorusMagnetTicks < 120 && (s.chorusMagnetTicks/8)%2 == 0 {
			pulse *= 0.44
		}
		drawMagArc := func(tx, ty float64) {
			mx := (dx+tx)*0.5
			my := (dy+ty)*0.5 - 28.0
			const segs = 12
			for k := 0; k < segs; k += 2 {
				u0 := float64(k) / float64(segs)
				u1 := math.Min(1.0, float64(k+1)/float64(segs))
				x0 := (1-u0)*(1-u0)*tx + 2*(1-u0)*u0*mx + u0*u0*dx
				y0 := (1-u0)*(1-u0)*ty + 2*(1-u0)*u0*my + u0*u0*dy
				x1 := (1-u1)*(1-u1)*tx + 2*(1-u1)*u1*mx + u1*u1*dx
				y1 := (1-u1)*(1-u1)*ty + 2*(1-u1)*u1*my + u1*u1*dy
				vector.StrokeLine(screen, float32(x0), float32(y0), float32(x1), float32(y1), 2.4, straightRGBA(146, 244, 222, uint8(168*pulse)), true)
			}
			for j := 0; j < 2; j++ {
				u := math.Mod(t*1.9+float64(j)*0.5, 1.0)
				bx := (1-u)*(1-u)*tx + 2*(1-u)*u*mx + u*u*dx
				by := (1-u)*(1-u)*ty + 2*(1-u)*u*my + u*u*dy
				vector.DrawFilledCircle(screen, float32(bx), float32(by), 4.0, straightRGBA(252, 226, 138, uint8(230*pulse)), true)
			}
		}
		for i := range s.roosters {
			r := &s.roosters[i]
			if !r.caught && r.x > l8PlayheadX-50 && r.x < worldW+40 {
				drawMagArc(r.x, r.y+math.Sin(r.phase)*28)
			}
		}
		for i := range s.encores {
			e := &s.encores[i]
			if !e.caught && e.x > l8PlayheadX-50 && e.x < worldW+40 {
				drawMagArc(e.x, e.y)
			}
		}
		for i := range s.skyTriggers {
			st := &s.skyTriggers[i]
			if !st.caught && st.x > l8PlayheadX-50 && st.x < worldW+40 {
				drawMagArc(st.x, st.y+math.Sin(st.phase)*18)
			}
		}
		vector.DrawFilledCircle(screen, float32(dx), float32(dy-4), 60, straightRGBA(112, 232, 210, uint8(34*pulse)), true)
		vector.StrokeCircle(screen, float32(dx), float32(dy-4), 62, 2.8, straightRGBA(146, 244, 222, uint8(215*pulse)), true)
		vector.StrokeCircle(screen, float32(dx), float32(dy-4), 54, 2.0, straightRGBA(202, 148, 252, uint8(192*pulse)), true)
		for k := 0; k < 3; k++ {
			ang := t*3.4 + float64(k)*2*math.Pi/3.0
			oxS := float32(dx + math.Cos(ang)*61.0)
			oyS := float32(dy - 4 + math.Sin(ang)*61.0)
			vector.DrawFilledCircle(screen, oxS, oyS, 5.4, straightRGBA(252, 226, 138, uint8(118*pulse)), true)
			vector.DrawFilledCircle(screen, oxS, oyS, 2.9, straightRGBA(255, 252, 232, uint8(242*pulse)), true)
		}
	} else if s.chorusCombo > 0 && s.ending == l8EndNone {
		// Subtle escalating combo shimmer & orbiting sparkle beads per completed phrase (1/3, 2/3)
		phrases := (s.chorusCombo % l8ChorusMagnetTarget) / 4
		if phrases > 0 {
			vector.StrokeCircle(screen, float32(dx), float32(dy-4), 56, 1.5, straightRGBA(136, 232, 214, uint8(60+phrases*35)), true)
			for k := 0; k < phrases; k++ {
				ang := t*2.4 + float64(k)*math.Pi
				oxS := float32(dx + math.Cos(ang)*56.0)
				oyS := float32(dy - 4 + math.Sin(ang)*56.0)
				vector.DrawFilledCircle(screen, oxS, oyS, 3.6, straightRGBA(252, 226, 138, 215), true)
			}
		}
	}
	if s.chorusMagnetFlash > 0 {
		fp := 1.0 - float64(s.chorusMagnetFlash)/34.0
		fr := float32(54.0 + fp*92.0)
		fa := uint8((1.0 - fp) * 218.0)
		vector.StrokeCircle(screen, float32(dx), float32(dy-4), fr, 4.2*float32(1.0-fp*0.6), straightRGBA(252, 228, 138, fa), true)
	}
	if donkeyFrame := g.pickLevel8DonkeyFrame(); donkeyFrame != nil {
		b := donkeyFrame.Bounds()
		sc := 1.0
		if s.celebrateTicks > 0 {
			sc = 1.0 + 0.14*math.Abs(math.Sin(float64(s.celebrateTicks)*0.22))
		}
		op := &ebiten.DrawImageOptions{}
		op.Filter = ebiten.FilterLinear
		op.GeoM.Translate(-float64(b.Dx())/2, -float64(b.Dy()))
		if sc != 1.0 {
			op.GeoM.Scale(sc, sc)
		}
		if s.donkeyY < -4 && s.celebrateTicks == 0 && s.goatBumpTicks == 0 && s.ending == l8EndNone {
			tilt := math.Max(-0.24, math.Min(0.18, s.donkeyVY*0.00042))
			op.GeoM.Rotate(tilt)
		}
		op.GeoM.Translate(dx, dy+42)
		screen.DrawImage(donkeyFrame, op)
		if s.swirlyEyes && donkeyFrame != g.assets.pinkieOops {
			if s.celebrateTicks > 0 || s.ending == l8EndWin {
				lx, ly := op.GeoM.Apply(69.5, 30.0)
				rx, ry := op.GeoM.Apply(81.5, 29.0)
				drawSwirlyEye(screen, float32(lx), float32(ly), float32(5.8*sc), float64(g.frames)*0.24)
				drawSwirlyEye(screen, float32(rx), float32(ry), float32(5.8*sc), -float64(g.frames)*0.24)
			} else {
				ex, ey := op.GeoM.Apply(90.5, 35.5)
				drawSwirlyEye(screen, float32(ex), float32(ey), float32(5.6*sc), float64(g.frames)*0.24)
			}
			sx, sy := op.GeoM.Apply(84.0, 12.0)
			drawDizzyStar(screen, float32(sx+math.Cos(t*5)*5), float32(sy+math.Sin(t*5)*3), float32(8.5*sc), t*2.4, straightRGBA(126, 232, 248, 235))
		}
	}
	if s.chorusMagnetTicks == 0 && s.chorusCombo%l8ChorusMagnetTarget > 0 && s.ending == l8EndNone {
		mod := s.chorusCombo % l8ChorusMagnetTarget
		donePhrases := mod / 4
		inPhrase := mod % 4
		for k := 0; k < 3; k++ {
			px := float32(dx) + float32(k-1)*16
			py := float32(dy - 66)
			vector.DrawFilledCircle(screen, px, py, 5.8, straightRGBA(24, 28, 34, 210), true)
			if k < donePhrases {
				vector.DrawFilledCircle(screen, px, py, 4.4, straightRGBA(252, 224, 134, 245), true)
			} else if k == donePhrases && inPhrase > 0 {
				r := float32(1.8 + float64(inPhrase)*0.75)
				vector.DrawFilledCircle(screen, px, py, r, straightRGBA(136, 240, 218, 242), true)
				vector.StrokeCircle(screen, px, py, 4.4, 1.2, straightRGBA(136, 240, 218, 185), true)
			} else {
				vector.StrokeCircle(screen, px, py, 4.4, 1.2, straightRGBA(168, 198, 206, 155), true)
			}
		}
	}
	if s.jumpStrain > 0.65 && s.ending == l8EndNone {
		drawRoundedPill(screen, face, "REST ON STAGE", dx, dy-72, 128, 22, color.RGBA{56, 36, 78, 234}, color.RGBA{188, 148, 255, 235}, color.White)
	}

	// 11. Delicate localized shockwave rings, sparkles & rising callout popups
	for _, rng := range s.rings {
		prog := 1.0 - float64(rng.life)/float64(rng.maxLife)
		rad := float32(18) + float32(prog)*rng.maxR
		vector.StrokeCircle(screen, float32(rng.x), float32(rng.y), rad, 3.0, withAlpha(rng.clr, uint8((1.0-prog)*145)), true)
		if rad > 26 {
			vector.StrokeCircle(screen, float32(rng.x), float32(rng.y), rad*0.68, 1.8, straightRGBA(255, 248, 226, uint8((1.0-prog)*110)), true)
		}
	}
	for _, sp := range s.sparkles {
		a := float64(sp.life) / float64(sp.maxLife)
		vector.DrawFilledCircle(screen, float32(sp.x), float32(sp.y), sp.size*float32(0.5+0.55*a), withAlpha(sp.clr, uint8(a*195)), true)
	}
	for _, pop := range s.popups {
		a := float64(pop.life) / float64(pop.maxLife)
		bg := color.RGBA{30, 22, 20, uint8(math.Min(1, a*1.4) * 238)}
		bd := withAlpha(pop.clr, uint8(math.Min(1, a*1.4)*235))
		fg := withAlpha(pop.clr, uint8(math.Min(1, a*1.5)*255))
		w := float32(len(pop.text)*9 + 38)
		if w < 126 {
			w = 126
		}
		drawRoundedPill(screen, face, pop.text, pop.x, pop.y, w, 28, bg, bd, fg)
	}

	// Delicate 5px translucent edge vignette flash on impact
	if s.hitFlashTicks > 0 {
		fa := float64(s.hitFlashTicks) / 14.0
		fc := withAlpha(s.hitFlashClr, uint8(fa*68))
		bt := float32(5)
		vector.DrawFilledRect(screen, 0, 0, worldW, bt, fc, false)
		vector.DrawFilledRect(screen, 0, worldH-bt, worldW, bt, fc, false)
		vector.DrawFilledRect(screen, 0, 0, bt, worldH, fc, false)
		vector.DrawFilledRect(screen, worldW-bt, 0, bt, worldH, fc, false)
	}

	if s.hoverValid && s.ending == l8EndNone && !g.controls().isMobile() {
		vector.StrokeCircle(screen, float32(s.hoverX), float32(s.hoverY), 24, 2.0, straightRGBA(242, 232, 206, 175), true)
	}

	// 12. Fixed 4 Illustrated Instrument Medallions (Contrabass, Cello, Violin, Pizzicato)
	xs, cy, _ := s.medallionLayout()
	for i := l8VoiceSlot(0); i < l8NumSlots; i++ {
		sp := l8Slots[i]
		var icon *ebiten.Image
		if g.assets != nil {
			icon = g.assets.l8InstIcons[sp.icon]
		}
		active := s.spotlight == i
		dimmed := false
		badge := "LEAD"
		if s.flourishMode == l8BreakSoloCut {
			active = i == s.soloCutSlot
			dimmed = !active
			badge = "SOLO"
		} else if s.flourishMode == l8BreakDuoCut {
			active = i == s.soloCutSlot || i == s.duoCutSlot
			dimmed = !active
			badge = "DUO"
		}
		drawInstrumentMedallion(screen, face, sp.name, chamber.Catalog[sp.inst], icon, xs[i], cy, active, s.slotPulse[i], badge, dimmed)
	}

	// 12b. Twin ornate vertical meters on left margin: FINALE (cx=36) & DISCORD (cx=92)
	dispDiscord := s.discord
	dispFinale := s.encoreMeterFill
	discordSpotlight := false
	finaleSpotlight := false
	if s.introTicks > 0 && s.preIntroTicks <= 0 {
		elapsed := l8IntroDurTicks - s.introTicks
		if elapsed >= 2*l8IntroStepTicks && elapsed < 3*l8IntroStepTicks {
			discordSpotlight = true
			p := float64(elapsed-2*l8IntroStepTicks) / float64(l8IntroStepTicks)
			dispDiscord = 0.78 * math.Sin(p*math.Pi)
		} else if elapsed >= 3*l8IntroStepTicks && elapsed < l8IntroZoomTicks {
			finaleSpotlight = true
			p := float64(elapsed-3*l8IntroStepTicks) / float64(l8IntroStepTicks)
			dispFinale = math.Max(dispFinale, 0.85*math.Sin(p*math.Pi))
		}
	}
	drawLevel8EncoreMeter(screen, face, s, t, dispFinale, finaleSpotlight)
	drawLevel8DiscordMeter(screen, face, s, t, dispDiscord, discordSpotlight)

	// 13. Top Movement Progress Bar (LV 8/8 · I · II · III · IV · V), Score, Bad Goat Counter & Finish
	remSecs := (s.totalTicks - s.ticks) / 60
	if remSecs < 0 {
		remSecs = 0
	}
	spec := s.currentMovement()
	hdr := fmt.Sprintf("LV 8/8 · %d:%02d · %s · %s", remSecs/60, remSecs%60, spec.Roman, spec.Name)
	drawRoundedPill(screen, face, hdr, 168, 32, 312, 34, color.RGBA{38, 28, 22, 222}, color.RGBA{218, 178, 86, 235}, roosterYellow)
	drawRoundedPill(screen, face, fmt.Sprintf("SCORE %d", g.score), 404, 32, 132, 34, color.RGBA{38, 28, 22, 222}, color.RGBA{218, 178, 86, 235}, color.White)

	romans := [5]string{"I", "II", "III", "IV", "V"}
	pipStart := 544.0
	pipStep := 58.0
	vector.StrokeLine(screen, float32(pipStart), 32, float32(pipStart+4*pipStep), 32, 3.0, color.RGBA{112, 86, 48, 200}, true)
	for i := 0; i < 5; i++ {
		px := pipStart + float64(i)*pipStep
		fill := color.RGBA{62, 46, 32, 235}
		rim := color.RGBA{168, 132, 68, 235}
		fg := color.Color(color.RGBA{214, 196, 158, 255})
		if i < s.movement {
			fill = color.RGBA{58, 126, 78, 240}
			rim = roosterYellow
			fg = color.White
		} else if i == s.movement {
			fill = color.RGBA{186, 132, 36, 245}
			rim = roosterYellow
			fg = color.White
		}
		vector.DrawFilledCircle(screen, float32(px), 32, 16, rim, true)
		vector.DrawFilledCircle(screen, float32(px), 32, 13.5, fill, true)
		drawCenteredText(screen, face, romans[i], px, 32, fg)
	}

	// Bad Goat hit counter (top-right, crimson — Goats are penalties, never trophies!)
	goatBg := color.RGBA{68, 24, 28, 232}
	goatBd := color.RGBA{204, 86, 86, 230}
	if s.goatHitFlash > 0 && (s.goatHitFlash/3)%2 == 0 {
		goatBg = color.RGBA{196, 42, 46, 248}
		goatBd = color.RGBA{255, 224, 220, 255}
	}
	drawRoundedPill(screen, face, "", 964, 32, 156, 36, goatBg, goatBd, color.White)
	if g.assets != nil && g.assets.hater != nil {
		drawScaledSprite(screen, g.assets.haterFrame(g.frames), 908, 32, 28)
	}
	drawCenteredText(screen, face, fmt.Sprintf("GOATS x%d", g.run.l8GoatHits), 980, 32, color.White)

	drawRoundedPill(screen, face, "FINISH", float64(worldW-94), 32, 148, 40, color.RGBA{148, 52, 46, 230}, roosterYellow, color.White)

	// Row 1 (y=74): Simultaneous color-coded Live State Readout Chips (never hide each other!).
	type stateChip struct {
		text string
		bg   color.RGBA
		bd   color.RGBA
		fg   color.RGBA
	}
	var chips []stateChip
	if s.goatCurse != l8CurseNone && s.curseTicks > 0 {
		pct := int(math.Round(s.timeWarpMult * 100))
		lbl := fmt.Sprintf("CURSE: OUT OF TUNE! %ds", s.curseTicks/60)
		if s.goatCurse == l8CurseDrag {
			lbl = fmt.Sprintf("TIME DRAG (%d%%) %ds", pct, s.curseTicks/60)
		} else if s.goatCurse == l8CurseShatter {
			lbl = fmt.Sprintf("TIME WARP (%d%%) %ds", pct, s.curseTicks/60)
		}
		bg := color.RGBA{128, 26, 36, 242}
		if (g.frames/10)%2 == 0 {
			bg = color.RGBA{168, 34, 42, 248}
		}
		chips = append(chips, stateChip{lbl, bg, color.RGBA{244, 148, 142, 245}, color.RGBA{255, 255, 255, 255}})
	} else if s.swirlyEyes {
		chips = append(chips, stateChip{"DIZZY · CATCH RETUNE", color.RGBA{96, 36, 76, 240}, color.RGBA{236, 152, 224, 245}, color.RGBA{255, 242, 252, 255}})
	}
	switch {
	case s.flourishMode == l8BreakSoloCut:
		chips = append(chips, stateChip{"SOLO: " + strings.ToUpper(l8Slots[s.soloCutSlot].name), color.RGBA{72, 48, 20, 240}, roosterYellow, roosterYellow})
	case s.flourishMode == l8BreakDuoCut:
		chips = append(chips, stateChip{"DUO: " + strings.ToUpper(l8Slots[s.soloCutSlot].name) + " + " + strings.ToUpper(l8Slots[s.duoCutSlot].name), color.RGBA{66, 48, 24, 240}, roosterYellow, color.RGBA{255, 240, 186, 255}})
	case s.choirSurgeTicks > 0:
		chips = append(chips, stateChip{"CHORUS + STRINGS", color.RGBA{44, 52, 92, 240}, color.RGBA{148, 224, 214, 245}, color.RGBA{236, 248, 248, 255}})
	default:
		chips = append(chips, stateChip{ensembleTextureLabel(s.activeTexture), color.RGBA{36, 32, 28, 232}, color.RGBA{214, 192, 142, 235}, color.RGBA{246, 236, 212, 255}})
	}
	if s.chorusMagnetTicks > 0 {
		chips = append(chips, stateChip{
			fmt.Sprintf("ROOSTER MAGNET %ds", (s.chorusMagnetTicks+59)/60),
			color.RGBA{24, 72, 78, 242}, color.RGBA{146, 244, 222, 248}, color.RGBA{242, 255, 248, 255},
		})
	} else if s.chorusCombo%l8ChorusMagnetTarget > 0 {
		chips = append(chips, stateChip{
			fmt.Sprintf("CHORUS %d/%d", s.chorusCombo%l8ChorusMagnetTarget, l8ChorusMagnetTarget),
			color.RGBA{34, 54, 76, 238}, color.RGBA{132, 224, 212, 240}, color.RGBA{234, 248, 248, 255},
		})
	}
	if s.activeStyle != l8StyleNormal {
		chips = append(chips, stateChip{"STYLE: " + measureStyleLabel(s.activeStyle), color.RGBA{40, 50, 76, 240}, color.RGBA{226, 202, 146, 240}, color.RGBA{255, 255, 255, 255}})
	}
	if s.modKind != l8ModNone && s.modTicks > 0 {
		lbl := fmt.Sprintf("PIZZICATO RUSH %ds", s.modTicks/60)
		bg := color.RGBA{30, 88, 82, 238}
		bd := color.RGBA{112, 218, 196, 240}
		if s.modKind == l8ModEcho {
			lbl = fmt.Sprintf("VELVET ECHO %ds", s.modTicks/60)
			bg = color.RGBA{36, 52, 92, 238}
			bd = color.RGBA{164, 194, 242, 240}
		} else if s.modKind == l8ModKeyShift {
			lbl = fmt.Sprintf("KEY SHIFT +5 %ds", s.modTicks/60)
			bg = color.RGBA{92, 46, 78, 238}
			bd = color.RGBA{226, 152, 186, 240}
		} else if s.modKind == l8ModShimmer {
			lbl = fmt.Sprintf("STARLIGHT SHIMMER %ds", s.modTicks/60)
			bg = color.RGBA{32, 62, 92, 238}
			bd = color.RGBA{184, 236, 248, 240}
		} else if s.modKind == l8ModTremolo {
			lbl = fmt.Sprintf("SKY TREMOLO %ds", s.modTicks/60)
			bg = color.RGBA{58, 42, 96, 238}
			bd = color.RGBA{204, 184, 248, 240}
		} else if s.modKind == l8ModHorizon {
			lbl = fmt.Sprintf("HORIZON BLOOM %ds", s.modTicks/60)
			bg = color.RGBA{78, 46, 36, 238}
			bd = color.RGBA{244, 198, 152, 240}
		}
		chips = append(chips, stateChip{lbl, bg, bd, color.RGBA{255, 255, 255, 255}})
	}
	const chipGap = 10.0
	widths := make([]float64, len(chips))
	totalW := 0.0
	for i, ch := range chips {
		w := float64(len(ch.text)*9 + 34)
		if w < 150 {
			w = 150
		}
		widths[i] = w
		totalW += w
		if i > 0 {
			totalW += chipGap
		}
	}
	curX := worldW*0.5 - totalW*0.5
	for i, ch := range chips {
		w := widths[i]
		drawRoundedPill(screen, face, ch.text, curX+w*0.5, 74, float32(w), 30, ch.bg, ch.bd, ch.fg)
		curX += w + chipGap
	}

	// Row 2 (y=114): Dedicated high-contrast Walkthrough / Action Banner (auto-sized so phrases never clip!).
	if s.bannerTick > 0 && s.banner != "" && s.introTicks <= 0 {
		bFace := subFace
		var btw float64
		if bFace != nil {
			btw, _ = text.Measure(s.banner, bFace, 0)
			if btw > worldW-110 && face != nil {
				bFace = face
				btw, _ = text.Measure(s.banner, bFace, 0)
			}
		} else {
			btw = float64(len(s.banner) * 11)
		}
		bw := float32(math.Max(640, math.Min(worldW-60, btw+68)))
		bh := float32(36)
		bx, by := float32(worldW/2)-bw/2, float32(114)-bh/2
		vector.DrawFilledRect(screen, bx-2, by-2, bw+4, bh+4, color.RGBA{244, 212, 128, 245}, false)
		vector.DrawFilledRect(screen, bx, by, bw, bh, color.RGBA{24, 18, 14, 240}, false)
		vector.DrawFilledRect(screen, bx, by, 6, bh, color.RGBA{244, 212, 128, 255}, false)
		drawCenteredText(screen, bFace, s.banner, worldW/2+3, 114, color.RGBA{252, 242, 214, 255})
	}
}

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
	drawGrainOverlay(screen, uiBrushedGrain, x0-7, yTop-6, inner+14, tubeH+12, 0.32)
	vector.StrokeRect(screen, x0-7, yTop-6, inner+14, tubeH+12, 2.4, straightRGBA(222, 184, 98, 245), false)
	vector.StrokeRect(screen, x0-2, yTop-2, inner+4, tubeH+4, 1.4, straightRGBA(136, 102, 52, 225), false)
	for _, rv := range [4][2]float32{{x0 - 4, yTop + 4}, {x1 + 4, yTop + 4}, {x0 - 4, yBot - 4}, {x1 + 4, yBot - 4}} {
		vector.DrawFilledCircle(screen, rv[0], rv[1], 2.0, straightRGBA(246, 218, 138, 235), true)
	}
	// Dark translucent cylindrical glass chamber interior
	vector.DrawFilledRect(screen, x0, yTop, inner, tubeH, straightRGBA(20, 16, 18, 232), false)
	for i := 1; i < 18; i++ {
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
		const bandH = float32(6)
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
			vector.DrawFilledCircle(screen, px, py, pr, straightRGBA(255, 250, 226, 155), true)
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
		vector.StrokeLine(screen, x0, fillY, x1, fillY, 2.0, straightRGBA(255, 252, 236, 220), true)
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
			vector.StrokeLine(screen, cx, crownY, rx, ry, 2.0, straightRGBA(246, 224, 152, 165), true)
		}
	}
	crownClr := straightRGBA(132, 102, 58, 240)
	if s.finaleTier >= 1 {
		crownClr = straightRGBA(236, 196, 104, 248)
	}
	if s.finaleTier >= 3 {
		crownClr = straightRGBA(146, 232, 218, 250)
	}
	vector.DrawFilledCircle(screen, cx, crownY+1.5, 12.5, straightRGBA(16, 10, 6, 180), true)
	vector.DrawFilledCircle(screen, cx, crownY, 12, straightRGBA(40, 28, 18, 245), true)
	vector.StrokeCircle(screen, cx, crownY, 12, 2.2, crownClr, true)
	vector.DrawFilledCircle(screen, cx, crownY, 5.5, crownClr, true)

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
		vector.DrawFilledCircle(screen, nx, ny+1.5, nr+1.5, straightRGBA(16, 10, 6, 140), true)
		fillPath(screen, &fTop, litClr)
		fillPath(screen, &fBot, shadeClr)
		vector.StrokeLine(screen, nx, ny-nr, nx+nr, ny, 1.5, bandClr, true)
		vector.StrokeLine(screen, nx+nr, ny, nx, ny+nr, 1.5, bandClr, true)
		vector.StrokeLine(screen, nx, ny+nr, nx-nr, ny, 1.5, bandClr, true)
		vector.StrokeLine(screen, nx-nr, ny, nx, ny-nr, 1.5, bandClr, true)
		drawShadowedText(screen, face, tierLabels[i], float64(nx), float64(ny), fg)

		if unlocked && s.finaleTier == tier && s.encoreMeterFlash > 0 {
			prog := float32(1.0 - flashFrac)
			ringR := 14.0 + prog*34.0
			vector.StrokeCircle(screen, cx, ry, ringR, 2.8, straightRGBA(248, 224, 146, uint8(flashFrac*165)), true)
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
	drawGrainOverlay(screen, uiBrushedGrain, x0-7, yTop-6, inner+14, tubeH+12, 0.32)
	rimClr := straightRGBA(218, 178, 86, 240)
	if d > 0.05 || spotlight {
		rimClr = straightRGBA(234, 108, 102, 248)
	}
	vector.StrokeRect(screen, x0-7, yTop-6, inner+14, tubeH+12, 2.2, rimClr, false)
	vector.StrokeRect(screen, x0-2, yTop-2, inner+4, tubeH+4, 1.3, straightRGBA(136, 82, 74, 225), false)
	vector.DrawFilledRect(screen, x0, yTop, inner, tubeH, straightRGBA(20, 26, 24, 232), false)
	for i := 1; i < 12; i++ {
		ty := yBot - float32(i)*tubeH/12.0
		tw := float32(4.5)
		if i%3 == 0 {
			tw = 8
		}
		vector.StrokeLine(screen, x0+1, ty, x0+1+tw, ty, 1.1, straightRGBA(198, 142, 134, 92), false)
		vector.StrokeLine(screen, x1-1-tw, ty, x1-1, ty, 1.1, straightRGBA(198, 142, 134, 92), false)
	}

	if fillH > 2 {
		const bandH = float32(6)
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
		vector.StrokeLine(screen, x0, fillY, x1, fillY, 2.2, straightRGBA(255, 198, 182, 232), true)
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
	vector.DrawFilledCircle(screen, cx, jewelY+1.5, 11.5, straightRGBA(16, 10, 6, 180), true)
	vector.DrawFilledCircle(screen, cx, jewelY, 11, straightRGBA(38, 22, 20, 245), true)
	vector.StrokeCircle(screen, cx, jewelY, 11, 2.0, jewelClr, true)
	vector.DrawFilledCircle(screen, cx, jewelY, 5.0, jewelClr, true)

	drawRoundedPill(screen, face, "DISCORD", float64(cx), 116, 78, 24, color.RGBA{34, 22, 22, 242}, topBd, color.RGBA{255, 236, 232, 255})
	drawRoundedPill(screen, face, botTxt, float64(cx), 562, 78, 24, color.RGBA{34, 22, 22, 242}, topBd, botFg)
}

func drawLevel8HighSky(screen *ebiten.Image, s *level8State, t float64) {
	// 1. Smooth curved silk Aurora Borealis ribbons (single continuous closed vector.Path per curtain!)
	auroraA := 0.0
	if s.auroraTicks > 0 {
		fade := math.Min(1.0, float64(s.auroraTicks)/90.0)
		auroraA = math.Max(auroraA, fade)
	}
	if s.modKind == l8ModTremolo && s.modTicks > 0 {
		auroraA = math.Max(auroraA, 0.65)
	}
	if auroraA > 0.02 {
		ribbons := [3]struct {
			baseY  float64
			thick  float64
			freq   float64
			phase  float64
			clr    color.RGBA
			maxA   float64
			crestA float64
		}{
			{96, 86, 0.0042, 0.0, color.RGBA{42, 188, 162, 255}, 56.0, 104.0},
			{148, 74, 0.0036, 1.9, color.RGBA{136, 102, 218, 255}, 48.0, 88.0},
			{202, 62, 0.0048, 3.6, color.RGBA{218, 168, 96, 255}, 38.0, 74.0},
		}
		const pts = 28
		var xs [pts + 1]float32
		var topYs [pts + 1]float32
		var botYs [pts + 1]float32
		for ri, rb := range ribbons {
			var p vector.Path
			for i := 0; i <= pts; i++ {
				u := float64(i) / float64(pts)
				x := u * worldW
				wave := math.Sin(x*rb.freq+t*0.85+rb.phase)*26.0 + math.Cos(x*0.0085-t*0.55+float64(ri))*12.0
				thick := rb.thick + 22.0*math.Sin(x*0.0032+t*0.65+rb.phase)
				xs[i] = float32(x)
				topYs[i] = float32(rb.baseY + wave)
				botYs[i] = float32(rb.baseY + wave + thick)
				if i == 0 {
					p.MoveTo(xs[i], topYs[i])
				} else {
					p.LineTo(xs[i], topYs[i])
				}
			}
			for i := pts; i >= 0; i-- {
				p.LineTo(xs[i], botYs[i])
			}
			p.Close()
			fillPath(screen, &p, straightRGBA(rb.clr.R, rb.clr.G, rb.clr.B, uint8(auroraA*rb.maxA)))
			crestClr := straightRGBA(rb.clr.R, rb.clr.G, rb.clr.B, uint8(auroraA*rb.crestA))
			for i := 0; i < pts; i++ {
				vector.StrokeLine(screen, xs[i], topYs[i], xs[i+1], topYs[i+1], 2.2, crestClr, true)
			}
		}
	}

	// 1b. Flowing Sky Particles (aurora ribbons, star streams, prism petals & ambient motes — glare-free)
	for _, p := range s.skyParticles {
		lifeFrac := float64(p.life) / float64(p.maxLife)
		fadeIn := math.Min(1.0, float64(p.maxLife-p.life)/22.0)
		al := math.Min(1.0, lifeFrac*1.5) * fadeIn
		if al <= 0.02 {
			continue
		}
		px, py := float32(p.x), float32(p.y)
		spd := math.Hypot(p.vx, p.vy)
		if spd < 1 {
			spd = 1
		}
		dx := float32(-p.vx / spd)
		dy := float32(-p.vy / spd)
		switch p.kind {
		case l8SkyPartAuroraRibbon:
			tx, ty := px+dx*p.tailLen, py+dy*p.tailLen
			vector.DrawFilledCircle(screen, px, py, p.size*3.2, straightRGBA(p.clr.R, p.clr.G, p.clr.B, uint8(al*42)), true)
			vector.StrokeLine(screen, tx, ty, px, py, p.size*0.95, straightRGBA(p.clr.R, p.clr.G, p.clr.B, uint8(al*96)), true)
			vector.DrawFilledCircle(screen, px, py, p.size, straightRGBA(250, 255, 248, uint8(al*184)), true)
		case l8SkyPartStarStream:
			tx, ty := px+dx*p.tailLen, py+dy*p.tailLen
			vector.StrokeLine(screen, tx, ty, px, py, 1.8, straightRGBA(p.clr.R, p.clr.G, p.clr.B, uint8(al*108)), true)
			cr := p.size * 2.1
			sc := straightRGBA(255, 252, 236, uint8(al*190))
			vector.StrokeLine(screen, px-cr, py, px+cr, py, 1.2, sc, true)
			vector.StrokeLine(screen, px, py-cr, px, py+cr, 1.2, sc, true)
		default:
			vector.DrawFilledCircle(screen, px, py, p.size*2.8, straightRGBA(p.clr.R, p.clr.G, p.clr.B, uint8(al*36)), true)
			vector.DrawFilledCircle(screen, px, py, p.size, straightRGBA(p.clr.R, p.clr.G, p.clr.B, uint8(al*162)), true)
		}
	}

	// 2. Meteor Shower (Starfall) — crisp premultiplied diagonal needles
	for _, m := range s.meteors {
		a := math.Min(1.0, float64(m.life)/float64(m.maxLife)*1.4)
		spd := math.Hypot(m.vx, m.vy)
		if spd < 1 {
			spd = 1
		}
		tx := m.x - (m.vx/spd)*m.length
		ty := m.y - (m.vy/spd)*m.length
		tc := straightRGBA(158, 218, 246, uint8(a*128))
		hc := straightRGBA(255, 250, 228, uint8(a*220))
		vector.StrokeLine(screen, float32(tx), float32(ty), float32(m.x), float32(m.y), 2.2, tc, true)
		vector.DrawFilledCircle(screen, float32(m.x), float32(m.y), 2.8, hc, true)
	}
}

func drawSkyLanternItem(screen *ebiten.Image, l l8SkyLantern) {
	a := math.Min(1.0, float64(l.life)/90.0)
	fadeIn := math.Min(1.0, float64(l.maxLife-l.life)/45.0)
	al := a * fadeIn
	sc := float32(l.scale)
	lx, ly := float32(l.x), float32(l.y)
	glow := straightRGBA(l.clr.R, l.clr.G, l.clr.B, uint8(al*44))
	body := straightRGBA(l.clr.R, l.clr.G, l.clr.B, uint8(al*195))
	core := straightRGBA(255, 244, 198, uint8(al*215))
	rim := straightRGBA(72, 42, 22, uint8(al*205))
	vector.DrawFilledCircle(screen, lx, ly, 20*sc, glow, true)
	vector.DrawFilledRect(screen, lx-5.5*sc, ly-7*sc, 11*sc, 14*sc, body, false)
	vector.DrawFilledRect(screen, lx-5.0*sc, ly-8.5*sc, 10*sc, 2.0*sc, rim, false)
	vector.DrawFilledRect(screen, lx-4.0*sc, ly+6.5*sc, 8*sc, 1.8*sc, rim, false)
	vector.DrawFilledCircle(screen, lx, ly+2*sc, 2.6*sc, core, true)
}

// drawLevel8FarSpectacles renders behind l8Mid (0.18x cathedral depth): fireworks, far motes & far lanterns.
func drawLevel8FarSpectacles(screen *ebiten.Image, s *level8State) {
	for _, fm := range s.farMotes {
		a := math.Min(1.0, float64(fm.life)/80.0) * math.Min(1.0, float64(fm.maxLife-fm.life)/40.0)
		fx := float32(fm.worldX - s.scrollX*0.18 + math.Sin(fm.swayPh)*14.0)
		if fx < -20 || fx > worldW+20 {
			continue
		}
		fy := float32(fm.y)
		vector.DrawFilledCircle(screen, fx, fy, fm.size*3.2, straightRGBA(fm.clr.R, fm.clr.G, fm.clr.B, uint8(a*44)), true)
		vector.DrawFilledCircle(screen, fx, fy, fm.size, straightRGBA(255, 252, 236, uint8(a*195)), true)
	}
	for _, l := range s.skyLanterns {
		if l.layer == 0 {
			drawSkyLanternItem(screen, l)
		}
	}
	for _, fw := range s.fireworks {
		if fw.trailLen >= 2 {
			for k := 0; k < fw.trailLen-1; k++ {
				frac := 1.0 - float64(k)/float64(fw.trailLen)
				c := straightRGBA(fw.clr.R, fw.clr.G, fw.clr.B, uint8(frac*150))
				vector.StrokeLine(screen, float32(fw.trailX[k]), float32(fw.trailY[k]), float32(fw.trailX[k+1]), float32(fw.trailY[k+1]), float32(1.4+frac*2.0), c, true)
			}
		}
		vector.DrawFilledCircle(screen, float32(fw.x), float32(fw.y), 3.0, straightRGBA(255, 246, 208, 225), true)
	}
	for _, fl := range s.fwFlashes {
		prog := 1.0 - float64(fl.life)/float64(fl.maxLife)
		fade := math.Pow(1.0-prog, 1.4)
		fx, fy := float32(fl.x), float32(fl.y)
		rad := float32(14) + fl.maxR*float32(prog)
		vector.DrawFilledCircle(screen, fx, fy, rad*0.72, straightRGBA(fl.clr.R, fl.clr.G, fl.clr.B, uint8(fade*70)), true)
		vector.StrokeCircle(screen, fx, fy, rad, float32(2.8*(1.0-prog*0.6)+0.8), straightRGBA(fl.clr.R, fl.clr.G, fl.clr.B, uint8(fade*175)), true)
		if prog < 0.45 {
			cf := float32(1.0 - prog/0.45)
			cr := 10.0 + cf*14.0
			sc := straightRGBA(255, 250, 224, uint8(cf*215))
			vector.StrokeLine(screen, fx-cr, fy, fx+cr, fy, 2.2, sc, true)
			vector.StrokeLine(screen, fx, fy-cr, fx, fy+cr, 2.2, sc, true)
		}
	}
	for _, sp := range s.fwSparks {
		a := float64(sp.life) / float64(sp.maxLife)
		tw := 1.0
		if sp.ring == 2 {
			tw = 0.58 + 0.42*math.Sin(float64(sp.life)*0.75+sp.twinklePh)
		}
		al := a * tw
		tx := sp.x - sp.vx*0.068
		ty := sp.y - sp.vy*0.068
		vector.DrawFilledCircle(screen, float32(sp.x), float32(sp.y), sp.size*2.3, straightRGBA(sp.clr.R, sp.clr.G, sp.clr.B, uint8(al*52)), true)
		vector.StrokeLine(screen, float32(tx), float32(ty), float32(sp.x), float32(sp.y), sp.size*0.86, straightRGBA(sp.clr.R, sp.clr.G, sp.clr.B, uint8(al*124)), true)
		vector.DrawFilledCircle(screen, float32(sp.x), float32(sp.y), sp.size*float32(0.55+0.55*a), straightRGBA(sp.clr.R, sp.clr.G, sp.clr.B, uint8(al*228)), true)
		vector.DrawFilledCircle(screen, float32(sp.x), float32(sp.y), sp.size*0.42, straightRGBA(255, 252, 236, uint8(al*215)), true)
	}
}

// drawLevel8MidSpectacles renders in front of l8Mid (0.42x hills) & behind l8Ground: growing wildflowers & midground lanterns.
func drawLevel8MidSpectacles(screen *ebiten.Image, s *level8State, t float64) {
	for _, p := range s.midPlants {
		sx := p.worldX - s.scrollX*0.42
		if sx < -80 || sx > worldW+80 {
			continue
		}
		fade := math.Min(1.0, float64(p.life)/90.0)
		ease := 1.0 - math.Pow(1.0-p.growProg, 2.2)
		h := p.maxH * ease
		sway := math.Sin(p.swayPh+t*0.6) * 8.0 * ease
		stemClr := straightRGBA(58, 148, 86, uint8(fade*235))
		leafLit := straightRGBA(82, 186, 112, uint8(fade*235))
		leafShd := straightRGBA(44, 122, 74, uint8(fade*235))

		// Curved organic S-bend stem
		const segs = 10
		var prevX, prevY float32
		var tipX, tipY float32
		for i := 0; i <= segs; i++ {
			u := float64(i) / float64(segs)
			px := float32(sx + math.Sin(u*math.Pi)*p.curve*ease + sway*u*u)
			py := float32(p.baseY - u*h)
			if i > 0 {
				w := float32(4.2*(1.0-u*0.55) + 1.2)
				vector.StrokeLine(screen, prevX, prevY, px, py, w, stemClr, true)
			}
			// Paired unfurling botanical leaves at 35% and 65% up the stem
			if (i == 3 || i == 6) && p.growProg > u*0.85 {
				lScale := float32(math.Min(1.0, (p.growProg-u*0.85)*2.8)) * (14.0 - float32(i)*0.7)
				dir := float32(1.0)
				if i == 6 {
					dir = -1.0
				}
				var lf1, lf2 vector.Path
				lf1.MoveTo(px, py)
				lf1.LineTo(px+dir*lScale, py-lScale*0.55)
				lf1.LineTo(px+dir*lScale*0.2, py-lScale*0.35)
				lf1.Close()
				lf2.MoveTo(px, py)
				lf2.LineTo(px-dir*lScale*0.85, py-lScale*0.42)
				lf2.LineTo(px-dir*lScale*0.18, py-lScale*0.28)
				lf2.Close()
				fillPath(screen, &lf1, leafLit)
				fillPath(screen, &lf2, leafShd)
			}
			prevX, prevY = px, py
			tipX, tipY = px, py
		}
		// Opening 5-petal watercolor flower crown + golden stamen center
		if p.growProg > 0.42 {
			bloom := float32(math.Min(1.0, (p.growProg-0.42)/0.50))
			pr := 9.0 * bloom
			pClr := straightRGBA(p.petalClr.R, p.petalClr.G, p.petalClr.B, uint8(fade*235))
			for j := 0; j < 5; j++ {
				ang := -math.Pi/2 + float64(j)*2*math.Pi/5.0 + sway*0.012
				px := tipX + float32(math.Cos(ang))*pr*0.95
				py := tipY + float32(math.Sin(ang))*pr*0.95
				vector.DrawFilledCircle(screen, px, py, pr*0.62, pClr, true)
			}
			vector.DrawFilledCircle(screen, tipX, tipY, pr*0.48, straightRGBA(250, 212, 92, uint8(fade*245)), true)
			// Subtle drifting pollen speck above bloom
			if p.growProg > 0.85 {
				polY := tipY - 8 - float32(math.Mod(t*14+p.swayPh*3, 18))
				vector.DrawFilledCircle(screen, tipX+float32(math.Sin(t*2+p.swayPh)*6), polY, 1.8, straightRGBA(255, 244, 198, uint8(fade*155)), true)
			}
		}
	}
	for _, l := range s.skyLanterns {
		if l.layer == 1 {
			drawSkyLanternItem(screen, l)
		}
	}
}

func drawTiledScaledAlpha(screen, img *ebiten.Image, offset, y, scale, ox, oy float64, alpha float32) {
	if img == nil || scale <= 0 {
		return
	}
	tileW := float64(img.Bounds().Dx()) * scale
	if tileW <= 0 {
		return
	}
	shift := math.Mod(math.Mod(offset, tileW)+tileW, tileW)
	for x := -shift; x < worldW+tileW; x += tileW {
		op := &ebiten.DrawImageOptions{}
		op.Filter = ebiten.FilterLinear
		if scale != 1.0 {
			op.GeoM.Scale(scale, scale)
		}
		if alpha < 1 {
			op.ColorScale.ScaleAlpha(alpha)
		}
		op.GeoM.Translate(x+ox, y+oy)
		screen.DrawImage(img, op)
	}
}

func drawScaledSprite(screen, img *ebiten.Image, cx, cy, target float64) {
	if img == nil {
		return
	}
	b := img.Bounds()
	sc := target / math.Max(float64(b.Dx()), float64(b.Dy()))
	op := &ebiten.DrawImageOptions{}
	op.Filter = ebiten.FilterLinear
	op.GeoM.Translate(-float64(b.Dx())/2, -float64(b.Dy())/2)
	op.GeoM.Scale(sc, sc)
	op.GeoM.Translate(cx, cy)
	screen.DrawImage(img, op)
}

func drawPresetSprite(screen *ebiten.Image, _ *gameAssets, img *ebiten.Image, cx, cy, target float64, glow color.RGBA, flash int) {
	if flash > 0 {
		prog := float32(18-flash) / 18.0
		vector.StrokeCircle(screen, float32(cx), float32(cy), float32(target*0.42)+prog*32, 2.2, straightRGBA(242, 224, 178, uint8((1-prog)*145)), true)
	}
	vector.DrawFilledCircle(screen, float32(cx), float32(cy), float32(target*0.52), glow, true)
	if img != nil {
		drawScaledSprite(screen, img, cx, cy, target)
	} else {
		vector.DrawFilledCircle(screen, float32(cx), float32(cy), 14, straightRGBA(242, 224, 184, 210), true)
	}
}
