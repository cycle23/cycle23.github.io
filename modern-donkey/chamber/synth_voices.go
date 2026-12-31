package chamber

import (
	"math"
)

// synthKind selects either MeltySynth SF2 rendering or one of the pure-Go
// analog Moog / light tropical DSP instruments.
type synthKind int

const (
	synthSF2 synthKind = iota
	synthIslandBass
	synthUkulele
	synthMarimba
	synthSteelPan
	synthMoogBass
	synthSpacePad
	synthMoogLead
	synthCosmicArp
)

const (
	maxDSPNotes  = 6
	dspEchoMaxFr = SampleRate / 2 // 500 ms buffer (supports 260 ms tape echo cleanly at 44.1 kHz)
)

// polyBLEP computes the second-order polynomial band-limited step correction
// for alias-reduced sawtooth and pulse oscillators.
func polyBLEP(t, dt float64) float64 {
	if dt <= 0 {
		return 0
	}
	if t < dt {
		x := t / dt
		return x + x - x*x - 1.0
	}
	if t > 1.0-dt {
		x := (t - 1.0) / dt
		return x*x + x + x + 1.0
	}
	return 0
}

func polyBLEPSaw(phase, dt float64) float64 {
	return (2.0*phase - 1.0) - polyBLEP(phase, dt)
}

func polyBLEPPulse(phase, dt, pw float64) float64 {
	v := -1.0
	if phase < pw {
		v = 1.0
	}
	v += polyBLEP(phase, dt)
	ph2 := phase - pw
	if ph2 < 0 {
		ph2 += 1.0
	}
	v -= polyBLEP(ph2, dt)
	return v
}

// moogLadder is the exact state-continuous 2-biquad closed-form bilinear 4-pole
// 24 dB/oct Minimoog Model D ladder filter ported from symphony-engine/scripts/moog_synth.py.
type moogBiquad struct {
	b0, b1, b2 float64
	a1, a2     float64
	z1, z2     float64
}

func (q *moogBiquad) setLP(fcHz, zeta, sr float64) {
	fc := fcHz
	if fc < 32.0 {
		fc = 32.0
	}
	if maxF := sr * 0.42; fc > maxF {
		fc = maxF
	}
	if zeta < 0.015 {
		zeta = 0.015
	}
	w := math.Tan(math.Pi * fc / sr)
	w2 := w * w
	d := 2.0 * zeta
	inv := 1.0 / (1.0 + d*w + w2)
	q.b0 = w2 * inv
	q.b1 = 2.0 * q.b0
	q.b2 = q.b0
	q.a1 = 2.0 * (w2 - 1.0) * inv
	q.a2 = (1.0 - d*w + w2) * inv
}

func (q *moogBiquad) process(x float64) float64 {
	y := q.b0*x + q.z1
	q.z1 = q.b1*x - q.a1*y + q.z2
	q.z2 = q.b2*x - q.a2*y
	return y
}

type moogLadder struct {
	s1, s2   moogBiquad
	updCount int
}

func (f *moogLadder) reset() {
	f.s1 = moogBiquad{}
	f.s2 = moogBiquad{}
	f.updCount = 0
}

func (f *moogLadder) process(x, cutoffHz, kRes, sr float64) float64 {
	if sr <= 0 {
		sr = SampleRate
	}
	if f.updCount == 0 {
		fc := cutoffHz
		if fc < 35.0 {
			fc = 35.0
		}
		if maxF := sr * 0.42; fc > maxF {
			fc = maxF
		}
		k := kRes
		if k < 0 {
			k = 0
		} else if k > 3.88 {
			k = 3.88
		}
		r := math.Pow(k, 0.25)
		zeta1 := math.Max(0.015, 1.0-0.70710678*r)
		zeta2 := 1.0 + 0.70710678*r
		f.s1.setLP(fc, zeta1, sr)
		f.s2.setLP(fc, zeta2, sr)
		f.updCount = 32
	}
	f.updCount--
	y := f.s2.process(f.s1.process(x))
	if math.IsNaN(y) || math.IsInf(y, 0) {
		f.reset()
		return 0
	}
	gainComp := 1.0 / (1.0 + 0.22*math.Max(0, math.Min(3.88, kRes)))
	return math.Tanh(y*gainComp*1.15) / 1.15
}

type dspNote struct {
	active    bool
	midi      int32
	freq      float64
	targetFr  float64
	vel       float64
	ageTick   int
	durTicks  int
	releasing bool
	env       float64
	fEnv      float64
	ageSec    float64
	ph0       float64
	ph1       float64
	ph2       float64
	ph3       float64
	lfoPh     float64
	pan       float64
	ladL      moogLadder
	ladR      moogLadder
	lpState   float64
}

type dspVoice struct {
	info        InstrumentInfo
	mobileMode  bool
	notes       [maxDSPNotes]dspNote
	nextSlot    int
	vol         int32
	volGain     float64
	pitchBend   float64
	detune      float64
	filterBoost float64
	echoBoost   float64
	swirlPh     float64
	idleTicks   int
	arpCount    int
	// Asymmetric stereo ping-pong tape echo (375 ms L / 250 ms R) with 1-pole LP damping.
	echoL     []float64
	echoR     []float64
	echoIdxL  int
	echoIdxR  int
	echoLenL  int
	echoLenR  int
	echoLpL   float64
	echoLpR   float64
	echoInit  bool
}

func midiToFreq(m int32) float64 {
	return 440.0 * math.Pow(2.0, float64(m-69)/12.0)
}

func newDSPVoice(info InstrumentInfo, mobileMode bool) *dspVoice {
	v := &dspVoice{
		info:       info,
		mobileMode: mobileMode,
		vol:        118,
		volGain:    118.0 / 127.0,
		idleTicks:  999,
	}
	if info.Synth == synthMoogLead || info.Synth == synthCosmicArp {
		sr := SampleRate
		if mobileMode {
			sr = mobileSampleRate
		}
		v.echoLenL = int(math.Round(0.375 * float64(sr)))
		v.echoLenR = int(math.Round(0.250 * float64(sr)))
		if v.echoLenL > dspEchoMaxFr {
			v.echoLenL = dspEchoMaxFr
		}
		if v.echoLenR > dspEchoMaxFr {
			v.echoLenR = dspEchoMaxFr
		}
		v.echoL = make([]float64, v.echoLenL)
		v.echoR = make([]float64, v.echoLenR)
		v.echoInit = true
	}
	return v
}

func (v *dspVoice) setVolume(vol int32) {
	if vol < 0 {
		vol = 0
	} else if vol > 127 {
		vol = 127
	}
	v.vol = vol
	v.volGain = float64(vol) / 127.0
}

func (v *dspVoice) setDetune(bend float64) {
	v.detune = bend
}

func (v *dspVoice) applyPitchDrop(target, slew float64) {
	v.pitchBend += (target - v.pitchBend) * slew
}

func (v *dspVoice) setFilterBright(boost float64) {
	if boost < 0 {
		boost = 0
	} else if boost > 1.0 {
		boost = 1.0
	}
	v.filterBoost = boost
}

func (v *dspVoice) setEchoBoost(boost float64) {
	if boost < 0 {
		boost = 0
	} else if boost > 1.0 {
		boost = 1.0
	}
	v.echoBoost = boost
}

func (v *dspVoice) trigger(midi, vel int32, holdTicks int, slurred bool) {
	v.idleTicks = 0
	if midi < v.info.MinMidi {
		midi = v.info.MinMidi
	} else if midi > v.info.MaxMidi {
		midi = v.info.MaxMidi
	}
	if vel > v.info.MaxVel {
		vel = v.info.MaxVel
	}
	if vel < 36 {
		vel = 36
	}
	velNorm := float64(vel) / 127.0
	freq := midiToFreq(midi)

	// Monophonic glide voices (Moog Bass & Moog Lead) reuse slot 0 for silky legato portamento.
	slot := v.nextSlot
	if v.info.Synth == synthMoogBass || v.info.Synth == synthMoogLead {
		slot = 0
		n := &v.notes[0]
		if n.active && slurred {
			n.midi = midi
			n.targetFr = freq
			n.vel = velNorm
			n.ageTick = 0
			n.durTicks = holdTicks
			n.releasing = false
			n.fEnv = math.Max(n.fEnv, 0.72)
			return
		}
	} else {
		// Prefer a free slot; otherwise steal oldest.
		chosen := -1
		for i := 0; i < maxDSPNotes; i++ {
			idx := (v.nextSlot + i) % maxDSPNotes
			if !v.notes[idx].active {
				chosen = idx
				break
			}
		}
		if chosen >= 0 {
			slot = chosen
		}
		v.nextSlot = (slot + 1) % maxDSPNotes
	}

	pan := (float64(v.info.Pan) - 64.0) / 64.0
	if v.info.Synth == synthCosmicArp {
		if v.arpCount%2 == 0 {
			pan = -0.45
		} else {
			pan = 0.45
		}
		v.arpCount++
	}

	n := &v.notes[slot]
	*n = dspNote{
		active:   true,
		midi:     midi,
		freq:     freq,
		targetFr: freq,
		vel:      velNorm,
		durTicks: holdTicks,
		env:      0,
		fEnv:     1.0,
		pan:      pan,
		lfoPh:    float64(slot) * 0.8,
	}
	if v.info.Synth == synthUkulele {
		n.ph0 = 0.04 * float64(slot)
	}
}

func (v *dspVoice) releaseSoft() {
	for i := range v.notes {
		if v.notes[i].active {
			v.notes[i].releasing = true
		}
	}
}

func (v *dspVoice) hardStop() {
	v.pitchBend = 0
	v.detune = 0
	v.filterBoost = 0
	v.echoBoost = 0
	for i := range v.notes {
		v.notes[i] = dspNote{}
	}
	if v.echoInit {
		for i := range v.echoL {
			v.echoL[i] = 0
		}
		for i := range v.echoR {
			v.echoR[i] = 0
		}
		v.echoIdxL = 0
		v.echoIdxR = 0
		v.echoLpL = 0
		v.echoLpR = 0
	}
	v.idleTicks = 999
}

func (v *dspVoice) tick() {
	anyActive := false
	for i := range v.notes {
		n := &v.notes[i]
		if !n.active {
			continue
		}
		anyActive = true
		n.ageTick++
		if n.durTicks > 0 && n.ageTick >= n.durTicks {
			n.releasing = true
		}
	}
	if anyActive {
		v.idleTicks = 0
	} else {
		v.idleTicks++
	}
}

func (v *dspVoice) renderAdd(frames int, mixL, mixR []float64, sr int) {
	idleLimit := desktopIdleCutoff
	if v.mobileMode {
		idleLimit = mobileIdleCutoff
	}
	if v.echoInit {
		idleLimit = desktopIdleCutoff + 80
	}
	if v.idleTicks > idleLimit {
		return
	}
	if sr <= 0 {
		sr = SampleRate
	}
	fsr := float64(sr)
	dtSec := 1.0 / fsr
	bendMult := math.Pow(2.0, (v.pitchBend+v.detune)/(4096.0*12.0))
	masterG := v.info.Gain * v.volGain * 0.28
	bright := v.filterBoost

	for i := 0; i < frames; i++ {
		v.swirlPh += 0.20 * dtSec
		if v.swirlPh >= 1.0 {
			v.swirlPh -= 1.0
		}
		var sL, sR float64
		for k := range v.notes {
			n := &v.notes[k]
			if !n.active {
				continue
			}
			n.ageSec += dtSec
			if n.freq != n.targetFr {
				glide := 0.0028
				if v.info.Synth == synthMoogLead {
					glide = 0.0018
				}
				n.freq += (n.targetFr - n.freq) * glide
			}
			f := n.freq * bendMult
			if f < 20 {
				f = 20
			}
			dt := f / fsr
			if dt > 0.42 {
				dt = 0.42
			}

			var outL, outR float64
			switch v.info.Synth {
			case synthIslandBass:
				// Warm woody island acoustic bass with buoyant pluck attack.
				if n.releasing {
					n.env *= 1.0 - dtSec*18.0
				} else if n.ageSec < 0.008 {
					n.env = n.ageSec / 0.008
				} else {
					n.env = math.Exp(-(n.ageSec - 0.008) * 3.1)
				}
				n.ph0 += dt
				if n.ph0 >= 1 {
					n.ph0 -= 1
				}
				p := 2.0 * math.Pi * n.ph0
				body := math.Sin(p)*0.78 + math.Sin(2*p)*0.26*math.Exp(-n.ageSec*7.0) + math.Sin(3*p)*0.09*math.Exp(-n.ageSec*14.0)
				sample := body * n.env * n.vel * 1.15
				outL, outR = sample, sample

			case synthUkulele:
				// Sunlit nylon ukulele pluck: 4 harmonics decaying from bright to mellow.
				if n.releasing {
					n.env *= 1.0 - dtSec*14.0
				} else if n.ageSec < 0.004 {
					n.env = n.ageSec / 0.004
				} else {
					n.env = math.Exp(-(n.ageSec - 0.004) * 3.8)
				}
				n.ph0 += dt
				if n.ph0 >= 1 {
					n.ph0 -= 1
				}
				p := 2.0 * math.Pi * n.ph0
				d2 := math.Exp(-n.ageSec * 6.5)
				d3 := math.Exp(-n.ageSec * 11.0)
				d4 := math.Exp(-n.ageSec * 16.0)
				sig := math.Sin(p)*0.62 + math.Sin(2*p)*0.30*d2 + math.Sin(3*p)*0.16*d3 + math.Sin(4*p)*0.08*d4
				// Gentle one-pole nylon body smoothing
				n.lpState += (sig - n.lpState) * 0.42
				sample := n.lpState * n.env * n.vel * 0.72
				outL, outR = sample, sample

			case synthMarimba:
				// Rosewood marimba bar modal synth (fundamental + 3.98x overtone + brief mallet thock).
				if n.releasing {
					n.env *= 1.0 - dtSec*16.0
				} else if n.ageSec < 0.003 {
					n.env = n.ageSec / 0.003
				} else {
					n.env = math.Exp(-(n.ageSec - 0.003) * 4.4)
				}
				n.ph0 += dt
				if n.ph0 >= 1 {
					n.ph0 -= 1
				}
				n.ph1 += dt * 3.98
				if n.ph1 >= 1 {
					n.ph1 -= 1
				}
				n.ph2 += dt * 9.2
				if n.ph2 >= 1 {
					n.ph2 -= 1
				}
				over := math.Exp(-n.ageSec * 18.0)
				thock := math.Exp(-n.ageSec * 55.0)
				sig := math.Sin(2*math.Pi*n.ph0)*0.78 + math.Sin(2*math.Pi*n.ph1)*0.22*over + math.Sin(2*math.Pi*n.ph2)*0.07*thock
				sample := sig * n.env * n.vel * 0.88
				outL, outR = sample, sample

			case synthSteelPan:
				// Caribbean steel drum: harmonic triad (1x, 2x, 3x) with 18ms metallic bloom & gentle shimmer beating.
				if n.releasing {
					n.env *= 1.0 - dtSec*12.0
				} else if n.ageSec < 0.018 {
					n.env = n.ageSec / 0.018
				} else {
					n.env = math.Exp(-(n.ageSec - 0.018) * 3.4)
				}
				n.ph0 += dt
				if n.ph0 >= 1 {
					n.ph0 -= 1
				}
				n.ph1 += dt * 1.0035
				if n.ph1 >= 1 {
					n.ph1 -= 1
				}
				n.ph2 += dt * 2.0
				if n.ph2 >= 1 {
					n.ph2 -= 1
				}
				n.ph3 += dt * 3.0
				if n.ph3 >= 1 {
					n.ph3 -= 1
				}
				d2 := math.Exp(-n.ageSec * 4.8)
				d3 := math.Exp(-n.ageSec * 9.5)
				fund := 0.5*(math.Sin(2*math.Pi*n.ph0)+math.Sin(2*math.Pi*n.ph1)) * 0.66
				oct := math.Sin(2*math.Pi*n.ph2) * 0.28 * d2
				twl := math.Sin(2*math.Pi*n.ph3) * 0.14 * d3
				sample := (fund + oct + twl) * n.env * n.vel * 0.86
				outL, outR = sample, sample

			case synthMoogBass:
				// Classic Model D Taurus/Minimoog bass: twin saw + sub-octave square + mixer overdrive.
				if n.releasing {
					n.env *= 1.0 - dtSec*16.0
				} else if n.ageSec < 0.005 {
					n.env = n.ageSec / 0.005
				} else {
					n.env += (0.72 - n.env) * dtSec * 8.0
				}
				n.fEnv *= 1.0 - dtSec*7.5
				n.ph0 += dt
				if n.ph0 >= 1 {
					n.ph0 -= 1
				}
				n.ph1 += dt * 1.0045
				if n.ph1 >= 1 {
					n.ph1 -= 1
				}
				n.ph2 += dt * 0.5
				if n.ph2 >= 1 {
					n.ph2 -= 1
				}
				raw := polyBLEPSaw(n.ph0, dt)*0.42 + polyBLEPSaw(n.ph1, dt)*0.30 + polyBLEPPulse(n.ph2, dt*0.5, 0.45)*0.48
				pre := math.Tanh(raw * 2.6)
				swirl := 0.5 + 0.5*math.Sin(2.0*math.Pi*v.swirlPh)
				cutoff := 220.0 + swirl*210.0 + n.fEnv*(1850.0+bright*1700.0) + bright*560.0
				kRes := 2.45 + bright*1.05
				filt := n.ladL.process(pre, cutoff, kRes, fsr)
				sample := filt * n.env * n.vel * 0.96
				outL, outR = sample, sample

			case synthSpacePad:
				// Lush analog space-rock polysynth pad: 3 detuned saws + warm triangle with slow swirl ladder.
				if n.releasing {
					n.env *= 1.0 - dtSec*2.6
				} else if n.ageSec < 0.22 {
					n.env = n.ageSec / 0.22
				} else {
					n.env += (0.86 - n.env) * dtSec * 2.0
				}
				n.lfoPh += 0.21 * dtSec
				if n.lfoPh >= 1 {
					n.lfoPh -= 1
				}
				n.ph0 += dt * 0.994
				if n.ph0 >= 1 {
					n.ph0 -= 1
				}
				n.ph1 += dt
				if n.ph1 >= 1 {
					n.ph1 -= 1
				}
				n.ph2 += dt * 1.006
				if n.ph2 >= 1 {
					n.ph2 -= 1
				}
				sA := polyBLEPSaw(n.ph0, dt)
				sB := polyBLEPSaw(n.ph1, dt)
				sC := polyBLEPSaw(n.ph2, dt)
				tri := 2.0*math.Abs(2.0*n.ph1-1.0) - 1.0
				inL := math.Tanh((sA*0.36 + sB*0.24 + tri*0.20) * 1.35)
				inR := math.Tanh((sC*0.36 + sB*0.24 + tri*0.20) * 1.35)
				breath := 0.5 + 0.5*math.Sin(2.0*math.Pi*n.lfoPh)
				cutoff := 520.0 + breath*760.0 + bright*1650.0
				kRes := 1.75 + bright*1.45
				outL = n.ladL.process(inL, cutoff, kRes, fsr) * n.env * n.vel * 0.58
				outR = n.ladR.process(inR, cutoff, kRes, fsr) * n.env * n.vel * 0.58

			case synthMoogLead:
				// Expressive Model D space-rock solo lead: twin detuned saw + 35% pulse + delayed vibrato.
				if n.releasing {
					n.env *= 1.0 - dtSec*6.5
				} else if n.ageSec < 0.032 {
					n.env = n.ageSec / 0.032
				} else {
					n.env += (0.85 - n.env) * dtSec * 4.5
				}
				n.fEnv *= 1.0 - dtSec*2.8
				n.lfoPh += 5.4 * dtSec
				if n.lfoPh >= 1 {
					n.lfoPh -= 1
				}
				vibAmt := 0.0
				if n.ageSec > 0.18 {
					vibAmt = math.Min(1.0, (n.ageSec-0.18)/0.32) * 0.0044
				}
				dtV := dt * (1.0 + math.Sin(2.0*math.Pi*n.lfoPh)*vibAmt)
				n.ph0 += dtV
				if n.ph0 >= 1 {
					n.ph0 -= 1
				}
				n.ph1 += dtV * 1.0042
				if n.ph1 >= 1 {
					n.ph1 -= 1
				}
				raw := polyBLEPSaw(n.ph0, dtV)*0.40 + polyBLEPPulse(n.ph1, dtV, 0.35)*0.34
				pre := math.Tanh(raw * 1.75)
				swirl := 0.5 + 0.5*math.Sin(2.0*math.Pi*v.swirlPh)
				cutoff := 680.0 + swirl*420.0 + n.fEnv*(1900.0+bright*1700.0) + bright*820.0
				kRes := 2.75 + bright*0.85
				filt := n.ladL.process(pre, cutoff, kRes, fsr)
				sample := filt * n.env * n.vel * 0.88
				outL, outR = sample, sample

			case synthCosmicArp:
				// Berlin-school modular sequencer pluck with snappy Model D 4-pole ladder sweep.
				if n.releasing {
					n.env *= 1.0 - dtSec*18.0
				} else if n.ageSec < 0.003 {
					n.env = n.ageSec / 0.003
				} else {
					n.env = math.Exp(-(n.ageSec - 0.003) * 6.4)
				}
				n.fEnv = math.Exp(-n.ageSec * 11.5)
				n.ph0 += dt
				if n.ph0 >= 1 {
					n.ph0 -= 1
				}
				n.ph1 += dt * 0.998
				if n.ph1 >= 1 {
					n.ph1 -= 1
				}
				raw := polyBLEPPulse(n.ph0, dt, 0.28)*0.44 + polyBLEPSaw(n.ph1, dt)*0.36
				pre := math.Tanh(raw * 1.85)
				swirl := 0.5 + 0.5*math.Sin(2.0*math.Pi*v.swirlPh)
				cutoff := 310.0 + swirl*260.0 + n.fEnv*(3400.0+bright*1800.0) + bright*620.0
				kRes := 2.95 + bright*0.65
				filt := n.ladL.process(pre, cutoff, kRes, fsr)
				sample := filt * n.env * n.vel * 0.78
				outL, outR = sample, sample
			}

			// Constant-power stereo pan placement
			angle := (n.pan + 1.0) * 0.25 * math.Pi
			pL := math.Cos(angle)
			pR := math.Sin(angle)
			sL += outL * pL
			sR += outR * pR

			if n.releasing && n.env < 0.0025 {
				n.active = false
				n.env = 0
			} else if n.ageSec > 5.0 && !v.info.Bowed {
				n.active = false
			}
		}

		// Asymmetric LP-damped stereo ping-pong tape echo (375 ms L / 250 ms R).
		if v.echoInit && v.echoLenL > 0 && v.echoLenR > 0 {
			dL := v.echoL[v.echoIdxL]
			dR := v.echoR[v.echoIdxR]
			v.echoLpL += (dL - v.echoLpL) * 0.24
			v.echoLpR += (dR - v.echoLpR) * 0.24
			fb := 0.34 + v.echoBoost*0.24
			wet := 0.28 + v.echoBoost*0.18
			v.echoL[v.echoIdxL] = sL + v.echoLpR*fb
			v.echoR[v.echoIdxR] = sR + v.echoLpL*fb
			v.echoIdxL++
			if v.echoIdxL >= v.echoLenL {
				v.echoIdxL = 0
			}
			v.echoIdxR++
			if v.echoIdxR >= v.echoLenR {
				v.echoIdxR = 0
			}
			sL += v.echoLpL * wet
			sR += v.echoLpR * wet
		}

		mixL[i] += sL * masterG
		mixR[i] += sR * masterG
	}
}
