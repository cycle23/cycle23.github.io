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
		lv := s.eqAirL.process(s.eqWoodL.process(s.eqCutL.process(s.eqBassL.process(float64(s.left[i]))))) * 2.2
		rv := s.eqAirR.process(s.eqWoodR.process(s.eqCutR.process(s.eqBassR.process(float64(s.right[i]))))) * 2.2
		l := int16(math.Max(-1, math.Min(1, lv)) * 32767)
		r := int16(math.Max(-1, math.Min(1, rv)) * 32767)
		binary.LittleEndian.PutUint16(p[i*4:], uint16(l))
		binary.LittleEndian.PutUint16(p[i*4+2:], uint16(r))
	}
	return frames * 4, nil
}

type quartetEngine struct {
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
		synth.ProcessMidiMessage(ch, 0xC0, 40+ch, 0)
		synth.ProcessMidiMessage(ch, 0xB0, 10, pan[ch])
		synth.ProcessMidiMessage(ch, 0xB0, 91, reverb)
	}
	synth.ProcessMidiMessage(4, 0xC0, 45, 0)
	synth.ProcessMidiMessage(4, 0xB0, 10, pan[4])
	synth.ProcessMidiMessage(4, 0xB0, 91, pizzReverb)

	sr := &quartetStream{
		synth:   synth,
		eqBassL: newQPeakingEQ(110, 0.9, +3.5),
		eqBassR: newQPeakingEQ(110, 0.9, +3.5),
		eqCutL:  newQPeakingEQ(240, 1.0, -4.5),
		eqCutR:  newQPeakingEQ(240, 1.0, -4.5),
		eqWoodL: newQPeakingEQ(680, 1.1, +9.0),
		eqWoodR: newQPeakingEQ(680, 1.1, +9.0),
		eqAirL:  newQPeakingEQ(2400, 1.1, +3.5),
		eqAirR:  newQPeakingEQ(2400, 1.1, +3.5),
	}
	p, err := ctx.NewPlayer(sr)
	if err != nil {
		return nil
	}
	p.SetBufferSize(40 * time.Millisecond)
	return &quartetEngine{player: p, stream: sr}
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
			if ch < 4 && age > 10 && age <= 95 {
				expr := 112 - (age-10)*80/85
				q.stream.synth.ProcessMidiMessage(ch, 0xB0, 11, int32(expr))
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
