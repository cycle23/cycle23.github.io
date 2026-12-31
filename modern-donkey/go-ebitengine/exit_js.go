//go:build js && wasm

package main

import (
	"syscall/js"

	"github.com/hajimehoshi/ebiten/v2"
)

func exitGame() error {
	doc := js.Global().Get("document")
	if !doc.IsUndefined() && !doc.Get("fullscreenElement").IsNull() && !doc.Get("exitFullscreen").IsUndefined() {
		doc.Call("exitFullscreen")
	}
	scr := js.Global().Get("screen")
	if !scr.IsUndefined() {
		ori := scr.Get("orientation")
		if !ori.IsUndefined() && !ori.Get("unlock").IsUndefined() {
			ori.Call("unlock")
		}
	}
	loc := js.Global().Get("location")
	if !loc.IsUndefined() {
		host := loc.Get("hostname").String()
		target := "../"
		if host == "donkey.unobservable.actor" {
			target = "https://cycle23.unobservable.actor/"
		} else if loc.Get("protocol").String() == "file:" {
			target = "../index.html"
		}
		loc.Call("assign", target)
	}
	return ebiten.Termination
}
