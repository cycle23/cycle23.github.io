package main

import (
	"bytes"
	"io"
	"log"

	"github.com/hajimehoshi/ebiten/v2/audio"
	"github.com/hajimehoshi/ebiten/v2/audio/vorbis"
)

const sampleRate = 44100

type gameAudio struct {
	ctx      *audio.Context
	music    *audio.Player
	hoof     []byte
	coin     []byte
	jump     []byte
	gameover []byte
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

func loadAudio() *gameAudio {
	ctx := audio.NewContext(sampleRate)
	ga := &gameAudio{
		ctx:      ctx,
		hoof:     loadVorbisBytes("assets/audio/hoof.ogg"),
		coin:     loadVorbisBytes("assets/audio/coin.ogg"),
		jump:     loadVorbisBytes("assets/audio/jump.ogg"),
		gameover: loadVorbisBytes("assets/audio/gameover.ogg"),
	}
	if musicBytes := loadVorbisBytes("assets/audio/coldwet.ogg"); musicBytes != nil {
		loop := audio.NewInfiniteLoop(bytes.NewReader(musicBytes), int64(len(musicBytes)))
		if player, err := ctx.NewPlayer(loop); err == nil {
			player.SetVolume(0.22)
			ga.music = player
		} else {
			log.Printf("audio: music player failed: %v", err)
		}
	}
	return ga
}

func (a *gameAudio) isMuted() bool {
	return a != nil && a.muted
}

func (a *gameAudio) toggleMute() {
	if a == nil {
		return
	}
	a.muted = !a.muted
	if a.music != nil {
		if a.muted {
			a.music.SetVolume(0)
		} else {
			a.music.SetVolume(0.22)
		}
	}
}

func (a *gameAudio) playMusic() {
	if a == nil || a.music == nil {
		return
	}
	if a.muted {
		a.music.SetVolume(0)
	} else {
		a.music.SetVolume(0.22)
	}
	if !a.music.IsPlaying() {
		a.music.Play()
	}
}

func (a *gameAudio) stopMusic() {
	if a == nil || a.music == nil {
		return
	}
	a.music.Pause()
	_ = a.music.Rewind()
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
	if a == nil || a.muted {
		return
	}
	for _, ev := range events {
		switch ev {
		case "hoof":
			a.playOneShot(a.hoof, 0.26)
		case "jump", "level_clear":
			a.playOneShot(a.jump, 0.92)
		case "coin":
			a.playOneShot(a.coin, 0.90)
		case "hit":
			a.playOneShot(a.gameover, 0.95)
		}
	}
}
