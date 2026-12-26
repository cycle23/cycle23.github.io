package main

import (
	"bytes"
	"fmt"
	"io"
	"log"
	"math/rand"

	"github.com/hajimehoshi/ebiten/v2/audio"
	"github.com/hajimehoshi/ebiten/v2/audio/vorbis"
)

const sampleRate = 44100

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
	levelVO           [7]levelVoiceBank
	jumpPlayer        *audio.Player
	jumpVOPlayer      *audio.Player
	roosterCrowPlayer *audio.Player
	coinVOPlayer      *audio.Player
	activeVOPlayer    *audio.Player
	pendingCoinVO     []byte
	musicIdx          int
	sfxIdx            int
	voiceIdx          int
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

func loadAudio() *gameAudio {
	ctx := audio.NewContext(sampleRate)
	var lvlVO [7]levelVoiceBank
	for lv := 1; lv <= 7; lv++ {
		lvlVO[lv-1] = loadLevelVO(lv)
	}
	return &gameAudio{
		ctx:          ctx,
		voiceIdx:     5, // Default to Fenrir fallback.
		roosterCrow:  loadVorbisBytes("assets/audio/rooster_crow.ogg"),
		introVO:      loadVorbisBytes("assets/audio/f_intro.ogg"),
		levelClearVO: loadVorbisBytes("assets/audio/f_level_clear.ogg"),
		jumpVariety:  loadVO45("jump"),
		coinVariety:  loadVO45("coin"),
		hitVariety:   loadVO45("hit"),
		levelVO:      lvlVO,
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
	stopPlayer(&a.coinVOPlayer)
	stopPlayer(&a.activeVOPlayer)
	stopPlayer(&a.roosterCrowPlayer)
}

func (a *gameAudio) tick() {
	if a == nil || a.muted || len(a.pendingCoinVO) == 0 {
		return
	}
	if a.roosterCrowPlayer != nil && a.roosterCrowPlayer.IsPlaying() {
		return
	}
	vo := a.pendingCoinVO
	a.pendingCoinVO = nil
	a.coinVOPlayer = a.playOneShot(vo, 0.88)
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
			p.SetVolume(0.22)
		}
	}
	if amb := a.activeAmbience(); amb != nil {
		if a.muted {
			amb.SetVolume(0)
		} else {
			amb.SetVolume(0.14)
		}
	}
}

func wrapIdx(idx, delta, n int) int {
	return ((idx+delta)%n + n) % n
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

func (a *gameAudio) playMusic() {
	if p := a.activeMusic(); p != nil {
		if a.muted {
			p.SetVolume(0)
		} else {
			p.SetVolume(0.22)
		}
		if !p.IsPlaying() {
			p.Play()
		}
	}
	if amb := a.activeAmbience(); amb != nil {
		if a.muted {
			amb.SetVolume(0)
		} else {
			amb.SetVolume(0.14)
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
	p := a.ctx.NewPlayerFromBytes(data)
	p.SetVolume(volume)
	p.Play()
	return p
}

func (a *gameAudio) playEvents(events []string, level int) {
	if a == nil || a.muted || len(a.sfx) == 0 {
		return
	}
	sfx := a.sfx[a.sfxIdx%len(a.sfx)]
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
		switch ev {
		case "hoof":
			a.playOneShot(sfx.hoof, 0.28)
		case "intro":
			a.activeVOPlayer = a.playOneShot(a.introVO, 0.90)
		case "jump":
			// Only restart the jump SFX; let every voice-over clip finish playing naturally.
			stopPlayer(&a.jumpPlayer)
			a.jumpPlayer = a.playOneShot(sfx.jump, 0.88)
			if rand.Float64() < 0.50 {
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
			a.playOneShot(sfx.jump, 0.80)
			clearClip := lvBank.clear
			if len(clearClip) == 0 {
				clearClip = a.levelClearVO
			}
			if len(clearClip) > 0 {
				a.activeVOPlayer = a.playOneShot(clearClip, 0.90)
			}
		case "coin":
			// Let any currently playing voice finish naturally; queue coin VO until crow finishes.
			stopPlayer(&a.jumpPlayer)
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
