package chamber

import (
	"encoding/binary"
	"image/color"
	"math"
	"sync"

	"github.com/sinshu/go-meltysynth/meltysynth"
)

const (
	SampleRate            = 44100
	mobileSampleRate      = SampleRate / 2
	desktopMaxPolyphony   = 32
	mobileMaxPolyphony    = 8
	mobileChoirPolyphony  = 20
	mobileBlockSize       = 128
	desktopIdleCutoff     = 120
	mobileIdleCutoff      = 45
	mobileChoirIdleCutoff = 90
	maxVoiceSlots         = 3
	framesPerTick         = SampleRate / 60
	audioSubBlockFrames   = 256
)

// InstrumentID identifies one of the 9 voices in the shared chamber ensemble.
type InstrumentID int

const (
	InstViolin InstrumentID = iota
	InstViola
	InstCello
	InstContrabass
	InstPizzicato
	InstHarp
	InstPiano
	InstTimpani
	InstChoir
	InstIslandBass
	InstUkulele
	InstMarimba
	InstSteelPan
	InstMoogBass
	InstSpacePad
	InstMoogLead
	InstCosmicArp
	NumInstruments
)

type eqBand struct {
	freq, q, gainDB float64
	highShelf       bool
}

// InstrumentInfo describes an ensemble voice's identity, MIDI setup, pitch bounds, and UI color.
type InstrumentInfo struct {
	ID        InstrumentID
	Name      string
	ShortName string
	Patch     int32
	Pan       int32
	Reverb    int32
	Bowed     bool
	MinMidi   int32
	MaxMidi   int32
	MaxVel    int32
	VibMax    int32
	Gain      float64
	Color     color.RGBA
	Synth     synthKind
	eq        []eqBand
	isCello   bool
}

// Catalog defines the 9 calibrated GeneralUser-GS instruments.
var Catalog = [NumInstruments]InstrumentInfo{
	InstViolin: {
		ID: InstViolin, Name: "Violin", ShortName: "VLN", Patch: 40, Pan: 34, Reverb: 36,
		Bowed: true, MinMidi: 57, MaxMidi: 81, MaxVel: 106, VibMax: 6, Gain: 3.6,
		Color: color.RGBA{28, 42, 72, 255},
		eq: []eqBand{
			{280, 0.9, +2.5, false},
			{1200, 1.1, -2.0, false},
			{2600, 1.2, +1.0, false},
			{4500, 0.7, -3.5, true},
		},
	},
	InstViola: {
		ID: InstViola, Name: "Viola", ShortName: "VLA", Patch: 40, Pan: 52, Reverb: 38,
		Bowed: true, MinMidi: 55, MaxMidi: 72, MaxVel: 102, VibMax: 6, Gain: 3.8,
		Color: color.RGBA{148, 68, 38, 255},
		eq: []eqBand{
			{230, 0.85, +4.5, false},
			{520, 1.0, +1.5, false},
			{1800, 1.0, -3.0, false},
			{3200, 0.7, -5.5, true},
		},
	},
	InstCello: {
		ID: InstCello, Name: "Cello", ShortName: "VCL", Patch: 42, Pan: 78, Reverb: 36,
		Bowed: true, MinMidi: 36, MaxMidi: 67, MaxVel: 108, VibMax: 12, Gain: 3.6,
		Color: color.RGBA{42, 108, 76, 255}, isCello: true,
		eq: []eqBand{
			{125, 0.9, +2.5, false},
			{240, 1.0, +1.5, false},
			{680, 1.2, -1.5, false},
			{1400, 1.2, +1.0, false},
			{3800, 0.7, -1.8, true},
		},
	},
	InstContrabass: {
		ID: InstContrabass, Name: "Contrabass", ShortName: "CBS", Patch: 43, Pan: 96, Reverb: 32,
		Bowed: true, MinMidi: 31, MaxMidi: 53, MaxVel: 114, VibMax: 8, Gain: 4.3,
		Color: color.RGBA{92, 52, 122, 255},
		eq: []eqBand{
			{75, 0.85, +2.5, false},
			{190, 1.0, -2.5, false},
			{800, 1.1, +1.8, false},
			{2800, 0.7, -3.5, true},
		},
	},
	InstPizzicato: {
		ID: InstPizzicato, Name: "Pizzicato", ShortName: "PIZ", Patch: 45, Pan: 48, Reverb: 34,
		Bowed: false, MinMidi: 43, MaxMidi: 79, MaxVel: 108, VibMax: 0, Gain: 4.4,
		Color: color.RGBA{196, 140, 26, 255},
		eq: []eqBand{
			{220, 1.0, +2.0, false},
			{3500, 0.7, -2.0, true},
		},
	},
	InstHarp: {
		ID: InstHarp, Name: "Harp", ShortName: "HRP", Patch: 46, Pan: 38, Reverb: 40,
		Bowed: false, MinMidi: 48, MaxMidi: 84, MaxVel: 112, VibMax: 0, Gain: 5.2,
		Color: color.RGBA{204, 168, 72, 255},
		eq: []eqBand{
			{300, 1.0, +1.5, false},
			{2800, 1.1, +1.5, false},
			{6000, 0.7, -2.0, true},
		},
	},
	InstPiano: {
		ID: InstPiano, Name: "Piano", ShortName: "PNO", Patch: 0, Pan: 64, Reverb: 44,
		Bowed: false, MinMidi: 36, MaxMidi: 84, MaxVel: 118, VibMax: 0, Gain: 5.4,
		Color: color.RGBA{56, 78, 92, 255},
		eq: []eqBand{
			{160, 0.9, +2.0, false},
			{1800, 1.1, +2.2, false},
			{4800, 0.8, +1.2, true},
		},
	},
	InstTimpani: {
		ID: InstTimpani, Name: "Timpani", ShortName: "TMP", Patch: 47, Pan: 88, Reverb: 38,
		Bowed: false, MinMidi: 38, MaxMidi: 57, MaxVel: 118, VibMax: 0, Gain: 4.4,
		Color: color.RGBA{164, 52, 60, 255},
		eq: []eqBand{
			{90, 0.9, +3.0, false},
			{320, 1.0, -2.0, false},
			{2400, 0.7, -4.0, true},
		},
	},
	InstChoir: {
		ID: InstChoir, Name: "Choir", ShortName: "CHR", Patch: 52, Pan: 64, Reverb: 68,
		Bowed: true, MinMidi: 45, MaxMidi: 84, MaxVel: 120, VibMax: 8, Gain: 3.8,
		Color: color.RGBA{108, 126, 178, 255},
		eq: []eqBand{
			{280, 0.9, +1.8, false},
			{1100, 1.0, +1.2, false},
			{2650, 1.1, +0.5, false},
			{4200, 0.7, -3.8, true},
		},
	},
	InstIslandBass: {
		ID: InstIslandBass, Name: "Island Bass", ShortName: "IBS", Pan: 64,
		Bowed: false, MinMidi: 31, MaxMidi: 60, MaxVel: 118, Gain: 3.0,
		Color: color.RGBA{34, 118, 108, 255}, Synth: synthIslandBass,
	},
	InstUkulele: {
		ID: InstUkulele, Name: "Nylon Uke", ShortName: "UKE", Pan: 44,
		Bowed: false, MinMidi: 55, MaxMidi: 84, MaxVel: 112, Gain: 3.2,
		Color: color.RGBA{222, 152, 68, 255}, Synth: synthUkulele,
	},
	InstMarimba: {
		ID: InstMarimba, Name: "Marimba", ShortName: "MRB", Pan: 84,
		Bowed: false, MinMidi: 48, MaxMidi: 84, MaxVel: 116, Gain: 3.3,
		Color: color.RGBA{168, 96, 56, 255}, Synth: synthMarimba,
	},
	InstSteelPan: {
		ID: InstSteelPan, Name: "Steel Pan", ShortName: "PAN", Pan: 58,
		Bowed: false, MinMidi: 55, MaxMidi: 84, MaxVel: 116, Gain: 3.4,
		Color: color.RGBA{56, 186, 198, 255}, Synth: synthSteelPan,
	},
	InstMoogBass: {
		ID: InstMoogBass, Name: "Moog Bass", ShortName: "MBZ", Pan: 64,
		Bowed: true, MinMidi: 28, MaxMidi: 58, MaxVel: 120, Gain: 2.9,
		Color: color.RGBA{128, 62, 178, 255}, Synth: synthMoogBass,
	},
	InstSpacePad: {
		ID: InstSpacePad, Name: "Space Pad", ShortName: "PAD", Pan: 64,
		Bowed: true, MinMidi: 40, MaxMidi: 79, MaxVel: 110, Gain: 2.9,
		Color: color.RGBA{64, 112, 198, 255}, Synth: synthSpacePad,
	},
	InstMoogLead: {
		ID: InstMoogLead, Name: "Moog Lead", ShortName: "MLD", Pan: 56,
		Bowed: true, MinMidi: 52, MaxMidi: 84, MaxVel: 118, Gain: 3.0,
		Color: color.RGBA{228, 96, 186, 255}, Synth: synthMoogLead,
	},
	InstCosmicArp: {
		ID: InstCosmicArp, Name: "Cosmic Arp", ShortName: "ARP", Pan: 64,
		Bowed: false, MinMidi: 48, MaxMidi: 84, MaxVel: 112, Gain: 2.8,
		Color: color.RGBA{96, 224, 214, 255}, Synth: synthCosmicArp,
	},
}

type biquad struct {
	b0, b1, b2, a1, a2 float64
	x1, x2, y1, y2     float64
}

func newPeakingEQ(freq, q, gainDB float64) biquad {
	a := math.Pow(10, gainDB/40.0)
	w0 := 2 * math.Pi * freq / float64(SampleRate)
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
	w0 := 2 * math.Pi * freq / float64(SampleRate)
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

func buildEQ(bands []eqBand) []biquad {
	out := make([]biquad, len(bands))
	for i, b := range bands {
		if b.highShelf {
			out[i] = newHighShelf(b.freq, b.q, b.gainDB)
		} else {
			out[i] = newPeakingEQ(b.freq, b.q, b.gainDB)
		}
	}
	return out
}

type choirLayer struct {
	ch        [maxVoiceSlots]int32
	midi      [maxVoiceSlots]int32
	velDelta  int32
	octOffset int32 // 0=unison, -1=sub when midi>=64, +1=upper when midi<=67
}

type voice struct {
	info        InstrumentInfo
	synth       *meltysynth.Synthesizer
	dsp         *dspVoice
	mobileMode  bool
	numSlots    int
	ch          [maxVoiceSlots]int32
	choirLayers []choirLayer
	active      int
	midi        [maxVoiceSlots]int32
	expr        [maxVoiceSlots]float64
	targetExp   [maxVoiceSlots]float64
	fadeRate    [maxVoiceSlots]float64
	age         [maxVoiceSlots]int
	durTicks    [maxVoiceSlots]int
	dying       [maxVoiceSlots]bool
	downBow     bool
	slurCount   int
	lastPitch   int32
	pitchBend   float64
	detune      float64
	idleTicks   int
	vol         int32
	eqL         []biquad
	eqR         []biquad
	lBuf        []float32
	rBuf        []float32
}

func sfHasBank0Preset(sf *meltysynth.SoundFont, patch int32) bool {
	if sf == nil {
		return false
	}
	for _, p := range sf.Presets {
		if p != nil && p.BankNumber == 0 && p.PatchNumber == patch {
			return true
		}
	}
	return false
}

func (v *voice) forEachChannel(slot int, fn func(ch int32)) {
	if len(v.choirLayers) == 0 {
		fn(v.ch[slot])
		return
	}
	for i := range v.choirLayers {
		fn(v.choirLayers[i].ch[slot])
	}
}

func (v *voice) choirLayerMidi(layerIdx int, baseMidi int32) int32 {
	ly := v.choirLayers[layerIdx]
	m := baseMidi
	if ly.octOffset < 0 && baseMidi >= 64 {
		m = baseMidi - 12
	} else if ly.octOffset > 0 && baseMidi <= 67 {
		m = baseMidi + 12
	}
	if m < v.info.MinMidi {
		m = v.info.MinMidi
	}
	if m > v.info.MaxMidi {
		m = v.info.MaxMidi
	}
	return m
}

func newVoice(sf *meltysynth.SoundFont, info InstrumentInfo, mobileMode bool) (*voice, error) {
	if info.Synth != synthSF2 {
		return &voice{
			info:       info,
			dsp:        newDSPVoice(info, mobileMode),
			mobileMode: mobileMode,
			idleTicks:  999,
			vol:        118,
		}, nil
	}
	var settings *meltysynth.SynthesizerSettings
	if mobileMode {
		settings = meltysynth.NewSynthesizerSettings(mobileSampleRate)
		settings.EnableReverbAndChorus = false
		settings.BlockSize = mobileBlockSize
		if info.ID == InstChoir {
			settings.MaximumPolyphony = mobileChoirPolyphony
		} else {
			settings.MaximumPolyphony = mobileMaxPolyphony
		}
	} else {
		settings = meltysynth.NewSynthesizerSettings(SampleRate)
		settings.MaximumPolyphony = desktopMaxPolyphony
	}
	synth, err := meltysynth.NewSynthesizer(sf, settings)
	if err != nil {
		return nil, err
	}
	numSlots := 2
	if !info.Bowed {
		numSlots = 1
	} else if info.ID == InstChoir {
		numSlots = 3
	}
	reverb := info.Reverb
	var eqL, eqR []biquad
	if mobileMode {
		reverb = 0
	} else {
		eqL = buildEQ(info.eq)
		eqR = buildEQ(info.eq)
	}
	v := &voice{
		info:       info,
		synth:      synth,
		mobileMode: mobileMode,
		numSlots:   numSlots,
		ch:         [maxVoiceSlots]int32{0, 1, 2},
		downBow:    true,
		idleTicks:  999,
		vol:        118,
		eqL:        eqL,
		eqR:        eqR,
	}
	if info.ID == InstChoir {
		layers := []struct {
			chBase    int32
			patch     int32
			pan       int32
			revDelta  int32
			velDelta  int32
			octOffset int32
		}{
			{0, 52, 64, 0, 0, 0},    // center warm Concert Choir SATB core
			{3, 53, 40, 8, -18, -1}, // left velvet Voice Oohs warmth
			{6, 91, 88, 14, -34, 1}, // right ethereal Space Voice shimmer
		}
		maxLayers := len(layers)
		if mobileMode {
			maxLayers = 2 // keep phone polyphony budget lean
		}
		for li := 0; li < maxLayers; li++ {
			sp := layers[li]
			patch := sp.patch
			if !sfHasBank0Preset(sf, patch) {
				patch = info.Patch
			}
			rev := reverb + sp.revDelta
			if rev > 127 {
				rev = 127
			}
			if mobileMode {
				rev = 0
			}
			cl := choirLayer{
				ch:        [maxVoiceSlots]int32{sp.chBase, sp.chBase + 1, sp.chBase + 2},
				velDelta:  sp.velDelta,
				octOffset: sp.octOffset,
			}
			for s := 0; s < v.numSlots; s++ {
				c := cl.ch[s]
				synth.ProcessMidiMessage(c, 0xC0, patch, 0)
				synth.ProcessMidiMessage(c, 0xB0, 7, v.vol)
				synth.ProcessMidiMessage(c, 0xB0, 10, sp.pan)
				synth.ProcessMidiMessage(c, 0xB0, 91, rev)
				synth.ProcessMidiMessage(c, 0xB0, 1, 0)
				synth.ProcessMidiMessage(c, 0xB0, 11, 104)
			}
			v.choirLayers = append(v.choirLayers, cl)
		}
	} else {
		for s := 0; s < v.numSlots; s++ {
			c := v.ch[s]
			synth.ProcessMidiMessage(c, 0xC0, info.Patch, 0)
			synth.ProcessMidiMessage(c, 0xB0, 7, v.vol)
			synth.ProcessMidiMessage(c, 0xB0, 10, info.Pan)
			synth.ProcessMidiMessage(c, 0xB0, 91, reverb)
			synth.ProcessMidiMessage(c, 0xB0, 1, 0)
			synth.ProcessMidiMessage(c, 0xB0, 11, 112)
		}
	}
	return v, nil
}

func (v *voice) setVolume(vol int32) {
	if vol < 0 {
		vol = 0
	} else if vol > 127 {
		vol = 127
	}
	if v.vol == vol {
		return
	}
	v.vol = vol
	if v.dsp != nil {
		v.dsp.setVolume(vol)
		return
	}
	for s := 0; s < v.numSlots; s++ {
		v.forEachChannel(s, func(c int32) {
			v.synth.ProcessMidiMessage(c, 0xB0, 7, vol)
		})
	}
}

func (v *voice) sendPitchBend(ch int32) {
	val := int(8192 + v.pitchBend + v.detune)
	if val < 0 {
		val = 0
	} else if val > 16383 {
		val = 16383
	}
	v.synth.ProcessMidiMessage(ch, 0xE0, int32(val&0x7F), int32((val>>7)&0x7F))
}

func (v *voice) trigger(midi, vel int32, holdTicks int, slurred bool) {
	v.idleTicks = 0
	if v.dsp != nil {
		v.dsp.trigger(midi, vel, holdTicks, slurred)
		return
	}
	if !v.info.Bowed {
		c := v.ch[0]
		if vel > v.info.MaxVel {
			vel = v.info.MaxVel
		}
		if vel < 40 {
			vel = 40
		}
		v.synth.ProcessMidiMessage(c, 0xB0, 11, 115)
		v.sendPitchBend(c)
		v.synth.NoteOn(c, midi, vel)
		v.midi[0] = midi
		v.age[0] = 0
		v.durTicks[0] = holdTicks
		v.dying[0] = false
		return
	}

	newSlot := (v.active + 1) % v.numSlots
	v.active = newSlot

	if midi == v.lastPitch {
		slurred = false
	}
	if slurred && v.info.ID != InstChoir {
		v.slurCount++
		if v.slurCount > 3 {
			slurred = false
			v.slurCount = 0
		}
	} else if !slurred {
		v.slurCount = 0
	}

	if v.midi[newSlot] > 0 {
		if len(v.choirLayers) > 0 {
			for li := range v.choirLayers {
				if lm := v.choirLayers[li].midi[newSlot]; lm > 0 {
					v.synth.NoteOff(v.choirLayers[li].ch[newSlot], lm)
					v.choirLayers[li].midi[newSlot] = 0
				}
			}
		} else {
			v.synth.NoteOff(v.ch[newSlot], v.midi[newSlot])
		}
		v.midi[newSlot] = 0
	}
	for s := 0; s < v.numSlots; s++ {
		if s == newSlot || v.midi[s] == 0 {
			continue
		}
		v.dying[s] = true
		v.targetExp[s] = 0
		if v.info.ID == InstChoir && slurred {
			v.fadeRate[s] = 0.08
		} else if v.info.ID == InstChoir {
			v.fadeRate[s] = 0.12
		} else if slurred {
			v.fadeRate[s] = 0.28
		} else {
			v.fadeRate[s] = 0.44
		}
	}

	if !slurred {
		v.downBow = !v.downBow
	}

	velAdj := vel
	if v.info.isCello && slurred && math.Abs(float64(midi-v.lastPitch)) <= 4 {
		velAdj = 67
	} else {
		if v.downBow && !slurred {
			velAdj += 5
		} else if !v.downBow && !slurred {
			velAdj -= 4
		}
	}
	if velAdj > v.info.MaxVel {
		velAdj = v.info.MaxVel
	}
	if velAdj < 54 {
		velAdj = 54
	}

	startExp, peakExp, rate := 76.0, 115.0, 0.36
	if slurred {
		startExp, peakExp, rate = 60.0, 112.0, 0.28
	} else if v.downBow {
		startExp, peakExp, rate = 84.0, 119.0, 0.42
	}
	if v.info.ID == InstChoir {
		if slurred {
			startExp, peakExp, rate = 32.0, 108.0, 0.11
		} else {
			startExp, peakExp, rate = 32.0, 108.0, 0.14
		}
	}

	v.expr[newSlot] = startExp
	v.targetExp[newSlot] = peakExp
	v.fadeRate[newSlot] = rate
	v.dying[newSlot] = false
	v.age[newSlot] = 0
	v.durTicks[newSlot] = holdTicks
	v.midi[newSlot] = midi
	v.lastPitch = midi
	v.pitchBend = 0

	if len(v.choirLayers) > 0 {
		for li := range v.choirLayers {
			c := v.choirLayers[li].ch[newSlot]
			lm := v.choirLayerMidi(li, midi)
			lv := velAdj + v.choirLayers[li].velDelta
			minVel := int32(40)
			if li == 2 {
				minVel = 36
			}
			if lv < minVel {
				lv = minVel
			}
			v.choirLayers[li].midi[newSlot] = lm
			v.sendPitchBend(c)
			v.synth.ProcessMidiMessage(c, 0xB0, 11, int32(startExp))
			v.synth.ProcessMidiMessage(c, 0xB0, 1, 0)
			v.synth.NoteOn(c, lm, lv)
		}
	} else {
		c := v.ch[newSlot]
		v.sendPitchBend(c)
		v.synth.ProcessMidiMessage(c, 0xB0, 11, int32(startExp))
		v.synth.ProcessMidiMessage(c, 0xB0, 1, 0)
		v.synth.NoteOn(c, midi, velAdj)
	}
}

func (v *voice) releaseSoft() {
	if v.dsp != nil {
		v.dsp.releaseSoft()
		return
	}
	v.slurCount = 0
	if !v.info.Bowed {
		if v.midi[0] > 0 {
			v.synth.NoteOff(v.ch[0], v.midi[0])
			v.midi[0] = 0
		}
		return
	}
	for s := 0; s < v.numSlots; s++ {
		if v.midi[s] > 0 {
			v.dying[s] = true
			v.targetExp[s] = 0
			v.fadeRate[s] = 0.14
		}
	}
}

func (v *voice) hardStop() {
	if v.dsp != nil {
		v.dsp.hardStop()
		v.idleTicks = 999
		return
	}
	v.slurCount = 0
	v.pitchBend = 0
	v.detune = 0
	v.synth.NoteOffAll(true)
	for s := 0; s < v.numSlots; s++ {
		v.midi[s] = 0
		v.dying[s] = false
		v.expr[s] = 0
		v.targetExp[s] = 0
		for li := range v.choirLayers {
			v.choirLayers[li].midi[s] = 0
		}
		v.forEachChannel(s, func(c int32) {
			v.synth.ProcessMidiMessage(c, 0xE0, 0, 64)
		})
	}
	v.idleTicks = 999
}

func (v *voice) applyPitchDrop(target, slew float64) {
	if v.dsp != nil {
		v.dsp.applyPitchDrop(target, slew)
		return
	}
	v.pitchBend += (target - v.pitchBend) * slew
	for s := 0; s < v.numSlots; s++ {
		if v.midi[s] > 0 {
			v.forEachChannel(s, func(c int32) {
				v.sendPitchBend(c)
			})
		}
	}
}

func (v *voice) setDetune(bend float64) {
	v.detune = bend
	if v.dsp != nil {
		v.dsp.setDetune(bend)
		return
	}
	for s := 0; s < v.numSlots; s++ {
		v.forEachChannel(s, func(c int32) {
			v.sendPitchBend(c)
		})
	}
}

func (v *voice) tick() {
	if v.dsp != nil {
		v.dsp.tick()
		v.idleTicks = v.dsp.idleTicks
		return
	}
	anyActive := false
	if !v.info.Bowed {
		if v.midi[0] > 0 {
			anyActive = true
			v.age[0]++
			if v.durTicks[0] > 0 && v.age[0] >= v.durTicks[0] {
				v.synth.NoteOff(v.ch[0], v.midi[0])
				v.midi[0] = 0
			}
		}
	} else {
		for s := 0; s < v.numSlots; s++ {
			if v.midi[s] == 0 {
				continue
			}
			anyActive = true
			v.age[s]++
			c := v.ch[s]
			if v.dying[s] {
				v.expr[s] += (0 - v.expr[s]) * v.fadeRate[s]
				v.forEachChannel(s, func(cc int32) {
					v.synth.ProcessMidiMessage(cc, 0xB0, 11, int32(v.expr[s]))
				})
				if v.expr[s] < 3.0 {
					if len(v.choirLayers) > 0 {
						for li := range v.choirLayers {
							if lm := v.choirLayers[li].midi[s]; lm > 0 {
								v.synth.NoteOff(v.choirLayers[li].ch[s], lm)
								v.choirLayers[li].midi[s] = 0
							}
						}
					} else {
						v.synth.NoteOff(c, v.midi[s])
					}
					v.midi[s] = 0
					v.dying[s] = false
				}
				continue
			}
			if v.durTicks[s] > 0 && v.age[s] >= v.durTicks[s] {
				v.dying[s] = true
				v.targetExp[s] = 0
				if v.info.ID == InstChoir {
					v.fadeRate[s] = 0.06
				} else {
					v.fadeRate[s] = 0.16
				}
				continue
			}
			target := v.targetExp[s]
			if v.age[s] > 18 {
				t := float64(v.age[s]-18) / 60.0
				target = v.targetExp[s] - 11.0*(1.0-math.Exp(-t*0.65)) + 3.5*math.Sin(t*2.1)
			}
			v.expr[s] += (target - v.expr[s]) * v.fadeRate[s]
			if v.expr[s] > 127 {
				v.expr[s] = 127
			} else if v.expr[s] < 1 {
				v.expr[s] = 1
			}
			v.forEachChannel(s, func(cc int32) {
				v.synth.ProcessMidiMessage(cc, 0xB0, 11, int32(v.expr[s]))
			})

			if v.info.VibMax > 0 && v.age[s] >= 17 && v.age[s] <= 52 {
				vib := int32(float64(v.age[s]-17) / 35.0 * float64(v.info.VibMax))
				v.forEachChannel(s, func(cc int32) {
					v.synth.ProcessMidiMessage(cc, 0xB0, 1, vib)
				})
			}
		}
	}
	if anyActive {
		v.idleTicks = 0
	} else {
		v.idleTicks++
	}
}

func (v *voice) renderAdd(frames int, mixL, mixR []float64) {
	if v.dsp != nil {
		sr := SampleRate
		if v.mobileMode {
			sr = mobileSampleRate
		}
		v.dsp.renderAdd(frames, mixL, mixR, sr)
		return
	}
	idleLimit := desktopIdleCutoff
	if v.mobileMode {
		if v.info.ID == InstChoir {
			idleLimit = mobileChoirIdleCutoff
		} else {
			idleLimit = mobileIdleCutoff
		}
	}
	if v.idleTicks > idleLimit {
		return
	}
	if cap(v.lBuf) < frames {
		v.lBuf = make([]float32, frames)
		v.rBuf = make([]float32, frames)
	} else {
		v.lBuf = v.lBuf[:frames]
		v.rBuf = v.rBuf[:frames]
	}
	v.synth.Render(v.lBuf, v.rBuf)
	g := v.info.Gain
	if len(v.eqL) == 0 {
		for i := 0; i < frames; i++ {
			mixL[i] += float64(v.lBuf[i]) * g
			mixR[i] += float64(v.rBuf[i]) * g
		}
		return
	}
	for i := 0; i < frames; i++ {
		lv := float64(v.lBuf[i])
		rv := float64(v.rBuf[i])
		for j := range v.eqL {
			lv = v.eqL[j].process(lv)
			rv = v.eqR[j].process(rv)
		}
		mixL[i] += lv * g
		mixR[i] += rv * g
	}
}

type scheduledEvent struct {
	atSample  int64
	inst      InstrumentID
	midi      int32
	vel       int32
	holdTicks int
	slurred   bool
}

// Ensemble mixes up to 9 lazily initialized SoundFont voices through a stereo
// bus compressor and soft-knee limiter. It implements io.Reader for 44.1 kHz
// 16-bit little-endian stereo PCM.
type Ensemble struct {
	mu            sync.Mutex
	sf            *meltysynth.SoundFont
	mobileMode    bool
	voices        [NumInstruments]*voice
	mixL          []float64
	mixR          []float64
	halfL         []float64
	halfR         []float64
	upPrevL       float64
	upPrevR       float64
	pendL         float64
	pendR         float64
	hasPending    bool
	env           float64
	compGain      float64
	masterGain    float64
	audioClocked  bool
	sampleClock   int64
	tickSampleAcc int
	schedEvents   []scheduledEvent
}

func NewEnsemble(sf *meltysynth.SoundFont, mobileMode bool) *Ensemble {
	return &Ensemble{
		sf:         sf,
		mobileMode: mobileMode,
		compGain:   1.55,
		masterGain: 1.0,
	}
}

// SetSoundFont attaches a SoundFont lazily once sf2.pack finishes loading on WASM.
func (e *Ensemble) SetSoundFont(sf *meltysynth.SoundFont) {
	if e == nil || sf == nil {
		return
	}
	e.mu.Lock()
	defer e.mu.Unlock()
	e.sf = sf
}

// HasSoundFont reports whether a SoundFont is attached to this ensemble.
func (e *Ensemble) HasSoundFont() bool {
	if e == nil {
		return false
	}
	e.mu.Lock()
	defer e.mu.Unlock()
	return e.sf != nil
}

// Prewarm allocates synthesizers for the given instruments up front so their
// first Trigger calls never stall while holding e.mu.
func (e *Ensemble) Prewarm(insts ...InstrumentID) {
	e.mu.Lock()
	defer e.mu.Unlock()
	for _, inst := range insts {
		e.ensureVoice(inst)
	}
}

func (e *Ensemble) ensureVoice(inst InstrumentID) *voice {
	if inst < 0 || inst >= NumInstruments {
		return nil
	}
	if e.voices[inst] != nil {
		return e.voices[inst]
	}
	if Catalog[inst].Synth == synthSF2 && e.sf == nil {
		return nil
	}
	v, err := newVoice(e.sf, Catalog[inst], e.mobileMode)
	if err != nil {
		return nil
	}
	e.voices[inst] = v
	return v
}

func (e *Ensemble) Trigger(inst InstrumentID, midi, vel int32, holdTicks int, slurred bool) {
	e.mu.Lock()
	defer e.mu.Unlock()
	if v := e.ensureVoice(inst); v != nil {
		v.trigger(midi, vel, holdTicks, slurred)
	}
}

func (e *Ensemble) ReleaseSoft(inst InstrumentID) {
	e.mu.Lock()
	defer e.mu.Unlock()
	if inst >= 0 && inst < NumInstruments && e.voices[inst] != nil {
		e.voices[inst].releaseSoft()
	}
}

func (e *Ensemble) ReleaseAllSoft() {
	e.mu.Lock()
	defer e.mu.Unlock()
	for _, v := range e.voices {
		if v != nil {
			v.releaseSoft()
		}
	}
}

func (e *Ensemble) HardStopAll() {
	e.mu.Lock()
	defer e.mu.Unlock()
	for _, v := range e.voices {
		if v != nil {
			v.hardStop()
		}
	}
	e.env = 0
	e.compGain = 1.55
	e.upPrevL, e.upPrevR = 0, 0
	e.pendL, e.pendR = 0, 0
	e.hasPending = false
	e.schedEvents = e.schedEvents[:0]
	e.tickSampleAcc = 0
}

// SetAudioClocked switches envelope/duration stepping from Tick() bursts to
// exact sample-clocked sub-blocks inside Read().
func (e *Ensemble) SetAudioClocked(on bool) {
	e.mu.Lock()
	defer e.mu.Unlock()
	e.audioClocked = on
	e.tickSampleAcc = 0
}

// IsAudioClocked reports whether Read() advances voice ticks via the audio sample clock.
func (e *Ensemble) IsAudioClocked() bool {
	e.mu.Lock()
	defer e.mu.Unlock()
	return e.audioClocked
}

// ScheduleAfter queues a note event to trigger delayFrames samples from the current
// audio sample clock. If delayFrames <= 0 and not audio-clocked, it triggers immediately.
func (e *Ensemble) ScheduleAfter(delayFrames int64, inst InstrumentID, midi, vel int32, holdTicks int, slurred bool) {
	e.mu.Lock()
	defer e.mu.Unlock()
	if delayFrames <= 0 && !e.audioClocked {
		if v := e.ensureVoice(inst); v != nil {
			v.trigger(midi, vel, holdTicks, slurred)
		}
		return
	}
	if delayFrames < 0 {
		delayFrames = 0
	}
	ev := scheduledEvent{
		atSample:  e.sampleClock + delayFrames,
		inst:      inst,
		midi:      midi,
		vel:       vel,
		holdTicks: holdTicks,
		slurred:   slurred,
	}
	idx := len(e.schedEvents)
	for idx > 0 && e.schedEvents[idx-1].atSample > ev.atSample {
		idx--
	}
	e.schedEvents = append(e.schedEvents, scheduledEvent{})
	copy(e.schedEvents[idx+1:], e.schedEvents[idx:])
	e.schedEvents[idx] = ev
}

// PendingScheduled returns the number of queued sample-clocked note events.
func (e *Ensemble) PendingScheduled() int {
	e.mu.Lock()
	defer e.mu.Unlock()
	return len(e.schedEvents)
}

func (e *Ensemble) SetVolume(inst InstrumentID, vol int32) {
	e.mu.Lock()
	defer e.mu.Unlock()
	if v := e.ensureVoice(inst); v != nil {
		v.setVolume(vol)
	}
}

func (e *Ensemble) SetMasterGain(gain float64) {
	e.mu.Lock()
	defer e.mu.Unlock()
	if gain < 0 {
		gain = 0
	}
	e.masterGain = gain
}

func (e *Ensemble) ApplyPitchDrop(inst InstrumentID, target, slew float64) {
	e.mu.Lock()
	defer e.mu.Unlock()
	if inst >= 0 && inst < NumInstruments && e.voices[inst] != nil {
		e.voices[inst].applyPitchDrop(target, slew)
	}
}

// SetDetune applies a persistent per-instrument pitch-bend offset that survives
// subsequent Trigger calls, enabling authentic out-of-tune note attacks.
func (e *Ensemble) SetDetune(inst InstrumentID, bend float64) {
	e.mu.Lock()
	defer e.mu.Unlock()
	if inst >= 0 && inst < NumInstruments && e.voices[inst] != nil {
		e.voices[inst].setDetune(bend)
	}
}

// ResetAllDetune restores every initialized voice's persistent detune offset to zero.
func (e *Ensemble) ResetAllDetune() {
	e.mu.Lock()
	defer e.mu.Unlock()
	for _, v := range e.voices {
		if v != nil {
			v.setDetune(0)
		}
	}
}

// SetFilterBright dynamically adjusts Moog ladder filter brightness/resonance (0..1) on DSP voices.
func (e *Ensemble) SetFilterBright(inst InstrumentID, boost float64) {
	e.mu.Lock()
	defer e.mu.Unlock()
	if inst >= 0 && inst < NumInstruments && e.voices[inst] != nil && e.voices[inst].dsp != nil {
		e.voices[inst].dsp.setFilterBright(boost)
	}
}

// SetEchoBoost dynamically adjusts stereo ping-pong tape echo feedback/wet (0..1) on DSP voices.
func (e *Ensemble) SetEchoBoost(inst InstrumentID, boost float64) {
	e.mu.Lock()
	defer e.mu.Unlock()
	if inst >= 0 && inst < NumInstruments && e.voices[inst] != nil && e.voices[inst].dsp != nil {
		e.voices[inst].dsp.setEchoBoost(boost)
	}
}

// DetuneOf returns the current persistent detune offset for inst (0 if uninitialized).
func (e *Ensemble) DetuneOf(inst InstrumentID) float64 {
	e.mu.Lock()
	defer e.mu.Unlock()
	if inst >= 0 && inst < NumInstruments && e.voices[inst] != nil {
		return e.voices[inst].detune
	}
	return 0
}

// ResetAllVolumes restores every initialized voice's MIDI channel volume (CC 7)
// to the default concert balance (118) so reused ensembles never stay muted.
func (e *Ensemble) ResetAllVolumes() {
	e.mu.Lock()
	defer e.mu.Unlock()
	for _, v := range e.voices {
		if v != nil {
			v.setVolume(118)
		}
	}
}

// VolumeOf returns the current MIDI channel volume (CC 7) for inst (0 if uninitialized).
func (e *Ensemble) VolumeOf(inst InstrumentID) int32 {
	e.mu.Lock()
	defer e.mu.Unlock()
	if inst >= 0 && inst < NumInstruments && e.voices[inst] != nil {
		return e.voices[inst].vol
	}
	return 0
}

func (e *Ensemble) SetActiveTargetExpr(inst InstrumentID, target float64) {
	e.mu.Lock()
	defer e.mu.Unlock()
	if inst >= 0 && inst < NumInstruments && e.voices[inst] != nil {
		v := e.voices[inst]
		s := v.active
		if v.midi[s] > 0 && v.expr[s] > target-2 {
			v.targetExp[s] = target
		}
	}
}

// Tick advances expression envelopes, vibrato, note durations, and idle-voice sleep at 60 Hz.
// When SetAudioClocked(true) is active, Read() drives ticks on the sample clock instead.
func (e *Ensemble) Tick() {
	e.mu.Lock()
	defer e.mu.Unlock()
	if e.audioClocked {
		return
	}
	e.tickLocked()
}

func (e *Ensemble) tickLocked() {
	for _, v := range e.voices {
		if v == nil {
			continue
		}
		idleMax := desktopIdleCutoff + 10
		if v.mobileMode {
			if v.info.ID == InstChoir {
				idleMax = mobileChoirIdleCutoff + 10
			} else {
				idleMax = mobileIdleCutoff + 10
			}
		}
		if v.idleTicks <= idleMax {
			v.tick()
		}
	}
}

func softLimit(x float64) float64 {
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

func softLimitFast(x float64) float64 {
	ax := math.Abs(x)
	if ax <= 0.84 {
		return x
	}
	ex := (ax - 0.84) / 0.13
	var th float64
	if ex >= 3.0 {
		th = 1.0
	} else {
		ex2 := ex * ex
		th = ex * (27.0 + ex2) / (27.0 + 9.0*ex2)
	}
	y := 0.84 + 0.13*th
	if x < 0 {
		return -y
	}
	return y
}

func (e *Ensemble) Read(p []byte) (int, error) {
	e.mu.Lock()
	defer e.mu.Unlock()
	frames := len(p) / 4
	if frames == 0 {
		return 0, nil
	}
	if !e.audioClocked && len(e.schedEvents) == 0 {
		e.renderFramesLocked(p[:frames*4])
		e.sampleClock += int64(frames)
		return frames * 4, nil
	}
	done := 0
	for done < frames {
		for len(e.schedEvents) > 0 && e.schedEvents[0].atSample <= e.sampleClock {
			ev := e.schedEvents[0]
			copy(e.schedEvents, e.schedEvents[1:])
			e.schedEvents = e.schedEvents[:len(e.schedEvents)-1]
			if v := e.ensureVoice(ev.inst); v != nil {
				v.trigger(ev.midi, ev.vel, ev.holdTicks, ev.slurred)
			}
		}
		if e.audioClocked {
			for e.tickSampleAcc >= framesPerTick {
				e.tickSampleAcc -= framesPerTick
				e.tickLocked()
			}
		}
		sub := frames - done
		if sub > audioSubBlockFrames {
			sub = audioSubBlockFrames
		}
		if len(e.schedEvents) > 0 {
			if delta := e.schedEvents[0].atSample - e.sampleClock; delta > 0 && int(delta) < sub {
				sub = int(delta)
			}
		}
		if e.audioClocked {
			if toTick := framesPerTick - e.tickSampleAcc; toTick > 0 && toTick < sub {
				sub = toTick
			}
		}
		e.renderFramesLocked(p[done*4 : (done+sub)*4])
		done += sub
		e.sampleClock += int64(sub)
		if e.audioClocked {
			e.tickSampleAcc += sub
		}
	}
	return frames * 4, nil
}

func (e *Ensemble) renderFramesLocked(p []byte) {
	frames := len(p) / 4
	if frames == 0 {
		return
	}
	if cap(e.mixL) < frames {
		e.mixL = make([]float64, frames)
		e.mixR = make([]float64, frames)
	} else {
		e.mixL = e.mixL[:frames]
		e.mixR = e.mixR[:frames]
	}

	const (
		atkCoeff  = 1.0 / (0.022 * SampleRate)
		relCoeff  = 1.0 / (0.240 * SampleRate)
		threshold = 0.30
		invRatio  = 1.0 / 2.8
		makeup    = 1.55
	)

	if e.mobileMode {
		outIdx := 0
		if e.hasPending {
			e.mixL[0] = e.pendL
			e.mixR[0] = e.pendR
			outIdx = 1
			e.hasPending = false
		}
		rem := frames - outIdx
		synthFrames := (rem + 1) / 2
		if synthFrames > 0 {
			if cap(e.halfL) < synthFrames {
				e.halfL = make([]float64, synthFrames)
				e.halfR = make([]float64, synthFrames)
			} else {
				e.halfL = e.halfL[:synthFrames]
				e.halfR = e.halfR[:synthFrames]
				for i := 0; i < synthFrames; i++ {
					e.halfL[i] = 0
					e.halfR[i] = 0
				}
			}
			for _, v := range e.voices {
				if v != nil {
					v.renderAdd(synthFrames, e.halfL, e.halfR)
				}
			}
			for k := 0; k < synthFrames; k++ {
				curL, curR := e.halfL[k], e.halfR[k]
				e.mixL[outIdx] = 0.5 * (e.upPrevL + curL)
				e.mixR[outIdx] = 0.5 * (e.upPrevR + curR)
				outIdx++
				e.upPrevL, e.upPrevR = curL, curR
				if outIdx < frames {
					e.mixL[outIdx] = curL
					e.mixR[outIdx] = curR
					outIdx++
				} else {
					e.pendL, e.pendR = curL, curR
					e.hasPending = true
				}
			}
		}

		env := e.env
		compGain := e.compGain
		mg := e.masterGain
		for i := 0; i < frames; i++ {
			lv, rv := e.mixL[i], e.mixR[i]
			det := math.Max(math.Abs(lv), math.Abs(rv))
			if det > env {
				env += (det - env) * atkCoeff
			} else {
				env += (det - env) * relCoeff
			}
			if i&3 == 0 {
				compGain = makeup
				if env > threshold {
					compGain *= math.Pow(env/threshold, invRatio-1.0)
				}
			}
			scale := compGain * mg
			outL := softLimitFast(lv * scale)
			outR := softLimitFast(rv * scale)
			binary.LittleEndian.PutUint16(p[i*4:], uint16(int16(outL*32767)))
			binary.LittleEndian.PutUint16(p[i*4+2:], uint16(int16(outR*32767)))
		}
		e.env = env
		e.compGain = compGain
		return
	}

	for i := 0; i < frames; i++ {
		e.mixL[i] = 0
		e.mixR[i] = 0
	}
	for _, v := range e.voices {
		if v != nil {
			v.renderAdd(frames, e.mixL, e.mixR)
		}
	}

	env := e.env
	mg := e.masterGain
	for i := 0; i < frames; i++ {
		lv, rv := e.mixL[i], e.mixR[i]
		det := math.Max(math.Abs(lv), math.Abs(rv))
		if det > env {
			env += (det - env) * atkCoeff
		} else {
			env += (det - env) * relCoeff
		}
		gain := makeup
		if env > threshold {
			gain *= math.Pow(env/threshold, invRatio-1.0)
		}
		outL := softLimit(lv * gain * mg)
		outR := softLimit(rv * gain * mg)
		binary.LittleEndian.PutUint16(p[i*4:], uint16(int16(outL*32767)))
		binary.LittleEndian.PutUint16(p[i*4+2:], uint16(int16(outR*32767)))
	}
	e.env = env
}
