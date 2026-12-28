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
	xr := 0.0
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

// spawnGoatMelodyPhrase spawns the next measure of the 64-measure symphony-scroll
// composition 1:1 as goats (single notes in M0-15, full quartet M16-39, 500px walk-down M40-42, solo Violin M56-63).
func (g *game) spawnGoatMelodyPhrase() {
	if g.controls().isMobile() && len(g.extraGoats) >= 10 {
		return
	}
	xr := 0.0
	for _, eg := range g.extraGoats {
		xr = math.Max(xr, eg.x)
	}
	curX := math.Max(1280, xr+34)
	vx := -205.0 // match symphony-scroll's exact -205 px/s composition pacing
	type note struct {
		step int
		dur  int // 0=16th, 1=8th, 2=quarter, 3=half, 4=whole
	}
	score := [][]note{
		// M0-7: Single-note Cello/Viola exposition
		{{7, 4}, {4, 0}, {5, 0}, {-1, 1}, {7, 0}, {5, 0}, {4, 0}, {9, 4}},
		{{-1, 1}, {9, 4}, {4, 0}, {5, 0}, {7, 0}, {-1, 0}, {5, 0}, {7, 0}, {11, 3}},
		{{10, 4}, {3, 0}, {5, 0}, {7, 0}, {5, 0}, {-1, 1}, {3, 0}, {5, 0}, {12, 3}},
		{{11, 4}, {-1, 1}, {4, 0}, {6, 0}, {8, 0}, {6, 0}, {4, 0}, {14, 4}},
		{{14, 3}, {12, 1}, {11, 1}, {10, 3}, {-1, 1}, {9, 1}, {7, 1}, {9, 4}},
		{{11, 3}, {10, 1}, {9, 1}, {7, 3}, {-1, 1}, {5, 0}, {4, 0}, {7, 4}},
		{{9, 0}, {10, 0}, {11, 0}, {12, 0}, {14, 3}, {-1, 1}, {12, 1}, {11, 1}, {9, 3}},
		{{11, 3}, {9, 1}, {7, 1}, {6, 3}, {-1, 2}, {4, 2}, {7, 4}},
		// M8-15: Sweet 8-measure Violin solo
		{{7, 3}, {9, 1}, {11, 2}, {10, 2}, {9, 3}, {-1, 1}},
		{{11, 2}, {12, 1}, {14, 2}, {12, 1}, {11, 2}, {9, 4}},
		{{7, 2}, {8, 1}, {9, 1}, {11, 3}, {9, 1}, {7, 2}, {6, 3}},
		{{4, 2}, {6, 1}, {7, 1}, {9, 2}, {11, 2}, {12, 3}, {-1, 1}},
		{{14, 3}, {12, 1}, {11, 1}, {10, 2}, {9, 2}, {11, 4}},
		{{12, 2}, {11, 1}, {9, 1}, {7, 2}, {5, 2}, {4, 4}},
		{{6, 2}, {7, 1}, {9, 1}, {11, 2}, {9, 1}, {7, 1}, {6, 3}},
		{{7, 4}, {-1, 2}, {9, 2}, {11, 4}},
		// M16-39: Full quartet build & climax
		{{4, 0}, {5, 0}, {7, 0}, {5, 0}, {4, 0}, {5, 0}, {7, 1}, {9, 2}},
		{{5, 0}, {7, 0}, {9, 0}, {7, 0}, {5, 0}, {7, 0}, {9, 1}, {11, 2}},
		{{7, 0}, {9, 0}, {11, 0}, {9, 0}, {7, 0}, {9, 0}, {11, 1}, {12, 2}},
		{{9, 1}, {11, 1}, {12, 2}, {14, 2}, {12, 1}, {11, 1}, {9, 3}},
		{{7, 0}, {9, 0}, {10, 0}, {11, 0}, {12, 2}, {11, 1}, {9, 1}, {7, 3}},
		{{11, 2}, {12, 1}, {14, 1}, {12, 2}, {11, 1}, {9, 1}, {11, 3}},
		{{9, 0}, {11, 0}, {12, 0}, {14, 0}, {12, 1}, {11, 1}, {9, 2}, {7, 2}},
		{{11, 3}, {12, 1}, {14, 2}, {11, 2}, {9, 4}},
		{{7, 1}, {9, 1}, {11, 1}, {12, 1}, {14, 3}, {12, 1}, {11, 2}},
		{{9, 2}, {11, 1}, {12, 1}, {14, 4}, {-1, 1}},
		{{14, 0}, {12, 0}, {14, 0}, {12, 0}, {11, 1}, {12, 1}, {14, 3}, {11, 2}},
		{{12, 0}, {11, 0}, {12, 0}, {11, 0}, {9, 1}, {11, 1}, {12, 3}, {9, 2}},
		{{14, 1}, {12, 1}, {11, 1}, {9, 1}, {11, 0}, {12, 0}, {14, 0}, {12, 0}, {14, 4}},
		{{11, 2}, {14, 2}, {12, 1}, {11, 1}, {9, 2}, {7, 3}},
		{{9, 0}, {11, 0}, {12, 0}, {14, 0}, {12, 1}, {14, 1}, {11, 2}, {9, 2}},
		{{14, 3}, {12, 1}, {11, 1}, {9, 2}, {7, 2}, {11, 4}},
		{{12, 2}, {11, 1}, {9, 1}, {7, 2}, {6, 2}, {4, 3}},
		{{7, 4}, {9, 2}, {11, 2}, {14, 4}},
		{{11, 3}, {9, 2}, {7, 3}, {-1, 1}},
		{{9, 3}, {7, 2}, {6, 3}, {-1, 1}},
		{{7, 4}, {4, 3}, {-1, 2}},
		{{6, 3}, {4, 3}, {2, 4}},
		{{4, 4}, {-1, 2}, {0, 4}},
		{{0, 4}, {-1, 3}},
		// M40-42: 3 lonely Violin walk-down goats
		{{7, 4}},
		{{6, 4}},
		{{5, 4}},
		// M43-63: F-minor reprise -> solo Violin ending
		{{4, 2}, {5, 1}, {7, 1}, {9, 3}, {7, 1}, {5, 1}, {4, 2}},
		{{5, 1}, {7, 1}, {9, 2}, {11, 2}, {9, 1}, {7, 1}, {5, 3}},
		{{7, 0}, {9, 0}, {11, 0}, {9, 0}, {7, 2}, {5, 1}, {4, 1}, {7, 3}},
		{{9, 2}, {11, 1}, {12, 1}, {14, 3}, {12, 1}, {11, 1}, {9, 2}},
		{{11, 0}, {12, 0}, {14, 0}, {12, 0}, {11, 1}, {9, 1}, {7, 2}, {5, 2}},
		{{7, 3}, {9, 1}, {11, 1}, {12, 2}, {11, 2}, {9, 3}},
		{{4, 0}, {5, 0}, {7, 0}, {5, 0}, {4, 1}, {7, 1}, {9, 2}, {11, 2}},
		{{12, 2}, {11, 1}, {9, 1}, {7, 2}, {6, 2}, {4, 3}},
		{{9, 1}, {11, 1}, {12, 2}, {14, 2}, {12, 1}, {11, 1}, {9, 3}},
		{{14, 0}, {12, 0}, {11, 0}, {9, 0}, {11, 2}, {9, 2}, {7, 3}},
		{{7, 2}, {9, 1}, {11, 1}, {12, 3}, {11, 1}, {9, 1}, {7, 2}},
		{{11, 3}, {9, 2}, {7, 1}, {5, 1}, {4, 3}, {-1, 1}},
		{{4, 0}, {5, 0}, {7, 0}, {9, 0}, {11, 2}, {12, 2}, {14, 3}},
		{{12, 1}, {11, 1}, {9, 2}, {7, 2}, {5, 1}, {4, 1}, {7, 3}},
		{{9, 2}, {11, 1}, {12, 1}, {14, 3}, {11, 2}, {9, 2}},
		{{11, 3}, {9, 1}, {7, 1}, {5, 2}, {4, 2}, {2, 3}},
		{{4, 3}, {5, 2}, {7, 3}, {-1, 1}},
		{{7, 3}, {4, 2}, {2, 3}, {-1, 1}},
		{{4, 4}, {0, 4}, {-1, 2}},
		{{0, 4}, {-1, 4}},
		{{2, 4}, {0, 4}, {-1, 2}},
		{{0, 4}, {-1, 4}},
	}
	durGap := [5]float64{24, 46, 74, 108, 144}
	durScale := [5]float64{0.62, 0.82, 1.02, 1.26, 1.50}
	durTicks := [5]int{22, 34, 52, 84, 120}
	melodyMidi := [15]int32{57, 59, 60, 62, 64, 65, 67, 69, 71, 72, 74, 76, 77, 79, 81}
	m := g.songMeasure % len(score)
	g.songMeasure++
	if m >= 40 && m <= 42 {
		walkMidi := [3]int32{69, 68, 67}
		g.extraGoats = append(g.extraGoats, entity{
			x: curX + 260, y: 360 + float64(m-40)*24, vx: vx, scale: 1.6,
			ch: 0, midi: walkMidi[m-40], vel: 116, dur: 240,
		})
		return
	}
	keyShift := int32(0)
	if m >= 30 && m < 50 {
		keyShift = -2
	} else if m >= 50 && m < 57 {
		keyShift = +2
	}
	type chord struct{ bass, cello, viola int32 }
	var prog [8]chord
	switch {
	case m >= 43 && m < 50:
		prog = [8]chord{
			{41, 56, 65}, {37, 53, 61}, {34, 53, 62}, {36, 52, 64},
			{41, 53, 68}, {39, 55, 63}, {37, 56, 65}, {36, 55, 64},
		}
	case m >= 50 && m < 57:
		prog = [8]chord{
			{34, 53, 62}, {36, 55, 64}, {38, 57, 65}, {33, 55, 64},
			{34, 58, 65}, {31, 55, 62}, {33, 52, 61}, {38, 57, 65},
		}
	default:
		prog = [8]chord{
			{38, 53, 62}, {34, 53, 62}, {31, 55, 62}, {33, 52, 61},
			{41, 53, 65}, {36, 55, 64}, {31, 53, 62}, {33, 55, 61},
		}
	}
	chd := prog[m%8]

	leadCh := int32(0)
	switch {
	case m <= 3:
		leadCh = 2 // Cello opening
	case m <= 7:
		leadCh = 1 // Viola answer
	case m >= 18 && m <= 21:
		leadCh = 2 // Violin rests; Cello carries build
	case m >= 34 && m <= 37:
		leadCh = 1 // Violin rests; Viola releases tension
	case m >= 47 && m <= 51:
		leadCh = 2 // Violin rests during reprise echoes
	}

	phrase := score[m]
	for k, nt := range phrase {
		if nt.step < 0 {
			curX += durGap[nt.dur]
			continue
		}
		midi := melodyMidi[nt.step] + keyShift
		switch leadCh {
		case 2:
			midi -= 14
		case 1:
			midi -= 7
			if midi > 72 {
				midi -= 12
			}
		case 0:
			if midi > 81 {
				midi -= 12
			}
		}
		vel := int32(104)
		if nt.dur == 0 {
			vel = 94
		} else if nt.dur >= 3 {
			vel = 118
		}
		g.extraGoats = append(g.extraGoats, entity{
			x: curX, y: 637 - float64(nt.step)*32.0, vx: vx, scale: durScale[nt.dur],
			ch: leadCh, midi: midi, vel: vel, dur: durTicks[nt.dur],
		})
		if k%2 == 0 && m >= 16 && m < 56 {
			bassNote := chd.bass
			if k%4 == 2 {
				bassNote += 7
				if bassNote > 50 {
					bassNote -= 12
				}
			}
			celloNote := chd.cello
			if k%4 == 2 {
				celloNote += 3
				if m >= 26 && m <= 33 {
					celloNote += 4
				}
			}
			g.extraGoats = append(g.extraGoats, entity{
				x: curX, y: 637 - float64(m%8)*20.0, vx: vx, scale: durScale[3],
				ch: 3, midi: bassNote, vel: 122, dur: durTicks[2],
			})
			g.extraGoats = append(g.extraGoats, entity{
				x: curX, y: 580 - float64(m%8)*20.0, vx: vx, scale: durScale[2],
				ch: 2, midi: celloNote, vel: 112, dur: durTicks[2],
			})
		}
		if ((m >= 4 && m <= 7) || (m >= 16 && m <= 25) || (m >= 34 && m <= 37) || (m >= 46 && m <= 52)) && k%2 == 1 {
			g.extraGoats = append(g.extraGoats, entity{
				x: curX, y: 520, vx: vx, scale: 0.6,
				ch: 4, midi: chd.viola, vel: 106, dur: 28,
			})
		}
		curX += durGap[nt.dur]
	}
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
		// Negative land stampede: tall 5-goat stacks pour in while in classic mode.
		pg = 0.35
		maxGoats = 12
	}
	if maxGoats == 0 && maxN == 0 {
		return
	}
	if len(g.extraGoats) < maxGoats && rand.Float64() < pg {
		if g.isFinalLevel() && g.classicFlip {
			g.spawnGoatMelodyPhrase()
		} else {
			g.spawnExtraGoat()
		}
	}
	if len(g.extraRoosters) < maxN && rand.Float64() < pr {
		if g.isFinalLevel() && rand.Float64() < 0.55 {
			g.spawnRoosterCluster()
		} else {
			g.spawnExtraRooster()
		}
	}
}

// spawnRoosterCluster spawns a musical 3-4 rooster chord/arpeggio formation.
func (g *game) spawnRoosterCluster() {
	baseX := 1480.0
	baseY := 270 + rand.Float64()*140
	vx := roosterBaseVX * (0.95 + rand.Float64()*0.25)
	for k := 0; k < 4; k++ {
		r := extraRooster{
			e:     entity{x: baseX + float64(k)*78, y: baseY + float64(k%2)*48 - 24, vx: vx},
			baseY: baseY + float64(k%2)*48 - 24,
			amp:   26,
			freq:  2.4,
			phase: float64(k) * 0.65,
		}
		g.extraRoosters = append(g.extraRoosters, r)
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
			g.triggerCelebrate(34)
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
			if g.curLv() == 6 && g.theme.bigAirActive {
				g.defeatGoatWithKind(i, powerFreeze)
				return
			}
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
