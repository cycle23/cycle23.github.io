package main

import "testing"

func TestAudioFilesDecode(t *testing.T) {
	files := []string{
		"assets/audio/coldwet.ogg",
		"assets/audio/music_folk.ogg",
		"assets/audio/music_goldrush.ogg",
		"assets/audio/orig_coldwet.ogg",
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
		"assets/audio/miner_custom_coin.ogg",
		"assets/audio/miner_custom_jump.ogg",
		"assets/audio/miner_custom_gameover.ogg",
		"assets/audio/miner_algenib_coin.ogg",
		"assets/audio/miner_algenib_jump.ogg",
		"assets/audio/miner_algenib_gameover.ogg",
	}
	for _, path := range files {
		data := loadVorbisBytes(path)
		if len(data) == 0 {
			t.Fatalf("expected non-empty decoded PCM for %s", path)
		}
	}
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

	ga.cycleMusic()
	ga.cycleMusic()
	if ga.musicLabel() != "GoldRush" {
		t.Fatalf("expected GoldRush, got %s", ga.musicLabel())
	}
	ga.cycleMusic()
	if ga.musicLabel() != "Synth" {
		t.Fatalf("expected music wrap to Synth, got %s", ga.musicLabel())
	}

	ga.cycleSFX()
	if ga.sfxLabel() != "AudioGen" {
		t.Fatalf("expected AudioGen, got %s", ga.sfxLabel())
	}
	ga.cycleSFX()
	if ga.sfxLabel() != "Synth" {
		t.Fatalf("expected sfx wrap to Synth, got %s", ga.sfxLabel())
	}

	ga.cycleVoice()
	if ga.voiceLabel() != "Miner" {
		t.Fatalf("expected Miner, got %s", ga.voiceLabel())
	}
	ga.cycleVoice()
	ga.cycleVoice()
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
	}
	for _, p := range paths {
		if img := loadEmbeddedPNG(p); img == nil {
			t.Fatalf("expected decoded image for %s", p)
		}
	}

	ga := &gameAssets{packs: []artPack{{label: "Sticker"}, {label: "Original"}}}
	ga.applyPack()
	if ga.artLabel() != "Sticker" {
		t.Fatalf("expected Sticker, got %s", ga.artLabel())
	}
	ga.cycleArt()
	if ga.artLabel() != "Original" {
		t.Fatalf("expected Original, got %s", ga.artLabel())
	}
	ga.cycleArt()
	if ga.artLabel() != "Sticker" {
		t.Fatalf("expected wrap to Sticker, got %s", ga.artLabel())
	}
}
