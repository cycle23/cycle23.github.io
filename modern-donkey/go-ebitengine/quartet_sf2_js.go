//go:build js && wasm

package main

import _ "embed"

//go:embed assets/audio/chamber-gs.sf2
var quartetSF2 []byte
