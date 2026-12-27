//go:build js && wasm

package main

import (
	"strings"
	"syscall/js"
)

func isMobileBrowser() bool {
	if !js.Global().Get("ontouchstart").IsUndefined() {
		return true
	}
	nav := js.Global().Get("navigator")
	if nav.IsUndefined() || nav.IsNull() {
		return false
	}
	if nav.Get("maxTouchPoints").Int() > 0 {
		return true
	}
	ua := strings.ToLower(nav.Get("userAgent").String())
	return strings.Contains(ua, "android") || strings.Contains(ua, "iphone") ||
		strings.Contains(ua, "ipad") || strings.Contains(ua, "ipod") ||
		strings.Contains(ua, "mobile")
}
