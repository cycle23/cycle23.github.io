package main

import (
	"bytes"
	"io"
	"log"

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

type gameAudio struct {
	ctx      *audio.Context
	music    []musicTrack
	sfx      []sfxSet
	voices   []voiceSet
	musicIdx int
	sfxIdx   int
	voiceIdx int
	muted    bool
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

func loadAudio() *gameAudio {
	ctx := audio.NewContext(sampleRate)
	return &gameAudio{
		ctx: ctx,
		music: []musicTrack{
			{label: "Synth", path: "assets/audio/coldwet.ogg", player: newLoopPlayer(ctx, "assets/audio/coldwet.ogg")},
			{label: "Folk", path: "assets/audio/music_folk.ogg", player: newLoopPlayer(ctx, "assets/audio/music_folk.ogg")},
			{label: "GoldRush", path: "assets/audio/music_goldrush.ogg", player: newLoopPlayer(ctx, "assets/audio/music_goldrush.ogg")},
			{label: "Original", path: "assets/audio/orig_coldwet.ogg", player: newLoopPlayer(ctx, "assets/audio/orig_coldwet.ogg")},
		},
		sfx: []sfxSet{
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

func (a *gameAudio) toggleMute() {
	if a == nil {
		return
	}
	a.muted = !a.muted
	if p := a.activeMusic(); p != nil {
		if a.muted {
			p.SetVolume(0)
		} else {
			p.SetVolume(0.22)
		}
	}
}

func (a *gameAudio) cycleMusic() {
	if a == nil || len(a.music) == 0 {
		return
	}
	prev := a.activeMusic()
	wasPlaying := prev != nil && prev.IsPlaying()
	if prev != nil {
		prev.Pause()
		_ = prev.Rewind()
	}
	a.musicIdx = (a.musicIdx + 1) % len(a.music)
	if wasPlaying {
		a.playMusic()
	}
}

func (a *gameAudio) cycleSFX() {
	if a == nil || len(a.sfx) == 0 {
		return
	}
	a.sfxIdx = (a.sfxIdx + 1) % len(a.sfx)
}

func (a *gameAudio) cycleVoice() {
	if a == nil || len(a.voices) == 0 {
		return
	}
	a.voiceIdx = (a.voiceIdx + 1) % len(a.voices)
}

func (a *gameAudio) playMusic() {
	p := a.activeMusic()
	if p == nil {
		return
	}
	if a.muted {
		p.SetVolume(0)
	} else {
		p.SetVolume(0.22)
	}
	if !p.IsPlaying() {
		p.Play()
	}
}

func (a *gameAudio) stopMusic() {
	for _, tr := range a.music {
		if tr.player != nil {
			tr.player.Pause()
			_ = tr.player.Rewind()
		}
	}
}

func (a *gameAudio) playOneShot(data []byte, volume float64) {
	if a == nil || a.ctx == nil || a.muted || len(data) == 0 {
		return
	}
	p := a.ctx.NewPlayerFromBytes(data)
	p.SetVolume(volume)
	p.Play()
}

func (a *gameAudio) playEvents(events []string) {
	if a == nil || a.muted || len(a.sfx) == 0 {
		return
	}
	sfx := a.sfx[a.sfxIdx%len(a.sfx)]
	var vo voiceSet
	if len(a.voices) > 0 {
		vo = a.voices[a.voiceIdx%len(a.voices)]
	}
	for _, ev := range events {
		switch ev {
		case "hoof":
			a.playOneShot(sfx.hoof, 0.28)
		case "jump", "level_clear":
			a.playOneShot(sfx.jump, 0.90)
			if ev == "jump" {
				a.playOneShot(vo.jump, 0.85)
			}
		case "coin":
			a.playOneShot(sfx.coin, 0.88)
			a.playOneShot(vo.coin, 0.80)
		case "hit":
			a.playOneShot(sfx.gameover, 0.95)
			a.playOneShot(vo.gameover, 0.90)
		}
	}
}
