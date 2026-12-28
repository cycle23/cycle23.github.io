package main

import (
	"bytes"
	"log"

	"github.com/hajimehoshi/ebiten/v2/text/v2"
	"golang.org/x/image/font/gofont/gobold"
	"golang.org/x/image/font/gofont/gobolditalic"
	"golang.org/x/image/font/gofont/gomono"
	"golang.org/x/image/font/gofont/goregular"
	"golang.org/x/image/font/gofont/gosmallcaps"
)

type gameFonts struct {
	hudLabel   *text.GoTextFace
	hudValue   *text.GoTextFace
	label      *text.GoTextFace
	title      *text.GoTextFace
	subtitle   *text.GoTextFace
	signItalic *text.GoTextFace
	signCaps   *text.GoTextFace
	signMono   *text.GoTextFace
}

func loadFaceSource(ttf []byte, fallback *text.GoTextFaceSource, name string) *text.GoTextFaceSource {
	src, err := text.NewGoTextFaceSource(bytes.NewReader(ttf))
	if err != nil {
		log.Printf("fonts: load %s failed: %v", name, err)
		return fallback
	}
	return src
}

func loadEmbeddedFontSource(path string, fallback *text.GoTextFaceSource, name string) *text.GoTextFaceSource {
	data, err := embeddedAssets.ReadFile(path)
	if err != nil {
		log.Printf("fonts: read %s failed: %v", name, err)
		return fallback
	}
	return loadFaceSource(data, fallback, name)
}

func newVarFace(src *text.GoTextFaceSource, size float64, wght, soft, wonk float32) *text.GoTextFace {
	f := &text.GoTextFace{Source: src, Size: size}
	if wght > 0 {
		f.SetVariation(text.MustParseTag("wght"), wght)
	}
	if soft > 0 {
		f.SetVariation(text.MustParseTag("SOFT"), soft)
	}
	if wonk > 0 {
		f.SetVariation(text.MustParseTag("WONK"), wonk)
	}
	return f
}

func loadFonts() *gameFonts {
	regSrc, err := text.NewGoTextFaceSource(bytes.NewReader(goregular.TTF))
	if err != nil {
		log.Printf("fonts: load regular failed: %v", err)
		return nil
	}
	boldFallback := loadFaceSource(gobold.TTF, regSrc, "bold")
	italicFallback := loadFaceSource(gobolditalic.TTF, boldFallback, "bolditalic")
	capsFallback := loadFaceSource(gosmallcaps.TTF, boldFallback, "smallcaps")
	monoFallback := loadFaceSource(gomono.TTF, boldFallback, "mono")

	frauncesSrc := loadEmbeddedFontSource("assets/fonts/Fraunces.ttf", boldFallback, "Fraunces")
	frauncesItalicSrc := loadEmbeddedFontSource("assets/fonts/Fraunces-Italic.ttf", italicFallback, "Fraunces-Italic")
	cinzelSrc := loadEmbeddedFontSource("assets/fonts/Cinzel.ttf", capsFallback, "Cinzel")
	outfitSrc := loadEmbeddedFontSource("assets/fonts/Outfit.ttf", boldFallback, "Outfit")
	jbMonoSrc := loadEmbeddedFontSource("assets/fonts/JetBrainsMono.ttf", monoFallback, "JetBrainsMono")

	return &gameFonts{
		hudLabel:   newVarFace(outfitSrc, 11.5, 700, 0, 0),
		hudValue:   newVarFace(outfitSrc, 23, 800, 0, 0),
		label:      newVarFace(outfitSrc, 15.5, 700, 0, 0),
		title:      newVarFace(frauncesSrc, 48, 800, 60, 1),
		subtitle:   newVarFace(frauncesSrc, 24, 700, 50, 1),
		signItalic: newVarFace(frauncesItalicSrc, 18, 700, 60, 0),
		signCaps:   newVarFace(cinzelSrc, 16, 700, 0, 0),
		signMono:   newVarFace(jbMonoSrc, 14, 700, 0, 0),
	}
}
