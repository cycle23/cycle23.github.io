//go:build js && wasm

package main

import _ "embed"

//go:embed assets/audio/GeneralUser-GS.sf2
var quartetSF2 []byte
