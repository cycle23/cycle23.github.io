package main

import (
	"fmt"
	"testing"
)

func TestAudioFilesDecode(t *testing.T) {
	files := []string{
		"assets/audio/coldwet.ogg",
		"assets/audio/music_folk.ogg",
		"assets/audio/music_goldrush.ogg",
		"assets/audio/orig_coldwet.ogg",
		"assets/audio/music_ragtime.ogg",
		"assets/audio/music_fiddle_hybrid.ogg",
		"assets/audio/music_polka.ogg",
		"assets/audio/hoof.ogg",
		"assets/audio/coin.ogg",
		"assets/audio/jump.ogg",
		"assets/audio/gameover.ogg",
		"assets/audio/ag_hoof.ogg",
		"assets/audio/ag_coin.ogg",
		"assets/audio/ag_jump.ogg",
		"assets/audio/ag_gameover.ogg",
		"assets/audio/orig_coin.ogg",
		"assets/audio/orig_jump.ogg",
		"assets/audio/orig_gameover.ogg",
		"assets/audio/hyb_hoof.ogg",
		"assets/audio/hyb_coin.ogg",
		"assets/audio/hyb_jump.ogg",
		"assets/audio/hyb_gameover.ogg",
		"assets/audio/toons_hoof.ogg",
		"assets/audio/toons_coin.ogg",
		"assets/audio/toons_jump.ogg",
		"assets/audio/toons_gameover.ogg",
		"assets/audio/lofi_hoof.ogg",
		"assets/audio/lofi_coin.ogg",
		"assets/audio/lofi_jump.ogg",
		"assets/audio/lofi_gameover.ogg",
		"assets/audio/rooster_crow.ogg",
		"assets/audio/jvo_laugh.ogg",
		"assets/audio/jvo_woohoo.ogg",
		"assets/audio/jvo_wee.ogg",
		"assets/audio/jvo_heehaw.ogg",
		"assets/audio/jvo_yeehaw.ogg",
		"assets/audio/f_jump_hup.ogg",
		"assets/audio/f_jump_whoop.ogg",
		"assets/audio/f_jump_yee.ogg",
		"assets/audio/f_coin_1.ogg",
		"assets/audio/f_coin_2.ogg",
		"assets/audio/f_hit_1.ogg",
		"assets/audio/f_hit_2.ogg",
		"assets/audio/f_intro.ogg",
		"assets/audio/f_level_clear.ogg",
		"assets/audio/miner_custom_coin.ogg",
		"assets/audio/miner_custom_jump.ogg",
		"assets/audio/miner_custom_gameover.ogg",
		"assets/audio/miner_algenib_coin.ogg",
		"assets/audio/miner_algenib_jump.ogg",
		"assets/audio/miner_algenib_gameover.ogg",
		"assets/audio/vo_squeak_coin.ogg",
		"assets/audio/vo_squeak_jump.ogg",
		"assets/audio/vo_squeak_gameover.ogg",
		"assets/audio/vo_radio_coin.ogg",
		"assets/audio/vo_radio_jump.ogg",
		"assets/audio/vo_radio_gameover.ogg",
		"assets/audio/vo_fenrir_coin.ogg",
		"assets/audio/vo_fenrir_jump.ogg",
		"assets/audio/vo_fenrir_gameover.ogg",
	}
	for _, path := range files {
		data := loadVorbisBytes(path)
		if len(data) == 0 {
			t.Fatalf("expected non-empty decoded PCM for %s", path)
		}
	}
}

func TestLevelVoicesDecode(t *testing.T) {
	for lv := 1; lv <= 7; lv++ {
		bank := loadLevelVO(lv)
		if len(bank.clear) == 0 {
			t.Fatalf("level %d clear voice clip missing/empty", lv)
		}
		for _, pair := range []struct {
			name  string
			clips [][]byte
		}{
			{"jump", bank.jump},
			{"coin", bank.coin},
			{"hit", bank.hit},
		} {
			if len(pair.clips) != 5 {
				t.Fatalf("level %d %s expected 5 clips, got %d", lv, pair.name, len(pair.clips))
			}
			for i, d := range pair.clips {
				if len(d) == 0 {
					t.Fatalf("level %d %s_%02d.ogg missing/empty", lv, pair.name, i+1)
				}
			}
		}
	}
}

func TestVO45DecodeAndLevelPool(t *testing.T) {
	for _, prefix := range []string{"jump", "coin", "hit"} {
		clips := loadVO45(prefix)
		if len(clips) != 15 {
			t.Fatalf("expected 15 %s clips, got %d", prefix, len(clips))
		}
		for i, data := range clips {
			if len(data) == 0 {
				t.Fatalf("expected non-empty decoded PCM for %s_%02d.ogg", prefix, i+1)
			}
		}
		if p1 := levelClipPool(clips, 1); len(p1) != 5 || &p1[0] != &clips[0] {
			t.Fatalf("level 1 pool mismatch: len=%d", len(p1))
		}
		if p2 := levelClipPool(clips, 2); len(p2) != 5 || &p2[0] != &clips[5] {
			t.Fatalf("level 2 pool mismatch: len=%d", len(p2))
		}
		if p3 := levelClipPool(clips, 3); len(p3) != 5 || &p3[0] != &clips[10] {
			t.Fatalf("level 3 pool mismatch: len=%d", len(p3))
		}
		if p4 := levelClipPool(clips, 4); len(p4) != 15 {
			t.Fatalf("level 4+ pool expected 15, got %d", len(p4))
		}
	}
	_ = fmt.Sprintf("ok")
}

func TestAudioBankCycling(t *testing.T) {
	ga := &gameAudio{
		music:  []musicTrack{{label: "Synth"}, {label: "Folk"}, {label: "GoldRush"}},
		sfx:    []sfxSet{{label: "Synth"}, {label: "AudioGen"}},
		voices: []voiceSet{{label: "Off"}, {label: "Miner"}, {label: "Algenib"}},
	}

	if ga.musicLabel() != "Synth" || ga.sfxLabel() != "Synth" || ga.voiceLabel() != "Off" {
		t.Fatalf("unexpected initial labels: %s / %s / %s", ga.musicLabel(), ga.sfxLabel(), ga.voiceLabel())
	}

	ga.cycleMusic(1)
	ga.cycleMusic(1)
	if ga.musicLabel() != "GoldRush" {
		t.Fatalf("expected GoldRush, got %s", ga.musicLabel())
	}
	ga.cycleMusic(-1)
	if ga.musicLabel() != "Folk" {
		t.Fatalf("expected reverse to Folk, got %s", ga.musicLabel())
	}
	ga.cycleMusic(-1)
	ga.cycleMusic(-1)
	if ga.musicLabel() != "GoldRush" {
		t.Fatalf("expected negative wrap to GoldRush, got %s", ga.musicLabel())
	}
	ga.setMusicForLevel(1)
	if ga.musicLabel() != "Synth" {
		t.Fatalf("expected level 1 music Synth, got %s", ga.musicLabel())
	}
	ga.setMusicForLevel(2)
	if ga.musicLabel() != "Folk" {
		t.Fatalf("expected level 2 music Folk, got %s", ga.musicLabel())
	}
	ga.setMusicForLevel(4)
	if ga.musicLabel() != "Synth" {
		t.Fatalf("expected level 4 wrap to Synth, got %s", ga.musicLabel())
	}

	ga.cycleSFX(1)
	if ga.sfxLabel() != "AudioGen" {
		t.Fatalf("expected AudioGen, got %s", ga.sfxLabel())
	}
	ga.cycleSFX(1)
	if ga.sfxLabel() != "Synth" {
		t.Fatalf("expected sfx wrap to Synth, got %s", ga.sfxLabel())
	}

	ga.cycleVoice(1)
	if ga.voiceLabel() != "Miner" {
		t.Fatalf("expected Miner, got %s", ga.voiceLabel())
	}
	ga.cycleVoice(1)
	ga.cycleVoice(1)
	if ga.voiceLabel() != "Off" {
		t.Fatalf("expected voice wrap to Off, got %s", ga.voiceLabel())
	}
}

func TestArtPacksDecodeAndCycle(t *testing.T) {
	paths := []string{
		"assets/orig/clouds.png",
		"assets/orig/map.png",
		"assets/orig/logo.png",
		"assets/orig/rooster.png",
		"assets/orig/goat.png",
		"assets/orig/donkey-dash.png",
		"assets/orig/donkey-jump.png",
		"assets/orig/donkey-oops.png",
		"assets/smooth/donkey-dash.png",
		"assets/smooth/donkey-jump.png",
		"assets/smooth/donkey-oops.png",
		"assets/smooth/goat.png",
		"assets/smooth/rooster.png",
		"assets/levels/l1_map.png",
		"assets/levels/l2_sky.png",
		"assets/levels/l2_map.png",
		"assets/levels/l3_sky.png",
		"assets/levels/l3_map.png",
		"assets/levels/l4_map.png",
		"assets/levels/l5_sky.png",
		"assets/levels/l5_map.png",
		"assets/levels/l6_sky.png",
		"assets/levels/l6_map.png",
		"assets/levels/l7_sky.png",
		"assets/levels/l7_map.png",
	}
	for _, p := range paths {
		if img := loadEmbeddedPNG(p); img == nil {
			t.Fatalf("expected decoded image for %s", p)
		}
	}

	ga := &gameAssets{packs: []artPack{{label: "Sticker"}, {label: "Original"}, {label: "Smooth"}}}
	ga.applyPack()
	if ga.artLabel() != "Sticker" {
		t.Fatalf("expected Sticker, got %s", ga.artLabel())
	}
	ga.cycleArt(1)
	if ga.artLabel() != "Original" {
		t.Fatalf("expected Original, got %s", ga.artLabel())
	}
	ga.cycleArt(1)
	if ga.artLabel() != "Smooth" {
		t.Fatalf("expected Smooth, got %s", ga.artLabel())
	}
	ga.cycleArt(-1)
	if ga.artLabel() != "Original" {
		t.Fatalf("expected reverse to Original, got %s", ga.artLabel())
	}
	ga.cycleArt(1)
	ga.cycleArt(1)
	if ga.artLabel() != "Sticker" {
		t.Fatalf("expected wrap to Sticker, got %s", ga.artLabel())
	}
}

func TestSmoothDonkeySwitchesOnFinalLevel(t *testing.T) {
	cartoonDash := loadEmbeddedPNG("assets/donkey-dash.png")
	smoothDash := loadEmbeddedPNG("assets/smooth/donkey-dash.png")
	ga := &gameAssets{
		packIdx:          0,
		smoothDonkeyDash: smoothDash,
		themes:           make([]levelTheme, 7),
		packs: []artPack{
			{label: "Smooth", pinkieDash: cartoonDash},
		},
	}
	for lv := 1; lv <= 6; lv++ {
		ga.setLevelTheme(lv)
		if ga.pinkieDash != cartoonDash {
			t.Fatalf("level %d expected cartoon donkey, got smooth original", lv)
		}
	}
	ga.setLevelTheme(7)
	if ga.pinkieDash != smoothDash {
		t.Fatalf("final level 7 expected smooth original donkey")
	}
	ga.setLevelTheme(8)
	if ga.pinkieDash != cartoonDash {
		t.Fatalf("wrapped level 8 (L1) expected cartoon donkey")
	}
}

func TestVolumeControlClamp(t *testing.T) {
	ga := &gameAudio{volume: 1.0, volumeInit: true}
	ga.adjustVolume(-0.10)
	if ga.masterVolume() != 0.90 {
		t.Fatalf("expected 0.90, got %v", ga.masterVolume())
	}
	for i := 0; i < 15; i++ {
		ga.adjustVolume(-0.10)
	}
	if ga.masterVolume() != 0.0 {
		t.Fatalf("expected clamp at 0.0, got %v", ga.masterVolume())
	}
	ga.muted = true
	ga.adjustVolume(0.10)
	if ga.muted || ga.masterVolume() != 0.10 {
		t.Fatalf("expected unmute and 0.10, got muted=%v vol=%v", ga.muted, ga.masterVolume())
	}
	for i := 0; i < 15; i++ {
		ga.adjustVolume(0.10)
	}
	if ga.masterVolume() != 1.0 {
		t.Fatalf("expected clamp at 1.0, got %v", ga.masterVolume())
	}
}
