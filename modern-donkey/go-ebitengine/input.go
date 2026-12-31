package main

import (
	"fmt"
	"image/color"
	"math"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/inpututil"
	"github.com/hajimehoshi/ebiten/v2/text/v2"
	"github.com/hajimehoshi/ebiten/v2/vector"
)

// controlScheme encapsulates desktop vs. mobile input handling, HUD chrome, and badge presentation.
type controlScheme interface {
	handlePlayingInput(g *game, jumpPressed *bool)
	drawHudChrome(g *game, screen *ebiten.Image, badgeFace *text.GoTextFace)
	drawOverlayChrome(g *game, screen *ebiten.Image)
	titlePrompt() (string, string)
	showSingleStickerBadge() bool
	isMobile() bool
	spriteScale() float64
}

type desktopControls struct{}

func (desktopControls) isMobile() bool               { return false }
func (desktopControls) showSingleStickerBadge() bool { return true }
func (desktopControls) spriteScale() float64         { return 1.0 }
func (desktopControls) titlePrompt() (string, string) {
	return "Donkey Get Goat Got", "Press Space / ArrowUp or Click to Play"
}

func (desktopControls) drawOverlayChrome(_ *game, _ *ebiten.Image) {}

func (desktopControls) drawHudChrome(g *game, screen *ebiten.Image, badgeFace *text.GoTextFace) {
	volPct := int(math.Round(g.sound.masterVolume() * 100))
	audioText := fmt.Sprintf("VOL %d%% [-/=/0]", volPct)
	audioBg := creamColor
	var audioFg color.Color = inkColor
	if g.sound.isMuted() || volPct == 0 {
		audioText = "MUTED [0]"
		audioBg = terracottaColor
		audioFg = color.White
	}
	drawPillBadge(screen, badgeFace, audioText, worldW-108, 30, audioBg, audioFg)
	drawPillBadge(screen, badgeFace, "[1] SKIP LVL", 94, worldH-24, creamColor, inkColor)
	drawPillBadge(screen, badgeFace, "[TAB] PAUSE", 228, worldH-24, creamColor, inkColor)
}

func (desktopControls) handlePlayingInput(g *game, _ *bool) {
	for k := ebiten.KeyA; k <= ebiten.KeyZ; k++ {
		if inpututil.IsKeyJustPressed(k) {
			ch := byte('A' + (k - ebiten.KeyA))
			if !g.tryShootLifeToken(ch) {
				g.tryShootSticker(ch)
			}
		}
	}
}

type mobileControls struct{}

func (mobileControls) isMobile() bool               { return true }
func (mobileControls) showSingleStickerBadge() bool { return false }
func (mobileControls) spriteScale() float64         { return 1.22 }
func (mobileControls) titlePrompt() (string, string) {
	return "Donkey Get Goat Got", "Tap the Screen to Start (Tap Stickers / Donkey)"
}

func (mobileControls) drawOverlayChrome(g *game, screen *ebiten.Image) {
	// Always-available, generous top-left [X] single-tap exit button.
	vector.DrawFilledRect(screen, 8, 8, 56, 56, color.RGBA{24, 30, 34, 212}, false)
	vector.StrokeRect(screen, 8, 8, 56, 56, 2.2, color.RGBA{236, 206, 124, 232}, false)
	vector.StrokeLine(screen, 18, 18, 54, 54, 3.5, color.RGBA{248, 244, 232, 240}, false)
	vector.StrokeLine(screen, 54, 18, 18, 54, 3.5, color.RGBA{248, 244, 232, 240}, false)

	// Matching big Pause [||] / Resume [>] button immediately right of Exit.
	if g.paused {
		vector.DrawFilledRect(screen, 72, 8, 56, 56, color.RGBA{58, 46, 22, 236}, false)
		vector.StrokeRect(screen, 72, 8, 56, 56, 2.4, roosterYellow, false)
		var tri vector.Path
		tri.MoveTo(89, 19)
		tri.LineTo(115, 36)
		tri.LineTo(89, 53)
		tri.Close()
		fillPath(screen, &tri, color.RGBA{248, 244, 232, 246})
	} else {
		vector.DrawFilledRect(screen, 72, 8, 56, 56, color.RGBA{24, 30, 34, 212}, false)
		vector.StrokeRect(screen, 72, 8, 56, 56, 2.2, color.RGBA{236, 206, 124, 232}, false)
		vector.DrawFilledRect(screen, 87, 19, 10, 34, color.RGBA{248, 244, 232, 240}, false)
		vector.DrawFilledRect(screen, 103, 19, 10, 34, color.RGBA{248, 244, 232, 240}, false)
	}
}

func (mobileControls) drawHudChrome(g *game, screen *ebiten.Image, _ *text.GoTextFace) {
	// Top-right volume controls: row 1 [-][+], gap, row 2 wide [MUTE/UNMUTE].
	for _, b := range [2]struct {
		label string
		x     float32
	}{
		{"-", float32(worldW - 148)},
		{"+", float32(worldW - 76)},
	} {
		vector.DrawFilledRect(screen, b.x-2, 10, 68, 48, color.RGBA{255, 232, 120, 220}, false)
		vector.DrawFilledRect(screen, b.x, 12, 64, 44, color.RGBA{28, 36, 56, 225}, false)
		drawCenteredText(screen, g.labelFace(), b.label, float64(b.x+32), 34, color.White)
	}
	muteLbl := "MUTE"
	if g.sound != nil && g.sound.muted {
		muteLbl = "UNMUTE"
	}
	mx, my, mw, mh := float32(worldW-148), float32(66), float32(136), float32(40)
	vector.DrawFilledRect(screen, mx-2, my-2, mw+4, mh+4, color.RGBA{255, 232, 120, 220}, false)
	vector.DrawFilledRect(screen, mx, my, mw, mh, color.RGBA{28, 36, 56, 225}, false)
	drawCenteredText(screen, g.labelFace(), muteLbl, float64(mx+mw/2), float64(my+mh/2), color.White)

	if g.phase == phasePlaying || g.phase == phaseIntro {
		bx, by, bw, bh := float32(worldW-210), float32(worldH-68), float32(190), float32(52)
		vector.DrawFilledRect(screen, bx-2, by-2, bw+4, bh+4, color.RGBA{255, 232, 120, 230}, false)
		vector.DrawFilledRect(screen, bx, by, bw, bh, color.RGBA{28, 36, 56, 225}, false)
		drawCenteredText(screen, g.labelFace(), "SKIP LEVEL >>", float64(bx+bw/2), float64(by+bh/2), color.White)
	}
}

func (mobileControls) handlePlayingInput(g *game, jumpPressed *bool) {
	for _, id := range inpututil.AppendJustPressedTouchIDs(nil) {
		tx, ty := ebiten.TouchPosition(id)
		if !g.tryTapTarget(tx, ty) {
			*jumpPressed = true
		}
	}
	if inpututil.IsMouseButtonJustPressed(ebiten.MouseButtonLeft) {
		tx, ty := ebiten.CursorPosition()
		if g.tryTapTarget(tx, ty) {
			*jumpPressed = false
		}
	}
}

func (g *game) controls() controlScheme {
	if g.mobileMode {
		return mobileControls{}
	}
	return desktopControls{}
}

func isJumpJustPressed() bool {
	return inpututil.IsKeyJustPressed(ebiten.KeySpace) ||
		inpututil.IsKeyJustPressed(ebiten.KeyArrowUp) ||
		inpututil.IsMouseButtonJustPressed(ebiten.MouseButtonLeft)
}

func isJumpHeld() bool {
	return ebiten.IsKeyPressed(ebiten.KeySpace) ||
		ebiten.IsKeyPressed(ebiten.KeyArrowUp) ||
		ebiten.IsMouseButtonPressed(ebiten.MouseButtonLeft) ||
		len(ebiten.TouchIDs()) > 0
}

func mobileVolumeButtonHit() string {
	check := func(x, y int) string {
		fx, fy := float32(x), float32(y)
		if fy >= 10 && fy <= 58 {
			if fx >= worldW-150 && fx <= worldW-82 {
				return "down"
			}
			if fx >= worldW-78 && fx <= worldW-10 {
				return "up"
			}
		}
		if fy >= 64 && fy <= 108 && fx >= worldW-150 && fx <= worldW-10 {
			return "mute"
		}
		return ""
	}
	for _, id := range inpututil.AppendJustPressedTouchIDs(nil) {
		if res := check(ebiten.TouchPosition(id)); res != "" {
			return res
		}
	}
	if inpututil.IsMouseButtonJustPressed(ebiten.MouseButtonLeft) {
		return check(ebiten.CursorPosition())
	}
	return ""
}

func exitConfirmButtonHit() string {
	by := float32(worldH/2) - 96
	check := func(x, y int) string {
		fx, fy := float32(x), float32(y)
		if fy >= by+98 && fy <= by+166 {
			if fx >= worldW/2-210 && fx <= worldW/2-22 {
				return "yes"
			}
			if fx >= worldW/2+22 && fx <= worldW/2+210 {
				return "no"
			}
		}
		return ""
	}
	for _, id := range inpututil.AppendJustPressedTouchIDs(nil) {
		if res := check(ebiten.TouchPosition(id)); res != "" {
			return res
		}
	}
	if inpututil.IsMouseButtonJustPressed(ebiten.MouseButtonLeft) {
		return check(ebiten.CursorPosition())
	}
	return ""
}

func isTopLeftExitArea(x, y int) bool {
	return x >= 0 && x <= 68 && y >= 0 && y <= 78
}

func isTopLeftPauseArea(x, y int) bool {
	return x >= 69 && x <= 140 && y >= 0 && y <= 78
}

func isTopLeftChromeArea(x, y int) bool {
	return isTopLeftExitArea(x, y) || isTopLeftPauseArea(x, y)
}

func isTopLeftExitTapped() bool {
	for _, id := range inpututil.AppendJustPressedTouchIDs(nil) {
		if isTopLeftExitArea(ebiten.TouchPosition(id)) {
			return true
		}
	}
	if inpututil.IsMouseButtonJustPressed(ebiten.MouseButtonLeft) {
		if isTopLeftExitArea(ebiten.CursorPosition()) {
			return true
		}
	}
	return false
}

func isTopLeftPauseTapped() bool {
	for _, id := range inpututil.AppendJustPressedTouchIDs(nil) {
		if isTopLeftPauseArea(ebiten.TouchPosition(id)) {
			return true
		}
	}
	if inpututil.IsMouseButtonJustPressed(ebiten.MouseButtonLeft) {
		if isTopLeftPauseArea(ebiten.CursorPosition()) {
			return true
		}
	}
	return false
}

func isPauseResumeButtonHit() bool {
	by := float32(worldH/2) - 92
	inRect := func(x, y int) bool {
		fx, fy := float32(x), float32(y)
		return fx >= worldW/2-120 && fx <= worldW/2+120 && fy >= by+94 && fy <= by+162
	}
	for _, id := range inpututil.AppendJustPressedTouchIDs(nil) {
		if inRect(ebiten.TouchPosition(id)) {
			return true
		}
	}
	if inpututil.IsMouseButtonJustPressed(ebiten.MouseButtonLeft) {
		if inRect(ebiten.CursorPosition()) {
			return true
		}
	}
	return false
}

func isSkipLevelButtonHit() bool {
	inRect := func(x, y int) bool {
		fx, fy := float32(x), float32(y)
		return fx >= worldW-210 && fx <= worldW-20 && fy >= worldH-68 && fy <= worldH-16
	}
	for _, id := range inpututil.AppendJustPressedTouchIDs(nil) {
		if inRect(ebiten.TouchPosition(id)) {
			return true
		}
	}
	if inpututil.IsMouseButtonJustPressed(ebiten.MouseButtonLeft) {
		if inRect(ebiten.CursorPosition()) {
			return true
		}
	}
	return false
}

func isAnyTapOrStartPressed(jumpPressed bool) bool {
	return jumpPressed ||
		inpututil.IsKeyJustPressed(ebiten.KeyEnter) ||
		inpututil.IsMouseButtonJustPressed(ebiten.MouseButtonLeft) ||
		len(inpututil.AppendJustPressedTouchIDs(nil)) > 0
}

func (g *game) tryTapTarget(tx, ty int) bool {
	if g.life.active && g.life.hit < 3 {
		if math.Abs(float64(tx)-g.life.x) <= 65 && math.Abs(float64(ty)-g.life.y) <= 65 {
			if g.tryShootLifeToken(g.life.combo[g.life.hit]) {
				return true
			}
		}
	}
	lv := ((g.level - 1) % len(levelPalettes))
	if lv < 0 {
		lv = 0
	}
	props := worldParallax.props[lv]
	if len(g.stickers) != len(props) {
		return false
	}
	for i, p := range props {
		st := &g.stickers[i]
		if !st.flipped || st.knocked {
			continue
		}
		sx := wrapPos(p.x-g.groundOffset*layer9PropSpeed, parallaxSpan) - 180
		if sx < -20 || sx > worldW+20 {
			continue
		}
		yMin := groundY - 260
		if st.isGolden {
			yMin = 60
		}
		if math.Abs(float64(tx)-sx) <= 110 && float64(ty) >= yMin && float64(ty) <= groundY+40 {
			idx := 0
			if st.isGolden && st.comboHit < 2 {
				idx = st.comboHit
			}
			if g.tryShootSticker(st.combo[idx]) {
				return true
			}
		}
	}
	return false
}
