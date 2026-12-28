package main

import (
	"bytes"
	"encoding/binary"
	"fmt"
	"io"
	"log"
	"math"
	"math/rand"
	"strings"

	"github.com/hajimehoshi/ebiten/v2/audio"
	"github.com/hajimehoshi/ebiten/v2/audio/vorbis"
)

const sampleRate = 44100

type pendingSwirl struct {
	delayTicks int
	variant    int
}

type musicTrack struct {
	label  string
	path   string
	player *audio.Player
}

type sfxSet struct {
	label    string
	hoof     []byte
	coin     []byte
	jump     []byte
	gameover []byte
}

type voiceSet struct {
	label    string
	coin     []byte
	jump     []byte
	gameover []byte
}

type levelVoiceBank struct {
	jump  [][]byte
	coin  [][]byte
	hit   [][]byte
	clear []byte
}

type gameAudio struct {
	ctx               *audio.Context
	music             []musicTrack
	ambience          []musicTrack
	sfx               []sfxSet
	voices            []voiceSet
	roosterCrow       []byte
	introVO           []byte
	levelClearVO      []byte
	jumpVariety       [][]byte
	coinVariety       [][]byte
	hitVariety        [][]byte
	levelVO             [7]levelVoiceBank
	countdown           [5][]byte // index 0 = "5" .. index 4 = "1"
	l8CountBeepA        []byte    // soft A4 metronome beep for Level 8 "3" and "2"
	l8CountBeepD        []byte    // crisp D5 metronome beep for Level 8 "1"
	l8GoatWhooshSFX     []byte    // subtle airy pass-by whoosh for Level 8 Goats
	l8GoatGrazeSFX      []byte    // soft muted thud+air-brush for Level 8 Goat hits
	l8FWLaunchSFX       []byte    // gentle rising firework rocket whistle-hiss
	l8FWBurstBank       [3][]byte // 3 varied distant festival firework booms + crackle tails
	buzzerSFX           []byte    // game-ending horn/buzzer right after "1"
	goatWindupSFX       []byte
	goatChargeSFX       []byte
	goatHopSFX          []byte
	goatPileVO          []byte
	finaleWonVO         []byte
	finaleLostVO        []byte
	trophyVO            map[string][]byte
	doubleJumpSFX       []byte
	pingSFX             []byte
	pingGoldSFX         []byte
	pingBank            [3][10][]byte // [timbre: sign/nature/object][pentatonic scale degree]
	tallyPopSFX         []byte
	tallyRowSFX         []byte
	tallyDoneSFX        []byte
	casinoBellSFX       []byte
	oneUpSFX            []byte
	powerUpSFX          []byte
	pwZapSFX            []byte
	pwBoingSFX          []byte
	pwCrashSFX          []byte
	pwFreezeSFX         []byte
	pwLassoSFX          []byte
	pwYodelSFX          []byte
	pwSwirlBank         [4][]byte
	symphNotes          [10][]byte
	classicBongSFX      []byte
	quartet             *quartetEngine
	pwSwirlMidSFX       []byte
	tinklySwirlSFX      []byte
	activeSwirls        []*audio.Player
	pendingSwirls       []pendingSwirl
	swirlFading         bool
	classicMode         bool
	jumpPlayer          *audio.Player
	jumpVOPlayer      *audio.Player
	roosterCrowPlayer *audio.Player
	coinVOPlayer      *audio.Player
	activeVOPlayer      *audio.Player
	pendingCoinVO       []byte
	pendingLevelClearVO []byte
	musicIdx            int
	sfxIdx            int
	voiceIdx          int
	volume            float64
	volumeInit        bool
	muted             bool
}

func loadVorbisBytes(path string) []byte {
	f, err := embeddedAssets.Open(path)
	if err != nil {
		log.Printf("audio: open %s failed: %v", path, err)
		return nil
	}
	defer f.Close()
	stream, err := vorbis.DecodeWithSampleRate(sampleRate, f)
	if err != nil {
		log.Printf("audio: decode %s failed: %v", path, err)
		return nil
	}
	data, err := io.ReadAll(stream)
	if err != nil {
		log.Printf("audio: read %s failed: %v", path, err)
		return nil
	}
	return data
}

func newLoopPlayer(ctx *audio.Context, path string) *audio.Player {
	musicBytes := loadVorbisBytes(path)
	if musicBytes == nil {
		return nil
	}
	loop := audio.NewInfiniteLoop(bytes.NewReader(musicBytes), int64(len(musicBytes)))
	player, err := ctx.NewPlayer(loop)
	if err != nil {
		log.Printf("audio: music player %s failed: %v", path, err)
		return nil
	}
	player.SetVolume(0.22)
	return player
}

func loadVO45(prefix string) [][]byte {
	clips := make([][]byte, 0, 15)
	for i := 1; i <= 15; i++ {
		path := fmt.Sprintf("assets/audio/vo45/%s_%02d.ogg", prefix, i)
		clips = append(clips, loadVorbisBytes(path))
	}
	return clips
}

// levelClipPool returns 5 clips per level for levels 1-3, then all 15 for level 4+.
func levelClipPool(clips [][]byte, level int) [][]byte {
	if len(clips) == 0 {
		return nil
	}
	if level >= 1 && level <= 3 && len(clips) >= level*5 {
		return clips[(level-1)*5 : level*5]
	}
	return clips
}

func loadLevelVO(lv int) levelVoiceBank {
	load5 := func(kind string) [][]byte {
		out := make([][]byte, 0, 5)
		for i := 1; i <= 5; i++ {
			out = append(out, loadVorbisBytes(fmt.Sprintf("assets/audio/lvlvo/l%d_%s_%02d.ogg", lv, kind, i)))
		}
		return out
	}
	return levelVoiceBank{
		jump:  load5("jump"),
		coin:  load5("coin"),
		hit:   load5("hit"),
		clear: loadVorbisBytes(fmt.Sprintf("assets/audio/lvlvo/l%d_clear.ogg", lv)),
	}
}

// buildCountdownTone blends from a crisp beep (stage 0 = "5") to a deep, loud stadium horn (stage 4 = "1").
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

func loadAudio() *gameAudio {
	ctx := audio.NewContext(sampleRate)
	var lvlVO [7]levelVoiceBank
	for lv := 1; lv <= 7; lv++ {
		lvlVO[lv-1] = loadLevelVO(lv)
	}
	defaultJump := loadVorbisBytes("assets/audio/toons_jump.ogg")
	return &gameAudio{
		ctx:           ctx,
		voiceIdx:      5, // Default to Fenrir fallback.
		volume:        1.0,
		volumeInit:    true,
		roosterCrow:   loadVorbisBytes("assets/audio/rooster_crow.ogg"),
		introVO:       loadVorbisBytes("assets/audio/f_intro.ogg"),
		levelClearVO:  loadVorbisBytes("assets/audio/f_level_clear.ogg"),
		jumpVariety:   loadVO45("jump"),
		coinVariety:   loadVO45("coin"),
		hitVariety:    loadVO45("hit"),
		levelVO:       lvlVO,
		countdown:     buildCountdownBank(),
		l8CountBeepA:    buildL8CountBeepSFX(440.0, 0.11, 0.62),
		l8CountBeepD:    buildL8CountBeepSFX(587.33, 0.16, 0.68),
		l8GoatWhooshSFX: buildL8GoatWhooshSFX(),
		l8GoatGrazeSFX:  buildL8GoatGrazeSFX(),
		l8FWLaunchSFX:   buildL8FireworkLaunchSFX(),
		l8FWBurstBank:   buildL8FireworkBurstBank(),
		buzzerSFX:     buildBuzzerSFX(),
		goatWindupSFX: buildGoatWindupSFX(),
		goatChargeSFX: buildGoatChargeSFX(),
		goatHopSFX:    buildGoatHopSFX(),
		goatPileVO:    loadVorbisBytes("assets/audio/goatpile_killed.ogg"),
		finaleWonVO:   loadVorbisBytes("assets/audio/finale_won.ogg"),
		finaleLostVO:  loadVorbisBytes("assets/audio/finale_lost.ogg"),
		trophyVO:      make(map[string][]byte),
		doubleJumpSFX: pitchShiftPCM(defaultJump, 1.28),
		pingSFX:       buildPingSFX(),
		pingGoldSFX:   buildPingGoldSFX(),
		pingBank:      buildPingBank(),
		tallyPopSFX:   buildTallyPopSFX(),
		tallyRowSFX:   buildTallyRowSFX(),
		tallyDoneSFX:  buildTallyDoneSFX(),
		casinoBellSFX: buildCasinoBellSFX(),
		oneUpSFX:      buildOneUpSFX(),
		powerUpSFX:    buildSweepSFX(330, 1320, 0.35, 0),
		pwZapSFX:      buildSweepSFX(1800, 220, 0.22, 1),
		pwBoingSFX:    buildSweepSFX(180, 520, 0.28, 2),
		pwCrashSFX:    buildNoiseThudSFX(),
		pwFreezeSFX:   buildSweepSFX(2400, 1600, 0.32, 3),
		pwLassoSFX:    buildLassoSFX(),
		pwYodelSFX:    buildYodelSFX(),
		pwSwirlBank:   buildSwirlBank(),
		symphNotes:     buildSymphonicNoteBank(),
		classicBongSFX: buildClassicBongSFX(),
		quartet:       newQuartetEngine(ctx),
		pwSwirlMidSFX: buildMidSwirlSFX(),
		tinklySwirlSFX: buildTinklySwirlSFX(),
		music: []musicTrack{
			{label: "Default", path: "assets/audio/music_folk.ogg", player: newLoopPlayer(ctx, "assets/audio/music_folk.ogg")},
			{label: "Synth", path: "assets/audio/coldwet.ogg", player: newLoopPlayer(ctx, "assets/audio/coldwet.ogg")},
			{label: "GoldRush", path: "assets/audio/music_goldrush.ogg", player: newLoopPlayer(ctx, "assets/audio/music_goldrush.ogg")},
			{label: "Ragtime", path: "assets/audio/music_ragtime.ogg", player: newLoopPlayer(ctx, "assets/audio/music_ragtime.ogg")},
			{label: "FiddleHyb", path: "assets/audio/music_fiddle_hybrid.ogg", player: newLoopPlayer(ctx, "assets/audio/music_fiddle_hybrid.ogg")},
			{label: "Polka", path: "assets/audio/music_polka.ogg", player: newLoopPlayer(ctx, "assets/audio/music_polka.ogg")},
			{label: "Original", path: "assets/audio/orig_coldwet.ogg", player: newLoopPlayer(ctx, "assets/audio/orig_coldwet.ogg")},
		},
		ambience: []musicTrack{
			{label: "Farm", path: "assets/audio/amb_l1_farm.ogg", player: newLoopPlayer(ctx, "assets/audio/amb_l1_farm.ogg")},
			{label: "Meadow", path: "assets/audio/amb_l2_meadow.ogg", player: newLoopPlayer(ctx, "assets/audio/amb_l2_meadow.ogg")},
			{label: "Canyon", path: "assets/audio/amb_l3_canyon.ogg", player: newLoopPlayer(ctx, "assets/audio/amb_l3_canyon.ogg")},
			{label: "Town", path: "assets/audio/amb_l5_town.ogg", player: newLoopPlayer(ctx, "assets/audio/amb_l5_town.ogg")},
			{label: "Forest", path: "assets/audio/amb_l6_forest.ogg", player: newLoopPlayer(ctx, "assets/audio/amb_l6_forest.ogg")},
			{label: "Alpine", path: "assets/audio/amb_l7_alpine.ogg", player: newLoopPlayer(ctx, "assets/audio/amb_l7_alpine.ogg")},
			{label: "Original", path: "assets/audio/amb_l4_psyched.ogg", player: newLoopPlayer(ctx, "assets/audio/amb_l4_psyched.ogg")},
		},
		sfx: []sfxSet{
			{
				label:    "Default",
				hoof:     loadVorbisBytes("assets/audio/hoof.ogg"),
				coin:     loadVorbisBytes("assets/audio/coin.ogg"),
				jump:     loadVorbisBytes("assets/audio/toons_jump.ogg"),
				gameover: loadVorbisBytes("assets/audio/hyb_gameover.ogg"),
			},
			{
				label:    "Synth",
				hoof:     loadVorbisBytes("assets/audio/hoof.ogg"),
				coin:     loadVorbisBytes("assets/audio/coin.ogg"),
				jump:     loadVorbisBytes("assets/audio/jump.ogg"),
				gameover: loadVorbisBytes("assets/audio/gameover.ogg"),
			},
			{
				label:    "AudioGen",
				hoof:     loadVorbisBytes("assets/audio/ag_hoof.ogg"),
				coin:     loadVorbisBytes("assets/audio/ag_coin.ogg"),
				jump:     loadVorbisBytes("assets/audio/ag_jump.ogg"),
				gameover: loadVorbisBytes("assets/audio/ag_gameover.ogg"),
			},
			{
				label:    "Original",
				coin:     loadVorbisBytes("assets/audio/orig_coin.ogg"),
				jump:     loadVorbisBytes("assets/audio/orig_jump.ogg"),
				gameover: loadVorbisBytes("assets/audio/orig_gameover.ogg"),
			},
			{
				label:    "Hybrid",
				hoof:     loadVorbisBytes("assets/audio/hyb_hoof.ogg"),
				coin:     loadVorbisBytes("assets/audio/hyb_coin.ogg"),
				jump:     loadVorbisBytes("assets/audio/hyb_jump.ogg"),
				gameover: loadVorbisBytes("assets/audio/hyb_gameover.ogg"),
			},
			{
				label:    "CartoonFX",
				hoof:     loadVorbisBytes("assets/audio/toons_hoof.ogg"),
				coin:     loadVorbisBytes("assets/audio/toons_coin.ogg"),
				jump:     loadVorbisBytes("assets/audio/toons_jump.ogg"),
				gameover: loadVorbisBytes("assets/audio/toons_gameover.ogg"),
			},
			{
				label:    "BarnLoFi",
				hoof:     loadVorbisBytes("assets/audio/lofi_hoof.ogg"),
				coin:     loadVorbisBytes("assets/audio/lofi_coin.ogg"),
				jump:     loadVorbisBytes("assets/audio/lofi_jump.ogg"),
				gameover: loadVorbisBytes("assets/audio/lofi_gameover.ogg"),
			},
		},
		voices: []voiceSet{
			{label: "Off"},
			{
				label:    "Miner",
				coin:     loadVorbisBytes("assets/audio/miner_custom_coin.ogg"),
				jump:     loadVorbisBytes("assets/audio/miner_custom_jump.ogg"),
				gameover: loadVorbisBytes("assets/audio/miner_custom_gameover.ogg"),
			},
			{
				label:    "Algenib",
				coin:     loadVorbisBytes("assets/audio/miner_algenib_coin.ogg"),
				jump:     loadVorbisBytes("assets/audio/miner_algenib_jump.ogg"),
				gameover: loadVorbisBytes("assets/audio/miner_algenib_gameover.ogg"),
			},
			{
				label:    "Squeak",
				coin:     loadVorbisBytes("assets/audio/vo_squeak_coin.ogg"),
				jump:     loadVorbisBytes("assets/audio/vo_squeak_jump.ogg"),
				gameover: loadVorbisBytes("assets/audio/vo_squeak_gameover.ogg"),
			},
			{
				label:    "Radio",
				coin:     loadVorbisBytes("assets/audio/vo_radio_coin.ogg"),
				jump:     loadVorbisBytes("assets/audio/vo_radio_jump.ogg"),
				gameover: loadVorbisBytes("assets/audio/vo_radio_gameover.ogg"),
			},
			{
				label:    "Fenrir",
				coin:     loadVorbisBytes("assets/audio/vo_fenrir_coin.ogg"),
				jump:     loadVorbisBytes("assets/audio/vo_fenrir_jump.ogg"),
				gameover: loadVorbisBytes("assets/audio/vo_fenrir_gameover.ogg"),
			},
		},
	}
}

func (a *gameAudio) activeMusic() *audio.Player {
	if a == nil || len(a.music) == 0 {
		return nil
	}
	return a.music[a.musicIdx%len(a.music)].player
}

func (a *gameAudio) musicLabel() string {
	if a == nil || len(a.music) == 0 {
		return "None"
	}
	return a.music[a.musicIdx%len(a.music)].label
}

func (a *gameAudio) sfxLabel() string {
	if a == nil || len(a.sfx) == 0 {
		return "None"
	}
	return a.sfx[a.sfxIdx%len(a.sfx)].label
}

func (a *gameAudio) voiceLabel() string {
	if a == nil || len(a.voices) == 0 {
		return "Off"
	}
	return a.voices[a.voiceIdx%len(a.voices)].label
}

func (a *gameAudio) isMuted() bool {
	return a != nil && a.muted
}

func (a *gameAudio) masterVolume() float64 {
	if a == nil {
		return 1.0
	}
	if !a.volumeInit {
		return 1.0
	}
	return a.volume
}

func (a *gameAudio) adjustVolume(delta float64) {
	if a == nil {
		return
	}
	if !a.volumeInit {
		a.volume = 1.0
		a.volumeInit = true
	}
	v := math.Round((a.volume+delta)*100) / 100
	if v < 0 {
		v = 0
	} else if v > 1 {
		v = 1
	}
	a.volume = v
	if delta > 0 && a.muted {
		a.muted = false
	}
	if p := a.activeMusic(); p != nil {
		if a.muted {
			p.SetVolume(0)
		} else {
			p.SetVolume(0.22 * a.volume)
		}
	}
	if amb := a.activeAmbience(); amb != nil {
		if a.muted {
			amb.SetVolume(0)
		} else {
			amb.SetVolume(0.14 * a.volume)
		}
	}
	if a.quartet != nil && a.quartet.player != nil {
		if a.muted {
			a.quartet.player.SetVolume(0)
		} else {
			a.quartet.player.SetVolume(0.62 * a.volume)
		}
	}
}

func stopPlayer(p **audio.Player) {
	if *p != nil {
		(*p).Pause()
		*p = nil
	}
}

func (a *gameAudio) stopJumpAudio() {
	if a == nil {
		return
	}
	stopPlayer(&a.jumpPlayer)
	stopPlayer(&a.jumpVOPlayer)
}

func (a *gameAudio) stopAllVO() {
	if a == nil {
		return
	}
	a.pendingCoinVO = nil
	a.pendingLevelClearVO = nil
	stopPlayer(&a.coinVOPlayer)
	stopPlayer(&a.activeVOPlayer)
	stopPlayer(&a.roosterCrowPlayer)
}

func (a *gameAudio) anyVOPlaying() bool {
	if a == nil {
		return false
	}
	for _, p := range []*audio.Player{a.roosterCrowPlayer, a.coinVOPlayer, a.jumpVOPlayer, a.activeVOPlayer} {
		if p != nil && p.IsPlaying() {
			return true
		}
	}
	return false
}

func (a *gameAudio) tick() {
	if a == nil || a.muted {
		return
	}
	if len(a.pendingSwirls) > 0 {
		rem := a.pendingSwirls[:0]
		for _, ps := range a.pendingSwirls {
			ps.delayTicks--
			if ps.delayTicks <= 0 {
				if p := a.playOneShot(a.pwSwirlBank[ps.variant%len(a.pwSwirlBank)], 0.58); p != nil {
					a.activeSwirls = append(a.activeSwirls, p)
				}
			} else {
				rem = append(rem, ps)
			}
		}
		a.pendingSwirls = rem
	}
	if a.swirlFading && len(a.activeSwirls) > 0 {
		kept := a.activeSwirls[:0]
		for _, p := range a.activeSwirls {
			if p == nil || !p.IsPlaying() {
				continue
			}
			v := p.Volume() * 0.88
			if v < 0.02 {
				p.Pause()
				continue
			}
			p.SetVolume(v)
			kept = append(kept, p)
		}
		a.activeSwirls = kept
		if len(a.activeSwirls) == 0 {
			a.swirlFading = false
		}
	}
	if len(a.pendingCoinVO) > 0 {
		if a.roosterCrowPlayer != nil && a.roosterCrowPlayer.IsPlaying() {
			return
		}
		vo := a.pendingCoinVO
		a.pendingCoinVO = nil
		a.coinVOPlayer = a.playOneShot(vo, 0.88)
		return
	}
	if len(a.pendingLevelClearVO) > 0 && !a.anyVOPlaying() {
		vo := a.pendingLevelClearVO
		a.pendingLevelClearVO = nil
		a.activeVOPlayer = a.playOneShot(vo, 0.90)
	}
}

func (a *gameAudio) activeAmbience() *audio.Player {
	if a == nil || len(a.ambience) == 0 {
		return nil
	}
	return a.ambience[a.musicIdx%len(a.ambience)].player
}

func (a *gameAudio) toggleMute() {
	if a == nil {
		return
	}
	a.muted = !a.muted
	if a.muted {
		a.stopJumpAudio()
		a.stopAllVO()
	}
	if p := a.activeMusic(); p != nil {
		if a.muted {
			p.SetVolume(0)
		} else {
			p.SetVolume(0.22 * a.masterVolume())
		}
	}
	if amb := a.activeAmbience(); amb != nil {
		if a.muted {
			amb.SetVolume(0)
		} else {
			amb.SetVolume(0.14 * a.masterVolume())
		}
	}
	if a.quartet != nil && a.quartet.player != nil {
		if a.muted {
			a.quartet.player.SetVolume(0)
		} else {
			a.quartet.player.SetVolume(0.62 * a.masterVolume())
		}
	}
}

func wrapIdx(idx, delta, n int) int {
	return ((idx+delta)%n + n) % n
}

// playTrophyVO announces a trophy by its exact spoken name if available, otherwise by its level voice.
func (a *gameAudio) playTrophyVO(level int, key string) {
	if a == nil || a.muted {
		return
	}
	stopPlayer(&a.activeVOPlayer)
	if key != "" {
		if clip, ok := a.trophyVO[key]; ok {
			if len(clip) > 0 {
				a.activeVOPlayer = a.playOneShot(clip, 1.0)
				return
			}
		} else {
			path := "assets/audio/trophyvo/" + key + ".ogg"
			if f, err := embeddedAssets.Open(path); err == nil {
				_ = f.Close()
				clip := loadVorbisBytes(path)
				a.trophyVO[key] = clip
				if len(clip) > 0 {
					a.activeVOPlayer = a.playOneShot(clip, 1.0)
					return
				}
			} else {
				a.trophyVO[key] = nil
			}
		}
	}
	lvBank := a.levelVO[wrapIdx(level-1, 0, len(a.levelVO))]
	for _, pool := range [][][]byte{lvBank.coin, lvBank.jump} {
		for _, clip := range pool {
			if len(clip) > 0 {
				pick := pool[rand.Intn(len(pool))]
				if len(pick) > 0 {
					a.activeVOPlayer = a.playOneShot(pick, 0.92)
					return
				}
			}
		}
	}
}

func (a *gameAudio) setMusicForLevel(level int) {
	if a == nil || len(a.music) == 0 {
		return
	}
	next := wrapIdx(level-1, 0, len(a.music))
	if next == a.musicIdx {
		return
	}
	prev := a.activeMusic()
	prevAmb := a.activeAmbience()
	wasPlaying := prev != nil && prev.IsPlaying()
	if prev != nil {
		prev.Pause()
		_ = prev.Rewind()
	}
	if prevAmb != nil {
		prevAmb.Pause()
		_ = prevAmb.Rewind()
	}
	a.musicIdx = next
	if wasPlaying {
		a.playMusic()
	}
}

func (a *gameAudio) cycleMusic(delta int) {
	if a == nil || len(a.music) == 0 {
		return
	}
	prev := a.activeMusic()
	wasPlaying := prev != nil && prev.IsPlaying()
	if prev != nil {
		prev.Pause()
		_ = prev.Rewind()
	}
	a.musicIdx = wrapIdx(a.musicIdx, delta, len(a.music))
	if wasPlaying {
		a.playMusic()
	}
}

func (a *gameAudio) cycleSFX(delta int) {
	if a == nil || len(a.sfx) == 0 {
		return
	}
	a.sfxIdx = wrapIdx(a.sfxIdx, delta, len(a.sfx))
}

func (a *gameAudio) cycleVoice(delta int) {
	if a == nil || len(a.voices) == 0 {
		return
	}
	a.voiceIdx = wrapIdx(a.voiceIdx, delta, len(a.voices))
}

func (a *gameAudio) setClassicMode(on bool) {
	if a == nil || a.classicMode == on {
		return
	}
	a.classicMode = on
	if !on && a.quartet != nil {
		a.quartet.stopAll()
	}
	if amb := a.activeAmbience(); amb != nil {
		if on || a.muted {
			amb.SetVolume(0)
		} else {
			amb.SetVolume(0.14 * a.masterVolume())
		}
	}
}

func (a *gameAudio) playMusic() {
	if p := a.activeMusic(); p != nil {
		if a.muted {
			p.SetVolume(0)
		} else {
			p.SetVolume(0.22 * a.masterVolume())
		}
		if !p.IsPlaying() {
			p.Play()
		}
	}
	if amb := a.activeAmbience(); amb != nil {
		if a.muted || a.classicMode {
			amb.SetVolume(0)
		} else {
			amb.SetVolume(0.14 * a.masterVolume())
		}
		if !amb.IsPlaying() {
			amb.Play()
		}
	}
}

func (a *gameAudio) stopMusic() {
	for _, tr := range a.music {
		if tr.player != nil {
			tr.player.Pause()
			_ = tr.player.Rewind()
		}
	}
	for _, amb := range a.ambience {
		if amb.player != nil {
			amb.player.Pause()
			_ = amb.player.Rewind()
		}
	}
}

func (a *gameAudio) playOneShot(data []byte, volume float64) *audio.Player {
	if a == nil || a.ctx == nil || a.muted || len(data) == 0 {
		return nil
	}
	v := volume * a.masterVolume()
	if v <= 0 {
		return nil
	}
	p := a.ctx.NewPlayerFromBytes(data)
	p.SetVolume(v)
	p.Play()
	return p
}

func (a *gameAudio) playEvents(events []string, level int) {
	if a == nil || a.muted || len(a.sfx) == 0 {
		return
	}
	sfx := a.sfx[a.sfxIdx%len(a.sfx)]
	if a.classicMode {
		for _, s := range a.sfx {
			if s.label == "Original" {
				sfx = s
				break
			}
		}
	}
	var vo voiceSet
	if len(a.voices) > 0 {
		vo = a.voices[a.voiceIdx%len(a.voices)]
	}
	lvBank := a.levelVO[wrapIdx(level-1, 0, len(a.levelVO))]
	pickNonEmpty := func(pool [][]byte) []byte {
		if len(pool) == 0 {
			return nil
		}
		if clip := pool[rand.Intn(len(pool))]; len(clip) > 0 {
			return clip
		}
		for _, c := range pool {
			if len(c) > 0 {
				return c
			}
		}
		return nil
	}
	for _, ev := range events {
		if strings.HasPrefix(ev, "replay_") {
			raw := strings.TrimPrefix(ev, "replay_")
			switch raw {
			case "pw_swirl":
				a.playOneShot(a.pwSwirlBank[rand.Intn(len(a.pwSwirlBank))], 0.09)
			case "pw_swirl_mid":
				a.playOneShot(a.pwSwirlMidSFX, 0.085)
			case "power_up":
				a.playOneShot(a.powerUpSFX, 0.09)
			case "pw_zap":
				a.playOneShot(a.pwZapSFX, 0.09)
			case "pw_boing":
				a.playOneShot(a.pwBoingSFX, 0.09)
			case "pw_crash":
				a.playOneShot(a.pwCrashSFX, 0.09)
			case "pw_freeze":
				a.playOneShot(a.pwYodelSFX, 0.09)
			}
			continue
		}
		// Scale-tone sticker pings: "ping_<timbre>_<degree>" and "ping_gold_<d1>_<d2>".
		// Played as quiet, independent one-shots at low gain so they never mask or interrupt music/VO.
		if strings.HasPrefix(ev, "ping_gold") {
			a.playOneShot(a.pingGoldSFX, 0.34)
			a.playOneShot(a.tinklySwirlSFX, 0.42)
			if len(ev) == len("ping_gold_0_0") {
				d1, d2 := int(ev[10]-'0'), int(ev[12]-'0')
				a.playOneShot(a.pingBank[1][d1%10], 0.30)
				a.playOneShot(a.pingBank[1][d2%10], 0.30)
			}
			continue
		}
		if strings.HasPrefix(ev, "ping_") && len(ev) == len("ping_0_0") {
			timbre, deg := int(ev[5]-'0'), int(ev[7]-'0')
			a.playOneShot(a.pingBank[timbre%3][deg%10], 0.40)
			continue
		}
		if strings.HasPrefix(ev, "tally_pop_") && len(ev) == len("tally_pop_0") {
			a.playOneShot(a.pingBank[0][int(ev[10]-'0')%10], 0.38)
			continue
		}
		if strings.HasPrefix(ev, "symph_") && len(ev) == 8 {
			if deg := int(ev[6]-'0')*10 + int(ev[7]-'0'); deg >= 0 && deg < 24 {
				if a.classicMode && a.quartet != nil {
					ch := int32(0)
					var midi int32
					switch {
					case deg <= 5:
						ch = 3 // Contrabass (E1..D2)
						midi = int32(28 + deg*2)
					case deg <= 11:
						ch = 2 // Cello (C3..A3)
						midi = int32(48 + (deg-6)*2)
					case deg <= 17:
						ch = 1 // Viola (A3..F#4)
						midi = int32(57 + (deg-12)*2)
					default:
						ch = 0 // Violin (E4..D5)
						midi = int32(64 + (deg-18)*2)
					}
					a.quartet.playNote(ch, midi, 96, 36)
				} else {
					a.playOneShot(a.symphNotes[deg%10], 0.52)
				}
			}
			continue
		}
		switch ev {
		case "countdown_5", "countdown_4", "countdown_3", "countdown_2", "countdown_1":
			rem := int(ev[len(ev)-1] - '0')
			idx := 5 - rem // 0 for "5" .. 4 for "1"
			if idx >= 0 && idx < len(a.countdown) {
				vol := 0.55 + 0.11*float64(idx) // 0.55 on "5" .. 0.99 on final horn "1"
				a.playOneShot(a.countdown[idx], vol)
			}
		case "l8_beep_low":
			a.playOneShot(a.l8CountBeepA, 0.48)
		case "l8_beep_hi":
			a.playOneShot(a.l8CountBeepD, 0.54)
		case "l8_goat_whoosh":
			a.playOneShot(a.l8GoatWhooshSFX, 0.30)
		case "l8_goat_whoosh_soft":
			a.playOneShot(a.l8GoatWhooshSFX, 0.18)
		case "l8_goat_graze":
			a.playOneShot(a.l8GoatGrazeSFX, 0.36)
		case "l8_goat_graze_soft":
			a.playOneShot(a.l8GoatGrazeSFX, 0.22)
		case "l8_fw_launch":
			a.playOneShot(a.l8FWLaunchSFX, 0.22)
		case "l8_fw_burst":
			a.playOneShot(a.l8FWBurstBank[rand.Intn(len(a.l8FWBurstBank))], 0.38)
		case "classic_bong":
			a.playOneShot(a.classicBongSFX, 0.52)
		case "goat_windup":
			a.playOneShot(a.goatWindupSFX, 0.72)
		case "goat_charge":
			a.playOneShot(a.goatChargeSFX, 0.80)
		case "goat_hop":
			a.playOneShot(a.goatHopSFX, 0.68)
		case "goat_pile_sound":
			switch rand.Intn(3) {
			case 0:
				a.playOneShot(sfx.gameover, 0.42)
			case 1:
				a.playOneShot(a.goatWindupSFX, 0.45)
			default:
				a.playOneShot(a.goatHopSFX, 0.40)
			}
		case "goat_pile_vo":
			a.activeVOPlayer = a.playOneShot(a.goatPileVO, 0.95)
		case "finale_won":
			a.activeVOPlayer = a.playOneShot(a.finaleWonVO, 0.95)
		case "finale_lost":
			a.activeVOPlayer = a.playOneShot(a.finaleLostVO, 0.95)
		case "hoof":
			if !a.classicMode {
				a.playOneShot(sfx.hoof, 0.28)
			}
		case "intro":
			a.activeVOPlayer = a.playOneShot(a.introVO, 0.90)
		case "ping":
			a.playOneShot(a.pingSFX, 0.40)
		case "tally_pop":
			a.playOneShot(a.tallyPopSFX, 0.40)
		case "power_up":
			a.playOneShot(a.powerUpSFX, 0.55)
		case "pw_zap":
			a.playOneShot(a.pwZapSFX, 0.80)
			a.playOneShot(a.goatHopSFX, 0.45)
		case "pw_boing":
			a.playOneShot(a.pwBoingSFX, 0.82)
			a.playOneShot(a.goatHopSFX, 0.50)
		case "pw_crash":
			a.playOneShot(a.pwCrashSFX, 0.85)
		case "pw_lasso":
			a.playOneShot(a.pwLassoSFX, 0.85)
		case "pw_freeze":
			a.playOneShot(a.pwYodelSFX, 0.88)
			a.playOneShot(a.pwFreezeSFX, 0.55)
		case "pw_swirl":
			a.swirlFading = false
			// Stagger 100-200ms (6-12 ticks) so simultaneous goat hits start off-kilter.
			a.pendingSwirls = append(a.pendingSwirls, pendingSwirl{
				delayTicks: 6 + rand.Intn(7),
				variant:    rand.Intn(len(a.pwSwirlBank)),
			})
		case "pw_swirl_mid":
			if p := a.playOneShot(a.pwSwirlMidSFX, 0.56); p != nil {
				a.activeSwirls = append(a.activeSwirls, p)
			}
		case "swirl_fadeout":
			a.pendingSwirls = nil
			a.swirlFading = true
		case "rooster_tinkle_in":
			a.playOneShot(buildTinkleSFX(true), 0.38)
		case "rooster_tinkle_out":
			a.playOneShot(buildTinkleSFX(false), 0.38)
		case "one_up":
			a.playOneShot(a.oneUpSFX, 0.60)
		case "life_appear":
			a.playOneShot(a.pingGoldSFX, 0.30)
		case "tally_row":
			a.playOneShot(a.tallyRowSFX, 0.40)
		case "tally_done":
			a.playOneShot(a.tallyDoneSFX, 0.50)
		case "casino_bell":
			a.playOneShot(a.casinoBellSFX, 0.85)
		case "double_jump":
			stopPlayer(&a.jumpPlayer)
			clip := a.doubleJumpSFX
			if a.classicMode && len(sfx.jump) > 0 {
				clip = pitchShiftPCM(sfx.jump, 1.28)
			}
			a.jumpPlayer = a.playOneShot(clip, 0.90)
		case "jump":
			// Only restart the jump SFX; let every voice-over clip finish playing naturally.
			stopPlayer(&a.jumpPlayer)
			a.jumpPlayer = a.playOneShot(sfx.jump, 0.88)
			if !a.classicMode && rand.Float64() < 0.50 {
				clip := pickNonEmpty(lvBank.jump)
				if len(clip) == 0 {
					clip = vo.jump
					if pool := levelClipPool(a.jumpVariety, level); len(pool) > 0 {
						if pick := pool[rand.Intn(len(pool))]; len(pick) > 0 {
							clip = pick
						}
					}
				}
				a.jumpVOPlayer = a.playOneShot(clip, 0.84)
			}
		case "level_clear":
			stopPlayer(&a.jumpPlayer)
			a.playOneShot(a.buzzerSFX, 0.96)
			a.playOneShot(sfx.jump, 0.65)
			clearClip := lvBank.clear
			if len(clearClip) == 0 {
				clearClip = a.levelClearVO
			}
			if len(clearClip) > 0 {
				if a.anyVOPlaying() || len(a.pendingCoinVO) > 0 {
					a.pendingLevelClearVO = clearClip
				} else {
					a.activeVOPlayer = a.playOneShot(clearClip, 0.90)
				}
			}
		case "coin":
			// Let any currently playing voice finish naturally; queue coin VO until crow finishes.
			stopPlayer(&a.jumpPlayer)
			if a.classicMode {
				a.playOneShot(sfx.coin, 0.85)
				continue
			}
			a.roosterCrowPlayer = a.playOneShot(a.roosterCrow, 0.96)
			a.playOneShot(sfx.coin, 0.42)
			clip := pickNonEmpty(lvBank.coin)
			if len(clip) == 0 && len(vo.coin) > 0 {
				clip = vo.coin
				if pool := levelClipPool(a.coinVariety, level); len(pool) > 0 && vo.label == "Fenrir" {
					if pick := pool[rand.Intn(len(pool))]; len(pick) > 0 {
						clip = pick
					}
				}
			}
			if len(clip) > 0 {
				a.pendingCoinVO = clip
			}
		case "hit":
			stopPlayer(&a.jumpPlayer)
			a.playOneShot(sfx.gameover, 0.95)
			if a.classicMode {
				continue
			}
			clip := pickNonEmpty(lvBank.hit)
			if len(clip) == 0 && len(vo.gameover) > 0 {
				clip = vo.gameover
				if pool := levelClipPool(a.hitVariety, level); len(pool) > 0 && vo.label == "Fenrir" {
					if pick := pool[rand.Intn(len(pool))]; len(pick) > 0 {
						clip = pick
					}
				}
			}
			if len(clip) > 0 {
				a.activeVOPlayer = a.playOneShot(clip, 0.90)
			}
		}
	}
}

// Two-octave C-major pentatonic (C5..A6): any random letters always sound consonant together.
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

// buildLassoSFX: whip-crack transient + twirling rope whoosh + tight snap.
func buildLassoSFX() []byte {
	const dur = 0.38
	n := int(sampleRate * dur)
	buf := make([]byte, n*4)
	r := rand.New(rand.NewSource(77))
	phase := 0.0
	for i := 0; i < n; i++ {
		t := float64(i) / float64(sampleRate)
		// Twirling whoosh: modulated bandpass-like sine + airy noise
		f := 260 + 220*math.Sin(2*math.Pi*9.5*t)
		phase += 2 * math.Pi * f / float64(sampleRate)
		whoosh := 0.45 * math.Sin(phase) * math.Sin(math.Pi*t/dur)
		// Whip crack at t=0.22s
		crack := 0.0
		if dt := t - 0.22; dt >= 0 && dt < 0.06 {
			crack = (r.Float64()*2 - 1) * math.Exp(-dt*65) * 0.95
		}
		sig := whoosh + crack
		s := int16(math.Max(-1, math.Min(1, sig*0.80)) * 32767)
		lo, hi := byte(s), byte(s>>8)
		off := i * 4
		buf[off], buf[off+1], buf[off+2], buf[off+3] = lo, hi, lo, hi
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
