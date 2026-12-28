package main

import (
	"encoding/binary"
	"fmt"
	"math"
	"os"
	"regexp"
	"strings"
	"testing"

	"modern-donkey/chamber"
)

func TestL8MobileEmbeddedOGGsDecode(t *testing.T) {
	paths := []string{
		"assets/audio/l8_mob_title.ogg",
		"assets/audio/l8_mob_mv0.ogg",
		"assets/audio/l8_mob_mv1.ogg",
		"assets/audio/l8_mob_mv2.ogg",
		"assets/audio/l8_mob_mv3.ogg",
		"assets/audio/l8_mob_mv4.ogg",
	}
	for _, p := range paths {
		data, rate := loadVorbis22kBytes(p)
		if len(data) < 4096 {
			t.Fatalf("%s decoded too short: %d bytes", p, len(data))
		}
		if rate != 22050 {
			t.Fatalf("%s expected 22050 Hz, got %d Hz", p, rate)
		}
		nonZero := false
		for i := 0; i < len(data); i += 2 {
			if int16(binary.LittleEndian.Uint16(data[i:])) != 0 {
				nonZero = true
				break
			}
		}
		if !nonZero {
			t.Fatalf("%s decoded to complete silence", p)
		}
	}
}

func TestL8MobileStreamEffectsAndChimes(t *testing.T) {
	s := newL8MobileStream(true)
	const framesPerTick = sampleRate / 60 // 735
	readTicks := func(ticks int) []int16 {
		buf := make([]byte, framesPerTick*4)
		out := make([]int16, 0, ticks*framesPerTick*2)
		for i := 0; i < ticks; i++ {
			n, err := s.Read(buf)
			if err != nil || n != len(buf) {
				t.Fatalf("Read failed at tick %d: n=%d err=%v", i, n, err)
			}
			for j := 0; j < len(buf); j += 2 {
				out = append(out, int16(binary.LittleEndian.Uint16(buf[j:])))
			}
		}
		return out
	}
	rms := func(x []int16) float64 {
		var sum float64
		for _, v := range x {
			f := float64(v) / 32767.0
			sum += f * f
		}
		return math.Sqrt(sum / float64(len(x)))
	}
	diffRMS := func(a, b []int16) float64 {
		var sum float64
		for i := range a {
			d := float64(a[i]-b[i]) / 32767.0
			sum += d * d
		}
		return math.Sqrt(sum / float64(len(a)))
	}

	// Clean playback baseline.
	s.SetTitleMode(false)
	s.SetMovement(0)
	s.ResetEffects()
	clean := readTicks(20)
	if r := rms(clean); r < 0.02 {
		t.Fatalf("expected audible clean mobile stream, got RMS=%.4f", r)
	}

	// Goat detune + discord must measurably bend the waveform.
	s.pos = 0
	s.detunePos = 0
	s.ResetEffects()
	s.UpdateEffects(l8MobileFXParams{
		Movement: 0, Discord: 0.60, Curse: l8CurseDetune,
		TimeWarpMult: 1.0, TrophyRate: 1.0, MasterGain: 1.0,
	})
	detuned := readTicks(20)
	if d := diffRMS(clean, detuned); d < 0.05 {
		t.Fatalf("expected Goat detune to diverge from clean audio, diffRMS=%.4f", d)
	}

	// Time Drag must measurably shift playback speed.
	s.pos = 0
	s.detunePos = 0
	s.ResetEffects()
	s.UpdateEffects(l8MobileFXParams{
		Movement: 0, Curse: l8CurseDrag, TimeWarpMult: 0.68, TrophyRate: 1.0, MasterGain: 1.0,
	})
	dragged := readTicks(20)
	if d := diffRMS(clean, dragged); d < 0.05 {
		t.Fatalf("expected Time Drag to diverge from clean audio, diffRMS=%.4f", d)
	}

	// Key Shift +5 and Velvet Echo must remain finite and audible.
	s.UpdateEffects(l8MobileFXParams{
		Movement: 1, KeyShift: 5, ModKind: l8ModEcho, TimeWarpMult: 1.0, TrophyRate: 1.0, MasterGain: 0.85,
	})
	shifted := readTicks(25)
	if r := rms(shifted); r < 0.01 || math.IsNaN(r) || math.IsInf(r, 0) {
		t.Fatalf("unexpected KeyShift+Echo RMS=%.4f", r)
	}

	// Chimes must add audible energy cleanly on top of muted music.
	s.SetMasterGain(1.0)
	s.tracks[0] = nil
	s.SetMovement(0)
	s.ResetEffects()
	s.ClearChimes()
	silent := readTicks(6)
	if r := rms(silent); r != 0 {
		t.Fatalf("expected silence with nil track and no chimes, got RMS=%.6f", r)
	}
	s.TriggerChime(69, 0.85)
	s.TriggerChime(73, 0.70)
	chimed := readTicks(12)
	if r := rms(chimed); r < 0.05 {
		t.Fatalf("expected audible chime energy, got RMS=%.4f", r)
	}
	// Verify chime slots clamp out-of-range MIDI safely.
	s.TriggerChime(10, 0.5)
	s.TriggerChime(120, 0.5)
	_ = readTicks(4)
}

func TestLevel8MobileNeverAllocatesMeltysynth(t *testing.T) {
	g := newGame()
	g.mobileMode = true
	g.startTitleMusic()
	if g.l8Ensemble != nil {
		t.Fatalf("mobile startTitleMusic must not allocate meltysynth Ensemble")
	}
	if g.l8Mobile == nil {
		t.Fatalf("expected mobile startTitleMusic to initialize l8Mobile")
	}
	g.updateTitleMusic()
	g.stopTitleMusic()

	g.enterLevel8()
	if g.l8Ensemble != nil {
		t.Fatalf("mobile enterLevel8 must not allocate meltysynth Ensemble")
	}
	if g.l8Mobile == nil || !g.l8Mobile.loadedMoves {
		t.Fatalf("expected mobile enterLevel8 to load all movement OGG stems and chimes")
	}
	// Exercise intro chime cue, flourish chime, barline/note playback, and ending chime with nil ensemble.
	g.l8.preIntroTicks = 0
	g.l8.introTicks = l8IntroDurTicks
	g.updateL8Intro(g.l8)
	g.l8.flourish = append(g.l8.flourish, l8FlourishNote{delay: 0, inst: chamber.InstChoir, midi: 72, vel: 120, durTicks: 40, slot: l8SlotViolin, recordInSong: true})
	g.updateL8FlourishAndFlight(g.l8)
	g.l8.songNotes = append(g.l8.songNotes, l8SongNote{x: l8PlayheadX, slot: l8SlotViolin, inst: chamber.InstViolin, midi: 69, durTicks: 30, vel: 100})
	g.updateL8BarlinesAndNotes(g.l8)
	g.fireWinCodaChord(1)
	if g.l8Ensemble != nil {
		t.Fatalf("mobile Level 8 gameplay must never allocate meltysynth Ensemble")
	}
	if len(g.l8Composition.Events) != 0 {
		t.Fatalf("mobile Level 8 must disable event recording, got %d events", len(g.l8Composition.Events))
	}
	_ = fmt.Sprint(g.l8.winCodaStage)
}

func TestLevel8NoHardcodedAntiAliasTrue(t *testing.T) {
	reAA := regexp.MustCompile(`,\s*true\)|AntiAlias:\s*true`)
	for _, f := range []string{"level8_art.go", "level8_render.go", "level8_render_hud.go"} {
		data, err := os.ReadFile(f)
		if err != nil {
			t.Fatalf("read %s: %v", f, err)
		}
		for i, line := range strings.Split(string(data), "\n") {
			if reAA.MatchString(line) {
				t.Fatalf("%s:%d contains hardcoded AntiAlias/true (triggers 2560x1440 FBO flush on mobile): %s", f, i+1, strings.TrimSpace(line))
			}
		}
	}
}

func BenchmarkL8MobileStreamRead(b *testing.B) {
	s := newL8MobileStream(true)
	s.SetTitleMode(false)
	s.SetMovement(0)
	s.UpdateEffects(l8MobileFXParams{
		Movement:     0,
		Discord:      0.60,
		Curse:        l8CurseDetune,
		TimeWarpMult: 1.0,
		ModKind:      l8ModEcho,
		FlourishMode: l8BreakSoloCut,
		SoloSlot:     l8SlotViolin,
		TrophyRate:   1.0,
		MasterGain:   l8LiveBaseGain,
	})
	for i, m := range []int32{62, 66, 69, 74} {
		s.TriggerChime(m, 0.55+float64(i)*0.05)
	}
	buf := make([]byte, (sampleRate/60)*4)
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		if i%20 == 0 {
			s.TriggerChime(69, 0.75)
		}
		_, _ = s.Read(buf)
	}
}
