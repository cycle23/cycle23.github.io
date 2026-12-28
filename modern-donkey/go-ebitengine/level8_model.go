package main

import (
	"bytes"
	"fmt"
	"image/color"
	"math"
	"math/rand"
	"strings"
	"time"

	"github.com/sinshu/go-meltysynth/meltysynth"
	"modern-donkey/chamber"
)

const (
	l8PlayheadX      = 200.0
	l8BarPx          = 345.0
	l8BaseDurTicks   = 150 * 60 // 2:30 window to journey through all 5 movements
	l8WinDurTicks    = 300      // 5.0s grand 3-stage symphonic coda landing
	l8ColDurTicks    = 270      // 4.5s Goat discordant collapse fade-out
	l8GoatDiscordStep = 0.30    // Discord added per goat hit and removed per Retune Lantern
	l8FinaleBars     = 16       // bars of Movement V before the Grand Finale coda
	l8PlayerSoloBars = 3        // player-triggered Solo/Duo cuts last 3 bars
	l8LiveBaseGain   = 0.46     // calibrated ~-18 LUFS live gain (~-6.7 dB below WAV export)
	l8TrophyBaseGain = 0.30     // gentler constant Trophy Room replay gain (never ducked during VO)
	l8IntroStepTicks = 90       // 1.5s per camera-zoom spotlight & instrument flourish
	l8IntroZoomTicks = 360      // 4 x 90 spotlight steps
	l8IntroDurTicks  = 504      // 8.4s spotlight intro (4x90) + 3-2-1 beeps (3x48)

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

type l8ModKind int

const (
	l8ModNone l8ModKind = iota
	l8ModEcho      // Velvet Echo: silky 2-tap delay echoes + cathedral sustain
	l8ModKeyShift  // Key Shift +5: bold Perfect Fourth upward modulation
	l8ModHarpRiver // Pizzicato Rush: flowing 8th-note plucked arpeggios
	l8ModShimmer   // Starlight Shimmer: crystalline octave+fifth Harp/Violin sky cascade
	l8ModTremolo   // Sky Tremolo: soaring 3-tap post-rock crescendo pulse over melody
	l8ModHorizon   // Horizon Bloom: vast sustained open-fifth cathedral string drone bed
)

type l8SkyTriggerKind int

const (
	l8SkyFirework l8SkyTriggerKind = iota
	l8SkyAurora
	l8SkyMeteor
	l8SkyLanterns
	l8SkyBloom
)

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

type l8FlourishMode int

const (
	l8BreakNone l8FlourishMode = iota
	l8BreakSoloCut // Cut strictly to ONE single string instrument (Contrabass, Cello, Violin, or Pizzicato)
	l8BreakDuoCut  // Cut strictly to TWO chamber string instruments playing together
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

type l8EnsembleTexture int

const (
	l8TexWarmLow l8EnsembleTexture = iota // Bars 0-3: Cello melody + Pizzicato sparkle, Violin rests/whispers
	l8TexViolinLead                       // Bars 4-7: Fresh lyrical Violin melody + lush lower strings
	l8TexBridge                           // Bars 8-11: B-section Viola/Cello dialogue + Pizzicato pulse, sparse Violin
	l8TexTuttiSwell                       // Bars 12-15: Full 4-voice symphonic counterpoint swell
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
	l8CurseNone l8GoatCurse = iota
	l8CurseDetune  // Out of tune: heavy asymmetric per-instrument detune + clinkers
	l8CurseDrag    // Time drag: syrupy turntable slowdown + pitch sag
	l8CurseShatter // Time warp: elastic slow/fast tempo oscillation + tape flutter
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

// Curated Level 8 prop pools (Nature, Chorus Objects, Solo Relics, Lanterns, Musical Signs)
var (
	l8NaturePool       = []string{"l1_fg_14", "l6_fg_12", "l2_fg_07", "l4_fg_08", "l2_fg_21", "l7_fg_11"}
	l8ChorusObjectPool = []string{"l2_fg_12", "l4_fg_17", "l5_fg_13", "l5_fg_21", "l2_fg_16", "l4_fg_19", "l2_fg_11", "l4_fg_22"}
	l8LanternPool      = []string{"l2_fg_11", "l2_fg_18", "l4_fg_22"}
	l8RelicPool   = [l8NumSlots][]string{
		l8SlotBass:   {"l5_fg_21", "l7_fg_03", "l5_fg_13"},
		l8SlotCello:  {"l2_fg_12", "l4_fg_17", "l1_fg_01"},
		l8SlotViolin: {"l2_fiddle_girl", "l6_fiddler", "l7_fg_01"},
		l8SlotPerc:   {"l1_fg_12", "l2_fg_16", "l4_fg_19"},
	}
)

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
	dying       bool
	played      bool
	flash       int
}

// l8BarLine marks measure boundaries and double-bar movement transitions on the staff.
type l8BarLine struct {
	x        float64
	barNum   int
	isDouble bool
	label    string
	flourish l8FlourishMode
	soloCut  l8VoiceSlot
	duoCut   l8VoiceSlot
	style    l8MeasureStyle
	texture  l8EnsembleTexture
	chord    chamber.Chord
	passed   bool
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
	x, y   float64
	vx     float64
	phase  float64
	caught bool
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
	x, y        float64
	vx          float64
	active      bool
	triggered   bool
	vaulted     bool
	rot         float64
	scale       float64
	recoilTicks int
	phase       l8GoatPhase
	phaseTimer  int
	targetY     float64
	chargeVX    float64
	aimY        float64
}

const (
	l8ChorusMagnetTarget   = 12      // 3 full 4-note chorus phrases in a row
	l8ChorusMagnetDurTicks = 15 * 60 // 15s Rooster & Visual Sky Magnet
)

type level8State struct {
	ticks        int
	totalTicks   int
	barIndex     int
	movement     int // 0..4 (I Prelude -> V Grand Finale)
	movementBars int
	scrollX      float64
	scrollVX     float64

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
	songNotes     []l8SongNote
	barLines      []l8BarLine
	birds         []l8Songbird
	relics        []l8SoloRelic
	signs         []l8SignActor
	nextFlockID     int
	activeFlockID   int
	flockCaught     int
	chorusModeCycle int
	nextForkID      int
	chorusCombo       int
	chorusMagnetTicks int
	chorusMagnetFlash int
	relicCycle    int
	signCycle     int
	lanternCycle  int
	orbCycle      int
	nextChoiceID  int
	choiceCycle   int
	birdRunBars   int
	birdRestBars  int
	playingChord  chamber.Chord
	lanterns      []l8Lantern
	roosters      []l8Rooster
	orbs          []l8Orb
	encores       []l8EncoreActor
	nextEncoreTick int
	encoreSpawned  int
	finaleTier       int
	encoreMeterFill  float64 // damped spring 0..1 visual fill toward finaleTier/3
	encoreMeterVel   float64
	encoreMeterFlash int     // golden surge halo ticks on Crest catch
	winDurTicks      int
	goats          []l8GoatActor
	goatSpawnCycle int
	goatHitFlash   int
	flourish       []l8FlourishNote

	// Localized impact FX (soft rings, popups, sparkles, delicate vignette flash)
	rings         []l8ImpactRing
	popups        []l8Popup
	sparkles      []l8Sparkle
	hitFlashTicks int
	hitFlashClr   color.RGBA

	// Interactive background sky spectacles (pure visual wonder, zero music disruption)
	skyTriggers []l8SkyTrigger
	nextSkyTick int
	skyCycle    int
	fireworks        []l8Firework
	fwSparks         []l8FWSpark
	fwFlashes        []l8FWFlash
	auroraTicks      int
	meteorTicks      int
	meteors          []l8Meteor
	skyLanterns      []l8SkyLantern
	midPlants        []l8MidPlant
	farMotes         []l8FarMote
	skyParticles     []l8SkyParticle
	celebrateTicks   int
	meteorSoundCount int

	// Modifiers, Choral dominance, Goat curses/discord, disciplined jumping, and theatrical endings
	modKind         l8ModKind
	modTicks        int
	choirSurgeTicks int
	goatCurse       l8GoatCurse
	curseTicks      int
	curseCycle      int
	swirlyEyes      bool
	discord         float64 // 0.0=in tune, 1.0=collapsed into chaos
	jumpStrain      float64 // 0.0=pure, >0.35 quirky flutter from empty-sky spam
	keyShift        int32
	goatBumpTicks   int
	nextGoatTick    int
	nextRoostTick   int
	nextOrbTick     int
	nextLanternTick int
	nextBirdTick    int
	nextRelicTick   int
	nextSignTick    int
	nextBarX              float64
	preIntroTicks         int
	preIntroVoiced        bool
	introTicks            int
	ending                l8EndingState
	endingTicks           int
	winFired              bool
	winCodaStage          int
	finalStretchAnnounced bool
	lastStabTick          int

	// Donkey soaring conductor physics (animated run / jump / oops)
	donkeyY       float64
	donkeyVY      float64
	donkeyHolding bool
	donkeyWasHeld bool
	donkeyTrail   [12]l8TrailDot
	donkeyTrailI  int

	// Subtle hover highlight over clickable floating targets
	hoverX     float64
	hoverY     float64
	hoverValid bool

	// Transient feedback banners & Trophy Dance pulse
	banner       string
	bannerTick   int
	lastPulseVel float64
}

func newLevel8State(_ bool) *level8State {
	s := &level8State{
		totalTicks:      l8BaseDurTicks,
		scrollVX:        -chamber.Movement(0).ScrollSpeed,
		spotlight:       l8SlotViolin,
		lastStringSpot:  l8SlotViolin,
		timeWarpMult:    1.0,
		playingChord:    chamber.Movement(0).Chords[0],
		birdRunBars:     0,
		birdRestBars:    5, // Bars 1-5: pure strings alone before Chorus debuts on Bar 6
		nextBirdTick:    int(1.5 * 60),
		nextGoatTick:    22 * 60, // Goat debuts first after Chorus-only opening
		nextLanternTick: 26 * 60, // Healing Lantern follows if cursed/discordant
		nextSignTick:    29 * 60, // Wooden Signs debut
		nextRelicTick:   35 * 60, // Solo Relics & High-vs-Low Choice Forks debut
		nextRoostTick:   38 * 60, // First Movement Rooster (~38s, then +26s each)
		nextOrbTick:     48 * 60, // Modifier Orbs debut (Movement II+)
		nextEncoreTick:  45 * 60, // Hard-to-collect Encore Crests unlock Finale Lv 1..3
		nextSkyTick:     16 * 60, // Interactive visual sky spectacles debut early
		lastSpawnTick:   -240,
		nextBarX:        l8PlayheadX + 120,
	}
	for i := 0; i < 3; i++ {
		s.spawnMovementBar()
	}
	return s
}

func (s *level8State) currentMovement() chamber.MovementSpec {
	return chamber.Movement(s.movement)
}

func (s *level8State) currentChord() chamber.Chord {
	if s.playingChord.Name != "" {
		return s.playingChord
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

var l8FireworkPalette = []color.RGBA{
	{252, 224, 134, 255}, // warm gold
	{244, 152, 168, 255}, // rose-coral
	{146, 232, 238, 255}, // cyan-teal
	{208, 184, 250, 255}, // lavender-ivory
	{122, 236, 178, 255}, // emerald-mint
	{252, 178, 108, 255}, // electric apricot-gold
}

func (s *level8State) launchFireworks(count int) {
	for i := 0; i < count; i++ {
		clr := l8FireworkPalette[(len(s.fireworks)+i+rand.Intn(len(l8FireworkPalette)))%len(l8FireworkPalette)]
		x := 220.0 + rand.Float64()*920.0
		vy := -(350.0 + rand.Float64()*115.0 + float64(i%3)*22.0)
		apex := 92.0 + rand.Float64()*148.0
		s.fireworks = append(s.fireworks, l8Firework{
			x: x, y: 548.0 + float64(i*10), vx: (rand.Float64() - 0.5) * 60.0, vy: vy, apexY: apex, clr: clr,
		})
	}
}

var l8AuroraParticlePalette = []color.RGBA{
	{72, 224, 194, 255},  // luminous emerald
	{156, 128, 242, 255}, // silk violet
	{126, 226, 246, 255}, // aurora cyan
	{242, 204, 126, 255}, // warm gold
}

func (s *level8State) spawnAuroraFlowBurst(count int) {
	for i := 0; i < count; i++ {
		if len(s.skyParticles) >= 140 {
			break
		}
		clr := l8AuroraParticlePalette[(i+rand.Intn(len(l8AuroraParticlePalette)))%len(l8AuroraParticlePalette)]
		life := 120 + rand.Intn(100)
		s.skyParticles = append(s.skyParticles, l8SkyParticle{
			x:       80.0 + rand.Float64()*(worldW-80.0),
			y:       66.0 + rand.Float64()*202.0,
			vx:      -(115.0 + rand.Float64()*110.0),
			vy:      (rand.Float64() - 0.5) * 16.0,
			waveAmp: 18.0 + rand.Float64()*18.0,
			waveFreq: 0.032 + rand.Float64()*0.025,
			phase:   rand.Float64() * 2 * math.Pi,
			life:    life, maxLife: life,
			size:    float32(2.0 + rand.Float64()*2.0),
			tailLen: float32(28.0 + rand.Float64()*28.0),
			kind:    l8SkyPartAuroraRibbon,
			clr:     clr,
		})
	}
}

var l8PlantPalette = []color.RGBA{
	{232, 134, 152, 255}, // rose-coral
	{246, 206, 118, 255}, // warm gold
	{122, 222, 206, 255}, // teal-ivory
	{198, 174, 244, 255}, // lavender-cream
}

func (s *level8State) spawnSkyLanterns(count int) {
	for i := 0; i < count; i++ {
		layer := i % 2 // split evenly between Far Cathedral (0) and Midground Hills (1)
		life := 420 + rand.Intn(180)
		x, y, sc := 180.0+rand.Float64()*1000.0, 475.0+rand.Float64()*85.0, 0.90+rand.Float64()*0.35
		if layer == 0 {
			y = 330.0 + rand.Float64()*120.0
			sc = 0.50 + rand.Float64()*0.28
		}
		s.skyLanterns = append(s.skyLanterns, l8SkyLantern{
			x: x, y: y, vy: -(22.0 + rand.Float64()*20.0),
			swayPhase: rand.Float64() * 2 * math.Pi, scale: sc, layer: layer,
			life: life, maxLife: life,
			clr: color.RGBA{252, uint8(192 + rand.Intn(40)), uint8(116 + rand.Intn(36)), 255},
		})
	}
}

func (s *level8State) spawnMidPlants(count int) {
	for i := 0; i < count; i++ {
		screenX := 220.0 + rand.Float64()*960.0
		life := 540 + rand.Intn(180)
		s.midPlants = append(s.midPlants, l8MidPlant{
			worldX:   s.scrollX*0.42 + screenX,
			baseY:    452.0 + rand.Float64()*94.0,
			maxH:     70.0 + rand.Float64()*66.0,
			curve:    (rand.Float64() - 0.5) * 52.0,
			growProg: 0,
			swayPh:   rand.Float64() * 2 * math.Pi,
			petalClr: l8PlantPalette[(len(s.midPlants)+i+rand.Intn(len(l8PlantPalette)))%len(l8PlantPalette)],
			life:     life,
			maxLife:  life,
		})
	}
}

func (s *level8State) spawnFarMotes(count int, clr color.RGBA) {
	for i := 0; i < count; i++ {
		screenX := 200.0 + rand.Float64()*960.0
		life := 360 + rand.Intn(180)
		s.farMotes = append(s.farMotes, l8FarMote{
			worldX:  s.scrollX*0.18 + screenX,
			y:       240.0 + rand.Float64()*180.0,
			vy:      -(14.0 + rand.Float64()*14.0),
			swayPh:  rand.Float64() * 2 * math.Pi,
			size:    float32(2.2 + rand.Float64()*2.0),
			clr:     clr,
			life:    life,
			maxLife: life,
		})
	}
}

func (s *level8State) updateSkySpectacles() (fwBursts int, spawnedMeteor bool) {
	// Fireworks rockets & weeping-willow bursts
	aliveFW := s.fireworks[:0]
	for i := range s.fireworks {
		fw := &s.fireworks[i]
		if fw.trailLen < len(fw.trailX) {
			fw.trailLen++
		}
		for k := fw.trailLen - 1; k > 0; k-- {
			fw.trailX[k] = fw.trailX[k-1]
			fw.trailY[k] = fw.trailY[k-1]
		}
		fw.trailX[0] = fw.x
		fw.trailY[0] = fw.y
		fw.x += fw.vx * stepSec
		fw.y += fw.vy * stepSec
		fw.vy += 40 * stepSec
		if fw.y <= fw.apexY || fw.vy >= -40 {
			fw.burst = true
			fwBursts++
			s.fwFlashes = append(s.fwFlashes, l8FWFlash{
				x: fw.x, y: fw.y, life: 22, maxLife: 22, maxR: 132, clr: fw.clr,
			})
			if len(s.fwSparks) < 560 {
				compClr := l8FireworkPalette[(rand.Intn(len(l8FireworkPalette)-1)+1)%len(l8FireworkPalette)]
				if compClr == fw.clr {
					compClr = color.RGBA{255, 240, 176, 255}
				}
				// Ring 0: 12 bright warm-ivory core sparks
				for j := 0; j < 12; j++ {
					ang := float64(j)*2*math.Pi/12.0 + (rand.Float64()-0.5)*0.18
					spd := 55.0 + rand.Float64()*57.0
					life := 36 + rand.Intn(17)
					s.fwSparks = append(s.fwSparks, l8FWSpark{
						x: fw.x, y: fw.y,
						vx: math.Cos(ang) * spd, vy: math.Sin(ang)*spd - 12.0,
						life: life, maxLife: life,
						size: float32(3.4 + rand.Float64()*1.2), clr: color.RGBA{255, 248, 224, 255},
						ring: 0, twinklePh: rand.Float64() * 2 * math.Pi,
					})
				}
				// Ring 1: 24 grand outer chrysanthemum/willow sparks
				for j := 0; j < 24; j++ {
					ang := float64(j)*2*math.Pi/24.0 + (rand.Float64()-0.5)*0.14
					spd := 145.0 + rand.Float64()*110.0
					life := 72 + rand.Intn(37)
					s.fwSparks = append(s.fwSparks, l8FWSpark{
						x: fw.x, y: fw.y,
						vx: math.Cos(ang) * spd, vy: math.Sin(ang)*spd - 22.0,
						life: life, maxLife: life,
						size: float32(3.2 + rand.Float64()*1.6), clr: fw.clr,
						ring: 1, twinklePh: rand.Float64() * 2 * math.Pi,
					})
				}
				// Ring 2: 12 complementary twinkling accent sparks (4 trigger secondary crackle sub-bursts)
				for j := 0; j < 12; j++ {
					ang := float64(j)*2*math.Pi/12.0 + 0.26 + (rand.Float64()-0.5)*0.20
					spd := 95.0 + rand.Float64()*85.0
					life := 64 + rand.Intn(33)
					s.fwSparks = append(s.fwSparks, l8FWSpark{
						x: fw.x, y: fw.y,
						vx: math.Cos(ang) * spd, vy: math.Sin(ang)*spd - 16.0,
						life: life, maxLife: life,
						size: float32(2.6 + rand.Float64()*1.4), clr: compClr,
						ring: 2, subBurst: j%3 == 0, twinklePh: rand.Float64() * 2 * math.Pi,
					})
				}
			}
			continue
		}
		aliveFW = append(aliveFW, *fw)
	}
	s.fireworks = aliveFW

	aliveFS := s.fwSparks[:0]
	var subSparks []l8FWSpark
	for i := range s.fwSparks {
		sp := &s.fwSparks[i]
		sp.x += sp.vx * stepSec
		sp.y += sp.vy * stepSec
		sp.vx *= 0.968
		grav := 125.0
		if sp.ring == 1 {
			grav = 148.0
		}
		sp.vy = sp.vy*0.976 + grav*stepSec
		sp.life--
		if sp.subBurst && sp.life == 24 && len(s.fwSparks)+len(subSparks) < 560 {
			sp.subBurst = false
			s.fwFlashes = append(s.fwFlashes, l8FWFlash{
				x: sp.x, y: sp.y, life: 14, maxLife: 14, maxR: 48, clr: color.RGBA{255, 240, 186, 255},
			})
			for k := 0; k < 6; k++ {
				ang := float64(k)*2*math.Pi/6.0 + rand.Float64()*0.3
				spd := 48.0 + rand.Float64()*47.0
				life := 24 + rand.Intn(13)
				subSparks = append(subSparks, l8FWSpark{
					x: sp.x, y: sp.y,
					vx: math.Cos(ang) * spd, vy: math.Sin(ang) * spd,
					life: life, maxLife: life,
					size: float32(2.0 + rand.Float64()*1.0), clr: color.RGBA{255, 242, 186, 255},
					ring: 2, twinklePh: rand.Float64() * 2 * math.Pi,
				})
			}
		}
		if sp.life > 0 {
			aliveFS = append(aliveFS, *sp)
		}
	}
	s.fwSparks = append(aliveFS, subSparks...)

	aliveFl := s.fwFlashes[:0]
	for i := range s.fwFlashes {
		fl := &s.fwFlashes[i]
		fl.life--
		if fl.life > 0 {
			aliveFl = append(aliveFl, *fl)
		}
	}
	s.fwFlashes = aliveFl

	// Stream flowing sky particles driven by aurora, meteors, space-rock modifiers, and gentle baseline motes.
	auroraLive := s.auroraTicks > 0 || (s.modKind == l8ModTremolo && s.modTicks > 0)
	if auroraLive && s.ticks%2 == 0 && len(s.skyParticles) < 140 {
		clr := l8AuroraParticlePalette[rand.Intn(len(l8AuroraParticlePalette))]
		life := 130 + rand.Intn(90)
		s.skyParticles = append(s.skyParticles, l8SkyParticle{
			x: worldW + 24, y: 66.0 + rand.Float64()*202.0,
			vx: -(115.0 + rand.Float64()*110.0), vy: (rand.Float64() - 0.5) * 14.0,
			waveAmp: 18.0 + rand.Float64()*18.0, waveFreq: 0.030 + rand.Float64()*0.025,
			phase: rand.Float64() * 2 * math.Pi, life: life, maxLife: life,
			size: float32(2.0 + rand.Float64()*2.0), tailLen: float32(28.0 + rand.Float64()*28.0),
			kind: l8SkyPartAuroraRibbon, clr: clr,
		})
	}
	starLive := s.meteorTicks > 0 || (s.modKind == l8ModShimmer && s.modTicks > 0)
	if starLive && s.ticks%3 == 0 && len(s.skyParticles) < 140 {
		clr := color.RGBA{204, 238, 252, 255}
		if rand.Intn(3) == 0 {
			clr = color.RGBA{252, 236, 194, 255}
		}
		life := 95 + rand.Intn(65)
		s.skyParticles = append(s.skyParticles, l8SkyParticle{
			x: worldW + 24, y: 40.0 + rand.Float64()*280.0,
			vx: -(175.0 + rand.Float64()*120.0), vy: 16.0 + rand.Float64()*36.0,
			waveAmp: 6.0 + rand.Float64()*8.0, waveFreq: 0.04,
			phase: rand.Float64() * 2 * math.Pi, life: life, maxLife: life,
			size: float32(1.8 + rand.Float64()*1.6), tailLen: float32(22.0 + rand.Float64()*24.0),
			kind: l8SkyPartStarStream, clr: clr,
		})
	}
	if s.modTicks > 0 && s.ticks%4 == 0 && len(s.skyParticles) < 140 {
		var clr color.RGBA
		kind := l8SkyPartPrismPetal
		switch s.modKind {
		case l8ModEcho:
			clr = color.RGBA{164, 196, 246, 255}
			kind = l8SkyPartAmbientMote
		case l8ModHorizon:
			clr = color.RGBA{244, 196, 148, 255}
		case l8ModKeyShift:
			clr = color.RGBA{226, 148, 196, 255}
		case l8ModHarpRiver:
			clr = color.RGBA{112, 224, 198, 255}
		default:
			kind = -1
		}
		if kind >= 0 {
			life := 140 + rand.Intn(80)
			s.skyParticles = append(s.skyParticles, l8SkyParticle{
				x: worldW + 20, y: 78.0 + rand.Float64()*310.0,
				vx: -(68.0 + rand.Float64()*62.0), vy: (rand.Float64() - 0.5) * 18.0,
				waveAmp: 12.0 + rand.Float64()*14.0, waveFreq: 0.028 + rand.Float64()*0.02,
				phase: rand.Float64() * 2 * math.Pi, life: life, maxLife: life,
				size: float32(2.2 + rand.Float64()*2.0), tailLen: 14,
				kind: kind, clr: clr,
			})
		}
	}
	if s.ticks%14 == 0 && len(s.skyParticles) < 140 {
		life := 200 + rand.Intn(100)
		s.skyParticles = append(s.skyParticles, l8SkyParticle{
			x: worldW + 16, y: 70.0 + rand.Float64()*300.0,
			vx: -(48.0 + rand.Float64()*36.0), vy: (rand.Float64() - 0.5) * 10.0,
			waveAmp: 9.0 + rand.Float64()*9.0, waveFreq: 0.022 + rand.Float64()*0.015,
			phase: rand.Float64() * 2 * math.Pi, life: life, maxLife: life,
			size: float32(1.8 + rand.Float64()*1.4), tailLen: 10,
			kind: l8SkyPartAmbientMote, clr: color.RGBA{252, 236, 196, 255},
		})
	}
	aliveSP := s.skyParticles[:0]
	for i := range s.skyParticles {
		p := &s.skyParticles[i]
		p.phase += p.waveFreq
		p.x += p.vx * stepSec
		p.y += (p.vy + math.Cos(p.phase)*p.waveAmp) * stepSec
		p.life--
		if p.life > 0 && p.x > -90 {
			aliveSP = append(aliveSP, *p)
		}
	}
	s.skyParticles = aliveSP

	if s.auroraTicks > 0 {
		s.auroraTicks--
	}

	if s.meteorTicks > 0 {
		s.meteorTicks--
		if s.meteorTicks%14 == 0 {
			spawnedMeteor = true
			life := 38 + rand.Intn(22)
			s.meteors = append(s.meteors, l8Meteor{
				x:      360.0 + rand.Float64()*940.0,
				y:      -20.0 + rand.Float64()*140.0,
				vx:     -(420.0 + rand.Float64()*180.0),
				vy:     185.0 + rand.Float64()*95.0,
				length: 68.0 + rand.Float64()*62.0,
				life:   life, maxLife: life,
				clr: color.RGBA{226, 246, 255, 255},
			})
		}
	}
	aliveM := s.meteors[:0]
	for i := range s.meteors {
		m := &s.meteors[i]
		m.x += m.vx * stepSec
		m.y += m.vy * stepSec
		m.life--
		if m.life > 0 && m.x > -140 && m.y < 520 {
			aliveM = append(aliveM, *m)
		}
	}
	s.meteors = aliveM

	aliveL := s.skyLanterns[:0]
	for i := range s.skyLanterns {
		l := &s.skyLanterns[i]
		l.swayPhase += 0.032
		drift := 0.06
		if l.layer == 1 {
			drift = 0.14
		}
		l.x += (math.Sin(l.swayPhase)*18.0 + s.scrollVX*drift) * stepSec
		l.y += l.vy * stepSec
		l.life--
		if l.life > 0 && l.y > -40 {
			aliveL = append(aliveL, *l)
		}
	}
	s.skyLanterns = aliveL

	alivePl := s.midPlants[:0]
	for i := range s.midPlants {
		p := &s.midPlants[i]
		if p.growProg < 1.0 {
			p.growProg = math.Min(1.0, p.growProg+0.016)
		}
		p.swayPh += 0.04
		p.life--
		sx := p.worldX - s.scrollX*0.42
		if p.life > 0 && sx > -120 {
			alivePl = append(alivePl, *p)
		}
	}
	s.midPlants = alivePl

	aliveFM := s.farMotes[:0]
	for i := range s.farMotes {
		fm := &s.farMotes[i]
		fm.y += fm.vy * stepSec
		fm.swayPh += 0.045
		fm.life--
		if fm.life > 0 && fm.y > -20 {
			aliveFM = append(aliveFM, *fm)
		}
	}
	s.farMotes = aliveFM
	return fwBursts, spawnedMeteor
}

func (g *game) catchSkyTrigger(st *l8SkyTrigger) {
	s := g.l8
	if s == nil || st == nil || st.caught {
		return
	}
	st.caught = true
	sy := st.y + math.Sin(st.phase)*18
	chd := s.currentChord()
	sh := s.keyShift
	g.score += 25
	switch st.kind {
	case l8SkyFirework:
		s.launchFireworks(4)
		if g.sound != nil {
			g.sound.playEvents([]string{"l8_fw_launch"}, 8)
		}
		clr := color.RGBA{252, 214, 128, 255}
		s.emitImpact(st.x, sy, "SKY FIREWORKS!", clr, clr)
	case l8SkyAurora:
		s.auroraTicks = 9 * 60
		s.spawnFarMotes(14, color.RGBA{124, 232, 208, 255})
		s.spawnAuroraFlowBurst(28)
		s.queueFlourish(0, chamber.InstViola, pitchInRange(chd.Tones[0]+sh, 55, 69), 60, 64, true, l8SlotCello)
		s.queueFlourish(14, chamber.InstViolin, pitchInRange(chd.Tones[1]+sh, 64, 78), 64, 64, true, l8SlotViolin)
		s.queueFlourish(28, chamber.InstViolin, pitchInRange(chd.Tones[2]+sh, 67, 81), 66, 68, true, l8SlotViolin)
		clr := color.RGBA{132, 238, 212, 255}
		s.emitImpact(st.x, sy, "AURORA BLOOM!", clr, clr)
	case l8SkyMeteor:
		s.meteorTicks = 8 * 60
		s.spawnFarMotes(10, color.RGBA{182, 228, 252, 255})
		s.queueFlourish(0, chamber.InstHarp, pitchInRange(chd.Tones[2]+sh+12, 72, 84), 64, 42, false, l8SlotPerc)
		s.queueFlourish(6, chamber.InstHarp, pitchInRange(chd.Tones[1]+sh+12, 68, 82), 58, 42, false, l8SlotPerc)
		s.queueFlourish(12, chamber.InstHarp, pitchInRange(chd.Tones[0]+sh+12, 64, 80), 52, 46, false, l8SlotPerc)
		clr := color.RGBA{186, 234, 252, 255}
		s.emitImpact(st.x, sy, "STARFALL!", clr, clr)
	case l8SkyLanterns:
		s.spawnSkyLanterns(14)
		s.spawnFarMotes(10, color.RGBA{250, 212, 138, 255})
		s.queueFlourish(0, chamber.InstCello, pitchInRange(chd.Bass+12+sh, 45, 62), 62, 62, true, l8SlotCello)
		s.queueFlourish(6, chamber.InstHarp, pitchInRange(chd.Tones[2]+sh, 62, 78), 62, 62, false, l8SlotPerc)
		clr := color.RGBA{252, 206, 138, 255}
		s.emitImpact(st.x, sy, "SKY LANTERNS!", clr, clr)
	case l8SkyBloom:
		s.spawnMidPlants(10)
		s.queueFlourish(0, chamber.InstCello, pitchInRange(chd.Tones[0]+sh, 48, 64), 64, 40, true, l8SlotCello)
		s.queueFlourish(8, chamber.InstPizzicato, pitchInRange(chd.Tones[1]+sh, 58, 74), 68, 30, false, l8SlotPerc)
		s.queueFlourish(16, chamber.InstPizzicato, pitchInRange(chd.Tones[2]+sh, 62, 78), 70, 34, false, l8SlotPerc)
		clr := color.RGBA{128, 226, 168, 255}
		s.emitImpact(st.x, sy, "WILD BLOOM!", clr, clr)
	}
	if s.celebrateTicks < 48 {
		s.celebrateTicks = 48
	}
}

func (s *level8State) spawnEncoreCrest(tier int) l8EncoreActor {
	if tier < 1 {
		tier = 1
	} else if tier > 3 {
		tier = 3
	}
	e := l8EncoreActor{
		x:       worldW + 70,
		tierNum: tier,
	}
	switch tier {
	case 1:
		// Tier 1: Brisk Swooper
		e.vx = -295
		e.baseY = 230 + rand.Float64()*70
		e.ampY = 96
		e.phaseSpeed = 0.155
		e.zipsLeft = 1
		e.zipTimer = 65
	case 2:
		// Tier 2: Darting Zig-Zag
		e.vx = -365
		e.baseY = 250 + rand.Float64()*90
		e.ampY = 112
		e.phaseSpeed = 0.190
		e.zipsLeft = 2
		e.zipTimer = 44
	default:
		// Tier 3: Hyper-Zipping Comet
		e.vx = -435
		e.baseY = 270 + rand.Float64()*90
		e.ampY = 128
		e.phaseSpeed = 0.225
		e.zipsLeft = 3
		e.zipTimer = 30
	}
	e.y = e.baseY
	return e
}

func midiToStaffY(midi int32) float64 {
	// Maps orchestral MIDI range 31 (G1 Contrabass) .. 84 (C6 Piano/Harp) smoothly across staff y=492..148
	u := float64(84-midi) / float64(84-31)
	if u < 0 {
		u = 0
	} else if u > 1 {
		u = 1
	}
	y := 148.0 + u*(492.0-148.0)
	if y < 122 {
		y = 122
	} else if y > 514 {
		y = 514
	}
	return y
}

func (s *level8State) nextMeasureX() float64 {
	best := 0.0
	found := false
	for _, bl := range s.barLines {
		if bl.x > l8PlayheadX+48 && (!found || bl.x < best) {
			best = bl.x
			found = true
		}
	}
	if found {
		return best
	}
	return l8PlayheadX + l8BarPx*0.65
}

// rearrangeFromNextMeasure keeps the active in-progress measure untouched,
// dissolves old unplayed notes from the next measure onward, and blooms fresh measures in.
func (s *level8State) rearrangeFromNextMeasure(doubleBar bool, label string) {
	cutX := s.nextMeasureX()
	for i := range s.songNotes {
		nt := &s.songNotes[i]
		if nt.x >= cutX-2 && !nt.played && !nt.dying {
			nt.dying = true
		}
	}
	keptBL := s.barLines[:0]
	for _, bl := range s.barLines {
		if bl.x < cutX-10 {
			keptBL = append(keptBL, bl)
		}
	}
	s.barLines = keptBL
	keptB := s.birds[:0]
	for _, b := range s.birds {
		if !b.caught && b.x < cutX-2 {
			keptB = append(keptB, b)
		}
	}
	s.birds = keptB
	if s.birdRunBars == 0 && s.birdRestBars == 0 {
		s.birdRunBars = 3
	}
	s.nextBarX = cutX
	for i := 0; i < 3; i++ {
		s.spawnMovementBar()
		if i == 0 && doubleBar && len(s.barLines) > 0 {
			for j := len(s.barLines) - 1; j >= 0; j-- {
				if math.Abs(s.barLines[j].x-cutX) < 4 {
					s.barLines[j].isDouble = true
					s.barLines[j].label = label
					break
				}
			}
		}
	}
}

func (s *level8State) transposeQueuedNotes(delta int32) {
	if delta == 0 {
		return
	}
	for i := range s.songNotes {
		nt := &s.songNotes[i]
		if nt.played || nt.dying {
			continue
		}
		info := chamber.Catalog[nt.inst]
		m := nt.midi + delta
		if m < info.MinMidi {
			m = info.MinMidi
		} else if m > info.MaxMidi {
			m = info.MaxMidi
		}
		nt.midi = m
		nt.targetY = midiToStaffY(m)
	}
	chInfo := chamber.Catalog[chamber.InstChoir]
	for i := range s.birds {
		b := &s.birds[i]
		if b.caught || b.midi <= 0 {
			continue
		}
		m := b.midi + delta
		if m < chInfo.MinMidi {
			m = chInfo.MinMidi
		} else if m > chInfo.MaxMidi {
			m = chInfo.MaxMidi
		}
		b.midi = m
		if b.isLow {
			b.y = lowChorusVisualY(m, 0)
		} else {
			b.y = midiToStaffY(m)
		}
	}
}

func (s *level8State) emitSparkles(x, y float64, count int, clr color.RGBA) {
	for i := 0; i < count; i++ {
		ang := rand.Float64() * 2 * math.Pi
		spd := 42 + rand.Float64()*135
		life := 24 + rand.Intn(22)
		s.sparkles = append(s.sparkles, l8Sparkle{
			x: x, y: y, vx: math.Cos(ang) * spd, vy: math.Sin(ang)*spd - 26,
			life: life, maxLife: life, size: float32(2.4 + rand.Float64()*3.0), clr: clr,
		})
	}
}

func (s *level8State) emitImpact(x, y float64, label string, clr, flashClr color.RGBA) {
	s.rings = append(s.rings, l8ImpactRing{
		x: x, y: y, maxR: 104, life: 28, maxLife: 28, clr: clr,
	})
	if label != "" {
		s.popups = append(s.popups, l8Popup{
			x: x, y: y - 24, vy: -48, text: label, clr: clr, life: 68, maxLife: 68,
		})
	}
	s.emitSparkles(x, y, 20, clr)
	s.hitFlashTicks = 14
	s.hitFlashClr = flashClr
}

func (s *level8State) hasTargetNearby() bool {
	inZone := func(x float64) bool {
		return x >= l8PlayheadX-40 && x <= l8PlayheadX+320
	}
	for _, r := range s.roosters {
		if !r.caught && inZone(r.x) {
			return true
		}
	}
	for _, o := range s.orbs {
		if !o.caught && inZone(o.x) {
			return true
		}
	}
	for _, e := range s.encores {
		if !e.caught && inZone(e.x) {
			return true
		}
	}
	for _, l := range s.lanterns {
		if !l.caught && inZone(l.x) {
			return true
		}
	}
	for _, b := range s.birds {
		if !b.caught && inZone(b.x) {
			return true
		}
	}
	for _, rel := range s.relics {
		if !rel.caught && inZone(rel.x) {
			return true
		}
	}
	for _, sg := range s.signs {
		if !sg.caught && inZone(sg.x) {
			return true
		}
	}
	for _, gt := range s.goats {
		if gt.active && !gt.vaulted && inZone(gt.x) {
			return true
		}
	}
	return false
}

func (s *level8State) rightmostGoatX() float64 {
	best := -9999.0
	for _, gt := range s.goats {
		if gt.active && !gt.vaulted && !gt.triggered && gt.x > best {
			best = gt.x
		}
	}
	return best
}

func pitchInRange(pc, lo, hi int32) int32 {
	best := lo
	bestDist := int32(99)
	mid := (lo + hi) / 2
	for m := lo; m <= hi; m++ {
		if ((m%12)+12)%12 == ((pc%12)+12)%12 {
			d := m - mid
			if d < 0 {
				d = -d
			}
			if d < bestDist {
				bestDist = d
				best = m
			}
		}
	}
	return best
}

func (s *level8State) addSongNote(slot l8VoiceSlot, inst chamber.InstrumentID, x float64, midi int32, durTicks int, vel int32) {
	s.addSongNoteEx(slot, inst, x, midi, durTicks, vel, false, false, false)
}

func (s *level8State) addSongNoteEx(slot l8VoiceSlot, inst chamber.InstrumentID, x float64, midi int32, durTicks int, vel int32, visual, isPlayerMel, isThorn bool) {
	info := chamber.Catalog[inst]
	if midi < info.MinMidi {
		midi = info.MinMidi
	} else if midi > info.MaxMidi {
		midi = info.MaxMidi
	}
	ty := midiToStaffY(midi)
	alpha := 1.0
	if visual {
		alpha = 0.0 // blooms smoothly onto the staff!
	}
	s.songNotes = append(s.songNotes, l8SongNote{
		x: x, slot: slot, inst: inst, midi: midi, durTicks: durTicks, vel: vel,
		barNum: s.barIndex, visual: visual, isPlayerMel: isPlayerMel, isThorn: isThorn,
		visY: ty, targetY: ty, visAlpha: alpha,
	})
}

func (s *level8State) applyLiveMix(ens *chamber.Ensemble) {
	if ens == nil {
		return
	}
	// Pure strings base ensemble (warmly balanced); Choir strictly for Donkey hits; Piano & Timpani strictly for Goat intrusions.
	bassV, celloV, violaV, violinV, pizzV := int32(98), int32(100), int32(94), int32(100), int32(100)
	choirV, pianoV, timpV := int32(124), int32(118), int32(118)
	switch s.spotlight {
	case l8SlotBass:
		bassV = 126
		celloV, violaV, violinV = 82, 76, 86
	case l8SlotCello:
		celloV = 126
		violaV = 112
		bassV, violinV = 80, 84
	case l8SlotViolin:
		violinV = 126
		bassV, celloV, violaV = 82, 82, 76
	case l8SlotPerc:
		pizzV = 126
		bassV, celloV, violaV, violinV = 84, 84, 80, 88
	}
	if s.flourishMode == l8BreakSoloCut || s.flourishMode == l8BreakDuoCut {
		// Keep non-solo voices at a soft floor (48) so sustaining accompaniment tails finish
		// naturally and never abruptly slam to 0 mid-bar; solo bars emit only solo/duo notes.
		bassV, celloV, violaV, violinV, pizzV = 48, 48, 48, 48, 48
		boost := func(slot l8VoiceSlot) {
			switch slot {
			case l8SlotBass:
				bassV = 127
			case l8SlotCello:
				celloV = 127
			case l8SlotPerc:
				pizzV = 127
			default:
				violinV = 127
			}
		}
		boost(s.soloCutSlot)
		if s.flourishMode == l8BreakDuoCut {
			boost(s.duoCutSlot)
		}
	}
	if s.choirSurgeTicks > 0 {
		// Choir sits naturally above strings (Gain 6.4 + formant EQ); never trim or duck the ensemble.
		choirV = 127
	}
	ens.SetVolume(chamber.InstContrabass, bassV)
	ens.SetVolume(chamber.InstCello, celloV)
	ens.SetVolume(chamber.InstViola, violaV)
	ens.SetVolume(chamber.InstViolin, violinV)
	ens.SetVolume(chamber.InstPizzicato, pizzV)
	ens.SetVolume(chamber.InstChoir, choirV)
	ens.SetVolume(chamber.InstPiano, pianoV)
	ens.SetVolume(chamber.InstTimpani, timpV)
}

func (s *level8State) activeNonBirdGroups() int {
	n := len(s.lanterns) + len(s.roosters)
	seenChoice := map[int]bool{}
	countChoice := func(cid int) {
		if cid > 0 {
			if seenChoice[cid] {
				return
			}
			seenChoice[cid] = true
		}
		n++
	}
	for _, r := range s.relics {
		if !r.caught {
			countChoice(r.choiceID)
		}
	}
	for _, sg := range s.signs {
		if !sg.caught {
			countChoice(sg.choiceID)
		}
	}
	for _, o := range s.orbs {
		if !o.caught {
			countChoice(o.choiceID)
		}
	}
	return n
}

func (s *level8State) rightmostBirdX() float64 {
	best := -9999.0
	for _, b := range s.birds {
		if !b.caught && b.x > best {
			best = b.x
		}
	}
	return best
}

func (s *level8State) activeSkyGroups() int {
	n := s.activeNonBirdGroups()
	if len(s.birds) > 0 {
		n++
	}
	return n
}

func (s *level8State) dismissChoiceSiblings(choiceID int) {
	if choiceID <= 0 {
		return
	}
	fade := color.RGBA{200, 192, 174, 255}
	for i := range s.relics {
		r := &s.relics[i]
		if !r.caught && r.choiceID == choiceID {
			r.caught = true
			s.emitSparkles(r.x, r.y+math.Sin(r.phase)*18, 8, fade)
		}
	}
	for i := range s.signs {
		sg := &s.signs[i]
		if !sg.caught && sg.choiceID == choiceID {
			sg.caught = true
			s.emitSparkles(sg.x, sg.y+math.Sin(sg.phase)*16, 8, fade)
		}
	}
	for i := range s.orbs {
		o := &s.orbs[i]
		if !o.caught && o.choiceID == choiceID {
			o.caught = true
			s.emitSparkles(o.x, o.y+math.Sin(o.phase)*22, 8, fade)
		}
	}
}

func (s *level8State) makeChoiceRelic(slot l8VoiceSlot, x, y, vx float64, cid int) l8SoloRelic {
	pool := l8RelicPool[slot]
	sp := pool[s.relicCycle%len(pool)]
	s.relicCycle++
	return l8SoloRelic{x: x, y: y, vx: vx, slot: slot, spriteName: sp, choiceID: cid}
}

func (s *level8State) makeChoiceSign(idx int, x, y, vx float64, cid int) l8SignActor {
	var txt string
	var mod l8ModKind
	var fl l8FlourishMode
	var slot l8VoiceSlot
	hasSlot := false
	switch idx % 7 {
	case 0:
		txt, mod = "VELVET ECHO", l8ModEcho
	case 1:
		txt, mod = "KEY SHIFT +5", l8ModKeyShift
	case 2:
		txt, mod = "PIZZICATO RUSH", l8ModHarpRiver
	case 3:
		txt, fl, slot, hasSlot = "SOLO VIOLIN", l8BreakSoloCut, l8SlotViolin, true
	case 4:
		txt, fl, slot, hasSlot = "SOLO CELLO", l8BreakSoloCut, l8SlotCello, true
	case 5:
		txt, fl, slot, hasSlot = "SOLO BASS", l8BreakSoloCut, l8SlotBass, true
	default:
		txt, fl = "SOLO CUT", l8BreakSoloCut
	}
	prop := sceneProp{kind: propSign, text: txt, styleIdx: idx % 4, fontIdx: idx % 4, fromL8: true}
	return l8SignActor{x: x, y: y, vx: vx, prop: prop, mod: mod, flourish: fl, soloSlot: slot, hasSoloSlot: hasSlot, choiceID: cid}
}

func (s *level8State) makeMeasureStyleSign(st l8MeasureStyle, x, y, vx float64, cid int) l8SignActor {
	styleIdx := int(st) % 4
	prop := sceneProp{kind: propSign, text: measureStyleLabel(st), styleIdx: styleIdx, fontIdx: styleIdx, fromL8: true}
	return l8SignActor{x: x, y: y, vx: vx, prop: prop, measStyle: st, choiceID: cid}
}

func (s *level8State) makeDuoSign(slotA, slotB l8VoiceSlot, txt string, styleIdx int, x, y, vx float64, cid int) l8SignActor {
	prop := sceneProp{kind: propSign, text: txt, styleIdx: styleIdx % 4, fontIdx: styleIdx % 4, fromL8: true}
	return l8SignActor{
		x: x, y: y, vx: vx, prop: prop,
		flourish: l8BreakDuoCut, soloSlot: slotA, duoSlot: slotB, hasSoloSlot: true, choiceID: cid,
	}
}

func (s *level8State) spawnHighLowChoice() {
	if !s.walkChoiceShown {
		s.walkChoiceShown = true
		s.setBanner("HIGH vs LOW CHOICE! Pick top, bottom, or fly the middle to skip")
	}
	s.nextChoiceID++
	cid := s.nextChoiceID
	vx := -148.0
	x := worldW + 70.0
	highY := 144.0
	lowY := 492.0
	c := s.choiceCycle
	s.choiceCycle++

	highSlots := [2]l8VoiceSlot{l8SlotViolin, l8SlotPerc}
	lowSlots := [2]l8VoiceSlot{l8SlotBass, l8SlotCello}
	switch c % 5 {
	case 0:
		// Next-Measure choice: Rising Lift vs. Dark Drama.
		s.signs = append(s.signs,
			s.makeMeasureStyleSign(l8StyleRising, x, highY, vx, cid),
			s.makeMeasureStyleSign(l8StyleDark, x, lowY, vx, cid),
		)
	case 1:
		// Duo vs. Duo chamber strings choice.
		s.signs = append(s.signs,
			s.makeDuoSign(l8SlotViolin, l8SlotCello, "VIOLIN CELLO DUO", 1, x, highY, vx, cid),
			s.makeDuoSign(l8SlotBass, l8SlotPerc, "BASS PIZZ DUO", 2, x, lowY, vx, cid),
		)
	case 2:
		// Solo vs. Solo: pick High string or Low string.
		hs := highSlots[(c/5)%2]
		ls := lowSlots[(c/5)%2]
		s.relics = append(s.relics,
			s.makeChoiceRelic(hs, x, highY, vx, cid),
			s.makeChoiceRelic(ls, x, lowY, vx, cid),
		)
	case 3:
		// Next-Measure choice: Spiccato Dance vs. Waltz Sway.
		s.signs = append(s.signs,
			s.makeMeasureStyleSign(l8StyleSpiccato, x, highY, vx, cid),
			s.makeMeasureStyleSign(l8StyleWaltz, x, lowY, vx, cid),
		)
	default:
		if (c/5)%2 == 0 {
			// Alternate Duo vs. Duo choice.
			s.signs = append(s.signs,
				s.makeDuoSign(l8SlotViolin, l8SlotPerc, "VIOLIN PIZZ DUO", 0, x, highY, vx, cid),
				s.makeDuoSign(l8SlotCello, l8SlotBass, "CELLO BASS DUO", 3, x, lowY, vx, cid),
			)
		} else {
			ls := lowSlots[(c/5)%2]
			s.signs = append(s.signs, s.makeChoiceSign(c/2, x, highY, vx, cid))
			s.relics = append(s.relics, s.makeChoiceRelic(ls, x, lowY, vx, cid))
		}
	}
}

func (g *game) triggerDuoFlourish(slotA, slotB l8VoiceSlot, bars int, ix, iy float64) {
	s := g.l8
	if s == nil {
		return
	}
	if bars < 1 {
		bars = l8PlayerSoloBars
	}
	if slotA < 0 || slotA >= l8NumSlots {
		slotA = l8SlotViolin
	}
	if slotB < 0 || slotB >= l8NumSlots || slotB == slotA {
		slotB = (slotA + 1) % l8NumSlots
	}
	s.flourishMode = l8BreakDuoCut
	s.schedFlourishMode = l8BreakDuoCut
	s.schedFlourishBars = bars
	s.soloCutSlot = slotA
	s.schedSoloCutSlot = slotA
	s.duoCutSlot = slotB
	s.schedDuoCutSlot = slotB
	s.spotlight = slotA
	s.lastStringSpot = slotA
	s.slotPulse[slotA] = 1.0
	s.slotPulse[slotB] = 1.0
	g.run.l8LeadUsed[slotA] = true
	g.run.l8LeadUsed[slotB] = true
	s.applyLiveMix(g.l8Ensemble)
	s.rearrangeFromNextMeasure(false, "")

	if g.sound != nil {
		g.sound.playEvents([]string{"ping"}, 7)
	}
	pearl := color.RGBA{242, 232, 206, 255}
	lbl := "DUO: " + strings.ToUpper(l8Slots[slotA].name) + " + " + strings.ToUpper(l8Slots[slotB].name)
	s.setBanner(fmt.Sprintf("%s (%d BARS)!", lbl, bars))
	s.emitImpact(ix, iy, lbl, pearl, pearl)

	chd := s.currentChord()
	shift := s.keyShift
	queueSlotCue := func(delay int, slot l8VoiceSlot) {
		switch slot {
		case l8SlotBass:
			s.queueFlourish(delay, chamber.InstContrabass, chd.Bass+shift, 112, 48, false, l8SlotBass)
		case l8SlotCello:
			s.queueFlourish(delay, chamber.InstCello, chd.Cello+shift, 110, 52, true, l8SlotCello)
		case l8SlotPerc:
			s.queueFlourish(delay, chamber.InstPizzicato, pitchInRange(chd.Tones[1]+shift, 58, 74), 112, 26, false, l8SlotPerc)
		default:
			s.queueFlourish(delay, chamber.InstViolin, pitchInRange(chd.Tones[2]+shift, 67, 79), 112, 52, true, l8SlotViolin)
		}
	}
	queueSlotCue(0, slotA)
	queueSlotCue(5, slotB)
}

func (g *game) triggerNextMeasureStyle(style l8MeasureStyle, ix, iy float64) {
	s := g.l8
	if s == nil || style == l8StyleNormal {
		return
	}
	s.schedStyle = style
	s.schedStyleBars = 2
	// Clear any queued solo cut so the full-string measure style lands cleanly.
	s.schedFlourishMode = l8BreakNone
	s.schedFlourishBars = 0
	s.rearrangeFromNextMeasure(false, "")

	lbl := measureStyleLabel(style)
	pearl := color.RGBA{242, 232, 206, 255}
	s.setBanner("NEXT MEASURE: " + lbl + "!")
	s.emitImpact(ix, iy, "NEXT: "+lbl, pearl, pearl)
	if g.sound != nil {
		g.sound.playEvents([]string{"ping"}, 7)
	}
	chd := s.currentChord()
	shift := s.keyShift
	switch style {
	case l8StyleRising:
		s.queueFlourish(0, chamber.InstCello, pitchInRange(chd.Tones[0]+shift, 45, 62), 104, 34, true, l8SlotCello)
		s.queueFlourish(4, chamber.InstViola, pitchInRange(chd.Tones[1]+shift, 55, 69), 106, 36, true, l8SlotCello)
		s.queueFlourish(8, chamber.InstViolin, pitchInRange(chd.Tones[2]+shift, 67, 81), 112, 46, true, l8SlotViolin)
	case l8StyleWaltz:
		s.queueFlourish(0, chamber.InstContrabass, chd.Bass+shift, 108, 42, false, l8SlotBass)
		s.queueFlourish(6, chamber.InstViola, chd.Viola+shift, 96, 28, true, l8SlotCello)
		s.queueFlourish(12, chamber.InstCello, chd.Cello+shift, 96, 28, true, l8SlotCello)
	case l8StyleDark:
		s.queueFlourish(0, chamber.InstContrabass, chd.Bass+shift, 114, 56, false, l8SlotBass)
		s.queueFlourish(4, chamber.InstCello, chd.Cello+shift, 110, 52, true, l8SlotCello)
	case l8StyleSpiccato:
		s.queueFlourish(0, chamber.InstPizzicato, pitchInRange(chd.Tones[0]+shift, 58, 72), 108, 22, false, l8SlotPerc)
		s.queueFlourish(4, chamber.InstViolin, pitchInRange(chd.Tones[2]+shift, 66, 79), 108, 22, false, l8SlotViolin)
		s.queueFlourish(8, chamber.InstPizzicato, pitchInRange(chd.Tones[1]+shift, 58, 74), 108, 22, false, l8SlotPerc)
	}
}

func (g *game) triggerFlourish(mode l8FlourishMode, soloSlot l8VoiceSlot, bars int, ix, iy float64, fromPlayer bool) {
	s := g.l8
	if s == nil {
		return
	}
	if bars < 1 {
		bars = 1
	}
	if mode != l8BreakSoloCut {
		mode = l8BreakSoloCut
	}
	if soloSlot < 0 || soloSlot >= l8NumSlots {
		soloSlot = l8SlotViolin
	}
	s.flourishMode = mode
	s.schedFlourishMode = mode
	s.schedFlourishBars = bars
	s.barsSinceFlourish = 0
	s.soloCutSlot = soloSlot
	s.schedSoloCutSlot = soloSlot
	s.spotlight = soloSlot
	s.lastStringSpot = soloSlot
	g.run.l8LeadUsed[soloSlot] = true
	s.slotPulse[soloSlot] = 1.0
	s.applyLiveMix(g.l8Ensemble)
	s.rearrangeFromNextMeasure(false, "")

	if !fromPlayer {
		return
	}
	if g.sound != nil {
		g.sound.playEvents([]string{"ping"}, 7)
	}
	chd := s.currentChord()
	shift := s.keyShift
	pearl := color.RGBA{242, 232, 206, 255}
	lbl := "SOLO CUT: " + strings.ToUpper(l8Slots[soloSlot].name)
	if bars > 1 {
		s.setBanner(fmt.Sprintf("%s (%d BARS)!", lbl, bars))
	} else {
		s.setBanner(lbl + "!")
	}
	s.emitImpact(ix, iy, lbl, pearl, pearl)
	switch soloSlot {
	case l8SlotBass:
		s.queueFlourish(0, chamber.InstContrabass, chd.Bass+shift, 114, 48, false, l8SlotBass)
		s.queueFlourish(6, chamber.InstContrabass, chd.Bass+12+shift, 104, 42, false, l8SlotBass)
	case l8SlotCello:
		s.queueFlourish(0, chamber.InstCello, chd.Cello+shift, 112, 52, true, l8SlotCello)
		s.queueFlourish(6, chamber.InstCello, pitchInRange(chd.Tones[2]+shift, 45, 62), 106, 48, true, l8SlotCello)
	case l8SlotPerc:
		s.queueFlourish(0, chamber.InstPizzicato, pitchInRange(chd.Tones[0]+shift, 55, 70), 112, 26, false, l8SlotPerc)
		s.queueFlourish(4, chamber.InstPizzicato, pitchInRange(chd.Tones[1]+shift, 58, 72), 112, 26, false, l8SlotPerc)
		s.queueFlourish(8, chamber.InstPizzicato, pitchInRange(chd.Tones[2]+shift, 60, 76), 116, 28, false, l8SlotPerc)
	default:
		hi := pitchInRange(chd.Tones[2]+shift, 67, 79)
		s.queueFlourish(0, chamber.InstViolin, hi-2, 104, 24, true, l8SlotViolin)
		s.queueFlourish(5, chamber.InstViolin, hi, 114, 58, true, l8SlotViolin)
	}
}

func (g *game) setLevel8Spotlight(slot l8VoiceSlot) {
	s := g.l8
	if s == nil {
		return
	}
	s.spotlight = slot
	s.lastStringSpot = slot
	s.slotPulse[slot] = 1.0
	g.run.l8LeadUsed[slot] = true
	s.applyLiveMix(g.l8Ensemble)
	s.rearrangeFromNextMeasure(false, "")
	s.setBanner("SOLO: " + l8Slots[slot].name)

	xs, cy, _ := s.medallionLayout()
	pearl := color.RGBA{242, 232, 206, 255}
	s.emitImpact(xs[slot], cy-16, "LEAD: "+strings.ToUpper(l8Slots[slot].name), pearl, pearl)
	if g.sound != nil {
		g.sound.playEvents([]string{"ping"}, 7)
	}

	chd := s.currentChord()
	shift := s.keyShift
	switch slot {
	case l8SlotBass:
		s.queueFlourish(0, chamber.InstContrabass, chd.Bass+shift, 112, 48, false, l8SlotBass)
		s.queueFlourish(6, chamber.InstContrabass, chd.Bass+12+shift, 98, 42, false, l8SlotBass)
	case l8SlotCello:
		s.queueFlourish(0, chamber.InstCello, chd.Cello+shift, 108, 52, true, l8SlotCello)
		s.queueFlourish(6, chamber.InstViola, chd.Viola+shift, 100, 48, true, l8SlotCello)
	case l8SlotViolin:
		hi := pitchInRange(chd.Tones[2]+shift, 67, 79)
		s.queueFlourish(0, chamber.InstViolin, hi-2, 98, 22, true, l8SlotViolin)
		s.queueFlourish(5, chamber.InstViolin, hi, 112, 58, true, l8SlotViolin)
	case l8SlotPerc:
		p1 := pitchInRange(chd.Tones[0]+shift, 55, 70)
		p2 := pitchInRange(chd.Tones[1]+shift, 58, 72)
		p3 := pitchInRange(chd.Tones[2]+shift, 62, 78)
		s.queueFlourish(0, chamber.InstPizzicato, p1, 112, 26, false, l8SlotPerc)
		s.queueFlourish(4, chamber.InstPizzicato, p2, 112, 26, false, l8SlotPerc)
		s.queueFlourish(8, chamber.InstPizzicato, p3, 116, 28, false, l8SlotPerc)
	}
}

// pickChorusHarmonyMidi selects a consonant triad tone (preferring 3rds/6ths)
// in Choir range that harmonizes cleanly with melodyMidi without 2nd/7th clashes.
func pickChorusHarmonyMidi(chd chamber.Chord, shift, melodyMidi int32) int32 {
	info := chamber.Catalog[chamber.InstChoir]
	lo, hi := int32(60), int32(81)
	if lo < info.MinMidi {
		lo = info.MinMidi
	}
	if hi > info.MaxMidi {
		hi = info.MaxMidi
	}
	best := pitchInRange(chd.Tones[0]+shift, lo, hi)
	bestScore := -999
	for m := lo; m <= hi; m++ {
		pc := ((m % 12) + 12) % 12
		isTriad := false
		for t := 0; t < 3; t++ {
			if pc == (((chd.Tones[t] + shift) % 12) + 12) % 12 {
				isTriad = true
				break
			}
		}
		if !isTriad {
			continue
		}
		diff := m - melodyMidi
		ad := diff
		if ad < 0 {
			ad = -ad
		}
		mod := ad % 12
		if mod == 1 || mod == 11 {
			continue // reject minor 2nd / major 7th clashes
		}
		score := 0
		switch ad {
		case 3, 4:
			score = 100
		case 8, 9:
			score = 92
		case 5, 7:
			score = 72
		case 12:
			score = 54
		case 0:
			score = 44
		default:
			score = 36 - int(ad)
		}
		if diff > 0 && m <= 80 {
			score += 8 // prefer soaring soprano harmony above the Violin
		} else if diff < 0 && melodyMidi >= 76 {
			score += 10 // prefer warm alto harmony when Violin is high
		}
		if score > bestScore {
			bestScore = score
			best = m
		}
	}
	return best
}

// pickChorusLowHarmonyMidi selects a consonant triad tone in the lower Choir register
// (A2..A3, clamped to InstChoir.MinMidi..MaxMidi) preferring warm 3rds/6ths/5ths below melodyMidi.
func pickChorusLowHarmonyMidi(chd chamber.Chord, shift, melodyMidi int32) int32 {
	info := chamber.Catalog[chamber.InstChoir]
	lo, hi := int32(45), int32(57)
	if lo < info.MinMidi {
		lo = info.MinMidi
	}
	if hi > info.MaxMidi {
		hi = info.MaxMidi
	}
	best := pitchInRange(chd.Tones[0]+shift-12, lo, hi)
	bestScore := -999
	for m := lo; m <= hi; m++ {
		pc := ((m % 12) + 12) % 12
		isTriad := false
		for t := 0; t < 3; t++ {
			if pc == (((chd.Tones[t] + shift) % 12) + 12) % 12 {
				isTriad = true
				break
			}
		}
		if !isTriad {
			continue
		}
		diff := melodyMidi - m
		ad := diff
		if ad < 0 {
			ad = -ad
		}
		mod := ad % 12
		if mod == 1 || mod == 11 {
			continue
		}
		score := 0
		switch mod {
		case 3, 4:
			score = 100
		case 8, 9:
			score = 92
		case 5, 7:
			score = 78
		case 0:
			score = 52
		default:
			score = 32
		}
		if m >= 48 && m <= 55 {
			score += 10
		}
		if score > bestScore {
			bestScore = score
			best = m
		}
	}
	return best
}

// lowChorusVisualY places lower chorus targets in a clear lower corridor below high chorus notes.
func lowChorusVisualY(lowMidi int32, highY float64) float64 {
	y := midiToStaffY(lowMidi)
	if y < 368 {
		y = 368
	} else if y > 486 {
		y = 486
	}
	if highY > 0 && y-highY < 175 {
		y = math.Min(488, highY+180)
	}
	return y
}

func measureMelodySteps(mv, barInSec int, style l8MeasureStyle) []l8MelodyStep {
	switch style {
	case l8StyleRising:
		return []l8MelodyStep{{0.0, 0, 0, 44}, {0.25, 1, 0, 42}, {0.5, 2, 0, 44}, {0.75, 0, 12, 54}}
	case l8StyleWaltz:
		return []l8MelodyStep{{0.0, 2, 0, 68}, {0.333, 1, 0, 42}, {0.667, 0, 0, 44}}
	case l8StyleDark:
		return []l8MelodyStep{{0.0, 0, 0, 58}, {0.5, 2, 0, 50}, {0.75, 1, 0, 44}}
	case l8StyleSpiccato:
		return []l8MelodyStep{{0.0, 0, 0, 24}, {0.25, 2, 0, 22}, {0.5, 1, 0, 24}, {0.75, 2, 0, 22}}
	default:
		return l8MovementMelodies[mv][barInSec]
	}
}

func (s *level8State) pickChorusSprite(fid int) (sprite string, isObj bool) {
	if fid%5 == 0 || fid%5 == 2 {
		return l8ChorusObjectPool[(fid/2)%len(l8ChorusObjectPool)], true
	}
	return l8NaturePool[fid%len(l8NaturePool)], false
}

func (s *level8State) emitSoloVoiceBar(slot l8VoiceSlot, bx float64, chd chamber.Chord, mv, barInSec int, shift int32) {
	switch slot {
	case l8SlotBass:
		if barInSec%2 == 1 {
			s.addSongNoteEx(l8SlotBass, chamber.InstContrabass, bx, chd.Bass+shift, 44, 114, true, false, false)
			s.addSongNoteEx(l8SlotBass, chamber.InstContrabass, bx+l8BarPx*0.25, pitchInRange(chd.Tones[1]+shift, 31, 52), 42, 108, true, false, false)
			s.addSongNoteEx(l8SlotBass, chamber.InstContrabass, bx+l8BarPx*0.5, pitchInRange(chd.Bass+7+shift, 31, 52), 44, 112, true, false, false)
			s.addSongNoteEx(l8SlotBass, chamber.InstContrabass, bx+l8BarPx*0.75, pitchInRange(chd.Bass+12+shift, 31, 53), 46, 114, true, false, false)
		} else {
			s.addSongNoteEx(l8SlotBass, chamber.InstContrabass, bx, chd.Bass+shift, 64, 114, true, false, false)
			s.addSongNoteEx(l8SlotBass, chamber.InstContrabass, bx+l8BarPx*0.375, pitchInRange(chd.Bass+7+shift, 31, 52), 46, 108, true, false, false)
			s.addSongNoteEx(l8SlotBass, chamber.InstContrabass, bx+l8BarPx*0.5, pitchInRange(chd.Bass+12+shift, 31, 53), 56, 114, true, false, false)
			s.addSongNoteEx(l8SlotBass, chamber.InstContrabass, bx+l8BarPx*0.75, pitchInRange(chd.Tones[2]+shift, 31, 52), 48, 110, true, false, false)
		}
	case l8SlotCello:
		for _, st := range l8MovementMelodies[mv][barInSec] {
			pc := chd.Tones[st.toneIdx%len(chd.Tones)] + shift
			cm := pitchInRange(pc, 43, 64)
			s.addSongNoteEx(l8SlotCello, chamber.InstCello, bx+l8BarPx*st.beat, cm, st.durTicks+16, 112, true, false, false)
		}
	case l8SlotPerc:
		beats := [8]float64{0.0, 0.125, 0.25, 0.375, 0.5, 0.625, 0.75, 0.875}
		for i, bt := range beats {
			idx := i % len(chd.Tones)
			if barInSec%2 == 1 {
				idx = (2 - i + 8) % len(chd.Tones)
			}
			pc := chd.Tones[idx] + shift
			pm := pitchInRange(pc, 55, 76)
			s.addSongNoteEx(l8SlotPerc, chamber.InstPizzicato, bx+l8BarPx*bt, pm, 38, 116, true, false, false)
		}
	default:
		for _, st := range l8MovementMelodies[mv][barInSec] {
			pc := chd.Tones[st.toneIdx%len(chd.Tones)] + shift
			vm := pitchInRange(pc, 64, 80)
			if st.octShift > 0 && vm+12 <= 81 {
				vm += 12
			}
			s.addSongNoteEx(l8SlotViolin, chamber.InstViolin, bx+l8BarPx*st.beat, vm, st.durTicks+14, 112, true, false, false)
		}
		pass := pitchInRange(chd.Tones[1]+shift, 66, 79)
		s.addSongNoteEx(l8SlotViolin, chamber.InstViolin, bx+l8BarPx*0.375, pass, 34, 106, true, false, false)
	}
}

func (s *level8State) spawnMeasureChorus(bx float64, chd chamber.Chord, mv, barInSec int, shift int32, style l8MeasureStyle) {
	steps := measureMelodySteps(mv, barInSec, style)
	if len(steps) == 0 {
		return
	}
	s.nextFlockID++
	fid := s.nextFlockID
	mode := s.chorusModeCycle % 6
	s.chorusModeCycle++
	// Pattern of 6: 0=High single, 1=Dual Fork, 2=Low single, 3=Dual Fork, 4=Dual Fork, 5=Low single.
	isDual := (mode == 1 || mode == 3 || mode == 4) && len(steps) >= 2
	isLowOnly := mode == 2 || mode == 5
	sprite, isObj := s.pickChorusSprite(fid)
	if isDual {
		s.nextForkID++
		fkID := s.nextForkID
		if !s.walkChorusShown {
			s.walkChorusShown = true
			s.setBanner("CHORUS FORK! Pick High or Low — 3 full phrases (12) unlocks Rooster & Sky Magnet!")
		}
		for i, st := range steps {
			pc := chd.Tones[st.toneIdx%len(chd.Tones)] + shift
			vm := pitchInRange(pc, 62, 79)
			if st.octShift > 0 && vm+12 <= 81 {
				vm += 12
			}
			if i == len(steps)-1 {
				// Shared mid-register rejoin note where High & Low branches converge cleanly.
				jm := pitchInRange(pc, 58, 67)
				jy := midiToStaffY(jm)
				if jy < 265 {
					jy = 265
				} else if jy > 335 {
					jy = 335
				}
				s.birds = append(s.birds, l8Songbird{
					x: bx + l8BarPx*st.beat, y: jy, vx: s.scrollVX,
					phase: float64(i) * 0.75, flockID: fid, flockSize: len(steps),
					forkID: fkID, track: 0, isLow: false, stepIdx: i,
					toneIdx: st.toneIdx, octShift: st.octShift, midi: jm, durTicks: st.durTicks + 18,
					spriteName: sprite, isObject: isObj,
				})
				continue
			}
			hm := pickChorusHarmonyMidi(chd, shift, vm)
			hy := midiToStaffY(hm)
			if hy > 255 {
				hy = 255
			}
			lm := pickChorusLowHarmonyMidi(chd, shift, vm)
			ly := lowChorusVisualY(lm, hy)
			// Track 1: High Chorus
			s.birds = append(s.birds, l8Songbird{
				x: bx + l8BarPx*st.beat, y: hy, vx: s.scrollVX,
				phase: float64(i) * 0.75, flockID: fid, flockSize: len(steps),
				forkID: fkID, track: 1, isLow: false, stepIdx: i,
				toneIdx: st.toneIdx, octShift: st.octShift, midi: hm, durTicks: st.durTicks + 18,
				spriteName: sprite, isObject: isObj,
			})
			// Track 2: Low Chorus
			s.birds = append(s.birds, l8Songbird{
				x: bx + l8BarPx*st.beat, y: ly, vx: s.scrollVX,
				phase: float64(i)*0.75 + 1.1, flockID: fid, flockSize: len(steps),
				forkID: fkID, track: 2, isLow: true, stepIdx: i,
				toneIdx: st.toneIdx, octShift: st.octShift, midi: lm, durTicks: st.durTicks + 18,
				spriteName: sprite, isObject: isObj,
			})
		}
		return
	}
	if !s.walkChorusShown {
		s.walkChorusShown = true
		s.setBanner("CHORUS ENTERING! Fly through glowing props to sing vocal harmony")
	}
	for i, st := range steps {
		pc := chd.Tones[st.toneIdx%len(chd.Tones)] + shift
		vm := pitchInRange(pc, 62, 79)
		if st.octShift > 0 && vm+12 <= 81 {
			vm += 12
		}
		if isLowOnly {
			lm := pickChorusLowHarmonyMidi(chd, shift, vm)
			s.birds = append(s.birds, l8Songbird{
				x: bx + l8BarPx*st.beat, y: lowChorusVisualY(lm, 0), vx: s.scrollVX,
				phase: float64(i) * 0.75, flockID: fid, flockSize: len(steps),
				forkID: 0, track: 0, isLow: true, stepIdx: i,
				toneIdx: st.toneIdx, octShift: st.octShift, midi: lm, durTicks: st.durTicks + 18,
				spriteName: sprite, isObject: isObj,
			})
		} else {
			hm := pickChorusHarmonyMidi(chd, shift, vm)
			s.birds = append(s.birds, l8Songbird{
				x: bx + l8BarPx*st.beat, y: midiToStaffY(hm), vx: s.scrollVX,
				phase: float64(i) * 0.75, flockID: fid, flockSize: len(steps),
				forkID: 0, track: 0, isLow: false, stepIdx: i,
				toneIdx: st.toneIdx, octShift: st.octShift, midi: hm, durTicks: st.durTicks + 18,
				spriteName: sprite, isObject: isObj,
			})
		}
	}
}

func (s *level8State) spawnSongbirdFlock() {
	s.nextFlockID++
	fid := s.nextFlockID
	chd := s.currentChord()
	shift := s.keyShift
	sprite, isObj := s.pickChorusSprite(fid)
	for i := 0; i < 4; i++ {
		mel := pitchInRange(chd.Tones[i%3]+shift, 62, 76)
		hm := pickChorusHarmonyMidi(chd, shift, mel)
		s.birds = append(s.birds, l8Songbird{
			x: worldW + 50 + float64(i)*(l8BarPx*0.25), y: midiToStaffY(hm), vx: s.scrollVX,
			phase: float64(i) * 0.75, flockID: fid, flockSize: 4, stepIdx: i,
			toneIdx: i % len(chd.Tones), midi: hm, durTicks: 58, spriteName: sprite, isObject: isObj,
		})
	}
}

func (s *level8State) spawnMovementBar() {
	mv := s.movement
	barIn16 := s.barIndex % 16
	phraseHalf := (s.barIndex / 8) % 2
	barInSec := s.barIndex % 8
	chd := chamber.MovementChords(mv, phraseHalf)[barInSec]
	barTex := l8EnsembleTexture((barIn16 / 4) % 4)
	s.barIndex++
	if s.movementBars < 99 {
		s.movementBars++
	}
	bx := s.nextBarX
	s.nextBarX += l8BarPx
	shift := s.keyShift

	// Consume strictly player-triggered solo/duo and measure-style schedules (no auto solos!).
	barMode := s.schedFlourishMode
	barSolo := s.schedSoloCutSlot
	barDuo := s.schedDuoCutSlot
	barStyle := s.schedStyle
	s.barLines = append(s.barLines, l8BarLine{x: bx, barNum: s.barIndex, flourish: barMode, soloCut: barSolo, duoCut: barDuo, style: barStyle, texture: barTex, chord: chd})

	if barMode == l8BreakSoloCut {
		s.emitSoloVoiceBar(barSolo, bx, chd, mv, barInSec, shift)
	} else if barMode == l8BreakDuoCut {
		s.emitSoloVoiceBar(barSolo, bx, chd, mv, barInSec, shift)
		s.emitSoloVoiceBar(barDuo, bx, chd, mv, barInSec, shift)
	} else {
		// Pure strings-only base ensemble (ZERO Choir, ZERO Piano, ZERO Harp, ZERO Timpani!).
		bassVel := int32(92)
		if s.spotlight == l8SlotBass {
			bassVel = 110
		}
		celloVel := int32(88)
		violaVel := int32(82)
		if s.spotlight == l8SlotCello {
			celloVel = 108
			violaVel = 100
		}
		vVel := int32(104)
		if s.spotlight == l8SlotViolin {
			vVel = 116
		}
		switch barStyle {
		case l8StyleRising:
			s.addSongNoteEx(l8SlotBass, chamber.InstContrabass, bx, chd.Bass+shift, 86, bassVel, true, false, false)
			s.addSongNoteEx(l8SlotCello, chamber.InstCello, bx+l8BarPx*0.25, pitchInRange(chd.Tones[1]+shift, 45, 62), 62, celloVel+4, true, false, false)
			s.addSongNote(l8SlotCello, chamber.InstViola, bx+l8BarPx*0.5, pitchInRange(chd.Tones[2]+shift, 55, 69), 58, violaVel+6)
			s.addSongNote(l8SlotPerc, chamber.InstPizzicato, bx+l8BarPx*0.75, pitchInRange(chd.Tones[0]+shift, 60, 76), 24, 98)
		case l8StyleWaltz:
			s.addSongNoteEx(l8SlotBass, chamber.InstContrabass, bx, chd.Bass+shift, 66, bassVel+6, true, false, false)
			s.addSongNote(l8SlotCello, chamber.InstViola, bx+l8BarPx*0.333, chd.Viola+shift, 38, violaVel)
			s.addSongNoteEx(l8SlotCello, chamber.InstCello, bx+l8BarPx*0.667, chd.Cello+shift, 38, celloVel, true, false, false)
			s.addSongNote(l8SlotPerc, chamber.InstPizzicato, bx+l8BarPx*0.333, pitchInRange(chd.Tones[1]+shift, 55, 70), 22, 92)
			s.addSongNote(l8SlotPerc, chamber.InstPizzicato, bx+l8BarPx*0.667, pitchInRange(chd.Tones[2]+shift, 55, 72), 22, 92)
		case l8StyleDark:
			s.addSongNoteEx(l8SlotBass, chamber.InstContrabass, bx, chd.Bass+shift, 112, bassVel+14, true, false, false)
			s.addSongNoteEx(l8SlotCello, chamber.InstCello, bx, chd.Cello+shift, 96, celloVel+10, true, false, false)
			s.addSongNote(l8SlotCello, chamber.InstViola, bx+l8BarPx*0.5, pitchInRange(chd.Tones[1]+shift, 48, 64), 72, violaVel+8)
		case l8StyleSpiccato:
			s.addSongNoteEx(l8SlotBass, chamber.InstContrabass, bx, chd.Bass+shift, 42, bassVel, true, false, false)
			s.addSongNote(l8SlotBass, chamber.InstContrabass, bx+l8BarPx*0.5, chd.Bass+12+shift, 40, bassVel-4)
			s.addSongNote(l8SlotPerc, chamber.InstPizzicato, bx+l8BarPx*0.125, pitchInRange(chd.Tones[0]+shift, 55, 72), 22, 100)
			s.addSongNote(l8SlotPerc, chamber.InstPizzicato, bx+l8BarPx*0.375, pitchInRange(chd.Tones[1]+shift, 58, 74), 22, 100)
			s.addSongNote(l8SlotPerc, chamber.InstPizzicato, bx+l8BarPx*0.625, pitchInRange(chd.Tones[2]+shift, 60, 76), 22, 102)
			s.addSongNote(l8SlotPerc, chamber.InstPizzicato, bx+l8BarPx*0.875, pitchInRange(chd.Tones[1]+shift, 58, 74), 22, 100)
			s.addSongNoteEx(l8SlotCello, chamber.InstCello, bx+l8BarPx*0.25, chd.Cello+shift, 26, celloVel, true, false, false)
			s.addSongNote(l8SlotCello, chamber.InstViola, bx+l8BarPx*0.75, chd.Viola+shift, 26, violaVel)
		default:
			switch barTex {
			case l8TexWarmLow: // Bars 0-3: Cello melody + Pizzicato sparkle; Violin rests/whispers!
				s.addSongNoteEx(l8SlotBass, chamber.InstContrabass, bx, chd.Bass+shift, 96, bassVel+4, true, false, false)
				if barIn16%2 == 0 {
					s.addSongNote(l8SlotBass, chamber.InstContrabass, bx+l8BarPx*0.5, chd.Bass+12+shift, 58, bassVel-4)
				}
				s.addSongNote(l8SlotCello, chamber.InstViola, bx+l8BarPx*0.25, chd.Viola+shift, 72, 84)
				s.addSongNoteEx(l8SlotPerc, chamber.InstPizzicato, bx+l8BarPx*0.25, pitchInRange(chd.Tones[1]+shift, 55, 72), 24, 94, true, false, false)
				s.addSongNote(l8SlotPerc, chamber.InstPizzicato, bx+l8BarPx*0.75, pitchInRange(chd.Tones[2]+shift, 58, 74), 24, 94)
				for _, st := range measureMelodySteps(mv, barInSec, barStyle) {
					pc := chd.Tones[st.toneIdx%len(chd.Tones)] + shift
					cm := pitchInRange(pc, 45, 62)
					s.addSongNoteEx(l8SlotCello, chamber.InstCello, bx+l8BarPx*st.beat, cm, st.durTicks+14, 104, true, false, false)
				}
				// Violin RESTS completely on barIn16==0 and barIn16==2; whispers on bar 1; pickups on bar 3.
				if barIn16 == 1 {
					s.addSongNoteEx(l8SlotViolin, chamber.InstViolin, bx+l8BarPx*0.5, pitchInRange(chd.Tones[2]+shift, 64, 76), 66, 74, true, false, false)
				} else if barIn16 == 3 {
					s.addSongNoteEx(l8SlotViolin, chamber.InstViolin, bx+l8BarPx*0.5, pitchInRange(chd.Tones[1]+shift, 64, 76), 44, 84, true, false, false)
					s.addSongNoteEx(l8SlotViolin, chamber.InstViolin, bx+l8BarPx*0.75, pitchInRange(chd.Tones[2]+shift, 66, 78), 44, 84, true, false, false)
				}
			case l8TexBridge: // Bars 8-11: B-section Viola/Cello dialogue + 4-beat Pizzicato; sparse Violin!
				s.addSongNoteEx(l8SlotBass, chamber.InstContrabass, bx, chd.Bass+shift, 92, bassVel, true, false, false)
				if barIn16%2 == 1 {
					s.addSongNote(l8SlotBass, chamber.InstContrabass, bx+l8BarPx*0.5, chd.Bass+12+shift, 56, bassVel-6)
				}
				for _, bt := range [4]float64{0.0, 0.25, 0.5, 0.75} {
					pc := chd.Tones[int(bt*4)%len(chd.Tones)] + shift
					s.addSongNote(l8SlotPerc, chamber.InstPizzicato, bx+l8BarPx*bt, pitchInRange(pc, 55, 74), 22, 96)
				}
				for i, st := range measureMelodySteps(mv, barInSec, barStyle) {
					pc := chd.Tones[st.toneIdx%len(chd.Tones)] + shift
					if i%2 == 0 {
						s.addSongNoteEx(l8SlotCello, chamber.InstViola, bx+l8BarPx*st.beat, pitchInRange(pc, 55, 69), st.durTicks+12, 98, true, false, false)
					} else {
						s.addSongNoteEx(l8SlotCello, chamber.InstCello, bx+l8BarPx*st.beat, pitchInRange(pc, 45, 62), st.durTicks+12, 96, true, false, false)
					}
				}
				// Violin RESTS on barIn16==10; soft echoes on bars 8, 9, 11.
				if barIn16 != 10 {
					s.addSongNoteEx(l8SlotViolin, chamber.InstViolin, bx, pitchInRange(chd.Tones[0]+shift, 66, 78), 52, 80, true, false, false)
					s.addSongNoteEx(l8SlotViolin, chamber.InstViolin, bx+l8BarPx*0.5, pitchInRange(chd.Tones[2]+shift, 67, 79), 52, 80, true, false, false)
				}
			case l8TexTuttiSwell: // Bars 12-15: Full 4-voice symphonic counterpoint swell
				s.addSongNoteEx(l8SlotBass, chamber.InstContrabass, bx, chd.Bass+shift, 86, bassVel+4, true, false, false)
				s.addSongNote(l8SlotBass, chamber.InstContrabass, bx+l8BarPx*0.5, chd.Bass+12+shift, 62, bassVel)
				s.addSongNote(l8SlotCello, chamber.InstViola, bx, chd.Viola+shift, 74, violaVel+6)
				s.addSongNote(l8SlotCello, chamber.InstViola, bx+l8BarPx*0.5, pitchInRange(chd.Tones[1]+shift, 55, 69), 70, violaVel+6)
				s.addSongNoteEx(l8SlotCello, chamber.InstCello, bx+l8BarPx*0.25, chd.Cello+shift, 56, celloVel+4, true, false, false)
				s.addSongNote(l8SlotCello, chamber.InstCello, bx+l8BarPx*0.75, pitchInRange(chd.Tones[2]+shift, 45, 62), 52, celloVel+2)
				s.addSongNote(l8SlotPerc, chamber.InstPizzicato, bx+l8BarPx*0.25, pitchInRange(chd.Tones[0]+shift, 55, 74), 24, 98)
				s.addSongNote(l8SlotPerc, chamber.InstPizzicato, bx+l8BarPx*0.75, pitchInRange(chd.Tones[2]+shift, 58, 76), 24, 98)
				for _, st := range measureMelodySteps(mv, barInSec, barStyle) {
					pc := chd.Tones[st.toneIdx%len(chd.Tones)] + shift
					vm := pitchInRange(pc, 64, 79)
					if (st.octShift > 0 || barIn16 >= 14) && vm+12 <= 81 {
						vm += 12
					}
					s.addSongNoteEx(l8SlotViolin, chamber.InstViolin, bx+l8BarPx*st.beat, vm, st.durTicks+14, vVel, true, false, false)
				}
			default: // l8TexViolinLead (Bars 4-7): fresh lyrical Violin melody + lush lower strings
				s.addSongNoteEx(l8SlotBass, chamber.InstContrabass, bx, chd.Bass+shift, 98, bassVel, true, false, false)
				if mv >= 3 || s.spotlight == l8SlotBass {
					s.addSongNote(l8SlotBass, chamber.InstContrabass, bx+l8BarPx*0.5, chd.Bass+12+shift, 62, bassVel-8)
				}
				s.addSongNoteEx(l8SlotCello, chamber.InstCello, bx+l8BarPx*0.5, chd.Cello+shift, 78, celloVel, true, false, false)
				s.addSongNote(l8SlotCello, chamber.InstViola, bx+l8BarPx*0.25, chd.Viola+shift, 76, violaVel)
				if mv == 1 || mv >= 3 || s.spotlight == l8SlotCello {
					lead := pitchInRange(chd.Tones[2]+shift, 45, 62)
					s.addSongNoteEx(l8SlotCello, chamber.InstCello, bx+l8BarPx*0.75, lead, 52, celloVel-6, s.spotlight == l8SlotCello, false, false)
				}
				if mv >= 2 {
					s.addSongNote(l8SlotPerc, chamber.InstPizzicato, bx+l8BarPx*0.5, pitchInRange(chd.Tones[1]+shift, 55, 72), 24, 94)
				}
				if s.spotlight == l8SlotPerc {
					s.addSongNoteEx(l8SlotPerc, chamber.InstPizzicato, bx+l8BarPx*0.25, pitchInRange(chd.Tones[0]+shift, 55, 72), 26, 108, true, false, false)
					s.addSongNoteEx(l8SlotPerc, chamber.InstPizzicato, bx+l8BarPx*0.75, pitchInRange(chd.Tones[2]+shift, 58, 76), 26, 110, true, false, false)
				}
				leadVel := int32(98)
				if s.spotlight == l8SlotViolin {
					leadVel = 112
				}
				for _, st := range measureMelodySteps(mv, barInSec, barStyle) {
					pc := chd.Tones[st.toneIdx%len(chd.Tones)] + shift
					vm := pitchInRange(pc, 62, 79)
					if st.octShift > 0 && vm+12 <= 81 {
						vm += 12
					}
					s.addSongNoteEx(l8SlotViolin, chamber.InstViolin, bx+l8BarPx*st.beat, vm, st.durTicks+14, leadVel, true, false, false)
				}
			}
		}

		// Violin melody for explicit player-selected Measure Styles (matches exact beat X of Chorus birds)
		if barStyle != l8StyleNormal {
			for _, st := range measureMelodySteps(mv, barInSec, barStyle) {
				pc := chd.Tones[st.toneIdx%len(chd.Tones)] + shift
				vm := pitchInRange(pc, 62, 79)
				if st.octShift > 0 && vm+12 <= 81 {
					vm += 12
				}
				s.addSongNoteEx(l8SlotViolin, chamber.InstViolin, bx+l8BarPx*st.beat, vm, st.durTicks+14, vVel, true, false, false)
			}
		}

		if s.modKind == l8ModHarpRiver {
			p0 := pitchInRange(chd.Tones[0]+shift, 55, 72)
			p1 := pitchInRange(chd.Tones[1]+shift, 58, 74)
			p2 := pitchInRange(chd.Tones[2]+shift, 60, 78)
			s.addSongNoteEx(l8SlotPerc, chamber.InstPizzicato, bx, p0, 26, 106, true, false, false)
			s.addSongNoteEx(l8SlotPerc, chamber.InstPizzicato, bx+l8BarPx*0.125, p1, 24, 102, true, false, false)
			s.addSongNoteEx(l8SlotPerc, chamber.InstPizzicato, bx+l8BarPx*0.375, p2, 24, 106, true, false, false)
			s.addSongNoteEx(l8SlotPerc, chamber.InstPizzicato, bx+l8BarPx*0.5, pitchInRange(chd.Tones[0]+shift, 48, 66), 24, 100, true, false, false)
			s.addSongNoteEx(l8SlotPerc, chamber.InstPizzicato, bx+l8BarPx*0.625, p1, 24, 102, true, false, false)
			s.addSongNoteEx(l8SlotPerc, chamber.InstPizzicato, bx+l8BarPx*0.875, p2, 26, 106, true, false, false)
			s.addSongNote(l8SlotCello, chamber.InstViola, bx+l8BarPx*0.25, pitchInRange(chd.Tones[1]+shift, 55, 69), 26, 94)
			s.addSongNote(l8SlotCello, chamber.InstViola, bx+l8BarPx*0.75, pitchInRange(chd.Tones[2]+shift, 55, 71), 26, 96)
		}

		// Spawn beat-locked Chorus harmony birds directly on this measure's melody grid!
		if s.birdRestBars > 0 {
			s.birdRestBars--
			if s.birdRestBars == 0 {
				if mv >= 2 {
					s.birdRunBars = 4
				} else {
					s.birdRunBars = 3
				}
			}
		} else if s.birdRunBars > 0 {
			s.spawnMeasureChorus(bx, chd, mv, barInSec, shift, barStyle)
			s.birdRunBars--
			if s.birdRunBars == 0 {
				if mv == 0 {
					s.birdRestBars = 2
				} else {
					s.birdRestBars = 1
				}
			}
		}
	}

	// Advance lookahead flourish and measure-style countdowns without disturbing live mix/UI state.
	if s.schedFlourishMode != l8BreakNone {
		s.schedFlourishBars--
		if s.schedFlourishBars <= 0 {
			s.schedFlourishMode = l8BreakNone
		}
	}
	if s.schedStyle != l8StyleNormal {
		s.schedStyleBars--
		if s.schedStyleBars <= 0 {
			s.schedStyle = l8StyleNormal
		}
	}
}

func (g *game) catchSongbird(b *l8Songbird) {
	s := g.l8
	if s == nil || b == nil || b.caught || b.dismissed {
		return
	}
	b.caught = true
	by := b.y + math.Sin(b.phase)*5
	// Lock out the opposite branch of a Dual High/Low Chorus Fork while keeping the shared rejoin active.
	if b.forkID > 0 && b.track != 0 {
		for i := range s.birds {
			ob := &s.birds[i]
			if !ob.caught && ob.forkID == b.forkID && ob.track != 0 && ob.track != b.track {
				ob.caught = true
				ob.dismissed = true
				dissolveClr := color.RGBA{128, 224, 212, 255}
				if ob.isLow {
					dissolveClr = color.RGBA{244, 174, 108, 255}
				}
				s.emitSparkles(ob.x, ob.y+math.Sin(ob.phase)*5, 4, dissolveClr)
			}
		}
	}
	s.jumpStrain = 0
	s.choirSurgeTicks = 72
	s.applyLiveMix(g.l8Ensemble)
	if b.spriteName != "" && b.stepIdx%2 == 0 {
		if b.isObject {
			g.run.objects = append(g.run.objects, sceneProp{kind: propObject, spriteName: b.spriteName, fromL8: true})
		} else {
			g.run.nature = append(g.run.nature, sceneProp{kind: propPerson, spriteName: b.spriteName, fromL8: true})
		}
	}
	g.score += 40
	s.chorusCombo++
	if b.flockID != s.activeFlockID {
		s.activeFlockID = b.flockID
		s.flockCaught = 1
	} else {
		s.flockCaught++
	}
	streak := s.flockCaught
	if streak < 1 {
		streak = 1
	} else if streak > 4 {
		streak = 4
	}
	vel := int32(106 + streak*4)
	if vel > 124 {
		vel = 124
	}

	// Use the pre-harmonized measure chord pitch when beat-locked; fall back to live chord quantization.
	cm := b.midi
	if cm <= 0 {
		normY := (by - 148.0) / (492.0 - 148.0)
		if normY < 0 {
			normY = 0
		} else if normY > 1 {
			normY = 1
		}
		cm = chamber.QuantizeChordTone(chamber.InstChoir, normY, s.currentChord(), s.keyShift, 0)
	}
	dur := b.durTicks
	if dur < 48 {
		dur = 58
	}
	// Beat-snap early hitbox contact cleanly onto the exact playhead beat.
	delay := 0
	if b.x > l8PlayheadX+4 && b.x <= l8PlayheadX+68 && s.scrollVX < -20 {
		delay = int(math.Round((b.x - l8PlayheadX) / (-s.scrollVX) * 60.0))
		if delay > 14 {
			delay = 14
		}
	}
	s.addSongNoteEx(l8SlotViolin, chamber.InstChoir, l8PlayheadX, cm, dur, vel, true, true, false)
	nt := &s.songNotes[len(s.songNotes)-1]
	nt.isChoirMel = true
	nt.played = true
	nt.flash = 16
	nt.visAlpha = 1.0
	s.queueSongFlourish(delay, chamber.InstChoir, cm, 124, dur, true, l8SlotViolin)

	phraseTarget := b.flockSize
	if phraseTarget < 1 {
		phraseTarget = 4
	}
	teal := color.RGBA{128, 224, 212, 255}
	if b.isLow {
		teal = color.RGBA{246, 178, 114, 255}
	}
	earnedMagnet := s.chorusCombo > 0 && s.chorusCombo%l8ChorusMagnetTarget == 0
	modCombo := s.chorusCombo % l8ChorusMagnetTarget
	if earnedMagnet {
		s.chorusMagnetTicks = l8ChorusMagnetDurTicks
		s.chorusMagnetFlash = 34
		if g.sound != nil {
			g.sound.playEvents([]string{"l8_shield_up"}, 8)
		}
		magClr := color.RGBA{152, 240, 216, 255}
		s.rings = append(s.rings, l8ImpactRing{x: l8PlayheadX, y: l8DonkeyBaseY + s.donkeyY, maxR: 132, life: 32, maxLife: 32, clr: magClr})
		s.emitSparkles(l8PlayheadX, l8DonkeyBaseY+s.donkeyY, 16, color.RGBA{252, 224, 134, 255})
		s.emitImpact(b.x, by, "CHORUS MAGNET! (12x)", magClr, magClr)
		s.setBanner("3-PHRASE COMBO! Rooster & Visual Sky Magnet active!")
	} else if modCombo == 4 || modCombo == 8 {
		phNum := modCombo / 4
		ringClr := color.RGBA{136, 232, 214, 255}
		s.rings = append(s.rings, l8ImpactRing{x: l8PlayheadX, y: l8DonkeyBaseY + s.donkeyY, maxR: 102, life: 26, maxLife: 26, clr: ringClr})
		s.emitSparkles(l8PlayheadX, l8DonkeyBaseY+s.donkeyY, 8, color.RGBA{252, 224, 134, 255})
		s.emitImpact(b.x, by, fmt.Sprintf("PHRASE COMBO %d/3!", phNum), ringClr, ringClr)
	}
	if streak >= phraseTarget {
		g.score += 100
		g.run.l8Songbirds++
		s.celebrateTicks = 48
		s.launchFireworks(1)
		s.spawnMidPlants(3)
		if g.sound != nil {
			g.sound.playEvents([]string{"l8_fw_launch"}, 8)
		}
		if !earnedMagnet && modCombo != 4 && modCombo != 8 {
			s.emitImpact(b.x, by, "CHORUS PHRASE!", teal, teal)
			s.setBanner("CHORUS PHRASE! Clean vocal harmony!")
		}
	} else if !earnedMagnet && modCombo != 4 && modCombo != 8 {
		s.emitImpact(b.x, by, fmt.Sprintf("CHORUS +%d", streak), teal, teal)
	}
}

func (g *game) catchSoloRelic(rel *l8SoloRelic) {
	s := g.l8
	if s == nil || rel == nil || rel.caught {
		return
	}
	rel.caught = true
	s.dismissChoiceSiblings(rel.choiceID)
	g.score += 60
	if rel.spriteName != "" {
		g.run.objects = append(g.run.objects, sceneProp{kind: propObject, spriteName: rel.spriteName, fromL8: true})
	}
	s.choirSurgeTicks = 0
	ry := rel.y + math.Sin(rel.phase)*18
	if s.celebrateTicks < 44 {
		s.celebrateTicks = 44
	}
	g.triggerFlourish(l8BreakSoloCut, rel.slot, l8PlayerSoloBars, rel.x, ry, true)
}

func (g *game) catchMusicalSign(sg *l8SignActor) {
	s := g.l8
	if s == nil || sg == nil || sg.caught {
		return
	}
	sg.caught = true
	s.dismissChoiceSiblings(sg.choiceID)
	g.score += 75
	g.run.signs = append(g.run.signs, sg.prop)
	sy := sg.y + math.Sin(sg.phase)*16
	if s.celebrateTicks < 44 {
		s.celebrateTicks = 44
	}
	if sg.measStyle != l8StyleNormal {
		g.triggerNextMeasureStyle(sg.measStyle, sg.x, sy)
	} else if sg.flourish == l8BreakDuoCut {
		g.triggerDuoFlourish(sg.soloSlot, sg.duoSlot, l8PlayerSoloBars, sg.x, sy)
	} else if sg.flourish == l8BreakSoloCut {
		slot := l8VoiceSlot(s.signCycle % int(l8NumSlots))
		if sg.hasSoloSlot {
			slot = sg.soloSlot
		}
		g.triggerFlourish(sg.flourish, slot, l8PlayerSoloBars, sg.x, sy, true)
	} else {
		g.activateMod(sg.mod, sg.x, sy, false)
	}
}

func (g *game) advanceMovement(ix, iy float64) {
	s := g.l8
	if s == nil || s.movement >= 4 || s.ending != l8EndNone {
		return
	}
	s.movement++
	s.movementBars = 0
	s.jumpStrain = 0
	s.celebrateTicks = 54
	g.run.roosters++
	g.score += 150
	spec := chamber.Movement(s.movement)
	s.scrollVX = -spec.ScrollSpeed
	// Current measure finishes cleanly; old next-measure notes dissolve and the new movement blooms behind a double barline!
	s.rearrangeFromNextMeasure(true, fmt.Sprintf("%s · %s", spec.Roman, spec.Name))

	pearl := color.RGBA{244, 228, 192, 255}
	s.setBanner(fmt.Sprintf("%s · %s!", spec.Roman, spec.Name))
	s.emitImpact(ix, iy, fmt.Sprintf("%s · %s!", spec.Roman, spec.Name), pearl, pearl)
	s.slotPulse[l8SlotPerc] = 1.0
	s.slotPulse[l8SlotViolin] = 1.0

	if g.sound != nil {
		g.sound.playEvents([]string{"rooster_tinkle_in", "one_up"}, 7)
	}
	chd := spec.Chords[0]
	sh := s.keyShift
	s.queueFlourish(0, chamber.InstContrabass, chd.Bass+sh, 108, 66, false, l8SlotBass)
	s.queueFlourish(4, chamber.InstCello, chd.Cello+sh, 108, 64, true, l8SlotCello)
	s.queueFlourish(9, chamber.InstViola, chd.Viola+sh, 104, 62, true, l8SlotCello)
	s.queueFlourish(14, chamber.InstViolin, pitchInRange(chd.Tones[2]+sh, 69, 81), 112, 72, true, l8SlotViolin)
}

func (g *game) activateMod(kind l8ModKind, x, y float64, fromOrb bool) {
	s := g.l8
	if s == nil {
		return
	}
	// Restore previous key shift cleanly before switching modifier.
	if s.keyShift != 0 {
		s.transposeQueuedNotes(-s.keyShift)
		s.keyShift = 0
	}
	s.modKind = kind
	s.modTicks = 15 * 60
	s.jumpStrain = 0
	if s.celebrateTicks < 46 {
		s.celebrateTicks = 46
	}
	if fromOrb {
		g.run.l8Orbs++
	}
	g.score += 50
	if g.sound != nil {
		g.sound.playEvents([]string{"power_up"}, 7)
	}
	chd := s.currentChord()
	switch kind {
	case l8ModEcho:
		clr := color.RGBA{164, 194, 242, 255}
		s.setBanner("VELVET ECHO! Lush string echoes & silky sustain!")
		s.emitImpact(x, y, "VELVET ECHO!", clr, clr)
		s.queueFlourish(0, chamber.InstCello, chd.Cello, 104, 78, true, l8SlotCello)
		s.queueFlourish(3, chamber.InstViola, chd.Viola, 96, 76, true, l8SlotCello)
		vTop := pitchInRange(chd.Tones[2], 67, 79)
		s.queueFlourish(6, chamber.InstViolin, vTop, 110, 68, true, l8SlotViolin)
		s.queueEchoPair(chamber.InstViolin, vTop, 104, 58, true, l8SlotViolin, false)
	case l8ModKeyShift:
		s.keyShift = 5
		s.transposeQueuedNotes(5)
		clr := color.RGBA{226, 152, 186, 255}
		s.setBanner("KEY SHIFT +5! Bold modulation upward!")
		s.emitImpact(x, y, "KEY SHIFT +5!", clr, clr)
		s.queueFlourish(0, chamber.InstCello, pitchInRange(chd.Tones[0]+5, 45, 62), 108, 48, true, l8SlotCello)
		s.queueFlourish(4, chamber.InstViola, pitchInRange(chd.Tones[1]+5, 55, 69), 104, 48, true, l8SlotCello)
		s.queueFlourish(8, chamber.InstViolin, pitchInRange(chd.Tones[2]+5, 67, 81), 112, 54, true, l8SlotViolin)
		s.queueFlourish(12, chamber.InstPizzicato, pitchInRange(chd.Tones[0]+5, 62, 76), 102, 26, false, l8SlotViolin)
	case l8ModHarpRiver:
		clr := color.RGBA{112, 218, 196, 255}
		s.setBanner("PIZZICATO RUSH! Plucked string arpeggios!")
		s.emitImpact(x, y, "PIZZICATO RUSH!", clr, clr)
		s.slotPulse[l8SlotViolin] = 1.0
		s.rearrangeFromNextMeasure(false, "")
		for i := 0; i < 4; i++ {
			pc := chd.Tones[i%len(chd.Tones)]
			s.queueFlourish(i*4, chamber.InstPizzicato, pitchInRange(pc, 58+int32(i*3), 78), 108, 28, false, l8SlotViolin)
		}
	case l8ModShimmer:
		clr := color.RGBA{184, 236, 248, 255}
		s.setBanner("STARLIGHT SHIMMER! Celestial octave harmonics!")
		s.emitImpact(x, y, "STARLIGHT SHIMMER!", clr, clr)
		s.queueShimmerCascade(pitchInRange(chd.Tones[2]+s.keyShift, 64, 76), 102, l8SlotViolin, false)
		if s.meteorTicks < 5*60 {
			s.meteorTicks = 5 * 60
		}
	case l8ModTremolo:
		clr := color.RGBA{204, 184, 248, 255}
		s.setBanner("SKY TREMOLO! Soaring post-rock string waves!")
		s.emitImpact(x, y, "SKY TREMOLO!", clr, clr)
		s.queueTremoloWave(pitchInRange(chd.Tones[2]+s.keyShift, 64, 76), 104, chd, s.keyShift, l8SlotViolin, false)
		if s.auroraTicks < 6*60 {
			s.auroraTicks = 6 * 60
		}
	case l8ModHorizon:
		clr := color.RGBA{244, 198, 152, 255}
		s.setBanner("HORIZON BLOOM! Vast cathedral string drone!")
		s.emitImpact(x, y, "HORIZON BLOOM!", clr, clr)
		s.queueHorizonBed(chd, s.keyShift, false)
		s.spawnSkyLanterns(6)
		s.spawnMidPlants(4)
	}
}

func (g *game) catchLantern(l *l8Lantern) {
	s := g.l8
	if s == nil || l == nil || l.caught {
		return
	}
	l.caught = true
	ly := l.y + math.Sin(l.phase)*20
	s.discord = math.Max(0, s.discord-l8GoatDiscordStep)
	if s.discord < 0.001 {
		s.discord = 0
	}
	s.goatCurse = l8CurseNone
	s.curseTicks = 0
	s.swirlyEyes = false
	s.jumpStrain = 0
	if s.celebrateTicks < 52 {
		s.celebrateTicks = 52
	}
	if g.l8Ensemble != nil {
		g.l8Ensemble.ResetAllDetune()
	}
	g.run.l8Lanterns++
	if l.spriteName != "" {
		g.run.objects = append(g.run.objects, sceneProp{kind: propObject, spriteName: l.spriteName, fromL8: true})
	}
	g.score += 50
	warmIvory := color.RGBA{242, 224, 184, 255}
	s.emitImpact(l.x, ly, "RETUNED!", warmIvory, warmIvory)
	if s.discord > 0 {
		s.setBanner("RETUNED! Discord eased (-1 goat)!")
	} else {
		s.setBanner("RETUNED! Harmony & clear eyes restored!")
	}
	if g.sound != nil {
		g.sound.playEvents([]string{"life_appear"}, 7)
	}
	chd := s.currentChord()
	sh := s.keyShift
	s.queueFlourish(0, chamber.InstContrabass, chd.Bass+sh, 108, 76, false, l8SlotBass)
	s.queueFlourish(3, chamber.InstCello, chd.Cello+sh, 106, 76, true, l8SlotCello)
	s.queueFlourish(6, chamber.InstViola, chd.Viola+sh, 102, 74, true, l8SlotCello)
	s.queueFlourish(10, chamber.InstViolin, pitchInRange(chd.Tones[0]+sh, 69, 81), 108, 72, true, l8SlotViolin)
}

// ---------- Audio lifecycle helpers ----------

func (g *game) syncL8PlayerVolume() {
	if g.l8Player == nil {
		return
	}
	vol := 1.0
	if g.sound != nil {
		if g.sound.isMuted() {
			vol = 0
		} else {
			vol = g.sound.masterVolume()
		}
	}
	g.l8Player.SetVolume(vol)
}

func (g *game) ensureL8Ensemble() {
	if g.l8Ensemble != nil {
		return
	}
	var sf *meltysynth.SoundFont
	if g.sound != nil && g.sound.quartet != nil && g.sound.quartet.sf != nil {
		sf = g.sound.quartet.sf
	} else if len(quartetSF2) > 0 {
		parsed, err := meltysynth.NewSoundFont(bytes.NewReader(quartetSF2))
		if err != nil {
			return
		}
		sf = parsed
	} else {
		return
	}
	g.l8Ensemble = chamber.NewEnsemble(sf, g.controls().isMobile())
	if g.sound != nil && g.sound.ctx != nil {
		if p, err := g.sound.ctx.NewPlayer(g.l8Ensemble); err == nil {
			p.SetBufferSize(140 * time.Millisecond)
			g.l8Player = p
			g.syncL8PlayerVolume()
			p.Play()
		}
	}
}

func (g *game) startL8Audio(gain float64) {
	g.ensureL8Ensemble()
	if g.l8Ensemble != nil {
		g.l8Ensemble.HardStopAll()
		g.l8Ensemble.ResetAllVolumes()
		g.l8Ensemble.SetMasterGain(gain)
	}
	g.syncL8PlayerVolume()
	if g.l8Player != nil && !g.l8Player.IsPlaying() {
		g.l8Player.Play()
	}
}

func (g *game) stopL8Audio() {
	if g.l8Ensemble != nil {
		g.l8Ensemble.HardStopAll()
	}
	if g.l8Player != nil {
		g.l8Player.Pause()
	}
}

// ---------- game lifecycle hooks for Level 8 ----------

func (g *game) enterLevel8() {
	if g.sound != nil {
		g.sound.stopMusic()
		g.sound.stopAllVO()
		g.sound.setClassicMode(false)
	}
	g.startL8Audio(l8LiveBaseGain)
	g.level = 8
	g.l8 = newLevel8State(g.controls().isMobile())
	g.l8.preIntroTicks = 195
	g.l8.preIntroVoiced = false
	g.l8.introTicks = l8IntroDurTicks
	g.l8.banner = ""
	g.l8.bannerTick = 0
	// Keep all 4 chamber voices balanced at ResetAllVolumes() (118) during the intro flourishes;
	// applyLiveMix runs right when the countdown completes.
	g.l8Composition = chamber.Composition{Title: "Donkey Suite No. 1"}
	g.phase = phaseComposer
	g.exportStatus = ""
	g.exportStatusTicks = 0
	g.exportBusy = false
	g.exportDoneCh = nil
	g.exportSpinnerTicks = 0
	g.exportSuccessTicks = 0
	if g.assets != nil {
		g.assets.setLevelTheme(1)
		g.assets.loadLevel8Art()
	}
}

func (g *game) finishLevel8() {
	won := g.l8 == nil || g.l8.ending != l8EndCollapse
	if g.l8 != nil {
		g.l8Composition.TotalTicks = g.l8.ticks
	}
	g.stopL8Audio()
	g.enterFinale(won)
}

func (g *game) catchEncore(e *l8EncoreActor) {
	s := g.l8
	if s == nil || e == nil || e.caught {
		return
	}
	e.caught = true
	if s.finaleTier < 3 {
		s.finaleTier++
	}
	ey := e.y
	if ey <= 0 {
		ey = e.baseY + math.Sin(e.phase)*68
	}
	s.encoreMeterVel += 3.8
	s.encoreMeterFlash = 52
	s.celebrateTicks = 78
	s.launchFireworks(3)
	if g.sound != nil {
		g.sound.playEvents([]string{"l8_fw_launch"}, 8)
	}
	g.score += 175
	s.jumpStrain = 0
	if g.sound != nil {
		g.sound.playEvents([]string{"rooster_tinkle_in", "ping_gold_0_4"}, 8)
	}
	chd := s.currentChord()
	sh := s.keyShift
	s.queueFlourish(0, chamber.InstCello, pitchInRange(chd.Tones[0]+sh, 45, 62), 112, 42, true, l8SlotCello)
	s.queueFlourish(4, chamber.InstViola, pitchInRange(chd.Tones[1]+sh, 55, 69), 110, 44, true, l8SlotCello)
	s.queueFlourish(8, chamber.InstViolin, pitchInRange(chd.Tones[2]+sh, 69, 81), 118, 56, true, l8SlotViolin)
	s.queueFlourish(12, chamber.InstPizzicato, pitchInRange(chd.Tones[0]+sh, 62, 76), 114, 28, false, l8SlotPerc)

	gold := color.RGBA{246, 222, 148, 255}
	ivory := color.RGBA{252, 244, 222, 255}
	pop := fmt.Sprintf("FINALE ROOSTER LV %d!", s.finaleTier)
	if s.finaleTier >= 3 {
		pop = "FINALE ROOSTER MAX!"
	}
	s.emitImpact(e.x, ey, pop, gold, ivory)
	s.emitSparkles(e.x, ey, 30, gold)
	s.setBanner(fmt.Sprintf("FINALE ROOSTER! Intensity Lv %d unlocked!", s.finaleTier))
}

func (g *game) fireWinCodaChord(stage int) {
	s := g.l8
	if s == nil {
		return
	}
	s.winCodaStage = stage
	tier := s.finaleTier
	emit := func(slot l8VoiceSlot, inst chamber.InstrumentID, midi, vel int32, dur int, slur bool, vis bool, offsetX float64) {
		if g.l8Ensemble != nil {
			g.l8Ensemble.Trigger(inst, midi, vel, dur, slur)
		}
		g.l8Composition.Events = append(g.l8Composition.Events, chamber.RecordedEvent{
			Tick: s.ticks, Inst: inst, Midi: midi, Vel: vel, DurTicks: dur, Slurred: slur,
		})
		s.slotPulse[slot] = 1.0
		if vis {
			s.addSongNoteEx(slot, inst, l8PlayheadX+offsetX, midi, dur, vel, true, false, false)
			nt := &s.songNotes[len(s.songNotes)-1]
			nt.played = true
			nt.visAlpha = 1.0
			nt.flash = 24
		}
	}
	ivory := color.RGBA{248, 240, 222, 255}
	gold := color.RGBA{244, 218, 146, 255}
	rose := color.RGBA{238, 186, 172, 255}

	emitG := func(withHarp bool) {
		emit(l8SlotBass, chamber.InstContrabass, 43, 114, 72, false, true, 0)
		emit(l8SlotCello, chamber.InstCello, 50, 110, 72, true, true, 14)
		emit(l8SlotCello, chamber.InstViola, 59, 106, 72, true, false, 0)
		emit(l8SlotViolin, chamber.InstViolin, 67, 114, 76, true, true, 28)
		for i, pm := range []int32{55, 59, 62, 67} {
			emit(l8SlotPerc, chamber.InstPizzicato, pm, 106, 28, false, i%2 == 0, float64(i*24))
		}
		if withHarp {
			for i, hm := range []int32{62, 67, 71} {
				emit(l8SlotPerc, chamber.InstHarp, hm, 106, 48, false, false, float64(i*20))
			}
		}
		s.setBanner("GRAND FINALE — SUBDOMINANT LIFT...")
		s.emitImpact(worldW/2, 290, "", ivory, ivory)
	}
	emitBm := func(withHarp, withTimp bool) {
		emit(l8SlotBass, chamber.InstContrabass, 35, 116, 74, false, true, 24)
		emit(l8SlotBass, chamber.InstContrabass, 47, 112, 74, false, false, 0)
		emit(l8SlotCello, chamber.InstCello, 54, 112, 74, true, true, 38)
		emit(l8SlotCello, chamber.InstViola, 59, 108, 74, true, false, 0)
		emit(l8SlotViolin, chamber.InstViolin, 71, 116, 76, true, true, 52)
		for i, pm := range []int32{59, 62, 66, 71} {
			emit(l8SlotPerc, chamber.InstPizzicato, pm, 108, 28, false, i%2 == 0, float64(24+i*22))
		}
		if withHarp {
			for i, hm := range []int32{59, 62, 66, 71} {
				emit(l8SlotPerc, chamber.InstHarp, hm, 108, 52, false, false, float64(24+i*18))
			}
		}
		if withTimp {
			emit(l8SlotPerc, chamber.InstTimpani, 47, 112, 60, false, false, 0)
		}
		s.setBanner("GRAND FINALE — RISING DRAMA!")
		s.emitImpact(worldW/2, 275, "RISING DRAMA!", rose, ivory)
	}
	emitEm7 := func() {
		emit(l8SlotBass, chamber.InstContrabass, 40, 118, 76, false, true, 48)
		emit(l8SlotCello, chamber.InstCello, 47, 114, 76, true, false, 0)
		emit(l8SlotCello, chamber.InstCello, 55, 114, 76, true, true, 62)
		emit(l8SlotCello, chamber.InstViola, 59, 110, 76, true, false, 0)
		emit(l8SlotViolin, chamber.InstViolin, 71, 116, 78, true, true, 76)
		emit(l8SlotViolin, chamber.InstViolin, 76, 116, 78, true, true, 88)
		for i, hm := range []int32{59, 64, 67, 71} {
			emit(l8SlotPerc, chamber.InstHarp, hm, 112, 56, false, i%2 == 0, float64(48+i*18))
		}
		s.setBanner("GRAND FINALE — OVATION SWELL!")
		s.emitImpact(worldW/2, 268, "OVATION SWELL!", gold, ivory)
	}
	emitBb := func() {
		emit(l8SlotBass, chamber.InstContrabass, 34, 122, 80, false, true, 64)
		emit(l8SlotBass, chamber.InstContrabass, 46, 118, 80, false, false, 0)
		emit(l8SlotCello, chamber.InstCello, 50, 116, 80, true, true, 76)
		emit(l8SlotCello, chamber.InstCello, 53, 114, 80, true, false, 0)
		emit(l8SlotCello, chamber.InstViola, 58, 112, 80, true, false, 0)
		emit(l8SlotViolin, chamber.InstViolin, 70, 120, 82, true, true, 90)
		emit(l8SlotViolin, chamber.InstViolin, 74, 122, 82, true, true, 102)
		emit(l8SlotPerc, chamber.InstTimpani, 46, 120, 62, false, false, 0)
		for i, hm := range []int32{58, 62, 65, 70} {
			emit(l8SlotPerc, chamber.InstHarp, hm, 114, 60, false, i%2 == 0, float64(64+i*18))
		}
		emit(l8SlotViolin, chamber.InstChoir, 70, 114, 82, true, true, 96)
		g.shakeTicks = 8
		s.setBanner("GRAND FINALE — APOTHEOSIS LIFT!")
		s.emitImpact(worldW/2, 260, "APOTHEOSIS LIFT!", gold, ivory)
	}
	emitA7 := func(label string, withOctave bool, withHarpChoir bool, withTimp bool) {
		emit(l8SlotBass, chamber.InstContrabass, 45, 118, 76, false, true, 40)
		emit(l8SlotCello, chamber.InstCello, 52, 114, 76, true, true, 54)
		emit(l8SlotCello, chamber.InstViola, 61, 110, 76, true, false, 0)
		emit(l8SlotViolin, chamber.InstViolin, 67, 110, 44, true, false, 0)
		emit(l8SlotViolin, chamber.InstViolin, 69, 118, 78, true, true, 68)
		if withOctave {
			emit(l8SlotViolin, chamber.InstViolin, 73, 120, 78, true, true, 82)
		}
		for i, pm := range []int32{57, 61, 64, 69} {
			emit(l8SlotPerc, chamber.InstPizzicato, pm, 110, 28, false, i%2 == 0, float64(40+i*24))
		}
		if withHarpChoir {
			for i, hm := range []int32{57, 61, 64, 69, 73} {
				emit(l8SlotPerc, chamber.InstHarp, hm, 114, 58, false, false, float64(40+i*16))
			}
			emit(l8SlotViolin, chamber.InstChoir, 69, 116, 76, true, false, 0)
			emit(l8SlotViolin, chamber.InstChoir, 73, 118, 76, true, true, 76)
		}
		if withTimp {
			emit(l8SlotPerc, chamber.InstTimpani, 45, 122, 34, false, false, 0)
			emit(l8SlotPerc, chamber.InstTimpani, 45, 124, 54, false, false, 0)
			emit(l8SlotViolin, chamber.InstChoir, 76, 118, 76, true, false, 0)
		}
		s.setBanner("GRAND FINALE — " + label)
		s.emitImpact(worldW/2, 265, label, gold, gold)
	}
	emitD := func(title string, bonus int, shake int, withHighVln, withHarpChoir, withTimp bool) {
		emit(l8SlotBass, chamber.InstContrabass, 38, 124, 180, false, true, 90)
		emit(l8SlotCello, chamber.InstCello, 45, 118, 180, true, true, 108)
		emit(l8SlotCello, chamber.InstCello, 50, 118, 180, true, false, 0)
		emit(l8SlotCello, chamber.InstViola, 54, 114, 180, true, false, 0)
		emit(l8SlotCello, chamber.InstViola, 57, 114, 180, true, false, 0)
		emit(l8SlotViolin, chamber.InstViolin, 74, 124, 180, true, true, 128)
		emit(l8SlotViolin, chamber.InstViolin, 78, 124, 180, true, true, 146)
		if withHighVln {
			emit(l8SlotViolin, chamber.InstViolin, 81, 126, 180, true, true, 162)
		}
		for i, pm := range []int32{62, 66, 69, 74} {
			emit(l8SlotPerc, chamber.InstPizzicato, pm, 114, 34, false, true, float64(90+i*28))
		}
		if withHarpChoir {
			for i, hm := range []int32{62, 66, 69, 74, 78, 81} {
				emit(l8SlotPerc, chamber.InstHarp, hm, 118, 140, false, false, float64(90+i*16))
			}
			emit(l8SlotViolin, chamber.InstChoir, 74, 120, 180, true, true, 134)
			emit(l8SlotViolin, chamber.InstChoir, 78, 122, 180, true, true, 152)
		}
		if withTimp {
			emit(l8SlotPerc, chamber.InstTimpani, 38, 126, 120, false, false, 0)
			emit(l8SlotViolin, chamber.InstChoir, 81, 124, 180, true, false, 0)
		}
		g.shakeTicks = shake
		s.setBanner(fmt.Sprintf("%s +%d", title, bonus))
		s.emitImpact(worldW/2, 280, fmt.Sprintf("%s +%d", title, bonus), gold, ivory)
		s.emitSparkles(worldW*0.30, 260, 28, gold)
		s.emitSparkles(worldW*0.50, 220, 34, ivory)
		s.emitSparkles(worldW*0.70, 260, 28, gold)
		if g.sound != nil {
			g.sound.playEvents([]string{"one_up", "rooster_tinkle_in"}, 7)
		}
	}

	switch tier {
	case 0:
		switch stage {
		case 1:
			emitG(false)
		case 2:
			emitA7("CRESCENDO!", false, false, false)
		case 3:
			emitD("SYMPHONY COMPLETE!", 500, 12, false, false, false)
		}
	case 1:
		switch stage {
		case 1:
			emitG(false)
		case 2:
			emitBm(false, false)
		case 3:
			emitA7("CRESCENDO!", true, false, false)
		case 4:
			emitD("DRAMATIC FINALE!", 750, 14, true, false, false)
		}
	case 2:
		switch stage {
		case 1:
			emitG(true)
		case 2:
			emitBm(true, false)
		case 3:
			emitEm7()
		case 4:
			emitA7("SOARING CLIMAX!", true, true, false)
		case 5:
			emitD("SYMPHONIC OVATION!", 1000, 16, true, true, false)
		}
	default:
		switch stage {
		case 1:
			emitG(true)
		case 2:
			emitBm(true, true)
		case 3:
			emitEm7()
		case 4:
			emitBb()
		case 5:
			emitA7("GRAND CRESCENDO!", true, true, true)
		case 6:
			emitD("GRAND APOTHEOSIS!", 1500, 20, true, true, true)
		case 7: // Crisp orchestral button stinger
			emit(l8SlotBass, chamber.InstContrabass, 38, 127, 140, false, true, 120)
			emit(l8SlotCello, chamber.InstCello, 50, 124, 140, true, true, 134)
			emit(l8SlotViolin, chamber.InstViolin, 74, 127, 140, true, true, 148)
			emit(l8SlotViolin, chamber.InstViolin, 78, 127, 140, true, false, 0)
			emit(l8SlotPerc, chamber.InstTimpani, 38, 127, 120, false, false, 0)
			emit(l8SlotPerc, chamber.InstPizzicato, 74, 124, 48, false, true, 162)
			g.shakeTicks = 10
			s.emitSparkles(worldW*0.50, 250, 42, gold)
			s.emitSparkles(worldW*0.25, 220, 24, ivory)
			s.emitSparkles(worldW*0.75, 220, 24, ivory)
		}
	}
}

func (g *game) beginWinEnding() {
	s := g.l8
	s.ending = l8EndWin
	s.endingTicks = 0
	s.winFired = true
	s.discord = 0
	s.goatCurse = l8CurseNone
	s.curseTicks = 0
	s.swirlyEyes = false
	s.jumpStrain = 0
	s.flourish = nil
	s.flourishMode = l8BreakNone
	g.run.l8SymphonyWon = true
	g.run.l8FinaleTier = s.finaleTier
	switch s.finaleTier {
	case 1:
		s.winDurTicks = 360
		g.score += 750
	case 2:
		s.winDurTicks = 432
		g.score += 1000
	case 3:
		s.winDurTicks = 510
		g.score += 1500
	default:
		s.winDurTicks = l8WinDurTicks
		g.score += 500
	}

	// Banish all active goats away and dissolve remaining sky items into ivory-gold sparkles.
	ivory := color.RGBA{248, 240, 222, 255}
	for i := range s.goats {
		gt := &s.goats[i]
		gt.triggered = true
		gt.vaulted = true
		gt.vx = 280
		s.emitSparkles(gt.x, gt.y, 12, ivory)
	}
	for _, b := range s.birds {
		if !b.caught {
			s.emitSparkles(b.x, b.y, 6, ivory)
		}
	}
	s.birds = nil
	for _, rel := range s.relics {
		if !rel.caught {
			s.emitSparkles(rel.x, rel.y, 6, ivory)
		}
	}
	s.relics = nil
	for _, sg := range s.signs {
		if !sg.caught {
			s.emitSparkles(sg.x, sg.y, 6, ivory)
		}
	}
	s.signs = nil
	for _, o := range s.orbs {
		if !o.caught {
			s.emitSparkles(o.x, o.y, 6, ivory)
		}
	}
	s.orbs = nil
	for _, r := range s.roosters {
		if !r.caught {
			s.emitSparkles(r.x, r.y, 6, ivory)
		}
	}
	s.roosters = nil
	s.encores = nil

	if g.l8Ensemble != nil {
		g.l8Ensemble.ResetAllDetune()
		g.l8Ensemble.ApplyPitchDrop(chamber.InstContrabass, 0, 1.0)
		g.l8Ensemble.ApplyPitchDrop(chamber.InstCello, 0, 1.0)
		g.l8Ensemble.ApplyPitchDrop(chamber.InstViolin, 0, 1.0)
		g.l8Ensemble.SetVolume(chamber.InstContrabass, 126)
		g.l8Ensemble.SetVolume(chamber.InstCello, 124)
		g.l8Ensemble.SetVolume(chamber.InstViola, 120)
		g.l8Ensemble.SetVolume(chamber.InstViolin, 127)
		g.l8Ensemble.SetVolume(chamber.InstPizzicato, 122)
		if s.finaleTier >= 2 {
			g.l8Ensemble.SetVolume(chamber.InstHarp, 122)
			g.l8Ensemble.SetVolume(chamber.InstChoir, 120)
		}
		if s.finaleTier >= 3 {
			g.l8Ensemble.SetVolume(chamber.InstTimpani, 122)
		}
	}
	g.fireWinCodaChord(1)
}

func (g *game) beginCollapseEnding() {
	s := g.l8
	s.ending = l8EndCollapse
	s.endingTicks = 0
	s.lastStabTick = -30
	s.flourish = nil
	s.setBanner("THE GOAT PULLS THE SONG INTO DISCORD...")
	s.goats = []l8GoatActor{{x: worldW - 80, y: 500, vx: -140, active: true, scale: 1.85, phase: l8GoatCharge, chargeVX: -140}}
	g.shakeTicks = 24
	if g.sound != nil {
		g.sound.playEvents([]string{"pw_crash", "classic_bong"}, 7)
	}
}

func (g *game) updateLevel8() {
	s := g.l8
	if s == nil {
		g.enterLevel8()
		return
	}
	g.frames++
	if s.bannerTick > 0 {
		s.bannerTick--
	}
	if s.hitFlashTicks > 0 {
		s.hitFlashTicks--
	}
	for i := range s.slotPulse {
		s.slotPulse[i] = math.Max(0, s.slotPulse[i]-0.04)
	}
	if s.goatBumpTicks > 0 {
		s.goatBumpTicks--
	}
	if s.celebrateTicks > 0 {
		s.celebrateTicks--
	}
	if s.goatHitFlash > 0 {
		s.goatHitFlash--
	}
	if s.chorusMagnetTicks > 0 {
		s.chorusMagnetTicks--
	}
	if s.chorusMagnetFlash > 0 {
		s.chorusMagnetFlash--
	}
	for i := range s.goats {
		if s.goats[i].recoilTicks > 0 {
			s.goats[i].recoilTicks--
		}
	}
	if g.l8Ensemble != nil {
		g.l8Ensemble.Tick()
	}

	aliveR := s.rings[:0]
	for i := range s.rings {
		r := &s.rings[i]
		r.life--
		if r.life > 0 {
			aliveR = append(aliveR, *r)
		}
	}
	s.rings = aliveR

	aliveP := s.popups[:0]
	for i := range s.popups {
		p := &s.popups[i]
		p.y += p.vy * stepSec
		p.vy *= 0.94
		p.life--
		if p.life > 0 {
			aliveP = append(aliveP, *p)
		}
	}
	s.popups = aliveP

	aliveSp := s.sparkles[:0]
	for i := range s.sparkles {
		sp := &s.sparkles[i]
		sp.x += sp.vx * stepSec
		sp.y += sp.vy * stepSec
		sp.vy += 90 * stepSec
		sp.life--
		if sp.life > 0 {
			aliveSp = append(aliveSp, *sp)
		}
	}
	s.sparkles = aliveSp
	fwBursts, spawnedMeteor := s.updateSkySpectacles()
	if fwBursts > 0 && g.sound != nil {
		g.sound.playEvents([]string{"l8_fw_burst"}, 8)
	}
	if spawnedMeteor {
		s.meteorSoundCount++
		if s.meteorSoundCount%3 == 0 {
			chd := s.currentChord()
			s.queueFlourish(0, chamber.InstHarp, pitchInRange(chd.Tones[2]+s.keyShift+12, 72, 84), 52, 34, false, l8SlotPerc)
		}
	}

	if g.handleLevel8Input() {
		return
	}

	if s.preIntroTicks > 0 {
		if !s.preIntroVoiced {
			s.preIntroVoiced = true
			g.events = append(g.events, "level_announce")
			if g.sound != nil {
				g.sound.playEvents([]string{"level_announce"}, 8)
			}
		}
		s.donkeyY = 0
		s.donkeyVY = 0
		if s.preIntroTicks > 1 {
			s.preIntroTicks--
		} else if !g.sound.anyVOPlaying() {
			s.preIntroTicks = 0
		}
		return
	}

	if s.introTicks > 0 {
		elapsed := l8IntroDurTicks - s.introTicks
		for _, cue := range l8IntroCues {
			if cue.elapsed == elapsed {
				if g.l8Ensemble != nil {
					g.l8Ensemble.Trigger(cue.inst, cue.midi, cue.vel, cue.dur, cue.slurred)
				}
				s.slotPulse[cue.slot] = 1.0
			}
		}
		if elapsed == 356 && g.l8Ensemble != nil {
			g.l8Ensemble.ReleaseAllSoft()
		}
		switch elapsed {
		case 360, 408:
			g.events = append(g.events, "l8_beep_low")
			if g.sound != nil {
				g.sound.playEvents([]string{"l8_beep_low"}, 8)
			}
		case 456:
			g.events = append(g.events, "l8_beep_hi")
			if g.sound != nil {
				g.sound.playEvents([]string{"l8_beep_hi"}, 8)
			}
		}
		s.donkeyY = 0
		s.donkeyVY = 0
		s.introTicks--
		if s.introTicks == 0 {
			s.applyLiveMix(g.l8Ensemble)
			s.setBanner("PURE STRINGS — Feel the rhythm & practice soaring!")
		}
		return
	}

	if s.ending == l8EndWin {
		dur := s.winDurTicks
		if dur <= 0 {
			dur = l8WinDurTicks
		}
		s.endingTicks++
		s.ticks++
		prog := float64(s.endingTicks) / float64(dur)
		decel := math.Max(0.05, 0.35*(1.0-prog))
		s.scrollX -= s.scrollVX * decel * stepSec
		// Glide Donkey into a triumphant mid-sky hover.
		targetY := -190.0 - 35.0*math.Sin(prog*math.Pi)
		s.donkeyY += (targetY - s.donkeyY) * 0.06
		// Banish defeated goats upward & rightward off screen.
		aliveG := s.goats[:0]
		for i := range s.goats {
			gt := &s.goats[i]
			gt.x += gt.vx * stepSec
			gt.y -= 4.2
			gt.rot += 0.28
			if gt.x < worldW+180 && gt.y > -180 {
				aliveG = append(aliveG, *gt)
			}
		}
		s.goats = aliveG
		for i := range s.songNotes {
			s.songNotes[i].visY -= 0.45
		}
		for i := range s.slotPulse {
			s.slotPulse[i] = math.Max(s.slotPulse[i], 0.35+0.25*math.Sin(float64(s.endingTicks)*0.12+float64(i)))
		}
		switch s.finaleTier {
		case 0:
			if s.endingTicks == 55 {
				g.fireWinCodaChord(2)
			} else if s.endingTicks == 118 {
				g.fireWinCodaChord(3)
			}
		case 1:
			if s.endingTicks == 55 {
				g.fireWinCodaChord(2)
			} else if s.endingTicks == 112 {
				g.fireWinCodaChord(3)
			} else if s.endingTicks == 172 {
				g.fireWinCodaChord(4)
			}
		case 2:
			if s.endingTicks == 52 {
				g.fireWinCodaChord(2)
			} else if s.endingTicks == 104 {
				g.fireWinCodaChord(3)
			} else if s.endingTicks == 158 {
				g.fireWinCodaChord(4)
			} else if s.endingTicks == 220 {
				g.fireWinCodaChord(5)
			}
		default:
			if s.endingTicks == 50 {
				g.fireWinCodaChord(2)
			} else if s.endingTicks == 100 {
				g.fireWinCodaChord(3)
			} else if s.endingTicks == 152 {
				g.fireWinCodaChord(4)
			} else if s.endingTicks == 208 {
				g.fireWinCodaChord(5)
			} else if s.endingTicks == 272 {
				g.fireWinCodaChord(6)
			} else if s.endingTicks == 345 {
				g.fireWinCodaChord(7)
			}
		}
		fountainStart := 120 + s.finaleTier*46
		fountainEnd := dur - 60
		if s.endingTicks >= fountainStart && s.endingTicks <= fountainEnd && s.endingTicks%22 == 0 {
			xs, cy, _ := s.medallionLayout()
			gold := color.RGBA{244, 218, 146, 255}
			cnt := 8 + s.finaleTier*4
			for _, mx := range xs {
				s.emitSparkles(mx, cy-18, cnt, gold)
			}
		}
		if prog > 0.74 && g.l8Ensemble != nil {
			gain := l8LiveBaseGain * math.Max(0, 1.0-(prog-0.74)/0.26)
			g.l8Ensemble.SetMasterGain(gain)
		}
		if s.endingTicks >= dur {
			g.l8Composition.TotalTicks = s.ticks
			g.stopL8Audio()
			g.enterFinale(true)
		}
		return
	}
	if s.ending == l8EndCollapse {
		s.endingTicks++
		prog := float64(s.endingTicks) / float64(l8ColDurTicks)
		if prog > 1 {
			prog = 1
		}
		// Visually melt/droop all remaining score notes downward as the Goat collapses the piece
		for i := range s.songNotes {
			nt := &s.songNotes[i]
			nt.targetY += 2.2
			nt.visY += (nt.targetY - nt.visY) * 0.16
		}
		for i := range s.goats {
			gt := &s.goats[i]
			gt.x += gt.vx * stepSec
			if gt.x < l8PlayheadX+110 {
				gt.x = l8PlayheadX + 110
				gt.vx = 0
			}
		}
		if g.l8Ensemble != nil {
			drop := -7200.0 * prog
			g.l8Ensemble.ApplyPitchDrop(chamber.InstContrabass, drop, 0.14)
			g.l8Ensemble.ApplyPitchDrop(chamber.InstCello, drop*0.92, 0.14)
			g.l8Ensemble.ApplyPitchDrop(chamber.InstViolin, drop*1.08, 0.14)
			if s.endingTicks < 180 && s.endingTicks-s.lastStabTick >= 28 {
				s.lastStabTick = s.endingTicks
				g.l8Ensemble.Trigger(chamber.InstContrabass, 38, 102, 46, false)
				g.l8Ensemble.Trigger(chamber.InstCello, 44, 100, 46, false)
				g.l8Ensemble.Trigger(chamber.InstViolin, 65, 98, 44, false)
				g.l8Ensemble.Trigger(chamber.InstPiano, 61, 106, 40, false)
				g.l8Ensemble.Trigger(chamber.InstPiano, 67, 104, 40, false)
				g.l8Ensemble.Trigger(chamber.InstTimpani, 41, 104, 34, false)
				g.shakeTicks = 6
			}
			gain := l8LiveBaseGain * math.Pow(1.0-prog, 1.4)
			g.l8Ensemble.SetMasterGain(gain)
		}
		if s.endingTicks >= l8ColDurTicks {
			g.l8Composition.TotalTicks = s.ticks
			g.stopL8Audio()
			g.enterFinale(false)
		}
		return
	}

	s.ticks++
	baseSpeed := s.currentMovement().ScrollSpeed
	targetMult := 1.0
	warpSlew := 0.08
	switch s.goatCurse {
	case l8CurseDrag:
		// Heavy syrupy turntable slowdown
		targetMult = 0.42 + 0.05*math.Sin(float64(s.ticks)*0.05)
		warpSlew = 0.06
	case l8CurseShatter:
		// Elastic rubber-band Time Warp oscillating slow <-> fast
		targetMult = 0.90 + 0.54*math.Sin(float64(s.ticks)*0.075)
		if targetMult < 0.36 {
			targetMult = 0.36
		} else if targetMult > 1.48 {
			targetMult = 1.48
		}
		warpSlew = 0.14
	case l8CurseDetune:
		targetMult = 0.94
	}
	s.timeWarpMult += (targetMult - s.timeWarpMult) * warpSlew
	s.scrollVX = -baseSpeed * s.timeWarpMult
	s.scrollX -= s.scrollVX * stepSec

	if s.modTicks > 0 {
		s.modTicks--
		if s.modTicks == 0 {
			if s.keyShift != 0 {
				s.transposeQueuedNotes(-s.keyShift)
				s.keyShift = 0
			}
			s.modKind = l8ModNone
		}
	}
	if s.choirSurgeTicks > 0 {
		s.choirSurgeTicks--
		if s.choirSurgeTicks == 0 {
			s.applyLiveMix(g.l8Ensemble)
		}
	}
	if s.curseTicks > 0 {
		s.curseTicks--
		if s.curseTicks == 0 {
			s.goatCurse = l8CurseNone
		}
	}

	// Advance staggered musical flourish queue
	remFl := s.flourish[:0]
	for i := range s.flourish {
		fn := &s.flourish[i]
		if fn.delay <= 0 {
			if g.l8Ensemble != nil {
				g.l8Ensemble.Trigger(fn.inst, fn.midi, fn.vel, fn.durTicks, fn.slurred)
			}
			s.slotPulse[fn.slot] = math.Max(s.slotPulse[fn.slot], 0.92)
			if fn.recordInSong {
				g.l8Composition.Events = append(g.l8Composition.Events, chamber.RecordedEvent{
					Tick: s.ticks, Inst: fn.inst, Midi: fn.midi, Vel: fn.vel, DurTicks: fn.durTicks, Slurred: fn.slurred,
				})
			}
		} else {
			fn.delay--
			remFl = append(remFl, *fn)
		}
	}
	s.flourish = remFl

	// Soaring Donkey flight physics + disciplined-jump musicality
	nearby := s.hasTargetNearby()
	if s.donkeyHolding {
		if !s.donkeyWasHeld && s.donkeyY >= -2 {
			s.donkeyVY = -560
			if nearby && s.jumpStrain < 0.30 {
				chd := s.currentChord()
				h := pitchInRange(chd.Tones[2]+s.keyShift, 62, 76)
				s.queueFlourish(0, chamber.InstPizzicato, h, 88, 24, false, l8SlotViolin)
			} else if !nearby {
				s.jumpStrain = math.Min(1.0, s.jumpStrain+0.24)
			}
		} else {
			s.donkeyVY -= 1580 * stepSec
			if s.donkeyVY < -460 {
				s.donkeyVY = -460
			}
		}
	} else {
		s.donkeyVY += 920 * stepSec
		if s.donkeyVY > 420 {
			s.donkeyVY = 420
		}
	}
	s.donkeyWasHeld = s.donkeyHolding
	s.donkeyY += s.donkeyVY * stepSec
	if s.donkeyY > 0 {
		s.donkeyY = 0
		s.donkeyVY = 0
	}
	if s.donkeyY < l8DonkeyMinY {
		s.donkeyY = l8DonkeyMinY
		if s.donkeyVY < 0 {
			s.donkeyVY = 0
		}
	}
	if s.donkeyY < -8 && !nearby {
		s.jumpStrain = math.Min(1.0, s.jumpStrain+0.008)
	} else if s.donkeyY >= -2 {
		s.jumpStrain = math.Max(0, s.jumpStrain-0.022)
	}

	// Persistent asymmetric per-instrument detune (survives Trigger!) + Time Drag / Time Warp pitch sag.
	if g.l8Ensemble != nil {
		tf := float64(s.ticks) * stepSec
		var strainWob float64
		if s.jumpStrain > 0.35 {
			strainWob = math.Sin(tf*20.0) * 520.0 * (s.jumpStrain - 0.35)
		}
		switch s.goatCurse {
		case l8CurseDetune:
			g.l8Ensemble.SetDetune(chamber.InstContrabass, -1950+280*math.Sin(tf*1.4))
			g.l8Ensemble.SetDetune(chamber.InstCello, 1750+480*math.Sin(tf*1.8)+strainWob*0.7)
			g.l8Ensemble.SetDetune(chamber.InstViola, -2450+360*math.Cos(tf*1.2))
			g.l8Ensemble.SetDetune(chamber.InstViolin, 2150*math.Sin(tf*2.1)+1150+strainWob)
			g.l8Ensemble.SetDetune(chamber.InstPizzicato, -2100)
			g.l8Ensemble.SetDetune(chamber.InstPiano, -1650)
			g.l8Ensemble.SetDetune(chamber.InstTimpani, -1450)
			g.l8Ensemble.SetDetune(chamber.InstChoir, -850+420*math.Sin(tf*2.4))
		case l8CurseDrag:
			sag := -2650.0 * (1.0 - s.timeWarpMult) / 0.58
			if sag < -3200 {
				sag = -3200
			} else if sag > 0 {
				sag = 0
			}
			g.l8Ensemble.SetDetune(chamber.InstContrabass, sag*0.94)
			g.l8Ensemble.SetDetune(chamber.InstCello, sag*1.04)
			g.l8Ensemble.SetDetune(chamber.InstViola, sag*0.98)
			g.l8Ensemble.SetDetune(chamber.InstViolin, sag*1.08+strainWob)
			g.l8Ensemble.SetDetune(chamber.InstPizzicato, sag)
			g.l8Ensemble.SetDetune(chamber.InstPiano, sag)
			g.l8Ensemble.SetDetune(chamber.InstTimpani, sag)
			g.l8Ensemble.SetDetune(chamber.InstChoir, sag*0.65)
		case l8CurseShatter:
			warpBend := (s.timeWarpMult - 1.0) * 3800.0
			g.l8Ensemble.SetDetune(chamber.InstContrabass, warpBend*0.88)
			g.l8Ensemble.SetDetune(chamber.InstCello, warpBend*1.05)
			g.l8Ensemble.SetDetune(chamber.InstViola, warpBend*0.95)
			g.l8Ensemble.SetDetune(chamber.InstViolin, warpBend*1.15+strainWob)
			g.l8Ensemble.SetDetune(chamber.InstPizzicato, warpBend)
			g.l8Ensemble.SetDetune(chamber.InstPiano, warpBend)
			g.l8Ensemble.SetDetune(chamber.InstTimpani, warpBend)
			g.l8Ensemble.SetDetune(chamber.InstChoir, warpBend*0.6)
		default:
			if s.discord > 0.04 || s.jumpStrain > 0.35 {
				g.l8Ensemble.SetDetune(chamber.InstContrabass, -900*s.discord)
				g.l8Ensemble.SetDetune(chamber.InstCello, 780*s.discord+strainWob*0.7)
				g.l8Ensemble.SetDetune(chamber.InstViola, -1050*s.discord)
				g.l8Ensemble.SetDetune(chamber.InstViolin, 1100*s.discord*math.Sin(tf*1.7)+strainWob)
				g.l8Ensemble.SetDetune(chamber.InstPizzicato, -850*s.discord)
				g.l8Ensemble.SetDetune(chamber.InstPiano, 0)
				g.l8Ensemble.SetDetune(chamber.InstChoir, 0)
			} else {
				g.l8Ensemble.ResetAllDetune()
			}
		}
	}

	// Dust trail behind soaring Donkey
	for i := range s.donkeyTrail {
		s.donkeyTrail[i].x += s.scrollVX * 0.45 * stepSec
		s.donkeyTrail[i].alpha = math.Max(0, s.donkeyTrail[i].alpha-0.045)
	}
	if s.donkeyY < -8 && s.ticks%2 == 0 {
		tc := color.RGBA{238, 224, 192, 255}
		if s.modKind == l8ModEcho {
			tc = color.RGBA{164, 194, 242, 255}
		} else if s.modKind == l8ModKeyShift {
			tc = color.RGBA{226, 152, 186, 255}
		} else if s.modKind == l8ModHarpRiver {
			tc = color.RGBA{112, 218, 196, 255}
		} else if s.modKind == l8ModShimmer {
			tc = color.RGBA{184, 236, 248, 255}
		} else if s.modKind == l8ModTremolo {
			tc = color.RGBA{204, 184, 248, 255}
		} else if s.modKind == l8ModHorizon {
			tc = color.RGBA{244, 198, 152, 255}
		}
		if s.jumpStrain > 0.35 {
			tc = color.RGBA{168, 128, 255, 255}
			if (s.ticks/2)%2 == 0 {
				tc = color.RGBA{104, 236, 232, 255}
			}
		}
		s.donkeyTrail[s.donkeyTrailI] = l8TrailDot{
			x: l8PlayheadX - 18, y: l8DonkeyBaseY + s.donkeyY + 12, alpha: 0.9, clr: tc,
		}
		s.donkeyTrailI = (s.donkeyTrailI + 1) % len(s.donkeyTrail)
	}

	// Scroll & spawn upcoming bars (live mix switches on barline crossing)
	s.nextBarX += s.scrollVX * stepSec
	if s.nextBarX < worldW+l8BarPx {
		s.spawnMovementBar()
	}

	donkeyScreenY := l8DonkeyBaseY + s.donkeyY

	// Three-third pacing arc: calm first 33%, growing middle 33%, full pace final 33% + final-25% Goat surge.
	third := 0
	if s.ticks >= (s.totalTicks*2)/3 || s.movement >= 4 {
		third = 2
	} else if s.ticks >= s.totalTicks/3 {
		third = 1
	}
	var maxGroups, minGap, relicCD, signCD, orbCD, goatCD int
	var maxGoats, windupTicks int
	var minGoatGapPx, chargeVX float64
	switch third {
	case 0:
		maxGroups, minGap = 1, 280
		relicCD, signCD, orbCD = 1380, 1020, 480
		maxGoats, goatCD, minGoatGapPx, windupTicks, chargeVX = 1, 390, 330, 34, -550
	case 1:
		maxGroups, minGap = 2, 165
		relicCD, signCD, orbCD = 960, 720, 340
		maxGoats, goatCD, minGoatGapPx, windupTicks, chargeVX = 2, 225, 275, 27, -645
	default:
		maxGroups, minGap = 3, 96
		relicCD, signCD, orbCD = 720, 480, 270
		maxGoats, goatCD, minGoatGapPx, windupTicks, chargeVX = 3, 135, 225, 22, -740
	}
	inFinalStretch := s.ticks >= (s.totalTicks*3)/4 || (s.movement == 4 && s.movementBars >= l8FinaleBars/2)
	if inFinalStretch {
		if !s.finalStretchAnnounced {
			s.finalStretchAnnounced = true
			s.setBanner("FINAL STRETCH! Hold the line for the Grand Cadence!")
		}
		if maxGoats < 4 {
			maxGoats = 4
		}
		if goatCD > 72 {
			goatCD = 72
		}
		if minGoatGapPx > 195 {
			minGoatGapPx = 195
		}
		if windupTicks > 20 {
			windupTicks = 20
		}
		if chargeVX > -785 {
			chargeVX = -785
		}
	}
	canSpawn := func() bool {
		return s.activeNonBirdGroups() < maxGroups && s.ticks-s.lastSpawnTick >= minGap
	}

	// 1. Healing Lantern (always allowed when cursed/discordant; 14s cooldown prevents starving Signs/Relics)
	if (s.discord > 0.01 || s.goatCurse != l8CurseNone || s.swirlyEyes || s.movement >= 4) && s.ticks >= s.nextLanternTick && len(s.lanterns) == 0 {
		s.nextLanternTick = s.ticks + 14*60
		s.lastSpawnTick = s.ticks
		sp := l8LanternPool[s.lanternCycle%len(l8LanternPool)]
		s.lanternCycle++
		s.lanterns = append(s.lanterns, l8Lantern{
			x: worldW + 60, y: 205 + rand.Float64()*195, vx: -148, spriteName: sp,
		})
	}
	// 1b. Hard-to-collect Encore Crests (independent of canSpawn; unlock Finale Intensity Lv 1..3)
	if s.finaleTier < 3 && s.encoreSpawned < 4 && len(s.encores) == 0 && s.ticks >= s.nextEncoreTick {
		s.encoreSpawned++
		switch s.encoreSpawned {
		case 1:
			s.nextEncoreTick = s.ticks + 32*60
		case 2:
			s.nextEncoreTick = s.ticks + 28*60
		default:
			s.nextEncoreTick = s.ticks + 22*60
		}
		s.encores = append(s.encores, s.spawnEncoreCrest(s.finaleTier+1))
		if !s.walkEncoreShown {
			s.walkEncoreShown = true
			s.setBanner("FINALE ROOSTER! Catch it to power up the Finale (Lv 1-3)")
		} else {
			s.setBanner("FINALE ROOSTER! Soar high to power up the Finale!")
		}
	}
	// 2. Movement Rooster
	if s.movement < 4 && s.ticks >= s.nextRoostTick && len(s.roosters) == 0 && canSpawn() {
		s.nextRoostTick = s.ticks + 26*60
		s.lastSpawnTick = s.ticks
		s.roosters = append(s.roosters, l8Rooster{
			x: worldW + 60, y: 195 + rand.Float64()*210, vx: -158,
		})
	}
	// 4. Solo Relic or mutually exclusive High-vs-Low Choice fork
	if s.ticks >= s.nextRelicTick && len(s.relics) == 0 && canSpawn() {
		s.nextRelicTick = s.ticks + relicCD
		s.lastSpawnTick = s.ticks
		if s.relicCycle%3 != 2 {
			s.relicCycle++
			s.spawnHighLowChoice()
		} else {
			slot := l8VoiceSlot(s.relicCycle % int(l8NumSlots))
			s.relics = append(s.relics, s.makeChoiceRelic(slot, worldW+60, 190+rand.Float64()*240, -152, 0))
		}
	}
	// 5. Musical Expression / Solo / Duo / Next-Measure Sign (~50% sparser, weighted toward Velvet Echo)
	signReady := canSpawn() || (third >= 1 && len(s.signs) == 0 && s.ticks-s.lastSpawnTick >= minGap)
	if s.ticks >= s.nextSignTick && len(s.signs) < 2 && signReady {
		s.nextSignTick = s.ticks + signCD
		s.lastSpawnTick = s.ticks
		idx := s.signCycle % 15
		s.signCycle++
		var sg l8SignActor
		sy := 175 + rand.Float64()*255
		switch idx {
		case 0:
			sg = l8SignActor{x: worldW + 80, y: sy, vx: -144, prop: sceneProp{kind: propSign, text: "SOLO VIOLIN", styleIdx: 0, fontIdx: 0, fromL8: true}, flourish: l8BreakSoloCut, soloSlot: l8SlotViolin, hasSoloSlot: true}
		case 1:
			sg = s.makeMeasureStyleSign(l8StyleRising, worldW+80, sy, -144, 0)
		case 2:
			sg = s.makeDuoSign(l8SlotViolin, l8SlotCello, "VIOLIN CELLO DUO", 1, worldW+80, sy, -144, 0)
		case 3:
			sg = l8SignActor{x: worldW + 80, y: sy, vx: -144, prop: sceneProp{kind: propSign, text: "VELVET ECHO", styleIdx: 2, fontIdx: 2, fromL8: true}, mod: l8ModEcho}
		case 4:
			sg = l8SignActor{x: worldW + 80, y: sy, vx: -144, prop: sceneProp{kind: propSign, text: "SOLO CELLO", styleIdx: 3, fontIdx: 3, fromL8: true}, flourish: l8BreakSoloCut, soloSlot: l8SlotCello, hasSoloSlot: true}
		case 5:
			sg = s.makeMeasureStyleSign(l8StyleWaltz, worldW+80, sy, -144, 0)
		case 6:
			sg = s.makeDuoSign(l8SlotBass, l8SlotPerc, "BASS PIZZ DUO", 2, worldW+80, sy, -144, 0)
		case 7:
			sg = l8SignActor{x: worldW + 80, y: sy, vx: -144, prop: sceneProp{kind: propSign, text: "KEY SHIFT +5", styleIdx: 1, fontIdx: 1, fromL8: true}, mod: l8ModKeyShift}
		case 8:
			sg = s.makeMeasureStyleSign(l8StyleDark, worldW+80, sy, -144, 0)
		case 9:
			sg = s.makeDuoSign(l8SlotViolin, l8SlotPerc, "VIOLIN PIZZ DUO", 0, worldW+80, sy, -144, 0)
		case 10:
			sg = l8SignActor{x: worldW + 80, y: sy, vx: -144, prop: sceneProp{kind: propSign, text: "SOLO BASS", styleIdx: 3, fontIdx: 3, fromL8: true}, flourish: l8BreakSoloCut, soloSlot: l8SlotBass, hasSoloSlot: true}
		case 11:
			sg = l8SignActor{x: worldW + 80, y: sy, vx: -144, prop: sceneProp{kind: propSign, text: "PIZZICATO RUSH", styleIdx: 0, fontIdx: 0, fromL8: true}, mod: l8ModHarpRiver}
		case 12:
			sg = s.makeDuoSign(l8SlotCello, l8SlotBass, "CELLO BASS DUO", 3, worldW+80, sy, -144, 0)
		case 13:
			sg = s.makeMeasureStyleSign(l8StyleSpiccato, worldW+80, sy, -144, 0)
		default:
			sg = l8SignActor{x: worldW + 80, y: sy, vx: -144, prop: sceneProp{kind: propSign, text: "VELVET ECHO", styleIdx: 2, fontIdx: 2, fromL8: true}, mod: l8ModEcho}
		}
		s.signs = append(s.signs, sg)
		if !s.walkSignShown {
			s.walkSignShown = true
			s.setBanner("MUSICAL SIGN! Hit wooden signs for Solos, Duos & Measure Styles")
		}
	}
	// 6. Modifier Orb (unlocked from Movement II onward; weighted ~80% toward lush post-rock washes)
	if s.movement >= 1 && s.ticks >= s.nextOrbTick && len(s.orbs) == 0 && canSpawn() {
		s.nextOrbTick = s.ticks + orbCD + rand.Intn(2*60)
		s.lastSpawnTick = s.ticks
		pool := [10]l8ModKind{
			l8ModEcho, l8ModShimmer, l8ModTremolo, l8ModHorizon,
			l8ModEcho, l8ModShimmer, l8ModTremolo, l8ModHorizon,
			l8ModHarpRiver, l8ModKeyShift,
		}
		kind := pool[s.orbCycle%len(pool)]
		s.orbCycle++
		s.orbs = append(s.orbs, l8Orb{
			x: worldW + 60, y: 185 + rand.Float64()*240, vx: -140, kind: kind,
		})
	}
	// 6b. Interactive visual sky spectacle triggers (independent of canSpawn; zero music disruption!)
	if s.ticks >= s.nextSkyTick && len(s.skyTriggers) == 0 {
		s.nextSkyTick = s.ticks + 7*60 + rand.Intn(3*60)
		kind := l8SkyTriggerKind(s.skyCycle % 5)
		s.skyCycle++
		s.skyTriggers = append(s.skyTriggers, l8SkyTrigger{
			x: worldW + 60, y: 165 + rand.Float64()*275, vx: -162, kind: kind,
		})
	}

	// Escalating Multi-Goat Spawner: alternates aiming at Donkey vs. oncoming Chorus lanes with fair Y stagger.
	activeThreat := 0
	for i := range s.goats {
		if s.goats[i].active && !s.goats[i].vaulted && !s.goats[i].triggered {
			activeThreat++
		}
	}
	spawnX := worldW + 60.0
	if s.ticks >= s.nextGoatTick && activeThreat < maxGoats && spawnX-s.rightmostGoatX() >= minGoatGapPx {
		s.nextGoatTick = s.ticks + goatCD + rand.Intn(45)
		aimY := 0.0
		initY := math.Max(145, math.Min(530, donkeyScreenY))
		if s.goatSpawnCycle%2 == 1 {
			for i := range s.birds {
				b := &s.birds[i]
				if !b.caught && b.x >= l8PlayheadX+120 && b.x <= worldW+120 {
					aimY = math.Max(145, math.Min(530, b.y))
					initY = aimY
					break
				}
			}
		}
		s.goatSpawnCycle++
		tooClose := false
		for i := range s.goats {
			gt := &s.goats[i]
			if gt.active && !gt.vaulted && spawnX-gt.x < 400 && math.Abs(gt.y-initY) < 110 {
				tooClose = true
				break
			}
		}
		if tooClose {
			lanes := [4]float64{165.0, 290.0, 415.0, 515.0}
			bestLane := lanes[0]
			bestMinDist := -1.0
			for _, ln := range lanes {
				minDist := 9999.0
				for i := range s.goats {
					gt := &s.goats[i]
					if gt.active && !gt.vaulted && spawnX-gt.x < 400 {
						d := math.Abs(gt.y - ln)
						if d < minDist {
							minDist = d
						}
					}
				}
				if minDist > bestMinDist {
					bestMinDist = minDist
					bestLane = ln
				}
			}
			initY = bestLane
			if aimY > 0 {
				aimY = initY
			}
		}
		s.goats = append(s.goats, l8GoatActor{
			x: spawnX, y: initY, vx: -235, active: true, scale: 1.32,
			phase: l8GoatApproach, targetY: initY, chargeVX: chargeVX, aimY: aimY,
		})
		if !s.walkGoatShown {
			s.walkGoatShown = true
			s.setBanner("FIRST GOAT! Watch its red lock-on line & dodge (-100 if hit)")
		} else if activeThreat >= 1 {
			s.setBanner("MULTI-GOAT WAVE! Sacrifice chorus if needed!")
		} else {
			s.setBanner("GOAT INCOMING! Watch its altitude!")
		}
	}

	// Aggressive 3-stage full-Y charging Multi-Goat AI
	aliveG := s.goats[:0]
	for i := range s.goats {
		gt := &s.goats[i]
		if !gt.active {
			continue
		}
		chg := gt.chargeVX
		if chg == 0 {
			chg = -580
		}
		trackY := donkeyScreenY
		if gt.aimY > 0 {
			trackY = gt.aimY
		}
		if !gt.vaulted && !gt.triggered {
			switch gt.phase {
			case l8GoatApproach:
				gt.vx = -235
				gt.y += (trackY - gt.y) * 0.06
				gt.y = math.Max(140, math.Min(534, gt.y))
				if gt.x <= 880 {
					gt.phase = l8GoatWindup
					gt.phaseTimer = windupTicks
					gt.targetY = gt.y
					if !inFinalStretch && g.sound != nil {
						g.sound.playEvents([]string{"l8_goat_whoosh_soft"}, 7)
					}
				}
			case l8GoatWindup:
				gt.vx = -25
				gt.phaseTimer--
				gt.y += (trackY - gt.y) * 0.14
				gt.y = math.Max(140, math.Min(534, gt.y))
				gt.targetY = gt.y
				if gt.phaseTimer <= 0 {
					gt.phase = l8GoatCharge
					gt.y = gt.targetY
					gt.vx = chg
					if g.sound != nil {
						ev := "l8_goat_whoosh"
						if inFinalStretch {
							ev = "l8_goat_whoosh_soft"
						}
						g.sound.playEvents([]string{ev}, 7)
					}
				}
			case l8GoatCharge:
				gt.vx = chg
			}
		}
		gt.x += gt.vx * stepSec
		if gt.vaulted {
			gt.rot -= 0.22
			gt.y -= 1.8
		}
		// 2D full-sky hit check (-100 score penalty, crimson top-right counter, never a trophy!)
		if !gt.triggered && math.Abs(gt.x-l8PlayheadX) < 58 && math.Abs(gt.y-donkeyScreenY) < 62 {
			gt.triggered = true
			gt.recoilTicks = 18
			s.goatBumpTicks = 28
			s.goatHitFlash = 36
			g.run.l8GoatHits++
			g.score -= 100
			if g.score < 0 {
				g.score = 0
			}
			g.shakeTicks = 16
			if donkeyScreenY <= gt.y {
				s.donkeyVY = -340
			} else {
				s.donkeyVY = 280
			}
			s.discord = math.Min(1.0, s.discord+l8GoatDiscordStep)
			// Cycle through 3 unmistakable Goat curses
			s.curseCycle = (s.curseCycle % 3) + 1
			s.goatCurse = l8GoatCurse(s.curseCycle)
			s.curseTicks = 8 * 60
			s.swirlyEyes = true
			if s.nextLanternTick < 90000 && s.nextLanternTick > s.ticks+6*60 {
				s.nextLanternTick = s.ticks + 6*60
			}
			curseLabel := "OUT OF TUNE!"
			switch s.goatCurse {
			case l8CurseDrag:
				curseLabel = "TIME DRAG!"
			case l8CurseShatter:
				curseLabel = "TIME WARP!"
			}
			crimson := color.RGBA{222, 62, 68, 255}
			s.emitImpact(l8PlayheadX, gt.y, curseLabel+" -100", crimson, crimson)
			s.setBanner(curseLabel + " -100! Catch a Lantern to heal!")
			if g.sound != nil {
				ev := "l8_goat_graze"
				if inFinalStretch {
					ev = "l8_goat_graze_soft"
				}
				g.sound.playEvents([]string{ev}, 7)
			}
			// Subtle dissonant Piano graze + muted Timpani thump strictly on Goat collisions!
			gv := int32(82)
			if inFinalStretch {
				gv = 66
			}
			s.queueFlourish(0, chamber.InstPiano, 61, gv, 32, false, l8SlotPerc)
			s.queueFlourish(0, chamber.InstPiano, 66, gv-2, 32, false, l8SlotPerc)
			s.queueFlourish(0, chamber.InstPiano, 67, gv-2, 32, false, l8SlotPerc)
			s.queueFlourish(0, chamber.InstTimpani, 38, gv+2, 36, false, l8SlotPerc)
			s.queueFlourish(5, chamber.InstPiano, 73, gv-6, 24, false, l8SlotPerc)
			s.queueFlourish(8, chamber.InstTimpani, 44, gv-2, 30, false, l8SlotPerc)
			if g.l8Ensemble != nil {
				g.l8Ensemble.Trigger(chamber.InstCello, 44, gv-4, 44, false)
				g.l8Ensemble.Trigger(chamber.InstViolin, 65, gv-6, 40, false)
			}
			if s.goatCurse == l8CurseShatter {
				s.addSongNoteEx(l8SlotViolin, chamber.InstPizzicato, l8PlayheadX+190, 67, 28, 102, true, false, true)
				s.addSongNoteEx(l8SlotPerc, chamber.InstPizzicato, l8PlayheadX+330, 61, 28, 100, true, false, true)
			}
		} else if !gt.triggered && !gt.vaulted && gt.x < l8PlayheadX-48 {
			gt.triggered = true
			gt.vaulted = true
			gt.vx = -340
			s.jumpStrain = 0
			g.run.l8LeapedGoats++
			g.run.goats++
			g.run.beatenGoats = append(g.run.beatenGoats, powerL8Dodge)
			g.score += 50
			if g.sound != nil {
				g.sound.playEvents([]string{"l8_goat_whoosh_soft"}, 7)
			}
			if !inFinalStretch {
				chd := s.currentChord()
				s.queueFlourish(0, chamber.InstPizzicato, pitchInRange(chd.Tones[0]+s.keyShift, 58, 72), 74, 24, false, l8SlotViolin)
				s.queueFlourish(4, chamber.InstViolin, pitchInRange(chd.Tones[2]+s.keyShift, 69, 81), 74, 42, true, l8SlotViolin)
			}
			pearl := color.RGBA{242, 232, 206, 255}
			s.emitImpact(l8PlayheadX, donkeyScreenY, "DODGED! +50", pearl, pearl)
			s.setBanner("DODGED GOAT! +50 · Harmony steady!")
		}
		if gt.active && gt.x > -140 {
			aliveG = append(aliveG, *gt)
		}
	}
	s.goats = aliveG

	// Two-pass songbird update so rival-branch fork dismissals never trigger false misses.
	for i := range s.birds {
		b := &s.birds[i]
		b.phase += 0.08
		b.x += s.scrollVX * stepSec
		if b.caught || b.dismissed {
			continue
		}
		by := b.y + math.Sin(b.phase)*5
		yLim := 88.0
		if b.forkID > 0 && b.track != 0 {
			yLim = 76.0
		}
		if math.Abs(b.x-l8PlayheadX) < 62 && math.Abs(by-donkeyScreenY) < yLim {
			g.catchSongbird(b)
		}
	}
	aliveB := s.birds[:0]
	for i := range s.birds {
		b := &s.birds[i]
		if !b.caught && !b.dismissed && !b.missed && b.x < l8PlayheadX-66 {
			b.missed = true
			s.chorusCombo = 0
		}
		if !b.caught && !b.dismissed && b.x > -80 {
			aliveB = append(aliveB, *b)
		}
	}
	s.birds = aliveB

	aliveRel := s.relics[:0]
	for i := range s.relics {
		rel := &s.relics[i]
		rel.phase += 0.07
		rel.x += rel.vx * stepSec
		ry := rel.y + math.Sin(rel.phase)*18
		yLim := 92.0
		if rel.choiceID > 0 {
			yLim = 68.0
		}
		if !rel.caught && math.Abs(rel.x-l8PlayheadX) < 70 && math.Abs(ry-donkeyScreenY) < yLim {
			g.catchSoloRelic(rel)
		}
		if !rel.caught && rel.x > -90 {
			aliveRel = append(aliveRel, *rel)
		}
	}
	s.relics = aliveRel

	aliveSg := s.signs[:0]
	for i := range s.signs {
		sg := &s.signs[i]
		sg.phase += 0.055
		sg.x += sg.vx * stepSec
		sy := sg.y + math.Sin(sg.phase)*16
		yLim := 92.0
		if sg.choiceID > 0 {
			yLim = 68.0
		}
		if !sg.caught && math.Abs(sg.x-l8PlayheadX) < 76 && math.Abs(sy-donkeyScreenY) < yLim {
			g.catchMusicalSign(sg)
		}
		if !sg.caught && sg.x > -110 {
			aliveSg = append(aliveSg, *sg)
		}
	}
	s.signs = aliveSg

	aliveL := s.lanterns[:0]
	for i := range s.lanterns {
		l := &s.lanterns[i]
		l.phase += 0.065
		l.x += l.vx * stepSec
		ly := l.y + math.Sin(l.phase)*20
		if !l.caught && math.Abs(l.x-l8PlayheadX) < 70 && math.Abs(ly-donkeyScreenY) < 92 {
			g.catchLantern(l)
		}
		if !l.caught && l.x > -80 {
			aliveL = append(aliveL, *l)
		}
	}
	s.lanterns = aliveL

	const magPullStep = 640.0 * stepSec
	pullTowardDonkey := func(x, y, maxStep float64) (float64, float64) {
		dx, dy := l8PlayheadX-x, donkeyScreenY-y
		dist := math.Hypot(dx, dy)
		if dist <= 0.001 || dist <= maxStep {
			return l8PlayheadX, donkeyScreenY
		}
		return x + dx/dist*maxStep, y + dy/dist*maxStep
	}
	aliveRoost := s.roosters[:0]
	for i := range s.roosters {
		r := &s.roosters[i]
		r.phase += 0.08
		r.x += r.vx * stepSec
		ry := r.y + math.Sin(r.phase)*28
		if s.chorusMagnetTicks > 0 && !r.caught && r.x > l8PlayheadX-50 && r.x < worldW+40 {
			r.x, r.y = pullTowardDonkey(r.x, r.y, magPullStep)
			r.phase *= 0.82
			ry = r.y
		}
		if !r.caught && math.Abs(r.x-l8PlayheadX) < 72 && math.Abs(ry-donkeyScreenY) < 98 {
			r.caught = true
			g.advanceMovement(r.x, ry)
		}
		if !r.caught && r.x > -80 {
			aliveRoost = append(aliveRoost, *r)
		}
	}
	s.roosters = aliveRoost

	aliveOrbs := s.orbs[:0]
	for i := range s.orbs {
		o := &s.orbs[i]
		o.phase += 0.07
		o.x += o.vx * stepSec
		oy := o.y + math.Sin(o.phase)*22
		if !o.caught && math.Abs(o.x-l8PlayheadX) < 72 && math.Abs(oy-donkeyScreenY) < 98 {
			o.caught = true
			s.dismissChoiceSiblings(o.choiceID)
			g.activateMod(o.kind, o.x, oy, true)
		}
		if !o.caught && o.x > -80 {
			aliveOrbs = append(aliveOrbs, *o)
		}
	}
	s.orbs = aliveOrbs

	aliveSky := s.skyTriggers[:0]
	for i := range s.skyTriggers {
		st := &s.skyTriggers[i]
		st.phase += 0.08
		st.x += st.vx * stepSec
		sy := st.y + math.Sin(st.phase)*18
		if s.chorusMagnetTicks > 0 && !st.caught && st.x > l8PlayheadX-50 && st.x < worldW+40 {
			st.x, st.y = pullTowardDonkey(st.x, st.y, magPullStep)
			st.phase *= 0.82
			sy = st.y
		}
		if !st.caught && math.Abs(st.x-l8PlayheadX) < 56 && math.Abs(sy-donkeyScreenY) < 62 {
			g.catchSkyTrigger(st)
		}
		if !st.caught && st.x > -80 {
			aliveSky = append(aliveSky, *st)
		}
	}
	s.skyTriggers = aliveSky

	targetFill := float64(s.finaleTier) / 3.0
	meterAcc := 34.0*(targetFill-s.encoreMeterFill) - 7.5*s.encoreMeterVel
	s.encoreMeterVel += meterAcc * stepSec
	s.encoreMeterFill += s.encoreMeterVel * stepSec
	if s.encoreMeterFill < 0 {
		s.encoreMeterFill = 0
		s.encoreMeterVel = 0
	} else if s.encoreMeterFill > 1.05 {
		s.encoreMeterFill = 1.05
	}
	if s.encoreMeterFlash > 0 {
		s.encoreMeterFlash--
	}

	aliveEnc := s.encores[:0]
	for i := range s.encores {
		e := &s.encores[i]
		if e.phaseSpeed <= 0 {
			e.phaseSpeed = 0.155
		}
		if e.ampY <= 0 {
			e.ampY = 92
		}
		e.phase += e.phaseSpeed
		if s.chorusMagnetTicks > 0 && !e.caught && e.x > l8PlayheadX-50 && e.x < worldW+40 {
			e.x, e.y = pullTowardDonkey(e.x, e.y, magPullStep)
			e.baseY = e.y
			e.zipsLeft = 0
			e.burstTicks = 0
		} else {
			if e.zipsLeft > 0 && e.x > l8PlayheadX+165 {
			e.zipTimer--
			if e.zipTimer <= 0 {
				e.zipsLeft--
				e.burstTicks = 16 + e.tierNum*3
				e.zipTimer = 46 - e.tierNum*8
				if donkeyScreenY < 320 {
					e.baseY = 375 + rand.Float64()*80
				} else {
					e.baseY = 175 + rand.Float64()*70
				}
				s.emitSparkles(e.x, e.y, 12, color.RGBA{255, 244, 192, 255})
			}
		}
		curVX := e.vx
		if e.burstTicks > 0 {
			e.burstTicks--
			curVX *= 1.32 + 0.14*float64(e.tierNum)
		}
		e.x += curVX * stepSec
		var targetY float64
		switch {
		case e.tierNum <= 1:
			targetY = e.baseY + math.Sin(e.phase)*e.ampY
		case e.tierNum == 2:
			targetY = e.baseY + math.Sin(e.phase)*e.ampY + math.Sin(e.phase*2.15)*44
		default:
			targetY = e.baseY + math.Sin(e.phase)*e.ampY + math.Cos(e.phase*2.65)*56
		}
		if targetY < 128 {
			targetY = 128
		} else if targetY > 512 {
			targetY = 512
		}
		if e.y <= 0 {
			e.y = targetY
		} else {
			e.y += (targetY - e.y) * 0.28
		}
		}
		// Shift true comet ribbon trail buffer
		if e.trailLen < len(e.trailX) {
			e.trailLen++
		}
		for k := e.trailLen - 1; k > 0; k-- {
			e.trailX[k] = e.trailX[k-1]
			e.trailY[k] = e.trailY[k-1]
		}
		e.trailX[0] = e.x
		e.trailY[0] = e.y

		hitX := 48.0 - float64(e.tierNum)*3.5
		hitY := 50.0 - float64(e.tierNum)*3.5
		if !e.caught && math.Abs(e.x-l8PlayheadX) < hitX && math.Abs(e.y-donkeyScreenY) < hitY {
			g.catchEncore(e)
		}
		if !e.caught && e.x > -120 {
			aliveEnc = append(aliveEnc, *e)
		}
	}
	s.encores = aliveEnc

	// Scroll measure barlines & switch live mix/flourish/style state cleanly on downbeats
	keptBL := s.barLines[:0]
	for i := range s.barLines {
		bl := &s.barLines[i]
		bl.x += s.scrollVX * stepSec
		if !bl.passed && bl.x <= l8PlayheadX+4 {
			bl.passed = true
			if bl.chord.Name != "" {
				s.playingChord = bl.chord
			}
			if bl.texture != s.activeTexture {
				s.activeTexture = bl.texture
			}
			if bl.style != s.activeStyle {
				s.activeStyle = bl.style
			}
			if bl.flourish != s.flourishMode ||
				(bl.flourish == l8BreakSoloCut && bl.soloCut != s.soloCutSlot) ||
				(bl.flourish == l8BreakDuoCut && (bl.soloCut != s.soloCutSlot || bl.duoCut != s.duoCutSlot)) {
				s.flourishMode = bl.flourish
				s.soloCutSlot = bl.soloCut
				s.duoCutSlot = bl.duoCut
				if bl.flourish == l8BreakNone && s.spotlight == l8SlotPerc {
					s.spotlight = s.lastStringSpot
				}
				s.applyLiveMix(g.l8Ensemble)
			}
		}
		if bl.x > -120 {
			keptBL = append(keptBL, *bl)
		}
	}
	s.barLines = keptBL

	// Scroll, animate & trigger live score notes (+ Velvet Echo + Goat Curses!)
	aliveN := s.songNotes[:0]
	for i := range s.songNotes {
		nt := &s.songNotes[i]
		nt.x += s.scrollVX * stepSec
		nt.visY += (nt.targetY - nt.visY) * 0.16
		if nt.flash > 0 {
			nt.flash--
		}
		if nt.dying {
			nt.visAlpha -= 0.055
			nt.visY -= 0.6
			if nt.visAlpha > 0 {
				aliveN = append(aliveN, *nt)
			}
			continue
		}
		if nt.visAlpha < 1.0 {
			nt.visAlpha = math.Min(1.0, nt.visAlpha+0.065)
		}
		if !nt.played && nt.x <= l8PlayheadX+4 {
			nt.played = true
			nt.flash = 16
			midi := nt.midi
			if (s.discord >= 0.30 || s.goatCurse == l8CurseDetune) && nt.slot != l8SlotBass {
				prob := s.discord * 0.55
				if s.goatCurse == l8CurseDetune {
					prob = 0.55
				}
				if rand.Float64() < prob {
					if rand.Intn(2) == 0 {
						midi++
					} else {
						midi--
					}
				}
			}
			vel := nt.vel
			dur := nt.durTicks
			if s.timeWarpMult < 0.90 {
				scale := 1.0 / math.Max(0.40, s.timeWarpMult)
				dur = int(float64(dur) * scale)
			}
			slur := nt.slot != l8SlotPerc && nt.inst != chamber.InstPizzicato && dur >= 40
			if s.spotlight == nt.slot && vel < 114 {
				vel += 10
			}
			switch s.modKind {
			case l8ModEcho:
				if nt.inst == chamber.InstViolin || nt.inst == chamber.InstCello {
					dur += 30
					slur = true
					s.queueEchoPair(nt.inst, midi, vel, dur, slur, nt.slot, true)
				}
			case l8ModShimmer:
				if nt.inst == chamber.InstViolin || nt.inst == chamber.InstCello {
					dur += 24
					slur = true
					s.queueShimmerCascade(midi, vel, nt.slot, true)
				}
			case l8ModTremolo:
				if nt.inst == chamber.InstViolin {
					s.queueTremoloWave(midi, vel, s.currentChord(), s.keyShift, nt.slot, true)
				}
			case l8ModHorizon:
				if nt.inst == chamber.InstViolin || nt.inst == chamber.InstCello || nt.inst == chamber.InstViola || nt.inst == chamber.InstContrabass {
					dur += 42
					slur = true
				}
				if nt.inst == chamber.InstContrabass {
					s.queueHorizonBed(s.currentChord(), s.keyShift, true)
				}
			}
			if g.l8Ensemble != nil {
				g.l8Ensemble.Trigger(nt.inst, midi, vel, dur, slur)
				// Weird Piano clangs & off-kilter Timpani thuds intrude ONLY while Goat curses are active!
				if s.goatCurse != l8CurseNone {
					if nt.inst == chamber.InstViolin && rand.Intn(3) == 0 {
						g.l8Ensemble.Trigger(chamber.InstPiano, pitchInRange(midi+6, 48, 84), 92, 26, false)
					} else if nt.inst == chamber.InstContrabass && rand.Intn(2) == 0 {
						g.l8Ensemble.Trigger(chamber.InstTimpani, pitchInRange(midi+6, 38, 54), 98, 34, false)
					}
				}
			}
			s.slotPulse[nt.slot] = math.Max(s.slotPulse[nt.slot], 0.72)
			s.lastPulseVel = math.Min(1.0, float64(vel)/100.0)
			g.l8Composition.Events = append(g.l8Composition.Events, chamber.RecordedEvent{
				Tick: s.ticks, Inst: nt.inst, Midi: midi, Vel: vel, DurTicks: dur, Slurred: slur,
			})
		}
		if nt.x > -90 {
			aliveN = append(aliveN, *nt)
		}
	}
	s.songNotes = aliveN
	s.lastPulseVel = math.Max(0, s.lastPulseVel-0.025)

	if s.discord >= 1.0 {
		g.beginCollapseEnding()
		return
	}
	if s.movement == 4 && s.movementBars >= l8FinaleBars {
		g.beginWinEnding()
		return
	}
	if s.ticks >= s.totalTicks {
		g.beginCollapseEnding()
		return
	}
}
