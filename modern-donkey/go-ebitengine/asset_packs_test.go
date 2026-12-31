package main

import (
	"io/fs"
	"path/filepath"
	"strings"
	"testing"
)

func TestAssetPackPartitionComplete(t *testing.T) {
	valid := make(map[string]bool, len(packOrder))
	for _, p := range packOrder {
		valid[p] = true
	}
	var bootBytes int64
	count := 0
	err := filepath.WalkDir("assets", func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() || strings.HasSuffix(strings.ToLower(path), ".txt") {
			return nil
		}
		info, err := d.Info()
		if err != nil {
			return err
		}
		pack := classifyAssetPack(path)
		if !valid[pack] {
			t.Fatalf("asset %s mapped to unknown pack %q", path, pack)
		}
		if pack == "boot" {
			bootBytes += info.Size()
		}
		count++
		return nil
	})
	if err != nil {
		t.Fatalf("walk assets: %v", err)
	}
	if count < 800 {
		t.Fatalf("expected >=800 asset files, got %d", count)
	}
	bootMB := float64(bootBytes) / (1024 * 1024)
	if bootMB > 10.5 {
		t.Fatalf("boot pack unexpectedly large: %.2f MB", bootMB)
	}
	if got := classifyAssetPack("assets/audio/chamber-gs.sf2"); got != "sf2" {
		t.Fatalf("expected chamber-gs.sf2 in sf2 pack, got %s", got)
	}
	if got := classifyAssetPack("assets/levels/bg_l1_folk.png"); got != "boot" {
		t.Fatalf("expected bg_l1_folk.png in boot pack, got %s", got)
	}
	if got := classifyAssetPack("assets/layers/l9_sky.png"); got != "level9" {
		t.Fatalf("expected l9_sky.png in level9 pack, got %s", got)
	}
	if got := classifyAssetPack("assets/layers/l10_sky.png"); got != "level10" {
		t.Fatalf("expected l10_sky.png in level10 pack, got %s", got)
	}
	t.Logf("Verified %d assets across %d packs; boot=%.2f MB", count, len(packOrder), bootMB)
}
