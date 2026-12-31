package main

import (
	"fmt"
	"image/color"
	"math"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/text/v2"
	"github.com/hajimehoshi/ebiten/v2/vector"
)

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

type levelSignMat struct {
	post   color.RGBA
	postHi color.RGBA
	outer  [2]color.RGBA
	inner  [2]color.RGBA
	fg     [2]color.RGBA
	rivet  color.RGBA
	accent color.RGBA
	grain  float32
}

var levelSignMaterials = [10]levelSignMat{
	// L1 Folk: weathered cedar & red-painted barnwood
	{color.RGBA{104, 72, 46, 255}, color.RGBA{148, 108, 72, 255}, [2]color.RGBA{{124, 82, 48, 255}, {146, 52, 44, 255}}, [2]color.RGBA{{236, 218, 186, 255}, {244, 228, 200, 255}}, [2]color.RGBA{{38, 26, 18, 255}, {58, 22, 18, 255}}, color.RGBA{64, 58, 56, 255}, color.RGBA{196, 152, 86, 255}, 0.36},
	// L2 Synth: brushed twilight slate/mahogany with amber/cyan rim
	{color.RGBA{62, 56, 72, 255}, color.RGBA{112, 104, 134, 255}, [2]color.RGBA{{54, 42, 68, 255}, {76, 46, 44, 255}}, [2]color.RGBA{{32, 34, 56, 255}, {44, 34, 48, 255}}, [2]color.RGBA{{255, 220, 128, 255}, {146, 240, 246, 255}}, color.RGBA{226, 186, 108, 255}, color.RGBA{92, 212, 224, 255}, 0.28},
	// L3 GoldRush: sun-bleached desert timber & tarnished brass plates
	{color.RGBA{128, 92, 58, 255}, color.RGBA{176, 136, 88, 255}, [2]color.RGBA{{118, 72, 36, 255}, {84, 52, 30, 255}}, [2]color.RGBA{{228, 198, 146, 255}, {214, 178, 122, 255}}, [2]color.RGBA{{42, 26, 14, 255}, {56, 30, 12, 255}}, color.RGBA{196, 152, 64, 255}, color.RGBA{214, 170, 72, 255}, 0.44},
	// L4 Ragtime: 1920s Art-Deco enameled cream/burgundy placard + gold-leaf trim
	{color.RGBA{56, 52, 56, 255}, color.RGBA{104, 100, 108, 255}, [2]color.RGBA{{112, 30, 42, 255}, {34, 52, 64, 255}}, [2]color.RGBA{{246, 236, 212, 255}, {244, 234, 206, 255}}, [2]color.RGBA{{58, 18, 22, 255}, {24, 34, 46, 255}}, color.RGBA{224, 188, 86, 255}, color.RGBA{236, 198, 92, 255}, 0.22},
	// L5 FiddleHyb: mossy rough-hewn cedar trailboard
	{color.RGBA{92, 74, 52, 255}, color.RGBA{136, 114, 84, 255}, [2]color.RGBA{{74, 92, 56, 255}, {92, 62, 38, 255}}, [2]color.RGBA{{224, 214, 184, 255}, {234, 220, 190, 255}}, [2]color.RGBA{{28, 38, 22, 255}, {44, 26, 16, 255}}, color.RGBA{102, 126, 82, 255}, color.RGBA{158, 176, 104, 255}, 0.46},
	// L6 Polka: painted Bavarian Alpine cobalt/crimson woodwork
	{color.RGBA{118, 86, 54, 255}, color.RGBA{168, 132, 92, 255}, [2]color.RGBA{{42, 82, 148, 255}, {152, 42, 44, 255}}, [2]color.RGBA{{246, 240, 224, 255}, {248, 240, 220, 255}}, [2]color.RGBA{{22, 44, 88, 255}, {84, 20, 24, 255}}, color.RGBA{232, 192, 78, 255}, color.RGBA{242, 206, 88, 255}, 0.26},
	// L7 Psychedelic: groovy 60s festival painted double-rim
	{color.RGBA{92, 52, 128, 255}, color.RGBA{148, 92, 198, 255}, [2]color.RGBA{{198, 56, 148, 255}, {24, 148, 168, 255}}, [2]color.RGBA{{252, 242, 192, 255}, {236, 248, 250, 255}}, [2]color.RGBA{{72, 22, 92, 255}, {18, 62, 78, 255}}, color.RGBA{255, 224, 72, 255}, color.RGBA{255, 118, 202, 255}, 0.22},
	// L8 Sunlit Tropical: turquoise-lagoon & coral-hibiscus driftwood plaque
	{color.RGBA{148, 112, 72, 255}, color.RGBA{204, 168, 114, 255}, [2]color.RGBA{{24, 132, 126, 255}, {214, 96, 68, 255}}, [2]color.RGBA{{252, 244, 220, 255}, {252, 238, 214, 255}}, [2]color.RGBA{{18, 64, 58, 255}, {104, 34, 24, 255}}, color.RGBA{242, 198, 86, 255}, color.RGBA{238, 118, 92, 255}, 0.28},
	// L9 Cosmic Moog: brushed deep-space obsidian/indigo synth chassis with neon-cyan/magenta text
	{color.RGBA{46, 40, 68, 255}, color.RGBA{96, 86, 138, 255}, [2]color.RGBA{{42, 26, 76, 255}, {24, 48, 84, 255}}, [2]color.RGBA{{18, 16, 38, 255}, {16, 24, 44, 255}}, [2]color.RGBA{{118, 242, 238, 255}, {248, 146, 232, 255}}, color.RGBA{196, 212, 228, 255}, color.RGBA{232, 98, 216, 255}, 0.16},
	// L10 Grand Symphony: warm parchment & antique walnut conservatory plaque
	{color.RGBA{68, 46, 30, 255}, color.RGBA{122, 88, 58, 255}, [2]color.RGBA{{74, 48, 28, 255}, {52, 42, 54, 255}}, [2]color.RGBA{{248, 238, 212, 255}, {242, 232, 206, 255}}, [2]color.RGBA{{40, 26, 16, 255}, {36, 24, 34, 255}}, color.RGBA{226, 186, 94, 255}, color.RGBA{218, 178, 86, 255}, 0.30},
}

func signMaterialForLevel(level int) levelSignMat {
	idx := level - 1
	if idx < 0 {
		idx = 0
	} else if idx >= len(levelSignMaterials) {
		idx = len(levelSignMaterials) - 1
	}
	return levelSignMaterials[idx]
}

func signPostColors(level int) (color.RGBA, color.RGBA) {
	m := signMaterialForLevel(level)
	return m.post, m.postHi
}

// signBoardImage returns (and caches) a pseudo-realistic level-themed sign board with varied shapes & hardware.
func (g *game) signBoardImage(p sceneProp) *ebiten.Image {
	if g.signBoardCache == nil {
		g.signBoardCache = map[string]*ebiten.Image{}
	}
	lv := p.level
	if lv <= 0 {
		if p.fromL8 {
			lv = 8
		} else {
			lv = 1
		}
	}
	key := fmt.Sprintf("%d:%d:%d:%d:%s", lv, p.shapeIdx, p.styleIdx, p.fontIdx, p.text)
	if board, ok := g.signBoardCache[key]; ok && board != nil {
		return board
	}
	face := g.signFace(p.fontIdx)
	var w, h float64
	if face != nil {
		w, h = text.Measure(p.text, face, 0)
	} else {
		w, h = float64(len(p.text)*8), 14
	}
	extraW := 26.0
	if p.shapeIdx == 1 {
		extraW = 42.0 // arrow tip clearance
	}
	bw, bh := float32(math.Max(82, w+extraW)), float32(math.Max(30, h+18))
	totalW, totalH := int(bw)+10, int(bh)+10
	board := ebiten.NewImage(totalW, totalH)

	mat := signMaterialForLevel(lv)
	vi := p.styleIdx % 2
	if vi < 0 {
		vi = 0
	}
	outer := mat.outer[vi]
	inner := mat.inner[vi]
	fg := mat.fg[vi]

	x0, y0 := float32(5), float32(5)
	var outerPath, innerPath vector.Path
	buildSignPath := func(dst *vector.Path, sx, sy, sw, sh float32, shape int) {
		switch shape % 4 {
		case 1: // Directional arrow plank
			tip := float32(14)
			dst.MoveTo(sx, sy)
			dst.LineTo(sx+sw-tip, sy)
			dst.LineTo(sx+sw, sy+sh*0.5)
			dst.LineTo(sx+sw-tip, sy+sh)
			dst.LineTo(sx, sy+sh)
			dst.Close()
		case 2: // Notched beveled tavern plaque
			c := float32(6.5)
			dst.MoveTo(sx+c, sy)
			dst.LineTo(sx+sw-c, sy)
			dst.LineTo(sx+sw, sy+c)
			dst.LineTo(sx+sw, sy+sh-c)
			dst.LineTo(sx+sw-c, sy+sh)
			dst.LineTo(sx+c, sy+sh)
			dst.LineTo(sx, sy+sh-c)
			dst.LineTo(sx, sy+c)
			dst.Close()
		case 3: // Arched/domed crest sign
			a := float32(7.0)
			dst.MoveTo(sx, sy+a)
			dst.QuadTo(sx+sw*0.5, sy-a*0.9, sx+sw, sy+a)
			dst.LineTo(sx+sw, sy+sh-2)
			dst.LineTo(sx, sy+sh-2)
			dst.Close()
		default: // Classic chamfered timber plank
			c := float32(2.5)
			dst.MoveTo(sx+c, sy)
			dst.LineTo(sx+sw-c, sy)
			dst.LineTo(sx+sw, sy+c)
			dst.LineTo(sx+sw, sy+sh-c)
			dst.LineTo(sx+sw-c, sy+sh)
			dst.LineTo(sx+c, sy+sh)
			dst.LineTo(sx, sy+sh-c)
			dst.LineTo(sx, sy+c)
			dst.Close()
		}
	}
	buildSignPath(&outerPath, x0, y0, bw, bh, p.shapeIdx)
	buildSignPath(&innerPath, x0+4, y0+4, bw-8, bh-8, p.shapeIdx)

	// Ink silhouette rim
	var rimPath vector.Path
	buildSignPath(&rimPath, x0-2, y0-2, bw+4, bh+4, p.shapeIdx)
	fillPath(board, &rimPath, color.RGBA{22, 18, 16, 255})
	fillPath(board, &outerPath, outer)
	fillPath(board, &innerPath, inner)

	// Subtle procedural wood/parchment grain lines inside board
	ensureUITextures()
	drawGrainOverlay(board, uiParchmentGrain, x0+4, y0+4, bw-8, bh-8, mat.grain)
	for gy := y0 + 8; gy < y0+bh-7; gy += 6 {
		vector.StrokeLine(board, x0+7, gy, x0+bw-9, gy, 0.8, straightRGBA(40, 28, 18, 22), false)
	}
	// Top sun bevel & bottom shade
	vector.StrokeLine(board, x0+6, y0+5, x0+bw-10, y0+5, 1.3, straightRGBA(255, 250, 232, 95), false)
	vector.StrokeLine(board, x0+6, y0+bh-5, x0+bw-10, y0+bh-5, 1.4, straightRGBA(18, 12, 8, 70), false)
	// Decorative inner accent pinstripe on Art-Deco / Alpine / Psychedelic / Composer
	if lv == 2 || lv == 4 || lv == 6 || lv == 7 || lv == 8 {
		vector.StrokeRect(board, x0+5.5, y0+5.5, bw-11, bh-11, 1.0, withAlpha(mat.accent, 145), false)
	}
	// Hardware nail heads / brass corner rivets
	rightX := x0 + bw - 9
	if p.shapeIdx == 1 {
		rightX = x0 + bw - 19
	}
	for _, pt := range [4][2]float32{{x0 + 9, y0 + 9}, {rightX, y0 + 9}, {x0 + 9, y0 + bh - 9}, {rightX, y0 + bh - 9}} {
		vector.DrawFilledCircle(board, pt[0]+0.6, pt[1]+0.8, 2.2, straightRGBA(12, 8, 6, 150), true)
		vector.DrawFilledCircle(board, pt[0], pt[1], 2.0, mat.rivet, true)
		vector.DrawFilledCircle(board, pt[0]-0.5, pt[1]-0.5, 0.8, straightRGBA(255, 250, 230, 185), true)
	}

	txtX := float64(totalW) / 2
	if p.shapeIdx == 1 {
		txtX -= 5
	}
	drawCenteredText(board, face, p.text, txtX, float64(totalH)/2, fg)
	g.signBoardCache[key] = board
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
		icon  string
		label string
		seen  int // -1 = no "of N" (roosters)
		qty   int
		pts   int
		gold  bool
		clr   color.Color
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
