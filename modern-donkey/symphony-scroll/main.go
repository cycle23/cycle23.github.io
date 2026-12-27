package main

import (
	"bytes"
	_ "embed"
	"encoding/binary"
	"fmt"
	"image/color"
	"log"
	"math"
	"os"
	"sync"
	"time"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/audio"
	"github.com/hajimehoshi/ebiten/v2/ebitenutil"
	"github.com/hajimehoshi/ebiten/v2/inpututil"
	"github.com/hajimehoshi/ebiten/v2/vector"
	"github.com/sinshu/go-meltysynth/meltysynth"
)

//go:embed GeneralUser-GS.sf2
var sf2Bytes []byte

const (
	screenW    = 1280
	screenH    = 720
	playheadX  = 200.0
	scrollVX   = -185.0 // natural, unhurried string-quartet chamber tempo
	sampleRate = 44100
)

type nSpec struct {
	step int
	dur  int // 0=16th, 1=8th, 2=quarter, 3=half, 4=whole
}

// 65-measure (M0..M64) D-minor / F-minor string quartet score.
var quartetScore = [][]nSpec{
	// M0-3: Intimate Solo Cello exposition (warm tenor-cello voice)
	{{7, 4}, {4, 0}, {5, 0}, {-1, 1}, {7, 0}, {5, 0}, {4, 0}, {9, 4}},
	{{-1, 1}, {9, 4}, {4, 0}, {5, 0}, {7, 0}, {-1, 0}, {5, 0}, {7, 0}, {11, 3}},
	{{10, 4}, {3, 0}, {5, 0}, {7, 0}, {5, 0}, {-1, 1}, {3, 0}, {5, 0}, {12, 3}},
	{{11, 4}, {-1, 1}, {4, 0}, {6, 0}, {8, 0}, {6, 0}, {4, 0}, {14, 4}},
	// M4-7: Dark velvety Viola answers with Cello resonant pedal underneath
	{{14, 3}, {12, 1}, {11, 1}, {10, 3}, {-1, 1}, {9, 1}, {7, 1}, {9, 4}},
	{{11, 3}, {10, 1}, {9, 1}, {7, 3}, {-1, 1}, {5, 0}, {4, 0}, {7, 4}},
	{{9, 0}, {10, 0}, {11, 0}, {12, 0}, {14, 3}, {-1, 1}, {12, 1}, {11, 1}, {9, 3}},
	{{11, 3}, {9, 1}, {7, 1}, {6, 3}, {-1, 2}, {4, 2}, {7, 4}},
	// M8-15: Singing 8-measure Solo Violin (continuous single-instrument phrasing)
	{{7, 3}, {9, 1}, {11, 2}, {10, 2}, {9, 3}, {-1, 1}},
	{{11, 2}, {12, 1}, {14, 2}, {12, 1}, {11, 2}, {9, 4}},
	{{7, 2}, {8, 1}, {9, 1}, {11, 3}, {9, 1}, {7, 2}, {6, 3}},
	{{4, 2}, {6, 1}, {7, 1}, {9, 2}, {11, 2}, {12, 3}, {-1, 1}},
	{{14, 3}, {12, 1}, {11, 1}, {10, 2}, {9, 2}, {11, 4}},
	{{12, 2}, {11, 1}, {9, 1}, {7, 2}, {5, 2}, {4, 4}},
	{{6, 2}, {7, 1}, {9, 1}, {11, 2}, {9, 1}, {7, 1}, {6, 3}},
	{{7, 4}, {-1, 2}, {9, 2}, {11, 4}},
	// M16-25: Quartet build — Violin sings continuously, Viola harmonies, Cello+Bass enter, Pizzicato offbeat accompaniment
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
	// M26-33: Full String Quartet climax
	{{14, 0}, {12, 0}, {14, 0}, {12, 0}, {11, 1}, {12, 1}, {14, 3}, {11, 2}},
	{{12, 0}, {11, 0}, {12, 0}, {11, 0}, {9, 1}, {11, 1}, {12, 3}, {9, 2}},
	{{14, 1}, {12, 1}, {11, 1}, {9, 1}, {11, 0}, {12, 0}, {14, 0}, {12, 0}, {14, 4}},
	{{11, 2}, {14, 2}, {12, 1}, {11, 1}, {9, 2}, {7, 3}},
	{{9, 0}, {11, 0}, {12, 0}, {14, 0}, {12, 1}, {14, 1}, {11, 2}, {9, 2}},
	{{14, 3}, {12, 1}, {11, 1}, {9, 2}, {7, 2}, {11, 4}},
	{{12, 2}, {11, 1}, {9, 1}, {7, 2}, {6, 2}, {4, 3}},
	{{7, 4}, {9, 2}, {11, 2}, {14, 4}},
	// M34-39: Lyrical wind-down
	{{11, 3}, {9, 2}, {7, 3}, {-1, 1}},
	{{9, 3}, {7, 2}, {6, 3}, {-1, 1}},
	{{7, 4}, {4, 3}, {-1, 2}},
	{{6, 3}, {4, 3}, {2, 4}},
	{{4, 4}, {-1, 2}, {0, 4}},
	{{0, 4}, {-1, 3}},
	// M40-42: Lonely solo Violin walk-down (A4 -> Ab4 -> G4) with expressive G4 -> F4 pitch drop on M42
	{{7, 4}, {-1, 4}},
	{{7, 4}, {-1, 4}},
	{{7, 4}, {-1, 4}},
	// M43-56: F-minor reprise & grand quartet crescendo (14 measures)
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
	// M57-64: Intimate, lushly sustained solo Violin ending (8 measures)
	{{9, 2}, {11, 1}, {12, 1}, {14, 3}, {11, 2}, {9, 2}},
	{{11, 3}, {9, 1}, {7, 1}, {5, 2}, {4, 2}, {2, 3}},
	{{4, 3}, {5, 2}, {7, 3}, {-1, 1}},
	{{7, 3}, {4, 2}, {2, 3}, {-1, 1}},
	{{4, 4}, {0, 4}, {-1, 2}},
	{{0, 4}, {-1, 4}},
	{{2, 4}, {0, 4}, {-1, 2}},
	{{0, 4}, {-1, 4}},
}

type biquad struct {
	b0, b1, b2, a1, a2 float64
	x1, x2, y1, y2     float64
}

func newPeakingEQ(freq, q, gainDB float64) biquad {
	a := math.Pow(10, gainDB/40.0)
	w0 := 2 * math.Pi * freq / float64(sampleRate)
	alpha := math.Sin(w0) / (2 * q)
	a0 := 1 + alpha/a
	return biquad{
		b0: (1 + alpha*a) / a0,
		b1: (-2 * math.Cos(w0)) / a0,
		b2: (1 - alpha*a) / a0,
		a1: (-2 * math.Cos(w0)) / a0,
		a2: (1 - alpha/a) / a0,
	}
}

func newHighShelf(freq, q, gainDB float64) biquad {
	a := math.Pow(10, gainDB/40.0)
	w0 := 2 * math.Pi * freq / float64(sampleRate)
	cw, sw := math.Cos(w0), math.Sin(w0)
	alpha := sw / (2 * q)
	sq := 2 * math.Sqrt(a) * alpha
	a0 := (a + 1) - (a - 1)*cw + sq
	return biquad{
		b0: (a * ((a + 1) + (a - 1)*cw + sq)) / a0,
		b1: (-2 * a * ((a - 1) + (a + 1)*cw)) / a0,
		b2: (a * ((a + 1) + (a - 1)*cw - sq)) / a0,
		a1: (2 * ((a - 1) - (a + 1)*cw)) / a0,
		a2: ((a + 1) - (a - 1)*cw - sq) / a0,
	}
}

func (f *biquad) process(x float64) float64 {
	y := f.b0*x + f.b1*f.x1 + f.b2*f.x2 - f.a1*f.y1 - f.a2*f.y2
	f.x2, f.x1 = f.x1, x
	f.y2, f.y1 = f.y1, y
	return y
}

// bowedVoice drives one solo string instrument using its own meltysynth instance
// (sharing the read-only SoundFont) with two alternating MIDI channels (0 and 1).
// Alternating channels allow outgoing and incoming notes to crossfade smoothly
// via independent CC 11 expression envelopes without stepping on the outgoing tail.
type bowedVoice struct {
	synth     *meltysynth.Synthesizer
	ch        [2]int32
	active    int
	midi      [2]int32
	expr      [2]float64
	targetExp [2]float64
	fadeRate  [2]float64
	age       [2]int // ticks at 60 Hz
	durTicks  [2]int
	dying     [2]bool
	downBow   bool
	slurCount int
	lastPitch int32
	maxVel    int32
	vibMax    int32
	gain      float64
	eqL       []biquad
	eqR       []biquad
	lBuf      []float32
	rBuf      []float32
	isCello   bool
	isPizz    bool
	pitchBend float64
}

func newBowedVoice(sf *meltysynth.SoundFont, patch, pan, reverb, maxVel, vibMax int32, gain float64, eq []biquad, isCello, isPizz bool) *bowedVoice {
	settings := meltysynth.NewSynthesizerSettings(sampleRate)
	synth, err := meltysynth.NewSynthesizer(sf, settings)
	if err != nil {
		log.Fatal(err)
	}
	bv := &bowedVoice{
		synth:   synth,
		ch:      [2]int32{0, 1},
		downBow: true,
		maxVel:  maxVel,
		vibMax:  vibMax,
		gain:    gain,
		eqL:     append([]biquad(nil), eq...),
		eqR:     append([]biquad(nil), eq...),
		isCello: isCello,
		isPizz:  isPizz,
	}
	for _, c := range bv.ch {
		synth.ProcessMidiMessage(c, 0xC0, patch, 0)
		synth.ProcessMidiMessage(c, 0xB0, 7, 120)
		synth.ProcessMidiMessage(c, 0xB0, 10, pan)
		synth.ProcessMidiMessage(c, 0xB0, 91, reverb)
		synth.ProcessMidiMessage(c, 0xB0, 1, 0)
		synth.ProcessMidiMessage(c, 0xB0, 11, 112)
	}
	return bv
}

func (bv *bowedVoice) setVolume(vol int32) {
	if vol < 0 {
		vol = 0
	} else if vol > 127 {
		vol = 127
	}
	for _, c := range bv.ch {
		bv.synth.ProcessMidiMessage(c, 0xB0, 7, vol)
	}
}

func (bv *bowedVoice) trigger(midi, vel int32, holdTicks int, slurred bool) {
	if bv.isPizz {
		// Pizzicato pluck: simple single-channel pluck with full natural ring
		c := bv.ch[0]
		bv.synth.ProcessMidiMessage(c, 0xB0, 11, 115)
		bv.synth.NoteOn(c, midi, vel)
		bv.midi[0] = midi
		bv.age[0] = 0
		bv.durTicks[0] = holdTicks
		bv.dying[0] = false
		return
	}

	oldSlot := bv.active
	newSlot := 1 - bv.active
	bv.active = newSlot

	// Same pitch must always change bow direction (real string physics)
	if midi == bv.lastPitch {
		slurred = false
	}
	// Limit continuous slurs to 3-4 notes before reversing bow direction
	if slurred {
		bv.slurCount++
		if bv.slurCount > 3 {
			slurred = false
			bv.slurCount = 0
		}
	} else {
		bv.slurCount = 0
	}

	// Clean any lingering note on newSlot before starting fresh
	if bv.midi[newSlot] > 0 {
		bv.synth.NoteOff(bv.ch[newSlot], bv.midi[newSlot])
		bv.midi[newSlot] = 0
	}

	// Smoothly crossfade out the previous note on oldSlot
	if bv.midi[oldSlot] > 0 {
		bv.dying[oldSlot] = true
		bv.targetExp[oldSlot] = 0
		if slurred {
			bv.fadeRate[oldSlot] = 0.28 // ~55ms seamless fingerboard slur crossfade (at 60Hz)
		} else {
			bv.fadeRate[oldSlot] = 0.44 // ~30ms clean bow-direction change
		}
	}

	if !slurred {
		bv.downBow = !bv.downBow
	}

	v := vel
	if bv.isCello && slurred && math.Abs(float64(midi-bv.lastPitch)) <= 4 {
		// Keep stepwise Cello slurs just below GeneralUser-GS's Clo Attack threshold (69)
		// for silky fingerboard shifts without a percussive bow re-strike.
		v = 67
	} else {
		if bv.downBow && !slurred {
			v += 5
		} else if !bv.downBow && !slurred {
			v -= 4
		}
	}
	if v > bv.maxVel {
		v = bv.maxVel
	}
	if v < 54 {
		v = 54
	}

	// Expression envelope: gentle bow-pull bloom vs. seamless slur blend
	startExp, peakExp, rate := 76.0, 115.0, 0.36
	if slurred {
		startExp, peakExp, rate = 60.0, 112.0, 0.28
	} else if bv.downBow {
		startExp, peakExp, rate = 84.0, 119.0, 0.42
	}

	bv.expr[newSlot] = startExp
	bv.targetExp[newSlot] = peakExp
	bv.fadeRate[newSlot] = rate
	bv.dying[newSlot] = false
	bv.age[newSlot] = 0
	bv.durTicks[newSlot] = holdTicks
	bv.midi[newSlot] = midi
	bv.lastPitch = midi
	bv.pitchBend = 0

	c := bv.ch[newSlot]
	bv.synth.ProcessMidiMessage(c, 0xE0, 0, 64)
	bv.synth.ProcessMidiMessage(c, 0xB0, 11, int32(startExp))
	bv.synth.ProcessMidiMessage(c, 0xB0, 1, 0)
	bv.synth.NoteOn(c, midi, v)
}

func (bv *bowedVoice) releaseSoft() {
	bv.slurCount = 0
	for s := 0; s < 2; s++ {
		if bv.midi[s] > 0 {
			bv.dying[s] = true
			bv.targetExp[s] = 0
			bv.fadeRate[s] = 0.14 // natural ~220ms acoustic breath-out
		}
	}
}

func (bv *bowedVoice) hardStop() {
	bv.slurCount = 0
	bv.pitchBend = 0
	for s := 0; s < 2; s++ {
		if bv.midi[s] > 0 {
			bv.synth.NoteOff(bv.ch[s], bv.midi[s])
			bv.midi[s] = 0
			bv.dying[s] = false
		}
		bv.synth.ProcessMidiMessage(bv.ch[s], 0xE0, 0, 64)
	}
}

func (bv *bowedVoice) applyPitchDrop(target float64, slew float64) {
	s := bv.active
	if bv.midi[s] == 0 {
		return
	}
	bv.pitchBend += (target - bv.pitchBend) * slew
	val := int(8192 + bv.pitchBend)
	if val < 0 {
		val = 0
	} else if val > 16383 {
		val = 16383
	}
	bv.synth.ProcessMidiMessage(bv.ch[s], 0xE0, int32(val&0x7F), int32((val>>7)&0x7F))
}

// tick runs at 60 Hz to advance smooth bow-pressure, legato crossfades, and delayed vibrato.
func (bv *bowedVoice) tick() {
	if bv.isPizz {
		if bv.midi[0] > 0 {
			bv.age[0]++
			if bv.durTicks[0] > 0 && bv.age[0] >= bv.durTicks[0] {
				bv.synth.NoteOff(bv.ch[0], bv.midi[0])
				bv.midi[0] = 0
			}
		}
		return
	}
	for s := 0; s < 2; s++ {
		if bv.midi[s] == 0 {
			continue
		}
		bv.age[s]++
		c := bv.ch[s]
		if bv.dying[s] {
			bv.expr[s] += (0 - bv.expr[s]) * bv.fadeRate[s]
			bv.synth.ProcessMidiMessage(c, 0xB0, 11, int32(bv.expr[s]))
			if bv.expr[s] < 3.0 {
				bv.synth.NoteOff(c, bv.midi[s])
				bv.midi[s] = 0
				bv.dying[s] = false
			}
			continue
		}
		if bv.durTicks[s] > 0 && bv.age[s] >= bv.durTicks[s] {
			bv.dying[s] = true
			bv.targetExp[s] = 0
			bv.fadeRate[s] = 0.16
			continue
		}
		target := bv.targetExp[s]
		if bv.age[s] > 18 {
			// Gentle cantabile bow-pressure breath on sustained notes (>300ms)
			t := float64(bv.age[s]-18) / 60.0
			target = bv.targetExp[s] - 11.0*(1.0-math.Exp(-t*0.65)) + 3.5*math.Sin(t*2.1)
		}
		bv.expr[s] += (target - bv.expr[s]) * bv.fadeRate[s]
		if bv.expr[s] > 127 {
			bv.expr[s] = 127
		} else if bv.expr[s] < 1 {
			bv.expr[s] = 1
		}
		bv.synth.ProcessMidiMessage(c, 0xB0, 11, int32(bv.expr[s]))

		// Subtle delayed vibrato only on long notes (>280ms)
		if bv.vibMax > 0 && bv.age[s] >= 17 && bv.age[s] <= 52 {
			vib := int32(float64(bv.age[s]-17) / 35.0 * float64(bv.vibMax))
			bv.synth.ProcessMidiMessage(c, 0xB0, 1, vib)
		}
	}
}

func (bv *bowedVoice) renderAdd(frames int, mixL, mixR []float64) {
	if cap(bv.lBuf) < frames {
		bv.lBuf = make([]float32, frames)
		bv.rBuf = make([]float32, frames)
	} else {
		bv.lBuf = bv.lBuf[:frames]
		bv.rBuf = bv.rBuf[:frames]
	}
	bv.synth.Render(bv.lBuf, bv.rBuf)
	g := bv.gain
	for i := 0; i < frames; i++ {
		lv := float64(bv.lBuf[i])
		rv := float64(bv.rBuf[i])
		for j := range bv.eqL {
			lv = bv.eqL[j].process(lv)
			rv = bv.eqR[j].process(rv)
		}
		mixL[i] += lv * g
		mixR[i] += rv * g
	}
}

// quartetStream mixes the 5 independent instrument engines through a musical
// stereo bus compressor + soft-knee limiter so solo passages are rich and
// present and the climax hits right up near full scale (~ -0.5 dBFS) without clipping.
type quartetStream struct {
	mu     sync.Mutex
	voices [5]*bowedVoice // 0=Violin, 1=Viola, 2=Cello, 3=Contrabass, 4=Pizzicato
	mixL   []float64
	mixR   []float64
	env    float64 // stereo bus compressor envelope
}

func newQuartetStream(sf *meltysynth.SoundFont) *quartetStream {
	// 0: Solo Violin (Patch 40) — warm singing spruce resonance, silky non-screechy top
	violin := newBowedVoice(sf, 40, 38, 36, 106, 6, 3.6, []biquad{
		newPeakingEQ(280, 0.9, +2.5),
		newPeakingEQ(1200, 1.1, -2.0),
		newPeakingEQ(2600, 1.2, +1.0),
		newHighShelf(4500, 0.7, -3.5),
	}, false, false)

	// 1: Viola (Patch 40 in low G/D-string register shaped with dark velvety viola body EQ,
	// avoiding GeneralUser-GS Patch 41's buzzy accordion-like static loop and 8.18Hz LFO)
	viola := newBowedVoice(sf, 40, 56, 38, 102, 6, 3.8, []biquad{
		newPeakingEQ(230, 0.85, +4.5),
		newPeakingEQ(520, 1.0, +1.5),
		newPeakingEQ(1800, 1.0, -3.0),
		newHighShelf(3200, 0.7, -5.5),
	}, false, false)

	// 2: Cello (Patch 42) — calibrated against real Bach cello recording
	cello := newBowedVoice(sf, 42, 78, 36, 108, 12, 3.6, []biquad{
		newPeakingEQ(125, 0.9, +2.5),
		newPeakingEQ(240, 1.0, +1.5),
		newPeakingEQ(680, 1.2, -1.5),
		newPeakingEQ(1400, 1.2, +1.0),
		newHighShelf(3800, 0.7, -1.8),
	}, true, false)

	// 3: Contrabass (Patch 43) — deep woody standup bow pull, carved at 190 Hz for Cello clarity
	bass := newBowedVoice(sf, 43, 96, 32, 114, 8, 4.3, []biquad{
		newPeakingEQ(75, 0.85, +2.5),
		newPeakingEQ(190, 1.0, -2.5),
		newPeakingEQ(800, 1.1, +1.8),
		newHighShelf(2800, 0.7, -3.5),
	}, false, false)

	// 4: Pizzicato (Patch 45) — audible, airy chamber pluck accompaniment
	pizz := newBowedVoice(sf, 45, 50, 34, 102, 0, 2.8, []biquad{
		newPeakingEQ(220, 1.0, +2.0),
		newHighShelf(3500, 0.7, -2.0),
	}, false, true)

	return &quartetStream{
		voices: [5]*bowedVoice{violin, viola, cello, bass, pizz},
	}
}

func softLimit(x float64) float64 {
	// Transparent linear pass up to 0.84, smooth soft-knee ceiling approaching 0.97 (-0.26 dBFS)
	ax := math.Abs(x)
	if ax <= 0.84 {
		return x
	}
	excess := (ax - 0.84) / 0.13
	y := 0.84 + 0.13*math.Tanh(excess)
	if x < 0 {
		return -y
	}
	return y
}

func (s *quartetStream) Read(p []byte) (int, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	frames := len(p) / 4
	if cap(s.mixL) < frames {
		s.mixL = make([]float64, frames)
		s.mixR = make([]float64, frames)
	} else {
		s.mixL = s.mixL[:frames]
		s.mixR = s.mixR[:frames]
		for i := 0; i < frames; i++ {
			s.mixL[i] = 0
			s.mixR[i] = 0
		}
	}

	for _, v := range s.voices {
		v.renderAdd(frames, s.mixL, s.mixR)
	}

	// Musical stereo bus compressor (slow attack 22ms, smooth release 240ms)
	// Threshold 0.30 (-10.5 dBFS), ratio 2.8:1, makeup 1.55x -> solo sits strong, climax near -0.5 dBFS.
	const (
		atkCoeff  = 1.0 / (0.022 * sampleRate)
		relCoeff  = 1.0 / (0.240 * sampleRate)
		threshold = 0.30
		invRatio  = 1.0 / 2.8
		makeup    = 1.55
	)
	env := s.env
	for i := 0; i < frames; i++ {
		lv, rv := s.mixL[i], s.mixR[i]
		det := math.Max(math.Abs(lv), math.Abs(rv))
		if det > env {
			env += (det - env) * atkCoeff
		} else {
			env += (det - env) * relCoeff
		}
		gain := makeup
		if env > threshold {
			gr := math.Pow(env/threshold, invRatio-1.0)
			gain *= gr
		}
		outL := softLimit(lv * gain)
		outR := softLimit(rv * gain)
		binary.LittleEndian.PutUint16(p[i*4:], uint16(int16(outL*32767)))
		binary.LittleEndian.PutUint16(p[i*4+2:], uint16(int16(outR*32767)))
	}
	s.env = env
	return frames * 4, nil
}

type noteEvt struct {
	x, y          float64
	ch            int32 // 0=Violin, 1=Viola, 2=Cello, 3=Contrabass, 4=Pizzicato
	midi          int32
	dur           int // hold duration in 60Hz ticks
	vel           int32
	slurred       bool
	isRestRelease bool
	scale         float64
	played        bool
	hit           bool
	flash         int
	soloViolinEnd bool
	soloWalk      bool
	pitchDropM41  bool
}

type app struct {
	ctx       *audio.Context
	player    *audio.Player
	streamR   *quartetStream
	stream    []noteEvt
	measure   int
	paused    bool
	finished  bool
	elapsed   float64
	fadeGain  float64
	restGap   float64
	dropTicks int
	dropping  bool
}

func (a *app) spawnMeasure() {
	// D-minor / A-minor Baroque-to-Romantic string quartet scales
	melodyMidi := [15]int32{57, 59, 60, 62, 64, 65, 67, 69, 71, 72, 74, 76, 77, 79, 81}
	bassMidi := [5]int32{38, 33, 36, 35, 31} // D2, A1, C2, B1, G1 (deep standup contrabass)

	// Natural chamber-music durations at -185 px/s:
	// 16th ~184ms, 8th ~292ms, quarter ~443ms, half ~638ms, whole ~854ms
	durGap := [5]float64{34, 54, 82, 118, 158}
	durScale := [5]float64{0.62, 0.82, 1.02, 1.26, 1.50}
	// Hold slightly past the next note so legato crossfades overlap smoothly without gaps
	durTicks := [5]int{24, 38, 56, 86, 128}
	durVel := [5]int32{82, 86, 90, 95, 98}

	xr := 0.0
	for _, nt := range a.stream {
		if nt.x > xr {
			xr = nt.x
		}
	}
	if a.measure >= len(quartetScore) && len(a.stream) == 0 {
		if a.fadeGain == 0 {
			a.fadeGain = 1.0
		}
		a.fadeGain -= 1.0 / 210.0 // smooth 3.5s fade-out on the final resonant Violin tone
		if a.fadeGain <= 0 {
			a.fadeGain = 0
			a.finished = true
			if a.player != nil {
				a.player.SetVolume(0)
				a.player.Pause()
			}
			a.streamR.mu.Lock()
			for _, v := range a.streamR.voices {
				v.hardStop()
			}
			a.streamR.mu.Unlock()
		} else if a.player != nil {
			a.player.SetVolume(a.fadeGain)
		}
		return
	}
	if a.measure >= len(quartetScore) {
		return
	}

	curX := math.Max(screenW+40, xr+24+a.restGap)
	if xr == 0 {
		curX = playheadX + 46 // ~250ms before playheadX at -185 px/s
	}
	a.restGap = 0
	m := a.measure
	a.measure++

	// Musical dynamic arc across the 65-measure piece (never burying solo passages)
	a.streamR.mu.Lock()
	if m >= 43 && m <= 56 {
		vol := int32(112 + (m-43))
		if vol > 127 {
			vol = 127
		}
		for ch := 0; ch < 4; ch++ {
			a.streamR.voices[ch].setVolume(vol)
		}
	} else if m >= 26 && m <= 33 {
		for ch := 0; ch < 4; ch++ {
			a.streamR.voices[ch].setVolume(122)
		}
	} else {
		a.streamR.voices[0].setVolume(118)
		a.streamR.voices[1].setVolume(116)
		a.streamR.voices[2].setVolume(118)
		a.streamR.voices[3].setVolume(118)
	}
	a.streamR.mu.Unlock()

	// M40-42: 3 lonely solo Violin notes walking down (A4 -> Ab4 -> G4), with G4 -> F4 pitch drop on M42
	if m >= 40 && m <= 42 {
		walkMidi := [3]int32{69, 68, 67}
		hold := 160
		if m == 42 {
			hold = 220
		}
		a.stream = append(a.stream, noteEvt{
			x: curX, y: 270 + float64(m-40)*18, ch: 0, midi: walkMidi[m-40],
			dur: hold, vel: 94, slurred: false, scale: 1.7,
			soloWalk: true, pitchDropM41: m == 42,
		})
		a.restGap = 320
		if m == 42 {
			a.restGap = 420
		}
		return
	}

	// Pick ONE consistent lead instrument per section so the Violin can breathe, release tension, and return.
	leadCh := int32(0) // Violin
	switch {
	case m <= 3:
		leadCh = 2 // M0-3: Solo Cello (rich, grounded, human opening)
	case m <= 7:
		leadCh = 1 // M4-7: Dark velvety Viola answering phrase
	case m >= 18 && m <= 21:
		leadCh = 2 // M18-21: Violin rests while Cello carries the early build
	case m >= 34 && m <= 37:
		leadCh = 1 // M34-37: Violin rests after climax; Viola releases tension
	case m >= 47 && m <= 51:
		leadCh = 2 // M47-51: Violin rests during reprise echoes before returning at M52
	}

	keyShift := int32(0)
	if m >= 43 && m < 50 {
		keyShift = -2 // F minor reprise after the G4->F4 drop
	} else if m >= 50 && m < 57 {
		keyShift = +2 // radiant lift in the finale build
	}

	afterRest := true
	prevStep := -1

	for k, ns := range quartetScore[m] {
		if ns.step < 0 {
			// Expressive phrase breath: release the lead voice naturally into the rest
			a.stream = append(a.stream, noteEvt{
				x: curX, y: 360, ch: leadCh, isRestRelease: true,
			})
			curX += durGap[ns.dur] * 0.85
			afterRest = true
			continue
		}

		// Compute natural register MIDI pitch per lead instrument (never pushing into shrill zones)
		midi := melodyMidi[ns.step] + keyShift
		switch leadCh {
		case 2: // Cello exposition: rich tenor-cello range (A2=45 .. E4=64)
			midi -= 14
		case 1: // Viola: dark alto range (G3=55 .. C5=72)
			midi -= 7
			if midi > 72 {
				midi -= 12
			}
		case 0: // Violin: singing sweet spot (A3=57 .. A5=81)
			if midi > 81 {
				midi -= 12
			}
		}

		// Human bowing physics: slur connected melodic steps (<= 3 scale steps) inside a phrase;
		// change bow direction after rests, on wide leaps, or on long accented downbeats.
		slurred := !afterRest && prevStep >= 0 && math.Abs(float64(ns.step-prevStep)) <= 3 && ns.dur <= 2
		vel := durVel[ns.dur]
		if k == 0 {
			slurred = false // phrase-start down-bow
			vel += 4
		}
		if m >= 57 {
			// Intimate, tender solo Violin closing
			vel -= 8
		}

		hold := durTicks[ns.dur]
		if m >= 57 {
			hold += 55 // lush singing sustain on the final solo Violin phrases
		}

		a.stream = append(a.stream, noteEvt{
			x: curX, y: 440 - float64(ns.step)*24.0, ch: leadCh, midi: midi,
			dur: hold, vel: vel, slurred: slurred, scale: durScale[ns.dur],
			soloViolinEnd: m >= 57,
		})

		// Harmonic progression: real chords with D-minor exposition, pivot Bb/F/C7 into F-minor, and D-minor resolution.
		// Each chord: {bassRoot, celloTone, violaTone} (MIDI pitches in authentic registers).
		type chord struct{ bass, cello, viola int32 }
		var prog [8]chord
		switch {
		case m >= 43 && m < 50: // F-minor reprise (via pivot Bb/C7)
			prog = [8]chord{
				{41, 56, 65}, // Fm
				{37, 53, 61}, // Db
				{34, 53, 62}, // Bbm7/Bb
				{36, 52, 64}, // C7
				{41, 53, 68}, // Fm
				{39, 55, 63}, // Eb
				{37, 56, 65}, // Db
				{36, 55, 64}, // C
			}
		case m >= 50 && m < 57: // Radiant lift returning to D minor
			prog = [8]chord{
				{34, 53, 62}, // Bb
				{36, 55, 64}, // C
				{38, 57, 65}, // Dm
				{33, 55, 64}, // A7
				{34, 58, 65}, // Bbmaj7
				{31, 55, 62}, // Gm
				{33, 52, 61}, // A
				{38, 57, 65}, // Dm
			}
		default: // D-minor Baroque-to-Romantic core (i - VI - iv - V - III - VII - iv - V)
			prog = [8]chord{
				{38, 53, 62}, // Dm
				{34, 53, 62}, // Bb
				{31, 55, 62}, // Gm
				{33, 52, 61}, // A7
				{41, 53, 65}, // F
				{36, 55, 64}, // C
				{31, 53, 62}, // Gm7
				{33, 55, 61}, // A7
			}
		}
		chd := prog[m%8]

		// M4-7: Warm Cello resonant chord root + subtle pizzicato fifth underneath Viola
		if m >= 4 && m <= 7 && k == 0 {
			a.stream = append(a.stream, noteEvt{
				x: curX, y: 530 - float64(m%8)*10.0, ch: 2, midi: chd.bass + 12,
				dur: 210, vel: 86, slurred: false, scale: 1.35,
			})
		}
		if m >= 4 && m <= 7 && k%2 == 1 {
			a.stream = append(a.stream, noteEvt{
				x: curX, y: 470, ch: 4, midi: chd.viola,
				dur: 32, vel: 84, scale: 0.55,
			})
		}

		// M16-39 & M43-56: Dedicated Quartet Accompaniment with independent harmonic voices
		if m >= 16 && m <= 56 && !(m >= 40 && m <= 42) {
			// Viola independent chord-tone counter-melody (contrary/oblique motion, no parallel transpositions)
			if leadCh == 0 && (k == 0 || (k%3 == 0 && ns.dur >= 1)) && m < 56 {
				violaMidi := chd.viola
				if k > 0 && midi > chd.viola+5 {
					violaMidi = chd.viola + 3 // gentle upward breath
				} else if k > 0 && midi < chd.viola {
					violaMidi = chd.viola - 2 // contrary drop
				}
				if violaMidi < 55 {
					violaMidi += 12
				}
				if violaMidi > 71 {
					violaMidi -= 12
				}
				a.stream = append(a.stream, noteEvt{
					x: curX, y: 430 - float64(ns.step)*14.0, ch: 1, midi: violaMidi,
					dur: durTicks[3], vel: 84, slurred: k > 0, scale: 0.95,
				})
			}

			// Contrabass plays grounded harmonic roots; Cello plays independent chord tones (3rd/5th/7th)
			if k%2 == 0 && m < 56 {
				bassNote := chd.bass
				if k%4 == 2 {
					bassNote += 7 // authentic fifth/dominant walking motion inside the bar
					if bassNote > 50 {
						bassNote -= 12
					}
				}
				celloNote := chd.cello
				if k%4 == 2 {
					celloNote += 3 // gentle inner-voice rise
					if m >= 26 && m <= 33 {
						celloNote += 4 // soaring climax chord extension
					}
				}
				a.stream = append(a.stream, noteEvt{
					x: curX, y: 590 - float64(m%8)*14.0, ch: 3, midi: bassNote,
					dur: durTicks[3] + 24, vel: 106, slurred: k > 0, scale: 1.25,
				})
				a.stream = append(a.stream, noteEvt{
					x: curX, y: 510 - float64(m%8)*14.0, ch: 2, midi: celloNote,
					dur: durTicks[2] + 24, vel: 92, slurred: k > 0, scale: 1.1,
				})
			}

			// Dedicated subtle Pizzicato offbeat chamber pulse during build & Violin resting windows
			if ((m >= 16 && m <= 25) || (m >= 34 && m <= 37) || (m >= 46 && m <= 52)) && k%2 == 1 {
				bd := (m + k) % 5
				pizzMidi := bassMidi[bd] + 24 + keyShift
				a.stream = append(a.stream, noteEvt{
					x: curX, y: 470, ch: 4, midi: pizzMidi,
					dur: 32, vel: 88, scale: 0.55,
				})
			}
		}

		// M47-55: Echo the 3-note walk-down motif across Viola, Cello, and Contrabass
		if k == 0 && m >= 47 && m <= 55 {
			echoCh := int32(1 + (m-47)/3)
			echoMidi := int32(62-(m-47)%3) - (echoCh-1)*12
			if echoCh == 3 && echoMidi < 31 {
				echoMidi += 12
			}
			a.stream = append(a.stream, noteEvt{
				x: curX, y: 360 + float64(echoCh)*64, ch: echoCh, midi: echoMidi,
				dur: 120, vel: 98, slurred: false, scale: 1.4,
			})
		}

		// Subtle human rubato/lilt on 16th/8th pairs
		lilt := 1.0
		if ns.dur <= 1 {
			if k%2 == 0 {
				lilt = 1.05
			} else {
				lilt = 0.95
			}
		}
		curX += durGap[ns.dur] * lilt
		afterRest = false
		prevStep = ns.step
	}
	curX += 14 // subtle barline breath
}

func (a *app) Update() error {
	if inpututil.IsKeyJustPressed(ebiten.KeyEscape) {
		return ebiten.Termination
	}
	if inpututil.IsKeyJustPressed(ebiten.KeySpace) {
		a.paused = !a.paused
	}
	if inpututil.IsKeyJustPressed(ebiten.KeyR) {
		a.stream = nil
		a.measure = 0
		a.elapsed = 0
		a.fadeGain = 0
		a.finished = false
		a.dropping = false
		a.dropTicks = 0
		if a.player != nil {
			a.player.SetVolume(1)
			a.player.Play()
		}
		a.streamR.mu.Lock()
		for _, v := range a.streamR.voices {
			v.hardStop()
		}
		a.streamR.mu.Unlock()
	}
	if a.paused {
		return nil
	}
	a.elapsed += 1.0 / 60.0

	a.streamR.mu.Lock()
	for _, v := range a.streamR.voices {
		v.tick()
	}
	// Human-like Violin finger slide G4 -> F4 in M42: brief hold, curved slew, gentle bow decrescendo.
	if a.dropping {
		a.dropTicks++
		if a.dropTicks > 40 {
			slew := 0.045
			if a.dropTicks > 56 {
				slew = 0.11
			}
			a.streamR.voices[0].applyPitchDrop(-8192, slew)
			v := a.streamR.voices[0]
			s := v.active
			if v.midi[s] > 0 && v.expr[s] > 76 {
				v.targetExp[s] = 78
			}
		}
	}
	a.streamR.mu.Unlock()

	xr := 0.0
	for _, nt := range a.stream {
		if nt.x > xr {
			xr = nt.x
		}
	}
	if xr < screenW+240 {
		a.spawnMeasure()
	}

	alive := a.stream[:0]
	for i := range a.stream {
		nt := &a.stream[i]
		nt.x += scrollVX / 60.0
		if !nt.hit && nt.x <= playheadX {
			nt.hit = true
			nt.flash = 14
		}
		if !nt.played && nt.x <= playheadX+8 {
			nt.played = true
			a.streamR.mu.Lock()
			if nt.isRestRelease {
				a.streamR.voices[nt.ch].releaseSoft()
			} else {
				if nt.soloWalk {
					// Silence accompaniment across M40-42 solo Violin walk-down
					for oc := 1; oc < 5; oc++ {
						a.streamR.voices[oc].releaseSoft()
					}
				}
				if nt.pitchDropM41 {
					for oc := 1; oc < 5; oc++ {
						a.streamR.voices[oc].releaseSoft()
					}
					a.dropping = true
					a.dropTicks = 0
				} else if nt.ch == 0 {
					a.dropping = false
				}
				a.streamR.voices[nt.ch].trigger(nt.midi, nt.vel, nt.dur, nt.slurred)
			}
			a.streamR.mu.Unlock()
		}
		if nt.flash > 0 {
			nt.flash--
		}
		if nt.x > -80 {
			alive = append(alive, *nt)
		}
	}
	a.stream = alive
	return nil
}

func (a *app) Draw(screen *ebiten.Image) {
	screen.Fill(color.RGBA{244, 238, 222, 255})
	for s := 0; s < 5; s++ {
		y := float32(220 + s*56)
		vector.StrokeLine(screen, 0, y, screenW, y, 1.5, color.RGBA{180, 168, 145, 255}, false)
	}
	vector.StrokeLine(screen, float32(playheadX), 80, float32(playheadX), 660, 4, color.RGBA{180, 48, 36, 200}, false)

	chColors := [5]color.RGBA{
		{28, 32, 46, 255},   // Violin: deep ink
		{140, 64, 36, 255},  // Viola: warm sienna
		{46, 98, 72, 255},   // Cello: deep forest
		{88, 52, 118, 255},  // Contrabass: plum
		{186, 134, 28, 255}, // Pizzicato: ochre
	}
	for _, nt := range a.stream {
		if nt.isRestRelease {
			continue
		}
		r := float32(14.0 * nt.scale)
		clr := chColors[nt.ch]
		if nt.hit {
			clr = color.RGBA{218, 165, 32, 255}
			if nt.flash > 0 {
				r += float32(nt.flash) * 0.6
			}
		}
		vector.DrawFilledCircle(screen, float32(nt.x), float32(nt.y), r, clr, true)
	}
	status := fmt.Sprintf("SYMPHONY SCROLL  |  %.1fs  |  Measure %d/%d  |  SPACE: Pause  R: Restart  ESC: Quit", a.elapsed, a.measure, len(quartetScore))
	if a.measure >= len(quartetScore) && len(a.stream) == 0 {
		status = fmt.Sprintf("SYMPHONY SCROLL  |  %.1fs  |  FINISHED (R: Restart  ESC: Quit)", a.elapsed)
	}
	ebitenutil.DebugPrint(screen, status)
}

func (a *app) Layout(w, h int) (int, int) { return screenW, screenH }

func main() {
	sf, err := meltysynth.NewSoundFont(bytes.NewReader(sf2Bytes))
	if err != nil {
		log.Fatal(err)
	}
	sr := newQuartetStream(sf)

	if len(os.Args) >= 3 && os.Args[1] == "--render-wav" {
		g := &app{streamR: sr}
		const framesPerTick = sampleRate / 60
		pcmChunk := make([]byte, framesPerTick*4)
		var allPCM []byte
		for !g.finished && g.elapsed < 180.0 {
			_ = g.Update()
			_, _ = sr.Read(pcmChunk)
			if g.fadeGain > 0 {
				for i := 0; i < len(pcmChunk); i += 2 {
					v := int16(float64(int16(binary.LittleEndian.Uint16(pcmChunk[i:]))) * g.fadeGain)
					binary.LittleEndian.PutUint16(pcmChunk[i:], uint16(v))
				}
			}
			allPCM = append(allPCM, pcmChunk...)
		}
		out, err := os.Create(os.Args[2])
		if err != nil {
			log.Fatal(err)
		}
		hdr := make([]byte, 44)
		copy(hdr[0:4], "RIFF")
		binary.LittleEndian.PutUint32(hdr[4:8], uint32(36+len(allPCM)))
		copy(hdr[8:16], "WAVEfmt ")
		binary.LittleEndian.PutUint32(hdr[16:20], 16)
		binary.LittleEndian.PutUint16(hdr[20:22], 1)
		binary.LittleEndian.PutUint16(hdr[22:24], 2)
		binary.LittleEndian.PutUint32(hdr[24:28], sampleRate)
		binary.LittleEndian.PutUint32(hdr[28:32], sampleRate*4)
		binary.LittleEndian.PutUint16(hdr[32:34], 4)
		binary.LittleEndian.PutUint16(hdr[34:36], 16)
		copy(hdr[36:40], "data")
		binary.LittleEndian.PutUint32(hdr[40:44], uint32(len(allPCM)))
		_, _ = out.Write(hdr)
		_, _ = out.Write(allPCM)
		_ = out.Close()
		return
	}

	ctx := audio.NewContext(sampleRate)
	p, err := ctx.NewPlayer(sr)
	if err != nil {
		log.Fatal(err)
	}
	p.SetBufferSize(40 * time.Millisecond)
	p.Play()

	ebiten.SetWindowSize(screenW, screenH)
	ebiten.SetWindowTitle("Symphony Scroll — SoundFont String Quartet")
	g := &app{ctx: ctx, player: p, streamR: sr}
	if err := ebiten.RunGame(g); err != nil && err != ebiten.Termination {
		log.Fatal(err)
	}
}
