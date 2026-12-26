package main

import (
	"fmt"
	"image/color"
	"math"
	"strconv"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/ebitenutil"
	"github.com/hajimehoshi/ebiten/v2/text/v2"
	"github.com/hajimehoshi/ebiten/v2/vector"
)

func (g *game) Draw(screen *ebiten.Image) {
	ox, oy := g.shakeOffset()
	g.drawBackground(screen, ox, oy)
	g.drawCoin(screen, ox, oy)
	g.drawHater(screen, ox, oy)
	g.drawPinkie(screen, ox, oy)
	g.drawHud(screen)
	g.drawOverlay(screen)
}

func (g *game) shakeOffset() (float64, float64) {
	if g.shakeTicks <= 0 {
		return 0, 0
	}
	mag := float64(g.shakeTicks) * 1.4
	if g.shakeTicks%2 == 0 {
		return mag, -mag * 0.5
	}
	return -mag, mag * 0.5
}

func (g *game) Layout(int, int) (int, int) {
	return worldW, worldH
}

func drawAt(screen, img *ebiten.Image, x, y float64) {
	op := &ebiten.DrawImageOptions{}
	op.Filter = ebiten.FilterLinear
	op.GeoM.Translate(x, y)
	screen.DrawImage(img, op)
}

func drawTiled(screen, img *ebiten.Image, offset, y, ox, oy float64) {
	tileW := float64(img.Bounds().Dx())
	shift := math.Mod(math.Mod(offset, tileW)+tileW, tileW)
	for x := -shift; x < worldW+tileW; x += tileW {
		drawAt(screen, img, x+ox, y+oy)
	}
}

func lerpSnap(prev, curr, alpha float64) float64 {
	if math.Abs(curr-prev) > 400 {
		return curr
	}
	return prev + (curr-prev)*alpha
}

func drawCenteredText(screen *ebiten.Image, face *text.GoTextFace, msg string, cx, cy float64, clr color.Color) {
	if face == nil {
		ebitenutil.DebugPrintAt(screen, msg, int(cx)-len(msg)*3, int(cy))
		return
	}
	w, h := text.Measure(msg, face, 0)
	op := &text.DrawOptions{}
	op.GeoM.Translate(cx-w/2, cy-h/2)
	op.ColorScale.ScaleWithColor(clr)
	text.Draw(screen, msg, face, op)
}

func (g *game) drawBackground(screen *ebiten.Image, ox, oy float64) {
	offset := lerpSnap(g.prevGroundOffset, g.groundOffset, g.interpAlpha)
	screen.Fill(color.RGBA{29, 37, 71, 255})
	if g.assets != nil && g.assets.clouds != nil {
		drawAt(screen, g.assets.clouds, ox, oy)
	}
	if g.assets != nil && g.assets.groundMap != nil {
		drawTiled(screen, g.assets.groundMap, offset, float64(worldH-g.assets.groundMap.Bounds().Dy()), ox, oy)
		return
	}
	vector.DrawFilledRect(screen, float32(ox), float32(groundY+oy), worldW, worldH-float32(groundY), color.RGBA{44, 140, 88, 255}, false)
	stripeShift := math.Mod(offset, 80)
	for x := -stripeShift; x < worldW+80; x += 80 {
		vector.DrawFilledRect(screen, float32(x+ox), float32(groundY+oy), 40, 14, color.RGBA{33, 110, 69, 255}, false)
	}
}

func (g *game) drawCoin(screen *ebiten.Image, ox, oy float64) {
	x := lerpSnap(g.prevCoin.x, g.coin.x, g.interpAlpha) + ox
	y := lerpSnap(g.prevCoin.y, g.coin.y, g.interpAlpha) + oy
	if g.assets != nil && g.assets.coin != nil {
		drawAt(screen, g.assets.coin, x-36, y-36)
		drawCenteredText(screen, g.labelFace(), strconv.Itoa(g.points), x, y+48, color.RGBA{255, 209, 102, 255})
		return
	}
	vector.DrawFilledCircle(screen, float32(x), float32(y), 28, color.RGBA{255, 209, 102, 255}, true)
	drawCenteredText(screen, g.labelFace(), strconv.Itoa(g.points), x, y, color.RGBA{92, 67, 0, 255})
}

func (g *game) drawHater(screen *ebiten.Image, ox, oy float64) {
	x := lerpSnap(g.prevHater.x, g.hater.x, g.interpAlpha) + ox
	y := lerpSnap(g.prevHater.y, g.hater.y, g.interpAlpha) + oy
	if g.assets != nil && g.assets.hater != nil {
		drawAt(screen, g.assets.hater, x-48, y-36)
		drawCenteredText(screen, g.labelFace(), strconv.Itoa(g.factor), x, y+48, color.White)
		return
	}
	vector.DrawFilledRect(screen, float32(x-42), float32(y-36), 84, 72, color.RGBA{239, 71, 111, 255}, false)
	drawCenteredText(screen, g.labelFace(), strconv.Itoa(g.factor), x, y, color.White)
}

func (g *game) pickPinkieFrame() *ebiten.Image {
	if g.assets == nil {
		return nil
	}
	if g.phase == phaseHit {
		return g.assets.pinkieOops
	}
	if g.pinkie.y < 0 {
		return g.assets.pinkieJump
	}
	return g.assets.dashFrame(g.animTick)
}

func (g *game) drawPinkie(screen *ebiten.Image, ox, oy float64) {
	px, py := g.pinkiePos()
	prevX, prevY := pinkieBaseX+g.prevPinkie.x, pinkieBaseY+g.prevPinkie.y
	x := lerpSnap(prevX, px, g.interpAlpha) + ox
	y := lerpSnap(prevY, py, g.interpAlpha) + oy
	if frame := g.pickPinkieFrame(); frame != nil {
		drawAt(screen, frame, x-53, y-48)
		drawCenteredText(screen, g.labelFace(), strconv.Itoa(g.seconds), x, y-58, color.RGBA{244, 246, 251, 255})
		return
	}
	pCol := color.RGBA{255, 102, 179, 255}
	if g.phase == phaseHit {
		pCol = color.RGBA{255, 153, 170, 255}
	}
	vector.DrawFilledRect(screen, float32(x-36), float32(y-36), 72, 72, pCol, false)
	drawCenteredText(screen, g.labelFace(), strconv.Itoa(g.seconds), x, y, color.RGBA{27, 20, 38, 255})
}

func (g *game) labelFace() *text.GoTextFace {
	if g.fonts == nil {
		return nil
	}
	return g.fonts.label
}

func (g *game) drawHud(screen *ebiten.Image) {
	audioState := "Audio: On [M]"
	if g.sound.isMuted() {
		audioState = "Audio: Muted [M]"
	}
	msg := fmt.Sprintf(
		"Score: %d   High: %d   Level: %d   Lives: %d   Factor: %d   %s",
		g.score, g.highScore, g.level, g.lives, g.factor, audioState,
	)
	if g.fonts == nil || g.fonts.hud == nil {
		ebitenutil.DebugPrintAt(screen, msg, 24, 18)
		return
	}
	op := &text.DrawOptions{}
	op.GeoM.Translate(28, 18)
	op.ColorScale.ScaleWithColor(color.RGBA{244, 246, 251, 255})
	text.Draw(screen, msg, g.fonts.hud, op)
}

func (g *game) overlayMessage() (string, string) {
	switch g.phase {
	case phaseTitle:
		return "Refactor Donkey (Go + Ebitengine)", "Press Space / ArrowUp or Click to Play"
	case phaseLevelClear:
		return fmt.Sprintf("Level %d Clear!", g.level), ""
	case phaseHit:
		return "Ouch!", ""
	case phaseGameOver:
		return fmt.Sprintf("Game Over — Score %d", g.score), "Press Space / ArrowUp or Click to Play"
	default:
		return "", ""
	}
}

func (g *game) drawOverlay(screen *ebiten.Image) {
	title, subtitle := g.overlayMessage()
	if title == "" {
		return
	}
	vector.DrawFilledRect(screen, 0, 0, worldW, worldH, color.RGBA{15, 18, 32, 140}, false)

	titleY := float64(worldH)/2 - 20
	if g.phase == phaseTitle && g.assets != nil && g.assets.logo != nil {
		b := g.assets.logo.Bounds()
		drawAt(screen, g.assets.logo, float64(worldW-b.Dx())/2, 90)
		titleY = 90 + float64(b.Dy()) + 56
	}

	var titleFace, subFace *text.GoTextFace
	if g.fonts != nil {
		titleFace = g.fonts.title
		subFace = g.fonts.subtitle
	}
	drawCenteredText(screen, titleFace, title, worldW/2, titleY, color.White)
	if subtitle != "" {
		drawCenteredText(screen, subFace, subtitle, worldW/2, titleY+52, color.RGBA{208, 215, 245, 255})
	}
}
