//go:build js && wasm

package main

import "syscall/js"

func exportCompositionMP3(data []byte) (string, error) {
	uint8Arr := js.Global().Get("Uint8Array").New(len(data))
	js.CopyBytesToJS(uint8Arr, data)
	opts := js.Global().Get("Object").New()
	opts.Set("type", "audio/mpeg")
	blob := js.Global().Get("Blob").New(js.Global().Get("Array").New(uint8Arr), opts)
	url := js.Global().Get("URL").Call("createObjectURL", blob)
	doc := js.Global().Get("document")
	a := doc.Call("createElement", "a")
	a.Set("href", url)
	a.Set("download", "donkey-get-goat-got.mp3")
	doc.Get("body").Call("appendChild", a)
	a.Call("click")
	doc.Get("body").Call("removeChild", a)
	js.Global().Get("URL").Call("revokeObjectURL", url)
	return "DOWNLOADED donkey-get-goat-got.mp3", nil
}
