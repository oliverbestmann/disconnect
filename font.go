package main

import (
	"bytes"
	"log"

	"github.com/hajimehoshi/ebiten/v2/text/v2"
	"golang.org/x/image/font/gofont/gobold"
)

var fontSource *text.GoTextFaceSource

func init() {
	s, err := text.NewGoTextFaceSource(bytes.NewReader(gobold.TTF))
	if err != nil {
		log.Fatalf("loading font: %v", err)
	}
	fontSource = s
}

func face(size float64) *text.GoTextFace {
	return &text.GoTextFace{Source: fontSource, Size: size}
}
