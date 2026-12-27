//go:build !js

package main

import (
	"os"
	"path/filepath"
	"strconv"
	"strings"
)

func highScorePath() (string, error) {
	dir, err := os.UserConfigDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(dir, "refactor-donkey", "highscore_pr22.txt"), nil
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
	path, err := highScorePath()
	if err != nil {
		return 0
	}
	return loadHighScoreFrom(path)
}

func saveHighScore(score int) {
	path, err := highScorePath()
	if err != nil {
		return
	}
	_ = saveHighScoreTo(path, score)
}

func loadAchievements() map[string]string {
	return loadAchievementsDesktop()
}

func saveAchievements(m map[string]string) {
	saveAchievementsDesktop(m)
}
