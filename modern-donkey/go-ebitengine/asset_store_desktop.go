//go:build !js

package main

import "embed"

//go:embed assets/*.png assets/orig/*.png assets/smooth/*.png assets/levels/*.png assets/layers/*.png assets/pieces/*.png assets/props/*.png assets/fonts/*.ttf assets/audio/*.ogg assets/audio/vo45/*.ogg assets/audio/lvlvo/*.ogg assets/audio/trophyvo/*.ogg
var embeddedAssets embed.FS

//go:embed assets/audio/chamber-gs.sf2
var quartetSF2 []byte

func readAssetBytes(path string) ([]byte, error) {
	return embeddedAssets.ReadFile(path)
}

func assetExists(path string) bool {
	f, err := embeddedAssets.Open(path)
	if err != nil {
		return false
	}
	_ = f.Close()
	return true
}

func getQuartetSF2Bytes() []byte {
	return quartetSF2
}

func isPackReady(_ string) bool {
	return true
}

func prioritizePack(_ string) {}

func shouldAutoStartFromLanding() bool {
	return false
}
