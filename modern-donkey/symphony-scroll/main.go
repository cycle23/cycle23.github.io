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
	scrollVX   = -205.0 // relaxed natural pace (~195ms 16th-note feel)
	sampleRate = 44100
)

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

func (f *biquad) process(x float64) float64 {
	y := f.b0*x + f.b1*f.x1 + f.b2*f.x2 - f.a1*f.y1 - f.a2*f.y2
	f.x2, f.x1 = f.x1, x
	f.y2, f.y1 = f.y1, y
	return y
}

type synthStream struct {
	mu       sync.Mutex
	synth    *meltysynth.Synthesizer
	left     []float32
	right    []float32
	bowTicks int
	bowSeed  uint32
	eqBassL  biquad
	eqBassR  biquad
	eqCutL   biquad
	eqCutR   biquad
	eqWoodL  biquad
	eqWoodR  biquad
	eqAirL   biquad
	eqAirR   biquad
}

func (s *synthStream) Read(p []byte) (int, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	frames := len(p) / 4
	if cap(s.left) < frames {
		s.left = make([]float32, frames)
		s.right = make([]float32, frames)
	} else {
		s.left = s.left[:frames]
		s.right = s.right[:frames]
	}
	s.synth.Render(s.left, s.right)
	for i := 0; i < frames; i++ {
		lVal := s.eqAirL.process(s.eqWoodL.process(s.eqCutL.process(s.eqBassL.process(float64(s.left[i]))))) * 0.95
		rVal := s.eqAirR.process(s.eqWoodR.process(s.eqCutR.process(s.eqBassR.process(float64(s.right[i]))))) * 0.95
		if s.bowTicks > 0 {
			s.bowTicks--
			s.bowSeed = s.bowSeed*1664525 + 1013904223
			nz := (float64(s.bowSeed>>16)/32768.0 - 1.0) * 0.065 * (float64(s.bowTicks) / 1100.0)
			lVal += nz
			rVal += nz
		}
		l := int16(math.Max(-1, math.Min(1, lVal)) * 32767)
		r := int16(math.Max(-1, math.Min(1, rVal)) * 32767)
		binary.LittleEndian.PutUint16(p[i*4:], uint16(l))
		binary.LittleEndian.PutUint16(p[i*4+2:], uint16(r))
	}
	return frames * 4, nil
}

type activeNote struct {
	ch, midi int32
	ticks    int
}

type noteEvt struct {
	x, y  float64
	ch    int32 // 0=Violin, 1=Viola, 2=Cello, 3=Contrabass
	midi  int32
	dur   int
	scale float64
	played        bool
	hit           bool
	flash         int
	soloCelloHold bool
	soloViolinEnd bool
}

type app struct {
	ctx     *audio.Context
	player  *audio.Player
	streamR *synthStream
	// 0..3: Bowed Violin/Viola/Cello/Contrabass, 4: Pizzicato Strings (GM 45)
	lastMidi   [5]int32
	noteDur    [5]int
	curBend    [5]float64
	targetBend [5]float64
	bendAge    [5]int
	stream  []noteEvt
	measure  int
	paused   bool
	finished bool
	elapsed  float64
	fadeGain float64
	restGap  float64
}

func (a *app) spawnMeasure() {
	type nSpec struct {
		step int
		dur  int
	}
	// Fresh D-minor / A-minor Baroque-to-Kronos melody & deep contrabass roots
	melodyMidi := [15]int32{57, 59, 60, 62, 64, 65, 67, 69, 71, 72, 74, 76, 77, 79, 81}
	bassMidi := [5]int32{38, 33, 36, 35, 31} // D2, A1, C2, B1, G1 (deep standup contrabass)

	// 40-measure (~90s) arc:
	// M0-7: Quartet exposition with multi-measure sustains | M8-15: Sweet 8-measure Violin solo
	// M16-25: Pizzicato + Viola build | M26-33: ~60s Full Quartet climax | M34-39: ~90s quiet release
	score := [][]nSpec{
		// M0-7: Exposition
		{{7, 4}, {4, 0}, {5, 0}, {-1, 1}, {7, 0}, {5, 0}, {4, 0}, {9, 4}},
		{{-1, 1}, {9, 4}, {4, 0}, {5, 0}, {7, 0}, {-1, 0}, {5, 0}, {7, 0}, {11, 3}},
		{{10, 4}, {3, 0}, {5, 0}, {7, 0}, {5, 0}, {-1, 1}, {3, 0}, {5, 0}, {12, 3}},
		{{11, 4}, {-1, 1}, {4, 0}, {6, 0}, {8, 0}, {6, 0}, {4, 0}, {14, 4}},
		{{14, 3}, {12, 1}, {11, 1}, {10, 3}, {-1, 1}, {9, 1}, {7, 1}, {9, 4}},
		{{11, 3}, {10, 1}, {9, 1}, {7, 3}, {-1, 1}, {5, 0}, {4, 0}, {7, 4}},
		{{9, 0}, {10, 0}, {11, 0}, {12, 0}, {14, 3}, {-1, 1}, {12, 1}, {11, 1}, {9, 3}},
		{{11, 3}, {9, 1}, {7, 1}, {6, 3}, {-1, 2}, {4, 2}, {7, 4}},
		// M8-15: Sweet 8-measure Violin solo (no bass/pizzicato)
		{{7, 3}, {9, 1}, {11, 2}, {10, 2}, {9, 3}, {-1, 1}},
		{{11, 2}, {12, 1}, {14, 2}, {12, 1}, {11, 2}, {9, 4}},
		{{7, 2}, {8, 1}, {9, 1}, {11, 3}, {9, 1}, {7, 2}, {6, 3}},
		{{4, 2}, {6, 1}, {7, 1}, {9, 2}, {11, 2}, {12, 3}, {-1, 1}},
		{{14, 3}, {12, 1}, {11, 1}, {10, 2}, {9, 2}, {11, 4}},
		{{12, 2}, {11, 1}, {9, 1}, {7, 2}, {5, 2}, {4, 4}},
		{{6, 2}, {7, 1}, {9, 1}, {11, 2}, {9, 1}, {7, 1}, {6, 3}},
		{{7, 4}, {-1, 2}, {9, 2}, {11, 4}},
		// M16-25: Pizzicato + Viola build toward 60s climax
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
		// M26-33: ~60s Full Quartet climax
		{{14, 0}, {12, 0}, {14, 0}, {12, 0}, {11, 1}, {12, 1}, {14, 3}, {11, 2}},
		{{12, 0}, {11, 0}, {12, 0}, {11, 0}, {9, 1}, {11, 1}, {12, 3}, {9, 2}},
		{{14, 1}, {12, 1}, {11, 1}, {9, 1}, {11, 0}, {12, 0}, {14, 0}, {12, 0}, {14, 4}},
		{{11, 2}, {14, 2}, {12, 1}, {11, 1}, {9, 2}, {7, 3}},
		{{9, 0}, {11, 0}, {12, 0}, {14, 0}, {12, 1}, {14, 1}, {11, 2}, {9, 2}},
		{{14, 3}, {12, 1}, {11, 1}, {9, 2}, {7, 2}, {11, 4}},
		{{12, 2}, {11, 1}, {9, 1}, {7, 2}, {6, 2}, {4, 3}},
		{{7, 4}, {9, 2}, {11, 2}, {14, 4}},
		// M34-39: ~60s quiet release
		{{11, 3}, {9, 2}, {7, 3}, {-1, 1}},
		{{9, 3}, {7, 2}, {6, 3}, {-1, 1}},
		{{7, 4}, {4, 3}, {-1, 2}},
		{{6, 3}, {4, 3}, {2, 4}},
		{{4, 4}, {-1, 2}, {0, 4}},
		{{0, 4}, {-1, 3}},
		// M40-41: Long drawn-out single note (~6s hold) at ~60s before F-minor reprise
		{{7, 4}, {-1, 4}, {-1, 4}, {-1, 4}},
		{{-1, 4}, {-1, 4}, {-1, 4}, {-1, 4}},
		// M42-61: 20-measure F-minor reprise & grand finale to ~90s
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
	durGap := [5]float64{24, 46, 74, 108, 144} // sudden fast 16th-note rushes
	durScale := [5]float64{0.62, 0.82, 1.02, 1.26, 1.50}
	durTicks := [5]int{22, 34, 52, 84, 120} // overlapping legato sustain into next note

	xr := 0.0
	for _, nt := range a.stream {
		if nt.x > xr {
			xr = nt.x
		}
	}
	if a.measure >= len(score) && len(a.stream) == 0 {
		if a.fadeGain == 0 {
			a.fadeGain = 1.0
		}
		a.fadeGain -= 1.0 / 180.0 // smooth 3s fade-out on the final resonant chord
		if a.fadeGain <= 0 {
			a.fadeGain = 0
			a.finished = true
			if a.player != nil {
				a.player.SetVolume(0)
				a.player.Pause()
			}
			a.streamR.mu.Lock()
			for ch := int32(0); ch < 5; ch++ {
				if a.lastMidi[ch] > 0 {
					a.streamR.synth.NoteOff(ch, a.lastMidi[ch])
					a.lastMidi[ch] = 0
				}
			}
			a.streamR.mu.Unlock()
		} else if a.player != nil {
			a.player.SetVolume(a.fadeGain)
		}
		return
	}
	if a.measure >= len(score) {
		return
	}
	curX := math.Max(screenW+40, xr+34+a.restGap)
	a.restGap = 0
	m := a.measure
	a.measure++
	if m >= 43 && m <= 55 {
		// Crescendo toward max volume across all instruments in the last ~30s
		a.streamR.mu.Lock()
		for ch := int32(0); ch < 5; ch++ {
			vol := int32(95 + (m-43)*2)
			if vol > 127 {
				vol = 127
			}
			a.streamR.synth.ProcessMidiMessage(ch, 0xB0, 7, vol)
		}
		a.streamR.mu.Unlock()
	} else if m < 40 {
		// Subtle dynamic ebb & flow per instrument as measures go by
		a.streamR.mu.Lock()
		a.streamR.synth.ProcessMidiMessage(1, 0xB0, 7, int32(82+20*math.Sin(float64(m)*0.5)))
		a.streamR.synth.ProcessMidiMessage(2, 0xB0, 7, int32(88+22*math.Cos(float64(m)*0.4)))
		a.streamR.synth.ProcessMidiMessage(3, 0xB0, 7, int32(86+24*math.Sin(float64(m)*0.35)))
		a.streamR.mu.Unlock()
	}
	if m >= 40 && m <= 42 {
		// 3 lonely Violin notes walking down (A4 -> Ab4 -> G4) into the new F-minor key
		walkMidi := [3]int32{69, 68, 67}
		a.stream = append(a.stream, noteEvt{
			x: curX, y: 260 + float64(m-40)*14, ch: 0, midi: walkMidi[m-40], dur: 240, scale: 1.8, soloCelloHold: true,
		})
		a.restGap = 500
		return
	}
	for k, ns := range score[m] {
		if ns.step < 0 {
			// Musical rest: advance x without spawning a note.
			// Lilting playfulness on quicker notes: subtle long-short pair swing + light off-beat bounce.
		lilt := 1.0
		if ns.dur <= 1 {
			if k%2 == 0 {
				lilt = 1.08
			} else {
				lilt = 0.92
			}
		}
		curX += durGap[ns.dur] * lilt
			continue
		}
		ch := int32(0) // Bowed Violin / String Ensemble
		keyShift := int32(0)
		if m >= 30 && m < 50 {
			keyShift = -2 // F minor after 60s hold
		} else if m >= 50 && m < 57 {
			keyShift = +2 // ~75s lift up a notch!
		}
		midi := melodyMidi[ns.step] + keyShift
		if m <= 3 {
			ch = 1     // M0-3: warm low Viola (avoids TimGM6mb's organ-like Cello loop)
			midi -= 5  // lower register than M4-7
		} else if m <= 7 {
			ch = 1 // M4-7: mostly Viola alone before Violin solo
		} else if ns.dur == 0 {
			ch = 4 // Pizzicato pluck on 16th-note pickups
		} else if m%2 == 1 && ns.step < 5 {
			ch = 1 // Bowed Viola
		}
		// Sweeter high-end Violin register during solo (M8-15) and climax (M26-33)
		if ch == 0 && ((m >= 8 && m <= 15) || (m >= 26 && m <= 33)) && ns.step >= 7 {
			midi += 12
		}
		// M40-41: Single Cello hold note at ~60s
		if m == 40 && k == 0 {
			ch = 2
			a.stream = append(a.stream, noteEvt{
				x: curX, y: 500, ch: 2, midi: bassMidi[0] + 12, dur: 240, scale: 1.6, soloCelloHold: true,
			})
			curX += durGap[ns.dur] * 3
			continue
		}
		if m == 40 || m == 41 {
			curX += durGap[ns.dur]
			continue
		}
		// Walk-down motif echoed across Viola (M47-49), Cello (M50-52), and Contrabass (M53-55) on their own registers
		if k == 0 && m >= 47 && m <= 55 {
			echoCh := int32(1 + (m-47)/3)
			echoMidi := int32(62-(m-47)%3) - (echoCh-1)*12
			a.stream = append(a.stream, noteEvt{
				x: curX, y: 360 + float64(echoCh)*64, ch: echoCh, midi: echoMidi, dur: 110, scale: 1.4,
			})
		}
		a.stream = append(a.stream, noteEvt{
			x: curX, y: 440 - float64(ns.step)*26.0, ch: ch, midi: midi, dur: durTicks[ns.dur], scale: durScale[ns.dur],
			soloViolinEnd: m >= 56,
		})
		// Virtuosic 32nd/64th-note Violin flourishes on climax measures (and fast Viola counter-runs M50-55)
		if (ch == 0 || (m >= 50 && m <= 55)) && ((m >= 26 && m <= 33) || (m >= 50 && m <= 55)) && ns.dur == 0 {
			sub := 2
			subGap := 11.0 // 32nd-note burst
			if m%2 == 1 {
				sub = 4
				subGap = 6.0 // 64th-note trill/rush
			}
			burstCh := ch
			if m >= 50 && m <= 55 {
				burstCh = 1 // fast Viola 32nd/64th-note runs toward the end
			}
			for s := 1; s < sub; s++ {
				a.stream = append(a.stream, noteEvt{
					x: curX + float64(s)*subGap, y: 440 - float64(ns.step+s%2)*26.0, ch: burstCh, midi: midi + int32(s%2*2), dur: 8, scale: 0.48,
					soloViolinEnd: m >= 56,
				})
			}
		}
		// M18-19: Quick Cello flourish into high thumb-position register (D3..A4)
		if m == 18 || m == 19 {
			a.stream = append(a.stream, noteEvt{
				x: curX, y: 480 - float64((ns.step*2)%10)*20.0, ch: 2, midi: bassMidi[0] + 12 + int32((ns.step*3)%15), dur: durTicks[0], scale: durScale[0],
			})
		}
		// M22-23: Quick Viola flourish leaping into upper register
		if (m == 22 || m == 23) && k%2 == 1 {
			a.stream = append(a.stream, noteEvt{
				x: curX, y: 440 - float64((ns.step+4)%10)*22.0, ch: 1, midi: melodyMidi[(ns.step+4)%12], dur: durTicks[0], scale: durScale[0],
			})
		}
		// M34-35: Quick Contrabass flourish jumping up into harmonics register (+12/+19)
		if m == 34 || m == 35 {
			bd := (m + k*2) % 5
			leap := int32(0)
			if k%3 == 1 {
				leap = 12
			} else if k%3 == 2 {
				leap = 19
			}
			a.stream = append(a.stream, noteEvt{
				x: curX, y: 580 - float64(bd)*18.0 - float64(leap)*4.0, ch: 3, midi: bassMidi[bd] + leap, dur: durTicks[0], scale: durScale[1],
			})
		}
		if k%2 == 0 && m >= 16 && !(m == 40 || m == 41 || m == 42) && m < 56 {
			bd := (m + k/2) % 5
			// Contrabass (ch 3) + Cello (ch 2, octave up)
			a.stream = append(a.stream, noteEvt{
				x: curX, y: 580 - float64(bd)*18.0, ch: 3, midi: bassMidi[bd] + keyShift, dur: durTicks[3], scale: durScale[3],
			})
			a.stream = append(a.stream, noteEvt{
				x: curX, y: 500 - float64(bd)*18.0, ch: 2, midi: bassMidi[bd] + 12 + keyShift, dur: durTicks[2], scale: durScale[2],
			})
		}
		lilt := 1.0
		if ns.dur <= 1 {
			if k%2 == 0 {
				lilt = 1.04
			} else {
				lilt = 0.96
			}
		}
		curX += durGap[ns.dur] * lilt
	}
	curX += 10 // natural half-bar breath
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
		a.finished = false
		a.fadeGain = 0
		if a.player != nil {
			a.player.SetVolume(1.0)
			if !a.player.IsPlaying() {
				a.player.Play()
			}
		}
		a.streamR.mu.Lock()
		for ch := int32(0); ch < 5; ch++ {
			a.streamR.synth.ProcessMidiMessage(ch, 0xB0, 7, 100)
		}
		a.streamR.mu.Unlock()
	}
	if a.paused || a.finished {
		return nil
	}

	// Smooth portamento pitch-glide (0xE0) + gentle delayed vibrato (CC 1).
	a.streamR.mu.Lock()
	for ch := int32(0); ch < 5; ch++ {
		if a.lastMidi[ch] > 0 {
			a.bendAge[ch]++
			age := a.bendAge[ch]
			// Natural bow-stroke decay: fade out smoothly into silences (112 -> 32)
			if ch < 4 && age > 10 && age <= 95 {
				expr := 112 - (age-10)*80/85
				a.streamR.synth.ProcessMidiMessage(ch, 0xB0, 11, int32(expr))
			}
			if a.noteDur[ch] > 0 && age >= a.noteDur[ch] {
				a.streamR.synth.NoteOff(ch, a.lastMidi[ch])
				a.lastMidi[ch] = 0
				continue
			}
			if ch == 0 && (a.measure == 41 || a.measure == 42) && age > 20 {
				// Silence all other instruments so ONLY Violin holds the 60s note, then pitch down G4 -> F4
				for oc := int32(1); oc < 5; oc++ {
					if a.lastMidi[oc] > 0 {
						a.streamR.synth.NoteOff(oc, a.lastMidi[oc])
						a.lastMidi[oc] = 0
					}
				}
				a.targetBend[0] = -8192
			}
			if ch < 4 && math.Abs(a.targetBend[ch]-a.curBend[ch]) > 8 {
				// Asymmetric harmonic wave-speed: upper strings (Violin/Viola) glide faster than Cello/Contrabass.
				slew := 0.52
				if ch >= 2 {
					slew = 0.28
				}
				a.curBend[ch] += (a.targetBend[ch] - a.curBend[ch]) * slew
				val := int(8192 + a.curBend[ch])
				if val < 0 {
					val = 0
				} else if val > 16383 {
					val = 16383
				}
				a.streamR.synth.ProcessMidiMessage(ch, 0xE0, int32(val&0x7F), int32((val>>7)&0x7F))
			}
			if ch < 4 && age >= 8 && age <= 32 {
				vib := (age - 8) * 3 // 0 -> 72 early vibrato to break flat organ loop
				a.streamR.synth.ProcessMidiMessage(ch, 0xB0, 1, int32(vib))
			}
		}
		if a.lastMidi[ch] > 0 && a.measure == 0 && len(a.stream) == 0 {
			a.streamR.synth.NoteOff(ch, a.lastMidi[ch])
			a.lastMidi[ch] = 0
			a.curBend[ch] = 0
			a.targetBend[ch] = 0
		}
	}
	a.streamR.mu.Unlock()

	xr := 0.0
	for _, nt := range a.stream {
		if nt.x > xr {
			xr = nt.x
		}
	}
	if xr < screenW+400 {
		a.spawnMeasure()
	}
	dt := 1.0 / 60.0
	a.elapsed += dt
	// Expressive rubato + gradual ritardando in the final solo Violin measures (M56..63)
	rubato := 1.0 + 0.16*math.Sin(a.elapsed*0.85) + 0.07*math.Cos(a.elapsed*2.1)
	if a.measure >= 56 {
		prog := math.Min(1.0, float64(a.measure-56)/8.0)
		rubato *= 1.0 - 0.45*prog // slow down gradually to 0.55x
	}
	kept := a.stream[:0]
	for _, nt := range a.stream {
		nt.x += scrollVX * rubato * dt
		if !nt.hit && nt.x <= playheadX {
			nt.hit = true
			nt.flash = 16
		}
		if !nt.played && nt.x <= playheadX+10 {
			nt.played = true
			a.streamR.mu.Lock()
			if nt.soloCelloHold {
				// Silence all other instruments so ONLY Cello holds & pitches down at ~60s
				for oc := int32(0); oc < 5; oc++ {
					if oc != 2 && a.lastMidi[oc] > 0 {
						a.streamR.synth.NoteOff(oc, a.lastMidi[oc])
						a.lastMidi[oc] = 0
					}
				}
			}
			if nt.soloViolinEnd {
				// Cut all other instruments completely (All Notes Off + CC7=0) so zero sound lingers
				for oc := int32(1); oc < 5; oc++ {
					a.streamR.synth.ProcessMidiMessage(oc, 0xB0, 123, 0)
					a.streamR.synth.ProcessMidiMessage(oc, 0xB0, 7, 0)
					a.lastMidi[oc] = 0
				}
			}
			diff := nt.midi - a.lastMidi[nt.ch]
			glideRange := int32(2)
			if nt.ch == 0 {
				glideRange = 5 // wider legato bow-glide on Violin so phrases flow instead of staccato bumps
			}
			if nt.ch < 4 && a.lastMidi[nt.ch] > 0 && a.bendAge[nt.ch] > 2 && diff >= -glideRange && diff <= glideRange && diff != 0 {
				a.targetBend[nt.ch] = float64(diff) * 4096.0
			} else {
				if a.lastMidi[nt.ch] > 0 && a.bendAge[nt.ch] > 2 {
					a.streamR.synth.NoteOff(nt.ch, a.lastMidi[nt.ch])
				}
				vel := int32(78)
				if nt.dur == 0 {
					vel = 72
				} else if nt.dur >= 3 {
					vel = 96
				}
				a.curBend[nt.ch] = 0
				a.targetBend[nt.ch] = 0
				a.streamR.synth.ProcessMidiMessage(nt.ch, 0xE0, 0, 64)
				if nt.ch < 4 {
					a.streamR.synth.ProcessMidiMessage(nt.ch, 0xB0, 11, 112)
					a.streamR.synth.ProcessMidiMessage(nt.ch, 0xB0, 1, 0)
				}
				if nt.ch == 2 || nt.ch == 3 {
					vel += 12 // extra bow weight on Cello & Contrabass
					if vel > 127 {
						vel = 127
					}
				}
				a.streamR.synth.NoteOn(nt.ch, nt.midi, vel)
				if nt.ch >= 1 && nt.ch <= 3 {
					// Smooth bow-pull swell (CC 11: 78 -> 114) without percussive clack noise
					a.streamR.synth.ProcessMidiMessage(nt.ch, 0xB0, 11, 78)
				}
				a.lastMidi[nt.ch] = nt.midi
				// Overlap successive notes slightly (+14 ticks), and +36 ticks in the final solo Violin ending
				extra := 14
				if nt.soloViolinEnd {
					extra = 75 // extra rich sustain on final solo Violin ending
				}
				a.noteDur[nt.ch] = nt.dur + extra
				a.bendAge[nt.ch] = 0
			}
			a.streamR.mu.Unlock()
		}
		if nt.flash > 0 {
			nt.flash--
		}
		if nt.x > -80 {
			kept = append(kept, nt)
		}
	}
	a.stream = kept
	return nil
}

func (a *app) Draw(screen *ebiten.Image) {
	screen.Fill(color.RGBA{242, 234, 214, 255})
	for i := 0; i < 5; i++ {
		y := float32(220 + i*78)
		vector.StrokeLine(screen, 0, y, screenW, y, 2, color.RGBA{60, 56, 48, 120}, false)
	}
	vector.StrokeLine(screen, float32(playheadX), 140, float32(playheadX), 620, 3, color.RGBA{190, 60, 40, 220}, false)
	for _, nt := range a.stream {
		r := float32(13 * nt.scale)
		clr := color.RGBA{34, 38, 36, 255}
		if nt.ch == 3 {
			clr = color.RGBA{72, 48, 36, 255} // Contrabass
		} else if nt.ch == 2 {
			clr = color.RGBA{56, 76, 98, 255} // Cello
		}
		if nt.hit {
			clr = color.RGBA{218, 165, 32, 255}
			if nt.flash > 0 {
				r += float32(nt.flash) * 0.6
			}
		}
		vector.DrawFilledCircle(screen, float32(nt.x), float32(nt.y), r, clr, true)
	}
	status := fmt.Sprintf("SYMPHONY SCROLL  |  %.1fs / ~95s  |  Measure %d/64  |  SPACE: Pause  R: Restart  ESC: Quit", a.elapsed, a.measure)
	if a.measure >= 64 && len(a.stream) == 0 {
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
	settings := meltysynth.NewSynthesizerSettings(sampleRate)
	synth, err := meltysynth.NewSynthesizer(sf, settings)
	if err != nil {
		log.Fatal(err)
	}
	// GM String Quartet programs: 48=String Ensemble 1 (warmer than TimGM6mb's 40 Violin), 41=Viola, 42=Cello, 43=Contrabass, 45=Pizzicato
	// Quartet stereo stage panning (CC 10) + chamber room acoustics (CC 91)
	pan := [5]int32{32, 54, 76, 98, 48}
	synth.ProcessMidiMessage(0, 0xC0, 40, 0) // Solo Violin (GM 40)
	synth.ProcessMidiMessage(0, 0xB0, 10, pan[0])
	synth.ProcessMidiMessage(0, 0xB0, 91, 44)
	for ch := int32(1); ch < 4; ch++ {
		synth.ProcessMidiMessage(ch, 0xC0, 40+ch, 0)
		synth.ProcessMidiMessage(ch, 0xB0, 10, pan[ch])
		synth.ProcessMidiMessage(ch, 0xB0, 91, 44)
	}
	synth.ProcessMidiMessage(4, 0xC0, 45, 0)
	synth.ProcessMidiMessage(4, 0xB0, 10, pan[4])
	synth.ProcessMidiMessage(4, 0xB0, 91, 36)

	ctx := audio.NewContext(sampleRate)
	sr := &synthStream{
		synth:   synth,
		eqBassL: newPeakingEQ(110, 0.9, +5.5),
		eqBassR: newPeakingEQ(110, 0.9, +5.5),
		eqCutL:  newPeakingEQ(240, 1.0, -4.5),
		eqCutR:  newPeakingEQ(240, 1.0, -4.5),
		eqWoodL: newPeakingEQ(680, 1.1, +9.0),
		eqWoodR: newPeakingEQ(680, 1.1, +9.0),
		eqAirL:  newPeakingEQ(2400, 1.1, +3.5),
		eqAirR:  newPeakingEQ(2400, 1.1, +3.5),
	}
	p, err := ctx.NewPlayer(sr)
	if err != nil {
		log.Fatal(err)
	}
	p.SetBufferSize(40 * time.Millisecond)
	p.Play()

	if len(os.Args) >= 3 && os.Args[1] == "--render-wav" {
		g := &app{ctx: ctx, streamR: sr}
		const framesPerTick = sampleRate / 60
		pcmChunk := make([]byte, framesPerTick*4)
		var allPCM []byte
		for !g.finished && g.elapsed < 130.0 {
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
	ebiten.SetWindowSize(screenW, screenH)
	ebiten.SetWindowTitle("Symphony Scroll — SoundFont String Quartet")
	g := &app{ctx: ctx, player: p, streamR: sr}
	if err := ebiten.RunGame(g); err != nil && err != ebiten.Termination {
		log.Fatal(err)
	}
}
