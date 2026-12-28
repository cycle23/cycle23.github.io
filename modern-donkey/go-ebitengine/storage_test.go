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

func TestReleaseExpirationClearsScoresAndAchievements(t *testing.T) {
	dir := t.TempDir()
	relPath := filepath.Join(dir, "release.txt")
	hsPath := filepath.Join(dir, "highscore.txt")
	achPath := filepath.Join(dir, "achievements.txt")
	oldHS := filepath.Join(dir, "highscore_pr22.txt")
	oldAch := filepath.Join(dir, "achievements_pr22.txt")

	for _, p := range []string{hsPath, achPath, oldHS, oldAch} {
		if err := os.WriteFile(p, []byte("999"), 0o644); err != nil {
			t.Fatal(err)
		}
	}

	// First run with release A wipes all stale files and records release A.
	if wiped := syncReleaseFiles(relPath, "rel-A", hsPath, achPath, oldHS, oldAch); !wiped {
		t.Fatalf("expected wipe on initial release stamp")
	}
	for _, p := range []string{hsPath, achPath, oldHS, oldAch} {
		if _, err := os.Stat(p); !os.IsNotExist(err) {
			t.Fatalf("expected %s to be deleted on release bump", p)
		}
	}

	// Save new score/achievement under release A; same release preserves them.
	if err := os.WriteFile(hsPath, []byte("42"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(achPath, []byte("first_rooster=2026-12-27"), 0o644); err != nil {
		t.Fatal(err)
	}
	if wiped := syncReleaseFiles(relPath, "rel-A", hsPath, achPath, oldHS, oldAch); wiped {
		t.Fatalf("expected same release to preserve saved data")
	}
	if got := loadHighScoreFrom(hsPath); got != 42 {
		t.Fatalf("expected high score 42 preserved, got %d", got)
	}

	// Bumping to release B expires score and achievements.
	if wiped := syncReleaseFiles(relPath, "rel-B", hsPath, achPath, oldHS, oldAch); !wiped {
		t.Fatalf("expected release bump to wipe saved data")
	}
	if got := loadHighScoreFrom(hsPath); got != 0 {
		t.Fatalf("expected high score wiped to 0, got %d", got)
	}
	if _, err := os.Stat(achPath); !os.IsNotExist(err) {
		t.Fatalf("expected achievements file wiped on release bump")
	}
}
