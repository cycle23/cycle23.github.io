package main

import (
	"bytes"
	"log"

	"github.com/hajimehoshi/ebiten/v2/text/v2"
	"golang.org/x/image/font/gofont/gobold"
	"golang.org/x/image/font/gofont/goregular"
)

type gameFonts struct {
	hudLabel *text.GoTextFace
	hudValue *text.GoTextFace
	label    *text.GoTextFace
	title    *text.GoTextFace
	subtitle *text.GoTextFace
}

func loadFonts() *gameFonts {
	regSrc, err := text.NewGoTextFaceSource(bytes.NewReader(goregular.TTF))
	if err != nil {
		log.Printf("fonts: load regular failed: %v", err)
		return nil
	}
	boldSrc, err := text.NewGoTextFaceSource(bytes.NewReader(gobold.TTF))
	if err != nil {
		log.Printf("fonts: load bold failed: %v", err)
		boldSrc = regSrc
	}
	return &gameFonts{
		hudLabel: &text.GoTextFace{Source: boldSrc, Size: 11},
		hudValue: &text.GoTextFace{Source: boldSrc, Size: 23},
		label:    &text.GoTextFace{Source: boldSrc, Size: 16},
		title:    &text.GoTextFace{Source: boldSrc, Size: 48},
		subtitle: &text.GoTextFace{Source: regSrc, Size: 24},
	}
}
