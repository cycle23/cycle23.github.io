package main

import (
	"log"

	"github.com/hajimehoshi/ebiten/v2"
)

func main() {
	ebiten.SetWindowSize(worldW, worldH)
	ebiten.SetWindowTitle("Refactor Donkey (Go + Ebitengine)")

	if err := ebiten.RunGame(newGame()); err != nil {
		log.Fatal(err)
	}
}
