package main

import (
	"fmt"
	"os"
	"path/filepath"
	"runtime/debug"
	"strings"
)

// buildRelease can be stamped at build time via:
//
//	-ldflags "-X main.buildRelease=20261227-1800"
var buildRelease = ""

const releaseEpoch = "2026-12-27-l8"

// releaseIDFn is swappable in unit tests to simulate upgrades across releases.
var releaseIDFn = currentReleaseID

func currentReleaseID() string {
	if r := strings.TrimSpace(buildRelease); r != "" {
		return r
	}
	if info, ok := debug.ReadBuildInfo(); ok {
		var rev, modified string
		for _, s := range info.Settings {
			switch s.Key {
			case "vcs.revision":
				rev = s.Value
			case "vcs.modified":
				modified = s.Value
			}
		}
		if rev != "" {
			if len(rev) > 10 {
				rev = rev[:10]
			}
			if modified == "true" {
				return fmt.Sprintf("%s-%s-dirty", releaseEpoch, rev)
			}
			return fmt.Sprintf("%s-%s", releaseEpoch, rev)
		}
	}
	return releaseEpoch
}

// syncReleaseFiles checks stored release ID against curRelease. When missing or
// changed, every file in stalePaths is removed before recording curRelease.
// Returns true if a wipe occurred.
func syncReleaseFiles(releasePath, curRelease string, stalePaths ...string) bool {
	cur := strings.TrimSpace(curRelease)
	if cur == "" || releasePath == "" {
		return false
	}
	if data, err := os.ReadFile(releasePath); err == nil && strings.TrimSpace(string(data)) == cur {
		return false
	}
	for _, p := range stalePaths {
		if p != "" {
			_ = os.Remove(p)
		}
	}
	_ = os.MkdirAll(filepath.Dir(releasePath), 0o755)
	_ = os.WriteFile(releasePath, []byte(cur), 0o644)
	return true
}
