package main

import (
	"image/color"
	"math"
	"math/rand"
	"strconv"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/vector"
)

// Difficulty ramp: from Level 2 onward, extra goats and roosters join the main pair at random,
// with per-second spawn chances and concurrency caps that grow each level. Respawns of the main
// goat and rooster are also delayed by a random gap so arrivals are not a fixed conveyor belt.
//
// Fairness invariant for goats: any two goats are either a tight "pair" (110-190 px apart, cleared
// by one jump) or at least safeGoatGap() apart (time to land and jump again). Followers match the
// speed of the goat ahead when inside the safe gap, so brakes/charges cannot squeeze them into the
// unjumpable band, and the main goat's brake/charge/hop tricks are suppressed while extras are near.

const (
	goatPairMin = 110.0
	goatPairMax = 190.0
)

type extraRooster struct {
	e       entity
	baseY   float64
	age     float64
	amp     float64
	freq    float64
	phase   float64
	caught  bool
	entered bool
}

func (g *game) curLv() int {
	return ((g.level - 1) % 7) + 1
}

// extraSpawnChance returns the per-second spawn probability for extra goats and roosters and the
// maximum number of simultaneous extras of each kind. L1 has none; L7 is busy but survivable.
func extraSpawnChance(level int) (goat, rooster float64, maxExtra int) {
	lv := ((level - 1) % 7) + 1
	if lv <= 1 {
		return 0, 0, 0
	}
	goat = 0.015 + 0.015*float64(lv-1)    // L2 3.0%/s .. L7 10.5%/s
	rooster = 0.020 + 0.015*float64(lv-1) // L2 3.5%/s .. L7 11.0%/s
	maxExtra = 1
	if lv >= 5 {
		maxExtra = 2
	}
	return goat, rooster, maxExtra
}

// respawnDelaySec is a random pause before the main goat/rooster comes back; shorter on later levels.
func (g *game) respawnDelaySec() float64 {
	maxD := 2.4 - 0.22*float64(g.curLv()-1) // L1 up to 2.4s .. L7 up to 1.1s
	return 0.15 + rand.Float64()*maxD
}

func (g *game) goatSpeed() float64 {
	return -(haterBaseVX*g.levelSpeedScale() + float64(g.factor)*haterFactorVX)
}

// safeGoatGap is the spacing that leaves time to land (~1.67s airtime) and jump again.
func (g *game) safeGoatGap() float64 {
	return g.goatSpeed() * 1.9
}

// goatXs returns the x of every goat; index -1 maps to the main goat at position 0.
func (g *game) goatXs(skip int) []float64 {
	xs := make([]float64, 0, len(g.extraGoats)+1)
	if skip != -1 {
		xs = append(xs, g.hater.x)
	}
	for i, eg := range g.extraGoats {
		if i != skip {
			xs = append(xs, eg.x)
		}
	}
	return xs
}

// fairGoatX nudges a spawn x rightward until its gap to every other goat is a pair or safe.
func (g *game) fairGoatX(x float64, skip int) float64 {
	safe := g.safeGoatGap()
	others := g.goatXs(skip)
	for iter := 0; iter < 10; iter++ {
		moved := false
		for _, gx := range others {
			ad := math.Abs(x - gx)
			if ad < goatPairMin || (ad > goatPairMax && ad < safe) {
				if gx+safe > x {
					x = gx + safe
					moved = true
				}
			}
		}
		if !moved {
			break
		}
	}
	return x
}

func (g *game) goatsNear(x, dist float64, skip int) int {
	n := 0
	for _, gx := range g.goatXs(skip) {
		if math.Abs(gx-x) < dist {
			n++
		}
	}
	return n
}

func (g *game) spawnExtraGoat() {
	xr := g.hater.x
	for _, eg := range g.extraGoats {
		xr = math.Max(xr, eg.x)
	}
	cand := math.Max(1600, xr+g.safeGoatGap()+rand.Float64()*260)
	// Sometimes send a tight pair right behind the last goat (one jump clears both).
	if xr > worldW-150 && g.goatsNear(xr, 260, -2) == 1 && rand.Float64() < 0.40 {
		cand = xr + goatPairMin + 10 + rand.Float64()*60
	}
	x := g.fairGoatX(cand, -2)
	g.extraGoats = append(g.extraGoats, entity{x: x, y: 637, vx: -g.goatSpeed()})
}

func (g *game) spawnExtraRooster() {
	// Varied lanes, speeds, and bob patterns so extras come at you differently than the main rooster.
	r := extraRooster{
		e:     entity{x: 1450 + rand.Float64()*350, vx: roosterBaseVX * (0.85 + rand.Float64()*0.45)},
		baseY: 240 + rand.Float64()*230,
		amp:   25 + rand.Float64()*70,
		freq:  1.5 + rand.Float64()*2.2,
		phase: rand.Float64() * 2 * math.Pi,
	}
	r.e.y = r.baseY
	g.extraRoosters = append(g.extraRoosters, r)
}

func (g *game) rollExtraSpawns() {
	pg, pr, maxN := extraSpawnChance(g.level)
	maxGoats := maxN
	if g.isFinalLevel() && g.classicFlip {
		// Negative land stampede: lots more goats pour in while rainbow power is active.
		pg = 0.35
		maxGoats = 5
	}
	if maxGoats == 0 && maxN == 0 {
		return
	}
	if len(g.extraGoats) < maxGoats && rand.Float64() < pg {
		g.spawnExtraGoat()
	}
	if len(g.extraRoosters) < maxN && rand.Float64() < pr {
		g.spawnExtraRooster()
	}
}

func (g *game) updateExtras() {
	safe := g.safeGoatGap()
	baseVX := -g.goatSpeed()
	kept := g.extraGoats[:0]
	for i := range g.extraGoats {
		eg := g.extraGoats[i]
		// Find the goat directly ahead (smaller x) and match its speed when inside the safe gap.
		leaderX, leaderVX, found := 0.0, 0.0, false
		consider := func(x, vx float64) {
			if x < eg.x && (!found || x > leaderX) {
				leaderX, leaderVX, found = x, vx, true
			}
		}
		consider(g.hater.x, g.hater.vx)
		for j, o := range g.extraGoats {
			if j != i {
				consider(o.x, o.vx)
			}
		}
		vx := baseVX
		if found && eg.x-leaderX < safe && leaderVX > vx {
			vx = leaderVX
		}
		eg.vx = vx
		eg.x += vx * stepSec
		if eg.x >= -300 {
			kept = append(kept, eg)
		}
	}
	g.extraGoats = kept

	px, py := g.pinkiePos()
	keptR := g.extraRoosters[:0]
	for _, r := range g.extraRoosters {
		if r.caught {
			r.e.y += r.e.vy * stepSec
			r.e.vy *= 1 + 12*stepSec
			if r.e.y > -200 {
				keptR = append(keptR, r)
			}
			continue
		}
		r.age += stepSec
		r.e.x += r.e.vx * g.levelSpeedScale() * stepSec
		r.e.y = math.Max(195, math.Min(520, r.baseY+r.amp*math.Sin(r.freq*r.age+r.phase)))
		if !r.entered && r.e.x < worldW-30 {
			r.entered = true
			g.roundRoosterSeen++
		}
		if intersectsAABB(r.e.x, r.e.y, roosterBox, px, py, donkeyBox) {
			r.caught = true
			r.e.vy = roosterRiseVY
			earned := g.roosterValue()
			g.recordRoosterRun()
			g.streak++
			g.score += earned
			g.roundRoosterPts += earned
			g.roundRoosterCount++
			g.enableNextGoldenSticker()
			g.events = append(g.events, "coin")
			if g.score > g.highScore {
				g.highScore = g.score
				saveHighScore(g.highScore)
			}
		}
		if r.e.x >= -300 {
			keptR = append(keptR, r)
		}
	}
	g.extraRoosters = keptR
}

func (g *game) checkExtraGoatCollision() {
	if g.phase != phasePlaying {
		return
	}
	px, py := g.pinkiePos()
	for i, eg := range g.extraGoats {
		if intersectsAABB(eg.x, eg.y, goatBox, px, py, donkeyBox) {
			if g.powerActive() {
				g.defeatGoat(i)
				return
			}
			g.takeHit()
			return
		}
	}
}

func (g *game) clearExtras() {
	g.extraGoats = g.extraGoats[:0]
	g.extraRoosters = g.extraRoosters[:0]
}

func (g *game) drawExtras(screen *ebiten.Image, ox, oy float64) {
	for i, eg := range g.extraGoats {
		x, y := eg.x+ox, eg.y+oy
		if g.assets != nil && g.assets.hater != nil {
			op := &ebiten.DrawImageOptions{}
			op.Filter = ebiten.FilterLinear
			op.GeoM.Translate(-48, -72)
			op.GeoM.Translate(x, y+36)
			screen.DrawImage(g.assets.haterFrame(g.frames+7*(i+1)), op)
			continue
		}
		vector.DrawFilledRect(screen, float32(x-42), float32(y-36), 84, 72, terracottaColor, false)
	}
	for i, r := range g.extraRoosters {
		x, y := r.e.x+ox, r.e.y+oy
		if g.assets != nil && g.assets.coin != nil {
			op := &ebiten.DrawImageOptions{}
			op.Filter = ebiten.FilterLinear
			op.GeoM.Translate(-36, -36)
			if r.caught {
				op.GeoM.Scale(1.2, 1.2)
			}
			op.GeoM.Translate(x, y)
			screen.DrawImage(g.assets.coinFrame(g.frames+5*(i+1)), op)
			if !r.caught {
				drawPillBadge(screen, g.labelFace(), strconv.Itoa(g.roosterValue()), x, y+52, roosterYellow, inkColor)
			}
			continue
		}
		vector.DrawFilledCircle(screen, float32(x), float32(y), 28, color.RGBA{255, 230, 0, 255}, true)
	}
}
