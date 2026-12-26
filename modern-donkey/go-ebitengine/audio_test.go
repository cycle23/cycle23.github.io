package main

import "testing"

func TestAudioFilesDecode(t *testing.T) {
	files := []string{
		"assets/audio/coldwet.ogg",
		"assets/audio/hoof.ogg",
		"assets/audio/coin.ogg",
		"assets/audio/jump.ogg",
		"assets/audio/gameover.ogg",
	}
	for _, path := range files {
		data := loadVorbisBytes(path)
		if len(data) == 0 {
			t.Fatalf("expected non-empty decoded PCM for %s", path)
		}
	}
}
