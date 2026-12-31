package main

import (
	"image/color"
	"math"
	"math/rand"
	"strings"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/text/v2"
	"github.com/hajimehoshi/ebiten/v2/vector"
	"modern-donkey/chamber"
)

// straightRGBA converts straight (non-premultiplied) r, g, b, a into Go's premultiplied color.RGBA
// so Ebitengine vector draws blend cleanly without additive white-out glare.
func straightRGBA(r, g, b, a uint8) color.RGBA {
	af := uint32(a)
	return color.RGBA{
		R: uint8((uint32(r)*af + 127) / 255),
		G: uint8((uint32(g)*af + 127) / 255),
		B: uint8((uint32(b)*af + 127) / 255),
		A: a,
	}
}

func withAlpha(c color.RGBA, a uint8) color.RGBA {
	return straightRGBA(c.R, c.G, c.B, a)
}

var (
	uiBrushedGrain   *ebiten.Image
	uiParchmentGrain *ebiten.Image
	uiCircleImg      *ebiten.Image
)

const uiCircleRadius = 30.0

func ensureUITextures() {
	if uiBrushedGrain != nil && uiParchmentGrain != nil && uiCircleImg != nil {
		return
	}
	rng := rand.New(rand.NewSource(4219))
	const sz = 64

	// Subtle horizontal brushed-metal / carved-wood micro-grain (premultiplied).
	bPix := make([]byte, sz*sz*4)
	for y := 0; y < sz; y++ {
		streak := rng.Intn(22)
		isDark := rng.Intn(2) == 0
		for x := 0; x < sz; x++ {
			jitter := rng.Intn(10) - 4
			v := streak + jitter
			if v < 0 {
				v = 0
			} else if v > 28 {
				v = 28
			}
			a := uint8(v)
			idx := (y*sz + x) * 4
			if isDark {
				bPix[idx+0], bPix[idx+1], bPix[idx+2], bPix[idx+3] = 0, 0, 0, a
			} else {
				c := straightRGBA(255, 246, 224, a)
				bPix[idx+0], bPix[idx+1], bPix[idx+2], bPix[idx+3] = c.R, c.G, c.B, c.A
			}
		}
	}
	uiBrushedGrain = ebiten.NewImage(sz, sz)
	uiBrushedGrain.WritePixels(bPix)

	// Warm linen parchment speckle grain (premultiplied).
	pPix := make([]byte, sz*sz*4)
	for y := 0; y < sz; y++ {
		for x := 0; x < sz; x++ {
			a := uint8(rng.Intn(24))
			idx := (y*sz + x) * 4
			if rng.Intn(2) == 0 {
				c := straightRGBA(120, 96, 68, a)
				pPix[idx+0], pPix[idx+1], pPix[idx+2], pPix[idx+3] = c.R, c.G, c.B, c.A
			} else {
				c := straightRGBA(255, 250, 236, a)
				pPix[idx+0], pPix[idx+1], pPix[idx+2], pPix[idx+3] = c.R, c.G, c.B, c.A
			}
		}
	}
	uiParchmentGrain = ebiten.NewImage(sz, sz)
	uiParchmentGrain.WritePixels(pPix)

	// Reusable 64x64 anti-aliased premultiplied white circle sprite (eliminates vector tessellation).
	cPix := make([]byte, sz*sz*4)
	const center = 32.0
	for y := 0; y < sz; y++ {
		dy := float64(y) + 0.5 - center
		for x := 0; x < sz; x++ {
			dx := float64(x) + 0.5 - center
			dist := math.Hypot(dx, dy)
			cov := 0.0
			if dist <= uiCircleRadius-0.5 {
				cov = 1.0
			} else if dist < uiCircleRadius+0.5 {
				cov = uiCircleRadius + 0.5 - dist
			}
			a := uint8(math.Round(cov * 255.0))
			idx := (y*sz + x) * 4
			cPix[idx+0], cPix[idx+1], cPix[idx+2], cPix[idx+3] = a, a, a, a
		}
	}
	uiCircleImg = ebiten.NewImage(sz, sz)
	uiCircleImg.WritePixels(cPix)
}

func drawFillEllipseFast(screen *ebiten.Image, cx, cy, rx, ry float32, clr color.RGBA) {
	if clr.A == 0 || rx <= 0 || ry <= 0 {
		return
	}
	ensureUITextures()
	op := &ebiten.DrawImageOptions{}
	op.Filter = ebiten.FilterLinear
	op.GeoM.Translate(-32, -32)
	op.GeoM.Scale(float64(rx)/uiCircleRadius, float64(ry)/uiCircleRadius)
	op.GeoM.Translate(float64(cx), float64(cy))
	// color.RGBA is already premultiplied; do not re-multiply by alpha.
	op.ColorScale.Scale(float32(clr.R)/255, float32(clr.G)/255, float32(clr.B)/255, float32(clr.A)/255)
	screen.DrawImage(uiCircleImg, op)
}

func drawFillCircleFast(screen *ebiten.Image, cx, cy, r float32, clr color.RGBA) {
	drawFillEllipseFast(screen, cx, cy, r, r, clr)
}

func vecAA() bool {
	return !isMobileBrowser()
}

func strokePath(screen *ebiten.Image, p *vector.Path, width float32, clr color.RGBA) {
	if clr.A == 0 || width <= 0 {
		return
	}
	sop := &vector.StrokeOptions{Width: width, LineCap: vector.LineCapRound, LineJoin: vector.LineJoinRound}
	vs, is := p.AppendVerticesAndIndicesForStroke(nil, nil, sop)
	if len(vs) == 0 {
		return
	}
	rf := float32(clr.R) / 255
	gf := float32(clr.G) / 255
	bf := float32(clr.B) / 255
	af := float32(clr.A) / 255
	for i := range vs {
		vs[i].ColorR = rf
		vs[i].ColorG = gf
		vs[i].ColorB = bf
		vs[i].ColorA = af
	}
	screen.DrawTriangles(vs, is, whitePixel, &ebiten.DrawTrianglesOptions{AntiAlias: vecAA()})
}

func drawGrainOverlay(screen, tex *ebiten.Image, x, y, w, h, alpha float32) {
	if tex == nil || w <= 1 || h <= 1 || alpha <= 0.01 {
		return
	}
	tb := tex.Bounds()
	op := &ebiten.DrawImageOptions{}
	op.Filter = ebiten.FilterLinear
	op.GeoM.Scale(float64(w)/float64(tb.Dx()), float64(h)/float64(tb.Dy()))
	op.GeoM.Translate(float64(x), float64(y))
	op.ColorScale.ScaleAlpha(alpha)
	screen.DrawImage(tex, op)
}

// drawRoundedPill renders a sculpted 3D beveled plaque with brushed grain, specular rim, and shadowed type.
func drawRoundedPill(screen *ebiten.Image, face *text.GoTextFace, msg string, cx, cy float64, w, h float32, bg, border color.RGBA, fg color.Color) {
	ensureUITextures()
	r := h / 2
	x0, y0 := float32(cx)-w/2, float32(cy)-h/2
	bd := withAlpha(border, border.A)
	ir := r - 2
	innerBg := withAlpha(bg, bg.A)
	if isMobileBrowser() {
		drawFillCircleFast(screen, x0+r, y0+r, r, bd)
		drawFillCircleFast(screen, x0+w-r, y0+r, r, bd)
		vector.DrawFilledRect(screen, x0+r, y0, w-2*r, h, bd, false)
		drawFillCircleFast(screen, x0+r, y0+r, ir, innerBg)
		drawFillCircleFast(screen, x0+w-r, y0+r, ir, innerBg)
		vector.DrawFilledRect(screen, x0+r, y0+2, w-2*r, h-4, innerBg, false)
		if face != nil && msg != "" {
			drawCenteredText(screen, face, msg, cx, cy, fg)
		}
		return
	}
	// 1. Soft premultiplied cast shadow
	fillEllipse(screen, float32(cx), float32(cy)+3.5, w/2+2, h/2+1.5, straightRGBA(12, 8, 6, 95))
	// 2. Sculpted lower bevel lip + metallic border capsule
	lip := straightRGBA(border.R/2, border.G/2, border.B/2, border.A)
	drawFillCircleFast(screen, x0+r, y0+r+1.5, r, lip)
	drawFillCircleFast(screen, x0+w-r, y0+r+1.5, r, lip)
	vector.DrawFilledRect(screen, x0+r, y0+1.5, w-2*r, h, lip, false)

	drawFillCircleFast(screen, x0+r, y0+r, r, bd)
	drawFillCircleFast(screen, x0+w-r, y0+r, r, bd)
	vector.DrawFilledRect(screen, x0+r, y0, w-2*r, h, bd, false)
	// Crisp top specular highlight edge
	vector.StrokeLine(screen, x0+r, y0+1.0, x0+w-r, y0+1.0, 1.2, straightRGBA(255, 248, 224, 110), vecAA())

	// 3. Inner curved 3D body
	drawFillCircleFast(screen, x0+r, y0+r, ir, innerBg)
	drawFillCircleFast(screen, x0+w-r, y0+r, ir, innerBg)
	vector.DrawFilledRect(screen, x0+r, y0+2, w-2*r, h-4, innerBg, false)

	// Subtle brushed texture + upper sheen band + lower trough shade (kept inside capsule straight edges to avoid shoulder seams)
	if w > 2*r+4 && h > 10 {
		drawGrainOverlay(screen, uiBrushedGrain, x0+r, y0+2, w-2*r, h-4, 0.20)
		vector.DrawFilledRect(screen, x0+r, y0+2.5, w-2*r, (h-4)*0.40, straightRGBA(255, 250, 234, 22), false)
		vector.DrawFilledRect(screen, x0+r, y0+h-5.0, w-2*r, 2.5, straightRGBA(8, 6, 10, 44), false)
	}
	if face != nil && msg != "" {
		drawShadowedText(screen, face, msg, cx, cy, fg)
	}
}

type l8NoteStyle struct {
	x, y, tailW float64
	r           float32
	clr         color.RGBA
	alpha       float64
	isHollow    bool
	isFlagged   bool
	isPlayerMel bool
	isThorn     bool
	mobile      bool
	tilt        float64
	stretch     float64
	echoTrails  int
	flash       int
	t           float64
}

func drawScoreNote(screen *ebiten.Image, ns l8NoteStyle) {
	if ns.alpha <= 0.02 {
		return
	}
	if ns.isThorn {
		drawGoatThorn(screen, ns.x, ns.y, ns.t)
		return
	}
	fx, fy := float32(ns.x), float32(ns.y)
	stretch := ns.stretch
	if stretch <= 0 {
		stretch = 1.0
	}
	tailW := ns.tailW * stretch
	r := ns.r
	if r <= 0 {
		r = 9.5
	}
	sc := func(c color.RGBA, a float64) color.RGBA {
		al := math.Max(0, math.Min(255, float64(c.A)*a*ns.alpha))
		return straightRGBA(c.R, c.G, c.B, uint8(al))
	}

	// Optional silver-blue trailing ghost noteheads for Velvet Echo
	echoTrails := ns.echoTrails
	if ns.mobile && echoTrails > 1 {
		echoTrails = 1
	}
	for e := 1; e <= echoTrails; e++ {
		ex := fx - float32(e*22)
		ea := 0.30 / float64(e)
		fillEllipse(screen, ex, fy+float32(e)*2, r*0.92, r*0.72, sc(color.RGBA{132, 174, 232, 220}, ea))
	}

	// Delicate expanding soundwave ring when note crosses Donkey's playhead
	if ns.flash > 0 {
		prog := float32(16-ns.flash) / 16.0
		wr := r + 5 + prog*30
		wa := float64(1.0-prog) * 0.58
		vector.StrokeCircle(screen, fx, fy, wr, 2.0, sc(color.RGBA{238, 212, 152, 255}, wa), vecAA())
	}

	// Tapered brushstroke sustain ribbon
	if tailW > 14 {
		segs := 7
		if ns.mobile {
			segs = 3
		}
		for i := 0; i < segs; i++ {
			t0 := float64(i) / float64(segs)
			t1 := float64(i+1) / float64(segs)
			sx0 := fx + float32(tailW*t0)
			sx1 := fx + float32(tailW*t1)
			sw := r*float32(0.95*(1.0-t0*0.78)) + 1.1
			w0 := float32(math.Sin(t0*math.Pi*1.5) * (2.2 + math.Abs(ns.tilt)*10))
			w1 := float32(math.Sin(t1*math.Pi*1.5) * (2.2 + math.Abs(ns.tilt)*10))
			if !ns.mobile {
				vector.StrokeLine(screen, sx0, fy+w0, sx1, fy+w1, sw+1.8, sc(color.RGBA{236, 218, 174, 48}, 1.0-t0*0.65), vecAA())
			}
			vector.StrokeLine(screen, sx0, fy+w0, sx1, fy+w1, sw, sc(ns.clr, 0.62-t0*0.40), vecAA())
		}
	}

	// Soft halo (luminous teal-gold for Songbird player counter-melody, subtle ivory for score)
	if !ns.mobile || ns.isPlayerMel {
		haloClr := color.RGBA{236, 218, 174, 52}
		if ns.isPlayerMel {
			haloClr = color.RGBA{88, 206, 194, 86}
		}
		fillEllipse(screen, fx, fy, r+5, r*0.80+4, sc(haloClr, 1.0))
	}

	// Musical stem & curved 8th-note flag (tilts crookedly under Goat discord / detune!)
	if !ns.isHollow {
		stemH := float32(30)
		bx := fx + r*0.76
		by := fy - 2
		tx := bx + float32(math.Sin(ns.tilt))*stemH
		ty := by - float32(math.Cos(ns.tilt))*stemH
		vector.StrokeLine(screen, bx, by, tx, ty, 2.2, sc(color.RGBA{42, 30, 22, 220}, 1.0), vecAA())
		if ns.isFlagged {
			vector.StrokeLine(screen, tx, ty, tx+11, ty+9, 2.2, sc(ns.clr, 1.0), vecAA())
			vector.StrokeLine(screen, tx+11, ty+9, tx+7, ty+17, 1.7, sc(ns.clr, 0.85), vecAA())
		}
	}

	// Tilted storybook oval notehead with crisp specular glint
	fillEllipse(screen, fx, fy, r+1.6, r*0.76+1.6, sc(color.RGBA{34, 24, 18, 225}, 1.0))
	fillEllipse(screen, fx, fy, r, r*0.76, sc(ns.clr, 1.0))
	if ns.isHollow {
		fillEllipse(screen, fx, fy, r*0.50, r*0.38, sc(color.RGBA{248, 238, 214, 235}, 1.0))
	} else if !ns.mobile {
		fillEllipse(screen, fx-r*0.26, fy-r*0.22, r*0.28, r*0.17, sc(color.RGBA{255, 248, 232, 165}, 1.0))
	}
}

func drawGoatThorn(screen *ebiten.Image, x, y, t float64) {
	fx, fy := float32(x), float32(y)
	pulse := float32(0.92 + 0.12*math.Sin(t*8.5))
	drawFillCircleFast(screen, fx, fy, 24*pulse, straightRGBA(218, 48, 36, 72))
	// Jagged crimson-gold star spikes
	for i := 0; i < 6; i++ {
		ang := t*1.1 + float64(i)*math.Pi/3
		tipX := fx + float32(math.Cos(ang))*22*pulse
		tipY := fy + float32(math.Sin(ang))*22*pulse
		vector.StrokeLine(screen, fx, fy, tipX, tipY, 3.2, straightRGBA(186, 36, 32, 245), vecAA())
		vector.StrokeLine(screen, fx, fy, tipX, tipY, 1.4, straightRGBA(255, 226, 72, 230), vecAA())
	}
	drawFillCircleFast(screen, fx, fy, 11, straightRGBA(46, 18, 20, 245))
	vector.StrokeLine(screen, fx-5, fy-5, fx+5, fy+5, 2.2, straightRGBA(255, 228, 84, 255), vecAA())
	vector.StrokeLine(screen, fx+5, fy-5, fx-5, fy+5, 2.2, straightRGBA(255, 228, 84, 255), vecAA())
}

func drawFermataSymbol(screen *ebiten.Image, cx, cy float64, clr color.RGBA) {
	fx, fy := float32(cx), float32(cy)
	c := withAlpha(clr, clr.A)
	for i := 0; i < 12; i++ {
		a0 := math.Pi + float64(i)/12.0*math.Pi
		a1 := math.Pi + float64(i+1)/12.0*math.Pi
		vector.StrokeLine(screen,
			fx+float32(math.Cos(a0))*18, fy+float32(math.Sin(a0))*14,
			fx+float32(math.Cos(a1))*18, fy+float32(math.Sin(a1))*14,
			3.0, c, vecAA())
	}
	drawFillCircleFast(screen, fx, fy-4, 3.5, c)
}

// drawInstrumentMedallion renders a 3D cast-brass cameo medallion with bevel highlights & linen grain.
func drawInstrumentMedallion(screen *ebiten.Image, face *text.GoTextFace, label string, info chamber.InstrumentInfo, icon *ebiten.Image, cx, cy float64, spotlight bool, pulse float64, badge string, dimmed bool) {
	drawInstrumentMedallionEx(screen, face, label, info, icon, cx, cy, spotlight, pulse, badge, dimmed, false, false, false, false)
}

func drawInstrumentMedallionEx(screen *ebiten.Image, face *text.GoTextFace, label string, info chamber.InstrumentInfo, icon *ebiten.Image, cx, cy float64, spotlight bool, pulse float64, badge string, dimmed bool, showQueue, isPlaying, hasQueued, isQueued bool) {
	ensureUITextures()
	fx, fy := float32(cx), float32(cy)
	r := float32(36)
	if pulse > 0.02 {
		drawFillCircleFast(screen, fx, fy, r+float32(5+pulse*11), straightRGBA(246, 210, 108, uint8(pulse*78)))
	}
	if showQueue && isQueued {
		vector.StrokeCircle(screen, fx, fy, r+9.5, 3.0, straightRGBA(112, 232, 224, 236), vecAA())
		drawFillCircleFast(screen, fx, fy, r+10, straightRGBA(92, 218, 212, 34))
	}
	if spotlight {
		// Soft premultiplied golden spotlight cone (zero white-out glare)
		var p vector.Path
		p.MoveTo(fx-r*0.9, fy-r*0.4)
		p.LineTo(fx+r*0.9, fy-r*0.4)
		p.LineTo(fx+r*1.55, fy-124)
		p.LineTo(fx-r*1.55, fy-124)
		p.Close()
		fillPath(screen, &p, straightRGBA(246, 210, 108, 34))
		drawFillCircleFast(screen, fx, fy, r+7, straightRGBA(246, 210, 108, 72))
	}
	// 3D cast ground shadow
	fillEllipse(screen, fx, fy+6, r+3, r-1, straightRGBA(14, 10, 8, 128))
	// Dark bronze lower base + mid antique brass bezel
	rim := color.RGBA{196, 156, 76, 255}
	if dimmed {
		rim = color.RGBA{92, 82, 74, 255}
	} else if spotlight {
		rim = color.RGBA{248, 212, 104, 255}
	} else if showQueue && isQueued {
		rim = color.RGBA{116, 228, 220, 255}
	}
	drawFillCircleFast(screen, fx, fy+2.5, r+4.2, straightRGBA(36, 24, 14, 250))
	drawFillCircleFast(screen, fx, fy, r+4.0, straightRGBA(52, 36, 20, 255))
	drawFillCircleFast(screen, fx, fy, r+2.0, rim)

	// Sculpted top-left brass specular arc & bottom-right bevel shadow arc
	if !isMobileBrowser() {
		var hiArc, loArc vector.Path
		for i := 0; i <= 10; i++ {
			a := math.Pi*0.85 + float64(i)*math.Pi*0.09
			hx := fx + float32(math.Cos(a))*(r+1.0)
			hy := fy + float32(math.Sin(a))*(r+1.0)
			b := -math.Pi*0.15 + float64(i)*math.Pi*0.09
			lx := fx + float32(math.Cos(b))*(r+1.2)
			ly := fy + float32(math.Sin(b))*(r+1.2)
			if i == 0 {
				hiArc.MoveTo(hx, hy)
				loArc.MoveTo(lx, ly)
			} else {
				hiArc.LineTo(hx, hy)
				loArc.LineTo(lx, ly)
			}
		}
		strokePath(screen, &hiArc, 2.0, straightRGBA(255, 246, 206, 155))
		strokePath(screen, &loArc, 2.0, straightRGBA(28, 18, 10, 145))
	}

	// Recessed inner bezel & warm linen parchment dome
	drawFillCircleFast(screen, fx, fy, r-1.5, straightRGBA(72, 54, 34, 245))
	faceBg := color.RGBA{244, 232, 206, 255}
	if dimmed {
		faceBg = color.RGBA{142, 134, 122, 255}
	}
	drawFillCircleFast(screen, fx, fy, r-3.2, faceBg)
	if !isMobileBrowser() {
		drawGrainOverlay(screen, uiParchmentGrain, fx-r+4, fy-r+4, (r-4)*2, (r-4)*2, 0.34)
	}

	if icon != nil {
		drawScaledSprite(screen, icon, cx, cy-2, 56)
	} else {
		ic := info.Color
		switch info.ID {
		case chamber.InstViolin, chamber.InstViola:
			fillEllipse(screen, fx, fy+4, 8, 10, ic)
			fillEllipse(screen, fx, fy-5, 6, 7, ic)
			vector.StrokeLine(screen, fx, fy-11, fx, fy-19, 2.4, color.RGBA{58, 38, 24, 255}, vecAA())
		case chamber.InstCello, chamber.InstContrabass:
			fillEllipse(screen, fx, fy+6, 11, 12, ic)
			fillEllipse(screen, fx, fy-5, 7.5, 7.5, ic)
			vector.StrokeLine(screen, fx, fy-12, fx, fy-20, 2.8, color.RGBA{52, 34, 20, 255}, vecAA())
			vector.StrokeLine(screen, fx, fy+16, fx, fy+21, 1.8, color.RGBA{90, 90, 90, 255}, vecAA())
		case chamber.InstTimpani:
			fillEllipse(screen, fx, fy+5, 15, 11, ic)
			fillEllipse(screen, fx, fy-2, 15, 5.5, color.RGBA{242, 226, 188, 255})
			vector.StrokeLine(screen, fx-11, fy-15, fx-2, fy-4, 2.0, color.RGBA{72, 46, 28, 255}, vecAA())
			vector.StrokeLine(screen, fx+11, fy-15, fx+2, fy-4, 2.0, color.RGBA{72, 46, 28, 255}, vecAA())
		case chamber.InstIslandBass:
			// Rounded warm acoustic island bass body + f-hole & teal neck
			fillEllipse(screen, fx, fy+7, 13, 10, ic)
			fillEllipse(screen, fx, fy-3, 9, 7.5, color.RGBA{56, 162, 148, 255})
			drawFillCircleFast(screen, fx, fy+6, 4, color.RGBA{28, 34, 34, 255})
			vector.StrokeLine(screen, fx, fy-10, fx, fy-21, 3.0, color.RGBA{64, 44, 26, 255}, vecAA())
		case chamber.InstUkulele:
			// Sunlit figure-8 nylon ukulele + sound hole & 3 diagonal strings
			fillEllipse(screen, fx, fy+8, 10, 9, ic)
			fillEllipse(screen, fx, fy-2, 7.5, 6.5, color.RGBA{242, 184, 96, 255})
			drawFillCircleFast(screen, fx, fy+4, 3.2, color.RGBA{68, 38, 22, 255})
			vector.StrokeLine(screen, fx, fy-8, fx, fy-20, 2.4, color.RGBA{86, 52, 26, 255}, vecAA())
			vector.StrokeLine(screen, fx-2, fy-18, fx-2, fy+12, 0.9, color.RGBA{252, 242, 212, 220}, vecAA())
			vector.StrokeLine(screen, fx+2, fy-18, fx+2, fy+12, 0.9, color.RGBA{252, 242, 212, 220}, vecAA())
		case chamber.InstMarimba:
			// 4 rosewood graduated marimba bars + crossed mallets
			barColors := [4]color.RGBA{{148, 76, 42, 255}, {176, 98, 52, 255}, {204, 128, 66, 255}, {222, 152, 82, 255}}
			for bi := 0; bi < 4; bi++ {
				bx := fx - 15 + float32(bi)*8.5
				bh := float32(28 - bi*4)
				vector.DrawFilledRect(screen, bx, fy-bh/2+2, 6.5, bh, barColors[bi], false)
			}
			vector.StrokeLine(screen, fx-12, fy-16, fx+6, fy+8, 1.8, color.RGBA{62, 38, 22, 255}, vecAA())
			drawFillCircleFast(screen, fx-12, fy-16, 3.4, color.RGBA{246, 228, 182, 255})
		case chamber.InstSteelPan:
			// Brushed silver-turquoise steel drum bowl with concentric tuned dimples
			fillEllipse(screen, fx, fy+2, 17, 13, color.RGBA{56, 172, 186, 255})
			fillEllipse(screen, fx, fy-1, 16, 11.5, color.RGBA{182, 232, 236, 255})
			vector.StrokeCircle(screen, fx, fy, 11, 1.4, color.RGBA{46, 126, 138, 220}, vecAA())
			for di := 0; di < 6; di++ {
				ang := float64(di) * math.Pi / 3.0
				drawFillCircleFast(screen, fx+float32(math.Cos(ang))*8.5, fy+float32(math.Sin(ang))*6.0, 2.4, color.RGBA{54, 142, 154, 210})
			}
			drawFillCircleFast(screen, fx, fy, 3.2, color.RGBA{246, 252, 252, 230})
		case chamber.InstMoogBass:
			// Analog Minimoog bass module: dark cabinet, glowing violet waveform & rotary knobs
			vector.DrawFilledRect(screen, fx-16, fy-11, 32, 22, color.RGBA{36, 24, 52, 255}, false)
			vector.StrokeRect(screen, fx-16, fy-11, 32, 22, 1.6, ic, false)
			vector.StrokeLine(screen, fx-12, fy+2, fx-4, fy-6, 2.2, color.RGBA{218, 152, 255, 255}, vecAA())
			vector.StrokeLine(screen, fx-4, fy-6, fx+4, fy+5, 2.2, color.RGBA{218, 152, 255, 255}, vecAA())
			vector.StrokeLine(screen, fx+4, fy+5, fx+12, fy-4, 2.2, color.RGBA{218, 152, 255, 255}, vecAA())
			drawFillCircleFast(screen, fx-9, fy+8, 2.5, color.RGBA{236, 198, 255, 255})
			drawFillCircleFast(screen, fx, fy+8, 2.5, color.RGBA{236, 198, 255, 255})
			drawFillCircleFast(screen, fx+9, fy+8, 2.5, color.RGBA{236, 198, 255, 255})
		case chamber.InstSpacePad:
			// Twin sweeping cosmic synth halo arcs + luminous core star
			fillEllipse(screen, fx, fy, 18, 10, straightRGBA(64, 118, 212, 140))
			vector.StrokeCircle(screen, fx, fy, 14, 2.0, color.RGBA{132, 196, 255, 240}, vecAA())
			vector.StrokeCircle(screen, fx, fy, 8, 1.6, color.RGBA{212, 168, 255, 235}, vecAA())
			drawFillCircleFast(screen, fx, fy, 4.0, color.RGBA{248, 250, 255, 255})
		case chamber.InstMoogLead:
			// Tilted analog pitch/mod keyboard + glowing magenta synth trace
			vector.DrawFilledRect(screen, fx-17, fy-9, 34, 20, color.RGBA{46, 20, 42, 255}, false)
			for ki := 0; ki < 5; ki++ {
				vector.DrawFilledRect(screen, fx-14+float32(ki)*6, fy+1, 4.5, 9, color.RGBA{248, 238, 248, 255}, false)
			}
			vector.StrokeLine(screen, fx-13, fy-3, fx-6, fy-7, 2.2, color.RGBA{252, 132, 214, 255}, vecAA())
			vector.StrokeLine(screen, fx-6, fy-7, fx+2, fy-2, 2.2, color.RGBA{252, 132, 214, 255}, vecAA())
			vector.StrokeLine(screen, fx+2, fy-2, fx+12, fy-7, 2.2, color.RGBA{132, 242, 238, 255}, vecAA())
		case chamber.InstCosmicArp:
			// Ascending 4-step sequencer LED staircase in neon cyan
			for si := 0; si < 4; si++ {
				sx := fx - 14 + float32(si)*8
				sy := fy + 8 - float32(si)*6
				vector.DrawFilledRect(screen, sx, sy, 6, 6, color.RGBA{92, 232, 222, 255}, false)
				drawFillCircleFast(screen, sx+3, sy+3, 2.0, color.RGBA{244, 255, 255, 230})
			}
			vector.StrokeLine(screen, fx-12, fy+14, fx+14, fy-12, 1.4, color.RGBA{234, 142, 218, 210}, vecAA())
		}
	}

	// Delicate upper glass lens sheen crescent over cameo
	fillEllipse(screen, fx-6, fy-r*0.42, r*0.52, r*0.24, straightRGBA(255, 252, 242, 38))

	if dimmed {
		drawFillCircleFast(screen, fx, fy, r-2, straightRGBA(20, 16, 14, 130))
	}
	if showQueue && face != nil {
		if isPlaying {
			drawRoundedPill(screen, face, "PLAYING", cx-34, cy-float64(r)-11, 74, 19, color.RGBA{68, 48, 18, 244}, color.RGBA{244, 206, 108, 245}, roosterYellow)
		} else {
			drawRoundedPill(screen, face, "SILENT", cx-34, cy-float64(r)-11, 66, 19, color.RGBA{34, 28, 26, 214}, color.RGBA{112, 98, 86, 210}, straightRGBA(182, 170, 156, 220))
		}
		if hasQueued {
			if !isPlaying && isQueued {
				drawRoundedPill(screen, face, "JOINING", cx+40, cy-float64(r)-11, 78, 19, color.RGBA{20, 72, 68, 246}, color.RGBA{116, 240, 224, 250}, color.RGBA{222, 255, 250, 255})
			} else if isPlaying && !isQueued {
				drawRoundedPill(screen, face, "DROPPING", cx+42, cy-float64(r)-11, 82, 19, color.RGBA{86, 38, 26, 244}, color.RGBA{244, 138, 92, 246}, color.RGBA{255, 226, 206, 255})
			}
		}
	} else if spotlight && face != nil {
		if badge == "" {
			badge = "LEAD"
		}
		drawRoundedPill(screen, face, badge, cx, cy-float64(r)-10, 68, 20, color.RGBA{62, 42, 18, 242}, rim, roosterYellow)
	}
	if face != nil {
		pillBg := color.RGBA{38, 28, 20, 232}
		fg := color.Color(color.RGBA{248, 236, 204, 255})
		if dimmed {
			pillBg = color.RGBA{30, 26, 24, 205}
			fg = straightRGBA(170, 160, 148, 215)
		} else if spotlight {
			pillBg = color.RGBA{62, 42, 22, 246}
			fg = roosterYellow
		} else if showQueue && isQueued {
			pillBg = color.RGBA{22, 54, 58, 244}
			fg = color.RGBA{208, 252, 248, 255}
		}
		drawRoundedPill(screen, face, strings.ToUpper(label), cx, cy+float64(r)+7, 122, 22, pillBg, rim, fg)
	}
}
