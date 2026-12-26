package main

import (
	"fmt"
	"image"
	_ "image/png"
	"testing"
)

func TestParallaxWorldCoverage(t *testing.T) {
	if parallaxSpan/groundBaseSpeed < 30.0 {
		t.Fatalf("expected >= 30s parallax span at base speed, got %.1fs", parallaxSpan/groundBaseSpeed)
	}
	for lv := 0; lv < 7; lv++ {
		if len(levelForegroundStickers[lv]) != 28 {
			t.Fatalf("level %d expected 28 unique foreground stickers, got %d", lv+1, len(levelForegroundStickers[lv]))
		}
		if len(levelPalettes[lv].signs) != 12 {
			t.Fatalf("level %d expected 12 unique signs, got %d", lv+1, len(levelPalettes[lv].signs))
		}
		if len(worldParallax.props[lv]) != 40 {
			t.Fatalf("level %d expected 40 zero-repeat Layer 9 items, got %d", lv+1, len(worldParallax.props[lv]))
		}
		seenSprites := make(map[string]bool)
		seenSigns := make(map[string]bool)
		for _, p := range worldParallax.props[lv] {
			if p.kind == propPerson || p.kind == propObject {
				if seenSprites[p.spriteName] {
					t.Fatalf("level %d repeated Layer 9 sticker %q", lv+1, p.spriteName)
				}
				seenSprites[p.spriteName] = true
			} else if p.kind == propSign {
				if seenSigns[p.text] {
					t.Fatalf("level %d repeated Layer 9 sign %q", lv+1, p.text)
				}
				seenSigns[p.text] = true
			}
		}
		if len(seenSprites) != 28 {
			t.Fatalf("level %d placed %d unique stickers, expected 28", lv+1, len(seenSprites))
		}
		if len(seenSigns) != 12 {
			t.Fatalf("level %d placed %d unique signs, expected 12", lv+1, len(seenSigns))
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

func checkSolidLayerAlpha(t *testing.T, path string, clustered bool) {
	t.Helper()
	f, err := embeddedAssets.Open(path)
	if err != nil {
		t.Fatalf("open %s: %v", path, err)
	}
	defer f.Close()
	img, _, err := image.Decode(f)
	if err != nil {
		t.Fatalf("decode %s: %v", path, err)
	}
	b := img.Bounds()
	w, h := b.Dx(), b.Dy()

	semiCount := 0
	botOpaque := 0
	botTotal := w * 8
	for x := 0; x < w; x++ {
		seenOpaque := false
		for y := 0; y < h; y++ {
			_, _, _, a16 := img.At(b.Min.X+x, b.Min.Y+y).RGBA()
			a := int(a16 >> 8)
			if a > 8 && a < 248 {
				semiCount++
			}
			if y >= h-8 {
				if a >= 250 {
					botOpaque++
				} else if !clustered {
					t.Fatalf("%s has non-opaque bottom pixel at (%d,%d) alpha=%d", path, x, y, a)
				}
			}
			if a >= 250 {
				seenOpaque = true
			} else if seenOpaque && a < 128 {
				t.Fatalf("%s has interior transparent hole at (%d,%d) alpha=%d", path, x, y, a)
			}
		}
	}
	if clustered && float64(botOpaque)/float64(botTotal) < 0.70 {
		t.Fatalf("%s clustered bottom opacity %.1f%% < 70%%", path, float64(botOpaque)*100/float64(botTotal))
	}
	semiPct := float64(semiCount) * 100.0 / float64(w*h)
	if semiPct > 3.5 {
		t.Fatalf("%s has excessive semi-transparent ratio %.2f%% > 3.5%%", path, semiPct)
	}
}

func TestTenLayerAssetsDecodeAndSizes(t *testing.T) {
	const maxTexW = 4096
	for lv := 1; lv <= 7; lv++ {
		n := levelLayerFileID[lv-1]
		singles := []struct {
			suffix     string
			speedMul   float64
			checkDur   bool
			checkSolid bool
			clustered  bool
		}{
			{"L2_clouds", layer2CloudSpeed, false, false, false},
			{"L3_far", layer3FarSpeed, true, true, true},
			{"L4_midfar", layer4MidFarSpeed, true, true, true},
			{"L5_mid", layer5MidSpeed, true, true, true},
			{"L6_midnear", layer6MidNearSpeed, true, true, true},
		}
		for _, s := range singles {
			path := fmt.Sprintf("assets/layers/l%d_%s.png", n, s.suffix)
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
			if s.checkSolid {
				checkSolidLayerAlpha(t, path, s.clustered)
			}
		}

		pairs := []struct {
			suffix     string
			speedMul   float64
			checkSolid bool
		}{
			{"L7_near", layer7NearSpeed, true},
			{"L8_path", layer8PathSpeed, false},
		}
		for _, p := range pairs {
			pa := fmt.Sprintf("assets/layers/l%d_%s_a.png", n, p.suffix)
			pb := fmt.Sprintf("assets/layers/l%d_%s_b.png", n, p.suffix)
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
			if p.checkSolid {
				checkSolidLayerAlpha(t, pa, false)
				checkSolidLayerAlpha(t, pb, false)
			}
		}

		for _, key := range levelForegroundStickers[lv-1] {
			p := fmt.Sprintf("assets/props/%s.png", key)
			if img := loadEmbeddedPNG(p); img == nil {
				t.Fatalf("failed to decode Layer 9 sticker %s", p)
			}
		}
	}
}
