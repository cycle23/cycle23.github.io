package main

import (
	"fmt"
	"image/color"
	"math"
	"math/rand"
	"sort"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/text/v2"
	"github.com/hajimehoshi/ebiten/v2/vector"
)

// ---------- goat pile animation (between finale and trophy room) ----------

func (g *game) enterGoatPile() {
	g.phase = phaseGoatPile
	g.goatPileTicks = 0
	g.goatPileEchoTicks = 0
	g.goatPileVoiced = false
	n := len(g.run.beatenGoats)
	maxVis := 120
	if g.controls().isMobile() {
		maxVis = 60
	}
	visN := n
	if visN > maxVis {
		visN = maxVis
	}
	g.goatPile = make([]fallingGoat, visN)
	for i := 0; i < visN; i++ {
		k := g.run.beatenGoats[i*n/visN]
		// Bottom-heavy layer distribution (u^2) so most goats thicken the base while fewer perch at the top.
		u := rand.Float64()
		layer := int(u * u * 8)
		if layer > 7 {
			layer = 7
		}
		baseSpread := math.Min(780, 320+float64(n)*14)
		layerSpread := math.Max(140, baseSpread-float64(layer)*72)
		cx := float64(worldW)/2 + (rand.Float64()-0.5)*layerSpread
		ty := 636.0 - float64(layer)*38.0 + (rand.Float64()-0.5)*22.0
		stepDelay := math.Min(7, 135.0/math.Max(1, float64(n))) // drop all goats within ~2.25s even for 500+ goats
		g.goatPile[i] = fallingGoat{
			kind:    k,
			x:       cx,
			y:       -90 - rand.Float64()*90,
			z:       rand.Float64(),
			targetY: ty,
			rot:     (rand.Float64() - 0.5) * 0.7,
			spin:    (rand.Float64() - 0.5) * 8.0,
			delay:   int(float64(i) * stepDelay),
			frame:   i * 5,
		}
	}
	// Draw back-to-front by z depth so goats fall in front and behind each other.
	sort.Slice(g.goatPile, func(a, b int) bool { return g.goatPile[a].z < g.goatPile[b].z })
}

func (g *game) updateGoatPile(advance bool) {
	g.frames++
	g.goatPileTicks++
	allLanded := true
	for i := range g.goatPile {
		fg := &g.goatPile[i]
		if g.goatPileTicks < fg.delay {
			allLanded = false
			continue
		}
		if fg.landed {
			continue
		}
		allLanded = false
		fg.vy += 1650 * stepSec
		fg.y += fg.vy * stepSec
		fg.rot += fg.spin * stepSec
		if fg.y >= fg.targetY {
			fg.y = fg.targetY
			fg.vy = 0
			fg.spin = 0
			fg.landed = true
			g.events = append(g.events, "goat_pile_sound")
		}
	}
	if allLanded {
		if !g.goatPileVoiced {
			if g.sound.anyGoatPileSoundPlaying() {
				g.goatPileEchoTicks = 0
			} else {
				g.goatPileEchoTicks++
				if g.goatPileEchoTicks >= 48 { // ~0.80s reverberant echo tail after last landing sound
					g.goatPileVoiced = true
					g.events = append(g.events, "goat_pile_vo")
				}
			}
		} else {
			g.goatPileEchoTicks++
		}
	}
	if advance && g.goatPileTicks >= 18 {
		g.enterAchievements()
		return
	}
	if allLanded && g.goatPileVoiced && g.goatPileEchoTicks >= 110 && !g.sound.anyVOPlaying() {
		g.enterAchievements()
	}
}

func (g *game) drawGoatPile(screen *ebiten.Image) {
	screen.Fill(color.RGBA{18, 22, 24, 255})
	var titleFace, lblFace *text.GoTextFace
	if g.fonts != nil {
		titleFace, lblFace = g.fonts.title, g.fonts.label
	}
	// Floor line.
	vector.DrawFilledRect(screen, 0, 668, worldW, 52, color.RGBA{42, 54, 46, 255}, false)
	vector.DrawFilledRect(screen, 0, 666, worldW, 4, roosterYellow, false)

	total := len(g.run.beatenGoats)
	if total == 0 {
		total = len(g.goatPile)
	}
	drawCenteredText(screen, titleFace, fmt.Sprintf("%d GOATS DEFEATED", total), worldW/2, 58, roosterYellow)
	if g.goatPileVoiced {
		var subFace *text.GoTextFace
		if g.fonts != nil {
			subFace = g.fonts.subtitle
		}
		drawCenteredText(screen, subFace, fmt.Sprintf("YOU KILLED %d GOATS! YOU ARE SOME KIND OF DONKEY!", total), worldW/2, 108, creamColor)
		drawCenteredText(screen, lblFace, "COCKle doodle DOOO!", worldW/2, 140, straightRGBA(255, 210, 120, 235))
	}
	drawCenteredText(screen, lblFace, "PRESS SPACE FOR TROPHIES", worldW/2, 694, creamColor)

	t := float64(g.frames) * stepSec
	for i := range g.goatPile {
		fg := g.goatPile[i]
		if g.goatPileTicks < fg.delay {
			continue
		}
		g.drawGoatPileGoat(screen, fg, i, t)
	}
}

func drawPileQuad(screen *ebiten.Image, x0, y0, x1, y1, x2, y2, x3, y3 float32, clr color.RGBA) {
	var qp vector.Path
	qp.MoveTo(x0, y0)
	qp.LineTo(x1, y1)
	qp.LineTo(x2, y2)
	qp.LineTo(x3, y3)
	qp.Close()
	fillPath(screen, &qp, clr)
}

func drawPileEllipse(screen *ebiten.Image, cx, cy, rx, ry, width float32, clr color.RGBA) {
	const segs = 12
	px0, py0 := cx+rx, cy
	for k := 1; k <= segs; k++ {
		ang := float64(k) * 2 * math.Pi / segs
		px1 := cx + rx*float32(math.Cos(ang))
		py1 := cy + ry*float32(math.Sin(ang))
		vector.StrokeLine(screen, px0, py0, px1, py1, width, clr, true)
		px0, py0 = px1, py1
	}
}

func (g *game) drawGoatPileGoat(screen *ebiten.Image, fg fallingGoat, i int, t float64) {
	x, y := fg.x, fg.y
	zScale := 0.78 + 0.34*fg.z
	shade := float32(0.76 + 0.24*fg.z)
	sx, sy, rot := zScale, zScale, fg.rot
	goatX := x
	tint := [3]float32{shade, shade, shade}
	skipGenericGoat := false

	drawGoatSprite := func(gx, gy, gsx, gsy, grot float64, gt [3]float32) {
		if g.assets != nil && g.assets.hater != nil {
			op := &ebiten.DrawImageOptions{}
			op.Filter = ebiten.FilterLinear
			op.GeoM.Translate(-48, -36)
			op.GeoM.Scale(gsx, gsy)
			op.GeoM.Rotate(grot)
			op.GeoM.Translate(gx, gy)
			op.ColorScale.Scale(gt[0], gt[1], gt[2], 1)
			screen.DrawImage(g.assets.haterFrame(fg.frame), op)
		} else {
			vector.DrawFilledRect(screen, float32(gx-36*gsx), float32(gy-28*gsy), float32(72*gsx), float32(56*gsy), terracottaColor, false)
		}
	}

	// Pass 1 (BEHIND goat) + tint setup
	switch fg.kind {
	case powerShield:
		tint = [3]float32{shade * 1.06, shade * 1.02, shade * 0.88}
		fillEllipse(screen, float32(x), float32(y+10*zScale), float32(42*zScale), float32(14*zScale), straightRGBA(232, 206, 146, 56))
		ringR := float32((32 + 4*math.Sin(t*4+float64(i))) * zScale)
		vector.StrokeCircle(screen, float32(x), float32(y), ringR, float32(3.2*zScale), straightRGBA(246, 212, 108, 175), true)

	case powerLaser:
		tint = [3]float32{shade * 0.68, shade * 1.52, shade * 1.95}
		p1 := float32((30 + 5*math.Sin(t*7+float64(i))) * zScale)
		p2 := float32((24 + 4*math.Cos(t*9+float64(i)*1.3)) * zScale)
		vector.StrokeCircle(screen, float32(x), float32(y), p1, float32(2.4*zScale), straightRGBA(120, 236, 255, 195), true)
		vector.StrokeCircle(screen, float32(x), float32(y), p2, float32(2.0*zScale), straightRGBA(236, 72, 196, 175), true)

	case powerLasso:
		// Warm bullwhip flash sparkle behind the hogtied goat
		sparkR := float32((28 + 3*math.Sin(t*8+float64(i))) * zScale)
		vector.StrokeCircle(screen, float32(x-12*zScale), float32(y-10*zScale), sparkR*0.42, float32(1.4*zScale), straightRGBA(255, 232, 140, 105), true)
		drawPileEllipse(screen, float32(x), float32(y-2*zScale), float32(33*zScale), float32(13.5*zScale), float32(3.2*zScale), straightRGBA(186, 134, 48, 220))

	case powerPiano:
		// Squashed goat drawn FIRST beneath the wrecked grand piano.
		drawGoatSprite(x, y+18*zScale, 1.38*zScale, 0.26*zScale, 0, tint)
		skipGenericGoat = true

	case powerShock:
		tint = [3]float32{shade * 1.10, shade * 0.98, shade * 0.84}
		for k := 0; k < 2; k++ {
			kp := math.Mod(t*0.85+float64(k)*0.5+float64(i)*0.17, 1.0)
			rr := float32((24 + 28*kp) * zScale)
			aa := uint8(185 * (1.0 - kp))
			vector.StrokeCircle(screen, float32(x), float32(y), rr, float32((2.8*(1-kp)+0.8)*zScale), straightRGBA(255, 200, 110, aa), true)
		}
		for k := 0; k < 3; k++ {
			syS := float32(y + float64(-14+k*14)*zScale)
			sl := float32(float64(18+(k%2)*12) * zScale)
			vector.StrokeLine(screen, float32(x)-sl-float32(22*zScale), syS, float32(x)-float32(16*zScale), syS, float32(1.8*zScale), straightRGBA(255, 224, 150, 145), true)
		}

	case powerFreeze:
		cx, cy := float32(x), float32(y)
		hw, hh := float32(44*zScale), float32(39*zScale)
		ex, ey := float32(16*zScale), float32(-14*zScale)
		drawPileQuad(screen, cx-hw+ex, cy-hh+ey, cx+hw+ex, cy-hh+ey, cx+hw+ex, cy+hh+ey, cx-hw+ex, cy+hh+ey, straightRGBA(72, 162, 214, 122))
		for k := 0; k < 6; k++ {
			seed := math.Sin(float64(k*43+fg.frame*5+i*7)) * 43758.5453
			rf := seed - math.Floor(seed)
			bx := cx - hw*0.72 + float32(rf)*hw*1.44
			by := cy - hh*0.72 + float32(math.Mod(float64(k)*0.31, 1.0))*hh*1.44
			vector.DrawFilledCircle(screen, bx, by, float32((1.8+float64(k%3)*0.9)*zScale), straightRGBA(232, 250, 255, 138), true)
		}
		tint = [3]float32{shade * 0.62, shade * 0.94, shade * 1.55}
		if !fg.landed {
			goatX += math.Sin(t*22+float64(i)) * 1.8
		}
		rot = fg.rot * 0.32
		sx, sy = 0.92*zScale, 0.92*zScale

	case powerWarp:
		tint = [3]float32{shade * 1.18, shade * 0.86, shade * 1.35}
		hues := [7]color.RGBA{{255, 80, 80, 0}, {255, 170, 40, 0}, {255, 240, 70, 0}, {90, 230, 110, 0}, {70, 170, 255, 0}, {120, 90, 255, 0}, {200, 100, 255, 0}}
		pr := float32((28 + 5*math.Sin(t*4.5+float64(i))) * zScale)
		rc := hues[(i+int(t*4))%7]
		rc.A = 145
		vector.StrokeCircle(screen, float32(x), float32(y), pr, float32(2.6*zScale), rc, true)
		for arm := 0; arm < 3; arm++ {
			baseA := float64(arm)*2*math.Pi/3.0 + t*3.8 + float64(i)*0.7
			px0, py0 := float32(x), float32(y)
			for sIdx := 1; sIdx <= 8; sIdx++ {
				u := float64(sIdx) / 8.0
				rad := 40.0 * u * zScale
				ang := baseA + u*3.1
				nx := float32(x + math.Cos(ang)*rad)
				ny := float32(y + math.Sin(ang)*rad)
				hc := hues[(arm*2+sIdx)%7]
				hc.A = uint8(190 * (1.0 - u*0.35))
				vector.StrokeLine(screen, px0, py0, nx, ny, float32((2.8*(1-u*0.45)+0.8)*zScale), hc, true)
				px0, py0 = nx, ny
			}
		}

	case powerL8Dodge:
		tint = [3]float32{shade * 1.12, shade * 1.04, shade * 0.86}
		vector.StrokeCircle(screen, float32(x), float32(y-4*zScale), float32(34*zScale), float32(2.0*zScale), straightRGBA(255, 228, 138, 145), true)
		vector.StrokeCircle(screen, float32(x), float32(y-4*zScale), float32(28*zScale), float32(1.4*zScale), straightRGBA(186, 212, 255, 115), true)
	}

	if !skipGenericGoat {
		drawGoatSprite(goatX, y, sx, sy, rot, tint)
	}

	// Pass 2 (IN FRONT of goat)
	switch fg.kind {
	case powerShield:
		for k := 0; k < 6; k++ {
			ang := t*2.1 + float64(k)*math.Pi/3.0 + float64(i)
			hx := x + math.Cos(ang)*32*zScale
			hy := y + math.Sin(ang)*22*zScale
			ta := ang + math.Pi*0.42
			ca, sa := float32(math.Cos(ta)*8*zScale), float32(math.Sin(ta)*8*zScale)
			vector.StrokeLine(screen, float32(hx)-ca, float32(hy)-sa, float32(hx)+ca, float32(hy)+sa, float32(2.2*zScale), straightRGBA(246, 206, 84, 235), true)
		}
		for k := 0; k < 3; k++ {
			a := t*4.2 + float64(k)*2*math.Pi/3.0 + float64(i)
			vector.DrawFilledCircle(screen, float32(x+math.Cos(a)*26*zScale), float32(y-34*zScale+math.Sin(a)*8*zScale), float32(2.8*zScale), straightRGBA(255, 238, 152, 225), true)
		}

	case powerLaser:
		for s := 0; s < 3; s++ {
			baseA := float64(s)*2*math.Pi/3.0 + t*8.0 + float64(i)*1.1
			rIn, rOut := 12.0*zScale, 36.0*zScale
			ax0 := float32(x + math.Cos(baseA)*rIn)
			ay0 := float32(y + math.Sin(baseA)*rIn)
			midA := baseA + 0.35*math.Sin(t*15+float64(s+i))
			axM := float32(x + math.Cos(midA)*(rIn+rOut)*0.52)
			ayM := float32(y + math.Sin(midA)*(rIn+rOut)*0.52)
			ax1 := float32(x + math.Cos(baseA+0.12)*rOut)
			ay1 := float32(y + math.Sin(baseA+0.12)*rOut)
			arcClr := straightRGBA(236, 72, 196, 220)
			if s%2 == 0 {
				arcClr = straightRGBA(120, 236, 255, 235)
			}
			vector.StrokeLine(screen, ax0, ay0, axM, ayM, float32(2.6*zScale), arcClr, true)
			vector.StrokeLine(screen, axM, ayM, ax1, ay1, float32(2.2*zScale), arcClr, true)
			vector.StrokeLine(screen, ax0, ay0, axM, ayM, float32(1.1*zScale), straightRGBA(255, 255, 255, 240), true)
			vector.StrokeLine(screen, axM, ayM, ax1, ay1, float32(1.0*zScale), straightRGBA(255, 255, 255, 240), true)
		}
		pCols := [4]color.RGBA{{120, 236, 255, 240}, {236, 72, 196, 235}, {255, 244, 116, 230}, {255, 255, 255, 245}}
		for k := 0; k < 6; k++ {
			a := t*5.2 + float64(k)*math.Pi/3.0 + float64(i)*0.5
			rOrb := (28.0 + 7.0*math.Sin(t*6+float64(k))) * zScale
			twinkle := float32(0.7 + 0.3*math.Abs(math.Sin(t*9+float64(k*2))))
			vector.DrawFilledCircle(screen, float32(x+math.Cos(a)*rOrb), float32(y+math.Sin(a)*rOrb*0.72), float32(2.8*zScale)*twinkle, pCols[(k+i)%4], true)
		}

	case powerLasso:
		rx, ry := float32(32*zScale), float32(13*zScale)
		cyL := float32(y - 2*zScale)
		drawPileEllipse(screen, float32(x), cyL, rx, ry, float32(3.6*zScale), straightRGBA(222, 168, 66, 245))
		drawPileEllipse(screen, float32(x), cyL-float32(1*zScale), rx, ry, float32(1.3*zScale), straightRGBA(255, 232, 140, 235))
		knotX, knotY := float32(x)-rx+float32(2*zScale), cyL
		vector.DrawFilledCircle(screen, knotX, knotY, float32(4.0*zScale), straightRGBA(255, 232, 140, 245), true)
		// Curling braided rope tail hanging from the Honda knot
		px0, py0 := knotX, knotY
		for k := 1; k <= 5; k++ {
			u := float32(k) / 5.0
			px1 := knotX - u*float32(18*zScale) + float32(math.Sin(t*4.5+float64(k+i))*5.0*zScale)*u
			py1 := knotY + u*float32(34*zScale)
			vector.StrokeLine(screen, px0, py0, px1, py1, (2.8-u*0.8)*float32(zScale), straightRGBA(222, 168, 66, 235), true)
			px0, py0 = px1, py1
		}

	case powerPiano:
		pianoTilt := 0.06 + 0.025*math.Sin(t*3.2+float64(i))
		g.drawGrandPianoSprite(screen, x, y-16*zScale, 114*zScale, 1.0, 1.0, pianoTilt, 1.0)
		// 2 coiling brass strings springing up from the wrecked lid
		for k := 0; k < 2; k++ {
			bx := float32(x + float64(-18+k*36)*zScale)
			by := float32(y - 34*zScale)
			px0, py0 := bx, by
			for s := 1; s <= 7; s++ {
				u := float32(s) / 7.0
				ang := float64(s)*1.3 + t*3.0 + float64(k*2+i)
				nx := bx + float32(math.Sin(ang)*5.5*zScale)
				ny := by - u*float32(22*zScale)
				vector.StrokeLine(screen, px0, py0, nx, ny, float32(1.5*zScale), straightRGBA(232, 198, 102, 230), true)
				px0, py0 = nx, ny
			}
		}
		// 4 scattered ivory & ebony piano keys around the base
		for k := 0; k < 4; k++ {
			kx := float32(x + float64(-38+k*25)*zScale)
			ky := float32(y + float64(22+(k%2)*6)*zScale)
			ang := float64(k)*0.9 + float64(i)*0.4
			ca, sa := float32(math.Cos(ang)*7*zScale), float32(math.Sin(ang)*7*zScale)
			kClr := straightRGBA(252, 246, 232, 245)
			if k%2 == 1 {
				kClr = straightRGBA(28, 22, 20, 245)
			}
			vector.StrokeLine(screen, kx-ca, ky-sa, kx+ca, ky+sa, float32(3.5*zScale), kClr, true)
		}
		// 2 floating golden eighth-notes
		for k := 0; k < 2; k++ {
			nx := float32(x + float64(-22+k*44)*zScale + math.Sin(t*3.2+float64(k+i))*6*zScale)
			ny := float32(y - (50+float64(k*8)+5*math.Sin(t*2.6+float64(k)))*zScale)
			drawEighthNote(screen, nx, ny, float32(0.72*zScale), straightRGBA(255, 238, 152, 230))
		}

	case powerShock:
		for k := 0; k < 3; k++ {
			a := t*2.4 + float64(k)*2*math.Pi/3.0 + float64(i)
			nx := float32(x + math.Cos(a)*34*zScale)
			ny := float32(y - 12*zScale + math.Sin(a)*16*zScale)
			drawEighthNote(screen, nx, ny, float32(0.76*zScale), straightRGBA(255, 214, 112, 235))
		}
		for k := 0; k < 4; k++ {
			a := -t*3.2 + float64(k)*math.Pi/2.0 + float64(i)
			vector.DrawFilledCircle(screen, float32(x+math.Cos(a)*30*zScale), float32(y+math.Sin(a)*20*zScale), float32(2.1*zScale), straightRGBA(255, 232, 168, 215), true)
		}

	case powerFreeze:
		cx, cy := float32(x), float32(y)
		hw, hh := float32(44*zScale), float32(39*zScale)
		ex, ey := float32(16*zScale), float32(-14*zScale)
		// Front translucent crystal shell + snow-rim top + glacial right facet
		drawPileQuad(screen, cx-hw, cy-hh, cx+hw, cy-hh, cx+hw, cy+hh, cx-hw, cy+hh, straightRGBA(162, 226, 255, 90))
		drawPileQuad(screen, cx-hw, cy-hh, cx+hw, cy-hh, cx+hw+ex, cy-hh+ey, cx-hw+ex, cy-hh+ey, straightRGBA(228, 248, 255, 146))
		drawPileQuad(screen, cx+hw, cy-hh, cx+hw+ex, cy-hh+ey, cx+hw+ex, cy+hh+ey, cx+hw, cy+hh, straightRGBA(104, 188, 232, 126))
		// 2 glossy diagonal glass specular sheen bands
		drawPileQuad(screen, cx-hw+float32(8*zScale), cy-hh+float32(3*zScale), cx-hw+float32(26*zScale), cy-hh+float32(3*zScale), cx-hw+float32(44*zScale), cy+hh-float32(3*zScale), cx-hw+float32(26*zScale), cy+hh-float32(3*zScale), straightRGBA(255, 255, 255, 62))
		drawPileQuad(screen, cx-hw+float32(36*zScale), cy-hh+float32(3*zScale), cx-hw+float32(45*zScale), cy-hh+float32(3*zScale), cx-hw+float32(63*zScale), cy+hh-float32(3*zScale), cx-hw+float32(54*zScale), cy+hh-float32(3*zScale), straightRGBA(255, 255, 255, 44))
		// Forked internal ice-fracture cracks
		crackCol := straightRGBA(240, 252, 255, 200)
		vector.StrokeLine(screen, cx-hw+float32(14*zScale), cy-hh+float32(16*zScale), cx-float32(12*zScale), cy-float32(6*zScale), float32(1.4*zScale), crackCol, true)
		vector.StrokeLine(screen, cx-float32(12*zScale), cy-float32(6*zScale), cx-float32(3*zScale), cy+float32(9*zScale), float32(1.1*zScale), crackCol, true)
		vector.StrokeLine(screen, cx-float32(12*zScale), cy-float32(6*zScale), cx-float32(24*zScale), cy+float32(8*zScale), float32(1.0*zScale), crackCol, true)
		vector.StrokeLine(screen, cx+hw-float32(10*zScale), cy+float32(8*zScale), cx+float32(15*zScale), cy+float32(20*zScale), float32(1.2*zScale), crackCol, true)
		// Hanging triangular icicles along top & bottom edges
		for k := 0; k < 4; k++ {
			ix := cx - hw + float32(float64(12+k*21)*zScale)
			ih := float32(float64(8+(k%3)*5) * zScale)
			var ic vector.Path
			ic.MoveTo(ix-float32(3.8*zScale), cy-hh)
			ic.LineTo(ix+float32(3.8*zScale), cy-hh)
			ic.LineTo(ix, cy-hh+ih)
			ic.Close()
			fillPath(screen, &ic, straightRGBA(236, 252, 255, 195))
		}
		for k := 0; k < 3; k++ {
			ix := cx - hw + float32(float64(16+k*26)*zScale)
			ih := float32(float64(7+(k%2)*4) * zScale)
			var ic vector.Path
			ic.MoveTo(ix-float32(3.4*zScale), cy+hh-float32(1.5*zScale))
			ic.LineTo(ix+float32(3.4*zScale), cy+hh-float32(1.5*zScale))
			ic.LineTo(ix, cy+hh+ih)
			ic.Close()
			fillPath(screen, &ic, straightRGBA(218, 246, 255, 198))
		}
		// Crisp beveled white-cyan outer edges
		edgeCol := straightRGBA(242, 252, 255, 232)
		vector.StrokeRect(screen, cx-hw, cy-hh, hw*2, hh*2, float32(2.2*zScale), edgeCol, false)
		vector.StrokeLine(screen, cx-hw, cy-hh, cx-hw+ex, cy-hh+ey, float32(1.9*zScale), edgeCol, true)
		vector.StrokeLine(screen, cx+hw, cy-hh, cx+hw+ex, cy-hh+ey, float32(1.9*zScale), edgeCol, true)
		vector.StrokeLine(screen, cx+hw, cy+hh, cx+hw+ex, cy+hh+ey, float32(1.9*zScale), edgeCol, true)
		vector.StrokeLine(screen, cx-hw+ex, cy-hh+ey, cx+hw+ex, cy-hh+ey, float32(1.9*zScale), edgeCol, true)
		vector.StrokeLine(screen, cx+hw+ex, cy-hh+ey, cx+hw+ex, cy+hh+ey, float32(1.9*zScale), edgeCol, true)
		// 3 rotating miniature 6-pointed snowflakes & glittering frost specks
		for k := 0; k < 3; k++ {
			a := t*1.7 + float64(k)*2*math.Pi/3.0 + float64(i)
			fxS := cx + float32(math.Cos(a)*float64(hw+11*float32(zScale)))
			fyS := cy + float32(math.Sin(a)*float64(hh+6*float32(zScale)))
			drawSnowflake(screen, fxS, fyS, float32(5.2*zScale), t*1.6+float64(k), straightRGBA(244, 252, 255, 232))
		}
		vector.DrawFilledCircle(screen, cx-hw-float32(6*zScale), cy-hh*0.3, float32(2.0*zScale), straightRGBA(248, 254, 255, 225), true)
		vector.DrawFilledCircle(screen, cx+hw+ex*0.7, cy+hh*0.25, float32(2.2*zScale), straightRGBA(248, 254, 255, 215), true)

	case powerWarp:
		hues := [7]color.RGBA{{255, 80, 80, 230}, {255, 170, 40, 230}, {255, 240, 70, 230}, {90, 230, 110, 230}, {70, 170, 255, 230}, {120, 90, 255, 230}, {200, 100, 255, 230}}
		for s := 0; s < 7; s++ {
			a := t*3.8 + float64(s)*2*math.Pi/7.0 + float64(i)
			r := 32.0 * zScale
			vector.DrawFilledCircle(screen, float32(x+math.Cos(a)*r), float32(y+math.Sin(a)*r*0.72), float32(4.2*zScale), hues[s], true)
		}

	case powerL8Dodge:
		for k := 0; k < 2; k++ {
			a := t*2.1 + float64(k)*math.Pi + float64(i)
			nc := straightRGBA(255, 224, 110, 235)
			if k == 1 {
				nc = straightRGBA(186, 212, 255, 230)
			}
			drawEighthNote(screen, float32(x+math.Cos(a)*30*zScale), float32(y-26*zScale+math.Sin(a)*10*zScale), float32(0.70*zScale), nc)
		}
		for s := 0; s < 3; s++ {
			a := t*6 + float64(s)*2*math.Pi/3 + float64(i)
			starClr := straightRGBA(255, 224, 110, 235)
			if s%2 == 1 {
				starClr = straightRGBA(186, 212, 255, 225)
			}
			vector.DrawFilledCircle(screen, float32(x+math.Cos(a)*28*zScale), float32(y-38*zScale+math.Sin(a)*8*zScale), float32(3.8*zScale), starClr, true)
		}
	}
}
