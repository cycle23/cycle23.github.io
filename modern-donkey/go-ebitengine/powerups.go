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

// Level power-ups: 1-3 times per level a themed orb floats in on a wobbly path. Touching it grants
// a ~5s power that deals with goats instead of letting them hurt you. One power per level theme:
//
//	L1 Folk      HAY-BALE SHIELD   contact: goat bounces off, spinning away up-right
//	L2 Synth     STRING LASER      range:   beam zaps goats ahead, they fizzle out
//	L3 GoldRush  GOLD LASSO        range:   rope snags goats and yanks them into the sky
//	L4 Ragtime   PIANO DROP        range:   a piano falls on goats and flattens them
//	L5 Fiddle    FIDDLE SHOCKWAVE  range:   pulsing rings blast goats back offscreen
//	L6 Polka     YODEL FREEZE      range:   goats freeze into ice blocks and slide away
//	L7 Original  RAINBOW WARP      contact: goats swirl into a rainbow and vanish
//
// While a power is active, any goat contact is also harmless (it triggers the power's effect).

const (
	powerDurTicks   = 450 // 7.5s (normal levels)
	powerDurTicksL7 = 900 // 15s (final level)
	orbR            = 26.0
)

type powerKind int

const (
	powerShield powerKind = iota
	powerLaser
	powerLasso
	powerPiano
	powerShock
	powerFreeze
	powerWarp
	powerL8Dodge // Level 8 dodged/bonked spin-off goats (Goat Pile only; not in powerDefs)
)

type powerDef struct {
	name  string
	rng   float64 // auto-trigger distance ahead of the donkey (0 = contact only)
	core  color.RGBA
	glow  color.RGBA
	sound string
}

var powerDefs = [7]powerDef{
	{"HAY-BALE SHIELD", 0, color.RGBA{132, 196, 92, 255}, color.RGBA{238, 214, 120, 255}, "pw_boing"},
	{"STRING LASER", 520, color.RGBA{236, 72, 196, 255}, color.RGBA{120, 236, 255, 255}, "pw_zap"},
	{"GOLD LASSO", 380, color.RGBA{224, 168, 52, 255}, color.RGBA{255, 232, 140, 255}, "pw_lasso"},
	{"PIANO DROP", 430, color.RGBA{196, 44, 52, 255}, color.RGBA{250, 244, 228, 255}, "pw_crash"},
	{"FIDDLE SHOCKWAVE", 300, color.RGBA{214, 112, 40, 255}, color.RGBA{255, 200, 120, 255}, "pw_boing"},
	{"YODEL FREEZE", 360, color.RGBA{92, 176, 236, 255}, color.RGBA{230, 248, 255, 255}, "pw_freeze"},
	{"RAINBOW WARP", 0, color.RGBA{170, 90, 236, 255}, color.RGBA{255, 236, 90, 255}, "pw_zap"},
}

type powerOrb struct {
	active  bool
	x, y    float64
	baseY   float64
	anchorX float64
	age     float64
	phase   float64
}

// Orb flight: drops in from the sky near the donkey, hovers around him drifting left/right and
// bobbing between jumpable height and just out of reach, then floats away upward.
const (
	orbDescendSec = 1.1
	orbHoverSec   = 6.5
	orbHoverY     = 330.0 // bob centre; donkey jump reaches roughly y>=300
	orbBobAmp     = 80.0  // -> 250 (too high) .. 410 (easy)
)

type goatFx struct {
	kind   powerKind
	x, y   float64
	vx, vy float64
	rot    float64
	t      int // ticks since effect began
	frame  int
}

type powerState struct {
	orbTimes    []int
	nextOrb     int
	orb         powerOrb
	extraOrbs   []powerOrb
	kind        powerKind
	ticks    int
	fx       []goatFx
	gotFlash int
	// Round stats for the tally.
	orbsSeen    int
	orbsCaught  int
	goatsBeaten int
	classicCd   int // cooldown ticks between bonus orbs in L7 classic mode
}

func (g *game) levelPower() powerKind {
	return powerKind(g.curLv() - 1)
}

func (g *game) resetPowers() {
	dur := g.levelDuration()
	n := 1 + rand.Intn(3)
	times := make([]int, 0, n)
	for tries := 0; len(times) < n && tries < 50; tries++ {
		t := 5 + rand.Intn(dur-9) // [5, dur-5)
		ok := true
		for _, o := range times {
			if absInt(o-t) < 6 {
				ok = false
				break
			}
		}
		if ok {
			times = append(times, t)
		}
	}
	sort.Ints(times)
	g.pw = powerState{orbTimes: times, kind: g.levelPower()}
}

func absInt(v int) int {
	if v < 0 {
		return -v
	}
	return v
}

func (g *game) powerDuration() int {
	if g.isFinalLevel() {
		return powerDurTicksL7
	}
	return powerDurTicks
}

func (g *game) powerActive() bool { return g.pw.ticks > 0 }

func (g *game) spawnPowerOrb() {
	g.pw.orb = powerOrb{
		active:  true,
		anchorX: pinkieBaseX + 60 + rand.Float64()*120,
		baseY:   orbHoverY + (rand.Float64()-0.5)*30,
		phase:   rand.Float64() * 2 * math.Pi,
	}
	g.pw.orb.x = g.pw.orb.anchorX + 120
	g.pw.orb.y = -50
	g.pw.orbsSeen++
	g.events = append(g.events, "life_appear")
}

// orbPos computes the orb position at a given age.
func (o *powerOrb) pos() (x, y float64, gone bool) {
	a := o.age
	// Hover pattern: wide left/right sweep across the donkey plus a lazy figure-8 bob.
	hx := o.anchorX + 150*math.Sin(0.75*a+o.phase) + 30*math.Sin(2.3*a+o.phase*1.7)
	hy := o.baseY + orbBobAmp*math.Sin(1.15*a+o.phase*0.6) + 18*math.Sin(3.4*a+o.phase)
	switch {
	case a < orbDescendSec:
		// Ease down out of the sky into the hover pattern.
		p := a / orbDescendSec
		e := 1 - (1-p)*(1-p)
		return hx + 120*(1-e), -50 + (hy+50)*e, false
	case a < orbDescendSec+orbHoverSec:
		return hx, hy, false
	default:
		// Drift up and away.
		up := (a - orbDescendSec - orbHoverSec) * 320
		return hx, hy - up, hy-up < -60
	}
}

// catchOrbIfTouching grants the level power if the donkey overlaps the orb.
func (g *game) catchOrbIfTouching() bool {
	o := &g.pw.orb
	px, py := g.pinkiePos()
	if !o.active || !intersectsAABB(o.x, o.y, hitbox{w: orbR * 2, h: orbR * 2}, px, py, donkeyBox) {
		return false
	}
	o.active = false
	g.pw.kind = g.levelPower()
	g.pw.ticks = g.powerDuration()
	g.pw.gotFlash = 40
	g.pw.orbsCaught++
	g.triggerCelebrate(48)
	g.events = append(g.events, "power_up")
	return true
}

func (g *game) updatePowers() {
	pw := &g.pw
	if pw.gotFlash > 0 {
		pw.gotFlash--
	}
	if !pw.orb.active && pw.nextOrb < len(pw.orbTimes) && g.seconds >= pw.orbTimes[pw.nextOrb] {
		pw.nextOrb++
		g.spawnPowerOrb()
	}
	// In L7 classic (flipped) mode only, keep 3 orbs bobbing in and out simultaneously.
	if g.isFinalLevel() && g.classicFlip {
		activeCount := 0
		if pw.orb.active {
			activeCount++
		}
		for _, eo := range pw.extraOrbs {
			if eo.active {
				activeCount++
			}
		}
		if activeCount < 3 {
			pw.classicCd++
			if pw.classicCd >= 55 {
				pw.classicCd = 0
				if !pw.orb.active {
					g.spawnPowerOrb()
				} else {
					eo := powerOrb{
						active:  true,
						anchorX: pinkieBaseX + 40 + rand.Float64()*180,
						baseY:   orbHoverY + (rand.Float64()-0.5)*50,
						phase:   rand.Float64() * 2 * math.Pi,
					}
					eo.x = eo.anchorX + 120
					eo.y = -50
					pw.extraOrbs = append(pw.extraOrbs, eo)
					pw.orbsSeen++
				}
			}
		} else {
			pw.classicCd = 0
		}
	}
	px, py := g.pinkiePos()
	if o := &pw.orb; o.active {
		o.age += stepSec
		x, y, gone := o.pos()
		o.x, o.y = x, y
		if gone {
			o.active = false
		} else {
			g.catchOrbIfTouching()
		}
	}
	keptOrbs := pw.extraOrbs[:0]
	for i := range pw.extraOrbs {
		eo := &pw.extraOrbs[i]
		if !eo.active {
			continue
		}
		eo.age += stepSec
		x, y, gone := eo.pos()
		eo.x, eo.y = x, y
		if gone {
			continue
		}
		if intersectsAABB(eo.x, eo.y, hitbox{w: orbR * 2, h: orbR * 2}, px, py, donkeyBox) {
			pw.kind = g.levelPower()
			pw.ticks = g.powerDuration()
			pw.gotFlash = 40
			pw.orbsCaught++
			g.triggerCelebrate(48)
			g.events = append(g.events, "power_up")
			continue
		}
		keptOrbs = append(keptOrbs, *eo)
	}
	pw.extraOrbs = keptOrbs

	if pw.ticks > 0 {
		pw.ticks--
		if rng := powerDefs[pw.kind].rng; rng > 0 || (g.isFinalLevel() && g.classicFlip) {
			lo := 20.0
			if g.isFinalLevel() && g.classicFlip {
				rng = math.Max(rng, 420)
				lo = -80.0
			}
			if d := g.hater.x - px; d > lo && d < rng {
				g.defeatGoat(-1)
			}
			for i := len(g.extraGoats) - 1; i >= 0; i-- {
				if d := g.extraGoats[i].x - px; d > lo && d < rng {
					g.defeatGoat(i)
				}
			}
		}
	}

	kept := pw.fx[:0]
	for _, f := range pw.fx {
		f.t++
		switch f.kind {
		case powerShield, powerLasso, powerShock, powerFreeze:
			f.x += f.vx * stepSec
			f.y += f.vy * stepSec
			if f.kind != powerFreeze {
				f.vy += 900 * stepSec
			}
			f.rot += 6 * stepSec * sign(f.vx)
		}
		if f.t < 90 && f.x > -200 && f.x < worldW+300 && f.y > -300 {
			kept = append(kept, f)
		}
	}
	pw.fx = kept
}

func sign(v float64) float64 {
	if v < 0 {
		return -1
	}
	return 1
}

// defeatGoat removes a goat with the active power's effect. idx -1 = main goat.
func (g *game) defeatGoat(idx int) {
	var x, y float64
	if idx < 0 {
		x, y = g.hater.x, g.hater.y
	} else {
		x, y = g.extraGoats[idx].x, g.extraGoats[idx].y
	}
	kind := g.pw.kind
	f := goatFx{kind: kind, x: x, y: y, frame: g.frames}
	switch kind {
	case powerShield:
		f.vx, f.vy = 520, -620
	case powerLasso:
		f.vx, f.vy = -120, -980
	case powerShock:
		f.vx, f.vy = 1100, -260
	case powerFreeze:
		f.vx = 700
	}
	g.pw.fx = append(g.pw.fx, f)
	g.pw.goatsBeaten++
	g.run.beatenGoats = append(g.run.beatenGoats, kind)
	if g.isFinalLevel() {
		g.roundGoatPts++
	} else {
		g.roundGoatPts += 25
	}
	if g.isFinalLevel() {
		if idx >= 0 && idx < len(g.extraGoats) && g.extraGoats[idx].midi > 0 && g.classicFlip && g.sound != nil && g.sound.quartet != nil {
			eg := g.extraGoats[idx]
			g.sound.quartet.playNote(eg.ch, eg.midi, eg.vel, eg.dur)
		} else {
			deg := int(math.Max(0, math.Min(23, math.Round((637-y)/20.0))))
			g.events = append(g.events, fmt.Sprintf("symph_%02d", deg))
		}
	} else {
		if g.isFinalLevel() && !g.classicFlip {
			g.events = append(g.events, "pw_swirl_mid")
		}
		g.events = append(g.events, powerDefs[kind].sound)
	}

	if idx < 0 {
		g.hater = newHater(g.factor)
		g.hater.x = g.fairGoatX(1600+g.goatSpeed()*g.respawnDelaySec(), -1)
		g.goatMode = goatNormal
		g.goatTimer = 0
		g.goatTriggered = false
	} else {
		g.extraGoats = append(g.extraGoats[:idx], g.extraGoats[idx+1:]...)
	}
}

// ---------- drawing ----------

func (g *game) drawPowerSymbol(screen *ebiten.Image, kind powerKind, cx, cy, r float32) {
	ink := color.RGBA{30, 24, 20, 255}
	wh := color.RGBA{255, 255, 255, 235}
	switch kind {
	case powerShield: // shield crest
		var p vector.Path
		p.MoveTo(cx-r*0.55, cy-r*0.55)
		p.LineTo(cx+r*0.55, cy-r*0.55)
		p.LineTo(cx+r*0.50, cy+r*0.05)
		p.LineTo(cx, cy+r*0.62)
		p.LineTo(cx-r*0.50, cy+r*0.05)
		p.Close()
		fillPath(screen, &p, wh)
		vector.StrokeLine(screen, cx, cy-r*0.45, cx, cy+r*0.45, 2, ink, true)
		vector.StrokeLine(screen, cx-r*0.40, cy-r*0.12, cx+r*0.40, cy-r*0.12, 2, ink, true)
	case powerLaser: // lightning bolt
		var p vector.Path
		p.MoveTo(cx+r*0.15, cy-r*0.65)
		p.LineTo(cx-r*0.38, cy+r*0.08)
		p.LineTo(cx-r*0.02, cy+r*0.08)
		p.LineTo(cx-r*0.18, cy+r*0.65)
		p.LineTo(cx+r*0.40, cy-r*0.10)
		p.LineTo(cx+r*0.04, cy-r*0.10)
		p.Close()
		fillPath(screen, &p, wh)
	case powerLasso: // rope loop + tail
		vector.StrokeCircle(screen, cx, cy-r*0.12, r*0.38, 3, wh, true)
		vector.StrokeLine(screen, cx+r*0.25, cy+r*0.18, cx+r*0.55, cy+r*0.60, 3, wh, true)
	case powerPiano: // piano keys
		w, h := r*1.1, r*0.75
		x0, y0 := cx-w/2, cy-h/2
		vector.DrawFilledRect(screen, x0, y0, w, h, wh, false)
		for i := 1; i < 5; i++ {
			kx := x0 + w*float32(i)/5
			vector.StrokeLine(screen, kx, y0, kx, y0+h, 1.2, ink, true)
		}
		for _, i := range []int{1, 2, 4} {
			kx := x0 + w*float32(i)/5 - w*0.06
			vector.DrawFilledRect(screen, kx, y0, w*0.12, h*0.55, ink, false)
		}
	case powerShock: // concentric sound arcs
		for i := 1; i <= 3; i++ {
			vector.StrokeCircle(screen, cx-r*0.35, cy, r*0.22*float32(i), 2.2, wh, true)
		}
		vector.DrawFilledCircle(screen, cx-r*0.35, cy, r*0.12, wh, true)
	case powerFreeze: // snowflake
		for i := 0; i < 3; i++ {
			a := float64(i) * math.Pi / 3
			dx, dy := float32(math.Cos(a))*r*0.6, float32(math.Sin(a))*r*0.6
			vector.StrokeLine(screen, cx-dx, cy-dy, cx+dx, cy+dy, 2.4, wh, true)
		}
		vector.DrawFilledCircle(screen, cx, cy, r*0.12, wh, true)
	case powerWarp: // spiral
		prevX, prevY := cx, cy
		for i := 1; i <= 40; i++ {
			a := float64(i) * 0.42
			rr := r * 0.62 * float32(i) / 40
			nx := cx + float32(math.Cos(a))*rr
			ny := cy + float32(math.Sin(a))*rr
			vector.StrokeLine(screen, prevX, prevY, nx, ny, 2.2, wh, true)
			prevX, prevY = nx, ny
		}
	}
}

func fillPath(screen *ebiten.Image, p *vector.Path, clr color.Color) {
	r, g, b, a := clr.RGBA()
	vs, is := p.AppendVerticesAndIndicesForFilling(nil, nil)
	rf := float32(r) / 65535.0
	gf := float32(g) / 65535.0
	bf := float32(b) / 65535.0
	af := float32(a) / 65535.0
	for i := range vs {
		vs[i].ColorR = rf
		vs[i].ColorG = gf
		vs[i].ColorB = bf
		vs[i].ColorA = af
	}
	screen.DrawTriangles(vs, is, whitePixel, &ebiten.DrawTrianglesOptions{AntiAlias: true})
}

func (g *game) drawPowerOrbAndFx(screen *ebiten.Image, ox, oy float64) {
	t := float64(g.frames) * stepSec
	if o := g.pw.orb; o.active {
		g.drawSinglePowerOrb(screen, o, ox, oy, t)
	}
	for _, eo := range g.pw.extraOrbs {
		if eo.active {
			g.drawSinglePowerOrb(screen, eo, ox, oy, t)
		}
	}
	g.drawPowerFx(screen, ox, oy)
}

func (g *game) drawSinglePowerOrb(screen *ebiten.Image, o powerOrb, ox, oy, t float64) {
	def := powerDefs[g.levelPower()]
	cx, cy := float32(o.x+ox), float32(o.y+oy)
	pulse := float32(1 + 0.10*math.Sin(t*6+o.phase))
	r := float32(orbR) * pulse
	glow := def.glow
	glow.A = 70
	vector.DrawFilledCircle(screen, cx, cy, r*1.9, glow, true)
	for i := 0; i < 5; i++ {
		a := t*2.6 + float64(i)*2*math.Pi/5 + o.phase
		sx := cx + float32(math.Cos(a))*r*1.5
		sy := cy + float32(math.Sin(a))*r*1.5
		vector.DrawFilledCircle(screen, sx, sy, 2.8, color.White, true)
	}
	vector.DrawFilledCircle(screen, cx, cy, r+3, inkColor, true)
	vector.DrawFilledCircle(screen, cx, cy, r, def.core, true)
	vector.DrawFilledCircle(screen, cx-r*0.10, cy-r*0.10, r*0.78, color.RGBA{255, 255, 255, 40}, true)
	g.drawPowerSymbol(screen, g.levelPower(), cx, cy, r)
	vector.DrawFilledCircle(screen, cx-r*0.42, cy-r*0.45, r*0.16, color.RGBA{255, 255, 255, 220}, true)
}

func (g *game) drawPowerFx(screen *ebiten.Image, ox, oy float64) {
	px, py := g.pinkiePos()
	for _, f := range g.pw.fx {
		p := float64(f.t) / 90.0
		x, y := f.x+ox, f.y+oy
		alpha := float32(math.Max(0, 1-p*1.1))
		sx, sy, rot := 1.0, 1.0, f.rot
		var tint [3]float32 = [3]float32{1, 1, 1}
		switch f.kind {
		case powerLaser:
			if f.t < 10 {
				vector.StrokeLine(screen, float32(px+40+ox), float32(py-10+oy), float32(x), float32(y), 7, color.RGBA{120, 236, 255, 220}, true)
				vector.StrokeLine(screen, float32(px+40+ox), float32(py-10+oy), float32(x), float32(y), 3, color.White, true)
			}
			s := math.Max(0.05, 1-p*2.2)
			sx, sy = s, s
			tint = [3]float32{0.7, 1.6, 2.0}
			for i := 0; i < 6; i++ {
				a := float64(i)*math.Pi/3 + p*4
				d := 20 + 60*p
				vector.DrawFilledCircle(screen, float32(x+math.Cos(a)*d), float32(y+math.Sin(a)*d), 3, color.RGBA{236, 72, 196, uint8(200 * alpha)}, true)
			}
		case powerLasso:
			if f.t < 30 {
				vector.StrokeLine(screen, float32(px+20+ox), float32(py-40+oy), float32(x), float32(y-20), 3, color.RGBA{196, 146, 72, 255}, true)
			}
			vector.StrokeCircle(screen, float32(x), float32(y-6), 34, 3, color.RGBA{196, 146, 72, uint8(255 * alpha)}, true)
		case powerPiano:
			drop := math.Min(1, float64(f.t)/12.0)
			pyTop := -120 + (y-60+120)*drop
			vector.DrawFilledRect(screen, float32(x-60), float32(pyTop), 120, 70, color.RGBA{30, 22, 18, uint8(255 * alpha)}, false)
			vector.DrawFilledRect(screen, float32(x-54), float32(pyTop+44), 108, 18, color.RGBA{250, 244, 228, uint8(255 * alpha)}, false)
			if drop >= 1 {
				sy, sx = 0.25, 1.35
				rot = 0
				y += 26
			}
		case powerShock:
			rr := float32(30 + 160*p)
			vector.StrokeCircle(screen, float32(x), float32(y), rr, 4*(1-float32(p))+1, color.RGBA{255, 200, 120, uint8(220 * alpha)}, true)
		case powerFreeze:
			tint = [3]float32{0.6, 0.9, 1.6}
			vector.DrawFilledRect(screen, float32(x-52), float32(y-46), 104, 92, color.RGBA{200, 236, 255, uint8(120 * alpha)}, false)
			vector.StrokeRect(screen, float32(x-52), float32(y-46), 104, 92, 2, color.RGBA{255, 255, 255, uint8(220 * alpha)}, false)
		case powerWarp:
			s := math.Max(0.02, 1-p*1.6)
			sx, sy = s, s
			rot = p * 14
			for i := 0; i < 7; i++ {
				a := float64(i)*2*math.Pi/7 + p*9
				d := 50 * (1 - p)
				hue := [7]color.RGBA{{255, 80, 80, 0}, {255, 170, 40, 0}, {255, 240, 70, 0}, {90, 230, 110, 0}, {70, 170, 255, 0}, {120, 90, 255, 0}, {200, 100, 255, 0}}[i]
				hue.A = uint8(220 * alpha)
				vector.DrawFilledCircle(screen, float32(x+math.Cos(a)*d), float32(y+math.Sin(a)*d), 6, hue, true)
			}
		case powerShield:
			vector.StrokeCircle(screen, float32(x), float32(y), float32(20+40*p), 3, color.RGBA{238, 214, 120, uint8(200 * alpha)}, true)
		}
		if g.assets != nil && g.assets.hater != nil {
			op := &ebiten.DrawImageOptions{}
			op.Filter = ebiten.FilterLinear
			op.GeoM.Translate(-48, -36)
			op.GeoM.Scale(sx, sy)
			op.GeoM.Rotate(rot)
			op.GeoM.Translate(x, y)
			op.ColorScale.Scale(tint[0]*alpha, tint[1]*alpha, tint[2]*alpha, alpha)
			screen.DrawImage(g.assets.haterFrame(f.frame), op)
		}
	}
}

// drawTallyBonuses shows power-up and 1UP results inside the tally header ribbon: the 1UP heart on
// the left (red = earned, grey = missed, absent if it never appeared), and one orb per power-up
// that appeared on the right (bright = caught, dim = missed) with the number of goats it handled.
func (g *game) drawTallyBonuses(screen *ebiten.Image, ribbonX0, ribbonX1, ribbonCY float32) {
	face := g.hudLabelFace()
	lc := ribbonX0 + 48
	if g.life.spawnAt > 0 && (g.life.active || g.life.done) {
		clr := color.RGBA{96, 92, 104, 255}
		label := "1UP MISSED"
		if g.life.got {
			clr = color.RGBA{232, 40, 72, 255}
			label = "1UP GOT!"
		}
		drawHeart(screen, lc, ribbonCY-6, 15, inkColor)
		drawHeart(screen, lc, ribbonCY-6, 13, clr)
		if g.life.got {
			vector.DrawFilledCircle(screen, lc-5, ribbonCY-10, 2.5, color.RGBA{255, 255, 255, 220}, true)
		}
		lx := float64(lc)
		if face != nil {
			w, _ := text.Measure(label, face, 0)
			lx = math.Max(lx, float64(ribbonX0)+8+w/2)
		}
		drawCenteredText(screen, face, label, lx, float64(ribbonCY)+19, creamColor)
	}

	n := g.pw.orbsSeen
	if n == 0 {
		return
	}
	def := powerDefs[g.levelPower()]
	right := ribbonX1 - 24
	if n > 4 {
		// Collapse large orb counts into one neat circle + caught/seen label so it never bleeds across the header.
		cx, cy := right-36, ribbonCY-6
		vector.DrawFilledCircle(screen, cx, cy, 14, inkColor, true)
		if g.pw.orbsCaught > 0 {
			vector.DrawFilledCircle(screen, cx, cy, 12, def.core, true)
			g.drawPowerSymbol(screen, g.levelPower(), cx, cy, 12)
		} else {
			vector.DrawFilledCircle(screen, cx, cy, 12, color.RGBA{72, 68, 82, 255}, true)
		}
		drawCenteredText(screen, face, fmt.Sprintf("%d/%d", g.pw.orbsCaught, n), float64(cx+28), float64(cy), creamColor)
		return
	}
	const step = 34
	for i := 0; i < n; i++ {
		cx := right - float32(n-1-i)*step
		cy := ribbonCY - 6
		caught := i < g.pw.orbsCaught
		vector.DrawFilledCircle(screen, cx, cy, 14, inkColor, true)
		if caught {
			vector.DrawFilledCircle(screen, cx, cy, 12, def.core, true)
			g.drawPowerSymbol(screen, g.levelPower(), cx, cy, 12)
		} else {
			vector.DrawFilledCircle(screen, cx, cy, 12, color.RGBA{70, 70, 76, 255}, true)
			vector.StrokeCircle(screen, cx, cy, 12, 1.5, color.RGBA{150, 150, 156, 255}, true)
		}
	}
	label := "POWER MISSED"
	if g.pw.orbsCaught > 0 {
		label = fmt.Sprintf("POWER %d/%d · %d GOATS", g.pw.orbsCaught, n, g.pw.goatsBeaten)
	}
	// Keep the label inside the ribbon: centre under the orbs, then clamp to the right edge.
	lx := float64(right - float32(n-1)*step/2)
	if face != nil {
		w, _ := text.Measure(label, face, 0)
		lx = math.Min(lx, float64(ribbonX1)-8-w/2)
	}
	drawCenteredText(screen, face, label, lx, float64(ribbonCY)+19, def.glow)
}

// drawPowerAura renders the active power around the donkey plus a countdown bar.
func (g *game) drawPowerAura(screen *ebiten.Image, ox, oy float64) {
	pw := g.pw
	if pw.ticks <= 0 && pw.gotFlash <= 0 {
		return
	}
	px, py := g.pinkiePos()
	cx, cy := float32(px+ox), float32(py+oy)
	t := float64(g.frames) * stepSec
	def := powerDefs[pw.kind]
	// Blink during the final second as a warning.
	if pw.ticks > 0 && pw.ticks < 60 && (pw.ticks/6)%2 == 0 {
		return
	}
	if pw.gotFlash > 0 {
		p := 1 - float64(pw.gotFlash)/40
		vector.StrokeCircle(screen, cx, cy, float32(30+140*p), float32(6*(1-p)+1), def.glow, true)
	}
	if pw.ticks <= 0 {
		return
	}
	switch pw.kind {
	case powerShield:
		vector.DrawFilledCircle(screen, cx, cy-4, 62, color.RGBA{238, 214, 120, 50}, true)
		vector.StrokeCircle(screen, cx, cy-4, 62, 4, color.RGBA{238, 214, 120, 200}, true)
	case powerLaser:
		vector.DrawFilledCircle(screen, cx+44, cy-12, 9+3*float32(math.Sin(t*20)), color.RGBA{120, 236, 255, 220}, true)
	case powerLasso:
		a := t * 9
		vector.StrokeCircle(screen, cx+float32(math.Cos(a))*8, cy-78, 26, 3, color.RGBA{196, 146, 72, 255}, true)
	case powerPiano:
		vector.DrawFilledRect(screen, cx-22, cy-104, 44, 14, color.RGBA{30, 22, 18, 220}, false)
		vector.DrawFilledRect(screen, cx-19, cy-96, 38, 5, color.RGBA{250, 244, 228, 255}, false)
	case powerShock:
		for i := 0; i < 2; i++ {
			p := math.Mod(t*1.6+float64(i)*0.5, 1)
			vector.StrokeCircle(screen, cx, cy, float32(40+120*p), 3, color.RGBA{255, 200, 120, uint8(200 * (1 - p))}, true)
		}
	case powerFreeze:
		for i := 0; i < 8; i++ {
			a := t*1.5 + float64(i)*math.Pi/4
			vector.DrawFilledCircle(screen, cx+float32(math.Cos(a))*58, cy+float32(math.Sin(a))*48, 3, color.RGBA{230, 248, 255, 230}, true)
		}
	case powerWarp:
		hues := [6]color.RGBA{{255, 80, 80, 150}, {255, 170, 40, 150}, {255, 240, 70, 150}, {90, 230, 110, 150}, {70, 170, 255, 150}, {190, 100, 255, 150}}
		for i := 0; i < 6; i++ {
			a := t*3 + float64(i)*math.Pi/3
			vector.DrawFilledCircle(screen, cx+float32(math.Cos(a))*56, cy+float32(math.Sin(a))*50, 8, hues[i], true)
		}
	}
	// Countdown bar + name above the donkey's clock.
	frac := float32(pw.ticks) / float32(g.powerDuration())
	if frac > 1 {
		frac = 1
	}
	bw := float32(120)
	bx, by := cx-bw/2, cy-150
	vector.DrawFilledRect(screen, bx-2, by-2, bw+4, 12, inkColor, false)
	vector.DrawFilledRect(screen, bx, by, bw*frac, 8, def.core, false)
	drawCenteredText(screen, g.hudLabelFace(), def.name, float64(cx), float64(by)-12, def.glow)
}

func (g *game) hudLabelFace() *text.GoTextFace {
	if g.fonts == nil {
		return nil
	}
	return g.fonts.hudLabel
}
