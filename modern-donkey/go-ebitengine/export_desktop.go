//go:build !js || !wasm

package main

import (
	"fmt"
	"os"
	"path/filepath"
	"time"
)

func exportCompositionWAV(data []byte) (string, error) {
	name := fmt.Sprintf("donkey-get-goat-got-%s.wav", time.Now().Format("20060102-150405"))
	if err := os.WriteFile(name, data, 0644); err != nil {
		return "", err
	}
	if abs, err := filepath.Abs(name); err == nil {
		return "SAVED: " + abs, nil
	}
	return "SAVED: " + name, nil
}
