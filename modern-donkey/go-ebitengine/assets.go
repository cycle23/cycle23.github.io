package main

import (
	"embed"
	"image"
	_ "image/png"
	"log"

	"github.com/hajimehoshi/ebiten/v2"
)

//go:embed assets/*.png assets/orig/*.png assets/smooth/*.png assets/audio/*.ogg
var embeddedAssets embed.FS

const (
	dashFrameW   = 106
	dashFrameH   = 96
	goatFrameW   = 96
	roosterFrmW  = 72
	dashStridePx = 31.0 // 240 px/s base / 31 px ~= 7.7 fps; scales with run speed.
	jumpWaggle   = 7    // ~0.116s per jump frame at 60 Hz
	goatAnimTick = 6    // 10 fps goat trot cycle
	coinAnimTick = 5    // 12 fps rooster wing-flap cycle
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

func (a *gameAssets) cycleArt(delta int) {
	if a == nil || len(a.packs) == 0 {
		return
	}
	a.packIdx = wrapIdx(a.packIdx, delta, len(a.packs))
	a.applyPack()
}

func (a *gameAssets) artLabel() string {
	if a == nil || len(a.packs) == 0 {
		return "None"
	}
	return a.packs[a.packIdx%len(a.packs)].label
}

func sliceFrame(sheet *ebiten.Image, frameW, idx int) *ebiten.Image {
	if sheet == nil || frameW <= 0 {
		return nil
	}
	b := sheet.Bounds()
	w, h := b.Dx(), b.Dy()
	n := w / frameW
	if n <= 1 {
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
	n := a.pinkieDash.Bounds().Dx() / dashFrameW
	stride := dashStridePx
	if n > 3 {
		// Higher frame count covers the same cycle distance with finer steps.
		stride = dashStridePx * 3.0 / float64(n)
	}
	return sliceFrame(a.pinkieDash, dashFrameW, int(groundOffset/stride))
}

func (a *gameAssets) jumpFrame(frames int) *ebiten.Image {
	if a == nil || a.pinkieJump == nil {
		return nil
	}
	return sliceFrame(a.pinkieJump, dashFrameW, frames/jumpWaggle)
}

func (a *gameAssets) haterFrame(frames int) *ebiten.Image {
	if a == nil || a.hater == nil {
		return nil
	}
	return sliceFrame(a.hater, goatFrameW, frames/goatAnimTick)
}

func (a *gameAssets) coinFrame(frames int) *ebiten.Image {
	if a == nil || a.coin == nil {
		return nil
	}
	return sliceFrame(a.coin, roosterFrmW, frames/coinAnimTick)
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
	origClouds := loadEmbeddedPNG("assets/orig/clouds.png")
	origMap := loadEmbeddedPNG("assets/orig/map.png")
	origLogo := loadEmbeddedPNG("assets/orig/logo.png")
	origOops := loadEmbeddedPNG("assets/orig/donkey-oops.png")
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
				clouds:     origClouds,
				groundMap:  origMap,
				logo:       origLogo,
				coin:       loadEmbeddedPNG("assets/orig/rooster.png"),
				hater:      loadEmbeddedPNG("assets/orig/goat.png"),
				pinkieDash: loadEmbeddedPNG("assets/orig/donkey-dash.png"),
				pinkieJump: loadEmbeddedPNG("assets/orig/donkey-jump.png"),
				pinkieOops: origOops,
				scoreboard: scoreboard,
			},
			{
				label:      "Smooth",
				clouds:     origClouds,
				groundMap:  origMap,
				logo:       origLogo,
				coin:       loadEmbeddedPNG("assets/smooth/rooster.png"),
				hater:      loadEmbeddedPNG("assets/smooth/goat.png"),
				pinkieDash: loadEmbeddedPNG("assets/smooth/donkey-dash.png"),
				pinkieJump: loadEmbeddedPNG("assets/smooth/donkey-jump.png"),
				pinkieOops: loadEmbeddedPNG("assets/smooth/donkey-oops.png"),
				scoreboard: scoreboard,
			},
		},
	}
	ga.applyPack()
	return ga
}
