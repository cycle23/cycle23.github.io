package main

import (
	"image/color"
	"math"
	"math/rand"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/text/v2"
	"github.com/hajimehoshi/ebiten/v2/vector"
)

const (
	parallaxSpan      = 9600.0 // 40s at 240 px/s before any prop pattern repeats
	cloudScrollFactor = 0.08
	farRidgeFactor    = 0.18
	midRidgeFactor    = 0.30
	midPropFactor     = 0.55
	nearPropFactor    = 0.86
)

type propKind int

const (
	propBarn propKind = iota
	propSilo
	propTreeRound
	propTreePine
	propCactus
	propBush
	propFence
	propLantern
	propHay
	propSign
	propPerson
	propRock
)

type sceneProp struct {
	kind  propKind
	x     float64
	scale float64
	layer int // 0 = midground (0.55x), 1 = near (0.86x)
	text  string
}

type pathDetail struct {
	x      float64
	yOff   float64
	radius float32
	isTuft bool
}

type levelPalette struct {
	farRidge  color.RGBA
	midRidge  color.RGBA
	turf      color.RGBA
	turfEdge  color.RGBA
	path      color.RGBA
	pathShade color.RGBA
	pebble    color.RGBA
	wall      color.RGBA
	roof      color.RGBA
	foliage   color.RGBA
	accent    color.RGBA
	signs     []string
	treeKind  propKind
}

var levelPalettes = [7]levelPalette{
	// L1: Default (Folk pasture)
	{
		farRidge: color.RGBA{138, 166, 146, 155}, midRidge: color.RGBA{102, 136, 98, 210},
		turf: color.RGBA{108, 146, 86, 255}, turfEdge: color.RGBA{74, 108, 60, 255},
		path: color.RGBA{208, 166, 112, 255}, pathShade: color.RGBA{176, 134, 84, 255},
		pebble: color.RGBA{128, 104, 78, 255}, wall: color.RGBA{182, 74, 62, 255},
		roof: color.RGBA{112, 48, 42, 255}, foliage: color.RGBA{76, 122, 66, 255},
		accent: color.RGBA{242, 206, 82, 255},
		signs:  []string{"GET ROOSTERS!", "NO GOATS!", "GO DONKEY!", "WATCH FOR GOATS"},
		treeKind: propTreeRound,
	},
	// L2: Synth (Golden-hour meadow)
	{
		farRidge: color.RGBA{154, 142, 158, 155}, midRidge: color.RGBA{122, 128, 86, 210},
		turf: color.RGBA{124, 142, 74, 255}, turfEdge: color.RGBA{86, 104, 52, 255},
		path: color.RGBA{196, 152, 104, 255}, pathShade: color.RGBA{162, 118, 76, 255},
		pebble: color.RGBA{122, 92, 66, 255}, wall: color.RGBA{136, 96, 68, 255},
		roof: color.RGBA{84, 58, 44, 255}, foliage: color.RGBA{92, 126, 62, 255},
		accent: color.RGBA{255, 198, 78, 255},
		signs:  []string{"STRUM ON!", "DUSK WATCH", "NO GOATS", "FIREFLIES!"},
		treeKind: propTreeRound,
	},
	// L3: GoldRush (Western canyon)
	{
		farRidge: color.RGBA{204, 134, 96, 150}, midRidge: color.RGBA{182, 104, 68, 215},
		turf: color.RGBA{206, 158, 102, 255}, turfEdge: color.RGBA{164, 116, 68, 255},
		path: color.RGBA{218, 174, 118, 255}, pathShade: color.RGBA{184, 136, 86, 255},
		pebble: color.RGBA{134, 88, 56, 255}, wall: color.RGBA{152, 106, 72, 255},
		roof: color.RGBA{96, 62, 42, 255}, foliage: color.RGBA{86, 134, 78, 255},
		accent: color.RGBA{248, 212, 74, 255},
		signs:  []string{"GOLD AHEAD!", "WANTED: GOAT", "ROOSTER GOLD", "YEE-HAW!"},
		treeKind: propCactus,
	},
	// L4: Original -> Psychedelic
	{
		farRidge: color.RGBA{168, 114, 188, 155}, midRidge: color.RGBA{112, 156, 168, 215},
		turf: color.RGBA{128, 86, 168, 255}, turfEdge: color.RGBA{86, 192, 168, 255},
		path: color.RGBA{222, 158, 198, 255}, pathShade: color.RGBA{176, 116, 168, 255},
		pebble: color.RGBA{72, 206, 184, 255}, wall: color.RGBA{218, 86, 148, 255},
		roof: color.RGBA{82, 58, 152, 255}, foliage: color.RGBA{76, 198, 142, 255},
		accent: color.RGBA{255, 232, 72, 255},
		signs:  []string{"FAR OUT!", "FREE ROOSTERS", "COSMIC GOAT?", "GROOVY!"},
		treeKind: propTreeRound,
	},
	// L5: Ragtime (1920s saloon dusk)
	{
		farRidge: color.RGBA{148, 116, 128, 150}, midRidge: color.RGBA{118, 92, 86, 210},
		turf: color.RGBA{168, 138, 96, 255}, turfEdge: color.RGBA{126, 98, 66, 255},
		path: color.RGBA{204, 168, 124, 255}, pathShade: color.RGBA{168, 132, 92, 255},
		pebble: color.RGBA{114, 86, 62, 255}, wall: color.RGBA{164, 108, 72, 255},
		roof: color.RGBA{86, 56, 48, 255}, foliage: color.RGBA{106, 122, 78, 255},
		accent: color.RGBA{255, 216, 112, 255},
		signs:  []string{"CATCH ROOSTER", "NO GOATS!", "RAGTIME!", "STEP RIGHT UP"},
		treeKind: propTreeRound,
	},
	// L6: FiddleHyb (Appalachian misty pine)
	{
		farRidge: color.RGBA{122, 152, 156, 155}, midRidge: color.RGBA{78, 118, 108, 215},
		turf: color.RGBA{92, 132, 84, 255}, turfEdge: color.RGBA{62, 94, 58, 255},
		path: color.RGBA{186, 148, 104, 255}, pathShade: color.RGBA{152, 116, 78, 255},
		pebble: color.RGBA{108, 96, 82, 255}, wall: color.RGBA{142, 98, 68, 255},
		roof: color.RGBA{136, 56, 48, 255}, foliage: color.RGBA{58, 104, 72, 255},
		accent: color.RGBA{242, 214, 102, 255},
		signs:  []string{"ROOSTER JIG!", "MTN GOATS!", "FIDDLE ON!", "LOOKOUT!"},
		treeKind: propTreePine,
	},
	// L7: Polka (Alpine Bavarian festival)
	{
		farRidge: color.RGBA{176, 198, 216, 165}, midRidge: color.RGBA{84, 134, 92, 215},
		turf: color.RGBA{96, 158, 78, 255}, turfEdge: color.RGBA{64, 116, 54, 255},
		path: color.RGBA{198, 174, 134, 255}, pathShade: color.RGBA{162, 138, 104, 255},
		pebble: color.RGBA{126, 124, 120, 255}, wall: color.RGBA{234, 224, 200, 255},
		roof: color.RGBA{154, 78, 52, 255}, foliage: color.RGBA{54, 108, 64, 255},
		accent: color.RGBA{232, 68, 68, 255},
		signs:  []string{"YODEL!", "ACHTUNG GOAT", "PROST!", "POLKA TIME"},
		treeKind: propTreePine,
	},
}

type parallaxWorld struct {
	props   [7][]sceneProp
	details [7][]pathDetail
}

func newParallaxWorld() *parallaxWorld {
	pw := &parallaxWorld{}
	for lv := 0; lv < 7; lv++ {
		pal := levelPalettes[lv]
		rng := rand.New(rand.NewSource(int64(2026 + lv*97)))

		// Midground buildings, silos, distant trees (~30 props across 9600 px).
		x := 120.0
		for x < parallaxSpan-200 {
			r := rng.Float64()
			var k propKind
			switch {
			case r < 0.28:
				k = propBarn
			case r < 0.42:
				k = propSilo
			case r < 0.72:
				k = pal.treeKind
			default:
				k = propBush
			}
			pw.props[lv] = append(pw.props[lv], sceneProp{
				kind:  k,
				x:     x,
				scale: 0.72 + rng.Float64()*0.26,
				layer: 0,
			})
			x += 230 + rng.Float64()*190
		}

		// Near-ground fences, bushes, trees, lanterns, hay, people, signs (~42 props across 9600 px).
		x = 80.0
		signIdx := 0
		for x < parallaxSpan-150 {
			r := rng.Float64()
			var k propKind
			txt := ""
			switch {
			case r < 0.14:
				k = propSign
				txt = pal.signs[signIdx%len(pal.signs)]
				signIdx++
			case r < 0.26:
				k = propPerson
			case r < 0.42:
				k = propFence
			case r < 0.56:
				k = pal.treeKind
			case r < 0.68:
				k = propBush
			case r < 0.79:
				k = propHay
			case r < 0.90:
				k = propLantern
			default:
				k = propRock
			}
			pw.props[lv] = append(pw.props[lv], sceneProp{
				kind:  k,
				x:     x,
				scale: 0.85 + rng.Float64()*0.30,
				layer: 1,
				text:  txt,
			})
			x += 170 + rng.Float64()*150
		}

		// Deterministic path pebbles & grass tufts across full 9600 px.
		for i := 0; i < 240; i++ {
			pw.details[lv] = append(pw.details[lv], pathDetail{
				x:      rng.Float64() * parallaxSpan,
				yOff:   rng.Float64() * 32,
				radius: 2 + float32(rng.Float64()*3.5),
				isTuft: rng.Float64() < 0.35,
			})
		}
	}
	return pw
}

var worldParallax = newParallaxWorld()

func wrapPos(x, span float64) float64 {
	return math.Mod(math.Mod(x, span)+span, span)
}

func drawRidgeBand(screen *ebiten.Image, offset, baseY, amp float64, freq1, freq2 float64, clr color.Color) {
	const step = 16.0
	for x := 0.0; x < worldW+step; x += step {
		wx := x + offset
		h := amp*(0.62*math.Sin(wx*freq1)+0.38*math.Sin(wx*freq2+1.3))
		topY := float32(baseY - math.Abs(h))
		vector.DrawFilledRect(screen, float32(x), topY, float32(step+1), float32(worldH)-topY, clr, false)
	}
}

func (g *game) signFaceForLevel(lv int) *text.GoTextFace {
	if g.fonts == nil {
		return nil
	}
	switch lv {
	case 2, 4: // GoldRush, Ragtime
		return g.fonts.signCaps
	case 3, 5: // Psychedelic, Appalachian
		return g.fonts.signMono
	default: // Folk, Synth, Alpine
		return g.fonts.signItalic
	}
}

func drawWoodenSign(screen *ebiten.Image, face *text.GoTextFace, msg string, cx, baseY, sc float64) {
	postH := float32(62 * sc)
	vector.DrawFilledRect(screen, float32(cx)-4, float32(baseY)-postH, 8, postH, color.RGBA{96, 66, 42, 255}, false)
	var w, h float64
	if face != nil {
		w, h = text.Measure(msg, face, 0)
	} else {
		w, h = float64(len(msg)*8), 14
	}
	bw := float32(math.Max(68, w+24))
	bh := float32(h + 14)
	bx := float32(cx) - bw/2
	by := float32(baseY) - postH - bh/2
	// Dark ink frame + warm wood plank + cream parchment inner + corner nail rivets
	vector.DrawFilledRect(screen, bx-3, by-3, bw+6, bh+6, inkColor, false)
	vector.DrawFilledRect(screen, bx, by, bw, bh, color.RGBA{176, 130, 82, 255}, false)
	vector.DrawFilledRect(screen, bx+3, by+3, bw-6, bh-6, creamColor, false)
	for _, nx := range [2]float32{bx + 6, bx + bw - 6} {
		for _, ny := range [2]float32{by + 6, by + bh - 6} {
			vector.DrawFilledCircle(screen, nx, ny, 2, inkColor, true)
		}
	}
	drawCenteredText(screen, face, msg, cx, float64(by+bh/2), inkColor)
}

func (g *game) drawPropSprite(screen, img *ebiten.Image, sx, baseY, sc float64, alpha float32) bool {
	if img == nil {
		return false
	}
	b := img.Bounds()
	w, h := float64(b.Dx()), float64(b.Dy())
	op := &ebiten.DrawImageOptions{}
	op.Filter = ebiten.FilterLinear
	op.GeoM.Translate(-w/2, -h)
	op.GeoM.Scale(sc, sc)
	op.GeoM.Translate(sx, baseY)
	if alpha < 1 {
		op.ColorScale.ScaleAlpha(alpha)
	}
	screen.DrawImage(img, op)
	return true
}

func (g *game) propImageFor(p sceneProp, lv int) *ebiten.Image {
	if g.assets == nil || g.assets.props == nil {
		return nil
	}
	switch p.kind {
	case propBarn:
		switch lv {
		case 4:
			return g.assets.props["saloon"]
		case 5:
			return g.assets.props["cabin"]
		case 6:
			return g.assets.props["chalet"]
		default:
			return g.assets.props["barn_folk"]
		}
	case propSilo:
		return g.assets.props["silo_folk"]
	case propTreeRound:
		return g.assets.props["tree_round"]
	case propTreePine:
		return g.assets.props["tree_pine"]
	case propCactus:
		return g.assets.props["cactus"]
	case propBush:
		return g.assets.props["bush"]
	case propFence:
		return g.assets.props["fence"]
	case propLantern:
		return g.assets.props["lantern"]
	case propHay:
		return g.assets.props["hay"]
	case propRock:
		return g.assets.props["rock"]
	case propPerson:
		switch lv {
		case 2:
			return g.assets.props["prospector"]
		case 5, 6:
			return g.assets.props["musician"]
		default:
			return g.assets.props["farmer"]
		}
	}
	return nil
}

func (g *game) drawProp(screen *ebiten.Image, p sceneProp, sx, baseY float64, pal levelPalette, lv int) {
	sc := p.scale
	alpha := float32(1.0)
	if p.layer == 0 {
		baseY -= 26 // push midground slightly higher for depth
		alpha = 0.88
	}
	if p.kind == propSign {
		drawWoodenSign(screen, g.signFaceForLevel(lv), p.text, sx, baseY, sc)
		return
	}
	if g.drawPropSprite(screen, g.propImageFor(p, lv), sx, baseY, sc, alpha) {
		return
	}
	switch p.kind {
	case propBarn:
		w, h := float32(126*sc), float32(84*sc)
		x, y := float32(sx)-w/2, float32(baseY)-h
		vector.DrawFilledRect(screen, x-2, y-2, w+4, h+4, inkColor, false)
		vector.DrawFilledRect(screen, x, y, w, h, pal.wall, false)
		// Roof cap
		vector.DrawFilledRect(screen, x-8, y-float32(22*sc), w+16, float32(24*sc), pal.roof, false)
		// Door
		vector.DrawFilledRect(screen, float32(sx)-float32(18*sc), float32(baseY)-float32(42*sc), float32(36*sc), float32(42*sc), creamColor, false)
	case propSilo:
		w, h := float32(42*sc), float32(118*sc)
		x, y := float32(sx)-w/2, float32(baseY)-h
		vector.DrawFilledRect(screen, x-2, y-2, w+4, h+4, inkColor, false)
		vector.DrawFilledRect(screen, x, y, w, h, creamColor, false)
		vector.DrawFilledCircle(screen, float32(sx), y, w/2, pal.roof, true)
	case propTreeRound:
		tw, th := float32(16*sc), float32(58*sc)
		vector.DrawFilledRect(screen, float32(sx)-tw/2, float32(baseY)-th, tw, th, color.RGBA{102, 72, 48, 255}, false)
		vector.DrawFilledCircle(screen, float32(sx), float32(baseY)-th-float32(18*sc), float32(34*sc), pal.foliage, true)
		vector.DrawFilledCircle(screen, float32(sx)-float32(18*sc), float32(baseY)-th-float32(8*sc), float32(22*sc), pal.foliage, true)
		vector.DrawFilledCircle(screen, float32(sx)+float32(18*sc), float32(baseY)-th-float32(8*sc), float32(22*sc), pal.foliage, true)
	case propTreePine:
		tw, th := float32(14*sc), float32(40*sc)
		vector.DrawFilledRect(screen, float32(sx)-tw/2, float32(baseY)-th, tw, th, color.RGBA{92, 64, 44, 255}, false)
		for tier := 0; tier < 3; tier++ {
			ty := float32(baseY) - th - float32(tier*24)*float32(sc)
			r := float32(36-tier*8) * float32(sc)
			vector.DrawFilledCircle(screen, float32(sx), ty, r*0.72, pal.foliage, true)
		}
	case propCactus:
		w, h := float32(18*sc), float32(82*sc)
		x, y := float32(sx)-w/2, float32(baseY)-h
		vector.DrawFilledRect(screen, x, y, w, h, pal.foliage, false)
		vector.DrawFilledRect(screen, x-float32(18*sc), y+float32(24*sc), float32(18*sc), float32(12*sc), pal.foliage, false)
		vector.DrawFilledRect(screen, x-float32(18*sc), y+float32(8*sc), float32(12*sc), float32(20*sc), pal.foliage, false)
		vector.DrawFilledRect(screen, x+w, y+float32(34*sc), float32(16*sc), float32(12*sc), pal.foliage, false)
		vector.DrawFilledRect(screen, x+w+float32(6*sc), y+float32(18*sc), float32(10*sc), float32(20*sc), pal.foliage, false)
	case propBush:
		vector.DrawFilledCircle(screen, float32(sx), float32(baseY)-float32(14*sc), float32(22*sc), pal.foliage, true)
		vector.DrawFilledCircle(screen, float32(sx)+float32(16*sc), float32(baseY)-float32(10*sc), float32(16*sc), pal.turfEdge, true)
	case propFence:
		fw := float32(94 * sc)
		x := float32(sx) - fw/2
		for i := 0; i < 3; i++ {
			px := x + float32(i)*fw/2
			vector.DrawFilledRect(screen, px, float32(baseY)-float32(34*sc), 6, float32(34*sc), color.RGBA{128, 92, 62, 255}, false)
		}
		vector.DrawFilledRect(screen, x, float32(baseY)-float32(26*sc), fw+6, 5, color.RGBA{152, 112, 74, 255}, false)
		vector.DrawFilledRect(screen, x, float32(baseY)-float32(14*sc), fw+6, 5, color.RGBA{152, 112, 74, 255}, false)
	case propLantern:
		vector.DrawFilledRect(screen, float32(sx)-3, float32(baseY)-float32(66*sc), 6, float32(66*sc), inkColor, false)
		vector.DrawFilledCircle(screen, float32(sx), float32(baseY)-float32(68*sc), float32(10*sc), color.RGBA{255, 224, 110, 120}, true)
		vector.DrawFilledCircle(screen, float32(sx), float32(baseY)-float32(68*sc), float32(5*sc), pal.accent, true)
	case propHay:
		vector.DrawFilledCircle(screen, float32(sx), float32(baseY)-float32(18*sc), float32(20*sc), color.RGBA{222, 186, 86, 255}, true)
		vector.DrawFilledCircle(screen, float32(sx), float32(baseY)-float32(18*sc), float32(12*sc), color.RGBA{196, 158, 68, 255}, true)
	case propSign:
		vector.DrawFilledRect(screen, float32(sx)-4, float32(baseY)-float32(56*sc), 8, float32(56*sc), color.RGBA{112, 76, 48, 255}, false)
		drawPillBadge(screen, g.fonts.label, p.text, sx, baseY-56*sc, creamColor, inkColor)
	case propPerson:
		// Stylized waving folk figure
		vector.DrawFilledRect(screen, float32(sx)-7, float32(baseY)-float32(34*sc), 14, float32(34*sc), pal.wall, false)
		vector.DrawFilledCircle(screen, float32(sx), float32(baseY)-float32(42*sc), float32(9*sc), color.RGBA{242, 208, 174, 255}, true)
		vector.DrawFilledRect(screen, float32(sx)-10, float32(baseY)-float32(50*sc), 20, 6, pal.accent, false)
	case propRock:
		vector.DrawFilledCircle(screen, float32(sx), float32(baseY)-float32(8*sc), float32(12*sc), pal.pebble, true)
	}
}

func (g *game) drawParallaxBackground(screen *ebiten.Image, ox, oy float64) {
	lv := 0
	if g.assets != nil {
		lv = g.assets.levelIdx % len(levelPalettes)
	}
	pal := levelPalettes[lv]

	// Layer 0: Slow drifting sky/clouds (0.08x ground speed).
	screen.Fill(color.RGBA{200, 212, 209, 255})
	if g.assets != nil && g.assets.clouds != nil {
		drawTiled(screen, g.assets.clouds, g.groundOffset*cloudScrollFactor, 0, ox, oy)
	}

	// Layer 1: Soft distant & mid ridges (atmospheric perspective, 0.18x & 0.30x).
	drawRidgeBand(screen, g.groundOffset*farRidgeFactor, 540+oy, 72, 0.0024, 0.0059, pal.farRidge)
	drawRidgeBand(screen, g.groundOffset*midRidgeFactor, 592+oy, 44, 0.0038, 0.0087, pal.midRidge)

	// Layer 2a: Midground buildings & distant trees (0.55x).
	for _, p := range worldParallax.props[lv] {
		if p.layer != 0 {
			continue
		}
		sx := wrapPos(p.x-g.groundOffset*midPropFactor, parallaxSpan) - 180 + ox
		if sx > -200 && sx < worldW+200 {
			g.drawProp(screen, p, sx, 636+oy, pal, lv)
		}
	}

	// Layer 2b: Near-ground trees, bushes, fences, lanterns, people, signs (0.86x).
	for _, p := range worldParallax.props[lv] {
		if p.layer != 1 {
			continue
		}
		sx := wrapPos(p.x-g.groundOffset*nearPropFactor, parallaxSpan) - 180 + ox
		if sx > -200 && sx < worldW+200 {
			g.drawProp(screen, p, sx, 646+oy, pal, lv)
		}
	}

	// Layer 3: Single continuous seamless themed path layer (1.0x).
	vector.DrawFilledRect(screen, float32(ox), float32(636+oy), worldW, 18, pal.turf, false)
	vector.DrawFilledRect(screen, float32(ox), float32(650+oy), worldW, 4, pal.turfEdge, false)
	vector.DrawFilledRect(screen, float32(ox), float32(654+oy), worldW, 38, pal.path, false)
	vector.DrawFilledRect(screen, float32(ox), float32(686+oy), worldW, 6, pal.pathShade, false)
	vector.DrawFilledRect(screen, float32(ox), float32(692+oy), worldW, 32, pal.turf, false)

	for _, d := range worldParallax.details[lv] {
		sx := wrapPos(d.x-g.groundOffset, parallaxSpan) - 100 + ox
		if sx < -20 || sx > worldW+20 {
			continue
		}
		if d.isTuft {
			vector.DrawFilledRect(screen, float32(sx), float32(646+oy), 3, 9, pal.turfEdge, false)
			vector.DrawFilledRect(screen, float32(sx+4), float32(648+oy), 3, 7, pal.turfEdge, false)
		} else {
			vector.DrawFilledCircle(screen, float32(sx), float32(658+d.yOff+oy), d.radius, pal.pebble, true)
		}
	}
}
