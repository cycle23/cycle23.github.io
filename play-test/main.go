package main

import (
	"fmt"
	"image/color"
	"log"
	"strings"
	"syscall/js"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/ebitenutil"
	"github.com/hajimehoshi/ebiten/v2/inpututil"
)

type testApp struct {
	mobile bool
	ua     string
	taps   int
}

func detectMobile() (bool, string) {
	nav := js.Global().Get("navigator")
	ua := nav.Get("userAgent").String()
	hasTouch := !js.Global().Get("ontouchstart").IsUndefined() || nav.Get("maxTouchPoints").Int() > 0
	l := strings.ToLower(ua)
	isMob := hasTouch || strings.Contains(l, "android") || strings.Contains(l, "iphone") || strings.Contains(l, "ipad") || strings.Contains(l, "mobile")
	return isMob, ua
}

func (a *testApp) Update() error {
	if inpututil.IsMouseButtonJustPressed(ebiten.MouseButtonLeft) || len(inpututil.AppendJustPressedTouchIDs(nil)) > 0 {
		a.taps++
	}
	return nil
}

func (a *testApp) Draw(screen *ebiten.Image) {
	if a.mobile {
		screen.Fill(color.RGBA{20, 90, 45, 255})
	} else {
		screen.Fill(color.RGBA{25, 45, 85, 255})
	}
	ebitenutil.DebugPrintAt(screen, fmt.Sprintf("MOBILE DETECTED: %v\nTAPS/CLICKS: %d\nUA: %s", a.mobile, a.taps, a.ua), 20, 40)
}

func (a *testApp) Layout(w, h int) (int, int) { return 640, 360 }

func main() {
	m, ua := detectMobile()
	ebiten.SetWindowSize(640, 360)
	if err := ebiten.RunGame(&testApp{mobile: m, ua: ua}); err != nil {
		log.Fatal(err)
	}
}
