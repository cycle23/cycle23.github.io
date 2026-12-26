package main

import (
	"embed"
	"image"
	_ "image/png"
	"log"

	"github.com/hajimehoshi/ebiten/v2"
)

//go:embed assets/*.png assets/orig/*.png assets/audio/*.ogg
var embeddedAssets embed.FS

const (
	dashFrames   = 3
	dashFrameW   = 106
	dashFrameH   = 96
	dashStridePx = 31.0 // 240 px/s base / 31 px ~= 7.7 fps; scales with run speed.
	jumpFrames   = 2
	jumpWaggle   = 7 // ~0.116s per tongue-waggle frame at 60 Hz
)

type artPack struct {
	label      string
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

type gameAssets struct {
	packs      []artPack
	packIdx    int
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

func (a *gameAssets) applyPack() {
	if a == nil || len(a.packs) == 0 {
		return
	}
	p := a.packs[a.packIdx%len(a.packs)]
	a.clouds = p.clouds
	a.groundMap = p.groundMap
	a.logo = p.logo
	a.coin = p.coin
	a.hater = p.hater
	a.pinkieDash = p.pinkieDash
	a.pinkieJump = p.pinkieJump
	a.pinkieOops = p.pinkieOops
	a.scoreboard = p.scoreboard
}

func (a *gameAssets) cycleArt() {
	if a == nil || len(a.packs) == 0 {
		return
	}
	a.packIdx = (a.packIdx + 1) % len(a.packs)
	a.applyPack()
}

func (a *gameAssets) artLabel() string {
	if a == nil || len(a.packs) == 0 {
		return "None"
	}
	return a.packs[a.packIdx%len(a.packs)].label
}

func sliceFrame(sheet *ebiten.Image, idx, fallbackFrames int) *ebiten.Image {
	if sheet == nil {
		return nil
	}
	b := sheet.Bounds()
	w, h := b.Dx(), b.Dy()
	n := w / dashFrameW
	if n < 1 {
		n = 1
	} else if fallbackFrames > 0 && n > fallbackFrames {
		n = fallbackFrames
	}
	if n == 1 {
		return sheet
	}
	fw := w / n
	i := (idx%n + n) % n
	x0 := i * fw
	return sheet.SubImage(image.Rect(x0, 0, x0+fw, h)).(*ebiten.Image)
}

func (a *gameAssets) dashFrame(groundOffset float64) *ebiten.Image {
	if a == nil || a.pinkieDash == nil {
		return nil
	}
	return sliceFrame(a.pinkieDash, int(groundOffset/dashStridePx), dashFrames)
}

func (a *gameAssets) jumpFrame(frames int) *ebiten.Image {
	if a == nil || a.pinkieJump == nil {
		return nil
	}
	return sliceFrame(a.pinkieJump, frames/jumpWaggle, jumpFrames)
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
	scoreboard := loadEmbeddedPNG("assets/scoreboard.png")
	ga := &gameAssets{
		packs: []artPack{
			{
				label:      "Sticker",
				clouds:     loadEmbeddedPNG("assets/clouds.png"),
				groundMap:  loadEmbeddedPNG("assets/map.png"),
				logo:       loadEmbeddedPNG("assets/logo.png"),
				coin:       loadEmbeddedPNG("assets/rooster.png"),
				hater:      loadEmbeddedPNG("assets/goat.png"),
				pinkieDash: loadEmbeddedPNG("assets/donkey-dash.png"),
				pinkieJump: loadEmbeddedPNG("assets/donkey-jump.png"),
				pinkieOops: loadEmbeddedPNG("assets/donkey-oops.png"),
				scoreboard: scoreboard,
			},
			{
				label:      "Original",
				clouds:     loadEmbeddedPNG("assets/orig/clouds.png"),
				groundMap:  loadEmbeddedPNG("assets/orig/map.png"),
				logo:       loadEmbeddedPNG("assets/orig/logo.png"),
				coin:       loadEmbeddedPNG("assets/orig/rooster.png"),
				hater:      loadEmbeddedPNG("assets/orig/goat.png"),
				pinkieDash: loadEmbeddedPNG("assets/orig/donkey-dash.png"),
				pinkieJump: loadEmbeddedPNG("assets/orig/donkey-jump.png"),
				pinkieOops: loadEmbeddedPNG("assets/orig/donkey-oops.png"),
				scoreboard: scoreboard,
			},
		},
	}
	ga.applyPack()
	return ga
}
