//go:build js && wasm

package main

import "syscall/js"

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
		loc.Call("reload")
	}
	return nil
}
