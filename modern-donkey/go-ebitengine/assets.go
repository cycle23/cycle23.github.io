package main

import (
	"bytes"
	"fmt"
	"image"
	_ "image/png"
	"log"

	"github.com/hajimehoshi/ebiten/v2"
	"modern-donkey/chamber"
)

// levelLayerFileID maps logical level index (0..6, with Original as final Level 7)
// to on-disk asset file numbering (l1=Folk, l2=Synth, l3=GoldRush, l4=Original, l5=Ragtime, l6=FiddleHyb, l7=Polka).
var levelLayerFileID = [7]int{1, 2, 3, 5, 6, 7, 4}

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

type levelTheme struct {
	sky *ebiten.Image
}

type levelLayerSet struct {
	clouds *ebiten.Image
	pieces [8]*ebiten.Image // isolated scenic cutouts p01..p08 at natural 1.0x aspect
	path   [2]*ebiten.Image
	props  map[string]*ebiten.Image
}

type gameAssets struct {
	packs            []artPack
	themes           []levelTheme
	layerCache       [7]*levelLayerSet
	props            map[string]*ebiten.Image
	smoothDonkeyDash *ebiten.Image
	smoothDonkeyJump *ebiten.Image
	smoothDonkeyOops *ebiten.Image
	donkeyMeditate   *ebiten.Image
	donkeySkiDash    *ebiten.Image
	donkeySkiJump    *ebiten.Image
	levelDonkeyDash  [11]*ebiten.Image
	levelDonkeyJump  [11]*ebiten.Image
	packIdx          int
	levelIdx         int
	clouds           *ebiten.Image
	groundMap        *ebiten.Image
	logo             *ebiten.Image
	coin             *ebiten.Image
	hater            *ebiten.Image
	pinkieDash       *ebiten.Image
	pinkieJump       *ebiten.Image
	pinkieOops       *ebiten.Image
	scoreboard       *ebiten.Image
	pwPiano          *ebiten.Image
	l8Sky            *ebiten.Image
	l8Far            *ebiten.Image
	l8Mid            *ebiten.Image
	l8Ground         *ebiten.Image
	l9Sky            *ebiten.Image
	l9Far            *ebiten.Image
	l9Mid            *ebiten.Image
	l9Ground         *ebiten.Image
	l10Sky           *ebiten.Image
	l10Far           *ebiten.Image
	l10Mid           *ebiten.Image
	l10Ground        *ebiten.Image
	l8Lantern        *ebiten.Image
	l8Bird           *ebiten.Image
	l8Orb            *ebiten.Image
	l8InstIcons      [chamber.NumInstruments]*ebiten.Image
	l8Props          map[string]*ebiten.Image
}

var levelThemePaths = [7]string{
	"assets/levels/bg_l1_folk.png",     // L1: Folk
	"assets/levels/bg_l2_synth.png",    // L2: Synth
	"assets/levels/bg_l3_goldrush.png", // L3: GoldRush
	"assets/levels/bg_l5_ragtime.png",  // L4: Ragtime
	"assets/levels/bg_l6_fiddle.png",   // L5: FiddleHyb
	"assets/levels/bg_l7_polka.png",    // L6: Polka
	"assets/levels/bg_l4_psyched.png",  // L7 (FINAL — Original 2015)
}

func (a *gameAssets) ensureL8CommonArt() {
	if a == nil {
		return
	}
	if a.l8Props == nil {
		a.l8Props = make(map[string]*ebiten.Image, 48)
	}
	if a.l8Lantern == nil {
		a.l8Lantern = loadEmbeddedPNG("assets/props/l8_lantern.png")
	}
	if a.l8Bird == nil {
		a.l8Bird = loadEmbeddedPNG("assets/props/l8_bird.png")
	}
	if a.l8Orb == nil {
		a.l8Orb = loadEmbeddedPNG("assets/props/l8_orb.png")
	}
	instPaths := []struct {
		id   chamber.InstrumentID
		path string
	}{
		{chamber.InstViolin, "assets/props/l8_inst_violin.png"},
		{chamber.InstHarp, "assets/props/l8_inst_harp.png"},
		{chamber.InstCello, "assets/props/l8_inst_cello.png"},
		{chamber.InstContrabass, "assets/props/l8_inst_contrabass.png"},
		{chamber.InstPiano, "assets/props/l8_inst_piano.png"},
		{chamber.InstTimpani, "assets/props/l8_inst_timpani.png"},
	}
	for _, sp := range instPaths {
		if a.l8InstIcons[sp.id] == nil {
			a.l8InstIcons[sp.id] = loadEmbeddedPNG(sp.path)
		}
	}
}

func (a *gameAssets) loadL8PropKeys(keys []string) {
	if a == nil {
		return
	}
	if a.l8Props == nil {
		a.l8Props = make(map[string]*ebiten.Image, 48)
	}
	for _, key := range keys {
		if a.l8Props[key] != nil {
			continue
		}
		if img := loadEmbeddedPNG(fmt.Sprintf("assets/props/%s.png", key)); img != nil {
			a.l8Props[key] = img
		}
	}
}

func (a *gameAssets) ensureComposerLevelArt(level int) {
	if a == nil {
		return
	}
	a.ensureL8CommonArt()
	switch level {
	case 9:
		if a.l9Sky == nil {
			a.l9Sky = loadEmbeddedPNG("assets/layers/l9_sky.png")
			a.l9Far = loadEmbeddedPNG("assets/layers/l9_far.png")
			a.l9Mid = loadEmbeddedPNG("assets/layers/l9_mid.png")
			a.l9Ground = loadEmbeddedPNG("assets/layers/l9_ground.png")
		}
		a.loadL8PropKeys([]string{
			"l9_choir_bell", "l9_song_dove", "l9_tuning_fork", "l9_pipe_organ", "l9_moon_lyre", "l9_nightingale",
		})
	case 10:
		if a.l10Sky == nil {
			a.l10Sky = loadEmbeddedPNG("assets/layers/l10_sky.png")
			a.l10Far = loadEmbeddedPNG("assets/layers/l10_far.png")
			a.l10Mid = loadEmbeddedPNG("assets/layers/l10_mid.png")
			a.l10Ground = loadEmbeddedPNG("assets/layers/l10_ground.png")
		}
		a.loadL8PropKeys([]string{
			"l10_baton", "l10_french_horn", "l10_opera_mask", "l10_metronome", "l10_swan", "l10_crown_clef",
		})
	default:
		if a.l8Sky == nil {
			a.l8Sky = loadEmbeddedPNG("assets/layers/l8_sky.png")
			a.l8Far = loadEmbeddedPNG("assets/layers/l8_far.png")
			a.l8Mid = loadEmbeddedPNG("assets/layers/l8_mid.png")
			a.l8Ground = loadEmbeddedPNG("assets/layers/l8_ground.png")
		}
	}
	// Load shared props from whichever level packs are currently loaded.
	a.loadL8PropKeys([]string{
		"l1_fg_14", "l6_fg_12", "l2_fg_07", "l4_fg_08", "l2_fg_21", "l7_fg_11",
		"l5_fg_21", "l7_fg_03", "l5_fg_13", "l2_fg_12", "l4_fg_17", "l1_fg_01",
		"l2_fiddle_girl", "l6_fiddler", "l7_fg_01", "l1_fg_12", "pianist", "l2_fg_16", "l4_fg_19",
		"l2_fg_11", "l2_fg_18", "l4_fg_22",
		"l1_fg_18", "l1_fg_22", "l2_fg_09", "l2_fg_14", "l2_fg_15", "l2_fg_25",
		"l4_fg_07", "l4_fg_09", "l4_fg_11", "l4_fg_18", "l4_fg_23", "l4_fg_25",
	})
}

func (a *gameAssets) composerBackdrop(level int) (sky, far, mid, ground *ebiten.Image) {
	if a == nil {
		return nil, nil, nil, nil
	}
	a.ensureComposerLevelArt(level)
	switch level {
	case 9:
		if a.l9Sky != nil {
			return a.l9Sky, a.l9Far, a.l9Mid, a.l9Ground
		}
	case 10:
		if a.l10Sky != nil {
			return a.l10Sky, a.l10Far, a.l10Mid, a.l10Ground
		}
	}
	return a.l8Sky, a.l8Far, a.l8Mid, a.l8Ground
}

func (a *gameAssets) loadLevel8Art() {
	a.ensureComposerLevelArt(8)
	a.ensureComposerLevelArt(9)
	a.ensureComposerLevelArt(10)
}

func (a *gameAssets) levelLayers(lv int) *levelLayerSet {
	if a == nil {
		return nil
	}
	idx := ((lv % 7) + 7) % 7
	if ls := a.layerCache[idx]; ls != nil && ls.clouds != nil {
		return ls
	}
	n := levelLayerFileID[idx]
	props := make(map[string]*ebiten.Image, len(levelForegroundStickers[idx]))
	for _, key := range levelForegroundStickers[idx] {
		if img := loadEmbeddedPNG(fmt.Sprintf("assets/props/%s.png", key)); img != nil {
			props[key] = img
		}
	}
	var pieces [8]*ebiten.Image
	for i := 0; i < 8; i++ {
		pieces[i] = loadEmbeddedPNG(fmt.Sprintf("assets/pieces/l%d_p%02d.png", n, i+1))
	}
	ls := &levelLayerSet{
		clouds: loadEmbeddedPNG(fmt.Sprintf("assets/layers/l%d_L2_clouds.png", n)),
		pieces: pieces,
		path: [2]*ebiten.Image{
			loadEmbeddedPNG(fmt.Sprintf("assets/layers/l%d_L8_path_a.png", n)),
			loadEmbeddedPNG(fmt.Sprintf("assets/layers/l%d_L8_path_b.png", n)),
		},
		props: props,
	}
	if ls.clouds != nil {
		a.layerCache[idx] = ls
	}
	return ls
}

func (a *gameAssets) ensurePackLoaded(idx int) {
	if a == nil || idx < 0 || idx >= len(a.packs) {
		return
	}
	p := &a.packs[idx]
	if p.label == "Original" && p.groundMap == nil {
		p.clouds = loadEmbeddedPNG("assets/orig/clouds.png")
		p.groundMap = loadEmbeddedPNG("assets/orig/map.png")
		p.logo = loadEmbeddedPNG("assets/orig/logo.png")
		p.coin = loadEmbeddedPNG("assets/orig/rooster.png")
		p.hater = loadEmbeddedPNG("assets/orig/goat.png")
		p.pinkieDash = loadEmbeddedPNG("assets/orig/donkey-dash.png")
		p.pinkieJump = loadEmbeddedPNG("assets/orig/donkey-jump.png")
		p.pinkieOops = loadEmbeddedPNG("assets/orig/donkey-oops.png")
	}
}

func (a *gameAssets) setLevelTheme(level int) {
	if a == nil || len(a.themes) == 0 {
		return
	}
	a.levelIdx = wrapIdx(level-1, 0, len(a.themes))
	if a.themes[a.levelIdx].sky == nil {
		a.themes[a.levelIdx].sky = loadEmbeddedPNG(levelThemePaths[a.levelIdx])
	}
	if a.levelIdx == 4 {
		a.meditateFrame(0)
	}
	a.applyPack()
}

func (a *gameAssets) applyPack() {
	if a == nil || len(a.packs) == 0 {
		return
	}
	idx := a.packIdx % len(a.packs)
	a.ensurePackLoaded(idx)
	p := a.packs[idx]
	a.clouds = p.clouds
	a.groundMap = p.groundMap
	if p.label != "Original" && len(a.themes) > 0 {
		ti := a.levelIdx % len(a.themes)
		if a.themes[ti].sky == nil {
			a.themes[ti].sky = loadEmbeddedPNG(levelThemePaths[ti])
		}
		if a.themes[ti].sky != nil {
			a.clouds = a.themes[ti].sky
		}
	}
	a.logo = p.logo
	a.coin = p.coin
	a.hater = p.hater
	a.pinkieDash = p.pinkieDash
	a.pinkieJump = p.pinkieJump
	a.pinkieOops = p.pinkieOops
	// Under Smooth pack, use cartoon donkey on L1-L6 and switch to smooth original photo donkey on final L7 (Original).
	if p.label == "Smooth" && len(a.themes) > 0 && a.levelIdx == len(a.themes)-1 {
		if a.smoothDonkeyDash == nil {
			a.smoothDonkeyDash = loadEmbeddedPNG("assets/smooth/donkey-dash.png")
			a.smoothDonkeyJump = loadEmbeddedPNG("assets/smooth/donkey-jump.png")
			a.smoothDonkeyOops = loadEmbeddedPNG("assets/smooth/donkey-oops.png")
		}
		if a.smoothDonkeyDash != nil {
			a.pinkieDash = a.smoothDonkeyDash
		}
		if a.smoothDonkeyJump != nil {
			a.pinkieJump = a.smoothDonkeyJump
		}
		if a.smoothDonkeyOops != nil {
			a.pinkieOops = a.smoothDonkeyOops
		}
	}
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

func (a *gameAssets) meditateFrame(ticks int) *ebiten.Image {
	if a == nil {
		return nil
	}
	if a.donkeyMeditate == nil {
		a.donkeyMeditate = loadEmbeddedPNG("assets/donkey-meditate.png")
	}
	if a.donkeyMeditate == nil {
		return nil
	}
	fw := a.donkeyMeditate.Bounds().Dy()
	if fw <= 0 {
		return a.donkeyMeditate
	}
	return sliceFrame(a.donkeyMeditate, fw, ticks/14)
}

func (a *gameAssets) skiDashFrame(groundOffset float64) *ebiten.Image {
	if a == nil {
		return nil
	}
	if a.donkeySkiDash == nil {
		a.donkeySkiDash = loadEmbeddedPNG("assets/donkey-ski.png")
	}
	if a.donkeySkiDash == nil {
		return a.dashFrame(groundOffset)
	}
	return sliceFrame(a.donkeySkiDash, dashFrameW, int(groundOffset/dashStridePx))
}

func (a *gameAssets) skiJumpFrame(frames int) *ebiten.Image {
	if a == nil {
		return nil
	}
	if a.donkeySkiJump == nil {
		a.donkeySkiJump = loadEmbeddedPNG("assets/donkey-ski-jump.png")
	}
	if a.donkeySkiJump == nil {
		return a.jumpFrame(frames)
	}
	return sliceFrame(a.donkeySkiJump, dashFrameW, frames/jumpWaggle)
}

func (a *gameAssets) levelDashSheet(level int) *ebiten.Image {
	if a == nil || a.artLabel() == "Original" || level < 2 || level > 10 || level == 6 || level == 7 {
		return nil
	}
	if a.levelDonkeyDash[level] == nil {
		a.levelDonkeyDash[level] = loadEmbeddedPNG(fmt.Sprintf("assets/donkey-l%d-dash.png", level))
	}
	return a.levelDonkeyDash[level]
}

func (a *gameAssets) levelJumpSheet(level int) *ebiten.Image {
	if a == nil || a.artLabel() == "Original" || level < 2 || level > 10 || level == 6 || level == 7 {
		return nil
	}
	if a.levelDonkeyJump[level] == nil {
		a.levelDonkeyJump[level] = loadEmbeddedPNG(fmt.Sprintf("assets/donkey-l%d-jump.png", level))
	}
	return a.levelDonkeyJump[level]
}

func (a *gameAssets) levelDashFrame(level int, groundOffset float64) *ebiten.Image {
	if a == nil {
		return nil
	}
	if a.artLabel() == "Original" || level <= 1 || level == 7 {
		return a.dashFrame(groundOffset)
	}
	if level == 6 {
		return a.skiDashFrame(groundOffset)
	}
	if sheet := a.levelDashSheet(level); sheet != nil {
		n := sheet.Bounds().Dx() / dashFrameW
		stride := dashStridePx
		if n > 3 {
			stride = dashStridePx * 3.0 / float64(n)
		}
		return sliceFrame(sheet, dashFrameW, int(groundOffset/stride))
	}
	return a.dashFrame(groundOffset)
}

func (a *gameAssets) levelJumpFrame(level int, frames int) *ebiten.Image {
	if a == nil {
		return nil
	}
	if a.artLabel() == "Original" || level <= 1 || level == 7 {
		return a.jumpFrame(frames)
	}
	if level == 6 {
		return a.skiJumpFrame(frames)
	}
	if sheet := a.levelJumpSheet(level); sheet != nil {
		return sliceFrame(sheet, dashFrameW, frames/jumpWaggle)
	}
	return a.jumpFrame(frames)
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
	data, err := readAssetBytes(path)
	if err != nil {
		return nil
	}
	img, _, err := image.Decode(bytes.NewReader(data))
	if err != nil {
		log.Printf("assets: decode %s failed: %v", path, err)
		return nil
	}
	return ebiten.NewImageFromImage(img)
}

func loadAssets() *gameAssets {
	scoreboard := loadEmbeddedPNG("assets/scoreboard.png")
	stickerClouds := loadEmbeddedPNG("assets/clouds.png")
	stickerLogo := loadEmbeddedPNG("assets/logo.png")
	stickerDash := loadEmbeddedPNG("assets/donkey-dash.png")
	stickerJump := loadEmbeddedPNG("assets/donkey-jump.png")
	stickerOops := loadEmbeddedPNG("assets/donkey-oops.png")

	ga := &gameAssets{
		packIdx: 2, // Default to Smooth (cartoon donkey on L1-L6, smooth original photo donkey on final L7 Original).
		props:   nil,
		pwPiano: loadEmbeddedPNG("assets/pw_piano.png"),
		themes: []levelTheme{
			{sky: loadEmbeddedPNG(levelThemePaths[0])}, // L1: Folk (in boot pack)
			{}, {}, {}, {}, {}, {},                     // L2..L7 loaded lazily per level
		},
		packs: []artPack{
			{
				label:      "Sticker",
				clouds:     stickerClouds,
				logo:       stickerLogo,
				coin:       loadEmbeddedPNG("assets/rooster.png"),
				hater:      loadEmbeddedPNG("assets/goat.png"),
				pinkieDash: stickerDash,
				pinkieJump: stickerJump,
				pinkieOops: stickerOops,
				scoreboard: scoreboard,
			},
			{
				label:      "Original", // Loaded lazily when player enters Original pack / L7
				scoreboard: scoreboard,
			},
			{
				label:      "Smooth",
				clouds:     stickerClouds,
				logo:       stickerLogo,
				coin:       loadEmbeddedPNG("assets/smooth/rooster.png"),
				hater:      loadEmbeddedPNG("assets/smooth/goat.png"),
				pinkieDash: stickerDash,
				pinkieJump: stickerJump,
				pinkieOops: stickerOops,
				scoreboard: scoreboard,
			},
		},
	}
	ga.applyPack()
	return ga
}
