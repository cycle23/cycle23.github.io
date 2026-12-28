package main

import (
	"bytes"
	"encoding/binary"
	"math"
	"testing"

	"github.com/sinshu/go-meltysynth/meltysynth"
	"modern-donkey/chamber"
)

func TestTitleDuoScoreValidity(t *testing.T) {
	if len(titleDuoScore) == 0 {
		t.Fatalf("expected non-empty titleDuoScore")
	}
	var celloCount, violaCount int
	for i, n := range titleDuoScore {
		if n.inst != chamber.InstCello && n.inst != chamber.InstViola {
			t.Fatalf("note %d uses unexpected instrument %v (want Cello or Viola)", i, n.inst)
		}
		info := chamber.Catalog[n.inst]
		if n.midi < info.MinMidi || n.midi > info.MaxMidi {
			t.Fatalf("note %d MIDI %d outside %s range [%d, %d]", i, n.midi, info.Name, info.MinMidi, info.MaxMidi)
		}
		if n.vel < 45 || n.vel > 76 {
			t.Fatalf("note %d velocity %d outside gentle title range [45, 76]", i, n.vel)
		}
		if n.tick < 0 || n.tick >= titleDuoLoopTicks {
			t.Fatalf("note %d tick %d outside [0, %d)", i, n.tick, titleDuoLoopTicks)
		}
		if n.dur <= 0 {
			t.Fatalf("note %d must have positive dur, got %d", i, n.dur)
		}
		if n.inst == chamber.InstCello {
			celloCount++
		} else {
			violaCount++
		}
	}
	if celloCount < 16 || violaCount < 16 {
		t.Fatalf("expected balanced Cello/Viola duo, got cello=%d viola=%d", celloCount, violaCount)
	}
}

func TestTitleDuoLifecycleAndGentleLevels(t *testing.T) {
	g := newGame()
	// Headless update without audio context must still track lifecycle safely without parsing SF2.
	if err := g.Update(); err != nil {
		t.Fatalf("Update failed: %v", err)
	}
	if !g.titleMusicActive || g.titleMusicTick != 1 {
		t.Fatalf("expected title music active tick=1 on phaseTitle, got active=%v tick=%d", g.titleMusicActive, g.titleMusicTick)
	}
	// Wraparound check past titleDuoLoopTicks.
	g.titleMusicTick = titleDuoLoopTicks - 1
	g.updateTitleMusic()
	if g.titleMusicTick != titleDuoLoopTicks {
		t.Fatalf("expected tick=%d after wrap step, got %d", titleDuoLoopTicks, g.titleMusicTick)
	}
	// Leaving phaseTitle stops title music automatically on next Update.
	g.phase = phaseIntro
	g.phaseTimer = 100
	if err := g.Update(); err != nil {
		t.Fatalf("Update failed after phase change: %v", err)
	}
	if g.titleMusicActive {
		t.Fatalf("expected titleMusicActive=false after leaving phaseTitle")
	}

	// Render real PCM through chamber.Ensemble and confirm faint, non-silent, unclipped audio.
	if len(quartetSF2) == 0 {
		t.Skip("quartetSF2 not available")
	}
	sf, err := meltysynth.NewSoundFont(bytes.NewReader(quartetSF2))
	if err != nil {
		t.Fatalf("parse SF2: %v", err)
	}
	g2 := newGame()
	g2.l8Ensemble = chamber.NewEnsemble(sf, false)
	g2.l8Ensemble.SetDetune(chamber.InstCello, -0.5) // simulate leftover goat curse
	g2.startTitleMusic()
	if det := g2.l8Ensemble.DetuneOf(chamber.InstCello); det != 0 {
		t.Fatalf("expected startTitleMusic to clear detune, got %.3f", det)
	}
	buf := make([]byte, (chamber.SampleRate/60)*4)
	var peak, sumSq float64
	var samples int
	for tick := 0; tick < 240; tick++ {
		g2.updateTitleMusic()
		_, _ = g2.l8Ensemble.Read(buf)
		for i := 0; i < len(buf); i += 2 {
			v := float64(int16(binary.LittleEndian.Uint16(buf[i:]))) / 32768.0
			av := math.Abs(v)
			if av > peak {
				peak = av
			}
			sumSq += v * v
			samples++
		}
	}
	rms := math.Sqrt(sumSq / float64(samples))
	if rms <= 0.002 {
		t.Fatalf("expected audible non-silent Cello/Viola duo (rms>0.002), got rms=%.5f peak=%.5f", rms, peak)
	}
	if peak >= 0.45 {
		t.Fatalf("expected faint unclipped title music (peak<0.45), got rms=%.5f peak=%.5f", rms, peak)
	}
	g2.stopTitleMusic()
	if g2.titleMusicActive {
		t.Fatalf("expected stopTitleMusic to clear titleMusicActive")
	}
}
