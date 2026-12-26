package main

import (
	"log"

	"github.com/hajimehoshi/ebiten/v2"
)

func main() {
	ebiten.SetWindowSize(worldW, worldH)
	ebiten.SetWindowResizingMode(ebiten.WindowResizingModeEnabled)
	ebiten.SetWindowTitle("Refactor Donkey (Go + Ebitengine)")

	g := newGame()
	g.highScore = loadHighScore()
	g.assets = loadAssets()
	g.sound = loadAudio()
	g.fonts = loadFonts()

	if err := ebiten.RunGame(g); err != nil {
		log.Fatal(err)
	}
}
