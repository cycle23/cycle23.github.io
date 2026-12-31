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
	"modern-donkey/chamber"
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
	{"HAY-BALE SHIELD", 0, color.RGBA{132, 196, 92, 255}, color.RGBA{238, 214, 120, 255}, "pw_shield"},
	{"STRING LASER", 520, color.RGBA{236, 72, 196, 255}, color.RGBA{120, 236, 255, 255}, "pw_zap"},
	{"GOLD LASSO", 380, color.RGBA{224, 168, 52, 255}, color.RGBA{255, 232, 140, 255}, "pw_lasso"},
	{"PIANO DROP", 430, color.RGBA{196, 44, 52, 255}, color.RGBA{250, 244, 228, 255}, "pw_crash"},
	{"FIDDLE SHOCKWAVE", 300, color.RGBA{214, 112, 40, 255}, color.RGBA{255, 200, 120, 255}, "pw_shock"},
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
	orbTimes  []int
	nextOrb   int
	orb       powerOrb
	extraOrbs []powerOrb
	kind      powerKind
	ticks     int
	fx        []goatFx
	gotFlash  int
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
		anchorX: pinkieBaseX + 30 + rand.Float64()*80,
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
	hx := o.anchorX + 150*math.Sin(1.05*a+o.phase) + 30*math.Sin(2.3*a+o.phase*1.7)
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
	if g.pw.kind == powerFreeze {
		g.events = append(g.events, "power_up_yodel")
	} else {
		g.events = append(g.events, "power_up")
	}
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
			if pw.kind == powerFreeze {
				g.events = append(g.events, "power_up_yodel")
			} else {
				g.events = append(g.events, "power_up")
			}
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
			if !(g.isFinalLevel() && g.classicFlip) {
				if d := g.hater.x - px; d > lo && d < rng {
					g.defeatGoat(-1)
				}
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
		case powerPiano:
			if f.t == 12 {
				g.shakeTicks = 8
			}
		case powerShield, powerShock, powerFreeze:
			f.x += f.vx * stepSec
			f.y += f.vy * stepSec
			if f.kind != powerFreeze {
				f.vy += 900 * stepSec
			}
			f.rot += 6 * stepSec * sign(f.vx)
		case powerLasso:
			// Hold goat on the ground for 10 ticks while whip-rope throws and cinches, then yank skyward!
			if f.t == 10 {
				f.vx, f.vy = -140, -1040
			} else if f.t > 10 {
				f.x += f.vx * stepSec
				f.y += f.vy * stepSec
				f.vy += 900 * stepSec
				f.rot += 6.5 * stepSec * sign(f.vx)
			}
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
	g.defeatGoatWithKind(idx, g.pw.kind)
}

// defeatGoatWithKind removes a goat using the specified power visual/sound kind. idx -1 = main goat.
func (g *game) defeatGoatWithKind(idx int, kind powerKind) {
	var x, y float64
	if idx < 0 {
		x, y = g.hater.x, g.hater.y
	} else {
		x, y = g.extraGoats[idx].x, g.extraGoats[idx].y
	}
	f := goatFx{kind: kind, x: x, y: y, frame: g.frames}
	switch kind {
	case powerShield:
		f.vx, f.vy = 520, -620
	case powerLasso:
		// Starts anchored until t=10 when the cinched rope yanks the goat upward.
		f.vx, f.vy = 0, 0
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
		var recInst chamber.InstrumentID
		var recMidi, recVel int32
		var recDur int
		if idx >= 0 && idx < len(g.extraGoats) && g.extraGoats[idx].midi > 0 && g.classicFlip && g.sound != nil && g.sound.quartet != nil {
			eg := g.extraGoats[idx]
			g.sound.quartet.playNote(eg.ch, eg.midi, eg.vel, eg.dur)
			switch eg.ch {
			case 1:
				recInst = chamber.InstViola
			case 2:
				recInst = chamber.InstCello
			case 3:
				recInst = chamber.InstContrabass
			case 4:
				recInst = chamber.InstPizzicato
			default:
				recInst = chamber.InstViolin
			}
			recMidi, recVel, recDur = eg.midi, eg.vel, eg.dur
		} else {
			deg := int(math.Max(0, math.Min(23, math.Round((637-y)/20.0))))
			g.events = append(g.events, fmt.Sprintf("symph_%02d", deg))
			switch {
			case deg <= 5:
				recInst, recMidi = chamber.InstContrabass, int32(28+deg*2)
			case deg <= 11:
				recInst, recMidi = chamber.InstCello, int32(48+(deg-6)*2)
			case deg <= 17:
				recInst, recMidi = chamber.InstViola, int32(57+(deg-12)*2)
			default:
				recInst, recMidi = chamber.InstViolin, int32(64+(deg-18)*2)
			}
			recVel, recDur = 114, 36
		}
		if len(g.levelComps[0].Events) == 0 {
			g.l7CompStartFrame = g.frames
			g.levelComps[0].Title = "Level 7 · Classic Quartet"
		}
		relTick := g.frames - g.l7CompStartFrame
		if relTick < 0 {
			relTick = 0
		}
		g.levelComps[0].Events = append(g.levelComps[0].Events, chamber.RecordedEvent{
			Tick: relTick, Inst: recInst, Midi: recMidi, Vel: recVel, DurTicks: recDur,
		})
		if endTick := relTick + recDur; endTick > g.levelComps[0].TotalTicks {
			g.levelComps[0].TotalTicks = endTick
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
	screen.DrawTriangles(vs, is, whitePixel, &ebiten.DrawTrianglesOptions{AntiAlias: vecAA()})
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
		tint := [3]float32{1, 1, 1}
		switch f.kind {
		case powerLaser:
			sx, sy, tint = drawLaserFx(screen, f, px, py, ox, oy, x, y, p, alpha)
		case powerLasso:
			drawLassoFx(screen, f, px, py, ox, oy, x, y, alpha)
		case powerPiano:
			g.drawPianoFx(screen, f, x, y, alpha)
			continue
		case powerShock:
			drawShockFx(screen, f, px, py, ox, oy, x, y, p, alpha)
		case powerFreeze:
			g.drawFreezeFx(screen, f, px, py, ox, oy, x, y, alpha)
			continue
		case powerWarp:
			sx, sy, rot = drawWarpFx(screen, f, x, y, p, alpha)
		case powerShield:
			drawShieldFx(screen, f, x, y, p, alpha)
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

func drawLaserFx(screen *ebiten.Image, f goatFx, px, py, ox, oy, x, y, p float64, alpha float32) (sx, sy float64, tint [3]float32) {
	sx, sy = 1.0, 1.0
	tint = [3]float32{1, 1, 1}
	mx, my := float32(px+42+ox), float32(py-10+oy)
	gx, gy := float32(x), float32(y)
	dx, dy := gx-mx, gy-my
	dist := float32(math.Hypot(float64(dx), float64(dy)))
	if dist < 1 {
		dist = 1
	}
	nx, ny := -dy/dist, dx/dist
	// 1. Multi-layer plasma beam + muzzle flash + counter-rotating helical ribbons (f.t < 18)
	if f.t < 18 {
		ba := float32(1.0)
		if f.t >= 10 {
			ba = float32(18-f.t) / 8.0
		}
		// Muzzle star + expanding cyan ring at Donkey
		ringR := float32(10 + f.t*2)
		vector.StrokeCircle(screen, mx, my, ringR, 2.5*ba+0.5, color.RGBA{120, 236, 255, uint8(190 * ba)}, true)
		vector.DrawFilledCircle(screen, mx, my, 12*ba+4, color.RGBA{255, 255, 255, uint8(230 * ba)}, true)
		for k := 0; k < 4; k++ {
			ang := float64(k)*math.Pi/4 + float64(f.t)*0.35
			rl := float32(18 + 8*math.Sin(float64(f.t)*0.9))
			vector.StrokeLine(screen, mx-float32(math.Cos(ang))*rl, my-float32(math.Sin(ang))*rl, mx+float32(math.Cos(ang))*rl, my+float32(math.Sin(ang))*rl, 2.5*ba, color.RGBA{255, 240, 120, uint8(220 * ba)}, true)
		}
		// Outer magenta glow, mid electric cyan beam
		vector.StrokeLine(screen, mx, my, gx, gy, 18*ba+2, color.RGBA{236, 72, 196, uint8(115 * ba)}, true)
		vector.StrokeLine(screen, mx, my, gx, gy, 9*ba+1, color.RGBA{120, 236, 255, uint8(220 * ba)}, true)
		// Jagged crackling white-hot core
		const segs = 12
		px0, py0 := mx, my
		for sIdx := 1; sIdx <= segs; sIdx++ {
			u := float32(sIdx) / segs
			jit := float32(0)
			if sIdx < segs {
				jit = float32(math.Sin(float64(f.t)*3.7+float64(sIdx)*5.1)) * 7.5 * ba
			}
			px1 := mx + dx*u + nx*jit
			py1 := my + dy*u + ny*jit
			vector.StrokeLine(screen, px0, py0, px1, py1, 3.5*ba+0.5, color.RGBA{255, 255, 255, uint8(255 * ba)}, true)
			px0, py0 = px1, py1
		}
		// Two counter-rotating helical energy ribbons spiraling along the beam
		for hIdx := 0; hIdx < 2; hIdx++ {
			hClr := color.RGBA{255, 242, 110, uint8(210 * ba)}
			if hIdx == 1 {
				hClr = color.RGBA{255, 110, 224, uint8(200 * ba)}
			}
			signH := float64(1 - hIdx*2)
			hx0, hy0 := mx, my
			for sIdx := 1; sIdx <= 18; sIdx++ {
				u := float32(sIdx) / 18.0
				amp := float32(14.0*math.Sin(float64(u)*math.Pi)) * ba
				off := float32(math.Sin(float64(u)*14.0-float64(f.t)*0.75)*signH) * amp
				hx1 := mx + dx*u + nx*off
				hy1 := my + dy*u + ny*off
				vector.StrokeLine(screen, hx0, hy0, hx1, hy1, 2.2*ba+0.5, hClr, true)
				hx0, hy0 = hx1, hy1
			}
		}
	}
	// 2. Beam-path plasma sparks (20 deterministic orbs drifting outward over f.t = 0..42)
	if f.t < 42 {
		bp := float64(f.t) / 42.0
		ba := float32(1.0 - bp)
		pCols := [4]color.RGBA{
			{120, 236, 255, uint8(235 * ba)},
			{236, 72, 196, uint8(230 * ba)},
			{255, 244, 116, uint8(225 * ba)},
			{255, 255, 255, uint8(245 * ba)},
		}
		for i := 0; i < 20; i++ {
			u := float32(0.05 + 0.90*float64(i)/19.0)
			seed := math.Sin(float64(i*73+f.frame*11)) * 43758.5453
			frac := seed - math.Floor(seed)
			dir := float32(1.0)
			if i%2 == 1 {
				dir = -1.0
			}
			drift := dir * float32((18.0+58.0*frac)*bp)
			along := float32((frac - 0.5) * 28.0 * bp)
			sxP := mx + dx*u + nx*drift + (dx/dist)*along
			syP := my + dy*u + ny*drift + (dy/dist)*along
			rad := float32(2.0+2.8*(1.0-bp)) * float32(0.7+0.3*math.Abs(math.Sin(float64(f.t)*0.6+float64(i))))
			vector.DrawFilledCircle(screen, sxP, syP, rad, pCols[i%4], true)
		}
	}
	// 3. Double expanding shockwave rings + 22 radial goat-disintegration sparks
	s := math.Max(0.05, 1-p*2.2)
	sx, sy = s, s
	tint = [3]float32{0.7, 1.6, 2.0}
	if f.t < 32 {
		rp := float32(f.t) / 32.0
		ra := uint8(210 * (1.0 - rp))
		vector.StrokeCircle(screen, gx, gy, 18+88*rp, 3.5*(1-rp)+0.8, color.RGBA{120, 236, 255, ra}, true)
		if f.t >= 4 {
			rp2 := float32(f.t-4) / 28.0
			ra2 := uint8(190 * (1.0 - rp2))
			vector.StrokeCircle(screen, gx, gy, 12+66*rp2, 2.5*(1-rp2)+0.6, color.RGBA{236, 72, 196, ra2}, true)
		}
	}
	iCols := [4]color.RGBA{
		{120, 236, 255, uint8(240 * alpha)},
		{236, 72, 196, uint8(230 * alpha)},
		{255, 240, 120, uint8(230 * alpha)},
		{255, 255, 255, uint8(245 * alpha)},
	}
	for i := 0; i < 22; i++ {
		seed := math.Sin(float64(i*97+f.frame*17)) * 43758.5453
		rf := seed - math.Floor(seed)
		a := float64(i)*2*math.Pi/22.0 + (rf-0.5)*0.22
		speed := 90.0 + 135.0*rf
		tSec := float64(f.t) * stepSec
		// Dragged radial burst + subtle gravity
		d := speed * (1.0 - math.Exp(-tSec*3.2)) / 3.2 * 2.1
		spx := gx + float32(math.Cos(a)*d)
		spy := gy + float32(math.Sin(a)*d+160.0*tSec*tSec)
		twinkle := float32(0.55 + 0.45*math.Abs(math.Sin(float64(f.t)*0.7+float64(i*3))))
		c := iCols[i%4]
		c.A = uint8(float32(c.A) * twinkle)
		vector.DrawFilledCircle(screen, spx, spy, 2.4+2.6*(1-float32(p))*twinkle, c, true)
	}
	return sx, sy, tint
}

func drawLassoFx(screen *ebiten.Image, f goatFx, px, py, ox, oy, x, y float64, alpha float32) {
	dpx, dpy := float32(px+24+ox), float32(py-44+oy)
	gx, gy := float32(x), float32(y-12)
	ropeCol := color.RGBA{222, 168, 66, uint8(255 * alpha)}
	ropeHi := color.RGBA{255, 232, 140, uint8(235 * alpha)}
	drawEllip := func(cx, cy, rx, ry, thickness float32, clr color.RGBA) {
		var lp vector.Path
		for k := 0; k <= 24; k++ {
			ang := float64(k) / 24.0 * 2 * math.Pi
			ex := cx + rx*float32(math.Cos(ang))
			ey := cy + ry*float32(math.Sin(ang))
			if k == 0 {
				lp.MoveTo(ex, ey)
			} else {
				lp.LineTo(ex, ey)
			}
		}
		lp.Close()
		vs, is := lp.AppendVerticesAndIndicesForStroke(nil, nil, &vector.StrokeOptions{Width: thickness})
		r, gr, b, a := clr.RGBA()
		rf, gf, bf, af := float32(r)/65535, float32(gr)/65535, float32(b)/65535, float32(a)/65535
		for k := range vs {
			vs[k].ColorR, vs[k].ColorG, vs[k].ColorB, vs[k].ColorA = rf, gf, bf, af
		}
		screen.DrawTriangles(vs, is, whitePixel, &ebiten.DrawTrianglesOptions{AntiAlias: vecAA()})
	}
	switch {
	case f.t < 10:
		// Throwing whip-wave catenary rope from Donkey toward goat + flying lasso loop
		prog := float32(f.t+1) / 10.0
		const segs = 12
		tx0, ty0 := dpx, dpy
		for sIdx := 1; sIdx <= segs; sIdx++ {
			u := float32(sIdx) / segs * prog
			sag := float32(math.Sin(float64(u)*math.Pi)) * 34.0 * (1.0 - prog*0.65)
			whip := float32(math.Sin(float64(u)*10.0-float64(f.t)*1.4)) * 20.0 * (1.0 - u*0.25)
			tx1 := dpx + (gx-dpx)*u
			ty1 := dpy + (gy-dpy)*u + sag + whip
			vector.StrokeLine(screen, tx0, ty0, tx1, ty1, 4.0, ropeCol, true)
			vector.StrokeLine(screen, tx0, ty0-1, tx1, ty1-1, 1.5, ropeHi, true)
			tx0, ty0 = tx1, ty1
		}
		drawEllip(tx0, ty0, 32-10*prog, 14+6*prog, 3.8, ropeCol)
		drawEllip(tx0, ty0-1, 32-10*prog, 14+6*prog, 1.5, ropeHi)
	case f.t < 26:
		// Taut vibrating rope + cinching elliptical golden noose + knot
		cinch := float32(f.t-10) / 16.0
		vib := float32(math.Sin(float64(f.t)*2.6)) * 5.0 * (1.0 - cinch)
		midX, midY := (dpx+gx)*0.5, (dpy+gy)*0.5+vib
		vector.StrokeLine(screen, dpx, dpy, midX, midY, 3.8, ropeCol, true)
		vector.StrokeLine(screen, midX, midY, gx, gy, 3.8, ropeCol, true)
		vector.StrokeLine(screen, dpx, dpy-1, midX, midY-1, 1.4, ropeHi, true)
		vector.StrokeLine(screen, midX, midY-1, gx, gy-1, 1.4, ropeHi, true)
		rx := 42.0 - 18.0*cinch
		ry := 18.0 - 6.0*cinch
		drawEllip(gx, gy+4, rx, ry, 4.2, ropeCol)
		drawEllip(gx, gy+3, rx, ry, 1.6, ropeHi)
		// Honda knot on the side of the noose
		vector.DrawFilledCircle(screen, gx-rx+2, gy+4, 4.5, ropeHi, true)
	default:
		// Skyward yank: tightened loop stays around the tumbling goat with whipping rope tail
		drawEllip(gx, gy+4, 24, 12, 4.0, ropeCol)
		drawEllip(gx, gy+3, 24, 12, 1.5, ropeHi)
		vector.DrawFilledCircle(screen, gx-22, gy+4, 4.0, ropeHi, true)
		px0, py0 := gx-22, gy+4
		for k := 1; k <= 6; k++ {
			u := float32(k) / 6.0
			px1 := gx - 22 - u*46 + float32(math.Sin(float64(f.t)*0.6+float64(k)*1.2))*9*u
			py1 := gy + 4 + u*92
			vector.StrokeLine(screen, px0, py0, px1, py1, 3.4*(1-u*0.4), ropeCol, true)
			px0, py0 = px1, py1
		}
	}
	// Bullwhip crack flash & expanding golden star burst (f.t == 8..16)
	if f.t >= 8 && f.t <= 16 {
		fp := float32(f.t-8) / 8.0
		fa := uint8(245 * (1.0 - fp))
		fx0, fy0 := gx-20, gy-10
		vector.DrawFilledCircle(screen, fx0, fy0, 18*(1-fp)+4, color.RGBA{255, 248, 200, fa}, true)
		vector.StrokeCircle(screen, fx0, fy0, 14+38*fp, 3.0*(1-fp)+0.8, color.RGBA{255, 224, 96, fa}, true)
		for k := 0; k < 8; k++ {
			ang := float64(k)*math.Pi/4 + float64(f.t)*0.2
			r0 := 8.0 + 14.0*float64(fp)
			r1 := 24.0 + 28.0*float64(fp)
			vector.StrokeLine(screen, fx0+float32(math.Cos(ang)*r0), fy0+float32(math.Sin(ang)*r0), fx0+float32(math.Cos(ang)*r1), fy0+float32(math.Sin(ang)*r1), 2.2*(1-fp)+0.5, color.RGBA{255, 236, 130, fa}, true)
		}
	}
}

func (g *game) drawPianoFx(screen *ebiten.Image, f goatFx, x, y float64, alpha float32) {
	// Draw flattened goat FIRST on impact, then crashing grand piano + shattering debris ON TOP.
	dropRaw := math.Min(1, float64(f.t)/12.0)
	drop := dropRaw * dropRaw // accelerating gravity fall!
	groundShadowY := float32(y + 30)
	if f.t < 12 {
		// Expanding darkening ground shadow telegraphing the falling grand piano
		srx := float32(28 + 56*drop)
		sry := float32(6 + 9*drop)
		fillEllipse(screen, float32(x), groundShadowY, srx, sry, straightRGBA(18, 12, 8, uint8(45+135*drop)))
		// Vertical falling air-rush streaks
		for k := 0; k < 5; k++ {
			sxL := float32(x - 62 + float64(k*31))
			syTop := float32(-140 + (y-40+140)*drop - 24 - float64((k*19)%36))
			vector.StrokeLine(screen, sxL, syTop-34, sxL, syTop+22, 2.2, straightRGBA(255, 248, 224, uint8(135*dropRaw)), true)
		}
	} else {
		// Draw squashed goat peeking out beneath the wrecked grand piano!
		if g.assets != nil && g.assets.hater != nil {
			op := &ebiten.DrawImageOptions{}
			op.Filter = ebiten.FilterLinear
			op.GeoM.Translate(-48, -36)
			op.GeoM.Scale(1.42, 0.22)
			op.GeoM.Translate(x, y+26)
			op.ColorScale.Scale(alpha, alpha, alpha, alpha)
			screen.DrawImage(g.assets.haterFrame(f.frame), op)
		}
	}
	// Compute piano squash/rebound scale & tilt
	pwW := 162.0
	scX, scY := 1.0, 1.0
	tilt := -0.08 * (1.0 - dropRaw)
	pyCenter := -110.0 + (y-42+110.0)*drop
	if f.t >= 12 {
		imp := float64(f.t - 12)
		if imp < 10 {
			wob := math.Exp(-imp*0.32) * math.Sin(imp*1.1)
			scX = 1.0 + 0.18*wob
			scY = 1.0 - 0.20*wob
		}
		tilt = 0.065 + 0.04*math.Exp(-imp*0.25)*math.Cos(imp*0.9)
		pyCenter = y - 40 + (1.0-scY)*44
	}
	g.drawGrandPianoSprite(screen, x, pyCenter, pwW, scX, scY, tilt, alpha)

	// Shattering debris on impact (f.t >= 12)
	if f.t >= 12 {
		dt := float64(f.t-12) * stepSec
		da := float32(math.Max(0, 1.0-float64(f.t-12)/70.0))
		// Sideways impact dust plumes (organic billowing cloud clusters)
		if f.t < 42 {
			dp := float32(f.t-12) / 30.0
			fade := 1.0 - dp
			for _, dir := range []float32{-1, 1} {
				for k := 0; k < 4; k++ {
					fk := float32(k)
					bx := float32(x) + dir*(46+fk*26+dp*(58+fk*24))
					by := groundShadowY - 4 - fk*6*dp - float32(k%2)*7
					rad := 11 + fk*3.5 + 10*dp
					vector.DrawFilledCircle(screen, bx, by, rad, straightRGBA(236, 222, 198, uint8(58*fade)), true)
					vector.DrawFilledCircle(screen, bx+dir*rad*0.42, by-rad*0.32, rad*0.64, straightRGBA(246, 236, 218, uint8(66*fade)), true)
					vector.DrawFilledCircle(screen, bx-dir*rad*0.28, by+rad*0.22, rad*0.52, straightRGBA(214, 196, 168, uint8(44*fade)), true)
				}
			}
		}
		// 12 tumbling white ivory & black ebony piano keys
		for k := 0; k < 12; k++ {
			seed := math.Sin(float64(k*53+f.frame*7)) * 43758.5453
			rf := seed - math.Floor(seed)
			vx := (rf*2 - 1) * 260.0
			vy := -(190.0 + float64(k%4)*55.0)
			kx := x + vx*dt
			ky := y - 22 + vy*dt + 520.0*dt*dt
			if ky > y+36 {
				ky = y + 36
			}
			isBlack := k%3 == 1
			kw, kh := float32(16), float32(5)
			kClr := color.RGBA{252, 246, 232, uint8(245 * da)}
			if isBlack {
				kw, kh = 11, 4
				kClr = color.RGBA{28, 22, 20, uint8(245 * da)}
			}
			ang := float64(k)*0.8 + dt*(8.0+rf*6.0)
			ca, sa := float32(math.Cos(ang)), float32(math.Sin(ang))
			vector.StrokeLine(screen, float32(kx)-ca*kw*0.5, float32(ky)-sa*kw*0.5, float32(kx)+ca*kw*0.5, float32(ky)+sa*kw*0.5, kh, kClr, true)
		}
		// 4 coiling brass/steel piano strings springing upward out of the lid
		for k := 0; k < 4; k++ {
			bx := float32(x - 36 + float64(k*24))
			by := float32(y - 62)
			prevX, prevY := bx, by
			for s := 1; s <= 12; s++ {
				u := float32(s) / 12.0
				lift := float32(math.Min(1.0, dt*3.4)) * (42.0 + float32(k%2)*22.0)
				ang := float64(s)*1.25 - float64(f.t)*0.35 + float64(k)*1.7
				nx := bx + float32(math.Sin(ang))*(7.0+6.0*u) + float32(k-1)*10*u
				ny := by - u*lift - float32(math.Cos(ang))*4.0*u
				vector.StrokeLine(screen, prevX, prevY, nx, ny, 1.9, straightRGBA(232, 198, 102, uint8(230*da)), true)
				prevX, prevY = nx, ny
			}
		}
		// 10 mahogany wood splinters tumbling outward
		for k := 0; k < 10; k++ {
			seed := math.Sin(float64(k*79+f.frame*13)) * 43758.5453
			rf := seed - math.Floor(seed)
			vx := (rf*2 - 1) * 310.0
			vy := -(160.0 + float64(k%3)*75.0)
			sx0 := x + vx*dt
			sy0 := y - 16 + vy*dt + 580.0*dt*dt
			if sy0 > y+36 {
				sy0 = y + 36
			}
			ang := float64(k)*1.3 + dt*11.0
			ca, sa := float32(math.Cos(ang)), float32(math.Sin(ang))
			vector.StrokeLine(screen, float32(sx0)-ca*9, float32(sy0)-sa*9, float32(sx0)+ca*9, float32(sy0)+sa*9, 3.2, straightRGBA(98, 46, 26, uint8(240*da)), true)
		}
		// 5 crooked cartoon music notes floating upward out of the wreckage
		for k := 0; k < 5; k++ {
			nx := float32(x - 44 + float64(k*22) + math.Sin(dt*4.5+float64(k)*1.4)*14.0)
			ny := float32(y - 68 - dt*(48.0+float64(k%3)*18.0))
			nCol := straightRGBA(255, 238, 152, uint8(240*da))
			drawEighthNote(screen, nx, ny, 1.0, nCol)
		}
	}
}

func drawShockFx(screen *ebiten.Image, f goatFx, px, py, ox, oy, x, y, p float64, alpha float32) {
	// Triple forward-sweeping golden-amber acoustic shockwave arcs blasting from Donkey through goat
	ox0, oy0 := float32(px+34+ox), float32(py-10+oy)
	for k := 0; k < 3; k++ {
		kp := math.Mod(float64(f.t)*0.075+float64(k)*0.33, 1.0)
		if f.t < 56 {
			arcR := float32(36 + 240*kp)
			aa := uint8(225 * (1.0 - kp) * float64(alpha))
			var ap vector.Path
			for s := 0; s <= 18; s++ {
				ang := -0.78 + 1.56*float64(s)/18.0
				ax := ox0 + arcR*float32(math.Cos(ang))
				ay := oy0 + arcR*float32(math.Sin(ang))
				if s == 0 {
					ap.MoveTo(ax, ay)
				} else {
					ap.LineTo(ax, ay)
				}
			}
			vs, is := ap.AppendVerticesAndIndicesForStroke(nil, nil, &vector.StrokeOptions{Width: float32(6.5*(1-kp) + 1.5)})
			col := straightRGBA(255, uint8(186+54*(1-kp)), uint8(72+90*(1-kp)), aa)
			rr, gg, bb, a2 := col.RGBA()
			rf, gf, bf, af := float32(rr)/65535, float32(gg)/65535, float32(bb)/65535, float32(a2)/65535
			for i := range vs {
				vs[i].ColorR, vs[i].ColorG, vs[i].ColorB, vs[i].ColorA = rf, gf, bf, af
			}
			screen.DrawTriangles(vs, is, whitePixel, &ebiten.DrawTrianglesOptions{AntiAlias: vecAA()})
		}
	}
	// Impact ring & horizontal speed streaks trailing behind the blasted goat
	rr := float32(32 + 160*p)
	vector.StrokeCircle(screen, float32(x), float32(y), rr, 4*(1-float32(p))+1, straightRGBA(255, 200, 120, uint8(190*alpha)), true)
	for k := 0; k < 5; k++ {
		syS := float32(y - 26 + float64(k*13))
		sl := float32(36 + (k%3)*24)
		vector.StrokeLine(screen, float32(x)-sl-26, syS, float32(x)-20, syS, 2.6, straightRGBA(255, 224, 150, uint8(185*alpha)), true)
	}
	// 14 flying musical notes, treble sparks & golden rosin dust
	for k := 0; k < 14; k++ {
		seed := math.Sin(float64(k*67+f.frame*9)) * 43758.5453
		rf := seed - math.Floor(seed)
		ang := -0.6 + rf*1.2
		dist := (28.0 + 185.0*p) * (0.65 + 0.55*rf)
		nx := float32(x + math.Cos(ang)*dist - 16)
		ny := float32(y + math.Sin(ang)*dist - 22*p)
		if k < 6 {
			drawEighthNote(screen, nx, ny, 0.85, straightRGBA(255, 214, 112, uint8(235*alpha)))
		} else {
			vector.DrawFilledCircle(screen, nx, ny, 2.2+2.4*(1-float32(p)), straightRGBA(255, 232, 168, uint8(215*alpha)), true)
		}
	}
}

func (g *game) drawFreezeFx(screen *ebiten.Image, f goatFx, px, py, ox, oy, x, y float64, alpha float32) {
	// Yodel frost-wave acoustic rings expanding from Donkey (f.t < 14)
	if f.t < 14 {
		dx0, dy0 := float32(px+36+ox), float32(py-22+oy)
		for k := 0; k < 3; k++ {
			rp := float32(f.t)/14.0 + float32(k)*0.22
			if rp <= 1.0 {
				vector.StrokeCircle(screen, dx0+rp*110, dy0, 14+38*rp, 3.0*(1-rp)+0.8, straightRGBA(198, 244, 255, uint8(215*(1-rp))), true)
			}
		}
	}
	// TWO-PASS 3D REFRACTIVE ICE CUBE:
	// Pass 1 (BACK): deep glacial interior + 3D top/right back facets + 8 suspended frozen air bubbles
	cx, cy := float32(x), float32(y)
	hw, hh := float32(57), float32(51)  // 114x102 front face
	ex, ey := float32(22), float32(-20) // 3D oblique extrusion
	drawQuad := func(x0, y0, x1, y1, x2, y2, x3, y3 float32, clr color.RGBA) {
		var qp vector.Path
		qp.MoveTo(x0, y0)
		qp.LineTo(x1, y1)
		qp.LineTo(x2, y2)
		qp.LineTo(x3, y3)
		qp.Close()
		fillPath(screen, &qp, clr)
	}
	// Back interior depth box
	drawQuad(cx-hw+ex, cy-hh+ey, cx+hw+ex, cy-hh+ey, cx+hw+ex, cy+hh+ey, cx-hw+ex, cy+hh+ey, straightRGBA(72, 162, 214, uint8(122*alpha)))
	// Soft ground frost reflection under cube
	fillEllipse(screen, cx+6, cy+hh+6, hw+14, 10, straightRGBA(168, 232, 255, uint8(82*alpha)))
	// 8 frozen interior air bubbles behind goat
	for k := 0; k < 8; k++ {
		seed := math.Sin(float64(k*43+f.frame*5)) * 43758.5453
		rf := seed - math.Floor(seed)
		bx := cx - hw*0.72 + float32(rf)*hw*1.44
		by := cy - hh*0.72 + float32(math.Mod(float64(k)*0.31, 1.0))*hh*1.44
		vector.DrawFilledCircle(screen, bx, by, 2.2+float32(k%3)*1.3, straightRGBA(232, 250, 255, uint8(135*alpha)), true)
	}
	// Shivering icy-frosted goat encased INSIDE the solid ice cube!
	shiverX := 0.0
	if f.t < 10 {
		shiverX = math.Sin(float64(f.t)*3.2) * 3.5
	}
	if g.assets != nil && g.assets.hater != nil {
		op := &ebiten.DrawImageOptions{}
		op.Filter = ebiten.FilterLinear
		op.GeoM.Translate(-48, -36)
		op.GeoM.Scale(0.96, 0.96)
		op.GeoM.Translate(x+shiverX, y+2)
		op.ColorScale.Scale(0.62*alpha, 0.94*alpha, 1.55*alpha, alpha)
		screen.DrawImage(g.assets.haterFrame(f.frame), op)
	}
	// Pass 2 (FRONT REFRACTIVE CRYSTAL SHELL):
	// Translucent front crystal face
	drawQuad(cx-hw, cy-hh, cx+hw, cy-hh, cx+hw, cy+hh, cx-hw, cy+hh, straightRGBA(162, 226, 255, uint8(92*alpha)))
	// Bright frosted snow-rim top 3D facet
	drawQuad(cx-hw, cy-hh, cx+hw, cy-hh, cx+hw+ex, cy-hh+ey, cx-hw+ex, cy-hh+ey, straightRGBA(228, 248, 255, uint8(146*alpha)))
	// Cooler deep glacial right 3D facet
	drawQuad(cx+hw, cy-hh, cx+hw+ex, cy-hh+ey, cx+hw+ex, cy+hh+ey, cx+hw, cy+hh, straightRGBA(104, 188, 232, uint8(126*alpha)))
	// 2 parallel diagonal glossy glass specular sheen bands across front crystal face
	drawQuad(cx-hw+10, cy-hh+4, cx-hw+34, cy-hh+4, cx-hw+58, cy+hh-4, cx-hw+34, cy+hh-4, straightRGBA(255, 255, 255, uint8(62*alpha)))
	drawQuad(cx-hw+46, cy-hh+4, cx-hw+58, cy-hh+4, cx-hw+82, cy+hh-4, cx-hw+70, cy+hh-4, straightRGBA(255, 255, 255, uint8(44*alpha)))
	// 3 forked internal ice-fracture crack lines
	crackCol := straightRGBA(240, 252, 255, uint8(205*alpha))
	vector.StrokeLine(screen, cx-hw+18, cy-hh+22, cx-16, cy-8, 1.8, crackCol, true)
	vector.StrokeLine(screen, cx-16, cy-8, cx-4, cy+12, 1.4, crackCol, true)
	vector.StrokeLine(screen, cx-16, cy-8, cx-32, cy+10, 1.2, crackCol, true)
	vector.StrokeLine(screen, cx+hw-14, cy+10, cx+20, cy+26, 1.6, crackCol, true)
	vector.StrokeLine(screen, cx+20, cy+26, cx+6, cy+42, 1.2, crackCol, true)
	// Sharp hanging triangular icicles along top & bottom edges
	for k := 0; k < 5; k++ {
		ix := cx - hw + 14 + float32(k*22)
		ih := float32(11 + (k%3)*7)
		var ic vector.Path
		ic.MoveTo(ix-5, cy-hh)
		ic.LineTo(ix+5, cy-hh)
		ic.LineTo(ix, cy-hh+ih)
		ic.Close()
		fillPath(screen, &ic, straightRGBA(236, 252, 255, uint8(195*alpha)))
	}
	for k := 0; k < 4; k++ {
		ix := cx - hw + 18 + float32(k*26)
		ih := float32(10 + (k%2)*6)
		var ic vector.Path
		ic.MoveTo(ix-4.5, cy+hh-2)
		ic.LineTo(ix+4.5, cy+hh-2)
		ic.LineTo(ix, cy+hh+ih)
		ic.Close()
		fillPath(screen, &ic, straightRGBA(218, 246, 255, uint8(200*alpha)))
	}
	// Crisp beveled white-cyan outer edges (front + 3D top/right rim)
	edgeCol := straightRGBA(242, 252, 255, uint8(232*alpha))
	vector.StrokeRect(screen, cx-hw, cy-hh, hw*2, hh*2, 2.8, edgeCol, false)
	vector.StrokeLine(screen, cx-hw, cy-hh, cx-hw+ex, cy-hh+ey, 2.4, edgeCol, true)
	vector.StrokeLine(screen, cx+hw, cy-hh, cx+hw+ex, cy-hh+ey, 2.4, edgeCol, true)
	vector.StrokeLine(screen, cx+hw, cy+hh, cx+hw+ex, cy+hh+ey, 2.4, edgeCol, true)
	vector.StrokeLine(screen, cx-hw+ex, cy-hh+ey, cx+hw+ex, cy-hh+ey, 2.4, edgeCol, true)
	vector.StrokeLine(screen, cx+hw+ex, cy-hh+ey, cx+hw+ex, cy+hh+ey, 2.4, edgeCol, true)
	// Impact frost burst: 22 particles (6-pointed snowflakes, diamond ice shards, cold mist puffs)
	if f.t < 48 {
		bp := float64(f.t) / 48.0
		ba := float32(1.0 - bp)
		for k := 0; k < 22; k++ {
			seed := math.Sin(float64(k*61+f.frame*11)) * 43758.5453
			rf := seed - math.Floor(seed)
			ang := float64(k)*2*math.Pi/22.0 + (rf-0.5)*0.25
			dist := (32.0 + 95.0*bp) * (0.65 + 0.55*rf)
			fxP := cx + float32(math.Cos(ang)*dist)
			fyP := cy + float32(math.Sin(ang)*dist)
			switch k % 3 {
			case 0: // 6-pointed miniature snowflake
				drawSnowflake(screen, fxP, fyP, 5.5+2.5*(1-float32(bp)), float64(f.t)*0.08+float64(k), straightRGBA(244, 252, 255, uint8(240*ba)))
			case 1: // glittering diamond ice shard
				srD := float32(4.5 * (1 - bp*0.5))
				drawQuad(fxP, fyP-srD, fxP+srD*0.65, fyP, fxP, fyP+srD, fxP-srD*0.65, fyP, straightRGBA(186, 240, 255, uint8(235*ba)))
			default: // soft cold-vapor mist puff
				vector.DrawFilledCircle(screen, fxP, fyP, 8.0+10.0*float32(bp), straightRGBA(224, 246, 255, uint8(78*ba)), true)
			}
		}
	}
	// Continuous frosty sliding trail: 10 glittering ice motes & swirling cold mist puffs behind cube
	for k := 0; k < 10; k++ {
		u := float32(k) / 9.0
		tx := cx - hw - 10 - u*110 - float32(math.Sin(float64(f.t)*0.3+float64(k)))*10
		ty := cy + hh*0.55 - float32(math.Abs(math.Sin(float64(f.t)*0.18+float64(k)*1.3)))*52*u
		ta := float32(1.0-u*0.82) * alpha
		if k%2 == 0 {
			vector.DrawFilledCircle(screen, tx, ty, 6+12*u, straightRGBA(228, 248, 255, uint8(66*ta)), true)
		} else {
			vector.DrawFilledCircle(screen, tx, ty, 2.4+1.6*(1-u), straightRGBA(248, 254, 255, uint8(230*ta)), true)
		}
	}
}

func drawWarpFx(screen *ebiten.Image, f goatFx, x, y, p float64, alpha float32) (sx, sy, rot float64) {
	sx, sy, rot = 1.0, 1.0, f.rot
	// 3 interleaved spinning rainbow vortex spiral arms + 24 prismatic starbursts + implosion flash
	hues := [7]color.RGBA{{255, 80, 80, 0}, {255, 170, 40, 0}, {255, 240, 70, 0}, {90, 230, 110, 0}, {70, 170, 255, 0}, {120, 90, 255, 0}, {200, 100, 255, 0}}
	// Expanding rainbow ripples
	for k := 0; k < 2; k++ {
		rp := math.Mod(p*2.6+float64(k)*0.45, 1.0)
		hc := hues[(k*3+f.t/4)%7]
		hc.A = uint8(190 * (1 - rp) * float64(alpha))
		vector.StrokeCircle(screen, float32(x), float32(y), float32(24+110*rp), 4.0*(1-float32(rp))+1, hc, true)
	}
	// 3 interleaved spinning vortex arms pulling inward
	for arm := 0; arm < 3; arm++ {
		baseA := float64(arm)*2*math.Pi/3.0 + p*12.0
		prevX, prevY := float32(x), float32(y)
		for sIdx := 1; sIdx <= 14; sIdx++ {
			u := float64(sIdx) / 14.0
			rad := (84.0 * u) * (1.0 - p*0.55)
			ang := baseA + u*3.8
			nx := float32(x + math.Cos(ang)*rad)
			ny := float32(y + math.Sin(ang)*rad)
			hc := hues[(arm*2+sIdx)%7]
			hc.A = uint8(225 * (1 - u*0.35) * float64(alpha))
			vector.StrokeLine(screen, prevX, prevY, nx, ny, 4.2*float32(1-u*0.55)+1, hc, true)
			prevX, prevY = nx, ny
		}
	}
	// 24 prismatic starburst particles
	for i := 0; i < 24; i++ {
		a := float64(i)*2*math.Pi/24.0 + p*9.0
		d := 18.0 + 96.0*p*(0.7+0.4*float64(i%3)/2.0)
		hc := hues[i%7]
		hc.A = uint8(230 * alpha)
		vector.DrawFilledCircle(screen, float32(x+math.Cos(a)*d), float32(y+math.Sin(a)*d), 3.2+2.4*(1-float32(p)), hc, true)
	}
	// White-gold implosion star flash (f.t = 18..34)
	if f.t >= 18 && f.t <= 34 {
		fp := float32(math.Sin(float64(f.t-18) / 16.0 * math.Pi))
		vector.DrawFilledCircle(screen, float32(x), float32(y), 26*fp+6, straightRGBA(255, 250, 210, uint8(235*fp)), true)
	}
	s := math.Max(0.02, 1-p*1.6)
	sx, sy = s, s
	rot = p * 14
	return sx, sy, rot
}

func drawShieldFx(screen *ebiten.Image, f goatFx, x, y, p float64, alpha float32) {
	// Compressing/rebounding elastic golden shock-ring + 22 tumbling golden hay-straw stalks + barn dust
	elR := float32(28 + 64*p + 12*math.Exp(-float64(f.t)*0.18)*math.Sin(float64(f.t)*1.1))
	vector.StrokeCircle(screen, float32(x), float32(y), elR, 4.8*(1-float32(p))+1.2, straightRGBA(246, 212, 108, uint8(225*alpha)), true)
	dt := float64(f.t) * stepSec
	// Warm barn-dust puffs
	if f.t < 38 {
		dp := float32(f.t) / 38.0
		for k := 0; k < 6; k++ {
			ang := float64(k) * math.Pi / 3.0
			dx := float32(math.Cos(ang) * float64(24+dp*52))
			dy := float32(math.Sin(ang) * float64(18+dp*36))
			vector.DrawFilledCircle(screen, float32(x)+dx, float32(y)+dy, 10+12*dp, straightRGBA(232, 206, 146, uint8(96*(1-dp))), true)
		}
	}
	// 22 tumbling golden hay-straw stalks
	for k := 0; k < 22; k++ {
		seed := math.Sin(float64(k*83+f.frame*7)) * 43758.5453
		rf := seed - math.Floor(seed)
		ang0 := float64(k)*2*math.Pi/22.0 + (rf-0.5)*0.25
		spd := 95.0 + 185.0*rf
		hx := x + math.Cos(ang0)*spd*dt
		hy := y + math.Sin(ang0)*spd*dt + 290.0*dt*dt
		rotH := ang0 + dt*(7.0+rf*6.0)
		ca, sa := float32(math.Cos(rotH)), float32(math.Sin(rotH))
		stClr := straightRGBA(238, uint8(192+int(38*rf)), 72, uint8(245*alpha))
		vector.StrokeLine(screen, float32(hx)-ca*11, float32(hy)-sa*11, float32(hx)+ca*11, float32(hy)+sa*11, 2.6, stClr, true)
	}
}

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
		// Warm translucent golden-amber hay-bale barrier + curved twine cross-straps + rotating straw stalks & chaff
		vector.DrawFilledCircle(screen, cx, cy-4, 62, straightRGBA(238, 198, 92, 48), true)
		vector.StrokeCircle(screen, cx, cy-4, 62, 4.5, straightRGBA(242, 204, 96, 215), true)
		vector.StrokeLine(screen, cx-48, cy-22, cx+48, cy-22, 2.2, straightRGBA(186, 134, 52, 165), true)
		vector.StrokeLine(screen, cx-48, cy+16, cx+48, cy+16, 2.2, straightRGBA(186, 134, 52, 165), true)
		for k := 0; k < 10; k++ {
			ang := t*2.4 + float64(k)*math.Pi/5.0
			bx := cx + float32(math.Cos(ang))*62
			by := cy - 4 + float32(math.Sin(ang))*62
			ta := ang + math.Pi/2
			ca, sa := float32(math.Cos(ta)), float32(math.Sin(ta))
			vector.StrokeLine(screen, bx-ca*7, by-sa*7, bx+ca*7, by+sa*7, 2.4, straightRGBA(252, 224, 118, 225), true)
		}
		for k := 0; k < 6; k++ {
			ang := -t*1.6 + float64(k)*math.Pi/3.0
			vector.DrawFilledCircle(screen, cx+float32(math.Cos(ang))*48, cy-4+float32(math.Sin(ang))*42, 2.2, straightRGBA(255, 236, 152, 200), true)
		}
	case powerLaser:
		// Crackling cyan/magenta plasma emitter orb with 4 orbiting micro-sparks & electric corona
		ex, ey := cx+44, cy-12
		pulse := float32(math.Sin(t * 22))
		vector.DrawFilledCircle(screen, ex, ey, 16+4*pulse, straightRGBA(236, 72, 196, 88), true)
		vector.StrokeCircle(screen, ex, ey, 13+3*pulse, 2.2, straightRGBA(120, 236, 255, 220), true)
		vector.DrawFilledCircle(screen, ex, ey, 8+2*pulse, straightRGBA(240, 252, 255, 245), true)
		for k := 0; k < 4; k++ {
			ang := t*10.0 + float64(k)*math.Pi/2.0
			sc := straightRGBA(120, 236, 255, 240)
			if k%2 == 1 {
				sc = straightRGBA(255, 110, 224, 235)
			}
			vector.DrawFilledCircle(screen, ex+float32(math.Cos(ang))*18, ey+float32(math.Sin(ang))*18, 2.8, sc, true)
		}
	case powerLasso:
		// Animated golden braided lasso spinning overhead above Donkey + rope tail down to hoof
		lcx, lcy := cx+6+float32(math.Cos(t*8))*6, cy-68+float32(math.Sin(t*16))*2.5
		const rx, ry = float32(34), float32(12)
		var lp vector.Path
		for k := 0; k <= 24; k++ {
			ang := float64(k) / 24.0 * 2 * math.Pi
			ex := lcx + rx*float32(math.Cos(ang))
			ey := lcy + ry*float32(math.Sin(ang))
			if k == 0 {
				lp.MoveTo(ex, ey)
			} else {
				lp.LineTo(ex, ey)
			}
		}
		lp.Close()
		vs, is := lp.AppendVerticesAndIndicesForStroke(nil, nil, &vector.StrokeOptions{Width: 4.0})
		for k := range vs {
			vs[k].ColorR, vs[k].ColorG, vs[k].ColorB, vs[k].ColorA = 0.87, 0.66, 0.25, 1
		}
		screen.DrawTriangles(vs, is, whitePixel, &ebiten.DrawTrianglesOptions{AntiAlias: vecAA()})
		for k := 0; k < 6; k++ {
			ang := t*11.0 + float64(k)*math.Pi/3.0
			hx := lcx + rx*float32(math.Cos(ang))
			hy := lcy + ry*float32(math.Sin(ang))
			vector.DrawFilledCircle(screen, hx, hy, 2.4, color.RGBA{255, 236, 145, 240}, true)
		}
		knotX := lcx + rx*float32(math.Cos(t*8.0))
		knotY := lcy + ry*float32(math.Sin(t*8.0))
		vector.StrokeLine(screen, cx+18, cy-12, knotX, knotY, 3.0, color.RGBA{222, 168, 66, 255}, true)
		vector.DrawFilledCircle(screen, knotX, knotY, 3.6, color.RGBA{255, 232, 140, 255}, true)
	case powerPiano:
		// Miniature bobbing realistic grand piano above Donkey + warm spotlight glow & drifting music notes
		bobY := float64(cy-84) + math.Sin(t*4.5)*5.0
		vector.DrawFilledCircle(screen, cx, float32(bobY), 34, straightRGBA(255, 232, 152, 54), true)
		g.drawGrandPianoSprite(screen, float64(cx), bobY, 58.0, 1.0, 1.0, 0.04*math.Sin(t*3.2), 1.0)
		for k := 0; k < 3; k++ {
			np := math.Mod(t*0.9+float64(k)*0.33, 1.0)
			nx := cx - 22 + float32(k*22) + float32(math.Sin(t*4+float64(k)))*6
			ny := float32(bobY) - 22 - float32(np)*26
			drawEighthNote(screen, nx, ny, 0.72, straightRGBA(255, 238, 152, uint8(230*(1-np))))
		}
	case powerShock:
		// 3 pulsing warm-amber acoustic shock rings + 4 floating eighth-notes & rosin shimmer
		for i := 0; i < 3; i++ {
			p := math.Mod(t*1.6+float64(i)*0.33, 1)
			vector.StrokeCircle(screen, cx, cy, float32(36+126*p), 3.2*(1-float32(p))+0.8, straightRGBA(255, 200, 110, uint8(215*(1-p))), true)
		}
		for k := 0; k < 4; k++ {
			ang := t*2.1 + float64(k)*math.Pi/2.0
			drawEighthNote(screen, cx+float32(math.Cos(ang))*56, cy+float32(math.Sin(ang))*44, 0.80, straightRGBA(255, 224, 134, 225))
		}
		for k := 0; k < 6; k++ {
			ang := -t*1.8 + float64(k)*math.Pi/3.0
			vector.DrawFilledCircle(screen, cx+float32(math.Cos(ang))*66, cy+float32(math.Sin(ang))*52, 2.2, straightRGBA(255, 212, 132, 185), true)
		}
	case powerFreeze:
		// Frosty cyan mist halo + 10 rotating 6-pointed crystalline snowflakes + ice sparkles
		vector.DrawFilledCircle(screen, cx, cy, 62, straightRGBA(172, 232, 255, 42), true)
		vector.StrokeCircle(screen, cx, cy, 60, 2.2, straightRGBA(224, 248, 255, 135), true)
		for i := 0; i < 10; i++ {
			a := t*1.4 + float64(i)*2*math.Pi/10.0
			sxF := cx + float32(math.Cos(a))*60
			syF := cy + float32(math.Sin(a))*49
			drawSnowflake(screen, sxF, syF, 6.2+float32(i%2)*2.0, t*1.8+float64(i), straightRGBA(238, 252, 255, 235))
		}
	case powerWarp:
		// Multi-band prismatic rainbow halo arcs + 7 orbiting color comets with stardust trails
		hues := [7]color.RGBA{{255, 80, 80, 0}, {255, 170, 40, 0}, {255, 240, 70, 0}, {90, 230, 110, 0}, {70, 170, 255, 0}, {120, 90, 255, 0}, {200, 100, 255, 0}}
		for i := 0; i < 4; i++ {
			hc := hues[i*2%7]
			hc.A = 105
			vector.StrokeCircle(screen, cx, cy, float32(52+i*5), 2.8, hc, true)
		}
		for i := 0; i < 7; i++ {
			a := t*3.2 + float64(i)*2*math.Pi/7.0
			for tr := 0; tr < 4; tr++ {
				ta := a - float64(tr)*0.16
				hc := hues[i]
				hc.A = uint8(215 - tr*52)
				vector.DrawFilledCircle(screen, cx+float32(math.Cos(ta))*58, cy+float32(math.Sin(ta))*50, float32(7.5-float64(tr)*1.5), hc, true)
			}
		}
	}
}

func (g *game) hudLabelFace() *text.GoTextFace {
	if g.fonts == nil {
		return nil
	}
	return g.fonts.hudLabel
}

func (g *game) drawGrandPianoSprite(screen *ebiten.Image, cx, cy, targetW, scX, scY, rot float64, alpha float32) {
	if g.assets != nil && g.assets.pwPiano != nil {
		b := g.assets.pwPiano.Bounds()
		sc := targetW / float64(b.Dx())
		op := &ebiten.DrawImageOptions{}
		op.Filter = ebiten.FilterLinear
		op.GeoM.Translate(-float64(b.Dx())/2, -float64(b.Dy())/2)
		op.GeoM.Scale(sc*scX, sc*scY)
		op.GeoM.Rotate(rot)
		op.GeoM.Translate(cx, cy)
		op.ColorScale.Scale(alpha, alpha, alpha, alpha)
		screen.DrawImage(g.assets.pwPiano, op)
		return
	}
	// Detailed vector grand-piano fallback when assets are nil (e.g. headless tests).
	w := float32(targetW * scX)
	h := float32(targetW * 0.56 * scY)
	x0, y0 := float32(cx)-w/2, float32(cy)-h/2
	// Carved legs
	vector.DrawFilledRect(screen, x0+w*0.12, y0+h*0.66, w*0.09, h*0.34, straightRGBA(66, 30, 18, uint8(245*alpha)), false)
	vector.DrawFilledRect(screen, x0+w*0.76, y0+h*0.66, w*0.09, h*0.34, straightRGBA(66, 30, 18, uint8(245*alpha)), false)
	// Propped open lid + golden harp interior
	var lid vector.Path
	lid.MoveTo(x0+w*0.10, y0+h*0.34)
	lid.LineTo(x0+w*0.72, y0)
	lid.LineTo(x0+w*0.92, y0+h*0.18)
	lid.LineTo(x0+w*0.58, y0+h*0.42)
	lid.Close()
	fillPath(screen, &lid, straightRGBA(78, 36, 20, uint8(255*alpha)))
	vector.StrokeLine(screen, x0+w*0.24, y0+h*0.35, x0+w*0.76, y0+h*0.22, 1.8, straightRGBA(218, 178, 86, uint8(230*alpha)), true)
	// Curved mahogany cabinet body + ivory/ebony keyboard
	vector.DrawFilledRect(screen, x0+w*0.04, y0+h*0.32, w*0.92, h*0.38, straightRGBA(88, 38, 22, uint8(255*alpha)), false)
	vector.DrawFilledRect(screen, x0+w*0.08, y0+h*0.50, w*0.66, h*0.14, straightRGBA(252, 246, 232, uint8(255*alpha)), false)
	for i := 0; i < 9; i++ {
		if i%3 != 2 {
			kx := x0 + w*0.10 + float32(i)*w*0.068
			vector.DrawFilledRect(screen, kx, y0+h*0.50, w*0.036, h*0.085, straightRGBA(24, 18, 16, uint8(255*alpha)), false)
		}
	}
}

func drawSnowflake(screen *ebiten.Image, cx, cy, r float32, rot float64, clr color.RGBA) {
	for i := 0; i < 3; i++ {
		ang := rot + float64(i)*math.Pi/3.0
		ca, sa := float32(math.Cos(ang)), float32(math.Sin(ang))
		vector.StrokeLine(screen, cx-ca*r, cy-sa*r, cx+ca*r, cy+sa*r, 1.7, clr, true)
		// Tiny crystal side-barbs
		for _, dir := range []float32{-1, 1} {
			bx, by := cx+dir*ca*r*0.58, cy+dir*sa*r*0.58
			for _, ba := range []float64{0.58, -0.58} {
				bAng := ang + ba
				vector.StrokeLine(screen, bx, by, bx+dir*float32(math.Cos(bAng))*r*0.34, by+dir*float32(math.Sin(bAng))*r*0.34, 1.1, clr, true)
			}
		}
	}
}

func drawEighthNote(screen *ebiten.Image, cx, cy, sc float32, clr color.RGBA) {
	fillEllipse(screen, cx, cy, 5.2*sc, 3.8*sc, clr)
	vector.StrokeLine(screen, cx+4.4*sc, cy, cx+4.4*sc, cy-16*sc, 2.0*sc, clr, true)
	vector.StrokeLine(screen, cx+4.4*sc, cy-16*sc, cx+11.5*sc, cy-10.5*sc, 2.4*sc, clr, true)
}

// drawPowerMeter renders a vertical brushed-walnut & antique-gold power duration gauge
// to the left of Donkey across Levels 1-7 (matching Level 8's instrument tube aesthetic).
func (g *game) drawPowerMeter(screen *ebiten.Image) {
	const (
		cx    = float32(36)
		x0    = float32(26)
		x1    = float32(46)
		inner = x1 - x0 // 20 px glass column
		yTop  = float32(188)
		yBot  = float32(532)
		tubeH = yBot - yTop // 344 px
	)
	t := float64(g.frames) * stepSec
	symKind := g.levelPower()
	if g.pw.ticks > 0 {
		symKind = g.pw.kind
	}
	def := powerDefs[symKind]
	dur := float64(g.powerDuration())
	if dur <= 0 {
		dur = 1
	}
	frac := float64(g.pw.ticks) / dur
	if frac < 0 {
		frac = 0
	} else if frac > 1 {
		frac = 1
	}
	flashFrac := float64(g.pw.gotFlash) / 40.0
	urgent := g.pw.ticks > 0 && g.pw.ticks < 90
	blink := urgent && (g.pw.ticks/6)%2 == 0
	fillH := float32(frac) * tubeH
	fillY := yBot - fillH

	// 1. Subtle premultiplied ambient aura behind filled portion
	if fillH > 2 || flashFrac > 0 {
		auraA := uint8(math.Min(68, 16+frac*30+flashFrac*32))
		auraClr := straightRGBA(def.core.R, def.core.G, def.core.B, auraA)
		if blink {
			auraClr = straightRGBA(240, 74, 72, uint8(46+30*math.Abs(math.Sin(t*14))))
		}
		vector.DrawFilledRect(screen, x0-12, fillY-10, inner+24, fillH+20, auraClr, false)
	}

	// 2. 3D brushed-walnut & antique-gold housing with cast shadow & corner rivets
	ensureUITextures()
	vector.DrawFilledRect(screen, x0-4, yTop-2, inner+14, tubeH+14, straightRGBA(10, 6, 4, 118), false)
	vector.DrawFilledRect(screen, x0-7, yTop-6, inner+14, tubeH+12, straightRGBA(38, 24, 16, 246), false)
	drawGrainOverlay(screen, uiBrushedGrain, x0-7, yTop-6, inner+14, tubeH+12, 0.32)
	frameClr := straightRGBA(222, 184, 98, 245)
	if urgent {
		frameClr = straightRGBA(240, 96, 86, 248)
	}
	vector.StrokeRect(screen, x0-7, yTop-6, inner+14, tubeH+12, 2.4, frameClr, false)
	vector.StrokeRect(screen, x0-2, yTop-2, inner+4, tubeH+4, 1.4, straightRGBA(136, 102, 52, 225), false)
	for _, rv := range [4][2]float32{{x0 - 4, yTop + 4}, {x1 + 4, yTop + 4}, {x0 - 4, yBot - 4}, {x1 + 4, yBot - 4}} {
		vector.DrawFilledCircle(screen, rv[0], rv[1], 2.0, straightRGBA(246, 218, 138, 235), true)
	}
	// Dark glass chamber interior & 15 graduation tick marks
	vector.DrawFilledRect(screen, x0, yTop, inner, tubeH, straightRGBA(20, 16, 18, 232), false)
	for i := 1; i < 15; i++ {
		ty := yBot - float32(i)*tubeH/15.0
		tw := float32(5)
		if i%3 == 0 {
			tw = 9
		}
		vector.StrokeLine(screen, x0+1, ty, x0+1+tw, ty, 1.1, straightRGBA(176, 148, 98, 86), false)
		vector.StrokeLine(screen, x1-1-tw, ty, x1-1, ty, 1.1, straightRGBA(176, 148, 98, 86), false)
	}

	// 3. Animated liquid fill (power-colored gradient; animated rainbow spectrum for powerWarp)
	lerpU8 := func(a, b uint8, u float64) uint8 {
		return uint8(float64(a) + (float64(b)-float64(a))*u)
	}
	if fillH > 2 {
		const bandH = float32(6)
		hues := [7]color.RGBA{
			{255, 86, 86, 244}, {255, 170, 44, 244}, {255, 236, 72, 244},
			{88, 226, 126, 244}, {76, 188, 255, 244}, {122, 104, 255, 244}, {224, 92, 248, 244},
		}
		for by := yBot; by > fillY; by -= bandH {
			topY := by - bandH
			if topY < fillY {
				topY = fillY
			}
			u := float64(yBot-topY) / float64(tubeH)
			var c color.RGBA
			if symKind == powerWarp {
				idx := posMod(u*6.0-t*2.4, 7.0)
				i0 := int(idx) % 7
				if i0 < 0 {
					i0 += 7
				}
				i1 := (i0 + 1) % 7
				k := idx - float64(i0)
				c = color.RGBA{
					lerpU8(hues[i0].R, hues[i1].R, k),
					lerpU8(hues[i0].G, hues[i1].G, k),
					lerpU8(hues[i0].B, hues[i1].B, k),
					242,
				}
			} else {
				k := math.Min(1.0, u*1.15)
				c = color.RGBA{
					lerpU8(def.core.R, def.glow.R, k),
					lerpU8(def.core.G, def.glow.G, k),
					lerpU8(def.core.B, def.glow.B, k),
					242,
				}
			}
			if blink {
				c.R = lerpU8(c.R, 255, 0.52)
				c.G = lerpU8(c.G, 96, 0.48)
				c.B = lerpU8(c.B, 86, 0.48)
			}
			vector.DrawFilledRect(screen, x0, topY, inner, by-topY, withAlpha(c, c.A), false)
		}
		// Upward sweeping translucent sheen band
		sweepU := math.Mod(t*0.58, 1.0)
		sweepY := yBot - float32(sweepU)*fillH
		if sweepY >= fillY+4 && sweepY <= yBot-4 {
			vector.DrawFilledRect(screen, x0, sweepY-6, inner, 12, straightRGBA(255, 248, 222, 46), false)
		}
		// Rising sparkling bubbles inside liquid
		for i := 0; i < 7; i++ {
			speed := 0.25 + float64(i%3)*0.12
			bu := math.Mod(t*speed+float64(i)*0.19, 1.0)
			py := yBot - float32(bu)*fillH
			if py < fillY+3 || py > yBot-3 {
				continue
			}
			px := x0 + 6 + float32(i%5)*4 + float32(math.Sin(t*3.6+float64(i)*1.7)*2.2)
			pr := float32(1.8 + float64(i%3)*0.7)
			vector.DrawFilledCircle(screen, px, py, pr, straightRGBA(255, 252, 232, 165), true)
		}
		// Undulating wave meniscus crest
		waveAmp := 2.0 + flashFrac*4.5
		var wp vector.Path
		wp.MoveTo(x0, fillY+5)
		for i := 0; i <= 8; i++ {
			u := float64(i) / 8.0
			wx := x0 + float32(u)*inner
			wy := fillY + float32(math.Sin(t*6.4+u*math.Pi*2.0)*waveAmp)
			if wy < yTop {
				wy = yTop
			}
			wp.LineTo(wx, wy)
		}
		wp.LineTo(x1, fillY+5)
		wp.Close()
		fillPath(screen, &wp, straightRGBA(255, 248, 214, 232))
		vector.StrokeLine(screen, x0, fillY, x1, fillY, 2.0, straightRGBA(255, 252, 236, 220), true)
	}

	// Cylindrical glass edge shading & specular strip
	vector.DrawFilledRect(screen, x0, yTop+2, 4, tubeH-4, straightRGBA(8, 6, 12, 85), false)
	vector.DrawFilledRect(screen, x1-4, yTop+2, 4, tubeH-4, straightRGBA(8, 6, 12, 95), false)
	vector.DrawFilledRect(screen, x0+4, yTop+4, 3, tubeH-8, straightRGBA(255, 252, 240, 56), false)
	vector.DrawFilledRect(screen, x1-6, yTop+4, 1.5, tubeH-8, straightRGBA(255, 252, 240, 26), false)

	// 4. 3D brass end-caps
	for _, ey := range []float32{yTop - 7, yBot} {
		vector.DrawFilledRect(screen, x0-8, ey, inner+16, 7, straightRGBA(186, 142, 62, 248), false)
		vector.DrawFilledRect(screen, x0-8, ey, inner+16, 2.5, straightRGBA(248, 222, 144, 242), false)
		vector.DrawFilledRect(screen, x0-8, ey+4.5, inner+16, 2.5, straightRGBA(92, 62, 24, 235), false)
	}

	// 5. Top emblem socket jewel + active power symbol
	const jewelY = float32(172)
	vector.DrawFilledCircle(screen, cx, jewelY+1.5, 13.0, straightRGBA(16, 10, 6, 180), true)
	vector.DrawFilledCircle(screen, cx, jewelY, 12.2, straightRGBA(38, 24, 18, 246), true)
	ringClr := straightRGBA(222, 184, 98, 245)
	if g.pw.ticks > 0 {
		ringClr = straightRGBA(def.glow.R, def.glow.G, def.glow.B, 248)
		if blink {
			ringClr = straightRGBA(248, 86, 82, 250)
		}
	}
	vector.StrokeCircle(screen, cx, jewelY, 12.2, 2.0, ringClr, true)
	g.drawPowerSymbol(screen, symKind, cx, jewelY, 9.5)

	// 6. Top & bottom rounded walnut-gold pills
	shortNames := [7]string{"SHIELD", "LASER", "LASSO", "PIANO", "SHOCK", "FREEZE", "WARP"}
	topTxt := "POWER"
	botTxt := "READY"
	var botFg color.Color = color.RGBA{226, 214, 188, 240}
	bdClr := color.RGBA{222, 184, 98, 245}
	if g.pw.ticks > 0 {
		topTxt = shortNames[symKind]
		botTxt = fmt.Sprintf("%.1fs", float64(g.pw.ticks)/60.0)
		botFg = def.glow
		bdClr = def.glow
		if blink {
			bdClr = color.RGBA{244, 92, 86, 248}
			botFg = color.RGBA{255, 206, 198, 255}
		}
	}
	face := g.hudLabelFace()
	drawRoundedPill(screen, face, topTxt, float64(cx), 148, 66, 22, color.RGBA{34, 24, 18, 242}, bdClr, color.RGBA{252, 242, 214, 255})
	drawRoundedPill(screen, face, botTxt, float64(cx), 558, 66, 22, color.RGBA{34, 24, 18, 242}, bdClr, botFg)
}

// drawSpeedMeter renders a second vertical brushed-walnut & antique-gold logarithmic speed tube
// beside the power meter on Levels 1-6 so rooster-driven speed escalation is immediately legible.
func (g *game) drawSpeedMeter(screen *ebiten.Image) {
	const (
		cx    = float32(94)
		x0    = float32(84)
		x1    = float32(104)
		inner = x1 - x0 // 20 px glass column
		yTop  = float32(188)
		yBot  = float32(532)
		tubeH = yBot - yTop // 344 px
	)
	t := float64(g.frames) * stepSec
	frac := 0.0
	if g.factor > 0 {
		frac = math.Min(1.0, math.Log2(1.0+float64(g.factor))/5.0)
	}
	eff := effectiveSpeedFactor(g.factor)
	mult := 1.0 + eff*0.18
	fillH := float32(frac) * tubeH
	fillY := yBot - fillH

	ensureUITextures()
	vector.DrawFilledRect(screen, x0-4, yTop-2, inner+14, tubeH+14, straightRGBA(10, 6, 4, 118), false)
	vector.DrawFilledRect(screen, x0-7, yTop-6, inner+14, tubeH+12, straightRGBA(38, 24, 16, 246), false)
	drawGrainOverlay(screen, uiBrushedGrain, x0-7, yTop-6, inner+14, tubeH+12, 0.32)
	bdClr := color.RGBA{128, 212, 198, 242}
	if frac >= 0.72 {
		bdClr = color.RGBA{242, 118, 86, 246}
	} else if frac >= 0.42 {
		bdClr = color.RGBA{242, 196, 92, 244}
	}
	vector.StrokeRect(screen, x0-7, yTop-6, inner+14, tubeH+12, 2.2, withAlpha(bdClr, bdClr.A), false)
	vector.StrokeRect(screen, x0-2, yTop-2, inner+4, tubeH+4, 1.2, straightRGBA(136, 102, 52, 210), false)
	// Dark chamber & logarithmic guide ticks (factor = 1, 3, 7, 15)
	vector.DrawFilledRect(screen, x0, yTop, inner, tubeH, straightRGBA(18, 18, 22, 232), false)
	for _, lvTick := range [4]float64{0.2, 0.4, 0.6, 0.8} {
		ty := yBot - float32(lvTick)*tubeH
		vector.StrokeLine(screen, x0+1, ty, x0+8, ty, 1.2, straightRGBA(198, 188, 156, 112), false)
		vector.StrokeLine(screen, x1-8, ty, x1-1, ty, 1.2, straightRGBA(198, 188, 156, 112), false)
	}
	// Logarithmic liquid gradient: teal-emerald -> amber -> flame coral
	lerpU8 := func(a, b uint8, u float64) uint8 {
		return uint8(float64(a) + (float64(b)-float64(a))*u)
	}
	if fillH > 2 {
		const bandH = float32(6)
		for by := yBot; by > fillY; by -= bandH {
			topY := by - bandH
			if topY < fillY {
				topY = fillY
			}
			u := float64(yBot-topY) / float64(tubeH)
			var c color.RGBA
			if u < 0.5 {
				k := u * 2.0
				c = color.RGBA{lerpU8(42, 240, k), lerpU8(198, 194, k), lerpU8(178, 74, k), 240}
			} else {
				k := (u - 0.5) * 2.0
				c = color.RGBA{lerpU8(240, 238, k), lerpU8(194, 84, k), lerpU8(74, 72, k), 242}
			}
			vector.DrawFilledRect(screen, x0, topY, inner, by-topY, withAlpha(c, c.A), false)
		}
		// Subtle shimmer band
		sweepY := yBot - float32(math.Mod(t*0.7+frac*0.4, 1.0))*fillH
		if sweepY >= fillY+4 && sweepY <= yBot-4 {
			vector.DrawFilledRect(screen, x0, sweepY-5, inner, 10, straightRGBA(255, 248, 226, 42), false)
		}
		vector.StrokeLine(screen, x0, fillY, x1, fillY, 2.0, straightRGBA(255, 250, 232, 220), vecAA())
	}
	vector.DrawFilledRect(screen, x0, yTop+2, 3, tubeH-4, straightRGBA(8, 6, 12, 85), false)
	vector.DrawFilledRect(screen, x0+3, yTop+4, 2.5, tubeH-8, straightRGBA(255, 252, 240, 52), false)
	for _, ey := range []float32{yTop - 7, yBot} {
		vector.DrawFilledRect(screen, x0-8, ey, inner+16, 7, straightRGBA(186, 142, 62, 248), false)
		vector.DrawFilledRect(screen, x0-8, ey, inner+16, 2.5, straightRGBA(248, 222, 144, 242), false)
		vector.DrawFilledRect(screen, x0-8, ey+4.5, inner+16, 2.5, straightRGBA(92, 62, 24, 235), false)
	}
	face := g.hudLabelFace()
	drawRoundedPill(screen, face, "SPEED", float64(cx), 148, 60, 22, color.RGBA{34, 24, 18, 242}, bdClr, color.RGBA{252, 242, 214, 255})
	drawRoundedPill(screen, face, fmt.Sprintf("%.1fx", mult), float64(cx), 558, 60, 22, color.RGBA{34, 24, 18, 242}, bdClr, bdClr)
}
