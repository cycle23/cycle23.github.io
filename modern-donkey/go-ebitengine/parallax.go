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
	cloudScrollFactor = 0.04   // very slow distant painted vista drift
	midPropFactor     = 0.36   // full-scale distant buildings & landmarks
	nearPropFactor    = 0.68   // larger foreground buildings, trees & characters
	signScrollFactor  = 0.88   // roadside signs close to the path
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
	kind       propKind
	spriteName string
	x          float64
	scale      float64
	layer      int // 0 = midground (0.55x), 1 = near (0.86x)
	text       string
	angle      float64 // radians tilt for wooden signs
	fontIdx    int     // 0=italic, 1=caps, 2=mono, 3=bold label
	styleIdx   int     // 0=cream/wood, 1=barn-red, 2=sage-pine, 3=gold-parchment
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

var levelMidSprites = [7][]string{
	// L1: Folk
	{"barn_folk", "silo_folk", "windmill", "coop", "l1_well", "l1_haywagon", "l1_pickup", "l1_apple_cart"},
	// L2: Synth
	{"gazebo", "owl_tree", "l2_string_arch", "l2_swing_tree", "l2_porch", "l2_picnic"},
	// L3: GoldRush
	{"mine_shaft", "water_tower", "stagecoach", "l3_mesa_arch", "l3_tent", "l3_sluice_box", "l3_ore_cart"},
	// L4: Psychedelic
	{"toadstool", "crystal", "vw_van", "l4_rainbow_tree", "l4_melt_barn", "l4_prism_arch", "l4_disco_shroom"},
	// L5: Ragtime
	{"saloon", "clock_tower", "jalopy", "l5_bandstand", "l5_newsstand", "l5_icecream", "l5_streetlamp"},
	// L6: FiddleHyb
	{"cabin", "covered_bridge", "waterwheel", "l6_woodpile", "l6_canoe", "l6_kettle"},
	// L7: Polka
	{"chalet", "maypole", "fountain", "l7_chapel", "l7_pretzel", "l7_flower_cart", "l7_bunting"},
}

var levelNearSprites = [7][]string{
	// L1: Folk
	{"scarecrow", "grandma", "l1_dog", "l1_milkmaid", "tractor", "l1_beehive", "fence", "hay", "bush", "tree_round", "rock"},
	// L2: Synth
	{"guitarist", "l2_banjo_man", "l2_fiddle_girl", "l2_firefly_jar", "campfire", "lantern", "l2_picnic", "bush", "hay", "rock"},
	// L3: GoldRush
	{"prospector", "sheriff", "l3_cowboy", "l3_burro", "cactus", "l3_hitching", "l3_crates", "l3_ore_cart", "lantern", "rock"},
	// L4: Psychedelic
	{"wizard", "l4_flower_girl", "l4_hippie_dog", "l4_teacup", "l4_disco_shroom", "toadstool", "crystal", "lantern", "rock"},
	// L5: Ragtime
	{"pianist", "l5_tuba_man", "l5_newsboy", "l5_barber_pole", "l5_streetlamp", "l5_icecream", "jalopy", "lantern", "rock"},
	// L6: FiddleHyb
	{"ranger", "l6_fiddler", "l6_bear_cub", "l6_jug", "l6_wildflower", "l6_kettle", "campfire", "tree_pine", "bush", "rock"},
	// L7: Polka
	{"dancer", "l7_alphorn", "l7_dirndl_girl", "l7_beer_table", "l7_flower_cart", "l7_bunting", "maypole", "fountain", "tree_pine", "rock"},
}

var signStyles = [4]struct {
	frame color.RGBA
	inner color.RGBA
	fg    color.RGBA
}{
	{color.RGBA{176, 130, 82, 255}, creamColor, inkColor},                       // wood + cream
	{color.RGBA{148, 56, 48, 255}, color.RGBA{248, 236, 212, 255}, inkColor},    // barn-red + parchment
	{color.RGBA{64, 98, 72, 255}, color.RGBA{244, 240, 222, 255}, inkColor},     // pine-green + ivory
	{color.RGBA{168, 122, 46, 255}, color.RGBA{255, 238, 168, 255}, inkColor},   // antique gold
}

func newParallaxWorld() *parallaxWorld {
	pw := &parallaxWorld{}
	for lv := 0; lv < 7; lv++ {
		pal := levelPalettes[lv]
		mids := levelMidSprites[lv]
		nears := levelNearSprites[lv]
		rng := rand.New(rand.NewSource(int64(2026 + lv*97)))

		// Midground buildings & landmarks: shuffled deck with no back-to-back repeats.
		midOrder := rng.Perm(len(mids))
		midIdx := 0
		x := 120.0
		for x < parallaxSpan-200 {
			if midIdx >= len(midOrder) {
				midOrder = rng.Perm(len(mids))
				midIdx = 0
			}
			name := mids[midOrder[midIdx]]
			midIdx++
			pw.props[lv] = append(pw.props[lv], sceneProp{
				kind:       propBarn,
				spriteName: name,
				x:          x,
				scale:      0.74 + rng.Float64()*0.26,
				layer:      0,
			})
			x += 240 + rng.Float64()*180
		}

		// Near-ground unique props, expressive characters, and tilted varied signs: shuffled deck.
		nearOrder := rng.Perm(len(nears))
		nearIdx := 0
		x = 80.0
		signIdx := 0
		for x < parallaxSpan-150 {
			if rng.Float64() < 0.16 {
				pw.props[lv] = append(pw.props[lv], sceneProp{
					kind:     propSign,
					x:        x,
					scale:    0.88 + rng.Float64()*0.22,
					layer:    1,
					text:     pal.signs[signIdx%len(pal.signs)],
					angle:    (rng.Float64() - 0.5) * 0.24, // ±7° hand-nailed tilt
					fontIdx:  rng.Intn(4),
					styleIdx: rng.Intn(len(signStyles)),
				})
				signIdx++
			} else {
				if nearIdx >= len(nearOrder) {
					nearOrder = rng.Perm(len(nears))
					nearIdx = 0
				}
				name := nears[nearOrder[nearIdx]]
				nearIdx++
				pw.props[lv] = append(pw.props[lv], sceneProp{
					kind:       propRock,
					spriteName: name,
					x:          x,
					scale:      0.86 + rng.Float64()*0.28,
					layer:      1,
				})
			}
			x += 165 + rng.Float64()*155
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

func ridgeHeight(wx float64, lv int, amp float64, far bool) float64 {
	switch lv {
	case 2: // GoldRush: flat-topped desert mesas & stepped canyon buttes
		p := math.Mod(math.Mod(wx, 420)+420, 420)
		if p < 120 {
			return amp * 0.92
		}
		if p < 180 {
			return amp * (0.92 - 0.65*(p-120)/60.0)
		}
		if p < 290 {
			return amp * 0.27
		}
		if p < 340 {
			return amp * (0.27 + 0.45*(p-290)/50.0)
		}
		return amp * 0.72
	case 3: // Psychedelic: alternating surreal domes and tall spires
		v := math.Abs(math.Sin(wx * 0.0045))
		if far {
			return amp * math.Pow(v, 0.55)
		}
		return amp * (0.35 + 0.65*math.Abs(math.Sin(wx*0.007+0.8)))
	case 4: // Ragtime: 1920s town cityscape skyline (flat roofs, stepped heights)
		cell := int(math.Floor(wx / 72.0))
		if cell < 0 {
			cell = -cell + 17
		}
		heights := [8]float64{0.42, 0.88, 0.55, 0.96, 0.36, 0.74, 0.62, 0.82}
		if far {
			return amp * heights[cell%len(heights)]
		}
		return amp * heights[(cell+3)%len(heights)] * 0.85
	case 5: // FiddleHyb: sharp jagged Appalachian ridges (triangle wave)
		tri := func(x, period float64) float64 {
			m := math.Mod(math.Mod(x, period)+period, period) / period
			if m < 0.5 {
				return m * 2
			}
			return 2 - m*2
		}
		return amp * (0.65*tri(wx, 340) + 0.35*tri(wx+90, 190))
	case 6: // Polka: steep Alpine peaks (sharper peaks, snow caps added below)
		tri := func(x, period float64) float64 {
			m := math.Mod(math.Mod(x, period)+period, period) / period
			if m < 0.5 {
				return m * 2
			}
			return 2 - m*2
		}
		return amp * math.Pow(tri(wx, 300), 1.35)
	default: // Folk & Synth: soft rolling pasture hills
		h := amp * (0.60*math.Sin(wx*0.0024) + 0.40*math.Sin(wx*0.0053+1.3))
		return math.Abs(h)
	}
}

func drawRidgeBand(screen *ebiten.Image, offset, baseY, amp float64, lv int, far bool, clr color.Color) {
	const step = 12.0
	for x := 0.0; x < worldW+step; x += step {
		wx := x + offset
		h := ridgeHeight(wx, lv, amp, far)
		topY := float32(baseY - h)
		vector.DrawFilledRect(screen, float32(x), topY, float32(step+1), float32(worldH)-topY, clr, false)
		// Crisp white snow cap accent on upper Alpine peaks (Level 7).
		if lv == 6 && h > amp*0.68 {
			vector.DrawFilledRect(screen, float32(x), topY, float32(step+1), float32(h*0.24), color.RGBA{246, 250, 255, 220}, false)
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

	// Render plank onto small offscreen image so the entire sign + text tilts cleanly.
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
	if p.spriteName != "" {
		return g.assets.props[p.spriteName]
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
		drawWoodenSign(screen, g.signFace(p.fontIdx), p, sx, baseY)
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

func drawSoftHorizonBand(screen *ebiten.Image, offset, baseY, amp float64, lv int, clr color.Color) {
	const step = 18.0
	for x := 0.0; x < worldW+step; x += step {
		wx := x + offset
		h := ridgeHeight(wx, lv, amp, true)
		topY := float32(baseY - h)
		vector.DrawFilledRect(screen, float32(x), topY, float32(step+1), float32(worldH)-topY, clr, false)
	}
}

func (g *game) drawParallaxBackground(screen *ebiten.Image, ox, oy float64) {
	lv := 0
	if g.assets != nil {
		lv = g.assets.levelIdx % len(levelPalettes)
	}
	pal := levelPalettes[lv]
	props := worldParallax.props[lv]

	// Layer 1 (0.03x): Full-bleed natural watercolor vista backdrop.
	screen.Fill(color.RGBA{200, 212, 209, 255})
	if g.assets != nil && g.assets.clouds != nil {
		drawTiled(screen, g.assets.clouds, g.groundOffset*0.03, 0, ox, oy)
	}

	// Layer 2 (0.08x): Original cloud graphic drifting softly over the upper sky.
	if g.assets != nil && g.assets.cloudOverlay != nil {
		b := g.assets.cloudOverlay.Bounds()
		cw := float64(b.Dx())
		shift := math.Mod(math.Mod(g.groundOffset*0.08, cw)+cw, cw)
		for x := -shift; x < worldW+cw; x += cw {
			op := &ebiten.DrawImageOptions{}
			op.Filter = ebiten.FilterLinear
			op.ColorScale.ScaleAlpha(0.32)
			op.GeoM.Translate(x+ox, oy-24)
			screen.DrawImage(g.assets.cloudOverlay, op)
		}
	}

	// Layer 3 (0.14x): Far soft horizon band.
	farClr := color.RGBA{pal.farRidge.R, pal.farRidge.G, pal.farRidge.B, 85}
	drawSoftHorizonBand(screen, g.groundOffset*0.14, 558+oy, 54, lv, farClr)

	// Layer 4 (0.24x): Mid-far terrain silhouette.
	midClr := color.RGBA{pal.midRidge.R, pal.midRidge.G, pal.midRidge.B, 115}
	drawSoftHorizonBand(screen, g.groundOffset*0.24, 600+oy, 36, lv, midClr)

	// Layer 5 (0.38x): Midground buildings & landmarks (subset A).
	for i, p := range props {
		if p.layer != 0 || i%2 != 0 {
			continue
		}
		sx := wrapPos(p.x-g.groundOffset*0.38, parallaxSpan) - 220 + ox
		if sx > -260 && sx < worldW+260 {
			mp := p
			mp.scale = p.scale * 0.92
			g.drawProp(screen, mp, sx, 634+oy, pal, lv)
		}
	}

	// Layer 6 (0.54x): Mid-near buildings, trees & landmarks (subset B).
	for i, p := range props {
		if p.layer != 0 || i%2 == 0 {
			continue
		}
		sx := wrapPos(p.x-g.groundOffset*0.54, parallaxSpan) - 220 + ox
		if sx > -260 && sx < worldW+260 {
			mp := p
			mp.scale = p.scale * 1.08
			g.drawProp(screen, mp, sx, 642+oy, pal, lv)
		}
	}

	// Layer 7 (0.72x): Near foliage, fences, hay, lanterns & rocks.
	for _, p := range props {
		if p.layer != 1 || p.kind == propSign {
			continue
		}
		if p.spriteName == "grandma" || p.spriteName == "l1_milkmaid" || p.spriteName == "l1_dog" ||
			p.spriteName == "guitarist" || p.spriteName == "l2_banjo_man" || p.spriteName == "l2_fiddle_girl" ||
			p.spriteName == "prospector" || p.spriteName == "sheriff" || p.spriteName == "l3_cowboy" ||
			p.spriteName == "wizard" || p.spriteName == "l4_flower_girl" || p.spriteName == "l4_hippie_dog" ||
			p.spriteName == "pianist" || p.spriteName == "l5_tuba_man" || p.spriteName == "l5_newsboy" ||
			p.spriteName == "ranger" || p.spriteName == "l6_fiddler" || p.spriteName == "l6_bear_cub" ||
			p.spriteName == "dancer" || p.spriteName == "l7_alphorn" || p.spriteName == "l7_dirndl_girl" ||
			p.spriteName == "musician" || p.spriteName == "scarecrow" {
			continue
		}
		sx := wrapPos(p.x-g.groundOffset*0.72, parallaxSpan) - 200 + ox
		if sx > -240 && sx < worldW+240 {
			np := p
			np.scale = p.scale * 1.15
			g.drawProp(screen, np, sx, 650+oy, pal, lv)
		}
	}

	// Layer 8 (0.88x): Foreground characters & tilted multi-font wooden roadside signs.
	for _, p := range props {
		if p.kind == propSign {
			sx := wrapPos(p.x-g.groundOffset*0.88, parallaxSpan) - 180 + ox
			if sx > -220 && sx < worldW+220 {
				drawWoodenSign(screen, g.signFace(p.fontIdx), p, sx, 656+oy)
			}
			continue
		}
		if p.spriteName == "grandma" || p.spriteName == "l1_milkmaid" || p.spriteName == "l1_dog" ||
			p.spriteName == "guitarist" || p.spriteName == "l2_banjo_man" || p.spriteName == "l2_fiddle_girl" ||
			p.spriteName == "prospector" || p.spriteName == "sheriff" || p.spriteName == "l3_cowboy" ||
			p.spriteName == "wizard" || p.spriteName == "l4_flower_girl" || p.spriteName == "l4_hippie_dog" ||
			p.spriteName == "pianist" || p.spriteName == "l5_tuba_man" || p.spriteName == "l5_newsboy" ||
			p.spriteName == "ranger" || p.spriteName == "l6_fiddler" || p.spriteName == "l6_bear_cub" ||
			p.spriteName == "dancer" || p.spriteName == "l7_alphorn" || p.spriteName == "l7_dirndl_girl" ||
			p.spriteName == "musician" || p.spriteName == "scarecrow" {
			sx := wrapPos(p.x-g.groundOffset*0.88, parallaxSpan) - 180 + ox
			if sx > -220 && sx < worldW+220 {
				g.drawProp(screen, p, sx, 656+oy, pal, lv)
			}
		}
	}

	// Layer 9 (1.00x): Clean single continuous seamless themed path layer directly under hooves.
	vector.DrawFilledRect(screen, float32(ox), float32(640+oy), worldW, 14, pal.turf, false)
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
	// Layer 10 (drawn next by game.Draw): donkey, goat, rooster, HUD & countdown.
}
