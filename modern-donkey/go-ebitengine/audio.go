package main

import (
	"bytes"
	"fmt"
	"github.com/hajimehoshi/ebiten/v2/audio"
	"github.com/hajimehoshi/ebiten/v2/audio/vorbis"
	"io"
	"log"
	"math"
	"math/rand"
	"strings"
)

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
	ctx                 *audio.Context
	music               []musicTrack
	ambience            []musicTrack
	sfx                 []sfxSet
	voices              []voiceSet
	roosterCrow         []byte
	introVO             []byte
	levelClearVO        []byte
	jumpVariety         [][]byte
	coinVariety         [][]byte
	hitVariety          [][]byte
	levelVO             [7]levelVoiceBank
	countdown           [5][]byte // index 0 = "5" .. index 4 = "1"
	l8CountBeepA        []byte    // soft A4 metronome beep for Level 8 "3" and "2"
	l8CountBeepD        []byte    // crisp D5 metronome beep for Level 8 "1"
	l8GoatWhooshSFX     []byte    // subtle airy pass-by whoosh for Level 8 Goats
	l8GoatGrazeSFX      []byte    // soft muted thud+air-brush for Level 8 Goat hits
	l8FWLaunchSFX       []byte    // gentle rising firework rocket whistle-hiss
	l8FWBurstBank       [3][]byte // 3 varied distant festival firework booms + crackle tails
	l8ShieldUpSFX       []byte    // rising crystalline major-9th chime on 3x Chorus Goat Shield
	l8ShieldDeflectSFX  []byte    // warm resonant bell-chord deflection + airy whoosh
	l4RagSpringSFX      []byte    // bouncy 1920s ragtime piano springboard chord
	l5ZenBowlSFX        []byte    // resonant Tibetan singing bowl shimmer for meditation freeze
	l6SkiLaunchSFX          []byte    // snowy ski-whoosh + alpine brass fifth fanfare
	l6ApexWhooshSFX         []byte    // aerodynamic wind rush + crystalline chime on L6 apex super-jump
	l6CliffFallSFX          []byte    // comical descending alpine slide-whistle
	l8FailTrumpetStabSFX    []byte    // Harmon/plunger-muted brass "wah-waaah" stab
	l8FailTrumpetCadenceSFX []byte    // classic 4-note descending fail trumpet cadence in D
	l8FailTrumpetSplatSFX   []byte    // cheeky muted-brass raspberry sputter
	l8GoatLaughSFX          []byte    // mocking caprine bleat-laughter (opening)
	l8GoatLaugh2SFX         []byte    // cheeky caprine snicker (mid-collapse)
	meditationDuck      bool
	buzzerSFX           []byte // game-ending horn/buzzer right after "1"
	goatWindupSFX       []byte
	goatChargeSFX       []byte
	goatHopSFX          []byte
	goatPileVO          []byte
	goatPileSounds      []*audio.Player
	levelAnnounceVO         [10][]byte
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
	pwShieldSFX         []byte
	pwYodelSFX          []byte
	pwYodelGetVO        []byte
	pwYodelHitVO        []byte
	pwPianoCrashVO      []byte
	pwFiddleShockVO     []byte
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
	jumpVOPlayer        *audio.Player
	roosterCrowPlayer   *audio.Player
	coinVOPlayer        *audio.Player
	activeVOPlayer      *audio.Player
	activeVOStream      *varSpeedPCMStream
	pausedPlayers       []*audio.Player
	trophySpeed         float64
	trophyVoiceSpeed    float64
	pendingCoinVO       []byte
	pendingLevelClearVO []byte
	musicIdx            int
	sfxIdx              int
	voiceIdx            int
	volume              float64
	volumeInit          bool
	muted               bool
}

func loadVorbisBytes(path string) []byte {
	data, err := readAssetBytes(path)
	if err != nil {
		return nil
	}
	stream, err := vorbis.DecodeWithSampleRate(sampleRate, bytes.NewReader(data))
	if err != nil {
		log.Printf("audio: decode %s failed: %v", path, err)
		return nil
	}
	out, err := io.ReadAll(stream)
	if err != nil {
		log.Printf("audio: read %s failed: %v", path, err)
		return nil
	}
	return out
}

func newLoopPlayer(ctx *audio.Context, path string) (*varSpeedPCMStream, *audio.Player) {
	musicBytes := loadVorbisBytes(path)
	if musicBytes == nil {
		return nil, nil
	}
	stream := newVarSpeedPCMStream(musicBytes, 1.0, true)
	player, err := ctx.NewPlayer(stream)
	if err != nil {
		log.Printf("audio: music player %s failed: %v", path, err)
		return nil, nil
	}
	player.SetVolume(0.22)
	return stream, player
}

func loadVO45(prefix string) [][]byte {
	clips := make([][]byte, 0, 15)
	for i := 1; i <= 15; i++ {
		path := fmt.Sprintf("assets/audio/vo45/%s_%02d.ogg", prefix, i)
		clips = append(clips, loadVorbisBytes(path))
	}
	return clips
}

func (a *gameAudio) ensureVO45Loaded(prefix string, idx int) {
	if a == nil || idx < 0 || idx >= 15 {
		return
	}
	var dst *[][]byte
	switch prefix {
	case "jump":
		dst = &a.jumpVariety
	case "coin":
		dst = &a.coinVariety
	case "hit":
		dst = &a.hitVariety
	default:
		return
	}
	if len(*dst) < 15 {
		grown := make([][]byte, 15)
		copy(grown, *dst)
		*dst = grown
	}
	if len((*dst)[idx]) == 0 {
		(*dst)[idx] = loadVorbisBytes(fmt.Sprintf("assets/audio/vo45/%s_%02d.ogg", prefix, idx+1))
	}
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

func (a *gameAudio) ensureLevelVOLoaded(lv int) {
	if a == nil || lv < 1 || lv > 7 {
		return
	}
	b := &a.levelVO[lv-1]
	if len(b.clear) == 0 && len(b.jump) == 0 {
		*b = loadLevelVO(lv)
	}
}

func (a *gameAudio) ensureLevelAnnounceLoaded(lv int) {
	if a == nil || lv < 1 || lv > len(a.levelAnnounceVO) {
		return
	}
	if len(a.levelAnnounceVO[lv-1]) == 0 {
		a.levelAnnounceVO[lv-1] = loadVorbisBytes(fmt.Sprintf("assets/audio/level_announce_%d.ogg", lv))
	}
}

func (a *gameAudio) ensureMusicLoaded(idx int) {
	if a == nil || idx < 0 || idx >= len(a.music) {
		return
	}
	if a.music[idx].player == nil && a.music[idx].path != "" {
		st, pl := newLoopPlayer(a.ctx, a.music[idx].path)
		a.music[idx].stream = st
		a.music[idx].player = pl
	}
}

func (a *gameAudio) ensureAmbienceLoaded(idx int) {
	if a == nil || idx < 0 || idx >= len(a.ambience) {
		return
	}
	if a.ambience[idx].player == nil && a.ambience[idx].path != "" {
		st, pl := newLoopPlayer(a.ctx, a.ambience[idx].path)
		a.ambience[idx].stream = st
		a.ambience[idx].player = pl
	}
}

func (a *gameAudio) ensureSFXLoaded(idx int) {
	if a == nil || idx < 0 || idx >= len(a.sfx) {
		return
	}
	s := &a.sfx[idx]
	if len(s.jump) > 0 || len(s.coin) > 0 {
		return
	}
	switch s.label {
	case "Synth":
		s.hoof = loadVorbisBytes("assets/audio/hoof.ogg")
		s.coin = loadVorbisBytes("assets/audio/coin.ogg")
		s.jump = loadVorbisBytes("assets/audio/jump.ogg")
		s.gameover = loadVorbisBytes("assets/audio/gameover.ogg")
	case "AudioGen":
		s.hoof = loadVorbisBytes("assets/audio/ag_hoof.ogg")
		s.coin = loadVorbisBytes("assets/audio/ag_coin.ogg")
		s.jump = loadVorbisBytes("assets/audio/ag_jump.ogg")
		s.gameover = loadVorbisBytes("assets/audio/ag_gameover.ogg")
	case "Original":
		s.coin = loadVorbisBytes("assets/audio/orig_coin.ogg")
		s.jump = loadVorbisBytes("assets/audio/orig_jump.ogg")
		s.gameover = loadVorbisBytes("assets/audio/orig_gameover.ogg")
	case "Hybrid":
		s.hoof = loadVorbisBytes("assets/audio/hyb_hoof.ogg")
		s.coin = loadVorbisBytes("assets/audio/hyb_coin.ogg")
		s.jump = loadVorbisBytes("assets/audio/hyb_jump.ogg")
		s.gameover = loadVorbisBytes("assets/audio/hyb_gameover.ogg")
	case "CartoonFX":
		s.hoof = loadVorbisBytes("assets/audio/toons_hoof.ogg")
		s.coin = loadVorbisBytes("assets/audio/toons_coin.ogg")
		s.jump = loadVorbisBytes("assets/audio/toons_jump.ogg")
		s.gameover = loadVorbisBytes("assets/audio/toons_gameover.ogg")
	case "BarnLoFi":
		s.hoof = loadVorbisBytes("assets/audio/lofi_hoof.ogg")
		s.coin = loadVorbisBytes("assets/audio/lofi_coin.ogg")
		s.jump = loadVorbisBytes("assets/audio/lofi_jump.ogg")
		s.gameover = loadVorbisBytes("assets/audio/lofi_gameover.ogg")
	}
}

func (a *gameAudio) ensureVoiceLoaded(idx int) {
	if a == nil || idx < 0 || idx >= len(a.voices) {
		return
	}
	v := &a.voices[idx]
	if v.label == "Off" || len(v.coin) > 0 || len(v.jump) > 0 {
		return
	}
	switch v.label {
	case "Miner":
		v.coin = loadVorbisBytes("assets/audio/miner_custom_coin.ogg")
		v.jump = loadVorbisBytes("assets/audio/miner_custom_jump.ogg")
		v.gameover = loadVorbisBytes("assets/audio/miner_custom_gameover.ogg")
	case "Algenib":
		v.coin = loadVorbisBytes("assets/audio/miner_algenib_coin.ogg")
		v.jump = loadVorbisBytes("assets/audio/miner_algenib_jump.ogg")
		v.gameover = loadVorbisBytes("assets/audio/miner_algenib_gameover.ogg")
	case "Squeak":
		v.coin = loadVorbisBytes("assets/audio/vo_squeak_coin.ogg")
		v.jump = loadVorbisBytes("assets/audio/vo_squeak_jump.ogg")
		v.gameover = loadVorbisBytes("assets/audio/vo_squeak_gameover.ogg")
	case "Radio":
		v.coin = loadVorbisBytes("assets/audio/vo_radio_coin.ogg")
		v.jump = loadVorbisBytes("assets/audio/vo_radio_jump.ogg")
		v.gameover = loadVorbisBytes("assets/audio/vo_radio_gameover.ogg")
	case "Fenrir":
		v.coin = loadVorbisBytes("assets/audio/vo_fenrir_coin.ogg")
		v.jump = loadVorbisBytes("assets/audio/vo_fenrir_jump.ogg")
		v.gameover = loadVorbisBytes("assets/audio/vo_fenrir_gameover.ogg")
	}
}

func (a *gameAudio) ensureQuartet() {
	if a == nil || a.quartet != nil || a.ctx == nil {
		return
	}
	a.quartet = newQuartetEngine(a.ctx)
}

func (a *gameAudio) ensureFinaleVOs() {
	if a == nil {
		return
	}
	if len(a.goatPileVO) == 0 {
		a.goatPileVO = loadVorbisBytes("assets/audio/goatpile_killed.ogg")
	}
	if len(a.finaleWonVO) == 0 {
		a.finaleWonVO = loadVorbisBytes("assets/audio/finale_won.ogg")
	}
	if len(a.finaleLostVO) == 0 {
		a.finaleLostVO = loadVorbisBytes("assets/audio/finale_lost.ogg")
	}
}

// buildCountdownTone blends from a crisp beep (stage 0 = "5") to a deep, loud stadium horn (stage 4 = "1").

func loadAudio() *gameAudio {
	ctx := audio.NewContext(sampleRate)
	var lvlVO [7]levelVoiceBank
	lvlVO[0] = loadLevelVO(1) // Boot loads Level 1 VO only; L2..L7 load lazily.
	defaultJump := loadVorbisBytes("assets/audio/toons_jump.ogg")
	a := &gameAudio{
		ctx:                     ctx,
		voiceIdx:                5, // Default to Fenrir fallback.
		volume:                  1.0,
		volumeInit:              true,
		roosterCrow:             loadVorbisBytes("assets/audio/rooster_crow.ogg"),
		introVO:                 loadVorbisBytes("assets/audio/f_intro.ogg"),
		levelClearVO:            loadVorbisBytes("assets/audio/f_level_clear.ogg"),
		jumpVariety:             make([][]byte, 15),
		coinVariety:             make([][]byte, 15),
		hitVariety:              make([][]byte, 15),
		levelVO:                 lvlVO,
		countdown:               buildCountdownBank(),
		l8CountBeepA:            buildL8CountBeepSFX(440.0, 0.11, 0.62),
		l8CountBeepD:            buildL8CountBeepSFX(587.33, 0.16, 0.68),
		l8GoatWhooshSFX:         buildL8GoatWhooshSFX(),
		l8GoatGrazeSFX:          buildL8GoatGrazeSFX(),
		l8FWLaunchSFX:           buildL8FireworkLaunchSFX(),
		l8FWBurstBank:           buildL8FireworkBurstBank(),
		l8ShieldUpSFX:           buildL8ShieldUpSFX(),
		l8ShieldDeflectSFX:      buildL8ShieldDeflectSFX(),
		l4RagSpringSFX:          buildL4RagSpringSFX(),
		l5ZenBowlSFX:            buildL5ZenBowlSFX(),
		l6SkiLaunchSFX:          buildL6SkiLaunchSFX(),
		l6ApexWhooshSFX:         buildL6ApexWhooshSFX(),
		l6CliffFallSFX:          buildL6CliffFallSFX(),
		l8FailTrumpetStabSFX:    buildL8FailTrumpetStabSFX(),
		l8FailTrumpetCadenceSFX: buildL8FailTrumpetCadenceSFX(),
		l8FailTrumpetSplatSFX:   buildL8FailTrumpetSplatSFX(),
		l8GoatLaughSFX:          buildL8GoatLaughSFX(0),
		l8GoatLaugh2SFX:         buildL8GoatLaughSFX(1),
		buzzerSFX:               buildBuzzerSFX(),
		goatWindupSFX:           buildGoatWindupSFX(),
		goatChargeSFX:           buildGoatChargeSFX(),
		goatHopSFX:              buildGoatHopSFX(),
		levelAnnounceVO:         [10][]byte{0: loadVorbisBytes("assets/audio/level_announce_1.ogg")},
		trophyVO:                make(map[string][]byte),
		trophySpeed:             1.0,
		trophyVoiceSpeed:        1.0,
		doubleJumpSFX:           pitchShiftPCM(defaultJump, 1.28),
		pingSFX:                 buildPingSFX(),
		pingGoldSFX:             buildPingGoldSFX(),
		pingBank:                buildPingBank(),
		tallyPopSFX:             buildTallyPopSFX(),
		tallyRowSFX:             buildTallyRowSFX(),
		tallyDoneSFX:            buildTallyDoneSFX(),
		casinoBellSFX:           buildCasinoBellSFX(),
		oneUpSFX:                buildOneUpSFX(),
		powerUpSFX:              buildSweepSFX(330, 1320, 0.35, 0),
		pwZapSFX:                buildExaggeratedLaserSFX(),
		pwBoingSFX:              buildSweepSFX(180, 520, 0.28, 2),
		pwCrashSFX:              buildNoiseThudSFX(),
		pwFreezeSFX:             buildIceFreezeSFX(),
		pwLassoSFX:              buildLassoSFX(),
		pwShieldSFX:             buildHayBaleBounceSFX(),
		pwYodelSFX:              buildYodelSFX(),
		pwYodelGetVO:            loadVorbisBytes("assets/audio/pw_yodel_get.ogg"),
		pwYodelHitVO:            loadVorbisBytes("assets/audio/pw_yodel_hit.ogg"),
		pwPianoCrashVO:          loadVorbisBytes("assets/audio/pw_piano_crash.ogg"),
		pwFiddleShockVO:         loadVorbisBytes("assets/audio/pw_fiddle_shock.ogg"),
		pwSwirlBank:             buildSwirlBank(),
		symphNotes:              buildSymphonicNoteBank(),
		classicBongSFX:          buildClassicBongSFX(),
		quartet:                 newQuartetEngine(ctx), // nil if sf2.pack not yet loaded; initialized lazily later
		pwSwirlMidSFX:           buildMidSwirlSFX(),
		tinklySwirlSFX:          buildTinklySwirlSFX(),
		music: []musicTrack{
			{label: "Default", path: "assets/audio/music_folk.ogg"},
			{label: "Synth", path: "assets/audio/coldwet.ogg"},
			{label: "GoldRush", path: "assets/audio/music_goldrush.ogg"},
			{label: "Ragtime", path: "assets/audio/music_ragtime.ogg"},
			{label: "FiddleHyb", path: "assets/audio/music_fiddle_hybrid.ogg"},
			{label: "Polka", path: "assets/audio/music_polka.ogg"},
			{label: "Original", path: "assets/audio/orig_coldwet.ogg"},
		},
		ambience: []musicTrack{
			{label: "Farm", path: "assets/audio/amb_l1_farm.ogg"},
			{label: "Meadow", path: "assets/audio/amb_l2_meadow.ogg"},
			{label: "Canyon", path: "assets/audio/amb_l3_canyon.ogg"},
			{label: "Town", path: "assets/audio/amb_l5_town.ogg"},
			{label: "Forest", path: "assets/audio/amb_l6_forest.ogg"},
			{label: "Alpine", path: "assets/audio/amb_l7_alpine.ogg"},
			{label: "Original", path: "assets/audio/amb_l4_psyched.ogg"},
		},
		sfx: []sfxSet{
			{
				label:    "Default",
				hoof:     loadVorbisBytes("assets/audio/hoof.ogg"),
				coin:     loadVorbisBytes("assets/audio/coin.ogg"),
				jump:     loadVorbisBytes("assets/audio/toons_jump.ogg"),
				gameover: loadVorbisBytes("assets/audio/hyb_gameover.ogg"),
			},
			{label: "Synth"},
			{label: "AudioGen"},
			{label: "Original"},
			{label: "Hybrid"},
			{label: "CartoonFX"},
			{label: "BarnLoFi"},
		},
		voices: []voiceSet{
			{label: "Off"},
			{label: "Miner"},
			{label: "Algenib"},
			{label: "Squeak"},
			{label: "Radio"},
			{
				label:    "Fenrir",
				coin:     loadVorbisBytes("assets/audio/vo_fenrir_coin.ogg"),
				jump:     loadVorbisBytes("assets/audio/vo_fenrir_jump.ogg"),
				gameover: loadVorbisBytes("assets/audio/vo_fenrir_gameover.ogg"),
			},
		},
	}
	// Boot loads only L1 music/ambience and vo45 1..5.
	a.ensureMusicLoaded(0)
	a.ensureAmbienceLoaded(0)
	for i := 0; i < 5; i++ {
		a.ensureVO45Loaded("jump", i)
		a.ensureVO45Loaded("coin", i)
		a.ensureVO45Loaded("hit", i)
	}
	return a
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
			a.quartet.player.SetVolume(1.15 * a.volume)
		}
	}
}

func (a *gameAudio) setMusicForLevel(level int) {
	if a == nil || len(a.music) == 0 {
		return
	}
	next := wrapIdx(level-1, 0, len(a.music))
	a.ensureMusicLoaded(next)
	a.ensureAmbienceLoaded(next)
	a.ensureLevelVOLoaded(level)
	a.ensureLevelAnnounceLoaded(level)
	if level >= 1 && level <= 3 {
		for i := (level - 1) * 5; i < level*5; i++ {
			a.ensureVO45Loaded("jump", i)
			a.ensureVO45Loaded("coin", i)
			a.ensureVO45Loaded("hit", i)
		}
	}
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
	a.ensureMusicLoaded(a.musicIdx)
	if wasPlaying {
		a.playMusic()
	}
}

func (a *gameAudio) cycleSFX(delta int) {
	if a == nil || len(a.sfx) == 0 {
		return
	}
	a.sfxIdx = wrapIdx(a.sfxIdx, delta, len(a.sfx))
	a.ensureSFXLoaded(a.sfxIdx)
}

func (a *gameAudio) cycleVoice(delta int) {
	if a == nil || len(a.voices) == 0 {
		return
	}
	a.voiceIdx = wrapIdx(a.voiceIdx, delta, len(a.voices))
	a.ensureVoiceLoaded(a.voiceIdx)
}

func (a *gameAudio) setClassicMode(on bool) {
	if a == nil || a.classicMode == on {
		return
	}
	a.classicMode = on
	if on {
		a.ensureQuartet()
	}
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
	if a == nil {
		return
	}
	a.ensureMusicLoaded(a.musicIdx)
	a.ensureAmbienceLoaded(a.musicIdx)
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
	if a == nil {
		return
	}
	a.setTrophyAudioSpeed(1.0, 1.0)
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

func (a *gameAudio) playEvents(events []string, level int) {
	if a == nil || a.muted || len(a.sfx) == 0 {
		return
	}
	a.ensureSFXLoaded(a.sfxIdx % len(a.sfx))
	sfx := a.sfx[a.sfxIdx%len(a.sfx)]
	if a.classicMode {
		for idx := range a.sfx {
			if a.sfx[idx].label == "Original" {
				a.ensureSFXLoaded(idx)
				sfx = a.sfx[idx]
				break
			}
		}
	}
	var vo voiceSet
	if len(a.voices) > 0 {
		a.ensureVoiceLoaded(a.voiceIdx % len(a.voices))
		vo = a.voices[a.voiceIdx%len(a.voices)]
	}
	if level >= 1 && level <= 7 {
		a.ensureLevelVOLoaded(level)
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
			case "pw_shield":
				a.playOneShot(a.pwShieldSFX, 0.09)
			case "pw_shock":
				if len(a.pwFiddleShockVO) > 0 {
					a.playOneShot(a.pwFiddleShockVO, 0.09)
				} else {
					a.playOneShot(a.pwBoingSFX, 0.09)
				}
			case "pw_crash":
				if len(a.pwPianoCrashVO) > 0 {
					a.playOneShot(a.pwPianoCrashVO, 0.09)
				} else {
					a.playOneShot(a.pwCrashSFX, 0.09)
				}
			case "pw_freeze":
				a.playOneShot(a.pwFreezeSFX, 0.09)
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
		if strings.HasPrefix(ev, "l8_sticker_soft_") && len(ev) == len("l8_sticker_soft_0") {
			deg := int(ev[len("l8_sticker_soft_")]-'0') % 10
			a.playOneShot(a.pingBank[0][deg], 0.10)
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
					a.quartet.playNote(ch, midi, 114, 36)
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
				vol := 0.50 + 0.08*float64(idx) // 0.50 on "5" .. 0.82 on final horn "1"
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
		case "l8_shield_up":
			a.playOneShot(a.l8ShieldUpSFX, 0.24)
		case "l8_shield_deflect":
			a.playOneShot(a.l8ShieldDeflectSFX, 0.42)
		case "l4_rag_spring":
			a.playOneShot(a.l4RagSpringSFX, 0.56)
		case "l5_zen_bowl":
			a.playOneShot(a.l5ZenBowlSFX, 0.62)
		case "l6_ski_launch":
			a.playOneShot(a.l6SkiLaunchSFX, 0.58)
		case "l6_apex_whoosh":
			a.playOneShot(a.l6ApexWhooshSFX, 0.62)
		case "l6_cliff_fall":
			a.playOneShot(a.l6CliffFallSFX, 0.52)
		case "l8_fail_trumpet_stab":
			a.playOneShot(a.l8FailTrumpetStabSFX, 0.58)
		case "l8_fail_trumpet_cadence":
			a.playOneShot(a.l8FailTrumpetCadenceSFX, 0.68)
		case "l8_fail_trumpet_splat":
			a.playOneShot(a.l8FailTrumpetSplatSFX, 0.62)
		case "l8_goat_laugh":
			a.playOneShot(a.l8GoatLaughSFX, 0.78)
		case "l8_goat_laugh_2":
			a.playOneShot(a.l8GoatLaugh2SFX, 0.72)
		case "l8_soft_ping":
			a.playOneShot(a.pingSFX, 0.16)
		case "classic_bong":
			a.playOneShot(a.classicBongSFX, 0.52)
		case "goat_windup":
			a.playOneShot(a.goatWindupSFX, 0.72)
		case "goat_charge":
			a.playOneShot(a.goatChargeSFX, 0.80)
		case "goat_hop":
			a.playOneShot(a.goatHopSFX, 0.68)
		case "goat_pile_sound":
			kept := a.goatPileSounds[:0]
			for _, p := range a.goatPileSounds {
				if p != nil && p.IsPlaying() {
					kept = append(kept, p)
				}
			}
			a.goatPileSounds = kept
			if len(a.goatPileSounds) >= 6 {
				break
			}
			stackScale := 1.0 / math.Sqrt(1.0+float64(len(a.goatPileSounds))*0.65)
			var p *audio.Player
			switch rand.Intn(3) {
			case 0:
				p = a.playOneShot(sfx.gameover, 0.16*stackScale)
			case 1:
				p = a.playOneShot(a.goatWindupSFX, 0.17*stackScale)
			default:
				p = a.playOneShot(a.goatHopSFX, 0.15*stackScale)
			}
			if p != nil {
				a.goatPileSounds = append(a.goatPileSounds, p)
			}
		case "goat_pile_vo":
			a.ensureFinaleVOs()
			a.activeVOPlayer = a.playOneShot(a.goatPileVO, 0.95)
		case "level_announce":
			idx := level - 1
			if idx < 0 {
				idx = 0
			} else if idx >= len(a.levelAnnounceVO) {
				idx = len(a.levelAnnounceVO) - 1
			}
			a.ensureLevelAnnounceLoaded(idx + 1)
			if len(a.levelAnnounceVO[idx]) > 0 {
				stopPlayer(&a.activeVOPlayer)
				a.activeVOPlayer = a.playOneShot(a.levelAnnounceVO[idx], 0.92)
			}
		case "finale_won":
			a.ensureFinaleVOs()
			a.activeVOPlayer = a.playOneShot(a.finaleWonVO, 0.95)
		case "finale_lost":
			a.ensureFinaleVOs()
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
		case "power_up_yodel":
			a.playOneShot(a.powerUpSFX, 0.30)
			if len(a.pwYodelGetVO) > 0 {
				a.activeVOPlayer = a.playOneShot(a.pwYodelGetVO, 0.95)
			} else {
				a.playOneShot(a.pwYodelSFX, 0.85)
			}
		case "pw_zap":
			a.playOneShot(a.pwZapSFX, 0.92)
			a.playOneShot(a.goatHopSFX, 0.38)
		case "pw_boing":
			a.playOneShot(a.pwBoingSFX, 0.82)
			a.playOneShot(a.goatHopSFX, 0.50)
		case "pw_shield":
			a.playOneShot(a.pwShieldSFX, 0.90)
			a.playOneShot(a.goatHopSFX, 0.38)
		case "pw_shock":
			if len(a.pwFiddleShockVO) > 0 {
				a.playOneShot(a.pwFiddleShockVO, 0.94)
			} else {
				a.playOneShot(a.pwBoingSFX, 0.85)
			}
		case "pw_crash":
			if len(a.pwPianoCrashVO) > 0 {
				a.playOneShot(a.pwPianoCrashVO, 0.95)
			} else {
				a.playOneShot(a.pwCrashSFX, 0.85)
			}
		case "pw_lasso":
			a.playOneShot(a.pwLassoSFX, 0.95)
		case "pw_freeze":
			if len(a.pwYodelHitVO) > 0 {
				a.activeVOPlayer = a.playOneShot(a.pwYodelHitVO, 0.95)
			} else {
				a.playOneShot(a.pwYodelSFX, 0.88)
			}
			a.playOneShot(a.pwFreezeSFX, 0.52)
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
			a.playOneShot(a.buzzerSFX, 0.72)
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
