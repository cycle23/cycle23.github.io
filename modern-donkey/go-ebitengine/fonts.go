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

func loadFonts() *gameFonts {
	regSrc, err := text.NewGoTextFaceSource(bytes.NewReader(goregular.TTF))
	if err != nil {
		log.Printf("fonts: load regular failed: %v", err)
		return nil
	}
	boldSrc := loadFaceSource(gobold.TTF, regSrc, "bold")
	italicSrc := loadFaceSource(gobolditalic.TTF, boldSrc, "bolditalic")
	capsSrc := loadFaceSource(gosmallcaps.TTF, boldSrc, "smallcaps")
	monoSrc := loadFaceSource(gomono.TTF, boldSrc, "mono")
	return &gameFonts{
		hudLabel:   &text.GoTextFace{Source: boldSrc, Size: 11},
		hudValue:   &text.GoTextFace{Source: boldSrc, Size: 23},
		label:      &text.GoTextFace{Source: boldSrc, Size: 16},
		title:      &text.GoTextFace{Source: boldSrc, Size: 48},
		subtitle:   &text.GoTextFace{Source: regSrc, Size: 24},
		signItalic: &text.GoTextFace{Source: italicSrc, Size: 17},
		signCaps:   &text.GoTextFace{Source: capsSrc, Size: 16},
		signMono:   &text.GoTextFace{Source: monoSrc, Size: 14},
	}
}
