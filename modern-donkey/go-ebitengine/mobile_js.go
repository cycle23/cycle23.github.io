//go:build js && wasm

package main

import (
	"strings"
	"syscall/js"
)

func isMobileBrowser() bool {
	nav := js.Global().Get("navigator")
	if nav.IsUndefined() || nav.IsNull() {
		return false
	}
	ua := strings.ToLower(nav.Get("userAgent").String())
	if strings.Contains(ua, "android") || strings.Contains(ua, "iphone") ||
		strings.Contains(ua, "ipad") || strings.Contains(ua, "ipod") ||
		strings.Contains(ua, "mobile") {
		return true
	}
	if nav.Get("maxTouchPoints").Int() > 1 && js.Global().Get("innerWidth").Int() <= 1024 {
		return true
	}
	return false
}
