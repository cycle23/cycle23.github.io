package main

import (
	"encoding/binary"
	"math"
	"math/rand"
)

func buildCountdownTone(stage int) []byte {
	// Stage 0 ("5"): 523 Hz beep -> Stage 4 ("1"): 146.8 Hz deep brassy match horn.
	freqs := [5]float64{523.25, 440.00, 329.63, 246.94, 146.83}
	durs := [5]float64{0.17, 0.20, 0.24, 0.30, 0.68}
	freq := freqs[stage]
	durSec := durs[stage]
	hornMix := float64(stage) / 4.0 // 0.0 = pure beep, 1.0 = full stadium horn
	n := int(float64(sampleRate) * durSec)
	buf := make([]byte, n*4)
	for i := 0; i < n; i++ {
		t := float64(i) / float64(sampleRate)
		var env float64
		if stage == 4 {
			env = math.Min(1.0, t/0.015) * math.Exp(-t*1.8)
			if i > n-800 {
				env *= float64(n-i) / 800.0
			}
		} else {
			env = math.Min(1.0, t/0.008) * math.Exp(-t*(11.0-float64(stage)*1.8))
		}
		beep := 0.65*math.Sin(2*math.Pi*freq*t) + 0.25*math.Sin(2*math.Pi*freq*2.0*t)
		// Brassy stadium horn: rich odd+even harmonics + fifth/octave power chord on the final horn.
		horn := 0.50*math.Sin(2*math.Pi*freq*t) +
			0.30*math.Sin(2*math.Pi*freq*2*t) +
			0.22*math.Sin(2*math.Pi*freq*3*t) +
			0.14*math.Sin(2*math.Pi*freq*4*t) +
			0.10*math.Sin(2*math.Pi*freq*1.5*t)
		s := (1-hornMix)*beep + hornMix*horn
		gain := 0.72 + 0.26*hornMix
		v := int16(math.Max(-1, math.Min(1, s*env*gain)) * 32767)
		binary.LittleEndian.PutUint16(buf[i*4:], uint16(v))
		binary.LittleEndian.PutUint16(buf[i*4+2:], uint16(v))
	}
	return buf
}

// buildBuzzerSFX: dual-reed stadium air-horn / sports buzzer with arena echo tail (1.85s).
func buildBuzzerSFX() []byte {
	const durSec = 1.85
	n := int(float64(sampleRate) * durSec)
	dry := make([]float64, n)
	for i := 0; i < n; i++ {
		t := float64(i) / float64(sampleRate)
		if t > 0.85 {
			break
		}
		env := math.Min(1.0, t/0.010) * math.Exp(-t*0.75)
		if t > 0.80 {
			env *= (0.85 - t) / 0.05
		}
		saw1 := 2.0 * (t*155.56 - math.Floor(t*155.56+0.5))
		saw2 := 2.0 * (t*157.40 - math.Floor(t*157.40+0.5))
		saw3 := 2.0 * (t*233.08 - math.Floor(t*233.08+0.5))
		// Overlaid blaring horn/honk chord (D#4 + G4 + A#4) for brassy stadium bite.
		honk1 := 2.0 * (t*311.13 - math.Floor(t*311.13+0.5))
		honk2 := 2.0 * (t*392.00 - math.Floor(t*392.00+0.5))
		honk3 := 2.0 * (t*466.16 - math.Floor(t*466.16+0.5))
		base := 0.40*saw1 + 0.40*saw2 + 0.25*saw3
		honk := 0.30*honk1 + 0.20*honk2 + 0.16*honk3
		dry[i] = math.Tanh((base+honk)*2.3) * env
	}
	// Stadium slapback echoes (140ms, 290ms, 470ms, 680ms) with gentle air-absorption damping.
	taps := []struct {
		delay int
		gain  float64
	}{
		{int(0.14 * sampleRate), 0.42},
		{int(0.29 * sampleRate), 0.26},
		{int(0.47 * sampleRate), 0.15},
		{int(0.68 * sampleRate), 0.08},
	}
	buf := make([]byte, n*4)
	lp := 0.0
	for i := 0; i < n; i++ {
		wet := 0.0
		for _, tp := range taps {
			if i >= tp.delay {
				wet += dry[i-tp.delay] * tp.gain
			}
		}
		lp += (wet - lp) * 0.28 // soften high frequencies on echoes
		s := dry[i] + lp
		if i > n-1200 {
			s *= float64(n-i) / 1200.0
		}
		v := int16(math.Max(-1, math.Min(1, s*0.86)) * 32767)
		binary.LittleEndian.PutUint16(buf[i*4:], uint16(v))
		binary.LittleEndian.PutUint16(buf[i*4+2:], uint16(v))
	}
	return buf
}

func buildCountdownBank() [5][]byte {
	var bank [5][]byte
	for i := 0; i < 5; i++ {
		bank[i] = buildCountdownTone(i)
	}
	return bank
}

// buildL8CountBeepSFX synthesizes a soft, warm pitched metronome beep for Level 8's 3-2-1 intro (no buzzer).
func buildL8CountBeepSFX(freq, durSec, peak float64) []byte {
	n := int(float64(sampleRate) * durSec)
	buf := make([]byte, n*4)
	for i := 0; i < n; i++ {
		t := float64(i) / float64(sampleRate)
		env := math.Min(1.0, t/0.008) * math.Exp(-t*(14.0/math.Max(0.11, durSec)))
		if i > n-320 {
			env *= float64(n-i) / 320.0
		}
		s := 0.78*math.Sin(2*math.Pi*freq*t) + 0.22*math.Sin(2*math.Pi*freq*2.0*t)
		v := int16(math.Max(-1, math.Min(1, s*env*peak)) * 32767)
		binary.LittleEndian.PutUint16(buf[i*4:], uint16(v))
		binary.LittleEndian.PutUint16(buf[i*4+2:], uint16(v))
	}
	return buf
}

func buildGoatWindupSFX() []byte {
	// Short double-scrape / low snort telegraph (~0.24s) so player hears the incoming charge.
	n := int(float64(sampleRate) * 0.24)
	buf := make([]byte, n*4)
	for i := 0; i < n; i++ {
		t := float64(i) / float64(sampleRate)
		env := math.Sin(math.Pi*t/0.24) * (0.65 + 0.35*math.Sin(2*math.Pi*22*t))
		f := 165.0 + 180.0*t/0.24
		s := 0.55*math.Sin(2*math.Pi*f*t) + 0.30*math.Sin(2*math.Pi*f*2.03*t) + 0.15*math.Sin(2*math.Pi*f*3.1*t)
		v := int16(math.Max(-1, math.Min(1, s*env*0.75)) * 32767)
		binary.LittleEndian.PutUint16(buf[i*4:], uint16(v))
		binary.LittleEndian.PutUint16(buf[i*4+2:], uint16(v))
	}
	return buf
}

func buildGoatChargeSFX() []byte {
	// Punchy downward-to-upward snort-rush (~0.32s) when the goat launches into a charge.
	n := int(float64(sampleRate) * 0.32)
	buf := make([]byte, n*4)
	for i := 0; i < n; i++ {
		t := float64(i) / float64(sampleRate)
		env := math.Min(1.0, t/0.015) * math.Exp(-t*5.5)
		f := 210.0 + 340.0*(t/0.32)
		s := 0.5*math.Sin(2*math.Pi*f*t) + 0.35*math.Sin(2*math.Pi*f*1.5*t) + 0.15*math.Sin(2*math.Pi*95*t)
		v := int16(math.Max(-1, math.Min(1, s*env*0.85)) * 32767)
		binary.LittleEndian.PutUint16(buf[i*4:], uint16(v))
		binary.LittleEndian.PutUint16(buf[i*4+2:], uint16(v))
	}
	return buf
}

func buildGoatHopSFX() []byte {
	// Quick springy boing (~0.18s) when the goat hops.
	n := int(float64(sampleRate) * 0.18)
	buf := make([]byte, n*4)
	for i := 0; i < n; i++ {
		t := float64(i) / float64(sampleRate)
		env := math.Min(1.0, t/0.01) * math.Exp(-t*9.0)
		f := 240.0 + 280.0*(t/0.18)
		s := 0.7*math.Sin(2*math.Pi*f*t) + 0.3*math.Sin(2*math.Pi*f*2.0*t)
		v := int16(math.Max(-1, math.Min(1, s*env*0.75)) * 32767)
		binary.LittleEndian.PutUint16(buf[i*4:], uint16(v))
		binary.LittleEndian.PutUint16(buf[i*4+2:], uint16(v))
	}
	return buf
}

// pitchShiftPCM resamples 44.1 kHz stereo 16-bit PCM by rate (>1 raises pitch).
func pitchShiftPCM(src []byte, rate float64) []byte {
	if len(src) < 8 || rate <= 0 {
		return src
	}
	inFrames := len(src) / 4
	outFrames := int(float64(inFrames) / rate)
	if outFrames < 1 {
		return src
	}
	out := make([]byte, outFrames*4)
	for i := 0; i < outFrames; i++ {
		pos := float64(i) * rate
		idx := int(pos)
		if idx >= inFrames-1 {
			idx = inFrames - 2
		}
		frac := pos - float64(idx)
		for ch := 0; ch < 2; ch++ {
			off0 := idx*4 + ch*2
			off1 := (idx+1)*4 + ch*2
			s0 := int16(binary.LittleEndian.Uint16(src[off0:]))
			s1 := int16(binary.LittleEndian.Uint16(src[off1:]))
			val := int16(float64(s0)*(1-frac) + float64(s1)*frac)
			binary.LittleEndian.PutUint16(out[i*4+ch*2:], uint16(val))
		}
	}
	return out
}

var pentatonicHz = [10]float64{523.25, 587.33, 659.25, 783.99, 880.00, 1046.50, 1174.66, 1318.51, 1567.98, 1760.00}

// letterScaleDegree maps a letter A-Z onto a pentatonic scale degree 0..9.
func letterScaleDegree(ch byte) int {
	if ch < 'A' || ch > 'Z' {
		return 0
	}
	return int(ch-'A') % len(pentatonicHz)
}

// buildScaleTone synthesizes a soft tuned blip with a 5 ms attack and click-free tail.
// timbre 0 = wooden marimba (signs), 1 = glassy bell (nature), 2 = plucked string (objects).
func buildScaleTone(freq float64, timbre int) []byte {
	durSec := [3]float64{0.22, 0.34, 0.20}[timbre%3]
	n := int(sampleRate * durSec)
	attack := sampleRate * 5 / 1000
	release := sampleRate * 15 / 1000
	buf := make([]byte, n*4)
	for i := 0; i < n; i++ {
		t := float64(i) / float64(sampleRate)
		var sig, env float64
		switch timbre % 3 {
		case 0: // marimba: fundamental + fast-decaying 4th partial
			env = math.Exp(-t * 16)
			sig = 0.80*math.Sin(2*math.Pi*freq*t) + 0.20*math.Exp(-t*40)*math.Sin(2*math.Pi*freq*4*t)
		case 1: // bell: fundamental + inharmonic 2.76x partial
			env = math.Exp(-t * 9)
			sig = 0.70*math.Sin(2*math.Pi*freq*t) + 0.30*math.Exp(-t*14)*math.Sin(2*math.Pi*freq*2.76*t)
		default: // pluck: fundamental + 2nd/3rd harmonics decaying quickly
			env = math.Exp(-t * 18)
			sig = 0.65*math.Sin(2*math.Pi*freq*t) + 0.25*math.Exp(-t*30)*math.Sin(2*math.Pi*freq*2*t) + 0.10*math.Exp(-t*45)*math.Sin(2*math.Pi*freq*3*t)
		}
		if i < attack {
			env *= float64(i) / float64(attack)
		}
		if i > n-release {
			env *= float64(n-i) / float64(release)
		}
		s := int16(math.Max(-1, math.Min(1, sig*env*0.70)) * 32767)
		lo, hi := byte(s), byte(s>>8)
		off := i * 4
		buf[off], buf[off+1], buf[off+2], buf[off+3] = lo, hi, lo, hi
	}
	return buf
}

func buildPingBank() [3][10][]byte {
	var bank [3][10][]byte
	for tb := 0; tb < 3; tb++ {
		for d, f := range pentatonicHz {
			bank[tb][d] = buildScaleTone(f, tb)
		}
	}
	return bank
}

func buildPingSFX() []byte {
	const durSec = 0.18
	n := int(sampleRate * durSec)
	buf := make([]byte, n*4)
	for i := 0; i < n; i++ {
		t := float64(i) / float64(sampleRate)
		env := math.Exp(-t * 22.0)
		if i < 64 {
			env *= float64(i) / 64.0
		}
		sig := 0.65*math.Sin(2*math.Pi*1174.66*t) + 0.35*math.Sin(2*math.Pi*2349.32*t)
		s := int16(math.Max(-1, math.Min(1, sig*env*0.85)) * 32767)
		lo, hi := byte(s), byte(s>>8)
		off := i * 4
		buf[off], buf[off+1], buf[off+2], buf[off+3] = lo, hi, lo, hi
	}
	return buf
}

func buildPingGoldSFX() []byte {
	const durSec = 0.30
	n := int(sampleRate * durSec)
	buf := make([]byte, n*4)
	for i := 0; i < n; i++ {
		t := float64(i) / float64(sampleRate)
		freq := 1318.51
		if t >= 0.09 {
			freq = 1760.0
		}
		env := math.Exp(-t * 11.0)
		if i < 64 {
			env *= float64(i) / 64.0
		}
		sig := 0.60*math.Sin(2*math.Pi*freq*t) + 0.30*math.Sin(2*math.Pi*freq*2*t) + 0.10*math.Sin(2*math.Pi*freq*3*t)
		s := int16(math.Max(-1, math.Min(1, sig*env*0.90)) * 32767)
		lo, hi := byte(s), byte(s>>8)
		off := i * 4
		buf[off], buf[off+1], buf[off+2], buf[off+3] = lo, hi, lo, hi
	}
	return buf
}

// buildSweepSFX synthesizes a pitch sweep from f0 to f1. style: 0 bright power-up (square-ish +
// vibrato), 1 laser zap (saw-like), 2 cartoon boing (wobbly sine), 3 glassy freeze (bell partials).
func buildSweepSFX(f0, f1, dur float64, style int) []byte {
	n := int(sampleRate * dur)
	buf := make([]byte, n*4)
	phase := 0.0
	for i := 0; i < n; i++ {
		t := float64(i) / float64(sampleRate)
		p := t / dur
		f := f0 * math.Pow(f1/f0, p)
		var env, sig float64
		switch style {
		case 0:
			f *= 1 + 0.03*math.Sin(2*math.Pi*18*t)
			env = math.Min(1, t/0.01) * (1 - 0.6*p)
		case 1:
			env = math.Min(1, t/0.003) * math.Exp(-t*9)
		case 2:
			f *= 1 + 0.25*math.Sin(2*math.Pi*14*t)*(1-p)
			env = math.Min(1, t/0.004) * math.Exp(-t*6)
		default:
			env = math.Min(1, t/0.004) * math.Exp(-t*7)
		}
		phase += 2 * math.Pi * f / float64(sampleRate)
		switch style {
		case 0:
			sig = 0.6*math.Sin(phase) + 0.25*math.Sin(3*phase) + 0.12*math.Sin(5*phase)
		case 1:
			sig = 0.55*math.Sin(phase) + 0.27*math.Sin(2*phase) + 0.18*math.Sin(3*phase)
		case 2:
			sig = math.Sin(phase)
		default:
			sig = 0.6*math.Sin(phase) + 0.3*math.Sin(2.76*phase) + 0.1*math.Sin(5.4*phase)
		}
		if i > n-400 {
			env *= float64(n-i) / 400
		}
		s := int16(math.Max(-1, math.Min(1, sig*env*0.65)) * 32767)
		lo, hi := byte(s), byte(s>>8)
		off := i * 4
		buf[off], buf[off+1], buf[off+2], buf[off+3] = lo, hi, lo, hi
	}
	return buf
}

func buildTinkleSFX(reverse bool) []byte {
	// 4-note sparkling chime (~0.48s): ascending on warp out, descending (reverse) on warp back in.
	notes := [4]float64{1046.5, 1318.5, 1568.0, 2093.0} // C6, E6, G6, C7
	if reverse {
		notes = [4]float64{2093.0, 1568.0, 1318.5, 1046.5}
	}
	const durSec = 0.48
	total := int(float64(sampleRate) * durSec)
	buf := make([]byte, total*4)
	for i := 0; i < total; i++ {
		t := float64(i) / float64(sampleRate)
		var s float64
		for k, f := range notes {
			nt := t - float64(k)*0.07
			if nt < 0 {
				continue
			}
			env := math.Exp(-nt * 11.0)
			if nt < 0.005 {
				env *= nt / 0.005
			}
			s += (math.Sin(2*math.Pi*f*nt)*0.7 + math.Sin(4*math.Pi*f*nt)*0.3) * env
		}
		v := int16(math.Max(-1, math.Min(1, s*0.32)) * 32767)
		binary.LittleEndian.PutUint16(buf[i*4:], uint16(v))
		binary.LittleEndian.PutUint16(buf[i*4+2:], uint16(v))
	}
	return buf
}

// buildSwirlVariant: 9.5s lush harmonic analog-synth pitch-bend swirl with varied reverb, echo, and crystal shimmer.
func buildSwirlVariant(variant int) []byte {
	const durSec = 9.50
	n := int(float64(sampleRate) * durSec)
	dry := make([]float64, n)
	p1, p2, p3, pCrys := 0.0, 0.0, 0.0, 0.0
	baseFreqs := [4]float64{220.0, 146.83, 261.63, 196.0}
	lfoRates := [4]float64{0.95, 0.55, 1.45, 0.72}
	warbles := [4]float64{6.4, 3.8, 8.2, 5.1}
	crysGain := [4]float64{0.28, 0.14, 0.36, 0.22}
	bf := baseFreqs[variant%4]
	lr := lfoRates[variant%4]
	wb := warbles[variant%4]
	cg := crysGain[variant%4]
	for i := 0; i < n; i++ {
		t := float64(i) / float64(sampleRate)
		// Gentle attack + long sustain on initial tones.
		env := math.Min(1.0, t/0.18) * math.Exp(-t*0.16)
		bend := 1.0 + 0.65*math.Sin(2*math.Pi*lr*t) + 0.14*math.Sin(2*math.Pi*wb*t)
		f1 := bf * bend
		f2 := bf * 1.498 * (1.0 + 0.22*math.Sin(2*math.Pi*lr*t+0.7)) // fifth harmony
		f3 := bf * 2.0 * (1.0 + 0.16*math.Cos(2*math.Pi*lr*t*0.5))   // octave pad
		p1 += 2 * math.Pi * f1 / float64(sampleRate)
		p2 += 2 * math.Pi * f2 / float64(sampleRate)
		p3 += 2 * math.Pi * f3 / float64(sampleRate)
		pCrys += 2 * math.Pi * (bf * 4.0 * bend) / float64(sampleRate)
		s1 := math.Sin(p1) + 0.35*math.Sin(2*p1)
		s2 := math.Sin(p2) * 0.55
		s3 := math.Sin(p3) * 0.35
		crys := math.Sin(pCrys) * cg * math.Exp(-t*0.45) * (0.5 + 0.5*math.Sin(2*math.Pi*3.2*t))
		dry[i] = math.Tanh((s1+s2+s3)*0.55+crys) * env
	}
	// Per-variant reverb, echo, and crystal tail.
	tapSets := [4][]struct {
		delay int
		gain  float64
	}{
		{{int(0.18 * sampleRate), 0.44}, {int(0.42 * sampleRate), 0.34}, {int(0.78 * sampleRate), 0.24}, {int(1.25 * sampleRate), 0.16}},
		{{int(0.32 * sampleRate), 0.50}, {int(0.64 * sampleRate), 0.38}, {int(0.96 * sampleRate), 0.28}, {int(1.55 * sampleRate), 0.18}},
		{{int(0.12 * sampleRate), 0.40}, {int(0.29 * sampleRate), 0.32}, {int(0.58 * sampleRate), 0.26}, {int(1.10 * sampleRate), 0.20}},
		{{int(0.26 * sampleRate), 0.48}, {int(0.52 * sampleRate), 0.36}, {int(1.04 * sampleRate), 0.25}, {int(1.68 * sampleRate), 0.15}},
	}
	taps := tapSets[variant%4]
	lpAlpha := [4]float64{0.24, 0.15, 0.34, 0.18}[variant%4]
	buf := make([]byte, n*4)
	lp := 0.0
	for i := 0; i < n; i++ {
		wet := 0.0
		for _, tp := range taps {
			if i >= tp.delay {
				wet += dry[i-tp.delay] * tp.gain
			}
		}
		lp += (wet - lp) * lpAlpha
		s := dry[i] + lp
		if i > n-2400 {
			s *= float64(n-i) / 2400.0
		}
		v := int16(math.Max(-1, math.Min(1, s*0.65)) * 32767)
		binary.LittleEndian.PutUint16(buf[i*4:], uint16(v))
		binary.LittleEndian.PutUint16(buf[i*4+2:], uint16(v))
	}
	return buf
}

func buildTinklySwirlSFX() []byte {
	const durSec = 0.95
	n := int(float64(sampleRate) * durSec)
	buf := make([]byte, n*4)
	phase := 0.0
	for i := 0; i < n; i++ {
		t := float64(i) / float64(sampleRate)
		env := math.Min(1.0, t/0.015) * math.Exp(-t*3.2)
		f := (1120.0 + 420.0*math.Sin(2*math.Pi*4.5*t)) * (1.0 + 0.06*math.Sin(2*math.Pi*16*t))
		phase += 2 * math.Pi * f / float64(sampleRate)
		sig := 0.65*math.Sin(phase) + 0.25*math.Sin(2.76*phase) + 0.10*math.Sin(5.4*phase)
		v := int16(math.Max(-1, math.Min(1, sig*env*0.65)) * 32767)
		binary.LittleEndian.PutUint16(buf[i*4:], uint16(v))
		binary.LittleEndian.PutUint16(buf[i*4+2:], uint16(v))
	}
	return buf
}

func buildMidSwirlSFX() []byte {
	const durSec = 2.60
	n := int(float64(sampleRate) * durSec)
	buf := make([]byte, n*4)
	phase := 0.0
	for i := 0; i < n; i++ {
		t := float64(i) / float64(sampleRate)
		env := math.Min(1.0, t/0.03) * math.Exp(-t*0.95)
		f := (480.0 + 240.0*math.Sin(2*math.Pi*2.8*t)) * (1.0 + 0.10*math.Sin(2*math.Pi*12*t))
		phase += 2 * math.Pi * f / float64(sampleRate)
		saw := 2.0 * (phase/(2*math.Pi) - math.Floor(phase/(2*math.Pi)+0.5))
		sig := math.Tanh(saw * 1.5)
		v := int16(math.Max(-1, math.Min(1, sig*env*0.65)) * 32767)
		binary.LittleEndian.PutUint16(buf[i*4:], uint16(v))
		binary.LittleEndian.PutUint16(buf[i*4+2:], uint16(v))
	}
	return buf
}

func buildSwirlBank() [4][]byte {
	var b [4][]byte
	for i := 0; i < 4; i++ {
		b[i] = buildSwirlVariant(i)
	}
	return b
}

// buildExaggeratedLaserSFX: plasma ignition snap + exaggerated retro pew-pew dive + FM warble + sub thump + stereo slap echoes (~0.58s).
func buildExaggeratedLaserSFX() []byte {
	const dur = 0.58
	n := int(sampleRate * dur)
	dryL := make([]float64, n)
	dryR := make([]float64, n)
	r := rand.New(rand.NewSource(1337))
	phMain, phSub := 0.0, 0.0
	for i := 0; i < n; i++ {
		t := float64(i) / float64(sampleRate)
		var sig, fizz float64
		if t < 0.022 {
			snapEnv := math.Exp(-t * 170.0)
			sig += ((r.Float64()*2-1)*0.55 + math.Sin(2*math.Pi*4500*t)*0.55) * snapEnv
		}
		if t < 0.40 {
			p := t / 0.40
			baseF := 3800.0 * math.Pow(140.0/3800.0, math.Pow(p, 0.72))
			warble := 1.0 + 0.24*math.Sin(2*math.Pi*58.0*t)*(1.0-0.35*p)
			phMain += 2 * math.Pi * baseF * warble / float64(sampleRate)
			saw := 2.0 * (phMain/(2*math.Pi) - math.Floor(phMain/(2*math.Pi)+0.5))
			sq := 1.0
			if math.Sin(phMain) < 0 {
				sq = -1.0
			}
			env := math.Min(1.0, t/0.003) * math.Exp(-t*4.6)
			sig += math.Tanh((0.55*saw+0.35*sq+0.45*math.Sin(phMain))*1.65) * env * 0.78
		}
		if t < 0.26 {
			subF := 180.0 * math.Pow(42.0/180.0, t/0.26)
			phSub += 2 * math.Pi * subF / float64(sampleRate)
			subEnv := math.Min(1.0, t/0.004) * math.Exp(-t*10.5)
			sig += math.Sin(phSub) * subEnv * 0.56
		}
		if t >= 0.14 && t < 0.56 {
			ft := t - 0.14
			fizzEnv := math.Min(1.0, ft/0.025) * math.Exp(-ft*6.5)
			fizz = (r.Float64()*2 - 1) * (0.45 + 0.55*math.Sin(2*math.Pi*95*t)) * fizzEnv * 0.24
		}
		dryL[i] = sig + fizz*1.05
		dryR[i] = sig + fizz*0.92
	}
	d1, d2 := int(math.Round(0.085*float64(sampleRate))), int(math.Round(0.165*float64(sampleRate)))
	buf := make([]byte, n*4)
	for i := 0; i < n; i++ {
		sl := dryL[i]
		sr := dryR[i]
		if i >= d1 {
			sl += dryR[i-d1] * 0.34
			sr += dryL[i-d1] * 0.28
		}
		if i >= d2 {
			sl += dryL[i-d2] * 0.20
			sr += dryR[i-d2] * 0.24
		}
		fade := 1.0
		if i > n-600 {
			fade = float64(n-i) / 600.0
		}
		vl := int16(math.Max(-1, math.Min(1, math.Tanh(sl*fade*0.95)*0.90)) * 32767)
		vr := int16(math.Max(-1, math.Min(1, math.Tanh(sr*fade*0.95)*0.90)) * 32767)
		binary.LittleEndian.PutUint16(buf[i*4:], uint16(vl))
		binary.LittleEndian.PutUint16(buf[i*4+2:], uint16(vr))
	}
	return buf
}

// buildLassoSFX: overhead rope twirl whooshes + whip-throw sweep + supersonic bullwhip N-wave CRACK + canyon slapbacks + taut rope cinch (~0.72s).
func buildLassoSFX() []byte {
	const dur = 0.72
	n := int(sampleRate * dur)
	dryL := make([]float64, n)
	dryR := make([]float64, n)
	r := rand.New(rand.NewSource(77))
	var bp1, bp2, lpCrack float64
	twangPh := 0.0
	for i := 0; i < n; i++ {
		t := float64(i) / float64(sampleRate)
		nz := r.Float64()*2 - 1
		var sl, sr float64

		if t < 0.28 {
			p := t / 0.28
			cyc := math.Sin(2 * math.Pi * 9.0 * t)
			env := (0.42 + 0.58*math.Max(0, cyc)) * math.Sin(math.Pi*math.Min(1, p*1.05))
			fc := 350.0 + 1050.0*(0.5+0.5*cyc)
			alpha := math.Min(0.75, 2*math.Pi*fc/float64(sampleRate))
			bp1 += (nz - bp1) * alpha
			bp2 += (bp1 - bp2) * alpha
			whoosh := (bp1 - bp2*0.65) * env * 1.15
			pan := 0.5 + 0.38*math.Cos(2*math.Pi*9.0*t)
			sl += whoosh * pan * 1.4
			sr += whoosh * (1.0 - pan) * 1.4
		}

		if t >= 0.28 && t < 0.362 {
			u := (t - 0.28) / 0.082
			fc := 500.0 + 3700.0*u*u
			alpha := math.Min(0.88, 2*math.Pi*fc/float64(sampleRate))
			bp1 += (nz - bp1) * alpha
			throw := bp1 * (0.28 + 0.72*u) * 1.10
			sl += throw * 0.90
			sr += throw * 1.10
		}

		if dt := t - 0.36; dt >= 0 && dt < 0.075 {
			var nwave float64
			switch {
			case dt < 0.0007:
				nwave = dt / 0.0007
			case dt < 0.0024:
				nwave = 1.0 - 2.0*(dt-0.0007)/0.0017
			case dt < 0.0046:
				nwave = -1.0 + (dt-0.0024)/0.0022
			}
			lpCrack += (nz - lpCrack) * 0.16
			hiCrack := (nz - lpCrack) * math.Exp(-dt*95.0) * 1.18
			crack := math.Tanh((nwave*1.35 + hiCrack) * 1.55)
			sl += crack * 0.98
			sr += crack * 0.98
		}

		if dt := t - 0.38; dt >= 0 && dt < 0.28 {
			f := 140.0 + 120.0*(1.0-math.Exp(-dt*18.0))
			twangPh += 2 * math.Pi * f / float64(sampleRate)
			env := math.Min(1.0, dt/0.006) * math.Exp(-dt*11.5)
			tw := (0.68*math.Sin(twangPh) + 0.26*math.Sin(2*twangPh) + 0.06*math.Sin(3*twangPh)) * env * 0.42
			sl += tw
			sr += tw
		}
		dryL[i] = sl
		dryR[i] = sr
	}

	echoes := []struct {
		d    int
		gain float64
		lp   float64
	}{
		{int(math.Round(0.065 * float64(sampleRate))), 0.36, 0.34},
		{int(math.Round(0.135 * float64(sampleRate))), 0.22, 0.22},
		{int(0.220 * sampleRate), 0.12, 0.14},
	}
	var eL, eR [3]float64
	buf := make([]byte, n*4)
	for i := 0; i < n; i++ {
		sl, sr := dryL[i], dryR[i]
		for k, ec := range echoes {
			if i >= ec.d {
				eL[k] += (dryR[i-ec.d] - eL[k]) * ec.lp
				eR[k] += (dryL[i-ec.d] - eR[k]) * ec.lp
				sl += eL[k] * ec.gain
				sr += eR[k] * ec.gain
			}
		}
		fade := 1.0
		if i > n-700 {
			fade = float64(n-i) / 700.0
		}
		vl := int16(math.Max(-1, math.Min(1, math.Tanh(sl*fade*0.92)*0.92)) * 32767)
		vr := int16(math.Max(-1, math.Min(1, math.Tanh(sr*fade*0.92)*0.92)) * 32767)
		binary.LittleEndian.PutUint16(buf[i*4:], uint16(vl))
		binary.LittleEndian.PutUint16(buf[i*4+2:], uint16(vr))
	}
	return buf
}

// buildHayBaleBounceSFX: heavy compressed-straw thump + elastic spring/jaw-harp boing + dry hay rustle (~0.52s stereo).
func buildHayBaleBounceSFX() []byte {
	const dur = 0.52
	n := int(math.Round(float64(sampleRate) * dur))
	buf := make([]byte, n*4)
	r := rand.New(rand.NewSource(111))
	phTh, phBo := 0.0, 0.0
	var lp1, lp2 float64
	for i := 0; i < n; i++ {
		t := float64(i) / float64(sampleRate)
		nz := r.Float64()*2 - 1
		var s float64
		// 1. Muffled heavy hay-bale cushion thump (110 -> 48 Hz)
		if t < 0.24 {
			f := 110.0 * math.Pow(48.0/110.0, t/0.24)
			phTh += 2 * math.Pi * f / float64(sampleRate)
			env := math.Min(1.0, t/0.008) * math.Exp(-t*12.5)
			s += math.Tanh(math.Sin(phTh)*1.8) * env * 0.72
		}
		// 2. Elastic resonant barn-spring / jaw-harp boing (115 -> 490 -> 260 Hz)
		if t < 0.48 {
			p := t / 0.48
			f := 115.0 + 375.0*math.Exp(-t*11.0)*math.Sin(2*math.Pi*4.8*t+0.4) + 145.0*(1.0-math.Exp(-t*10.0))
			phBo += 2 * math.Pi * f / float64(sampleRate)
			env := math.Min(1.0, t/0.006) * math.Exp(-p*4.4)
			s += (0.58*math.Sin(phBo) + 0.28*math.Sin(2*phBo) + 0.14*math.Sin(3*phBo)) * env * 0.56
		}
		// 3. Dry rustling hay-straw scatter (stereo bandpass noise)
		lp1 += (nz - lp1) * 0.18
		lp2 += (lp1 - lp2) * 0.42
		rustleEnv := math.Min(1.0, t/0.015) * math.Exp(-t*6.8) * (0.65 + 0.35*math.Sin(2*math.Pi*28*t))
		rustle := (lp1 - lp2*0.7) * rustleEnv * 0.75
		fade := 1.0
		if i > n-500 {
			fade = float64(n-i) / 500.0
		}
		vl := int16(math.Max(-1, math.Min(1, math.Tanh((s+rustle*1.08)*fade)*0.90)) * 32767)
		vr := int16(math.Max(-1, math.Min(1, math.Tanh((s+rustle*0.92)*fade)*0.90)) * 32767)
		binary.LittleEndian.PutUint16(buf[i*4:], uint16(vl))
		binary.LittleEndian.PutUint16(buf[i*4+2:], uint16(vr))
	}
	return buf
}

// buildIceFreezeSFX: sparkling crystalline ice-chime cluster + crisp ice-formation cracks + alpine frost wind (~0.58s stereo).
func buildIceFreezeSFX() []byte {
	const dur = 0.58
	n := int(math.Round(float64(sampleRate) * dur))
	buf := make([]byte, n*4)
	r := rand.New(rand.NewSource(222))
	chimes := []struct {
		t0, f, amp, pan float64
	}{
		{0.00, 1760.0, 0.24, 0.30},
		{0.03, 2349.3, 0.22, 0.72},
		{0.06, 2793.8, 0.20, 0.42},
		{0.09, 3520.0, 0.18, 0.80},
		{0.13, 4186.0, 0.16, 0.25},
		{0.17, 3136.0, 0.18, 0.62},
		{0.22, 4698.6, 0.14, 0.48},
	}
	cracks := []struct {
		t0, amp, pan float64
	}{
		{0.015, 0.85, 0.35},
		{0.070, 0.72, 0.70},
		{0.145, 0.64, 0.42},
		{0.240, 0.48, 0.64},
	}
	var lpWind, hpCrack float64
	for i := 0; i < n; i++ {
		t := float64(i) / float64(sampleRate)
		nz := r.Float64()*2 - 1
		var sl, sr float64
		// 1. Brisk alpine icy wind whoosh
		lpWind += (nz - lpWind) * 0.22
		windEnv := math.Sin(math.Pi*math.Min(1.0, t/dur)) * math.Exp(-t*2.4)
		wind := (nz - lpWind*0.55) * windEnv * 0.30
		sl += wind * (0.85 + 0.25*math.Sin(2*math.Pi*3.5*t))
		sr += wind * (0.85 - 0.25*math.Sin(2*math.Pi*3.5*t))
		// 2. Crisp crystalline ice-formation fracture cracks
		hpCrack += (nz - hpCrack) * 0.14
		for _, ck := range cracks {
			if dt := t - ck.t0; dt >= 0 && dt < 0.055 {
				cEnv := math.Min(1.0, dt/0.001) * math.Exp(-dt*115.0)
				snap := (nz - hpCrack) * cEnv * ck.amp * 0.78
				sl += snap * (1.2 - ck.pan*0.5)
				sr += snap * (0.7 + ck.pan*0.5)
			}
		}
		// 3. Shimmering high-frequency ice-crystal chime bells
		for _, ch := range chimes {
			if dt := t - ch.t0; dt >= 0 {
				env := math.Min(1.0, dt/0.003) * math.Exp(-dt*8.2)
				bell := (0.65*math.Sin(2*math.Pi*ch.f*dt) + 0.25*math.Sin(2*math.Pi*ch.f*2.02*dt) + 0.10*math.Sin(2*math.Pi*ch.f*3.14*dt)) * env * ch.amp
				sl += bell * (1.2 - ch.pan*0.5)
				sr += bell * (0.7 + ch.pan*0.5)
			}
		}
		fade := 1.0
		if i > n-550 {
			fade = float64(n-i) / 550.0
		}
		vl := int16(math.Max(-1, math.Min(1, math.Tanh(sl*fade*1.05)*0.88)) * 32767)
		vr := int16(math.Max(-1, math.Min(1, math.Tanh(sr*fade*1.05)*0.88)) * 32767)
		binary.LittleEndian.PutUint16(buf[i*4:], uint16(vl))
		binary.LittleEndian.PutUint16(buf[i*4+2:], uint16(vr))
	}
	return buf
}

// buildYodelSFX: literal Alpine yodel (chest-to-falsetto leaps with vibrato).
func buildYodelSFX() []byte {
	notes := []struct{ f, dur float64 }{
		{440.0, 0.10}, {659.25, 0.09}, {523.25, 0.09}, {880.0, 0.10}, {659.25, 0.09}, {987.77, 0.18},
	}
	total := 0.0
	for _, nt := range notes {
		total += nt.dur
	}
	n := int(sampleRate * total)
	buf := make([]byte, n*4)
	phase := 0.0
	curT := 0.0
	idx := 0
	for i := 0; i < n; i++ {
		t := float64(i) / float64(sampleRate)
		for idx < len(notes)-1 && t >= curT+notes[idx].dur {
			curT += notes[idx].dur
			idx++
		}
		lt := t - curT
		f := notes[idx].f * (1 + 0.025*math.Sin(2*math.Pi*12*t))
		phase += 2 * math.Pi * f / float64(sampleRate)
		env := math.Min(1, lt/0.008) * math.Min(1, (notes[idx].dur-lt)/0.012)
		if env < 0 {
			env = 0
		}
		sig := 0.65*math.Sin(phase) + 0.25*math.Sin(2*phase) + 0.10*math.Sin(3*phase)
		s := int16(math.Max(-1, math.Min(1, sig*env*0.78)) * 32767)
		lo, hi := byte(s), byte(s>>8)
		off := i * 4
		buf[off], buf[off+1], buf[off+2], buf[off+3] = lo, hi, lo, hi
	}
	return buf
}

// buildNoiseThudSFX: low thump + filtered noise crash (piano landing).
func buildNoiseThudSFX() []byte {
	const dur = 0.45
	n := int(sampleRate * dur)
	buf := make([]byte, n*4)
	r := rand.New(rand.NewSource(42))
	lp := 0.0
	for i := 0; i < n; i++ {
		t := float64(i) / float64(sampleRate)
		lp += (r.Float64()*2 - 1 - lp) * 0.25
		thud := math.Sin(2*math.Pi*(90-50*t/dur)*t) * math.Exp(-t*10)
		chord := (math.Sin(2*math.Pi*196*t) + math.Sin(2*math.Pi*233*t) + math.Sin(2*math.Pi*277*t)) * 0.18 * math.Exp(-t*5)
		sig := 0.6*thud + 0.5*lp*math.Exp(-t*12) + chord
		env := math.Min(1, t/0.002)
		if i > n-400 {
			env *= float64(n-i) / 400
		}
		s := int16(math.Max(-1, math.Min(1, sig*env*0.7)) * 32767)
		lo, hi := byte(s), byte(s>>8)
		off := i * 4
		buf[off], buf[off+1], buf[off+2], buf[off+3] = lo, hi, lo, hi
	}
	return buf
}

// buildOneUpSFX: bright rising arpeggio C5-E5-G5-C6-E6 with a held top note (extra life).
func buildOneUpSFX() []byte {
	notes := []float64{523.25, 659.25, 783.99, 1046.50, 1318.51}
	const noteDur = 0.075
	const tail = 0.30
	total := noteDur*float64(len(notes)) + tail
	n := int(sampleRate * total)
	buf := make([]byte, n*4)
	for i := 0; i < n; i++ {
		t := float64(i) / float64(sampleRate)
		idx := int(t / noteDur)
		if idx >= len(notes) {
			idx = len(notes) - 1
		}
		lt := t - float64(idx)*noteDur
		f := notes[idx]
		env := math.Min(1, lt/0.004) * math.Exp(-lt*7)
		if t > total-0.02 {
			env *= (total - t) / 0.02
		}
		sig := 0.55*math.Sin(2*math.Pi*f*t) + 0.25*math.Sin(2*math.Pi*f*2*t) + 0.12*math.Sin(2*math.Pi*f*3*t)
		s := int16(math.Max(-1, math.Min(1, sig*env*0.70)) * 32767)
		lo, hi := byte(s), byte(s>>8)
		off := i * 4
		buf[off], buf[off+1], buf[off+2], buf[off+3] = lo, hi, lo, hi
	}
	return buf
}

func buildTallyPopSFX() []byte {
	const durSec = 0.09
	n := int(sampleRate * durSec)
	buf := make([]byte, n*4)
	for i := 0; i < n; i++ {
		t := float64(i) / float64(sampleRate)
		freq := 740.0 + 480.0*(t/durSec)
		env := math.Exp(-t * 32.0)
		if i < 48 {
			env *= float64(i) / 48.0
		}
		sig := 0.72*math.Sin(2*math.Pi*freq*t) + 0.28*math.Sin(2*math.Pi*freq*2*t)
		s := int16(math.Max(-1, math.Min(1, sig*env*0.80)) * 32767)
		lo, hi := byte(s), byte(s>>8)
		off := i * 4
		buf[off], buf[off+1], buf[off+2], buf[off+3] = lo, hi, lo, hi
	}
	return buf
}

func buildTallyRowSFX() []byte {
	const durSec = 0.10
	n := int(sampleRate * durSec)
	buf := make([]byte, n*4)
	for i := 0; i < n; i++ {
		t := float64(i) / float64(sampleRate)
		freq := 523.25
		if t >= 0.04 {
			freq = 783.99
		}
		env := math.Exp(-t * 28.0)
		if i < 48 {
			env *= float64(i) / 48.0
		}
		sig := 0.65*math.Sin(2*math.Pi*freq*t) + 0.35*math.Sin(2*math.Pi*freq*2*t)
		s := int16(math.Max(-1, math.Min(1, sig*env*0.75)) * 32767)
		lo, hi := byte(s), byte(s>>8)
		off := i * 4
		buf[off], buf[off+1], buf[off+2], buf[off+3] = lo, hi, lo, hi
	}
	return buf
}

// buildCasinoBellSFX: bright rapid-ringing slot/casino bell (0.65s).
func buildCasinoBellSFX() []byte {
	const dur = 0.65
	n := int(sampleRate * dur)
	buf := make([]byte, n*4)
	for i := 0; i < n; i++ {
		t := float64(i) / float64(sampleRate)
		// Rapid 16 Hz hammer strikes decaying over 0.65s
		strike := math.Mod(t, 1.0/16.0)
		env := math.Exp(-strike*28.0) * math.Exp(-t*2.4)
		sig := 0.50*math.Sin(2*math.Pi*1567.98*t) +
			0.30*math.Sin(2*math.Pi*2093.00*t) +
			0.20*math.Sin(2*math.Pi*2637.02*t)
		s := int16(math.Max(-1, math.Min(1, sig*env*0.88)) * 32767)
		lo, hi := byte(s), byte(s>>8)
		off := i * 4
		buf[off], buf[off+1], buf[off+2], buf[off+3] = lo, hi, lo, hi
	}
	return buf
}

func buildTallyDoneSFX() []byte {
	const durSec = 0.32
	n := int(sampleRate * durSec)
	buf := make([]byte, n*4)
	for i := 0; i < n; i++ {
		t := float64(i) / float64(sampleRate)
		freq := 523.25
		if t >= 0.08 {
			freq = 659.25
		}
		if t >= 0.16 {
			freq = 1046.50
		}
		env := math.Exp(-t * 8.5)
		if i < 64 {
			env *= float64(i) / 64.0
		}
		sig := 0.60*math.Sin(2*math.Pi*freq*t) + 0.25*math.Sin(2*math.Pi*freq*1.5*t) + 0.15*math.Sin(2*math.Pi*freq*2*t)
		s := int16(math.Max(-1, math.Min(1, sig*env*0.88)) * 32767)
		lo, hi := byte(s), byte(s>>8)
		off := i * 4
		buf[off], buf[off+1], buf[off+2], buf[off+3] = lo, hi, lo, hi
	}
	return buf
}

// buildSymphonicNoteBank synthesizes 10 expressive bowed-string / circus-brass notes
// (rich harmonic series + 5.5 Hz vibrato + warm body sustain) for L7 goat-hit melodies.
func buildSymphonicNoteBank() [10][]byte {
	freqs := [10]float64{196.00, 220.00, 261.63, 293.66, 329.63, 392.00, 440.00, 523.25, 587.33, 659.25}
	var bank [10][]byte
	const durSec = 1.45
	n := int(float64(sampleRate) * durSec)
	for idx, bf := range freqs {
		buf := make([]byte, n*4)
		phase := 0.0
		for i := 0; i < n; i++ {
			t := float64(i) / float64(sampleRate)
			// Bowed-string attack + long blending sustain + smooth release.
			env := math.Min(1.0, t/0.07) * math.Exp(-t*0.95)
			vib := 1.0 + 0.012*math.Sin(2*math.Pi*5.5*t)*math.Min(1.0, t/0.12)
			phase += 2 * math.Pi * (bf * vib) / float64(sampleRate)
			// Rich string/brass harmonic series (1..6).
			sig := 0.55*math.Sin(phase) +
				0.28*math.Sin(2*phase) +
				0.18*math.Sin(3*phase) +
				0.11*math.Sin(4*phase) +
				0.07*math.Sin(5*phase) +
				0.04*math.Sin(6*phase)
			s := math.Tanh(sig*1.25) * env * 0.65
			v := int16(math.Max(-1, math.Min(1, s)) * 32767)
			binary.LittleEndian.PutUint16(buf[i*4:], uint16(v))
			binary.LittleEndian.PutUint16(buf[i*4+2:], uint16(v))
		}
		bank[idx] = buf
	}
	return bank
}

// buildClassicBongSFX synthesizes a massive Tuba + Bass Drum + Gong BONG for hater in L7 classic mode.
func buildClassicBongSFX() []byte {
	const durSec = 1.85
	n := int(float64(sampleRate) * durSec)
	buf := make([]byte, n*4)
	pDrum, pTuba := 0.0, 0.0
	for i := 0; i < n; i++ {
		t := float64(i) / float64(sampleRate)
		drumEnv := math.Exp(-t * 4.2)
		fDrum := 28.0 + 37.0*math.Exp(-t*22.0) // deep 808/hip-hop sub-kick (65Hz -> 28Hz)
		pDrum += 2 * math.Pi * fDrum / float64(sampleRate)
		drum := math.Sin(pDrum) * drumEnv * 0.85

		tubaEnv := math.Min(1.0, t/0.025) * math.Exp(-t*2.1)
		pTuba += 2 * math.Pi * 49.00 / float64(sampleRate)
		tuba := (math.Sin(pTuba) + 0.45*math.Sin(2*pTuba) + 0.22*math.Sin(3*pTuba)) * tubaEnv * 0.50

		gongEnv := math.Min(1.0, t/0.020) * math.Exp(-t*1.65)
		gong := (0.50*math.Sin(2*math.Pi*98.0*t) + 0.35*math.Sin(2*math.Pi*155.6*t) + 0.22*math.Sin(2*math.Pi*233.1*t) + 0.14*math.Sin(2*math.Pi*311.1*t)) * gongEnv * 0.42

		s := math.Tanh((drum+tuba+gong)*1.2) * 0.92
		v := int16(math.Max(-1, math.Min(1, s)) * 32767)
		binary.LittleEndian.PutUint16(buf[i*4:], uint16(v))
		binary.LittleEndian.PutUint16(buf[i*4+2:], uint16(v))
	}
	return buf
}

// buildL8GoatWhooshSFX synthesizes a gentle 0.36s sweeping band-pass wind whoosh for Level 8 Goats.
func buildL8GoatWhooshSFX() []byte {
	const durSec = 0.36
	n := int(float64(sampleRate) * durSec)
	buf := make([]byte, n*4)
	rng := rand.New(rand.NewSource(8811))
	lp, prevLP := 0.0, 0.0
	for i := 0; i < n; i++ {
		u := float64(i) / float64(n-1)
		env := 0.5 * (1.0 - math.Cos(2*math.Pi*u))
		fc := 280.0 + 680.0*math.Sin(math.Pi*u)
		alpha := math.Min(0.45, 2*math.Pi*fc/float64(sampleRate))
		noise := rng.Float64()*2.0 - 1.0
		lp += (noise - lp) * alpha
		bp := lp - prevLP
		prevLP = lp
		s := math.Tanh(bp*3.2) * env * 0.55
		v := int16(math.Max(-1, math.Min(1, s)) * 32767)
		binary.LittleEndian.PutUint16(buf[i*4:], uint16(v))
		binary.LittleEndian.PutUint16(buf[i*4+2:], uint16(v))
	}
	return buf
}

// buildL8GoatGrazeSFX synthesizes a soft 0.28s muted thud + air-brush for Level 8 Goat hits.
func buildL8GoatGrazeSFX() []byte {
	const durSec = 0.28
	n := int(math.Round(float64(sampleRate) * durSec))
	buf := make([]byte, n*4)
	rng := rand.New(rand.NewSource(8822))
	phase, lp := 0.0, 0.0
	for i := 0; i < n; i++ {
		t := float64(i) / float64(sampleRate)
		atk := math.Min(1.0, t/0.012)
		thudEnv := atk * math.Exp(-t*13.0)
		freq := 44.0 + 66.0*math.Exp(-t*18.0)
		phase += 2 * math.Pi * freq / float64(sampleRate)
		thud := math.Sin(phase) * thudEnv * 0.72
		noise := rng.Float64()*2.0 - 1.0
		lp += (noise - lp) * 0.09
		brush := lp * atk * math.Exp(-t*9.5) * 0.55
		s := math.Tanh((thud+brush)*1.1) * 0.60
		v := int16(math.Max(-1, math.Min(1, s)) * 32767)
		binary.LittleEndian.PutUint16(buf[i*4:], uint16(v))
		binary.LittleEndian.PutUint16(buf[i*4+2:], uint16(v))
	}
	return buf
}

// buildL8FireworkLaunchSFX synthesizes a gentle 0.28s ascending whistle + soft fuse hiss.
func buildL8FireworkLaunchSFX() []byte {
	const durSec = 0.28
	n := int(math.Round(float64(sampleRate) * durSec))
	buf := make([]byte, n*4)
	rng := rand.New(rand.NewSource(8833))
	phase, prev := 0.0, 0.0
	for i := 0; i < n; i++ {
		u := float64(i) / float64(n-1)
		env := math.Sin(math.Pi * u)
		freq := 420.0 + 700.0*math.Pow(u, 1.3)
		phase += 2 * math.Pi * freq / float64(sampleRate)
		whistle := math.Sin(phase) * 0.24
		noise := rng.Float64()*2.0 - 1.0
		hp := noise - prev*0.86
		prev = noise
		s := (whistle + hp*0.20) * env * 0.62
		v := int16(math.Max(-1, math.Min(1, s)) * 32767)
		binary.LittleEndian.PutUint16(buf[i*4:], uint16(v))
		binary.LittleEndian.PutUint16(buf[i*4+2:], uint16(v))
	}
	return buf
}

// buildL8FireworkBurstBank synthesizes 3 warm distant festival firework booms with crackle tails.
func buildL8FireworkBurstBank() [3][]byte {
	var bank [3][]byte
	baseFreqs := [3]float64{88.0, 96.0, 102.0}
	const durSec = 0.74
	n := int(float64(sampleRate) * durSec)
	for b := 0; b < 3; b++ {
		buf := make([]byte, n*4)
		rng := rand.New(rand.NewSource(int64(8840 + b*17)))
		var pops [14]int
		for p := range pops {
			pops[p] = int(float64(sampleRate) * (0.12 + rng.Float64()*0.58))
		}
		phase, lp, crackEnv := 0.0, 0.0, 0.0
		for i := 0; i < n; i++ {
			t := float64(i) / float64(sampleRate)
			atk := math.Min(1.0, t/0.008)
			boomEnv := atk * math.Exp(-t*5.4)
			freq := 34.0 + (baseFreqs[b]-34.0)*math.Exp(-t*14.0)
			phase += 2 * math.Pi * freq / float64(sampleRate)
			boom := math.Sin(phase) * boomEnv * 0.68
			noise := rng.Float64()*2.0 - 1.0
			lp += (noise - lp) * 0.08
			air := lp * atk * math.Exp(-t*4.2) * 0.55
			for _, ps := range pops {
				if ps == i {
					crackEnv = 0.55 + rng.Float64()*0.35
				}
			}
			crackEnv *= math.Exp(-1.0 / (0.011 * float64(sampleRate)))
			crackle := (rng.Float64()*2.0 - 1.0) * crackEnv * 0.42
			s := math.Tanh((boom+air+crackle)*1.15) * 0.72
			v := int16(math.Max(-1, math.Min(1, s)) * 32767)
			binary.LittleEndian.PutUint16(buf[i*4:], uint16(v))
			binary.LittleEndian.PutUint16(buf[i*4+2:], uint16(v))
		}
		bank[b] = buf
	}
	return bank
}

// buildL8ShieldUpSFX synthesizes a gentle 0.38s rising major-9th crystalline chime when earning the 3x Chorus Goat Shield.
func buildL8ShieldUpSFX() []byte {
	const durSec = 0.38
	n := int(math.Round(float64(sampleRate) * durSec))
	buf := make([]byte, n*4)
	notes := []struct {
		freq  float64
		start float64
		amp   float64
	}{
		{523.25, 0.00, 0.28},  // C5
		{659.25, 0.05, 0.26},  // E5
		{783.99, 0.10, 0.24},  // G5
		{987.77, 0.15, 0.22},  // B5
		{1174.66, 0.20, 0.20}, // D6
	}
	var phases [5]float64
	for i := 0; i < n; i++ {
		t := float64(i) / float64(sampleRate)
		var sum float64
		for k, nt := range notes {
			dt := t - nt.start
			if dt < 0 {
				continue
			}
			atk := math.Min(1.0, dt/0.008)
			env := atk * math.Exp(-dt*9.5)
			phases[k] += 2 * math.Pi * nt.freq / float64(sampleRate)
			sum += (math.Sin(phases[k]) + 0.28*math.Sin(phases[k]*2.0)*math.Exp(-dt*14.0)) * env * nt.amp
		}
		s := math.Tanh(sum*1.85) * 0.82
		v := int16(math.Max(-1, math.Min(1, s)) * 32767)
		binary.LittleEndian.PutUint16(buf[i*4:], uint16(v))
		binary.LittleEndian.PutUint16(buf[i*4+2:], uint16(v))
	}
	return buf
}

// buildL8ShieldDeflectSFX synthesizes a warm 0.42s resonant bell-chord thrum + airy whoosh on Goat Shield deflection.
func buildL8ShieldDeflectSFX() []byte {
	const durSec = 0.42
	n := int(math.Round(float64(sampleRate) * durSec))
	buf := make([]byte, n*4)
	rng := rand.New(rand.NewSource(8899))
	freqs := [4]float64{261.63, 392.00, 523.25, 659.25}
	var phases [4]float64
	var lp, prev float64
	for i := 0; i < n; i++ {
		t := float64(i) / float64(sampleRate)
		atk := math.Min(1.0, t/0.005)
		env := atk * math.Exp(-t*6.8)
		var chord float64
		for k, f := range freqs {
			glide := 1.0 + 0.04*math.Exp(-t*22.0)
			phases[k] += 2 * math.Pi * f * glide / float64(sampleRate)
			chord += (math.Sin(phases[k]) + 0.22*math.Sin(phases[k]*2.0)*math.Exp(-t*12.0)) * 0.22
		}
		noise := rng.Float64()*2.0 - 1.0
		lp += (noise - lp) * 0.14
		bp := lp - prev*0.72
		prev = lp
		whoosh := bp * math.Sin(math.Pi*math.Min(1.0, t/0.26)) * 0.55
		s := math.Tanh((chord*env+whoosh)*1.25) * 0.78
		v := int16(math.Max(-1, math.Min(1, s)) * 32767)
		binary.LittleEndian.PutUint16(buf[i*4:], uint16(v))
		binary.LittleEndian.PutUint16(buf[i*4+2:], uint16(v))
	}
	return buf
}

func buildL4RagSpringSFX() []byte {
	const durSec = 0.32
	n := int(math.Round(float64(sampleRate) * durSec))
	buf := make([]byte, n*4)
	notes := []struct {
		freq  float64
		start float64
	}{
		{261.63, 0.00},  // C4
		{329.63, 0.035}, // E4
		{392.00, 0.070}, // G4
		{466.16, 0.105}, // Bb4
		{523.25, 0.140}, // C5
		{659.25, 0.175}, // E5
	}
	var phases [6]float64
	for i := 0; i < n; i++ {
		t := float64(i) / float64(sampleRate)
		var sum float64
		for k, nt := range notes {
			dt := t - nt.start
			if dt < 0 {
				continue
			}
			atk := math.Min(1.0, dt/0.004)
			env := atk * math.Exp(-dt*10.5)
			phases[k] += 2 * math.Pi * nt.freq / float64(sampleRate)
			sum += (math.Sin(phases[k]) + 0.45*math.Sin(phases[k]*2)*math.Exp(-dt*16) + 0.18*math.Sin(phases[k]*3)*math.Exp(-dt*22)) * env * 0.24
		}
		s := math.Tanh(sum*1.4) * 0.84
		v := int16(math.Max(-1, math.Min(1, s)) * 32767)
		binary.LittleEndian.PutUint16(buf[i*4:], uint16(v))
		binary.LittleEndian.PutUint16(buf[i*4+2:], uint16(v))
	}
	return buf
}

// buildL5ZenBowlSFX synthesizes a warm 1.8s resonant Tibetan singing bowl with beating overtones.
func buildL5ZenBowlSFX() []byte {
	const durSec = 1.8
	n := int(math.Round(float64(sampleRate) * durSec))
	buf := make([]byte, n*4)
	partials := []struct {
		freq  float64
		amp   float64
		decay float64
	}{
		{256.0, 0.52, 1.4},
		{257.8, 0.34, 1.6},
		{712.0, 0.26, 2.2},
		{715.2, 0.18, 2.4},
		{1318.0, 0.12, 3.2},
	}
	var phases [5]float64
	for i := 0; i < n; i++ {
		t := float64(i) / float64(sampleRate)
		atk := math.Min(1.0, t/0.025)
		var sum float64
		for k, pt := range partials {
			phases[k] += 2 * math.Pi * pt.freq / float64(sampleRate)
			sum += math.Sin(phases[k]) * math.Exp(-t*pt.decay) * pt.amp
		}
		s := math.Tanh(sum*1.15) * atk * 0.84
		v := int16(math.Max(-1, math.Min(1, s)) * 32767)
		binary.LittleEndian.PutUint16(buf[i*4:], uint16(v))
		binary.LittleEndian.PutUint16(buf[i*4+2:], uint16(v))
	}
	return buf
}

// buildL6SkiLaunchSFX synthesizes a crisp 0.45s snowy ski-whoosh + alpine brass fifth fanfare.
func buildL6SkiLaunchSFX() []byte {
	const durSec = 0.45
	n := int(math.Round(float64(sampleRate) * durSec))
	buf := make([]byte, n*4)
	rng := rand.New(rand.NewSource(6644))
	var p1, p2, lp, prev float64
	for i := 0; i < n; i++ {
		t := float64(i) / float64(sampleRate)
		u := t / durSec
		noise := rng.Float64()*2.0 - 1.0
		lp += (noise - lp) * (0.10 + 0.24*u)
		hp := lp - prev*0.65
		prev = lp
		whoosh := hp * math.Sin(math.Pi*math.Min(1.0, t/0.30)) * 0.52
		brassEnv := math.Min(1.0, t/0.025) * math.Exp(-t*4.5)
		p1 += 2 * math.Pi * 392.0 / float64(sampleRate)
		p2 += 2 * math.Pi * 587.33 / float64(sampleRate)
		brass := (math.Sin(p1) + 0.4*math.Sin(p1*2) + math.Sin(p2) + 0.35*math.Sin(p2*2)) * 0.24 * brassEnv
		s := math.Tanh((whoosh+brass)*2.2) * 0.88
		v := int16(math.Max(-1, math.Min(1, s)) * 32767)
		binary.LittleEndian.PutUint16(buf[i*4:], uint16(v))
		binary.LittleEndian.PutUint16(buf[i*4+2:], uint16(v))
	}
	return buf
}

// buildL6ApexWhooshSFX synthesizes a crisp 0.48s stereo bandpass-swept wind rush + upward crystalline chime.
func buildL6ApexWhooshSFX() []byte {
	const durSec = 0.48
	n := int(math.Round(float64(sampleRate) * durSec))
	rng := rand.New(rand.NewSource(6699))
	var bpL, bpR svfBandpass
	var chimeP1, chimeP2 float64
	dryL := make([]float64, n)
	dryR := make([]float64, n)
	for i := 0; i < n; i++ {
		t := float64(i) / float64(sampleRate)
		u := t / durSec
		// Swept aerodynamic bandpass wind rush
		nzL := rng.Float64()*2.0 - 1.0
		nzR := rng.Float64()*2.0 - 1.0
		cutoff := 480.0 + 3600.0*math.Pow(math.Sin(math.Pi*math.Min(1.0, u*1.08)), 0.7)
		wEnv := math.Sin(math.Pi*math.Min(1.0, u)) * math.Exp(-u*1.1)
		wL := bpL.process(nzL, cutoff, 2.2) * wEnv * 0.92
		wR := bpR.process(nzR, cutoff*1.06, 2.2) * wEnv * 0.92
		// Bright upward crystalline harmonic sweep
		f1 := 587.33 * math.Pow(2.0, 0.58*u)
		f2 := f1 * 1.498
		chimeP1 += 2 * math.Pi * f1 / float64(sampleRate)
		chimeP2 += 2 * math.Pi * f2 / float64(sampleRate)
		cEnv := math.Min(1.0, t/0.018) * math.Exp(-t*5.4)
		chime := (math.Sin(chimeP1)*0.65 + math.Sin(chimeP2)*0.35) * cEnv * 0.34
		dryL[i] = wL + chime*0.92
		dryR[i] = wR + chime*1.08
	}
	return normalizeStereoPCM(dryL, dryR, 0.86)
}

// buildL6CliffFallSFX synthesizes a comical 0.55s descending alpine slide-whistle.
func buildL6CliffFallSFX() []byte {
	const durSec = 0.55
	n := int(math.Round(float64(sampleRate) * durSec))
	buf := make([]byte, n*4)
	phase := 0.0
	for i := 0; i < n; i++ {
		t := float64(i) / float64(sampleRate)
		u := t / durSec
		freq := 1420.0 * math.Exp(-u*2.15)
		phase += 2 * math.Pi * freq / float64(sampleRate)
		env := math.Min(1.0, t/0.015) * math.Pow(1.0-u, 0.45)
		s := math.Tanh((math.Sin(phase)+0.22*math.Sin(phase*2))*1.2) * env * 0.78
		v := int16(math.Max(-1, math.Min(1, s)) * 32767)
		binary.LittleEndian.PutUint16(buf[i*4:], uint16(v))
		binary.LittleEndian.PutUint16(buf[i*4+2:], uint16(v))
	}
	return buf
}

// svfBandpass is a lightweight state-variable resonant bandpass filter for brass mute and formant synthesis.
type svfBandpass struct {
	low, band float64
}

func (f *svfBandpass) process(x, freq, q float64) float64 {
	if freq < 40 {
		freq = 40
	} else if freq > float64(sampleRate)*0.22 {
		freq = float64(sampleRate) * 0.22
	}
	if q < 0.7 {
		q = 0.7
	}
	fc := 2.0 * math.Sin(math.Pi*freq/float64(sampleRate))
	damp := 1.0 / q
	high := x - f.low - damp*f.band
	f.band += fc * high
	f.low += fc * f.band
	return f.band
}

func brassHarmonicSample(phase float64) float64 {
	var sum float64
	for k := 1; k <= 14; k++ {
		fk := float64(k)
		amp := 1.0 / math.Pow(fk, 0.78)
		sum += amp * math.Sin(phase*fk)
	}
	return math.Tanh(sum * 0.85)
}

func normalizeStereoPCM(dryL, dryR []float64, targetPeak float64) []byte {
	n := len(dryL)
	peak := 0.0
	for i := 0; i < n; i++ {
		if a := math.Abs(dryL[i]); a > peak {
			peak = a
		}
		if a := math.Abs(dryR[i]); a > peak {
			peak = a
		}
	}
	scale := 1.0
	if peak > 1e-6 {
		scale = targetPeak / peak
	}
	buf := make([]byte, n*4)
	fadeLen := 600
	if fadeLen > n/4 {
		fadeLen = n / 4
	}
	for i := 0; i < n; i++ {
		fade := 1.0
		if fadeLen > 0 && i > n-fadeLen {
			fade = float64(n-i) / float64(fadeLen)
		}
		vl := int16(math.Max(-1, math.Min(1, dryL[i]*scale*fade)) * 32767)
		vr := int16(math.Max(-1, math.Min(1, dryR[i]*scale*fade)) * 32767)
		binary.LittleEndian.PutUint16(buf[i*4:], uint16(vl))
		binary.LittleEndian.PutUint16(buf[i*4+2:], uint16(vr))
	}
	return buf
}

// buildL8FailTrumpetStabSFX synthesizes a 0.82s Harmon/plunger-muted brass "wah-waaah" stab in D.
func buildL8FailTrumpetStabSFX() []byte {
	const durSec = 0.82
	n := int(math.Round(float64(sampleRate) * durSec))
	dryL := make([]float64, n)
	dryR := make([]float64, n)
	var wah1, wah2 svfBandpass
	var lpBody float64
	phHi, phLo := 0.0, 0.0
	for i := 0; i < n; i++ {
		t := float64(i) / float64(sampleRate)
		var fHi, fLo, env, wahFreq float64
		if t < 0.24 {
			u := t / 0.24
			fHi = 349.23 // F4
			fLo = 233.08 // Bb3
			env = math.Min(1.0, t/0.018) * (1.0 - 0.35*u)
			wahFreq = 520.0 + 1330.0*math.Sin(math.Pi*u)
		} else {
			dt := t - 0.24
			u := dt / (durSec - 0.24)
			vib := 1.0 + 0.016*math.Sin(2*math.Pi*6.0*dt)*math.Min(1.0, dt/0.12)
			sag := math.Pow(2.0, -1.05*math.Pow(u, 1.35)/12.0) // E4 -> Eb4 sag
			fHi = 329.63 * sag * vib
			fLo = 220.00 * sag * vib
			env = math.Min(1.0, dt/0.022) * math.Exp(-u*1.7)
			if u > 0.82 {
				env *= (1.0 - u) / 0.18
			}
			wahFreq = 520.0 + 1280.0*math.Sin(math.Pi*math.Min(1.0, u*1.12))
		}
		phHi += 2 * math.Pi * fHi / float64(sampleRate)
		phLo += 2 * math.Pi * fLo / float64(sampleRate)
		raw := 0.65*brassHarmonicSample(phHi) + 0.42*brassHarmonicSample(phLo)
		lpBody += (raw - lpBody) * 0.088 // ~620 Hz warm body
		muted := wah1.process(raw, wahFreq, 3.2) + 0.32*wah2.process(raw, wahFreq*1.62, 2.8)
		s := math.Tanh((0.68*muted+0.32*lpBody)*1.55) * env
		dryL[i] = s * 0.96
		dryR[i] = s * 1.04
	}
	return normalizeStereoPCM(dryL, dryR, 0.83)
}

// buildL8FailTrumpetCadenceSFX synthesizes the classic 2.45s muted-brass descending "wah-wah-wah-waaaah" in D.
func buildL8FailTrumpetCadenceSFX() []byte {
	const durSec = 2.45
	n := int(math.Round(float64(sampleRate) * durSec))
	mono := make([]float64, n)
	type brassNote struct {
		start, dur, f0, f1, vibDepth float64
	}
	notes := []brassNote{
		{0.00, 0.34, 349.23, 346.50, 0.008}, // F4
		{0.36, 0.34, 329.63, 326.80, 0.010}, // E4
		{0.72, 0.34, 311.13, 308.00, 0.012}, // Eb4
		{1.08, 1.30, 293.66, 268.00, 0.022}, // D4 sagging down to ~C/C#4
	}
	var wah1, wah2 svfBandpass
	var lpBody float64
	phHi, phLo := 0.0, 0.0
	for i := 0; i < n; i++ {
		t := float64(i) / float64(sampleRate)
		var fHi, env, wahFreq float64
		for k, nt := range notes {
			dt := t - nt.start
			if dt < 0 || dt >= nt.dur {
				continue
			}
			u := dt / nt.dur
			curve := u
			if k == 3 {
				curve = math.Pow(u, 1.18)
			}
			baseF := nt.f0 + (nt.f1-nt.f0)*curve
			vibAmt := nt.vibDepth
			if k == 3 {
				vibAmt *= 0.35 + 1.15*u
			}
			vib := 1.0 + vibAmt*math.Sin(2*math.Pi*5.8*dt)*math.Min(1.0, dt/0.09)
			fHi = baseF * vib
			atk := math.Min(1.0, dt/0.022)
			rel := 1.0
			if u > 0.78 {
				rel = (1.0 - u) / 0.22
			}
			if k == 3 {
				env = atk * math.Exp(-u*1.15) * rel
				wahFreq = 500.0 + 1350.0*math.Sin(math.Pi*math.Pow(u, 0.65))
			} else {
				env = atk * (0.94 - 0.16*u) * rel
				wahFreq = 520.0 + 1320.0*math.Sin(math.Pi*u)
			}
			break
		}
		if env <= 0 {
			continue
		}
		phHi += 2 * math.Pi * fHi / float64(sampleRate)
		phLo += 2 * math.Pi * (fHi * 0.5) / float64(sampleRate)
		raw := 0.74*brassHarmonicSample(phHi) + 0.36*brassHarmonicSample(phLo)
		lpBody += (raw - lpBody) * 0.088
		muted := wah1.process(raw, wahFreq, 3.2) + 0.30*wah2.process(raw, wahFreq*1.58, 2.7)
		mono[i] = math.Tanh((0.68*muted+0.32*lpBody)*1.55) * env
	}
	d1 := int(math.Round(0.065 * float64(sampleRate)))
	d2 := int(math.Round(0.135 * float64(sampleRate)))
	dryL := make([]float64, n)
	dryR := make([]float64, n)
	for i := 0; i < n; i++ {
		sl, sr := mono[i]*1.02, mono[i]*0.98
		if i >= d1 {
			sl += mono[i-d1] * 0.22
			sr += mono[i-d1] * 0.16
		}
		if i >= d2 {
			sl += mono[i-d2] * 0.11
			sr += mono[i-d2] * 0.16
		}
		dryL[i] = sl
		dryR[i] = sr
	}
	return normalizeStereoPCM(dryL, dryR, 0.85)
}

// buildL8FailTrumpetSplatSFX synthesizes a cheeky 0.58s muted-brass raspberry sputter for Tier 3 Stage 7.
func buildL8FailTrumpetSplatSFX() []byte {
	const durSec = 0.58
	n := int(math.Round(float64(sampleRate) * durSec))
	rng := rand.New(rand.NewSource(8907))
	var wah svfBandpass
	var lpBody, bpBreath float64
	ph := 0.0
	dryL := make([]float64, n)
	dryR := make([]float64, n)
	for i := 0; i < n; i++ {
		t := float64(i) / float64(sampleRate)
		u := t / durSec
		f := 293.66 * math.Pow(125.0/293.66, math.Pow(u, 0.85))
		flutter := 1.0 + 0.06*math.Sin(2*math.Pi*28.0*t)
		am := 0.62 + 0.38*math.Sin(2*math.Pi*28.0*t)
		ph += 2 * math.Pi * f * flutter / float64(sampleRate)
		raw := brassHarmonicSample(ph)
		nz := rng.Float64()*2.0 - 1.0
		bpBreath += (nz - bpBreath) * 0.22
		puff := (nz - bpBreath) * math.Exp(-t*7.5) * 0.28
		lpBody += (raw - lpBody) * 0.095
		muted := wah.process(raw+puff, 480.0+920.0*(1.0-u), 2.8)
		env := math.Min(1.0, t/0.010) * math.Exp(-u*2.4)
		s := math.Tanh((0.68*muted+0.32*lpBody+puff*0.4)*1.6) * env * am
		dryL[i] = s * 1.03
		dryR[i] = s * 0.97
	}
	return normalizeStereoPCM(dryL, dryR, 0.82)
}

// buildL8GoatLaughSFX synthesizes unmistakable nasal caprine bleat-laughter with 19-22 Hz goat vibrato.
// variant 0 (~1.65s): opening 5-syllable cackle + drawn-out wavering bleat tail ("BAAA-HA-HA-HA-HEH-BAAAaaah!").
// variant 1 (~1.25s): cheeky 4-syllable follow-up snicker panned slightly right ("MEH-HEH-HEH-BAAA!").
func buildL8GoatLaughSFX(variant int) []byte {
	type syllable struct {
		start, dur, f0, f1, vibHz, gain float64
		bleatTail                       bool
	}
	var durSec float64
	var syls []syllable
	var panR float64
	var seed int64
	if variant == 1 {
		durSec = 1.25
		panR = 0.55
		seed = 8912
		syls = []syllable{
			{0.00, 0.14, 350, 328, 21.0, 0.92, false},
			{0.17, 0.14, 320, 300, 21.5, 0.96, false},
			{0.34, 0.15, 295, 272, 20.0, 0.94, false},
			{0.53, 0.64, 260, 212, 19.0, 1.00, true},
		}
	} else {
		durSec = 1.65
		panR = 0.56
		seed = 8911
		syls = []syllable{
			{0.00, 0.16, 335, 315, 20.5, 0.95, false},
			{0.18, 0.14, 310, 290, 21.5, 0.96, false},
			{0.34, 0.13, 288, 272, 22.0, 0.94, false},
			{0.49, 0.13, 268, 254, 20.5, 0.90, false},
			{0.64, 0.14, 255, 240, 19.5, 0.92, false},
			{0.82, 0.68, 275, 205, 19.0, 1.05, true},
		}
	}
	n := int(math.Round(float64(sampleRate) * durSec))
	rng := rand.New(rand.NewSource(seed))
	var fm1, fm2, fm3, breathLP svfBandpass
	mono := make([]float64, n)
	ph := 0.0
	for i := 0; i < n; i++ {
		t := float64(i) / float64(sampleRate)
		var active *syllable
		var dt, u float64
		for k := range syls {
			s := &syls[k]
			if t >= s.start && t < s.start+s.dur {
				active = s
				dt = t - s.start
				u = dt / s.dur
				break
			}
		}
		if active == nil {
			continue
		}
		baseF := active.f0 + (active.f1-active.f0)*u
		fmWob := 1.0 + 0.055*math.Sin(2*math.Pi*active.vibHz*t)
		amWob := 0.62 + 0.38*math.Sin(2*math.Pi*active.vibHz*t+0.4)
		f := baseF * fmWob
		ph += 2 * math.Pi * f / float64(sampleRate)
		// Asymmetric glottal pulse/saw wave for strong nasal caprine upper harmonics.
		pMod := ph/(2*math.Pi) - math.Floor(ph/(2*math.Pi))
		var glot float64
		if pMod < 0.38 {
			glot = 2.0*(pMod/0.38) - 1.0
		} else {
			glot = 1.0 - 2.0*((pMod-0.38)/0.62)
		}
		// Subtle breathy "h" aspiration burst on syllable onset.
		nz := rng.Float64()*2.0 - 1.0
		asp := breathLP.process(nz, 1950.0, 1.4) * math.Exp(-dt*28.0) * 0.62
		src := glot + asp
		f1Shift := 1.0
		if active.bleatTail {
			f1Shift = 1.0 + 0.14*(1.0-u)
		}
		y := 1.15*fm1.process(src, 710.0*f1Shift, 4.5) +
			0.92*fm2.process(src, 1560.0*f1Shift, 5.5) +
			0.52*fm3.process(src, 2760.0, 6.0)
		var env float64
		if active.bleatTail {
			env = math.Min(1.0, dt/0.020) * math.Exp(-u*1.35)
			if u > 0.80 {
				env *= (1.0 - u) / 0.20
			}
		} else {
			env = math.Min(1.0, dt/0.012) * math.Sin(math.Pi*math.Min(1.0, u))
		}
		mono[i] = math.Tanh(y*1.45) * env * amWob * active.gain
	}
	delay := int(math.Round(0.075 * float64(sampleRate)))
	panL := 1.0 - panR
	dryL := make([]float64, n)
	dryR := make([]float64, n)
	for i := 0; i < n; i++ {
		wet := 0.0
		if i >= delay {
			wet = mono[i-delay] * 0.24
		}
		dryL[i] = mono[i]*panL*1.45 + wet*0.85
		dryR[i] = mono[i]*panR*1.45 + wet*1.15
	}
	return normalizeStereoPCM(dryL, dryR, 0.84)
}
