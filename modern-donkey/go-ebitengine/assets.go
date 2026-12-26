package main

import (
	"image"
	"image/gif"
	_ "image/png"
	"os"
	"path/filepath"

	"github.com/hajimehoshi/ebiten/v2"
)

type animSprite struct {
	frames []*ebiten.Image
	delays []int // centiseconds per frame
	total  int
}

func (a *animSprite) frameAt(tick int) *ebiten.Image {
	if a == nil || len(a.frames) == 0 {
		return nil
	}
	if len(a.frames) == 1 || a.total <= 0 {
		return a.frames[0]
	}
	// Convert 30 Hz ticks to centiseconds (~3.33 cs per tick).
	pos := (tick * 10 / 3) % a.total
	acc := 0
	for i, d := range a.delays {
		acc += d
		if pos < acc {
			return a.frames[i]
		}
	}
	return a.frames[0]
}

type gameAssets struct {
	clouds     *ebiten.Image
	groundMap  *ebiten.Image
	logo       *ebiten.Image
	coin       *animSprite
	hater      *animSprite
	pinkieDash *animSprite
	pinkieJump *animSprite
	pinkieOops *animSprite
}

func mediaPath(parts ...string) string {
	all := append([]string{"..", "..", "media"}, parts...)
	return filepath.Join(all...)
}

func loadPNG(path string) *ebiten.Image {
	f, err := os.Open(path)
	if err != nil {
		return nil
	}
	defer f.Close()
	img, _, err := image.Decode(f)
	if err != nil {
		return nil
	}
	return ebiten.NewImageFromImage(img)
}

func loadGIF(path string) *animSprite {
	f, err := os.Open(path)
	if err != nil {
		return nil
	}
	defer f.Close()
	g, err := gif.DecodeAll(f)
	if err != nil || len(g.Image) == 0 {
		return nil
	}
	sprite := &animSprite{}
	for i, frame := range g.Image {
		sprite.frames = append(sprite.frames, ebiten.NewImageFromImage(frame))
		d := 10
		if i < len(g.Delay) && g.Delay[i] > 0 {
			d = g.Delay[i]
		}
		sprite.delays = append(sprite.delays, d)
		sprite.total += d
	}
	return sprite
}

func loadAssets() *gameAssets {
	return &gameAssets{
		clouds:     loadPNG(mediaPath("images", "clouds.png")),
		groundMap:  loadPNG(mediaPath("images", "map.png")),
		logo:       loadPNG(mediaPath("images", "logo.png")),
		coin:       loadGIF(mediaPath("animations", "coin.gif")),
		hater:      loadGIF(mediaPath("animations", "trollface.gif")),
		pinkieDash: loadGIF(mediaPath("animations", "pie-dash.gif")),
		pinkieJump: loadGIF(mediaPath("animations", "pie-jump.gif")),
		pinkieOops: loadGIF(mediaPath("animations", "pie-oops.gif")),
	}
}
