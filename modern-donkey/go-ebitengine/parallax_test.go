package main

import (
	"fmt"
	"testing"
)

func TestParallaxWorldCoverage(t *testing.T) {
	if parallaxSpan/groundBaseSpeed < 30.0 {
		t.Fatalf("expected >= 30s parallax span at base speed, got %.1fs", parallaxSpan/groundBaseSpeed)
	}
	for lv := 0; lv < 7; lv++ {
		if len(worldParallax.props[lv]) < 40 {
			t.Fatalf("level %d expected >= 40 Layer 9 props, got %d", lv+1, len(worldParallax.props[lv]))
		}
		if len(levelPeopleSprites[lv]) < 3 {
			t.Fatalf("level %d expected >= 3 character sprites, got %d", lv+1, len(levelPeopleSprites[lv]))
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

func TestTenLayerAssetsDecodeAndSizes(t *testing.T) {
	const maxTexW = 4096
	for lv := 1; lv <= 7; lv++ {
		singles := []struct {
			suffix   string
			speedMul float64
			checkDur bool
		}{
			{"L2_clouds", layer2CloudSpeed, false},
			{"L3_far", layer3FarSpeed, true},
			{"L4_midfar", layer4MidFarSpeed, true},
			{"L5_mid", layer5MidSpeed, true},
			{"L6_midnear", layer6MidNearSpeed, true},
		}
		for _, s := range singles {
			path := fmt.Sprintf("assets/layers/l%d_%s.png", lv, s.suffix)
			img := loadEmbeddedPNG(path)
			if img == nil {
				t.Fatalf("failed to decode %s", path)
			}
			w := img.Bounds().Dx()
			if w > maxTexW {
				t.Fatalf("%s width %d exceeds %d px GPU limit", path, w, maxTexW)
			}
			if s.checkDur {
				dur := float64(w) / (groundBaseSpeed * s.speedMul)
				if dur < 30.0 {
					t.Fatalf("%s loop duration %.2fs < 30.0s", path, dur)
				}
			}
		}

		pairs := []struct {
			suffix   string
			speedMul float64
		}{
			{"L7_near", layer7NearSpeed},
			{"L8_path", layer8PathSpeed},
		}
		for _, p := range pairs {
			pa := fmt.Sprintf("assets/layers/l%d_%s_a.png", lv, p.suffix)
			pb := fmt.Sprintf("assets/layers/l%d_%s_b.png", lv, p.suffix)
			ia := loadEmbeddedPNG(pa)
			ib := loadEmbeddedPNG(pb)
			if ia == nil || ib == nil {
				t.Fatalf("failed to decode pair %s / %s", pa, pb)
			}
			wa, wb := ia.Bounds().Dx(), ib.Bounds().Dx()
			if wa > maxTexW || wb > maxTexW {
				t.Fatalf("%s/%s width (%d/%d) exceeds %d px GPU limit", pa, pb, wa, wb, maxTexW)
			}
			dur := float64(wa+wb) / (groundBaseSpeed * p.speedMul)
			if dur < 30.0 {
				t.Fatalf("level %d %s loop duration %.2fs < 30.0s", lv, p.suffix, dur)
			}
		}
	}
}
