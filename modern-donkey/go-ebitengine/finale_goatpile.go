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
		fg := &g.goatPile[i]
		if g.goatPileTicks < fg.delay {
			continue
		}
		x, y := fg.x, fg.y
		zScale := 0.78 + 0.34*fg.z
		sx, sy, rot := zScale, zScale, fg.rot
		shade := float32(0.76 + 0.24*fg.z)
		tint := [3]float32{shade, shade, shade}

		// Visual signature showing how each goat died as it falls into the pile.
		switch fg.kind {
		case powerShield:
			for s := 0; s < 3; s++ {
				a := t*5 + float64(s)*2*math.Pi/3
				vector.DrawFilledCircle(screen, float32(x+math.Cos(a)*28), float32(y-44+math.Sin(a)*8), 4, roosterYellow, true)
			}
		case powerLaser:
			tint = [3]float32{0.65, 1.5, 1.9}
			for s := 0; s < 4; s++ {
				a := float64(s)*math.Pi/2 + t*9
				vector.StrokeLine(screen, float32(x+math.Cos(a)*16), float32(y+math.Sin(a)*14), float32(x+math.Cos(a)*46), float32(y+math.Sin(a)*34), 2.5, color.RGBA{236, 72, 196, 220}, true)
			}
		case powerLasso:
			vector.StrokeCircle(screen, float32(x), float32(y-4), 32, 3, color.RGBA{196, 146, 72, 240}, true)
		case powerPiano:
			sx, sy = 1.35, 0.36
			rot = 0
			vector.DrawFilledRect(screen, float32(x-42), float32(y-24), 84, 14, color.RGBA{34, 24, 20, 235}, false)
			vector.DrawFilledRect(screen, float32(x-38), float32(y-14), 76, 5, creamColor, false)
		case powerShock:
			vector.StrokeCircle(screen, float32(x), float32(y), 40+float32(6*math.Sin(t*12+float64(i))), 2.5, color.RGBA{255, 180, 90, 185}, true)
		case powerFreeze:
			tint = [3]float32{0.6, 0.95, 1.55}
			vector.DrawFilledRect(screen, float32(x-46), float32(y-38), 92, 76, color.RGBA{190, 232, 255, 115}, false)
			vector.StrokeRect(screen, float32(x-46), float32(y-38), 92, 76, 2, color.White, false)
		case powerWarp:
			hues := [4]color.RGBA{{255, 90, 120, 200}, {255, 224, 72, 200}, {80, 230, 140, 200}, {120, 160, 255, 200}}
			for s := 0; s < 4; s++ {
				a := t*4 + float64(s)*math.Pi/2 + float64(i)
				vector.DrawFilledCircle(screen, float32(x+math.Cos(a)*34), float32(y+math.Sin(a)*24), 5.5, hues[s], true)
			}
			tint = [3]float32{1.2, 0.85, 1.35}
		case powerL8Dodge:
			tint = [3]float32{shade * 1.12, shade * 1.04, shade * 0.86}
			vector.StrokeCircle(screen, float32(x), float32(y-6), 34, 2, straightRGBA(255, 228, 138, 135), true)
			for s := 0; s < 3; s++ {
				a := t*6 + float64(s)*2*math.Pi/3 + float64(i)
				starClr := straightRGBA(255, 224, 110, 235)
				if s%2 == 1 {
					starClr = straightRGBA(186, 212, 255, 225)
				}
				vector.DrawFilledCircle(screen, float32(x+math.Cos(a)*28), float32(y-42+math.Sin(a)*9), 4.2, starClr, true)
			}
		}

		if g.assets != nil && g.assets.hater != nil {
			op := &ebiten.DrawImageOptions{}
			op.Filter = ebiten.FilterLinear
			op.GeoM.Translate(-48, -36)
			op.GeoM.Scale(sx, sy)
			op.GeoM.Rotate(rot)
			op.GeoM.Translate(x, y)
			op.ColorScale.Scale(tint[0], tint[1], tint[2], 1)
			screen.DrawImage(g.assets.haterFrame(fg.frame), op)
		} else {
			vector.DrawFilledRect(screen, float32(x-36*sx), float32(y-28*sy), float32(72*sx), float32(56*sy), terracottaColor, false)
		}
	}
}

