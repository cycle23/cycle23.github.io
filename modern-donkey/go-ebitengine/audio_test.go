package main

import "testing"

func TestAudioFilesDecode(t *testing.T) {
	files := []string{
		mediaPath("music", "coldwet.ogg"),
		mediaPath("sound", "coin.ogg"),
		mediaPath("sound", "jump.ogg"),
		mediaPath("sound", "gameover.ogg"),
	}
	for _, path := range files {
		data := loadVorbisBytes(path)
		if len(data) == 0 {
			t.Fatalf("expected non-empty decoded PCM for %s", path)
		}
	}
}
