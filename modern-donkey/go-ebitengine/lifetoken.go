package main

import (
	"fmt"
	"image/color"
	"math"
	"math/rand"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/vector"
)

// Extra-life token: once per level, at a random second in [12, 25], a large shimmering heart drifts
// across the sky carrying a 3-letter combo. Typing the three letters in order awards +1 life.

const (
	lifeTokenSpeed = 190.0 // px/s: slower than the ground so the combo is readable (~7s across)
	lifeTokenR     = 22.0  // small and easy to overlook
	maxLives       = 9
)

type lifeTokenState struct {
	spawnAt int // level second at which it appears
	active  bool
	done    bool
	x, y    float64
	age     float64
	combo   [3]byte
	hit     int
	burst   int // ticks of the +1 LIFE celebration
	burstX  float64
	burstY  float64
	window  int   // index of the current open window (-1 before the first)
	depths  []int // parallax depth sequence it weaves through (3-6 = behind later layers, 9 = front)
	baseY   float64
	got     bool // earned this level (for the tally)
}

// Flip timeline (seconds since spawn): three open windows, each with a fresh combo, separated by a
// flip to the locked back side. After the third window it flips closed for good.
const (
	lifeFirstOpen = 0.6
	lifeOpenDur   = 1.5
	lifeFlipDur   = 0.25
	lifeClosedDur = 0.4
	lifePeriod    = lifeOpenDur + 2*lifeFlipDur + lifeClosedDur // 2.4s
	lifeWindows   = 3
)

// lifePhase reports whether the token is open (front side, accepting letters), which window it is
// in, and the horizontal flip scale (1 = flat facing, 0 = edge-on) plus which side is showing.
func lifePhase(age float64) (open bool, window int, flipScale float64, front bool) {
	if age < lifeFirstOpen-lifeFlipDur {
		return false, -1, 1, false
	}
	if age < lifeFirstOpen {
		p := (age - (lifeFirstOpen - lifeFlipDur)) / lifeFlipDur
		return false, -1, math.Abs(math.Cos(p * math.Pi)), p >= 0.5
	}
	t := age - lifeFirstOpen
	w := int(t / lifePeriod)
	local := t - float64(w)*lifePeriod
	if w >= lifeWindows {
		return false, lifeWindows, 1, false
	}
	switch {
	case local < lifeOpenDur:
		return true, w, 1, true
	case local < lifeOpenDur+lifeFlipDur:
		p := (local - lifeOpenDur) / lifeFlipDur
		return false, w, math.Abs(math.Cos(p * math.Pi)), p < 0.5
	case local < lifeOpenDur+lifeFlipDur+lifeClosedDur || w == lifeWindows-1:
		return false, w, 1, false
	default:
		p := (local - lifeOpenDur - lifeFlipDur - lifeClosedDur) / lifeFlipDur
		return false, w, math.Abs(math.Cos(p * math.Pi)), p >= 0.5
	}
}

func (g *game) resetLifeToken() {
	g.life = lifeTokenState{spawnAt: 12 + rand.Intn(14), window: -1}
}

func randomDistinctLetters3() [3]byte {
	var c [3]byte
	for i := 0; i < 3; i++ {
		for {
			ch := byte('A' + rand.Intn(26))
			dup := false
			for j := 0; j < i; j++ {
				if c[j] == ch {
					dup = true
				}
			}
			if !dup {
				c[i] = ch
				break
			}
		}
	}
	return c
}

func (g *game) updateLifeToken() {
	if g.curLv() < 3 {
		return
	}
	lt := &g.life
	if lt.burst > 0 {
		lt.burst--
	}
	if !lt.active && !lt.done && g.seconds >= lt.spawnAt {
		lt.active = true
		lt.x = worldW + 90
		lt.y = 230
		lt.age = 0
		lt.hit = 0
		lt.window = -1
		lt.baseY = 250 + rand.Float64()*60
		lt.depths = make([]int, 8)
		for i := range lt.depths {
			lt.depths[i] = []int{3, 4, 5, 6, lifeDepthFront}[rand.Intn(5)]
		}
		lt.combo = randomDistinctLetters3()
		g.events = append(g.events, "life_appear")
	}
	if !lt.active {
		return
	}
	lt.age += stepSec
	lt.x -= lifeTokenSpeed * stepSec
	// Drift in and out of the scenery: a slow deep dip (down behind hills/rooftops) plus a flutter.
	lt.y = lt.baseY + 85*math.Sin(lt.age*0.9) + 18*math.Sin(lt.age*3.1)
	// Each new open window shows a fresh combo and discards partial progress.
	if open, w, _, _ := lifePhase(lt.age); open && w != lt.window {
		prev := lt.combo
		for lt.combo == prev {
			lt.combo = randomDistinctLetters3()
		}
		lt.window = w
		lt.hit = 0
		g.events = append(g.events, "life_appear")
	}
	if lt.x < -140 {
		lt.active = false
		lt.done = true
	}
}

// tryShootLifeToken consumes ch if it is the next letter of the visible life token's combo.
func (g *game) tryShootLifeToken(ch byte) bool {
	lt := &g.life
	open, _, _, _ := lifePhase(lt.age)
	if !lt.active || !open || lt.x > worldW+20 || lt.hit >= 3 || lt.combo[lt.hit] != ch {
		return false
	}
	lt.hit++
	g.events = append(g.events, "ping_1_"+string(byte('0'+letterScaleDegree(ch))))
	if lt.hit == 3 {
		if g.lives < maxLives {
			g.lives++
		}
		lt.active = false
		lt.done = true
		lt.got = true
		g.triggerCelebrate(54)
		lt.burst = 70
		lt.burstX, lt.burstY = lt.x, lt.y
		g.events = append(g.events, "one_up")
	}
	return true
}

var lifeTokenCanvas *ebiten.Image

func drawHeart(screen *ebiten.Image, cx, cy, r float32, clr color.Color) {
	// Two lobes + a downward triangle.
	vector.DrawFilledCircle(screen, cx-r*0.48, cy-r*0.18, r*0.56, clr, true)
	vector.DrawFilledCircle(screen, cx+r*0.48, cy-r*0.18, r*0.56, clr, true)
	var p vector.Path
	p.MoveTo(cx-r*1.0, cy-r*0.02)
	p.LineTo(cx+r*1.0, cy-r*0.02)
	p.LineTo(cx, cy+r*1.0)
	p.Close()
	vs, is := p.AppendVerticesAndIndicesForFilling(nil, nil)
	cr, cg, cb, ca := clr.RGBA()
	for i := range vs {
		vs[i].ColorR = float32(cr) / 0xffff
		vs[i].ColorG = float32(cg) / 0xffff
		vs[i].ColorB = float32(cb) / 0xffff
		vs[i].ColorA = float32(ca) / 0xffff
	}
	screen.DrawTriangles(vs, is, whitePixel, &ebiten.DrawTrianglesOptions{AntiAlias: true})
}

// lifeDepthFront means the heart is drawn in front of every scenery layer.
const lifeDepthFront = 9

// lifeDepth returns which parallax layer the heart currently floats just in front of. It weaves
// between the far, mid-far, mid, and mid-near layers (3-6) and the open foreground on a slow random
// sequence, so hills, buildings, and trees pass in front of it. Classic 3-layer mode has no stack.
func (g *game) lifeDepth() int {
	lt := &g.life
	if g.classicFlip || len(lt.depths) == 0 || (g.assets != nil && g.assets.artLabel() == "Original") {
		return lifeDepthFront
	}
	idx := int(lt.age/1.3) % len(lt.depths)
	return lt.depths[idx]
}

// lifeDepthScale shrinks and dims the heart the further back it floats.
func lifeDepthScale(depth int) (scale float64, alpha float32) {
	switch depth {
	case 3:
		return 0.62, 0.78
	case 4:
		return 0.70, 0.84
	case 5:
		return 0.80, 0.90
	case 6:
		return 0.90, 0.95
	default:
		return 1.0, 1.0
	}
}

// drawLifeTokenAtDepth is called by the parallax renderer after each layer; it draws the heart if
// that is its current depth, so later layers occlude it.
func (g *game) drawLifeTokenAtDepth(screen *ebiten.Image, depth int, ox, oy float64) {
	if g.life.active && g.lifeDepth() == depth {
		g.drawLifeTokenBody(screen, depth, ox, oy)
	}
}

// drawLifeToken draws the heart when it is in the foreground, plus the +1 LIFE celebration.
func (g *game) drawLifeToken(screen *ebiten.Image, ox, oy float64) {
	lt := &g.life
	if lt.active && g.lifeDepth() == lifeDepthFront {
		g.drawLifeTokenBody(screen, lifeDepthFront, ox, oy)
	}
	if lt.burst > 0 {
		p := 1 - float64(lt.burst)/70.0
		bx, by := float32(lt.burstX+ox), float32(lt.burstY+oy)
		a := uint8(230 * (1 - p))
		vector.StrokeCircle(screen, bx, by, float32(20+110*p), float32(6*(1-p)+1), color.RGBA{255, 90, 120, a}, true)
		vector.StrokeCircle(screen, bx, by, float32(14+70*p), float32(4*(1-p)+1), color.RGBA{255, 240, 120, a}, true)
		face := g.labelFace()
		if g.fonts != nil && g.fonts.subtitle != nil {
			face = g.fonts.subtitle
		}
		drawCenteredText(screen, face, fmt.Sprintf("+1 LIFE!  (%d)", g.lives), float64(bx), float64(by)-30-60*p, color.RGBA{255, 236, 120, a})
	}
}

func (g *game) drawLifeTokenBody(screen *ebiten.Image, depth int, ox, oy float64) {
	lt := &g.life
	t := float64(g.frames) * stepSec
	dsc, dalpha := lifeDepthScale(depth)
	{
		cx, cy := float32(lt.x+ox), float32(lt.y+oy)
		pulse := float32(1+0.06*math.Sin(t*7)) * float32(dsc)
		r := float32(lifeTokenR) * pulse

		// Subtle shimmer only: a faint glow and three small orbiting glints.
		vector.DrawFilledCircle(screen, cx, cy, r*1.5, color.RGBA{255, 250, 210, uint8(34 * dalpha)}, true)
		for i := 0; i < 3; i++ {
			ang := -t*2.4 + float64(i)*2*math.Pi/3
			d := r * 1.45
			vector.DrawFilledCircle(screen, cx+float32(math.Cos(ang))*d, cy+float32(math.Sin(ang))*d, 1.8, color.RGBA{255, 255, 255, uint8(200 * dalpha)}, true)
		}

		// Heart (front) or locked grey back, drawn to a canvas then squashed horizontally to flip.
		open, _, flipScale, front := lifePhase(lt.age)
		if lifeTokenCanvas == nil {
			lifeTokenCanvas = ebiten.NewImage(160, 160)
		}
		lifeTokenCanvas.Clear()
		lc, lr := float32(80), float32(lifeTokenR)
		if front {
			drawHeart(lifeTokenCanvas, lc, lc+2, lr+3, inkColor)
			drawHeart(lifeTokenCanvas, lc, lc+2, lr, color.RGBA{232, 40, 72, 255})
			drawHeart(lifeTokenCanvas, lc-lr*0.08, lc-lr*0.02, lr*0.70, color.RGBA{255, 92, 118, 255})
			vector.DrawFilledCircle(lifeTokenCanvas, lc-lr*0.42, lc-lr*0.36, lr*0.18, color.RGBA{255, 255, 255, 210}, true)
		} else {
			drawHeart(lifeTokenCanvas, lc, lc+2, lr+3, inkColor)
			drawHeart(lifeTokenCanvas, lc, lc+2, lr, color.RGBA{96, 92, 104, 255})
			// Padlock: shackle + body.
			vector.StrokeCircle(lifeTokenCanvas, lc, lc-4, 5, 2, color.RGBA{210, 206, 214, 255}, true)
			vector.DrawFilledRect(lifeTokenCanvas, lc-7, lc-2, 14, 10, color.RGBA{210, 206, 214, 255}, false)
		}
		op := &ebiten.DrawImageOptions{}
		op.Filter = ebiten.FilterLinear
		op.GeoM.Translate(-80, -80)
		op.GeoM.Scale(math.Max(0.04, flipScale)*float64(pulse), float64(pulse))
		op.GeoM.Translate(float64(cx), float64(cy))
		op.ColorScale.ScaleAlpha(dalpha)
		screen.DrawImage(lifeTokenCanvas, op)
		if !open {
			return
		}

		// Small 3-letter combo tag (open windows only): typed letters turn green.
		bw, bh := float32(60)*float32(dsc), float32(22)*float32(dsc)
		bx, by := cx-bw/2, cy-r-bh-8
		vector.DrawFilledRect(screen, bx-2, by-2, bw+4, bh+4, color.RGBA{232, 40, 72, uint8(230 * dalpha)}, false)
		vector.DrawFilledRect(screen, bx, by, bw, bh, color.RGBA{30, 16, 22, uint8(240 * dalpha)}, false)
		face := g.labelFace()
		if depth != lifeDepthFront && g.fonts != nil && g.fonts.hudLabel != nil {
			face = g.fonts.hudLabel
		}
		if g.controls().isMobile() {
			clr := color.RGBA{255, 236, 120, uint8(255 * dalpha)}
			if lt.hit > 0 {
				clr = color.RGBA{112, 236, 128, uint8(255 * dalpha)}
			}
			drawCenteredText(screen, face, "3x", float64(bx+bw/2), float64(by+bh/2), clr)
			return
		}
		for i := 0; i < 3; i++ {
			clr := color.RGBA{255, 236, 120, uint8(255 * dalpha)}
			if i < lt.hit {
				clr = color.RGBA{112, 236, 128, uint8(255 * dalpha)}
			}
			drawCenteredText(screen, face, string(lt.combo[i]), float64(bx+bw*(float32(i)+0.5)/3), float64(by+bh/2), clr)
		}
	}
}
