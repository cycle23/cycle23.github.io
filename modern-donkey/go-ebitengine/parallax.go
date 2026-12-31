package main

import (
	"image"
	"image/color"
	"math"
	"math/rand"
	"strings"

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

	// Natural 1.0x proportions on L4-L8; L3 extends downward (scaleY=1.38 -> y=355..603) so its
	// bottom edge stays buried deep behind continuous L7 even through open L4-L6 cluster gaps.
	layer3FarY      = 280.0
	layer3FarScaleY = 1.62
	layer4MidFarY   = 308.0
	layer5MidY      = 302.0
	layer6MidNearY  = 392.0
	layer7NearY     = 562.0
	layer8PathY     = 632.0
	layer9BaseY     = 652.0
)

type propKind int

const (
	propSign propKind = iota
	propPerson
	propObject
)

type sceneProp struct {
	kind       propKind
	spriteName string
	x          float64
	scale      float64
	text       string
	angle      float64 // radians tilt for wooden signs
	fontIdx    int     // 0=italic, 1=caps, 2=mono, 3=bold label
	styleIdx   int     // 0..3 style variant within level palette
	level      int     // 1..8 theme material palette for pseudo-realistic signs
	shapeIdx   int     // 0=plank, 1=arrow, 2=notched tavern plaque, 3=arched crest
	fromL8     bool    // earned in Level 8 (uses L8 Trophy Room backdrop)
}

type levelPalette struct {
	turf      color.RGBA
	turfEdge  color.RGBA
	path      color.RGBA
	pathShade color.RGBA
	signs     []string
}

// Ordered to match gameplay progression L1..L7 (Original 2015 is the final Level 7).
var levelPalettes = [7]levelPalette{
	// L1: Folk pasture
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
	// L4: Ragtime (1920s town dusk)
	{
		turf: color.RGBA{168, 138, 96, 255}, turfEdge: color.RGBA{126, 98, 66, 255},
		path: color.RGBA{204, 168, 124, 255}, pathShade: color.RGBA{168, 132, 92, 255},
		signs: []string{
			"CATCH ROOSTER", "NO GOATS!", "RAGTIME!", "STEP RIGHT UP",
			"JAZZ ALLEY", "SWING THAT HOOF", "EXTRA! EXTRA!", "SALOON AHEAD",
			"ROARING 20s", "DANDY DONKEY", "TICKLE THE IVORIES", "NO RAMMING!",
		},
	},
	// L5: FiddleHyb (Appalachian misty pine)
	{
		turf: color.RGBA{92, 132, 84, 255}, turfEdge: color.RGBA{62, 94, 58, 255},
		path: color.RGBA{186, 148, 104, 255}, pathShade: color.RGBA{152, 116, 78, 255},
		signs: []string{
			"ROOSTER JIG!", "MTN GOATS!", "FIDDLE ON!", "LOOKOUT!",
			"HOLLER TRAIL", "PINE RIDGE RUN", "SAW THAT FIDDLE", "CREEK CROSSING",
			"MISTY PASS", "BEAR COUNTRY", "BLUEGRASS DASH", "HOLD YOUR HATS",
		},
	},
	// L6: Polka (Alpine Bavarian festival)
	{
		turf: color.RGBA{96, 158, 78, 255}, turfEdge: color.RGBA{64, 116, 54, 255},
		path: color.RGBA{198, 174, 134, 255}, pathShade: color.RGBA{162, 138, 104, 255},
		signs: []string{
			"YODEL!", "ACHTUNG GOAT", "PROST!", "POLKA TIME",
			"ALPINE EXPRESS", "PRETZELS ->", "OOM-PAH-PAH!", "PEAK PERFORMANCE",
			"SNOW LINE AHEAD", "FESTIVAL LANE", "LEDERHOSEN RUN", "BAVARIAN BOUNCE",
		},
	},
	// L7: Original (FINAL — true 2015 background + original clouds + psychedelic foreground)
	{
		turf: color.RGBA{128, 86, 168, 255}, turfEdge: color.RGBA{86, 192, 168, 255},
		path: color.RGBA{222, 158, 198, 255}, pathShade: color.RGBA{176, 116, 168, 255},
		signs: []string{
			"FAR OUT!", "FREE ROOSTERS", "COSMIC GOAT?", "GROOVY!",
			"PEACE & CLUCKS", "TRIPPY TRAIL", "2015 CLASSIC!", "MIND BENDER",
			"RAINBOW ROAD", "GOOD VIBES ONLY", "DON'T HARSH MY HOP", "VINTAGE DONKEY",
		},
	},
}

// 196 unique foreground stickers (28 unique per level, zero repeats per level across 9600 px).
var levelForegroundStickers = [7][]string{
	{ // L1 Folk (fileID 1)
		"grandma", "scarecrow", "l1_milkmaid", "l1_dog",
		"l1_fg_01", "l1_fg_02", "l1_fg_03", "l1_fg_04", "l1_fg_05", "l1_fg_06",
		"l1_fg_07", "l1_fg_08", "l1_fg_09", "l1_fg_10", "l1_fg_11", "l1_fg_12",
		"l1_fg_13", "l1_fg_14", "l1_fg_15", "l1_fg_16", "l1_fg_17", "l1_fg_18",
		"l1_fg_19", "l1_fg_20", "l1_fg_21", "l1_fg_22", "l1_fg_23", "l1_fg_24",
	},
	{ // L2 Synth (fileID 2)
		"guitarist", "l2_banjo_man", "l2_fiddle_girl",
		"l2_fg_01", "l2_fg_02", "l2_fg_03", "l2_fg_04", "l2_fg_05", "l2_fg_06",
		"l2_fg_07", "l2_fg_08", "l2_fg_09", "l2_fg_10", "l2_fg_11", "l2_fg_12",
		"l2_fg_13", "l2_fg_14", "l2_fg_15", "l2_fg_16", "l2_fg_17", "l2_fg_18",
		"l2_fg_19", "l2_fg_20", "l2_fg_21", "l2_fg_22", "l2_fg_23", "l2_fg_24",
		"l2_fg_25",
	},
	{ // L3 GoldRush (fileID 3)
		"prospector", "sheriff", "l3_cowboy", "l3_burro",
		"l3_fg_01", "l3_fg_02", "l3_fg_03", "l3_fg_04", "l3_fg_05", "l3_fg_06",
		"l3_fg_07", "l3_fg_08", "l3_fg_09", "l3_fg_10", "l3_fg_11", "l3_fg_12",
		"l3_fg_13", "l3_fg_14", "l3_fg_15", "l3_fg_16", "l3_fg_17", "l3_fg_18",
		"l3_fg_19", "l3_fg_20", "l3_fg_21", "l3_fg_22", "l3_fg_23", "l3_fg_24",
	},
	{ // L4 Ragtime (fileID 5)
		"pianist", "l5_tuba_man", "l5_newsboy",
		"l5_fg_01", "l5_fg_02", "l5_fg_03", "l5_fg_04", "l5_fg_05", "l5_fg_06",
		"l5_fg_07", "l5_fg_08", "l5_fg_09", "l5_fg_10", "l5_fg_11", "l5_fg_12",
		"l5_fg_13", "l5_fg_14", "l5_fg_15", "l5_fg_16", "l5_fg_17", "l5_fg_18",
		"l5_fg_19", "l5_fg_20", "l5_fg_21", "l5_fg_22", "l5_fg_23", "l5_fg_24",
		"l5_fg_25",
	},
	{ // L5 FiddleHyb (fileID 6)
		"ranger", "l6_fiddler", "l6_bear_cub",
		"l6_fg_01", "l6_fg_02", "l6_fg_03", "l6_fg_04", "l6_fg_05", "l6_fg_06",
		"l6_fg_07", "l6_fg_08", "l6_fg_09", "l6_fg_10", "l6_fg_11", "l6_fg_12",
		"l6_fg_13", "l6_fg_14", "l6_fg_15", "l6_fg_16", "l6_fg_17", "l6_fg_18",
		"l6_fg_19", "l6_fg_20", "l6_fg_21", "l6_fg_22", "l6_fg_23", "l6_fg_24",
		"l6_fg_25",
	},
	{ // L6 Polka (fileID 7)
		"dancer", "l7_alphorn", "l7_dirndl_girl",
		"l7_fg_01", "l7_fg_02", "l7_fg_03", "l7_fg_04", "l7_fg_05", "l7_fg_06",
		"l7_fg_07", "l7_fg_08", "l7_fg_09", "l7_fg_10", "l7_fg_11", "l7_fg_12",
		"l7_fg_13", "l7_fg_14", "l7_fg_15", "l7_fg_16", "l7_fg_17", "l7_fg_18",
		"l7_fg_19", "l7_fg_20", "l7_fg_21", "l7_fg_22", "l7_fg_23", "l7_fg_24",
		"l7_fg_25",
	},
	{ // L7 Original / FINAL (fileID 4)
		"wizard", "l4_flower_girl", "l4_hippie_dog",
		"l4_fg_01", "l4_fg_02", "l4_fg_03", "l4_fg_04", "l4_fg_05", "l4_fg_06",
		"l4_fg_07", "l4_fg_08", "l4_fg_09", "l4_fg_10", "l4_fg_11", "l4_fg_12",
		"l4_fg_13", "l4_fg_14", "l4_fg_15", "l4_fg_16", "l4_fg_17", "l4_fg_18",
		"l4_fg_19", "l4_fg_20", "l4_fg_21", "l4_fg_22", "l4_fg_23", "l4_fg_24",
		"l4_fg_25",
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

// _fg_ sprites verified visually to depict people, characters, faces, or animals (classified under NATURE).
var natureFGSet = map[string]bool{
	// L1 Folk
	"l1_fg_01": true, "l1_fg_02": true, "l1_fg_03": true, "l1_fg_04": true,
	"l1_fg_05": true, "l1_fg_06": true, "l1_fg_07": true, "l1_fg_08": true,
	"l1_fg_09": true, "l1_fg_10": true, "l1_fg_11": true, "l1_fg_12": true,
	"l1_fg_13": true, "l1_fg_14": true,
	// L2 Synth
	"l2_fg_01": true, "l2_fg_02": true, "l2_fg_03": true, "l2_fg_04": true,
	"l2_fg_05": true, "l2_fg_06": true, "l2_fg_07": true, "l2_fg_08": true,
	"l2_fg_20": true, "l2_fg_21": true,
	// L3 GoldRush
	"l3_fg_01": true, "l3_fg_02": true, "l3_fg_03": true, "l3_fg_04": true,
	"l3_fg_05": true, "l3_fg_06": true, "l3_fg_07": true, "l3_fg_08": true,
	"l3_fg_09": true,
	// L4 Original / Psychedelic
	"l4_fg_01": true, "l4_fg_02": true, "l4_fg_03": true, "l4_fg_04": true,
	"l4_fg_05": true, "l4_fg_06": true, "l4_fg_07": true, "l4_fg_08": true,
	"l4_fg_25": true,
	// L5 Ragtime
	"l5_fg_01": true, "l5_fg_02": true, "l5_fg_03": true, "l5_fg_04": true,
	"l5_fg_05": true, "l5_fg_06": true, "l5_fg_07": true, "l5_fg_08": true,
	"l5_fg_09": true,
	// L6 FiddleHyb / Forest
	"l6_fg_01": true, "l6_fg_02": true, "l6_fg_03": true, "l6_fg_04": true,
	"l6_fg_05": true, "l6_fg_06": true, "l6_fg_07": true, "l6_fg_08": true,
	"l6_fg_09": true, "l6_fg_10": true, "l6_fg_11": true, "l6_fg_12": true,
	"l6_fg_25": true,
	// L7 Polka / Alpine
	"l7_fg_01": true, "l7_fg_02": true, "l7_fg_03": true, "l7_fg_04": true,
	"l7_fg_05": true, "l7_fg_06": true, "l7_fg_07": true, "l7_fg_08": true,
	"l7_fg_09": true, "l7_fg_10": true, "l7_fg_11": true, "l7_fg_12": true,
}

func levelCategoryCounts(lv int) (signs, nature, objects int) {
	if lv < 0 || lv >= len(worldParallax.props) {
		return 0, 0, 0
	}
	for _, p := range worldParallax.props[lv] {
		switch p.kind {
		case propSign:
			signs++
		case propPerson:
			nature++
		default:
			objects++
		}
	}
	return signs, nature, objects
}

// seenCategoryCounts returns how many stickers flipped up on screen this round, per category
// (each flip counts, so stickers that come around again after the scene wraps count again).
func (g *game) seenCategoryCounts() (signs, nature, objects int) {
	return g.roundSeenSigns, g.roundSeenNature, g.roundSeenObjects
}

func newParallaxWorld() *parallaxWorld {
	pw := &parallaxWorld{}
	for lv := 0; lv < 7; lv++ {
		pal := levelPalettes[lv]
		stickers := levelForegroundStickers[lv]
		rng := rand.New(rand.NewSource(int64(2026 + lv*97)))

		deck := make([]sceneProp, 0, len(stickers)+len(pal.signs))
		for _, key := range stickers {
			kind := propObject
			if !strings.Contains(key, "_fg_") || natureFGSet[key] {
				kind = propPerson // NATURE (people, faces, characters, animals)
			}
			deck = append(deck, sceneProp{
				kind:       kind,
				spriteName: key,
				scale:      0.88 + rng.Float64()*0.18,
			})
		}
		for _, msg := range pal.signs {
			shp := rng.Intn(4)
			if strings.Contains(msg, "->") {
				shp = 1 // directional arrow sign
			}
			deck = append(deck, sceneProp{
				kind:     propSign,
				scale:    0.88 + rng.Float64()*0.20,
				text:     msg,
				angle:    (rng.Float64() - 0.5) * 0.24, // ±7° hand-nailed tilt
				fontIdx:  rng.Intn(4),
				styleIdx: rng.Intn(len(signStyles)),
				level:    lv + 1,
				shapeIdx: shp,
			})
		}

		const startX = 100.0
		const slotSpacing = 234.0
		order := rng.Perm(len(deck))
		pw.props[lv] = make([]sceneProp, len(deck))
		for i, srcIdx := range order {
			p := deck[srcIdx]
			jitter := (rng.Float64() - 0.5) * 64.0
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
	return posMod(x, span)
}

// drawTiledStage draws a parallax layer preceded by a soft silhouette drop shadow onto the layer behind it.
func drawTiledStage(screen, img *ebiten.Image, offset, y, scaleY, ox, oy, shadowDX, shadowDY float64, shadowAlpha float32) {
	if img == nil {
		return
	}
	tileW := float64(img.Bounds().Dx())
	if tileW <= 0 {
		return
	}
	shift := posMod(offset, tileW)
	if shadowAlpha > 0 {
		for x := -shift; x < worldW+tileW; x += tileW {
			sop := &ebiten.DrawImageOptions{}
			sop.Filter = ebiten.FilterLinear
			sop.ColorScale.Scale(0, 0, 0, shadowAlpha)
			if scaleY != 1.0 {
				sop.GeoM.Scale(1.0, scaleY)
			}
			sop.GeoM.Translate(x+ox+shadowDX, y+oy+shadowDY)
			screen.DrawImage(img, sop)
		}
	}
	for x := -shift; x < worldW+tileW; x += tileW {
		op := &ebiten.DrawImageOptions{}
		op.Filter = ebiten.FilterLinear
		if scaleY != 1.0 {
			op.GeoM.Scale(1.0, scaleY)
		}
		op.GeoM.Translate(x+ox, y+oy)
		screen.DrawImage(img, op)
	}
}

// drawTiledStageClustered splits a parallax strip into nClusters natural-proportion stage flats
// (scaled by scaleX, scaleY to undo horizontal stretch) separated by open gapPx spaces so rear layers peek through.
func drawTiledStageClustered(screen, img *ebiten.Image, offset, y, scaleX, scaleY float64, nClusters int, gapPx, ox, oy, shadowDX, shadowDY float64, shadowAlpha float32) {
	if img == nil || nClusters <= 0 {
		return
	}
	b := img.Bounds()
	w, h := b.Dx(), b.Dy()
	if w <= 0 || h <= 0 {
		return
	}
	srcClusterW := w / nClusters
	if srcClusterW <= 0 {
		return
	}
	drawClusterW := float64(srcClusterW) * scaleX
	slotW := drawClusterW + gapPx
	span := slotW * float64(nClusters)
	if span <= 0 {
		return
	}
	shift := posMod(offset, span)

	for base := -shift; base < worldW+span; base += span {
		for i := 0; i < nClusters; i++ {
			dx := base + float64(i)*slotW
			if dx+drawClusterW < -24 || dx > worldW+24 {
				continue
			}
			x0 := b.Min.X + i*srcClusterW
			x1 := x0 + srcClusterW
			if i == nClusters-1 {
				x1 = b.Max.X
			}
			sub := img.SubImage(image.Rect(x0, b.Min.Y, x1, b.Max.Y)).(*ebiten.Image)
			if shadowAlpha > 0 {
				sop := &ebiten.DrawImageOptions{}
				sop.Filter = ebiten.FilterLinear
				sop.ColorScale.Scale(0, 0, 0, shadowAlpha)
				sop.GeoM.Scale(scaleX, scaleY)
				sop.GeoM.Translate(dx+ox+shadowDX, y+oy+shadowDY)
				screen.DrawImage(sub, sop)
			}
			op := &ebiten.DrawImageOptions{}
			op.Filter = ebiten.FilterLinear
			op.GeoM.Scale(scaleX, scaleY)
			op.GeoM.Translate(dx+ox, y+oy)
			screen.DrawImage(sub, op)
		}
	}
}

func drawTiledAlpha(screen, img *ebiten.Image, offset, y, ox, oy float64, alpha float32) {
	if img == nil {
		return
	}
	tileW := float64(img.Bounds().Dx())
	if tileW <= 0 {
		return
	}
	shift := posMod(offset, tileW)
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

// drawSubXRange draws only horizontal screen spans of img that do not overlap any gap in gaps.
func drawImageWithGapCutouts(screen, img *ebiten.Image, dstX, dstY float64, gaps [][2]float64, shadowAlpha float32) {
	b := img.Bounds()
	w := float64(b.Dx())
	h := b.Dy()
	// Start with single solid segment [dstX, dstX+w] and subtract each gap [g0, g1].
	segs := [][2]float64{{dstX, dstX + w}}
	for _, g := range gaps {
		g0, g1 := g[0], g[1]
		if g1 <= g0 {
			continue
		}
		var next [][2]float64
		for _, sg := range segs {
			if g1 <= sg[0] || g0 >= sg[1] {
				next = append(next, sg)
				continue
			}
			if g0 > sg[0] {
				next = append(next, [2]float64{sg[0], g0})
			}
			if g1 < sg[1] {
				next = append(next, [2]float64{g1, sg[1]})
			}
		}
		segs = next
		if len(segs) == 0 {
			return
		}
	}
	for _, sg := range segs {
		sx0 := int(math.Round(sg[0] - dstX))
		sx1 := int(math.Round(sg[1] - dstX))
		if sx0 < 0 {
			sx0 = 0
		}
		if sx1 > int(w) {
			sx1 = int(w)
		}
		if sx1 <= sx0 {
			continue
		}
		sub := img.SubImage(image.Rect(b.Min.X+sx0, b.Min.Y, b.Min.X+sx1, b.Min.Y+h)).(*ebiten.Image)
		op := &ebiten.DrawImageOptions{}
		op.Filter = ebiten.FilterLinear
		if shadowAlpha > 0 {
			op.ColorScale.Scale(0, 0, 0, shadowAlpha)
		}
		op.GeoM.Translate(dstX+float64(sx0), dstY)
		screen.DrawImage(sub, op)
	}
}

// drawTiledPairStage scrolls two consecutive horizontal halves (a, b) with an optional silhouette drop shadow
// and optional horizontal gap cutouts (used on Level 6 so alpine cliff chasms cut cleanly through the path).
func drawTiledPairStage(screen *ebiten.Image, imgs [2]*ebiten.Image, offset, y, ox, oy, shadowDX, shadowDY float64, shadowAlpha float32) {
	drawTiledPairStageCutouts(screen, imgs, offset, y, ox, oy, shadowDX, shadowDY, shadowAlpha, nil)
}

func drawTiledPairStageCutouts(screen *ebiten.Image, imgs [2]*ebiten.Image, offset, y, ox, oy, shadowDX, shadowDY float64, shadowAlpha float32, gaps [][2]float64) {
	if imgs[0] == nil || imgs[1] == nil {
		if imgs[0] != nil {
			drawTiledStage(screen, imgs[0], offset, y, 1.0, ox, oy, shadowDX, shadowDY, shadowAlpha)
		}
		return
	}
	wa := float64(imgs[0].Bounds().Dx())
	wb := float64(imgs[1].Bounds().Dx())
	span := wa + wb
	if span <= 0 {
		return
	}
	shift := posMod(offset, span)
	if shadowAlpha > 0 {
		for base := -shift; base < worldW+span; base += span {
			if base+wa > -24 && base < worldW+24 {
				if len(gaps) == 0 {
					sop := &ebiten.DrawImageOptions{}
					sop.Filter = ebiten.FilterLinear
					sop.ColorScale.Scale(0, 0, 0, shadowAlpha)
					sop.GeoM.Translate(base+ox+shadowDX, y+oy+shadowDY)
					screen.DrawImage(imgs[0], sop)
				} else {
					drawImageWithGapCutouts(screen, imgs[0], base+ox+shadowDX, y+oy+shadowDY, gaps, shadowAlpha)
				}
			}
			bx := base + wa
			if bx+wb > -24 && bx < worldW+24 {
				if len(gaps) == 0 {
					sop := &ebiten.DrawImageOptions{}
					sop.Filter = ebiten.FilterLinear
					sop.ColorScale.Scale(0, 0, 0, shadowAlpha)
					sop.GeoM.Translate(bx+ox+shadowDX, y+oy+shadowDY)
					screen.DrawImage(imgs[1], sop)
				} else {
					drawImageWithGapCutouts(screen, imgs[1], bx+ox+shadowDX, y+oy+shadowDY, gaps, shadowAlpha)
				}
			}
		}
	}
	for base := -shift; base < worldW+span; base += span {
		if base+wa > -16 && base < worldW+16 {
			if len(gaps) == 0 {
				drawAt(screen, imgs[0], base+ox, y+oy)
			} else {
				drawImageWithGapCutouts(screen, imgs[0], base+ox, y+oy, gaps, 0)
			}
		}
		bx := base + wa
		if bx+wb > -16 && bx < worldW+16 {
			if len(gaps) == 0 {
				drawAt(screen, imgs[1], bx+ox, y+oy)
			} else {
				drawImageWithGapCutouts(screen, imgs[1], bx+ox, y+oy, gaps, 0)
			}
		}
	}
}

func (g *game) activeL6GapSpans(ox float64) [][2]float64 {
	if g.curLv() != 6 || len(g.theme.cliffs) == 0 {
		return nil
	}
	gaps := make([][2]float64, 0, len(g.theme.cliffs))
	for _, cl := range g.theme.cliffs {
		gStart := cl.x + cl.rampW + ox
		gEnd := gStart + cl.gapW
		if gEnd > -16 && gStart < worldW+16 {
			gaps = append(gaps, [2]float64{gStart, gEnd})
		}
	}
	return gaps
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
	// Subtle stage-flat silhouette drop shadow behind each Layer 9 sticker.
	sop := &ebiten.DrawImageOptions{}
	sop.Filter = ebiten.FilterLinear
	sop.ColorScale.Scale(0, 0, 0, 0.34)
	sop.GeoM.Translate(-w/2, -h)
	sop.GeoM.Scale(sc, sc)
	sop.GeoM.Translate(sx-6, baseY+5)
	screen.DrawImage(img, sop)

	op := &ebiten.DrawImageOptions{}
	op.Filter = ebiten.FilterLinear
	op.GeoM.Translate(-w/2, -h)
	op.GeoM.Scale(sc, sc)
	op.GeoM.Translate(sx, baseY)
	screen.DrawImage(img, op)
	return true
}

// drawLevelAtmosphere renders lightweight deterministic per-level atmospheric particles.
func (g *game) drawLevelAtmosphere(screen *ebiten.Image, lv int, ox, oy float64) {
	t := float64(g.frames) * stepSec
	switch lv {
	case 0: // L1 Folk: sunlit cream dandelion fluff
		for i := 0; i < 18; i++ {
			px := wrapPos(float64(i*97)-t*(38+float64(i%5)*9)-g.groundOffset*0.25, worldW+40) - 20 + ox
			py := 110 + math.Mod(float64(i*61)+math.Sin(t*1.4+float64(i))*22, 480) + oy
			vector.DrawFilledCircle(screen, float32(px), float32(py), 2.2, color.RGBA{252, 248, 224, 150}, true)
		}
	case 1: // L2 Synth: pulsing golden-amber fireflies
		for i := 0; i < 22; i++ {
			px := wrapPos(float64(i*83)+math.Sin(t*0.9+float64(i)*1.3)*28-g.groundOffset*0.18, worldW) + ox
			py := 260 + math.Mod(float64(i*53), 370) + math.Cos(t*1.2+float64(i))*16 + oy
			pulse := 0.45 + 0.55*math.Sin(t*4.0+float64(i)*1.7)
			a := uint8(170 * pulse)
			vector.DrawFilledCircle(screen, float32(px), float32(py), 4.5, color.RGBA{255, 220, 90, a / 3}, true)
			vector.DrawFilledCircle(screen, float32(px), float32(py), 2.0, color.RGBA{255, 244, 148, a}, true)
		}
	case 2: // L3 GoldRush: blowing desert dust motes
		for i := 0; i < 24; i++ {
			px := wrapPos(float64(i*71)-t*(110+float64(i%4)*25)-g.groundOffset*0.35, worldW+40) - 20 + ox
			py := 310 + math.Mod(float64(i*43), 320) + math.Sin(t*2.1+float64(i))*10 + oy
			vector.DrawFilledCircle(screen, float32(px), float32(py), 2.0+float32(i%2), color.RGBA{232, 192, 134, 105}, true)
		}
	case 3: // L4 Ragtime: warm dusk amber sparks
		for i := 0; i < 16; i++ {
			px := wrapPos(float64(i*109)-t*26-g.groundOffset*0.20, worldW) + ox
			py := 180 + posMod(float64(i*67)-t*18, 430) + oy
			pulse := 0.5 + 0.5*math.Sin(t*3.2+float64(i))
			vector.DrawFilledCircle(screen, float32(px), float32(py), 2.5, color.RGBA{255, 206, 118, uint8(130 * pulse)}, true)
		}
	case 4: // L5 FiddleHyb: drifting russet autumn leaves & mist specks
		for i := 0; i < 20; i++ {
			px := wrapPos(float64(i*89)-t*(44+float64(i%4)*10)-g.groundOffset*0.28, worldW+40) - 20 + ox
			py := wrapPos(float64(i*59)+t*(24+float64(i%3)*8), 640) + oy
			clr := color.RGBA{196, 88, 48, 175}
			if i%3 == 0 {
				clr = color.RGBA{228, 162, 58, 170}
			}
			vector.DrawFilledCircle(screen, float32(px), float32(py), 3.2, clr, true)
		}
	case 5: // L6 Polka: gentle white Alpine snow flurries
		for i := 0; i < 32; i++ {
			px := wrapPos(float64(i*53)-t*(22+float64(i%5)*7)+math.Sin(t*1.6+float64(i))*14-g.groundOffset*0.22, worldW+20) - 10 + ox
			py := wrapPos(float64(i*47)+t*(38+float64(i%4)*12), 680) + oy
			vector.DrawFilledCircle(screen, float32(px), float32(py), 1.8+float32(i%3)*0.7, color.RGBA{248, 252, 255, 195}, true)
		}
	case 6: // L7 Original: retro cyan/magenta/gold sparkles
		colors := [3]color.RGBA{
			{0, 232, 232, 165},
			{255, 118, 196, 160},
			{255, 232, 72, 170},
		}
		for i := 0; i < 24; i++ {
			px := wrapPos(float64(i*79)-t*32-g.groundOffset*0.24, worldW) + ox
			py := 90 + math.Mod(float64(i*57)+math.Sin(t*2.4+float64(i))*20, 520) + oy
			pulse := 0.45 + 0.55*math.Sin(t*5.0+float64(i)*1.3)
			c := colors[i%3]
			c.A = uint8(float64(c.A) * pulse)
			vector.DrawFilledCircle(screen, float32(px), float32(py), 2.8, c, true)
		}
	}
}

const scenicSpan = 3600.0

type scenicPiece struct {
	idx   int     // 0..7 -> l{n}_p01..p08
	depth int     // 3=far, 4=mid-far, 5=mid landmarks, 6=trees/clusters, 7=near roadside
	x     float64 // world coordinate along scenicSpan
	scale float64 // uniform natural scale (zero aspect distortion)
	baseY float64 // bottom ground anchor Y on 720p screen
	flipX bool
}

// Hand-choreographed isolated scenic piece placement per logical level (0..6).
// Preserves full natural proportions, generous sky gaps, and crisp depth separation.
var levelScenicPieces = [7][]scenicPiece{
	// L1 Folk (p0:barn p1:windmill p2:silo p3:oak p4:apples p5:hill p6:fence+hay p7:wildflower)
	{
		{5, 3, 280, 1.35, 646, false}, {5, 3, 1480, 1.55, 650, true}, {5, 3, 2680, 1.40, 646, false},
		{4, 4, 620, 0.90, 648, false}, {3, 4, 1940, 0.96, 650, true}, {5, 4, 3140, 1.18, 650, true},
		{0, 5, 420, 1.08, 648, false}, {2, 5, 760, 1.02, 648, false}, {1, 5, 1620, 1.12, 648, false},
		{0, 5, 2540, 0.96, 648, true}, {1, 5, 3300, 1.00, 648, true},
		{3, 6, 1080, 1.02, 650, false}, {4, 6, 2180, 0.96, 650, true}, {3, 6, 2940, 0.88, 650, true},
		{6, 7, 190, 0.88, 654, false}, {7, 7, 940, 0.78, 654, false}, {6, 7, 1440, 0.84, 654, true},
		{7, 7, 2060, 0.74, 654, true}, {6, 7, 2820, 0.86, 654, false}, {7, 7, 3420, 0.82, 654, true},
	},
	// L2 Synth Twilight (p0:willow p1:cypress p2:duskbarn p3:gazebo p4:ridge p5:fireflybush p6:fence p7:lavender)
	{
		{4, 3, 360, 1.42, 646, false}, {4, 3, 1620, 1.50, 650, true}, {4, 3, 2880, 1.38, 646, false},
		{1, 4, 820, 0.96, 648, false}, {1, 4, 2180, 1.04, 650, true}, {4, 4, 3260, 1.15, 650, true},
		{2, 5, 480, 1.06, 648, false}, {3, 5, 1440, 1.06, 648, false}, {2, 5, 2560, 0.98, 648, true},
		{3, 5, 3280, 0.94, 648, true},
		{0, 6, 1020, 1.02, 650, false}, {1, 6, 1920, 0.95, 650, true}, {0, 6, 2940, 0.92, 650, true},
		{6, 7, 160, 0.86, 654, false}, {5, 7, 760, 0.84, 654, false}, {7, 7, 1280, 0.80, 654, false},
		{6, 7, 1820, 0.84, 654, true}, {5, 7, 2380, 0.88, 654, true}, {7, 7, 3080, 0.80, 654, true},
	},
	// L3 GoldRush Canyon (p0:mesa p1:spire p2:headframe p3:saloon p4:saguaro p5:watertower p6:boulders+wheel p7:sage)
	{
		{0, 3, 300, 1.38, 644, false}, {1, 3, 1280, 1.36, 644, false}, {0, 3, 2420, 1.48, 646, true}, {1, 3, 3240, 1.28, 644, true},
		{1, 4, 780, 0.98, 648, true}, {0, 4, 1940, 0.98, 648, true},
		{3, 5, 480, 1.08, 648, false}, {2, 5, 1140, 1.12, 648, false}, {5, 5, 2060, 1.04, 648, false},
		{3, 5, 2940, 1.02, 648, true}, {2, 5, 3420, 0.96, 648, true},
		{4, 6, 860, 0.98, 652, false}, {4, 6, 1640, 0.92, 652, true}, {4, 6, 2660, 1.02, 652, false},
		{6, 7, 240, 0.86, 656, false}, {7, 7, 680, 0.78, 656, false}, {6, 7, 1480, 0.82, 656, true},
		{7, 7, 2280, 0.76, 656, true}, {6, 7, 3080, 0.88, 656, false}, {7, 7, 3480, 0.74, 656, true},
	},
	// L4 Ragtime 1920s Town (p0:theater p1:brownstone p2:lamp+bench p3:bakery p4:elm p5:viaduct p6:hedge+palm p7:watertower)
	{
		{5, 3, 460, 1.32, 646, false}, {7, 3, 1480, 1.15, 636, false}, {5, 3, 2560, 1.36, 646, true},
		{1, 4, 960, 0.94, 648, false}, {7, 4, 2180, 1.00, 642, true}, {1, 4, 3260, 0.92, 648, true},
		{0, 5, 420, 1.12, 648, false}, {3, 5, 1180, 1.04, 648, false}, {1, 5, 1880, 1.08, 648, false},
		{0, 5, 2760, 1.04, 648, true}, {3, 5, 3420, 1.02, 648, true},
		{4, 6, 780, 0.98, 652, false}, {4, 6, 2340, 0.94, 652, true},
		{2, 7, 220, 0.90, 654, false}, {6, 7, 640, 0.86, 654, false}, {2, 7, 1520, 0.88, 654, true},
		{6, 7, 2140, 0.88, 654, true}, {2, 7, 2980, 0.86, 654, false}, {6, 7, 3480, 0.82, 654, true},
	},
	// L5 FiddleHyb Forest (p0:cabin p1:coveredbridge p2:fir p3:autumn+pine p4:rockmound p5:watermill p6:fence+fern p7:log+toadstool)
	{
		{4, 3, 340, 1.38, 646, false}, {2, 3, 1280, 1.24, 644, false}, {4, 3, 2440, 1.46, 646, true}, {2, 3, 3280, 1.18, 644, true},
		{3, 4, 820, 1.04, 648, false}, {3, 4, 1980, 1.08, 648, true},
		{0, 5, 480, 1.06, 648, false}, {1, 5, 1480, 1.04, 648, false}, {5, 5, 2280, 1.08, 648, false},
		{0, 5, 3080, 1.00, 648, true},
		{2, 6, 980, 1.06, 650, false}, {3, 6, 1780, 0.96, 650, false}, {2, 6, 2720, 1.04, 650, true},
		{6, 7, 220, 0.86, 654, false}, {7, 7, 740, 0.82, 654, false}, {6, 7, 1340, 0.86, 654, true},
		{7, 7, 1980, 0.84, 654, true}, {6, 7, 2660, 0.86, 654, false}, {7, 7, 3360, 0.80, 654, true},
	},
	// L6 Polka Alpine (p0:chalet p1:church p2:sprucecluster p3:maypole p4:mountainridge p5:fence+barrels p6:archbridge p7:edelweiss)
	{
		{4, 3, 360, 1.46, 644, false}, {4, 3, 1580, 1.56, 646, true}, {4, 3, 2780, 1.42, 644, false},
		{2, 4, 920, 1.04, 648, false}, {2, 4, 2180, 1.08, 648, true},
		{0, 5, 420, 1.08, 648, false}, {1, 5, 1140, 1.12, 648, false}, {3, 5, 1860, 1.08, 648, false},
		{6, 5, 2580, 1.02, 648, false}, {0, 5, 3180, 1.02, 648, true},
		{2, 6, 740, 0.98, 650, true}, {2, 6, 2860, 0.92, 650, false},
		{5, 7, 180, 0.86, 654, false}, {7, 7, 680, 0.80, 654, false}, {5, 7, 1460, 0.86, 654, true},
		{7, 7, 2160, 0.82, 654, true}, {5, 7, 2880, 0.86, 654, false}, {7, 7, 3440, 0.82, 654, true},
	},
	// L7 Psychedelic Modern (p0:toadstools p1:pastelwillow p2:cottagebarn p3:lavenderhill p4:iridfern p5:rainbowfence p6:crystals p7:spiralsunflower)
	{
		{3, 3, 340, 1.42, 646, false}, {3, 3, 1580, 1.50, 648, true}, {3, 3, 2840, 1.38, 646, false},
		{1, 4, 860, 1.00, 648, false}, {6, 4, 2180, 0.98, 648, false},
		{2, 5, 480, 1.08, 648, false}, {0, 5, 1280, 1.04, 648, false}, {6, 5, 2020, 1.00, 650, true},
		{2, 5, 2940, 1.02, 648, true},
		{1, 6, 1660, 1.02, 650, true}, {0, 6, 2480, 0.92, 650, true},
		{5, 7, 180, 0.86, 654, false}, {4, 7, 740, 0.84, 654, false}, {7, 7, 1180, 0.84, 654, false},
		{5, 7, 1880, 0.86, 654, true}, {4, 7, 2420, 0.82, 654, true}, {7, 7, 3260, 0.82, 654, true},
	},
}

func scenicDepthParams(depth int) (speed, shadowDX, shadowDY float64, shadowAlpha float32, hazeAlpha float32) {
	switch depth {
	case 3:
		return layer3FarSpeed, -4, -5, 0.16, 0.24
	case 4:
		return layer4MidFarSpeed, -5, -6, 0.22, 0.12
	case 5:
		return layer5MidSpeed, -6, -7, 0.30, 0.0
	case 6:
		return layer6MidNearSpeed, -7, -8, 0.34, 0.0
	default:
		return layer7NearSpeed, -7, -6, 0.36, 0.0
	}
}

func (g *game) drawScenicPiecesAtDepth(screen *ebiten.Image, layers *levelLayerSet, lv, depth int, ox, oy float64) {
	if layers == nil || lv < 0 || lv >= len(levelScenicPieces) {
		return
	}
	speed, sdx, sdy, sAlpha, haze := scenicDepthParams(depth)
	offset := g.groundOffset * speed
	for _, sp := range levelScenicPieces[lv] {
		if sp.depth != depth {
			continue
		}
		img := layers.pieces[sp.idx]
		if img == nil {
			continue
		}
		b := img.Bounds()
		w, h := float64(b.Dx()), float64(b.Dy())
		sx := wrapPos(sp.x-offset, scenicSpan) - 240 + ox
		if sx < -w*sp.scale-80 || sx > worldW+w*sp.scale+80 {
			continue
		}
		dir := 1.0
		if sp.flipX {
			dir = -1.0
		}
		if sAlpha > 0 {
			sop := &ebiten.DrawImageOptions{}
			sop.Filter = ebiten.FilterLinear
			sop.ColorScale.Scale(0, 0, 0, sAlpha)
			sop.GeoM.Translate(-w/2, -h)
			sop.GeoM.Scale(sp.scale*dir, sp.scale)
			sop.GeoM.Translate(sx+sdx, sp.baseY+oy+sdy)
			screen.DrawImage(img, sop)
		}
		op := &ebiten.DrawImageOptions{}
		op.Filter = ebiten.FilterLinear
		if haze > 0 {
			// Gentle atmospheric depth softening on distant hills/cliffs
			m := float32(1.0 - haze*0.42)
			op.ColorScale.Scale(m, m, m+haze*0.08, 1.0-haze*0.35)
		}
		op.GeoM.Translate(-w/2, -h)
		op.GeoM.Scale(sp.scale*dir, sp.scale)
		op.GeoM.Translate(sx, sp.baseY+oy)
		screen.DrawImage(img, op)
	}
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

	// Layer 1 (0.02x): Seamless hand-painted watercolor vista (or true original 2015 hills on final Level 7).
	screen.Fill(color.RGBA{200, 212, 209, 255})
	if g.assets != nil && g.assets.clouds != nil {
		drawTiled(screen, g.assets.clouds, g.groundOffset*layer1VistaSpeed, 0, ox, oy)
	}

	if layers != nil {
		// Layer 2 (0.06x): Unique transparent cloud graphic per level (preserved untouched).
		drawTiledStage(screen, layers.clouds, g.groundOffset*layer2CloudSpeed, 0, 1.0, ox, oy, -5, 8, 0.18)
		// Layers 3-7: Isolated intact storybook scenic pieces at natural 1.0x proportions (zero vertical chopping/blobs!).
		g.drawScenicPiecesAtDepth(screen, layers, lv, 3, ox, oy)
		g.drawGoldenStickersAtDepth(screen, layers, 3, ox, oy)
		g.drawLifeTokenAtDepth(screen, 3, ox, oy)
		g.drawScenicPiecesAtDepth(screen, layers, lv, 4, ox, oy)
		g.drawGoldenStickersAtDepth(screen, layers, 4, ox, oy)
		g.drawLifeTokenAtDepth(screen, 4, ox, oy)
		g.drawScenicPiecesAtDepth(screen, layers, lv, 5, ox, oy)
		g.drawGoldenStickersAtDepth(screen, layers, 5, ox, oy)
		g.drawLifeTokenAtDepth(screen, 5, ox, oy)
		g.drawScenicPiecesAtDepth(screen, layers, lv, 6, ox, oy)
		g.drawGoldenStickersAtDepth(screen, layers, 6, ox, oy)
		g.drawLifeTokenAtDepth(screen, 6, ox, oy)
		g.drawScenicPiecesAtDepth(screen, layers, lv, 7, ox, oy)
		// Layer 8 (1.00x): Seamless hand-painted rich themed path strip aligned under groundY = 673.
		// On Level 6, cut the path strip cleanly at every active alpine cliff gap so holes are flush.
		l6Gaps := g.activeL6GapSpans(ox)
		drawTiledPairStageCutouts(screen, layers.path, g.groundOffset*layer8PathSpeed, layer8PathY-6, ox, oy, 0, -4, 0.28, l6Gaps)
	} else {
		// Headless fallback if layers were not loaded.
		vector.DrawFilledRect(screen, float32(ox), float32(640+oy), worldW, 14, pal.turf, false)
		vector.DrawFilledRect(screen, float32(ox), float32(650+oy), worldW, 4, pal.turfEdge, false)
		vector.DrawFilledRect(screen, float32(ox), float32(654+oy), worldW, 38, pal.path, false)
		vector.DrawFilledRect(screen, float32(ox), float32(686+oy), worldW, 6, pal.pathShade, false)
		vector.DrawFilledRect(screen, float32(ox), float32(692+oy), worldW, 32, pal.turf, false)
	}

	// Layer 9 (0.96x): 28 unique foreground stickers + 12 unique tilted multi-font wooden signs (zero repeats).
	// Each sticker flips up between 1/3 and 2/3 across the screen with a shootable A-Z letter (or 2-letter golden combo).
	l6GapSpans := g.activeL6GapSpans(ox)
	for i, p := range props {
		sx := wrapPos(p.x-g.groundOffset*layer9PropSpeed, parallaxSpan) - 180 + ox
		if sx < -240 || sx > worldW+240 {
			continue
		}
		var st *stickerState
		if i < len(g.stickers) {
			st = &g.stickers[i]
			if st.hidden || st.isGolden {
				// Golden 2-letter stickers live in background depths 3-6, never front Layer 9.
				continue
			}
		}
		// Never draw grounded props floating over an open Level 6 cliff hole.
		if len(l6GapSpans) > 0 && (st == nil || !st.knocked) {
			overGap := false
			for _, gp := range l6GapSpans {
				if sx >= gp[0]-16 && sx <= gp[1]+16 {
					overGap = true
					break
				}
			}
			if overGap {
				continue
			}
		}
		drawX := sx
		drawY := layer9BaseY + oy
		scaleY := 1.0
		rot := 0.0
		if st != nil {
			if st.knocked {
				drawX += st.knockX
				drawY += st.knockY
				rot = st.knockRot
				if drawY > worldH+260 {
					continue
				}
			} else if st.flipped {
				// Elastic flip-up scale: 0.15 -> overshoot 1.12 -> settle 1.0
				a := st.flipAnim
				if a < 0.7 {
					scaleY = 0.15 + (a/0.7)*0.97
				} else {
					scaleY = 1.12 - ((a-0.7)/0.3)*0.12
				}
			} else {
				// Flat/unflipped sticker lying low before reaching its flip trigger
				scaleY = 0.20
			}
		}

		// Golden object glowing yellow aura (instead of white) when flipped up.
		if st != nil && st.isGolden && st.flipped && !st.knocked {
			pulse := float32(0.75 + 0.25*math.Sin(float64(g.frames)*0.22))
			vector.DrawFilledCircle(screen, float32(drawX), float32(drawY-56), 62*pulse, color.RGBA{255, 224, 48, 75}, true)
			vector.DrawFilledCircle(screen, float32(drawX), float32(drawY-56), 44*pulse, color.RGBA{255, 244, 110, 120}, true)
		}

		if p.kind == propSign {
			g.drawWoodenSignTransformed(screen, p, drawX, drawY, scaleY, rot)
		} else {
			var img *ebiten.Image
			if layers != nil && layers.props != nil {
				img = layers.props[p.spriteName]
			}
			if img == nil && g.assets != nil && g.assets.props != nil {
				img = g.assets.props[p.spriteName]
			}
			g.drawPropSpriteTransformed(screen, img, drawX, drawY, p.scale, scaleY, rot)
		}

		// Draw letter target badge above flipped-up, un-knocked stickers.
		if st != nil && st.flipped && !st.knocked && st.flipAnim >= 0.35 {
			g.drawStickerTargetBadge(screen, drawX, drawY-118, st)
		}
	}
	g.drawLevelAtmosphere(screen, lv, ox, oy)
	// Layer 10 (drawn next by game.Draw): donkey, goat, rooster, HUD & countdown.
}

func (g *game) initLevelStickers() {
	lv := ((g.level - 1) % len(levelPalettes))
	if lv < 0 {
		lv = 0
	}
	props := worldParallax.props[lv]
	rng := rand.New(rand.NewSource(int64(7919 + g.level*313 + g.score*17)))
	g.stickers = make([]stickerState, len(props))

	for i := range props {
		// Flip up between 1/3 (426) and 2/3 (853) of the way across the 1280px screen.
		// Golden 2-key objects start disabled and unlock each time the player hits a rooster.
		triggerX := float64(worldW)/3.0 + rng.Float64()*(float64(worldW)/3.0)
		c1 := byte('A' + rng.Intn(26))
		c2 := byte('A' + rng.Intn(26))
		for c2 == c1 {
			c2 = byte('A' + rng.Intn(26))
		}
		g.stickers[i] = stickerState{
			flipTriggerX: triggerX,
			combo:        [2]byte{c1, c2},
		}
		// Anything already on screen at round start is hidden, so every target scrolls in from the
		// right edge and the player has time to settle in before the first flip.
		sx := wrapPos(props[i].x-g.groundOffset*layer9PropSpeed, parallaxSpan) - 180
		g.stickers[i].lastSX = sx
		g.stickers[i].seenOnce = true
		g.stickers[i].hidden = sx < worldW+80
	}
}

// enableNextGoldenSticker unlocks the next upcoming unflipped object as a glowing 2-letter golden key.
func (g *game) enableNextGoldenSticker() bool {
	if g.curLv() < 2 {
		return false
	}
	lv := ((g.level - 1) % len(levelPalettes))
	if lv < 0 {
		lv = 0
	}
	props := worldParallax.props[lv]
	if len(g.stickers) != len(props) {
		return false
	}
	bestIdx := -1
	bestX := math.MaxFloat64
	fallbackIdx := -1
	for i, p := range props {
		st := &g.stickers[i]
		if p.kind != propObject || st.isGolden || st.knocked || st.hidden {
			continue
		}
		if fallbackIdx < 0 {
			fallbackIdx = i
		}
		sx := wrapPos(p.x-g.groundOffset*layer9PropSpeed, parallaxSpan) - 180
		if !st.flipped && sx > 260 && sx < bestX {
			bestX = sx
			bestIdx = i
		}
	}
	if bestIdx < 0 {
		bestIdx = fallbackIdx
	}
	if bestIdx < 0 {
		return false
	}
	g.stickers[bestIdx].isGolden = true
	g.stickers[bestIdx].goldDepth = 3 + rand.Intn(4)          // depths 3..6
	g.stickers[bestIdx].flipTriggerX = float64(worldW) * 0.88 // flip right as it enters from the right
	g.stickers[bestIdx].comboHit = 0
	g.roundGoldenUnlocked++
	return true
}

func goldDepthScale(depth int) (scale, baseY float64) {
	switch depth {
	case 3:
		return 0.40, 345
	case 4:
		return 0.48, 375
	case 5:
		return 0.56, 405
	default:
		return 0.66, 435
	}
}

func (g *game) drawGoldenStickersAtDepth(screen *ebiten.Image, layers *levelLayerSet, depth int, ox, oy float64) {
	lv := ((g.level - 1) % len(levelPalettes))
	if lv < 0 {
		lv = 0
	}
	props := worldParallax.props[lv]
	scMult, baseY := goldDepthScale(depth)
	for i, p := range props {
		if i >= len(g.stickers) {
			break
		}
		st := &g.stickers[i]
		if !st.isGolden || st.goldDepth != depth || st.hidden {
			continue
		}
		sx := wrapPos(p.x-g.groundOffset*layer9PropSpeed, parallaxSpan) - 180 + ox
		if sx < -240 || sx > worldW+240 {
			continue
		}
		drawX, drawY := sx, baseY+oy
		scaleY, rot := 1.0, 0.0
		if st.knocked {
			drawX += st.knockX
			drawY += st.knockY
			rot = st.knockRot
			if drawY > worldH+260 {
				continue
			}
		} else if st.flipped {
			a := st.flipAnim
			if a < 0.7 {
				scaleY = 0.15 + (a/0.7)*0.97
			} else {
				scaleY = 1.12 - ((a-0.7)/0.3)*0.12
			}
			rot = 0.24 * math.Sin(float64(g.frames)*0.07+float64(i))
		} else {
			scaleY = 0.20
		}
		if g.controls().isMobile() {
			scMult *= 2.0
		}
		if st.flipped && !st.knocked {
			pulse := float32(0.75 + 0.25*math.Sin(float64(g.frames)*0.22))
			vector.DrawFilledCircle(screen, float32(drawX), float32(drawY-40*scMult), float32(46*scMult)*pulse, color.RGBA{255, 224, 48, 80}, true)
		}
		var img *ebiten.Image
		if layers != nil && layers.props != nil {
			img = layers.props[p.spriteName]
		}
		if img == nil && g.assets != nil && g.assets.props != nil {
			img = g.assets.props[p.spriteName]
		}
		g.drawPropSpriteTransformed(screen, img, drawX, drawY, p.scale*scMult, scaleY, rot)
		if st.flipped && !st.knocked && st.flipAnim >= 0.35 {
			g.drawStickerTargetBadge(screen, drawX, drawY-88*scMult, st)
		}
	}
}

func (g *game) updateStickers() {
	lv := ((g.level - 1) % len(levelPalettes))
	if lv < 0 {
		lv = 0
	}
	props := worldParallax.props[lv]
	if len(g.stickers) != len(props) {
		g.initLevelStickers()
	}
	for i, p := range props {
		st := &g.stickers[i]
		sx := wrapPos(p.x-g.groundOffset*layer9PropSpeed, parallaxSpan) - 180
		// Scene wrapped: this sticker re-enters from the right as a fresh, catchable repeat.
		if st.seenOnce && sx > st.lastSX+parallaxSpan/2 {
			combo, trig := st.combo, st.flipTriggerX
			golden := st.isGolden && !st.knocked // keep an uncaught unlocked gold key
			*st = stickerState{flipTriggerX: trig, combo: combo, isGolden: golden}
		}
		st.lastSX = sx
		st.seenOnce = true
		if st.hidden {
			continue
		}
		if st.knocked {
			st.knockX += st.knockVX * stepSec
			st.knockY += st.knockVY * stepSec
			st.knockVY += 1450.0 * stepSec
			st.knockRot += st.knockSpin * stepSec
			continue
		}
		if !st.flipped && sx <= st.flipTriggerX && sx >= 80 {
			st.flipped = true
			st.flipAnim = 0
			switch p.kind {
			case propSign:
				g.roundSeenSigns++
			case propPerson:
				g.roundSeenNature++
			default:
				g.roundSeenObjects++
			}
		}
		if st.flipped && st.flipAnim < 1.0 {
			st.flipAnim += stepSec * 5.5
			if st.flipAnim > 1.0 {
				st.flipAnim = 1.0
			}
		}
	}
}

func (g *game) tryShootSticker(ch byte) bool {
	if g.classicFlip {
		return false
	}
	lv := ((g.level - 1) % len(levelPalettes))
	if lv < 0 {
		lv = 0
	}
	props := worldParallax.props[lv]
	if len(g.stickers) != len(props) {
		return false
	}

	bestIdx := -1
	bestX := math.MaxFloat64
	for i, p := range props {
		st := &g.stickers[i]
		if !st.flipped || st.knocked {
			continue
		}
		sx := wrapPos(p.x-g.groundOffset*layer9PropSpeed, parallaxSpan) - 180
		if sx < -20 || sx > worldW+20 {
			continue
		}
		var target byte
		if st.isGolden {
			if st.comboHit >= 2 {
				continue
			}
			target = st.combo[st.comboHit]
		} else {
			target = st.combo[0]
		}
		if target == ch && sx < bestX {
			bestX = sx
			bestIdx = i
		}
	}
	if bestIdx < 0 {
		return false
	}

	st := &g.stickers[bestIdx]
	p := props[bestIdx]
	deg := byte('0' + letterScaleDegree(ch))
	if st.isGolden {
		st.comboHit++
		if st.comboHit < 2 {
			g.events = append(g.events, "ping_1_"+string(deg))
			return true
		}
		// Completed 2-letter golden combo!
		st.knocked = true
		st.knockVX = 110
		st.knockVY = -520
		st.knockSpin = 11.5
		g.roundGolden = true
		g.roundGoldenCount++
		g.triggerCelebrate(48)
		g.roundGoldenProps = append(g.roundGoldenProps, p)
		d1 := byte('0' + letterScaleDegree(st.combo[0]))
		g.events = append(g.events, "ping_gold_"+string(d1)+"_"+string(deg))
		return true
	}

	// Normal 1-letter sticker shot: knock down with a spin + ping!
	st.knocked = true
	st.knockVX = 90
	st.knockVY = -460
	st.knockSpin = 9.5
	if bestIdx%2 == 1 {
		st.knockVX = -90
		st.knockSpin = -9.5
	}
	timbre := byte('2')
	switch p.kind {
	case propSign:
		g.roundSigns++
		g.roundSignProps = append(g.roundSignProps, p)
		timbre = '0'
	case propPerson:
		g.roundPeople++
		g.roundPeopleProps = append(g.roundPeopleProps, p)
		timbre = '1'
	default:
		g.roundObjects++
		g.roundObjectProps = append(g.roundObjectProps, p)
	}
	g.events = append(g.events, "ping_"+string(timbre)+"_"+string(deg))
	return true
}

func (g *game) drawStickerTargetBadge(screen *ebiten.Image, cx, cy float64, st *stickerState) {
	face := g.labelFace()
	if st.isGolden {
		// Medium two-letter glowing yellow pill; letters flash on >=33% of the time.
		bw, bh := float32(58), float32(28)
		x0, y0 := float32(cx)-bw/2, float32(cy)-bh/2
		vector.DrawFilledRect(screen, x0-2, y0-2, bw+4, bh+4, color.RGBA{255, 224, 48, 210}, false)
		vector.DrawFilledRect(screen, x0, y0, bw, bh, color.RGBA{28, 22, 10, 240}, false)
		t := float64(g.frames) * stepSec
		lit := math.Sin(t*4.0+st.flipTriggerX*0.03) > 0.0 || math.Sin(t*2.1+float64(st.goldDepth)*1.9) > 0.35
		c1Clr := color.Color(color.RGBA{48, 40, 20, 255})
		c2Clr := color.Color(color.RGBA{48, 40, 20, 255})
		if lit {
			c1Clr = color.RGBA{255, 232, 72, 255}
			c2Clr = color.RGBA{255, 232, 72, 255}
		}
		if st.comboHit >= 1 {
			c1Clr = color.RGBA{112, 230, 128, 255}
		}
		if g.controls().isMobile() {
			label := "2x"
			clr := color.Color(color.RGBA{255, 232, 72, 255})
			if st.comboHit >= 1 {
				clr = color.RGBA{112, 230, 128, 255}
			}
			drawCenteredText(screen, face, label, cx, cy, clr)
			return
		}
		drawCenteredText(screen, face, string(st.combo[0]), cx-13, cy, c1Clr)
		drawCenteredText(screen, face, string(st.combo[1]), cx+13, cy, c2Clr)
		return
	}
	if !g.controls().showSingleStickerBadge() {
		return
	}
	r := float32(17)
	vector.DrawFilledCircle(screen, float32(cx), float32(cy), r+3, inkColor, true)
	vector.DrawFilledCircle(screen, float32(cx), float32(cy), r, color.White, true)
	drawCenteredText(screen, face, string(st.combo[0]), cx, cy, inkColor)
}

func (g *game) drawWoodenSignTransformed(screen *ebiten.Image, p sceneProp, cx, baseY, scaleY, extraRot float64) {
	sc := p.scale
	postH := float32(66 * sc * scaleY)
	postCol, postHi := signPostColors(p.level)
	// Grounded cast shadow behind post
	vector.DrawFilledRect(screen, float32(cx)-3, float32(baseY)-postH+2, 9, postH, straightRGBA(12, 8, 6, 95), false)
	// Textured post with left sun-bevel highlight & right shade
	vector.DrawFilledRect(screen, float32(cx)-4.5, float32(baseY)-postH, 9, postH, postCol, false)
	vector.DrawFilledRect(screen, float32(cx)-4.5, float32(baseY)-postH, 2.5, postH, postHi, false)
	vector.DrawFilledRect(screen, float32(cx)+2.5, float32(baseY)-postH, 2, postH, straightRGBA(12, 8, 6, 90), false)
	board := g.signBoardImage(p)
	b := board.Bounds()
	sop := &ebiten.DrawImageOptions{}
	sop.Filter = ebiten.FilterLinear
	sop.ColorScale.Scale(0, 0, 0, 0.34)
	sop.GeoM.Translate(-float64(b.Dx())/2, -float64(b.Dy())/2)
	sop.GeoM.Scale(1.0, scaleY)
	sop.GeoM.Rotate(p.angle + extraRot)
	sop.GeoM.Translate(cx+4, baseY-float64(postH)+5)
	screen.DrawImage(board, sop)

	op := &ebiten.DrawImageOptions{}
	op.Filter = ebiten.FilterLinear
	op.GeoM.Translate(-float64(b.Dx())/2, -float64(b.Dy())/2)
	op.GeoM.Scale(1.0, scaleY)
	op.GeoM.Rotate(p.angle + extraRot)
	op.GeoM.Translate(cx, baseY-float64(postH))
	screen.DrawImage(board, op)
}

func (g *game) drawPropSpriteTransformed(screen, img *ebiten.Image, sx, baseY, sc, scaleY, rot float64) bool {
	if img == nil {
		return false
	}
	b := img.Bounds()
	w, h := float64(b.Dx()), float64(b.Dy())
	sop := &ebiten.DrawImageOptions{}
	sop.Filter = ebiten.FilterLinear
	sop.ColorScale.Scale(0, 0, 0, 0.34)
	sop.GeoM.Translate(-w/2, -h)
	sop.GeoM.Scale(sc, sc*scaleY)
	if rot != 0 {
		sop.GeoM.Rotate(rot)
	}
	sop.GeoM.Translate(sx-6, baseY+5)
	screen.DrawImage(img, sop)

	op := &ebiten.DrawImageOptions{}
	op.Filter = ebiten.FilterLinear
	op.GeoM.Translate(-w/2, -h)
	op.GeoM.Scale(sc, sc*scaleY)
	if rot != 0 {
		op.GeoM.Rotate(rot)
	}
	op.GeoM.Translate(sx, baseY)
	screen.DrawImage(img, op)
	return true
}
