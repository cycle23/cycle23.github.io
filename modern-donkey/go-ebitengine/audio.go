package main

import (
	"bytes"
	"io"
	"os"

	"github.com/hajimehoshi/ebiten/v2/audio"
	"github.com/hajimehoshi/ebiten/v2/audio/mp3"
)

const sampleRate = 44100

type gameAudio struct {
	ctx      *audio.Context
	music    *audio.Player
	coin     []byte
	jump     []byte
	gameover []byte
}

func loadMP3Bytes(path string) []byte {
	f, err := os.Open(path)
	if err != nil {
		return nil
	}
	defer f.Close()
	stream, err := mp3.DecodeWithSampleRate(sampleRate, f)
	if err != nil {
		return nil
	}
	data, err := io.ReadAll(stream)
	if err != nil {
		return nil
	}
	return data
}

func loadAudio() *gameAudio {
	ctx := audio.NewContext(sampleRate)
	ga := &gameAudio{
		ctx:      ctx,
		coin:     loadMP3Bytes(mediaPath("sound", "coin.mp3")),
		jump:     loadMP3Bytes(mediaPath("sound", "jump.mp3")),
		gameover: loadMP3Bytes(mediaPath("sound", "gameover.mp3")),
	}
	if musicBytes := loadMP3Bytes(mediaPath("music", "coldwet.mp3")); musicBytes != nil {
		loop := audio.NewInfiniteLoop(bytes.NewReader(musicBytes), int64(len(musicBytes)))
		if player, err := ctx.NewPlayer(loop); err == nil {
			player.SetVolume(0.25)
			ga.music = player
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
