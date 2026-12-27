//go:build js && wasm

package main

import (
	"net/http"
	"io"
)

var quartetSF2 []byte

func init() {
	go func() {
		resp, err := http.Get("GeneralUser-GS.sf2")
		if err != nil {
			return
		}
		defer resp.Body.Close()
		if b, err := io.ReadAll(resp.Body); err == nil && len(b) > 0 {
			quartetSF2 = b
		}
	}()
}
