package main

import (
	"os"
	"path/filepath"
	"testing"
)

func TestHighScoreStorageRoundTrip(t *testing.T) {
	path := filepath.Join(t.TempDir(), "highscore.txt")
	if got := loadHighScoreFrom(path); got != 0 {
		t.Fatalf("expected 0 for missing file, got %d", got)
	}

	if err := saveHighScoreTo(path, 12); err != nil {
		t.Fatal(err)
	}
	if got := loadHighScoreFrom(path); got != 12 {
		t.Fatalf("expected 12, got %d", got)
	}

	// Lower score must not overwrite existing high score.
	if err := saveHighScoreTo(path, 5); err != nil {
		t.Fatal(err)
	}
	if got := loadHighScoreFrom(path); got != 12 {
		t.Fatalf("expected 12 to be preserved, got %d", got)
	}

	if err := os.WriteFile(path, []byte("not-a-number"), 0o644); err != nil {
		t.Fatal(err)
	}
	if got := loadHighScoreFrom(path); got != 0 {
		t.Fatalf("expected 0 for corrupt file, got %d", got)
	}
}

func TestFontsLoad(t *testing.T) {
	fonts := loadFonts()
	if fonts == nil || fonts.hudLabel == nil || fonts.hudValue == nil || fonts.title == nil {
		t.Fatalf("expected embedded Go fonts to load")
	}
}

func TestMuteToggle(t *testing.T) {
	ga := &gameAudio{}
	if ga.isMuted() {
		t.Fatalf("expected unmuted by default")
	}
	ga.toggleMute()
	if !ga.isMuted() {
		t.Fatalf("expected muted after first toggle")
	}
	ga.toggleMute()
	if ga.isMuted() {
		t.Fatalf("expected unmuted after second toggle")
	}
}
