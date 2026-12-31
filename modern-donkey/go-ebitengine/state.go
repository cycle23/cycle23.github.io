package main

import (
	"math"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/audio"
	"github.com/sinshu/go-meltysynth/meltysynth"
	"modern-donkey/chamber"
)

type phase int

const (
	phaseTitle phase = iota
	phaseIntro
	phasePlaying
	phaseLevelClear
	phaseLevelTally
	phaseHit
	phaseGameOver
	phaseComposer
	phaseFinale
	phaseGoatPile
	phaseAchievements
	phaseTrophy
	phaseDonkeyOutro
)

type goatBehavior int

const (
	goatNormal goatBehavior = iota
	goatBrake
	goatWindup
	goatCharge
	goatHop
)

const (
	introTicks       = 210 // ~3.5s opening donkey intro (matches full VO line)
	l1IntroStepTicks = 80
	l1IntroZoomTicks = 320 // 4 x 80 spotlight steps
	l1IntroDurTicks  = 440 // 320 zoom + 3x40 countdown (7.33s, skippable after 18 ticks)
	miniTutDurTicks  = 240 // 4.0s L2/L3 feature mini-tutorial (skippable after 18 ticks)
	levelClearTicks  = 230 // ~3.8s level-clear celebration (matches full VO line)
	finalLevelSecs   = 60  // Final Level 7 lasts 60s
	roosterScoreMult = 5   // Score multiplier per rooster grab (keeps difficulty factor unchanged)
)

type entity struct {
	x, y          float64
	vx, vy        float64
	scale         float64
	ch, midi, vel int32
	dur           int
}

type stickerState struct {
	flipTriggerX float64
	flipped      bool
	flipAnim     float64
	isGolden     bool
	goldDepth    int // 3..6 parallax depth when unlocked (never front Layer 9)
	combo        [2]byte
	comboHit     int
	knocked      bool
	knockY       float64
	knockVY      float64
	knockVX      float64
	knockX       float64
	knockRot     float64
	knockSpin    float64
	lastSX       float64
	seenOnce     bool
	hidden       bool // on screen when the round started: stays invisible until it scrolls round again
}

// effectiveSpeedFactor damps high streak factors logarithmically so Levels 1-6 accelerate
// perceptibly without exploding exponentially near the ceiling.
// Preserves exact linear behavior at 0 and 1.
func effectiveSpeedFactor(raw int) float64 {
	if raw <= 0 {
		return 0.0
	}
	if raw == 1 {
		return 1.0
	}
	return math.Min(6.8, 1.0+1.35*math.Log2(float64(raw)))
}

func (g *game) syncHighScore() {
	if g.score > g.highScore {
		g.highScore = g.score
		saveHighScore(g.highScore)
	}
}

func (g *game) addScore(pts int) {
	g.score += pts
	g.syncHighScore()
}

func collectionPoints(n int) int {
	if n <= 0 {
		return 0
	}
	return n * (n + 1) / 2
}

type coinState struct {
	coin          entity
	coinBaseX     float64
	coinBaseY     float64
	coinAge       float64
	coinAlpha     float32
	coinCaught    bool
	coinWarpTicks int
	coinWarpX     float64
	coinWarpY     float64
	coinTrail     [4][2]float64
	coinVariant   [6]float64 // per-pass randomized flight params (phase, freq, amp, warp offset, shape, lane)
	coinEntered   bool
}

type goatState struct {
	hater         entity
	goatMode      goatBehavior
	goatTimer     int
	goatTriggered bool
	goatPassCount int
	goatScale     float64
}

type roundState struct {
	roundSigns          int
	roundPeople         int
	roundObjects        int
	roundGolden         bool
	roundGoldenCount    int
	roundGoldenUnlocked int
	roundSeenSigns      int
	roundSeenNature     int
	roundSeenObjects    int
	roundSignProps      []sceneProp
	roundPeopleProps    []sceneProp
	roundObjectProps    []sceneProp
	roundGoldenProps    []sceneProp
	roundRoosterPts     int
	roundRoosterCount   int
	roundRoosterSeen    int
	roundGoatPts        int
	goatBonusApplied    bool
	streak              int   // consecutive rooster catches; sets the rooster prize value
	roundRoosterRunOf   []int // run index of each rooster caught this round (same index = same streak)
	roundBonusApplied   bool
	tallyTicks          int
	tallyRow            int
	tallyRowTicks       int
	tallyStep           int
}

type trophyState struct {
	trophies           []trophy
	trophyOrder        []int
	trophyParadeOrder  []int
	trophyParadeOffset float64
	trophyIdx          int
	trophyTicks        int
	trophyToggleSpeed  float64
	trophyHoldTicks    int
	trophyAudioSpeed   float64
	trophyVoiceSpeed   float64
	trophyVisualTicks  float64
	trophyJitter       [2]float64
	trophyPausedInAch  bool
	trophyDancePulse   float64
	trophyBassPos      float64
	trophyBassVel      float64
	trophyMelodyPitch  float64
	trophyMelodyTarget float64
	trophyMelodyEnv    float64
	trophyChoirEnv     float64
	trophyDancePhase   float64
	trophyBeatRate     float64
	trophyBeatPos      float64
	trophyBeatsPerSec  float64
	trophyLastBeatTick int
	trophyMusicGain    float64
	trophyVOMuted      bool
}

type mp3ExportState struct {
	exportModalOpen    bool
	exportSel          [4]bool
	exportStatus       string
	exportStatusTicks  int
	exportBusy         bool
	exportPrepTicks    int
	exportProgress     float64
	exportPhase        string
	exportComp         chamber.Composition
	exportWorker       *chamber.MP3Exporter
	exportPausedAudio  bool
	exportSpinnerTicks int
	exportSuccessTicks int
	cachedSF2          *meltysynth.SoundFont
}

type game struct {
	phase  phase
	pinkie entity
	scaleX float64
	scaleY float64
	coinState
	goatState
	roundState
	trophyState
	mp3ExportState
	factor            int
	points            int
	lives             int
	level             int
	frames            int
	seconds           int
	score             int
	highScore         int
	phaseTimer        int
	groundOffset      float64
	shakeTicks        int
	roosterFlashTicks int
	celebrateTicks    int
	l7HintTicks       int
	donkBannerTicks   int
	introBuf          *ebiten.Image
	classicFlip       bool
	classicMinTicks   int // minimum 12s (720 ticks) in L7 classic mode before rooster can flip back
	jumpsUsed         int
	jumpBuffer        float64
	jumpHeld          bool
	stickers          []stickerState
	extraGoats        []entity
	extraRoosters     []extraRooster
	life              lifeTokenState
	pw                powerState
	theme             levelThemeState
	run               runStats
	finaleWon         bool
	finaleTicks       int
	goatPile          []fallingGoat
	goatPileTicks     int
	goatPileEchoTicks int
	goatPileVoiced    bool
	levelBannerTicks  int
	l8ReplayAccum     float64
	l7ReplayAccum     float64
	exitConfirm       bool
	paused            bool
	pausedL8Player    bool
	songMeasure       int
	mobileMode        bool
	achZoomCard       int
	achHoldCard       int
	achHoldTicks      int
	exitHoldTicks     int
	outroTicks        int
	swirlIntensity    float64
	l7FloatBlend      float64 // 0=normal L7 gravity, 1=floaty classic-mode air (bleeds back slowly)
	achievements      map[string]string
	runAchievements   map[string]bool
	l7Events          []l7Event
	l7CompStartFrame  int
	levelComps        [4]chamber.Composition // 0=L7 Classic Quartet, 1=L8 Tropical, 2=L9 Cosmic Moog, 3=L10 Symphony
	pendingPackLevel  int
	pendingPackMode   string // "", "start", "next", "skip"
	l7ReplayIdx       int
	l7ReplayTick      int
	signBoardCache    map[string]*ebiten.Image
	events            []string
	assets            *gameAssets
	sound             *gameAudio
	fonts             *gameFonts
	l8                *level8State
	l8Composition     chamber.Composition
	l8CompTickOffset  int
	l8Ensemble        *chamber.Ensemble
	l8Player          *audio.Player
	titleMusicActive  bool
	titleMusicTick    int
	l8IntroBuf        *ebiten.Image
	l8ReplayIdx       int
	l8ReplayTick      int
}

type l7Event struct {
	tick int
	ev   string
}

func newGame() *game {
	return &game{
		phase:  phaseTitle,
		scaleX: 1,
		scaleY: 1,
		lives:  startingLives,
		level:  1,
		goatState: goatState{
			hater:     newHater(0),
			goatScale: 1,
		},
		coinState: coinState{
			coin:      newCoin(0),
			coinBaseX: 1600,
			coinBaseY: 385,
			coinAlpha: 1,
		},
		achievements: loadAchievements(),
		mobileMode:   isMobileBrowser(),
	}
}

func newHater(factor int) entity {
	return entity{x: 1600, y: 637, vx: haterBaseVX + effectiveSpeedFactor(factor)*haterFactorVX}
}

func newCoin(points int) entity {
	vx := roosterBaseVX
	if points > 0 && points <= 3 {
		vx = roosterBaseVX * float64(points+1) / 2.0
	} else if points > 3 {
		vx = roosterBaseVX * math.Min(3.1, 2.0+0.50*math.Log2(float64(points)/3.0))
	}
	return entity{x: 1600, y: 355, vx: vx}
}

func (g *game) resetRound(resetRun bool) {
	if resetRun {
		g.lives = startingLives
		g.level = 1
		g.score = 0
		g.classicFlip = false
		g.goatScale = 1
		g.run = runStats{}
		g.l8CompTickOffset = 0
		g.l7CompStartFrame = 0
		g.levelComps = [4]chamber.Composition{}
		g.exportModalOpen = false
		g.exportSel = [4]bool{}
		g.pendingPackLevel = 0
		g.pendingPackMode = ""
		g.l7FloatBlend = 0
		g.goatPile = nil
		g.goatPileTicks = 0
		g.goatPileEchoTicks = 0
	}
	g.run.committed = false
	if !g.isFinalLevel() {
		g.classicFlip = false
		g.goatScale = 1
	}
	if g.goatScale <= 0 {
		g.goatScale = 1
	}
	keepScale := g.goatScale
	if !g.isFinalLevel() || keepScale <= 0 {
		keepScale = 1
	}
	g.pinkie = entity{}
	g.scaleX = 1
	g.scaleY = 1
	g.goatState = goatState{
		hater:     newHater(0),
		goatScale: keepScale,
	}
	c := newCoin(0)
	g.coinState = coinState{
		coin:      c,
		coinBaseX: c.x,
		coinBaseY: 360,
		coinAlpha: 1,
	}
	g.rollCoinVariant()
	g.factor = 0
	g.points = 0
	g.frames = 0
	g.seconds = 0
	g.jumpsUsed = 0
	g.jumpBuffer = 0
	g.roundState = roundState{}
	g.celebrateTicks = 0
	g.l7HintTicks = 0
	g.donkBannerTicks = 0
	if g.isFinalLevel() && !g.classicFlip {
		g.l7HintTicks = 300
	}
	g.initLevelStickers()
	g.clearExtras()
	g.resetLifeToken()
	g.resetPowers()
	g.resetLevelThemes()
	g.phase = phasePlaying
}

// respawnAfterHit resets only the actors after a goat hit; the level clock, stickers, and
// round collection progress carry over so play resumes exactly where it left off.
func (g *game) respawnAfterHit() {
	g.pinkie = entity{}
	g.scaleX = 1
	g.scaleY = 1
	g.hater = newHater(0)
	g.goatMode = goatNormal
	g.goatTimer = 0
	g.goatTriggered = false
	g.respawnCoin(0)
	g.clearThemeHazardsNearSpawn()
	g.factor = 0
	g.points = 0
	g.streak = 0
	g.jumpsUsed = 0
	g.jumpBuffer = 0
	g.clearExtras()
	g.phase = phasePlaying
}

func (g *game) triggerCelebrate(ticks int) {
	if ticks > g.celebrateTicks {
		g.celebrateTicks = ticks
	}
}

func (g *game) isFinalLevel() bool {
	return g.level >= 1 && ((g.level-1)%7) == 6
}

func (g *game) levelDuration() int {
	if g.isFinalLevel() {
		return finalLevelSecs
	}
	return levelSeconds
}

func (g *game) levelSpeedScale() float64 {
	if g.level <= 1 {
		return 1.0
	}
	return math.Pow(1.06, float64(g.level-1))
}

func (g *game) pinkiePos() (float64, float64) {
	lungeX := 0.0
	if g.curLv() == 6 {
		lungeX = g.theme.apexLungeX
	}
	return pinkieBaseX + g.pinkie.x + lungeX, pinkieBaseY + g.pinkie.y
}

func intersectsAABB(ax, ay float64, a hitbox, bx, by float64, b hitbox) bool {
	return math.Abs(ax-bx) < (a.w+b.w)/2 && math.Abs(ay-by) < (a.h+b.h)/2
}
