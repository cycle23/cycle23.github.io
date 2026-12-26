package main

import (
	"embed"
	"image"
	_ "image/png"
	"log"

	"github.com/hajimehoshi/ebiten/v2"
)

//go:embed assets/*.png assets/audio/*.ogg
var embeddedAssets embed.FS

const (
	dashFrames   = 3
	dashFrameW   = 106
	dashFrameH   = 96
	dashStridePx = 31.0 // 240 px/s base / 31 px ~= 7.7 fps; scales with run speed.
	jumpFrames   = 2
	jumpWaggle   = 7 // ~0.116s per tongue-waggle frame at 60 Hz
)

type gameAssets struct {
	clouds     *ebiten.Image
	groundMap  *ebiten.Image
	logo       *ebiten.Image
	coin       *ebiten.Image
	hater      *ebiten.Image
	pinkieDash *ebiten.Image
	pinkieJump *ebiten.Image
	pinkieOops *ebiten.Image
	scoreboard *ebiten.Image
}

func (a *gameAssets) dashFrame(groundOffset float64) *ebiten.Image {
	if a == nil || a.pinkieDash == nil {
		return nil
	}
	idx := (int(groundOffset/dashStridePx)%dashFrames + dashFrames) % dashFrames
	x0 := idx * dashFrameW
	return a.pinkieDash.SubImage(image.Rect(x0, 0, x0+dashFrameW, dashFrameH)).(*ebiten.Image)
}

func (a *gameAssets) jumpFrame(frames int) *ebiten.Image {
	if a == nil || a.pinkieJump == nil {
		return nil
	}
	idx := (frames / jumpWaggle) % jumpFrames
	x0 := idx * dashFrameW
	return a.pinkieJump.SubImage(image.Rect(x0, 0, x0+dashFrameW, dashFrameH)).(*ebiten.Image)
}

func loadEmbeddedPNG(path string) *ebiten.Image {
	f, err := embeddedAssets.Open(path)
	if err != nil {
		log.Printf("assets: open %s failed: %v", path, err)
		return nil
	}
	defer f.Close()
	img, _, err := image.Decode(f)
	if err != nil {
		log.Printf("assets: decode %s failed: %v", path, err)
		return nil
	}
	return ebiten.NewImageFromImage(img)
}

func loadAssets() *gameAssets {
	return &gameAssets{
		clouds:     loadEmbeddedPNG("assets/clouds.png"),
		groundMap:  loadEmbeddedPNG("assets/map.png"),
		logo:       loadEmbeddedPNG("assets/logo.png"),
		coin:       loadEmbeddedPNG("assets/rooster.png"),
		hater:      loadEmbeddedPNG("assets/goat.png"),
		pinkieDash: loadEmbeddedPNG("assets/donkey-dash.png"),
		pinkieJump: loadEmbeddedPNG("assets/donkey-jump.png"),
		pinkieOops: loadEmbeddedPNG("assets/donkey-oops.png"),
		scoreboard: loadEmbeddedPNG("assets/scoreboard.png"),
	}
}
