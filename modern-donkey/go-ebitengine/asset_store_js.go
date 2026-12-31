//go:build js && wasm

package main

import (
	"encoding/binary"
	"fmt"
	"log"
	"sync"
	"syscall/js"
)

var (
	webAssetsMu     sync.RWMutex
	webAssets       = make(map[string][]byte, 1024)
	loadedPacks     = make(map[string]bool, 16)
	registerPackCB  js.Func
	quartetSF2Path  = "assets/audio/chamber-gs.sf2"
)

// unpackDGPK parses a binary DGPK pack:
//
//	[4B "DGPK"][uint32 LE count]
//	repeat count: [uint16 LE pathLen][path UTF-8][uint32 LE dataLen][raw bytes]
func unpackDGPK(packName string, data []byte) error {
	if len(data) < 8 || string(data[0:4]) != "DGPK" {
		return fmt.Errorf("dgpk %s: invalid header (len=%d)", packName, len(data))
	}
	count := int(binary.LittleEndian.Uint32(data[4:8]))
	pos := 8
	entries := make(map[string][]byte, count)
	for i := 0; i < count; i++ {
		if pos+2 > len(data) {
			return fmt.Errorf("dgpk %s: truncated pathLen at entry %d", packName, i)
		}
		pathLen := int(binary.LittleEndian.Uint16(data[pos : pos+2]))
		pos += 2
		if pos+pathLen+4 > len(data) {
			return fmt.Errorf("dgpk %s: truncated entry header at %d", packName, i)
		}
		path := string(data[pos : pos+pathLen])
		pos += pathLen
		dataLen := int(binary.LittleEndian.Uint32(data[pos : pos+4]))
		pos += 4
		if pos+dataLen > len(data) {
			return fmt.Errorf("dgpk %s: truncated payload for %s", packName, path)
		}
		// Copy slice out of the pack buffer so individual entries stay self-contained.
		cp := make([]byte, dataLen)
		copy(cp, data[pos:pos+dataLen])
		entries[path] = cp
		pos += dataLen
	}
	webAssetsMu.Lock()
	for k, v := range entries {
		webAssets[k] = v
	}
	loadedPacks[packName] = true
	webAssetsMu.Unlock()
	return nil
}

func jsUint8ArrayToBytes(v js.Value) []byte {
	n := v.Get("byteLength").Int()
	if n <= 0 {
		return nil
	}
	out := make([]byte, n)
	js.CopyBytesToGo(out, v)
	return out
}

func init() {
	boot := js.Global().Get("__donkeyBootPack")
	if !boot.IsUndefined() && !boot.IsNull() {
		raw := jsUint8ArrayToBytes(boot)
		if err := unpackDGPK("boot", raw); err != nil {
			log.Printf("asset_store: boot unpack failed: %v", err)
		}
		js.Global().Set("__donkeyBootPack", js.Null())
	}

	registerPackCB = js.FuncOf(func(_ js.Value, args []js.Value) any {
		if len(args) < 2 {
			return false
		}
		name := args[0].String()
		raw := jsUint8ArrayToBytes(args[1])
		if err := unpackDGPK(name, raw); err != nil {
			log.Printf("asset_store: pack %s unpack failed: %v", name, err)
			return false
		}
		return true
	})
	js.Global().Set("__donkeyRegisterPack", registerPackCB)

	loader := js.Global().Get("__donkeyPackLoader")
	if !loader.IsUndefined() && !loader.IsNull() {
		if fn := loader.Get("startBackground"); fn.Type() == js.TypeFunction {
			loader.Call("startBackground")
		}
	}
}

func readAssetBytes(path string) ([]byte, error) {
	webAssetsMu.RLock()
	b, ok := webAssets[path]
	webAssetsMu.RUnlock()
	if !ok {
		return nil, fmt.Errorf("asset not loaded: %s", path)
	}
	return b, nil
}

func assetExists(path string) bool {
	webAssetsMu.RLock()
	_, ok := webAssets[path]
	webAssetsMu.RUnlock()
	return ok
}

func getQuartetSF2Bytes() []byte {
	webAssetsMu.RLock()
	b := webAssets[quartetSF2Path]
	webAssetsMu.RUnlock()
	return b
}

func isPackReady(pack string) bool {
	webAssetsMu.RLock()
	ok := loadedPacks[pack]
	webAssetsMu.RUnlock()
	return ok
}

func prioritizePack(pack string) {
	if pack == "" || isPackReady(pack) {
		return
	}
	loader := js.Global().Get("__donkeyPackLoader")
	if !loader.IsUndefined() && !loader.IsNull() {
		if fn := loader.Get("prioritize"); fn.Type() == js.TypeFunction {
			loader.Call("prioritize", pack)
		}
	}
}

func shouldAutoStartFromLanding() bool {
	v := js.Global().Get("__donkeyAutoStart")
	return !v.IsUndefined() && !v.IsNull() && v.Truthy()
}
