//go:build !js

package main

import (
	"os"
	"path/filepath"
	"strconv"
	"strings"
)

func desktopConfigDir() (string, error) {
	dir, err := os.UserConfigDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(dir, "donkey-get-goat-got"), nil
}

func highScorePath() (string, error) {
	dir, err := desktopConfigDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(dir, "highscore.txt"), nil
}

func desktopAchievementsPath() (string, error) {
	dir, err := desktopConfigDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(dir, "achievements.txt"), nil
}

func ensureDesktopReleaseSynced() {
	base, err := os.UserConfigDir()
	if err != nil {
		return
	}
	relDir := filepath.Join(base, "donkey-get-goat-got")
	relFile := filepath.Join(relDir, "release.txt")
	syncReleaseFiles(
		relFile,
		releaseIDFn(),
		filepath.Join(relDir, "highscore.txt"),
		filepath.Join(relDir, "achievements.txt"),
		filepath.Join(base, "refactor-donkey", "highscore.txt"),
		filepath.Join(base, "refactor-donkey", "achievements.txt"),
		filepath.Join(base, "refactor-donkey", "highscore_pr22.txt"),
		filepath.Join(base, "refactor-donkey", "release.txt"),
		filepath.Join(base, "refactor-donkey-go", "achievements_pr22.txt"),
	)
}

func loadHighScoreFrom(path string) int {
	data, err := os.ReadFile(path)
	if err != nil {
		return 0
	}
	val, err := strconv.Atoi(strings.TrimSpace(string(data)))
	if err != nil || val < 0 {
		return 0
	}
	return val
}

func saveHighScoreTo(path string, score int) error {
	if score <= loadHighScoreFrom(path) {
		return nil
	}
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}
	return os.WriteFile(path, []byte(strconv.Itoa(score)), 0o644)
}

func loadHighScore() int {
	ensureDesktopReleaseSynced()
	path, err := highScorePath()
	if err != nil {
		return 0
	}
	return loadHighScoreFrom(path)
}

func saveHighScore(score int) {
	ensureDesktopReleaseSynced()
	path, err := highScorePath()
	if err != nil {
		return
	}
	_ = saveHighScoreTo(path, score)
}

func loadAchievements() map[string]string {
	ensureDesktopReleaseSynced()
	return loadAchievementsDesktop()
}

func saveAchievements(m map[string]string) {
	ensureDesktopReleaseSynced()
	saveAchievementsDesktop(m)
}
