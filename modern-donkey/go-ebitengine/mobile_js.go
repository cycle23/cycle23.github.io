//go:build js && wasm

package main

import (
	"strings"
	"sync"
	"syscall/js"
)

var (
	mobileBrowserOnce sync.Once
	mobileBrowserVal  bool
)

func isMobileBrowser() bool {
	mobileBrowserOnce.Do(func() {
		if !js.Global().Get("ontouchstart").IsUndefined() {
			mobileBrowserVal = true
			return
		}
		nav := js.Global().Get("navigator")
		if nav.IsUndefined() || nav.IsNull() {
			return
		}
		if nav.Get("maxTouchPoints").Int() > 0 {
			mobileBrowserVal = true
			return
		}
		ua := strings.ToLower(nav.Get("userAgent").String())
		mobileBrowserVal = strings.Contains(ua, "android") || strings.Contains(ua, "iphone") ||
			strings.Contains(ua, "ipad") || strings.Contains(ua, "ipod") ||
			strings.Contains(ua, "mobile")
	})
	return mobileBrowserVal
}
