package main

import (
	"log"

	"github.com/hajimehoshi/ebiten/v2"
)

func main() {
	initDebugLog()
	defer closeDebugLog()
	defer logPanicIfAny("main")

	scale := 1.0
	if mon := ebiten.Monitor(); mon != nil {
		if s := mon.DeviceScaleFactor(); s > 0 {
			scale = s
		}
	}
	ebiten.SetWindowSize(int(float64(worldW)/scale), int(float64(worldH)/scale))
	ebiten.SetWindowResizingMode(ebiten.WindowResizingModeEnabled)
	ebiten.SetWindowTitle("Donkey Get Goat Got")

	g := newGame()
	g.highScore = loadHighScore()
	g.assets = loadAssets()
	g.sound = loadAudio()
	g.fonts = loadFonts()

	if err := ebiten.RunGame(g); err != nil {
		log.Fatal(err)
	}
}
