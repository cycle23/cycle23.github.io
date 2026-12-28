package main

import (
	"math"

	"modern-donkey/chamber"
)

const (
	titleDuoGain      = 0.14 // very faint (~10.3 dB below L8 live 0.46, ~6.6 dB below Trophy Room 0.30)
	titleDuoFadeTicks = 90   // ~1.5s gentle fade-in on startup
	titleDuoLoopTicks = 2880 // 16 bars x 180 ticks/bar (3/4 sarabande at ~60 BPM = 48.0s loop)
)

type titleDuoNote struct {
	tick    int
	inst    chamber.InstrumentID
	midi    int32
	vel     int32
	dur     int
	slurred bool
}

// titleDuoScore is a gentle 16-bar D minor / F major nocturnal chamber duo for Cello & Viola.
var titleDuoScore = []titleDuoNote{
	// Bars 0–3: D minor evening opening
	// Bar 0 (Dm)
	{0, chamber.InstCello, 38, 60, 172, false},
	{60, chamber.InstViola, 57, 52, 62, false},
	{120, chamber.InstViola, 65, 58, 58, true},
	// Bar 1 (Dm/C -> Bb)
	{180, chamber.InstCello, 48, 58, 114, true},
	{180, chamber.InstViola, 64, 60, 114, true},
	{296, chamber.InstCello, 46, 56, 62, true},
	{296, chamber.InstViola, 62, 56, 60, true},
	// Bar 2 (Gm7 -> A7)
	{360, chamber.InstCello, 43, 58, 114, true},
	{360, chamber.InstViola, 58, 54, 58, true},
	{420, chamber.InstViola, 60, 56, 56, true},
	{476, chamber.InstCello, 45, 58, 62, true},
	{480, chamber.InstViola, 61, 58, 58, true},
	// Bar 3 (Dm half-breath)
	{540, chamber.InstCello, 38, 60, 112, true},
	{540, chamber.InstViola, 62, 58, 146, true},
	{654, chamber.InstCello, 45, 54, 60, true},

	// Bars 4–7: Relative F major warmth
	// Bar 4 (F)
	{720, chamber.InstCello, 41, 58, 114, false},
	{720, chamber.InstViola, 65, 58, 114, false},
	{836, chamber.InstCello, 48, 56, 60, true},
	{836, chamber.InstViola, 67, 62, 60, true},
	// Bar 5 (C/E -> Dm contrary motion)
	{900, chamber.InstCello, 40, 58, 114, true},
	{900, chamber.InstViola, 64, 60, 114, true},
	{1016, chamber.InstCello, 38, 56, 60, true},
	{1016, chamber.InstViola, 65, 58, 60, true},
	// Bar 6 (Bbmaj7 -> C7)
	{1080, chamber.InstCello, 46, 58, 114, true},
	{1080, chamber.InstViola, 62, 56, 56, true},
	{1140, chamber.InstViola, 64, 58, 56, true},
	{1196, chamber.InstCello, 48, 58, 62, true},
	{1200, chamber.InstViola, 67, 62, 62, true},
	// Bar 7 (F warm cadence)
	{1260, chamber.InstCello, 41, 60, 162, true},
	{1260, chamber.InstViola, 65, 58, 136, true},

	// Bars 8–11: Cello cantabile lead while Viola floats above
	// Bar 8 (Gm)
	{1440, chamber.InstViola, 62, 52, 170, false},
	{1440, chamber.InstCello, 55, 64, 114, false},
	{1556, chamber.InstCello, 58, 66, 60, true},
	// Bar 9 (Dm/F)
	{1620, chamber.InstViola, 60, 54, 114, true},
	{1620, chamber.InstCello, 57, 64, 114, true},
	{1736, chamber.InstViola, 57, 52, 60, true},
	{1736, chamber.InstCello, 53, 60, 60, true},
	// Bar 10 (Eb Neapolitan -> A7)
	{1800, chamber.InstCello, 51, 62, 114, true},
	{1800, chamber.InstViola, 67, 60, 114, true},
	{1916, chamber.InstCello, 52, 60, 60, true},
	{1916, chamber.InstViola, 61, 56, 60, true},
	// Bar 11 (Dm convergence)
	{1980, chamber.InstCello, 50, 60, 114, true},
	{1980, chamber.InstViola, 62, 58, 114, true},
	{2096, chamber.InstCello, 45, 56, 60, true},
	{2096, chamber.InstViola, 65, 56, 60, true},

	// Bars 12–15: Dusk return & whispered cadence back to Bar 0
	// Bar 12 (Bb)
	{2160, chamber.InstCello, 46, 58, 172, true},
	{2160, chamber.InstViola, 62, 54, 56, false},
	{2220, chamber.InstViola, 65, 58, 56, true},
	{2280, chamber.InstViola, 64, 56, 62, true},
	// Bar 13 (Gm6)
	{2340, chamber.InstCello, 43, 58, 172, true},
	{2340, chamber.InstViola, 62, 56, 114, true},
	{2456, chamber.InstViola, 58, 54, 60, true},
	// Bar 14 (A7sus4 -> A7 suspension)
	{2520, chamber.InstCello, 45, 58, 172, true},
	{2520, chamber.InstViola, 62, 56, 110, true},
	{2634, chamber.InstViola, 61, 54, 60, true},
	// Bar 15 (Dm quiet breath before seamless loop)
	{2700, chamber.InstCello, 38, 56, 152, true},
	{2700, chamber.InstViola, 62, 52, 128, true},
}

func (g *game) startTitleMusic() {
	if g.titleMusicActive {
		return
	}
	g.titleMusicActive = true
	g.titleMusicTick = 0
	if g.l8UseMobileAudio() {
		g.ensureL8MobileAudio(false)
		if g.l8Mobile != nil {
			g.l8Mobile.SetTitleMode(true)
			g.l8Mobile.ClearChimes()
			g.l8Mobile.ResetEffects()
			g.l8Mobile.SetMasterGain(0)
		}
		g.syncL8PlayerVolume()
		if g.l8MobilePlayer != nil && !g.l8MobilePlayer.IsPlaying() {
			g.l8MobilePlayer.Play()
		}
		return
	}
	if (g.sound != nil && g.sound.ctx != nil) || g.l8Ensemble != nil {
		g.startL8Audio(0)
		if g.l8Ensemble != nil {
			g.l8Ensemble.Prewarm(chamber.InstCello, chamber.InstViola)
			g.l8Ensemble.ResetAllDetune()
			g.l8Ensemble.ResetAllVolumes()
		}
	}
}

func (g *game) stopTitleMusic() {
	if !g.titleMusicActive {
		return
	}
	g.titleMusicActive = false
	g.stopL8Audio()
}

func (g *game) updateTitleMusic() {
	if !g.titleMusicActive {
		g.startTitleMusic()
	}
	fade := math.Min(1.0, float64(g.titleMusicTick+1)/float64(titleDuoFadeTicks))
	if g.l8UseMobileAudio() {
		if g.l8Mobile != nil {
			g.l8Mobile.SetMasterGain(titleDuoGain * fade)
		}
		g.titleMusicTick++
		return
	}
	if g.l8Ensemble != nil {
		g.l8Ensemble.SetMasterGain(titleDuoGain * fade)
	}
	loopTick := g.titleMusicTick % titleDuoLoopTicks
	if g.l8Ensemble != nil {
		for _, n := range titleDuoScore {
			if n.tick == loopTick {
				g.l8Ensemble.Trigger(n.inst, n.midi, n.vel, n.dur, n.slurred)
			}
		}
		g.l8Ensemble.Tick()
	}
	g.titleMusicTick++
}
