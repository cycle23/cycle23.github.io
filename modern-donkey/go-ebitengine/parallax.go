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
	parallaxSpan = 9600.0 // 40s at 240 px/s; every Layer 9 sticker & sign appears exactly once

	layer1VistaSpeed   = 0.02
	layer2CloudSpeed   = 0.06
	layer3FarSpeed     = 0.12
	layer4MidFarSpeed  = 0.22
	layer5MidSpeed     = 0.38
	layer6MidNearSpeed = 0.56
	layer7NearSpeed    = 0.78
	layer8PathSpeed    = 1.00
	layer9PropSpeed    = 0.96

	layer3FarY     = 400.0
	layer4MidFarY  = 435.0
	layer5MidY     = 440.0
	layer6MidNearY = 478.0
	layer7NearY    = 556.0
	layer8PathY    = 632.0
	layer9BaseY    = 652.0
)

type propKind int

const (
	propSign propKind = iota
	propPerson
)

type sceneProp struct {
	kind       propKind
	spriteName string
	x          float64
	scale      float64
	text       string
	angle      float64 // radians tilt for wooden signs
	fontIdx    int     // 0=italic, 1=caps, 2=mono, 3=bold label
	styleIdx   int     // 0=cream/wood, 1=barn-red, 2=sage-pine, 3=gold-parchment
}

type levelPalette struct {
	turf      color.RGBA
	turfEdge  color.RGBA
	path      color.RGBA
	pathShade color.RGBA
	signs     []string
}

var levelPalettes = [7]levelPalette{
	// L1: Default (Folk pasture)
	{
		turf: color.RGBA{108, 146, 86, 255}, turfEdge: color.RGBA{74, 108, 60, 255},
		path: color.RGBA{208, 166, 112, 255}, pathShade: color.RGBA{176, 134, 84, 255},
		signs: []string{
			"GET ROOSTERS!", "NO GOATS!", "GO DONKEY!", "WATCH FOR GOATS",
			"CLUCK & DASH", "HAY THERE!", "BARN DANCE AHEAD", "MIND THE HORNS",
			"ROOSTER COUNTRY", "FRESH EGGS ->", "HOOF IT!", "MUDDY TRACK",
		},
	},
	// L2: Synth (Golden-hour meadow)
	{
		turf: color.RGBA{124, 142, 74, 255}, turfEdge: color.RGBA{86, 104, 52, 255},
		path: color.RGBA{196, 152, 104, 255}, pathShade: color.RGBA{162, 118, 76, 255},
		signs: []string{
			"STRUM ON!", "DUSK WATCH", "NO GOATS", "FIREFLIES!",
			"GOLDEN HOUR", "MEADOW JAM", "KEEP JUMPING", "SUNSET TRAIL",
			"TWILIGHT RUN", "SWEET STRINGS", "GOAT CROSSING", "ROOSTER GROOVE",
		},
	},
	// L3: GoldRush (Western canyon)
	{
		turf: color.RGBA{206, 158, 102, 255}, turfEdge: color.RGBA{164, 116, 68, 255},
		path: color.RGBA{218, 174, 118, 255}, pathShade: color.RGBA{184, 136, 86, 255},
		signs: []string{
			"GOLD AHEAD!", "WANTED: GOAT", "ROOSTER GOLD", "YEE-HAW!",
			"CANYON RUSH", "CLAIM JUMPERS", "PAN FOR FEATHERS", "DUSTY TRAIL",
			"MINE SHAFT ->", "WATCH FOR HORNS", "GOLDEN ROOSTER", "WILD WEST RUN",
		},
	},
	// L4: Original -> Psychedelic (true 2015 background + original clouds)
	{
		turf: color.RGBA{128, 86, 168, 255}, turfEdge: color.RGBA{86, 192, 168, 255},
		path: color.RGBA{222, 158, 198, 255}, pathShade: color.RGBA{176, 116, 168, 255},
		signs: []string{
			"FAR OUT!", "FREE ROOSTERS", "COSMIC GOAT?", "GROOVY!",
			"PEACE & CLUCKS", "TRIPPY TRAIL", "2015 CLASSIC!", "MIND BENDER",
			"RAINBOW ROAD", "GOOD VIBES ONLY", "DON'T HARSH MY HOP", "VINTAGE DONKEY",
		},
	},
	// L5: Ragtime (1920s saloon dusk)
	{
		turf: color.RGBA{168, 138, 96, 255}, turfEdge: color.RGBA{126, 98, 66, 255},
		path: color.RGBA{204, 168, 124, 255}, pathShade: color.RGBA{168, 132, 92, 255},
		signs: []string{
			"CATCH ROOSTER", "NO GOATS!", "RAGTIME!", "STEP RIGHT UP",
			"JAZZ ALLEY", "SWING THAT HOOF", "EXTRA! EXTRA!", "SALOON AHEAD",
			"ROARING 20s", "DANDY DONKEY", "TICKLE THE IVORIES", "NO RAMMING!",
		},
	},
	// L6: FiddleHyb (Appalachian misty pine)
	{
		turf: color.RGBA{92, 132, 84, 255}, turfEdge: color.RGBA{62, 94, 58, 255},
		path: color.RGBA{186, 148, 104, 255}, pathShade: color.RGBA{152, 116, 78, 255},
		signs: []string{
			"ROOSTER JIG!", "MTN GOATS!", "FIDDLE ON!", "LOOKOUT!",
			"HOLLER TRAIL", "PINE RIDGE RUN", "SAW THAT FIDDLE", "CREEK CROSSING",
			"MISTY PASS", "BEAR COUNTRY", "BLUEGRASS DASH", "HOLD YOUR HATS",
		},
	},
	// L7: Polka (Alpine Bavarian festival)
	{
		turf: color.RGBA{96, 158, 78, 255}, turfEdge: color.RGBA{64, 116, 54, 255},
		path: color.RGBA{198, 174, 134, 255}, pathShade: color.RGBA{162, 138, 104, 255},
		signs: []string{
			"YODEL!", "ACHTUNG GOAT", "PROST!", "POLKA TIME",
			"ALPINE EXPRESS", "PRETZELS ->", "OOM-PAH-PAH!", "PEAK PERFORMANCE",
			"SNOW LINE AHEAD", "FESTIVAL LANE", "LEDERHOSEN RUN", "BAVARIAN BOUNCE",
		},
	},
}

// 196 unique foreground stickers (28 unique per level, zero repeats per level across 9600 px).
var levelForegroundStickers = [7][]string{
	{ // L1 Folk (4 existing + 24 new)
		"grandma", "scarecrow", "l1_milkmaid", "l1_dog",
		"l1_fg_01", "l1_fg_02", "l1_fg_03", "l1_fg_04", "l1_fg_05", "l1_fg_06",
		"l1_fg_07", "l1_fg_08", "l1_fg_09", "l1_fg_10", "l1_fg_11", "l1_fg_12",
		"l1_fg_13", "l1_fg_14", "l1_fg_15", "l1_fg_16", "l1_fg_17", "l1_fg_18",
		"l1_fg_19", "l1_fg_20", "l1_fg_21", "l1_fg_22", "l1_fg_23", "l1_fg_24",
	},
	{ // L2 Synth (3 existing + 25 new)
		"guitarist", "l2_banjo_man", "l2_fiddle_girl",
		"l2_fg_01", "l2_fg_02", "l2_fg_03", "l2_fg_04", "l2_fg_05", "l2_fg_06",
		"l2_fg_07", "l2_fg_08", "l2_fg_09", "l2_fg_10", "l2_fg_11", "l2_fg_12",
		"l2_fg_13", "l2_fg_14", "l2_fg_15", "l2_fg_16", "l2_fg_17", "l2_fg_18",
		"l2_fg_19", "l2_fg_20", "l2_fg_21", "l2_fg_22", "l2_fg_23", "l2_fg_24",
		"l2_fg_25",
	},
	{ // L3 GoldRush (4 existing + 24 new)
		"prospector", "sheriff", "l3_cowboy", "l3_burro",
		"l3_fg_01", "l3_fg_02", "l3_fg_03", "l3_fg_04", "l3_fg_05", "l3_fg_06",
		"l3_fg_07", "l3_fg_08", "l3_fg_09", "l3_fg_10", "l3_fg_11", "l3_fg_12",
		"l3_fg_13", "l3_fg_14", "l3_fg_15", "l3_fg_16", "l3_fg_17", "l3_fg_18",
		"l3_fg_19", "l3_fg_20", "l3_fg_21", "l3_fg_22", "l3_fg_23", "l3_fg_24",
	},
	{ // L4 Original/Psychedelic (3 existing + 25 new)
		"wizard", "l4_flower_girl", "l4_hippie_dog",
		"l4_fg_01", "l4_fg_02", "l4_fg_03", "l4_fg_04", "l4_fg_05", "l4_fg_06",
		"l4_fg_07", "l4_fg_08", "l4_fg_09", "l4_fg_10", "l4_fg_11", "l4_fg_12",
		"l4_fg_13", "l4_fg_14", "l4_fg_15", "l4_fg_16", "l4_fg_17", "l4_fg_18",
		"l4_fg_19", "l4_fg_20", "l4_fg_21", "l4_fg_22", "l4_fg_23", "l4_fg_24",
		"l4_fg_25",
	},
	{ // L5 Ragtime (3 existing + 25 new)
		"pianist", "l5_tuba_man", "l5_newsboy",
		"l5_fg_01", "l5_fg_02", "l5_fg_03", "l5_fg_04", "l5_fg_05", "l5_fg_06",
		"l5_fg_07", "l5_fg_08", "l5_fg_09", "l5_fg_10", "l5_fg_11", "l5_fg_12",
		"l5_fg_13", "l5_fg_14", "l5_fg_15", "l5_fg_16", "l5_fg_17", "l5_fg_18",
		"l5_fg_19", "l5_fg_20", "l5_fg_21", "l5_fg_22", "l5_fg_23", "l5_fg_24",
		"l5_fg_25",
	},
	{ // L6 FiddleHyb (3 existing + 25 new)
		"ranger", "l6_fiddler", "l6_bear_cub",
		"l6_fg_01", "l6_fg_02", "l6_fg_03", "l6_fg_04", "l6_fg_05", "l6_fg_06",
		"l6_fg_07", "l6_fg_08", "l6_fg_09", "l6_fg_10", "l6_fg_11", "l6_fg_12",
		"l6_fg_13", "l6_fg_14", "l6_fg_15", "l6_fg_16", "l6_fg_17", "l6_fg_18",
		"l6_fg_19", "l6_fg_20", "l6_fg_21", "l6_fg_22", "l6_fg_23", "l6_fg_24",
		"l6_fg_25",
	},
	{ // L7 Polka (3 existing + 25 new)
		"dancer", "l7_alphorn", "l7_dirndl_girl",
		"l7_fg_01", "l7_fg_02", "l7_fg_03", "l7_fg_04", "l7_fg_05", "l7_fg_06",
		"l7_fg_07", "l7_fg_08", "l7_fg_09", "l7_fg_10", "l7_fg_11", "l7_fg_12",
		"l7_fg_13", "l7_fg_14", "l7_fg_15", "l7_fg_16", "l7_fg_17", "l7_fg_18",
		"l7_fg_19", "l7_fg_20", "l7_fg_21", "l7_fg_22", "l7_fg_23", "l7_fg_24",
		"l7_fg_25",
	},
}

var signStyles = [4]struct {
	frame color.RGBA
	inner color.RGBA
	fg    color.RGBA
}{
	{color.RGBA{176, 130, 82, 255}, creamColor, inkColor},                     // wood + cream
	{color.RGBA{148, 56, 48, 255}, color.RGBA{248, 236, 212, 255}, inkColor},  // barn-red + parchment
	{color.RGBA{64, 98, 72, 255}, color.RGBA{244, 240, 222, 255}, inkColor},   // pine-green + ivory
	{color.RGBA{168, 122, 46, 255}, color.RGBA{255, 238, 168, 255}, inkColor}, // antique gold
}

type parallaxWorld struct {
	props [7][]sceneProp
}

func newParallaxWorld() *parallaxWorld {
	pw := &parallaxWorld{}
	for lv := 0; lv < 7; lv++ {
		pal := levelPalettes[lv]
		stickers := levelForegroundStickers[lv]
		rng := rand.New(rand.NewSource(int64(2026 + lv*97)))

		// Build exact zero-repeat deck: 28 unique stickers + 12 unique signs = 40 items per level.
		deck := make([]sceneProp, 0, len(stickers)+len(pal.signs))
		for _, key := range stickers {
			deck = append(deck, sceneProp{
				kind:       propPerson,
				spriteName: key,
				scale:      0.88 + rng.Float64()*0.18,
			})
		}
		for _, msg := range pal.signs {
			deck = append(deck, sceneProp{
				kind:     propSign,
				scale:    0.88 + rng.Float64()*0.20,
				text:     msg,
				angle:    (rng.Float64() - 0.5) * 0.24, // ±7° hand-nailed tilt
				fontIdx:  rng.Intn(4),
				styleIdx: rng.Intn(len(signStyles)),
			})
		}

		// Shuffle order and spread across [100 .. 9480] with ~234 px spacing + gentle jitter.
		const startX = 100.0
		const slotSpacing = 234.0
		order := rng.Perm(len(deck))
		pw.props[lv] = make([]sceneProp, len(deck))
		for i, srcIdx := range order {
			p := deck[srcIdx]
			jitter := (rng.Float64() - 0.5) * 64.0 // ±32 px
			x := startX + float64(i)*slotSpacing + jitter
			if x < 90 {
				x = 90
			}
			if x > parallaxSpan-120 {
				x = parallaxSpan - 120
			}
			p.x = x
			pw.props[lv][i] = p
		}
	}
	return pw
}

var worldParallax = newParallaxWorld()

func wrapPos(x, span float64) float64 {
	return math.Mod(math.Mod(x, span)+span, span)
}

func drawTiledAlpha(screen, img *ebiten.Image, offset, y, ox, oy float64, alpha float32) {
	if img == nil {
		return
	}
	tileW := float64(img.Bounds().Dx())
	if tileW <= 0 {
		return
	}
	shift := math.Mod(math.Mod(offset, tileW)+tileW, tileW)
	for x := -shift; x < worldW+tileW; x += tileW {
		op := &ebiten.DrawImageOptions{}
		op.Filter = ebiten.FilterLinear
		if alpha < 1 {
			op.ColorScale.ScaleAlpha(alpha)
		}
		op.GeoM.Translate(x+ox, y+oy)
		screen.DrawImage(img, op)
	}
}

// drawTiledPair scrolls two consecutive horizontal halves (a, b) as one seamless W_a + W_b strip.
func drawTiledPair(screen *ebiten.Image, imgs [2]*ebiten.Image, offset, y, ox, oy float64) {
	if imgs[0] == nil || imgs[1] == nil {
		if imgs[0] != nil {
			drawTiled(screen, imgs[0], offset, y, ox, oy)
		}
		return
	}
	wa := float64(imgs[0].Bounds().Dx())
	wb := float64(imgs[1].Bounds().Dx())
	span := wa + wb
	if span <= 0 {
		return
	}
	shift := math.Mod(math.Mod(offset, span)+span, span)
	for base := -shift; base < worldW+span; base += span {
		if base+wa > -16 && base < worldW+16 {
			drawAt(screen, imgs[0], base+ox, y+oy)
		}
		bx := base + wa
		if bx+wb > -16 && bx < worldW+16 {
			drawAt(screen, imgs[1], bx+ox, y+oy)
		}
	}
}

func (g *game) signFace(fontIdx int) *text.GoTextFace {
	if g.fonts == nil {
		return nil
	}
	switch fontIdx % 4 {
	case 0:
		return g.fonts.signItalic
	case 1:
		return g.fonts.signCaps
	case 2:
		return g.fonts.signMono
	default:
		return g.fonts.label
	}
}

func drawWoodenSign(screen *ebiten.Image, face *text.GoTextFace, p sceneProp, cx, baseY float64) {
	sc := p.scale
	postH := float32(62 * sc)
	vector.DrawFilledRect(screen, float32(cx)-4, float32(baseY)-postH, 8, postH, color.RGBA{96, 66, 42, 255}, false)
	var w, h float64
	if face != nil {
		w, h = text.Measure(p.text, face, 0)
	} else {
		w, h = float64(len(p.text)*8), 14
	}
	bw := int(math.Max(72, w+26))
	bh := int(h + 16)
	st := signStyles[p.styleIdx%len(signStyles)]

	board := ebiten.NewImage(bw+8, bh+8)
	vector.DrawFilledRect(board, 1, 1, float32(bw+6), float32(bh+6), inkColor, false)
	vector.DrawFilledRect(board, 4, 4, float32(bw), float32(bh), st.frame, false)
	vector.DrawFilledRect(board, 7, 7, float32(bw-6), float32(bh-6), st.inner, false)
	for _, nx := range [2]float32{10, float32(bw - 2)} {
		for _, ny := range [2]float32{10, float32(bh - 2)} {
			vector.DrawFilledCircle(board, nx, ny, 2, inkColor, true)
		}
	}
	drawCenteredText(board, face, p.text, float64(bw+8)/2, float64(bh+8)/2, st.fg)

	op := &ebiten.DrawImageOptions{}
	op.Filter = ebiten.FilterLinear
	op.GeoM.Translate(-float64(bw+8)/2, -float64(bh+8)/2)
	op.GeoM.Rotate(p.angle)
	op.GeoM.Translate(cx, baseY-float64(postH))
	screen.DrawImage(board, op)
}

func (g *game) drawPropSprite(screen, img *ebiten.Image, sx, baseY, sc float64) bool {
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
	screen.DrawImage(img, op)
	return true
}

func (g *game) drawParallaxBackground(screen *ebiten.Image, ox, oy float64) {
	lv := 0
	var layers *levelLayerSet
	if g.assets != nil {
		lv = g.assets.levelIdx % len(levelPalettes)
		layers = g.assets.levelLayers(lv)
	}
	pal := levelPalettes[lv]
	props := worldParallax.props[lv]

	// Layer 1 (0.02x): Seamless hand-painted watercolor vista (or true original 2015 hills on Level 4).
	screen.Fill(color.RGBA{200, 212, 209, 255})
	if g.assets != nil && g.assets.clouds != nil {
		drawTiled(screen, g.assets.clouds, g.groundOffset*layer1VistaSpeed, 0, ox, oy)
	}

	if layers != nil {
		// Layer 2 (0.06x): Unique transparent cloud graphic per level drifting over the sky at full opacity.
		drawTiledAlpha(screen, layers.clouds, g.groundOffset*layer2CloudSpeed, 0, ox, oy, 1.0)
		// Layer 3 (0.12x): Far painted mountains/mesas/skyline (RGB-blurred, solid opacity).
		drawTiledAlpha(screen, layers.far, g.groundOffset*layer3FarSpeed, layer3FarY, ox, oy, 1.0)
		// Layer 4 (0.22x): Mid-far painted hills/cliffs/rooftops (RGB-blurred, solid opacity).
		drawTiledAlpha(screen, layers.midFar, g.groundOffset*layer4MidFarSpeed, layer4MidFarY, ox, oy, 1.0)
		// Layer 5 (0.38x): Midground full-sized painted buildings & terrain (solid opacity).
		drawTiledAlpha(screen, layers.mid, g.groundOffset*layer5MidSpeed, layer5MidY, ox, oy, 1.0)
		// Layer 6 (0.56x): Mid-near detailed trees, fences, porches & gardens (solid opacity).
		drawTiledAlpha(screen, layers.midNear, g.groundOffset*layer6MidNearSpeed, layer6MidNearY, ox, oy, 1.0)
		// Layer 7 (0.78x): Near roadside foliage, tall grasses & wildflowers (solid opacity).
		drawTiledPair(screen, layers.near, g.groundOffset*layer7NearSpeed, layer7NearY, ox, oy)
		// Layer 8 (1.00x): Seamless painted themed path strip aligned under groundY = 673.
		drawTiledPair(screen, layers.path, g.groundOffset*layer8PathSpeed, layer8PathY, ox, oy)
	} else {
		// Headless fallback if layers were not loaded.
		vector.DrawFilledRect(screen, float32(ox), float32(640+oy), worldW, 14, pal.turf, false)
		vector.DrawFilledRect(screen, float32(ox), float32(650+oy), worldW, 4, pal.turfEdge, false)
		vector.DrawFilledRect(screen, float32(ox), float32(654+oy), worldW, 38, pal.path, false)
		vector.DrawFilledRect(screen, float32(ox), float32(686+oy), worldW, 6, pal.pathShade, false)
		vector.DrawFilledRect(screen, float32(ox), float32(692+oy), worldW, 32, pal.turf, false)
	}

	// Layer 9 (0.96x): 28 unique foreground stickers + 12 unique tilted multi-font wooden signs (zero repeats).
	for _, p := range props {
		sx := wrapPos(p.x-g.groundOffset*layer9PropSpeed, parallaxSpan) - 180 + ox
		if sx < -220 || sx > worldW+220 {
			continue
		}
		if p.kind == propSign {
			drawWoodenSign(screen, g.signFace(p.fontIdx), p, sx, layer9BaseY+oy)
			continue
		}
		var img *ebiten.Image
		if layers != nil && layers.props != nil {
			img = layers.props[p.spriteName]
		}
		if img == nil && g.assets != nil && g.assets.props != nil {
			img = g.assets.props[p.spriteName]
		}
		g.drawPropSprite(screen, img, sx, layer9BaseY+oy, p.scale)
	}
	// Layer 10 (drawn next by game.Draw): donkey, goat, rooster, HUD & countdown.
}
