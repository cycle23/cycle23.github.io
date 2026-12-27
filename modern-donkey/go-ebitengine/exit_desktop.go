//go:build !js || !wasm

package main

import "github.com/hajimehoshi/ebiten/v2"

func exitGame() error {
	return ebiten.Termination
}
