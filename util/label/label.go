// Copyright 2026 Jordan Philyaw
//
// This file is part of a project licensed under CC BY-NC-SA 4.0.
// See LICENSE in the repository root for details.

package label

import (
	"bytes"
	"image/color"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/examples/resources/fonts"
	"github.com/hajimehoshi/ebiten/v2/text/v2"
)

// Use Ebitengine's bundled M+ font so sketches work offline on every platform.
var source = loadFont()

func loadFont() *text.GoTextFaceSource {
	font, err := text.NewGoTextFaceSource(bytes.NewReader(fonts.MPlus1pRegular_ttf))
	if err != nil {
		panic(err)
	}
	return font
}

// Draw places a line of text at the given baseline, like p5's text().
func Draw(screen *ebiten.Image, line string, x, y, size float64, ink color.Color) {
	face := &text.GoTextFace{Source: source, Size: size}
	options := &text.DrawOptions{}
	options.GeoM.Translate(x, y-face.Metrics().HAscent)
	options.ColorScale.SetWithColor(ink)
	text.Draw(screen, line, face, options)
}

// Mono gives each character a fixed advance for aligned rows of symbols.
func Mono(screen *ebiten.Image, line string, x, y, size float64) {
	face := &text.GoTextFace{Source: source, Size: size}
	width := 0.6 * size
	for _, c := range line {
		glyph := string(c)
		advance := text.AdvanceAt(glyph, len(glyph), face)
		scale := min(1, width/advance)
		options := &text.DrawOptions{}
		options.GeoM.Scale(scale, 1)
		options.GeoM.Translate(x+(width-advance*scale)/2, y-face.Metrics().HAscent)
		options.ColorScale.SetWithColor(color.Black)
		text.Draw(screen, glyph, face, options)
		x += width
	}
}

// Center draws one line centered on (x, y).
func Center(screen *ebiten.Image, line string, x, y, size float64, ink color.Color) {
	face := &text.GoTextFace{Source: source, Size: size}
	m := face.Metrics()
	Draw(screen, line, x-text.AdvanceAt(line, len(line), face)/2, y+(m.HAscent-m.HDescent)/2, size, ink)
}
