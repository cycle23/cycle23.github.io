package main

import (
	"bytes"
	"encoding/binary"
	"math"
	"sync"
	"time"

	"github.com/hajimehoshi/ebiten/v2/audio"
	"github.com/sinshu/go-meltysynth/meltysynth"
)

type qBiquad struct {
	b0, b1, b2, a1, a2 float64
	x1, x2, y1, y2     float64
}

func newQPeakingEQ(freq, q, gainDB float64) qBiquad {
	a := math.Pow(10, gainDB/40.0)
	w0 := 2 * math.Pi * freq / float64(sampleRate)
	alpha := math.Sin(w0) / (2 * q)
	a0 := 1 + alpha/a
	return qBiquad{
		b0: (1 + alpha*a) / a0,
		b1: (-2 * math.Cos(w0)) / a0,
		b2: (1 - alpha*a) / a0,
		a1: (-2 * math.Cos(w0)) / a0,
		a2: (1 - alpha/a) / a0,
	}
}

func (f *qBiquad) process(x float64) float64 {
	y := f.b0*x + f.b1*f.x1 + f.b2*f.x2 - f.a1*f.y1 - f.a2*f.y2
	f.x2, f.x1 = f.x1, x
	f.y2, f.y1 = f.y1, y
	return y
}

type quartetStream struct {
	mu      sync.Mutex
	synth   *meltysynth.Synthesizer
	left    []float32
	right   []float32
	eqBassL qBiquad
	eqBassR qBiquad
	eqCutL  qBiquad
	eqCutR  qBiquad
	eqWoodL qBiquad
	eqWoodR qBiquad
	eqAirL  qBiquad
	eqAirR  qBiquad
}

func (s *quartetStream) Read(p []byte) (int, error) {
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
		lv := s.eqAirL.process(s.eqWoodL.process(s.eqCutL.process(s.eqBassL.process(float64(s.left[i]))))) * 2.9
		rv := s.eqAirR.process(s.eqWoodR.process(s.eqCutR.process(s.eqBassR.process(float64(s.right[i]))))) * 2.9
		l := int16(math.Tanh(lv) * 32767)
		r := int16(math.Tanh(rv) * 32767)
		binary.LittleEndian.PutUint16(p[i*4:], uint16(l))
		binary.LittleEndian.PutUint16(p[i*4+2:], uint16(r))
	}
	return frames * 4, nil
}

type quartetEngine struct {
	sf       *meltysynth.SoundFont
	player   *audio.Player
	stream   *quartetStream
	lastMidi [5]int32
	noteDur  [5]int
	noteAge  [5]int
}

func newQuartetEngine(ctx *audio.Context) *quartetEngine {
	if ctx == nil || len(quartetSF2) == 0 {
		return nil
	}
	sf, err := meltysynth.NewSoundFont(bytes.NewReader(quartetSF2))
	if err != nil {
		return nil
	}
	synth, err := meltysynth.NewSynthesizer(sf, meltysynth.NewSynthesizerSettings(sampleRate))
	if err != nil {
		return nil
	}
	reverb := int32(44)
	pizzReverb := int32(36)
	if isMobileBrowser() {
		reverb = 0
		pizzReverb = 0
	}
	pan := [5]int32{32, 54, 76, 98, 48}
	for ch := int32(0); ch < 4; ch++ {
		prog := 40 + ch
		if ch == 1 {
			prog = 40 // avoid Patch 41's buzzy loop & 8.18Hz LFO
		}
		synth.ProcessMidiMessage(ch, 0xC0, prog, 0)
		synth.ProcessMidiMessage(ch, 0xB0, 10, pan[ch])
		synth.ProcessMidiMessage(ch, 0xB0, 91, reverb)
	}
	synth.ProcessMidiMessage(4, 0xC0, 45, 0)
	synth.ProcessMidiMessage(4, 0xB0, 10, pan[4])
	synth.ProcessMidiMessage(4, 0xB0, 91, pizzReverb)

	sr := &quartetStream{
		synth:   synth,
		eqBassL: newQPeakingEQ(120, 0.9, +2.5),
		eqBassR: newQPeakingEQ(120, 0.9, +2.5),
		eqCutL:  newQPeakingEQ(260, 1.0, +1.5),
		eqCutR:  newQPeakingEQ(260, 1.0, +1.5),
		eqWoodL: newQPeakingEQ(720, 1.2, -1.5),
		eqWoodR: newQPeakingEQ(720, 1.2, -1.5),
		eqAirL:  newQPeakingEQ(2400, 1.1, +1.2),
		eqAirR:  newQPeakingEQ(2400, 1.1, +1.2),
	}
	p, err := ctx.NewPlayer(sr)
	if err != nil {
		return nil
	}
	p.SetBufferSize(140 * time.Millisecond)
	p.SetVolume(0.62)
	return &quartetEngine{sf: sf, player: p, stream: sr}
}

func (q *quartetEngine) tick() {
	if q == nil {
		return
	}
	q.stream.mu.Lock()
	defer q.stream.mu.Unlock()
	for ch := int32(0); ch < 5; ch++ {
		if q.lastMidi[ch] > 0 {
			q.noteAge[ch]++
			age := q.noteAge[ch]
			if ch < 4 {
				if age <= 10 {
					expr := 86 + age*26/10
					q.stream.synth.ProcessMidiMessage(ch, 0xB0, 11, int32(expr))
				} else if age > 18 && age <= 140 {
					expr := 112 - (age-18)*28/122
					q.stream.synth.ProcessMidiMessage(ch, 0xB0, 11, int32(expr))
				}
			}
			if q.noteDur[ch] > 0 && age >= q.noteDur[ch] {
				q.stream.synth.NoteOff(ch, q.lastMidi[ch])
				q.lastMidi[ch] = 0
			}
		}
	}
}

func (q *quartetEngine) playNote(ch, midi, vel int32, dur int) {
	if q == nil {
		return
	}
	if !q.player.IsPlaying() {
		q.player.Play()
	}
	q.stream.mu.Lock()
	defer q.stream.mu.Unlock()
	if q.lastMidi[ch] > 0 {
		q.stream.synth.NoteOff(ch, q.lastMidi[ch])
	}
	if ch < 4 {
		q.stream.synth.ProcessMidiMessage(ch, 0xB0, 11, 112)
	}
	q.stream.synth.NoteOn(ch, midi, vel)
	q.lastMidi[ch] = midi
	q.noteDur[ch] = dur + 14
	q.noteAge[ch] = 0
}

func (q *quartetEngine) stopAll() {
	if q == nil {
		return
	}
	q.stream.mu.Lock()
	for ch := int32(0); ch < 5; ch++ {
		q.stream.synth.ProcessMidiMessage(ch, 0xB0, 123, 0)
		q.lastMidi[ch] = 0
	}
	q.stream.mu.Unlock()
	if q.player.IsPlaying() {
		q.player.Pause()
	}
}
