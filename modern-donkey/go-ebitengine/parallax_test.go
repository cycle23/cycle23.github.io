package main

import "testing"

func TestParallaxWorldCoverage(t *testing.T) {
	if parallaxSpan/groundBaseSpeed < 30.0 {
		t.Fatalf("expected >= 30s parallax span at base speed, got %.1fs", parallaxSpan/groundBaseSpeed)
	}
	for lv := 0; lv < 7; lv++ {
		if len(worldParallax.props[lv]) < 40 {
			t.Fatalf("level %d expected >= 40 layered props, got %d", lv+1, len(worldParallax.props[lv]))
		}
		if len(worldParallax.details[lv]) < 200 {
			t.Fatalf("level %d expected >= 200 path details, got %d", lv+1, len(worldParallax.details[lv]))
		}
	}
}

func TestWrapPos(t *testing.T) {
	if got := wrapPos(-10, 100); got != 90 {
		t.Fatalf("expected 90, got %v", got)
	}
	if got := wrapPos(250, 100); got != 50 {
		t.Fatalf("expected 50, got %v", got)
	}
}
