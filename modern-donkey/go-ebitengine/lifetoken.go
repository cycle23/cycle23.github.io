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
	lifeTokenR     = 42.0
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
}

func (g *game) resetLifeToken() {
	g.life = lifeTokenState{spawnAt: 12 + rand.Intn(14)}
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
		lt.combo = randomDistinctLetters3()
		g.events = append(g.events, "life_appear")
	}
	if !lt.active {
		return
	}
	lt.age += stepSec
	lt.x -= lifeTokenSpeed * stepSec
	lt.y = 230 + 28*math.Sin(lt.age*2.4)
	if lt.x < -140 {
		lt.active = false
		lt.done = true
	}
}

// tryShootLifeToken consumes ch if it is the next letter of the visible life token's combo.
func (g *game) tryShootLifeToken(ch byte) bool {
	lt := &g.life
	if !lt.active || lt.x > worldW+20 || lt.hit >= 3 || lt.combo[lt.hit] != ch {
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
		lt.burst = 70
		lt.burstX, lt.burstY = lt.x, lt.y
		g.events = append(g.events, "one_up")
	}
	return true
}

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

func (g *game) drawLifeToken(screen *ebiten.Image, ox, oy float64) {
	lt := &g.life
	t := float64(g.frames) * stepSec
	if lt.active {
		cx, cy := float32(lt.x+ox), float32(lt.y+oy)
		pulse := float32(1 + 0.08*math.Sin(t*7))
		r := float32(lifeTokenR) * pulse

		// Rotating rainbow halo rings + sparkles: bigger and shinier than gold keys.
		hues := [6]color.RGBA{{255, 80, 80, 150}, {255, 170, 40, 150}, {255, 240, 70, 150}, {90, 230, 110, 150}, {70, 170, 255, 150}, {190, 100, 255, 150}}
		for i := 0; i < 6; i++ {
			ang := t*2.2 + float64(i)*math.Pi/3
			hx := cx + float32(math.Cos(ang))*r*1.45
			hy := cy + float32(math.Sin(ang))*r*1.45
			vector.DrawFilledCircle(screen, hx, hy, r*0.32, hues[i], true)
		}
		vector.DrawFilledCircle(screen, cx, cy, r*1.55, color.RGBA{255, 250, 210, 60}, true)
		vector.StrokeCircle(screen, cx, cy, r*1.25, 3, color.RGBA{255, 255, 255, 170}, true)
		for i := 0; i < 8; i++ {
			ang := -t*3.1 + float64(i)*math.Pi/4
			d := r * (1.75 + 0.25*float32(math.Sin(t*9+float64(i))))
			vector.DrawFilledCircle(screen, cx+float32(math.Cos(ang))*d, cy+float32(math.Sin(ang))*d, 2.6, color.White, true)
		}

		// Heart with ink outline, body, and a glossy highlight.
		drawHeart(screen, cx, cy+3, r+4, inkColor)
		drawHeart(screen, cx, cy+3, r, color.RGBA{232, 40, 72, 255})
		drawHeart(screen, cx-r*0.08, cy-r*0.02, r*0.70, color.RGBA{255, 92, 118, 255})
		vector.DrawFilledCircle(screen, cx-r*0.42, cy-r*0.36, r*0.18, color.RGBA{255, 255, 255, 210}, true)
		drawCenteredText(screen, g.labelFace(), "1UP", float64(cx), float64(cy)+4, color.White)

		// 3-letter combo badge: typed letters turn green.
		bw, bh := float32(108), float32(40)
		bx, by := cx-bw/2, cy-r*1.0-bh-22
		vector.DrawFilledRect(screen, bx-4, by-4, bw+8, bh+8, color.RGBA{255, 255, 255, 230}, false)
		vector.DrawFilledRect(screen, bx-2, by-2, bw+4, bh+4, color.RGBA{232, 40, 72, 255}, false)
		vector.DrawFilledRect(screen, bx, by, bw, bh, color.RGBA{30, 16, 22, 245}, false)
		face := g.labelFace()
		if g.fonts != nil && g.fonts.subtitle != nil {
			face = g.fonts.subtitle
		}
		for i := 0; i < 3; i++ {
			clr := color.Color(color.RGBA{255, 236, 120, 255})
			if i < lt.hit {
				clr = color.RGBA{112, 236, 128, 255}
			}
			drawCenteredText(screen, face, string(lt.combo[i]), float64(bx)+18+float64(i)*36, float64(by+bh/2), clr)
		}
	}

	if lt.burst > 0 {
		p := 1 - float64(lt.burst)/70.0
		bx, by := float32(lt.burstX+ox), float32(lt.burstY+oy)
		a := uint8(230 * (1 - p))
		vector.StrokeCircle(screen, bx, by, float32(30+150*p), float32(8*(1-p)+1), color.RGBA{255, 90, 120, a}, true)
		vector.StrokeCircle(screen, bx, by, float32(20+100*p), float32(6*(1-p)+1), color.RGBA{255, 240, 120, a}, true)
		face := g.labelFace()
		if g.fonts != nil && g.fonts.subtitle != nil {
			face = g.fonts.subtitle
		}
		drawCenteredText(screen, face, fmt.Sprintf("+1 LIFE!  (%d)", g.lives), float64(bx), float64(by)-40-60*p, color.RGBA{255, 236, 120, a})
	}
}
