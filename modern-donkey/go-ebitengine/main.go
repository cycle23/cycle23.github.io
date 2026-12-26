package main

import (
	"log"

	"github.com/hajimehoshi/ebiten/v2"
)

func main() {
	ebiten.SetWindowSize(worldW, worldH)
	ebiten.SetWindowTitle("Refactor Donkey (Go + Ebitengine)")

	g := newGame()
	g.assets = loadAssets()
	g.sound = loadAudio()

	if err := ebiten.RunGame(g); err != nil {
		log.Fatal(err)
	}
}
