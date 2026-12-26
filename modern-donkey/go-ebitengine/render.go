package main

import (
	"fmt"
	"image/color"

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

func (g *game) drawBackground(screen *ebiten.Image) {
	screen.Fill(color.RGBA{29, 37, 71, 255})
	vector.DrawFilledRect(screen, 0, float32(groundY), worldW, worldH-float32(groundY), color.RGBA{44, 140, 88, 255}, false)
	for x := -g.groundOffset; x < worldW+80; x += 80 {
		vector.DrawFilledRect(screen, float32(x), float32(groundY), 40, 14, color.RGBA{33, 110, 69, 255}, false)
	}
}

func (g *game) drawCoin(screen *ebiten.Image) {
	vector.DrawFilledCircle(screen, float32(g.coin.x), float32(g.coin.y), 28, color.RGBA{255, 209, 102, 255}, true)
}

func (g *game) drawHater(screen *ebiten.Image) {
	vector.DrawFilledRect(screen, float32(g.hater.x-42), float32(g.hater.y-36), 84, 72, color.RGBA{239, 71, 111, 255}, false)
}

func (g *game) drawPinkie(screen *ebiten.Image) {
	px, py := g.pinkiePos()
	pCol := color.RGBA{255, 102, 179, 255}
	if g.phase == phaseHit {
		pCol = color.RGBA{255, 153, 170, 255}
	}
	vector.DrawFilledRect(screen, float32(px-36), float32(py-36), 72, 72, pCol, false)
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
	ebitenutil.DebugPrintAt(screen, msg, worldW/2-180, worldH/2)
}
