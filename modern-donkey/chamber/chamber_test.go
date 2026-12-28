package chamber

import (
	"encoding/binary"
	"math"
	"os"
	"testing"

	"github.com/sinshu/go-meltysynth/meltysynth"
)

func loadTestSF2(t *testing.T) *meltysynth.SoundFont {
	t.Helper()
	f, err := os.Open(`../symphony-scroll/GeneralUser-GS.sf2`)
	if err != nil {
		t.Fatalf("open GeneralUser-GS.sf2: %v", err)
	}
	defer f.Close()
	sf, err := meltysynth.NewSoundFont(f)
	if err != nil {
		t.Fatalf("parse SF2: %v", err)
	}
	return sf
}

func TestQuantizePitchBounds(t *testing.T) {
	for sec := 0; sec < 3; sec++ {
		prog := Progression(sec)
		for _, chd := range prog {
			for inst := InstrumentID(0); inst < NumInstruments; inst++ {
				info := Catalog[inst]
				for _, ny := range []float64{0, 0.25, 0.5, 0.75, 1.0} {
					m := QuantizePitch(inst, ny, chd, 0)
					if m < info.MinMidi || m > info.MaxMidi {
						t.Fatalf("inst %s normY=%.2f chord=%s got midi %d outside [%d,%d]",
							info.Name, ny, chd.Name, m, info.MinMidi, info.MaxMidi)
					}
				}
			}
		}
	}
}

func TestEnsembleAndRenderWAV(t *testing.T) {
	sf := loadTestSF2(t)
	ens := NewEnsemble(sf, false)
	ens.Trigger(InstCello, 50, 92, 30, false)
	buf := make([]byte, (SampleRate/60)*4)
	nonZero := false
	for i := 0; i < 10; i++ {
		ens.Tick()
		n, err := ens.Read(buf)
		if err != nil || n != len(buf) {
			t.Fatalf("Read failed: n=%d err=%v", n, err)
		}
		for j := 0; j < len(buf); j += 2 {
			if int16(binary.LittleEndian.Uint16(buf[j:])) != 0 {
				nonZero = true
			}
		}
	}
	if !nonZero {
		t.Fatalf("expected non-silent PCM from Ensemble.Read")
	}

	wav, err := RenderWAV(sf, Composition{
		Title:      "Test",
		TotalTicks: 60,
		Events: []RecordedEvent{
			{Tick: 0, Inst: InstViolin, Midi: 69, Vel: 92, DurTicks: 30},
			{Tick: 15, Inst: InstHarp, Midi: 74, Vel: 88, DurTicks: 40},
		},
	})
	if err != nil {
		t.Fatalf("RenderWAV failed: %v", err)
	}
	if len(wav) <= 44 || string(wav[0:4]) != "RIFF" || string(wav[8:12]) != "WAVE" {
		t.Fatalf("invalid WAV output len=%d header=%q", len(wav), string(wav[:12]))
	}
}

func TestQuantizeChordToneAndHardStop(t *testing.T) {
	for sec := 0; sec < 3; sec++ {
		prog := Progression(sec)
		for _, chd := range prog {
			for inst := InstrumentID(0); inst < NumInstruments; inst++ {
				info := Catalog[inst]
				for _, shift := range []int32{-2, 0, 2} {
					for _, ny := range []float64{0, 0.25, 0.5, 0.75, 1.0} {
						m := QuantizeChordTone(inst, ny, chd, shift, 0)
						if m < info.MinMidi || m > info.MaxMidi {
							t.Fatalf("inst %s shift=%d ny=%.2f chord=%s got midi %d outside [%d,%d]",
								info.Name, shift, ny, chd.Name, m, info.MinMidi, info.MaxMidi)
						}
						pc := ((m - shift) % 12 + 12) % 12
						ok := false
						for _, tone := range chd.Tones {
							if pc == tone {
								ok = true
								break
							}
						}
						if !ok {
							t.Fatalf("inst %s shift=%d ny=%.2f chord=%s got midi %d (pc %d) not in chord tones %v",
								info.Name, shift, ny, chd.Name, m, pc, chd.Tones)
						}
					}
				}
			}
		}
	}

	sf := loadTestSF2(t)
	ens := NewEnsemble(sf, false)
	ens.Trigger(InstViolin, 69, 100, 120, false)
	buf := make([]byte, (SampleRate/60)*4)
	ens.Tick()
	if _, err := ens.Read(buf); err != nil {
		t.Fatalf("Read before hard stop failed: %v", err)
	}
	ens.HardStopAll()
	if _, err := ens.Read(buf); err != nil {
		t.Fatalf("Read after hard stop failed: %v", err)
	}
	for j := 0; j < len(buf); j += 2 {
		if int16(binary.LittleEndian.Uint16(buf[j:])) != 0 {
			t.Fatalf("expected silence after HardStopAll, got non-zero sample at byte %d", j)
		}
	}
}

func TestMovementsAndPercussiveGain(t *testing.T) {
	if Catalog[InstHarp].Gain < 5.0 {
		t.Fatalf("expected boosted Harp gain >= 5.0, got %.2f", Catalog[InstHarp].Gain)
	}
	if Catalog[InstPizzicato].Gain < 4.0 || Catalog[InstTimpani].Gain < 4.0 {
		t.Fatalf("expected boosted Pizzicato/Timpani gain >= 4.0, got pizz=%.2f timp=%.2f",
			Catalog[InstPizzicato].Gain, Catalog[InstTimpani].Gain)
	}
	if Catalog[InstPiano].Gain < 5.0 || Catalog[InstChoir].Gain < 6.0 || Catalog[InstChoir].MaxMidi < 84 {
		t.Fatalf("expected boosted Piano/Choir presence (piano>=5, choir>=6, choirMax>=84), got piano=%.2f choir=%.2f max=%d",
			Catalog[InstPiano].Gain, Catalog[InstChoir].Gain, Catalog[InstChoir].MaxMidi)
	}
	for i := 0; i < 5; i++ {
		mv := Movement(i)
		if mv.Name == "" || mv.Roman == "" || mv.ScrollSpeed <= 0 {
			t.Fatalf("invalid movement %d: %+v", i, mv)
		}
		for b, chd := range mv.Chords {
			if chd.Name == "" || chd.Bass <= 0 || chd.Cello <= 0 || chd.Viola <= 0 {
				t.Fatalf("invalid chord %d in movement %d: %+v", b, i, chd)
			}
		}
	}
}

func TestEnsembleDetunePersistsAcrossTriggerAndResets(t *testing.T) {
	sf := loadTestSF2(t)
	ens := NewEnsemble(sf, false)
	ens.Trigger(InstContrabass, 40, 96, 30, false)
	ens.Trigger(InstCello, 52, 96, 30, false)
	ens.SetDetune(InstContrabass, -1950)
	ens.SetDetune(InstCello, 1750)
	if ens.DetuneOf(InstContrabass) != -1950 || ens.DetuneOf(InstCello) != 1750 {
		t.Fatalf("unexpected detune values: bass=%.0f cello=%.0f", ens.DetuneOf(InstContrabass), ens.DetuneOf(InstCello))
	}
	// Triggering a new note must preserve persistent detune.
	ens.Trigger(InstContrabass, 43, 96, 30, false)
	ens.Trigger(InstCello, 55, 96, 30, true)
	if ens.DetuneOf(InstContrabass) != -1950 || ens.DetuneOf(InstCello) != 1750 {
		t.Fatalf("detune should persist across Trigger: bass=%.0f cello=%.0f", ens.DetuneOf(InstContrabass), ens.DetuneOf(InstCello))
	}
	ens.ResetAllDetune()
	if ens.DetuneOf(InstContrabass) != 0 || ens.DetuneOf(InstCello) != 0 {
		t.Fatalf("expected ResetAllDetune to clear all detunes: bass=%.0f cello=%.0f", ens.DetuneOf(InstContrabass), ens.DetuneOf(InstCello))
	}
}

func TestMovementChordsABSections(t *testing.T) {
	for mv := 0; mv <= 4; mv++ {
		secA := MovementChords(mv, 0)
		secB := MovementChords(mv, 1)
		if secA[0].Name == secB[0].Name {
			t.Fatalf("movement %d expected contrasting B-section opening chord, both %s", mv, secA[0].Name)
		}
		for _, chd := range secB {
			if chd.Bass < Catalog[InstContrabass].MinMidi || chd.Bass > Catalog[InstContrabass].MaxMidi {
				t.Fatalf("mv %d chord %s bass %d out of range", mv, chd.Name, chd.Bass)
			}
			for inst := InstrumentID(0); inst < NumInstruments; inst++ {
				info := Catalog[inst]
				m := QuantizeChordTone(inst, 0.5, chd, 0, 0)
				if m < info.MinMidi || m > info.MaxMidi {
					t.Fatalf("mv %d chord %s inst %s got %d outside [%d,%d]", mv, chd.Name, info.Name, m, info.MinMidi, info.MaxMidi)
				}
			}
		}
	}
}

func TestResetAllVolumesAndRenderWAVPrerollTrim(t *testing.T) {
	sf := loadTestSF2(t)
	ens := NewEnsemble(sf, false)
	ens.SetVolume(InstCello, 0)
	if ens.VolumeOf(InstCello) != 0 {
		t.Fatalf("expected muted cello volume 0, got %d", ens.VolumeOf(InstCello))
	}
	ens.HardStopAll()
	ens.ResetAllVolumes()
	if ens.VolumeOf(InstCello) != 118 {
		t.Fatalf("expected ResetAllVolumes to restore cello volume to 118, got %d", ens.VolumeOf(InstCello))
	}

	wavFull, err := RenderWAV(sf, Composition{
		Title:      "Trim Check Full",
		TotalTicks: 120,
		Events:     []RecordedEvent{{Tick: 60, Inst: InstViolin, Midi: 69, Vel: 96, DurTicks: 30}},
	})
	if err != nil {
		t.Fatalf("RenderWAV failed: %v", err)
	}
	// After trimming 48 ticks (60-12), totalTicks = 120-48+150 = 222 ticks -> 222*(44100/60)*4 + 44 bytes.
	wantBytes := 44 + 222*(SampleRate/60)*4
	if len(wavFull) != wantBytes {
		t.Fatalf("expected trimmed WAV byte size %d, got %d", wantBytes, len(wavFull))
	}
}

func TestEnsembleMobileModeQualityPitchAndHardStop(t *testing.T) {
	sf := loadTestSF2(t)
	desk := NewEnsemble(sf, false)
	mob := NewEnsemble(sf, true)
	mob.Prewarm(InstContrabass, InstCello, InstViola, InstViolin, InstPizzicato, InstChoir)

	triggerFive := func(e *Ensemble) {
		e.Trigger(InstContrabass, 38, 96, 120, false)
		e.Trigger(InstCello, 50, 96, 120, false)
		e.Trigger(InstViola, 57, 94, 120, false)
		e.Trigger(InstViolin, 69, 102, 120, false)
		e.Trigger(InstPizzicato, 62, 98, 40, false)
	}
	triggerFive(desk)
	triggerFive(mob)

	const framesPerTick = SampleRate / 60 // 735 (odd!)
	bufD := make([]byte, framesPerTick*4)
	bufM := make([]byte, framesPerTick*4)
	var sumSqD, sumSqM float64
	var totalSamples int
	var mobMaxAbs float64
	for tick := 0; tick < 60; tick++ {
		desk.Tick()
		mob.Tick()
		if n, err := desk.Read(bufD); err != nil || n != len(bufD) {
			t.Fatalf("desktop Read tick %d failed: n=%d err=%v", tick, n, err)
		}
		if n, err := mob.Read(bufM); err != nil || n != len(bufM) {
			t.Fatalf("mobile Read tick %d failed: n=%d err=%v", tick, n, err)
		}
		for i := 0; i < len(bufD); i += 2 {
			sd := float64(int16(binary.LittleEndian.Uint16(bufD[i:]))) / 32767.0
			sm := float64(int16(binary.LittleEndian.Uint16(bufM[i:]))) / 32767.0
			if math.IsNaN(sm) || math.IsInf(sm, 0) {
				t.Fatalf("mobile PCM non-finite at tick=%d byte=%d", tick, i)
			}
			sumSqD += sd * sd
			sumSqM += sm * sm
			if math.Abs(sm) > mobMaxAbs {
				mobMaxAbs = math.Abs(sm)
			}
			totalSamples++
		}
	}
	rmsD := math.Sqrt(sumSqD / float64(totalSamples))
	rmsM := math.Sqrt(sumSqM / float64(totalSamples))
	if rmsM <= 0.01 || mobMaxAbs > 1.001 {
		t.Fatalf("unexpected mobile RMS=%.4f maxAbs=%.4f", rmsM, mobMaxAbs)
	}
	ratio := rmsM / rmsD
	if ratio < 0.4 || ratio > 2.5 {
		t.Fatalf("mobile/desktop RMS ratio=%.3f out of [0.4, 2.5] (mob=%.4f desk=%.4f)", ratio, rmsM, rmsD)
	}

	// Pitch accuracy check on single sustained Violin A4 (MIDI 69 = 440 Hz).
	pitchEns := NewEnsemble(sf, true)
	pitchEns.Trigger(InstViolin, 69, 106, 90, false)
	var mono []float64
	for tick := 0; tick < 30; tick++ {
		pitchEns.Tick()
		_, _ = pitchEns.Read(bufM)
		if tick >= 12 {
			for i := 0; i < len(bufM); i += 4 {
				l := float64(int16(binary.LittleEndian.Uint16(bufM[i:]))) / 32767.0
				r := float64(int16(binary.LittleEndian.Uint16(bufM[i+2:]))) / 32767.0
				mono = append(mono, 0.5*(l+r))
			}
		}
	}
	bestLag := 0
	bestCorr := -1.0
	for lag := 90; lag <= 112; lag++ {
		var corr, e1, e2 float64
		n := len(mono) - lag
		for i := 0; i < n; i++ {
			a, b := mono[i], mono[i+lag]
			corr += a * b
			e1 += a * a
			e2 += b * b
		}
		if e1 > 0 && e2 > 0 {
			norm := corr / math.Sqrt(e1*e2)
			if norm > bestCorr {
				bestCorr = norm
				bestLag = lag
			}
		}
	}
	if bestLag <= 0 {
		t.Fatalf("failed to estimate pitch lag for Violin A4")
	}
	freq := float64(SampleRate) / float64(bestLag)
	if freq < 425 || freq > 455 {
		t.Fatalf("mobile Violin A4 detected pitch=%.1f Hz (lag=%d corr=%.3f), expected [425, 455] Hz", freq, bestLag, bestCorr)
	}

	// HardStopAll must immediately silence mobile output including any carried pending sample.
	pitchEns.HardStopAll()
	if _, err := pitchEns.Read(bufM); err != nil {
		t.Fatalf("Read after mobile HardStopAll failed: %v", err)
	}
	for i := 0; i < len(bufM); i += 2 {
		if int16(binary.LittleEndian.Uint16(bufM[i:])) != 0 {
			t.Fatalf("expected silence after mobile HardStopAll, got non-zero at byte %d", i)
		}
	}
}

func benchmarkEnsembleRead(b *testing.B, mobileMode bool) {
	f, err := os.Open(`../symphony-scroll/GeneralUser-GS.sf2`)
	if err != nil {
		b.Fatalf("open GeneralUser-GS.sf2: %v", err)
	}
	defer f.Close()
	sf, err := meltysynth.NewSoundFont(f)
	if err != nil {
		b.Fatalf("parse SF2: %v", err)
	}
	ens := NewEnsemble(sf, mobileMode)
	ens.Prewarm(InstContrabass, InstCello, InstViola, InstViolin, InstPizzicato, InstChoir)
	buf := make([]byte, (SampleRate/60)*4)
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		if i%30 == 0 {
			ens.Trigger(InstContrabass, 38, 96, 60, false)
			ens.Trigger(InstCello, 50, 96, 60, true)
			ens.Trigger(InstViola, 57, 94, 60, true)
			ens.Trigger(InstViolin, 69, 102, 60, true)
			ens.Trigger(InstPizzicato, 62, 98, 28, false)
			ens.Trigger(InstChoir, 74, 112, 50, true)
		}
		ens.Tick()
		_, _ = ens.Read(buf)
	}
}

func BenchmarkEnsembleReadDesktop(b *testing.B) { benchmarkEnsembleRead(b, false) }
func BenchmarkEnsembleReadMobile(b *testing.B)  { benchmarkEnsembleRead(b, true) }
