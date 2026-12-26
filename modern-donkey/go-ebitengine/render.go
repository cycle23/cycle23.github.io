package main

import (
	"fmt"
	"image/color"
	"math"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/ebitenutil"
	"github.com/hajimehoshi/ebiten/v2/vector"
)

func (g *game) Draw(screen *ebiten.Image) {
	g.drawBackground(screen)
	g.drawCoin(screen)
	g.drawHater(screen)
	g.drawPinkie(screen)
	g.drawHud(screen)
	g.drawOverlay(screen)
}

func (g *game) Layout(int, int) (int, int) {
	return worldW, worldH
}

func drawScaled(screen, img *ebiten.Image, x, y, targetW, targetH float64) {
	b := img.Bounds()
	op := &ebiten.DrawImageOptions{}
	op.Filter = ebiten.FilterLinear
	op.GeoM.Scale(targetW/float64(b.Dx()), targetH/float64(b.Dy()))
	op.GeoM.Translate(x, y)
	screen.DrawImage(img, op)
}

func drawTiled(screen, img *ebiten.Image, offset, y, targetH float64) {
	b := img.Bounds()
	scale := targetH / float64(b.Dy())
	tileW := float64(b.Dx()) * scale
	shift := math.Mod(offset, tileW)
	for x := -shift; x < worldW+tileW; x += tileW {
		drawScaled(screen, img, x, y, tileW, targetH)
	}
}

func drawCover(screen, img *ebiten.Image) {
	b := img.Bounds()
	scale := math.Max(float64(worldW)/float64(b.Dx()), float64(worldH)/float64(b.Dy()))
	w := float64(b.Dx()) * scale
	h := float64(b.Dy()) * scale
	drawScaled(screen, img, (float64(worldW)-w)/2, (float64(worldH)-h)/2, w, h)
}

func lerpSnap(prev, curr, alpha float64) float64 {
	if math.Abs(curr-prev) > 400 {
		return curr
	}
	return prev + (curr-prev)*alpha
}

func (g *game) drawBackground(screen *ebiten.Image) {
	offset := lerpSnap(g.prevGroundOffset, g.groundOffset, g.interpAlpha)
	screen.Fill(color.RGBA{29, 37, 71, 255})
	if g.assets != nil && g.assets.clouds != nil {
		drawCover(screen, g.assets.clouds)
	}
	if g.assets != nil && g.assets.groundMap != nil {
		const mapH = 256.0
		drawTiled(screen, g.assets.groundMap, offset, float64(worldH)-mapH, mapH)
		return
	}
	vector.DrawFilledRect(screen, 0, float32(groundY), worldW, worldH-float32(groundY), color.RGBA{44, 140, 88, 255}, false)
	stripeShift := math.Mod(offset, 80)
	for x := -stripeShift; x < worldW+80; x += 80 {
		vector.DrawFilledRect(screen, float32(x), float32(groundY), 40, 14, color.RGBA{33, 110, 69, 255}, false)
	}
}

func (g *game) drawCoin(screen *ebiten.Image) {
	x := lerpSnap(g.prevCoin.x, g.coin.x, g.interpAlpha)
	y := lerpSnap(g.prevCoin.y, g.coin.y, g.interpAlpha)
	if g.assets != nil {
		if frame := g.assets.coin.frameAt(g.animTick); frame != nil {
			drawScaled(screen, frame, x-36, y-36, 72, 72)
			return
		}
	}
	vector.DrawFilledCircle(screen, float32(x), float32(y), 28, color.RGBA{255, 209, 102, 255}, true)
}

func (g *game) drawHater(screen *ebiten.Image) {
	x := lerpSnap(g.prevHater.x, g.hater.x, g.interpAlpha)
	y := lerpSnap(g.prevHater.y, g.hater.y, g.interpAlpha)
	if g.assets != nil {
		if frame := g.assets.hater.frameAt(g.animTick); frame != nil {
			drawScaled(screen, frame, x-48, y-44, 96, 88)
			return
		}
	}
	vector.DrawFilledRect(screen, float32(x-42), float32(y-36), 84, 72, color.RGBA{239, 71, 111, 255}, false)
}

func (g *game) pickPinkieSprite() *animSprite {
	if g.assets == nil {
		return nil
	}
	if g.phase == phaseHit {
		return g.assets.pinkieOops
	}
	if g.pinkie.y < 0 {
		return g.assets.pinkieJump
	}
	return g.assets.pinkieDash
}

func (g *game) drawPinkie(screen *ebiten.Image) {
	px, py := g.pinkiePos()
	prevX, prevY := pinkieBaseX+g.prevPinkie.x, pinkieBaseY+g.prevPinkie.y
	x := lerpSnap(prevX, px, g.interpAlpha)
	y := lerpSnap(prevY, py, g.interpAlpha)
	if frame := g.pickPinkieSprite().frameAt(g.animTick); frame != nil {
		drawScaled(screen, frame, x-48, y-48, 96, 96)
		return
	}
	pCol := color.RGBA{255, 102, 179, 255}
	if g.phase == phaseHit {
		pCol = color.RGBA{255, 153, 170, 255}
	}
	vector.DrawFilledRect(screen, float32(x-36), float32(y-36), 72, 72, pCol, false)
}

func (g *game) drawHud(screen *ebiten.Image) {
	ebitenutil.DebugPrintAt(screen, fmt.Sprintf(
		"Score: %d  High: %d  Level: %d  Lives: %d  Factor: %d  Time: %ds",
		g.score, g.highScore, g.level, g.lives, g.factor, g.seconds,
	), 20, 16)
}

func (g *game) overlayText() string {
	switch g.phase {
	case phaseTitle:
		return "Refactor Donkey (Go + Ebitengine) — Press Space / Up / Click to Start"
	case phaseLevelClear:
		return fmt.Sprintf("Level %d Clear!", g.level)
	case phaseHit:
		return "Ouch!"
	case phaseGameOver:
		return fmt.Sprintf("Game Over (Score %d) — Press Space / Enter to Restart", g.score)
	default:
		return ""
	}
}

func (g *game) drawOverlay(screen *ebiten.Image) {
	msg := g.overlayText()
	if msg == "" {
		return
	}
	if g.phase == phaseTitle && g.assets != nil && g.assets.logo != nil {
		b := g.assets.logo.Bounds()
		logoW := 360.0
		logoH := float64(b.Dy()) / float64(b.Dx()) * logoW
		drawScaled(screen, g.assets.logo, worldW/2-logoW/2, 110, logoW, logoH)
		ebitenutil.DebugPrintAt(screen, msg, worldW/2-200, int(110+logoH+36))
		return
	}
	ebitenutil.DebugPrintAt(screen, msg, worldW/2-180, worldH/2)
}
