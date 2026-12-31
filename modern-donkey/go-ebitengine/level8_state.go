package main

import (
	"image/color"
	"github.com/hajimehoshi/ebiten/v2"
	"modern-donkey/chamber"
)

const (
	l8PlayheadX       = 200.0
	l8MobileDonkeyX   = 520.0
	l8BarPx           = 345.0
	l8ShortDurTicks   = 60 * 60  // 60s window for Levels 8 and 9
	l10FullDurTicks   = 150 * 60 // 2:30 window for Level 10 (5 movements)
	l8BaseDurTicks    = l10FullDurTicks
	l8NaturalEndBars  = 24       // Level 8 Sunlit Tropical natural song end (FINE) ~49s uncursed
	l9NaturalEndBars  = 26       // Level 9 Cosmic Moog natural song end (FINE) ~50s uncursed
	l8WinDurTicks     = 300      // 5.0s grand 3-stage symphonic coda landing
	l8ColDurTicks     = 270      // 4.5s Goat discordant collapse fade-out
	l8GoatDiscordStep    = 0.30     // Discord added per goat hit and removed per Retune Lantern
	l8FinaleBars         = 16       // bars of Movement V before the Grand Finale coda
	l8FullSymphonyBonus  = 1000     // bonus points for completing full song / all 5 movements
	l8PlayerSoloBars     = 3        // player-triggered Solo/Duo cuts last 3 bars
	l8LiveBaseGain    = 0.46     // calibrated ~-18 LUFS live gain (~-6.7 dB below WAV export)
	l8TrophyBaseGain  = 0.30     // gentler constant Trophy Room replay gain (never ducked during VO)
	l8IntroStepTicks  = 90       // 1.5s per camera-zoom spotlight & instrument flourish
	l8IntroZoomTicks  = 360      // 4 x 90 spotlight steps
	l8IntroDurTicks   = 504      // 8.4s spotlight intro (4x90) + 3-2-1 beeps (3x48)

	// Open-sky musical coordinate space
	l8SkyX0 = 16.0
	l8SkyX1 = worldW - 16.0
	l8SkyY0 = 86.0
	l8SkyY1 = 562.0

	// Donkey stage base & soaring bounds
	l8DonkeyBaseY = 568.0
	l8DonkeyMinY  = -452.0 // soars up to y=116
)

// Fixed 4-voice stage slots (always visible).
type l8VoiceSlot int

const (
	l8SlotBass l8VoiceSlot = iota
	l8SlotCello
	l8SlotViolin
	l8SlotPerc
	l8NumSlots
)

type l8SlotSpec struct {
	name string
	icon chamber.InstrumentID
	inst chamber.InstrumentID
	clr  color.RGBA
}

var l8Slots = [l8NumSlots]l8SlotSpec{
	l8SlotBass:   {name: "Contrabass", icon: chamber.InstContrabass, inst: chamber.InstContrabass, clr: color.RGBA{92, 52, 122, 255}},
	l8SlotCello:  {name: "Cello", icon: chamber.InstCello, inst: chamber.InstCello, clr: color.RGBA{42, 108, 76, 255}},
	l8SlotViolin: {name: "Violin", icon: chamber.InstViolin, inst: chamber.InstViolin, clr: color.RGBA{28, 42, 72, 255}},
	l8SlotPerc:   {name: "Pizzicato", icon: chamber.InstHarp, inst: chamber.InstPizzicato, clr: color.RGBA{196, 152, 56, 255}},
}

var l8TropicalSlots = [l8NumSlots]l8SlotSpec{
	l8SlotBass:   {name: "Island Bass", icon: chamber.InstIslandBass, inst: chamber.InstIslandBass, clr: color.RGBA{34, 126, 114, 255}},
	l8SlotCello:  {name: "Nylon Uke", icon: chamber.InstUkulele, inst: chamber.InstUkulele, clr: color.RGBA{222, 148, 62, 255}},
	l8SlotViolin: {name: "Steel Pan", icon: chamber.InstSteelPan, inst: chamber.InstSteelPan, clr: color.RGBA{56, 188, 202, 255}},
	l8SlotPerc:   {name: "Marimba", icon: chamber.InstMarimba, inst: chamber.InstMarimba, clr: color.RGBA{176, 98, 56, 255}},
}

var l9MoogSlots = [l8NumSlots]l8SlotSpec{
	l8SlotBass:   {name: "Moog Bass", icon: chamber.InstMoogBass, inst: chamber.InstMoogBass, clr: color.RGBA{138, 68, 192, 255}},
	l8SlotCello:  {name: "Space Pad", icon: chamber.InstSpacePad, inst: chamber.InstSpacePad, clr: color.RGBA{64, 116, 206, 255}},
	l8SlotViolin: {name: "Moog Lead", icon: chamber.InstMoogLead, inst: chamber.InstMoogLead, clr: color.RGBA{234, 96, 188, 255}},
	l8SlotPerc:   {name: "Cosmic Arp", icon: chamber.InstCosmicArp, inst: chamber.InstCosmicArp, clr: color.RGBA{92, 228, 218, 255}},
}

func (s *level8State) levelSlots() [l8NumSlots]l8SlotSpec {
	if s != nil {
		switch s.level {
		case 8:
			return l8TropicalSlots
		case 9:
			return l9MoogSlots
		}
	}
	return l8Slots
}

type l8ModKind int

const (
	l8ModNone        l8ModKind = iota
	l8ModEcho                  // L10: Velvet Echo (silky 2-tap string echoes)
	l8ModKeyShift              // L10: Key Shift +5 modulation
	l8ModHarpRiver             // Legacy pizzicato rush (kept for compatibility)
	l8ModShimmer               // Legacy shimmer cascade
	l8ModTremolo               // Legacy tremolo wave
	l8ModHorizon               // L10: Horizon Bloom (cathedral string drone)
	l8ModTradeWind             // L8 Tropical: warm sunlit breeze sustain
	l8ModCalypsoLift           // L8 Tropical: +2 semitone sunlit modulation
	l8ModLagoonDrift           // L8 Tropical: cascading steel-pan & uke lagoon sparkles
	l8ModTapeDelay             // L9 Moog: spacious analog stereo tape echoes
	l8ModFilterSweep           // L9 Moog: resonant 24 dB/oct ladder cutoff sweep
	l8ModWarpOctave            // L9 Moog: soaring upper-octave cosmic pad & arp bloom
)

type l8SkyTriggerKind int

const (
	l8SkyFirework l8SkyTriggerKind = iota
	l8SkyAurora
	l8SkyMeteor
	l8SkyLanterns
	l8SkyBloom
	l8SkySunbeams
	l8SkyPetals
	l8SkyLagoon
	l8SkyPulsar
)

type l8Petal struct {
	x, y, vx, vy  float64
	rot, spin     float64
	swayPh        float64
	size          float32
	clr           color.RGBA
	life, maxLife int
}

type l8PulsarRing struct {
	x, y          float64
	rad, maxR     float32
	clr           color.RGBA
	life, maxLife int
}

type l8StickerDef struct {
	spriteName string
	isObject   bool
}

type l8LetterSticker struct {
	x, y       float64
	vx         float64
	phase      float64
	letter     byte
	spriteName string
	isObject   bool
	collected  bool
	exitVY     float64
	exitRot    float64
	exitAlpha  float64
}

type l8SkyTrigger struct {
	x, y, vx, phase float64
	kind            l8SkyTriggerKind
	caught          bool
}

type l8Firework struct {
	x, y, vx, vy, apexY float64
	clr                 color.RGBA
	trailX, trailY      [10]float64
	trailLen            int
	burst               bool
}

type l8FWFlash struct {
	x, y          float64
	life, maxLife int
	maxR          float32
	clr           color.RGBA
}

type l8FWSpark struct {
	x, y, vx, vy  float64
	life, maxLife int
	size          float32
	clr           color.RGBA
	ring          int // 0=core, 1=outer chrysanthemum, 2=glitter/crackle
	subBurst      bool
	twinklePh     float64
}

type l8Meteor struct {
	x, y, vx, vy, length float64
	life, maxLife        int
	clr                  color.RGBA
}

type l8SkyLantern struct {
	x, y, vy, swayPhase, scale float64
	layer                      int // 0 = far cathedral (0.18x), 1 = midground hills (0.42x)
	life, maxLife              int
	clr                        color.RGBA
}

// l8MidPlant is a painterly botanical vine & wildflower growing out of the midground violin-wood hills (0.42x parallax).
type l8MidPlant struct {
	worldX   float64
	baseY    float64
	maxH     float64
	curve    float64
	growProg float64
	swayPh   float64
	petalClr color.RGBA
	life     int
	maxLife  int
}

// l8FarMote is a glowing twilight firefly/beacon rising from the distant cathedral domes (0.18x parallax).
type l8FarMote struct {
	worldX  float64
	y, vy   float64
	swayPh  float64
	size    float32
	clr     color.RGBA
	life    int
	maxLife int
}

type l8SkyParticleKind int

const (
	l8SkyPartAuroraRibbon l8SkyParticleKind = iota
	l8SkyPartStarStream
	l8SkyPartAmbientMote
	l8SkyPartPrismPetal
)

type l8SkyParticle struct {
	x, y, vx, vy  float64
	waveAmp       float64
	waveFreq      float64
	phase         float64
	life, maxLife int
	size, tailLen float32
	kind          l8SkyParticleKind
	clr           color.RGBA
}

type l8GoatPhase int

const (
	l8GoatApproach l8GoatPhase = iota
	l8GoatWindup
	l8GoatCharge
)

type l8GoatStrategy int

const (
	l8GoatStratClassic l8GoatStrategy = iota // Level 8: classic horizontal lock-on charge
	l8GoatStratSwoop                         // Level 9: enters high, diagonal dive toward Donkey
	l8GoatStratWeave                         // Level 9: sinusoidal weave across Chorus lanes
	l8GoatStratFeint                         // Level 10: locks altitude then snaps vertically mid-windup
	l8GoatStratPincer                        // Level 10: paired high+low pincer with middle corridor
)

type l8FlourishMode int

const (
	l8BreakNone    l8FlourishMode = iota
	l8BreakSoloCut                // Cut strictly to ONE single string instrument (Contrabass, Cello, Violin, or Pizzicato)
	l8BreakDuoCut                 // Cut strictly to TWO chamber string instruments playing together
)

type l8MeasureStyle int

const (
	l8StyleNormal l8MeasureStyle = iota
	l8StyleRising
	l8StyleWaltz
	l8StyleDark
	l8StyleSpiccato
)

func measureStyleLabel(st l8MeasureStyle) string {
	switch st {
	case l8StyleRising:
		return "RISING LIFT"
	case l8StyleWaltz:
		return "WALTZ SWAY"
	case l8StyleDark:
		return "DARK DRAMA"
	case l8StyleSpiccato:
		return "SPICCATO DANCE"
	default:
		return ""
	}
}

func measureStyleLabelForLevel(level int, st l8MeasureStyle) string {
	switch level {
	case 8:
		switch st {
		case l8StyleRising:
			return "SUNRISE SWELL"
		case l8StyleWaltz:
			return "ISLAND SWAY"
		case l8StyleDark:
			return "MONSOON DRIFT"
		case l8StyleSpiccato:
			return "CALYPSO BOUNCE"
		}
	case 9:
		switch st {
		case l8StyleRising:
			return "ORBITAL ASCENT"
		case l8StyleWaltz:
			return "ZERO-G DRIFT"
		case l8StyleDark:
			return "NEBULA PULSE"
		case l8StyleSpiccato:
			return "LASER STACCATO"
		}
	}
	return measureStyleLabel(st)
}

type l8EnsembleTexture int

const (
	l8TexWarmLow    l8EnsembleTexture = iota // Bars 0-3: Cello melody + Pizzicato sparkle, Violin rests/whispers
	l8TexViolinLead                          // Bars 4-7: Fresh lyrical Violin melody + lush lower strings
	l8TexBridge                              // Bars 8-11: B-section Viola/Cello dialogue + Pizzicato pulse, sparse Violin
	l8TexTuttiSwell                          // Bars 12-15: Full 4-voice symphonic counterpoint swell
)

func ensembleTextureLabel(tx l8EnsembleTexture) string {
	switch tx {
	case l8TexWarmLow:
		return "STRINGS: CELLO & PIZZICATO"
	case l8TexViolinLead:
		return "STRINGS: VIOLIN MELODY"
	case l8TexBridge:
		return "STRINGS: B-SECTION BRIDGE"
	default:
		return "STRINGS: FULL ENSEMBLE"
	}
}

type l8GoatCurse int

const (
	l8CurseNone    l8GoatCurse = iota
	l8CurseDetune              // Out of tune: heavy asymmetric per-instrument detune + clinkers
	l8CurseDrag                // Time drag: syrupy turntable slowdown + pitch sag
	l8CurseShatter             // Time warp: elastic slow/fast tempo oscillation + tape flutter
)

type l8EndingState int

const (
	l8EndNone l8EndingState = iota
	l8EndWin
	l8EndCollapse
)

// Distinct melodic Violin contour per movement.
type l8MelodyStep struct {
	beat     float64
	toneIdx  int
	octShift int32
	durTicks int
}

var l8MovementMelodies = [5][8][]l8MelodyStep{
	// I · Prelude (lyrical Beethoven/Chopin-like classical piano singing phrase in Dm)
	{
		{{0.0, 2, 0, 56}, {0.25, 1, 0, 42}, {0.5, 0, 0, 58}, {0.75, 1, 0, 40}},
		{{0.0, 2, 0, 54}, {0.5, 3, 0, 50}, {0.75, 2, 0, 40}},
		{{0.0, 1, 0, 52}, {0.25, 2, 0, 40}, {0.5, 0, 12, 56}, {0.75, 2, 0, 42}},
		{{0.0, 1, 0, 72}, {0.5, 0, 0, 62}},
		{{0.0, 2, 0, 54}, {0.25, 3, 0, 42}, {0.5, 0, 12, 56}, {0.75, 1, 0, 42}},
		{{0.0, 2, 0, 52}, {0.25, 0, 0, 42}, {0.5, 1, 0, 56}},
		{{0.0, 3, 0, 50}, {0.25, 2, 0, 40}, {0.5, 1, 0, 50}, {0.75, 0, 0, 42}},
		{{0.0, 0, 0, 88}, {0.5, 2, 0, 62}},
	},
	// II · Awakening (sweeping romantic rising thirds & sixths in Fm)
	{
		{{0.0, 0, 0, 58}, {0.25, 1, 0, 42}, {0.5, 2, 0, 60}, {0.75, 3, 0, 42}},
		{{0.0, 2, 0, 62}, {0.5, 0, 12, 58}},
		{{0.0, 2, 0, 50}, {0.25, 1, 0, 40}, {0.5, 0, 0, 52}, {0.75, 2, 0, 42}},
		{{0.0, 3, 0, 74}, {0.5, 1, 0, 60}},
		{{0.0, 0, 12, 56}, {0.25, 2, 0, 42}, {0.5, 1, 0, 54}, {0.75, 0, 0, 42}},
		{{0.0, 1, 0, 54}, {0.25, 2, 0, 40}, {0.5, 3, 0, 58}, {0.75, 2, 0, 42}},
		{{0.0, 2, 0, 52}, {0.5, 1, 0, 52}, {0.75, 0, 0, 44}},
		{{0.0, 0, 0, 96}},
	},
	// III · Festival Dance (sparkling Mozart-style bright Bb major concerto dance)
	{
		{{0.0, 0, 0, 38}, {0.25, 1, 0, 32}, {0.5, 2, 0, 40}, {0.75, 1, 0, 32}},
		{{0.0, 2, 0, 44}, {0.25, 3, 0, 32}, {0.5, 0, 12, 48}, {0.75, 2, 0, 34}},
		{{0.0, 1, 0, 38}, {0.25, 2, 0, 32}, {0.5, 3, 0, 44}, {0.75, 1, 0, 32}},
		{{0.0, 2, 0, 48}, {0.5, 1, 0, 44}, {0.75, 0, 0, 34}},
		{{0.0, 0, 12, 40}, {0.25, 2, 0, 32}, {0.5, 1, 0, 40}, {0.75, 0, 0, 32}},
		{{0.0, 2, 0, 44}, {0.25, 3, 0, 34}, {0.5, 0, 12, 48}},
		{{0.0, 1, 0, 38}, {0.25, 2, 0, 32}, {0.5, 3, 0, 42}, {0.75, 2, 0, 32}},
		{{0.0, 0, 0, 82}, {0.5, 2, 0, 56}},
	},
	// IV · Tempest (dramatic Rachmaninoff-like octave piano theme in Dm)
	{
		{{0.0, 2, 12, 42}, {0.25, 1, 0, 34}, {0.5, 0, 0, 42}, {0.75, 2, 0, 34}},
		{{0.0, 3, 0, 46}, {0.25, 2, 0, 34}, {0.5, 1, 0, 42}, {0.75, 0, 0, 34}},
		{{0.0, 2, 0, 42}, {0.25, 3, 0, 34}, {0.5, 2, 12, 48}, {0.75, 0, 12, 36}},
		{{0.0, 1, 0, 52}, {0.5, 3, 0, 48}, {0.75, 2, 0, 36}},
		{{0.0, 0, 12, 42}, {0.25, 2, 0, 34}, {0.5, 1, 0, 42}, {0.75, 0, 0, 34}},
		{{0.0, 2, 0, 44}, {0.25, 1, 0, 34}, {0.5, 3, 0, 46}, {0.75, 2, 0, 34}},
		{{0.0, 1, 0, 42}, {0.25, 2, 0, 34}, {0.5, 3, 0, 44}, {0.75, 1, 0, 34}},
		{{0.0, 3, 0, 74}, {0.5, 0, 12, 58}},
	},
	// V · Grand Finale (triumphant soaring D major piano concerto theme)
	{
		{{0.0, 0, 0, 54}, {0.25, 1, 0, 42}, {0.5, 2, 0, 58}, {0.75, 0, 12, 44}},
		{{0.0, 1, 0, 52}, {0.25, 2, 0, 40}, {0.5, 3, 0, 58}},
		{{0.0, 0, 12, 56}, {0.25, 2, 0, 42}, {0.5, 1, 0, 54}, {0.75, 2, 0, 42}},
		{{0.0, 1, 0, 72}, {0.5, 2, 0, 62}},
		{{0.0, 2, 0, 54}, {0.25, 3, 0, 42}, {0.5, 0, 12, 60}, {0.75, 2, 0, 44}},
		{{0.0, 1, 0, 52}, {0.25, 2, 0, 42}, {0.5, 3, 0, 56}},
		{{0.0, 2, 0, 52}, {0.25, 1, 0, 42}, {0.5, 0, 12, 56}, {0.75, 2, 0, 44}},
		{{0.0, 0, 12, 118}},
	},
}

// Curated Level 8/9/10 prop pools (Nature, Chorus Objects, Solo Relics, Lanterns, Musical Signs)
var (
	l8NaturePool       = []string{"l1_fg_14", "l6_fg_12", "l2_fg_07", "l4_fg_08", "l2_fg_21", "l7_fg_11"}
	l8ChorusObjectPool = []string{"l2_fg_12", "l4_fg_17", "l5_fg_13", "l5_fg_21", "l2_fg_16", "l4_fg_19", "l2_fg_11", "l4_fg_22"}
	l9NaturePool       = []string{"l9_song_dove", "l9_nightingale", "l1_fg_14", "l4_fg_08"}
	l9ObjectPool       = []string{"l9_choir_bell", "l9_tuning_fork", "l9_pipe_organ", "l9_moon_lyre"}
	l8LanternPool      = []string{"l2_fg_11", "l2_fg_18", "l4_fg_22"}
	l9LanternPool      = []string{"l9_choir_bell", "l9_moon_lyre", "l2_fg_18"}
	l10LanternPool     = []string{"l10_crown_clef", "l10_metronome", "l4_fg_22"}
	l8RelicPool        = [l8NumSlots][]string{
		l8SlotBass:   {"l5_fg_21", "l7_fg_03", "l5_fg_13"},
		l8SlotCello:  {"l2_fg_12", "l4_fg_17", "l1_fg_01"},
		l8SlotViolin: {"l2_fiddle_girl", "l6_fiddler", "l7_fg_01"},
		l8SlotPerc:   {"l1_fg_12", "l2_fg_16", "l4_fg_19"},
	}
	l9RelicPool = [l8NumSlots][]string{
		l8SlotBass:   {"l9_pipe_organ", "l5_fg_21", "l9_choir_bell"},
		l8SlotCello:  {"l9_moon_lyre", "l2_fg_12", "l9_tuning_fork"},
		l8SlotViolin: {"l9_song_dove", "l9_nightingale", "l2_fiddle_girl"},
		l8SlotPerc:   {"l9_tuning_fork", "l9_choir_bell", "l1_fg_12"},
	}
	l10RelicPool = [l8NumSlots][]string{
		l8SlotBass:   {"l10_french_horn", "l10_metronome", "l5_fg_21"},
		l8SlotCello:  {"l10_opera_mask", "l10_swan", "l2_fg_12"},
		l8SlotViolin: {"l10_baton", "l10_crown_clef", "l2_fiddle_girl"},
		l8SlotPerc:   {"l10_metronome", "l10_french_horn", "l10_opera_mask"},
	}
	l10RoosterCombos = [][2]byte{
		{'D', 'O'}, {'R', 'E'}, {'M', 'I'}, {'F', 'A'}, {'S', 'O'},
		{'L', 'A'}, {'T', 'I'}, {'G', 'O'}, {'U', 'P'}, {'M', 'A'},
	}
	// Curated collectible letter stickers per level (all verified present with trophy VOs)
	l8StickerPool = []l8StickerDef{
		{"l1_fg_14", false}, {"l2_fg_12", true}, {"l4_fg_08", false}, {"l4_fg_17", true},
		{"l1_fg_12", false}, {"l2_fg_18", true}, {"l4_fg_22", true}, {"l6_fg_12", false},
		{"l1_fg_18", true}, {"l1_fg_22", true}, {"l2_fg_09", true}, {"l2_fg_14", true},
		{"l2_fg_25", true}, {"l4_fg_07", false}, {"l4_fg_23", true},
	}
	l9StickerPool = []l8StickerDef{
		{"l9_choir_bell", true}, {"l9_song_dove", false}, {"l9_tuning_fork", true},
		{"l9_pipe_organ", true}, {"l9_moon_lyre", true}, {"l9_nightingale", false},
		{"l4_fg_09", true}, {"l4_fg_11", true}, {"l4_fg_18", true},
		{"l4_fg_19", true}, {"l4_fg_25", false}, {"l2_fg_15", true}, {"l2_fg_21", false},
	}
	l10StickerPool = []l8StickerDef{
		{"l10_baton", true}, {"l10_french_horn", true}, {"l10_opera_mask", true},
		{"l10_metronome", true}, {"l10_swan", false}, {"l10_crown_clef", true},
		{"l2_fiddle_girl", false}, {"l6_fiddler", false}, {"l5_fg_13", true},
		{"l5_fg_21", true}, {"l2_fg_16", true}, {"l7_fg_11", false},
	}
)

// Level 8 (Sunlit Tropical) syncopated airy Steel Pan melodies in G Major / C Lydian.
var l8TropicalMelodies = [8][]l8MelodyStep{
	{{0.0, 2, 0, 32}, {0.375, 1, 0, 26}, {0.75, 0, 12, 34}},
	{{0.125, 2, 0, 28}, {0.5, 3, 0, 36}, {0.875, 1, 0, 26}},
	{{0.0, 0, 12, 36}, {0.375, 2, 0, 28}, {0.625, 1, 0, 28}},
	{{0.25, 3, 0, 42}, {0.75, 2, 0, 34}},
	{{0.0, 1, 0, 30}, {0.375, 2, 0, 28}, {0.75, 3, 0, 38}},
	{{0.125, 0, 12, 32}, {0.5, 2, 0, 36}},
	{{0.0, 2, 0, 30}, {0.375, 1, 0, 26}, {0.625, 0, 0, 30}, {0.875, 1, 0, 26}},
	{{0.0, 0, 12, 54}, {0.625, 2, 0, 40}},
}

// Level 9 (Cosmic Moog) soaring sustained space-rock Moog Lead phrases in E Dorian.
var l9SpaceRockMelodies = [8][]l8MelodyStep{
	{{0.0, 2, 0, 86}, {0.5, 1, 0, 62}},
	{{0.0, 0, 12, 62}, {0.5, 2, 0, 56}},
	{{0.0, 2, 0, 68}, {0.5, 3, 0, 66}},
	{{0.0, 1, 0, 64}, {0.5, 0, 0, 58}},
	{{0.0, 2, 0, 72}, {0.5, 0, 12, 68}},
	{{0.0, 3, 0, 60}, {0.5, 2, 0, 56}},
	{{0.0, 1, 0, 64}, {0.5, 2, 0, 68}},
	{{0.0, 0, 12, 64}, {0.5, 2, 0, 68}},
}

// Level 8 (Sunlit Tropical) intro cues aligned to the 4 camera zoom steps.
var l8TropicalIntroCues = []l8IntroCue{
	{12, chamber.InstIslandBass, l8SlotBass, 43, 104, 24, false},
	{30, chamber.InstIslandBass, l8SlotBass, 50, 98, 22, false},
	{48, chamber.InstIslandBass, l8SlotBass, 47, 102, 26, false},
	{102, chamber.InstUkulele, l8SlotCello, 62, 92, 22, false},
	{116, chamber.InstUkulele, l8SlotCello, 67, 94, 22, false},
	{132, chamber.InstUkulele, l8SlotCello, 71, 96, 26, false},
	{192, chamber.InstSteelPan, l8SlotViolin, 71, 98, 24, false},
	{212, chamber.InstSteelPan, l8SlotViolin, 74, 102, 24, false},
	{234, chamber.InstSteelPan, l8SlotViolin, 79, 104, 34, false},
	{284, chamber.InstMarimba, l8SlotPerc, 62, 96, 20, false},
	{302, chamber.InstMarimba, l8SlotPerc, 67, 98, 20, false},
	{320, chamber.InstMarimba, l8SlotPerc, 71, 102, 24, false},
}

// Level 9 (Cosmic Moog) intro cues aligned to the 4 camera zoom steps.
var l9MoogIntroCues = []l8IntroCue{
	{12, chamber.InstMoogBass, l8SlotBass, 40, 104, 30, false},
	{36, chamber.InstMoogBass, l8SlotBass, 47, 100, 32, true},
	{102, chamber.InstSpacePad, l8SlotCello, 59, 88, 56, true},
	{122, chamber.InstSpacePad, l8SlotCello, 64, 90, 52, true},
	{192, chamber.InstMoogLead, l8SlotViolin, 67, 96, 28, false},
	{214, chamber.InstMoogLead, l8SlotViolin, 71, 100, 30, true},
	{238, chamber.InstMoogLead, l8SlotViolin, 74, 102, 36, true},
	{284, chamber.InstCosmicArp, l8SlotPerc, 64, 92, 18, false},
	{298, chamber.InstCosmicArp, l8SlotPerc, 67, 92, 18, false},
	{312, chamber.InstCosmicArp, l8SlotPerc, 71, 96, 18, false},
	{326, chamber.InstCosmicArp, l8SlotPerc, 76, 98, 24, false},
}

func (s *level8State) introCues() []l8IntroCue {
	if s != nil {
		switch s.level {
		case 8:
			return l8TropicalIntroCues
		case 9:
			return l9MoogIntroCues
		}
	}
	return l8IntroCues
}

// l8SongNote represents one audio-clock performance event and (when visual=true)
// a living calligraphic note on the 5-line grand staff.
type l8SongNote struct {
	x           float64
	slot        l8VoiceSlot
	inst        chamber.InstrumentID
	midi        int32
	durTicks    int
	vel         int32
	barNum      int
	visual      bool
	isPlayerMel bool
	isChoirMel  bool
	isThorn     bool
	visY        float64
	targetY     float64
	visAlpha    float64
	dying          bool
	played         bool
	skipScrollOnce bool
	audioScheduled bool
	schedMidi      int32
	schedVel       int32
	schedDur       int
	schedSlur      bool
	flash          int
}

// l8BarLine marks measure boundaries and double-bar movement transitions on the staff.
type l8BarLine struct {
	x           float64
	barNum      int
	isDouble    bool
	label       string
	flourish    l8FlourishMode
	soloCut     l8VoiceSlot
	duoCut      l8VoiceSlot
	style       l8MeasureStyle
	texture     l8EnsembleTexture
	chord       chamber.Chord
	passed      bool
	applyRoster bool
	roster      [l8NumSlots]bool
}

// l8Songbird represents one beat-locked choral harmony note inside a measure's melodic phrase.
type l8Songbird struct {
	x, y       float64
	vx         float64
	phase      float64
	flockID    int
	flockSize  int
	forkID     int
	track      int // 0=single/rejoin, 1=high, 2=low
	isLow      bool
	stepIdx    int
	toneIdx    int
	octShift   int32
	midi       int32
	durTicks   int
	spriteName string
	isObject   bool
	caught     bool
	dismissed  bool
	missed     bool
}

// l8SoloRelic is a floating musical object that dynamically solos its string voice & adds to OBJECTS trophies.
type l8SoloRelic struct {
	x, y       float64
	vx         float64
	phase      float64
	slot       l8VoiceSlot
	spriteName string
	choiceID   int
	caught     bool
}

// l8SignActor is a floating wooden musical expression sign that alters the score & adds to SIGNS trophies.
type l8SignActor struct {
	x, y        float64
	vx          float64
	phase       float64
	prop        sceneProp
	mod         l8ModKind
	flourish    l8FlourishMode
	measStyle   l8MeasureStyle
	soloSlot    l8VoiceSlot
	duoSlot     l8VoiceSlot
	hasSoloSlot bool
	choiceID    int
	caught      bool
}

// l8Lantern is a sparse, resonant Golden Lantern ("SWELL") that heals discord and clears curses.
type l8Lantern struct {
	x, y       float64
	vx         float64
	phase      float64
	spriteName string
	caught     bool
}

type l8IntroCue struct {
	elapsed int
	inst    chamber.InstrumentID
	slot    l8VoiceSlot
	midi    int32
	vel     int32
	dur     int
	slurred bool
}

// One idiomatic D-minor solo flourish per chamber instrument, aligned 1-to-1 with the 4 zoom steps.
// Played live only — never recorded into g.l8Composition.Events.
var l8IntroCues = []l8IntroCue{
	// Step 0 (0..89, Donkey): Contrabass
	{10, chamber.InstContrabass, l8SlotBass, 38, 108, 26, false},
	{24, chamber.InstContrabass, l8SlotBass, 45, 104, 24, true},
	{38, chamber.InstContrabass, l8SlotBass, 41, 102, 22, true},
	{50, chamber.InstContrabass, l8SlotBass, 50, 112, 38, true},
	// Step 1 (90..179, Living Score): Cello
	{100, chamber.InstCello, l8SlotCello, 50, 102, 22, false},
	{112, chamber.InstCello, l8SlotCello, 53, 106, 22, true},
	{124, chamber.InstCello, l8SlotCello, 57, 108, 24, true},
	{138, chamber.InstCello, l8SlotCello, 64, 110, 22, true},
	{150, chamber.InstCello, l8SlotCello, 62, 108, 34, true},
	// Step 2 (180..269, Top HUD & Goats): Violin
	{190, chamber.InstViolin, l8SlotViolin, 69, 102, 20, false},
	{202, chamber.InstViolin, l8SlotViolin, 70, 106, 18, true},
	{214, chamber.InstViolin, l8SlotViolin, 74, 110, 22, true},
	{228, chamber.InstViolin, l8SlotViolin, 77, 112, 22, true},
	{242, chamber.InstViolin, l8SlotViolin, 76, 106, 32, true},
	// Step 3 (270..359, Vertical Encore Meter): Pizzicato
	{280, chamber.InstPizzicato, l8SlotPerc, 50, 106, 24, false},
	{290, chamber.InstPizzicato, l8SlotPerc, 57, 108, 24, false},
	{300, chamber.InstPizzicato, l8SlotPerc, 62, 110, 24, false},
	{310, chamber.InstPizzicato, l8SlotPerc, 65, 112, 26, false},
	{320, chamber.InstPizzicato, l8SlotPerc, 69, 114, 26, false},
	{332, chamber.InstPizzicato, l8SlotPerc, 74, 116, 34, false},
}

// l8FlourishNote schedules an arpeggiated bloom or delay echo over successive frames.
type l8FlourishNote struct {
	delay        int
	inst         chamber.InstrumentID
	midi         int32
	vel          int32
	durTicks     int
	slurred      bool
	slot         l8VoiceSlot
	isEcho       bool
	recordInSong bool
}

type l8ImpactRing struct {
	x, y    float64
	maxR    float32
	life    int
	maxLife int
	clr     color.RGBA
}

type l8Popup struct {
	x, y, vy float64
	text     string
	clr      color.RGBA
	life     int
	maxLife  int
}

type l8Sparkle struct {
	x, y    float64
	vx, vy  float64
	life    int
	maxLife int
	size    float32
	clr     color.RGBA
}

type l8TrailDot struct {
	x, y  float64
	alpha float64
	clr   color.RGBA
}

type l8Rooster struct {
	x, y        float64
	vx          float64
	phase       float64
	caught      bool
	combo       [2]byte
	comboHit    int
	tapCount    int
	lastTapTick int
	inRange     bool
}

type l8Orb struct {
	x, y     float64
	vx       float64
	kind     l8ModKind
	phase    float64
	choiceID int
	caught   bool
}

// l8EncoreActor is a fast, zippy high-swooping crest unlocking Finale Send-Off Intensity Lv 1..3.
type l8EncoreActor struct {
	x, y       float64
	baseY      float64
	vx         float64
	phase      float64
	phaseSpeed float64
	ampY       float64
	zipTimer   int
	burstTicks int
	zipsLeft   int
	tierNum    int // 1..3 escalating difficulty & visual tier
	caught     bool
	trailX     [10]float64
	trailY     [10]float64
	trailLen   int
}

type l8GoatActor struct {
	x, y         float64
	vx           float64
	active       bool
	triggered    bool
	vaulted      bool
	rot          float64
	scale        float64
	recoilTicks  int
	phase        l8GoatPhase
	phaseTimer   int
	targetY      float64
	chargeVX     float64
	aimY         float64
	strategy     l8GoatStrategy
	diveVY       float64
	wavePhase    float64
	waveBaseY    float64
	feintDone    bool
	feintTargetY float64
}

const (
	l8ChorusMagnetTarget   = 12      // 3 full 4-note chorus phrases in a row
	l8ChorusMagnetDurTicks = 15 * 60 // 15s Rooster & Visual Sky Magnet
)

type level8State struct {
	level             int // 8 (Pure Strings 60s), 9 (Choral Heights 60s), 10 (5-Movement Symphony 150s)
	ticks             int
	totalTicks        int
	barIndex          int
	barsCompleted     int
	naturalEndBars    int
	naturalEndSpawned bool
	movement          int // 0..4 (I Prelude -> V Grand Finale)
	movementBars      int
	scrollX           float64
	scrollVX          float64

	// Level 10 queued instrumentation roster (applies in 2 measures or on Movement Rooster)
	playingVoices     [l8NumSlots]bool
	queuedVoices      [l8NumSlots]bool
	hasQueuedRoster   bool
	queuedBarsLeft    int
	queuedBannerFlash int
	roosterComboCycle int

	// Fixed 4-instrument stage spotlight & player-triggered solo/duo cuts
	spotlight         l8VoiceSlot
	lastStringSpot    l8VoiceSlot
	flourishMode      l8FlourishMode
	soloCutSlot       l8VoiceSlot
	duoCutSlot        l8VoiceSlot
	schedFlourishMode l8FlourishMode
	schedFlourishBars int
	schedSoloCutSlot  l8VoiceSlot
	schedDuoCutSlot   l8VoiceSlot
	activeStyle       l8MeasureStyle
	schedStyle        l8MeasureStyle
	schedStyleBars    int
	activeTexture     l8EnsembleTexture
	walkChorusShown   bool
	walkGoatShown     bool
	walkSignShown     bool
	walkChoiceShown   bool
	walkEncoreShown   bool
	flourishCycle     int
	barsSinceFlourish int
	lastSpawnTick     int
	timeWarpMult      float64
	slotPulse         [l8NumSlots]float64

	// Live calligraphic score + barlines + clean interactive sky targets
	songNotes         []l8SongNote
	barLines          []l8BarLine
	birds             []l8Songbird
	relics            []l8SoloRelic
	signs             []l8SignActor
	nextFlockID       int
	activeFlockID     int
	flockCaught       int
	chorusModeCycle   int
	nextForkID        int
	chorusCombo       int
	chorusMagnetTicks int
	chorusMagnetFlash int
	relicCycle        int
	signCycle         int
	lanternCycle      int
	orbCycle          int
	nextChoiceID      int
	choiceCycle       int
	birdRunBars       int
	birdRestBars      int
	playingChord      chamber.Chord
	lanterns          []l8Lantern
	roosters             []l8Rooster
	roostersSpawned      int
	bonusRoostersSpawned int
	finishedFullSymphony bool
	orbs                 []l8Orb
	encores           []l8EncoreActor
	nextEncoreTick    int
	encoreSpawned     int
	finaleTier        int
	encoreMeterFill   float64 // damped spring 0..1 visual fill toward finaleTier/3
	encoreMeterVel    float64
	encoreMeterFlash  int // golden surge halo ticks on Crest catch
	winDurTicks       int
	goats             []l8GoatActor
	goatSpawnCycle    int
	goatHitFlash      int
	flourish          []l8FlourishNote

	// Localized impact FX (soft rings, popups, sparkles, delicate vignette flash)
	rings         []l8ImpactRing
	popups        []l8Popup
	sparkles      []l8Sparkle
	hitFlashTicks int
	hitFlashClr   color.RGBA

	// Interactive background sky spectacles (pure visual wonder, zero music disruption)
	skyTriggers      []l8SkyTrigger
	nextSkyTick      int
	skyCycle         int
	fireworks        []l8Firework
	fwSparks         []l8FWSpark
	fwFlashes        []l8FWFlash
	auroraTicks      int
	meteorTicks      int
	sunbeamTicks     int
	lagoonTicks      int
	pulsarTicks      int
	meteors          []l8Meteor
	petals           []l8Petal
	pulsars          []l8PulsarRing
	skyLanterns      []l8SkyLantern
	midPlants        []l8MidPlant
	farMotes         []l8FarMote
	skyParticles     []l8SkyParticle
	letterStickers   []l8LetterSticker
	nextStickerTick  int
	stickerCycle     int
	celebrateTicks   int
	meteorSoundCount int

	// Modifiers, Choral dominance, Goat curses/discord, disciplined jumping, and theatrical endings
	modKind               l8ModKind
	modTicks              int
	choirSurgeTicks       int
	goatCurse             l8GoatCurse
	curseTicks            int
	curseCycle            int
	swirlyEyes            bool
	discord               float64 // 0.0=in tune, 1.0=collapsed into chaos
	jumpStrain            float64 // 0.0=pure, >0.35 quirky flutter from empty-sky spam
	keyShift              int32
	goatBumpTicks         int
	nextGoatTick          int
	nextRoostTick         int
	nextOrbTick           int
	nextLanternTick       int
	nextBirdTick          int
	nextRelicTick         int
	nextSignTick          int
	nextBarX              float64
	l10NextJoinBar        int
	l10JoinOffers         int
	preIntroTicks         int
	preIntroVoiced        bool
	introTicks            int
	introElapsed          int
	ending                l8EndingState
	endingTicks           int
	winFired              bool
	winCodaStage          int
	finalStretchAnnounced bool
	lastStabTick          int

	// Donkey soaring conductor physics (animated run / jump / oops)
	donkeyY         float64
	donkeyVY        float64
	donkeyHolding   bool
	donkeyWasHeld   bool
	touchGuiding    bool
	touchTargetY    float64
	touchLastY      float64
	touchDriftY     float64
	touchGuideID    ebiten.TouchID
	hasTouchGuideID bool
	donkeyTrail     [12]l8TrailDot
	donkeyTrailI    int

	// Subtle hover highlight over clickable floating targets
	hoverX     float64
	hoverY     float64
	hoverValid bool

	// Transient feedback banners & Trophy Dance pulse
	banner       string
	bannerTick   int
	lastPulseVel float64
	mobile       bool
}

func (s *level8State) hasChorus() bool {
	return s != nil && s.level == 9
}

func (s *level8State) hasMovements() bool {
	return s != nil && s.level == 10
}

func (s *level8State) usesQueuedInstrumentation() bool {
	return s != nil && s.level == 10
}

func (s *level8State) hasNaturalSongEnd() bool {
	return s != nil && (s.level == 8 || s.level == 9)
}

func newComposerState(level int, mobile bool) *level8State {
	if level < 8 || level > 10 {
		level = 8
	}
	s := &level8State{
		level:          level,
		mobile:         mobile,
		spotlight:      l8SlotViolin,
		lastStringSpot: l8SlotViolin,
		timeWarpMult:   1.0,
		playingVoices:  [l8NumSlots]bool{true, true, true, true},
		lastSpawnTick:  -240,
		nextBarX:       l8PlayheadX + 120,
	}
	switch level {
	case 9: // Level 9: Cosmic Moog (Space Rock) + SF2 Choir Chaining, 60s
		s.totalTicks = l8ShortDurTicks
		s.movement = 1
		s.naturalEndBars = 26
		s.scrollVX = -194
		s.playingChord = chamber.SpaceRockChords(0)[0]
		s.birdRunBars = 0
		s.birdRestBars = 2 // Chorus debuts on Bar 3 inside 60s Cosmic Moog
		s.nextBirdTick = int(1.0 * 60)
		s.nextGoatTick = 11 * 60
		s.nextLanternTick = 14 * 60
		s.nextSignTick = 18 * 60
		s.nextRelicTick = 24 * 60
		s.nextRoostTick = 999999
		s.nextOrbTick = 26 * 60
		s.nextEncoreTick = 18 * 60
		s.nextSkyTick = 12 * 60
		s.nextStickerTick = 60
	case 10: // Level 10: Grand Symphony (5-Movement Chamber Strings, 150s)
		s.totalTicks = l10FullDurTicks
		s.movement = 0
		s.naturalEndBars = 0
		s.playingVoices = [l8NumSlots]bool{false, false, false, false} // Silent until player picks 1 of 4 opening voices!
		s.l10NextJoinBar = 2
		s.l10JoinOffers = 0
		s.scrollVX = -chamber.Movement(0).ScrollSpeed
		s.playingChord = chamber.Movement(0).Chords[0]
		s.birdRunBars = 0
		s.birdRestBars = 999999 // ZERO chorus in Level 10
		s.nextBirdTick = 999999
		s.nextGoatTick = 16 * 60
		s.nextLanternTick = 22 * 60
		s.nextSignTick = 22 * 60
		s.nextRelicTick = 26 * 60
		s.nextRoostTick = 28 * 60
		s.nextOrbTick = 38 * 60
		s.nextEncoreTick = 40 * 60
		s.nextSkyTick = 16 * 60
		s.nextStickerTick = 3 * 60
	default: // Level 8: Sunlit Tropical, 60s, no chorus, no 5 movements
		s.totalTicks = l8ShortDurTicks
		s.movement = 0
		s.naturalEndBars = 24
		s.scrollVX = -184
		s.playingChord = chamber.TropicalChords(0)[0]
		s.birdRunBars = 0
		s.birdRestBars = 999999 // ZERO chorus in Level 8
		s.nextBirdTick = 999999
		s.nextGoatTick = 10 * 60
		s.nextLanternTick = 14 * 60
		s.nextSignTick = 16 * 60
		s.nextRelicTick = 22 * 60
		s.nextRoostTick = 999999
		s.nextOrbTick = 26 * 60
		s.nextEncoreTick = 18 * 60
		s.nextSkyTick = 12 * 60
		s.nextStickerTick = 60
	}
	for i := 0; i < 3; i++ {
		s.spawnMovementBar()
	}
	if level == 10 {
		s.spawnL10OpeningWall()
		s.setBanner("PICK 1 OF 4 INSTRUMENTS TO START THE SYMPHONY!")
	}
	return s
}

func newLevel8State(mobile bool) *level8State {
	return newComposerState(8, mobile)
}

func (s *level8State) donkeyX() float64 {
	if s != nil && s.mobile {
		return l8MobileDonkeyX
	}
	return l8PlayheadX
}

func (s *level8State) currentMovement() chamber.MovementSpec {
	return chamber.Movement(s.movement)
}

func (s *level8State) levelScrollSpeed() float64 {
	if s != nil {
		switch s.level {
		case 8:
			return 184
		case 9:
			return 194
		}
	}
	return s.currentMovement().ScrollSpeed
}

func (s *level8State) currentChord() chamber.Chord {
	if s.playingChord.Name != "" {
		return s.playingChord
	}
	if s != nil {
		switch s.level {
		case 8:
			return chamber.TropicalChords(0)[0]
		case 9:
			return chamber.SpaceRockChords(0)[0]
		}
	}
	return s.currentMovement().Chords[0]
}

// medallionLayout computes centered horizontal centers along the walnut stage floor for 4 fixed voices.
func (s *level8State) medallionLayout() (xs []float64, cy float64, r float64) {
	r = 36.0
	gap := 56.0
	step := r*2 + gap
	totalW := float64(l8NumSlots)*r*2 + float64(l8NumSlots-1)*gap
	xStart := (worldW-totalW)/2 + r
	xs = make([]float64, l8NumSlots)
	for i := range xs {
		xs[i] = xStart + float64(i)*step
	}
	return xs, 654.0, r
}

func (s *level8State) setBanner(msg string) {
	s.banner = msg
	s.bannerTick = 220
}

func (s *level8State) queueFlourish(delay int, inst chamber.InstrumentID, midi, vel int32, durTicks int, slurred bool, slot l8VoiceSlot) {
	s.flourish = append(s.flourish, l8FlourishNote{
		delay: delay, inst: inst, midi: midi, vel: vel, durTicks: durTicks, slurred: slurred, slot: slot,
	})
}

func (s *level8State) queueSongFlourish(delay int, inst chamber.InstrumentID, midi, vel int32, durTicks int, slurred bool, slot l8VoiceSlot) {
	s.flourish = append(s.flourish, l8FlourishNote{
		delay: delay, inst: inst, midi: midi, vel: vel, durTicks: durTicks, slurred: slurred, slot: slot, recordInSong: true,
	})
}

func (s *level8State) queueEchoPair(inst chamber.InstrumentID, midi, vel int32, durTicks int, slurred bool, slot l8VoiceSlot, record bool) {
	v1 := vel - 24
	if v1 < 42 {
		v1 = 42
	}
	v2 := vel - 42
	if v2 < 34 {
		v2 = 34
	}
	s.flourish = append(s.flourish,
		l8FlourishNote{delay: 16, inst: inst, midi: midi, vel: v1, durTicks: durTicks + 12, slurred: slurred, slot: slot, isEcho: true, recordInSong: record},
		l8FlourishNote{delay: 32, inst: inst, midi: midi, vel: v2, durTicks: durTicks + 18, slurred: slurred, slot: slot, isEcho: true, recordInSong: record},
	)
}

func (s *level8State) queueShimmerCascade(midi, vel int32, slot l8VoiceSlot, record bool) {
	v1 := vel - 18
	if v1 < 54 {
		v1 = 54
	}
	v2 := vel - 24
	if v2 < 50 {
		v2 = 50
	}
	v3 := vel - 30
	if v3 < 46 {
		v3 = 46
	}
	s.flourish = append(s.flourish,
		l8FlourishNote{delay: 10, inst: chamber.InstHarp, midi: pitchInRange(midi+12, 60, 84), vel: v1, durTicks: 56, slurred: false, slot: l8SlotPerc, isEcho: true, recordInSong: record},
		l8FlourishNote{delay: 20, inst: chamber.InstViolin, midi: pitchInRange(midi+7, 64, 81), vel: v2, durTicks: 72, slurred: true, slot: slot, isEcho: true, recordInSong: record},
		l8FlourishNote{delay: 32, inst: chamber.InstHarp, midi: pitchInRange(midi+7, 58, 84), vel: v3, durTicks: 64, slurred: false, slot: l8SlotPerc, isEcho: true, recordInSong: record},
	)
}

func (s *level8State) queueTremoloWave(midi, _ int32, chd chamber.Chord, shift int32, slot l8VoiceSlot, record bool) {
	top := pitchInRange(midi+7, 62, 81)
	if midi < 55 {
		top = pitchInRange(chd.Tones[2]+shift, 64, 81)
	}
	s.flourish = append(s.flourish,
		l8FlourishNote{delay: 7, inst: chamber.InstViolin, midi: pitchInRange(midi, 57, 81), vel: 76, durTicks: 20, slurred: false, slot: slot, isEcho: true, recordInSong: record},
		l8FlourishNote{delay: 14, inst: chamber.InstViolin, midi: top, vel: 86, durTicks: 22, slurred: true, slot: slot, isEcho: true, recordInSong: record},
		l8FlourishNote{delay: 21, inst: chamber.InstPizzicato, midi: pitchInRange(midi+12, 55, 79), vel: 94, durTicks: 26, slurred: false, slot: l8SlotPerc, isEcho: true, recordInSong: record},
	)
}

func (s *level8State) queueHorizonBed(chd chamber.Chord, shift int32, record bool) {
	s.flourish = append(s.flourish,
		l8FlourishNote{delay: 6, inst: chamber.InstCello, midi: pitchInRange(chd.Bass+12+shift, 43, 62), vel: 84, durTicks: 124, slurred: true, slot: l8SlotCello, isEcho: true, recordInSong: record},
		l8FlourishNote{delay: 14, inst: chamber.InstViola, midi: pitchInRange(chd.Bass+19+shift, 55, 71), vel: 78, durTicks: 120, slurred: true, slot: l8SlotCello, isEcho: true, recordInSong: record},
	)
}
