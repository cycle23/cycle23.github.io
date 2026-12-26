package main

import (
	"bytes"
	"io"
	"log"
	"os"

	"github.com/hajimehoshi/ebiten/v2/audio"
	"github.com/hajimehoshi/ebiten/v2/audio/vorbis"
)

const sampleRate = 44100

type gameAudio struct {
	ctx      *audio.Context
	music    *audio.Player
	coin     []byte
	jump     []byte
	gameover []byte
}

func loadVorbisBytes(path string) []byte {
	f, err := os.Open(path)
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
		coin:     loadVorbisBytes(mediaPath("sound", "coin.ogg")),
		jump:     loadVorbisBytes(mediaPath("sound", "jump.ogg")),
		gameover: loadVorbisBytes(mediaPath("sound", "gameover.ogg")),
	}
	if musicBytes := loadVorbisBytes(mediaPath("music", "coldwet.ogg")); musicBytes != nil {
		loop := audio.NewInfiniteLoop(bytes.NewReader(musicBytes), int64(len(musicBytes)))
		if player, err := ctx.NewPlayer(loop); err == nil {
			player.SetVolume(0.25)
			ga.music = player
		} else {
			log.Printf("audio: music player failed: %v", err)
		}
	}
	return ga
}

func (a *gameAudio) playMusic() {
	if a == nil || a.music == nil {
		return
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
	if a == nil || a.ctx == nil || len(data) == 0 {
		return
	}
	p := a.ctx.NewPlayerFromBytes(data)
	p.SetVolume(volume)
	p.Play()
}

func (a *gameAudio) playEvents(events []string) {
	if a == nil {
		return
	}
	for _, ev := range events {
		switch ev {
		case "jump", "level_clear":
			a.playOneShot(a.jump, 0.7)
		case "coin":
			a.playOneShot(a.coin, 0.7)
		case "hit":
			a.playOneShot(a.gameover, 0.8)
		}
	}
}
