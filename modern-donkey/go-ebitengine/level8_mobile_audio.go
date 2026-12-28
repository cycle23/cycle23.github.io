package main

import (
	"encoding/binary"
	"fmt"
	"io"
	"log"
	"math"
	"sync"

	"github.com/hajimehoshi/ebiten/v2/audio/vorbis"
)

const (
	l8MobMinMidi    = 45
	l8MobMaxMidi    = 84
	l8MobNumChimes  = l8MobMaxMidi - l8MobMinMidi + 1 // 40 notes
	l8MobDelayLen   = sampleRate / 4                  // 0.25s stereo delay @ 44.1 kHz
	l8MobChimeSlots = 8
	l8MobXfadeLen   = 0.65 * float64(sampleRate) // ~0.65s movement crossfade
)

func loadVorbis22kBytes(path string) ([]byte, int) {
	f, err := embeddedAssets.Open(path)
	if err != nil {
		log.Printf("l8_mobile: open %s failed: %v", path, err)
		return nil, 22050
	}
	defer f.Close()
	stream, err := vorbis.DecodeWithoutResampling(f)
	if err != nil {
		log.Printf("l8_mobile: decode %s failed: %v", path, err)
		return nil, 22050
	}
	rate := stream.SampleRate()
	if rate <= 0 {
		rate = 22050
	}
	data, err := io.ReadAll(stream)
	if err != nil {
		log.Printf("l8_mobile: read %s failed: %v", path, err)
		return nil, rate
	}
	return data, rate
}

// buildL8MobileChimeBank synthesizes 40 short (0.58s) warm celesta/tubular-bell
// stereo PCM chimes (MIDI 45..84) for zero-synth interactive Chorus & flourish feedback.
func buildL8MobileChimeBank() [l8MobNumChimes][]byte {
	var bank [l8MobNumChimes][]byte
	const durSec = 0.58
	frames := int(sampleRate * durSec)
	const atkFrames = sampleRate / 200 // 5ms raised-cosine attack

	for idx := 0; idx < l8MobNumChimes; idx++ {
		midi := l8MobMinMidi + idx
		freq := 440.0 * math.Pow(2.0, float64(midi-69)/12.0)
		a1, a2, a3 := 0.62, 0.24, 0.09
		if midi < 60 {
			a1, a2, a3 = 0.72, 0.18, 0.05
		}
		pcm := make([]byte, frames*4)
		for i := 0; i < frames; i++ {
			t := float64(i) / float64(sampleRate)
			envAtk := 1.0
			if i < atkFrames {
				u := float64(i) / float64(atkFrames)
				envAtk = 0.5 - 0.5*math.Cos(u*math.Pi)
			}
			e1 := a1 * math.Exp(-t*4.6)
			e2 := a2 * math.Exp(-t*7.2)
			e3 := a3 * math.Exp(-t*10.5)
			l := (math.Sin(2*math.Pi*(freq-0.4)*t)*e1 +
				math.Sin(2*math.Pi*(freq*2.0+0.3)*t)*e2 +
				math.Sin(2*math.Pi*(freq*3.0)*t)*e3) * envAtk
			r := (math.Sin(2*math.Pi*(freq+0.4)*t)*e1 +
				math.Sin(2*math.Pi*(freq*2.0-0.3)*t)*e2 +
				math.Sin(2*math.Pi*(freq*3.0)*t)*e3) * envAtk
			if l > 0.98 {
				l = 0.98
			} else if l < -0.98 {
				l = -0.98
			}
			if r > 0.98 {
				r = 0.98
			} else if r < -0.98 {
				r = -0.98
			}
			binary.LittleEndian.PutUint16(pcm[i*4:], uint16(int16(l*32767)))
			binary.LittleEndian.PutUint16(pcm[i*4+2:], uint16(int16(r*32767)))
		}
		bank[idx] = pcm
	}
	return bank
}

type l8MobileChimeSlot struct {
	data []byte
	pos  int
	gain float64
}

// l8MobileFXParams captures the live gameplay state driving real-time mobile audio bending.
type l8MobileFXParams struct {
	Movement     int
	Discord      float64
	Curse        l8GoatCurse
	TimeWarpMult float64
	KeyShift     int32
	ModKind      l8ModKind
	FlourishMode l8FlourishMode
	SoloSlot     l8VoiceSlot
	CollapseProg float64
	TrophyRate   float64
	MasterGain   float64
}

// l8MobileStream plays pre-rendered Level 8 & Title Duo 22.05 kHz OGG stems through
// zero-synth real-time DSP (pitch/speed bending, Goat sour detune ghost, tonal tilt,
// stereo echo, tremolo) plus a direct 8-slot chime mixer. Zero allocations per Read.
type l8MobileStream struct {
	mu           sync.Mutex
	tracks       [5][]byte
	trackRates   [5]int
	titleTrack   []byte
	titleRate    int
	loadedMoves  bool
	chimes       [l8MobNumChimes][]byte
	chimeSlots   [l8MobChimeSlots]l8MobileChimeSlot
	nextChimeIdx int

	titleMode  bool
	curTrack   int
	prevTrack  int
	pos        float64
	prevPos    float64
	detunePos  float64
	xfade      float64 // 0=done, >0 blending prev -> cur
	rate       float64
	targetRate float64
	masterGain float64
	fx         l8MobileFXParams

	wowPh   float64
	tremPh  float64
	lpL     float64
	lpR     float64
	delayL  [l8MobDelayLen]float64
	delayR  [l8MobDelayLen]float64
	delayIx int
}

func newL8MobileStream(loadMovements bool) *l8MobileStream {
	title, tr := loadVorbis22kBytes("assets/audio/l8_mob_title.ogg")
	s := &l8MobileStream{
		titleTrack: title,
		titleRate:  tr,
		rate:       1.0,
		targetRate: 1.0,
		masterGain: 1.0,
		fx:         l8MobileFXParams{TrophyRate: 1.0, TimeWarpMult: 1.0, MasterGain: 1.0},
	}
	if loadMovements {
		s.ensureMovementsLoadedLocked()
	}
	return s
}

func (s *l8MobileStream) ensureMovementsLoaded() {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.ensureMovementsLoadedLocked()
}

func (s *l8MobileStream) ensureMovementsLoadedLocked() {
	if s.loadedMoves {
		return
	}
	for mv := 0; mv < 5; mv++ {
		data, rate := loadVorbis22kBytes(fmt.Sprintf("assets/audio/l8_mob_mv%d.ogg", mv))
		s.tracks[mv] = data
		s.trackRates[mv] = rate
	}
	s.chimes = buildL8MobileChimeBank()
	s.loadedMoves = true
}

func (s *l8MobileStream) SetTitleMode(on bool) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.titleMode == on {
		return
	}
	s.titleMode = on
	s.pos = 0
	s.detunePos = 0
	s.xfade = 0
	s.rate = 1.0
	s.targetRate = 1.0
	s.lpL, s.lpR = 0, 0
	s.clearDelayLocked()
}

func (s *l8MobileStream) SetMovement(mv int) {
	if mv < 0 {
		mv = 0
	} else if mv > 4 {
		mv = 4
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.curTrack == mv {
		return
	}
	s.prevTrack = s.curTrack
	s.prevPos = s.pos
	s.curTrack = mv
	s.pos = 0
	s.detunePos = 0
	s.xfade = 1.0
}

func (s *l8MobileStream) SetMasterGain(g float64) {
	if g < 0 {
		g = 0
	}
	s.mu.Lock()
	s.masterGain = g
	s.fx.MasterGain = g
	s.mu.Unlock()
}

func (s *l8MobileStream) ResetEffects() {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.fx = l8MobileFXParams{
		Movement:     s.curTrack,
		TimeWarpMult: 1.0,
		TrophyRate:   1.0,
		MasterGain:   s.masterGain,
	}
	s.rate = 1.0
	s.targetRate = 1.0
	s.detunePos = s.pos
	s.lpL, s.lpR = 0, 0
	s.clearDelayLocked()
}

func (s *l8MobileStream) clearDelayLocked() {
	for i := range s.delayL {
		s.delayL[i] = 0
		s.delayR[i] = 0
	}
	s.delayIx = 0
}

func (s *l8MobileStream) ClearChimes() {
	s.mu.Lock()
	for i := range s.chimeSlots {
		s.chimeSlots[i].data = nil
		s.chimeSlots[i].pos = 0
		s.chimeSlots[i].gain = 0
	}
	s.mu.Unlock()
}

func (s *l8MobileStream) TriggerChime(midi int32, gain float64) {
	if midi < l8MobMinMidi {
		midi = l8MobMinMidi
	} else if midi > l8MobMaxMidi {
		midi = l8MobMaxMidi
	}
	idx := int(midi - l8MobMinMidi)
	s.mu.Lock()
	defer s.mu.Unlock()
	data := s.chimes[idx]
	if len(data) < 4 {
		return
	}
	slot := -1
	for i := range s.chimeSlots {
		if s.chimeSlots[i].data == nil {
			slot = i
			break
		}
	}
	if slot < 0 {
		slot = s.nextChimeIdx % l8MobChimeSlots
		s.nextChimeIdx++
	}
	s.chimeSlots[slot] = l8MobileChimeSlot{
		data: data,
		pos:  0,
		gain: gain,
	}
}

func (s *l8MobileStream) UpdateEffects(p l8MobileFXParams) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if p.Movement < 0 {
		p.Movement = 0
	} else if p.Movement > 4 {
		p.Movement = 4
	}
	if !s.titleMode && p.Movement != s.curTrack {
		s.prevTrack = s.curTrack
		s.prevPos = s.pos
		s.curTrack = p.Movement
		s.pos = 0
		s.detunePos = 0
		s.xfade = 1.0
	}
	if p.TrophyRate <= 0 {
		p.TrophyRate = 1.0
	}
	if p.TimeWarpMult <= 0 {
		p.TimeWarpMult = 1.0
	}
	s.fx = p
	s.masterGain = p.MasterGain

	rate := p.TrophyRate
	if p.KeyShift != 0 {
		rate *= math.Pow(2.0, float64(p.KeyShift)/12.0)
	}
	switch p.Curse {
	case l8CurseDrag:
		rate *= 0.68
	case l8CurseShatter:
		tw := p.TimeWarpMult
		if tw < 0.62 {
			tw = 0.62
		} else if tw > 1.38 {
			tw = 1.38
		}
		rate *= tw
	}
	if p.CollapseProg > 0 {
		cp := p.CollapseProg
		if cp > 1 {
			cp = 1
		}
		mult := 1.0 - 0.68*cp
		if mult < 0.32 {
			mult = 0.32
		}
		rate *= mult
	}
	if rate < 0.25 {
		rate = 0.25
	} else if rate > 3.2 {
		rate = 3.2
	}
	s.targetRate = rate
}

func sampleLoopStereo(data []byte, pos float64) (float64, float64) {
	inFrames := len(data) / 4
	if inFrames < 2 {
		return 0, 0
	}
	for pos >= float64(inFrames) {
		pos -= float64(inFrames)
	}
	for pos < 0 {
		pos += float64(inFrames)
	}
	i0 := int(pos)
	frac := pos - float64(i0)
	i1 := i0 + 1
	if i1 >= inFrames {
		i1 = 0
	}
	o0 := i0 * 4
	o1 := i1 * 4
	l0 := float64(int16(binary.LittleEndian.Uint16(data[o0:]))) / 32767.0
	r0 := float64(int16(binary.LittleEndian.Uint16(data[o0+2:]))) / 32767.0
	l1 := float64(int16(binary.LittleEndian.Uint16(data[o1:]))) / 32767.0
	r1 := float64(int16(binary.LittleEndian.Uint16(data[o1+2:]))) / 32767.0
	return l0 + (l1-l0)*frac, r0 + (r1-r0)*frac
}

func (s *l8MobileStream) Read(p []byte) (int, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	outFrames := len(p) / 4
	if outFrames == 0 {
		return 0, nil
	}

	var curData []byte
	var curRate int
	if s.titleMode {
		curData = s.titleTrack
		curRate = s.titleRate
	} else {
		curData = s.tracks[s.curTrack]
		curRate = s.trackRates[s.curTrack]
	}
	if curRate <= 0 {
		curRate = 22050
	}
	baseStep := float64(curRate) / float64(sampleRate)
	curLen := float64(len(curData) / 4)

	var prevData []byte
	prevStep := baseStep
	prevLen := 0.0
	if !s.titleMode && s.xfade > 0 {
		prevData = s.tracks[s.prevTrack]
		if pr := s.trackRates[s.prevTrack]; pr > 0 {
			prevStep = float64(pr) / float64(sampleRate)
		}
		prevLen = float64(len(prevData) / 4)
	}

	fx := s.fx
	wob := fx.Discord * 0.048
	sourMix := fx.Discord * 0.55
	if fx.Curse == l8CurseDetune {
		if wob < 0.075 {
			wob = 0.075
		}
		if sourMix < 0.52 {
			sourMix = 0.52
		}
	}
	useSour := sourMix > 0.005 && curLen >= 2
	if !useSour {
		s.detunePos = s.pos
	}

	delayWet, delayFb := 0.0, 0.0
	switch fx.ModKind {
	case l8ModEcho:
		delayWet, delayFb = 0.48, 0.42
	case l8ModShimmer:
		delayWet, delayFb = 0.32, 0.30
	case l8ModHorizon:
		delayWet, delayFb = 0.38, 0.38
	}
	useTrem := fx.ModKind == l8ModTremolo
	tiltMode := 0 // 0=neutral, 1=warm low, 2=crisp high
	if !s.titleMode && fx.FlourishMode != l8BreakNone {
		if fx.SoloSlot == l8SlotBass || fx.SoloSlot == l8SlotCello {
			tiltMode = 1
		} else {
			tiltMode = 2
		}
	}

	const (
		rateSlew = 1.0 / (0.045 * float64(sampleRate))
		xfStep   = 1.0 / l8MobXfadeLen
		lpAlpha  = 0.08
		tremInc  = 2.0 * math.Pi * 7.5 / float64(sampleRate)
	)
	mg := s.masterGain
	hasMusic := curLen >= 2

	for i := 0; i < outFrames; i++ {
		s.rate += (s.targetRate - s.rate) * rateSlew
		effRate := s.rate
		if wob > 0.0005 {
			s.wowPh += 0.00042
			if s.wowPh > 2*math.Pi*1000 {
				s.wowPh -= 2 * math.Pi * 1000
			}
			effRate *= 1.0 + wob*(0.65*math.Sin(s.wowPh)+0.35*math.Sin(s.wowPh*2.37))
		}
		if effRate < 0.15 {
			effRate = 0.15
		}

		var lv, rv float64
		if hasMusic {
			lv, rv = sampleLoopStereo(curData, s.pos)
			if useSour {
				sl, sr := sampleLoopStereo(curData, s.detunePos)
				// Stereo-swapped sour ghost head ~+1.0 to +1.5 semitones sharp.
				lv = lv*(1.0-sourMix*0.55) + sr*sourMix*0.75
				rv = rv*(1.0-sourMix*0.55) + sl*sourMix*0.75
				s.detunePos += baseStep * effRate * (1.062 + 0.030*math.Sin(s.wowPh*0.7))
				if s.detunePos >= curLen {
					s.detunePos -= curLen
				}
			}
			s.pos += baseStep * effRate
			if s.pos >= curLen {
				s.pos -= curLen
			}
			if s.xfade > 0 && prevLen >= 2 {
				pl, pr := sampleLoopStereo(prevData, s.prevPos)
				w := s.xfade
				lv = lv*(1.0-w) + pl*w
				rv = rv*(1.0-w) + pr*w
				s.prevPos += prevStep * effRate
				if s.prevPos >= prevLen {
					s.prevPos -= prevLen
				}
				s.xfade -= xfStep
				if s.xfade <= 0 {
					s.xfade = 0
				}
			}
		}

		if tiltMode != 0 {
			s.lpL += (lv - s.lpL) * lpAlpha
			s.lpR += (rv - s.lpR) * lpAlpha
			if tiltMode == 1 {
				lv = 0.72*s.lpL + 0.28*lv
				rv = 0.72*s.lpR + 0.28*rv
			} else {
				lv = lv - 0.48*s.lpL
				rv = rv - 0.48*s.lpR
			}
		}

		if delayWet >= 0.001 {
			dl := s.delayL[s.delayIx]
			dr := s.delayR[s.delayIx]
			s.delayL[s.delayIx] = lv + dr*delayFb
			s.delayR[s.delayIx] = rv + dl*delayFb
			s.delayIx++
			if s.delayIx >= l8MobDelayLen {
				s.delayIx = 0
			}
			lv += dl * delayWet
			rv += dr * delayWet
		}

		if useTrem {
			s.tremPh += tremInc
			if s.tremPh >= 2*math.Pi {
				s.tremPh -= 2 * math.Pi
			}
			modL := 0.78 + 0.22*math.Sin(s.tremPh)
			modR := 0.78 + 0.22*math.Sin(s.tremPh+0.9)
			lv *= modL
			rv *= modR
		}

		// Mix interactive chimes directly on top of the music bus (zero allocation).
		var chL, chR float64
		for ci := range s.chimeSlots {
			cs := &s.chimeSlots[ci]
			if cs.data == nil {
				continue
			}
			if cs.pos+4 > len(cs.data) {
				cs.data = nil
				continue
			}
			chL += (float64(int16(binary.LittleEndian.Uint16(cs.data[cs.pos:]))) / 32767.0) * cs.gain
			chR += (float64(int16(binary.LittleEndian.Uint16(cs.data[cs.pos+2:]))) / 32767.0) * cs.gain
			cs.pos += 4
			if cs.pos >= len(cs.data) {
				cs.data = nil
			}
		}

		// Scale music and chimes cleanly together, then soft-limit.
		outL := fastTanh((lv*1.12 + chL*0.85) * mg)
		outR := fastTanh((rv*1.12 + chR*0.85) * mg)
		binary.LittleEndian.PutUint16(p[i*4:], uint16(int16(outL*32767)))
		binary.LittleEndian.PutUint16(p[i*4+2:], uint16(int16(outR*32767)))
	}
	return outFrames * 4, nil
}
