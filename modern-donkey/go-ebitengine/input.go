package main

import (
	"math"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/inpututil"
)

// controlScheme encapsulates desktop vs. mobile input handling and badge presentation.
type controlScheme interface {
	handlePlayingInput(g *game, jumpPressed *bool)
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
	by := float32(worldH/2) - 75
	check := func(x, y int) string {
		fx, fy := float32(x), float32(y)
		if fy >= by+80 && fy <= by+128 {
			if fx >= worldW/2-140 && fx <= worldW/2-20 {
				return "yes"
			}
			if fx >= worldW/2+20 && fx <= worldW/2+140 {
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

func isTopLeftExitHeld() bool {
	inBox := func(x, y int) bool {
		return x >= 6 && x <= 50 && y >= 6 && y <= 50
	}
	if ids := ebiten.TouchIDs(); len(ids) > 0 {
		return inBox(ebiten.TouchPosition(ids[0]))
	}
	if ebiten.IsMouseButtonPressed(ebiten.MouseButtonLeft) {
		return inBox(ebiten.CursorPosition())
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
